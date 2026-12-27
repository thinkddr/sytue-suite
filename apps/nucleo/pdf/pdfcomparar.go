// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"crypto/sha256"
	"math"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Comparar dos versiones de un documento por lo que dicen, una al lado de la otra. Se compara
// el texto entero, seguido, y no la página 3 con la 3: lo que se añade en la primera empuja lo
// demás, y eso no es un cambio. De ahí sale también qué página es cuál.

const (
	// maxPaginasComparadas y plazoDeComparacion acotan lo que se lee de cada documento.
	maxPaginasComparadas = 2000
	// maxCambios es cuántos se dicen.
	maxCambios = 2000
	// Lo más que se dice de un cambio, y de lo que lo rodea.
	letrasDeUnCambio, palabrasAlLado = 400, 5
	// palabrasMovidas: a partir de cuántas seguidas, lo que se quita de un sitio y se pone en
	// otro se ha movido.
	palabrasMovidas = 6
	// pocasPalabras: una página que no llega es una imagen.
	pocasPalabras = 5
	// La imagen que ocupa toda una página dice qué página es tanto como todo este texto.
	letrasDeUnaImagen = 3000
	// ladoDeImagen es lo menos que mide, en puntos, una imagen que se compara.
	ladoDeImagen = 4.0
)

// plazoDeComparacion cabe en los 30 s que espera el servicio, con lo que se tarda en comparar
// lo leído y las imágenes.
var plazoDeComparacion = 15 * time.Second

// CambioComparado es algo que no está igual en los dos documentos.
type CambioComparado struct {
	// Tipo es «texto», «imagen», «campo» —lo que se ha rellenado en un formulario—, «comentario» o
	// «dibujo»: las rayas, los colores y el tipo de letra.
	Tipo string `json:"tipo"`
	// Hace es «quitado», «anadido», «cambiado» o «movido».
	Hace string `json:"hace"`
	// Adorno: está en la cabecera o en el pie.
	Adorno bool   `json:"adorno,omitempty"`
	Campo  string `json:"campo,omitempty"`
	// Clase es la del comentario, como la llama la norma: «Highlight».
	Clase string `json:"clase,omitempty"`
	// Antes y Despues es lo que lo rodea, igual en los dos.
	Antes   string        `json:"antes,omitempty"`
	Despues string        `json:"despues,omitempty"`
	A       LadoDelCambio `json:"a"`
	B       LadoDelCambio `json:"b"`
	orden   [2]int
}

// LadoDelCambio es lo que dice uno de los dos, y dónde. Donde no dice nada, su sitio es una
// raya sin anchura: por donde iría.
type LadoDelCambio struct {
	Texto  string           `json:"texto,omitempty"`
	Sitios []SitioDelCambio `json:"sitios,omitempty"`
}

// SitioDelCambio son sus cajas en una página, contada desde uno.
type SitioDelCambio struct {
	Pagina int          `json:"pagina"`
	Zonas  [][4]float64 `json:"zonas"`
}

// FilaComparada son dos páginas que van una al lado de la otra. Cero es que no hay.
type FilaComparada struct {
	A int `json:"a,omitempty"`
	B int `json:"b,omitempty"`
	// Cambios son cuántos hay en ella.
	Cambios int `json:"cambios,omitempty"`
	// Nueva: la que está sola no tiene nada de lo que dice el otro documento. Si no, es solo
	// que el texto ocupa más.
	Nueva bool `json:"nueva,omitempty"`
}

// ComparacionLado es el resultado de comparar dos documentos.
type ComparacionLado struct {
	PaginasA int `json:"paginas_a"`
	PaginasB int `json:"paginas_b"`
	// Leidas, si no es cero, son las primeras páginas de cada uno: a las demás no ha dado tiempo.
	Leidas  int               `json:"leidas,omitempty"`
	Filas   []FilaComparada   `json:"filas"`
	Cambios []CambioComparado `json:"cambios"`
	HayMas  bool              `json:"hay_mas,omitempty"`
	// SinTextoA y SinTextoB son las páginas con texto que se ve y no se puede leer.
	SinTextoA []int `json:"sin_texto_a,omitempty"`
	SinTextoB []int `json:"sin_texto_b,omitempty"`
	// SinDibujos es de cuántas filas no se han comparado las rayas, los colores ni el tipo de
	// letra: las palabras están en otro sitio, las hojas no miden lo mismo o no ha dado tiempo.
	SinDibujos int  `json:"sin_dibujos,omitempty"`
	Iguales    bool `json:"iguales"`
	// HojasA son las páginas del primero, sin extracto, cuando es una versión firmada y no hay
	// otro sitio donde preguntarlas.
	HojasA []PageIndex `json:"hojas_a,omitempty"`
}

