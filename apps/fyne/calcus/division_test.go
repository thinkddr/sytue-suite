// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// libroDividido es una hoja con algo en A1:Z60, y lo que se le añada.
func libroDividido(extra string) string {
	var b strings.Builder
	for f := 1; f <= 60; f++ {
		for c := 'A'; c <= 'Z'; c++ {
			fmt.Fprintf(&b, `"%c%d":"%c%d",`, c, f, c, f)
		}
	}
	return `{"active":0,"sheets":[{"name":"H","cells":{` + strings.TrimSuffix(b.String(), ",") + `}` + extra + `}]}`
}

func abrirDividida(t *testing.T, extra string) *Lienzo {
	t.Helper()
	c := lienzoDePrueba()
	if !c.Cargar(libroDividido(extra)) {
		t.Fatal("no se abrió el libro")
	}
	test.NewTempWindow(t, c).Resize(fyne.NewSize(900, 600))
	return c
}

// enPanel es el centro de una celda en un panel, en sus coordenadas.
func enPanel(r *Rejilla, c, f int) fyne.Position {
	vw := r.vista()
	return fyne.NewPos(vw.x(c)+vw.ancho(c)/2, vw.y(f)+vw.alto(f)/2)
}

const enCuatro = `,"split":{"x":192,"col":2,"y":96,"row":4}`

// TestDividirPorLaCeldaActiva quita lo inmovilizado, deja la rejilla en el último panel, sin
// cabeceras, y se deshace.
func TestDividirPorLaCeldaActiva(t *testing.T) {
	c := abrirDividida(t, `,"freeze":{"cols":1,"rows":0}`)
	c.Rejilla.Seleccionar(2, 4, false)
	c.Mandar(CmdDividir, "")
	d, v := c.Libro.Division(), &c.ventana
	if d == nil || *d != (analisis.Division{X: 192, Col: 2, Y: 96, Row: 4}) || c.Libro.Fijas() != (Fijas{}) {
		t.Fatalf("divide en %+v, fijas %+v", d, c.Libro.Fijas())
	}
	if v.puesto != (panelHoja{1, 1}) || c.Rejilla.desX != 192 || c.Rejilla.desY != 96 {
		t.Errorf("la rejilla está en %v, en (%v, %v)", v.puesto, c.Rejilla.desX, c.Rejilla.desY)
	}
	if ox, oy := c.Rejilla.origen(); ox != 0 || oy != 0 {
		t.Errorf("lleva cabeceras: %v, %v", ox, oy)
	}
	if ox, oy := v.espejos[panelHoja{}].rj.origen(); ox != AnchoCabecera || oy != AltoCelda {
		t.Errorf("el primero no las lleva: %v, %v", ox, oy)
	}
	// Los cuatro llenan la ventana, con sus barras en medio.
	t0, t1 := v.espejos[panelHoja{}].rj, c.Rejilla
	if got := t0.Size().Width; got != 192+AnchoCabecera {
		t.Errorf("el primero mide %v", got)
	}
	if got := t1.Position().X + t1.Size().Width; got != v.marco.Size().Width || t1.Position().X != t0.Size().Width+grosorCorte {
		t.Errorf("el último va de %v a %v", t1.Position().X, got)
	}
	c.Deshacer(false)
	if c.Libro.Division() != nil || c.Libro.Fijas().Cols != 1 || len(v.marco.Objects) != 1 || c.Rejilla.Position() != (fyne.Position{}) {
		t.Errorf("no se deshace: %+v, %d objetos", c.Libro.Division(), len(v.marco.Objects))
	}
	c.Deshacer(true)
	c.Mandar(CmdFijar, "0,1")
	if c.Libro.Division() != nil || c.Libro.Fijas().Rows != 1 {
		t.Error("inmovilizar no quita la división")
	}
}

// TestLosPanelesCorrenPorSuCuenta: los de una columna juntos a lo ancho, y los de una fila, a lo
// alto; la rueda no trae la rejilla.
func TestLosPanelesCorrenPorSuCuenta(t *testing.T) {
	c := abrirDividida(t, enCuatro)
	v := &c.ventana
	ultimo := v.espejos[panelHoja{1, 1}]
	if ultimo.rj.desX != 192 || ultimo.rj.desY != 96 {
		t.Fatalf("el último empieza en (%v, %v)", ultimo.rj.desX, ultimo.rj.desY)
	}
	ultimo.velo.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(-300, -480)})
	for p, quiero := range map[panelHoja][2]float32{{1, 1}: {492, 576}, {1, 0}: {492, 0}, {0, 1}: {0, 576}} {
		if r := v.espejos[p].rj; r.desX != quiero[0] || r.desY != quiero[1] {
			t.Errorf("el panel %v va por (%v, %v), quiero %v", p, r.desX, r.desY, quiero)
		}
	}
	if v.puesto != (panelHoja{}) || c.Rejilla.desX != 0 || c.Rejilla.desY != 0 {
		t.Errorf("la rueda ha movido la rejilla: %v (%v, %v)", v.puesto, c.Rejilla.desX, c.Rejilla.desY)
	}
	c.Rejilla.Desplazar(0, 48)
	if got := v.espejos[panelHoja{1, 0}].rj.desY; got != 48 {
		t.Errorf("el de al lado no la sigue: %v", got)
	}
}

