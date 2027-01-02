// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// El texto de una página en bloques, para cambiarlo en su sitio.
//
// Un PDF guarda letras en coordenadas, no párrafos: aquí se reconstruyen por dónde están.
// Los operadores que siguen una misma línea base forman un renglón, y los renglones con la
// misma letra, el mismo interlineado y un borde en común, un bloque. Dentro de él, un
// renglón que acaba antes de que hiciera falta es un final de párrafo, y los demás se
// podrán volver a repartir. Cambiarlo es cosa de pdftextocambiar.go, y solo se vuelve a
// escribir lo que cambia: una agrupación que no sea la del autor no estropea nada que no se
// toque.

// TextoDePagina es un bloque de texto de una página.
type TextoDePagina struct {
	// ID es el camino hasta su primer operador, como el de ObjetoDePagina. Solo vale para
	// el documento que se ha leído.
	ID     string `json:"id"`
	Pagina int    `json:"pagina"`
	// Texto lleva un salto de línea entre párrafos, y un espacio donde solo se partió un
	// renglón.
	Texto string `json:"texto"`
	// Rect es la caja que lo contiene en la página. Ancho y Alto son los del bloque
	// derecho, con el mismo centro, y Giro lo que está girado, como el reloj, tal como se
	// ve la hoja.
	Rect  [4]float64 `json:"rect"`
	Ancho float64    `json:"ancho"`
	Alto  float64    `json:"alto"`
	Giro  float64    `json:"giro,omitempty"`
	// Lo que sigue es de la letra que más se ve en él. Color va vacío si no es uno liso.
	Tamano       float64 `json:"tamano"`
	Interlineado float64 `json:"interlineado"`
	Color        string  `json:"color,omitempty"`
	Fuente       string  `json:"fuente,omitempty"`
	Negrita      bool    `json:"negrita,omitempty"`
	Cursiva      bool    `json:"cursiva,omitempty"`
	Remate       bool    `json:"remate,omitempty"`
	AnchoFijo    bool    `json:"ancho_fijo,omitempty"`
	// Alinear es «izquierda», «centro», «derecha» o «justificado».
	Alinear string `json:"alinear"`
	// Los puntos de más entre dos párrafos, entre dos letras y en cada espacio, y lo ancha que va
	// la letra, en tanto por ciento; cero, como es.
	EntreParrafos float64 `json:"entre_parrafos,omitempty"`
	EntreLetras   float64 `json:"entre_letras,omitempty"`
	EntrePalabras float64 `json:"entre_palabras,omitempty"`
	AnchoLetra    float64 `json:"ancho_letra,omitempty"`
	// SoloMover dice por qué su texto no se puede reescribir, solo mover, agrandar, pintar
	// de otro color o quitar: «letras» (la fuente no dice cuáles son) o «escritura» (de
	// derecha a izquierda, vertical o que une sus letras).
	SoloMover string `json:"solo_mover,omitempty"`
	// Tramos es cómo va cada parte de Texto, si no va todo igual.
	Tramos []TramoDeTexto `json:"tramos,omitempty"`
	// Subrayado y Tachado: lo va todo él. Lista es la viñeta o el primer número de sus párrafos,
	// si todos son los elementos de una (pdftextolistas.go).
	Subrayado bool   `json:"subrayado,omitempty"`
	Tachado   bool   `json:"tachado,omitempty"`
	Lista     string `json:"lista,omitempty"`
	// Cadena es, en uno enlazado con otros, el ID del primero de ellos, y Lugar, cuál es,
	// desde 1: lo que no cabe en uno sigue en el siguiente (pdftextounir.go). PaginaCadena se
	// indica solo cuando el primero de la cadena está en otra página.
	Cadena       string `json:"cadena,omitempty"`
	PaginaCadena *int   `json:"pagina_cadena,omitempty"`
	Lugar        int    `json:"lugar,omitempty"`
}

// TramoDeTexto es la letra de un trozo de un texto: desde donde acaba el anterior hasta
// Hasta, en caracteres.
type TramoDeTexto struct {
	Hasta     int     `json:"hasta"`
	Tamano    float64 `json:"tamano"`
	Color     string  `json:"color,omitempty"`
	Fuente    string  `json:"fuente,omitempty"`
	Negrita   bool    `json:"negrita,omitempty"`
	Cursiva   bool    `json:"cursiva,omitempty"`
	Remate    bool    `json:"remate,omitempty"`
	AnchoFijo bool    `json:"ancho_fijo,omitempty"`
	// Subida son los puntos que queda por encima de su renglón: una llamada de nota, un índice.
	Subida float64 `json:"subida,omitempty"`
	// Como en TextoDePagina.
	EntreLetras float64 `json:"entre_letras,omitempty"`
	AnchoLetra  float64 `json:"ancho_letra,omitempty"`
	Subrayado   bool    `json:"subrayado,omitempty"`
	Tachado     bool    `json:"tachado,omitempty"`
}

const (
	alinearIzquierda = "izquierda"
	alinearCentro    = "centro"
	alinearDerecha   = "derecha"
	justificado      = "justificado"

	soloMoverLetras    = "letras"
	soloMoverEscritura = "escritura"

	// maxOperadoresDeTexto acota cuántos operadores de texto se leen de una página.
	maxOperadoresDeTexto = 40000
	// renglonesQueSeMiran es entre cuántos de los últimos renglones se busca el que sigue un
	// operador: hay quien escribe dos columnas a la vez.
	renglonesQueSeMiran = 12
)

// textoMostrado es un operador de texto de un nivel, con lo que tenía puesto.
type textoMostrado struct {
	pagina int
	nivel  *nivelDeContenido
	camino []int // el suyo entero; el último es k
	k      int
	// Uno que escribe varias celdas de una fila son varios, y entero, el de verdad.
	entero *textoMostrado
	partes []*textoMostrado
	parte  int
	fin    int // el ET de su objeto de texto, o -1
	// antes y despues son la matriz de texto al empezar a pintar y al acabar, y linea, la de
	// la línea, que es de donde parten Td y T*.
	antes, despues, linea matriz
	st                    estadoG
	nombre                pdfName // el recurso de su fuente; vacío si no se sabe
	// color y trazo son los operadores que vuelven a poner los suyos.
	color, trazo string
	recorte      recorteDePagina
	marcas       []int  // los BMC y BDC abiertos
	orden        int    // cuántos se han pintado antes
	grupo        string // lo que tienen que compartir los que se escriben juntos
	// bloque y renglon son los que dice su marca, si alguien ha decidido en cuál va.
	bloque, renglon int64
	punto           bool // es el de una lista, de los que escribimos (pdftextolistas.go)

	// Dónde está: el rumbo de su renglón, y la distancia a lo largo de él y de través.
	cx, sy      float64
	a, b, hasta float64
	letras      []letraPuesta
}

// estiloDeTexto es con qué se escribe una letra.
type estiloDeTexto struct {
	pagina int
	fuente *fuentePDF
	nombre pdfName
	origen pdfObj // el recurso /Font de su página, para copiarlo a otra si hace falta
	// reserva es la Liberation con que se escribe en vez de con la suya, o -1 (estilo).
	reserva                int
	tam, tc, th, ts        float64
	modo                   int
	lin                    matriz // de la matriz de texto a su renglón, sin giro ni sitio
	color, trazo, colorHex string
	conHueco               bool    // separa las palabras sin una letra de espacio
	medida                 float64 // ya calculada (talla)
}

// letraPuesta es un glifo de un renglón. Las medidas van en puntos, a lo largo de él.
type letraPuesta struct {
	texto  string
	codigo uint32
	// pegada va con la anterior: entre las dos pintan el texto de aquella.
	pegada bool
	// marcada: su texto no es el que da la fuente, y hay que decirlo al escribirla.
	marcada bool
	clase   int     // letraOriginal, letraAmpliada, letraSustituida o letraHueco
	mil     float64 // su anchura en milésimas de em
	ancho   float64 // lo que avanza
	tras    float64 // lo que se corre detrás de ella
	base    float64 // lo que sube sobre la línea base de su renglón
	rayas   []rayaDeLetra
	estilo  *estiloDeTexto
	// parada es, en el hueco que sigue al punto de una lista, dónde empieza el texto desde el
	// principio del renglón.
	parada float64
}

func (l letraPuesta) esTabulador() bool { return l.texto == "\t" }

func (l letraPuesta) esEspacio() bool { return l.texto == " " || l.texto == "\u00a0" }

// Cómo sigue un renglón en el siguiente.
type salto int

const (
	saltoDuro  salto = iota // acaba el párrafo
	saltoSuave              // no cabía más
	saltoGuion              // partió una palabra, con su guion
)

type renglonDeTexto struct {
	ops         []*textoMostrado
	repintados  []*textoMostrado // los mismos otra vez, debajo: una negrita fingida, una sombra
	signos      []*textoMostrado // signos sin avance (diacríticos o marcas sueltas) ligados al renglón
	rayas       []*rayaSuelta    // las que lo subrayan o lo tachan
	tramos      [][2]int         // las letras de cada operador, mientras se junta
	letras      []letraPuesta
	a, b, hasta float64 // sin contar los espacios del final
	em          float64
	sigue       salto
	dominante   *estiloDeTexto
}

func (r *renglonDeTexto) todosOps() []*textoMostrado {
	return slices.Concat(r.ops, r.repintados, r.signos)
}

type bloqueDeTexto struct {
	pagina                          int
	renglones                       []*renglonDeTexto
	cx, sy                          float64
	izquierda, derecha              float64
	em, interlineado                float64
	alinear                         string
	soloMover                       string
	dominante                       *estiloDeTexto
	entreRenglones                  []float64
	bloque                          int64            // el que dice la marca de sus renglones, o cero
	enlace                          *cadenaDeBloques // la de los enlazados con él
	reparte, huecoNatural, conAncho bool
	hueco                           float64
	espaciado                       espaciadoDeBloque
	ajustes                         map[*estiloDeTexto]float64
}

