// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestUnaImportacionInciertaSeRevisaAntesDeRepetir: si se pierde la respuesta, el cuaderno
// puede estar creado. Se dice así, con una franja que sigue ahí en cualquier vista hasta
// que se mira: actualizar los cuadernos, y volver a la misma copia para repetirla o dejarla.
// Mientras, no se empieza otra. Lo que el servicio rechaza no se importó, y no la pone.
//
// VISTO EN ROJO (2026-12-27): decía «Este fichero no se puede importar» y dejaba repetir.
func TestUnaImportacionInciertaSeRevisaAntesDeRepetir(t *testing.T) {
	var estado, importaciones, listas atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch ruta := strings.TrimPrefix(r.URL.Path, "/api/v1"); {
		case ruta == "/notebooks/import":
			importaciones.Add(1)
			if e := int(estado.Load()); e != http.StatusOK {
				http.Error(w, `{"error":"no"}`, e)
				return
			}
			_, _ = io.WriteString(w, `{"notebook":{"id":"nb9","title":"Copia"},"importadas":1}`)
		case ruta == "/notebooks" && r.Method == http.MethodGet:
			listas.Add(1)
			_, _ = io.WriteString(w, `{"notebooks":[{"id":"c1","title":"Mudanza"},{"id":"nb9","title":"Copia"}]}`)
		default:
			_, _ = io.WriteString(w, `[]`)
		}
	}))
	t.Cleanup(srv.Close)
	p, w := montarCaptura(t, 1280, 800, "list")
	p.svc = api.NewNotes(srv.URL, nil, nil)
	pulsar := func(donde fyne.CanvasObject, clave string) {
		t.Helper()
		for _, b := range botonesDe(donde) {
			if b.Texto == p.tr.T(clave, nil) {
				test.Tap(b)
				return
			}
		}
		t.Fatalf("no está el botón %q", p.tr.T(clave, nil))
	}
	conFranja := func() bool {
		for _, b := range botonesDe(w.Content()) {
			if b.Texto == p.tr.T("import.reviewNotebooks", nil) {
				return true
			}
		}
		return false
	}
	importar := func(e int, donde string) {
		t.Helper()
		estado.Store(int32(e))
		antes := importaciones.Load()
		if donde == "" {
			p.dialogoImportar([]byte("# Hola\n\nqué tal"), "Copia.md", api.VistaPreviaVolcado{Notebook: api.Notebook{Title: "Copia"}})
		} else {
			pulsar(w.Content(), donde)
		}
		pulsar(w.Canvas().Overlays().Top(), "import.action")
		esperar(t, func() bool { return importaciones.Load() > antes && !p.importando.Load() })
	}

	importar(http.StatusUnprocessableEntity, "")
	esperar(t, func() bool { return len(p.avisos.Avisos()) > 0 })
	if conFranja() || p.avisos.Avisos()[0].Titulo != p.tr.T("import.failed", nil) {
		t.Fatalf("un rechazo del servicio dice %q", p.avisos.Avisos()[0].Titulo)
	}

	importar(http.StatusBadGateway, "")
	esperar(t, conFranja)
	p.irA(VistaTareas)
	if !conFranja() {
		t.Error("en otra vista no se ve que hay una importación por revisar")
	}
	antes := listas.Load()
	pulsar(w.Content(), "import.reviewNotebooks")
	esperar(t, func() bool { return listas.Load() > antes })

	// Repetir la misma copia, que ahora entra: la franja se va y se abre lo importado.
	importar(http.StatusOK, "import.reviewedReopen")
	esperar(t, func() bool { return !conFranja() && p.activo.ID == "nb9" })

	// Y si al mirarla otra vez se ve que ya no hace falta, se cierra y se acabó.
	importar(http.StatusBadGateway, "")
	esperar(t, conFranja)
	pulsar(w.Content(), "import.reviewedReopen")
	ui.Descartar(w.Canvas())
	esperar(t, func() bool { return !conFranja() })
}
