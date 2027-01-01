// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package sincuenta corre una app de la suite sin cuenta de Sytue (ADR 0116).
//
// Una app no necesita cuenta, registro ni red: recién instalada corre el código de Sytue
// Office (`local/apps/<app>`), con sus datos en este equipo y el portero de red por delante.
// Conectarse a Sytue es una opción de dentro de la app, y dejar de estarlo también
// (ui.CambiarDeModo). Se decide aquí, una vez por arranque y antes de `sesion.Abrir`: sin
// cuenta no se abre la sesión, ni el Hub, ni nada que hable con Sytue.
//
// iOS puede lanzar una app sin escena para refrescar su widget (sesion/fondo.go). Es la
// sesión quien le pide esos arranques, así que sin cuenta no los hay y las apps de aquí no
// esperan a la escena.
package sincuenta

import (
	"log/slog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	sistemaMovil "git.sytue.eu/sytue/one/apps/fyne/anfitrion"
	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// Toca dice si las apps trabajan sin cuenta en este equipo. Lo pregunta el `main` que tiene
// algo que hacer antes de correr la app.
func Toca() bool {
	// En Android no hay carpeta de ajustes que leer hasta que se le da la de la app.
	sistemaMovil.PrepararCasa()
	return ajustes.SinCuenta()
}

// Correr corre la app de sin cuenta, si es lo que toca, y dice si lo ha hecho: con true,
// la app ya ha terminado. Todo `main` conectado pasa por aquí antes de abrir la sesión
// (TestTodasLasAppsAbrenSinCuenta).
func Correr(a fyne.App, ejecutar func(fyne.App) error) bool {
	escritorio.EsperarRelevo() // con cuenta o sin ella, si se acaba de cerrar para volver a abrirse
	if ejecutar == nil || !Toca() {
		return false
	}
	espacio.Incrustar()
	local.PonerWidgets(publicarWidget)
	if err := ejecutar(a); err != nil {
		slog.Error("sincuenta: la app no se pudo abrir sin cuenta", "error", err)
		enseñarFallo(a, err)
	}
	return true
}

// enseñarFallo es la ventana de una app que no se ha podido abrir sin cuenta: qué ha pasado,
// y la otra forma de usarla. Un proceso que sale sin decir nada no se entiende.
func enseñarFallo(a fyne.App, err error) {
	ventanaDeFallo(a, err).ShowAndRun()
}

// ventanaDeFallo construye la ventana de fallo sin entrar en el bucle de eventos: para
// apps secundarias cuando el bucle ya corre.
func ventanaDeFallo(a fyne.App, err error) fyne.Window {
	a.Settings().SetTheme(tema.Sytue{})
	idioma := i18n.Negotiate(sistema.Idioma(), ajustes.Leer().Idioma)
	w := a.NewWindow(ui.TextoModo(idioma, "arranque"))
	v := ui.NuevoVacioError(ui.TextoModo(idioma, "arranque"), err.Error())
	v.Accion = ui.NuevoBoton(ui.TextoModo(idioma, "conectar"), func() {
		ui.CambiarDeModo(a, w.Canvas(), idioma, ajustes.ModoCuenta)
	}).Con(ui.Secundario, ui.TallaMD)
	w.SetContent(container.NewStack(v))
	w.Resize(fyne.NewSize(640, 480))
	return w
}
