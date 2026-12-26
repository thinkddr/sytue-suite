// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
)

// La imagen o el PDF con que se hace una marca de agua o un fondo, y qué página si es un PDF.
// Al cambiar una ya puesta, el que lleva sirve mientras no se elija otro. Es
// `FicheroDeCapa.tsx`.

type ficheroDeCapa struct {
	// deFichero es lo elegido en «Contenido», y vale si la capa lo admite.
	deFichero bool
	// fichero va sin datos si es el que ya dibuja la capa que se cambia.
	fichero ficheroElegido
	// falta es que se quiso aplicar sin elegir ninguno, y fallo, por qué no vale el elegido.
	falta bool
	fallo string
	boton *Accion
}

func (k *dialogoCapas) conFichero() bool { return k.deFichero && admiteFichero(k.op) }

// contenidoVista es el texto de la capa, o elegir el fichero.
func (k *dialogoCapas) contenidoVista(ancho float32) []fyne.CanvasObject {
	a := k.a
	var partes []fyne.CanvasObject
	if admiteFichero(k.op) {
		elegida := 0
		if k.deFichero {
			elegida = 1
		}
		s := selectorDialogo([]string{a.t("pdf.dialog.capas.text"), a.t("pdf.dialog.capas.file")}, elegida, ancho, func(i int) {
			k.deFichero = i == 1
			a.rehacer()
		})
		s.Rotulo = a.t("pdf.dialog.capas.source")
		partes = append(partes, conRotulo(s.Rotulo, s))
	}
	if !k.conFichero() {
		k.texto.Ancho = ancho
		rotulo := "pdf.dialog.capas.text"
		if cuentaLaCapa(k.op) {
			rotulo = "pdf.dialog.capas.prefix"
		}
		return append(partes, conRotulo(a.t(rotulo), k.texto))
	}
	partes = append(partes, k.zonaDeFichero(ancho))
	if k.fallo != "" {
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		partes = append(partes, ui.NuevoParrafo(k.fallo, tema.Texto2XS, ui.Normal, "danger-text", v).A(ancho))
	}
	if k.fichero.datos != nil && strings.EqualFold(filepath.Ext(k.fichero.nombre), ".pdf") {
		k.preparar(a)
		hoja := k.numeros["hoja"]
		hoja.Ancho = min(ancho, tema.Espacio(32))
		partes = append(partes, etiquetado(hoja.Rotulo, ancho, container.New(alPrincipio{}, hoja)))
	}
	return partes
}

// zonaDeFichero es la `<label>` discontinua con el nombre del elegido.
func (k *dialogoCapas) zonaDeFichero(ancho float32) fyne.CanvasObject {
	borde := "border"
	if k.falta {
		borde = "danger"
	}
	zona, boton := zonaDeElegir(k.a.t("pdf.open.pick"), k.fichero.nombre, borde, ancho, k.elegirFichero)
	k.boton = boton
	return zona
}

// zonaDeElegir es la de elegir un fichero del equipo, con lo elegido si lo hay.
func zonaDeElegir(elegir, elegido, borde string, ancho float32, alPulsar func()) (fyne.CanvasObject, *Accion) {
	filas := []fyne.CanvasObject{container.NewCenter(ui.NuevoRotulo(elegir, tema.TextoXS, ui.Normal, "text-muted"))}
	if elegido != "" {
		util := ancho - 2*(tema.Borde+tema.Espacio(3))
		filas = slices.Insert(filas, 0, fyne.CanvasObject(container.NewCenter(rotuloRecortado(elegido, tema.TextoXS, ui.Normal, "text", util))))
		elegir = elegido + " · " + elegir
	}
	contenido := container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, filas...)
	boton := NuevaAccion("", alPulsar)
	boton.Nombre, boton.FondoEncima, boton.Radio = elegir, "bg-subtle", tema.RadioMD
	boton.Ancho = ancho
	boton.Alto = max(tema.Espacio(11), contenido.MinSize().Height+2*(tema.Borde+tema.Espacio(2)))
	return container.New(anchoFijo{ancho: ancho}, container.NewStack(
		boton, ui.NuevoBordeDiscontinuo(1, tema.RadioMD, borde), container.NewCenter(contenido))), boton
}

// elegirParaCapa pide el fichero con el selector del sistema; las pruebas lo cambian.
var elegirParaCapa = func(titulo string, listo func(nombre string, datos []byte, err error)) {
	leerElegido(func() ([]string, error) {
		return ficheros.ElegirConTipos(titulo, append(slices.Clone(extensionesDeImagen), "pdf")...)
	}, listo)
}

func (k *dialogoCapas) elegirFichero() {
	elegirParaCapa(k.a.t("pdf.dialog.capas.file"), func(nombre string, datos []byte, err error) {
		switch {
		case errors.Is(err, errAdjuntoGrande):
			k.fallo = k.a.t("pdf.error.layerFile.tooLarge")
		case err != nil || len(datos) == 0:
			k.fallo = k.a.t("pdf.error.layerFile.unreadable")
		default:
			k.fichero, k.falta, k.fallo = ficheroElegido{nombre: nombre, datos: datos}, false, ""
			k.preparar(k.a)
			k.numeros["hoja"].PonerTexto("")
		}
		if k.a.abierto() {
			k.a.rehacer()
		}
	})
}

// hayFichero dice si hay uno; si no, lo señala y lleva ahí, como un campo obligatorio.
func (k *dialogoCapas) hayFichero() bool {
	if k.fichero.nombre != "" {
		return true
	}
	k.falta = true
	k.a.rehacer()
	if c := fyne.CurrentApp().Driver().CanvasForObject(k.boton); c != nil {
		c.Focus(k.boton)
	}
	return false
}
