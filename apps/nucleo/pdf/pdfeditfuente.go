// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Editar texto con letras que la fuente del documento no tiene.
//
// Casi todo PDF incrusta sus fuentes en SUBCONJUNTO: solo los glifos que el
// documento usaba. Escribir «$» donde la fuente nunca tuvo un dólar no dibuja
// nada, y hasta ahora la edición se negaba («la fuente de ese texto no tiene la
// letra «$»»). Lo que hace un editor de escritorio, y lo que se hace aquí, va en
// este orden:
//
//  1. AMPLIAR la fuente del documento cuando su programa sí trae el glifo y lo
//     que falta es declararlo: una compuesta Identity-H cuya /ToUnicode solo
//     nombra los glifos usados, o una simple cuyo /Widths deja a cero un código
//     que su programa sí dibuja. No se toca la fuente original —otras páginas y
//     otros textos la usan con sus anchuras de siempre—: se escribe una COPIA
//     de su diccionario, con el mismo programa por referencia, que añade esas
//     anchuras y esas letras. El texto nuevo sale con su tipografía.
//  2. SUSTITUIR por Liberation Sans (pdffuente, SIL OFL 1.1, la misma que usan
//     las apariencias de los campos y las anotaciones), o por Liberation Serif si
//     la original es de remate, lo que el programa no tiene, incrustada en
//     subconjunto con su /ToUnicode, al mismo tamaño y en la misma línea, con el
//     estilo de la original (negrita, cursiva). Se
//     sustituyen SOLO las letras que faltan: el resto del texto conserva la letra
//     del documento, que es lo que se ve alrededor. Si faltan más de la mitad, la
//     mezcla parecería un anónimo de recortes y se escribe la frase entera con la
//     de sustitución.
//  3. NEGARSE, con el motivo, cuando sustituir dibujaría algo incorrecto: las
//     escrituras cuyas letras cambian de forma y se combinan con las vecinas
//     (árabe, devanagari…) necesitan un modelado que aquí no hay, y una letra
//     suelta y aislada en su forma básica no es la palabra que se quería escribir.
//     El hebreo va de derecha a izquierda pero no une sus letras: se escribe en
//     orden visual (fragmentoDe, sustitucionDeTexto) y las dos Liberation lo traen.
//
// El avance lo sigue mandando el hueco original (`Tc`), así que la línea no se
// descuadra aunque la letra sea otra.
package pdf

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/text/unicode/norm"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// ErrLetraSinSustituto es escribir una letra que la fuente del texto no tiene y
// que tampoco se puede poner con otra: el motivo concreto va en el mensaje.
var ErrLetraSinSustituto = errors.New("pdf: la fuente de ese texto no tiene una letra del texto nuevo y no se puede escribir con otra fuente")

// errorLetra conserva el mensaje de siempre («no tiene la letra «x»») y le añade
// por qué tampoco sirve otra fuente.
type errorLetra struct {
	letra  rune
	motivo string
}

func (e *errorLetra) Error() string {
	return fmt.Sprintf("pdf: la fuente de ese texto no tiene la letra «%c», %s", e.letra, e.motivo)
}

func (e *errorLetra) Is(objetivo error) bool { return objetivo == ErrLetraSinSustituto }

const (
	motivoSinReserva   = "y la fuente de sustitución tampoco la tiene"
	motivoVertical     = "y en escritura vertical no se puede cambiar de fuente a mitad de línea"
	motivoSinNombre    = "y en este texto no se puede cambiar de fuente: no se sabe cuál volver a poner detrás"
	motivoType3        = "y su fuente, dibujada a mano (tipo 3), está deformada de una forma que la de sustitución no puede imitar"
	motivoDerechaUnida = "y esa escritura no se puede poner con otra fuente: va de derecha a izquierda y cada letra cambia de forma según las vecinas"
	motivoGrupos       = "y esa escritura no se puede poner con otra fuente: junta varias letras en un mismo signo"
	motivoMarca        = "y no se puede poner con otra fuente: es una marca que va encima o debajo de otra letra"
)

// motivoEscritura dice por qué una letra no se puede escribir SUELTA con la fuente
// de sustitución aunque esta la tenga. pdffuente no modela (ni GSUB ni GPOS): pinta
// cada carácter en su forma aislada y de izquierda a derecha, que en estas
// escrituras es otra palabra, o ninguna.
func motivoEscritura(r rune) string {
	switch {
	case unicode.In(r, unicode.Arabic, unicode.Syriac, unicode.Nko, unicode.Mandaic, unicode.Adlam, unicode.Hanifi_Rohingya):
		return motivoDerechaUnida
	case unicode.In(r, escriturasDeSilabas...), unicode.In(r, unicode.Thai, unicode.Lao, unicode.Mongolian):
		return motivoGrupos
	case unicode.In(r, unicode.Mn, unicode.Mc, unicode.Me):
		return motivoMarca
	case r >= 0x1100 && r <= 0x11FF, r >= 0xA960 && r <= 0xA97F, r >= 0xD7B0 && r <= 0xD7FF:
		// Jamos de hangul que se combinan en una sílaba.
		return motivoGrupos
	}
	return ""
}