// TestPulsarEnOtroPanelTraeLaRejilla con la pulsación, sin apuntar nada en el historial.
func TestPulsarEnOtroPanelTraeLaRejilla(t *testing.T) {
	c := abrirDividida(t, `,"split":{"y":96,"row":4}`)
	v := &c.ventana
	abajo := v.espejos[panelHoja{0, 1}]
	c.correrPanel(abajo, 0, 864) // empieza en la fila 41
	pulsar := func(e *espejo, col, fila int, b desktop.MouseButton) {
		ev := &desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: enPanel(e.rj, col, fila)}, Button: b}
		e.velo.MouseDown(ev)
		c.Rejilla.MouseUp(ev)
	}
	pulsar(abajo, 1, 44, desktop.MouseButtonPrimary)
	if v.puesto != (panelHoja{0, 1}) || c.Rejilla.sel != (Celda{C: 1, F: 44}) || c.Rejilla.desY != 960 {
		t.Fatalf("en %v, sobre %v, por %v", v.puesto, c.Rejilla.sel, c.Rejilla.desY)
	}
	if !c.Rejilla.enfocado {
		t.Error("no se queda con el foco")
	}
	arriba := v.espejos[panelHoja{}]
	if arriba == nil || arriba.rj.desY != 0 || arriba.rj.sel != c.Rejilla.sel || slices.Contains(v.marco.Objects, fyne.CanvasObject(abajo.velo)) {
		t.Errorf("arriba no queda su imagen: %+v", v.marco.Objects)
	}
	menu := -1
	c.Rejilla.AlMenu = func(que int, _ fyne.CanvasObject) { menu = que }
	pulsar(arriba, 0, 1, desktop.MouseButtonSecondary)
	if menu != menuCeldas || v.puesto != (panelHoja{}) {
		t.Errorf("el botón secundario: menú %d en %v", menu, v.puesto)
	}
	// Con el dedo no hay MouseDown.
	v.espejos[panelHoja{0, 1}].velo.Tapped(&fyne.PointEvent{Position: enPanel(v.espejos[panelHoja{0, 1}].rj, 2, 45)})
	if c.Rejilla.sel != (Celda{C: 2, F: 45}) || v.puesto != (panelHoja{0, 1}) {
		t.Errorf("con el dedo: %v en %v", c.Rejilla.sel, v.puesto)
	}
	if c.Libro.Deshacer() {
		t.Error("mirar otro panel ha apuntado un paso")
	}
}

// TestUnaFormulaSenalaEnOtroPanel y, al acabarla, se vuelve al de su celda.
func TestUnaFormulaSenalaEnOtroPanel(t *testing.T) {
	c := abrirDividida(t, `,"split":{"y":96,"row":4}`)
	v, rj := &c.ventana, c.Rejilla
	c.correrPanel(v.espejos[panelHoja{0, 1}], 0, 864)
	rj.Seleccionar(0, 1, false)
	rj.Editar("=")
	abajo := v.espejos[panelHoja{0, 1}]
	ev := &desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: enPanel(abajo.rj, 1, 44)}, Button: desktop.MouseButtonPrimary}
	abajo.velo.MouseDown(ev)
	rj.MouseUp(ev)
	if rj.ed.Texto() != "=B45" || !rj.editando || v.puesto != (panelHoja{0, 1}) {
		t.Fatalf("señala %q en %v", rj.ed.Texto(), v.puesto)
	}
	if e := v.espejos[panelHoja{}].rj.escrito; e == nil || *e != "=B45" {
		t.Error("en su panel no se ve lo que se escribe")
	}
	rj.Confirmar(0, 1)
	if c.Libro.Crudo(0, 1) != "=B45" || v.puesto != (panelHoja{}) || rj.sel != (Celda{C: 0, F: 2}) {
		t.Errorf("queda %q en %v, sobre %v", c.Libro.Crudo(0, 1), v.puesto, rj.sel)
	}
}

// TestF6RecorreLosPaneles en el orden en que se leen.
func TestF6RecorreLosPaneles(t *testing.T) {
	c := abrirDividida(t, enCuatro)
	van := make([]panelHoja, 0, 4)
	for range 4 {
		c.Rejilla.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF6})
		van = append(van, c.ventana.puesto)
	}
	if !slices.Equal(van, []panelHoja{{1, 0}, {0, 1}, {1, 1}, {}}) {
		t.Error(van)
	}
	c.Rejilla.mays = true
	c.Rejilla.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF6})
	if c.ventana.puesto != (panelHoja{1, 1}) {
		t.Error("con Mayús, hacia atrás:", c.ventana.puesto)
	}
}

