// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"math"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

func documentoComentado() *Contenido {
	c := documentoDePrueba()
	cero := 0
	c.Anotaciones = []AnotacionLeida{
		{Pagina: 0, Tipo: "Square", Rect: Rect{100, 600, 200, 700}, Texto: "caja", Grosor: 2, Color: &[3]float64{1, 0, 0}},
		{Pagina: 0, Tipo: "Line", Rect: Rect{100, 400, 300, 500}, Puntos: [][2]float64{{100, 400}, {300, 500}}, Grosor: 2},
		{Pagina: 0, Tipo: "Highlight", Rect: Rect{100, 300, 200, 320}},
		{Pagina: 0, Tipo: "Text", Rect: Rect{100, 200, 120, 220}, Texto: "nota", Bloqueado: true},
		{Pagina: 0, Tipo: "Text", Rect: Rect{100, 600, 200, 700}, Texto: "respuesta", RespuestaA: &cero},
		{Pagina: 1, Tipo: "Stamp", Rect: Rect{100, 600, 200, 650}},
	}
	return c
}

// enHoja es un punto del PDF en el SVG de la primera página.
func enHoja(p *Pantalla, x, y float64) [2]float64 {
	sx, sy := ASVG(p.hojas[0].pagina, x, y)
	return [2]float64{sx, sy}
}

func casiIgual(a, b float64) bool { return math.Abs(a-b) < 0.01 }

// De una figura se coge el borde y de una línea, la línea: dentro hay texto que se
// selecciona. Un resaltado y una respuesta no se cogen.
func TestQueComentarioHayAhi(t *testing.T) {
	p, w := pantallaConDocumento(t, documentoComentado(), PanelPaginas)
	defer w.Close()
	for nombre, x := range map[string]struct {
		x, y   float64
		quiero int
	}{
		"borde":     {100, 650, 0},
		"dentro":    {150, 650, -1},
		"línea":     {200, 450, 1},
		"su caja":   {120, 490, -1},
		"resaltado": {150, 310, -1},
		"nota":      {110, 210, 3},
		"nada":      {400, 100, -1},
	} {
		if got := p.comentarioEn(p.hojas[0], enHoja(p, x.x, x.y)); got != x.quiero {
			t.Errorf("%s: %d; quería %d", nombre, got, x.quiero)
		}
	}
}

func TestMoverYEstirarLaCaja(t *testing.T) {
	t.Parallel()
	pag := Pagina{Ancho: 200, Alto: 300}
	c := CajaSVG{X: 10, Y: 10, Ancho: 50, Alto: 40}
	if got := moverCaja(pag, c, 900, -900); got.X != 150 || got.Y != 0 {
		t.Errorf("se sale: %+v", got)
	}
	if got := moverCaja(pag, CajaSVG{X: -20, Y: 10, Ancho: 50, Alto: 40}, 30, 0); got.X != 10 {
		t.Errorf("no puede volver: %+v", got)
	}
	for i, quiero := range []CajaSVG{{5, 5, 55, 45}, {10, 5, 55, 45}, {10, 10, 55, 45}, {5, 10, 55, 45}} {
		dx, dy := 5.0, 5.0
		if i == 0 || i == 3 {
			dx = -5
		}
		if i < 2 {
			dy = -5
		}
		if got := estirarCaja(c, i, dx, dy, false); got != quiero {
			t.Errorf("esquina %d: %+v; quería %+v", i, got, quiero)
		}
	}
	if got := estirarCaja(c, 0, 500, 500, false); got != (CajaSVG{52, 42, 8, 8}) {
		t.Errorf("se da la vuelta: %+v", got)
	}
	// Un sello o una imagen guardan su proporción por las esquinas; por los lados, no.
	for _, x := range []struct {
		tirador int
		dx, dy  float64
		quiero  CajaSVG
	}{
		{2, 50, 0, CajaSVG{10, 10, 100, 80}},
		{2, 0, 40, CajaSVG{10, 10, 100, 80}},
		{2, 25, 40, CajaSVG{10, 10, 100, 80}},   // manda el que más crece
		{2, -25, 0, CajaSVG{10, 10, 25, 20}},    // y también se encoge
		{2, -5, -20, CajaSVG{10, 10, 25, 20}},   // manda el que más encoge
		{2, -25, 40, CajaSVG{10, 10, 75, 60}},   // uno a más y otro a menos
		{2, -900, -900, CajaSVG{10, 10, 10, 8}}, // hasta donde aún se coge
		{4, 7, -10, CajaSVG{10, 0, 50, 50}},
		{5, 10, 7, CajaSVG{10, 10, 60, 40}},
		{6, 7, 10, CajaSVG{10, 10, 50, 50}},
		{7, 10, 7, CajaSVG{20, 10, 40, 40}},
	} {
		if got := estirarCaja(c, x.tirador, x.dx, x.dy, true); got != x.quiero {
			t.Errorf("tirador %d, %v,%v: %+v; quería %+v", x.tirador, x.dx, x.dy, got, x.quiero)
		}
	}
	// Lo que ya es más fino que el mínimo no engorda por moverle un lado.
	if got := estirarCaja(CajaSVG{0, 0, 50, 2}, 5, 10, 0, true); got != (CajaSVG{0, 0, 60, 2}) {
		t.Errorf("una raya engorda: %+v", got)
	}
}

