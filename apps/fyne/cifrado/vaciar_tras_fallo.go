// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"errors"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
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
// row_mismatch…), una comprobación de la importación la paró (drive.ImportCheck:
// recibos o filas en conflicto) o lo guardado tiene más de una raíz
// (ErrRootsConflict: ninguna es «la» del Drive y no hay revisión que resolver; sin
// vaciar era un callejón, y la web ya lo ofrecía). Nada más: un conflicto de
// revisiones de un elemento se resuelve, no se vacía.
//
// Vaciar el Drive no es barato: suelta la fuente descartando lo escrito desde la
// migración (AlVaciar, discard_private_writes) y estrena la bóveda del Drive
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
	return errors.Is(err, privateDrive.ErrSource) || errors.Is(err, privateDrive.ErrRootsConflict) || privateDrive.ImportCheck(err) != ""
}

// conVaciarSiArregla pone «Vaciar» en el aviso de un Drive cuya bóveda abrió solo si el
// fallo es de lo guardado (vaciarArreglaDrive). Es la regla de las dos que lo ofrecen,
// en un solo sitio: Photos y PDF (anfitrionDrive.fallarAbierta) y la app Drive
// (ConVaciarTrasFallo).
func conVaciarSiArregla(vacio *ui.Vacio, err error, translate func(string) string, pedir func()) {
	if !vaciarArreglaDrive(err) {
		return
	}
	conSalidaVaciar(vacio, translate, pedir)
}

// SalidasTrasFallo son las salidas del aviso de un Drive cuya bóveda abrió y no cargó
// (ConVaciarTrasFallo). Van con nombre para que no se puedan cruzar: cruzadas,
// «Reintentar» vaciaba sin pedir confirmación.
type SalidasTrasFallo struct {
	// Vaciar es «Vaciar» ya confirmado: solo se llama con la casilla marcada.
	Vaciar func()
	// Reintentar, si está, sustituye al «Reintentar» del aviso: cierra lo de esta cuenta
	// y abre una puerta nueva, como Photos y PDF (anfitrionDrive.reintentar). Volver a
	// inicializar el mismo repositorio no mira la fuente: una fuente retenida que apareció
	// después de abrir la puerta (otro dispositivo la congeló, o la importación se paró en
	// `foreign_epoch`) se quedaba en «Reintentar» sin «Soltar» hasta cerrar la app. La
	// puerta nueva la mira (PuertaBovedaConfig.Retenida) y la enseña con su salida.
	Reintentar func()
}

// ConVaciarTrasFallo son estas salidas para un anfitrión de fuera del paquete: la app
// Drive (secciones/drive), que monta su bóveda con sus propias piezas y sin ella se
// quedaba en «Reintentar» con un Drive que no carga. Pone «Vaciar» en `vacio` solo si
// `err` es de lo guardado (vaciarArreglaDrive); si no, `vacio` se queda con su
// «Reintentar», que con salidas.Reintentar abre una puerta nueva. Al pulsar «Vaciar»,
// `enseñar` recibe la confirmación, cuyo «Atrás» vuelve a `vacio`.
func ConVaciarTrasFallo(vacio *ui.Vacio, err error, translate func(string) string, enseñar func(fyne.CanvasObject), salidas SalidasTrasFallo) {
	if salidas.Reintentar != nil {
		vacio.Accion = ui.NuevoBoton(translate("action.retry"), salidas.Reintentar)
		vacio.Refresh()
	}
	conVaciarSiArregla(vacio, err, translate, func() {
		enseñar(confirmacionVaciar(translate, clavesVaciar("drive", false), salidas.Vaciar, func() { enseñar(vacio) }))
	})
}

// clavesDeVaciar son los textos de «Vaciar» de un producto: lo que dice la
// confirmación, lo que marca su casilla y el aviso del fallo que la ofrece. `soltar`
// es la segunda casilla, la de lo que se pierde al soltar la fuente, en el producto
// cuyo vaciado la suelta (Drive); vacía en los demás.
type clavesDeVaciar struct {
	cuerpo, casilla, fallo, soltar string
}

