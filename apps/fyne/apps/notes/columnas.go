// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strconv"
	"strings"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// LAS COLUMNAS DE UNA NOTA: dos o tres, una al lado de la otra, como las del editor de
// la web (`plantillaColumnas` de bloques.ts):
//
//	<div data-columnas="2"><div data-columna="">…</div><div data-columna="">…</div></div>
//
// En el modelo son una TABLA de una sola fila sin rejilla (`Tabla.Columnas`): cada
// columna es una celda, y sus bloques llevan su `Celda`. Así el cursor, las flechas, la
// selección, escribir y el deshacer funcionan dentro de una columna sin una línea más,
// igual que en una celda. Lo que no es de tabla —la rejilla, la barra de tabla, las
// filas— no se aplica a unas columnas.
//
// Dentro de una columna sí puede haber paneles y desplegables (en una celda no: la web
// no los mete ahí). Unas columnas dentro de una celda, de otra columna o de una caja no
// se aplanan, porque el modelo no anida tablas: van en un bloque opaco (opacoColumnas)
// que se pinta igual y se escribe tal como vino. Se ven, se buscan y se conservan, y el
// resto de la nota se edita; lo de dentro, no.
//
// Cómo se ven, de app.css: `my-3 grid gap-4`, las columnas a partes iguales y, en el
// editor, una guía punteada a 4 px de cada una (`outline-offset: 4px`). En el teléfono
// (`max-width: 639px`) van una debajo de otra.

// ColumnasPermitidas son los valores de `data-columnas`.
var ColumnasPermitidas = []string{"2", "3"}

// Medidas de las columnas: `gap-4`, `my-3` y el `outline-offset` de la guía.
var (
	huecoColumnas  = tema.Espacio(4)
	margenColumnas = tema.Espacio(3)
	desfaseGuia    = float32(4)
)

// apilarColumnas dice si las columnas van una debajo de otra: en la web es el
// `@media (max-width: 639px)`, que mira la PANTALLA (táctil o no) y no el ancho de la
// tarjeta. En pruebas de maquetado sin ventana abierta (`ventana == 0`) se usa
// `ancho < ui.CorteSM && ui.EsTactil()`.
func apilarColumnas(ancho, ventana float32) bool {
	if ventana > 0 {
		return ventana < ui.CorteSM
	}
	return ancho < ui.CorteSM && ui.EsTactil()
}

// opacoColumnas es la `Etiqueta` del bloque opaco que guarda unas columnas anidadas.
// No es una etiqueta HTML: el bloque se escribe con su `Crudo`.
const opacoColumnas = "columnas"

// esColumnas dice si un elemento abre unas columnas: `div[data-columnas]` con un valor
// de la lista.
func esColumnas(n *xhtml.Node) bool {
	return n.DataAtom == atom.Div && slices.Contains(ColumnasPermitidas, atributo(n, "data-columnas"))
}

// admiteCaja dice si lo que se está leyendo puede abrir un panel o un desplegable: fuera
// de toda tabla o dentro de una columna, y no en otro.
func (d *Documento) admiteCaja() bool {
	return d.caja == nil && (!d.celda.EnTabla() || d.celda.Tabla.EsColumnas())
}

// leerColumnas aplana unas columnas: una «tabla» de una fila con una celda por columna.
// Lo que no sea un `div[data-columna]` (texto suelto entre ellas) no se lee, así que no
// vuelve y la nota se abre en solo lectura.
func (d *Documento) leerColumnas(n *xhtml.Node) {
	t := &Tabla{Columnas: atributo(n, "data-columnas"), Atributos: n.Attr}
	fila := FilaTabla{Seccion: "tbody", Nueva: true}
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		if h.Type != xhtml.ElementNode || h.DataAtom != atom.Div || !tiene(h, "data-columna") {
			continue
		}
		d.celda = Celda{Tabla: t, Fila: 0, Col: len(fila.Celdas)}
		fila.Celdas = append(fila.Celdas, CeldaTabla{Atributos: h.Attr})
		d.abrir(Bloque{Tipo: Parrafo})
		d.contexto = Bloque{}
		for c := h.FirstChild; c != nil; c = c.NextSibling {
			d.recorrer(c, Tramo{}, 0)
		}
		d.cerrarSuelto(Celda{}, nil)
	}
	t.Filas = []FilaTabla{fila}
	d.celda = Celda{}
	if len(fila.Celdas) == 0 {
		// Sin columnas dentro no hay dónde escribir: un párrafo vacío en su sitio, que al
		// reescribirse no sale igual (no es fiel).
		d.abrir(Bloque{Tipo: Parrafo, Etiqueta: "div"})
	}
}

// escribirColumnas escribe los bloques de unas columnas con su forma: el `data-columnas`
// y un `div[data-columna]` por columna, con los atributos tal como venían (la web solo
// pone esos dos).
func escribirColumnas(b *strings.Builder, t *Tabla, porCelda map[[2]int][]Bloque) {
	b.WriteString("<div" + atributos(t.Atributos) + ">")
	if len(t.Filas) > 0 {
		for c, celda := range t.Filas[0].Celdas {
			b.WriteString("<div" + atributos(celda.Atributos) + ">")
			escribirBloques(b, porCelda[[2]int{0, c}])
			b.WriteString("</div>")
		}
	}
	b.WriteString("</div>")
}

