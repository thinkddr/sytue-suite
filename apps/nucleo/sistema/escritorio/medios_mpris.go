// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"maps"
	"reflect"
	"time"
)

// # MPRIS, los mandos de reproducción de Linux
//
// Lo que un reproductor cuenta de sí mismo por D-Bus (specifications.freedesktop.org/mpris),
// sin el D-Bus: medios_linux.go lo publica. Aquí se decide, y así se prueba en cualquier
// sistema.

// estadoMpris es lo que suena y desde cuándo: la posición no se manda a cada segundo, se
// calcula cuando la preguntan.
type estadoMpris struct {
	m      Medio
	cuando time.Time
	// pista cambia con cada vídeo: quien manda buscar dice en cuál.
	pista int
}

// siguiente es el estado con `m` puesto. `salto` es que la posición no sale de haber seguido
// sonando, y hay que avisar con `Seeked`.
func (e estadoMpris) siguiente(m Medio, ahora time.Time) (n estadoMpris, salto bool) {
	n = estadoMpris{m: m, cuando: ahora, pista: e.pista}
	if e.pista == 0 || m.Titulo != e.m.Titulo || m.Autor != e.m.Autor || m.Duracion != e.m.Duracion {
		n.pista++
		return n, false // con la pista nueva ya vuelven a preguntar la posición
	}
	return n, (m.Posicion - e.posicion(ahora)).Abs() > time.Second
}

func (e estadoMpris) posicion(ahora time.Time) time.Duration {
	p := e.m.Posicion
	if !e.m.Pausado {
		p += time.Duration(float64(ahora.Sub(e.cuando)) * e.velocidad())
	}
	if e.m.Duracion > 0 {
		p = min(p, e.m.Duracion)
	}
	return max(p, 0)
}

// velocidad nunca es 0: para MPRIS eso es estar en pausa, y va aparte.
func (e estadoMpris) velocidad() float64 {
	if e.m.Velocidad <= 0 {
		return 1
	}
	return e.m.Velocidad
}

// seBusca dice si se puede ir a otro punto.
func (e estadoMpris) seBusca() bool { return !e.m.EnDirecto && e.m.Duracion > 0 }

// propiedades son las de `org.mpris.MediaPlayer2.Player`, con los tipos que pide la norma,
// menos `Metadata` y `Position`, que van aparte.
func (e estadoMpris) propiedades(m MandosDeMedio) map[string]any {
	estado, v := "Playing", e.velocidad()
	if e.m.Pausado {
		estado = "Paused"
	}
	return map[string]any{
		"PlaybackStatus": estado,
		"Rate":           v, "MinimumRate": min(v, 1), "MaximumRate": max(v, 1),
		"Volume":    1.0,
		"CanGoNext": false, "CanGoPrevious": false,
		"CanPlay": m.Reproducir != nil, "CanPause": m.Pausar != nil,
		"CanSeek":    m.Buscar != nil && e.seBusca(),
		"CanControl": true,
	}
}

// metadatos son los de la pista, menos `mpris:trackid`, que es una ruta de D-Bus.
func (e estadoMpris) metadatos() map[string]any {
	r := map[string]any{"xesam:title": e.m.Titulo}
	if e.m.Autor != "" {
		r["xesam:artist"] = []string{e.m.Autor}
	}
	if e.seBusca() {
		r["mpris:length"] = e.m.Duracion.Microseconds()
	}
	return r
}

// cambiadas son las de `despues` que no estaban igual en `antes`: solo se avisa de esas.
func cambiadas(antes, despues map[string]any) map[string]any {
	r := maps.Clone(despues)
	maps.DeleteFunc(r, func(k string, v any) bool { return reflect.DeepEqual(antes[k], v) })
	return r
}