// CompararLado los compara. Se leen a la vez: no pueden ser el mismo abierto una sola vez.
func CompararLado(a, b *PDFDoc) (*ComparacionLado, error) {
	if a == nil || b == nil || a.NumPaginas() == 0 || b.NumPaginas() == 0 {
		return nil, inputError("Comparing needs two PDFs with pages.")
	}
	c := &cotejo{claves: map[string]int32{}}
	c.leer(a, b)
	c.texto()
	c.emparejarPaginas()
	c.mirarCampos()
	c.cambiosDeTexto()
	c.cambiosDeAdornos()
	c.cambiosDeImagenes()
	c.cambiosDeCampos()
	c.cambiosDeComentarios()
	c.cambiosDeDibujos()
	return c.acabar(), nil
}

// ladoComparado es uno de los dos documentos.
type ladoComparado struct {
	cual     int // 0, el primero; 1, el segundo
	d        *PDFDoc
	leidas   int
	paginas  []paginaComparada
	palabras []palabraPuesta // las de todas las páginas, seguidas
	claves   []int32
	imagenes []imagenComparada
	sinTexto []int
	campos   []campoComparado
	// pareja es, de cada página, la suya del otro, o -1.
	pareja []int
}

type paginaComparada struct {
	piezas   []piezaComparada
	adornos  []palabraPuesta
	ini, fin int // sus palabras
	// dibujo es el resumen de lo que la pinta.
	dibujo [sha256.Size]byte
	// deCampos son los sitios de los campos que solo están en el otro, y aplanados, los de aquellos
	// de los que no hay que leer lo que hay aquí.
	deCampos  [][4]float64
	aplanados []campoAplanado
}

type piezaComparada struct {
	z        *piezaDePagina
	palabras []palabraPuesta
}

// palabraPuesta es una palabra y dónde está: en dos sitios, si la parte un guion.
type palabraPuesta struct {
	texto  string
	pagina int
	// junta: sin espacio con la anterior, como en chino.
	junta  bool
	partes []parteDePalabra
}

type parteDePalabra struct {
	renglon int // cuál de los de su documento
	caja    [4]float64
}

type imagenComparada struct {
	pagina int
	caja   [4]float64
	huella [32]byte
	parte  float64 // de la página
	pareja int
}

type cotejo struct {
	a, b   ladoComparado
	claves map[string]int32
	// deA es, de cada palabra de a, cuál es de b, o -1.
	deA     []int
	leidas  int
	cambios []CambioComparado
	filas   []FilaComparada
	vistas  vistasComparadas
	// hayAplanados: alguna página tiene.
	hayAplanados bool
	// sinMirar es de cuántas páginas no se han comparado los dibujos.
	sinMirar int
	// paginasSueltas son las que dicen lo mismo y solo están una vez en cada uno.
	paginasSueltas [][2]int
	// filaA y filaB son la fila de cada página.
	filaA, filaB []int
}

// --- Leer los dos ------------------------------------------------------------------

func (c *cotejo) leer(a, b *PDFDoc) {
	hasta := plazoDe(plazoDeComparacion)
	var ls [2][]*lecturaDePagina
	var espera sync.WaitGroup
	for i, l := range []*ladoComparado{&c.a, &c.b} {
		l.cual, l.d = i, [2]*PDFDoc{a, b}[i]
		espera.Go(func() { ls[i] = l.leer(hasta) })
	}
	espera.Wait()
	if c.leidas = paginasEnComun(c.a.leidas, a.NumPaginas(), c.b.leidas, b.NumPaginas()); c.leidas > 0 {
		c.a.leidas, c.b.leidas = min(c.a.leidas, c.leidas), min(c.b.leidas, c.leidas)
	}
	// Las cabeceras de los dos juntos: en una versión de dos páginas también lo son.
	apartarLoQueSeRepite(slices.Concat(ls[0], ls[1]))
	for _, l := range []*ladoComparado{&c.a, &c.b} {
		l.juntar(c)
	}
}

// paginasEnComun son las primeras páginas que se comparan cuando alguno no se ha leído entero, o 0.
func paginasEnComun(leidasA, hayA, leidasB, hayB int) int {
	n := 0
	if leidasA < hayA {
		n = leidasA
	}
	if leidasB < hayB && (n == 0 || leidasB < n) {
		n = leidasB
	}
	return n
}

