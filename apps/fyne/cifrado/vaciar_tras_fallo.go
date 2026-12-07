// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
)

// La salida «Vaciar» de una app cuya bóveda abrió pero lo que guarda no arrancó,
// como la web (PqVaultGate: `vault.failed` con «Vaciar los datos cifrados»). Sin
// ella el fallo se queda en «Reintentar» para siempre cuando lo que falla es lo
// guardado (una importación que no cuadra, una fuente que ya no está): reintentar
// no lo arregla. En el Drive, solo entonces (vaciarArreglaDrive): ante un fallo que
// reintentar sí arregla, vaciar es borrar el Drive entero por un 503.
//
// Nació en el anfitrión de Drive (aplicacion_drive.go: fallarAbierta y
// pedirVaciado) y vive aquí para cualquier anfitrión: la usan Drive (Photos y PDF), el
// correo y, por ConVaciarTrasFallo, la app Drive (secciones/drive).

// conSalidaVaciar pone en el aviso de fallo el botón secundario «Vaciar», que
// llama a `pedir` (la confirmación).
func conSalidaVaciar(vacio *ui.Vacio, translate func(string) string, pedir func()) {
	vaciar := ui.NuevoBoton(translate("vault.empty"), pedir)
	vaciar.Variante = ui.Secundario
	vacio.AccionSecundaria = vaciar
	vacio.Refresh()
}

// vaciarArreglaDrive dice si el fallo de un Drive cuya bóveda abrió es de lo guardado,
// que reintentar no cambia y vaciar sí: la fuente o el catálogo no cuadran con la
// bóveda (ErrSource: begin_items tras soltar con restos, inventory, source_mode,
// row_mismatch…) o una comprobación de la importación la paró (drive.ImportCheck:
// recibos o filas en conflicto). Nada más.
//
// Vaciar el Drive no es barato: suelta la fuente descartando lo escrito desde la
// migración (AntesDeVaciar, discard_private_writes) y estrena la bóveda del Drive
// entero —originales de Photos, PDF, adjuntos—. Ante un fallo pasajero (sin red, un
// 5xx, un plazo vencido), uno de la sesión o uno que no se sabe de qué es, la salida es
// reintentar, como antes de ofrecer vaciar aquí; ofrecerlo era invitar a borrarlo todo
// por un 503. Tampoco con ErrNotReady (foreign_epoch): o bien otro dispositivo está
// importando su época, y toca esperarle, no soltársela; o nadie la importa, y la
// salida es la de la fuente retenida que enseña la puerta («Soltar»,
// RetainedElsewhere), no vaciar.
func vaciarArreglaDrive(err error) bool {
	if errors.Is(err, privateDrive.ErrNotReady) {
		return false
	}
	return errors.Is(err, privateDrive.ErrSource) || privateDrive.ImportCheck(err) != ""
}

// ConVaciarTrasFallo es esta salida para un anfitrión de fuera del paquete: la app
// Drive (secciones/drive), que monta su bóveda con sus propias piezas y sin ella se
// quedaba en «Reintentar» con un Drive que no carga. Pone «Vaciar» en `vacio` solo si
// `err` es de lo guardado (vaciarArreglaDrive); si no, `vacio` se queda con su
// «Reintentar». Al pulsarlo, `enseñar` recibe la confirmación, cuyo «Atrás» vuelve a
// `vacio`. `vaciar` solo se llama con la casilla marcada.
func ConVaciarTrasFallo(vacio *ui.Vacio, err error, translate func(string) string, enseñar func(fyne.CanvasObject), vaciar func()) {
	if !vaciarArreglaDrive(err) {
		return
	}
	conSalidaVaciar(vacio, translate, func() {
		enseñar(confirmacionVaciar(translate, vaciar, func() { enseñar(vacio) }))
	})
}

// confirmacionVaciar es la confirmación de vaciar, con su casilla obligatoria:
// `vaciar` solo se llama con la casilla marcada; `volver` vuelve al aviso.
func confirmacionVaciar(translate func(string) string, vaciar, volver func()) fyne.CanvasObject {
	var accion *ui.Boton
	entiendo := ui.NuevaCasilla(translate("vault.emptyUnderstood"), func(marcada bool) {
		accion.Inerte = !marcada
		accion.Refresh()
	})
	accion = ui.NuevoBoton(translate("vault.empty"), func() {
		if entiendo.Marcada {
			vaciar()
		}
	})
	accion.Variante = ui.Peligro
	accion.Inerte = true
	atras := ui.NuevoBoton(translate("action.back"), volver)
	atras.Variante = ui.Secundario
	cuerpo := widget.NewLabel(translate("vault.emptyBody"))
	cuerpo.Wrapping = fyne.TextWrapWord
	return container.NewVBox(
		widget.NewLabelWithStyle(translate("vault.emptyTitle"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		cuerpo, entiendo, container.NewHBox(accion, atras),
	)
}
