// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// LOS NÚMEROS DE LÍNEA Y EL AJUSTE DE UN BLOQUE DE CÓDIGO (`pre[data-lineas]` y
// `pre[data-ajuste]`), y lo que pinta lo nuevo de las tablas y las columnas.
//
// Los números van en su columna, como `.notes-lineas` de app.css: `w-10` a la derecha,
// en la monoespaciada de `text-sm` y en `text-subtle`, y el texto empieza a `pl-13` del
// borde del bloque. Se numeran las líneas del CÓDIGO, no las de la pantalla: una línea
// larga que se parte lleva un solo número, en su primera fila.
//
// El ajuste: en la web, sin `data-ajuste` la línea larga no se parte y el bloque se
// desplaza de lado; con él se parte por cualquier letra (`overflow-wrap: anywhere`). Aquí
// igual, con lo de «El desplazamiento de lado» más abajo.

// Medidas de los números de línea: `w-10` su columna y `pl-13` donde empieza el código.
var (
	anchoNumerosCodigo  = tema.Espacio(10)
	sangriaCodigoLineas = tema.Espacio(13)
)

// numerarCodigo pone el número de cada línea del código del bloque `i` (cuyas líneas
// maquetadas empiezan en `primera`), a la derecha de `derecha`.
func (m *Maquetado) numerarCodigo(i int, b Bloque, primera int, derecha float32, e estiloBloque) {
	texto := []rune(b.Texto())
	for _, l := range m.Lineas[primera:] {
		if l.Bloque != i {
			continue
		}
		if l.Desde > 0 && l.Desde <= len(texto) && texto[l.Desde-1] != '\n' {
			continue // la continuación de una línea partida no lleva número
		}
		n := strings.Count(string(texto[:min(l.Desde, len(texto))]), "\n") + 1
		m.Adornos = append(m.Adornos, Adorno{
			Tipo: adornoLineas, Bloque: i, X: derecha, Y: l.Y, Al: l.Alto,
			Texto: strconv.Itoa(n), escalon: e.escalon,
		})
	}
}

// letraALetra parte los pedazos de texto de un bloque en letras sueltas que se pueden
// cortar: el `overflow-wrap: anywhere` del código con ajuste.
func letraALetra(ps []pedazo) []pedazo {
	out := make([]pedazo, 0, len(ps))
	for _, p := range ps {
		if p.blanco || p.salto || p.img != nil {
			out = append(out, p)
			continue
		}
		k := 0
		for _, r := range p.texto {
			out = append(out, pedazo{texto: string(r), desde: p.desde + k, estilo: p.estilo, corte: true})
			k++
		}
	}
	return out
}

// pintarAdornoNuevo pinta la guía de una columna, el número de una fila de tabla y los
// números de línea del código.
func pintarAdornoNuevo(a Adorno, v tema.Variante) []fyne.CanvasObject {
	switch a.Tipo {
	case adornoGuia:
		g := ui.NuevoBordeDiscontinuo(tema.Borde, tema.RadioSM, "border")
		g.Move(fyne.NewPos(a.X, a.Y))
		g.Resize(fyne.NewSize(a.An, a.Al))
		return []fyne.CanvasObject{g}
	case adornoNumeroFila, adornoLineas:
		est := estiloTrozo{escalon: a.escalon, mono: a.Tipo == adornoLineas}
		cara, estilo := caraDe(est)
		t := canvas.NewText(a.Texto, tema.Color("text-subtle", v))
		t.TextSize, t.TextStyle, t.FontSource = a.escalon.Tam, estilo, cara
		w := medirTrozo(a.Texto, est)
		x := a.X - w
		if a.Tipo == adornoNumeroFila {
			x = a.X + a.An - pxCeldaTabla - w // `text-right` dentro de su `px-2`
		}
		t.Move(fyne.NewPos(x, a.Y+(a.escalon.Linea-altoFuenteDe(a.escalon.Tam))/2))
		t.Resize(t.MinSize())
		return []fyne.CanvasObject{t}
	case adornoVineta, adornoNumero, adornoCasilla, adornoFilo, adornoFondo, adornoRegla, adornoCaja,
		adornoPanel, adornoIcono, adornoCabecera, adornoDecision, adornoEtiqueta, adornoCorreo:
	}
	return nil
}

