// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestLosSaltosSePonenEnLaCeldaActiva: con sus órdenes, en un paso de deshacer; van con sus filas,
// y el cuadro de la impresión los respeta.
func TestLosSaltosSePonenEnLaCeldaActiva(t *testing.T) {
	c := lienzoDePrueba()
	if !c.Cargar(`{"active":0,"sheets":[{"name":"Uno","cells":{"A1":"1","C9":"2"}}]}`) {
		t.Fatal("no se carga")
	}
	dice := func(quiero string) {
		t.Helper()
		if out := c.Serializar(); !strings.Contains(out, quiero) {
			t.Errorf("%s: falta %s", out, quiero)
		}
	}
	c.Mandar(CmdSaltoFila, "") // antes de la primera no hay nada que cortar
	if c.Libro.hayaSaltos() || c.Libro.Deshacer() {
		t.Error("un salto antes de la fila 1")
	}
	c.Rejilla.Seleccionar(1, 2, false)
	c.Mandar(CmdSaltoFila, "")
	c.Mandar(CmdSaltoColumna, "")
	dice(`"print":{"rowBreaks":[3],"colBreaks":[2]}`)
	for _, x := range c.saltosDeHoja() {
		if !x.si {
			t.Errorf("%s no se ve encendida", x.cmd)
		}
	}
	c.Rejilla.Seleccionar(0, 0, false)
	c.Mandar("insrow", "")
	dice(`"print":{"rowBreaks":[4],"colBreaks":[2]}`)
	if p, mal := c.cuadroImpresion(c.Libro.Impresion(), "").leer(); len(mal) > 0 || len(p.RowBreaks) != 1 || len(p.ColBreaks) != 1 {
		t.Errorf("el cuadro los pierde: %+v %v", p, mal)
	}
	c.Rejilla.Seleccionar(0, 3, false)
	c.Mandar(CmdSaltoFila, "")
	dice(`"print":{"colBreaks":[2]}`)
	c.Mandar(CmdQuitarSaltos, "")
	if out := c.Serializar(); strings.Contains(out, "print") {
		t.Errorf("quedan: %s", out)
	}
	c.Libro.Deshacer()
	dice(`"print":{"colBreaks":[2]}`)
}

// TestLaVistaDeSaltos: enseña lo que reparte el núcleo, no toca el libro, y un salto puesto a mano
// se arrastra; fuera de la hoja, se quita.
func TestLaVistaDeSaltos(t *testing.T) {
	antes := editor.Personal
	editor.Personal = almacenDePrueba{}
	defer func() { editor.Personal = antes }()
	c := lienzoDePrueba()
	if !c.Cargar(`{"active":0,"sheets":[{"name":"Uno","print":{"rowBreaks":[3]},"cells":{"A1":"1","C60":"2"}}]}`) {
		t.Fatal("no se carga")
	}
	w := test.NewWindow(c)
	defer w.Close()
	w.Resize(fyne.NewSize(900, 700))
	r := c.Rejilla
	if r.paginas() != nil {
		t.Error("se enseñan sin pedirlo")
	}
	antesDoc := c.Serializar()
	c.Mandar(CmdVerSaltos, "")
	if pg := r.paginas(); pg == nil || fmt.Sprint(pg.Areas) != "[{[[1 2] [3 42] [43 60]] [[1 3]]}]" {
		t.Fatalf("páginas: %+v", pg)
	}
	if c.Serializar() != antesDoc || !leerVistaPersonal().Saltos {
		t.Error("mirar los saltos cambia el libro, o no se recuerda")
	}
	vw := r.vista()
	linea := func(f int) fyne.Position { return fyne.NewPos(vw.ox()+80, vw.y(f-1)) }
	arrastrar := func(de, a fyne.Position) {
		r.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: de}, Button: desktop.MouseButtonPrimary})
		r.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: a}, Dragged: fyne.NewDelta(a.X-de.X, a.Y-de.Y)})
		r.DragEnd()
	}
	arrastrar(linea(3), linea(10).AddXY(0, 5))
	if got := fmt.Sprint(c.Libro.Impresion().RowBreaks); got != "[10]" {
		t.Errorf("arrastrado a la fila 10: %s", got)
	}
	r.Seleccionar(0, 20, false)
	arrastrar(linea(10), linea(1).AddXY(0, 5))
	if c.Libro.hayaSaltos() {
		t.Error("arrastrado antes de la primera, sigue ahí")
	}
	if r.sel.F != 20 {
		t.Error("arrastrar un salto cambia la selección")
	}
}

// TestCapturaDeLaVistaDeSaltos deja en SYTUE_CAPTURAS la rejilla con sus páginas marcadas.
func TestCapturaDeLaVistaDeSaltos(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	var celdas strings.Builder
	for f := 1; f <= 90; f++ {
		fmt.Fprintf(&celdas, `,"A%d":"Partida %d","B%d":"%d","H%d":"=B%d*2"`, f, f, f, f*37, f, f)
	}
	c := lienzoDePrueba()
	c.Rejilla.T = func(k string, vars i18n.Vars) string {
		if k == "pdf.page.n" {
			return fmt.Sprintf("Página %v", vars["n"])
		}
		return k
	}
	if !c.Cargar(`{"active":0,"sheets":[{"name":"Uno","print":{"scale":100,"rowBreaks":[12]},"cells":{"C1":"x"` + celdas.String() + `}}]}`) {
		t.Fatal("no se carga")
	}
	w := test.NewWindow(c)
	defer w.Close()
	w.Resize(fyne.NewSize(960, 720))
	c.Rejilla.personal.Saltos = true
	c.Rejilla.Refresh()
	(&camara{t: t, w: w, dir: dir, fin: ".png"}).foto("saltos-vista")
}
