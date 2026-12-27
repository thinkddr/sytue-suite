// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestCerrarEsperaALaNotaQueSeCrea: escribir una línea, pulsar Intro y cerrar la ventana antes de
// que el servicio conteste no la pierde: cerrar la espera, como a un cambio de una que ya estaba.
//
// VISTO EN ROJO: para el cierre no quedaba nada en camino, y la app se iba con la petición a medias.
func TestCerrarEsperaALaNotaQueSeCrea(t *testing.T) {
	test.NewTempApp(t)
	llega, contesta := make(chan struct{}), make(chan struct{})
	contestar := sync.OnceFunc(func() { close(contesta) })
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			close(llega)
			<-contesta
		}
		_, _ = io.WriteString(w, `{"id":"n9","notebook_id":"c1","kind":"text"}`)
	}))
	t.Cleanup(func() { contestar(); srv.Close() })
	p, _ := pantallaConServicio(t, nil)
	p.svc = api.NewNotes(srv.URL, nil, nil)
	cierre := porCerrar{p}
	p.lanzar(func() error { return p.crear(api.NoteInput{Kind: "text", Title: "Leche"}) })
	esperar(t, func() bool { return !abierto(llega) })
	if cierre.Debe() == 0 {
		t.Error("con la nota sin crear, el cierre no debe nada")
	}
	hecho := make(chan struct{})
	var err error
	go func() {
		err = cierre.Volcar()
		close(hecho)
	}()
	for fin := time.Now().Add(150 * time.Millisecond); time.Now().Before(fin); {
		fyne.DoAndWait(func() {}) // la interfaz sigue viva mientras se espera
		if !abierto(hecho) {
			t.Fatalf("cierra sin esperarla (%v)", err)
		}
	}
	contestar()
	esperarDurante(t, esperaConDiario/2, func() bool { return !abierto(hecho) }) // no por agotar la espera
	if err != nil {
		t.Error(err)
	}
	if ids(p.notas) != "n9" {
		t.Errorf("notas: %q", ids(p.notas))
	}
}
