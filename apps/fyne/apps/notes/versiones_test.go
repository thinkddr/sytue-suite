// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// esperarTexto espera a que la capa de arriba enseñe s y devuelve lo que enseña.
func esperarTexto(t *testing.T, w fyne.Window, s string) []string {
	t.Helper()
	var vistos []string
	for range 300 {
		fyne.DoAndWait(func() { vistos = textosDe(w.Canvas().Overlays().Top()) })
		if slices.Contains(vistos, s) {
			return vistos
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("no sale %q; se ve %v", s, vistos)
	return nil
}

// enCapa es el primer objeto de la capa de arriba que cumple f.
func enCapa[T fyne.CanvasObject](t *testing.T, w fyne.Window, f func(T) bool) T {
	t.Helper()
	var hallado T
	var ok bool
	fyne.DoAndWait(func() {
		recorrerInterno(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
			if x, es := o.(T); es && !ok && f(x) {
				hallado, ok = x, true
			}
		})
	})
	if !ok {
		t.Fatal("no está en el diálogo")
	}
	return hallado
}

// TestElHistorialEnseñaLasVersionesYVuelveAUna: el «…» de la nota ofrece «Historial de
// versiones» (tras «Copiar el texto», como NoteCard.tsx); el diálogo pide la lista, abre
// la más reciente, enseña la que se elija y «Restaurar esta versión» guarda su título,
// su texto y sus datos —`{}` si no tenía— con su paso de deshacer.
//
// VISTO EN ROJO (2026-12-06): sin la entrada en el «…»; sin pedir la versión al elegir
// otra fecha, no sale «Mucho antes»; y restaurando sin `{}` cuando la versión no traía
// datos, el PUT llevaba los de ahora (`casillas: 3`).
func TestElHistorialEnseñaLasVersionesYVuelveAUna(t *testing.T) {
	reciente := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	vieja := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	p, falso := pantallaConServicio(t, map[string]string{
		"GET /notes/a/versions":    `{"versions":[{"id":"v2","note_id":"a","replaced_by":"ana","created_at":"2026-12-05T10:00:00Z"},{"id":"v1","note_id":"a","replaced_by":"ana","created_at":"2026-12-01T09:30:00Z"}]}`,
		"GET /notes/a/versions/v2": `{"id":"v2","note_id":"a","replaced_by":"ana","title":"Antes","content":"<p>Veinte cajas</p>","data":{"casillas":1},"created_at":"2026-12-05T10:00:00Z"}`,
		"GET /notes/a/versions/v1": `{"id":"v1","note_id":"a","replaced_by":"ana","title":"Mucho antes","content":"<p>Diez <b>cajas</b></p>","created_at":"2026-12-01T09:30:00Z"}`,
		"PUT /notes/a":             `{"id":"a","notebook_id":"c1","kind":"text","title":"Mucho antes","content":"<p>Diez <b>cajas</b></p>","data":{}}`,
	}, api.Note{ID: "a", NotebookID: "c1", Kind: "text", Title: "Ahora", Content: "<p>Treinta</p>", Data: json.RawMessage(`{"casillas":3}`)})
	w := test.NewWindow(nil)
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))
	p.win = w
	tr := p.tr.T
	n, _ := p.nota("a")

	entra := false
	for _, e := range p.menuNota(n, false).Elementos {
		if it, ok := e.(*ui.ElementoMenu); ok && it.Texto == tr("note.versions", nil) {
			entra = true
		}
	}
	if !entra {
		t.Fatal("el «…» de la nota no ofrece el historial")
	}

	fyne.DoAndWait(func() { p.dialogoVersiones(n) })
	vistos := esperarTexto(t, w, "Veinte cajas")
	for _, s := range []string{
		tr("versions.title", nil), tr("versions.body", nil), "Antes",
		i18n.FormatDateTime("es", reciente.Local()), i18n.FormatDateTime("es", vieja.Local()),
	} {
		if !slices.Contains(vistos, s) {
			t.Errorf("el historial no enseña %q: %v", s, vistos)
		}
	}

	fila := enCapa(t, w, func(o *Opcion) bool { return o.Rotulo == i18n.FormatDateTime("es", vieja.Local()) })
	fyne.DoAndWait(func() { test.Tap(fila) })
	esperarTexto(t, w, "Mucho antes")

	restaurar := enCapa(t, w, func(b *ui.Boton) bool { return b.Texto == tr("versions.restore", nil) })
	fyne.DoAndWait(func() { test.Tap(restaurar) })
	esperarVeces(t, falso, "PUT /notes/a", 1)
	cuerpo := falso.ultima(t, "PUT /notes/a")
	datos, _ := json.Marshal(cuerpo["data"])
	if cuerpo["title"] != "Mucho antes" || cuerpo["content"] != "<p>Diez <b>cajas</b></p>" || !bytes.Equal(datos, []byte(`{}`)) {
		t.Errorf("restaurar guarda %v", cuerpo)
	}
	cerrado := false
	for range 300 {
		fyne.DoAndWait(func() { cerrado = w.Canvas().Overlays().Top() == nil })
		if cerrado {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !cerrado {
		t.Error("el historial sigue abierto después de restaurar")
	}
	if p.hist.SiguienteDeshacer() == "" {
		t.Error("restaurar una versión no se puede deshacer")
	}
}

// TestUnaVersionCifradaSeAbreConLaClave: el servicio la guarda tal cual; sin la clave
// se queda cerrada, con ella se abre como la nota (sus datos públicos de entonces al
// lado), y una versión en claro no necesita nada.
//
// VISTO EN ROJO (2026-12-06): abriéndola sin quitar el criptograma de AHORA de la nota
// de base —poniendo el de la versión solo si la nota no traía uno—, salía el texto de
// ahora en vez del de la versión.
func TestUnaVersionCifradaSeAbreConLaClave(t *testing.T) {
	clave := bytes.Repeat([]byte{7}, 32)
	cifrar := func(titulo, contenido string) string {
		in := api.NoteInput{Title: titulo, Content: contenido}
		if err := api.CifrarContenidoNota(clave, &in); err != nil {
			t.Fatal(err)
		}
		return in.ContentCipher
	}
	ahora := api.Note{ID: "a", NotebookID: "c1", ContentCipher: cifrar("Ahora", "<p>Treinta</p>"), DataJSON: `{"x":1}`}
	v := api.NoteVersion{ID: "v1", NoteID: "a", ContentCipher: cifrar("Antes", "<p>Veinte</p>")}

	if _, cerrada, err := abrirVersion(ahora, v, nil); err != nil || !cerrada {
		t.Fatalf("sin la clave: cerrada %v, %v", cerrada, err)
	}
	c, cerrada, err := abrirVersion(ahora, v, clave)
	if err != nil || cerrada || c.titulo != "Antes" || c.contenido != "<p>Veinte</p>" {
		t.Fatalf("con la clave: %+v, cerrada %v, %v", c, cerrada, err)
	}
	c, cerrada, err = abrirVersion(ahora, api.NoteVersion{Title: "Plano", Content: "<p>Uno</p>"}, nil)
	if err != nil || cerrada || c.titulo != "Plano" || c.contenido != "<p>Uno</p>" {
		t.Fatalf("en claro: %+v, cerrada %v, %v", c, cerrada, err)
	}
}