func (b *bloqueDeTexto) primero() *textoMostrado { return b.renglones[0].ops[0] }

// --- Leer los operadores ----------------------------------------------------------

type lectorDeTexto struct {
	pagina    int
	n         *nivelDeContenido
	e         *ejecucion
	fuente    seguidorDeFuente
	camino    []int
	abiertos  []*pdfStream
	estilos   map[string]*estiloDeTexto
	out       *[]*textoMostrado
	sinCerrar int            // desde cuál de out falta saber el ET
	actuales  map[int]string // los /ActualText de sus marcas
	tapas     *[]tapa
	rayas     *[]*rayaSuelta
	muestras  *muestrasDePagina
	fuentes   map[string]*fuentePDF // las ya preparadas de otra página, o nil
}

// muestrasDePagina son los operadores de una página que muestran texto, y si se ha quedado sin leer
// alguno.
type muestrasDePagina struct {
	lista   []muestraDeTexto
	sinLeer bool
}

// muestraDeTexto es un operador que muestra texto, se vea o no: para volver a escribir el objeto
// de texto en el que va (pdftrazar.go).
type muestraDeTexto struct {
	n      *nivelDeContenido
	camino []int
	k      int
	antes  matriz
	st     estadoG
	nombre pdfName
}

// tapa es lo que ocupa en la página algo que se pinta después de unos textos.
type tapa struct {
	tras int
	caja [4]float64
	raya *rayaSuelta // si es una
}

// maxTapas acota las que se apuntan de una página.
const maxTapas = 50000

// textosDe son los operadores de texto que se ven en una página, los de sus formularios
// incluidos, en el orden en que se pintan.
// Con tapas apunta además los rellenos y las imágenes que se pintan entre ellos.
func (d *PDFDoc) textosDe(p PDFPagina, contenido []byte, tapas *[]tapa) []*textoMostrado {
	return slices.DeleteFunc(d.textosColocados(p, contenido, tapas), func(t *textoMostrado) bool { return !t.seVe(p) })
}

// textosColocados son todos, se vean o no.
func (d *PDFDoc) textosColocados(p PDFPagina, contenido []byte, tapas *[]tapa) []*textoMostrado {
	return d.leerTextos(p, contenido, &lectorDeTexto{tapas: tapas})
}

// leerTextos lee los de la página con ese lector, que dice qué más se apunta.
func (d *PDFDoc) leerTextos(p PDFPagina, contenido []byte, raiz *lectorDeTexto) []*textoMostrado {
	if raiz.fuentes == nil {
		raiz.fuentes = map[string]*fuentePDF{}
	}
	l := &lienzo{d: d, fuentes: raiz.fuentes, texto: &recolectorTexto{}, ocgApagados: d.ocgApagados()}
	var out []*textoMostrado
	raiz.estilos, raiz.out = map[string]*estiloDeTexto{}, &out
	raiz.leer(l.nivelDePagina(p, contenido), estadoInicial(identidad))
	return out
}

func (t *lectorDeTexto) leer(n *nivelDeContenido, inicial estadoG) {
	inicial.ctm = n.base
	t.n, t.e, t.sinCerrar, t.actuales = n, n.l.nuevaEjecucion(n.recursos, inicial), len(*t.out), map[int]string{}
	n.recorrerTodo(t.operador, t.dibujo)
}

// tapar apunta algo que se pinta en esa caja.
func (t *lectorDeTexto) tapar(caja [4]float64, raya *rayaSuelta, r *lecturaDeNivel) {
	if caja = cajaComun(caja, r.estado().recorte.caja); !cajaVacia(caja) && len(*t.tapas) < maxTapas && len(r.ocultas) == 0 {
		*t.tapas = append(*t.tapas, tapa{tras: len(*t.out), caja: caja, raya: raya})
	}
}

// operador lleva el estado de texto, y apunta lo que se muestra.
func (t *lectorDeTexto) operador(k int, r *lecturaDeNivel) {
	o := t.n.ops[k]
	switch {
	case o.op == "sh" && t.tapas != nil:
		t.tapar(r.estado().recorte.caja, nil, r)
		return
	case acabaTrazado[o.op] && r.trazado >= 0 && o.op != "n" && (t.tapas != nil || t.rayas != nil):
		t.pintado(k, r)
		return
	case o.op == "Do", o.op == "BI", o.op == "sh", esDeTrazado[o.op], acabaTrazado[o.op]:
		return
	case muestraTexto[o.op]:
		if len(*t.out) < maxOperadoresDeTexto {
			t.mostrar(k, r)
		} else if t.muestras != nil {
			t.muestras.sinLeer = true
		}
		return
	case o.op == "ET":
		for _, x := range (*t.out)[t.sinCerrar:] {
			if x.nivel == t.n {
				x.fin, x.entero.fin = k, k // el entero no está en out si se ha partido en celdas
			}
		}
		t.sinCerrar = len(*t.out)
	}
	operandos := t.n.operandosDe(o)
	if o.op == "BDC" {
		if _, props := t.n.d.propiedadesDeMarca(t.n.recursos, operandos); props != nil {
			if s := t.n.d.textoActual(props); s != "" {
				t.actuales[k] = s
			}
		}
	}
	t.e.aplicar(o.op, operandos)
	t.fuente.aplicar(t.n.d, t.n.recursos, o.op, operandos)
}

var muestraTexto = map[string]bool{"Tj": true, "TJ": true, "'": true, "\"": true}

// dibujo entra en los formularios.
func (t *lectorDeTexto) dibujo(k int, r *lecturaDeNivel) {
	if im, ok := t.imagen(k, r); ok {
		t.tapar(im.Rect, nil, r)
		return
	}
	if t.n.ops[k].op != "Do" {
		return
	}
	var f *nivelDeContenido
	if len(t.abiertos) < maxFormulariosDentro && t.n.l.contarFormulario() {
		f = t.n.nivelDeFormulario(k, r.estado())
	}
	if f == nil || slices.Contains(t.abiertos, f.st) || t.n.l.ocOculto(f.st.Dict["OC"]) {
		if st := t.n.dibuja(k); t.muestras != nil && st != nil && t.n.d.resolver(st.Dict["Subtype"]) == pdfName("Form") {
			t.muestras.sinLeer = true
		}
		return
	}
	dentro := *t
	dentro.fuente = seguidorDeFuente{}
	dentro.camino, dentro.abiertos = append(slices.Clip(t.camino), k), append(slices.Clip(t.abiertos), f.st)
	dentro.leer(f, t.e.estado)
}

func (t *lectorDeTexto) imagen(k int, r *lecturaDeNivel) (ObjetoDePagina, bool) {
	if t.tapas == nil {
		return ObjetoDePagina{}, false
	}
	return t.n.imagen(k, r.estado())
}

// operandosDe son los de un operador, todos.
func (n *nivelDeContenido) operandosDe(o opDeContenido) []pdfObj {
	if o.operandos != nil {
		return o.operandos
	}
	var out []pdfObj
	lx := &pdfLexer{buf: n.contenido[o.ini:o.fin]}
	for {
		lx.saltarEspacios()
		antes := lx.pos
		if lx.pos >= len(lx.buf) || !empiezaOperando(lx.buf[lx.pos]) {
			return out
		}
		v, err := n.d.parsearObjeto(lx)
		if err != nil || lx.pos == antes {
			lx.pos = antes + 1
			continue
		}
		out = append(out, v)
	}
}

func (t *lectorDeTexto) mostrar(k int, r *lecturaDeNivel) {
	op, operandos := t.n.ops[k].op, t.n.operandosDe(t.n.ops[k])
	antes := t.e.dondeEmpiezaAPintar(op)
	t.e.aplicar(op, operandos)
	if t.muestras != nil {
		t.muestras.lista = append(t.muestras.lista, muestraDeTexto{
			n: t.n, camino: append(slices.Clip(t.camino), k), k: k, antes: antes, st: t.e.estado, nombre: t.fuente.nombre,
		})
	}
	if len(r.ocultas) > 0 {
		return
	}
	x := &textoMostrado{
		pagina: t.pagina, nivel: t.n, camino: append(slices.Clip(t.camino), k), k: k, fin: -1,
		antes: antes, despues: t.e.tm, linea: t.e.tlm, st: t.e.estado, nombre: t.fuente.nombre,
		recorte: r.estado().recorte, marcas: slices.Clone(r.marcas),
	}
	_, props := x.apuntado()
	x.bloque, x.renglon = bloqueApuntado(props)
	x.punto = x.suPunto() >= 0
	if x.st.fuente == nil {
		x.st.fuente, x.nombre = fuenteDeReserva(), ""
	}
	x.color, x.trazo = r.color(false), r.color(true)
	if x.color == "" {
		x.color = colorPorDefecto(x.st.relleno, "rg", "g")
	}
	if x.trazo == "" {
		x.trazo = colorPorDefecto(x.st.trazo, "RG", "G")
	}
	x.grupo = fmt.Sprintf("%p %d %g %g %s %s", t.n, x.st.modoRender, x.st.alfaRelleno, x.st.alfaTrazo, x.st.mezcla, r.estadosNombrados())
	glifos, pasos, prefijo := t.e.glifosDelOperador(x.st.fuente, operandos, op)
	if x.colocar(prefijo) && x.leerLetras(t, glifos, pasos) {
		x.entero, x.orden = x, len(*t.out)
		if x.bloque == 0 && !x.st.fuente.vertical { // de qué bloque es ya está dicho
			x.partir()
		}
		if x.partes == nil {
			*t.out = append(*t.out, x)
		}
		*t.out = append(*t.out, x.partes...)
	}
}

// emCelda es desde cuánto un solo hueco, dentro de un operador, separa dos celdas: el de un
// renglón justificado no llega.
const emCelda = 1.5

