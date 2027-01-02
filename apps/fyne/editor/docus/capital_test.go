// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"math"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
)

// TestLaLetraCapitalEnLaHoja: sus renglones la rodean, el siguiente ya no, y su base es la del último.
func TestLaLetraCapitalEnLaHoja(t *testing.T) {
	f := folioCon(t, `<p>`+strings.Repeat("palabra ", 80)+`</p>`)
	f.cur, f.anc = punto{0, 12}, punto{0, 12}
	f.Mandar(editor.LetraCapital, "drop 3")
	if len(f.cajas) != 2 || f.cur != (punto{1, 11}) {
		t.Fatalf("%d bloques y el cursor en %v", len(f.cajas), f.cur)
	}
	letra, texto := f.cajas[0], f.cajas[1]
	for i := range 4 {
		if entra := texto.lineas[i].x0 > 1; entra != (i < 3) {
			t.Errorf("el renglón %d empieza en %g", i+1, texto.lineas[i].x0)
		}
	}
	base := func(c caja, i int) float64 { return float64(c.y + c.arribaTexto + c.lineas[i].y + c.lineas[i].base) }
	if d := math.Abs(base(letra, 0) - base(texto, 2)); d > 1 {
		t.Errorf("la letra se apoya a %g px de la base del tercer renglón", d)
	}
	f.cur, f.anc = punto{0, 0}, punto{0, 0}
	f.Mandar(editor.LetraCapital, "margin 3")
	letra, texto = f.cajas[0], f.cajas[1]
	if texto.lineas[0].x0 > .5 || letra.izq+letra.lineas[0].x0 > -10 {
		t.Errorf("en el margen, el texto empieza en %g y la letra en %g", texto.lineas[0].x0, letra.izq+letra.lineas[0].x0)
	}
	f.Mandar(editor.LetraCapital, "none")
	if len(f.cajas) != 1 || !strings.HasPrefix(f.bloques[0].Texto(), "palabra") {
		t.Errorf("no vuelve a su sitio: %s", f.doc.HTML())
	}
}