// informeEdicion cuenta lo que la edición hizo con las letras que faltaban.
type informeEdicion struct {
	// sustituidas son las letras VISIBLES escritas con la fuente de sustitución
	// (un espacio no cuenta: no se ve con qué letra va).
	sustituidas int
	// ampliadas son las que salieron con la fuente del documento tras añadir a
	// su copia el glifo que su programa sí traía.
	ampliadas int
	// comoTexto son las que no se han podido pasar a trazados (pdftrazar.go).
	comoTexto int
}

// editorFuentes reúne, para todo el documento, las fuentes que la edición añade:
// la de sustitución (un subconjunto por estilo) y las copias ampliadas. Se
// escriben una sola vez al final, con las letras de todas las páginas, y cada
// página nombra las que usa.
type editorFuentes struct {
	doc       *PDFDoc
	reservas  [8]*letraAnot // por estilo: bit 0 negrita, bit 1 cursiva, bit 2 remate
	ampliadas []*fuenteAmpliada
	porClave  map[string]*fuenteAmpliada
	informe   informeEdicion
	// vistas son las letras que ya pinta la página que se cambia (letrasVistas).
	vistas map[letraDeFuente]letraPuesta
	// parientes son los estilos con que se escribe lo que a otro le falta.
	parientes map[[2]*estiloDeTexto]*estiloDeTexto
}

func nuevoEditorFuentes(doc *PDFDoc) *editorFuentes {
	return &editorFuentes{doc: doc, porClave: map[string]*fuenteAmpliada{}}
}

// fuenteAmpliada es la copia de una fuente del documento con lo que se le añade.
type fuenteAmpliada struct {
	indice int
	dict   pdfDict // el diccionario ORIGINAL, en el documento de origen
	f      *fuentePDF
	anchos map[uint32]float64 // código → anchura en milésimas que se declara
	letras map[uint32]rune    // código → letra, para la /ToUnicode de una compuesta
}

// destinoFuente es la fuente nueva a la que apunta un nombre de recurso.
type destinoFuente struct {
	reserva  int // estilo de la sustitución; solo vale si ampliada y origen son nil
	ampliada *fuenteAmpliada
	origen   pdfObj // fuente copiada de otra página (en una cadena entre páginas)
}

// contextoFuente es lo que un fragmento necesita para cambiar de fuente a mitad
// del texto y volver: el nombre con que el flujo eligió la suya y los recursos de
// la página, que dicen qué nombres están libres.
type contextoFuente struct {
	ed       *editorFuentes
	nombre   pdfName // "" si no se sabe: un `gs` con /Font o ningún `Tf`
	recursos pdfDict
	pagina   int
	usos     map[pdfName]destinoFuente
	copias   map[*fuentePDF]pdfName // fuentes traídas de otra página, ya nombradas
	// formas son los glifos de cada letra árabe en cada forma que pinta la
	// página; nil si ningún texto nuevo lleva árabe.
	formas *aprendizArabe
	// silabas son las sílabas índicas que la página ya dibuja (pdfeditsilabas.go).
	silabas *silabasAprendidas
	// espaciosComoHuecos: los espacios del texto se escriben como huecos del TJ,
	// no como letras (tramosConHuecos).
	espaciosComoHuecos bool
	inversas           map[*fuentePDF]map[rune]uint32 // tablaInversa, ya hechas
	delBloque          []*estiloDeTexto               // los del bloque que se compone
}

// tramo es un trozo del texto nuevo que se escribe con una sola fuente.
type tramo struct {
	nombre pdfName
	tamano float64
	hex    string  // operando de Tj, ya entre < >
	ancho  float64 // avance en espacio de texto, sin espaciados
	glifos int
	// huecos es cuántos huecos de palabra seguidos son, en un tramo sin letras.
	huecos int
}

// Clases de letra al planificar.
const (
	letraOriginal = iota
	letraAmpliada
	letraSustituida
	letraHueco // un espacio que se escribe como hueco del TJ
)

// tramosConHuecos es tramos con los espacios hechos huecos de palabra, para el
// texto de un fragmento que los traía así (FragmentoEditable.huecoPalabra).
func (c *contextoFuente) tramosConHuecos(nuevo string, fuente *fuentePDF, st estadoG) ([]tramo, error) {
	c.espaciosComoHuecos = true
	defer func() { c.espaciosComoHuecos = false }()
	return c.tramos(nuevo, fuente, st)
}