// # El desplazamiento de lado
//
// Sin ajuste, el bloque se maqueta sin partir las líneas (estiloBloque.sinPartir) y, si
// lo más largo no cabe, queda en Maquetado.Lados con la caja que recorta y lo que mide lo
// que se desplaza. Quien lo pinta (el editor y la prosa) mete lo de sus líneas en un
// ui.DesplazaLado del tamaño de esa caja (ladosCodigo), que corre con la rueda de lado
// —Mayús con la rueda, el trackpad— y con el dedo, y le pasa a la página la rueda
// vertical. Las líneas se corren en lo maquetado lo que vaya desplazado
// (Maquetado.corrido), así que el clic, el cursor, la selección y «Buscar en la nota»
// caen donde se ve; y en el editor el bloque sigue al cursor y el ratón selecciona
// arrastrando, como en un `<pre>`.
//
// La caja es el fondo del bloque, como el `overflow-x: auto` del `<pre>`, que recorta en
// su relleno: el texto corrido pasa por debajo del `px-3`. Con números de línea empieza
// detrás de ellos: en la web pasaba por debajo de los números (son una capa encima), y se
// leían montados sobre el código. El relleno de la derecha también se desplaza, como en
// Chromium, para que lo último no quede pegado al borde.

// LadoCodigo es un bloque de código que se desplaza de lado: la caja que recorta (X, Y,
// An, Al, en lo maquetado) y lo que mide de ancho lo que se desplaza, desde X.
type LadoCodigo struct {
	Bloque       int
	X, Y, An, Al float32
	Contenido    float32
}

// ponerLado apunta el bloque de código `i` —de fondo `borde`..`borde+an` y `y`..`y+alto`,
// con sus líneas desde `primera`— entre los que se desplazan, si no cabe.
func (m *Maquetado) ponerLado(i, primera int, numeros bool, borde, y, an, alto float32) {
	x := borde
	if numeros {
		x = borde + anchoNumerosCodigo
	}
	var fin float32
	for _, l := range m.Lineas[primera:] {
		if l.Bloque == i {
			fin = max(fin, l.X1)
		}
	}
	lado := LadoCodigo{Bloque: i, X: x, Y: y, An: borde + an - x, Al: alto, Contenido: fin + pxCodigo - x}
	if lado.Contenido <= lado.An+0.5 {
		return
	}
	m.Lados = append(m.Lados, lado)
	for k := primera; k < len(m.Lineas); k++ {
		if m.Lineas[k].Bloque == i {
			m.Lineas[k].lado = len(m.Lados)
		}
	}
}

// ponerLados lleva a `m` los Lados de lo maquetado aparte `cm` (una celda, una columna),
// cuyas líneas ya están al final de m.Lineas desde `primera`: corridos (dx, dy), con el
// bloque que diga `indice` y las líneas apuntando a los suyos.
func (m *Maquetado) ponerLados(cm *Maquetado, primera int, indice func(int) int, dx, dy float32) {
	if len(cm.Lados) == 0 {
		return
	}
	base := len(m.Lados)
	for _, l := range cm.Lados {
		l.Bloque, l.X, l.Y = indice(l.Bloque), l.X+dx, l.Y+dy
		m.Lados = append(m.Lados, l)
	}
	for k := primera; k < len(m.Lineas); k++ {
		if m.Lineas[k].lado > 0 {
			m.Lineas[k].lado += base
		}
	}
}

// corrido es lo maquetado con las líneas de cada uno de Lados corridas lo que diga `x`
// de él: donde se ven. No toca `m`, que la prosa guarda entre colocaciones.
func (m *Maquetado) corrido(x []float32) *Maquetado {
	if !slices.ContainsFunc(x, func(d float32) bool { return d != 0 }) {
		return m
	}
	c := *m
	c.Lineas = slices.Clone(m.Lineas)
	for k := range c.Lineas {
		l := &c.Lineas[k]
		if l.lado == 0 || l.lado > len(x) || x[l.lado-1] == 0 {
			continue
		}
		d := x[l.lado-1]
		l.X0, l.X1 = l.X0-d, l.X1-d
		l.Trozos = slices.Clone(l.Trozos)
		for t := range l.Trozos {
			l.Trozos[t].X -= d
		}
	}
	return &c
}

// xEnLinea es `x` dentro de lo que se ve de la línea: en un bloque que se desplaza, sin
// salirse de su caja, para que pulsar en el hueco de los números o fuera del fondo no
// caiga en el texto corrido que no se ve.
func (m *Maquetado) xEnLinea(l LineaProsa, x float32) float32 {
	if l.lado == 0 || l.lado > len(m.Lados) {
		return x
	}
	c := m.Lados[l.lado-1]
	return min(max(x, c.X), c.X+c.An)
}

