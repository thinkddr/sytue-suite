// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Los vectores que recorre también `packages/office/test/slides-pases.test.ts`.
func TestPasesComoEnLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("../../frontend/packages/office/test/vectores/diapos-pases.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Modelos []struct {
			Nombre       string
			Diapos, Pase []string
			Sale         [][]any
		}
		Sanea []struct {
			Entra json.RawMessage
			Sale  []Pase
		}
	}
	if err := json.Unmarshal(crudo, &v); err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Modelos {
		m, enlaza := &Modelo{}, map[string]bool{}
		for _, d := range c.Diapos {
			id, a, hay := strings.Cut(d, ">")
			caja := Caja{ID: id + "1"}
			if hay {
				caja.Accion, enlaza[id] = json.RawMessage(a), true
			}
			m.Diapos = append(m.Diapos, Diapo{ID: id, Cajas: []Caja{caja}})
		}
		antes := comoJSON(m)
		p := m.DePase(Pase{Diapos: c.Pase})
		var sale [][]any
		for i, d := range p.Diapos {
			fila := []any{d.ID, p.Numeros[i]}
			if enlaza[d.ID] {
				n, _ := strconv.Atoi(string(d.Cajas[0].Accion))
				fila = append(fila, n)
			}
			sale = append(sale, fila)
		}
		if a, b := comoJSON(sale), comoJSON(c.Sale); a != b || p.Total != len(c.Diapos) {
			t.Errorf("%s: sale %s (de %d), se esperaba %s", c.Nombre, a, p.Total, b)
		}
		if comoJSON(m) != antes {
			t.Errorf("%s: ha tocado la presentación", c.Nombre)
		}
	}
	for _, c := range v.Sanea {
		var ps []Pase
		// Un id que no es texto lo tira la web; aquí ni se lee: se quita antes.
		entra := strings.ReplaceAll(string(c.Entra), "3,", "")
		if err := json.Unmarshal([]byte(entra), &ps); err != nil {
			t.Fatal(err)
		}
		if a, b := comoJSON(append([]Pase{}, pasesValidos(ps)...)), comoJSON(c.Sale); a != b {
			t.Errorf("saneado %s, se esperaba %s", a, b)
		}
	}
}

