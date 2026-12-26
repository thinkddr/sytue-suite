// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"errors"
	"log/slog"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// # El equipo se duerme y despierta
//
// Una conexión abierta no se entera de que el equipo ha estado dormido: el flujo de avisos
// se queda esperando a un servidor que ya lo ha olvidado, hasta que el sistema lo da por
// muerto —minutos—, y mientras tanto no llega ningún aviso. Se cierra al dormir y se vuelve
// a abrir al despertar, y lo que llegó por medio se repesca.
//
// Bloquear la pantalla no hace nada: quien se levanta por un café sigue en línea y quiere
// oír sus avisos.

// alSucesoDelEquipo es la puerta al sistema, para que una prueba la sustituya.
var alSucesoDelEquipo = escritorio.AlSuceso

// AlDormirElEquipo apunta a quien tenga algo abierto que no aguanta una siesta: `dormir` lo
// cierra y `despertar` lo vuelve a abrir. Se les llama en el hilo de la interfaz.
// `despertar` puede llegar sin haber pasado por `dormir`: al desbloquear también se avisa.
func (s *Suite) AlDormirElEquipo(dormir, despertar func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alDormir = append(s.alDormir, dormir)
	s.alDespertar = append(s.alDespertar, despertar)
}

// seguirSuspension escucha al sistema lo que dure el proceso.
func (s *Suite) seguirSuspension() {
	_, err := alSucesoDelEquipo(func(que escritorio.SucesoEquipo) {
		fyne.Do(func() { s.sucesoDelEquipo(que) })
	})
	if err != nil && !errors.Is(err, escritorio.ErrNoDisponible) {
		slog.Info("sesion: la app no sabrá cuándo se duerme el equipo", "error", err)
	}
}

func (s *Suite) sucesoDelEquipo(que escritorio.SucesoEquipo) {
	var quienes []func()
	s.mu.Lock()
	switch que {
	case escritorio.Suspende:
		quienes = append(quienes, s.alDormir...)
	case escritorio.Reanuda, escritorio.Desbloquea:
		quienes = append(quienes, s.alDespertar...)
		// Los de volver a la app, solo si estaba delante: a los demás les llega al recibir
		// el foco, y Rooms cree que nadie mira el canal hasta entonces.
		if !s.enFondo.Load() {
			quienes = append(quienes, s.alVolver...)
		}
	case escritorio.Bloquea:
		// Nada: ver arriba.
	}
	s.mu.Unlock()
	if que == escritorio.Reanuda || que == escritorio.Desbloquea {
		// La presencia caduca en el Hub mientras el equipo duerme: se late ya.
		select {
		case s.senalVuelta() <- struct{}{}:
		default:
		}
	}
	for _, f := range quienes {
		if f != nil {
			f()
		}
	}
}