// tramos decide cómo se escribe `nuevo` cuando la fuente vigente no tiene alguna
// de sus letras, o devuelve por qué no se puede.
func (c *contextoFuente) tramos(nuevo string, fuente *fuentePDF, st estadoG) ([]tramo, error) {
	// NFC: una «é» tecleada como «e» + tilde combinante es la misma letra, y la
	// fuente suele traerla compuesta.
	runas := []rune(norm.NFC.String(nuevo))
	inversa := fuente.tablaInversa()
	clases := make([]int, len(runas))
	codigos := make([]uint32, len(runas))
	anchos := map[uint32]float64{}
	hayAmpliada, haySustituida := false, false
	for i, r := range runas {
		if r == ' ' && c.espaciosComoHuecos {
			clases[i] = letraHueco
			continue
		}
		if cod, ok := fuente.codigoDeRuna(r, inversa); ok {
			codigos[i] = cod
			continue
		}
		if err := c.sePuedeCambiarDeFuente(r, fuente); err != nil {
			return nil, err
		}
		if cod, ancho, ok := glifoAmpliable(fuente, r); ok {
			clases[i], codigos[i], anchos[cod] = letraAmpliada, cod, ancho
			hayAmpliada = true
			continue
		}
		clases[i] = letraSustituida
		haySustituida = true
	}
	if !haySustituida && !hayAmpliada {
		// Tras normalizar, la fuente ya tenía todas.
		return c.tramosOriginales(runas, clases, codigos, fuente, st, nil), nil
	}
	if haySustituida {
		if err := c.prepararSustitucion(runas, clases, fuente, st); err != nil {
			return nil, err
		}
	}
	var amp *fuenteAmpliada
	if slices.Contains(clases, letraAmpliada) {
		amp = c.registrarAmpliada(fuente, runas, clases, codigos, anchos)
	}
	return c.tramosOriginales(runas, clases, codigos, fuente, st, amp), nil
}

// sePuedeCambiarDeFuente comprueba lo que hace falta para escribir una letra con
// otra fuente que la vigente (la ampliada también lo es: es otro recurso).
func (c *contextoFuente) sePuedeCambiarDeFuente(r rune, fuente *fuentePDF) error {
	switch {
	case motivoEscritura(r) != "":
		return &errorLetra{letra: r, motivo: motivoEscritura(r)}
	case c.nombre == "":
		return &errorLetra{letra: r, motivo: motivoSinNombre}
	case fuente.vertical:
		return &errorLetra{letra: r, motivo: motivoVertical}
	}
	return nil
}

// prepararSustitucion comprueba que la fuente de sustitución puede con lo que
// falta y decide si se sustituye solo eso o la frase entera.
func (c *contextoFuente) prepararSustitucion(runas []rune, clases []int, fuente *fuentePDF, st estadoG) error {
	primera := runas[slices.Index(clases, letraSustituida)]
	if _, ok := tamanoDeSustitucion(fuente, st); !ok {
		return &errorLetra{letra: primera, motivo: motivoType3}
	}
	cara := caraParecida(fuente)
	visibles, sustituidas, todas := 0, 0, true
	for i, r := range runas {
		if clases[i] == letraHueco {
			continue
		}
		tiene := cara.Glifo(r) != 0
		if clases[i] == letraSustituida && !tiene {
			return &errorLetra{letra: r, motivo: motivoSinReserva}
		}
		if motivoEscritura(r) != "" {
			// Una letra que la original sí tiene y que la sustitución no puede
			// escribir suelta impide pasar la frase entera a la sustitución.
			tiene = false
		}
		todas = todas && tiene
		if !unicode.IsSpace(r) {
			visibles++
			if clases[i] == letraSustituida {
				sustituidas++
			}
		}
	}
	if todas && 2*sustituidas > visibles {
		for i := range clases {
			if clases[i] != letraHueco {
				clases[i] = letraSustituida
			}
		}
	}
	return nil
}

// tamanoDeSustitucion es el cuerpo con que la sustitución ocupa lo mismo que la
// original. En las fuentes normales es el de `Tf`; en una de tipo 3 el glifo lo
// escala además su /FontMatrix, que puede ser cualquier cosa: se admite solo la
// que escala sin girar ni voltear.
func tamanoDeSustitucion(fuente *fuentePDF, st estadoG) (float64, bool) {
	if fuente.type3 == nil {
		return st.tamano, true
	}
	m := fuente.type3.matriz
	if m[0] <= 0 || m[3] <= 0 || m[1] != 0 || m[2] != 0 {
		return 0, false
	}
	return st.tamano * m[3] * 1000, true
}

// caraParecida es la Liberation del estilo de la fuente original: Serif si la original
// es de remate —una Times, una Garamond—, Sans si no. Foxit también sustituye
// con una de la misma clase, y una frase en Times que cambia a palo seco a
// media línea se ve más que el glifo que faltaba.
func caraParecida(fuente *fuentePDF) *pdffuente.Fuente { return pdffuenteDeReserva(estilo(fuente)) }

// pdffuenteDeReserva es la Liberation de ese número de estilo.
func pdffuenteDeReserva(n int) *pdffuente.Fuente {
	negrita, cursiva := n&1 != 0, n&2 != 0
	if n&4 != 0 {
		return pdffuente.Serif(negrita, cursiva)
	}
	return pdffuente.Pila(negrita, cursiva)[1]
}

// estilo es el índice de la sustitución: bit 0 negrita, bit 1 cursiva (el mismo
// orden que pdffuente.Pila) y bit 2 remate.
func estilo(fuente *fuentePDF) int {
	i := 0
	if fuente.negrita {
		i |= 1
	}
	if fuente.italica {
		i |= 2
	}
	if fuente.conRemate {
		i |= 4
	}
	return i
}

