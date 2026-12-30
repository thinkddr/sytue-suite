// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image"
	"image/color"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// LA PROSA DE UNA NOTA: el HTML de `Documento` maquetado como lo pinta la web con
// `.sytue-prose` (apps/frontend/apps/notes/src/styles/app.css) dentro del cuerpo de la
// tarjeta (`text-base leading-relaxed break-words`).
//
// El maquetador es UNO para leer y para escribir: el editor pregunta aquí dónde cae cada
// letra (para el cursor y la selección) y qué letra hay bajo un punto (para el clic). Si
// fueran dos, el cursor acabaría a medio píxel de la letra que se ve.
//
// Lo que se mide y de dónde sale, con el rem de 16:
//
//	cuerpo        14 con `leading-relaxed` (× 1,625): 22,75
//	p             `mb-2 last:mb-0`
//	h1…h6         2xl, xl, lg, base, sm, sm · `mt-4 mb-1.5 leading-tight` semi-negrita
//	ul / ol       `my-1.5 pl-6`; li `my-0.5`
//	blockquote    `my-2 border-l-[3px] pl-3` en `text-muted`
//	pre           `my-2 rounded-md px-3 py-2 font-mono text-sm` sobre `bg-subtle`
//	hr            `my-3 border-t`
//	.task-row     `my-1 flex items-baseline gap-2`, la casilla de 13 de Chromium
//	code          `rounded px-1 font-mono text-[0.92em]` sobre `bg-subtle`
//	mark          `rounded-sm px-0.5` sobre #fff3a3 (#6b5d00 en oscuro)
//	a             `text-primary-text underline underline-offset-2`
//
// Los márgenes verticales se COLAPSAN entre hermanos, como en CSS: entre un párrafo
// (`mb-2`) y una lista (`my-1.5`) hay 7, no 12,25. Y no se escapan por arriba ni por
// abajo del cuerpo, que es un elemento de un `flex` y hace de contexto propio.

// Línea del cuerpo: `leading-relaxed`.
var escalonCuerpo = tema.Escalon{Tam: tema.TextoBase.Tam, Linea: tema.TextoBase.Tam * 1.625}

// Letra es la del cuerpo cuando no es la de siempre: el tamaño y la tinta del texto
// corrido (párrafos, listas y tareas; los títulos y el código conservan la suya). Es lo
// que la web cambia con CSS en las líneas de una libreta (`.notes-stream-text` a 16 px
// con interlínea de 24, `.notes-stream-body` a 14 en gris).
type Letra struct {
	Escalon tema.Escalon
	Tinta   string
	// Factor es el tamaño del texto que ha elegido la persona (tamano_texto.go), que cuenta
	// también en los títulos y el código. Cero es el de siempre.
	Factor float32
}

// por es `e` al tamaño elegido.
func (l Letra) por(e tema.Escalon) tema.Escalon {
	if l.Factor == 0 {
		return e
	}
	return tema.Escalon{Tam: e.Tam * l.Factor, Linea: e.Linea * l.Factor}
}

// a es la letra al tamaño elegido: `l` tal cual con 0 o con 1.
func (l Letra) a(factor float32) Letra {
	if factor == 0 || factor == 1 {
		return l
	}
	l.Factor = factor
	l.Escalon = l.por(l.Escalon)
	return l
}

// letraCuerpo es la de siempre: `text-base leading-relaxed` en tinta.
var letraCuerpo = Letra{Escalon: escalonCuerpo, Tinta: "text"}

// Las letras de las líneas de una libreta (styles/app.css).
var (
	// LetraLinea es el texto de una línea: `text-md leading-6`.
	LetraLinea = Letra{Escalon: tema.TextoMD, Tinta: "text"}
	// LetraDebajo es lo que una cosa lleva debajo: `text-base leading-[1.375rem]` en gris.
	LetraDebajo = Letra{Escalon: tema.TextoBase, Tinta: "text-muted"}
)

// laLetra es la pedida o, sin pedir, la de siempre.
func laLetra(l []Letra) Letra {
	if len(l) > 0 {
		return l[0]
	}
	return letraCuerpo
}

// Medidas de la prosa.
const (
	margenParrafo  = 2 * 0.25 * tema.Rem
	margenTituloA  = 4 * 0.25 * tema.Rem
	margenTituloB  = 1.5 * 0.25 * tema.Rem
	margenLista    = 1.5 * 0.25 * tema.Rem
	margenElemento = 0.5 * 0.25 * tema.Rem
	sangriaLista   = 6 * 0.25 * tema.Rem
	margenCita     = 2 * 0.25 * tema.Rem
	filoCita       = 3
	sangriaCita    = 3 * 0.25 * tema.Rem
	margenCodigo   = 2 * 0.25 * tema.Rem
	pxCodigo       = 3 * 0.25 * tema.Rem
	pyCodigo       = 2 * 0.25 * tema.Rem
	margenRegla    = 3 * 0.25 * tema.Rem
	margenTarea    = 1 * 0.25 * tema.Rem
	huecoTarea     = 2 * 0.25 * tema.Rem
	// LadoCasillaNativa es la casilla de una tarea dentro del cuerpo: 16 × 16.
	LadoCasillaNativa = 16
	pxCodigoLinea     = 1 * 0.25 * tema.Rem
	pxResaltado       = 0.5 * 0.25 * tema.Rem
)

// Los colores del resaltado, que la hoja escribe a mano y no son tokens.
var (
	resaltadoClaro  = color.NRGBA{R: 0xff, G: 0xf3, B: 0xa3, A: 0xff}
	resaltadoOscuro = color.NRGBA{R: 0x6b, G: 0x5d, B: 0x00, A: 0xff}
)

// estiloTrozo es cómo se pinta un tramo de texto.
type estiloTrozo struct {
	escalon            tema.Escalon
	peso               ui.Peso
	cursiva, mono      bool
	subrayado, tachado bool
	enlace             bool
	tinta              color.NRGBA
	// fondo es el del resaltado o el del código en línea, con su relleno horizontal.
	fondo    color.NRGBA
	pxFondo  float32
	mayus    bool
	href     string
	codigoLn bool
	// bajar es lo que la letra baja (positivo) o sube (negativo) desde la línea base: el
	// `vertical-align` de `<sub>` y `<sup>`.
	bajar float32
	// emoji dice que el trozo es un emoji, que va en la cara de color (emoji.go).
	emoji bool
	// entreLetras y entrePalabras es lo que se separan de más las letras y los blancos: el
	// `letter-spacing` y el `word-spacing` de un correo, y lo que estira una línea justificada.
	entreLetras, entrePalabras float32
}

// Trozo es un pedazo de texto con UN estilo en una línea, con la parte del texto del
// bloque que pinta: [Desde, Hasta) en runas de `Bloque.Texto()`.
type Trozo struct {
	Texto        string
	X, Ancho     float32
	Desde, Hasta int
	estilo       estiloTrozo
	// img es la imagen, si el trozo es una (sin texto, de una letra).
	img *imagenLinea
}

// imagenLinea es un `<img>` ya medido: la imagen (nil si no la hay), su `alt` y su caja,
// que se apoya en la línea base como en el navegador.
type imagenLinea struct {
	img    image.Image
	src    string
	alt    string
	an, al float32
	// pie es el texto de debajo, ya maquetado, y foto lo que mide la imagen sin él (la caja
	// los lleva a los dos). aparte: la pinta el botón que la amplía (lectura.go).
	pie    *Maquetado
	foto   fyne.Size
	aparte bool
	// rota es la que falta en un correo: su icono y, con texto, un trozo de su `alt`
	// (correo_maqueta.go).
	rota  bool
	texto string
	// redondo son las esquinas de la de un correo, desde arriba a la izquierda.
	redondo [4]float32
}

// LineaProsa es una línea maquetada: su caja (Y, Alto), su línea base y sus trozos.
type LineaProsa struct {
	Bloque       int
	Y, Alto      float32
	Base         float32
	X0, X1       float32 // donde empieza y acaba el texto que cabe (para el cursor al final)
	Desde, Hasta int
	Trozos       []Trozo
	// ZonaX0 y ZonaX1 son la caja de la celda de tabla en la que va la línea: el clic y
	// las flechas buscan la línea por ella. Las dos a cero: la línea es de lado a lado.
	ZonaX0, ZonaX1 float32
	// ZonaY0 y ZonaY1 son el alto completo de la celda de tabla: un clic en su relleno
	// vertical cae siempre en esta celda y no salta a la fila de encima o de debajo.
	ZonaY0, ZonaY1 float32
	escalon        tema.Escalon
	// lado es el bloque de código que se desplaza de lado en el que va la línea: su
	// índice en Maquetado.Lados más uno; 0, ninguno (codigo.go).
	lado int
}

// Adorno es lo que la prosa pinta además del texto: viñetas, números, casillas, el filo
// de la cita, el fondo del código, la regla.
type Adorno struct {
	Tipo         tipoAdorno
	X, Y, An, Al float32
	Texto        string
	Marcada      bool
	Bloque       int
	escalon      tema.Escalon
	// color es el de un `adornoCaja`: el fondo de una celda o una línea de su rejilla.
	color color.NRGBA
	// plegada es la viñeta de un elemento plegado mientras se escribe: va en el color de
	// marca (el `::marker` de app.css).
	plegada bool
	// caja es el panel o el desplegable de un `adornoPanel` o un `adornoCabecera`.
	caja *Caja
	// correo es lo que pinta un `adornoCorreo`.
	correo *pinturaCorreo
}