// partir reparte en celdas lo que muestra un operador.
func (x *textoMostrado) partir() {
	desde, a := 0, x.a
	cortar := func(hasta int, fin float64) {
		p := *x
		p.letras, p.a, p.hasta, p.parte, p.partes = x.letras[desde:hasta:hasta], a, fin, len(x.partes), nil
		m := x.antes.por(x.st.ctm)
		p.antes = matriz{1, 0, 0, 1, (a - x.a) / math.Copysign(math.Hypot(m[0], m[1]), x.st.tamano), 0}.por(x.antes)
		x.partes = append(x.partes, &p)
	}
	en := x.a
	for i, l := range x.letras {
		if l.marcada {
			x.partes = nil
			return
		}
		sigue := en + l.ancho + l.tras
		if l.esEspacio() && l.ancho+l.tras > emCelda*l.estilo.em() {
			if i > desde {
				cortar(i, en)
			}
			desde, a = i+1, sigue
		}
		en = sigue
	}
	if len(x.partes) > 0 && desde < len(x.letras) {
		cortar(len(x.letras), en)
	}
	if len(x.partes) == 1 && len(x.partes[0].letras) == len(x.letras) {
		x.partes = nil
	}
}

// ruta es su camino en la página, y cuál de las celdas del operador es, desde la segunda.
func (x *textoMostrado) ruta() string {
	if x.parte == 0 {
		return textoDeCamino(x.camino)
	}
	return textoDeCamino(append(slices.Clip(x.camino), x.parte))
}

// colorPorDefecto escribe un color que nadie puso en el nivel: el negro del principio, o el
// que traía quien dibuja el formulario.
func colorPorDefecto(css, rgb, gris string) string {
	c, ok := colorDeHex(css)
	if !ok || c == ([3]float64{}) {
		return "0 " + gris
	}
	return numPDF(c[0]) + " " + numPDF(c[1]) + " " + numPDF(c[2]) + " " + rgb
}

// color son los operadores que ponen el color vigente, o nada si no se ha puesto ninguno.
func (r *lecturaDeNivel) color(trazo bool) string {
	clase := "relleno"
	if trazo {
		clase = "trazo"
	}
	tono := ""
	for i := len(r.pila) - 1; i >= 0; i-- {
		s := &r.pila[i]
		if j, ok := s.vigentes["tono de "+clase]; ok && tono == "" {
			tono = " " + r.trozo(s.repetir[j])
		}
		if j, ok := s.vigentes[clase]; ok {
			return r.trozo(s.repetir[j]) + tono
		}
	}
	return ""
}

func (r *lecturaDeNivel) trozo(t trozoRepetible) string {
	return t.texto + string(r.n.contenido[t.ini:t.fin])
}

// estadosNombrados son los gs vigentes, sin repetir: la transparencia y demás.
func (r *lecturaDeNivel) estadosNombrados() string {
	var out []string
	for i := range r.pila {
		for _, t := range r.pila[i].repetir {
			if s := r.n.contenido[t.ini:t.fin]; t.texto == "" && !t.recorta && len(s) > 2 && string(s[len(s)-2:]) == "gs" {
				out = append(out, string(s))
			}
		}
	}
	slices.Sort(out)
	return strings.Join(slices.Compact(out), " ")
}

// colocar mide su renglón: el rumbo y dónde empieza. Falso si no tiene ninguno.
func (x *textoMostrado) colocar(prefijo float64) bool {
	m := x.antes.por(x.st.ctm)
	largoX, largoY := math.Hypot(m[0], m[1]), math.Hypot(m[2], m[3])
	if x.st.tamano == 0 || x.st.escalaH <= 0 || !(largoX > 1e-9 && largoX < 1e9) || !(largoY > 1e-9 && largoY < 1e9) {
		return false
	}
	signo := math.Copysign(1, x.st.tamano)
	if x.st.fuente.vertical {
		x.cx, x.sy = -signo*m[2]/largoY, -signo*m[3]/largoY
	} else {
		x.cx, x.sy = signo*m[0]/largoX, signo*m[1]/largoX
	}
	// Un rumbo que solo se aparta por el redondeo es el derecho.
	for _, v := range []*float64{&x.cx, &x.sy} {
		if math.Abs(*v) < 1e-5 {
			*v = 0
		} else if math.Abs(math.Abs(*v)-1) < 1e-9 {
			*v = math.Copysign(1, *v)
		}
	}
	x.a, x.b = alRenglon(x.cx, x.sy, m[4], m[5])
	if x.st.fuente.vertical {
		x.a += prefijo / 1000 * x.st.tamano * signo * largoY
	} else {
		x.a -= prefijo / 1000 * x.st.tamano * x.st.escalaH * signo * largoX
	}
	x.hasta = x.a
	return true
}

// alRenglon pasa un punto de la página a la distancia a lo largo de ese rumbo y de través.
func alRenglon(cx, sy, x, y float64) (a, b float64) { return x*cx + y*sy, y*cx - x*sy }

// aLaPagina es lo contrario.
func aLaPagina(cx, sy, a, b float64) (x, y float64) { return a*cx - b*sy, a*sy + b*cx }

// lineal es la matriz del texto vista desde su renglón, sin su sitio.
func (x *textoMostrado) lineal() matriz {
	m := x.antes.por(x.st.ctm)
	if x.st.fuente.vertical {
		m = matriz{0, -1, 1, 0, 0, 0}.por(m)
	}
	l := m.por(matriz{x.cx, -x.sy, x.sy, x.cx, 0, 0})
	l[1], l[4], l[5] = 0, 0, 0
	return l
}

// em es el alto de su letra en puntos.
func (e *estiloDeTexto) em() float64 { return math.Abs(e.tam*e.lin[3]) * e.talla() }

// emDeAncho es lo mismo a lo largo del renglón.
func (e *estiloDeTexto) emDeAncho() float64 { return math.Abs(e.porMil()) * 1000 * e.talla() }

// talla es cuántas veces el tamaño que dice miden de verdad las letras: en una tipo 3 manda
// su /FontMatrix, y una de 58 puntos puede medir 8, o una de 1 medir 10. Lo dicen sus anchuras.
func (e *estiloDeTexto) talla() float64 {
	if e.reserva >= 0 || e.fuente == nil || e.fuente.type3 == nil {
		return 1
	}
	if e.medida == 0 {
		e.medida = tallaDeTipo3(e.fuente)
	}
	return e.medida
}

func tallaDeTipo3(f *fuentePDF) float64 {
	var anchos []float64
	for c, a := range f.anchos {
		if a = math.Abs(a); a > 0 && c < 256 && f.type3.procs[f.type3.codificacion[byte(c)]] != nil {
			anchos = append(anchos, a)
		}
	}
	if len(anchos) == 0 {
		return 1
	}
	slices.Sort(anchos)
	talla := anchos[len(anchos)/2] / 500 // una letra corriente avanza medio em
	if talla > 0.6 && talla < 1.7 {
		return 1
	}
	return talla
}

// porMil es cuánto avanza en la página una milésima de su em.
func (e *estiloDeTexto) porMil() float64 {
	if e.fuente != nil && e.fuente.vertical {
		return e.tam * e.lin[0] / 1000
	}
	return e.tam * e.th * e.lin[0] / 1000
}

// avance de un glifo de esa anchura, con su espaciado entre letras.
func (e *estiloDeTexto) avance(mil float64) float64 {
	if e.fuente != nil && e.fuente.vertical {
		return (mil/1000*e.tam - e.tc) * e.lin[0]
	}
	return (mil/1000*e.tam + e.tc) * e.th * e.lin[0]
}

// separacion es lo que deja el espaciado entre letras detrás de cada una.
func (e *estiloDeTexto) separacion() float64 {
	if e.fuente != nil && e.fuente.vertical {
		return -e.tc * e.lin[0]
	}
	return e.tc * e.th * e.lin[0]
}

func (t *lectorDeTexto) estiloDe(x *textoMostrado) *estiloDeTexto {
	st := x.st
	lin := x.lineal()
	clave := fmt.Sprintf("%p %s %.4f %.4f %.4f %.4f %d %.4f %.4f %.4f %s %s",
		st.fuente, x.nombre, st.tamano, st.espCar, st.escalaH, st.subida, st.modoRender, lin[0], lin[2], lin[3], x.color, x.trazo)
	if e := t.estilos[clave]; e != nil {
		return e
	}
	var origen pdfObj
	if cat, ok := t.n.d.resolver(t.n.recursos["Font"]).(pdfDict); ok {
		origen = cat[x.nombre]
	}
	e := &estiloDeTexto{
		pagina: t.pagina, fuente: st.fuente, nombre: x.nombre, origen: origen, reserva: -1, tam: st.tamano, tc: st.espCar, th: st.escalaH, ts: st.subida,
		modo: st.modoRender, lin: lin, color: x.color, trazo: x.trazo,
	}
	liso, patron := st.relleno, st.patRelleno
	if st.modoRender == 1 {
		liso, patron = st.trazo, st.patTrazo
	}
	if patron == nil && strings.HasPrefix(liso, "#") {
		e.colorHex = liso
	}
	t.estilos[clave] = e
	return e
}

// leerLetras coloca sus glifos, con los huecos de palabra de su TJ como espacios.
func (x *textoMostrado) leerLetras(t *lectorDeTexto, glifos []glifo, pasos []pasoTJ) bool {
	estilo := t.estiloDe(x)
	em := estilo.emDeAncho()
	vertical := x.st.fuente.vertical
	x.letras = slices.Grow(x.letras, len(glifos))
	for i, g := range glifos {
		mil := g.ancho
		if vertical {
			mil = -g.alto
		}
		l := letraPuesta{texto: letraLegible(textoDeGlifo(g.texto, true)), codigo: g.bruto, mil: mil, ancho: estilo.avance(mil), estilo: estilo}
		if g.esEspacioSimple {
			if vertical {
				l.ancho -= x.st.espPal * estilo.lin[0]
			} else {
				l.ancho += x.st.espPal * x.st.escalaH * estilo.lin[0]
			}
		}
		if i < len(pasos) {
			if vertical {
				l.tras = pasos[i].tras * estilo.porMil()
			} else {
				l.tras = -pasos[i].tras * estilo.porMil()
			}
		}
		x.hasta += l.ancho + l.tras
		// Un espaciado negativo entre letras deshace parte del hueco, o todo.
		if i+1 < len(glifos) && l.tras+min(0, estilo.separacion()) > emEspacioFragmento*em && hayEspacioEntre(l.texto, glifos[i+1].texto) {
			hueco := letraPuesta{texto: " ", clase: letraHueco, ancho: l.tras, estilo: estilo}
			l.tras = 0
			x.letras = append(x.letras, l, hueco)
			continue
		}
		if n := len(x.letras); n > 0 && l.noSepara(x.letras[n-1].tras) {
			x.letras[n-1].tras += l.ancho + l.tras
			continue
		}
		x.letras = append(x.letras, l)
	}
	x.conActualText(t)
	return len(x.letras) > 0
}

