// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"log/slog"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// # Con cuenta o sin ella (ADR 0116)
//
// Una app de la suite trabaja sin cuenta mientras nadie la conecte (ajustes.SinCuenta), y
// se decide al arrancar. Cambiarlo es, en los dos sentidos, lo mismo: preguntar, guardar lo
// que haya a medias, apuntar el modo y volver a abrir la app.

// volverAAbrir es el del sistema; las pruebas lo cambian.
var volverAAbrir = escritorio.VolverAAbrir

// CambiarDeModo pregunta y pasa la app a modo (ajustes.ModoCuenta o ajustes.ModoEquipo).
// Hasta que la persona confirma, y la app ha guardado lo que tuviera a medias
// (ventana.AntesDeSalir), no cambia nada.
func CambiarDeModo(a fyne.App, lienzo fyne.Canvas, idioma i18n.Locale, modo string) *Dialogo {
	clave := "usar"
	if modo == ajustes.ModoCuenta {
		clave = "conectar"
	}
	tx := func(c string) string { return TextoModo(idioma, c) }
	parrafos := []string{tx(clave + ".texto")}
	// En Android cada app guarda sus ajustes, así que dejar la cuenta es solo de esta; la
	// sesión, en cambio, es de todas.
	if modo == ajustes.ModoCuenta || runtime.GOOS != "android" {
		parrafos = append(parrafos, tx("demas"))
	}
	parrafos = append(parrafos, tx("cierra"))
	var d *Dialogo
	d = Confirmacion(tx(clave), tx("cancelar"), tx(clave), false, parrafosDeModo(parrafos...), nil, func() {
		d.Cerrar()
		ventana.Saliendo()(func() { ponerModo(a, lienzo, tx, clave, modo) })
	})
	d.Mostrar(lienzo)
	return d
}

func ponerModo(a fyne.App, lienzo fyne.Canvas, tx func(string) string, clave, modo string) {
	lienzo = lienzoAbierto(a, lienzo)
	if err := ajustes.PonerModo(modo); err != nil {
		avisoDeModo(lienzo, tx, tx("fallo"), err.Error())
		return
	}
	if err := volverAAbrir(); err != nil {
		slog.Info("ui: la app no se puede volver a abrir sola", "error", err)
		avisoDeModo(lienzo, tx, tx(clave), tx("reabrir"))
		return
	}
	a.Quit()
}

// lienzoAbierto es ese lienzo o, si al guardar se ha cerrado su ventana (varias apps en un
// binario, sincuenta/varias.go), el de la que queda.
func lienzoAbierto(a fyne.App, lienzo fyne.Canvas) fyne.Canvas {
	queda := lienzo
	for _, w := range a.Driver().AllWindows() {
		if w.Canvas() == lienzo {
			return lienzo
		}
		if w.Content() != nil {
			queda = w.Canvas()
		}
	}
	return queda
}

// avisoDeModo dice algo del cambio. Cerrarlo deja la app como estaba, y sigue sirviendo: el
// modo nuevo manda desde que se vuelva a abrir.
func avisoDeModo(lienzo fyne.Canvas, tx func(string) string, titulo, texto string) {
	d := NuevoDialogo(titulo, parrafosDeModo(texto)).Con(DialogoSM, nil)
	d.RotuloCerrar = tx("cerrar")
	d.Mostrar(lienzo)
}

func parrafosDeModo(textos ...string) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	objs := make([]fyne.CanvasObject, 0, len(textos))
	for _, t := range textos {
		objs = append(objs, NuevoParrafo(t, tema.TextoSM, Normal, "text", v))
	}
	return container.New(Columna{Hueco: tema.Espacio(3)}, objs...)
}

// idiomaComun es el del catálogo que dejó la barra de la suite.
func idiomaComun() i18n.Locale {
	if t := comun.Load(); t != nil {
		return t.Locale()
	}
	return i18n.Default
}

// BotonSinCuenta es «Usar sin cuenta», para poner al lado de cada «Iniciar sesión» de la
// app conectada: entrar es una opción, no un requisito.
func BotonSinCuenta(t Talla) *Boton {
	var b *Boton
	b = NuevoBoton(TextoModo(idiomaComun(), "usar"), func() { usarSinCuenta(b) }).Con(Secundario, t)
	return b
}

// elementoSinCuenta es lo mismo en el menú de la cuenta.
func elementoSinCuenta(desde fyne.CanvasObject) *ElementoMenu {
	e := NuevoElementoMenu(TextoModo(idiomaComun(), "usar"), iconos.Dispositivo, func() { usarSinCuenta(desde) })
	e.TamIcono = 18
	return e
}

//nolint:contextcheck // cambiar de modo es cosa de la persona: no lo corta el plazo de quien pinta el botón
func usarSinCuenta(desde fyne.CanvasObject) {
	a := fyne.CurrentApp()
	if c := a.Driver().CanvasForObject(desde); c != nil {
		CambiarDeModo(a, c, idiomaComun(), ajustes.ModoEquipo)
	}
}
