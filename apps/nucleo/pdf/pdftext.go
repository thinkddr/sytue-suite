// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Extracción de texto de un PDF ya abierto por `pdfread.go`.
//
// El texto sale del MISMO intérprete que pinta la página (`pdfrender.go`), en
// modo recolección: las fuentes compuestas, /ToUnicode, /Differences, el texto
// dentro de un XObject de formulario, la `cm` y el /ActualText se resuelven
// igual que al dibujar. Hasta 2026-10 había aquí un segundo intérprete que leía
// los bytes de cada cadena como si fueran WinAnsi: en un PDF con fuente CID —el
// BOE, los impresos de la AEAT, casi todo lo que sale de Word con una fuente no
// latina— devolvía los códigos de glifo en crudo, y buscar no encontraba nada
// (medido con scripts/certipdf-compat: un 4 % de las palabras de un BOE).
package pdf

import (
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// PDFFragmento es un trozo de texto con el punto donde empieza, en el sistema de
// coordenadas del PDF: origen abajo-izquierda y unidades de 1/72 de pulgada.
//
//nolint:revive // Preserve the existing public PDF model used by backend compatibility aliases.
type PDFFragmento struct {
	Texto  string
	X, Y   float64
	Tamano float64
	// izquierda: sus glifos avanzan hacia la izquierda (matriz volteada o un
	// espaciado negativo que los hace retroceder), así que el orden de la
	// cadena ya es el de lectura de una escritura RTL.
	izquierda bool
}

// TextoDePagina extrae los fragmentos de texto de la página i (0-based): lo que
// se ve en ella, también lo que pintan las apariencias de sus anotaciones —el
// valor de un campo de formulario, un sello, un texto libre—, que es lo que
// saca cualquier lector (Poppler incluido) y lo que alguien espera encontrar
// al buscar. Un formulario relleno daba antes una página sin texto.
func (d *PDFDoc) TextoDePagina(i int) ([]PDFFragmento, error) {
	return d.textoDePagina(i, true)
}

// TextoDelContenido es el texto del flujo de la página, sin las anotaciones:
// lo que no cambia al rellenar o firmar (comprobar que un firmado es el mismo
// documento) y lo que dice si una página escaneada tiene ya su capa de texto.
func (d *PDFDoc) TextoDelContenido(i int) (string, error) {
	frags, err := d.textoDePagina(i, false)
	if err != nil {
		return "", err
	}
	return juntarFragmentos(frags), nil
}

func (d *PDFDoc) textoDePagina(i int, conAnotaciones bool) ([]PDFFragmento, error) {
	p, err := d.Pagina(i)
	if err != nil {
		return nil, err
	}
	l := &lienzo{fuentes: map[string]*fuentePDF{}, texto: &recolectorTexto{}}
	if err := d.recorrerTexto(p, l, conAnotaciones); err != nil {
		return nil, err
	}
	for k := range l.texto.frags {
		t := l.texto.frags[k].Texto
		if !l.texto.frags[k].izquierda {
			t = ordenLogico(t)
		}
		l.texto.frags[k].Texto = sinFormasDePresentacion(t)
	}
	return l.texto.frags, nil
}

// recorrerTexto pasa el intérprete por la página sin pintarla, con lo que `l` traiga para
// recoger su texto, en coordenadas del PDF y no en las del SVG.
func (d *PDFDoc) recorrerTexto(p PDFPagina, l *lienzo, conAnotaciones bool) error {
	// El texto se lee como se pinta: un flujo de /Contents que no se puede
	// decodificar se salta y se lee el resto (contenidoParaPintar).
	contenido, err := d.contenidoParaPintar(p)
	if err != nil {
		return err
	}
	// Sin SVG (soloRaster sin rasterizador) y sin decodificar imágenes
	// (recolectando): solo se quiere el texto.
	l.d, l.soloRaster, l.recolectando = d, true, true
	recursos, _ := d.resolver(p.dict["Resources"]).(pdfDict)
	l.ejecutar(contenido, recursos, estadoInicial(identidad))
	if conAnotaciones {
		l.anotacionesDePagina(p, identidad)
	}
	return nil
}

// sinFormasDePresentacion pasa a letras las ligaduras latinas («ﬁ», «ﬀ»,
// «ﬃ»…) y las formas de presentación hebreas y árabes, como PDFium al extraer
// el texto: «oﬁcina» no casaba con «oficina» al buscarla, ni «ﻣﺮﺣﺒﺎ» con
// «مرحبا». Va después de ordenLogico, que se guía por esas formas, y así la
// lam-alef «ﻻ» sale «لا» ya en orden de lectura. Lo demás de compatibilidad se
// queda como en PDFium: el ancho completo, «①», «½», las ligaduras armenias y
// el signo «﬩» (U+FB29), que no es una letra hebrea.
func sinFormasDePresentacion(s string) string {
	if !strings.ContainsFunc(s, esFormaDePresentacion) {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case esPresentacionArabe(r):
			b.WriteString(letrasDePresentacion(r))
		case esFormaDePresentacion(r):
			b.WriteString(norm.NFKC.String(string(r)))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// esFormaDePresentacion: una ligadura latina (U+FB00–FB06) o una forma de
// presentación hebrea (U+FB1D–FB4F, salvo U+FB29) o árabe.
func esFormaDePresentacion(r rune) bool {
	return (r >= 0xFB00 && r <= 0xFB06) || (r >= 0xFB1D && r <= 0xFB4F && r != 0xFB29) || esPresentacionArabe(r)
}

// ordenLogico pasa a orden de lectura un fragmento con árabe o hebreo. Si sus
// glifos avanzan hacia la derecha (lo normal), su orden es el VISUAL: una
// palabra árabe sale al revés («ةيبرعلا» por «العربية») y buscarla no la encuentra.
// Medido en el corpus: nueve ficheros con escritura de derecha a izquierda.
//
// Se parte en tramos: los de derecha a izquierda (letras RTL y lo neutro entre
// ellas) se invierten, los de izquierda a derecha (latín y cifras) se quedan
// como están, y si manda la escritura RTL se invierte además el orden de los
// tramos. Los paréntesis de un tramo invertido se cambian por su pareja, y cada
// letra viaja con sus marcas (niqqud, harakat) detrás, como las pone HarfBuzz en
// orden visual: invertir runa a runa dejaba la marca delante de otra letra. Es su
// propia inversa, así que también pasa de orden lógico a visual (la edición).
//
// ponytail: no es el algoritmo bidi completo (UAX #9: niveles anidados,
// marcas explícitas); basta para línea a línea, que es lo que trae un PDF.
func ordenLogico(s string) string {
	rs := []rune(s)
	orden, espejada := ordenBidi(rs)
	if orden == nil {
		return s
	}
	var b strings.Builder
	for _, i := range orden {
		r := rs[i]
		if par, ok := espejo[r]; ok && espejada[i] {
			r = par
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ordenBidi es ordenLogico sobre unidades cualesquiera, cada una con la runa que
// dice su clase (una letra con sus marcas, la lam-alef de un glifo…): el orden en
// que van (unidades[orden[k]] es la k-ésima) y cuáles caen en un tramo invertido,
// que es donde un paréntesis se cambia por su pareja. Sin nada de derecha a
// izquierda, orden es nil: se quedan como están.
func ordenBidi(clases []rune) (orden []int, espejada []bool) {
	rtl, ltr := direcciones(clases)
	if rtl == 0 {
		return nil, nil
	}
	tramos := tramosBidi(clases)
	if rtl >= ltr {
		slices.Reverse(tramos)
	}
	orden = make([]int, 0, len(clases))
	espejada = make([]bool, len(clases))
	for _, t := range tramos {
		if !t.rtl {
			for i := t.ini; i < t.fin; i++ {
				orden = append(orden, i)
			}
			continue
		}
		for fin := t.fin; fin > t.ini; {
			ini := fin - 1
			for ini > t.ini && esMarca(clases[ini]) {
				ini--
			}
			espejada[ini] = true
			for i := ini; i < fin; i++ {
				orden = append(orden, i)
			}
			fin = ini
		}
	}
	return orden, espejada
}

// direcciones cuenta las letras de derecha a izquierda y las demás.
func direcciones(rs []rune) (rtl, ltr int) {
	for _, r := range rs {
		switch {
		case esRTL(r):
			rtl++
		case unicode.IsLetter(r):
			ltr++
		}
	}
	return rtl, ltr
}

// mandaRTL: el texto es de derecha a izquierda, con letras de esas escrituras y al
// menos tantas como de las demás (el mismo criterio que ordenBidi).
func mandaRTL(s string) bool {
	rtl, ltr := direcciones([]rune(s))
	return rtl > 0 && rtl >= ltr
}

// esMarca: un signo que va encima o debajo de la letra anterior. También las
// ligaduras de shadda con otra haraka (U+FC5E–FC63), que Unicode da como letras de
// presentación pero una fuente pinta sobre la letra, como la shadda.
func esMarca(r rune) bool {
	return unicode.In(r, unicode.Mn, unicode.Me) || (r >= 0xFC5E && r <= 0xFC63)
}

// tramoBidi son las unidades [ini, fin) de una misma dirección.
type tramoBidi struct {
	ini, fin int
	rtl      bool
}

// fuerteLTR: letra o cifra que no es de escritura RTL.
func fuerteLTR(r rune) bool { return !esRTL(r) && (unicode.IsLetter(r) || unicode.IsDigit(r)) }

// tramosBidi parte en tramos: cada carácter fuerte abre o continúa el suyo, y lo
// neutro va con lo RTL salvo entre dos fuertes LTR.
func tramosBidi(rs []rune) []tramoBidi {
	var tramos []tramoBidi
	for i := 0; i < len(rs); {
		j := i
		if fuerteLTR(rs[i]) {
			// Hasta el último fuerte LTR antes del siguiente RTL.
			fin := i
			for ; j < len(rs) && !esRTL(rs[j]); j++ {
				if fuerteLTR(rs[j]) {
					fin = j
				}
			}
			j = fin + 1
			tramos = append(tramos, tramoBidi{i, j, false})
		} else {
			for j < len(rs) && !fuerteLTR(rs[j]) {
				j++
			}
			tramos = append(tramos, tramoBidi{i, j, true})
		}
		i = j
	}
	return tramos
}

var espejo = map[rune]rune{'(': ')', ')': '(', '[': ']', ']': '[', '{': '}', '}': '{', '<': '>', '>': '<', '«': '»', '»': '«'}

// textoDeGlifo es el texto de un glifo en el orden en que se pinta. Una ligadura de
// una escritura de derecha a izquierda junta varias letras en un glifo (la lam-alef
// árabe, «لا»), y su /ToUnicode las da en orden de lectura; en una cadena que avanza
// hacia la derecha, que va en orden visual, van al revés. Sin darles la vuelta aquí,
// ordenLogico invertía la línea y también el interior del glifo, y salía «ال», como
// en pdftotext. Las marcas combinantes (niqqud, harakat) viajan siempre detrás de su
// letra base, igual que en ordenBidi.
func textoDeGlifo(t string, haciaLaDerecha bool) string {
	if !haciaLaDerecha || utf8.RuneCountInString(t) < 2 || !strings.ContainsFunc(t, esRTL) {
		return t
	}
	rs := []rune(t)
	out := make([]rune, 0, len(rs))
	for fin := len(rs); fin > 0; {
		ini := fin - 1
		for ini > 0 && esMarca(rs[ini]) {
			ini--
		}
		out = append(out, rs[ini:fin]...)
		fin = ini
	}
	return string(out)
}

// esRTL: letra de escritura de derecha a izquierda. Las cifras arábigo-índicas
// son del bloque árabe pero se escriben de izquierda a derecha.
func esRTL(r rune) bool {
	return !unicode.IsDigit(r) && unicode.In(r, unicode.Arabic, unicode.Hebrew, unicode.Syriac, unicode.Thaana, unicode.Nko)
}

// TextoPlano devuelve el texto de la página como una cadena, juntando en la
// misma línea los fragmentos que comparten altura. Es lo que consume la
// búsqueda: sin esta agrupación, «hola mundo» partido en dos operadores Tj no
// casaría con la consulta.
func (d *PDFDoc) TextoPlano(i int) (string, error) {
	frags, err := d.TextoDePagina(i)
	if err != nil {
		return "", err
	}
	return juntarFragmentos(frags), nil
}

// juntarFragmentos pone en la misma línea los fragmentos que comparten altura.
func juntarFragmentos(frags []PDFFragmento) string {
	var sb strings.Builder
	yAnterior := 0.0
	primero := true
	for _, f := range frags {
		if f.Texto == "" {
			continue
		}
		if !primero {
			// Medio punto de tolerancia: la misma línea puede tener saltos
			// mínimos por ajustes de línea base (subíndices, cambios de fuente).
			if dif := f.Y - yAnterior; dif > 0.5 || dif < -0.5 {
				sb.WriteByte('\n')
			} else if !strings.HasSuffix(sb.String(), " ") {
				sb.WriteByte(' ')
			}
		}
		sb.WriteString(f.Texto)
		yAnterior = f.Y
		primero = false
	}
	return sb.String()
}

// recolectorTexto junta lo que el intérprete muestra en fragmentos.
//
// Un fragmento sigue mientras la cadena siguiente empieza en la MISMA línea y
// cerca de donde acabó la anterior. Hace falta porque los generadores trocean:
// un TJ con kerning parte cada palabra en varias cadenas, y Word o Chrome pintan
// a veces cada palabra —o cada letra— con su propio Tj. El buscador de la web
// busca DENTRO de cada fragmento, así que sin juntarlas «contrato» partido en
// «con» y «trato» no se encontraría.
type recolectorTexto struct {
	frags []PDFFragmento
	// Donde acabó la última cadena (espacio de usuario), la dirección de su
	// línea base y el tamaño de su letra.
	finX, finY, dirX, dirY, tam float64
	// aprieta es lo que el espaciado negativo de la última letra (Tc) echa atrás a la que
	// venga: el hueco de un TJ que solo lo deshace no separa palabras.
	aprieta float64
	// Posición y longitud en bytes de la última marca de avance cero (para los
	// generadores como FOP que emiten el diacrítico antes de su consonante base).
	marcaX, marcaY float64
	marcaLen       int
	// sitios es dónde cae cada fragmento, y solo se llena con conSitios: lo pide la capa
	// que se selecciona en el visor (pdfsvgseleccion.go).
	conSitios bool
	sitios    []sitioDeFragmento
	// puestas es dónde empieza cada cadena que ya salió, por lo que dice.
	puestas map[string][]ptPDF
}

// Umbrales en ems del tamaño de la letra. Un hueco de más de 0,15 em entre dos
// cadenas es un espacio entre palabras (el kerning no llega a 0,1); a partir de
// 3 em es otra columna, y a medio em de la línea base, otra línea.
const (
	emEspacio          = 0.15
	emEspacioFragmento = 0.10
	emOtraColumna      = 3.0
	emOtraLinea        = 0.5
	// emRepetida es lo más que se aparta la sombra de un texto, o su segunda pasada.
	emRepetida = 0.12
	// maxPuestas son los sitios que se recuerdan de una misma cadena.
	maxPuestas = 4096
)

// avX y avY son el desplazamiento de la cadena en el espacio de texto: avY solo
// en escritura vertical, donde la línea corre hacia abajo.
func (r *recolectorTexto) anadir(e *ejecucion, glifos []glifo, avX, avY float64) {
	escala := matriz{e.estado.escalaH, 0, 0, 1, 0, e.estado.subida}
	ini := escala.por(e.tm).por(e.estado.ctm)
	if sinEjeXNiTrazo(e, ini) {
		return
	}
	seguida := e.marcaYaEmitida()
	var cortes []int
	if r.conSitios {
		cortes = make([]int, len(glifos))
	}
	crudo := textoConHuecos(e, glifos, avX >= 0, cortes)
	tam := math.Abs(e.estado.tamano) * math.Hypot(ini[2], ini[3])
	if r.repetida(crudo, ini, tam) {
		return
	}
	texto := e.textoDeLaMarca(crudo)
	fin := escala.por(matriz{1, 0, 0, 1, avX, avY}.por(e.tm)).por(e.estado.ctm)
	if texto == "" {
		// El texto de la marca ya está en el último fragmento, pero sus
		// glifos siguen ocupando sitio: sin correr el final, la sílaba
		// siguiente lo vería lejos y metería un espacio en mitad de la palabra.
		if seguida && len(r.frags) > 0 {
			r.finX, r.finY = fin[4], fin[5]
			r.alargarSitio(fin)
		}
		return
	}
	vertical := avY != 0 || (e.estado.fuente != nil && e.estado.fuente.vertical)
	if !vertical {
		// Una letra más ancha que alta cuenta por lo que avanza.
		tam = max(tam, math.Hypot(fin[4]-ini[4], fin[5]-ini[5])/float64(max(1, len(glifos))))
	}
	dx, dy := rumboDe(ini, avX < 0, vertical)

	var trozos []trozoDeTexto
	if r.conSitios {
		trozos = e.trozosDeCadena(ini, glifos, crudo, cortes)
	}
	unida := len(r.frags) > 0 && r.tam > 0 && r.unirAlUltimo(texto, ini, fin, avX, avY, math.Max(r.tam, tam), trozos)
	r.aprieta = 0
	if !vertical && avX >= 0 {
		r.aprieta = min(0, e.estado.espCar) * math.Hypot(ini[0], ini[1])
	}
	if unida {
		return
	}
	izquierda := !vertical && haciaLaIzquierda(ini, dx, dy, e.estado.tamano)
	r.frags = append(r.frags, PDFFragmento{Texto: texto, X: ini[4], Y: ini[5], Tamano: tam, izquierda: izquierda})
	if r.conSitios {
		r.sitios = append(r.sitios, sitioNuevo(ini, dx, dy, e.estado.tamano, vertical))
		r.apuntarSitio(trozos, 0, 0)
	}
	r.finX, r.finY, r.dirX, r.dirY, r.tam = fin[4], fin[5], dx, dy, tam
	r.marcaX, r.marcaY, r.marcaLen = ini[4], ini[5], 0
	if avX == 0 && avY == 0 {
		r.marcaLen = len(texto)
	}
}

// repetida dice si la cadena vuelve a pintar otra casi en el mismo sitio: la sombra o la falsa
// negrita de un texto, que se lee una vez, como en PDFium.
func (r *recolectorTexto) repetida(texto string, ini matriz, tam float64) bool {
	if strings.TrimSpace(texto) == "" {
		return false
	}
	for _, q := range r.puestas[texto] {
		if math.Abs(q.x-ini[4]) < emRepetida*tam && math.Abs(q.y-ini[5]) < emRepetida*tam {
			return true
		}
	}
	if r.puestas == nil {
		r.puestas = map[string][]ptPDF{}
	}
	if ps := r.puestas[texto]; len(ps) < maxPuestas {
		r.puestas[texto] = append(ps, ptPDF{ini[4], ini[5]})
	}
	return false
}

// haciaLaIzquierda dice si un texto se escribe de derecha a izquierda. Boca abajo también avanza
// hacia la izquierda de la página, pero no hacia la suya.
func haciaLaIzquierda(ini matriz, dx, dy, tamano float64) bool {
	return dx < 0 && (dx*ini[3]-dy*ini[2])*tamano < 0
}

// rumboDe es hacia dónde avanza la línea en la página, como vector unidad.
func rumboDe(ini matriz, atras, vertical bool) (dx, dy float64) {
	dx, dy = ini[0], ini[1]
	if vertical {
		dx, dy = -ini[2], -ini[3] // la línea baja por el eje y del texto
	} else if atras {
		dx, dy = -dx, -dy
	}
	if n := math.Hypot(dx, dy); n > 0 {
		return dx / n, dy / n
	}
	return 1, 0
}

// sinEjeXNiTrazo dice si el texto no se extrae por no tener eje x —tamaño 0,
// «0 Tz» o una matriz que lo anula—: no tiene anchura ni se ve, y PDFium no lo
// extrae, tampoco en vertical; con altura 0 sí, y trazado, también. Un espacio
// así en mitad de «BUTTON», con su TD llevado a x = 0 por la matriz, lo partía
// en «BUTTO  N» (`AcroForm_TEST.pdf` de pdfminer.six).
func sinEjeXNiTrazo(e *ejecucion, ini matriz) bool {
	return (e.estado.tamano == 0 || (ini[0] == 0 && ini[1] == 0)) && !trazoConGrosor(e)
}

// trazoConGrosor dice si el modo de texto traza el contorno (Tr 1, 2, 5 y 6)
// con un grosor de más de 0,01 en el espacio de usuario, sea cual sea la
// matriz. Así PDFium extrae el texto sin eje x: lo que se traza ocupa sitio
// aunque el glifo no lo ocupe (medido con pypdfium2; con «0.01 w», no). Es lo
// que hace NegativeFontSize.pdf de pdf-differences con su «Times-Roman zero
// font size via Tf operator» trazada, que PDFium extrae y aquí no salía; la
// de Helvetica, rellena, no sale en ninguno.
func trazoConGrosor(e *ejecucion) bool {
	switch e.estado.modoRender {
	case 1, 2, 5, 6:
		return math.Abs(e.estado.grosor) > 0.01
	}
	return false
}

func (r *recolectorTexto) unirAlUltimo(texto string, ini, fin matriz, avX, avY, em float64, trozos []trozoDeTexto) bool {
	hx, hy := ini[4]-r.finX, ini[5]-r.finY
	a := hx*r.dirX + hy*r.dirY  // a lo largo de la línea
	p := -hx*r.dirY + hy*r.dirX // de una línea a otra
	if math.Abs(p) >= emOtraLinea*em || a <= -em || a >= emOtraColumna*em {
		return false
	}
	ult := &r.frags[len(r.frags)-1]
	if avX == 0 && avY == 0 {
		ult.Texto += texto
		if r.marcaLen > 0 && math.Hypot(ini[4]-r.marcaX, ini[5]-r.marcaY) < 0.2*em {
			r.marcaLen += len(texto)
		} else {
			r.marcaX, r.marcaY, r.marcaLen = ini[4], ini[5], len(texto)
		}
		return true
	}
	if r.marcaLen > 0 && r.marcaLen <= len(ult.Texto) &&
		(ini[4]-r.marcaX)*r.dirX+(ini[5]-r.marcaY)*r.dirY < -0.1*em {
		_, nRuna := utf8.DecodeRuneInString(texto)
		corte := len(ult.Texto) - r.marcaLen
		ult.Texto = ult.Texto[:corte] + texto[:nRuna] + ult.Texto[corte:] + texto[nRuna:]
		r.apuntarSitio(trozos, corte, r.marcaLen)
	} else {
		umbralEsp := emEspacioFragmento
		if avX < 0 {
			umbralEsp = emOtraLinea
		}
		if a+r.aprieta > umbralEsp*em && !strings.HasSuffix(ult.Texto, " ") && !strings.HasPrefix(texto, " ") {
			ult.Texto += " "
		}
		r.apuntarSitio(trozos, len(ult.Texto), 0)
		ult.Texto += texto
	}
	r.marcaLen = 0
	r.finX, r.finY = fin[4], fin[5]
	return true
}

// textoConHuecos junta los glifos de una cadena y pone un espacio donde el
// espaciado entre letras (Tc) o el de palabra (Tw) abre un hueco de palabra
// DENTRO de la cadena: un rótulo que separa «PARTS» de «SOLUTION» con Tc sobre
// una sola «(SS) Tj» no tiene otro sitio donde decirlo.
//
// haciaLaDerecha dice que los glifos avanzan hacia la derecha, que es lo normal:
// entonces la cadena va en orden visual (textoDeGlifo). En `cortes`,
// si lo hay, deja en qué byte empieza cada glifo.
func textoConHuecos(e *ejecucion, glifos []glifo, haciaLaDerecha bool, cortes []int) string {
	var sb strings.Builder
	tam := math.Abs(e.estado.tamano)
	for i, g := range glifos {
		if cortes != nil {
			cortes[i] = sb.Len()
		}
		sb.WriteString(textoDeGlifo(g.texto, haciaLaDerecha))
		if i+1 == len(glifos) || tam == 0 {
			continue
		}
		hueco := e.estado.espCar
		if g.esEspacioSimple {
			hueco += e.estado.espPal
		}
		if g.alto != 0 {
			hueco = -hueco // en vertical, Tc negativo es el que separa
		}
		if hueco > emEspacio*tam && !strings.HasSuffix(g.texto, " ") && !strings.HasPrefix(glifos[i+1].texto, " ") &&
			!sinEspaciosEntrePalabras(g.texto) && !sinEspaciosEntrePalabras(glifos[i+1].texto) {
			sb.WriteByte(' ')
		}
	}
	return sb.String()
}

// sinEspaciosEntrePalabras dice si el texto es de una escritura que no separa
// palabras con espacios (chino, japonés, coreano): ahí el espaciado entre letras
// es solo espaciado, como el «中文姓名» de pdf.js issue19182.
func sinEspaciosEntrePalabras(t string) bool {
	r, _ := utf8.DecodeRuneInString(t)
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
}

// operador lee una palabra de operador («Tj», «BT», «T*», «'», «"»).
func (lx *pdfLexer) operador() string {
	inicio := lx.pos
	for lx.pos < len(lx.buf) {
		c := lx.buf[lx.pos]
		if esEspacioPDF(c) || esDelimitadorPDF(c) {
			break
		}
		lx.pos++
	}
	if lx.pos == inicio {
		// ' y " son operadores de un solo carácter y además delimitadores para el
		// bucle de arriba; sin este caso se quedaría girando sobre ellos.
		if c := lx.byteActual(); c == '\'' || c == '"' {
			lx.pos++
			return string(c)
		}
		return ""
	}
	return string(lx.buf[inicio:lx.pos])
}

// winAnsiEspecial son los códigos 0x80-0x9F, donde WinAnsi (CP1252) se separa de
// Latin-1: ahí viven las comillas tipográficas y la raya. Es la codificación de las
// FUENTES; las cadenas de texto del documento van en PDFDocEncoding, que las tiene
// en otro orden (pdfcadenatexto.go).
var winAnsiEspecial = map[byte]rune{
	0x80: '€', 0x82: '‚', 0x83: 'ƒ', 0x84: '„', 0x85: '…', 0x86: '†', 0x87: '‡',
	0x88: 'ˆ', 0x89: '‰', 0x8A: 'Š', 0x8B: '‹', 0x8C: 'Œ', 0x8E: 'Ž',
	0x91: '‘', 0x92: '’', 0x93: '“', 0x94: '”', 0x95: '•', 0x96: '–', 0x97: '—',
	0x98: '˜', 0x99: '™', 0x9A: 'š', 0x9B: '›', 0x9C: 'œ', 0x9E: 'ž', 0x9F: 'Ÿ',
}

// vinetasWinAnsi son los seis códigos que WinAnsi deja sin asignar por encima
// de 040 octal. La norma los manda a la viñeta (ISO 32000-1, anexo D: «all
// unused codes greater than 40 map to the bullet character») y así los pintan
// y los extraen PDFium y Poppler: la tabla de caracteres de TCPDF los dibujaba
// en blanco. Van aparte de winAnsiEspecial para que el código de «•» al
// escribir siga siendo 0x95, el único asignado. Y solo con /WinAnsiEncoding
// declarada: una fuente sin /Encoding no es WinAnsi.
var vinetasWinAnsi = [...]byte{0x7F, 0x81, 0x8D, 0x8F, 0x90, 0x9D}

// textoWinAnsi es el texto de un código de una fuente simple de la que no se sabe
// más: WinAnsi, que fuera de 0x80-0x9F coincide con Latin-1.
func textoWinAnsi(c byte) string {
	return textosWinAnsi[c]
}

// textosWinAnsi es textoWinAnsi de los 256 códigos, ya escrito: se consulta
// en cada letra que se pinta, y un mapa y una cadena nueva por letra eran una
// octava parte del tiempo de un campo de texto largo.
var textosWinAnsi = func() (t [256]string) {
	for c := range t {
		r, ok := winAnsiEspecial[byte(c)]
		if !ok {
			r = rune(c)
		}
		t[c] = string(r)
	}
	return t
}()