// registrarAmpliada apunta en la copia ampliada de la fuente los códigos nuevos
// de este texto. La copia es una por fuente del documento, compartida por todas
// las páginas que la usen.
func (c *contextoFuente) registrarAmpliada(fuente *fuentePDF, runas []rune, clases []int, codigos []uint32, anchos map[uint32]float64) *fuenteAmpliada {
	cat, _ := c.ed.doc.resolver(c.recursos["Font"]).(pdfDict)
	ref := cat[c.nombre]
	clave := refClave(ref)
	if clave == "" {
		clave = "p" + strconv.Itoa(c.pagina) + "/" + string(c.nombre)
	}
	a := c.ed.porClave[clave]
	if a == nil {
		dict, _ := c.ed.doc.resolver(ref).(pdfDict)
		a = &fuenteAmpliada{
			indice: len(c.ed.ampliadas), dict: dict, f: fuente,
			anchos: map[uint32]float64{}, letras: map[uint32]rune{},
		}
		c.ed.ampliadas = append(c.ed.ampliadas, a)
		c.ed.porClave[clave] = a
	}
	for i, r := range runas {
		if clases[i] != letraAmpliada {
			continue
		}
		a.anchos[codigos[i]] = anchos[codigos[i]]
		a.letras[codigos[i]] = r
		c.ed.informe.ampliadas++
	}
	c.usar(c.nombreLibre("SytueEditA"+strconv.Itoa(a.indice)), destinoFuente{ampliada: a})
	return a
}

// nombreLibre devuelve un nombre de recurso de fuente que la página no use ya.
func (c *contextoFuente) nombreLibre(base string) pdfName {
	cat, _ := c.ed.doc.resolver(c.recursos["Font"]).(pdfDict)
	n := pdfName(base)
	for cat[n] != nil {
		n += "x"
	}
	return n
}

func (c *contextoFuente) usar(nombre pdfName, d destinoFuente) {
	if c.usos == nil {
		c.usos = map[pdfName]destinoFuente{}
	}
	c.usos[nombre] = d
}

// nombreDe devuelve el recurso con que se escribe cada clase de letra.
func (c *contextoFuente) nombreDe(clase int, fuente *fuentePDF, amp *fuenteAmpliada) pdfName {
	switch {
	case clase == letraSustituida:
		return c.nombreLibre("SytueEditR" + strconv.Itoa(estilo(fuente)))
	case amp != nil:
		// La copia ampliada lo tiene todo: escribir con ella también lo que la
		// original ya tenía ahorra un cambio de fuente por letra.
		return c.nombreLibre("SytueEditA" + strconv.Itoa(amp.indice))
	default:
		return c.nombre
	}
}

// tramosOriginales agrupa las letras seguidas que van con la misma fuente y
// escribe cada grupo en la codificación de la suya.
func (c *contextoFuente) tramosOriginales(runas []rune, clases []int, codigos []uint32, fuente *fuentePDF, st estadoG, amp *fuenteAmpliada) []tramo {
	var out []tramo
	for i := 0; i < len(runas); {
		j := i
		if clases[i] == letraHueco {
			for j < len(runas) && clases[j] == letraHueco {
				j++
			}
			out = append(out, tramo{huecos: j - i})
			i = j
			continue
		}
		sustituida := clases[i] == letraSustituida
		for j < len(runas) && clases[j] != letraHueco && (clases[j] == letraSustituida) == sustituida {
			j++
		}
		if sustituida {
			out = append(out, c.tramoSustituido(runas[i:j], fuente, st))
		} else {
			out = append(out, c.tramoDeFuente(codigos[i:j], clases[i:j], fuente, st, amp))
		}
		i = j
	}
	return out
}

func (c *contextoFuente) tramoDeFuente(codigos []uint32, clases []int, fuente *fuentePDF, st estadoG, amp *fuenteAmpliada) tramo {
	t := tramo{nombre: c.nombreDe(letraOriginal, fuente, amp), tamano: st.tamano, glifos: len(codigos)}
	var cadena pdfString
	for k, cod := range codigos {
		cadena = fuente.anexarCodigo(cadena, cod)
		ancho := 0.0
		if clases[k] == letraAmpliada {
			ancho = amp.anchos[cod]
		} else if gs := fuente.decodificar(fuente.anexarCodigo(nil, cod)); len(gs) > 0 {
			ancho = gs[0].ancho
			if gs[0].esEspacioSimple {
				t.ancho += st.espPal // `Tw` también avanza, y solo en este espacio
			}
		}
		t.ancho += ancho / 1000 * st.tamano
	}
	t.hex = "<" + fmt.Sprintf("%X", []byte(cadena)) + ">"
	return t
}

func (c *contextoFuente) tramoSustituido(runas []rune, fuente *fuentePDF, st estadoG) tramo {
	e := estilo(fuente)
	l := c.ed.reserva(e)
	nombre := c.nombreDe(letraSustituida, fuente, nil)
	c.usar(nombre, destinoFuente{reserva: e})
	tam, _ := tamanoDeSustitucion(fuente, st)
	t := tramo{nombre: nombre, tamano: tam, glifos: len(runas), hex: l.glifos(string(runas))}
	for _, r := range runas {
		t.ancho += float64(l.f.Avance(l.f.Glifo(r))) / 1000 * tam
		if !unicode.IsSpace(r) {
			c.ed.informe.sustituidas++
		}
	}
	return t
}

