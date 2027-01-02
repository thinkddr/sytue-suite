// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/video"
)

// # Cuando el vídeo se corta
//
// En la web, si la red se para, el navegador guarda el sitio, enseña la rueda y sigue en
// cuanto llegan datos. Aquí lo hacemos nosotros: el reproductor, ante un fallo al leer, se
// da por acabado y se va al final, y eso saltaba al vídeo siguiente y olvidaba por dónde se
// iba (hasta el 2026-12-28). Un corte no es el final: se vuelve a pedir desde el último
// instante visto cada `esperaCorte`, y tras `intentosCorte` se dice que no se ha podido.
// Darle a reproducir lo vuelve a intentar.

const (
	esperaCorte   = 3 * time.Second
	intentosCorte = 10
	// ticsQuieto son los medios segundos sin avanzar tras los que se enseña la rueda.
	ticsQuieto = 2
)

// corte es el vídeo cortado y, mientras dura, el Mando de la página: el reproductor dice
// que está al final, y los mandos tienen que decir dónde se va a seguir.
type corte struct {
	*video.Reproductor
	a   *App
	pos time.Duration
	// sonaba es si hay que seguir sonando al volver.
	sonaba bool
	// esperando es que hay un intento pedido, y rendido, que ya no se intenta solo.
	esperando, rendido bool
	intentos           int
}

var _ Mando = (*corte)(nil)

// Posicion es donde se va a seguir.
func (c *corte) Posicion() time.Duration { return c.pos }

// Pausado es si al volver se queda quieto.
func (c *corte) Pausado() bool { return !c.sonaba }

// Alternar decide si al volver suena; rendido, lo intenta otra vez.
func (c *corte) Alternar() {
	c.sonaba = !c.sonaba
	if c.rendido {
		c.otraVez()
		return
	}
	c.a.contarCorte(c)
}

// Buscar cambia dónde se va a seguir y lo intenta ya.
func (c *corte) Buscar(t time.Duration) {
	c.pos = min(max(t, 0), c.Duracion())
	c.otraVez()
}

func (c *corte) otraVez() {
	c.intentos, c.rendido = 0, false
	c.a.reintentar(c)
}

// mandoDe es con qué se maneja ese reproductor: él mismo o, cortado, el corte.
func (a *App) mandoDe(r *video.Reproductor) Mando {
	if c := a.ver.corte; c != nil && c.Reproductor == r {
		return c
	}
	return r
}

// mando es el del vídeo que se ve; nil sin ninguno.
func (a *App) mando() Mando {
	if r := a.deVer(); r != nil {
		return a.mandoDe(r)
	}
	return nil
}

// cortado mira si el reproductor se ha parado por un fallo al leer y, si es así, se ocupa.
// Mientras no vuelva sigue siendo true: lo que diga de sí mismo no es el final del vídeo.
func (a *App) cortado(r *video.Reproductor) bool {
	c := a.ver.corte
	switch {
	case c != nil && c.Reproductor != r:
		return false // el de antes de cambiar de calidad
	case !r.Terminado():
		if c == nil {
			a.ver.va, a.ver.sonando = r.Posicion(), !r.Pausado()
		}
		return c != nil
	case r.Err() == nil:
		return c != nil
	case c == nil:
		c = &corte{Reproductor: r, a: a, pos: a.ver.va, sonaba: a.ver.sonando}
		a.ver.corte = c
		a.conectar(r)
	}
	if c.esperando || c.rendido {
		return true
	}
	if c.intentos >= intentosCorte {
		c.rendido, c.sonaba = true, false
		a.contarCorte(c)
		return true
	}
	a.contarCorte(c)
	c.esperando = true
	gen := a.gen
	a.tras(esperaCorte, func() {
		a.hilo(gen, func() {
			if a.ver.corte == c && c.esperando {
				a.reintentar(c)
			}
		})
	})
	return true
}

// reintentar vuelve a leer desde donde se iba. Si llega un fotograma ha vuelto (volverDelCorte);
// si no, el reproductor lo dirá otra vez y `cortado` pedirá el siguiente intento.
func (a *App) reintentar(c *corte) {
	c.esperando = false
	c.intentos++
	a.contarCorte(c)
	pos := c.pos
	a.lanzar(func() { c.Reproductor.Buscar(pos) })
}

// contarCorte dice en el cuadro cómo va: la rueda si iba a sonar, como la web, o que no se
// ha podido.
func (a *App) contarCorte(c *corte) {
	switch {
	case c.rendido:
		a.avisoDeCarga("player.error")
	case c.sonaba:
		a.avisoDeCarga("player.loading")
	default:
		a.avisoDeCarga("")
	}
	if a.visor != nil {
		a.visor.Rehacer()
	}
}

// volverDelCorte sigue donde se iba: ha llegado un fotograma.
func (a *App) volverDelCorte(r *video.Reproductor) {
	c := a.ver.corte
	if c == nil || c.Reproductor != r || r.Terminado() {
		return
	}
	a.soltarCorte()
	a.conectar(r)
	if c.sonaba {
		r.Reproducir()
	}
}

func (a *App) soltarCorte() {
	a.ver.corte = nil
	a.avisoDeCarga("")
}

// mirarCarga enseña la rueda si el vídeo suena y lleva un segundo sin avanzar (faltan
// datos), y la quita en cuanto se mueve. Es de cada vuelta del reloj de la página.
func (a *App) mirarCarga(m Mando) {
	if a.ver.corte != nil {
		return
	}
	pos := m.Posicion()
	if m.Pausado() || pos != a.ver.tic {
		a.ver.quieto = 0
		a.avisoDeCarga("")
	} else {
		a.ver.quieto++
		if a.ver.quieto == ticsQuieto {
			a.avisoDeCarga("player.loading")
		}
	}
	a.ver.tic = pos
}

// avisoDeCarga pone en el cuadro el aviso de la carga, o quita el que puso. Con el vídeo en
// su ventana el cuadro dice dónde está, y no se toca.
func (a *App) avisoDeCarga(clave string) {
	if clave == a.ver.carga {
		return
	}
	a.ver.carga = clave
	if a.visor == nil || (a.pip != nil && a.pip.id == a.ver.id) {
		return
	}
	switch clave {
	case "":
		a.visor.Aviso("", false)
	case "player.error":
		a.visor.Error(a.v.Traduce(clave))
	default:
		a.visor.Aviso(a.v.Traduce(clave), true)
	}
}