type tipoAdorno uint8

const (
	adornoVineta tipoAdorno = iota
	adornoNumero
	adornoCasilla
	adornoFilo
	adornoFondo
	adornoRegla
	adornoCaja
	// adornoPanel es el fondo de un panel o el borde de un desplegable; adornoIcono, el
	// icono del panel; adornoCabecera, la fila del título de un desplegable;
	// adornoDecision, la marca de una decisión; y adornoEtiqueta, el lenguaje de un bloque
	// de código (bloques_ricos.go).
	adornoPanel
	adornoIcono
	adornoCabecera
	adornoDecision
	adornoEtiqueta
	// adornoGuia es la guía punteada de una columna mientras se escribe (columnas.go);
	// adornoNumeroFila, el número de una fila de una tabla numerada; adornoLineas, los
	// números de línea de un bloque de código (codigo.go).
	adornoGuia
	adornoNumeroFila
	adornoLineas
	// adornoCorreo es la caja de un elemento de un correo: su fondo, sus bordes o la marca de
	// un elemento de lista (correo_maqueta.go).
	adornoCorreo
)

// Maquetado es la prosa entera a un ancho.
type Maquetado struct {
	// imagenes es el `Documento.Imagenes` de lo que se maqueta, también para sus celdas.
	imagenes func(src string) image.Image
	// pie y franjaCodigo son también los del documento.
	pie          func(alt string) string
	franjaCodigo bool
	// ventana es el ancho del lienzo que aloja el documento (0 si se maqueta fuera de
	// ventana): decide `@media (max-width: 639px)` sin mirar ventanas ajenas del driver.
	ventana float32
	// desplegado, rotulo y letra son los del documento y la letra con que se maqueta: los
	// heredan las columnas, que se maquetan aparte (columnas.go).
	desplegado bool
	rotulo     string
	letra      Letra

	Lineas  []LineaProsa
	Adornos []Adorno
	Alto    float32
	// FinContenido es la Y donde acaba visualmente el último bloque (incluido el
	// borde inferior de una tabla, unas columnas o un panel, sin su margen exterior).
	FinContenido float32
	// Bloques es dónde empieza y acaba cada bloque (para el editor: ir al principio de
	// uno vacío y saber qué línea es la suya).
	Bloques []CajaBloque
	// Lados son los bloques de código sin ajuste que no caben y se desplazan de lado
	// (codigo.go).
	Lados []LadoCodigo
	// alternadas conserva qué desplegables se han alternado al leer para las columnas
	// anidadas (columnas.go).
	alternadas map[*Caja]bool
	// doc apunta al documento fuente para reutilizar la caché de columnas opacas.
	doc *Documento
	// zonas son las cajas de un correo que se pulsan enteras o cuentan para su ancho.
	zonas []zonaCorreo
}

// CajaBloque es la caja de un bloque y la X donde empieza su texto.
type CajaBloque struct {
	Y, Alto float32
	X       float32
	escalon tema.Escalon
}

// estiloBloque es lo que un bloque le da a su texto y a su caja.
type estiloBloque struct {
	escalon tema.Escalon
	peso    ui.Peso
	tinta   string
	mt, mb  float32
	x, der  float32 // relleno a izquierda y derecha dentro del cuerpo
	xBase   float32 // origen izquierdo del contenedor actual (p. ej. panel o desplegable)
	mono    bool
	mayus   bool
	alinear string
	pyFondo float32
	// tachado es lo hecho de una tarea marcada: se apaga y se tacha.
	tachado bool
	// sinPartir es el código sin ajuste: la línea solo se parte donde hay un salto
	// (`whitespace-pre`); lo que no cabe se desplaza de lado (codigo.go).
	sinPartir bool
}

func estiloBloqueDe(b Bloque, primero bool, l Letra) estiloBloque {
	e := estiloBloque{escalon: l.Escalon, tinta: l.Tinta, alinear: b.Alineacion}
	switch b.Tipo {
	case Parrafo:
		if b.Etiqueta == "p" {
			e.mb = margenParrafo
		}
	case Titulo:
		esc := []tema.Escalon{tema.Texto2XL, tema.TextoXL, tema.TextoLG, tema.TextoBase, tema.TextoSM, tema.TextoSM}
		n := min(max(b.Nivel, 1), 6)
		e.escalon = l.por(tema.Escalon{Tam: esc[n-1].Tam, Linea: esc[n-1].Tam * 1.25})
		e.peso, e.mt, e.mb = ui.SemiNegrita, margenTituloA, margenTituloB
		if primero {
			e.mt = 0 // `first:mt-0`
		}
		e.mayus = n == 5
		if n == 6 {
			e.tinta = "text-muted"
		}
	case Cita:
		e.tinta, e.mt, e.mb, e.x = "text-muted", margenCita, margenCita, filoCita+sangriaCita
	case Codigo:
		e.escalon = l.por(tema.TextoSM)
		e.mono, e.mt, e.mb, e.x, e.der, e.pyFondo = true, margenCodigo, margenCodigo, pxCodigo, pxCodigo, pyCodigo
	case Vineta, Numerada:
		e.mt, e.mb = margenElemento, margenElemento
		e.x = sangriaLista * float32(max(b.Nivel, 1))
	case Tarea:
		e.mt, e.mb, e.x = margenTarea, margenTarea, LadoCasillaNativa+huecoTarea
		if b.Marcada {
			// Lo terminado se retira, no se celebra (como la casilla de la libreta).
			e.tinta, e.tachado = "text-muted", true
		}
	case Regla:
		e.mt, e.mb = margenRegla, margenRegla
	case BloqueOpaco:
		if b.Etiqueta == opacoColumnas {
			e.mt, e.mb = margenColumnas, margenColumnas // `my-3`, como las de fuera
		}
	}
	return e
}

// margenLista es el margen de la lista que abre o cierra un bloque de lista: el `my-1.5`
// del `ul` colapsa con el `my-0.5` de su primer y su último `li`.
func esLista(t TipoBloque) bool { return t == Vineta || t == Numerada }

// Maquetar pone el documento a ese ancho. `v` decide los colores y `letra`, si se da, la
// del cuerpo (ver Letra).
func Maquetar(d *Documento, ancho float32, v tema.Variante, letra ...Letra) *Maquetado {
	return maquetarEn(d, ancho, 0, v, letra...)
}

