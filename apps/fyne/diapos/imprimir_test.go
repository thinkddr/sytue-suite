// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestImprimirPreguntaElReparto: Ctrl/Cmd+P abre «Imprimir la presentación» y lo elegido llega al
// servicio, tanto si va a la impresora como si se descarga.
func TestImprimirPreguntaElReparto(t *testing.T) {
	var pedidos []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/state"):
			_, _ = w.Write([]byte(`{"seq":1,"state":{"lamport":1,"registers":{"doc:slides":` +
				`{"value":"{\"slides\":[{\"id\":\"s\",\"boxes\":[]},{\"id\":\"o\",\"hidden\":true,\"boxes\":[]}]}","dot":{"a":"x","c":1},"lamport":1}}}}`))
		case strings.HasSuffix(r.URL.Path, "/exports"):
			cuerpo, _ := io.ReadAll(r.Body)
			pedidos = append(pedidos, strings.TrimSpace(string(cuerpo)))
			_, _ = w.Write([]byte(`{"export":{"id":"e1"}}`))
		case strings.HasSuffix(r.URL.Path, "/exports/e1"):
			_, _ = w.Write([]byte("%PDF-1.7"))
		default:
			_, _ = w.Write([]byte(`{"document":{"id":"d1","kind":"presentation","title":"Plan"},"role":"viewer"}`))
		}
	}))
	defer srv.Close()
	a := NuevaApp(traductor(t), "es", api.NewDocs(srv.URL, nil, srv.Client()), api.NewSlides(srv.URL, nil, srv.Client()))
	a.lanzar = func(f func()) { f() }
	dir := t.TempDir()
	a.Carpeta = func() (string, error) { return dir, nil }
	var impreso string
	antes := editor.ImprimirDatos
	editor.ImprimirDatos = func(n string, _ []byte) error { impreso = n; return nil }
	t.Cleanup(func() { editor.ImprimirDatos = antes })
	w := test.NewTempWindow(t, a.Objeto())
	w.Resize(fyne.NewSize(1280, 800))
	a.AbrirID("d1", "Plan")

	if !a.Contexto().AtajoImprimir(&desktop.CustomShortcut{KeyName: fyne.KeyP, Modifier: fyne.KeyModifierShortcutDefault}) {
		t.Fatal("Ctrl+P no es de nadie")
	}
	if len(pedidos) != 0 || w.Canvas().Overlays().Top() == nil {
		t.Fatalf("Ctrl+P pregunta antes de pedir nada: %v", pedidos)
	}
	guarda(t, "diapos-imprimir.png", w.Canvas().Capture())
	w.Canvas().Overlays().Remove(w.Canvas().Overlays().Top())

	d := a.preguntarImpresion(a.abierta, "d1")
	if len(d.reparto.Opciones) != len(repartos) || d.reparto.Opciones[5] != "Diapositivas por página: 6" ||
		d.reparto.Opciones[3] != "Diapositivas por página: 3, con líneas para escribir" {
		t.Errorf("se ofrecen %q", d.reparto.Opciones)
	}
	for _, r := range repartos {
		if !r.Valido() {
			t.Errorf("el núcleo no sabe hacer %q", r)
		}
	}
	d.reparto.Elegida = 5
	test.Tap(d.imprimir)
	d = a.preguntarImpresion(a.abierta, "d1")
	d.reparto.Elegida = 1
	test.Tap(d.descargar)
	d = a.preguntarImpresion(a.abierta, "d1")
	test.Tap(d.descargar)
	// Las ocultas, solo si se marcan.
	d = a.preguntarImpresion(a.abierta, "d1")
	test.Tap(d.ocultas)
	test.Tap(d.descargar)
	if quiero := []string{`{"format":"pdf","layout":"6"}`, `{"format":"pdf","layout":"notas"}`, `{"format":"pdf"}`, `{"format":"pdf","hidden":true}`}; !slices.Equal(pedidos, quiero) {
		t.Errorf("se pide %v", pedidos)
	}
	if impreso != "Plan.pdf" {
		t.Errorf("se imprime %q", impreso)
	}
	if hay, _ := filepath.Glob(filepath.Join(dir, "*.pdf")); len(hay) != 3 {
		t.Errorf("se descargan %v", hay)
	}
	if _, err := os.Stat(filepath.Join(dir, "Plan.pdf")); err != nil {
		t.Error(err)
	}
}
