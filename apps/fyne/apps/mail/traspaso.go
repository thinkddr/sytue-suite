// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

// paridad-web: apps/frontend/apps/mail/src/pages/index.astro (la puerta de la bóveda de Mail, TraspasoBoveda.tsx)

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # El paso del correo de Matrix a la bóveda (ADR 0087)
//
// Las dos pantallas de `TraspasoBoveda.tsx`, con las mismas claves. Solo piden
// confirmación: lo que hacen (vaciar y pasar, o seguir) lo decide el anfitrión del
// correo privado (cifrado.AplicacionCorreo).

// PasarABoveda es «Pasa tu correo a la nueva bóveda»: para quien tiene el correo
// cifrado con Matrix, pasarlo a la bóveda vaciándolo (con la casilla de que se
// pierde el correo cifrado con el sistema anterior) o seguir por ahora con el
// anterior. Sale antes de intentar abrir Matrix: no hace falta poder abrirlo para
// empezar de nuevo.
//
// Con Matrix retirada en Rooms (ADR 0087, entrega 5) no hay «seguir»: el texto,
// antes de la casilla, dice que el sistema anterior ya no está, que hasta pasar no
// llega correo nuevo y que lo cifrado con él no se podrá leer.
type PasarABoveda struct {
	pantalla *ui.Desbloqueo
	entiendo *ui.Eleccion
	pasar    *ui.Boton
	seguir   *ui.Boton // nil con Matrix retirada
}

// NuevaPasarABoveda la monta. `confirmar` solo se llama con la casilla marcada.
// Sin `seguir` (nil) es la de Matrix retirada.
func NuevaPasarABoveda(t *i18n.Translator, confirmar, seguir func()) *PasarABoveda {
	v := &PasarABoveda{}
	claveTitulo, claveCuerpo := "privateMail.vaultMoveTitle", "privateMail.vaultMoveBody"
	if seguir == nil {
		claveTitulo, claveCuerpo = "privateMail.vaultMoveRetiredTitle", "privateMail.vaultMoveRetiredBody"
	}
	v.entiendo, v.pasar = confirmarConCasilla(t, "privateMail.vaultMoveUnderstood", confirmar)
	v.pantalla = ui.NuevoDesbloqueo(ui.DesbloqueoEspera, t.T(claveTitulo, nil), t.T(claveCuerpo, nil)).Con(v.pasar)
	if seguir != nil {
		v.seguir = ui.NuevoBoton(t.T("privateMail.vaultMoveKeep", nil), seguir).Con(ui.Secundario, ui.TallaLG)
		v.pantalla.Con(v.pasar, v.seguir)
	}
	v.pantalla.Marca = iconos.Mail.Nombre()
	v.pantalla.Cuerpo = []fyne.CanvasObject{v.entiendo}
	return v
}

// confirmarConCasilla son la casilla obligatoria y el botón de peligro de «Vaciar y pasar a
// la bóveda»: sin marcarla no hace nada, y cada vez que confirma vuelve a quedar sin marcar.
func confirmarConCasilla(t *i18n.Translator, clave string, confirmar func()) (*ui.Eleccion, *ui.Boton) {
	var casilla *ui.Eleccion
	boton := ui.NuevoBoton(t.T("privateMail.handoverConfirm", nil), nil).Con(ui.Peligro, ui.TallaLG)
	boton.Inerte = true
	casilla = ui.NuevaCasilla(t.T(clave, nil), func(marcada bool) {
		boton.Inerte = !marcada
		boton.Refresh()
	})
	casilla.AnchoEtiqueta = ui.AnchoDesbloqueo
	boton.AlPulsar = func() {
		if !casilla.Marcada {
			return
		}
		casilla.Marcada, boton.Inerte = false, true
		casilla.Refresh()
		boton.Refresh()
		confirmar()
	}
	return casilla, boton
}

// Objeto es la pantalla.
func (v *PasarABoveda) Objeto() fyne.CanvasObject { return v.pantalla }