func (l *ladoComparado) leer(hasta plazo) (out []*lecturaDePagina) {
	n := min(l.d.NumPaginas(), maxPaginasComparadas)
	l.paginas = make([]paginaComparada, n)
	renglones, letras := 0, map[string]*fuentePDF{}
	for i := range n {
		if i > 0 && !hasta.queda() {
			break
		}
		l.leidas++
		if p, err := l.d.Pagina(i); err == nil {
			l.paginas[i].dibujo = l.d.huellaDeDibujo(p)
		}
		if escritas, err := l.d.letrasDePagina(i); err != nil || l.d.quedaTextoSinLeer(i, escritas) {
			l.sinTexto = append(l.sinTexto, i+1)
		}
		l.imagenes = append(l.imagenes, l.d.imagenesQueSeComparan(i)...)
		p, err := l.d.leerPagina(i, letras)
		if err != nil {
			continue
		}
		for _, z := range p.piezas {
			l.paginas[i].piezas = append(l.paginas[i].piezas, piezaComparada{z, palabrasDePieza(z, i, &renglones)})
		}
		l.paginas[i].adornos = palabrasPuestasDe(enRenglones(p.adornos), i, &renglones)
		out = append(out, p.soloTitulos())
	}
	return out
}

func palabrasDePieza(z *piezaDePagina, pagina int, renglones *int) (out []palabraPuesta) {
	if z.tipo == etFigura { // lo escrito en un recuadro, que aún no se ha juntado
		for _, b := range enBloques(z.renglones) {
			out = append(out, palabrasPuestasDe(b.renglones, pagina, renglones)...)
		}
	} else {
		out = palabrasPuestasDe(z.renglones, pagina, renglones)
	}
	for _, h := range z.hijos {
		out = append(out, palabrasDePieza(h, pagina, renglones)...)
	}
	return out
}

// palabrasPuestasDe son las de esos renglones, como se leen. En chino y en japonés, que no llevan
// espacios, cada carácter es una.
func palabrasPuestasDe(rs []*renglonDeTexto, pagina int, renglones *int) []palabraPuesta {
	if len(rs) == 0 {
		return nil
	}
	primero := *renglones
	*renglones += len(rs)
	us, _ := (&bloqueDeTexto{renglones: rs}).unidades()
	donde := make([][][2]float64, len(rs))
	var out []palabraPuesta
	abierta := false
	for _, l := range enSuOrden(rs, us) {
		if strings.TrimSpace(l.texto) == "" || l.letra < 0 {
			abierta = false
			continue
		}
		r, _ := utf8.DecodeRuneInString(l.texto)
		sola := unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana)
		if !abierta || sola {
			out = append(out, palabraPuesta{pagina: pagina, junta: abierta})
		}
		p := &out[len(out)-1]
		p.texto += l.texto
		if donde[l.renglon] == nil {
			donde[l.renglon] = rs[l.renglon].dondeVan()
		}
		p.anadir(primero+l.renglon, rs[l.renglon].cajaEntre(donde[l.renglon][l.letra]))
		abierta = true
		if sola {
			// La que venga detrás es otra, aunque vaya pegada.
			out = append(out, palabraPuesta{pagina: pagina, junta: true})
		}
	}
	out = slices.DeleteFunc(out, func(p palabraPuesta) bool { return p.texto == "" })
	for i := range out {
		out[i].texto = sinFormasDePresentacion(out[i].texto)
	}
	return out
}

func (p *palabraPuesta) anadir(renglon int, caja [4]float64) {
	if n := len(p.partes) - 1; n >= 0 && p.partes[n].renglon == renglon {
		p.partes[n].caja = cajaQueJunta(p.partes[n].caja, caja)
		return
	}
	p.partes = append(p.partes, parteDePalabra{renglon, caja})
}

// dondeVan es de dónde a dónde va cada letra, a lo largo del renglón.
func (r *renglonDeTexto) dondeVan() [][2]float64 {
	out := make([][2]float64, len(r.letras))
	en := r.a
	for i, l := range r.letras {
		out[i] = [2]float64{en, en + l.ancho}
		en += l.ancho + l.tras
	}
	return out
}

func (r *renglonDeTexto) cajaEntre(t [2]float64) [4]float64 {
	x := r.ops[0]
	abajo, arriba := r.dominante.alto()
	return cajaDePuntos(esquinasDelRenglon(x.cx, x.sy, t[0], r.b+abajo, t[1], r.b+arriba))
}

// juntar pone seguidas las palabras de todas sus páginas, sin las de las cabeceras y los pies.
func (l *ladoComparado) juntar(c *cotejo) {
	for i := range l.paginas {
		p := &l.paginas[i]
		p.ini = len(l.palabras)
		for _, z := range p.piezas {
			switch {
			case i >= l.leidas:
			case z.z.tipo == etArtefacto:
				p.adornos = append(p.adornos, z.palabras...)
			default:
				l.palabras = append(l.palabras, z.palabras...)
			}
		}
		p.fin, p.piezas = len(l.palabras), nil
	}
	l.claves = c.clavesDe(l.palabras)
	l.imagenes = slices.DeleteFunc(l.imagenes, func(im imagenComparada) bool { return im.pagina >= l.leidas })
	l.sinTexto = slices.DeleteFunc(l.sinTexto, func(n int) bool { return n > l.leidas })
}