// escribirTramos emite los tramos en el hueco del viejo (en el espacio del
// texto: anchoEnTexto) como escribirAjustado —apretados con Tc si falta sitio,
// y si sobra, con el sobrante al final, o al principio con aLaDerecha—, y deja
// puesta la fuente original detrás: lo que siga en el flujo la da por
// seleccionada.
func escribirTramos(b *strings.Builder, ts []tramo, f FragmentoEditable, st estadoG, original pdfName, aLaDerecha bool) {
	if slices.ContainsFunc(ts, func(t tramo) bool { return t.huecos > 0 }) {
		escribirTramosConHuecos(b, ts, f, st, original)
		return
	}
	tc, sobra := ajusteDeTramos(ts, f, st)
	if tc != st.espCar {
		b.WriteString(numPDFDecimales(tc, 5) + " Tc ")
	}
	vigente := original
	for i, t := range ts {
		if t.nombre != vigente {
			b.WriteString("/" + escaparNombrePDF(string(t.nombre)) + " " + numPDF(t.tamano) + " Tf ")
			vigente = t.nombre
		}
		lleva := sobra != 0 && t.tamano != 0 && ((aLaDerecha && i == 0) || (!aLaDerecha && i == len(ts)-1))
		b.WriteString(operadorDeTramo(f, t, i == 0, aLaDerecha, lleva, sobra) + " ")
	}
	if vigente != original {
		b.WriteString("/" + escaparNombrePDF(string(original)) + " " + numPDF(st.tamano) + " Tf")
	}
	if tc != st.espCar {
		b.WriteString(" " + numPDF(st.espCar) + " Tc")
	}
	b.WriteString("\n")
}

// ajusteDeTramos dice con qué Tc se escriben los tramos y cuánto sobra para el
// hueco del texto viejo: si falta sitio, se aprieta con Tc; si sobra, el Tc se
// queda como estaba.
func ajusteDeTramos(ts []tramo, f FragmentoEditable, st estadoG) (tc, sobra float64) {
	anchoNuevo, n := 0.0, 0
	for _, t := range ts {
		anchoNuevo += t.ancho // ya con el Tw de sus espacios
		n += t.glifos
	}
	objetivo, ok := f.anchoEnTexto(st)
	if !ok {
		return st.espCar, 0
	}
	holgura := objetivo - anchoNuevo - float64(n)*st.espCar
	switch {
	case math.Abs(holgura) <= 1e-6*objetivo:
		return st.espCar, 0
	case holgura < 0 && n > 1:
		return st.espCar + holgura/float64(n), 0
	}
	return st.espCar, holgura
}

// operadorDeTramo pinta un tramo; si lleva el sobrante, este va en milésimas
// de su cuerpo, delante con aLaDerecha y detrás si no. El primero lleva el
// prefijo del TJ, si lo había.
func operadorDeTramo(f FragmentoEditable, t tramo, primero, aLaDerecha, lleva bool, sobra float64) string {
	milesimas := 0.0
	if lleva {
		milesimas = -sobra * 1000 / t.tamano
	}
	switch {
	case primero && aLaDerecha:
		return f.operadorTexto(t.hex, milesimas)
	case primero:
		return f.operadorConCola(t.hex, false, milesimas)
	case milesimas != 0:
		return "[" + t.hex + " " + numPDFDecimales(milesimas, 5) + "] TJ"
	}
	return t.hex + " Tj"
}

// escribirTramosConHuecos es escribirTramos para un texto cuyas palabras van
// separadas por huecos del TJ, como las escribe pdfTeX. El texto nuevo ocupa
// el hueco del viejo como lo justificaría TeX: la diferencia se reparte entre
// los huecos de palabra, y las letras se quedan como son. Los huecos no bajan
// de 0,2 em —por debajo ya no se leen como espacio— y lo que falte se aprieta
// entonces con Tc entre letras; ni pasan del doble del original, y lo que sobre se queda al
// final, que es el hueco honesto de un texto más corto. Antes se escribía todo
// con Tc, y la línea salía con las palabras pegadas y las letras separadas.
func escribirTramosConHuecos(b *strings.Builder, ts []tramo, f FragmentoEditable, st estadoG, original pdfName) {
	hueco, tc, final := repartoDeHuecos(ts, f, st)
	if tc != st.espCar {
		b.WriteString(numPDFDecimales(tc, 5) + " Tc ")
	}
	// milesimas pasa un desplazamiento en espacio de texto a lo que se escribe
	// en el TJ con el cuerpo del tramo.
	milesimas := func(d, tam float64) string {
		if tam == 0 {
			return "0"
		}
		return numPDFDecimales(-d/tam*1000, 3)
	}
	ultimo := -1
	for i, t := range ts {
		if t.huecos == 0 {
			ultimo = i
		}
	}
	// Las palabras seguidas de una misma fuente van en un solo TJ, con sus
	// huecos dentro: así la línea sigue siendo un fragmento, y otra edición
	// tiene dónde repartir.
	vigente := original
	var dentro strings.Builder
	abierto, primero := false, true
	cerrar := func() {
		if !abierto {
			return
		}
		if primero {
			b.WriteString(f.operadorTJ(dentro.String(), 0) + " ") // con el prefijo del TJ, si lo había
			primero = false
		} else {
			b.WriteString("[" + dentro.String() + "] TJ ")
		}
		dentro.Reset()
		abierto = false
	}
	pendiente, tamVigente := 0.0, st.tamano
	for i, t := range ts {
		if t.huecos > 0 {
			pendiente += float64(t.huecos) * hueco
			continue
		}
		if t.nombre != vigente || t.tamano != tamVigente {
			cerrar()
			b.WriteString("/" + escaparNombrePDF(string(t.nombre)) + " " + numPDF(t.tamano) + " Tf ")
			vigente, tamVigente = t.nombre, t.tamano
		}
		if abierto {
			dentro.WriteByte(' ')
		}
		if pendiente != 0 {
			dentro.WriteString(milesimas(pendiente, t.tamano) + " ")
			pendiente = 0
		}
		dentro.WriteString(t.hex)
		abierto = true
		if i == ultimo && final+pendienteTras(ts[i+1:], hueco) != 0 {
			// Lo que quede detrás —el sobrante y un espacio final— cierra el
			// último, para que lo que siga en la línea empiece donde empezaba.
			dentro.WriteString(" " + milesimas(final+pendienteTras(ts[i+1:], hueco), t.tamano))
		}
	}
	cerrar()
	if vigente != original {
		b.WriteString("/" + escaparNombrePDF(string(original)) + " " + numPDF(st.tamano) + " Tf")
	}
	if tc != st.espCar {
		b.WriteString(" " + numPDF(st.espCar) + " Tc")
	}
	b.WriteString("\n")
}