// deLado apunta de qué bloque que se desplaza es cada objeto pintado: su índice en
// Maquetado.Lados más uno. Nil no apunta nada.
type deLado map[fyne.CanvasObject]int

// de apunta los objetos de la línea l, si va en un bloque que se desplaza, y los devuelve.
func (d deLado) de(l LineaProsa, objs ...fyne.CanvasObject) []fyne.CanvasObject {
	if d != nil && l.lado > 0 {
		for _, o := range objs {
			d[o] = l.lado
		}
	}
	return objs
}

// ladosCodigo son los desplazadores de los bloques que se desplazan de lado, por su orden
// en Maquetado.Lados: los mismos entre colocaciones, porque guardan lo desplazado.
type ladosCodigo struct {
	ds    []*ui.DesplazaLado
	conts []*fyne.Container
	// pagina es el desplazador de la página, que se lleva la rueda vertical; raton, quien
	// se lleva el arrastre del ratón (el editor, que selecciona); repintar, lo que hace
	// el dueño cuando un bloque se desplaza.
	pagina   func() fyne.Scrollable
	raton    fyne.Draggable
	repintar func()
	// colocando calla AlDesplazar mientras el dueño coloca: es él quien los mueve.
	colocando bool
}

// colocar pone un desplazador por cada uno de m.Lados, en `origen` más su caja, y dice
// cuánto va desplazado cada uno. Hasta acabar, lo que muevan no repinta (acabar).
func (lc *ladosCodigo) colocar(m *Maquetado, origen fyne.Position) []float32 {
	lc.colocando = true
	xs := make([]float32, len(m.Lados))
	for k, l := range m.Lados {
		if k == len(lc.ds) {
			cont := container.NewWithoutLayout()
			d := ui.NuevoDesplazaLado(cont, 0, lc.afuera)
			d.AlDesplazar = lc.alDesplazar
			lc.ds, lc.conts = append(lc.ds, d), append(lc.conts, cont)
		}
		d := lc.ds[k]
		d.Raton, d.Ancho = lc.raton, l.Contenido
		d.Move(origen.AddXY(l.X, l.Y))
		d.Resize(fyne.NewSize(l.An, l.Al))
		xs[k] = min(d.X(), max(l.Contenido-l.An, 0))
	}
	lc.ds, lc.conts = lc.ds[:len(m.Lados)], lc.conts[:len(m.Lados)]
	return xs
}

// mostrar desplaza el bloque `k` lo justo para que se vea de `x` a `x+ancho` de lo que
// se desplaza (el cursor, con su relleno a cada lado), y dice cuánto queda desplazado.
func (lc *ladosCodigo) mostrar(k int, x, ancho float32) float32 {
	d := lc.ds[k]
	d.Mostrar(x, ancho)
	return d.X()
}

// repartir mete en el desplazador de cada bloque lo que deLado apunta como suyo, en el
// orden en que venía, y lo pone en la lista donde estaba lo primero suyo. Llega colocado
// en el sistema del dueño y ya corrido (xs): dentro va relativo a la caja y sin correr,
// que el desplazador corre lo que lleva. Acaba la colocación.
func (lc *ladosCodigo) repartir(objs []fyne.CanvasObject, de deLado, xs []float32) []fyne.CanvasObject {
	defer func() { lc.colocando = false }()
	if len(lc.ds) == 0 {
		return objs
	}
	dentro := make([][]fyne.CanvasObject, len(lc.ds))
	puesto := make([]bool, len(lc.ds))
	out := make([]fyne.CanvasObject, 0, len(objs))
	for _, o := range objs {
		k := de[o] - 1
		if k < 0 || k >= len(lc.ds) {
			out = append(out, o)
			continue
		}
		o.Move(o.Position().Subtract(lc.ds[k].Position()).AddXY(xs[k], 0))
		dentro[k] = append(dentro[k], o)
		if !puesto[k] {
			puesto[k] = true
			out = append(out, lc.ds[k])
		}
	}
	for k, d := range lc.ds {
		lc.conts[k].Objects = dentro[k]
		if !puesto[k] {
			out = append(out, d)
		}
		d.Refresh()
	}
	return out
}

func (lc *ladosCodigo) afuera() fyne.Scrollable {
	if lc.pagina == nil {
		return nil
	}
	return lc.pagina()
}

func (lc *ladosCodigo) alDesplazar() {
	if !lc.colocando && lc.repintar != nil {
		lc.repintar()
	}
}