// rePuntosSeguidos son los que llevan a la página en un índice: cuántos hay depende de la letra.
var rePuntosSeguidos = expresion.Perezosa(`[.·…_]{3,}`)

// clavesDe da el mismo número a las palabras que son la misma, aunque una lleve la «fi» en una
// letra y otra en dos.
func (c *cotejo) clavesDe(ps []palabraPuesta) []int32 {
	out := make([]int32, len(ps))
	for i, p := range ps {
		s := rePuntosSeguidos.ReplaceAllLiteralString(comoSeCompara(p.texto), "…")
		n, hay := c.claves[s]
		if !hay {
			n = int32(len(c.claves) & math.MaxInt32)
			c.claves[s] = n
		}
		out[i] = n
	}
	return out
}

func comoSeCompara(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\u00ad' || strings.ContainsRune(anchoCero, r) || unicode.IsSpace(r) {
			return -1
		}
		return r
	}, norm.NFKC.String(s))
}

// --- Qué palabra es cuál, y qué página -----------------------------------------------

func (c *cotejo) texto() {
	iguales := c.paginasIguales()
	c.deA = emparejar(c.a.claves, c.b.claves, iguales...)
	soltarPegas(c.deA, len(c.b.palabras), c.a.letras, c.b.letras)
	for _, t := range iguales { // una página entera no es una casualidad, aunque diga poco
		t.juntar(c.deA)
	}
	c.empezarDondeSeVe()
}

// paginasIguales son los trozos de las páginas que dicen lo mismo de arriba abajo, con su cabecera
// y su pie, si solo hay una así en cada documento: entre muchas que solo cambian de número, dice
// cuál es cuál.
func (c *cotejo) paginasIguales() (iguales []trozoIgual) {
	type vez struct{ pagina, veces int }
	enB := map[string]*vez{}
	for i := range c.b.leidas {
		if s := c.b.loQueDice(i); enB[s] == nil {
			enB[s] = &vez{i, 1}
		} else {
			enB[s].veces++
		}
	}
	enA := map[string]int{}
	for i := range c.a.leidas {
		enA[c.a.loQueDice(i)]++
	}
	var pares [][2]int
	for i := range c.a.leidas {
		s := c.a.loQueDice(i)
		if v := enB[s]; v != nil && v.veces == 1 && enA[s] == 1 {
			pares = append(pares, [2]int{i, v.pagina})
		}
	}
	c.paginasSueltas = pares
	for _, p := range sinCruzarse(pares) {
		if t := c.paginaEntera(p); slices.Equal(c.a.claves[t.a0:t.a1], c.b.claves[t.b0:t.b1]) {
			iguales = append(iguales, trozoIgual{t.a0, t.b0, t.a1 - t.a0})
		}
	}
	return iguales
}

func (c *cotejo) paginaEntera(p [2]int) tramoCambiado {
	x, y := &c.a.paginas[p[0]], &c.b.paginas[p[1]]
	return tramoCambiado{x.ini, x.fin, y.ini, y.fin}
}

func (l *ladoComparado) loQueDice(i int) string {
	p := &l.paginas[i]
	return palabrasSeguidas(l.palabras[p.ini:p.fin]) + "\x00" + palabrasSeguidas(p.adornos)
}

// maxCorrido es cuánto se corre un tramo, como mucho.
const maxCorrido = 2000

// empezarDondeSeVe corre lo que solo está en uno al principio de una página o de un renglón, si
// da lo mismo: entre dos páginas que empiezan igual, la que sobra es una entera y no el final
// de una y el principio de la otra.
func (c *cotejo) empezarDondeSeVe() {
	for _, t := range tramosCambiados(c.deA, len(c.b.palabras)) {
		l, ini, fin := &c.a, t.a0, t.a1
		if t.a0 == t.a1 {
			l, ini, fin = &c.b, t.b0, t.b1
		} else if t.b0 != t.b1 {
			continue
		}
		mejor, vale := 0, l.empieza(ini)
		for n := 1; n <= maxCorrido && ini >= n && c.seguidas(t, n) && l.claves[ini-n] == l.claves[fin-n]; n++ {
			if v := l.empieza(ini - n); v > vale {
				mejor, vale = n, v
			}
		}
		for n := 1; n <= mejor; n++ {
			if l == &c.a {
				c.deA[fin-n], c.deA[ini-n] = c.deA[ini-n], -1
			} else {
				c.deA[t.a0-n] = fin - n
			}
		}
	}
}

// seguidas dice si las n de delante del tramo son las mismas en los dos.
func (c *cotejo) seguidas(t tramoCambiado, n int) bool {
	return t.a0 >= n && c.deA[t.a0-n] == t.b0-n
}