// maquetarEn maqueta `d` con el ancho del lienzo `ventana` (0 cuando no está montado en
// una ventana, como en los tests de maquetado puro).
//
//nolint:gocognit,gocyclo // El flujo lineal reproduce las reglas de maquetación del documento.
func maquetarEn(d *Documento, ancho, ventana float32, v tema.Variante, letra ...Letra) *Maquetado {
	l := laLetra(letra)
	m := &Maquetado{ventana: ventana}
	if d == nil {
		return m
	}
	m.imagenes, m.desplegado, m.rotulo, m.letra, m.alternadas, m.doc = d.Imagenes, d.desplegado, d.rotuloExpandir, l, d.alternadas, d
	m.pie, m.franjaCodigo = d.Pie, d.franjaCodigo
	if d.correo != nil {
		maquetarCorreo(m, d.correo, ancho, v) // un correo, no una nota (correo.go)
		return m
	}
	var y, margenPrevio float32
	var numeros [8]int
	numero := 0
	// sigueLista dice si el bloque `k` es de lista y el de antes también, en la misma
	// celda: una lista no sigue a través de una tabla.
	sigueLista := func(k, otro int) bool {
		return otro >= 0 && otro < len(d.Bloques) && esLista(d.Bloques[otro].Tipo) &&
			d.Bloques[otro].Celda == d.Bloques[k].Celda
	}
	ocultos := d.ocultos()
	cj := cajas{m: m, ancho: ancho, rotulo: d.rotuloExpandir, d: d}
	for i := 0; i < len(d.Bloques); i++ {
		b := d.Bloques[i]
		if b.Caja != cj.abierta && (i >= len(ocultos) || !ocultos[i]) {
			if cj.abierta != nil {
				y, margenPrevio = cj.cerrar(y)
			}
			if b.Caja != nil {
				y = cj.abrir(i, b.Caja, y, margenPrevio)
				margenPrevio = 0
			}
		}
		if i < len(ocultos) && ocultos[i] || cj.cerrada {
			// Cuelga de un elemento plegado (plegar.go) o va en un desplegable cerrado: no
			// ocupa, pero conserva su caja para que los índices de `Bloques` sigan siendo
			// los del documento.
			m.Bloques = append(m.Bloques, CajaBloque{Y: y})
			continue
		}
		if i+1 < len(ocultos) && ocultos[i+1] {
			b = conPuntos(b, v)
		}
		if b.Celda.EnTabla() {
			// La tabla no tiene margen: el de arriba entero, y abajo ninguno.
			j := i + 1
			for j < len(d.Bloques) && d.Bloques[j].Celda.Tabla == b.Celda.Tabla {
				j++
			}
			indice := func(k int) int { return i + k }
			if b.Celda.Tabla.EsColumnas() {
				// Unas columnas: `my-3`, que colapsa con los márgenes de al lado.
				if i > 0 {
					y += max(margenPrevio, margenColumnas)
				}
				alto, cajas := m.columnas(d.Bloques[i:j], indice, 0, y, ancho, v)
				m.Bloques = append(m.Bloques, cajas...)
				y += alto
				margenPrevio = margenColumnas
				i = j - 1
				continue
			}
			y += margenPrevio
			alto, cajas := m.tabla(d.Bloques[i:j], indice, y, ancho, v)
			m.Bloques = append(m.Bloques, cajas...)
			y += alto
			margenPrevio = 0
			i = j - 1
			continue
		}
		e := estiloBloqueDe(b, i == 0 || cj.primero, l)
		if b.Caja != nil {
			e.xBase = cj.x(b.Caja)
			e.x += e.xBase
			e.der += pxCaja
		}
		mt := e.mt
		if cj.primero {
			mt, cj.primero = 0, false
		}
		if esLista(b.Tipo) && !sigueLista(i, i-1) {
			mt = max(mt, margenLista)
		}
		if i > 0 {
			y += max(margenPrevio, mt) // colapso de márgenes entre hermanos
		} else {
			y += mt
		}
		mb := e.mb
		if esLista(b.Tipo) && !sigueLista(i, i+1) {
			mb = max(mb, margenLista)
		}
		if b.Tipo == Parrafo && b.Etiqueta == "p" && i == len(d.Bloques)-1 {
			mb = 0 // `last:mb-0`
		}
		// La numeración va POR NIVEL: una lista anidada cuenta desde uno y, al volver,
		// la de fuera sigue por donde iba.
		if esLista(b.Tipo) {
			n := min(max(b.Nivel, 1), len(numeros)) - 1
			if !sigueLista(i, i-1) {
				numeros = [8]int{}
			}
			for k := n + 1; k < len(numeros); k++ {
				numeros[k] = 0
			}
			if b.Tipo == Numerada {
				numeros[n]++
			} else {
				numeros[n] = 0
			}
			numero = numeros[n]
		}
		alto := m.bloque(i, b, e, y, ancho, numero, v)
		if b.Plegada && d.desplegado && len(m.Adornos) > 0 {
			if a := &m.Adornos[len(m.Adornos)-1]; a.Bloque == i && (a.Tipo == adornoVineta || a.Tipo == adornoNumero) {
				a.plegada = true
			}
		}
		m.Bloques = append(m.Bloques, CajaBloque{Y: y, Alto: alto, X: e.x, escalon: e.escalon})
		y += alto
		margenPrevio = mb
	}
	if cj.abierta != nil {
		y, margenPrevio = cj.cerrar(y)
	}
	m.FinContenido = y
	// El último margen de abajo se queda dentro del cuerpo: es un contexto propio.
	m.Alto = y + margenPrevio
	return m
}

// bloque maqueta un bloque desde `y` y devuelve su alto.
func (m *Maquetado) bloque(i int, b Bloque, e estiloBloque, y, ancho float32, numero int, v tema.Variante) float32 {
	switch b.Tipo {
	case Regla:
		m.Adornos = append(m.Adornos, Adorno{Tipo: adornoRegla, Bloque: i, X: e.xBase, Y: y, An: max(ancho-e.xBase-e.der, 1), Al: tema.Borde})
		return tema.Borde
	case BloqueOpaco:
		switch b.Etiqueta {
		case "table":
			return m.tablaOpaca(i, b, y, ancho, v)
		case opacoColumnas:
			// En un panel, con su sangría y su relleno, como el texto de al lado.
			return m.columnasOpacas(i, b, e.x, y, max(ancho-e.x-e.der, 1), v)
		case opacoSuelto:
			return m.sueltoOpaco(i, b, e.x, y, max(ancho-e.x-e.der, 1), v)
		}
	case Codigo:
		// El fondo va detrás del texto, con su relleno. Con lenguaje, su nombre va en una
		// franja de arriba, en `text-xs text-subtle`.
		inicio := len(m.Adornos)
		m.Adornos = append(m.Adornos, Adorno{Tipo: adornoFondo, Bloque: i, X: e.x - pxCodigo, Y: y})
		arriba := e.pyFondo
		if b.Lenguaje != "" {
			m.Adornos = append(m.Adornos, Adorno{Tipo: adornoEtiqueta, Bloque: i, X: e.x, Y: y + e.pyFondo, Texto: nombreLenguaje(b.Lenguaje), escalon: tema.TextoXS})
			arriba += tema.TextoXS.Linea + margenEtiquetaCodigo
		}
		if m.franjaCodigo {
			m.Adornos[inicio].Texto, arriba = b.Texto(), altoFranjaCodigo()
		}
		borde, primera := e.x-pxCodigo, len(m.Lineas)
		if b.Lineas {
			e.x = borde + sangriaCodigoLineas // `pl-13`: el código, detrás de los números
		}
		e.sinPartir = !b.Ajuste
		alto := m.lineas(i, b, e, y+arriba, ancho, v) + arriba + e.pyFondo
		if b.Lineas {
			m.numerarCodigo(i, b, primera, borde+anchoNumerosCodigo, e)
		}
		an := ancho - borde - (e.der - pxCodigo)
		m.Adornos[inicio].An, m.Adornos[inicio].Al = an, alto
		if e.sinPartir {
			m.ponerLado(i, primera, b.Lineas, borde, y, an, alto)
		}
		return alto
	default:
	}
	alto := m.lineas(i, b, e, y, ancho, v)
	switch b.Tipo {
	case Cita:
		fondoCita := tokens.SobreSRGB(tokens.ConAlfa(tema.Color("bg-subtle", v), 0.45), tema.Color("surface", v))
		m.Adornos = append(m.Adornos,
			Adorno{Tipo: adornoCaja, Bloque: i, X: e.xBase, Y: y, An: max(ancho-e.xBase-e.der, 0), Al: alto, color: fondoCita},
			Adorno{Tipo: adornoFilo, Bloque: i, X: e.xBase, Y: y, An: filoCita, Al: alto},
		)
	case Vineta, Numerada:
		primera := m.primeraLinea(i)
		a := Adorno{Tipo: adornoVineta, Bloque: i, X: e.x, Y: primera.Y, Al: primera.Alto, escalon: e.escalon}
		if b.Tipo == Numerada {
			a.Tipo, a.Texto = adornoNumero, strconv.Itoa(numero)+"."
		}
		if b.Lista == ListaDecisiones {
			a.Tipo = adornoDecision
		}
		m.Adornos = append(m.Adornos, a)
	case Tarea:
		primera := m.primeraLinea(i)
		m.Adornos = append(m.Adornos, Adorno{
			Tipo: adornoCasilla, Bloque: i, X: e.xBase, Y: y + (alto-LadoCasillaNativa)/2,
			An: LadoCasillaNativa, Al: LadoCasillaNativa, Marcada: b.Marcada, escalon: primera.escalon,
		})
	case Parrafo, Titulo, Codigo, Regla, BloqueOpaco:
	}
	return alto
}

func (m *Maquetado) primeraLinea(bloque int) LineaProsa {
	for _, l := range m.Lineas {
		if l.Bloque == bloque {
			return l
		}
	}
	return LineaProsa{}
}

// palabra es la unidad de reparto: letras seguidas SIN blanco, con el blanco que las
// sigue, partida en pedazos de un mismo estilo.
type pedazo struct {
	texto  string
	desde  int
	estilo estiloTrozo
	blanco bool // es el blanco de detrás
	salto  bool // `<br>`
	// corte dice que la línea se puede partir detrás de este pedazo aunque no haya
	// blanco: el código con ajuste se parte por cualquier letra (codigo.go).
	corte bool
	img   *imagenLinea
}

// corta dice si la línea se puede partir detrás del pedazo: un blanco, un salto o una
// letra de código con ajuste.
func (p pedazo) corta() bool { return p.blanco || p.salto || p.corte }

// ancho es lo que ocupa un pedazo en la línea.
func (p pedazo) ancho() float32 {
	if p.img != nil {
		return p.img.an
	}
	return medirTrozo(p.texto, p.estilo)
}

// letras son las que cuenta en el bloque: una imagen, una.
func (p pedazo) letras() int {
	if p.img != nil {
		return 1
	}
	return utf8.RuneCountInString(p.texto)
}