// Con el ratón se coge a la primera y se mueve; un clic en otro sitio lo suelta; y con una
// herramienta de dibujar no hay marco.
func TestCogerUnComentarioConLaMano(t *testing.T) {
	p, w := pantallaConDocumento(t, documentoComentado(), PanelPaginas)
	defer w.Close()
	h := p.hojas[0]
	desde := enHoja(p, 100, 650)
	h.AlGesto(h, Gesto{Desde: desde, Hasta: [2]float64{desde[0] + 30, desde[1] + 20}}, false)
	m := h.marco
	if m == nil || !slices.Equal(p.comentarios, []int{0}) {
		t.Fatalf("no se coge: %+v", m)
	}
	antes := RectEnSVG(h.pagina, m.rect)
	if caja, _ := m.comoQueda(); !casiIgual(caja.X, antes.X+30) || !casiIgual(caja.Y, antes.Y+20) || caja.Ancho != antes.Ancho {
		t.Errorf("va a %+v desde %+v", caja, antes)
	}
	// Al motor, en coordenadas del PDF: lo que baja en la hoja baja en la página.
	if r := m.cambio()["rect"].(Rect); !casiIgual(r[0], 130) || !casiIgual(r[1], 580) || !casiIgual(r[2], 230) || !casiIgual(r[3], 680) {
		t.Errorf("se manda %v", r)
	}
	visto := false
	todos(h, func(o fyne.CanvasObject) { visto = visto || o == fyne.CanvasObject(m) })
	if !visto || m.Size().Width <= 0 || m.opciones.Size().Width <= 0 {
		t.Error("el marco no se ve en la hoja")
	}
	m.dejar()
	nada := enHoja(p, 400, 100)
	h.AlGesto(h, Gesto{Desde: nada, Hasta: nada}, true)
	if h.marco != nil || len(p.comentarios) != 0 {
		t.Error("un clic fuera no lo suelta")
	}
	p.elegirComentario(1)
	p.barra.Herramienta = Rectangulo
	p.sincronizarHojas()
	if h.marco != nil {
		t.Error("con otra herramienta sigue el marco")
	}
}

