// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Buscar para censurar: dónde está, letra a letra, cada aparición de un texto o de
// un dato personal con forma propia (un NIF, un IBAN, un correo).
//
// Marcar a mano cuarenta apariciones de un nombre es dejarse una, y la que se deja
// es la que se filtra. Por eso no vale la búsqueda del visor, que mira dentro de
// cada fragmento: aquí un nombre partido entre dos operadores, entre dos renglones
// o con un guion al final de línea también sale, y el texto se mira en el orden en
// que está escrito y en el que se lee.
//
// Solo devuelve zonas: quien censura las ve sobre la página y decide (RedactarPDF).
package pdf

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
)

// BusquedaDeZonas dice qué buscar para censurarlo.
type BusquedaDeZonas struct {
	Textos []string `json:"textos"`
	// Patrones son nombres de patronesDeDatos.
	Patrones []string `json:"patrones"`
	// PalabraEntera no marca «Ana» dentro de «Mañana».
	PalabraEntera        bool `json:"palabra_entera"`
	DistinguirMayusculas bool `json:"distinguir_mayusculas"`
	// Comentarios y Marcadores buscan también en lo que dicen, que no está escrito en la
	// página. No es para censurar: su zona es la del comentario, no la de sus letras.
	Comentarios bool `json:"comentarios,omitempty"`
	Marcadores  bool `json:"marcadores,omitempty"`
	// Contexto pide lo que hay alrededor de cada una, para una lista de resultados.
	Contexto bool `json:"contexto,omitempty"`
}

// ZonaEncontrada es una aparición: su página (desde 0), lo que dice y los
// rectángulos que la cubren, uno por renglón, en coordenadas de la página.
type ZonaEncontrada struct {
	Pagina int          `json:"pagina"`
	Texto  string       `json:"texto"`
	Zonas  [][4]float64 `json:"zonas"`
	// Antes y Despues es lo que la rodea, si se pide.
	Antes   string `json:"antes,omitempty"`
	Despues string `json:"despues,omitempty"`
	// Comentario es su índice en AnotacionesDelDocumento, y Marcador, en
	// IndiceDelDocumento, si está ahí y no en la página. Un marcador no lleva zonas, y su
	// página es -1 si no va a ninguna.
	Comentario *int `json:"comentario,omitempty"`
	Marcador   *int `json:"marcador,omitempty"`
}

// ZonasEncontradas es el resultado de la búsqueda.
type ZonasEncontradas struct {
	Coincidencias []ZonaEncontrada `json:"coincidencias"`
	// SinTexto son las páginas donde puede quedar texto que se ve y no se ha podido
	// buscar (quedaTextoSinLeer).
	SinTexto []int `json:"sin_texto"`
	// HayMas: se llegó al tope y quedan apariciones sin marcar.
	HayMas bool `json:"hay_mas"`
}

// maxTextosABuscar acota la petición.
const maxTextosABuscar = 100

// BuscarZonasPDF busca en todo el documento, también en sus notas y sus campos.
func (d *PDFDoc) BuscarZonasPDF(b BusquedaDeZonas) (ZonasEncontradas, error) {
	out := ZonasEncontradas{Coincidencias: []ZonaEncontrada{}}
	var agujas []string
	for _, t := range b.Textos {
		if t = strings.Join(strings.Fields(sinFormasDePresentacion(t)), " "); t != "" {
			agujas = append(agujas, t)
		}
	}
	var patrones []patronDeDatos
	for _, p := range b.Patrones {
		patron, ok := patronesDeDatos[p]
		if !ok {
			return out, inputError(fmt.Sprintf("%q is not a known pattern.", p))
		}
		patrones = append(patrones, patron)
	}
	if len(agujas) == 0 && len(patrones) == 0 {
		return out, inputError("There is nothing to search for.")
	}
	if len(agujas) > maxTextosABuscar {
		return out, inputError(fmt.Sprintf("Too many texts in a single search (maximum %d).", maxTextosABuscar))
	}
	comentarios, marcadores := d.enComentariosYMarcadores(b, agujas, patrones)
	total := 0
	for i := range d.paginas {
		letras, err := d.letrasDePagina(i)
		if err != nil || d.quedaTextoSinLeer(i, letras) {
			out.SinTexto = append(out.SinTexto, i)
		}
		deLaPagina, primera := 0, len(out.Coincidencias)
		for _, c := range buscarEnLetras(letras, agujas, patrones, b) {
			z := ZonaEncontrada{Pagina: i, Texto: c.texto, Zonas: zonasDeLetras(letras, c.letras), Antes: c.antes, Despues: c.despues}
			if slices.ContainsFunc(out.Coincidencias[primera:], z.repite) {
				continue
			}
			if deLaPagina+len(z.Zonas) > maxAreasPorPagina || total+len(z.Zonas) > maxAreasRedaccion {
				out.HayMas = true
				break
			}
			deLaPagina, total = deLaPagina+len(z.Zonas), total+len(z.Zonas)
			out.Coincidencias = append(out.Coincidencias, z)
		}
		for _, z := range comentarios[i] {
			if !slices.ContainsFunc(out.Coincidencias[primera:], z.yaEstaEscrito) {
				out.Coincidencias = append(out.Coincidencias, z.ZonaEncontrada)
			}
		}
	}
	out.Coincidencias = append(out.Coincidencias, marcadores...)
	return out, nil
}