// InsertarColumnas pone unas columnas (2 o 3) vacías en el cursor, con un párrafo vacío
// detrás, como la tabla. Devuelve el cursor en la primera. Dentro de una tabla o de unas
// columnas no hace nada: el modelo no las anida, y unas leídas ahí van opacas.
func (d *Documento) InsertarColumnas(p Pos, n int) Pos {
	valor := strconv.Itoa(n)
	if !slices.Contains(ColumnasPermitidas, valor) || len(d.Bloques) > 0 && d.Bloques[p.B].Celda.EnTabla() {
		return p
	}
	t := &Tabla{Columnas: valor, Atributos: []xhtml.Attribute{{Key: "data-columnas", Val: valor}}}
	fila := FilaTabla{Seccion: "tbody", Nueva: true}
	celdas := make([][][]Bloque, 1)
	for range n {
		fila.Celdas = append(fila.Celdas, CeldaTabla{Atributos: []xhtml.Attribute{{Key: "data-columna"}}})
		celdas[0] = append(celdas[0], []Bloque{{Tipo: Parrafo, Etiqueta: "p"}})
	}
	t.Filas = []FilaTabla{fila}
	if len(d.Bloques) > 0 && d.Bloques[p.B].Caja != nil {
		return p // tampoco dentro de un panel: entrarían opacas, sin poder escribir en ellas
	}
	return Pos{d.ponerConParrafo(p, aplanar(t, celdas)), 0}
}

// enColumnas dice si el bloque `i` es de unas columnas.
func (d *Documento) enColumnas(i int) bool {
	return i >= 0 && i < len(d.Bloques) && d.Bloques[i].Celda.Tabla.EsColumnas()
}

// ponerColumna mete en lo maquetado las líneas y los adornos de una columna maquetada
// aparte, llevados a (x0, y0) y con el índice de bloque del documento.
func (m *Maquetado) ponerColumna(cm *Maquetado, indice func(int) int, x0, y0, w float32) {
	primera := len(m.Lineas)
	for _, l := range cm.Lineas {
		l.Bloque = indice(l.Bloque)
		l.Y, l.Base, l.X0, l.X1 = l.Y+y0, l.Base+y0, l.X0+x0, l.X1+x0
		l.ZonaX0, l.ZonaX1 = x0, x0+w
		l.Trozos = slices.Clone(l.Trozos)
		for i := range l.Trozos {
			l.Trozos[i].X += x0
		}
		m.Lineas = append(m.Lineas, l)
	}
	for _, a := range cm.Adornos {
		a.Bloque, a.X, a.Y = indice(a.Bloque), a.X+x0, a.Y+y0
		m.Adornos = append(m.Adornos, a)
	}
	m.ponerLados(cm, primera, indice, x0, y0)
}

// columnas maqueta los bloques de UNAS columnas desde (x, y): cada una a su ancho y todas
// a la misma altura de arriba. Devuelve el alto y la caja de cada bloque. En el editor, la
// guía punteada de cada columna va a 4 px por fuera de ella.
func (m *Maquetado) columnas(bloques []Bloque, indice func(int) int, x, y, ancho float32, v tema.Variante) (float32, []CajaBloque) {
	t := bloques[0].Celda.Tabla
	n := 0
	if len(t.Filas) > 0 {
		n = len(t.Filas[0].Celdas)
	}
	n = max(n, 1)
	apilar := apilarColumnas(ancho, m.ventana)
	w := (ancho - huecoColumnas*float32(n-1)) / float32(n)
	if apilar {
		w = ancho
	}
	w = max(w, 1)
	cajas := make([]CajaBloque, len(bloques))
	var alto, yCol float32
	for c := range n {
		var desde, hasta int
		desde = slices.IndexFunc(bloques, func(b Bloque) bool { return b.Celda.Col == c })
		if desde < 0 {
			continue
		}
		hasta = desde
		for hasta < len(bloques) && bloques[hasta].Celda.Col == c {
			hasta++
		}
		doc := &Documento{Imagenes: m.imagenes, Pie: m.pie, franjaCodigo: m.franjaCodigo, desplegado: m.desplegado, rotuloExpandir: m.rotulo, alternadas: m.alternadas}
		for _, b := range bloques[desde:hasta] {
			b.Celda = Celda{}
			doc.Bloques = append(doc.Bloques, b)
		}
		cm := maquetarEn(doc, w, m.ventana, v, m.letra)
		x0, y0 := x+(w+huecoColumnas)*float32(c), y
		if apilar {
			x0, y0 = x, y+yCol
		}
		m.ponerColumna(cm, func(k int) int { return indice(desde + k) }, x0, y0, w)
		for i, cb := range cm.Bloques {
			cb.Y, cb.X = cb.Y+y0, cb.X+x0
			cajas[desde+i] = cb
		}
		if m.desplegado {
			m.Adornos = append(m.Adornos, Adorno{
				Tipo: adornoGuia, Bloque: indice(desde),
				X: x0 - desfaseGuia, Y: y0 - desfaseGuia, An: w + 2*desfaseGuia, Al: cm.Alto + 2*desfaseGuia,
			})
		}
		if apilar {
			yCol += cm.Alto + huecoColumnas
			alto = yCol - huecoColumnas
		} else {
			alto = max(alto, cm.Alto)
		}
	}
	if m.desplegado {
		// Las guías de una fila miden lo que la más alta: se ven como una rejilla.
		for k := range m.Adornos {
			if a := &m.Adornos[k]; a.Tipo == adornoGuia && !apilar && a.Y == y-desfaseGuia {
				a.Al = alto + 2*desfaseGuia
			}
		}
	}
	return alto, cajas
}

