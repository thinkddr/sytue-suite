// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// «Pasa tu correo a la nueva bóveda»: vaciar solo con la casilla marcada (y la
// casilla vuelve a quedar sin marcar), y seguir con el anterior sin casilla.
func TestPasarABovedaPideLaCasillaAntesDeVaciar(t *testing.T) {
	test.NewTempApp(t)
	tr := traductor(t)
	confirmados, seguidos := 0, 0
	v := NuevaPasarABoveda(tr, func() { confirmados++ }, func() { seguidos++ })
	if v.Objeto() == nil || !v.pasar.Disabled() {
		t.Fatal("«vaciar y pasar» encendido sin confirmar")
	}
	if v.pasar.Texto != tr.T("privateMail.handoverConfirm", nil) || v.pasar.Texto == "privateMail.handoverConfirm" || v.seguir.Texto == "privateMail.vaultMoveKeep" {
		t.Fatalf("las claves no salen del catálogo de Mail: %q %q", v.pasar.Texto, v.seguir.Texto)
	}
	test.Tap(v.pasar)
	if confirmados != 0 {
		t.Fatal("se vació sin la casilla")
	}
	test.Tap(v.entiendo)
	if v.pasar.Disabled() {
		t.Fatal("con la casilla marcada no se puede vaciar")
	}
	test.Tap(v.pasar)
	if confirmados != 1 || v.entiendo.Marcada || !v.pasar.Disabled() {
		t.Fatal("vaciar no confirmó una vez, o la casilla siguió marcada")
	}
	test.Tap(v.seguir)
	if seguidos != 1 || confirmados != 1 {
		t.Fatal("seguir con el anterior no siguió")
	}
}

// La salida debajo del correo de Matrix: se abre, pide la casilla, y cancelar la
// cierra sin vaciar.
func TestOfertaTraspasoConfirmaConCasilla(t *testing.T) {
	test.NewTempApp(t)
	tr := traductor(t)
	confirmados := 0
	o := NuevaOfertaTraspaso(tr, func() { confirmados++ })
	if o.Objeto() == nil || o.confirmar.Visible() || !o.ofrecer.Visible() || o.ofrecer.Texto == "privateMail.handoverOffer" {
		t.Fatal("la salida no empieza cerrada, o su texto no sale del catálogo")
	}
	test.Tap(o.ofrecer)
	if !o.confirmar.Visible() || o.ofrecer.Visible() || !o.vaciar.Disabled() {
		t.Fatal("ofrecer no abre la confirmación con «vaciar» apagado")
	}
	test.Tap(o.vaciar)
	test.Tap(o.entiendo)
	test.Tap(o.cancelar)
	if confirmados != 0 || o.confirmar.Visible() || o.entiendo.Marcada {
		t.Fatal("cancelar vació o dejó la casilla marcada")
	}
	test.Tap(o.ofrecer)
	test.Tap(o.entiendo)
	test.Tap(o.vaciar)
	if confirmados != 1 || o.confirmar.Visible() {
		t.Fatal("confirmar no vació una vez")
	}
}

// Con Matrix retirada (ADR 0087, entrega 5): sin «seguir con el anterior», con el
// texto de la retirada antes de la casilla, y vaciar solo con la casilla.
func TestPasarABovedaConMatrixRetiradaNoOfreceSeguir(t *testing.T) {
	test.NewTempApp(t)
	tr := traductor(t)
	confirmados := 0
	v := NuevaPasarABoveda(tr, func() { confirmados++ }, nil)
	if v.seguir != nil {
		t.Fatal("con Matrix retirada se ofrece seguir con el anterior")
	}
	if v.pantalla.Descripcion != tr.T("privateMail.vaultMoveRetiredBody", nil) || v.pantalla.Descripcion == "privateMail.vaultMoveRetiredBody" {
		t.Fatalf("el texto no es el de la retirada del catálogo: %q", v.pantalla.Descripcion)
	}
	if len(v.pantalla.Cuerpo) != 1 || v.pantalla.Cuerpo[0] != fyne.CanvasObject(v.entiendo) {
		t.Fatal("el aviso de la retirada no lleva su casilla")
	}
	if titulo := v.pantalla.Titulo; titulo != tr.T("privateMail.vaultMoveRetiredTitle", nil) {
		t.Fatalf("el título no es el de la retirada: %q", titulo)
	}
	if len(v.pantalla.Acciones) != 1 || v.pantalla.Acciones[0] != fyne.CanvasObject(v.pasar) {
		t.Fatal("con Matrix retirada hay más botones que «vaciar y pasar»")
	}
	test.Tap(v.pasar)
	test.Tap(v.entiendo)
	test.Tap(v.pasar)
	if confirmados != 1 {
		t.Fatal("vaciar con la casilla no confirmó una vez")
	}
}

// La duda con Matrix retirada: el aviso del catálogo y «Reintentar».
func TestCorreoSinComprobarReintenta(t *testing.T) {
	test.NewTempApp(t)
	tr := traductor(t)
	veces := 0
	v := NuevaCorreoSinComprobar(tr, func() { veces++ })
	if v.Objeto() == nil || v.reintentar.Texto != tr.T("common.retry", nil) || v.reintentar.Texto == "common.retry" {
		t.Fatalf("el botón no sale del catálogo: %q", v.reintentar.Texto)
	}
	test.Tap(v.reintentar)
	if veces != 1 {
		t.Fatal("«Reintentar» no reintentó")
	}
}