// TestLaBarraEntrePaneles se lleva con las flechas y con el ratón, y se quita con Supr, con dos
// clics o llevándola al borde.
func TestLaBarraEntrePaneles(t *testing.T) {
	c := abrirDividida(t, enCuatro)
	v := &c.ventana
	x, y := v.cortes[0].asa, v.cortes[1].asa
	quiero := func(que string, d analisis.Division) {
		t.Helper()
		if got := c.Libro.Division(); (got == nil) != (d == analisis.Division{}) || got != nil && *got != d {
			t.Errorf("%s: %+v, quiero %+v", que, got, d)
		}
	}
	x.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	quiero("la flecha", analisis.Division{X: 216, Col: 2, Y: 96, Row: 4})
	x.TypedKey(&fyne.KeyEvent{Name: fyne.KeyHome})
	quiero("Inicio no lo quita", analisis.Division{X: analisis.PanelMin, Col: 2, Y: 96, Row: 4})
	x.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(100, 0)})
	if got := v.espejos[panelHoja{1, 0}].rj.Position().X; got != AnchoCabecera+124+grosorCorte {
		t.Errorf("mientras se lleva, el segundo empieza en %v", got)
	}
	x.DragEnd()
	quiero("arrastrar", analisis.Division{X: 124, Col: 2, Y: 96, Row: 4})
	y.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(0, -500)})
	y.DragEnd()
	quiero("al borde", analisis.Division{X: 124, Col: 2})
	x.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	quiero("Supr", analisis.Division{})
	if len(v.marco.Objects) != 1 {
		t.Errorf("quedan %d objetos", len(v.marco.Objects))
	}
	c.Deshacer(false)
	quiero("deshacer", analisis.Division{X: 124, Col: 2})
}

// TestLoQueFlotaSeVeEnCadaPanel: en su sitio de la hoja, y las imágenes ni se enfocan ni se tocan.
func TestLoQueFlotaSeVeEnCadaPanel(t *testing.T) {
	c := abrirDividida(t, enCuatro+`,"figures":[{"id":"f","kind":"shape","shape":"rect","x":240,"y":125,"w":80,"h":40}]`)
	c.elegirFigura("f")
	for p, e := range c.ventana.espejos {
		f, vw := e.juego.figuras["f"], e.rj.vista()
		// (240, 125) es la esquina de C5 más un píxel en cada eje, contando las cabeceras.
		if got, q := f.Position(), fyne.NewPos(vw.x(2)+8, vw.y(4)+5); got != q {
			t.Errorf("en %v está en %v, quiero %v", p, got, q)
		}
		if f.elegida() || !f.Disabled() || !e.rj.Disabled() || e.rj.AccessibilityLabel() != "" {
			t.Errorf("en %v no es solo una imagen", p)
		}
	}
	c.Rejilla.SoloLectura = true
	c.Rejilla.Refresh()
	if slices.Contains(c.ventana.marco.Objects, fyne.CanvasObject(c.ventana.cortes[0].asa)) {
		t.Error("en solo lectura se puede mover la barra")
	}
}

// TestUnaHojaDivididaVaYVuelve: lo que no vale se queda fuera, y al pasar a otra hoja empieza en A1.
func TestUnaHojaDivididaVaYVuelve(t *testing.T) {
	c := abrirDividida(t, enCuatro)
	if got := c.Serializar(); !strings.Contains(got, `"split":{"x":192,"col":2,"y":96,"row":4}`) {
		t.Error("se guarda sin la división")
	}
	c.Rejilla.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF6})
	c.Rejilla.Desplazar(500, 0)
	c.AnadirHoja()
	if c.ventana.puesto != (panelHoja{}) || c.Rejilla.desX != 0 || len(c.ventana.marco.Objects) != 1 {
		t.Errorf("la hoja nueva: %v, %v", c.ventana.puesto, c.Rejilla.desX)
	}
	c.CambiarHoja(0)
	if r := c.ventana.espejos[panelHoja{1, 0}].rj; r.desX != 192 || len(c.ventana.marco.Objects) != 1+3*2+2*2 {
		t.Errorf("al volver: %v, %d objetos", r.desX, len(c.ventana.marco.Objects))
	}
	for _, extra := range []string{`,"split":{"x":"no"}`, `,"split":[]`, `,"split":{"x":99},"freeze":{"cols":1,"rows":1}`} {
		if d := abrirDividida(t, extra).Libro.Division(); d != nil {
			t.Errorf("%s: %+v", extra, d)
		}
	}
}
