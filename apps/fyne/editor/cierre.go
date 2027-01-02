// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"errors"
	"net/http"
	"slices"
	"sync"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lo que se escribe no se pierde por salir: al volver a la portada, al cambiar de documento y al
// cerrar la ventana. Es lo mismo para Docus, Calcus y Diapos; cada app pone cómo se guarda lo suyo.

// PorGuardar es un documento que puede tener algo sin guardar, su título incluido.
type PorGuardar interface {
	// ID es el del documento.
	ID() string
	// Debe es 0 con todo guardado; si no, un número que cambia con cada cambio nuevo. En el
	// hilo de la interfaz.
	Debe() uint64
	// Volcar guarda lo que falte y espera a que acabe. Fuera del hilo de la interfaz.
	Volcar() error
}

// Cierre recuerda los documentos con algo sin guardar, también los que ya no están delante.
type Cierre struct {
	// Lanzar corre una petición fuera del hilo de la interfaz.
	Lanzar func(func())
	// Avisar dice que no se ha podido guardar y que cerrar otra vez cierra de verdad.
	Avisar func(titulo, texto string)
	Idioma i18n.Locale

	docs     []PorGuardar
	cerrando bool
	fallado  uint64
}

// Vigilar apunta un documento recién abierto y suelta los que ya no deben nada.
func (c *Cierre) Vigilar(d PorGuardar) {
	c.docs = append(slices.DeleteFunc(c.docs, func(x PorGuardar) bool { return x == d || x.Debe() == 0 }), d)
}

// Soltar guarda lo que le falte a un documento que deja de estar delante.
func (c *Cierre) Soltar(d PorGuardar) {
	if d.Debe() > 0 {
		c.Lanzar(func() { _ = d.Volcar() })
	}
}

// Anterior guarda lo que falte de otra apertura del documento que se va a leer: leerlo antes daría
// lo de antes de sus últimos cambios. Se pide en el hilo de la interfaz y se llama fuera.
func (c *Cierre) Anterior(d PorGuardar) func() {
	var otros []PorGuardar
	for _, x := range c.docs {
		if x != d && x.ID() == d.ID() && x.Debe() > 0 {
			otros = append(otros, x)
		}
	}
	return func() {
		for _, x := range otros {
			_ = x.Volcar()
		}
	}
}

func (c *Cierre) debe() (n uint64) {
	for _, d := range c.docs {
		n += d.Debe()
	}
	return n
}

// Antes guarda lo que falte antes de cerrar la ventana y dice si ya se puede
// (conjunto.Montada.AntesDeCerrar). Con false se queda abierta y, al terminar, `seguir` repite el
// gesto. Si algo no se ha podido guardar lo dice, y cerrar otra vez sin más cambios cierra.
func (c *Cierre) Antes(seguir func()) bool {
	if c.cerrando {
		return false
	}
	if debe := c.debe(); debe == 0 || debe == c.fallado {
		return true
	}
	docs := slices.DeleteFunc(slices.Clone(c.docs), func(d PorGuardar) bool { return d.Debe() == 0 })
	c.cerrando = true
	c.Lanzar(func() {
		var err error
		for _, d := range docs {
			err = errors.Join(err, d.Volcar())
		}
		fyne.Do(func() {
			c.cerrando = false
			if err == nil {
				if seguir != nil {
					seguir()
				}
				return
			}
			c.fallado = c.debe()
			if c.Avisar != nil {
				c.Avisar(textosCierre.En(c.Idioma, "titulo"), textosCierre.En(c.Idioma, "texto"))
			}
		})
	})
	return false
}

// Reintentable dice si el fallo de un guardado puede ser pasajero —la red, un 5xx—: un 4xx (el
// papel de quien escribe ha cambiado, el documento ya no está) o que otra persona haya guardado
// contestaría lo mismo.
func Reintentable(err error) bool {
	var e *api.Error
	return !errors.Is(err, api.ErrDocConflicto) && (!errors.As(err, &e) || e.Status >= http.StatusInternalServerError)
}

// RechazoProteccion es el código del 403 con el que el servidor rechaza un cambio por la
// protección del documento («protected» o «protection_password»), o "" si no es eso.
func RechazoProteccion(err error) string {
	var e *api.Error
	if !errors.As(err, &e) || e.Status != http.StatusForbidden {
		return ""
	}
	if c := e.Code(); c == "protected" || c == "protection_password" {
		return c
	}
	return ""
}

// PausaTitulo es el RENAME_MS de `useDocument.ts`: el título se manda 800 ms después de la última
// tecla, no en cada una.
const PausaTitulo = 800 * time.Millisecond

// Renombrado manda el título de un documento cuando deja de cambiar.
type Renombrado struct {
	// Mandar lo guarda, fuera del hilo de la interfaz, y cuenta cómo ha ido.
	Mandar func(titulo string) error

	mu                sync.Mutex
	reloj             *time.Timer
	titulo            string
	cambios, mandados uint64
	// enVuelo serializa las peticiones: dos a la vez podrían llegar al revés.
	enVuelo sync.Mutex
}

// Cambio apunta el título nuevo y rearma el reloj.
func (r *Renombrado) Cambio(titulo string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.titulo = titulo
	r.cambios++
	if r.reloj != nil {
		r.reloj.Stop()
	}
	r.reloj = time.AfterFunc(PausaTitulo, func() { _ = r.Volcar() })
}

// Debe es como [PorGuardar.Debe], del título.
func (r *Renombrado) Debe() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cambios == r.mandados {
		return 0
	}
	return r.cambios
}

// Volcar lo manda ya, si falta. Uno que falla sigue pendiente: se vuelve a mandar al salir.
func (r *Renombrado) Volcar() error {
	r.enVuelo.Lock()
	defer r.enVuelo.Unlock()
	r.mu.Lock()
	if r.reloj != nil {
		r.reloj.Stop()
	}
	titulo, n, falta := r.titulo, r.cambios, r.cambios != r.mandados
	r.mu.Unlock()
	if !falta {
		return nil
	}
	if err := r.Mandar(titulo); err != nil {
		return err
	}
	r.mu.Lock()
	r.mandados = n
	r.mu.Unlock()
	return nil
}