// empieza: 2, si con esa palabra empieza una página; 1, un renglón.
func (l *ladoComparado) empieza(i int) int {
	switch {
	case i == 0 || i == len(l.palabras) || l.palabras[i].pagina != l.palabras[i-1].pagina:
		return 2
	case l.palabras[i].partes[0].renglon != l.palabras[i-1].partes[len(l.palabras[i-1].partes)-1].renglon:
		return 1
	}
	return 0
}

// letras son las que hay en ese tramo de sus palabras.
func (l *ladoComparado) letras(i, j int) int {
	n := 0
	for ; i < j; i++ {
		n += utf8.RuneCountInString(l.palabras[i].texto)
	}
	return n
}

// emparejarPaginas pone cada página al lado de la que más tiene de lo suyo, sin cruzarlas.
func (c *cotejo) emparejarPaginas() {
	comun := map[[2]int]int32{}
	suyasA, suyasB := make([]bool, c.a.leidas), make([]bool, c.b.leidas)
	for i, j := range c.deA {
		if j >= 0 {
			p, q := c.a.palabras[i], c.b.palabras[j]
			comun[[2]int{p.pagina, q.pagina}] += int32(utf8.RuneCountInString(p.texto) & 0xFFFF)
			suyasA[p.pagina], suyasB[q.pagina] = true, true
		}
	}
	for _, p := range c.imagenesUnicas() {
		x, y := c.a.imagenes[p[0]], c.b.imagenes[p[1]]
		comun[[2]int{x.pagina, y.pagina}] += 1 + int32(letrasDeUnaImagen*min(1, x.parte, y.parte))
		suyasA[x.pagina], suyasB[y.pagina] = true, true
	}
	c.a.pareja, c.b.pareja = slices.Repeat([]int{-1}, c.a.leidas), slices.Repeat([]int{-1}, c.b.leidas)
	pares := mejorCamino(c.a.leidas, c.b.leidas, func(i, j int) int32 {
		if c.a.paginas[i].dibujo == c.b.paginas[j].dibujo {
			return comun[[2]int{i, j}] + 1
		}
		return comun[[2]int{i, j}]
	})
	c.filas, c.filaA, c.filaB = nil, make([]int, c.a.leidas), make([]int, c.b.leidas)
	i, j := 0, 0
	for _, p := range append(pares, [2]int{c.a.leidas, c.b.leidas}) {
		for i < p[0] || j < p[1] {
			// Las que no se parecen a ninguna van juntas si hay las mismas en cada lado, o si las
			// dos son una imagen, que no se sabe lo que dicen.
			juntas := i < p[0] && j < p[1] && (p[0]-i == p[1]-j || c.a.esImagen(i) && c.b.esImagen(j))
			f := FilaComparada{}
			if i < p[0] {
				f.A, f.Nueva = i+1, !juntas && !suyasA[i]
			}
			if j < p[1] && (juntas || i >= p[0]) {
				f.B, f.Nueva = j+1, !juntas && !suyasB[j]
			}
			c.fila(f)
			i, j = i+min(f.A, 1), j+min(f.B, 1)
		}
		if i < c.a.leidas && j < c.b.leidas {
			c.fila(FilaComparada{A: i + 1, B: j + 1})
			i, j = i+1, j+1
		}
	}
}

func (l *ladoComparado) esImagen(i int) bool {
	return l.paginas[i].fin-l.paginas[i].ini < pocasPalabras
}

func (c *cotejo) fila(f FilaComparada) {
	if f.A > 0 {
		c.filaA[f.A-1], c.a.pareja[f.A-1] = len(c.filas), f.B-1
	}
	if f.B > 0 {
		c.filaB[f.B-1], c.b.pareja[f.B-1] = len(c.filas), f.A-1
	}
	c.filas = append(c.filas, f)
}

// --- El texto que cambia -------------------------------------------------------------

// tramoCambiado es lo que hay entre dos palabras iguales: unas de a y otras de b.
type tramoCambiado struct{ a0, a1, b0, b1 int }

func tramosCambiados(deA []int, m int) (out []tramoCambiado) {
	i0, j0 := 0, 0
	for i := 0; i <= len(deA); i++ {
		j := m
		if i < len(deA) {
			if j = deA[i]; j < 0 {
				continue
			}
		}
		if i > i0 || j > j0 {
			out = append(out, tramoCambiado{i0, i, j0, j})
		}
		i0, j0 = i+1, j+1
	}
	return out
}

