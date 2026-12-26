// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"context"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// # Lo de la app en la búsqueda del escritorio
//
// La búsqueda de GNOME y la de Plasma (KRunner) preguntan a la app por D-Bus mientras la
// persona escribe. Solo Sytue Office, cuyo Hub lee los almacenes de este equipo: en la suite
// conectada los títulos van cifrados, y contestar sería llevar cada tecla a los servicios.

// Hallazgo es una cosa de la app que casa con lo que se busca. URL es el enlace propio que la
// abre, y también su identificador ante el escritorio.
type Hallazgo struct{ Titulo, Detalle, URL string }

// Busqueda es lo que la app pone detrás de [ServirBusqueda].
type Busqueda struct {
	// Buscar corre en su propia rutina, y de una en una.
	Buscar func(consulta string) []Hallazgo
	// Abrir abre uno de los hallazgos que devolvió Buscar, por su URL, y Ver enseña la app
	// buscando eso. Corren en la rutina de D-Bus.
	Abrir, Ver func(string)
}

// ServirBusqueda ofrece la app `id` a la búsqueda del escritorio mientras el proceso viva, y
// deja que D-Bus la arranque en la bandeja para contestar. [ErrNoDisponible] fuera de Linux.
func ServirBusqueda(id string, b Busqueda) error {
	if id == "" || b.Buscar == nil || b.Abrir == nil {
		return ErrNoDisponible
	}
	return servirBusqueda(id, nuevoBuscador(b))
}

const (
	// plazoBusqueda es lo que se hace esperar al escritorio: después, la persona ya ha
	// seguido escribiendo.
	plazoBusqueda = 200 * time.Millisecond
	minConsulta   = 2
	maxHallazgos  = 10
	// maxDados acota lo que se recuerda de lo ya contestado.
	maxDados = 500
)

// buscador es lo que tienen en común GNOME y KRunner.
type buscador struct {
	Busqueda
	// turno deja buscar de una en una.
	turno chan struct{}

	mu    sync.Mutex
	dados map[string]Hallazgo
}

func nuevoBuscador(b Busqueda) *buscador {
	return &buscador{Busqueda: b, turno: make(chan struct{}, 1), dados: map[string]Hallazgo{}}
}

// hallar busca y contesta a tiempo: con una letra, o si se pasa del plazo, nada.
func (b *buscador) hallar(consulta string) []Hallazgo {
	consulta = strings.Join(strings.Fields(consulta), " ")
	if utf8.RuneCountInString(consulta) < minConsulta {
		return nil
	}
	ctx, parar := context.WithTimeout(context.Background(), plazoBusqueda)
	defer parar()
	hecho := make(chan []Hallazgo, 1) // con sitio: la que llega tarde no espera a nadie
	go func() {
		select {
		case b.turno <- struct{}{}:
			defer func() { <-b.turno }()
			hecho <- b.Buscar(consulta)
		case <-ctx.Done(): // la que esperó de más ya no la quiere nadie
		}
	}()
	select {
	case hs := <-hecho:
		hs = hs[:min(len(hs), maxHallazgos)]
		b.apuntar(hs)
		return hs
	case <-ctx.Done():
		return nil
	}
}

func (b *buscador) apuntar(hs []Hallazgo) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.dados) > maxDados {
		clear(b.dados)
	}
	for _, h := range hs {
		b.dados[h.URL] = h
	}
}

// dado es el hallazgo con ese identificador, si se ha contestado con él: cualquier programa
// de la sesión puede pedir por D-Bus que se abra algo, y solo se abre lo que se ha ofrecido.
func (b *buscador) dado(id string) (Hallazgo, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	h, ok := b.dados[id]
	return h, ok
}

func (b *buscador) abrir(id string) {
	if h, ok := b.dado(id); ok {
		b.Abrir(h.URL)
	}
}