// columnasOpacas maqueta unas columnas guardadas enteras en un bloque (las de dentro de
// una celda, de otra columna o de un panel) desde (x, y) y con `ancho`: se leen aparte y
// todo lo suyo cuenta como del bloque `i`.
func (m *Maquetado) columnasOpacas(i int, b Bloque, x, y, ancho float32, v tema.Variante) float32 {
	d := m.leerOpaco(b)
	if len(d.Bloques) == 0 || !d.Bloques[0].Celda.Tabla.EsColumnas() {
		return 0
	}
	j := 1
	for j < len(d.Bloques) && d.Bloques[j].Celda.Tabla == d.Bloques[0].Celda.Tabla {
		j++
	}
	alto, _ := m.columnas(d.Bloques[:j], func(int) int { return i }, x, y, ancho, v)
	return alto
}

// leerOpaco lee lo de dentro de un bloque opaco, una vez por documento: sus desplegables se
// abren y se cierran al leer, y se reconocen por ser los mismos.
func (m *Maquetado) leerOpaco(b Bloque) *Documento {
	if m.doc == nil {
		return Leer(b.Crudo)
	}
	if d := m.doc.opacos[b.Crudo]; d != nil {
		return d
	}
	if m.doc.opacos == nil {
		m.doc.opacos = map[string]*Documento{}
	}
	d := Leer(b.Crudo)
	m.doc.opacos[b.Crudo] = d
	return d
}

// sueltoOpaco maqueta un bloque guardado entero porque esta vista no sabe reescribirlo
// (LeerNota) desde (x, y) y con `ancho`: se lee como el resto de la nota y todo lo suyo cuenta
// como del bloque `i`.
func (m *Maquetado) sueltoOpaco(i int, b Bloque, x, y, ancho float32, v tema.Variante) float32 {
	doc := *m.leerOpaco(b)
	doc.Imagenes, doc.Pie, doc.franjaCodigo, doc.desplegado, doc.rotuloExpandir, doc.alternadas = m.imagenes, m.pie, m.franjaCodigo, m.desplegado, m.rotulo, m.alternadas
	cm := maquetarEn(&doc, ancho, m.ventana, v, m.letra)
	m.ponerColumna(cm, func(int) int { return i }, x, y, ancho)
	return cm.Alto
}

// QuitarColumnas es «Quitar columnas»: deshace las columnas del bloque `p` y deja su
// contenido seguido, columna a columna, en su sitio, con sus paneles y sus listas. Una
// columna que solo tiene un párrafo vacío (como sale al insertarla) no deja nada; si
// todas son así, queda un párrafo vacío donde seguir escribiendo. Lo mismo, con los
// mismos casos, que `quitarColumnas` de la web (mover-bloques.ts). El cursor sigue en su
// bloque o, si era de una columna vacía, al principio de lo que queda.
func (d *Documento) QuitarColumnas(p Pos) Pos {
	if len(d.Bloques) == 0 || !d.Bloques[p.B].Celda.Tabla.EsColumnas() {
		return p
	}
	i, j := d.rangoTabla(p.B)
	var fuera []Bloque
	cursor := Pos{i, 0}
	for a := i; a < j; {
		b := a
		for b < j && d.Bloques[b].Celda == d.Bloques[a].Celda {
			b++
		}
		if b-a == 1 && columnaVacia(d.Bloques[a]) {
			a = b
			continue
		}
		for k := a; k < b; k++ {
			if k == p.B {
				cursor = Pos{i + len(fuera), p.O}
			}
			bl := d.Bloques[k]
			bl.Celda = Celda{}
			fuera = append(fuera, bl)
		}
		a = b
	}
	if len(fuera) == 0 {
		fuera = []Bloque{{Tipo: Parrafo, Etiqueta: "p"}}
	}
	d.Bloques = slices.Concat(d.Bloques[:i], fuera, d.Bloques[j:])
	return cursor
}

// columnaVacia dice si el único bloque de una columna es un párrafo sin nada.
func columnaVacia(b Bloque) bool {
	return b.Tipo == Parrafo && b.Caja == nil && b.Texto() == ""
}