// letraIlegible es lo que se enseña de un glifo que no se sabe qué letra es.
const letraIlegible = "\ufffc"

func letraLegible(s string) string {
	if s == "\t" || s == "\r" || s == "\n" { // así dicen algunos su espacio
		return " "
	}
	s = norm.NFC.String(s)
	if s == "" || strings.ContainsFunc(s, func(r rune) bool { return r == '\u200b' || r == unicode.ReplacementChar || unicode.IsControl(r) }) {
		return letraIlegible
	}
	return s
}

// noSepara dice si un espacio se escribe encima de la letra anterior, que acaba con ese
// ajuste: los hay detrás de cada ligadura, y no separan nada.
func (l letraPuesta) noSepara(antes float64) bool {
	return l.texto == " " && l.ancho > 0 && math.Abs(antes+l.ancho+l.tras) < 0.05*l.estilo.em()
}

// conActualText pone el texto de la marca que lo envuelve, si no es el de sus letras: la
// primera se queda con él y las demás van pegadas a ella.
func (x *textoMostrado) conActualText(t *lectorDeTexto) {
	for i := len(x.marcas) - 1; i >= 0; i-- {
		actual, hay := t.actuales[x.marcas[i]]
		if !hay {
			continue
		}
		propio := textoDeLetras(x.letras)
		if !t.soloMuestra(x.marcas[i], x.k) || strings.TrimSpace(actual) == strings.TrimSpace(propio) || len(x.letras) == 0 {
			return
		}
		for j := range x.letras {
			x.letras[j].texto, x.letras[j].pegada = "", j > 0
		}
		x.letras[0].texto, x.letras[0].marcada = actual, true
		return
	}
}

// soloMuestra dice si lo único que hay en la marca que abre m es el operador k.
func (t *lectorDeTexto) soloMuestra(m, k int) bool {
	dentro := 0
	for j := m + 1; j < len(t.n.ops); j++ {
		switch op := t.n.ops[j].op; {
		case op == "BMC" || op == "BDC":
			dentro++
		case op == "EMC" && dentro == 0:
			return true
		case op == "EMC":
			dentro--
		case (muestraTexto[op] || op == "Do") && j != k:
			return false
		}
	}
	return false
}

func textoDeLetras(ls []letraPuesta) string {
	var b strings.Builder
	for _, l := range ls {
		b.WriteString(l.texto)
	}
	return b.String()
}

// sinAvance dice si el operador pinta signos sin desplazamiento horizontal (marcas combinantes,
// acentos o diacríticos sin avance).
func (x *textoMostrado) sinAvance() bool {
	a, hasta := x.extremos()
	return a == hasta && strings.TrimSpace(textoDeLetras(x.letras)) != ""
}

// seVe: ni invisible, ni fuera de la hoja, ni tapado del todo por su recorte. El que recorta
// lo que viene detrás se queda fuera: cambiarlo cambiaría otra cosa.
func (x *textoMostrado) seVe(p PDFPagina) bool {
	if x.st.modoRender >= 3 || x.st.alfaRelleno == 0 && x.st.modoRender != 1 {
		return false
	}
	abajo, arriba := x.letras[0].estilo.alto()
	a, hasta := x.extremos()
	if a == hasta && strings.TrimSpace(textoDeLetras(x.letras)) != "" { // signos que no avanzan: van sobre su letra
		em := x.letras[0].estilo.emDeAncho()
		a, hasta = a-0.5*em, hasta+0.5*em
	}
	caja := cajaDePuntos(esquinasDelRenglon(x.cx, x.sy, a, x.b+abajo, hasta, x.b+arriba))
	return !cajaVacia(cajaComun(cajaComun(caja, x.recorte.caja), p.Caja))
}

// extremos da de dónde a dónde llegan sus letras, que pueden ir hacia atrás: una marca delante
// de su letra acaba donde empieza.
func (x *textoMostrado) extremos() (a, hasta float64) {
	a, hasta = x.a, x.a
	en := x.a
	for _, l := range x.letras {
		a, hasta = min(a, en), max(hasta, en+l.ancho)
		en += l.ancho + l.tras
	}
	return a, hasta
}

// Lo que ocupa un renglón por encima y por debajo de su línea base, en em.
const (
	emSobreLaBase = 0.9
	emBajoLaBase  = 0.25
)

// alto es hasta dónde llega por debajo y por encima de su línea base.
func (e *estiloDeTexto) alto() (abajo, arriba float64) {
	em := e.em()
	if e.fuente != nil && e.fuente.vertical {
		return -0.5 * em, 0.5 * em
	}
	sube := e.ts * e.lin[3]
	return sube - emBajoLaBase*em, sube + emSobreLaBase*em
}

func esquinasDelRenglon(cx, sy, a0, b0, a1, b1 float64) [][2]float64 {
	out := [][2]float64{{a0, b0}, {a1, b0}, {a1, b1}, {a0, b1}}
	for i, p := range out {
		out[i][0], out[i][1] = aLaPagina(cx, sy, p[0], p[1])
	}
	return out
}

// --- Juntarlos en renglones -------------------------------------------------------

func enRenglones(ts []*textoMostrado) []*renglonDeTexto {
	i := slices.IndexFunc(ts, func(x *textoMostrado) bool { return x.bloque != 0 })
	if i < 0 {
		return renglonesQueSeVen(ts)
	}
	return conLosApuntados(ts)
}

// renglonesQueSeVen los saca de cómo están puestos.
func renglonesQueSeVen(ts []*textoMostrado) []*renglonDeTexto {
	var out []*renglonDeTexto
	for _, x := range enElOrdenEnQueSeVen(ts) {
		if r := sigueA(out, x); r != nil {
			continue
		}
		r := &renglonDeTexto{
			ops: []*textoMostrado{x}, letras: slices.Clone(x.letras), tramos: [][2]int{{0, len(x.letras)}}, a: x.a, b: x.b, hasta: x.hasta,
		}
		out = append(out, r)
	}
	out = slices.DeleteFunc(out, func(r *renglonDeTexto) bool { return strings.TrimSpace(textoDeLetras(r.letras)) == "" })
	for _, r := range out {
		r.acabar()
		if cap(r.letras) > len(r.letras)*9/8 { // al leer cientos de páginas, lo que sobra es mucho
			r.letras = slices.Clone(r.letras)
		}
	}
	return conSusPuntos(conSusSignosSinAvance(out))
}

func (r *renglonDeTexto) esSinAvance() bool {
	return len(r.ops) > 0 && !slices.ContainsFunc(r.ops, func(x *textoMostrado) bool { return !x.sinAvance() })
}

// conSusSignosSinAvance cuelga de su renglón los operadores sueltos sin avance (acentos, marcas
// combinantes o diacríticos pintados aparte sobre el texto) para que se muevan y borren con él.
func conSusSignosSinAvance(rs []*renglonDeTexto) []*renglonDeTexto {
	sobra := map[*renglonDeTexto]bool{}
	for _, s := range rs {
		if !s.esSinAvance() {
			continue
		}
		var mejor *renglonDeTexto
		dist := math.Inf(1)
		for _, r := range rs {
			if r == s || r.esSinAvance() || r.ops[0].nivel != s.ops[0].nivel || !mismoRumbo(r.ops[0], s.ops[0]) {
				continue
			}
			em := max(r.em, s.em)
			if s.a < r.a-0.5*em || s.a > r.hasta+0.5*em {
				continue
			}
			d := math.Abs(s.b - r.b)
			if d <= 0.85*em && d < dist {
				mejor, dist = r, d
			}
		}
		if mejor != nil {
			mejor.signos = append(mejor.signos, s.todosOps()...)
			sobra[s] = true
		}
	}
	if len(sobra) == 0 {
		return rs
	}
	return slices.DeleteFunc(rs, func(r *renglonDeTexto) bool { return sobra[r] })
}

// conSusPuntos junta el punto o el número de cada elemento de una lista con el renglón que
// tiene al lado, que se escribe aparte.
func conSusPuntos(rs []*renglonDeTexto) []*renglonDeTexto {
	porSitio := slices.Clone(rs)
	slices.SortStableFunc(porSitio, func(p, q *renglonDeTexto) int { return cmp.Compare(q.b, p.b) })
	sobra := map[*renglonDeTexto]bool{}
	unido := map[*renglonDeTexto]bool{}
	for i, r := range porSitio {
		if sobra[r] || unido[r] || !r.ops[0].punto && !esPunto(textoDeLetras(r.letras)) {
			continue
		}
		if texto := buscarTextoTrasPunto(porSitio, i, sobra, unido); texto != nil && r.esElPuntoDe(texto) {
			texto.conPunto(r)
			sobra[r] = true
			unido[texto] = true
		}
	}
	return slices.DeleteFunc(rs, func(r *renglonDeTexto) bool { return sobra[r] })
}

