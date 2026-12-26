// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"sync"
	"time"
)

// Medio es lo que suena, para los mandos de reproducción del sistema: el centro de control
// y las teclas en macOS, SMTC en Windows y MPRIS en Linux.
type Medio struct {
	Titulo, Autor      string
	Duracion, Posicion time.Duration
	// Velocidad es 1 a paso normal: con ella el sistema mueve la barra él solo.
	Velocidad float64
	Pausado   bool
	// EnDirecto no tiene duración ni se puede buscar en él.
	EnDirecto bool
}

// MandosDeMedio es lo que el sistema puede pedir. Se llaman en su propia rutina. Uno a nil
// no se ofrece. Traer enseña la ventana.
type MandosDeMedio struct {
	Alternar, Reproducir, Pausar, Traer func()
	Buscar                              func(time.Duration)
}

// Medios es lo que una app tiene puesto en los mandos del sistema. Vale a nil: quien no
// ha podido abrirlos llama igual y no pasa nada.
type Medios struct {
	mu     sync.Mutex
	so     mediosDelSistema // nil cuando ya se ha cerrado
	actual Medio
}

// mediosDelSistema es lo que pone cada sistema.
type mediosDelSistema interface {
	poner(Medio)
	cerrar()
}

// AbrirMedios ocupa los mandos de reproducción del sistema para la app `id`, que se llama
// `nombre`. No enseña nada hasta el primer [Medios.Poner].
func AbrirMedios(id, nombre string, m MandosDeMedio) (*Medios, error) {
	s := &Medios{}
	so, err := abrirMedios(id, nombre, s.vigilados(m))
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.so = so
	s.mu.Unlock()
	return s, nil
}

// vigilados son los mandos con lo que se decide igual en todos: en un directo no se busca,
// y en lo demás no se sale de la duración.
func (s *Medios) vigilados(m MandosDeMedio) MandosDeMedio {
	if buscar := m.Buscar; buscar != nil {
		m.Buscar = func(d time.Duration) {
			s.mu.Lock()
			a := s.actual
			s.mu.Unlock()
			if a.EnDirecto {
				return
			}
			d = max(d, 0)
			if a.Duracion > 0 {
				d = min(d, a.Duracion)
			}
			buscar(d)
		}
	}
	return m
}

// Poner enseña lo que suena. Se llama al empezar, pausar, buscar o cambiar la velocidad, y
// no en cada fotograma: entre medias la posición la cuenta el sistema.
func (s *Medios) Poner(m Medio) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.so == nil || s.actual == m {
		return
	}
	s.actual = m
	s.so.poner(m)
}

// Cerrar suelta los mandos. Se puede llamar más de una vez.
func (s *Medios) Cerrar() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.so != nil {
		s.so.cerrar()
		s.so = nil
	}
}