// Los tiradores: las esquinas de una figura, los extremos de una línea, y ninguno en uno
// bloqueado ni en un resaltado, que sí se eligen desde la lista.
func TestLosTiradoresDeCadaComentario(t *testing.T) {
	p, w := pantallaConDocumento(t, documentoComentado(), PanelPaginas)
	defer w.Close()
	for cual, asas := range map[int]int{0: 4, 1: 2, 2: 0, 3: 0} {
		p.elegirComentario(cual)
		m := p.hojas[0].marco
		if m == nil || len(m.mangos()) != asas {
			t.Errorf("%d: %+v", cual, m)
		}
	}
	p.elegirComentario(1)
	m := p.hojas[0].marco
	fin := m.mangos()[1]
	z := m.h.zoom
	pos := fyne.NewPos(float32(fin[0]*z)-m.Position().X, float32(fin[1]*z)-m.Position().Y)
	m.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: pos.AddXY(20, 10)}, Dragged: fyne.NewDelta(20, 10)})
	_, puntos := m.comoQueda()
	if m.tirador != 1 || !casiIgual(puntos[1][0], fin[0]+20/z) || !casiIgual(puntos[1][1], fin[1]+10/z) || puntos[0] != m.mangos()[0] {
		t.Errorf("tirador %d, puntos %v", m.tirador, puntos)
	}
	if q := m.cambio()["puntos"].([][2]float64); !casiIgual(q[0][0], 100) || !casiIgual(q[0][1], 400) || !casiIgual(q[1][0], 300+20/z) || !casiIgual(q[1][1], 500-10/z) {
		t.Errorf("se manda %v", q)
	}
	p.elegirComentario(5)
	if p.hojas[0].marco != nil || p.hojas[1].marco == nil {
		t.Error("el marco va en su página")
	}
}

// Las flechas lo mueven, y al parar se guarda una vez; Escape lo suelta.
func TestMoverConLasFlechas(t *testing.T) {
	p, w := pantallaConDocumento(t, documentoComentado(), PanelPaginas)
	defer w.Close()
	var pendiente []func()
	defer func(f func(func())) { luego = f }(luego)
	luego = func(f func()) { pendiente = append(pendiente, f) }
	p.elegirComentario(0)
	m := p.hojas[0].marco
	for range 3 {
		m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	}
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if !m.cogido || m.dx != 3 || m.dy != 1 || m.porTeclado != 4 || len(pendiente) != 4 {
		t.Fatalf("dx %v dy %v, %d esperas", m.dx, m.dy, len(pendiente))
	}
	pendiente[0]() // aún se estaba moviendo
	if m.porTeclado != 4 {
		t.Error("se guarda antes de parar")
	}
	pendiente[3]()
	if m.porTeclado != 0 {
		t.Error("no se guarda al parar")
	}
	if !strings.Contains(m.AccessibilityLabel(), "caja") || !strings.Contains(m.AccessibilityLabel(), "Flechas") {
		t.Errorf("se anuncia %q", m.AccessibilityLabel())
	}
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if len(p.comentarios) != 0 {
		t.Error("Escape no lo suelta")
	}
	p.elegirComentario(3)
	bloqueada := p.hojas[0].marco
	bloqueada.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if bloqueada.cogido {
		t.Error("una nota bloqueada se mueve")
	}
	h := p.hojas[0]
	desde := enHoja(p, 110, 210)
	h.AlGesto(h, Gesto{Desde: desde, Hasta: [2]float64{desde[0] + 30, desde[1]}}, false)
	if h.marco == nil || !slices.Equal(p.comentarios, []int{3}) || h.marco.cogido {
		t.Error("una nota bloqueada se elige, y con el ratón tampoco se mueve")
	}
}