// lineas reparte el texto del bloque en líneas desde `y` y devuelve lo que ocupan. Un
// bloque vacío ocupa UNA línea: en la web un párrafo vacío (`<p><br></p>`) se ve.
func (m *Maquetado) lineas(i int, b Bloque, e estiloBloque, y, ancho float32, v tema.Variante) float32 {
	cabe := max(ancho-e.x-e.der, 1)
	pedazos := m.pedazosDe(b, e, v, cabe)
	var (
		fila   []pedazo
		x      float32
		alto   float32
		inicio = y
	)
	cerrar := func(fin int) {
		l := m.componer(i, fila, e, y, cabe, fin)
		m.Lineas = append(m.Lineas, l)
		y += l.Alto
		alto += l.Alto
		fila, x = nil, 0
	}
	pos := 0
	for k := 0; k < len(pedazos); {
		// La palabra: pedazos hasta un blanco o un salto (incluidos).
		fin := k
		var anchoPal, anchoSinBlanco float32
		for fin < len(pedazos) {
			p := pedazos[fin]
			w := p.ancho()
			if !p.blanco && !p.salto {
				anchoSinBlanco = anchoPal + w
			}
			anchoPal += w
			fin++
			if p.corta() {
				break
			}
		}
		palabra := pedazos[k:fin]
		if len(fila) > 0 && x+anchoSinBlanco > cabe && !e.sinPartir {
			cerrar(palabra[0].desde)
		}
		if x == 0 && anchoSinBlanco > cabe && !e.sinPartir {
			// Una palabra más larga que la línea se parte por letras (`break-words`).
			for _, p := range partirPalabra(palabra, cabe-x) {
				if len(fila) > 0 && x+p.ancho() > cabe && !p.blanco {
					cerrar(p.desde)
				}
				fila = append(fila, p)
				x += p.ancho()
			}
		} else {
			fila = append(fila, palabra...)
			x += anchoPal
		}
		last := palabra[len(palabra)-1]
		pos = last.desde + last.letras()
		if last.salto {
			cerrar(pos)
		}
		k = fin
	}
	if len(fila) > 0 || alto == 0 {
		cerrar(pos)
	}
	return y - inicio
}

// componer arma una línea con sus pedazos: los junta en trozos del mismo estilo, los
// alinea y calcula su caja.
func (m *Maquetado) componer(i int, fila []pedazo, e estiloBloque, y, cabe float32, fin int) LineaProsa {
	l := LineaProsa{Bloque: i, Y: y, Alto: e.escalon.Linea, escalon: e.escalon, Desde: fin, Hasta: fin}
	if len(fila) > 0 {
		l.Desde = fila[0].desde
	}
	var x float32
	for k := 0; k < len(fila); {
		p := fila[k]
		k++
		if p.salto {
			continue
		}
		hasta := p.desde + p.letras()
		if p.img == nil {
			// Measure the complete style run once, retaining its kerning. At
			// the editor's initial unbounded width this can be an entire large
			// signature; measuring every growing prefix made opening quadratic.
			var texto strings.Builder
			texto.WriteString(p.texto)
			for k < len(fila) {
				next := fila[k]
				if next.salto || next.img != nil || next.estilo != p.estilo || next.desde != hasta {
					break
				}
				texto.WriteString(next.texto)
				hasta += next.letras()
				k++
			}
			p.texto = texto.String()
		}
		w := p.ancho()
		l.Trozos = append(l.Trozos, Trozo{
			Texto: p.texto, X: x, Ancho: w, Desde: p.desde,
			Hasta: hasta, estilo: p.estilo, img: p.img,
		})
		x += w
		l.Hasta = hasta
	}
	// Los blancos del final no cuentan para alinear, igual que en el navegador.
	util := x
	if n := len(l.Trozos); n > 0 && l.Trozos[n-1].img == nil {
		t := l.Trozos[n-1]
		util = t.X + medirTrozo(strings.TrimRightFunc(t.Texto, unicode.IsSpace), t.estilo)
	}
	desp := e.x
	switch e.alinear {
	case "center":
		desp += max((cabe-util)/2, 0)
	case "right":
		desp += max(cabe-util, 0)
	}
	for k := range l.Trozos {
		l.Trozos[k].X += desp
	}
	l.X0, l.X1 = desp, desp+x
	// La línea base. Con una sola letra es la de la caja de línea del bloque, como en
	// `ColocarTexto`; con tamaños distintos o una imagen, la caja crece como en CSS: cada
	// trozo pide su media interlínea por encima y por debajo de la base (con el
	// `line-height` del bloque en proporción, que es como se hereda `leading-relaxed`), y
	// una imagen, su alto entero encima.
	razon := e.escalon.Linea / e.escalon.Tam
	arriba, abajo := metrica(e.escalon.Tam, e.escalon.Linea)
	for _, t := range l.Trozos {
		if t.img != nil {
			arriba = max(arriba, t.img.al)
			continue
		}
		a, b := metrica(t.estilo.escalon.Tam, t.estilo.escalon.Tam*razon)
		arriba, abajo = max(arriba, a-t.estilo.bajar), max(abajo, b+t.estilo.bajar)
	}
	l.Alto = max(l.Alto, arriba+abajo)
	l.Base = y + arriba
	return l
}

// metrica es lo que una letra de ese tamaño y esa interlínea ocupa por encima y por
// debajo de su línea base.
func metrica(tam, linea float32) (arriba, abajo float32) {
	arriba = (linea-altoFuenteDe(tam))/2 + ascensoLetra*tam
	return arriba, linea - arriba
}

// IBM Plex Sans, la letra de la interfaz y la de las notas (ADR 0092): 1025 de ascenso y
// 275 de descenso sobre 1000 (tabla hhea del .ttf de apps/nucleo/fuentes). La caja de la
// fuente es 1,3 em. Eran las de Figtree —0,95 y 1,2— y con ellas el texto, que el pintor
// cuelga de su ascenso REAL, caía 0,075 em por debajo de la línea base con la que se
// colocan el cursor, la selección, la viñeta y las rayas: un píxel a 14.
const (
	ascensoLetra = 1.025
	cajaLetra    = 1.3
	// La posición de las rayas (OS/2 y post) es la de `ui`: 0,31 em por encima de la base
	// y 0,095 por debajo.
	tachadoLetra   = ui.TachadoLetra
	subrayadoLetra = ui.SubrayadoLetra
)

func altoFuenteDe(tam float32) float32 { return tam * cajaLetra }

// pedazosDe convierte los tramos de un bloque en pedazos: cada tramo se parte en
// palabras y blancos, cada `<br>` es un pedazo de salto y cada imagen, uno a su medida
// (que no pasa de `cabe`, el `max-width: 100%`).
func (m *Maquetado) pedazosDe(b Bloque, e estiloBloque, v tema.Variante, cabe float32) []pedazo {
	var out []pedazo
	pos := 0
	// En una tarea, el blanco entre la casilla y su `<span>` es un hijo de un `flex` y el
	// navegador no lo pinta: cuenta como letra (el editor lo salta) pero no ocupa sitio.
	salta := inicioEditable(b)
	for _, t := range b.Tramos {
		if pos < salta {
			pos += largoTramo(t)
			continue
		}
		if t.Salto {
			out = append(out, pedazo{texto: "\n", desde: pos, salto: true})
			pos++
			continue
		}
		if t.Imagen != nil {
			out = append(out, pedazo{desde: pos, img: m.medirImagen(t.Imagen, cabe, v), estilo: estiloTramo(t, e, v)})
			pos++
			continue
		}
		est := estiloTramo(t, e, v)
		texto := t.Texto
		if e.mayus || est.mayus {
			texto = strings.ToUpper(texto)
		}
		renglones := []string{texto}
		if b.Tipo == Codigo {
			// En un `<pre>` el salto escrito es un salto (`white-space: pre`): la web
			// guarda así las líneas del código, y no con `<br>`.
			renglones = strings.Split(texto, "\n")
		}
		for k, renglon := range renglones {
			if k > 0 {
				out = append(out, pedazo{texto: "\n", desde: pos, salto: true})
				pos++
			}
			partes, emojis := trozosEmoji(renglon)
			for n, parte := range partes {
				if emojis[n] {
					conEmoji := est
					conEmoji.emoji = true
					out = append(out, pedazo{texto: parte, desde: pos, estilo: conEmoji})
					pos += utf8.RuneCountInString(parte)
					continue
				}
				for _, trozo := range partirBlancos(parte) {
					out = append(out, pedazo{texto: trozo, desde: pos, estilo: est, blanco: strings.TrimSpace(trozo) == ""})
					pos += utf8.RuneCountInString(trozo)
				}
			}
		}
	}
	if b.Tipo == Codigo && b.Ajuste {
		return letraALetra(out) // se parte por cualquier letra (codigo.go)
	}
	return out
}

// partirBlancos parte un texto en letras y blancos alternos, sin perder nada.
func partirBlancos(s string) []string {
	var out []string
	inicio, blanco := 0, false
	for i, r := range s {
		es := unicode.IsSpace(r)
		if i > 0 && es != blanco {
			out = append(out, s[inicio:i])
			inicio = i
		}
		blanco = es
	}
	if inicio < len(s) {
		out = append(out, s[inicio:])
	}
	return out
}

// partirPalabra parte una palabra demasiado larga letra a letra, en pedazos que caben.
func partirPalabra(palabra []pedazo, cabe float32) []pedazo {
	var out []pedazo
	for _, p := range palabra {
		if p.blanco || p.salto || p.img != nil {
			out = append(out, p)
			continue
		}
		r := []rune(p.texto)
		desde := 0
		for desde < len(r) {
			hasta := desde + 1
			for hasta < len(r) && medirTrozo(string(r[desde:hasta+1]), p.estilo) <= cabe {
				hasta++
			}
			out = append(out, pedazo{texto: string(r[desde:hasta]), desde: p.desde + desde, estilo: p.estilo})
			desde = hasta
		}
	}
	return out
}

