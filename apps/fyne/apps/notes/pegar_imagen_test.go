// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"context"
	"encoding/base64"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestPegarUnaCapturaLaPoneEnElTexto: Ctrl/⌘+V con una imagen y sin texto en el
// portapapeles la guarda como adjunto de la nota y la pone en el cursor, como la web
// (RichText.tsx); con texto se pega el texto y la imagen ni se mira (Word y Excel pegan
// las dos), y sin imagen no pasa nada. Una que no cabe en la nota no se guarda.
//
// VISTO EN ROJO (2026-12-05) sin AlPegarImagen en el atajo de pegar: «no ha llegado a
// tiempo» esperando el PUT con el adjunto; y con el tope al doble, lo mismo esperando el
// aviso de que no cabe. Y con una que solo no cabe en base64 (contando sus bytes a secas), lo
// mismo: salía el PUT, el servicio lo rechazaba y se leía «no se ha podido guardar».
func TestPegarUnaCapturaLaPoneEnElTexto(t *testing.T) {
	test.NewTempApp(t)
	captura := []byte("\x89PNG captura")
	var leida atomic.Int32
	var hay atomic.Value
	hay.Store(captura)
	p, falso := pantallaConServicio(t, map[string]string{
		"PUT /notes/n1": `{"id":"n1","notebook_id":"c1","kind":"text","content":"<p>Plano: </p>"}`,
	}, api.Note{ID: "n1", NotebookID: "c1", Kind: "text", Content: "<p>Plano: </p>"})
	p.imagenDelPortapapeles = func(context.Context) ([]byte, error) {
		leida.Add(1)
		b, _ := hay.Load().([]byte)
		if len(b) == 0 {
			return nil, portapapeles.ErrSinImagen
		}
		return b, nil
	}
	w := test.NewWindow(p.Objeto())
	t.Cleanup(w.Close)
	p.win = w
	w.Resize(fyne.NewSize(1280, 800))
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	if p.edicion == nil {
		t.Fatal("no se ha abierto el editor")
	}
	ed := p.edicion.editor
	pegar := func(texto string) {
		pp := test.NewClipboard()
		pp.SetContent(texto)
		fyne.DoAndWait(func() { ed.zona.TypedShortcut(&fyne.ShortcutPaste{Clipboard: pp}) })
	}

	pegar("")
	esperar(t, func() bool { return slices.Contains(falso.rutas(), "PUT /notes/n1") })
	datos, _ := falso.ultima(t, "PUT /notes/n1")["data"].(map[string]any)
	lista, _ := datos["attachments"].([]any)
	if len(lista) != 1 {
		t.Fatalf("data lleva %v", datos)
	}
	a, _ := lista[0].(map[string]any)
	if a["name"] != "Imagen.png" || a["type"] != "image/png" ||
		a["dataUrl"] != "data:image/png;base64,"+base64.StdEncoding.EncodeToString(captura) {
		t.Fatalf("el adjunto es %v", a)
	}
	id, _ := a["id"].(string)
	esperar(t, func() bool {
		var html string
		fyne.DoAndWait(func() { html = ed.HTML() })
		return strings.Contains(html, `<img src="adjunto:`+id+`" alt="Imagen.png"/>`)
	})

	// Con texto, el texto; la imagen ni se lee.
	antes := leida.Load()
	pegar("y el texto")
	var html string
	fyne.DoAndWait(func() { html = ed.HTML() })
	if !strings.Contains(html, "y el texto") || leida.Load() != antes {
		t.Errorf("con texto queda %s y se leyó la imagen %d veces", html, leida.Load()-antes)
	}

	// Sin imagen, nada; y una que no cabe, tampoco. (Lo que llegue entretanto puede ser el
	// guardado del texto de antes, que va con retardo: lo que no puede llevar es `data`.)
	puts := len(falso.rutas())
	hay.Store([]byte(nil))
	pegar("")
	esperar(t, func() bool { return leida.Load() == antes+1 })
	hay.Store(make([]byte, MaxDatosNota*4/5)) // cabría tal cual, pero no en base64
	pegar("")
	// Que no cabe se dice; con el aviso ya puesto, si fuera a guardarse ya habría salido.
	esperar(t, func() bool {
		var dicho bool
		fyne.DoAndWait(func() {
			for _, a := range p.avisos.Avisos() {
				dicho = dicho || a.Titulo == p.tr.T("editor.attachTooLarge", nil)
			}
		})
		return dicho
	})
	falso.mu.Lock()
	defer falso.mu.Unlock()
	for _, v := range falso.vistas[puts:] {
		if v.cuerpo["data"] != nil {
			t.Errorf("sin imagen o con una que no cabe llegó %s %s con data", v.metodo, v.ruta)
		}
	}
}