func buscarTextoTrasPunto(porSitio []*renglonDeTexto, i int, sobra, unido map[*renglonDeTexto]bool) *renglonDeTexto {
	r := porSitio[i]
	var texto *renglonDeTexto
	mirar := func(q *renglonDeTexto) bool {
		if math.Abs(q.b-r.b) > 0.35*q.em && math.Abs(q.b-r.b) > 0.35*r.em {
			return false
		}
		hueco := q.a - r.hasta
		if q != r && !sobra[q] && !unido[q] && hueco > 0 && hueco <= emTrasPunto*q.em && (texto == nil || q.a < texto.a) {
			texto = q
		}
		return true
	}
	for j := i - 1; j >= 0 && mirar(porSitio[j]); j-- {
	}
	for j := i + 1; j < len(porSitio) && mirar(porSitio[j]); j++ {
	}
	return texto
}

// emTrasPunto es lo más que hay entre el punto de una lista y su texto.
const emTrasPunto = 4

// esPunto dice si ese texto es lo que se pone delante del elemento de una lista: un signo,
// o un número o una letra con su punto o su paréntesis.
func esPunto(s string) bool {
	s = strings.Trim(s, anchoCero) // Google Docs pone uno detrás de cada signo
	r, n := utf8.DecodeRuneInString(s)
	if n == len(s) {
		if r >= '\uf020' && r <= '\uf040' || esMarca(r) { // en Symbol, cifras/= /+; una marca combinante nunca es viñeta
			return false
		}
		return n > 0 && !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune(".,;:'\"()[]$€%=+/_|", r) || r == 'o' || unicode.Is(unicode.Co, r)
	}
	nucleo := strings.TrimSuffix(strings.TrimPrefix(s, "("), ")")
	nucleo = strings.TrimSuffix(nucleo, ".")
	if nucleo == s && !strings.Contains(s, ".") || nucleo == "" {
		return false
	}
	for _, parte := range strings.Split(nucleo, ".") {
		cifras := strings.Trim(parte, "0123456789") == ""
		if parte == "" || cifras && len(parte) > 3 || !cifras && utf8.RuneCountInString(parte) > 1 && strings.Trim(strings.ToLower(parte), "ivxlc") != "" {
			return false
		}
	}
	return true
}

// anchoCero son las letras que no ocupan ni se ven.
const anchoCero = "\u200b\ufeff"

// esElPuntoDe: van con el mismo estado, y lo de detrás es un texto y no otro número.
func (r *renglonDeTexto) esElPuntoDe(texto *renglonDeTexto) bool {
	x, y := r.ops[0], texto.ops[0]
	punto := textoDeLetras(r.letras)
	despues := textoDeLetras(texto.letras)
	if signo, resto, _ := strings.Cut(despues, " "); strings.Trim(signo, "-–—") == "" {
		despues = resto // la viñeta de quien además escribió su guion
	}
	despues = strings.TrimLeft(despues, "\"'(“‘«¿¡")
	primera, _ := utf8.DecodeRuneInString(despues)
	if x.punto {
		if k, _ := x.apuntado(); k >= 0 {
			if j, _ := y.apuntado(); j != k || x.nivel != y.nivel {
				return false
			}
		}
		return mismoRumbo(x, y)
	}
	if x.grupo != y.grupo || !mismoRumbo(x, y) || esPunto(textoDeLetras(texto.letras)) {
		return false
	}
	if punto == "o" { // la bola hueca de Word, con su propia letra
		return x.st.fuente != y.st.fuente
	}
	primero, _ := utf8.DecodeRuneInString(punto)
	return unicode.IsLetter(primera) || !unicode.IsDigit(primero) && unicode.IsDigit(primera) && utf8.RuneCountInString(punto) == 1
}

func (r *renglonDeTexto) conPunto(punto *renglonDeTexto) {
	letras := slices.Clone(punto.letras)
	for i := range letras {
		letras[i].base += punto.b - r.b
	}
	hueco := letraPuesta{texto: "\t", clase: letraHueco, ancho: r.a - punto.hasta, parada: r.a - punto.a, estilo: r.letras[0].estilo}
	r.letras = slices.Concat(letras, []letraPuesta{hueco}, r.letras)
	r.ops, r.repintados, r.signos = slices.Concat(punto.ops, r.ops), slices.Concat(punto.repintados, r.repintados), slices.Concat(punto.signos, r.signos)
	r.a = punto.a
}

// sigueA añade el operador al renglón que sigue, si es uno de los últimos.
func sigueA(rs []*renglonDeTexto, x *textoMostrado) *renglonDeTexto {
	for i := len(rs) - 1; i >= max(0, len(rs)-renglonesQueSeMiran); i-- {
		r := rs[i]
		if j := r.repite(x); j >= 0 {
			r.repintar(j, x)
			return r
		}
		if i, n := r.encima(x); n > 0 {
			r.repintarLetras(i, n, x)
			return r
		}
		if r.admite(x) {
			r.anadir(x)
			return r
		}
	}
	return nil
}

// enElOrdenEnQueSeVen pone de izquierda a derecha los trozos seguidos de un mismo renglón en
// hebreo o en árabe, que se pintan al revés (LibreOffice, Word) o letra a letra dentro de cada
// palabra (Chrome). Lo que queda lejos es otro renglón, y va cuando le tocaba.
func enElOrdenEnQueSeVen(ts []*textoMostrado) []*textoMostrado {
	if !slices.ContainsFunc(ts, (*textoMostrado).deDerechaAIzquierda) {
		return ts
	}
	out := make([]*textoMostrado, 0, len(ts))
	for i := 0; i < len(ts); {
		n := i + 1
		for n < len(ts) && mismoRumbo(ts[i], ts[n]) {
			margen := emLetraSubida * ts[i].letras[0].estilo.em()
			if ts[n].sinAvance() {
				margen = 0.85 * max(ts[i].letras[0].estilo.em(), ts[n].letras[0].estilo.em())
			}
			if math.Abs(ts[n].b-ts[i].b) > margen {
				break
			}
			n++
		}
		if n > i+1 && slices.ContainsFunc(ts[i:n], (*textoMostrado).deDerechaAIzquierda) {
			out = append(out, trozosComoSeVen(ts[i:n])...)
		} else {
			out = append(out, ts[i:n]...)
		}
		i = n
	}
	return out
}

func (x *textoMostrado) deDerechaAIzquierda() bool {
	return slices.ContainsFunc(x.letras, func(l letraPuesta) bool { return strings.ContainsFunc(l.texto, esRTL) })
}

func trozosComoSeVen(ts []*textoMostrado) []*textoMostrado {
	type grupo struct {
		primero int
		ts      []*textoMostrado
	}
	turno := make(map[*textoMostrado]int, len(ts))
	for i, x := range ts {
		turno[x] = i
	}
	orden := slices.Clone(ts)
	slices.SortStableFunc(orden, func(x, y *textoMostrado) int {
		return cmp.Or(strings.Compare(x.grupo, y.grupo), cmp.Compare(x.a, y.a))
	})
	var gs []grupo
	hasta := 0.0
	for i, x := range orden {
		if i == 0 || x.grupo != orden[i-1].grupo || x.a-hasta > emHuecoLinea*x.letras[0].estilo.emDeAncho() {
			gs, hasta = append(gs, grupo{primero: turno[x]}), x.hasta
		}
		g := &gs[len(gs)-1]
		g.primero, g.ts, hasta = min(g.primero, turno[x]), append(g.ts, x), max(hasta, x.hasta)
	}
	slices.SortStableFunc(gs, func(p, q grupo) int { return cmp.Compare(p.primero, q.primero) })
	out := orden[:0:0]
	for _, g := range gs {
		out = append(out, g.ts...)
	}
	return out
}

func mismoRumbo(x, y *textoMostrado) bool {
	return x.cx*y.cx+x.sy*y.sy > 0 && math.Abs(x.cx*y.sy-x.sy*y.cx) < 0.002
}

// repite dice cuál de los suyos vuelve a pintar el operador casi en el mismo sitio, o -1.
func (r *renglonDeTexto) repite(x *textoMostrado) int {
	texto := textoDeLetras(x.letras)
	for i, y := range r.ops {
		cerca := emRepetida * y.letras[0].estilo.em()
		if y.grupo == x.grupo && len(y.letras) == len(x.letras) && math.Abs(y.a-x.a) < cerca && math.Abs(y.b-x.b) < cerca &&
			mismoRumbo(y, x) && textoDeLetras(y.letras) == texto && strings.TrimSpace(texto) != "" {
			return i
		}
	}
	return -1
}

// repintar pone x en lugar del operador j, al que tapa: debajo queda su sombra.
func (r *renglonDeTexto) repintar(j int, x *textoMostrado) {
	y, t := r.ops[j], r.tramos[j]
	r.repintados = append(r.repintados, y)
	r.ops[j] = x
	sinSeparar := map[*estiloDeTexto]*estiloDeTexto{}
	for k, i := t[1]-1, len(x.letras)-1; k >= t[0]; k-- {
		l, debajo := x.letras[i], &r.letras[k]
		debajo.base += x.b - y.b
		if l.estilo.tc != 0 && debajo.estilo.tc == 0 { // palabrasPorEspaciado
			if sinSeparar[l.estilo] == nil {
				sin := *l.estilo
				sin.tc = 0
				sinSeparar[l.estilo] = &sin
			}
			l.estilo = sinSeparar[l.estilo]
		}
		debajo.estilo = l.estilo
		if debajo.texto == l.texto { // y si no, es un espacio que puso ella
			debajo.codigo, debajo.mil = l.codigo, l.mil
			i = max(0, i-1)
		}
	}
	corre := x.a - y.a
	if t[0] == 0 {
		r.a += corre
	} else {
		r.letras[t[0]-1].tras += corre
	}
	if t[1] == len(r.letras) {
		r.hasta += corre
	} else if t[1] > 0 {
		r.letras[t[1]-1].tras -= corre
	}
}

