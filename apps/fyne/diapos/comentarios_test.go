// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLosComentariosVanConSuDiapositiva: el panel es el de los otros editores; el hilo dice en qué
// diapositiva está hoy, aunque se haya movido, y lleva a ella; el de una borrada enseña lo citado;
// y uno nuevo, del panel o de la cinta, se pega a la que se está viendo.
func TestLosComentariosVanConSuDiapositiva(t *testing.T) {
	var creados []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/state"):
			_, _ = w.Write([]byte(`{"seq":1,"state":{"lamport":1,"registers":{"doc:slides":{"value":"{\"slides\":[` +
				`{\"id\":\"a\",\"boxes\":[]},{\"id\":\"b\",\"boxes\":[]},{\"id\":\"c\",\"boxes\":[]}]}","dot":{"a":"x","c":1},"lamport":1}}}}`))
		case strings.HasSuffix(r.URL.Path, "/comments") && r.Method == http.MethodPost:
			cuerpo, _ := io.ReadAll(r.Body)
			creados = append(creados, string(cuerpo))
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"comment":{"id":"n"}}`))
		case strings.HasSuffix(r.URL.Path, "/comments"):
			_, _ = w.Write([]byte(`{"comments":[` +
				`{"id":"1","body":"Revisa los totales","author_name":"Ana","created_at":"2026-01-02T10:00:00Z","anchor":{"slide":"c","text":"Diapositiva 9"}},` +
				`{"id":"2","body":"Esto sobra","author_name":"Leo","created_at":"2026-01-03T10:00:00Z","anchor":{"slide":"x","text":"Diapositiva 7"}}]}`))
		default:
			_, _ = w.Write([]byte(`{"document":{"id":"d1","kind":"presentation","title":"Plan"},"role":"commenter"}`))
		}
	}))
	defer srv.Close()
	a := NuevaApp(traductor(t), "es", api.NewDocs(srv.URL, nil, srv.Client()), api.NewSlides(srv.URL, nil, srv.Client()))
	a.lanzar = func(f func()) { f() }
	w := test.NewWindow(a.Objeto())
	w.Resize(fyne.NewSize(1280, 800))
	a.AbrirID("d1", "Plan")
	ed, ctx := a.Editor(), a.Contexto()
	ctx.Panel = editor.PanelComentarios
	ctx.Refrescar()
	rotulo := func(o fyne.CanvasObject, texto string) *ui.Boton {
		for _, b := range buscar[*ui.Boton](o) {
			if b.Texto == texto {
				return b
			}
		}
		return nil
	}
	panel := a.abierta.comentarios.Objeto()
	guarda(t, "diapos-comentarios.png", w.Canvas().Capture())
	ir := rotulo(panel, ed.rotuloDiapo(3))
	if ir == nil || rotulo(panel, ed.rotuloDiapo(7)) != nil {
		t.Fatal("el hilo no dice en qué diapositiva está, o lo dice el de una borrada")
	}
	test.Tap(ir)
	if ed.activa != 2 {
		t.Errorf("lleva a la %d", ed.activa+1)
	}
	// Se mueve al principio: el hilo la sigue.
	ed.m.Mover(2, 0)
	ctx.Refrescar()
	if rotulo(panel, ed.rotuloDiapo(1)) == nil || rotulo(panel, ed.rotuloDiapo(3)) != nil {
		t.Error("movida la diapositiva, el hilo sigue diciendo la de antes")
	}
	ed.Elegir(1) // la «a»
	a.abierta.comentarios.Nuevo.PonerTexto("Desde el panel")
	test.Tap(a.abierta.comentarios.Enviar)
	if ctx.NuevoComentario == nil {
		t.Fatal("quien puede comentar no tiene «Nuevo comentario»")
	}
	ctx.NuevoComentario()
	campo := buscar[*ui.Entrada](w.Canvas().Overlays().Top())
	if len(campo) != 1 {
		t.Fatalf("la pregunta tiene %d campos", len(campo))
	}
	test.Type(campo[0], "Desde la cinta")
	test.Tap(botonDe(w, ed.t("ui.save")))
	if len(creados) != 2 || !strings.Contains(creados[0], `"slide":"a"`) || !strings.Contains(creados[1], `"slide":"a"`) ||
		!strings.Contains(creados[1], "Desde la cinta") || !strings.Contains(creados[0], `"text":"Diapositiva 2"`) {
		t.Errorf("se han creado %q", creados)
	}
}
