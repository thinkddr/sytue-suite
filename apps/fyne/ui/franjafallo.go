// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// esperaCopiado es lo que se ve «Copiado» antes de que la franja se vaya.
const esperaCopiado = 3 * time.Second

// nuevaFranjaFallo es el aviso de que la app se cerró por un fallo la vez anterior, con
// «Copiar el informe» y «Cerrar». Es la FranjaSoloLectura con el glifo de aviso: el
// mismo sitio (entre la barra y el contenido), la misma talla y el mismo reparto en dos
// líneas en el teléfono.
//
// El informe lo escribió el runtime al caer (sesion/fallos.go). No sale del dispositivo
// por su cuenta: se copia si la persona lo pide, para mandarlo a quien lo vaya a
// arreglar. Copiarlo o cerrarlo llama a olvidar, que lo borra; tras copiarlo la franja
// dice «Copiado» un momento y se va.
//
// `nombre` es el de la app («Sytue Drive»): es una marca y no se traduce. alIrse rehace
// lo que la contiene, para que el contenido ocupe su sitio.
func nuevaFranjaFallo(t *i18n.Translator, nombre, informe string, olvidar, alIrse func()) *FranjaSoloLectura {
	f := NuevaFranjaSoloLectura(t.T("shell.crash.notice", map[string]any{"app": nombre})).ConGlifo(iconos.Aviso)
	irse := func() {
		f.Hide()
		alIrse()
	}
	f.ConSecundaria(t.T("ui.close", nil), func() {
		olvidar()
		irse()
	})
	f.Con(t.T("shell.crash.copy", nil), func() {
		fyne.CurrentApp().Clipboard().SetContent(informe)
		olvidar()
		f.Nota = t.T("ui.copy.copied", nil)
		f.Refresh()
		time.AfterFunc(esperaCopiado, func() { fyne.Do(irse) })
	})
	return f
}

// conFalloAnterior pone la franja del fallo encima del contenido si la app se cayó la vez
// anterior; si no, devuelve el contenido tal cual.
func conFalloAnterior(t *i18n.Translator, nombre, informe string, olvidar func(), contenido fyne.CanvasObject) fyne.CanvasObject {
	if informe == "" {
		return contenido
	}
	var caja *fyne.Container
	franja := nuevaFranjaFallo(t, nombre, informe, olvidar, func() { caja.Refresh() })
	caja = container.NewBorder(franja, nil, nil, nil, contenido)
	return caja
}
