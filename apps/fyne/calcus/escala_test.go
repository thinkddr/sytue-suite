// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// TestLaEscalaDeTiempoCuentaComoLaWeb: los casos `escala` de `calcus-funciones.json`.
func TestLaEscalaDeTiempoCuentaComoLaWeb(t *testing.T) {
	var v struct {
		Escala struct {
			Periodos []struct {
				Nivel  string  `json:"nivel"`
				Dia    float64 `json:"dia"`
				Sale   int     `json:"sale"`
				Tramo  [2]int  `json:"tramo"`
				Pagina int     `json:"pagina"`
			} `json:"periodos"`
			Condiciones []struct {
				Tramo [2]int     `json:"tramo"`
				Horas bool       `json:"horas"`
				Sale  CondFiltro `json:"sale"`
			} `json:"condiciones"`
			Tramos []struct {
				Cond CondFiltro `json:"cond"`
				Sale *[2]int    `json:"sale"`
			} `json:"tramos"`
			Limites []struct {
				Valores []any   `json:"valores"`
				Sale    *[2]int `json:"sale"`
				Horas   bool    `json:"horas"`
			} `json:"limites"`
		} `json:"escala"`
	}
	b, err := os.ReadFile(vectoresFuncionesWeb)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	e := v.Escala
	if len(e.Periodos) == 0 || len(e.Condiciones) == 0 || len(e.Tramos) == 0 || len(e.Limites) == 0 {
		t.Fatal("los vectores no traen casos de la escala de tiempo")
	}
	par := func(x tramoFechas, ok bool) string {
		if !ok {
			return "ninguno"
		}
		return fmt.Sprint(x.Desde, x.Hasta)
	}
	quiere := func(x *[2]int) string {
		if x == nil {
			return "ninguno"
		}
		return fmt.Sprint(x[0], x[1])
	}
	for _, x := range e.Periodos {
		i := periodoDe(x.Nivel, int(math.Floor(x.Dia)))
		if d := tramoDe(x.Nivel, i); i != x.Sale || d != (tramoFechas{Desde: x.Tramo[0], Hasta: x.Tramo[1]}) || paginaDe(x.Nivel, i) != x.Pagina {
			t.Errorf("%s de %v: periodo %d (%d), tramo %v (%v), página %d (%d)", x.Nivel, x.Dia, i, x.Sale, d, x.Tramo, paginaDe(x.Nivel, i), x.Pagina)
		}
	}
	for _, x := range e.Condiciones {
		if c := condicionDe(tramoFechas{Desde: x.Tramo[0], Hasta: x.Tramo[1]}, x.Horas); c != x.Sale {
			t.Errorf("la condición de %v es %+v y debe ser %+v", x.Tramo, c, x.Sale)
		}
	}
	for _, x := range e.Tramos {
		if s := par(tramoDeCondicion(x.Cond.Op, x.Cond.A, x.Cond.B, operandoFiltro)); s != quiere(x.Sale) {
			t.Errorf("el tramo de %+v es %s y debe ser %s", x.Cond, s, quiere(x.Sale))
		}
	}
	for _, x := range e.Limites {
		d, horas, ok := limitesDe(x.Valores)
		if par(d, ok) != quiere(x.Sale) || horas != x.Horas {
			t.Errorf("los límites de %v son %s (horas %v) y deben ser %s (%v)", x.Valores, par(d, ok), horas, quiere(x.Sale), x.Horas)
		}
	}
}

// lienzoConFechas es una hoja con ventas de 2025 y 2026 y su autofiltro.
func lienzoConFechas(t *testing.T) *Lienzo {
	t.Helper()
	c := lienzoDePrueba()
	for i, fila := range [][2]string{
		{"Fecha", "Importe"},
		{"15/11/2025", "10"},
		{"10/01/2026", "20"},
		{"03/02/2026", "30"},
		{"28/03/2026", "40"},
		{"01/07/2026", "50"},
	} {
		c.Libro.Teclear(0, i, fila[0])
		c.Libro.Teclear(1, i, fila[1])
	}
	c.Mandar(CmdSegAnadir, `{"range":"A1:B6","col":0,"dates":"months"}`)
	if s := c.Libro.Segmentaciones(); len(s) != 1 || s[0].Dates != "months" {
		t.Fatalf("la escala no se ha insertado: %+v", s)
	}
	return c
}