// estiloTramo resuelve las marcas de un tramo sobre el estilo de su bloque.
func estiloTramo(t Tramo, e estiloBloque, v tema.Variante) estiloTrozo {
	s := estiloTrozo{escalon: e.escalon, peso: e.peso, mono: e.mono, tinta: tema.Color(e.tinta, v), mayus: e.mayus}
	aplicarMarcasTramo(&s, t, e, v)
	s.tachado = s.tachado || e.tachado || t.TachadoCSS
	if t.NegritaCSS {
		s.peso = ui.Negrita
	}
	if t.CursivaCSS {
		s.cursiva = true
	}
	if t.SubrayadoCSS {
		s.subrayado = true
	}
	estiloEspecial(&s, t, e, v)
	if t.Enlace != "" {
		s.enlace, s.subrayado, s.href = true, !t.SinSubrayarCSS, t.Enlace
		s.tinta = tema.Color("primary-text", v)
		if _, es := hashtagDe(t.Enlace); es {
			// Un #hashtag se lee como etiqueta, no como enlace (`a.notes-hashtag`):
			// medio y sin subrayar.
			s.subrayado, s.peso = false, max(s.peso, ui.Medio)
		}
	}
	// Casi ningún tramo lleva color: sin él no se llama a `ParseColor`, que con la
	// cadena vacía hacía todo su trabajo para decir que no.
	if t.Color != "" {
		if c, ok := tokens.ParseColor(t.Color); ok {
			s.tinta = c
		}
	}
	if t.Fondo != "" {
		if c, ok := tokens.ParseColor(t.Fondo); ok {
			s.fondo = c
			if t.Enlace != "" && s.pxFondo == 0 {
				s.pxFondo = tema.Espacio(1.5)
			}
		}
	}
	if tam, ok := tamanoCSS(t.Tamano, e.escalon.Tam); ok {
		s.escalon = tema.Escalon{Tam: tam, Linea: tam * e.escalon.Linea / e.escalon.Tam}
	}
	if monoespaciada(t.Fuente) {
		s.mono = true
	}
	return s
}

func aplicarMarcasTramo(s *estiloTrozo, t Tramo, e estiloBloque, v tema.Variante) {
	for _, marca := range t.Marcas {
		switch marca {
		case "b", "strong":
			s.peso = ui.Negrita
		case "i", "em":
			s.cursiva = true
		case "u":
			s.subrayado = true
		case "s", "strike", "del":
			s.tachado = true
		case "mark":
			s.fondo, s.pxFondo = resaltadoClaro, pxResaltado
			if v == tema.Oscuro {
				s.fondo = resaltadoOscuro
			}
		case "sub", "sup":
			subirBajar(s, marca == "sub")
		case "code":
			if !e.mono { // dentro de `pre` el código no lleva su fondo
				s.mono, s.codigoLn = true, true
				s.fondo, s.pxFondo = tema.Color("bg-subtle", v), pxCodigoLinea
				s.escalon = tema.Escalon{Tam: e.escalon.Tam * 0.92, Linea: e.escalon.Linea}
			}
		}
	}
}

// subirBajar es el `<sub>` (abajo) o el `<sup>`: lo de Chromium, `font-size: smaller`
// (÷1,2) y la base corrida un quinto del tamaño de fuera hacia abajo, o un tercio hacia
// arriba, más un píxel.
func subirBajar(s *estiloTrozo, abajo bool) {
	tam := s.escalon.Tam
	if abajo {
		s.bajar += tam/5 + 1
	} else {
		s.bajar -= tam/3 + 1
	}
	s.escalon = tema.Escalon{Tam: tam / 1.2, Linea: s.escalon.Linea}
}

// tamanoCSS lee un `font-size` sobre el tamaño `base` de su bloque: px, pt, em, rem, % y
// las palabras de CSS (con los px de Chromium).
func tamanoCSS(v string, base float32) (float32, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	palabras := map[string]float32{
		"xx-small": 9, "x-small": 10, "small": 13, "medium": 16,
		"large": 18, "x-large": 24, "xx-large": 32, "xxx-large": 48,
	}
	if px, ok := palabras[v]; ok {
		return px, true
	}
	for _, u := range []struct {
		sufijo string
		por    float32
	}{{"rem", tema.Rem}, {"px", 1}, {"pt", 4.0 / 3}, {"em", base}, {"%", base / 100}} {
		if n, ok := strings.CutSuffix(v, u.sufijo); ok {
			f, err := strconv.ParseFloat(strings.TrimSpace(n), 32)
			if err != nil || f <= 0 {
				return 0, false
			}
			return float32(f) * u.por, true
		}
	}
	return 0, false
}

// monoespaciada dice si un `font-family` pide letra de ancho fijo.
//
// ponytail: de las seis de la barra de Mail solo se distingue la monoespaciada (Courier
// New); Arial, Georgia, Times, Verdana y Tahoma se pintan con la letra de la interfaz, porque la app no
// lleva fuentes con remates. Se escriben tal cual y el destinatario las ve bien; embeber
// una con remates (una OFL) si alguien echa en falta verlas aquí.
func monoespaciada(familia string) bool {
	f := strings.ToLower(familia)
	return strings.Contains(f, "monospace") || strings.Contains(f, "courier") || strings.Contains(f, "mono")
}

// ladoImagenRota es el hueco de una imagen que no se tiene (todavía) y no dice su tamaño:
// el icono de imagen rota de Chromium.
const ladoImagenRota = 16

// medirImagen da la caja de un `<img>`: sus `width`/`height` si los trae, o los de la
// imagen; y si es más ancha que la línea, a lo ancho y en proporción.
func (m *Maquetado) medirImagen(attrs []html.Attribute, cabe float32, v tema.Variante) *imagenLinea {
	st := attr(attrs, "style")
	an := px(attr(attrs, "width"))
	if an == 0 {
		an = px(propiedad(st, "width"))
	}
	al := px(attr(attrs, "height"))
	if al == 0 {
		al = px(propiedad(st, "height"))
	}
	im := &imagenLinea{src: attr(attrs, "src"), alt: strings.TrimSpace(attr(attrs, "alt")), an: an, al: al}
	if m.imagenes != nil {
		im.img = m.imagenes(attr(attrs, "src"))
	}
	if im.img != nil {
		t := im.img.Bounds().Size()
		w, h := float32(t.X), float32(t.Y)
		switch {
		case im.an == 0 && im.al == 0:
			im.an, im.al = w, h
		case im.an == 0 && h > 0:
			im.an = im.al * w / h
		case im.al == 0 && w > 0:
			im.al = im.an * h / w
		}
	}
	if im.an <= 0 || im.al <= 0 {
		im.an, im.al = ladoImagenRota, ladoImagenRota
	}
	if im.an > cabe {
		im.an, im.al = cabe, im.al*cabe/im.an
	}
	im.foto = fyne.NewSize(im.an, im.al)
	if m.pie != nil {
		im.ponerPie(m.pie(im.alt), cabe, v)
	}
	return im
}

// caraDe es la fuente de un estilo: las caras de la interfaz y, para el código, la monoespaciada
// del tema.
func caraDe(s estiloTrozo) (fyne.Resource, fyne.TextStyle) {
	switch {
	case s.emoji:
		return caraEmoji(), fyne.TextStyle{}
	case s.mono:
		return nil, fyne.TextStyle{Monospace: true}
	case s.cursiva:
		return tema.Cursiva, fyne.TextStyle{}
	}
	return s.peso.Cara(), fyne.TextStyle{}
}

// medirTrozo es el ancho de un texto con ese estilo, relleno del fondo incluido.
func medirTrozo(texto string, s estiloTrozo) float32 {
	if texto == "" {
		return 0
	}
	cara, estilo := caraDe(s)
	tam, _ := fyne.CurrentApp().Driver().RenderedTextSize(texto, s.escalon.Tam, estilo, cara)
	if s.separado() {
		return max(tam.Width+s.separacion(texto), 0)
	}
	return tam.Width
}

// tamEn es el tamaño de la letra de delante de `pos` en la línea (la que da estilo a lo
// que se escribe): el alto del cursor.
// El código en línea no cuenta (su 0,92 em no achica el cursor, como en el navegador).
func (l LineaProsa) tamEn(pos int) float32 {
	for k, t := range l.Trozos {
		if t.img == nil && !t.estilo.codigoLn && (pos > t.Desde || k == 0) && pos <= t.Hasta {
			return t.estilo.escalon.Tam
		}
	}
	return l.escalon.Tam
}

// XDe es la X de la letra `pos` del bloque en esa línea: donde va el cursor.
func (l LineaProsa) XDe(pos int) float32 {
	if len(l.Trozos) == 0 || pos <= l.Desde {
		if len(l.Trozos) > 0 {
			return l.Trozos[0].X
		}
		return l.X0
	}
	for _, t := range l.Trozos {
		if pos >= t.Desde && pos <= t.Hasta {
			if t.img != nil {
				return t.X + float32(pos-t.Desde)*t.Ancho
			}
			r := []rune(t.Texto)
			return t.X + medirTrozo(string(r[:pos-t.Desde]), t.estilo)
		}
	}
	u := l.Trozos[len(l.Trozos)-1]
	return u.X + u.Ancho
}

