// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

const conFirmas = `<p>uno</p><section data-sytue-seccion="firmas" data-sytue-puede="ana"><p>dos</p></section><p>tres</p>`

// folioDe es el folio abierto por alguien que no es el propietario.
func folioDe(t *testing.T, quien string) (*Folio, *int) {
	t.Helper()
	f := folioCon(t, "<p></p>")
	avisos := 0
	f.Ajeno, f.Autor, f.AvisarAjena = true, rico.Autor{ID: quien, Nombre: quien}, func() { avisos++ }
	if !f.Cargar(conFirmas) {
		t.Fatalf("no se entiende: %v", f.doc.NoEntendido())
	}
	return f, &avisos
}

// TestSeccionAjenaNoSeToca: ni tecleando, ni borrando desde fuera, ni con un formato. No queda
// nada que deshacer ni que guardar.
func TestSeccionAjenaNoSeToca(t *testing.T) {
	for nombre, hacer := range map[string]func(*Folio){
		"teclear":                func(f *Folio) { f.mover(punto{1, 3}, false); f.escribir("X") },
		"intro":                  func(f *Folio) { f.mover(punto{1, 1}, false); f.intro() },
		"unir la de detrás":      func(f *Folio) { f.mover(punto{2, 0}, false); f.retroceso() },
		"unirla a la de delante": func(f *Folio) { f.mover(punto{0, 3}, false); f.suprimir() },
		"borrar una selección":   func(f *Folio) { f.mover(punto{0, 1}, false); f.mover(punto{2, 1}, true); f.retroceso() },
		"un formato":             func(f *Folio) { f.mover(punto{1, 0}, false); f.mover(punto{1, 3}, true); f.Mandar(editor.Negrita, "") },
	} {
		t.Run(nombre, func(t *testing.T) {
			f, avisos := folioDe(t, "leo")
			guardados := 0
			f.AlEditar = func() { guardados++ }
			hacer(f)
			if got := f.Serializar(); got != conFirmas {
				t.Errorf("ha cambiado: %s", got)
			}
			if *avisos != 1 || guardados != 0 || len(f.hist.atras) != 0 || f.Cambios() != 0 {
				t.Errorf("avisos=%d guardados=%d pasos=%d cambios=%d", *avisos, guardados, len(f.hist.atras), f.Cambios())
			}
		})
	}
}

// TestFueraYConPermisoSeEscribe: fuera de la sección cualquiera; dentro, quien figura en ella y
// el propietario.
func TestFueraYConPermisoSeEscribe(t *testing.T) {
	f, avisos := folioDe(t, "leo")
	f.mover(punto{0, 3}, false)
	f.escribir("X")
	if !strings.HasPrefix(f.Serializar(), "<p>unoX</p><section") || *avisos != 0 {
		t.Errorf("fuera no deja: %s", f.Serializar())
	}
	f, avisos = folioDe(t, "ana")
	f.mover(punto{1, 3}, false)
	f.escribir("X")
	if !strings.Contains(f.Serializar(), "dosX") || *avisos != 0 {
		t.Errorf("a quien figura no le deja: %s", f.Serializar())
	}
	f = folioCon(t, conFirmas) // el propietario
	f.mover(punto{1, 3}, false)
	f.escribir("X")
	if !strings.Contains(f.Serializar(), "dosX") {
		t.Errorf("al propietario no le deja: %s", f.Serializar())
	}
}

func pulsables(o fyne.CanvasObject) map[string]func() {
	out := map[string]func(){}
	var ir func(fyne.CanvasObject)
	ir = func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Boton:
			out[x.Texto] = func() { x.Tapped(&fyne.PointEvent{}) }
		case *ui.Eleccion:
			out[x.Etiqueta] = func() { x.Tapped(&fyne.PointEvent{}) }
		}
		for _, h := range test.LaidOutObjects(o) {
			if h != o {
				ir(h)
			}
		}
	}
	ir(o)
	return out
}

// TestFormularioDeSeccion: ofrece a quien edita, guarda el marcado de la web, no pierde a quien no
// conoce y la quita. A quien no es propietario le dice por qué no.
func TestFormularioDeSeccion(t *testing.T) {
	test.NewTempApp(t)
	f := folioCon(t, "<p>uno</p><p>dos</p>")
	f.ctx.T = traductorDeParidad(t)
	f.Editores = func(listo func([]Permitido)) {
		listo([]Permitido{{ID: "ana", Nombre: "Ana Gil"}, {ID: "legal", Nombre: "legal", Grupo: true}})
	}
	f.mover(punto{1, 0}, false)
	cerrado := 0
	cuerpo := f.CuerpoProtegerSeccion(func() { cerrado++ })
	b := pulsables(cuerpo)
	b["Ana Gil"]()
	b["legal"]()
	b[f.ctx.Traducir("section.protect")]()
	html := f.Serializar()
	if !strings.HasPrefix(html, `<p>uno</p><section data-sytue-seccion="`) ||
		!strings.HasSuffix(html, `" data-sytue-puede="ana" data-sytue-grupos="legal"><p>dos</p></section>`) || cerrado != 1 {
		t.Fatalf("queda %s (cerrado %d)", html, cerrado)
	}

	f.Editores = nil
	b = pulsables(f.CuerpoProtegerSeccion(func() {}))
	if b[f.ctx.Traducir("section.protect.someone")] == nil {
		t.Fatal("quien ya figura tiene que salir, aunque no se sepa su nombre")
	}
	b[f.ctx.Traducir("action.save")]()
	if f.Serializar() != html {
		t.Fatalf("guardar sin tocar nada lo cambia: %s", f.Serializar())
	}
	pulsables(f.CuerpoProtegerSeccion(func() {}))[f.ctx.Traducir("slides.protect.off")]()
	if got := f.Serializar(); got != "<p>uno</p><p>dos</p>" {
		t.Fatalf("al quitarla queda %s", got)
	}
	f.deshacer()
	if f.Serializar() != html {
		t.Fatalf("deshacer no la devuelve: %s", f.Serializar())
	}

	ajeno, _ := folioDe(t, "leo")
	if len(pulsables(ajeno.CuerpoProtegerSeccion(func() {}))) != 0 {
		t.Fatal("quien no es propietario no protege nada")
	}
}