func (c *cotejo) cambiosDeTexto() {
	tramos := tramosCambiados(c.deA, len(c.b.palabras))
	if n := len(tramos); c.leidas > 0 && n > 0 && tramos[n-1].a1 == len(c.a.palabras) && tramos[n-1].b1 == len(c.b.palabras) {
		tramos = tramos[:n-1] // sigue en lo que no se ha leído
	}
	movidos := c.movidos(tramos)
	for _, m := range movidos {
		c.cambioDeTexto(m, "movido")
	}
	for _, t := range tramos {
		for _, t := range sinLoMovido(t, movidos) {
			if c.enOtraPagina(t) {
				c.cambioDeTexto(tramoCambiado{t.a0, t.a1, t.b0, t.b0}, "")
				t.a0 = t.a1
			}
			c.cambioDeTexto(t, "")
		}
	}
}

// sitiosDeLoMismo es en cuántos sitios se busca lo que falta en este.
const sitiosDeLoMismo = 50

// movidos son los trozos largos que están en los dos en otro sitio, y las páginas enteras.
func (c *cotejo) movidos(tramos []tramoCambiado) (out []tramoCambiado) {
	gastadas := map[int]bool{}
	mueve := func(m tramoCambiado) {
		for j := m.b0; j < m.b1; j++ {
			gastadas[j] = true
		}
		out = append(out, m)
	}
	hechas := map[int]int{} // de dónde empieza en a, dónde acaba
	for _, p := range c.paginasSueltas {
		if m := c.paginaEntera(p); cabeEnUno(m, tramos) {
			mueve(m)
			hechas[m.a0] = m.a1
		}
	}
	donde, limite := c.dondeEmpiezan(tramos)
	for _, t := range tramos {
		for i := t.a0; i+palabrasMovidas <= t.a1; i++ {
			if fin := hechas[i]; fin > 0 {
				i = fin - 1
				continue
			}
			mejor := tramoCambiado{}
			for _, j := range donde[primerasPalabras(c.a.claves[i:i+palabrasMovidas])] {
				n := 0
				for i+n < t.a1 && j+n < limite[j] && c.a.claves[i+n] == c.b.claves[j+n] && !gastadas[j+n] {
					n++
				}
				if n >= palabrasMovidas && n > mejor.a1-mejor.a0 {
					mejor = tramoCambiado{i, i + n, j, j + n}
				}
			}
			if mejor.a1 == 0 {
				continue
			}
			mueve(mejor)
			i = mejor.a1 - 1
		}
	}
	return out
}

// cabeEnUno: por los dos lados está entera en algo que cambia.
func cabeEnUno(m tramoCambiado, tramos []tramoCambiado) bool {
	return m.a0 < m.a1 && m.b0 < m.b1 &&
		slices.ContainsFunc(tramos, func(t tramoCambiado) bool { return t.a0 <= m.a0 && m.a1 <= t.a1 }) &&
		slices.ContainsFunc(tramos, func(t tramoCambiado) bool { return t.b0 <= m.b0 && m.b1 <= t.b1 })
}

type primerasPalabras [palabrasMovidas]int32

// dondeEmpiezan son los sitios de b en que se lee cada grupo de palabras, y dónde acaba el tramo
// de cada uno.
func (c *cotejo) dondeEmpiezan(tramos []tramoCambiado) (donde map[primerasPalabras][]int, limite map[int]int) {
	donde, limite = map[primerasPalabras][]int{}, map[int]int{}
	for _, t := range tramos {
		for j := t.b0; j+palabrasMovidas <= t.b1; j++ {
			if k := primerasPalabras(c.b.claves[j : j+palabrasMovidas]); len(donde[k]) < sitiosDeLoMismo {
				donde[k] = append(donde[k], j)
				limite[j] = t.b1
			}
		}
	}
	return donde, limite
}

// enOtraPagina: lo que falta y lo que hay de más van seguidos en el texto, pero no están en
// páginas que vayan juntas: la palabra puesta al final de una no es el cambio de la página
// entera que se ha quitado detrás.
func (c *cotejo) enOtraPagina(t tramoCambiado) bool {
	juntas := map[int]bool{}
	for _, p := range c.a.palabras[t.a0:t.a1] {
		juntas[c.a.pareja[p.pagina]] = true
	}
	return t.a0 < t.a1 && t.b0 < t.b1 &&
		!slices.ContainsFunc(c.b.palabras[t.b0:t.b1], func(p palabraPuesta) bool { return juntas[p.pagina] })
}

