// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// lienzoCon es un lienzo traducido con ese libro, y lo último que ha avisado.
func lienzoCon(t *testing.T, libro string) (*Lienzo, *string) {
	t.Helper()
	c := lienzoTraducido(t)
	if !c.Cargar(libro) {
		t.Fatal("no se carga")
	}
	aviso := new(string)
	c.AlAviso = func(_ ui.TonoAviso, titulo, detalle string) { *aviso = titulo + ": " + detalle }
	return c, aviso
}

// TestRellenoRapidoEnLaHoja: como test/sheets-herramientas.test.tsx.
func TestRellenoRapidoEnLaHoja(t *testing.T) {
	c, aviso := lienzoCon(t, `{"active":0,"sheets":[{"name":"H","cells":{"A1":"Persona","A2":"Ana García","A3":"Luis Pérez","A4":"Marta Ruiz","B1":"Usuario","B2":"agarcia"}}]}`)
	c.Rejilla.Seleccionar(1, 2, false)
	ctrlMas(c.Rejilla, fyne.KeyE, false)
	if a, b := c.Libro.Crudo(1, 2), c.Libro.Crudo(1, 3); a != "lperez" || b != "mruiz" || c.Libro.Crudo(1, 0) != "Usuario" {
		t.Errorf("Ctrl+E deja %q y %q", a, b)
	}
	if !strings.Contains(*aviso, "Celdas rellenadas: 2") {
		t.Errorf("avisa %q", *aviso)
	}
	c.Libro.Deshacer()
	if c.Libro.Crudo(1, 2) != "" || c.Libro.Crudo(1, 3) != "" {
		t.Error("no se deshace de una vez")
	}

	for _, x := range []struct{ a1, a2, b1, sale string }{
		{"x-007", "x-012", "'007", "'012"}, // de textos, texto
		{"3,5 km", "14,25 km", "3.5", "14.25"},
		{"Ana", "Eva", "zz", ""},
	} {
		c, aviso := lienzoCon(t, `{"active":0,"sheets":[{"name":"H","cells":{"A1":"`+x.a1+`","A2":"`+x.a2+`","B1":"`+x.b1+`"}}]}`)
		c.Rejilla.Seleccionar(1, 1, false)
		c.Mandar(CmdRellenoRapido, "")
		if got := c.Libro.HTML(1, 1); got != x.sale {
			t.Errorf("%s → %s: %q, quiero %q", x.a1, x.b1, got, x.sale)
		}
		if x.sale == "" && !strings.Contains(*aviso, "No se ve un patrón.") {
			t.Errorf("sin patrón avisa %q", *aviso)
		}
	}
}

const libroConsolidar = `{"active":0,"sheets":[{"name":"Total","cells":{}},
{"name":"Enero","cells":{"A1":"Tienda","B1":"Ventas","A2":"Madrid","B2":"10.5","A3":"Bilbao","B3":"20"},"formats":{"B2":{"id":"currency"}}},
{"name":"Mes 2","cells":{"A1":"Tienda","B1":"ventas","A2":"madrid","B2":"4"}},
{"name":"Oculta","hidden":true,"cells":{"A1":"no"}}]}`

// TestConsolidarEnLaHoja: el cuadro propone las demás hojas y escribe los valores con su
// formato; enlazado deja las fórmulas, y encima de su origen no se escribe.
func TestConsolidarEnLaHoja(t *testing.T) {
	c, aviso := lienzoCon(t, libroConsolidar)
	w := test.NewWindow(c)
	defer w.Close()
	w.Resize(fyne.NewSize(900, 1000))
	c.Rejilla.Seleccionar(1, 1, false)
	f := c.cuadroConsolidar()
	escritos := func() []string { return mapear(f.rangos, func(e *ui.Entrada) string { return e.Texto() }) }
	if got := escritos(); !slices.Equal(got, []string{"Enero!A1:B3", "'Mes 2'!A1:B2"}) {
		t.Fatalf("propone %q", got)
	}
	f.anadir("Marzo!A1")
	f.rehacer()
	if !f.q.aceptar.Inerte || !f.rangos[2].Invalida {
		t.Error("una hoja que no existe se da por buena")
	}
	f.rangos = f.rangos[:2]
	f.rehacer()
	f.q.aceptar.AlPulsar()
	l := c.Libro
	got := []string{l.Crudo(1, 1), l.Crudo(2, 1), l.Crudo(1, 2), l.Crudo(2, 2), l.Crudo(1, 3), l.Crudo(2, 3)}
	if !slices.Equal(got, []string{"", "Ventas", "Madrid", "14.5", "Bilbao", "20"}) {
		t.Errorf("escribe %q", got)
	}
	if fm := l.formatoDe(Celda{C: 2, F: 2}); fm == nil || fm.ID != "currency" {
		t.Errorf("el formato de B2 no llega: %v", fm)
	}
	l.Deshacer()

	c.Rejilla.Seleccionar(0, 0, false)
	c.Mandar(CmdConsolidar, `{"fn":"SUM","ranges":["Enero!B:B","'Mes 2'!B:B"],"top":true,"link":true}`)
	if a, b := l.Crudo(0, 1), l.Crudo(0, 2); a != "=SUM(Enero!B2,'Mes 2'!B2)" || b != "=SUM(Enero!B3)" {
		t.Errorf("enlazado: %q y %q", a, b)
	}
	antes := c.Serializar()
	c.Mandar(CmdConsolidar, `{"fn":"SUM","ranges":["A1:A3"]}`)
	if c.Serializar() != antes || !strings.Contains(*aviso, "El resultado taparía uno de los rangos.") {
		t.Errorf("encima de su origen: %q", *aviso)
	}
}

