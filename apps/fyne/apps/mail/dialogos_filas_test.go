// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// servicioConEtiquetas da las suyas en vez de la única de servicioFalso.
type servicioConEtiquetas struct {
	*servicioFalso
	etiquetas []api.MailLabel
}

func (s *servicioConEtiquetas) Labels(context.Context) ([]api.MailLabel, error) {
	return slices.Clone(s.etiquetas), nil
}

// campoConRotulo es el campo a la vista con ese nombre accesible, como lo busca quien lo usa.
func campoConRotulo(t *testing.T, w fyne.Window, rotulo string) *ui.Entrada {
	t.Helper()
	for _, capa := range w.Canvas().Overlays().List() {
		if xs := recorrido.Buscar(capa, func(o fyne.CanvasObject) bool {
			x, es := o.(*ui.Entrada)
			return es && x.AccessibilityLabel() == rotulo
		}); len(xs) > 0 {
			return xs[0].(*ui.Entrada)
		}
	}
	t.Fatalf("no hay ningún campo «%s»", rotulo)
	return nil
}

// enCola deja lo que se pide al servidor sin contestar hasta que se llame a la función.
func enCola(b *Buzon) (contestar func()) {
	var cola []func()
	b.Lanzar = func(f func()) { cola = append(cola, f) }
	return func() {
		for len(cola) > 0 {
			f := cola[0]
			cola = cola[1:]
			f()
		}
	}
}

func pulsarIntro(w fyne.Window) {
	if f := w.Canvas().Focused(); f != nil {
		f.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	}
}

// Con un renombrado esperando al servidor, el de otra carpeta se tiraba sin decir nada: la
// espera era del diálogo entero y no de la fila. Y lo que se llevara escrito en una tercera
// se perdía al contestar el primero.
//
// VISTO EN ROJO (2026-12-29): pedido 1 vez el renombrado de dos carpetas.
func TestDosCarpetasSeRenombranSeguidas(t *testing.T) {
	s := servicioConTodas()
	s.carpetas = append(s.carpetas, api.Mailbox{ID: "fa", Name: "Facturas"}, api.Mailbox{ID: "ob", Name: "Obra"})
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.verCarpetas()
	tr := traductor(t)
	campo := func(carpeta string) *ui.Entrada {
		return campoConRotulo(t, w, tr.T("folders.rowName", i18n.Vars{"folder": carpeta}))
	}
	contestar := enCola(b)
	escribir := func(e *ui.Entrada, texto string) {
		w.Canvas().Focus(e)
		e.PonerTexto(texto)
	}
	escribir(campo("Facturas"), "Facturas 2026")
	escribir(campo("Obra"), "Obra nueva") // salir de la primera la guarda
	escribir(campo("Proyectos"), "a medias")
	contestar()
	if n := s.pidio("RenameMailbox"); n != 2 {
		t.Fatalf("pedido %d veces el renombrado de dos carpetas: %v", n, s.llamadas)
	}
	if got := campo("Proyectos").Texto(); got != "a medias" {
		t.Errorf("lo que se estaba escribiendo en otra carpeta ha quedado en %q", got)
	}
}

// Vaciar el nombre de una etiqueta y salir del campo deja el que tenía, como en la web.
//
// VISTO EN ROJO (2026-12-29): el campo dice "  ".
func TestLaEtiquetaSinNombreRecuperaElSuyo(t *testing.T) {
	s := servicioConTodas() // trae la etiqueta «Obra»
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.verEtiquetas()
	campo := campoConRotulo(t, w, traductor(t).T("labels.rowName", i18n.Vars{"label": "Obra"}))
	w.Canvas().Focus(campo)
	campo.PonerTexto("  ")
	pulsarIntro(w) // Intro sale del campo
	if campo.Texto() != "Obra" || s.pidio("UpdateLabel") != 0 {
		t.Errorf("el campo dice %q y se ha pedido %v", campo.Texto(), s.llamadas)
	}
}

// Elegir un color con un nombre a medio escribir guarda las dos cosas: salir del campo
// guarda el nombre y el clic, el color de la etiqueta YA renombrada. La muestra tiene que
// ser la misma antes y después de guardar el nombre: el clic la aprieta antes de que el
// campo pierda el foco y la suelta después, y si es otra no llega a ninguna.
//
// VISTO EN ROJO (2026-12-29): se pedía UpdateLabel(e1,Obra,red) y las muestras eran otras.
func TestElColorNoDeshaceElNombreReciente(t *testing.T) {
	s := servicioConTodas() // trae la etiqueta «Obra»
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.verEtiquetas()
	tr := traductor(t)
	muestra := func() *muestraEtiqueta {
		return recorrido.Buscar(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) bool {
			m, es := o.(*muestraEtiqueta)
			return es && m.token == "red"
		})[0].(*muestraEtiqueta)
	}
	campo := campoConRotulo(t, w, tr.T("labels.rowName", i18n.Vars{"label": "Obra"}))
	w.Canvas().Focus(campo)
	campo.PonerTexto("Obra nueva")
	apretada := muestra()
	test.Tap(apretada)
	if !slices.Contains(s.llamadas, "UpdateLabel(e1,Obra nueva,red)") {
		t.Errorf("se ha pedido %v", s.llamadas)
	}
	if muestra() != apretada {
		t.Error("guardar el nombre ha cambiado las muestras: el clic se queda sin destino")
	}
}