// sinLoMovido son los trozos que quedan del tramo al quitarle lo que está en otro sitio.
func sinLoMovido(t tramoCambiado, movidos []tramoCambiado) []tramoCambiado {
	quedan := func(ini, fin int, lado func(m tramoCambiado) (int, int)) (out [][2]int) {
		var fuera [][2]int
		for _, m := range movidos {
			if x, y := lado(m); x >= ini && y <= fin {
				fuera = append(fuera, [2]int{x, y})
			}
		}
		slices.SortFunc(fuera, func(x, y [2]int) int { return cmp.Compare(x[0], y[0]) })
		for _, f := range fuera {
			if f[0] > ini {
				out = append(out, [2]int{ini, f[0]})
			}
			ini = f[1]
		}
		if fin > ini {
			out = append(out, [2]int{ini, fin})
		}
		return out
	}
	as := quedan(t.a0, t.a1, func(m tramoCambiado) (int, int) { return m.a0, m.a1 })
	bs := quedan(t.b0, t.b1, func(m tramoCambiado) (int, int) { return m.b0, m.b1 })
	out := make([]tramoCambiado, 0, max(len(as), len(bs)))
	for k := range max(len(as), len(bs)) {
		x := tramoCambiado{t.a1, t.a1, t.b1, t.b1}
		if k < len(as) {
			x.a0, x.a1 = as[k][0], as[k][1]
		}
		if k < len(bs) {
			x.b0, x.b1 = bs[k][0], bs[k][1]
		}
		out = append(out, x)
	}
	return out
}

func (c *cotejo) cambioDeTexto(t tramoCambiado, hace string) {
	as, bs := c.a.palabras[t.a0:t.a1], c.b.palabras[t.b0:t.b1]
	if hace == "" {
		if diceLoMismo(as, bs) {
			return
		}
		hace = queHace(len(as), len(bs))
	}
	x := CambioComparado{Tipo: "texto", Hace: hace, A: ladoDelCambioDe(as), B: ladoDelCambioDe(bs)}
	if len(as) == 0 {
		x.A.Sitios = c.a.hueco(t.a0)
	}
	if len(bs) == 0 {
		x.B.Sitios = c.b.hueco(t.b0)
	}
	l, i, j := &c.b, t.b0, t.b1
	if len(bs) == 0 {
		l, i, j = &c.a, t.a0, t.a1
	}
	x.Antes = textoDePalabras(l.palabras[max(0, i-palabrasAlLado):i])
	x.Despues = textoDePalabras(l.palabras[j:min(len(l.palabras), j+palabrasAlLado)])
	if len(bs) > 0 {
		x.orden = [2]int{c.filaB[bs[0].pagina], t.b0}
	} else {
		x.orden = [2]int{c.filaA[as[0].pagina], t.b0}
	}
	c.cambios = append(c.cambios, x)
}

func queHace(enA, enB int) string {
	switch {
	case enB == 0:
		return "quitado"
	case enA == 0:
		return "anadido"
	}
	return "cambiado"
}

// diceLoMismo: solo cambia dónde se han puesto los espacios, o el guion que parte una palabra
// al final de un renglón. En un PDF ni unos ni otro son de fiar.
func diceLoMismo(as, bs []palabraPuesta) bool {
	return pelado(as) == pelado(bs)
}

func pelado(ps []palabraPuesta) string {
	var b strings.Builder
	for i, p := range ps {
		s := comoSeCompara(p.texto)
		if i+1 < len(ps) && p.partes[len(p.partes)-1].renglon != ps[i+1].partes[0].renglon {
			s = strings.TrimRight(s, "-‐")
		}
		b.WriteString(rePuntosSeguidos.ReplaceAllLiteralString(s, ""))
	}
	return b.String()
}

func textoDePalabras(ps []palabraPuesta) string {
	sinLetra := func(p palabraPuesta) bool { return strings.Trim(p.texto, letraIlegible) == "" }
	if leidas := slices.DeleteFunc(slices.Clone(ps), sinLetra); len(leidas) > 0 {
		ps = leidas
	}
	dice := strings.ReplaceAll(palabrasSeguidas(ps), letraIlegible, string(unicode.ReplacementChar))
	return Excerpt(dice, letrasDeUnCambio)
}

func palabrasSeguidas(ps []palabraPuesta) string {
	var b strings.Builder
	for i, p := range ps {
		if i > 0 && !p.junta {
			b.WriteByte(' ')
		}
		b.WriteString(p.texto)
	}
	return b.String()
}

func ladoDelCambioDe(ps []palabraPuesta) LadoDelCambio {
	x := LadoDelCambio{Texto: textoDePalabras(ps)}
	ultimo := -1
	for _, p := range ps {
		if n := len(x.Sitios); n == 0 || x.Sitios[n-1].Pagina != p.pagina+1 {
			x.Sitios = append(x.Sitios, SitioDelCambio{Pagina: p.pagina + 1})
			ultimo = -1
		}
		s := &x.Sitios[len(x.Sitios)-1]
		for _, t := range p.partes {
			if n := len(s.Zonas) - 1; t.renglon == ultimo && n >= 0 {
				s.Zonas[n] = enCentesimas(cajaQueJunta(s.Zonas[n], t.caja))
				continue
			}
			ultimo = t.renglon
			s.Zonas = append(s.Zonas, enCentesimas(t.caja))
		}
	}
	return x
}

