// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"errors"
	"log/slog"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// alSucesoDelEquipo es la puerta al sistema, para que una prueba la sustituya.
var alSucesoDelEquipo = escritorio.AlSuceso

// seguirSuspension pone en hora los recordatorios cuando el equipo despierta: donde los
// lleva un reloj de la app (Linux), ese reloj se para mientras duerme, y el de las diez
// sonaba tan tarde como hubiera durado la siesta.
func (l *App) seguirSuspension() {
	parar, err := alSucesoDelEquipo(func(que escritorio.SucesoEquipo) {
		if que == escritorio.Reanuda || que == escritorio.Desbloquea {
			l.Avisos.Reajustar()
		}
	})
	if err != nil && !errors.Is(err, escritorio.ErrNoDisponible) {
		slog.Info("local: la app no sabrá cuándo se duerme el equipo", "error", err)
	}
	if err == nil && parar != nil {
		l.AlCerrar(parar)
	}
}
