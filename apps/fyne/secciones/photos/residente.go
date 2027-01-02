// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fyne.io/fyne/v2"

	photoView "git.sytue.eu/sytue/one/apps/fyne/apps/photos"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// necesitaResidente dice si Photos necesita quedarse en la bandeja del sistema para
// copiar en segundo plano con la ventana cerrada: en la Mac App Store (donde el App
// Sandbox no admite LaunchAgents y usa SMAppService), en Linux sin `systemd --user`
// (Flatpak/Snap o respaldo XDG), o cuando el sistema la ha arrancado al iniciar sesión.
// En macOS directo, Linux con systemd y Windows, el programador nativo lanza
// `--tarea-en-fondo` con la app completamente cerrada, así que no hace falta icono en la
// bandeja.
func necesitaResidente(id string) bool {
	return escritorio.ArrancadaAlEntrar() || escritorio.TareaEnFondoUsaBandeja(id)
}

func copiaActivaEnDisco() bool {
	ruta, err := photoView.RutaRegistroCopia()
	if err != nil {
		return false
	}
	return photoView.CopiaDe(photoView.CarreteDelSistema{}, ruta).Ajustes().Activa
}

// ejecutarPhotosResidente mantiene Photos en la bandeja mientras la copia esté activa en
// entornos donde el sistema no puede lanzar un proceso separado `--tarea-en-fondo`.
func ejecutarPhotosResidente(a fyne.App, w fyne.Window, s *sesion.Suite, host *photosStorage) {
	mostrar := fyne.NewMenuItem("Sytue Photos", func() { sesion.MostrarVentana(w) })
	menu := fyne.NewMenu("Sytue Photos", mostrar)
	residente := sesion.Residente(a, w, menu)
	actualizarCierre := func(activa bool) {
		if !residente {
			return
		}
		if activa && s.Estado().Dentro() {
			w.SetCloseIntercept(w.Hide)
		} else {
			w.SetCloseIntercept(nil)
		}
	}
	onCambio := func(aj photoView.AjustesCopia) {
		fyne.Do(func() { actualizarCierre(aj.Activa) })
	}
	host.alCambiarCopia.Store(&onCambio)
	s.AlCambiar(func(sesion.Estado) {
		actualizarCierre(copiaActivaEnDisco())
	})
	activa := copiaActivaEnDisco()
	actualizarCierre(activa)
	if residente && escritorio.ArrancadaAlEntrar() {
		if !s.Estado().Dentro() || !activa {
			a.Quit()
			return
		}
		a.Run()
		return
	}
	w.ShowAndRun()
}
