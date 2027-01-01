// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"runtime"
	"sync"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
)

// En iOS, una app que se suspende con un cerrojo de fichero tomado en el App Group
// muere (0xdead10cc), y cada dispositivo de Matrix tiene el suyo mientras vive su
// cliente. Al dejar el primer plano se para la sincronización y se suelta, con unos
// segundos de fondo para acabar la ronda en curso; al volver se recupera
// (mx.SetBackground). Una vez por Suite, la apunte el panel que la apunte.

// cicloSuite es lo que hace falta de sesion.Suite.
type cicloSuite interface {
	AlFondo(func())
	AlVolver(func())
}

var suspensionApuntada sync.Map

func suspenderEnFondo(suite cicloSuite) {
	suspenderEnFondoSi(suite, runtime.GOOS == "ios", mx.SetBackground, sistema.SeguirEnFondo)
}

// Lo que se apunta corre al pasar la app al fondo y al volver, mucho después de abrir
// el panel: con el contexto de quien lo abrió, ya cancelado, no soltaría el cerrojo.
//
//nolint:contextcheck // ver arriba: el fondo no vive dentro de la apertura del panel
func suspenderEnFondoSi(suite cicloSuite, ios bool, fondo func(bool) func(context.Context), seguir func(string) func()) {
	if !ios || suite == nil {
		return
	}
	var clave any = suite
	if s, ok := suite.(*sesion.Suite); ok && s.Sesion != nil {
		clave = s.Sesion
	}
	if _, ya := suspensionApuntada.LoadOrStore(clave, struct{}{}); ya {
		return
	}
	suite.AlFondo(func() {
		// Se anota aquí, en el hilo de la interfaz, para que una vuelta enseguida
		// gane a esta pausa aunque la pausa acabe después.
		aplicar := fondo(true)
		terminar := seguir("matrix-device")
		go func() {
			defer terminar()
			aplicar(context.Background())
		}()
	})
	suite.AlVolver(func() {
		aplicar := fondo(false)
		go aplicar(context.Background())
	})
}