// Con el teclado, «Borrar» lleva el foco a «Sí» y «No» lo devuelve; al decir que sí, el
// foco no salta al botón de otra fila, que con Intro mantenido las borraba en cadena.
//
// VISTO EN ROJO (2026-12-29): al preguntar, el foco está en "Borrar la etiqueta Alfa", retirado.
func TestElFocoAlBorrarUnaFila(t *testing.T) {
	tr := traductor(t)
	for _, c := range []struct {
		nombre, borrar, variable string
		abrir                    func(*Buzon)
		pedido                   string
	}{
		{"etiquetas", "labels.deleteLabel", "label", func(b *Buzon) { b.verEtiquetas() }, "DeleteLabel"},
		{"carpetas", "folders.deleteFolder", "folder", func(b *Buzon) { b.verCarpetas() }, "DeleteMailbox"},
		{"plantillas", "templates.delete", "name", func(b *Buzon) { b.verPlantillas() }, "DeleteTemplate"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			s := &servicioConEtiquetas{servicioConTodas(), []api.MailLabel{{ID: "a", Name: "Alfa", Color: "teal"}, {ID: "b", Name: "Beta", Color: "teal"}}}
			s.plantillas = []api.MailTemplate{{ID: "a", Name: "Alfa"}, {ID: "b", Name: "Beta"}}
			s.carpetas = slices.DeleteFunc(s.carpetas, func(m api.Mailbox) bool { return m.Role == "" })
			s.carpetas = append(s.carpetas, api.Mailbox{ID: "a", Name: "Alfa"}, api.Mailbox{ID: "b", Name: "Beta"})
			b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
			c.abrir(b)
			enfocado := func() string {
				if a, es := w.Canvas().Focused().(fyne.Accessible); es {
					return a.AccessibilityLabel()
				}
				return ""
			}
			borrar := tr.T(c.borrar, i18n.Vars{c.variable: "Alfa"})
			w.Canvas().Focus(ofrece(w, borrar))
			pulsarIntro(w)
			if f := enfocado(); f != tr.T("common.yes", nil) || ofrece(w, f) != w.Canvas().Focused() {
				t.Fatalf("al preguntar, el foco está en %q", f)
			}
			w.Canvas().Focus(ofrece(w, tr.T("common.no", nil)))
			pulsarIntro(w)
			if f := enfocado(); f != borrar || ofrece(w, borrar) != w.Canvas().Focused() {
				t.Fatalf("al decir que no, el foco está en %q", f)
			}
			for range 6 {
				pulsarIntro(w)
			}
			if n := s.pidio(c.pedido); n != 1 {
				t.Errorf("Intro mantenido en «%s» ha borrado %d: %v", borrar, n, s.llamadas)
			}
		})
	}
}

// El nombre no pasa del `maxLength` de la web.
func TestLosNombresTienenElTopeDeLaWeb(t *testing.T) {
	s := servicioConTodas() // trae la etiqueta «Obra»
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	largo := strings.Repeat("ñ", 300)
	et, ca := b.abrirEtiquetas(), b.verCarpetas()
	for nombre, c := range map[string]struct {
		campo *ui.Entrada
		tope  int
	}{
		"etiqueta nueva":       {et.nombre, 128},
		"etiqueta de la lista": {et.filas["e1"].nombre, 128},
		"carpeta nueva":        {ca.nombre, 255},
		"carpeta de la lista":  {ca.filaDe("pr").nombre, 255},
	} {
		c.campo.PonerTexto(largo)
		if n := len([]rune(c.campo.Texto())); n != c.tope {
			t.Errorf("%s admite %d letras; en la web, %d", nombre, n, c.tope)
		}
	}
}

// En las reglas el foco va al «No», y al decirlo vuelve al aspa de esa regla (el efecto de
// `porBorrar` en FiltersModal.tsx). Elegir una tarjeta del asistente con el teclado no lo
// pierde, aunque las tarjetas se rehagan.
//
// VISTO EN ROJO (2026-12-29): al decir que no, el foco está en "No", retirado.
func TestElFocoEnLasReglas(t *testing.T) {
	s := servicioConTodas()
	s.reglas = []api.MailFilter{{ID: "r1", Name: "Una", Enabled: true, MatchFrom: "a@"}, {ID: "r2", Name: "Otra", Enabled: true, MatchFrom: "b@"}}
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	tr := traductor(t)
	g := b.verReglas(nil)
	c := w.Canvas()
	aspa := func() *ui.BotonIcono {
		return recorrido.Buscar(c.Overlays().Top(), func(o fyne.CanvasObject) bool {
			x, es := o.(*ui.BotonIcono)
			return es && x.Rotulo == tr.T("rules.deleteRule", i18n.Vars{"rule": "Otra"})
		})[0].(*ui.BotonIcono)
	}
	c.Focus(aspa())
	pulsarIntro(w)
	if no := ofrece(w, tr.T("common.no", nil)); no == nil || c.Focused() != fyne.Focusable(no) {
		t.Fatal("al preguntar, el foco no está en «No»")
	}
	pulsarIntro(w)
	if c.Focused() != fyne.Focusable(aspa()) {
		t.Fatalf("al decir que no, el foco está en %q", c.Focused().(fyne.Accessible).AccessibilityLabel())
	}

	g.empezar(BorradorRegla{De: "banco@"})
	g.irA(1)
	tarjeta := func(titulo string) *ui.TarjetaEleccion {
		return recorrido.Buscar(c.Overlays().Top(), func(o fyne.CanvasObject) bool {
			x, es := o.(*ui.TarjetaEleccion)
			return es && x.Titulo == tr.T(titulo, nil)
		})[0].(*ui.TarjetaEleccion)
	}
	c.Focus(tarjeta("rules.archiveTitle"))
	pulsarIntro(w)
	if x := tarjeta("rules.archiveTitle"); !x.Elegida || c.Focused() != fyne.Focusable(x) {
		t.Error("al elegir una tarjeta con el teclado, el foco se queda en la retirada")
	}
}
