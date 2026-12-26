// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"sync"

	"golang.org/x/sys/windows"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/com"
)

// Suspender y despertar se difunden a todas las ventanas, y en un portátil que se duerme
// con la pantalla solo a quien se apunta. Bloquear y desbloquear, siempre a quien se apunta.
// Las dos cosas se piden una vez, para la ventana oculta, y valen lo que ella.

var (
	wtsapi32 = windows.NewLazySystemDLL("wtsapi32.dll")

	fRegisterSuspendResume = com.NuevaFuncion(user32, "RegisterSuspendResumeNotification")
	fWTSRegisterSession    = com.NuevaFuncion(wtsapi32, "WTSRegisterSessionNotification")
)

const (
	aUnaVentana  = 0 // DEVICE_NOTIFY_WINDOW_HANDLE
	deEstaSesion = 0 // NOTIFY_FOR_THIS_SESSION
)

var apuntarseASucesos = sync.OnceValue(func() error {
	return com.EnVentana(func(h uintptr) error {
		_, _ = fRegisterSuspendResume.Llamar(h, aUnaVentana) // sin ella quedan las difundidas
		r, err := fWTSRegisterSession.Llamar(h, deEstaSesion)
		if err == nil && r == 0 {
			err = ErrNoDisponible
		}
		return err
	})
})

func alSuceso(f func(SucesoEquipo)) (parar func(), err error) {
	// La cola es para no parar a Windows, que espera a cada ventana antes de dormir el equipo.
	// Si `f` se atasca con ocho sin atender, se pierde el noveno y no el equipo.
	cola := make(chan SucesoEquipo, 8)
	fin := make(chan struct{})
	callar, err := com.Escuchar(func(m uint32, w, _ uintptr) {
		if s, ok := sucesoDeMensaje(m, w); ok {
			select {
			case cola <- s:
			default:
			}
		}
	})
	if err != nil {
		return nil, err
	}
	// Sin los avisos de bloqueo siguen valiendo los de suspender: no es motivo para no estar.
	_ = apuntarseASucesos()
	go func() {
		for {
			select {
			case s := <-cola:
				f(s)
			case <-fin:
				return
			}
		}
	}()
	var una sync.Once
	return func() { una.Do(func() { callar(); close(fin) }) }, nil
}