// enPeriodo es el centro del periodo k-ésimo de la página que se ve.
func enPeriodo(tj *TarjetaSegmentacion, k int) fyne.Position {
	s, _ := tj.segmentacion()
	pos, tam := tj.cajaRegla()
	return pos.AddXY((float32(k)+0.5)*tam.Width/float32(porPagina[s.Dates]), tam.Height/2)
}

func ocultas(c *Lienzo) string {
	var out []string
	for f, o := range c.Libro.FilasOcultas() {
		if o {
			out = append(out, fmt.Sprint(f+1))
		}
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

// TestLaEscalaDeTiempoFiltra: pulsar elige un mes; arrastrar o Mayús, varios seguidos; el
// embudo, todas las fechas; y quitar la tarjeta deja la condición en el autofiltro.
func TestLaEscalaDeTiempoFiltra(t *testing.T) {
	c := lienzoConFechas(t)
	tj := nuevaTarjetaSegmentacion(c, c.Libro.Segmentaciones()[0].ID)
	tj.Resize(tj.MinSize())
	pulsar := func(k int) { tj.Tapped(&fyne.PointEvent{Position: enPeriodo(tj, k)}) }
	espera := func(que, filas string) {
		t.Helper()
		if o := ocultas(c); o != filas {
			t.Errorf("%s: están ocultas %q y deben ser %q", que, o, filas)
		}
	}
	pulsar(1) // la página de julio de 2026 es la de ese año
	espera("febrero de 2026", "2 3 5 6")
	tj.MouseDown(&desktop.MouseEvent{Modifier: fyne.KeyModifierShift})
	pulsar(2)
	espera("con Mayús, hasta marzo", "2 3 6")
	tj.MouseDown(&desktop.MouseEvent{})
	// Arrastrar de enero a marzo, y cancelar uno a medias no cambia nada.
	arrastrar := func(a, b int, soltar func()) {
		de, hasta := enPeriodo(tj, a), enPeriodo(tj, b)
		tj.Dragged(&fyne.DragEvent{Position: hasta, Dragged: fyne.NewDelta(hasta.X-de.X, hasta.Y-de.Y)})
		soltar()
	}
	arrastrar(2, 0, tj.DragEnd)
	espera("arrastrando de marzo a enero", "2 6")
	arrastrar(5, 7, func() { tj.CancelarArrastre(); tj.DragEnd() })
	espera("tras cancelar", "2 6")
	if x, y := c.Libro.Segmentaciones()[0].Posicion(); tj.moviendo || x < 0 || y < 0 {
		t.Error("elegir en la regla ha movido la tarjeta")
	}
	// La unidad es de la tarjeta: no toca el filtro. Y pasar de página, tampoco.
	c.ponerUnidad(tj, "quarters")
	espera("por trimestres", "2 6")
	if s := c.Libro.Segmentaciones()[0]; s.Dates != "quarters" {
		t.Errorf("la unidad es %q", s.Dates)
	}
	tj.pasar(-1)
	espera("en otra página", "2 6")
	// Una lista de la misma columna cabe al lado; otra escala, no.
	c.Mandar(CmdSegAnadir, `{"range":"A1:B6","col":0}`)
	c.Mandar(CmdSegAnadir, `{"range":"A1:B6","col":0,"dates":"days"}`)
	c.Mandar(CmdSegAnadir, `{"range":"A1:B6","col":1,"dates":"siglos"}`)
	if n := len(c.Libro.Segmentaciones()); n != 2 {
		t.Errorf("hay %d segmentaciones y deben ser la escala y la lista", n)
	}
	// Se guarda y se vuelve a leer igual.
	otro := lienzoDePrueba()
	if !otro.Cargar(c.Serializar()) || !igual(t, c.Serializar(), otro.Serializar()) {
		t.Error("la escala no sale igual que entra")
	}
	c.quitarSegmentacion(tj.id)
	espera("sin la tarjeta", "2 6")
	c.Libro.Deshacer()
	tj.borrar.AlPulsar()
	espera("con todas las fechas", "")
}

// TestLaEscalaDeTiempoFiltraUnaDinamica: el tramo vive en la tabla, se suma a los demás filtros,
// y quitar la tarjeta se lo lleva.
func TestLaEscalaDeTiempoFiltraUnaDinamica(t *testing.T) {
	c := lienzoConFechas(t)
	l := c.Libro
	c.quitarSegmentacion(l.Segmentaciones()[0].ID)
	c.Mandar(CmdDinamica, `{"source":"A1:B6","anchor":"D1","rows":[],"cols":[],"values":[{"field":1,"fn":"sum"}]}`)
	if len(l.Dinamicas()) != 1 {
		t.Fatal("no se ha creado la tabla dinámica")
	}
	total := func() string {
		for f := range 6 {
			for col := 3; col < 6; col++ {
				if h := l.HTML(col, f); strings.ContainsAny(h, "0123456789") {
					return strings.NewReplacer("<b>", "", "</b>", "").Replace(h)
				}
			}
		}
		return ""
	}
	if total() != "150" {
		t.Fatalf("el total de partida es %q", total())
	}
	c.Mandar(CmdSegAnadir, `{"pivot":"`+l.Dinamicas()[0].Name+`","col":0,"dates":"months"}`)
	s := l.Segmentaciones()[0]
	tj := nuevaTarjetaSegmentacion(c, s.ID)
	tj.Resize(tj.MinSize())
	tj.elegir(2026*12, 2026*12+2)
	if d := l.Dinamicas()[0]; total() != "90" || len(d.DateFilters) != 1 {
		t.Fatalf("de enero a marzo el total es %q y los tramos %+v", total(), d.DateFilters)
	}
	otro := lienzoDePrueba()
	if !otro.Cargar(c.Serializar()) || !igual(t, c.Serializar(), otro.Serializar()) {
		t.Error("la escala de una tabla dinámica no sale igual que entra")
	}
	if q, _ := l.QuitarSegmentacion(s.ID, c.t); !q || l.Dinamicas()[0].DateFilters != nil || total() != "150" {
		t.Errorf("sin la tarjeta el total es %q y los tramos %+v", total(), l.Dinamicas()[0].DateFilters)
	}
	l.Deshacer()
	if total() != "90" || len(l.Segmentaciones()) != 1 {
		t.Errorf("deshacer no devuelve la escala con su tramo: %q", total())
	}
}

// TestLaEscalaDeTiempoSePinta: lo elegido lleva el color de la marca y lo demás el del papel, y
// la tarjeta cabe en su medida.
func TestLaEscalaDeTiempoSePinta(t *testing.T) {
	c := lienzoConFechas(t)
	tj := nuevaTarjetaSegmentacion(c, c.Libro.Segmentaciones()[0].ID)
	tam := tj.MinSize()
	tj.Resize(tam)
	tj.elegir(2026*12, 2026*12+2)
	const m = 10
	tj.Move(fyne.NewPos(m, m))
	img := pinta(t, tam.Width+2*m, tam.Height+2*m, tj)
	guarda(t, img)
	pos, regla := tj.cajaRegla()
	color := func(k int) any {
		return px(img, m+pos.X+(float32(k)+0.5)*regla.Width/12, m+pos.Y+3)
	}
	if color(0) != color(2) || color(0) == color(3) || color(3) != color(11) {
		t.Errorf("los periodos elegidos no se distinguen: %v %v %v %v", color(0), color(2), color(3), color(11))
	}
}