// TestEvaluarUnaFormulaPasoAPaso: lo subrayado es lo que se calcula, se entra en la fórmula de
// una celda y al volver ya está calculada.
func TestEvaluarUnaFormulaPasoAPaso(t *testing.T) {
	c, aviso := lienzoCon(t, `{"active":0,"sheets":[{"name":"H","cells":{"A1":"1.5","A2":"=A1*2","A3":"=SUM(A2,1)/2"}}]}`)
	w := test.NewWindow(c)
	defer w.Close()
	w.Resize(fyne.NewSize(900, 700))
	c.Rejilla.Seleccionar(0, 2, false)
	f := c.evaluarFormula()
	// subrayado es lo que se subraya en el último marco.
	subrayado := func() (s string) {
		for _, o := range todos(f.q.cuerpo) {
			if x, ok := o.(*canvas.Text); ok && x.TextStyle.Underline {
				s = x.Text
			}
		}
		return s
	}
	pulsar := func(clave string) {
		t.Helper()
		for _, o := range todos(f.q.cuerpo) {
			if b, ok := o.(*ui.Boton); ok && b.Texto == c.t(clave, nil) {
				b.AlPulsar()
				return
			}
		}
		t.Fatalf("no hay botón «%s»", c.t(clave, nil))
	}
	for i, x := range []struct{ pulsa, subraya string }{
		{"", "A2"},
		{"sheet.evaluate.in", "A1"},
		{"sheet.evaluate.step", "1,5*2"},
		{"sheet.evaluate.step", ""},
		{"sheet.evaluate.out", "SUMA(3;1)"},
		{"sheet.evaluate.step", "4/2"},
		{"sheet.evaluate.step", ""},
	} {
		if x.pulsa != "" {
			pulsar(x.pulsa)
		}
		if got := subrayado(); x.subraya != "" && got != x.subraya {
			t.Errorf("paso %d: subraya %q, quiero %q", i, got, x.subraya)
		}
	}
	if !strings.Contains(textoDeLaVentana(f.q.cuerpo), "Este es el resultado.") || len(f.pila) != 1 {
		t.Error("al acabar no lo dice")
	}
	pulsar("sheet.evaluate.restart")
	if f.pila[0].i != 0 {
		t.Error("no vuelve a empezar")
	}

	c.Rejilla.Seleccionar(0, 0, false)
	if c.evaluarFormula() != nil || !strings.Contains(*aviso, "no tiene una fórmula") {
		t.Errorf("una celda sin fórmula: %q", *aviso)
	}
	c, _ = lienzoCon(t, `{"active":0,"sheets":[{"name":"H","cells":{"A1":"=1+1"},"protect":{},"styles":{"A1":{"hidden":true}}}]}`)
	if c.evaluarFormula() != nil {
		t.Error("se evalúa una fórmula oculta por la protección")
	}
}

func TestSubrayarEntreLineas(t *testing.T) {
	texto := "=SUMA(A1; B2)"
	ver := func(lineas ...string) (s string) {
		for _, l := range subrayar(texto, 6, 12, lineas) {
			for _, x := range l {
				if x.Subrayado {
					s += "[" + x.Texto + "]"
				} else {
					s += x.Texto
				}
			}
			s += "|"
		}
		return s
	}
	if got := ver(texto); got != "=SUMA([A1; B2])|" {
		t.Error(got)
	}
	if got := ver("=SUMA(A1;", "B2)"); got != "=SUMA([A1;]|[B2])|" {
		t.Error(got)
	}
}