func TestElPaseLlevaLosNumerosDeLaEntera(t *testing.T) {
	m, err := Leer([]byte(`{"slides":[{"id":"a","boxes":[]},{"id":"b","boxes":[]},{"id":"c","boxes":[]}],"master":{"boxes":[{"id":"n","x":0,"y":0,"w":9,"h":9,"html":"<p>{n}/{total}</p>"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if h := m.DePase(Pase{Diapos: []string{"c"}}).cajasPatron(0)[0].HTML; h != "<p>3/3</p>" {
		t.Errorf("el pase numera %q", h)
	}
	if h := m.cajasPatron(0)[0].HTML; h != "<p>1/3</p>" {
		t.Errorf("la entera numera %q", h)
	}
}

const cuatroDiapos = `{"slides":[` +
	`{"id":"a","boxes":[{"id":"a1","x":10,"y":10,"w":80,"h":20,"html":"<h1>Portada</h1>"}]},` +
	`{"id":"b","boxes":[{"id":"b1","x":10,"y":10,"w":80,"h":20,"html":"<h1>Resultados del trimestre por región</h1>"}]},` +
	`{"id":"c","boxes":[{"id":"c1","x":10,"y":10,"w":80,"h":20,"html":"<h1>Plan</h1>"}]},` +
	`{"id":"d","boxes":[{"id":"d1","x":10,"y":10,"w":80,"h":20,"html":"<h1>Cierre</h1>"}]}],"theme":"menta"}`

func botonIcono(w fyne.Window, rotulo string) *ui.BotonIcono {
	for _, b := range buscar[*ui.BotonIcono](w.Canvas().Overlays().Top()) {
		if b.AccessibilityLabel() == rotulo {
			return b
		}
	}
	return nil
}

func rotuloEnfocado(t *testing.T, w fyne.Window) string {
	t.Helper()
	a, _ := enfocado(t, w).(fyne.Accessible)
	if a == nil {
		return ""
	}
	return a.AccessibilityLabel()
}

// Crear una, ordenarla y presentarla: guarda en un solo paso y se deshace.
func TestDialogoDePases(t *testing.T) {
	e, _, w := montar(t, cuatroDiapos)
	w.Resize(fyne.NewSize(1100, 760))
	antes := e.Serializar()
	e.AbrirPases()
	d := e.pases
	if d == nil || len(d.pases) != 1 || !d.presentar.Inerte {
		t.Fatalf("el diálogo empieza %+v", d)
	}
	pulsar := func(clave string, n int) {
		t.Helper()
		r := e.t(clave) + ": " + d.numero(n-1)
		b := botonIcono(w, r)
		if b == nil || b.Inerte {
			t.Fatalf("no se puede pulsar «%s»", r)
		}
		test.Tap(b)
	}
	for _, n := range []int{1, 2, 4} {
		pulsar("action.add", n)
	}
	pulsar("common.moveUp", 4)
	if r := rotuloEnfocado(t, w); r != e.t("common.moveUp")+": "+d.numero(3) {
		t.Errorf("tras subir, el foco está en %q", r)
	}
	pulsar("common.moveUp", 4)
	if r := rotuloEnfocado(t, w); r != e.t("common.moveDown")+": "+d.numero(3) {
		t.Errorf("ya arriba, el foco está en %q", r)
	}
	guarda(t, "diapos-pases.png", w.Canvas().Capture())
	pulsar("action.removeItem", 1)
	if r := rotuloEnfocado(t, w); r != e.t("action.removeItem")+": "+d.numero(1) {
		t.Errorf("tras quitar, el foco está en %q", r)
	}
	if e.Serializar() != antes {
		t.Error("ha escrito antes de guardar")
	}
	d.pases[0].Nombre = "  Corta "
	test.Tap(d.presentar)
	if len(e.m.Pases) != 1 || e.m.Pases[0].Nombre != "Corta" || !slices.Equal(e.m.Pases[0].Diapos, []string{"d", "b"}) {
		t.Errorf("ha guardado %+v", e.m.Pases)
	}
	if w.Canvas().Overlays().Top() != nil {
		t.Error("el diálogo sigue abierto")
	}
	e.Deshacer(false)
	if e.Serializar() != antes {
		t.Error("no se deshace en un paso")
	}
}

// Desde el diálogo también se ensaya —y los tiempos quedan en la presentación, de la vez más
// larga si una se repite— y se presenta con Cast.
func TestPaseEnsayadoYConCast(t *testing.T) {
	sinTic(t)
	e, _, w := montar(t, cuatroDiapos)
	w.Resize(fyne.NewSize(1100, 760))
	e.m.PonerPases([]Pase{{ID: "p", Nombre: "Corta", Diapos: []string{"b", "a", "b"}}})
	e.AbrirPases()
	if n := len(e.pases.mas); n != 1 {
		t.Errorf("sin Cast detrás hay %d botones", n)
	}
	e.pases.dlg.Cerrar()
	e.Cast = &Cast{Cliente: api.NewCast("http://127.0.0.1:0", nil, nil), DocID: "d1"}
	e.AbrirPases()
	guarda(t, "diapos-pases-mas.png", w.Canvas().Capture())
	cast := e.pases.mas[1]
	if cast.Texto != e.t("slides.cast.present") || cast.Inerte {
		t.Errorf("el segundo botón es %q, inerte %v", cast.Texto, cast.Inerte)
	}
	test.Tap(cast)
	if e.pases.dlg.Abierto() || w.Canvas().Overlays().Top() == nil {
		t.Error("no ha pasado a preguntar el título de la emisión")
	}

	p := e.EnsayarPase(e.m.Pases[0])
	ahora := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	p.ensayo.Desde, p.Ahora = ahora, func() time.Time { return ahora }
	for _, s := range []int{4, 2, 7} {
		ahora = ahora.Add(time.Duration(s) * time.Second)
		if s != 7 {
			p.Avanzar(1)
		}
	}
	var lleva map[string]time.Duration
	p.alEnsayar = func(l map[string]time.Duration) { lleva = l }
	p.terminar()
	if got := tiemposPorDiapo(lleva); got["b"] != 7*time.Second || got["a"] != 2*time.Second || len(got) != 2 {
		t.Errorf("los tiempos son %v", got)
	}
}

// Cancelar no escribe, y en solo lectura se elige y se presenta, sin tocar nada.
func TestPasesSinGuardar(t *testing.T) {
	e, ctx, w := montar(t, cuatroDiapos)
	e.AbrirPases()
	e.pases.pases[0].Diapos = []string{"a"}
	e.pases.dlg.Cerrar()
	if len(e.m.Pases) != 0 {
		t.Error("cerrar ha guardado")
	}
	e.m.PonerPases([]Pase{{ID: "p", Nombre: "Corta", Diapos: []string{"b", "a"}}})
	ctx.SoloLectura = true
	e.AbrirPases()
	if n := len(buscar[*ui.BotonIcono](w.Canvas().Overlays().Top())); n > 1 {
		t.Errorf("en solo lectura hay %d botones", n)
	}
	if e.pases.presentar.Inerte {
		t.Error("en solo lectura no se puede presentar")
	}
}

// En el teléfono las dos listas van una bajo otra y ninguna fila se sale.
func TestDialogoDePasesEnElTelefono(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	e, _, w := montar(t, cuatroDiapos)
	w.Resize(fyne.NewSize(390, 740))
	e.m.PonerPases([]Pase{{ID: "p", Nombre: "Corta", Diapos: []string{"b", "a", "d"}}})
	e.AbrirPases()
	guarda(t, "diapos-pases-movil.png", w.Canvas().Capture())
	cols := e.pases.columnas.Objects
	if len(cols) != 2 || cols[1].Position().Y <= cols[0].Position().Y || cols[0].Position().X != cols[1].Position().X {
		t.Errorf("no van apiladas: %v", fmt.Sprint(cols[0].Position(), cols[1].Position()))
	}
	for _, b := range buscar[*ui.BotonIcono](w.Canvas().Overlays().Top()) {
		if x := fyne.CurrentApp().Driver().AbsolutePositionForObject(b).X + b.Size().Width; x > 390 {
			t.Errorf("«%s» se sale: %v", b.AccessibilityLabel(), x)
		}
	}
}