// PosEn es la letra del bloque más cercana a la X dada en esa línea: el clic.
func (l LineaProsa) PosEn(x float32) int {
	if len(l.Trozos) == 0 {
		return l.Desde
	}
	mejor, dist := l.Desde, float32(1e9)
	for _, t := range l.Trozos {
		r := []rune(t.Texto)
		if t.img != nil {
			r = []rune{Objeto}
		}
		for k := 0; k <= len(r); k++ {
			px := t.X + float32(k)*t.Ancho
			if t.img == nil {
				px = t.X + medirTrozo(string(r[:k]), t.estilo)
			}
			d := px - x
			if d < 0 {
				d = -d
			}
			if d < dist {
				mejor, dist = t.Desde+k, d
			}
		}
	}
	// El salto de un `<br>` al final de la línea no es una posición en la que quedarse.
	return min(mejor, l.Hasta)
}

// letraEn es PosEn sin salirse de la línea `i`: ver finDe.
func (m *Maquetado) letraEn(i int, x float32) int {
	return min(m.Lineas[i].PosEn(x), m.finDe(i))
}

// finDe es la última posición de la línea `i`. Si la parte un blanco es la de delante de él,
// como en el navegador: la de detrás es ya la primera de la línea siguiente.
func (m *Maquetado) finDe(i int) int {
	l := m.Lineas[i]
	n := len(l.Trozos)
	if n == 0 || i+1 >= len(m.Lineas) || m.Lineas[i+1].Bloque != l.Bloque || m.Lineas[i+1].Desde != l.Hasta {
		return l.Hasta
	}
	if r, _ := utf8.DecodeLastRuneInString(l.Trozos[n-1].Texto); !unicode.IsSpace(r) {
		return l.Hasta
	}
	return max(l.Hasta-1, l.Desde)
}

// Prosa es el cuerpo de una nota en LECTURA: el documento maquetado y pintado.
//
// Pulsarla es empezar a escribir (`onEdit` de la web), salvo sobre un enlace, que se
// sigue. Es un widget por la regla 1: se pulsa y se anuncia (con el texto entero).
type Prosa struct {
	widget.BaseWidget

	Doc *Documento
	// Llenar es la tarjeta estirada: la prosa crece hasta el alto que le den.
	Llenar bool
	// Marca es lo que se pinta con el documento vacío (`note.placeholder`).
	Marca string
	// Letra es la del cuerpo; nil, la de siempre (ver Letra).
	Letra *Letra

	AlPulsar func()
	// AlPulsarEn, si está, es lo mismo sabiendo sobre qué letra se ha pulsado.
	AlPulsarEn func(Pos)
	AlEnlace   func(href string)
	// AlPasarEnlace dice qué enlace hay bajo el puntero, y "" al salir de él.
	AlPasarEnlace func(href string)
	hrefEncima    string
	// Enlaces, si está, los pone en el tabulador (enlaces_prosa.go). Al leer una nota no se
	// usa: su tarjeta es una sola parada.
	Enlaces *ui.EnlacesDeTexto
	// AlImagen amplía una imagen del cuerpo y AlCopiarCodigo copia un bloque de código: son
	// botones de verdad encima de la prosa (lectura.go). Sin ellos no salen.
	AlImagen       func(img image.Image, alt string)
	AlCopiarCodigo func(codigo string)
	botones        botonesLectura
	// AlPlegar pliega o despliega el elemento de lista i: pulsar su viñeta (plegar.go).
	// Sin él, la viñeta es texto.
	AlPlegar func(i int)
	// AlMarcarTarea marca o desmarca la casilla de una tarea del cuerpo en lectura.
	AlMarcarTarea func(bloque int, marcada bool)
	// AlCambiarAlto avisa a quien aloja la prosa cuando cambia su altura al leer
	// (p. ej. al abrir o cerrar un desplegable) para invalidar medidas y recolocar.
	AlCambiarAlto func()
	// Previa da la ficha de un enlace a otra nota (previa.go): la vista previa y si ya
	// está; si no, llama a `listo` cuando llegue. tr traduce sus textos.
	Previa func(href string, listo func()) (VistaPrevia, bool)
	tr     *i18n.Translator

	maq   *Maquetado
	ancho float32
	// memo son los dos últimos maquetados (el de medir, en claro, y el de pintar) con lo
	// que los decide: `MinSize` y `Layout` los piden muchas veces al mismo ancho, y
	// maquetar es partir y medir cada palabra del documento.
	memo [2]maqMemo
	// encima es el puntero sobre la prosa: enciende el fondo del aviso de nota vacía.
	encima bool
	// hrefPrevia es el enlace bajo el puntero; relojPrevia, el retardo antes de abrir su
	// ficha, y ficha, la ficha abierta.
	hrefPrevia  string
	relojPrevia *time.Timer
	ficha       *flotante
	// portal es donde va la ficha para que no la tape la tarjeta de debajo (flotante.go).
	portal *portal
	// Pagina es el desplazador de la página, que se lleva la rueda vertical sobre los
	// bloques de código que se desplazan de lado (lados, codigo.go); sin él, esa rueda
	// desplaza el bloque.
	Pagina func() fyne.Scrollable
	lados  ladosCodigo
	// elector deja elegir texto (elegir.go) y capaElector es el objeto que se coloca; nil, no
	// se elige. enEnlace, que el puntero está sobre uno: la mano del cursor.
	elector     *ui.Elector
	capaElector fyne.CanvasObject
	enEnlace    bool
}

var (
	_ fyne.Widget   = (*Prosa)(nil)
	_ fyne.Tappable = (*Prosa)(nil)
)

// NuevaProsa crea el cuerpo de un documento.
func NuevaProsa(d *Documento) *Prosa {
	p := &Prosa{Doc: d}
	p.ExtendBaseWidget(p)
	p.lados = ladosCodigo{repintar: p.Refresh, pagina: func() fyne.Scrollable {
		if p.Pagina == nil {
			return nil
		}
		return p.Pagina()
	}}
	return p
}

// AltoPara es lo que ocupa a ese ancho: `min-h-[24px]` como suelo.
//
// Sin ancho todavía (0: no se ha colocado) se mide SIN repartir: repartir en una columna
// de un píxel pondría cada letra en su línea y el mínimo saldría de cientos de píxeles.
func (p *Prosa) AltoPara(ancho float32) float32 {
	if ancho <= 0 {
		ancho = 1e6
	}
	return max(p.maquetar(ancho, tema.Claro).Alto, 24)
}

// anchoLienzo devuelve el ancho de la ventana que contiene a `o`, o 0 si no está
// montado todavía en ningún lienzo (`Size().Width <= 0` evita el fallback de
// `testDriver.CanvasForObject` sobre objetos sueltos sin ventana).
func anchoLienzo(o fyne.CanvasObject) float32 {
	if o == nil || o.Size().Width <= 0 {
		return 0
	}
	if app := fyne.CurrentApp(); app != nil && app.Driver() != nil {
		if c := app.Driver().CanvasForObject(o); c != nil {
			if _, tam := c.InteractiveArea(); tam.Width > 0 {
				return tam.Width
			}
			if s := c.Size(); s.Width > 0 {
				return s.Width
			}
		}
	}
	return 0
}

// maqMemo es un maquetado con su documento, ancho, ventana, variante y letra.
type maqMemo struct {
	doc     *Documento
	ancho   float32
	ventana float32
	v       tema.Variante
	letra   Letra
	con     bool // con Letra pedida
	m       *Maquetado
}

// maquetar es `Maquetar` recordando los dos últimos: el documento no cambia en su sitio
// (plegar y editar hacen una copia), así que el mismo documento al mismo ancho, con la
// misma ventana, variante y letra, se maqueta igual.
func (p *Prosa) maquetar(ancho float32, v tema.Variante) *Maquetado {
	ventana := anchoLienzo(p)
	clave := maqMemo{doc: p.Doc, ancho: ancho, ventana: ventana, v: v}
	if p.Letra != nil {
		clave.letra, clave.con = *p.Letra, true
	}
	for i := range p.memo {
		if m := p.memo[i]; m.m != nil && m.doc == clave.doc && m.ancho == ancho && m.ventana == ventana && m.v == v && m.con == clave.con && m.letra == clave.letra {
			return m.m
		}
	}
	clave.m = maquetarEn(p.Doc, ancho, ventana, v, p.letras()...)
	p.memo[1], p.memo[0] = p.memo[0], clave
	return clave.m
}

// letras es la Letra pedida, como argumento de Maquetar.
func (p *Prosa) letras() []Letra {
	if p.Letra == nil {
		return nil
	}
	return []Letra{*p.Letra}
}

// AccessibilityLabel es el texto entero de la nota.
func (p *Prosa) AccessibilityLabel() string {
	var b strings.Builder
	for i, bl := range p.Doc.Bloques {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(bl.Texto())
	}
	return b.String()
}

// AccessibilityRole: se lee como texto.
func (p *Prosa) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

