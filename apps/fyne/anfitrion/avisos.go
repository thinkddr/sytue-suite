// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package anfitrion

import (
	"errors"
	"runtime"

	"fyne.io/fyne/v2"
)

// La puerta de los avisos de Fyne (`SendNotification` y `ScheduleNotification`): el ÚNICO
// sitio desde el que se llaman, y `TestSoloSeAbreConElSistemaPorSuPuerta` (sesion) lo
// comprueba. Vivía en `sesion` (avisorespaldo.go); `sesion.AvisoDeRespaldo` delega aquí.
//
// En Windows NO se usan. En el fork de Fyne (`app/app_windows.go`), `SendNotification` y
// `ScheduleNotification` interpolan título y cuerpo con `%q` (comillas dobles) en un
// `.ps1` temporal ejecutado con `Invoke-Expression`, donde PowerShell evalúa `$(…)`. El
// cuerpo de un aviso del Hub es el asunto de un correo, y el título de un recordatorio
// puede venir de un `.ics` ajeno: lo escribe otra persona. El aviso propio de Windows
// (`escritorio/toast.go` y `toast_programado.go`) sí escapa
// todas las comillas simples y pasa el guion con `-EncodedCommand`
// (`TestElRespaldoDelAvisoNoSaleEnWindows`, NAT-12).

// AvisoDeRespaldo enseña un aviso con el `SendNotification` de Fyne cuando el del
// sistema (`escritorio.Avisar`) no ha podido.
func AvisoDeRespaldo(a fyne.App, titulo, cuerpo string) {
	AvisoDeRespaldoEn(runtime.GOOS, a, titulo, cuerpo)
}

// AvisoDeRespaldoEn es AvisoDeRespaldo como si corriera en `sistema` (las pruebas).
func AvisoDeRespaldoEn(sistema string, a fyne.App, titulo, cuerpo string) {
	if sistema == "windows" || sistema == "ios" || a == nil {
		return
	}
	a.SendNotification(fyne.NewNotification(titulo, cuerpo))
}

// ErrAvisoNoDisponible: en este sistema el aviso programado no iba por Fyne.
var ErrAvisoNoDisponible = errors.New("anfitrion: el aviso programado de Fyne no se usa en este sistema")

// CancelarAviso quita un aviso que una versión anterior dejó con el `ScheduleNotification`
// de Fyne. Los de ahora son `escritorio.Programar` (nucleo/local/avisos).
func CancelarAviso(a fyne.App, id string) error {
	if runtime.GOOS == "windows" || a == nil {
		return ErrAvisoNoDisponible
	}
	return a.CancelScheduledNotification(id)
}
