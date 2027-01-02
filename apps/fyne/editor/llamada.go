// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"context"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// «Llamar desde el documento» (`EditorHeader.tsx`): la sala de Rooms ligada a él. La ventana de la
// llamada es la de la web, donde Rooms crea la sala o entra en la que haya.

// PausaLlamada es cada cuánto se mira quién está dentro.
const PausaLlamada = 15 * time.Second

// Llamadas es lo que hace falta del producto; nil, sin la función.
type Llamadas struct {
	Rooms *api.Rooms
	// Ventana es la dirección de `/pip` en la web de Rooms, con esa consulta.
	Ventana func(consulta string) string
	// Lanzar corre una petición fuera del hilo de la interfaz y Programar repite dentro de un rato;
	// nil, una rutina y el reloj.
	Lanzar    func(func())
	Programar func(time.Duration, func())
}

// Si da las llamadas cuando las hay, y nil —sin ellas— cuando no.
func (l *Llamadas) Si(hay bool) *Llamadas {
	if !hay {
		return nil
	}
	return l
}

// Enganchar vigila la llamada de ese documento mientras `sigue`, y la lleva a la cabecera. Si Rooms
// no está o no contesta, el botón no sale: no es un error.
func (l *Llamadas) Enganchar(ctx *Contexto, id string, sigue func() bool) {
	if l == nil {
		return
	}
	lanzar, programar := l.Lanzar, l.Programar
	if lanzar == nil {
		lanzar = func(f func()) { go f() }
	}
	if programar == nil {
		programar = func(d time.Duration, f func()) { time.AfterFunc(d, func() { fyne.Do(f) }) }
	}
	ctx.Llamar = func() {
		if api.AbrirFuera(fyne.CurrentApp(), l.Ventana(consultaDeLlamada(id, ctx.Titulo))) != nil && ctx.Notificar != nil {
			ctx.Notificar(ui.AvisoPeligro, ctx.Traducir("call.error"))
		}
	}
	var mirar func()
	mirar = func() {
		if !sigue() {
			return
		}
		programar(PausaLlamada, mirar)
		if ctx.SinRed {
			return
		}
		lanzar(func() {
			c, cancelar := context.WithTimeout(context.Background(), PausaLlamada)
			defer cancelar()
			ll, err := l.Rooms.LlamadaDeDocumento(c, id)
			fyne.Do(func() {
				if sigue() {
					ctx.ponerLlamada(ll, err == nil)
				}
			})
		})
	}
	mirar()
}

// ponerLlamada la lleva a la cabecera si ha cambiado.
func (c *Contexto) ponerLlamada(ll api.LlamadaDoc, disponible bool) {
	antes := c.Llamada
	c.Llamada = nil
	if disponible {
		c.Llamada = &ll
	}
	igual := (antes == nil) == (c.Llamada == nil) && (antes == nil || antes.Activa == ll.Activa && slices.Equal(antes.Dentro, ll.Dentro))
	if !igual && c.RefrescarCabecera != nil {
		c.RefrescarCabecera()
	}
}

// consultaDeLlamada: a Rooms solo llegan el identificador y el título.
func consultaDeLlamada(id, titulo string) string {
	titulo = strings.Join(strings.Fields(titulo), " ")
	if titulo == "" {
		titulo = "Documento"
	}
	if r := []rune(titulo); len(r) > 200 {
		titulo = string(r[:200])
	}
	return url.Values{"documento": {id}, "titulo": {titulo}, "mic": {"1"}, "cam": {"0"}}.Encode()
}

// enLlamada dice si esa persona está dentro, y su nombre si Rooms lo sabe.
func (c *Contexto) enLlamada(sub string) (nombre string, dentro bool) {
	if c.Llamada == nil {
		return "", false
	}
	for _, p := range c.Llamada.Dentro {
		if p.Identity == sub {
			return strings.TrimSpace(p.Name), true
		}
	}
	return "", false
}

// ponerLlamar pone al día el botón. Por debajo de `anchoRotuloLlamar` se queda en el icono, con
// cuántos hay dentro si la llamada está en curso.
func (c *Cabecera) ponerLlamar(ancho float32) {
	ll := c.ctx.Llamada
	if ll == nil {
		c.llamar.Hide()
		return
	}
	b, n := c.llamar, strconv.Itoa(len(ll.Dentro))
	b.Rotulo = c.ctx.Traducir("call.start")
	if ll.Activa {
		b.Rotulo = c.ctx.Traducir("call.join") + " (" + n + ")"
	}
	estrecho := ancho < anchoRotuloLlamar
	b.Texto, b.SoloIcono = b.Rotulo, estrecho && !ll.Activa
	if estrecho && ll.Activa {
		b.Texto = n
	}
	b.Inerte = c.ctx.SinRed
	b.Refresh()
	b.Show()
}

// anchoRotuloLlamar es el `xl` de la web.
const anchoRotuloLlamar = 1280
