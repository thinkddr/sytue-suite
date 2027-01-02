// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"context"
	"os/exec"
	"runtime"
	"time"
)

// ArgQuitarAvisos es el argumento con el que se arranca una app de la suite solo para que
// quite del sistema los recordatorios que dejó puestos, y se vaya.
const ArgQuitarAvisos = "--quitar-avisos"

// PedirQuitarAvisos arranca la app `id`, oculta y sin traerla delante, con [ArgQuitarAvisos]:
// macOS solo deja quitar los avisos programados a la app que los puso. Si ya está abierta no
// le llega nada, ni hace falta: ve ella que se ha salido de la cuenta.
//
// ponytail: la de la Mac App Store no puede pasar argumentos a otra app (App Sandbox), así
// que allí los quita al abrirse, como en iOS.
func PedirQuitarAvisos(id string) error {
	if runtime.GOOS != "darwin" || DeTienda {
		return ErrNoDisponible
	}
	ctx, parar := context.WithTimeout(context.Background(), 10*time.Second)
	defer parar()
	return exec.CommandContext(ctx, "open", "-g", "-j", "-b", id, "--args", ArgQuitarAvisos).Run() //nolint:gosec // `id` es de la lista cerrada de la suite.
}
