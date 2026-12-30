// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Los vectores que recorre también `packages/office/test/slides-accesibilidad.test.ts`: los mismos
// avisos y, corregido cada uno, la misma caja (o el mismo orden).
func TestElComprobadorDeAccesibilidadComoEnLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("../../frontend/packages/office/test/vectores/diapos-accesibilidad.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Casos []struct {
			Nombre string
			Modelo json.RawMessage
			Avisos []struct {
				aviso
				Orden []string `json:"orden"`
				Queda any      `json:"queda"`
			}
		}
	}
	if err := json.Unmarshal(crudo, &v); err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Casos {
		t.Run(c.Nombre, func(t *testing.T) {
			leer := func() *Modelo {
				m, err := Leer(c.Modelo)
				if err != nil {
					t.Fatal(err)
				}
				return m
			}
			avisos := leer().revisar()
			if len(avisos) != len(c.Avisos) {
				t.Fatalf("salen %d avisos y se esperaban %d: %+v", len(avisos), len(c.Avisos), avisos)
			}
			for i, a := range avisos {
				q := c.Avisos[i]
				if a != q.aviso {
					t.Errorf("sale %+v\nse esperaba %+v", a, q.aviso)
				}
				m := leer()
				if m.corregir(a) != a.Arreglo {
					t.Errorf("%+v: se corrige lo que no se puede, o al revés", a)
				}
				if !a.Arreglo {
					continue
				}
				donde, _ := m.sitioDeAviso(a)
				cajas := m.cajas(donde)
				if q.Orden != nil {
					ids := make([]string, len(cajas))
					for j, b := range cajas {
						ids[j] = b.ID
					}
					if !slices.Equal(ids, q.Orden) {
						t.Errorf("%+v: quedan %v y se esperaba %v", a, ids, q.Orden)
					}
					continue
				}
				b := m.caja(donde, a.Caja)
				if !reflect.DeepEqual(comoArbol(t, b), q.Queda) {
					t.Errorf("%+v: queda\n%s\ny se esperaba\n%v", a, comoJSON(b), q.Queda)
				}
				if slices.ContainsFunc(m.revisar(), func(x aviso) bool {
					return x.Tipo == a.Tipo && x.Diapo == a.Diapo && x.Caja == a.Caja && x.Patron == a.Patron
				}) {
					t.Errorf("%+v: corregido, sigue saliendo", a)
				}
			}
		})
	}
}

const paraRevisar = `{"slides":[{"id":"a","boxes":[{"id":"t","x":5,"y":5,"w":90,"h":15,"html":"<h1>Ventas</h1>"}]},` +
	`{"id":"b","boxes":[{"id":"u","x":5,"y":5,"w":90,"h":15,"html":"<h1>Ventas</h1>"},` +
	`{"id":"i","x":5,"y":30,"w":30,"h":40,"kind":"image","html":"","src":"data:image/png;base64,AA"},` +
	`{"id":"g","x":45,"y":30,"w":50,"h":40,"kind":"chart","html":"","chart":{"type":"bar","grid":[["","A"],["Ene","1"]]}},` +
	`{"id":"p","x":5,"y":75,"w":40,"h":15,"html":"<p style=\"font-size:9px;color:#999999\">Datos provisionales</p>"}]}]}`