// encima dice desde qué letra del renglón, y cuántas, vuelve a pintar las suyas un operador que
// no se corta donde los de antes: las primeras de las suyas, y si no son todas, sigue él.
func (r *renglonDeTexto) encima(x *textoMostrado) (desde, cuantas int) {
	ult := r.ops[len(r.ops)-1]
	if ult.grupo != x.grupo || !mismoRumbo(ult, x) || strings.TrimSpace(textoDeLetras(x.letras)) == "" {
		return 0, 0
	}
	cerca := emRepetida * x.letras[0].estilo.em()
	en := r.hasta
	for i := len(r.letras) - 1; i >= 0; i-- {
		l := r.letras[i]
		if en -= l.ancho + l.tras; en < x.a-cerca {
			break
		}
		if en > x.a+cerca || math.Abs(r.b+l.base-x.b) > cerca {
			continue
		}
		n := min(len(x.letras), len(r.letras)-i)
		if slices.EqualFunc(r.letras[i:i+n], x.letras[:n], func(p, q letraPuesta) bool { return p.texto == q.texto }) {
			return i, n
		}
	}
	return 0, 0
}

// repintarLetras pone las n primeras letras de x en lugar de las que tapa, y detrás el resto.
func (r *renglonDeTexto) repintarLetras(desde, n int, x *textoMostrado) {
	ini, fin := r.hasta, r.hasta
	for i := len(r.letras) - 1; i >= desde; i-- {
		if ini -= r.letras[i].ancho + r.letras[i].tras; i == desde+n {
			fin = ini
		}
	}
	if desde == 0 {
		r.a = x.a
	} else {
		r.letras[desde-1].tras += x.a - ini
	}
	acaba := x.a
	nuevas := slices.Clone(x.letras)
	for i := range nuevas {
		nuevas[i].base = x.b - r.b
		if i < n {
			acaba += nuevas[i].ancho + nuevas[i].tras
		}
	}
	if desde+n < len(r.letras) {
		nuevas[n-1].tras += fin - acaba
	} else {
		r.hasta = x.hasta
	}
	r.letras = slices.Concat(r.letras[:desde], nuevas, r.letras[desde+n:])
	if n == len(x.letras) {
		r.repintados = append(r.repintados, x)
		return
	}
	r.ops, r.tramos = append(r.ops, x), append(r.tramos, [2]int{desde + n, len(r.letras)})
}

func (r *renglonDeTexto) admite(x *textoMostrado) bool {
	ult := r.ops[len(r.ops)-1]
	if ult.grupo != x.grupo || !mismoRumbo(ult, x) || ult.punto != x.punto {
		return false
	}
	e, f := ult.letras[0].estilo, x.letras[0].estilo
	em := e.emDeAncho()
	// Un acento o marca combinante escrita aparte va encima de su letra, y quizá más alto.
	ultLetra := ult.letras[len(ult.letras)-1]
	cero := x.sinAvance()
	acento := cero || acentos[ultLetra.texto] != 0 || ultLetra.combina() || len(x.letras) == 1 && (acentos[x.letras[0].texto] != 0 || x.letras[0].combina())
	sola := min(len(x.letras), len(ult.letras)) == 1 // encajada entre las otras, como la E de TeX
	solape := emSolapeLinea * em
	switch {
	case acento:
		solape = em
	case sola:
		solape = 0.2 * em
	}
	hueco := x.a - r.hasta
	separa := ult.letras[len(ult.letras)-1].estilo.separacion()
	if separa > 0 {
		solape += separa // el espaciado que lleva detrás su última letra
	}
	if hueco < -solape && !x.letras[0].noSepara(hueco) || hueco+min(0, separa) > emHuecoLinea*em {
		return false
	}
	// Un exponente o un subíndice, más pequeños, se separan de la línea base.
	margen := emBaseLinea * em
	if menor, mayor := min(e.em(), f.em()), max(e.em(), f.em()); menor < 0.85*mayor {
		margen = 0.6 * mayor
	} else if cero {
		margen = 0.85 * mayor
	} else if acento || sola && math.Abs(hueco) < 0.2*em {
		margen = emLetraSubida * mayor
	}
	return math.Abs(x.b-ult.b) <= margen
}

func (r *renglonDeTexto) anadir(x *textoMostrado) {
	r.palabrasPorEspaciado(x.a)
	ult := &r.letras[len(r.letras)-1]
	letras := x.letras
	hueco := x.a - r.hasta
	if letras[0].noSepara(hueco) {
		hueco += letras[0].ancho + letras[0].tras
		letras = letras[1:]
	}
	// Si las últimas letras eran marcas combinantes retrocedidas sobre su letra base,
	// el hueco real hasta la siguiente empieza desde el borde derecho de esa base.
	huecoReal := hueco
	if ult.combina() {
		for k := len(r.letras) - 2; k >= 0; k-- {
			if r.letras[k].tras < 0 {
				huecoReal += r.letras[k].tras
			}
			if !r.letras[k].combina() {
				break
			}
		}
	}
	if len(letras) > 0 && huecoReal+min(0, ult.estilo.separacion()) > emEspacioFragmento*ult.estilo.emDeAncho() && hayEspacioEntre(ult.texto, letras[0].texto) {
		r.letras = append(r.letras, letraPuesta{texto: " ", clase: letraHueco, ancho: hueco, base: ult.base, estilo: ult.estilo})
	} else {
		ult.tras += hueco
	}
	desde := len(r.letras)
	r.letras = append(r.letras, letras...)
	for i := desde; i < len(r.letras); i++ {
		r.letras[i].base = x.b - r.b
	}
	r.ops, r.tramos = append(r.ops, x), append(r.tramos, [2]int{desde, len(r.letras)})
	if x.sinAvance() {
		r.hasta = max(r.hasta, x.hasta)
	} else {
		r.hasta = x.hasta
	}
}

// palabrasPorEspaciado mira si el espaciado entre letras del último operador es en realidad
// un hueco de palabra («a f» y luego «ew»): lo que sigue empieza antes del que lleva detrás
// la última. Entonces lo cambia por espacios.
func (r *renglonDeTexto) palabrasPorEspaciado(sigue float64) {
	t := r.tramos[len(r.tramos)-1]
	if t[0] >= t[1] || t[1] != len(r.letras) {
		return
	}
	estilo := r.letras[t[1]-1].estilo
	em, separa := estilo.emDeAncho(), estilo.separacion()
	if separa <= emEspacioFragmento*em || math.Abs(r.hasta-separa-sigue) > 0.05*em {
		return
	}
	sin := *estilo
	sin.tc = 0
	letras := slices.Clone(r.letras[t[0]:t[1]])
	r.letras = r.letras[:t[0]]
	for i, l := range letras {
		if l.estilo == estilo && l.clase != letraHueco {
			l.estilo, l.ancho = &sin, l.ancho-separa
			if ultima := i+1 == len(letras); ultima {
				r.hasta -= separa
			} else if hayEspacioEntre(l.texto, letras[i+1].texto) {
				hueco := letraPuesta{texto: " ", clase: letraHueco, ancho: separa + l.tras, base: l.base, estilo: &sin}
				l.tras = 0
				r.letras = append(r.letras, l, hueco)
				continue
			} else {
				l.tras += separa
			}
		}
		r.letras = append(r.letras, l)
	}
	r.tramos[len(r.tramos)-1][1] = len(r.letras)
}

// acentos son los que se escriben aparte, encima de su letra, y el que se junta con ella.
var acentos = map[string]rune{
	"`": 0x300, "\u00b4": 0x301, "\u02c6": 0x302, "\u02dc": 0x303, "\u00af": 0x304, "\u02d8": 0x306, "\u02d9": 0x307,
	"\u00a8": 0x308, "\u02da": 0x30a, "\u02dd": 0x30b, "\u02c7": 0x30c, "\u00b8": 0x327, "\u02db": 0x328,
}

// emLetraSubida es lo que sube el acento de una mayúscula.
const emLetraSubida = 0.35

// conSusAcentos junta cada acento escrito aparte con su letra: el que combina, que va detrás
// de ella, y el que TeX pone delante, o detrás si es una cedilla. En la página siguen siendo
// los dos dibujos.
func (r *renglonDeTexto) conSusAcentos() {
	r.primeroLaLetra()
	base := -1
	for i, l := range r.letras {
		if l.combina() && base >= 0 && !r.letras[base].marcada && !l.marcada {
			r.letras[base].texto, r.letras[i].texto, r.letras[i].pegada = norm.NFC.String(r.letras[base].texto+l.texto), "", true
		} else if !l.pegada {
			if base = i; l.esEspacio() || l.combina() {
				base = -1
			}
		}
	}
	for i := 0; i+1 < len(r.letras); i++ {
		l, sig := &r.letras[i], &r.letras[i+1]
		if l.pegada || l.marcada || sig.marcada || sig.pegada || l.ancho <= 0 || l.ancho+l.tras > 0.75*l.ancho {
			continue
		}
		letra, acento := sig.texto, acentos[l.texto]
		if acento == 0 {
			letra, acento = l.texto, acentos[sig.texto]
		}
		letra = strings.NewReplacer("\u0131", "i", "\u0237", "j").Replace(letra)
		if junta := norm.NFC.String(letra + string(acento)); acento != 0 && utf8.RuneCountInString(letra) == 1 && utf8.RuneCountInString(junta) == 1 {
			l.texto, sig.texto, sig.pegada = junta, "", true
			i++
		}
	}
}

// combina dice si es una marca que va encima o debajo de la letra que tiene delante.
func (l letraPuesta) combina() bool {
	return l.texto != "" && !strings.ContainsFunc(l.texto, func(r rune) bool { return !esMarca(r) })
}

// primeroLaLetra cambia de orden la marca que se pinta antes que su letra, que vuelve atrás.
func (r *renglonDeTexto) primeroLaLetra() {
	for i := 0; i+1 < len(r.letras); i++ {
		l, sig := r.letras[i], r.letras[i+1]
		atras := l.ancho + l.tras
		if !l.combina() || sig.combina() || sig.esEspacio() || atras > -0.25*l.estilo.em() {
			continue
		}
		fin := atras + sig.ancho
		if i == 0 {
			r.a += atras
		} else {
			r.letras[i-1].tras += atras
		}
		sig.tras, l.tras = -fin, fin-l.ancho+sig.tras
		r.letras[i], r.letras[i+1] = sig, l
		i++
	}
}