// repartoDeHuecos decide cómo ocupa el texto nuevo la anchura del viejo: el
// hueco de cada palabra, el Tc entre letras y lo que sobre al final, todo en
// espacio de texto.
func repartoDeHuecos(ts []tramo, f FragmentoEditable, st estadoG) (hueco, tc, final float64) {
	anchoNuevo, n, huecos := 0.0, 0, 0
	for _, t := range ts {
		anchoNuevo += t.ancho
		n += t.glifos
		huecos += t.huecos
	}
	natural := -f.huecoPalabra / 1000 * st.tamano // el hueco medio, en espacio de texto
	hueco, tc = natural, st.espCar
	objetivo, ok := f.anchoEnTexto(st)
	if !ok {
		return hueco, tc, 0
	}
	letras := anchoNuevo + float64(n)*st.espCar
	hueco = (objetivo - letras) / float64(huecos)
	minimo, maximo := math.Min(natural, 0.2*math.Abs(st.tamano)), 2*natural
	switch {
	case hueco < minimo && n > huecos:
		// Tc también separa la letra de antes del hueco: si se aprieta con él,
		// el hueco se agranda lo mismo para que entre palabras siga habiendo
		// minimo. Sin eso, PDFium dejaba de ver el espacio.
		d := (objetivo - letras - float64(huecos)*minimo) / float64(n-huecos)
		hueco = minimo - d
		tc += d
	case hueco > maximo:
		hueco = maximo
		final = objetivo - letras - float64(huecos)*maximo
	}
	return hueco, tc, final
}

// pendienteTras es lo que ocupan los huecos que quedan detrás de la última
// palabra: un espacio final del texto nuevo.
func pendienteTras(ts []tramo, hueco float64) float64 {
	total := 0.0
	for _, t := range ts {
		total += float64(t.huecos) * hueco
	}
	return total
}

// escribirPorTramos prueba los caminos que escriben el texto nuevo por tramos
// —sílabas índicas, o palabras con los huecos del TJ— y dice si alguno lo ha
// escrito.
func (c *contextoFuente) escribirPorTramos(b *strings.Builder, nuevo, logico string, f FragmentoEditable, st estadoG, fuente *fuentePDF) (bool, error) {
	if hecho, err := c.escribirSilabas(b, logico, f, st, fuente); hecho || err != nil {
		return hecho, err
	}
	return c.escribirConHuecos(b, nuevo, logico, f, st, fuente)
}

// escribirConHuecos escribe el texto nuevo de un fragmento cuyas palabras iban
// separadas por huecos del TJ (huecoPalabra), y los espacios vuelven a ser
// huecos: escritos como letra se pegaban las palabras en una fuente sin
// espacio, o salía la anchura de otro espacio que no es el de la línea. Dice
// false si el fragmento no es de esos, y el texto sigue el camino de siempre.
func (c *contextoFuente) escribirConHuecos(b *strings.Builder, nuevo, logico string, f FragmentoEditable, st estadoG, fuente *fuentePDF) (bool, error) {
	if f.huecoPalabra >= 0 || c == nil || !strings.Contains(nuevo, " ") || necesitaModelado(logico) {
		return false, nil
	}
	if _, err := fuente.codificar(strings.ReplaceAll(nuevo, " ", "")); errors.Is(err, ErrLetrasDesconocidas) {
		return true, err
	}
	ts, err := c.tramosConHuecos(nuevo, fuente, st)
	if err != nil {
		return true, err
	}
	escribirTramos(b, ts, f, st, c.nombre, false)
	return true, nil
}

// --- Ampliar la fuente del documento -----------------------------------------