// enUnComentario es lo encontrado en uno; escrito, si lo que dice se ve en la página.
type enUnComentario struct {
	ZonaEncontrada
	escrito bool
}

// yaEstaEscrito dice si `otra` es lo mismo, encontrado en la página dentro de su cuadro.
func (z enUnComentario) yaEstaEscrito(otra ZonaEncontrada) bool {
	if !z.escrito || otra.Comentario != nil || len(z.Zonas) == 0 {
		return false
	}
	c := z.Zonas[0]
	return slices.ContainsFunc(otra.Zonas, func(r [4]float64) bool {
		x, y := (r[0]+r[2])/2, (r[1]+r[3])/2
		return x > c[0] && x < c[2] && y > c[1] && y < c[3]
	})
}

// enComentariosYMarcadores busca en los comentarios, por páginas, y en los marcadores. De cada uno
// sale una, aunque lo diga varias veces: es a donde se va.
func (d *PDFDoc) enComentariosYMarcadores(b BusquedaDeZonas, agujas []string, patrones []patronDeDatos) (map[int][]enUnComentario, []ZonaEncontrada) {
	encontrar := func(texto string) (z ZonaEncontrada, hay bool) {
		var p pajar
		for _, r := range sinFormasDePresentacion(texto) {
			p.anadir(comoSeTeclea(r), -1)
		}
		rangos := b.rangos(p.runas, agujas, patrones)
		if len(rangos) == 0 {
			return z, false
		}
		r := slices.MinFunc(rangos, func(a, b [2]int) int { return a[0] - b[0] })
		z.Texto, z.Zonas = string(p.runas[r[0]:r[1]]), [][4]float64{}
		if b.Contexto {
			z.Antes, z.Despues = contextoDe(p.runas, r[0], r[1])
		}
		return z, true
	}
	comentarios := map[int][]enUnComentario{}
	if b.Comentarios {
		for i, a := range d.AnotacionesDelDocumento() {
			z, hay := encontrar(a.Texto)
			if !hay {
				continue
			}
			z.Pagina, z.Comentario = a.Pagina, &i
			if a.Rect[0] < a.Rect[2] && a.Rect[1] < a.Rect[3] {
				z.Zonas = append(z.Zonas, a.Rect)
			}
			comentarios[a.Pagina] = append(comentarios[a.Pagina], enUnComentario{z, a.Tipo == "FreeText"})
		}
	}
	var marcadores []ZonaEncontrada
	if b.Marcadores {
		for i, m := range d.IndiceDelDocumento() {
			if z, hay := encontrar(m.Titulo); hay {
				z.Pagina, z.Marcador = m.Pagina, &i
				marcadores = append(marcadores, z)
			}
		}
	}
	return comentarios, marcadores
}

// repite dice si es otra vez lo mismo casi en el mismo sitio, la sombra o la falsa negrita
// de un texto. La que ya estaba se ensancha hasta taparla: censurar una las quita las dos.
func (z ZonaEncontrada) repite(otra ZonaEncontrada) bool {
	if z.Texto != otra.Texto || len(z.Zonas) != len(otra.Zonas) {
		return false
	}
	for i, r := range z.Zonas {
		q := otra.Zonas[i]
		cerca := emRepetida / 0.6 * max(r[3]-r[1], q[3]-q[1]) // una zona mide algo más de medio cuerpo
		for k := range r {
			if math.Abs(r[k]-q[k]) > cerca {
				return false
			}
		}
	}
	for i, r := range z.Zonas {
		q := &otra.Zonas[i]
		*q = [4]float64{min(q[0], r[0]), min(q[1], r[1]), max(q[2], r[2]), max(q[3], r[3])}
	}
	return true
}