// acabar mide el renglón, que pinta algo: su letra es la que más ocupa, y su línea base, la de ella.
func (r *renglonDeTexto) acabar() {
	r.conSusAcentos()
	r.dominante = estiloDominante(r.letras)
	r.em = r.dominante.em()
	for _, l := range r.letras {
		if l.estilo == r.dominante {
			r.b += l.base
			for i, base := 0, l.base; i < len(r.letras); i++ {
				r.letras[i].base -= base
			}
			break
		}
	}
	// Los espacios de los lados no cuentan.
	for r.letras[0].esEspacio() {
		r.a += r.letras[0].ancho + r.letras[0].tras
		r.letras = r.letras[1:]
	}
	n := len(r.letras) - 1
	for ; r.letras[n].esEspacio(); n-- {
		r.hasta -= r.letras[n].ancho + r.letras[n].tras
	}
	r.hasta -= r.letras[n].tras
	r.letras[n].tras = 0
	r.letras = r.letras[:n+1]
}

func estiloDominante(ls []letraPuesta) *estiloDeTexto {
	var mejor *estiloDeTexto
	ocupa := map[*estiloDeTexto]float64{}
	for _, l := range ls {
		if !l.esEspacio() && l.clase != letraHueco {
			ocupa[l.estilo] += max(l.ancho, 0) + 1e-6
		}
	}
	for _, l := range ls { // en su orden: a igualdad, el primero
		if mejor == nil || ocupa[l.estilo] > ocupa[mejor] {
			mejor = l.estilo
		}
	}
	return mejor
}

// --- Juntarlos en bloques ---------------------------------------------------------

const (
	// emInterlineadoMax es lo que puede haber entre dos líneas base de un bloque, y
	// emInterlineadoSuelto, a partir de cuánto hace falta que sea un párrafo seguido: las
	// filas de una tabla van así de separadas.
	emInterlineadoMin    = 0.7
	emInterlineadoSuelto = 1.45
	emInterlineadoMax    = 2.6
	// emParrafoEstrecho: por debajo, dos renglones no son un párrafo partido por falta de
	// sitio: son dos líneas de una dirección o de una celda.
	emParrafoEstrecho = 12
	emMismoBorde      = 0.15
	emSangria         = 5
)

func enBloques(rs []*renglonDeTexto) []*bloqueDeTexto {
	rs = slices.Clone(rs)
	orden := func(r *renglonDeTexto) (float64, float64) { return r.b, r.a }
	slices.SortStableFunc(rs, func(p, q *renglonDeTexto) int {
		pb, pa := orden(p)
		qb, qa := orden(q)
		switch {
		case math.Abs(pb-qb) > 0.01 && pb > qb:
			return -1
		case math.Abs(pb-qb) > 0.01:
			return 1
		case pa < qa:
			return -1
		case pa > qa:
			return 1
		}
		return 0
	})
	var out []*bloqueDeTexto
	apuntados := map[claveDeBloque]*bloqueDeTexto{}
	for i, r := range rs {
		var mejor *bloqueDeTexto
		clave := r.ops[0].clave()
		if clave.n != 0 {
			mejor = apuntados[clave]
		}
		for _, b := range out {
			if clave.n == 0 && b.bloque == 0 && b.admite(r) && (mejor == nil || b.ultimo().b < mejor.ultimo().b) && !hayEntreMedias(rs[:i], b.ultimo(), r) {
				mejor = b
			}
		}
		if mejor == nil {
			x := r.ops[0]
			mejor = &bloqueDeTexto{pagina: x.pagina, cx: x.cx, sy: x.sy, bloque: clave.n}
			if out = append(out, mejor); clave.n != 0 {
				apuntados[clave] = mejor
			}
		}
		mejor.renglones = append(mejor.renglones, r)
	}
	for _, b := range out {
		if b.bloque != 0 {
			slices.SortStableFunc(b.renglones, func(p, q *renglonDeTexto) int { return cmp.Compare(p.ops[0].renglon, q.ops[0].renglon) })
		}
		b.acabar()
	}
	if len(apuntados) > 1 {
		enCadenas(out)
	}
	return out
}

func (b *bloqueDeTexto) ultimo() *renglonDeTexto { return b.renglones[len(b.renglones)-1] }

// hayEntreMedias dice si algún otro renglón cae entre esos dos.
func hayEntreMedias(rs []*renglonDeTexto, arriba, abajo *renglonDeTexto) bool {
	for i := len(rs) - 1; i >= 0; i-- {
		r := rs[i]
		if r == arriba || !mismoRumbo(r.ops[0], abajo.ops[0]) {
			continue
		}
		if r.b < arriba.b-0.2*arriba.em && r.b > abajo.b+0.2*abajo.em && r.a < min(arriba.hasta, abajo.hasta) && r.hasta > max(arriba.a, abajo.a) {
			return true
		}
	}
	return false
}

// esOculto dice si el renglón es de la capa de texto invisible de un escaneo (3 Tr).
func (r *renglonDeTexto) esOculto() bool {
	return len(r.ops) > 0 && r.ops[0].st.modoRender == 3
}

// admite dice si el renglón es el siguiente del bloque.
func (b *bloqueDeTexto) admite(r *renglonDeTexto) bool {
	p := b.ultimo()
	if p.ops[0].grupo != r.ops[0].grupo || !mismoRumbo(p.ops[0], r.ops[0]) || !p.conLaLetraDe(r) {
		return false
	}
	// En un escaneo reconocido (3 Tr) la altura de cada renglón sale de los píxeles
	// de sus letras y baila más que en un PDF nacido digital.
	oculto := p.esOculto() && r.esOculto()
	em := max(p.em, r.em)
	minRatio, holguraPaso := 0.9, 0.12
	if oculto {
		minRatio, holguraPaso = 0.7, 0.35
	}
	if min(p.em, r.em) < minRatio*em {
		return false
	}
	entre := p.b - r.b
	if entre < emInterlineadoMin*em || entre > emInterlineadoMax*em {
		return false
	}
	izquierda, derecha := r.a, r.hasta
	for _, q := range b.renglones {
		izquierda, derecha = min(izquierda, q.a), max(derecha, q.hasta)
	}
	if len(b.renglones) > 1 && math.Abs(entre-(b.renglones[0].b-p.b)/float64(len(b.renglones)-1)) > holguraPaso*em {
		return false
	}
	if entre > emInterlineadoSuelto*em {
		centrado := enBandera(append(slices.Clip(b.renglones), r), izquierda, derecha, em) == alinearCentro
		if derecha-izquierda < emParrafoEstrecho*em || !centrado && cabeDetras(p, r, derecha) || !b.continua(r) {
			return false
		}
	}
	return b.alineado(r, izquierda, derecha, em, oculto)
}

// continua dice si el texto del renglón sigue el del bloque. Entre renglones muy separados,
// un punto o una mayúscula hacen pensar que son dos párrafos.
func (b *bloqueDeTexto) continua(r *renglonDeTexto) bool {
	antes, despues := textoDeLetras(b.ultimo().letras), textoDeLetras(r.letras)
	sig, _ := utf8.DecodeRuneInString(despues)
	return unicode.IsLower(sig) || len(b.renglones) > 1 && !acabaFrase(antes, despues)
}

// conLaLetraDe: algo del renglón va con una letra del otro.
func (r *renglonDeTexto) conLaLetraDe(otro *renglonDeTexto) bool {
	for _, x := range r.ops {
		for _, y := range otro.ops {
			if x.st.fuente == y.st.fuente && !strings.EqualFold(textoDeLetras(x.letras), " ") {
				return true
			}
		}
	}
	return false
}

// alineado: comparte un borde o el centro con el bloque, o empieza un párrafo sangrado.
func (b *bloqueDeTexto) alineado(r *renglonDeTexto, izquierda, derecha, em float64, oculto bool) bool {
	borde := emMismoBorde
	if oculto {
		borde = 0.45
	}
	cerca := func(x, y float64) bool { return math.Abs(x-y) <= borde*em }
	p := b.ultimo()
	if d := trasElPunto(p); d > 0 && cerca(p.a+d, r.a) || trasElPunto(r) > 0 && b.esOtroPunto(r, cerca) {
		return true
	}
	if cerca(p.a, r.a) || cerca(p.hasta, r.hasta) && len(b.renglones) == 1 || cerca(p.a+p.hasta, r.a+r.hasta) {
		return true
	}
	todos := func(iguales func(*renglonDeTexto) bool) bool {
		return !slices.ContainsFunc(b.renglones, func(q *renglonDeTexto) bool { return !iguales(q) })
	}
	if todos(func(q *renglonDeTexto) bool { return cerca(q.hasta, r.hasta) }) {
		return true
	}
	if len(b.renglones) == 1 { // el primero, con sangría
		return r.a < p.a && p.a-r.a <= emSangria*em && !cabeDetras(p, r, derecha)
	}
	// El primero de otro párrafo, con la sangría que sea, o el segundo, de vuelta al borde.
	return cerca(r.a, izquierda) && p.a-r.a <= emSangria*em || cerca(p.a, izquierda) && r.a > p.a && r.a-p.a <= emSangria*em
}

// esOtroPunto dice si el renglón es otro elemento de la misma lista, o el primero de una
// que entra respecto al párrafo que la presenta.
func (b *bloqueDeTexto) esOtroPunto(r *renglonDeTexto, cerca func(x, y float64) bool) bool {
	return slices.ContainsFunc(b.renglones, func(q *renglonDeTexto) bool { return trasElPunto(q) > 0 && cerca(q.a, r.a) })
}