// hueco es dónde iría lo que se pusiera delante de la palabra i: detrás de la anterior, o
// delante de ella si es la primera.
func (l *ladoComparado) hueco(i int) []SitioDelCambio {
	if len(l.palabras) == 0 {
		return nil
	}
	p, x := l.palabras[max(0, i-1)], 2
	parte := p.partes[len(p.partes)-1]
	if i == 0 {
		parte, x = p.partes[0], 0
	}
	c := parte.caja
	return []SitioDelCambio{{Pagina: p.pagina + 1, Zonas: [][4]float64{enCentesimas([4]float64{c[x], c[1], c[x], c[3]})}}}
}

// --- Cabeceras y pies ------------------------------------------------------------------

// cambiosDeAdornos compara los de cada dos páginas que van juntas. El mismo cambio en varias se
// dice una vez, con todos sus sitios.
func (c *cotejo) cambiosDeAdornos() {
	yaDichos := map[[2]string]int{}
	for i, j := range c.a.pareja {
		if j < 0 {
			continue
		}
		as, bs := c.a.paginas[i].adornos, c.b.paginas[j].adornos
		deA := emparejar(c.clavesDe(as), c.clavesDe(bs))
		for _, t := range tramosCambiados(deA, len(bs)) {
			x, y := as[t.a0:t.a1], bs[t.b0:t.b1]
			if diceLoMismo(x, y) || c.esLaPagina(x, y) {
				continue
			}
			cambio := CambioComparado{Tipo: "texto", Hace: queHace(len(x), len(y)), Adorno: true, A: ladoDelCambioDe(x), B: ladoDelCambioDe(y), orden: [2]int{c.filaA[i], math.MaxInt}}
			dice := [2]string{cambio.A.Texto, cambio.B.Texto}
			if k, ya := yaDichos[dice]; ya {
				c.cambios[k].A.Sitios = append(c.cambios[k].A.Sitios, cambio.A.Sitios...)
				c.cambios[k].B.Sitios = append(c.cambios[k].B.Sitios, cambio.B.Sitios...)
				continue
			}
			yaDichos[dice] = len(c.cambios)
			c.cambios = append(c.cambios, cambio)
		}
	}
}

// esLaPagina: lo que cambia es el número de la página o el total, porque hay más o menos.
func (c *cotejo) esLaPagina(as, bs []palabraPuesta) bool {
	if len(as) != len(bs) {
		return false
	}
	for i := range as {
		x, okA := cifrasDe(as[i].texto)
		y, okB := cifrasDe(bs[i].texto)
		corrida := y-x == bs[i].pagina-as[i].pagina
		total := x == c.a.d.NumPaginas() && y == c.b.d.NumPaginas()
		if as[i].texto != bs[i].texto && (!okA || !okB || !corrida && !total) {
			return false
		}
	}
	return true
}

// cifrasDe es el número que hay en una palabra que no es más que eso: «12», «-12-», «12/30» no.
func cifrasDe(s string) (n int, ok bool) {
	for _, r := range strings.Trim(s, "-–—.,()[]") {
		if r < '0' || r > '9' || n > math.MaxInt32/10 {
			return 0, false
		}
		n, ok = 10*n+int(r-'0'), true
	}
	return n, ok
}

// --- Acabar ------------------------------------------------------------------------------

func (c *cotejo) acabar() *ComparacionLado {
	slices.SortStableFunc(c.cambios, func(x, y CambioComparado) int {
		return cmp.Or(cmp.Compare(x.orden[0], y.orden[0]), cmp.Compare(x.orden[1], y.orden[1]))
	})
	out := &ComparacionLado{
		PaginasA: c.a.d.NumPaginas(), PaginasB: c.b.d.NumPaginas(), Leidas: c.leidas,
		Filas: c.filas, Cambios: c.cambios, SinTextoA: c.a.sinTexto, SinTextoB: c.b.sinTexto, SinDibujos: c.sinMirar,
	}
	for _, x := range c.cambios {
		en := map[int]bool{} // donde solo iría, no cuenta
		if x.Hace != "anadido" {
			for _, s := range x.A.Sitios {
				en[c.filaA[s.Pagina-1]] = true
			}
		}
		if x.Hace != "quitado" {
			for _, s := range x.B.Sitios {
				en[c.filaB[s.Pagina-1]] = true
			}
		}
		for f := range en {
			out.Filas[f].Cambios++
		}
	}
	if len(out.Cambios) > maxCambios {
		out.Cambios, out.HayMas = out.Cambios[:maxCambios], true
	}
	if out.Cambios == nil {
		out.Cambios = []CambioComparado{}
	}
	sola := func(f FilaComparada) bool { return f.A == 0 || f.B == 0 }
	out.Iguales = len(out.Cambios) == 0 && c.leidas == 0 && c.sinMirar == 0 && !slices.ContainsFunc(out.Filas, sola)
	return out
}