// quedaTextoSinLeer dice si en la página puede haber texto que se ve y no se busca: es
// una imagen, o lo es casi toda (un escaneo con su numeración encima), está en trazos o
// está en una letra que no dice qué caracteres son. Una foto a página completa también
// cuenta: es mejor mirar una de más.
func (d *PDFDoc) quedaTextoSinLeer(i int, letras []letraColocada) bool {
	legibles, ilegibles, invisibles := 0, 0, 0
	for _, l := range letras {
		switch t := strings.TrimSpace(l.texto); {
		case strings.ContainsFunc(t, noEsUnaLetra):
			ilegibles++
		case t != "":
			legibles++
			if l.invisible {
				invisibles++
			}
		}
	}
	if ilegibles*10 >= legibles && ilegibles > 0 {
		return true
	}
	if invisibles > 0 || legibles >= letrasDeUnaPagina {
		return false
	}
	p, err := d.Pagina(i)
	if err != nil {
		return true
	}
	imagenes, err := d.ImagenesColocadas(i)
	if err != nil {
		return true
	}
	for _, im := range imagenes {
		r := im.RectDePDF(0, 0, im.Ancho, im.Alto)
		if legibles == 0 || (r[2]-r[0])*(r[3]-r[1]) >= 0.6*p.Ancho*p.Alto {
			return true
		}
	}
	if legibles > 0 {
		return false
	}
	pintada, err := d.RenderizarPaginaRGBA(i, OpcionesRender{Escala: 1})
	if err != nil {
		return true
	}
	_, enBlanco := aGris(pintada)
	return !enBlanco
}

// letraDesconocida es la de un glifo que no dice qué carácter es.
const letraDesconocida = "\uFFFD"

// noEsUnaLetra reconoce lo que sale de una letra sin tabla de caracteres: el código tal
// cual, uno de uso privado o el que se pone cuando no se sabe (U+200B).
func noEsUnaLetra(r rune) bool {
	return r == unicode.ReplacementChar || r == '\u200B' || unicode.IsControl(r) || unicode.Is(unicode.Co, r)
}

// letrasDeUnaPagina: con tantas encima, una imagen es el fondo de un texto y no un
// escaneo con su numeración.
const letrasDeUnaPagina = 200

// --- Las letras y dónde están ---------------------------------------------------

// letraColocada es una letra con su sitio en la página.
type letraColocada struct {
	texto string
	// caja es el cuerpo de la letra, sin lo que se mete en el renglón de arriba o de
	// abajo; en la capa de un escaneo, la letra entera.
	caja [4]float64
	// Dónde empieza y dónde acaba en la línea base, su dirección y su tamaño.
	x0, y0, x1, y1, dirX, dirY, tam float64
	// aprieta es lo que su espaciado negativo echa atrás a la siguiente.
	aprieta float64
	// invisible: es de la capa de un escaneo, y lo que se ve son los píxeles.
	invisible bool
}

// letrasDePagina son las de la página en el orden en que están escritas, con las de
// sus notas y sus campos.
func (d *PDFDoc) letrasDePagina(i int) ([]letraColocada, error) { return d.letrasDe(i, true) }

func (d *PDFDoc) letrasDe(i int, conAnotaciones bool) ([]letraColocada, error) {
	p, err := d.Pagina(i)
	if err != nil {
		return nil, err
	}
	l := &lienzo{fuentes: map[string]*fuentePDF{}, texto: &recolectorTexto{}, letras: &[]letraColocada{}}
	if err := d.recorrerTexto(p, l, conAnotaciones); err != nil {
		return nil, err
	}
	return *l.letras, nil
}