// cabeDetras dice si la primera palabra del renglón r habría cabido al final de p.
func cabeDetras(p, r *renglonDeTexto, derecha float64) bool {
	palabra := 0.0
	for i, l := range r.letras {
		if l.esEspacio() && !l.esTabulador() || i > 0 && sinEspaciosEntrePalabras(l.texto) {
			break
		}
		palabra += l.ancho + l.tras
	}
	return p.hasta+0.25*p.em+palabra <= derecha
}

// enBandera dice si esos renglones van centrados o a la derecha, que se ve sin leerlos.
func enBandera(rs []*renglonDeTexto, izquierda, derecha, em float64) string {
	tol, n := emMismoBorde*em, len(rs)
	alBorde, alOtro, centro := 0, 0, 0
	for _, r := range rs {
		if r.a-izquierda <= tol || trasElPunto(rs[0]) > 0 && math.Abs(r.a-rs[0].a-trasElPunto(rs[0])) <= tol {
			alBorde++
		}
		if derecha-r.hasta <= tol {
			alOtro++
		}
		if math.Abs(r.a+r.hasta-izquierda-derecha) <= 2*tol {
			centro++
		}
	}
	switch {
	case centro == n && alBorde < n && alOtro < n:
		return alinearCentro
	case alOtro == n && alBorde <= max(1, n/3) && n > 1:
		return alinearDerecha
	}
	return ""
}

// acabar mide el bloque y decide cómo se alinea y dónde acaban sus párrafos.
func (b *bloqueDeTexto) acabar() {
	var todas []letraPuesta
	b.izquierda, b.derecha = math.Inf(1), math.Inf(-1)
	for i, r := range b.renglones {
		b.izquierda, b.derecha = min(b.izquierda, r.a), max(b.derecha, r.hasta)
		todas = append(todas, r.letras...)
		if i > 0 {
			b.entreRenglones = append(b.entreRenglones, b.renglones[i-1].b-r.b)
		}
	}
	b.dominante = estiloDominante(todas)
	b.em = b.dominante.em()
	_, props := b.renglones[0].apuntado()
	if c := comoReal(props["Cuerpo"]); acotados(10, c) && c > 1 {
		b.em *= c
	}
	if a := comoReal(props["Ancho"]) * b.renglones[0].em; acotados(1e6, a) && a > 0 {
		if b.izquierda+a > b.derecha+0.01*b.em {
			b.derecha = b.izquierda + a
			b.reparte, b.conAncho = true, true
		}
	}
	b.interlineado = 1.2 * b.em
	if n := len(b.renglones); n > 1 {
		b.interlineado = (b.renglones[0].b - b.renglones[n-1].b) / float64(n-1)
	}
	b.saltos()
	b.alinear = b.alineacion()
	b.huecosDePalabra(todas)
	b.medir()
	b.soloMover = loQueNoSeReescribe(b, textoDeLetras(todas))
}

func (b *bloqueDeTexto) bordeDeSalto() float64 {
	if len(b.renglones) > 0 && b.renglones[0].esOculto() {
		return 0.45
	}
	return emMismoBorde
}

func (b *bloqueDeTexto) contarARas(borde float64) int {
	aRas := 0
	for _, r := range b.renglones {
		if b.derecha-r.hasta <= borde*b.em {
			aRas++
		}
	}
	return aRas
}

// saltos dice cómo sigue cada renglón en el siguiente.
func (b *bloqueDeTexto) saltos() {
	borde := b.bordeDeSalto()
	aRas := b.contarARas(borde)
	centrado := enBandera(b.renglones, b.izquierda, b.derecha, b.em) != ""
	cabe := func(i int) bool { return b.cabeElSiguiente(i, centrado) }
	llenos := len(b.renglones) > 2
	for i := range b.renglones[:len(b.renglones)-1] {
		llenos = llenos && !cabe(i)
	}
	ancho := b.derecha-b.izquierda >= emParrafoEstrecho*b.em
	for i, r := range b.renglones[:len(b.renglones)-1] {
		s := b.renglones[i+1]
		r.sigue = saltoDuro
		antes, despues := textoDeLetras(r.letras), textoDeLetras(s.letras)
		sig, _ := utf8.DecodeRuneInString(despues)
		como, apuntado := apuntadoComoSigue(r, s)
		switch {
		case apuntado:
			r.sigue = como
		case acabaEnGuion(antes, despues):
			r.sigue = saltoGuion
		case cabe(i), trasElPunto(s) > 0:
		case centrado: // cada renglón puede ser una línea aparte, y más si empieza con mayúscula
			if ancho && !acabaFrase(antes, despues) && (llenos || unicode.IsLower(sig)) {
				r.sigue = saltoSuave
			}
		case s.a-b.izquierda > 0.5*b.em && s.a-r.a-trasElPunto(r) > 0.5*b.em:
		case aRas >= 2 && b.derecha-r.hasta <= borde*b.em, ancho && !acabaFrase(antes, despues):
			r.sigue = saltoSuave
		}
		if r.sigue != saltoDuro {
			b.reparte = true
		}
	}
}

// cabeElSiguiente: la primera palabra del renglón siguiente cabía al final de este.
func (b *bloqueDeTexto) cabeElSiguiente(i int, centrado bool) bool {
	r, s := b.renglones[i], b.renglones[i+1]
	if centrado { // el hueco queda a los dos lados, o delante
		return cabeDetras(r, s, r.a+b.derecha-b.izquierda)
	}
	return cabeDetras(r, s, b.derecha)
}

// acabaEnGuion: el renglón parte una palabra con un guion.
func acabaEnGuion(antes, despues string) bool {
	ult, n := utf8.DecodeLastRuneInString(antes)
	if ult == '\u00ad' {
		return true
	}
	previa, _ := utf8.DecodeLastRuneInString(antes[:len(antes)-n])
	sig, _ := utf8.DecodeRuneInString(despues)
	return (ult == '-' || ult == '\u2010') && unicode.IsLetter(previa) && unicode.IsLower(sig)
}

// trasGuion: el renglón acaba en el guion de una palabra compuesta, que se queda («Madrid-Barcelona»).
func trasGuion(antes, despues string) bool {
	ult, n := utf8.DecodeLastRuneInString(antes)
	previa, _ := utf8.DecodeLastRuneInString(antes[:len(antes)-n])
	sig, _ := utf8.DecodeRuneInString(despues)
	deLetras := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	return (ult == '-' || ult == '\u2010') && deLetras(previa) && deLetras(sig)
}

// acabaFrase: tras un punto, una mayúscula. Sin otra prueba, son dos párrafos.
func acabaFrase(antes, despues string) bool {
	ult, _ := utf8.DecodeLastRuneInString(antes)
	sig, _ := utf8.DecodeRuneInString(despues)
	return strings.ContainsRune(".:!?;", ult) && !unicode.IsLower(sig)
}

// trasElPunto es a qué distancia del principio empieza el texto de un renglón que es un
// elemento de una lista; cero si no lo es.
func trasElPunto(r *renglonDeTexto) float64 {
	en := 0.0
	for i, l := range r.letras {
		switch {
		case l.esTabulador():
			return l.parada
		case l.esEspacio():
			if i == 0 || !esPunto(textoDeLetras(r.letras[:i])) {
				return 0
			}
			for _, l := range r.letras[i:] {
				if !l.esEspacio() {
					return en
				}
				en += l.ancho + l.tras
			}
			return 0
		}
		en += l.ancho + l.tras
	}
	return 0
}

func (b *bloqueDeTexto) alineacion() string {
	for _, r := range b.renglones {
		_, props := r.apuntado()
		switch a, _ := props["Alinear"].(pdfName); a {
		case alinearIzquierda, alinearCentro, alinearDerecha, justificado:
			return string(a)
		}
	}
	n := len(b.renglones)
	if n < 2 {
		return alinearIzquierda
	}
	bandera := enBandera(b.renglones, b.izquierda, b.derecha, b.em)
	ras, suaves := 0, 0
	for _, r := range b.renglones[:n-1] {
		if r.sigue != saltoDuro {
			suaves++
			if b.derecha-r.hasta <= emMismoBorde*b.em {
				ras++
			}
		}
	}
	switch {
	case suaves >= 2 && ras == suaves && bandera != alinearDerecha:
		return justificado
	case bandera != "":
		return bandera
	}
	return alinearIzquierda
}

// huecosDePalabra mide el hueco entre palabras de un texto que no las separa con una letra.
func (b *bloqueDeTexto) huecosDePalabra(ls []letraPuesta) {
	var huecos []float64
	letras, mas := 0, b.apuntado().palabras
	for _, l := range ls {
		if v := l.ancho - mas; l.clase == letraHueco && v < emHuecoLinea*b.em {
			huecos = append(huecos, v)
		} else if l.esEspacio() {
			letras++
		}
	}
	b.hueco = 0.25 * b.em
	if len(huecos) <= letras {
		return
	}
	b.huecoNatural = true
	slices.Sort(huecos)
	b.hueco = min(max(huecos[len(huecos)/2], 0.2*b.em), 0.4*b.em)
}

// loQueNoSeReescribe dice por qué las letras del bloque no se pueden cambiar, o nada.
func loQueNoSeReescribe(b *bloqueDeTexto, texto string) string {
	if strings.ContainsFunc(texto, esRTL) || necesitaModelado(texto) || necesitaSilabas(texto) {
		return soloMoverEscritura
	}
	letras, ilegibles := 0, 0
	for _, r := range b.renglones {
		for _, x := range r.ops {
			if x.st.fuente.vertical {
				return soloMoverEscritura
			}
			fuentes, _ := x.nivel.d.resolver(x.nivel.recursos["Font"]).(pdfDict)
			if fuentes[x.nombre] == nil {
				return soloMoverLetras
			}
		}
		for _, l := range r.letras {
			if l.ancho < 0 {
				return soloMoverLetras
			}
			if !l.esEspacio() {
				letras++
			}
			if l.texto == letraIlegible {
				ilegibles++
			}
		}
	}
	if 5*ilegibles > letras { // alguna suelta se conserva como está
		return soloMoverLetras
	}
	return ""
}