// Tapped sigue el enlace de debajo, si lo hay, y si no empieza a escribir. Sobre la viñeta
// de un elemento con sublista, la pliega o la despliega.
func (p *Prosa) Tapped(e *fyne.PointEvent) {
	if c := p.cabeceraEn(e.Position); c != nil {
		// El título de un desplegable lo abre o lo cierra, como el `<summary>` de la web.
		p.Doc.alternarAlLeer(c)
		p.memo = [2]maqMemo{}
		p.Refresh()
		llamar0(p.AlCambiarAlto)
		return
	}
	if p.AlMarcarTarea != nil && p.maq != nil {
		slop := float32(4)
		if ui.EsTactil() {
			slop = 10
		}
		for _, a := range p.maq.Adornos {
			if a.Tipo == adornoCasilla && e.Position.X >= a.X-slop && e.Position.X <= a.X+a.An+min(slop, 6) && e.Position.Y >= a.Y-slop && e.Position.Y <= a.Y+a.Al+slop {
				p.AlMarcarTarea(a.Bloque, !a.Marcada)
				return
			}
		}
	}
	if p.AlPlegar != nil && p.maq != nil {
		if i := p.maq.viñetaEn(e.Position.X, e.Position.Y); i >= 0 && p.Doc.tieneSublista(i) {
			p.AlPlegar(i)
			return
		}
	}
	if href := p.enlaceEn(e.Position); href != "" && p.AlEnlace != nil {
		p.cerrarPrevia()
		p.AlEnlace(href)
		return
	}
	if p.AlPulsarEn != nil && p.maq != nil {
		if q, ok := p.maq.posEn(e.Position.X, e.Position.Y); ok {
			p.AlPulsarEn(q)
			return
		}
	}
	llamar0(p.AlPulsar)
}

// cabeceraEn es el desplegable cuyo título está bajo el punto, si lo hay. Incluye el
// relleno propio de la caja (`pxCaja`, `pyCaja`) y, en táctil cuando está plegado, un
// margen vertical de 44 px para que un toque en el borde despliegue en vez de abrir edición.
func (p *Prosa) cabeceraEn(pos fyne.Position) *Caja {
	if p.maq == nil || p.Doc == nil {
		return nil
	}
	for _, a := range p.maq.Adornos {
		if a.Tipo != adornoCabecera || a.caja == nil {
			continue
		}
		y0, y1 := a.Y-pyCaja, a.Y+a.Al+pyCaja
		if ui.EsTactil() && !p.Doc.abiertaAlLeer(a.caja) && y1-y0 < ui.SueloTactilBarra {
			extra := (ui.SueloTactilBarra - (y1 - y0)) / 2
			y0 -= extra
			y1 += extra
		}
		if pos.X >= a.X-pxCaja && pos.X <= a.X+a.An+pxCaja && pos.Y >= y0 && pos.Y <= y1 {
			return a.caja
		}
	}
	return nil
}

// Cursor es el de texto cuando se puede escribir, como el `cursor-text` de la web, y la mano
// sobre un enlace que se puede seguir.
func (p *Prosa) Cursor() desktop.Cursor {
	if p.enEnlace {
		return desktop.PointerCursor
	}
	if p.AlPulsar != nil {
		return desktop.TextCursor
	}
	return desktop.DefaultCursor
}

// enlaceEn es el `href` del trozo bajo ese punto.
func (p *Prosa) enlaceEn(pos fyne.Position) string {
	if p.maq == nil {
		return ""
	}
	for _, l := range p.maq.Lineas {
		if pos.Y < l.Y || pos.Y > l.Y+l.Alto {
			continue
		}
		if p.maq.xEnLinea(l, pos.X) != pos.X {
			continue // fuera de la caja de su bloque de código: no se ve
		}
		for _, t := range l.Trozos {
			if t.estilo.href != "" && pos.X >= t.X && pos.X <= t.X+t.Ancho {
				return t.estilo.href
			}
		}
	}
	for _, z := range p.maq.zonas {
		// El relleno de un botón de un correo también es el botón.
		if z.href != "" && pos.X >= z.x && pos.X <= z.x+z.an && pos.Y >= z.y && pos.Y <= z.y+z.al {
			return z.href
		}
	}
	return ""
}

// CreateRenderer: los objetos se rehacen en cada Layout, que es cuando se sabe el ancho.
func (p *Prosa) CreateRenderer() fyne.WidgetRenderer {
	r := &prosaRenderer{p: p}
	return r
}

type prosaRenderer struct {
	p       *Prosa
	objetos []fyne.CanvasObject
}

func (r *prosaRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, r.p.AltoPara(max(r.p.ancho, r.p.Size().Width)))
}

func (r *prosaRenderer) Objects() []fyne.CanvasObject {
	if r.p.ficha != nil && r.p.portal == nil {
		return append(r.objetos[:len(r.objetos):len(r.objetos)], r.p.ficha)
	}
	return r.objetos
}
func (r *prosaRenderer) Destroy() {}

func (r *prosaRenderer) Layout(t fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.p.ancho = t.Width
	m := r.p.maquetar(t.Width, v)
	xs := r.p.lados.colocar(m, fyne.Position{})
	r.p.maq = m.corrido(xs)
	botones := r.p.botonesDeLectura()
	objs, de := pintarProsa(r.p.maq, v, deLado{})
	r.objetos = r.p.lados.repartir(objs, de, xs)
	if r.p.Doc.Vacio() && r.p.Marca != "" {
		r.objetos = append(r.objetos, r.p.marca(t, v)...)
	}
	r.objetos = append(r.objetos, botones...)
	if e := r.p.capaElector; e != nil {
		// Lo primero: lo elegido se pinta debajo de las letras, y los botones quedan encima.
		r.objetos = append([]fyne.CanvasObject{e}, r.objetos...)
		e.Move(fyne.Position{})
		e.Resize(t)
		e.Refresh()
	}
	if e := r.p.Enlaces; e != nil {
		e.Colocar(r.p.enlacesColocados(), t)
		r.objetos = append(r.objetos, e)
	}
}

// Medidas del aviso de nota vacía: el lápiz de 16, `gap-2` hasta el texto y `-mx-2 px-2`
// del fondo al pasar por encima.
const (
	LadoLapizMarca  = 16
	HuecoLapizMarca = 2 * 0.25 * tema.Rem
	SangriaMarca    = 2 * 0.25 * tema.Rem
)

// marca es el aviso de la nota vacía (`note.placeholder`). Si se puede escribir, lleva el
// lápiz delante y un fondo al pasar por encima, para que se lea como un sitio donde
// pulsar y no como un texto gris más; y el fondo ocupa todo lo que mida la prosa, que en
// la hoja de un árbol es el panel entero.
func (p *Prosa) marca(t fyne.Size, v tema.Variante) []fyne.CanvasObject {
	e := laLetra(p.letras()).Escalon
	tinta := "text-subtle"
	if p.encima {
		tinta = "text"
	}
	m := ui.Texto(p.Marca, e, ui.Normal, tema.Color(tinta, v))
	if p.AlPulsar == nil {
		ui.ColocarTexto(m, e, 0, 0)
		return []fyne.CanvasObject{m}
	}
	var out []fyne.CanvasObject
	if p.encima {
		out = append(out, rect(tema.Color("bg-subtle", v), -SangriaMarca, 0, t.Width+2*SangriaMarca, max(t.Height, 24), tema.RadioMD))
	}
	lapiz := iconos.Trazo(iconos.Lapiz, LadoLapizMarca, tinta, v).Objeto()
	lapiz.Resize(fyne.NewSize(LadoLapizMarca, LadoLapizMarca))
	lapiz.Move(fyne.NewPos(0, max((e.Linea-LadoLapizMarca)/2, 0)))
	ui.ColocarTexto(m, e, LadoLapizMarca+HuecoLapizMarca, 0)
	return append(out, lapiz, m)
}

func (r *prosaRenderer) Refresh() {
	r.Layout(r.p.Size())
	canvas.Refresh(r.p)
}

// PintarProsa convierte un maquetado en objetos de lienzo, ya colocados.
func PintarProsa(m *Maquetado, v tema.Variante) []fyne.CanvasObject {
	out, _ := pintarProsa(m, v, nil)
	return out
}

// pintarProsa es PintarProsa que apunta en deLado (si no es nil) lo que pinta cada línea
// de un bloque de código que se desplaza de lado (codigo.go).
func pintarProsa(m *Maquetado, v tema.Variante, deLado deLado) ([]fyne.CanvasObject, deLado) {
	var out []fyne.CanvasObject
	for _, a := range m.Adornos {
		out = append(out, pintarAdorno(a, v)...)
	}
	for _, l := range m.Lineas {
		for _, t := range l.Trozos {
			out = append(out, deLado.de(l, pintarTrozo(l, t, v)...)...)
		}
	}
	return out, deLado
}

