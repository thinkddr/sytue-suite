// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ventana

import (
	"errors"
	"log/slog"
	"os"
	"strconv"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
)

// El tamaño de texto del sistema se pone por donde Fyne lee la escala: la variable de
// entorno, que relee en cada `SetTheme`. Como la heredan los hijos —Sytue One abre las
// demás apps—, al lado va variablePuesta, que dice que la puso la suite: así el hijo la
// calcula de nuevo, y la que se haya puesto la persona no se toca.
const (
	variableEscala = "FYNE_SCALE"
	variablePuesta = "SYTUE_ESCALA"
)

// SeguirAjustes aplica ya el tamaño de texto del sistema —antes de crear la ventana, para
// que salga a su tamaño— y, si la persona lo cambia (o el contraste, o el movimiento) con
// la app abierta, llama a `repintar` en el hilo de la interfaz. `repintar` tiene que acabar
// en `Settings().SetTheme`, que es lo que hace a Fyne volver a medir.
func SeguirAjustes(a fyne.App, repintar func()) {
	if a.Driver().Device().IsMobile() {
		return // allí el tamaño del texto lo lleva la densidad de la pantalla
	}
	ponerEscala(a)
	_, err := sistema.AlCambiarAjustes(func() {
		if sistema.Releer() {
			fyne.Do(func() {
				ponerEscala(a)
				repintar()
			})
		}
	})
	if err != nil && !errors.Is(err, errors.ErrUnsupported) {
		slog.Info("ventana: los ajustes del sistema no se seguirán en vivo", "error", err)
	}
}

func ponerEscala(a fyne.App) {
	poner, valor := escalaDelSistema(os.Getenv(variableEscala), os.Getenv(variablePuesta), a.Settings().Scale(), sistema.EscalaTexto())
	switch {
	case !poner:
	case valor == "":
		_ = os.Unsetenv(variableEscala)
		_ = os.Unsetenv(variablePuesta)
	default:
		_ = os.Setenv(variableEscala, valor)
		_ = os.Setenv(variablePuesta, "1")
	}
}

// escalaDelSistema dice qué poner en la variable de Fyne: nada (`poner` falso) si la
// escribió la persona, vacía si el sistema no agranda, y si no lo que agranda por la escala
// que la persona haya puesto en los ajustes de Fyne, que la variable taparía.
func escalaDelSistema(entorno, puesta string, ajustes, texto float32) (poner bool, valor string) {
	if entorno != "" && puesta != "1" {
		return false, ""
	}
	if texto <= 1 {
		return true, ""
	}
	if ajustes > 0 {
		texto *= ajustes
	}
	return true, strconv.FormatFloat(float64(texto), 'f', 2, 32)
}

// escalaDeLaPersona es la `userScale` de Fyne, que no la enseña: con ella se sabe cuánto
// ocupará la ventana antes de crearla.
func escalaDeLaPersona() float32 {
	entorno := os.Getenv(variableEscala)
	if e, err := strconv.ParseFloat(entorno, 32); err == nil && e > 0 {
		return float32(e)
	}
	if a := fyne.CurrentApp(); a != nil && entorno != "auto" && a.Settings().Scale() > 0 {
		return a.Settings().Scale()
	}
	return 1
}
