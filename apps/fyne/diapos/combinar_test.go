// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// TestCombinarDejaLasCajasDeLaWeb: los vectores los escribe `test/slides-combinar.test.ts`.
func TestCombinarDejaLasCajasDeLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("../../frontend/packages/office/test/vectores/diapos-combinar.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Alto  float64
		Cajas []Caja
		Casos []struct {
			Op  string
			Sel []string
			Da  *struct {
				Boxes []Caja
				IDs   []string
			}
		}
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Casos) == 0 {
		t.Fatal(err, len(v.Casos))
	}
	for _, c := range v.Casos {
		n := 0
		quedan, salen := Combinar(v.Cajas, c.Sel, c.Op, v.Alto, func() string { n++; return "n" + strconv.Itoa(n) })
		if c.Da == nil {
			if salen != nil || !reflect.DeepEqual(quedan, v.Cajas) {
				t.Errorf("%s %v: sale %v y en la web, nada", c.Op, c.Sel, salen)
			}
			continue
		}
		if !slices.Equal(salen, c.Da.IDs) || len(quedan) != len(c.Da.Boxes) {
			t.Fatalf("%s %v: salen %v y en la web %v", c.Op, c.Sel, salen, c.Da.IDs)
		}
		for i, q := range quedan {
			w := c.Da.Boxes[i]
			if math.Abs(q.X-w.X)+math.Abs(q.Y-w.Y)+math.Abs(q.W-w.W)+math.Abs(q.H-w.H) > 1e-9 {
				t.Errorf("%s %v: %s en %v %v %v %v y en la web %v %v %v %v", c.Op, c.Sel, q.ID, q.X, q.Y, q.W, q.H, w.X, w.Y, w.W, w.H)
			}
			w.X, w.Y, w.W, w.H = q.X, q.Y, q.W, q.H
			a, _ := json.Marshal(q)
			b, _ := json.Marshal(w)
			if !bytes.Equal(a, b) {
				t.Errorf("%s %v:\n%s\ny la web\n%s", c.Op, c.Sel, a, b)
			}
		}
	}
}

// TestOrganizarCabeEnLaVentana: el menú es más alto que ella, y sus últimas filas se alcanzan rodando.
func TestOrganizarCabeEnLaVentana(t *testing.T) {
	e, _, w := montar(t, tresCajas)
	w.Resize(fyne.NewSize(1280, 700))
	e.SeleccionarSolo("x")
	e.abrirOrganizar(buscar[*editor.BotonCinta](w.Canvas().Content())[0])
	capa := w.Canvas().Overlays().Top()
	if capa == nil {
		t.Fatal("no se abre")
	}
	em := buscar[*ui.Emergente](capa)[0]
	if abajo := em.Position().Y + em.Size().Height; abajo > w.Canvas().Size().Height {
		t.Errorf("el menú acaba en %v y la ventana mide %v", abajo, w.Canvas().Size().Height)
	}
	if len(buscar[*container.Scroll](em)) == 0 {
		t.Error("el menú no se desplaza")
	}
}

// TestRestarFormasDesdeElMenu: manda la primera que se eligió, su conector sigue enganchado y se deshace
// de una vez.
func TestRestarFormasDesdeElMenu(t *testing.T) {
	e, _, _ := montar(t, tresCajas)
	d := &e.m.Diapos[0]
	d.Cajas = []Caja{
		{ID: "a", X: 10, Y: 10, W: 20, H: 20, Tipo: "shape", Forma: "rect"},
		{ID: "b", X: 20, Y: 20, W: 20, H: 20, Tipo: "shape", Forma: "ellipse", Relleno: "#112233"},
		{ID: "t", X: 60, Y: 60, W: 20, H: 20, HTML: "<p>Hola</p>"},
	}
	d.Conectores = []Conector{
		{ID: "1", Trazado: "straight", Desde: Extremo{Caja: "a", Anclaje: "top"}, Hasta: Extremo{Caja: "t", Anclaje: "left"}},
		{ID: "2", Trazado: "straight", Desde: Extremo{Caja: "a", Anclaje: "top"}, Hasta: Extremo{Caja: "b", Anclaje: "left"}},
	}
	e.SeleccionarSolo("b")
	e.Alternar("a")
	if n := e.cuantasSeCombinan(); n != 2 {
		t.Fatalf("se combinan %d", n)
	}
	e.Organizar("merge-subtract")
	d = &e.m.Diapos[0]
	if len(d.Cajas) != 2 || d.Cajas[0].ID != "b" || d.Cajas[0].Relleno != "#112233" || !escena.EsLibre(d.Cajas[0].Forma) {
		t.Fatalf("queda %+v", d.Cajas)
	}
	if e.sel != "b" || len(e.extra) != 0 {
		t.Errorf("queda elegida %q y %v", e.sel, e.extra)
	}
	if len(d.Conectores) != 1 || d.Conectores[0].Desde.Caja != "b" {
		t.Errorf("los conectores quedan %+v", d.Conectores)
	}
	e.Deshacer(false)
	if n := len(e.m.Diapos[0].Cajas); n != 3 {
		t.Errorf("al deshacer hay %d cajas", n)
	}
}
