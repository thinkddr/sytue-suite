// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ventana

import (
	"errors"
	"math"
	"sync"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// ritmoProgreso es cada cuánto se pinta en el icono, como mucho: una subida avisa en cada
// paquete de red, y cada pintada es una vuelta al sistema.
const ritmoProgreso = 250 * time.Millisecond

// Progreso enseña en el icono de la app cuánto lleva el trabajo `clave`, de 0 a 1; negativo
// dice que ha terminado, bien o mal. Con varios a la vez se enseña la media, y al acabar el
// último el icono se queda limpio. Se puede llamar desde cualquier rutina y no espera.
func Progreso(clave string, fraccion float64) { losProgresos.poner(clave, fraccion) }

var losProgresos = progresos{enviar: func(f float64) error {
	a := fyne.CurrentApp()
	if a == nil {
		return escritorio.ErrNoDisponible
	}
	return escritorio.Progreso(a.Metadata().ID, f)
}}

type progresos struct {
	// enviar es la puerta al sistema, para que una prueba la sustituya.
	enviar func(float64) error

	mu       sync.Mutex
	trabajos map[string]float64
	pintando bool
	// sinIcono: este sistema no enseña progreso, y no se vuelve a intentar.
	sinIcono bool
}

func (p *progresos) poner(clave string, f float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if f < 0 || math.IsNaN(f) {
		delete(p.trabajos, clave)
		return
	}
	if p.sinIcono {
		return
	}
	if p.trabajos == nil {
		p.trabajos = map[string]float64{}
	}
	p.trabajos[clave] = min(f, 1)
	if !p.pintando {
		p.pintando = true
		go p.pintar()
	}
}

// pintar vive mientras quede algún trabajo. Es una sola rutina para que lo último que llegue
// al icono sea siempre «nada».
func (p *progresos) pintar() {
	enIcono := -1.0
	for {
		p.mu.Lock()
		media := p.media()
		if p.sinIcono || (media < 0 && enIcono < 0) {
			p.pintando = false
			p.mu.Unlock()
			return
		}
		p.mu.Unlock()
		if media != enIcono {
			enIcono = media
			if errors.Is(p.enviar(media), escritorio.ErrNoDisponible) {
				p.mu.Lock()
				p.sinIcono = true
				p.mu.Unlock()
				continue
			}
		}
		if media >= 0 {
			time.Sleep(ritmoProgreso)
		}
	}
}

// media es la de los trabajos en marcha, o -1 si no hay ninguno.
func (p *progresos) media() float64 {
	if len(p.trabajos) == 0 {
		return -1
	}
	suma := 0.0
	for _, f := range p.trabajos {
		suma += f
	}
	return suma / float64(len(p.trabajos))
}