// apuntarLetras anota dónde cae cada letra de una cadena.
func (e *ejecucion) apuntarLetras(f *fuentePDF, glifos []glifo) {
	st := &e.estado
	av := 0.0
	tam := cuerpoDeLetra(f, glifos, st.tamano)
	alto := math.Copysign(tam, st.tamano)
	for _, g := range glifos {
		paso := g.ancho/1000*st.tamano + st.espCar
		if g.esEspacioSimple {
			paso += st.espPal
		}
		ancho := g.ancho / 1000 * st.tamano
		m := matriz{1, 0, 0, 1, av * st.escalaH, 0}
		caja := [4]float64{0, -0.12 * alto, ancho, 0.72 * alto}
		if st.modoRender == 3 {
			caja[1], caja[3] = -0.22*alto, alto
		}
		fin := [2]float64{paso, 0}
		if f.vertical {
			paso = g.alto/1000*st.tamano + st.espCar
			m = matriz{1, 0, 0, 1, 0, av}
			caja, fin = [4]float64{-st.tamano / 2, 0, st.tamano / 2, paso}, [2]float64{0, paso}
		}
		av += paso
		m = matriz{st.escalaH, 0, 0, 1, 0, st.subida}.por(m).por(e.tm).por(st.ctm)
		x0, y0 := puntoEn(m, 0, 0)
		x1, y1 := puntoEn(m, fin[0], fin[1])
		txt := sinFormasDePresentacion(g.texto)
		if txt == "" {
			txt = letraDesconocida // que no una las de sus lados
		}
		largo := math.Hypot(x1-x0, y1-y0)
		l := letraColocada{
			texto: txt, caja: cajaGirada(m, caja), x0: x0, y0: y0, x1: x1, y1: y1, dirX: 1,
			tam: tam * math.Hypot(m[2], m[3]), invisible: st.modoRender == 3,
		}
		if largo > 0 {
			l.dirX, l.dirY = (x1-x0)/largo, (y1-y0)/largo
		}
		if !f.vertical && paso >= 0 {
			l.aprieta = min(0, st.espCar) * math.Hypot(m[0], m[1])
		}
		if finitos(l.caja[0], l.caja[1], l.caja[2], l.caja[3], l.tam) {
			*e.l.letras = append(*e.l.letras, l)
		}
	}
}

// cajaGirada es la caja derecha de una pasada por `m`.
func cajaGirada(m matriz, r [4]float64) [4]float64 {
	c := cajaDeRectangulo(matrizPDF(m), r[0], r[1], r[2], r[3])
	return [4]float64{c.x1, c.y1, c.x2, c.y2}
}

// --- El texto en el que se busca --------------------------------------------------

// pajar es un texto con la letra de la que sale cada runa; -1, un blanco puesto
// donde no hay ninguna.
type pajar struct {
	runas  []rune
	letras []int
}

func (p *pajar) anadir(r rune, letra int) {
	if unicode.IsSpace(r) {
		if len(p.runas) == 0 || p.runas[len(p.runas)-1] == ' ' {
			return // un blanco es un blanco, mida lo que mida
		}
		r = ' '
	}
	p.runas, p.letras = append(p.runas, r), append(p.letras, letra)
}

// separacion entre una letra y la que tiene delante.
type separacion int

const (
	letrasSeguidas separacion = iota
	otraPalabra
	otroRenglon
)

// separa mide el hueco con los umbrales de la extracción de texto.
func separa(a, b letraColocada) separacion {
	hx, hy := b.x0-a.x1, b.y0-a.y1
	em := max(a.tam, b.tam)
	largo, salto := hx*a.dirX+hy*a.dirY, math.Abs(-hx*a.dirY+hy*a.dirX)
	switch {
	case salto >= emOtraLinea*em || largo <= -em || largo >= emOtraColumna*em:
		return otroRenglon
	case largo+a.aprieta > emEspacioFragmento*em:
		return otraPalabra
	}
	return letrasSeguidas
}

// pajaresDe son las maneras de leer esas letras: en el orden en que están escritas y
// en el que se ven, y cada una con los guiones de fin de renglón y sin ellos.
func pajaresDe(letras []letraColocada) []pajar {
	escritas := renglonesDe(letras)
	vistas := comoSeVen(letras, escritas)
	ordenes := [][][]int{escritas}
	if !slices.EqualFunc(escritas, vistas, slices.Equal) {
		ordenes = append(ordenes, vistas)
	}
	out := make([]pajar, 0, 2*len(ordenes))
	for _, renglones := range ordenes {
		out = append(out, pajarDe(letras, renglones, false))
		if sin := pajarDe(letras, renglones, true); len(sin.runas) != len(out[len(out)-1].runas) {
			out = append(out, sin)
		}
	}
	return out
}

