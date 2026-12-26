// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"reflect"
	"testing"
	"time"
)

// TestLaPosicionDeMprisSeCuentaSola: Cast solo avisa de los cambios, y quien pregunta a los
// diez segundos tiene que oír diez segundos más, sin pasarse del final y sin avanzar en
// pausa. VISTO EN ROJO contestando la última posición puesta.
func TestLaPosicionDeMprisSeCuentaSola(t *testing.T) {
	t0 := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	suena := Medio{Titulo: "Charla", Duracion: time.Minute, Posicion: 20 * time.Second, Velocidad: 2}
	e, salto := estadoMpris{}.siguiente(suena, t0)
	if salto || e.pista != 1 {
		t.Fatalf("la primera pista es la %d (salto %v)", e.pista, salto)
	}
	if got := e.posicion(t0.Add(10 * time.Second)); got != 40*time.Second {
		t.Errorf("a doble velocidad, diez segundos después va por %v", got)
	}
	if got := e.posicion(t0.Add(time.Hour)); got != time.Minute {
		t.Errorf("sigue contando más allá del final: %v", got)
	}

	// Pausa donde tocaba: no es un salto. Buscar sí, y otro vídeo es otra pista.
	pausa := suena
	pausa.Pausado, pausa.Posicion = true, 40*time.Second
	e, salto = e.siguiente(pausa, t0.Add(10*time.Second))
	if salto || e.pista != 1 {
		t.Errorf("pausar cuenta como salto (%v) o como otra pista (%d)", salto, e.pista)
	}
	if got := e.posicion(t0.Add(time.Hour)); got != 40*time.Second {
		t.Errorf("en pausa avanza hasta %v", got)
	}
	pausa.Posicion = 5 * time.Second
	if e, salto = e.siguiente(pausa, t0.Add(time.Minute)); !salto {
		t.Error("buscar no avisa de que la posición ha cambiado")
	}
	if e, salto = e.siguiente(Medio{Titulo: "Otra", Duracion: time.Hour}, t0); salto || e.pista != 2 {
		t.Errorf("otro vídeo: pista %d, salto %v", e.pista, salto)
	}
}

// TestLoQueMprisDiceDeUnDirecto: ni duración ni búsqueda, y la velocidad nunca es cero. Y
// solo se avisa de lo que cambia. VISTO EN ROJO con `CanSeek` puesto por tener el mando.
func TestLoQueMprisDiceDeUnDirecto(t *testing.T) {
	mandos := MandosDeMedio{Reproducir: func() {}, Buscar: func(time.Duration) {}}
	directo := estadoMpris{m: Medio{Titulo: "En directo", EnDirecto: true, Duracion: time.Hour}}
	p := directo.propiedades(mandos)
	if p["CanSeek"] != false || p["Rate"] != 1.0 || p["CanPause"] != false || p["CanPlay"] != true {
		t.Errorf("un directo dice %v", p)
	}
	if _, hay := directo.metadatos()["mpris:length"]; hay {
		t.Error("un directo dice cuánto dura")
	}
	grabado := estadoMpris{m: Medio{Titulo: "Charla", Autor: "Ada", Duracion: 90 * time.Second, Velocidad: 1}}
	if want := map[string]any{"xesam:title": "Charla", "xesam:artist": []string{"Ada"}, "mpris:length": int64(90_000_000)}; !reflect.DeepEqual(grabado.metadatos(), want) {
		t.Errorf("los datos de un vídeo son %v", grabado.metadatos())
	}
	pausado := grabado
	pausado.m.Pausado = true
	if got := cambiadas(grabado.propiedades(mandos), pausado.propiedades(mandos)); !reflect.DeepEqual(got, map[string]any{"PlaybackStatus": "Paused"}) {
		t.Errorf("al pausar cambia %v", got)
	}
}
