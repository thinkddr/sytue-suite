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

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Cerrar la ventana y volver a la portada guardan lo último, y el título. Lo que falla no se da por
// guardado: ni al renombrar después, ni al volver.
func TestDiaposNoPierdeLoUltimoAlSalir(t *testing.T) {
	var guardados, titulos []string
	fallo := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		cuerpo, _ := io.ReadAll(r.Body)
		switch {
		case r.Method == http.MethodPatch:
			titulos = append(titulos, string(cuerpo))
			w.WriteHeader(http.StatusNoContent)
		case r.Method != http.MethodGet && fallo != 0:
			w.WriteHeader(fallo)
		case r.Method != http.MethodGet:
			guardados = append(guardados, string(cuerpo))
			_, _ = w.Write([]byte(`{"seq":2}`))
		case strings.HasSuffix(r.URL.Path, "/state"):
			_, _ = w.Write([]byte(`{"seq":1,"state":{"lamport":1,"registers":{"doc:slides":` +
				`{"value":"{\"slides\":[{\"id\":\"s\",\"boxes\":[]}]}","dot":{"a":"x","c":1},"lamport":1}}}}`))
		default:
			_, _ = w.Write([]byte(`{"document":{"id":"d1","kind":"presentation","title":"Plan"},"role":"editor"}`))
		}
	}))
	defer srv.Close()
	a := NuevaApp(traductor(t), "es", api.NewDocs(srv.URL, nil, srv.Client()), api.NewSlides(srv.URL, nil, srv.Client()))
	a.lanzar = func(f func()) { f() }
	cerradas := 0
	cerrar := func() bool {
		ya := a.AntesDeCerrar(func() { cerradas++ })
		fyne.DoAndWait(func() {})
		return ya
	}
	a.AbrirID("d1", "Plan")
	if !cerrar() {
		t.Error("sin cambios no hay nada que esperar")
	}
	a.Editor().NuevaForma("rect")
	a.Contexto().AlRenombrar("Plan B")
	if cerrar() || cerradas != 1 || len(guardados) != 1 || len(titulos) != 1 || !cerrar() {
		t.Fatalf("cerradas %d, guardados %v, títulos %v", cerradas, guardados, titulos)
	}
	fallo = http.StatusBadGateway
	a.Editor().NuevaForma("ellipse")
	if cerrar() || cerradas != 1 || a.Contexto().Guardado != editor.FalloAlGuardar || !cerrar() {
		t.Errorf("sin servicio: cerradas %d, chip %v", cerradas, a.Contexto().Guardado)
	}
	a.Contexto().AlRenombrar("Plan C")
	_ = a.abierta.tit.Volcar()
	fyne.DoAndWait(func() {})
	if a.Contexto().Guardado == editor.Limpio {
		t.Error("renombrar da por guardado lo que no se ha podido guardar")
	}
	fallo = 0
	a.Contexto().AlRenombrar("Plan D")
	a.Volver()
	if len(guardados) != 2 || !strings.Contains(guardados[1], "ellipse") || len(titulos) != 3 {
		t.Errorf("al volver: %d guardados, títulos %v", len(guardados), titulos)
	}
}