// renglonesDe parte las letras en renglones, sin cambiar su orden.
func renglonesDe(letras []letraColocada) [][]int {
	var out [][]int
	for i := range letras {
		if i == 0 || separa(letras[i-1], letras[i]) == otroRenglon {
			out = append(out, nil)
		}
		out[len(out)-1] = append(out[len(out)-1], i)
	}
	return out
}

// comoSeVen junta los trozos que están a la misma altura, de izquierda a derecha, y
// ordena los renglones de arriba abajo. Un texto girado se queda como está escrito.
func comoSeVen(letras []letraColocada, renglones [][]int) [][]int {
	derechos := slices.Clone(renglones)
	for _, r := range derechos {
		if letras[r[0]].dirX < 0.99 {
			return renglones
		}
	}
	base := func(r []int) float64 { return letras[r[0]].y0 }
	slices.SortStableFunc(derechos, func(a, b []int) int { return cmpDescendente(base(a), base(b)) })
	var out [][]int
	for i := 0; i < len(derechos); {
		k := i + 1
		for k < len(derechos) && base(derechos[i])-base(derechos[k]) < 0.3*letras[derechos[i][0]].tam {
			k++
		}
		fila := derechos[i:k]
		slices.SortStableFunc(fila, func(a, b []int) int { return cmpDescendente(letras[b[0]].x0, letras[a[0]].x0) })
		out = append(out, slices.Concat(fila...))
		i = k
	}
	return out
}

func cmpDescendente(a, b float64) int {
	switch {
	case a > b:
		return -1
	case a < b:
		return 1
	}
	return 0
}

// pajarDe escribe los renglones seguidos. Con `unirGuiones`, una palabra partida al
// final de uno se escribe entera.
func pajarDe(letras []letraColocada, renglones [][]int, unirGuiones bool) pajar {
	var p pajar
	for n, r := range renglones {
		if n > 0 {
			if sin := sinGuionFinal(p.runas); unirGuiones && sin < len(p.runas) && unicode.IsLower(primeraRuna(letras[r[0]].texto)) {
				p.runas, p.letras = p.runas[:sin], p.letras[:sin]
			} else {
				p.anadir(' ', -1)
			}
		}
		for k, i := range r {
			if k > 0 && separa(letras[r[k-1]], letras[i]) != letrasSeguidas {
				p.anadir(' ', -1)
			}
			for _, c := range letras[i].texto {
				p.anadir(comoSeTeclea(c), i)
			}
		}
	}
	return p
}

// comoSeTeclea es la letra corriente de una de ancho completo.
func comoSeTeclea(r rune) rune {
	if r >= '！' && r <= '～' {
		return r - ('！' - '!')
	}
	return r
}

// sinGuionFinal es lo que mide el texto sin el guion con que acaba, y sin el blanco
// que algunos escriben detrás; entero, si no acaba en guion.
func sinGuionFinal(rs []rune) int {
	n := len(rs)
	if n > 0 && rs[n-1] == ' ' {
		n--
	}
	if n > 0 && (rs[n-1] == '-' || rs[n-1] == '\u00AD' || rs[n-1] == '\u2010') {
		return n - 1
	}
	return len(rs)
}

// --- Buscar -----------------------------------------------------------------------

// aparicion es lo encontrado: lo que dice, lo que la rodea y sus letras.
type aparicion struct {
	texto, antes, despues string
	letras                []int
}

// letrasDeContexto son las que se dan a cada lado, como mucho.
const letrasDeContexto = 40

// contextoDe es lo que rodea a ese trozo, sin partir ninguna palabra.
func contextoDe(rs []rune, desde, hasta int) (antes, despues string) {
	a, b := max(desde-letrasDeContexto, 0), min(hasta+letrasDeContexto, len(rs))
	if a > 0 {
		if k := slices.Index(rs[a-1:desde], ' '); k >= 0 {
			a += k
		}
	}
	if b < len(rs) {
		for k := b; k > hasta; k-- {
			if rs[k] == ' ' {
				b = k
				break
			}
		}
	}
	return string(rs[a:desde]), string(rs[hasta:b])
}