// glifoAmpliable busca la letra en el PROGRAMA incrustado de la fuente cuando su
// codificación no la ofrece. Devuelve el código con que se escribiría en la copia
// ampliada y su anchura en milésimas, o false si el programa tampoco la dibuja.
//
// Que el programa la nombre no basta: un subconjunto conserva a menudo la
// numeración entera y vacía el contorno de lo que no usa. Solo vale un glifo con
// trazos (o un espacio, que no los tiene).
func glifoAmpliable(fuente *fuentePDF, r rune) (uint32, float64, bool) {
	if fuente.type3 != nil || fuente.vertical || len(fuente.programa) == 0 {
		return 0, 0, false
	}
	cara, _ := fuente.caraSfnt()
	if cara == nil || fuente.reserva {
		return 0, 0, false
	}
	var buf sfnt.Buffer
	codigo, gid, ok := fuente.codigoAmpliable(cara, &buf, r)
	if !ok {
		return 0, 0, false
	}
	segs, err := cara.LoadGlyph(&buf, gid, fixed.I(1000), nil)
	if err != nil || (len(segs) == 0 && !unicode.IsSpace(r)) {
		return 0, 0, false
	}
	avance, err := cara.GlyphAdvance(&buf, gid, fixed.I(1000), font.HintingNone)
	if err != nil {
		return 0, 0, false
	}
	// En milésimas enteras, como las escribe cualquier generador (y pdffuente):
	// el 1/64 de sfnt solo añadiría ruido a /Widths.
	ancho := math.Round(float64(avance) / 64)
	if w, ya := fuente.anchos[codigo]; ya && fuente.dosBytes {
		ancho = w // /W ya lo declara: manda lo que el documento dice
	}
	return codigo, ancho, true
}

// codigoAmpliable elige el código y el glifo de la letra en la copia ampliada.
//
//   - En una compuesta Identity-H el código es el CID, y el glifo sale de la
//     `cmap` del propio programa; la copia le añade /W y una /ToUnicode nueva.
//   - En una simple el código tiene que existir ya en su codificación (la copia
//     solo puede declarar su anchura): reasignar códigos con /Differences
//     cambiaría la letra que otro texto lee con esa misma fuente.
func (f *fuentePDF) codigoAmpliable(cara *sfnt.Font, buf *sfnt.Buffer, r rune) (uint32, sfnt.GlyphIndex, bool) {
	if f.dosBytes {
		if f.cmap != nil || f.crudo == nil || len(f.aUnicode) == 0 {
			return 0, 0, false
		}
		gid := f.crudo.unicodeAGid[r]
		if gid == 0 || int(gid) >= cara.NumGlyphs() {
			return 0, 0, false
		}
		cid, ok := f.cidDeGlifo(gid)
		if !ok {
			return 0, 0, false
		}
		if _, usado := f.aUnicode[cid]; usado {
			return 0, 0, false // ese código ya dice otra cosa
		}
		return cid, sfnt.GlyphIndex(gid), true
	}
	if f.simbolica {
		return 0, 0, false
	}
	for c := range uint32(256) {
		g := f.glifoDe(c, false)
		if g.texto != string(r) {
			continue
		}
		if gid, ok := f.indiceDeGlifo(cara, buf, g); ok && gid != 0 {
			return c, gid, true
		}
	}
	return 0, 0, false
}

// cidDeGlifo invierte /CIDToGIDMap: qué CID dibuja ese glifo.
func (f *fuentePDF) cidDeGlifo(gid uint16) (uint32, bool) {
	if len(f.cidAGid) == 0 {
		return uint32(gid), true
	}
	for cid := 0; 2*cid+1 < len(f.cidAGid); cid++ {
		if uint16(f.cidAGid[2*cid])<<8|uint16(f.cidAGid[2*cid+1]) == gid {
			return uint32(cid), true //nolint:gosec // G115: cid < len/2, que cabe
		}
	}
	return 0, false
}

// --- Escribir lo añadido ------------------------------------------------------

// numerosFuentes son los objetos ya escritos de cada fuente nueva.
type numerosFuentes struct {
	reservas  [8]int
	ampliadas []int
}

// escribir vuelca las fuentes nuevas en el ensamblador. Va ANTES de añadir las
// páginas para que cada una sepa el número de las que nombra.
func (ed *editorFuentes) escribir(e *PDFEnsamblador) (numerosFuentes, error) {
	var nums numerosFuentes
	for i, l := range ed.reservas {
		if l == nil || l.sub.Vacio() {
			continue
		}
		num, err := l.sub.Escribir(escritorDeFuente{e})
		if err != nil {
			return nums, fmt.Errorf("pdf: no se pudo incrustar la fuente de sustitución: %w", err)
		}
		nums.reservas[i] = num
	}
	for _, a := range ed.ampliadas {
		nums.ampliadas = append(nums.ampliadas, ed.escribirAmpliada(e, a))
	}
	return nums, nil
}

// escribirAmpliada escribe la copia del diccionario de la fuente con sus añadidos.
// El programa (/FontDescriptor, /FontFile*) va por referencia: se copia una vez y
// lo comparten la original y la copia.
func (ed *editorFuentes) escribirAmpliada(e *PDFEnsamblador, a *fuenteAmpliada) int {
	clon := pdfDict{}
	for _, k := range clavesOrdenadas(a.dict) {
		switch k {
		case "Widths", "FirstChar", "LastChar", "DescendantFonts", "ToUnicode":
			continue
		}
		clon[k] = e.copiarValor(ed.doc, a.dict[k])
	}
	if a.f.dosBytes {
		ed.ampliarCompuesta(e, a, clon)
	} else {
		ed.ampliarSimple(e, a, clon)
	}
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{valor: clon}
	return num
}

