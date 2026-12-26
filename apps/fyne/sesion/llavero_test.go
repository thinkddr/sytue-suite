// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"sync"
	_ "unsafe" // por go:linkname

	"github.com/zalando/go-keyring"
)

// llaveroDePrueba es el llavero en memoria de estas pruebas. El de `keyring.MockInit` es un
// mapa sin cerrojo, y aquí lo tocan a la vez la prueba y lo que arranca la suite (el vigilante,
// el despertar), como en un equipo tocan el del sistema las quince apps.
//
// VISTO EN ROJO (v4.2.2, ci-desktop): con el de MockInit, el detector de carreras paró
// TestLanzadaBloqueadaRefrescaAlDesbloquear, que migra la sesión mientras el vigilante la lee.
type llaveroDePrueba struct {
	mu    sync.Mutex
	hay   map[[2]string]string
	fallo error
}

var llavero = &llaveroDePrueba{}

// go-keyring no deja poner uno propio. Se pone una vez, antes de cualquier prueba, y no se
// cambia: lo que cambia es lo que contesta.
//
//go:linkname proveedor github.com/zalando/go-keyring.provider
var proveedor keyring.Keyring

func init() { proveedor = llavero }

// empezar lo deja vacío, y contestando siempre `fallo` si no es nil.
func (l *llaveroDePrueba) empezar(fallo error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.hay, l.fallo = map[[2]string]string{}, fallo
}

func (l *llaveroDePrueba) Set(servicio, cuenta, secreto string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.fallo != nil {
		return l.fallo
	}
	if l.hay == nil {
		l.hay = map[[2]string]string{}
	}
	l.hay[[2]string{servicio, cuenta}] = secreto
	return nil
}

func (l *llaveroDePrueba) Get(servicio, cuenta string) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.fallo != nil {
		return "", l.fallo
	}
	if s, ok := l.hay[[2]string{servicio, cuenta}]; ok {
		return s, nil
	}
	return "", keyring.ErrNotFound
}

func (l *llaveroDePrueba) Delete(servicio, cuenta string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.fallo != nil {
		return l.fallo
	}
	k := [2]string{servicio, cuenta}
	if _, ok := l.hay[k]; !ok {
		return keyring.ErrNotFound
	}
	delete(l.hay, k)
	return nil
}

func (l *llaveroDePrueba) DeleteAll(servicio string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.fallo != nil {
		return l.fallo
	}
	for k := range l.hay {
		if k[0] == servicio {
			delete(l.hay, k)
		}
	}
	return nil
}
