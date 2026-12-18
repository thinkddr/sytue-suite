// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"image"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): «Ver como texto sin formato» llega al lector con formato
// de Fyne. La web lo tenía (`CuerpoConFormato`): ante un correo raro se mira qué dice
// de verdad y adónde llevan sus enlaces, sin la maqueta. Aquí, desde que el lector pinta
// el HTML, ya no había forma de leer la parte de texto que el propio correo trae.
//
// Vigila la regla de la web: el conmutador sale solo con el HTML pintado y la parte de
// texto PROPIA del correo (no el HTML pasado a texto), va arriba a la derecha, cambia la
// maqueta por el texto sin el aviso de «sin formato» —se ha pedido— y vuelve con «Ver
// con formato». Web: el botón con `aria-pressed` de `MessageReader.tsx`.

// alternativa es un correo con su parte de texto y su HTML (`multipart/alternative`).
const alternativa = "Subject: Encuesta\r\nFrom: ana@ejemplo.eu\r\nMIME-Version: 1.0\r\n" +
	"Content-Type: multipart/alternative; boundary=\"b\"\r\n\r\n" +
	"--b\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n" +
	"Hola:\r\n\r\nResponde la encuesta en https://ejemplo.eu/encuesta antes del viernes.\r\n" +
	"--b\r\nContent-Type: text/html; charset=utf-8\r\n\r\n" +
	"<h1>Encuesta anual</h1><p>Hola, <b>responde</b> la <a href=\"https://ejemplo.eu/encuesta\">encuesta</a> antes del viernes.</p>\r\n" +
	"--b--\r\n"

// tarjetaAbierta es la única tarjeta del hilo abierto y su renderer.
func tarjetaAbierta(t *testing.T, b *Buzon) (*TarjetaMensaje, *tarjetaRenderer) {
	t.Helper()
	pila := test.WidgetRenderer(b.P.Lector).(*lectorRenderer).pila.Objects
	if len(pila) != 1 {
		t.Fatalf("el hilo tiene %d tarjetas", len(pila))
	}
	tj := pila[0].(*TarjetaMensaje)
	return tj, test.WidgetRenderer(tj).(*tarjetaRenderer)
}

func TestVerComoTextoSinFormato(t *testing.T) {
	s := servicioConTodas()
	s.crudo["m2"] = alternativa
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.ConFormato()
	tr := traductor(t)
	b.Abrir(b.P.Bandeja.Conversaciones[1])
	tj, r := tarjetaAbierta(t, b)

	if !r.botonPlano.Visible() || r.botonPlano.Texto != tr.T("reader.viewPlain", nil) {
		t.Fatalf("no se ofrece «%s» (visible %v, %q)", tr.T("reader.viewPlain", nil), r.botonPlano.Visible(), r.botonPlano.Texto)
	}
	f := tj.conFormato()
	if f == nil || f.prosa == nil {
		t.Fatal("antes de pedirlo, el cuerpo no se pinta con formato")
	}
	// Arriba a la derecha, encima de la maqueta.
	util := tj.anchoUtilCuerpo(tj.Size().Width)
	if d := r.botonPlano.Position().X + r.botonPlano.Size().Width - (tema.Borde + MargenTarjeta + util); d > 0.5 || d < -0.5 {
		t.Errorf("el conmutador no va pegado a la derecha (se pasa %v)", d)
	}
	if r.botonPlano.Position().Y >= f.prosa.Position().Y {
		t.Error("el conmutador no va encima del cuerpo")
	}
	guardarCaptura(t, w.Canvas().Capture(), "mail-escritorio-ver-con-formato")

	test.Tap(r.botonPlano)

	if tj.conFormato() != nil {
		t.Fatal("con «sin formato» se sigue pintando la maqueta")
	}
	aviso, lineas, _, _, _ := tj.medidaCuerpo(tj.Size().Width)
	if !strings.Contains(strings.Join(lineas, " "), "Responde la encuesta en https://ejemplo.eu/encuesta") {
		t.Errorf("no se lee la parte de texto del correo: %q", lineas)
	}
	if len(aviso) > 0 {
		t.Errorf("sin formato porque se ha pedido, sale el aviso %q", aviso)
	}
	if r.botonPlano.Texto != tr.T("reader.viewFormatted", nil) {
		t.Errorf("el conmutador dice %q y no «%s»", r.botonPlano.Texto, tr.T("reader.viewFormatted", nil))
	}
	if MedidaTarjeta(tj, tj.Size().Width) != tj.MinSize().Height {
		t.Error("la tarjeta no se ha vuelto a medir")
	}
	guardarCaptura(t, w.Canvas().Capture(), "mail-escritorio-ver-sin-formato")

	test.Tap(r.botonPlano)
	if f := tj.conFormato(); f == nil || f.prosa == nil {
		t.Error("«Ver con formato» no devuelve la maqueta")
	}
}

func TestSinTextoPropioNoSeOfreceSinFormato(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	m := MensajeDe(api.MailMessage{ID: "m1", From: "boletin@ejemplo.eu"})
	html := SanearHTML(`<p>Hola</p>`)
	for _, c := range []struct {
		motivo string
		cuerpo Cuerpo
		conFmt bool
		quiero bool
	}{
		{"HTML y texto propio, con formato", Cuerpo{Texto: "Hola", HTML: html, ConFormato: true, TextoPropio: true}, true, true},
		{"el texto es el HTML pasado a texto", Cuerpo{Texto: "Hola", HTML: html, ConFormato: true}, true, false},
		{"solo texto", Cuerpo{Texto: "Hola", TextoPropio: true}, true, false},
		{"el lector de texto de siempre", Cuerpo{Texto: "Hola", HTML: html, ConFormato: true, TextoPropio: true}, false, false},
	} {
		l := NuevoLector(traductor(t), "es")
		l.Cuerpo = func(string) (Cuerpo, bool) { return c.cuerpo, true }
		if c.conFmt {
			l.Imagen = func(Mensaje, string, bool) image.Image { return nil }
		}
		if got := nuevaTarjetaMensaje(l, m, true).conmutaPlano(); got != c.quiero {
			t.Errorf("%s: se ofrece %v", c.motivo, got)
		}
	}
}

func TestElTextoEsPropioSoloSiElCorreoLoTrae(t *testing.T) {
	if !CuerpoDe(eml.Mensaje{Texto: "Hola", HTML: "<p>Hola</p>"}, nil).TextoPropio {
		t.Error("CuerpoDe: con parte de texto no es propio")
	}
	if CuerpoDe(eml.Mensaje{HTML: "<p>Hola</p>"}, nil).TextoPropio {
		t.Error("CuerpoDe: el HTML pasado a texto se toma por propio")
	}
	if !CuerpoExterno(api.ExternalMailMessage{Text: "Hola", HTML: "<p>Hola</p>"}, nil).TextoPropio {
		t.Error("CuerpoExterno: con parte de texto no es propio")
	}
	if CuerpoExterno(api.ExternalMailMessage{HTML: "<p>Hola</p>"}, nil).TextoPropio {
		t.Error("CuerpoExterno: el HTML pasado a texto se toma por propio")
	}
}
