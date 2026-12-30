// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// TestLosSubrayadosDeUnaCelda: el doble y los de contabilidad se ponen, se guardan, se pintan aparte de
// la letra y se van con el subrayado. Con SYTUE_CAPTURA deja la imagen.
func TestLosSubrayadosDeUnaCelda(t *testing.T) {
	c := lienzoDePrueba()
	c.Cargar(`{"active":0,"sheets":[{"name":"H","cells":{"A1":"pago","A2":"pago","A3":"pago","A4":"pago"}}]}`)
	w := test.NewTempWindow(t, c)
	w.Resize(fyne.NewSize(560, 300))
	for f, o := range opcionesSubrayado {
		c.Rejilla.Seleccionar(0, f, false)
		c.Mandar(CmdEstilo, `{"u":true,"ul":"`+o.valor+`"}`)
	}
	rayasDe := func(f int) (alturas []float32, simple bool) {
		r := c.Rejilla
		donde := fyne.NewPos(AnchoCabecera-r.desX, AltoCelda+float32(f)*AltoCelda-r.desY)
		for _, cp := range r.r.celdas {
			if cp.fondo.Position() != donde || cp.texto.Text != "pago" {
				continue
			}
			for _, x := range cp.rayas {
				if x.Visible() {
					alturas = append(alturas, x.Position().Y)
				}
			}
			return alturas, cp.texto.TextStyle.Underline
		}
		t.Fatalf("no se pinta la fila %d", f)
		return nil, false
	}
	guarda(t, w.Canvas().Capture())
	var doble []float32
	for f, quiero := range []int{0, 2, 1, 2} {
		ys, simple := rayasDe(f)
		if len(ys) != quiero || simple != (f == 0) {
			t.Fatalf("%s: %d rayas aparte, simple %v", opcionesSubrayado[f].valor, len(ys), simple)
		}
		if f == 1 {
			doble = ys
		}
		if f == 3 && ys[0] <= doble[0] {
			t.Error("la de contabilidad va más abajo")
		}
	}
	if s := c.Serializar(); !strings.Contains(s, `"A1":{"u":true}`) || !strings.Contains(s, `"A4":{"u":true,"ul":"doubleAccounting"}`) || !strings.Contains(s, `"forma":4`) {
		t.Errorf("se guarda %s", s)
	}
	c.Rejilla.Seleccionar(0, 1, false)
	c.Mandar(CmdEstilo, `{"u":false}`)
	if e := c.Libro.Estilo(0, 1); e.Raya != "" || e.Subraya {
		t.Errorf("sin subrayado queda %+v", e)
	}
}
