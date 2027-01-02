// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestDocActividadTextoComoLaWeb(t *testing.T) {
	casos := []struct {
		a    DocActividad
		quep string
	}{
		{DocActividad{AuthorSub: "user-ada-123456", Count: 3, Paths: []string{"sheets/h1/cells/B2", "sheets/h1/cells/B3"}}, "B2, B3"},
		{DocActividad{AuthorSub: "u", Count: 1, Paths: []string{"slides/s1/boxes/b1/html"}}, "boxes·html"},
		{DocActividad{Kind: "set", Key: "doc:sheet", Count: 1, Paths: []string{"sheets/h1/freeze"}}, "freeze"},
		{DocActividad{Kind: "set", Key: "doc:sheet", Count: 2}, "doc:sheet"},
		{DocActividad{Kind: "insert", Count: 5}, "insert"},
		{DocActividad{Paths: []string{"a", "b", "c", "d"}}, "a, b, c, …"},
	}
	for _, c := range casos {
		if got := c.a.QueToco(); got != c.quep {
			t.Errorf("QueToco(%+v) = %q, quiero %q", c.a, got, c.quep)
		}
	}
}

// TestDocsActividad: la primera página va sin `before_seq`, la de detrás con el que dio la
// anterior, y un fallo no pasa por «sin actividad».
func TestDocsActividad(t *testing.T) {
	var pedidas []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/documents/d1/audit" {
			t.Errorf("petición inesperada: %s", r.URL.Path)
		}
		pedidas = append(pedidas, r.URL.RawQuery)
		switch r.URL.Query().Get("before_seq") {
		case "":
			_, _ = io.WriteString(w, `{"entries":[{"seq_desde":4,"seq_hasta":6,"author_sub":"u-ada","kind":"set","key":"doc:sheet","count":3,"at":"2026-10-03T10:00:00Z","paths":["sheets/h1/cells/A1"]}],"next_before_seq":4}`)
		case "4":
			_, _ = io.WriteString(w, `{"entries":[]}`)
		default:
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	defer srv.Close()
	d := NewDocs(srv.URL, nil, nil)
	pag, err := d.Actividad(context.Background(), "d1", 0)
	if err != nil || len(pag.Entradas) != 1 || pag.Entradas[0].Count != 3 || pag.Entradas[0].QueToco() != "A1" || pag.Siguiente != 4 {
		t.Fatalf("la primera página = %+v, %v", pag, err)
	}
	if pag, err = d.Actividad(context.Background(), "d1", pag.Siguiente); err != nil || len(pag.Entradas) != 0 || pag.Siguiente != 0 {
		t.Fatalf("la última página = %+v, %v", pag, err)
	}
	if want := []string{"limit=100", "before_seq=4&limit=100"}; !slices.Equal(pedidas, want) {
		t.Errorf("se pidió %q, quiero %q", pedidas, want)
	}
	if _, err = d.Actividad(context.Background(), "d1", 9); err == nil {
		t.Error("un 403 pasa por una página vacía")
	}
}

// TestLosAutoresLlevanSuNombre: cada persona se pregunta una vez, sale por su nombre o su
// correo, y la que el directorio no conoce, por el principio de su `sub`.
func TestLosAutoresLlevanSuNombre(t *testing.T) {
	var veces atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		veces.Add(1)
		cuerpo, _ := io.ReadAll(r.Body)
		switch {
		case strings.Contains(string(cuerpo), "u-ada"):
			_, _ = io.WriteString(w, `{"user_id":"u-ada","email":"ada@acme.eu","name":"Ada Lovelace"}`)
		case strings.Contains(string(cuerpo), "u-alan"):
			_, _ = io.WriteString(w, `{"user_id":"u-alan","email":"alan@acme.eu"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	autores := Autores([]DocActividad{{AuthorSub: "u-ada"}, {AuthorSub: "u-alan"}, {AuthorSub: "u-ada"}, {AuthorSub: "u-desconocida"}})
	if want := []string{"u-ada", "u-alan", "u-desconocida"}; !slices.Equal(autores, want) {
		t.Fatalf("autores = %q, quiero %q", autores, want)
	}
	nombres := NewDirectorio(srv.URL, nil, srv.Client()).Nombres(context.Background(), autores)
	for sub, want := range map[string]string{"u-ada": "Ada Lovelace", "u-alan": "alan@acme.eu", "u-desconocida": "u-descon"} {
		if got := AutorActividad(sub, nombres); got != want {
			t.Errorf("AutorActividad(%q) = %q, quiero %q", sub, got, want)
		}
	}
	if n := veces.Load(); n != 3 {
		t.Errorf("se preguntó %d veces por 3 personas", n)
	}
}
