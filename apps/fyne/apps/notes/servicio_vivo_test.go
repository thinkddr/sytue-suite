// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// servicioVivo es un `servicioFalso` que además se acuerda de las notas: lo que se crea, se
// guarda, se borra y se restaura se lee después, que es lo que hace falta para probar un
// «Deshacer» entero.
type servicioVivo struct {
	servicioFalso
	notas     []map[string]any
	papelera  map[string]map[string]any
	sinCrear  bool // crear falla
	contadora int
}

func (s *servicioVivo) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	crudo, _ := io.ReadAll(r.Body)
	var c map[string]any
	_ = json.Unmarshal(crudo, &c)
	ruta := strings.TrimPrefix(r.URL.Path, "/api/v1")
	s.mu.Lock()
	defer s.mu.Unlock()
	s.vistas = append(s.vistas, peticion{r.Method, ruta, c})
	if resp, ok := s.respuesta[r.Method+" "+ruta]; ok {
		_, _ = io.WriteString(w, resp)
		return
	}
	partes := strings.Split(strings.Trim(ruta, "/"), "/")
	de := func(id string) int {
		return slices.IndexFunc(s.notas, func(n map[string]any) bool { return n["id"] == id })
	}
	responder := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	switch {
	case r.Method == http.MethodGet && len(partes) == 4 && partes[0] == "notebooks" && partes[3] == "page":
		suyas := []map[string]any{}
		for _, n := range s.notas {
			if n["notebook_id"] == partes[1] {
				suyas = append(suyas, n)
			}
		}
		responder(map[string]any{"notes": suyas})
	case r.Method == http.MethodPost && len(partes) == 3 && partes[2] == "notes":
		if s.sinCrear {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		s.contadora++
		c["id"], c["notebook_id"] = fmt.Sprint("nueva", s.contadora), partes[1]
		s.notas = append(s.notas, c)
		responder(c)
	case partes[0] == "notes" && len(partes) == 2 && de(partes[1]) >= 0:
		i := de(partes[1])
		if r.Method == http.MethodDelete {
			if s.papelera == nil {
				s.papelera = map[string]map[string]any{}
			}
			s.papelera[partes[1]] = s.notas[i]
			s.notas = slices.Delete(s.notas, i, i+1)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		n := maps.Clone(s.notas[i])
		maps.Copy(n, c)
		s.notas[i] = n
		responder(n)
	case len(partes) == 3 && partes[2] == "restore" && s.papelera[partes[1]] != nil:
		s.notas = append(s.notas, s.papelera[partes[1]])
		delete(s.papelera, partes[1])
		w.WriteHeader(http.StatusNoContent)
	case len(partes) == 3 && partes[2] == "move" && de(partes[1]) >= 0:
		n := maps.Clone(s.notas[de(partes[1])])
		maps.Copy(n, c)
		s.notas[de(partes[1])] = n
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// contra pone la pantalla a hablar con un servicio que ya tiene esas notas.
func contra(t *testing.T, p *Pantalla, respuestas map[string]string, notas ...api.Note) *servicioVivo {
	t.Helper()
	s := &servicioVivo{}
	s.respuesta = respuestas
	for _, n := range notas {
		b, err := json.Marshal(n)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		s.notas = append(s.notas, m)
	}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	p.svc = api.NewNotes(srv.URL, nil, nil)
	return s
}

// deshacerFuera deshace el último paso fuera del hilo de la interfaz, que es donde lo hace la
// app: las escrituras vuelven a él y, desde él, se esperarían a sí mismas.
func deshacerFuera(t *testing.T, p *Pantalla) {
	t.Helper()
	hecho := make(chan error, 1)
	go func() { _, err := p.hist.Deshacer(); hecho <- err }()
	var err error
	esperar(t, func() bool {
		select {
		case err = <-hecho:
			return true
		default:
			return false
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}

// conVentana es la pantalla ya pintada en una ventana de ese tamaño, contra un servicio vivo.
func conVentana(t *testing.T, ancho, alto float32, respuestas map[string]string, notas ...api.Note) (*Pantalla, *servicioVivo, fyne.Window) {
	t.Helper()
	p, _ := pantallaConServicio(t, nil, notas...)
	vivo := contra(t, p, respuestas, notas...)
	p.activo.Vista, p.cuadernos[0].Vista = Lista, Lista
	p.cuadernoLeido = "c1"
	w := fyne.CurrentApp().NewWindow("")
	w.SetPadded(false)
	w.Resize(fyne.NewSize(ancho, alto))
	p.win = w
	w.SetContent(p.Objeto())
	w.Resize(fyne.NewSize(ancho, alto))
	t.Cleanup(w.Close)
	p.Repintar()
	return p, vivo, w
}