// pintarProsaEnCapas es PintarProsa partida en dos: los fondos (el de un bloque de
// código, el de una celda, el del `<code>` o el `<mark>` en línea) y lo que va delante.
// El editor mete entre las dos los velos de «Buscar en la nota» y la selección, que en
// la web se pintan por encima de los fondos y por debajo del texto. Lo de las líneas de
// un bloque que se desplaza de lado queda apuntado en deLado.
func pintarProsaEnCapas(m *Maquetado, v tema.Variante, deLado deLado) (fondos, delante []fyne.CanvasObject) {
	for _, a := range m.Adornos {
		if a.Tipo == adornoFondo || a.Tipo == adornoCaja || a.Tipo == adornoPanel {
			fondos = append(fondos, pintarAdorno(a, v)...)
		} else {
			delante = append(delante, pintarAdorno(a, v)...)
		}
	}
	for _, l := range m.Lineas {
		for _, t := range l.Trozos {
			objs := deLado.de(l, pintarTrozo(l, t, v)...)
			if t.img == nil && t.estilo.fondo.A > 0 {
				fondos, objs = append(fondos, objs[0]), objs[1:]
			}
			delante = append(delante, objs...)
		}
	}
	return fondos, delante
}

func rect(c color.NRGBA, x, y, an, al, radio float32) *canvas.Rectangle {
	r := canvas.NewRectangle(c)
	r.CornerRadius = radio
	r.Move(fyne.NewPos(x, y))
	r.Resize(fyne.NewSize(an, al))
	return r
}

func pintarAdorno(a Adorno, v tema.Variante) []fyne.CanvasObject {
	switch a.Tipo {
	case adornoRegla:
		return []fyne.CanvasObject{rect(tema.Color("border", v), a.X, a.Y, a.An, a.Al, 0)}
	case adornoFilo:
		acento := tokens.SobreSRGB(tokens.ConAlfa(tema.Color("primary", v), 0.45), tema.Color("surface", v))
		return []fyne.CanvasObject{rect(acento, a.X, a.Y, a.An, a.Al, 1.5)}
	case adornoFondo:
		r := rect(tema.Color("bg-subtle", v), a.X, a.Y, a.An, a.Al, tema.RadioLG)
		r.StrokeColor, r.StrokeWidth = tema.Color("border", v), tema.Borde
		return []fyne.CanvasObject{r}
	case adornoVineta:
		// El `disc` de Chromium: un círculo de 0,4 em, a 0,75 em del texto y centrado
		// en la altura de la x.
		d := a.escalon.Tam * 0.4
		cx := a.X - a.escalon.Tam*0.75
		cy := a.Y + (a.Al-altoFuenteDe(a.escalon.Tam))/2 + ascensoLetra*a.escalon.Tam - 0.26*a.escalon.Tam
		return []fyne.CanvasObject{rect(tema.Color(tintaVineta(a), v), cx-d/2, cy-d/2, d, d, d/2)}
	case adornoNumero:
		// «1. » acaba donde empieza el texto: el número y su espacio van por fuera.
		est := estiloTrozo{escalon: a.escalon}
		w := medirTrozo(a.Texto+" ", est)
		t := ui.Texto(a.Texto, a.escalon, ui.Normal, tema.Color(tintaVineta(a), v))
		ui.ColocarTexto(t, a.escalon, a.X-w, a.Y)
		return []fyne.CanvasObject{t}
	case adornoCasilla:
		return casillaNativa(a, v)
	case adornoCaja:
		return []fyne.CanvasObject{rect(a.color, a.X, a.Y, a.An, a.Al, 0)}
	case adornoPanel, adornoIcono, adornoCabecera, adornoDecision, adornoEtiqueta:
		return pintarAdornoRico(a, v)
	case adornoGuia, adornoNumeroFila, adornoLineas:
		return pintarAdornoNuevo(a, v)
	case adornoCorreo:
		return pintarAdornoCorreo(a, v)
	}
	return nil
}

// casillaNativa es el `<input type=checkbox>` de Chromium con `accent-primary`, 16 × 16:
// la pieza de Chromium de `ui`, la misma que la del ERP y la de CertiPDF.
func casillaNativa(a Adorno, v tema.Variante) []fyne.CanvasObject {
	p := ui.NuevaPiezaCasilla(a.An, false, false, v)
	p.Colocar(fyne.NewPos(a.X, a.Y))
	p.Pintar(ui.EstadoCasilla{Marcada: a.Marcada}, v)
	return p.Objetos()
}

// pintarTrozo pinta un trozo: su fondo (resaltado o código), el texto y sus rayas; o la
// imagen, apoyada en la línea base.
func pintarTrozo(l LineaProsa, t Trozo, v tema.Variante) []fyne.CanvasObject {
	s := t.estilo
	l.Base += s.bajar // `<sub>` y `<sup>`: su propia línea base
	if t.img != nil && t.img.rota {
		return pintarSinFoto(l, t, v)
	}
	if t.img != nil {
		y := l.Base - t.img.al
		if t.img.pie != nil {
			pie := t.img.pintarPie(t.X, y, v)
			foto := *t.img
			foto.pie, foto.an, foto.al = nil, foto.foto.Width, foto.foto.Height
			l.Base += foto.al - t.img.al
			t.img = &foto
			return append(pintarTrozo(l, t, v), pie...)
		}
		if t.img.aparte {
			return nil
		}
		if t.img.img == nil {
			// La que no se tiene: un hueco con su borde y, si cabe, el texto `alt` para que
			// los boletines con banners sigan siendo legibles antes de cargar imágenes.
			hueco := rect(tema.Color("bg-subtle", v), t.X, y, t.img.an, t.img.al, tema.RadioSM)
			hueco.StrokeColor, hueco.StrokeWidth = tema.Color("border", v), 1
			if t.img.alt != "" && t.img.an >= 48 && t.img.al >= tema.TextoXS.Linea+4 {
				padX := tema.Espacio(2)
				et := ui.Texto(t.img.alt, tema.TextoXS, ui.Normal, tema.Color("text-muted", v))
				ui.Truncar(et, t.img.alt, tema.TextoXS, ui.Normal, max(t.img.an-2*padX, 8))
				ui.ColocarTexto(et, tema.TextoXS, t.X+padX, y+(t.img.al-tema.TextoXS.Linea)/2)
				return []fyne.CanvasObject{hueco, et}
			}
			return []fyne.CanvasObject{hueco}
		}
		if t.img.redondo != [4]float32{} {
			return pintarFotoRedonda(t.img, t.X, y)
		}
		if svg, ok := t.img.img.(*SVG); ok {
			im := canvas.NewRaster(func(w, h int) image.Image { return svg.A(w, h, s.tinta) })
			im.Move(fyne.NewPos(t.X, y))
			im.Resize(fyne.NewSize(t.img.an, t.img.al))
			return []fyne.CanvasObject{im}
		}
		im := &canvas.Image{FillMode: canvas.ImageFillStretch}
		ponerFoto(im, t.img.img)
		im.ScaleMode = canvas.ImageScaleSmooth
		im.Move(fyne.NewPos(t.X, y))
		im.Resize(fyne.NewSize(t.img.an, t.img.al))
		return []fyne.CanvasObject{im}
	}
	var out []fyne.CanvasObject
	if s.fondo.A > 0 {
		// El fondo en línea cubre la caja de la FUENTE (no la de línea) con su relleno.
		alto := altoFuenteDe(s.escalon.Tam)
		arriba := l.Base - ascensoLetra*s.escalon.Tam
		radio := float32(0.25 * tema.Rem)
		if !s.codigoLn {
			radio = tema.RadioSM
		}
		out = append(out, rect(s.fondo, t.X-s.pxFondo, arriba, t.Ancho+2*s.pxFondo, alto, radio))
	}
	for _, p := range piezasDeTrozo(t.Texto, s) {
		cara, estilo := caraDe(s)
		x := canvas.NewText(p.texto, s.tinta)
		x.TextSize, x.TextStyle, x.FontSource = p.tam, estilo, cara
		caja := x.MinSize()
		// La base de la fuente cae en la base de la línea.
		x.Move(fyne.NewPos(t.X+p.x, l.Base-ascensoLetra*p.tam))
		x.Resize(caja)
		out = append(out, x)
	}
	grueso := max(float32(1), 0.05*s.escalon.Tam)
	visible := medirTrozo(strings.TrimRightFunc(t.Texto, unicode.IsSpace), s)
	if s.subrayado {
		y := l.Base + subrayadoLetra*s.escalon.Tam
		if s.enlace {
			y = l.Base + 2 // `underline-offset-2`
		}
		out = append(out, rect(s.tinta, t.X, y, visible, grueso, 0))
	}
	if s.tachado {
		out = append(out, rect(s.tinta, t.X, l.Base-tachadoLetra*s.escalon.Tam, visible, grueso, 0))
	}
	return out
}

// colocarTachado pone la raya de `line-through` sobre un texto de ese escalón colocado
// con `ui.ColocarTexto` en (x, y) de su caja de línea: 0,3 em por encima de la base y un
// píxel de grueso (0,05 em redondeado, como hace el navegador), a lo ancho del texto.
func colocarTachado(r *canvas.Rectangle, e tema.Escalon, x, y, ancho float32) {
	base := y + (e.Linea-altoFuenteDe(e.Tam))/2 + ascensoLetra*e.Tam
	r.Move(fyne.NewPos(x, base-tachadoLetra*e.Tam))
	r.Resize(fyne.NewSize(ancho, max(float32(1), 0.05*e.Tam)))
}