// CorreoSinComprobar es la duda con Matrix retirada: no se sabe dónde está el
// correo y Matrix ya no abriría, así que ni Matrix ni vaciar; solo «Reintentar».
type CorreoSinComprobar struct {
	pantalla   *ui.Desbloqueo
	reintentar *ui.Boton
}

// NuevaCorreoSinComprobar la monta; `reintentar` vuelve a preguntar a Rooms.
func NuevaCorreoSinComprobar(t *i18n.Translator, reintentar func()) *CorreoSinComprobar {
	v := &CorreoSinComprobar{reintentar: ui.NuevoBoton(t.T("common.retry", nil), reintentar).Con(ui.Primario, ui.TallaLG)}
	v.pantalla = ui.NuevoDesbloqueo(ui.DesbloqueoFallo, t.T("vault.attention", nil), t.T("privateMail.vaultMoveCheckFailed", nil)).Con(v.reintentar)
	v.pantalla.Marca = iconos.Mail.Nombre()
	return v
}

// Objeto es el aviso.
func (v *CorreoSinComprobar) Objeto() fyne.CanvasObject { return v.pantalla }

// OfertaTraspaso es la salida «¿No puedes abrir tu correo? Vacíalo y pásalo a la
// bóveda» debajo del correo de Matrix mientras no está abierto, con su
// confirmación. Va en franja: encima sigue lo de Matrix.
type OfertaTraspaso struct {
	raiz      *fyne.Container
	ofrecer   *ui.Boton
	confirmar *ui.Desbloqueo
	entiendo  *ui.Eleccion
	vaciar    *ui.Boton
	cancelar  *ui.Boton
}

// NuevaOfertaTraspaso la monta. `confirmar` solo se llama con la casilla marcada.
func NuevaOfertaTraspaso(t *i18n.Translator, confirmar func()) *OfertaTraspaso {
	o := &OfertaTraspaso{}
	o.ofrecer = ui.NuevoBoton(t.T("privateMail.handoverOffer", nil), func() {
		o.desmarcar()
		o.ofrecer.Hide()
		o.confirmar.Show()
		o.raiz.Refresh()
	}).Con(ui.Fantasma, ui.TallaSM)
	o.entiendo, o.vaciar = confirmarConCasilla(t, "privateMail.handoverUnderstood", func() {
		o.cerrar()
		confirmar()
	})
	o.vaciar.Talla = ui.TallaMD
	o.cancelar = ui.NuevoBoton(t.T("action.cancel", nil), o.cerrar).Con(ui.Secundario, ui.TallaMD)
	o.confirmar = ui.NuevoDesbloqueo(ui.DesbloqueoBorrado, t.T("privateMail.handoverTitle", nil), t.T("privateMail.handoverBody", nil)).
		Con(o.vaciar, o.cancelar)
	o.confirmar.Franja = true
	o.confirmar.Cuerpo = []fyne.CanvasObject{o.entiendo}
	o.confirmar.Hide()
	o.raiz = container.New(ui.Columna{}, container.New(ui.Margen{Izq: tema.Rem, Der: tema.Rem, Arr: tema.Espacio(2), Abj: tema.Espacio(2)},
		container.New(ui.Columna{Encaja: true, Tope: true}, o.ofrecer)), o.confirmar)
	return o
}

// Objeto es la salida.
func (o *OfertaTraspaso) Objeto() fyne.CanvasObject { return o.raiz }

// cerrar esconde la confirmación y desmarca la casilla.
func (o *OfertaTraspaso) cerrar() {
	o.desmarcar()
	o.confirmar.Hide()
	o.ofrecer.Show()
	o.raiz.Refresh()
}

func (o *OfertaTraspaso) desmarcar() {
	o.entiendo.Marcada, o.vaciar.Inerte = false, true
	o.entiendo.Refresh()
	o.vaciar.Refresh()
}