// Desde la lista se corrige el texto de un comentario y el de una respuesta.
func TestCorregirDesdeLaLista(t *testing.T) {
	p, w := pantallaConDocumento(t, documentoComentado(), PanelComentarios)
	defer w.Close()
	c := p.panel.comentariosP
	for _, i := range []int{0, 4} {
		c.corregir(i)
		visto := false
		todos(w.Content(), func(o fyne.CanvasObject) { visto = visto || o == fyne.CanvasObject(c.correccion) })
		if !visto || c.correccion.Texto() != p.Contenido.Anotaciones[i].Texto {
			t.Errorf("%d: no se abre su texto", i)
		}
	}
	// «Ir» lo elige en su página.
	c.correccion = nil
	c.rehacer()
	for _, a := range accionesDeTexto(w, "Ir")[:1] {
		a.Tapped(nil)
	}
	if !slices.Equal(p.comentarios, []int{0}) || p.hojas[0].marco == nil {
		t.Errorf("«Ir» deja elegidos %v", p.comentarios)
	}
}

func accionesDeTexto(w fyne.Window, texto string) []*Accion {
	var out []*Accion
	todos(w.Content(), func(o fyne.CanvasObject) {
		if a, ok := o.(*Accion); ok && a.Texto == texto {
			out = append(out, a)
		}
	})
	return out
}

