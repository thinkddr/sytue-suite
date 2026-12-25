// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"errors"
	"log/slog"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// # Lo de Office en la búsqueda de GNOME y de Plasma
//
// La misma búsqueda del Hub, contestada por D-Bus mientras el Hub vive. Con él cerrado lo
// arranca D-Bus sin ventana; si además no hay bandeja donde verlo, se va solo al rato (main.go).

// sinPreguntas es lo que aguanta sin ventana ni bandeja un Hub que solo contesta búsquedas.
const sinPreguntas = 5 * time.Minute

// hallazgos busca en lo último que se leyó de los almacenes. Solo sale lo que tiene su app
// instalada: desde el escritorio no hay dónde decir que falta.
func (p *Portada) hallazgos(consulta string) []escritorio.Hallazgo {
	p.mu.Lock()
	snap := p.snap
	p.mu.Unlock()
	var hs []escritorio.Hallazgo
	for _, e := range snap.Buscar(consulta, MaxResultados) {
		if _, ok := p.instalada(e.Producto); !ok {
			continue
		}
		detalle := e.Detalle
		if m, ok := iconos.ProductoDe(e.Producto); ok {
			detalle = strings.TrimSuffix(m.NombreCorto()+" · "+detalle, " · ")
		}
		hs = append(hs, escritorio.Hallazgo{Titulo: cmpOr(e.Titulo, "—"), Detalle: detalle, URL: e.Enlace()})
	}
	return hs
}

// abrirHallazgo abre en su app uno de los de hallazgos, por su enlace.
func (p *Portada) abrirHallazgo(enlace string) {
	if i, ok := p.instalada(productoDeEnlace(enlace)); ok {
		p.abrirApp(i, enlace)
	}
}

// servirBusqueda ofrece el Hub a la búsqueda del escritorio, sin hacer esperar al arranque
// por el bus. preguntado se llama en cada búsqueda, desde otra rutina.
func servirBusqueda(a fyne.App, p *Portada, mostrar, preguntado func()) {
	leido := time.Now()
	b := escritorio.Busqueda{
		Buscar: func(q string) []escritorio.Hallazgo {
			preguntado()
			// Con el Hub sin mirar nadie relee los almacenes: la próxima tecla ya lo ve.
			if time.Since(leido) > time.Minute {
				leido = time.Now()
				p.Recargar()
			}
			return p.hallazgos(q)
		},
		Abrir: func(enlace string) { fyne.Do(func() { p.abrirHallazgo(enlace) }) },
		Ver: func(q string) {
			fyne.Do(func() {
				mostrar()
				p.buscador.PonerTexto(q)
				p.Buscar(q)
			})
		},
	}
	go func() {
		if err := escritorio.ServirBusqueda(a.Metadata().ID, b); err != nil && !errors.Is(err, escritorio.ErrNoDisponible) {
			slog.Info("hub: sin búsqueda en el escritorio", "error", err)
		}
	}()
}