// El panel: dice qué hay, lleva a cada sitio, corrige, y el foco va al arreglo siguiente.
func TestElPanelDeAccesibilidad(t *testing.T) {
	for _, telefono := range []bool{false, true} {
		t.Run(map[bool]string{false: "escritorio", true: "telefono"}[telefono], func(t *testing.T) {
			defer ui.TactilDePrueba(telefono)()
			ctx := &editor.Contexto{Tipo: editor.Presentacion, Estado: editor.Listo, Zoom: 100, T: traductor(t), Titulo: "Resultados"}
			e := NuevoEditor(ctx)
			e.Programar = func(time.Duration, func()) {}
			ctx.Lienzo = e
			ctx.SoloLectura = !e.Cargar(paraRevisar)
			ctx.Paneles = panelesDe(e, nil)
			marco := editor.NuevoMarco(ctx, Registro(e), func() {})
			cromo := ctx.Refrescar
			ctx.Refrescar = func() { cromo(); e.Refrescar() }
			w := test.NewTempWindow(t, container.NewStack(marco.Montado(), e.Avisos()))
			w.SetPadded(false)
			w.Resize(fyne.NewSize(1280, 800))
			if telefono {
				w.Resize(fyne.NewSize(390, 788))
			}
			ctx.AbrirPanel(editor.PanelAccesibilidad)
			guarda(t, map[bool]string{false: "diapos-accesibilidad.png", true: "diapos-accesibilidad-movil.png"}[telefono], w.Canvas().Capture())
			var textos []string
			for _, o := range buscar[fyne.CanvasObject](w.Content()) {
				if a, ok := o.(fyne.Accessible); ok && a.AccessibilityRole() == fyne.AccessibleRoleButton && strings.HasPrefix(a.AccessibilityLabel(), "Diapositiva 2: ") {
					textos = append(textos, strings.TrimPrefix(a.AccessibilityLabel(), "Diapositiva 2: "))
				}
			}
			if quiero := []string{"Ventas", "Imagen", "Gráfico", "Datos provisionales", "Datos provisionales"}; !slices.Equal(textos, quiero) {
				t.Errorf("el panel enseña %q y se esperaba %q", textos, quiero)
			}
			if len(e.arreglos) != 4 { // el gráfico hay que describirlo
				t.Fatalf("%d arreglos, se esperaban 4", len(e.arreglos))
			}
			w.Canvas().Focus(e.arreglos[0])
			test.Tap(e.arreglos[0])
			if h := e.m.Diapos[1].Cajas[0].HTML; h != "<h1>Ventas (2)</h1>" {
				t.Errorf("el título queda %q", h)
			}
			if f, ok := w.Canvas().Focused().(*editor.BotonPanel); !ok || f != e.arreglos[0] || f.Rotulo != "Es un adorno: no se lee (Diapositiva 2: Imagen)" {
				t.Errorf("el foco no pasa al arreglo siguiente: %v", w.Canvas().Focused())
			}
			e.irAAviso(aviso{Tipo: avisoSinAlternativa, Diapo: "b", Caja: "g"})
			if telefono != (ctx.Panel == editor.SinPanel) {
				t.Error("en un teléfono el panel tiene que dejar ver el sitio, y en el escritorio, quedarse")
			}
			ctx.Panel = editor.PanelAccesibilidad
			ctx.Refrescar()
			campo := e.alt.entrada
			if telefono {
				campo = e.alt.enPanel
			}
			if e.activa != 1 || e.sel != "g" || w.Canvas().Focused() != fyne.Focusable(campo) {
				t.Errorf("no lleva al gráfico: diapositiva %d, caja %q, foco %v", e.activa, e.sel, w.Canvas().Focused())
			}
			test.Type(campo, "Ventas de enero")
			w.Canvas().Unfocus()
			if c := e.m.Diapos[1].Cajas[2]; c.Alt != "Ventas de enero" {
				t.Errorf("el gráfico no se describe: %+v", c)
			}
			for len(e.arreglos) > 0 {
				test.Tap(e.arreglos[0])
			}
			if as := e.m.revisar(); len(as) != 0 {
				t.Errorf("quedan %+v", as)
			}
			if !cierto(e.m.Diapos[1].Cajas[1].Decorativa) {
				t.Error("la imagen no queda como adorno")
			}
		})
	}
}

// TestLoDelPatronSeRevisaUnaVezYLlevaAlPatron: el pie ilegible del patrón sale una vez y no en cada
// diapositiva; «ir» abre el patrón con esa caja elegida, y corregirlo lo cambia allí.
func TestLoDelPatronSeRevisaUnaVezYLlevaAlPatron(t *testing.T) {
	e, ctx, w := montar(t, `{"slides":[
		{"id":"a","layout":"l","boxes":[{"id":"t","x":5,"y":5,"w":90,"h":15,"html":"<h1>Uno</h1>"}]},
		{"id":"b","boxes":[{"id":"u","x":5,"y":5,"w":90,"h":15,"html":"<h1>Dos</h1>"}]}],
		"master":{"boxes":[{"id":"p","x":5,"y":88,"w":40,"h":8,"html":"<p style=\"color:#DDDDDD\">Pie</p>"}],
		"layouts":[{"id":"l","name":"Portada","boxes":[{"id":"m","x":5,"y":40,"w":90,"h":20,"html":"<p style=\"font-size:8px\">Marcador</p>"}]}]}}`)
	ctx.Paneles = panelesDe(e, nil)
	ctx.Panel = editor.PanelAccesibilidad
	ctx.Refrescar()
	guarda(t, "diapos-accesibilidad-patron.png", w.Canvas().Capture())
	if !slices.ContainsFunc(buscar[*editor.BotonPanel](w.Canvas().Content()), func(b *editor.BotonPanel) bool {
		return strings.HasSuffix(b.AccessibilityLabel(), "(Disposición Portada: Marcador)")
	}) {
		t.Error("el aviso no dice de qué disposición es")
	}
	avisos := e.m.revisar()
	if len(avisos) != 2 || !avisos[0].Patron || avisos[0].Diapo != "" || avisos[1].Diapo != "l" {
		t.Fatalf("salen %+v", avisos)
	}
	e.irAAviso(avisos[0])
	if !e.patron || e.diseno != "" || e.sel != "p" {
		t.Errorf("lleva al patrón=%v, diseño %q, caja %q", e.patron, e.diseno, e.sel)
	}
	e.irAAviso(avisos[1])
	if !e.patron || e.diseno != "l" || e.sel != "m" {
		t.Errorf("lleva al diseño %q, caja %q", e.diseno, e.sel)
	}
	for _, a := range avisos {
		e.corregirAviso(a)
	}
	if h := e.m.Patron.Cajas[0].HTML; h != `<p style="color:#000000">Pie</p>` || len(e.m.revisar()) != 0 {
		t.Errorf("queda %q y %+v", h, e.m.revisar())
	}
}
