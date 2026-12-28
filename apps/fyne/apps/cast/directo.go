// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// En la web: apps/frontend/apps/cast/src/components/LivePlayer.tsx

package cast

import (
	"errors"
	"image"
	"net/http"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Ver un directo: la sala de LiveKit con el token de solo suscripción, la imagen de quien
// emite y volver a entrar si se cae la conexión.

// estadoDirecto es cómo va el directo que se mira; de él sale el aviso sobre el cuadro.
type estadoDirecto uint8

const (
	directoSinEntrar estadoDirecto = iota
	directoConectando
	directoEsperando
	directoViendo
	directoReconectando
	directoFallo
)

// esperaDirecto es lo que se tarda en volver a entrar (el REINTENTO_MS de la web).
const esperaDirecto = 4 * time.Second

// reconectable es la sala que sabe decir que está recuperando la conexión, como
// *llamada.Llamada.
type reconectable interface{ Reconectando() bool }

// silenciable es la sala a la que se le puede cambiar el altavoz sin salir de ella.
type silenciable interface {
	CambiarAudio(d llamada.Dispositivo) error
}

// ponerDirecto cambia el estado y su aviso. Los avisos de la sala llegan varias veces por
// segundo: sin cambio no se toca nada.
func (a *App) ponerDirecto(e estadoDirecto) {
	if a.visor == nil || a.ver.directo == e {
		return
	}
	a.ver.directo = e
	clave := ""
	switch e {
	case directoConectando:
		clave = "live.connecting"
	case directoEsperando:
		clave = "live.waiting"
	case directoReconectando:
		clave = "live.reconnecting"
	case directoFallo:
		a.visor.Error(a.v.Traduce("live.error"))
		return
	case directoSinEntrar, directoViendo:
		a.visor.Aviso("", false)
		return
	}
	a.visor.Aviso(a.v.Traduce(clave), true)
}

// verDirecto entra en la sala de LiveKit con el token de solo suscripción y pinta la
// pista de vídeo del emisor.
func (a *App) verDirecto() {
	x := a.visor
	x.Directo = true
	x.Viendo, x.SinSonido = a.ver.viendo, a.ver.sinSonido
	x.Rehacer()
	conn := a.ver.play.Live
	if a.Conectar == nil || conn == nil {
		a.ponerDirecto(directoFallo)
		return
	}
	a.ponerDirecto(directoConectando)
	a.entrarEnDirecto(*conn)
}

func (a *App) entrarEnDirecto(conn api.CastLiveConn) {
	gen, audio := a.gen, a.Audio
	if a.ver.sinSonido {
		audio = nil
	}
	a.lanzar(func() {
		sala := &salaCompartida{}
		pintar := func() { a.hilo(gen, func() { a.pintarDirecto(sala.leer()) }) }
		s, err := a.Conectar(conn.ServerURL, conn.Token, llamada.Opciones{
			Audio: audio, AlFotograma: pintar, AlCambiar: pintar,
			AlSalir: func(string) { a.hilo(gen, func() { a.caidoDirecto(sala) }) },
		})
		sala.poner(s)
		a.enLaInterfaz(func() {
			if gen != a.gen || a.movil.directoEnPausa != "" || sala.caida {
				// Se salió de la página mientras se conectaba: nadie la va a colgar.
				if err == nil {
					go s.Colgar()
				}
				return
			}
			if err != nil {
				a.ponerDirecto(directoFallo)
				return
			}
			a.sala = s
			a.pintarDirecto(s)
			a.actualizarEncendido()
		})
	})
}

// pintarDirecto pone lo último de quien emite, o por qué no se ve nada.
func (a *App) pintarDirecto(s Sala) {
	if s == nil || s != a.sala {
		return // todavía entrando, o de una sala que ya no es
	}
	if r, ok := s.(reconectable); ok && r.Reconectando() {
		a.ponerDirecto(directoReconectando)
		return
	}
	img := imagenDelEmisor(s)
	if img == nil {
		a.ponerDirecto(directoEsperando)
		return
	}
	a.ponerDirecto(directoViendo)
	a.visor.Imagen(img)
}

// caidoDirecto es que la sala se ha cerrado sin colgar nadie: o el directo ha terminado, o
// se ha perdido la conexión. Lo dice el servicio, no la sala: dar por terminado un directo
// que sigue es perderlo por un corte de la red.
func (a *App) caidoDirecto(s *salaCompartida) {
	if s.caida {
		return
	}
	s.caida = true
	a.sala = nil
	a.ponerDirecto(directoReconectando)
	a.volverAlDirecto(false)
}

// volverAlDirecto pregunta cómo va el directo y, con `entrar`, vuelve con un token nuevo:
// el anterior pudo caducar. La primera pregunta es en el acto, para decir enseguida que ha
// terminado; entrar, al cabo de esperaDirecto, y así mientras no haya red.
func (a *App) volverAlDirecto(entrar bool) {
	if a.cli == nil || a.movil.directoEnPausa != "" {
		return // en el teléfono, al fondo: ya volverá a entrar AlVolver
	}
	gen, id := a.gen, a.ver.id
	pedir, conectar := a.ficha(id), a.cli.PublicPlay
	if a.dentro() {
		conectar = a.cli.Play
	}
	a.lanzar(func() {
		c, fin := ctx()
		defer fin()
		var play api.CastPlay
		vid, err := pedir(c)
		if err == nil && entrar && vid.EnDirecto() {
			play, err = conectar(c, id)
		}
		a.hilo(gen, func() {
			switch {
			case err == nil && !vid.EnDirecto():
				a.llegaFicha(vid)
			case !entrar || pasajero(err):
				a.tras(esperaDirecto, func() { a.hilo(gen, func() { a.volverAlDirecto(true) }) })
			case err != nil || play.Live == nil:
				a.ponerDirecto(directoFallo)
			default:
				a.entrarEnDirecto(*play.Live)
			}
		})
	})
}

// pasajero dice si un fallo se arregla esperando: sin red, o el servicio que no puede ahora.
func pasajero(err error) bool {
	var e *api.Error
	if errors.As(err, &e) {
		return e.Status >= http.StatusInternalServerError
	}
	return err != nil && estadoDeFallo(err) == SinConexion
}

// silenciarDirecto quita o devuelve el sonido del directo: la sala se queda sin altavoz.
func (a *App) silenciarDirecto() {
	a.ver.sinSonido = !a.ver.sinSonido
	a.visor.SinSonido = a.ver.sinSonido
	s, ok := a.sala.(silenciable)
	if !ok {
		return // sin entrar todavía: entrará ya como se ha pedido
	}
	audio := a.Audio
	if a.ver.sinSonido {
		audio = nil
	}
	a.lanzar(func() { _ = s.CambiarAudio(audio) })
}

// salaCompartida guarda la sala para los avisos, que llegan de las rutinas de LiveKit y
// pueden llegar antes de que Conectar haya devuelto. `caida` es del hilo de la interfaz.
type salaCompartida struct {
	mu    sync.Mutex
	s     Sala
	caida bool
}

func (c *salaCompartida) poner(s Sala) { c.mu.Lock(); c.s = s; c.mu.Unlock() }

func (c *salaCompartida) leer() Sala {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.s
}

// imagenDelEmisor es el último fotograma de quien emite: su pantalla si la comparte,
// si no su cámara. El egress y los demás espectadores no publican vídeo.
func imagenDelEmisor(s Sala) image.Image {
	if s == nil {
		return nil
	}
	for _, p := range s.Participantes() {
		if p.Yo {
			continue
		}
		if p.Compartida != nil {
			return p.Compartida
		}
		if p.Video != nil {
			return p.Video
		}
	}
	return nil
}