// Con Mayúsculas se eligen varios de una página, que se mueven, se alinean, cambian de color y se
// borran a la vez.
func TestElegirVariosComentarios(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(2, "x"))
	hacer := func(f func()) {
		t.Helper()
		antes := p.Contenido
		f()
		hasta(t, func() bool { return !p.Trabajando && p.Contenido != antes })
		if p.Error != "" {
			t.Fatal(p.Error)
		}
	}
	rojo := [3]float64{1, 0, 0}
	hacer(func() {
		p.anotar([]AnotacionNueva{
			{Pagina: 0, Tipo: "rectangulo", Rect: &Rect{100, 600, 200, 700}, Color: rojo, Grosor: 2},
			{Pagina: 0, Tipo: "rectangulo", Rect: &Rect{300, 500, 340, 560}, Color: rojo, Grosor: 4},
			{Pagina: 0, Tipo: "nota", Rect: &Rect{400, 300, 420, 320}, Texto: "nota", Color: rojo},
			{Pagina: 1, Tipo: "nota", Rect: &Rect{100, 300, 120, 320}, Texto: "otra", Color: rojo},
		})
	})
	rects := func() (out []Rect) {
		for _, a := range p.Contenido.Anotaciones {
			out = append(out, a.Rect)
		}
		return out
	}
	elegidos := func(quiero ...int) {
		t.Helper()
		if !slices.Equal(p.comentarios, quiero) {
			t.Fatalf("elegidos %v; quería %v", p.comentarios, quiero)
		}
	}
	h, antes := p.hojas[0], rects()
	pulsar := func(x, y float64, sumar bool) {
		q := enHoja(p, x, y)
		p.gestoSobreComentario(h, Gesto{Desde: q, Hasta: q}, false, sumar)
		p.gestoSobreComentario(h, Gesto{Desde: q, Hasta: q}, true, sumar)
	}
	pulsar(100, 650, false)
	pulsar(300, 530, true)
	elegidos(0, 1)
	pulsar(100, 650, true)
	elegidos(1)
	pulsar(100, 650, true)
	pulsar(50, 50, true) // con Mayúsculas, lo vacío no los suelta
	elegidos(1, 0)
	if m := h.marco; m.asas != sinTiradores || len(m.partes) != 2 || m.nombre != "Rectángulo, Rectángulo" || !casiRect(m.rect, Rect{100, 500, 340, 700}) {
		t.Errorf("%v partes, %q, %v", len(m.partes), m.nombre, m.rect)
	}
	m := h.marco
	m.abrir() // no hay un texto de los dos
	if p.PanelAbierto && p.panel.comentariosP != nil && p.panel.comentariosP.correccion != nil {
		t.Error("se escribe en uno de los dos")
	}

	// Cogidos por uno van los dos, y siguen elegidos.
	hacer(func() {
		q := enHoja(p, 100, 650)
		p.gestoSobreComentario(h, Gesto{Desde: q, Hasta: alLado(q, 12, 7)}, true, false)
	})
	elegidos(1, 0)
	for i, r := range rects() {
		quiero := antes[i]
		if i < 2 {
			quiero = Rect{quiero[0] + 12, quiero[1] - 7, quiero[2] + 12, quiero[3] - 7}
		}
		if !casiRect(r, quiero) {
			t.Errorf("el %d queda en %v; quería %v", i, r, quiero)
		}
	}

	// De varios se enseña lo que tienen igual, y cambia en todos.
	h = p.hojas[0]
	var grosor *ui.Selector
	var muestras int
	todos(h.marco.opciones, func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Selector:
			grosor = x
		case *ui.MuestraColor:
			muestras++
		}
	})
	if grosor == nil || grosor.Elegida != -1 || muestras != len(ColoresAnotacion) || ofrece(h.marco.opciones, "Editar") {
		t.Fatalf("grosor %+v, %d colores", grosor, muestras)
	}
	hacer(func() { grosor.AlElegir(slices.Index(grosoresDeComentario, 6)) })
	if as := p.Contenido.Anotaciones; as[0].Grosor != 6 || as[1].Grosor != 6 {
		t.Errorf("quedan con %v y %v", as[0].Grosor, as[1].Grosor)
	}

	// Alinear va por el orden en que se eligieron.
	menu := menuAlinear(t, p, w)
	if len(menu) != 10 || !menu["Distribuir horizontalmente"].Inerte {
		t.Fatalf("se ofrecen %d", len(menu))
	}
	hacer(func() { menu["Alinear arriba"].Tapped(nil) })
	if q := rects(); !casiIgual(q[0][3], 693) || !casiIgual(q[1][3], 693) || !casiIgual(q[1][1], 633) || !casiIgual(q[1][0], 312) {
		t.Errorf("quedan en %v", q)
	}

	// Un clic en el marco deja solo el que hay ahí; uno de otra página empieza de nuevo.
	h = p.hojas[0]
	q := enHoja(p, 112, 643)
	h.marco.Tapped(&fyne.PointEvent{Position: fyne.NewPos(float32(q[0]*h.zoom), float32(q[1]*h.zoom)).Subtract(h.marco.Position())})
	elegidos(0)
	p.pulsarComentario(2, true)
	elegidos(0, 2)
	p.pulsarComentario(3, true)
	elegidos(3)
	p.elegirComentarios([]int{2, 0})
	hacer(func() { h.marco.borrar() })
	elegidos()
	if as := p.Contenido.Anotaciones; len(as) != 2 || as[1].Pagina != 1 {
		t.Errorf("quedan %+v", as)
	}
}

// Si entre los elegidos hay uno bloqueado o que va con su texto, no se mueve ninguno.
func TestVariosConUnoQueNoSeMueve(t *testing.T) {
	p, w := pantallaConDocumento(t, documentoComentado(), PanelPaginas)
	defer w.Close()
	for _, x := range []struct {
		cuales            []int
		alinear, inerte   bool
		quieto, bloqueado bool
	}{
		{[]int{0, 1}, true, false, false, false},
		{[]int{0, 2}, false, false, true, false},
		{[]int{0, 3}, false, true, false, true},
	} {
		p.elegirComentarios(x.cuales)
		m := p.hojas[0].marco
		if m.quieto != x.quieto || m.bloqueado != x.bloqueado || ofrece(m.opciones, "Alinear") != x.alinear || accionDe(t, m.opciones, "Eliminar").Inerte != x.inerte {
			t.Errorf("%v: %+v", x.cuales, m.cogible)
		}
		if ofrece(m.opciones, "Editar") {
			t.Errorf("%v: se edita uno", x.cuales)
		}
	}
	p.elegirComentario(5)
	p.elegirComentarios([]int{0, 99})
	if len(p.comentarios) != 0 {
		t.Errorf("elige %v", p.comentarios)
	}
}