// rangos son los trozos de un texto que casan con lo que se busca.
func (b BusquedaDeZonas) rangos(rs []rune, agujas []string, patrones []patronDeDatos) [][2]int {
	var out [][2]int
	for _, a := range agujas {
		for _, r := range rangosDeAguja(rs, a, b.DistinguirMayusculas) {
			if !b.PalabraEntera || esPalabraEntera(rs, r[0], r[1]) {
				out = append(out, r)
			}
		}
	}
	for _, patron := range patrones {
		out = append(out, patron.buscar(rs)...)
	}
	return out
}

// buscarEnLetras devuelve las apariciones, en orden y sin repetir las que salen en
// más de una lectura.
func buscarEnLetras(letras []letraColocada, agujas []string, patrones []patronDeDatos, b BusquedaDeZonas) []aparicion {
	var out []aparicion
	ya := map[int]bool{}
	apuntar := func(p pajar, desde, hasta int) {
		var suyas []int
		nueva := false
		for _, l := range p.letras[desde:hasta] {
			if l >= 0 && (len(suyas) == 0 || suyas[len(suyas)-1] != l) {
				suyas = append(suyas, l)
				nueva = nueva || !ya[l]
			}
		}
		if !nueva {
			return
		}
		for _, l := range suyas {
			ya[l] = true
		}
		x := aparicion{texto: string(p.runas[desde:hasta]), letras: suyas}
		if b.Contexto {
			x.antes, x.despues = contextoDe(p.runas, desde, hasta)
		}
		out = append(out, x)
	}
	for _, p := range pajaresDe(letras) {
		for _, r := range b.rangos(p.runas, agujas, patrones) {
			apuntar(p, r[0], r[1])
		}
	}
	slices.SortStableFunc(out, func(a, b aparicion) int { return a.letras[0] - b.letras[0] })
	return out
}

// rangosDeAguja busca con la regla de la suite (sin acentos ni mayúsculas) o tal
// cual.
func rangosDeAguja(rs []rune, aguja string, distinguir bool) [][2]int {
	if !distinguir {
		return buscar.Rangos(rs, aguja)
	}
	var out [][2]int
	n := utf8.RuneCountInString(aguja)
	for i := 0; i+n <= len(rs); i++ {
		if string(rs[i:i+n]) == aguja {
			out = append(out, [2]int{i, i + n})
			i += n - 1
		}
	}
	return out
}

func esDePalabra(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) }

func esPalabraEntera(rs []rune, desde, hasta int) bool {
	return (desde == 0 || !esDePalabra(rs[desde-1]) || !esDePalabra(rs[desde])) &&
		(hasta == len(rs) || !esDePalabra(rs[hasta]) || !esDePalabra(rs[hasta-1]))
}

// zonasDeLetras son los rectángulos de una aparición: uno por renglón si el texto va
// derecho, o uno por letra si va inclinado, que uno solo taparía media página.
//
// La censura quita toda letra que TOCA la zona, así que la zona se queda dentro de
// las suyas y no roza las de al lado. En la capa de un escaneo es al revés: lo que
// hay que tapar son los píxeles, y la zona cubre la letra entera y algo más.
func zonasDeLetras(letras []letraColocada, suyas []int) [][4]float64 {
	var out [][4]float64
	var abierta *letraColocada
	for _, i := range suyas {
		l := letras[i]
		if strings.TrimSpace(l.texto) == "" && len(suyas) > 1 {
			continue
		}
		derecho := math.Abs(l.dirX) > 0.999 || math.Abs(l.dirY) > 0.999
		if abierta != nil && derecho && separa(*abierta, l) != otroRenglon {
			out[len(out)-1] = unirCajas(out[len(out)-1], l.caja)
		} else {
			out = append(out, l.caja)
		}
		abierta = nil
		if derecho {
			abierta = &l
		}
	}
	for k := range out {
		margen := 0.12
		if letras[suyas[0]].invisible {
			margen = -0.03
		}
		out[k] = encogerZona(out[k], margen*letras[suyas[0]].tam)
	}
	return out
}

// encogerZona mete los lados `d` puntos (los saca, si es negativo), sin dejarla en
// menos de la mitad.
func encogerZona(z [4]float64, d float64) [4]float64 {
	dx, dy := min(d, (z[2]-z[0])/4), min(d, (z[3]-z[1])/8)
	return [4]float64{z[0] + dx, z[1] + dy, z[2] - dx, z[3] - dy}
}