// clavesVaciar dice qué se pierde al vaciar, según el producto. El texto común
// («los datos cifrados de esta app») en el correo se quedaba corto: lo que se pierde
// es el correo que solo está en la bóveda (el recibido desde que está en ella, la
// copia de lo enviado, lo cambiado en Mail) y los programados que no han salido; lo
// que guardó el servidor al pasar vuelve. Es la frase de la web (PqVaultGate,
// `textosVaciar`), de las mismas claves.
//
// En el Drive, vaciar suelta también la fuente (AlVaciar): se vuelve a la copia del
// servidor de cuando pasó al cifrado y se pierde lo escrito después, también lo que no
// era de Matrix. Lo dice la casilla de soltar (`vault.releaseUnderstood`), la misma que
// la de la fuente retenida, como en la web (PqVaultGate, `sueltaFuente`); la de vaciar
// solo habla de la clave.
//
// `sinCopia` es que el servidor de Mail ya retiró esa copia (correoSinCopia): vaciar no
// devuelve ningún mensaje, y se dice que se pierden todos para siempre.
func clavesVaciar(producto string, sinCopia bool) clavesDeVaciar {
	switch producto {
	case "mail":
		if sinCopia {
			return clavesDeVaciar{cuerpo: "vault.emptyMailLostBody", casilla: "vault.emptyMailLostUnderstood", fallo: "vault.failedMail"}
		}
		return clavesDeVaciar{cuerpo: "vault.emptyMailBody", casilla: "vault.emptyMailUnderstood", fallo: "vault.failedMail"}
	case "drive":
		return clavesDeVaciar{cuerpo: "vault.emptyBody", casilla: "vault.emptyUnderstood", fallo: "vault.failed", soltar: "vault.releaseUnderstood"}
	}
	return clavesDeVaciar{cuerpo: "vault.emptyBody", casilla: "vault.emptyUnderstood", fallo: "vault.failed"}
}

// plazoSinCopia acota lo que «Vaciar» espera al servidor de Mail.
const plazoSinCopia = 10 * time.Second

// correoSinCopia dice si el servidor de Mail ya no guarda la copia de cuando el correo pasó
// a la bóveda (ADR 0097). Se pregunta al pulsar «Vaciar» y no al abrir, porque se retira
// sola a los días. Ante cualquier duda, no la guarda: prometer que el correo vuelve cuando
// no vuelve lo pierde. Es la regla de la web (`mailSourceRetired`).
func correoSinCopia(ctx context.Context, correo *api.Mail, scope storage.Scope) bool {
	ctx, cancel := context.WithTimeout(ctx, plazoSinCopia)
	defer cancel()
	estado, err := correo.PrivateStorageCapabilities(ctx, scope)
	return err != nil || estado.SourceRetiredAt != nil
}

// confirmacionVaciar es la confirmación de vaciar, con sus casillas obligatorias:
// `vaciar` solo se llama con todas marcadas; `volver` vuelve al aviso. Lo que dice, y
// si pide también la casilla de soltar la fuente, depende del producto (clavesVaciar).
func confirmacionVaciar(translate func(string) string, claves clavesDeVaciar, vaciar, volver func()) fyne.CanvasObject {
	var accion *ui.Boton
	var casillas []*ui.Eleccion
	marcadas := func() bool {
		for _, c := range casillas {
			if !c.Marcada {
				return false
			}
		}
		return true
	}
	cambiar := func(bool) {
		accion.Inerte = !marcadas()
		accion.Refresh()
	}
	casillas = append(casillas, ui.NuevaCasilla(translate(claves.casilla), cambiar))
	if claves.soltar != "" {
		casillas = append(casillas, ui.NuevaCasilla(translate(claves.soltar), cambiar))
	}
	accion = ui.NuevoBoton(translate("vault.empty"), func() {
		if marcadas() {
			vaciar()
		}
	})
	accion.Variante = ui.Peligro
	accion.Inerte = true
	atras := ui.NuevoBoton(translate("action.back"), volver)
	atras.Variante = ui.Secundario
	cuerpo := widget.NewLabel(translate(claves.cuerpo))
	cuerpo.Wrapping = fyne.TextWrapWord
	objetos := []fyne.CanvasObject{
		widget.NewLabelWithStyle(translate("vault.emptyTitle"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		cuerpo,
	}
	for _, c := range casillas {
		objetos = append(objetos, c)
	}
	return container.NewVBox(append(objetos, container.NewHBox(accion, atras))...)
}
