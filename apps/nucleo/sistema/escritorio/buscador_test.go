// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// Con una letra no se busca, y lo demás llega sin los espacios de más y con su tope.
//
// VISTO EN ROJO (24-12-2026) contando bytes y no letras («ñ» eran dos).
func TestQueSeBuscaDesdeElEscritorio(t *testing.T) {
	var pedidas []string
	b := nuevoBuscador(Busqueda{Buscar: func(q string) []Hallazgo {
		pedidas = append(pedidas, q)
		return make([]Hallazgo, 30)
	}})
	for _, q := range []string{"", " ", "ñ", " a ", "a b", "  acta   de  junio "} {
		b.hallar(q)
	}
	if !slices.Equal(pedidas, []string{"a b", "acta de junio"}) {
		t.Errorf("se ha buscado %q", pedidas)
	}
	if n := len(b.hallar("acta")); n != maxHallazgos {
		t.Errorf("salen %d", n)
	}
}

// La búsqueda del escritorio no espera a la app, y las que se quedaron en la cola no se hacen.
//
// VISTO EN ROJO (24-12-2026) sin turno: se hacían las tres a la vez.
func TestUnaBusquedaLentaNoSeEspera(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var hechas []string
		b := nuevoBuscador(Busqueda{Buscar: func(q string) []Hallazgo {
			mu.Lock()
			hechas = append(hechas, q)
			mu.Unlock()
			time.Sleep(time.Second)
			return []Hallazgo{{Titulo: q}}
		}})
		inicio := time.Now()
		for _, q := range []string{"ac", "act", "acta"} {
			if hs := b.hallar(q); len(hs) != 0 {
				t.Errorf("%q contesta tarde %v", q, hs)
			}
		}
		if d := time.Since(inicio); d > 3*plazoBusqueda {
			t.Errorf("el escritorio ha esperado %v", d)
		}
		time.Sleep(5 * time.Second)
		synctest.Wait()
		mu.Lock()
		got := slices.Clone(hechas)
		mu.Unlock()
		if !slices.Equal(got, []string{"ac"}) {
			t.Errorf("se han hecho %q", got)
		}
	})
}

// Solo se abre lo que se ha ofrecido: cualquier programa puede pedirlo por el bus.
//
// VISTO EN ROJO (24-12-2026) abriendo el identificador sin mirar si se había dado.
func TestSoloSeAbreLoOfrecido(t *testing.T) {
	var abiertas []string
	b := nuevoBuscador(Busqueda{
		Buscar: func(string) []Hallazgo {
			return []Hallazgo{{Titulo: "Acta", URL: "sytueoffice-docs:/abrir?id=1"}}
		},
		Abrir: func(u string) { abiertas = append(abiertas, u) },
	})
	b.abrir("sytueoffice-docs:/abrir?id=1")
	b.hallar("acta")
	b.abrir("sytueoffice-docs:/abrir?local=file:///etc/passwd")
	b.abrir("sytueoffice-docs:/abrir?id=1")
	if !slices.Equal(abiertas, []string{"sytueoffice-docs:/abrir?id=1"}) {
		t.Errorf("se ha abierto %q", abiertas)
	}
	if err := ServirBusqueda("", Busqueda{}); !errors.Is(err, ErrNoDisponible) {
		t.Errorf("sin nada que servir: %v", err)
	}
}