// ampliarSimple rehace /FirstChar, /LastChar y /Widths con las anchuras nuevas.
// Lo que no estaba en /Widths ni se añade lleva /MissingWidth, que es lo que la
// original le daba: la copia no cambia la anchura de ningún código que ya tuviera.
func (ed *editorFuentes) ampliarSimple(e *PDFEnsamblador, a *fuenteAmpliada, clon pdfDict) {
	d := ed.doc
	if tu, ok := a.dict["ToUnicode"]; ok {
		clon["ToUnicode"] = e.copiarValor(d, tu)
	}
	anchos := map[int]float64{}
	primero := 0
	if v, ok := comoEntero(d.resolver(a.dict["FirstChar"])); ok && v >= 0 && v <= 255 {
		primero = int(v)
	}
	if arr, ok := d.resolver(a.dict["Widths"]).(pdfArray); ok {
		for i, w := range arr {
			if primero+i > 255 {
				break
			}
			anchos[primero+i] = comoReal(d.resolver(w))
		}
	}
	for c, w := range a.anchos {
		anchos[int(c)] = w
	}
	desde, hasta := 255, 0
	for c := range anchos {
		desde, hasta = min(desde, c), max(hasta, c)
	}
	falta := 0.0
	if desc, ok := d.resolver(a.dict["FontDescriptor"]).(pdfDict); ok {
		falta = comoReal(d.resolver(desc["MissingWidth"]))
	}
	widths := make(pdfArray, 0, hasta-desde+1)
	for c := desde; c <= hasta; c++ {
		w, ok := anchos[c]
		if !ok {
			w = falta
		}
		widths = append(widths, w)
	}
	clon["FirstChar"], clon["LastChar"], clon["Widths"] = int64(desde), int64(hasta), widths
}

// ampliarCompuesta copia la CIDFont con /W ampliado y escribe una /ToUnicode con
// lo que la original decía más las letras nuevas.
func (ed *editorFuentes) ampliarCompuesta(e *PDFEnsamblador, a *fuenteAmpliada, clon pdfDict) {
	d := ed.doc
	cd := pdfDict{}
	if arr, ok := d.resolver(a.dict["DescendantFonts"]).(pdfArray); ok && len(arr) > 0 {
		if dd, ok := d.resolver(arr[0]).(pdfDict); ok {
			for _, k := range clavesOrdenadas(dd) {
				if k != "W" {
					cd[k] = e.copiarValor(d, dd[k])
				}
			}
			if w, ok := d.resolver(dd["W"]).(pdfArray); ok {
				cd["W"] = e.copiarValor(d, w)
			}
		}
	}
	w, _ := cd["W"].(pdfArray)
	cids := make([]uint32, 0, len(a.anchos))
	for cid := range a.anchos {
		if _, ya := a.f.anchos[cid]; !ya {
			cids = append(cids, cid)
		}
	}
	slices.Sort(cids)
	for _, cid := range cids {
		w = append(w, int64(cid), pdfArray{a.anchos[cid]})
	}
	cd["W"] = w
	numCD := e.reservar()
	e.cuerpos[numCD-1] = objetoSalida{valor: cd}
	clon["DescendantFonts"] = pdfArray{pdfRef{Num: numCD}}

	textos := make(map[uint16]string, len(a.f.aUnicode)+len(a.letras))
	for c, t := range a.f.aUnicode {
		if c <= 0xFFFF {
			textos[uint16(c)] = t
		}
	}
	for c, r := range a.letras {
		textos[uint16(c&0xFFFF)] = string(r)
	}
	numTU := e.reservar()
	e.cuerpos[numTU-1] = objetoSalida{valor: pdfDict{}, flujo: pdffuente.ToUnicode(textos), esFlujo: true}
	clon["ToUnicode"] = pdfRef{Num: numTU}
}

// colgar añade a la última página las fuentes nuevas que su texto nombra.
func (ed *editorFuentes) colgar(e *PDFEnsamblador, usos map[pdfName]destinoFuente, nums numerosFuentes) {
	pp := e.ultimaPendiente()
	if len(usos) == 0 || pp == nil {
		return
	}
	pp.dict["Resources"] = e.recursosCon(pp, map[pdfName]pdfDict{"Font": ed.referencias(usos, nums)})
	e.reserializarPendiente(pp)
}

// referencias son las fuentes nuevas que nombra un texto, con el objeto de
// cada una en el documento que se escribe.
func (ed *editorFuentes) referencias(usos map[pdfName]destinoFuente, nums numerosFuentes) pdfDict {
	out := make(pdfDict, len(usos))
	for n, d := range usos {
		num := nums.reservas[d.reserva]
		if d.ampliada != nil {
			num = nums.ampliadas[d.ampliada.indice]
		}
		out[n] = pdfRef{Num: num}
	}
	return out
}
