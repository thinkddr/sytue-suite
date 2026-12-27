// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// TestDeshacerEnvioConservaFormatoAdjuntosRemitenteSinDuplicarFirma es la paridad nativa
// de `deshacer-envio-formato.test.tsx`: «Deshacer envío» conserva el formato HTML
// (negrita, cursiva, enlaces, listas, citas), el alias remitente y los adjuntos al reabrir
// el redactor —sin duplicar la firma— y los vuelve a enviar íntegros, tanto con la cola
// clásica como con el correo en la bóveda.
func TestDeshacerEnvioConservaFormatoAdjuntosRemitenteSinDuplicarFirma(t *testing.T) {
	const (
		firma    = "Ana López\nSytue"
		htmlRico = "<p>Hola <b>equipo</b>, revisad <a href=\"https://sytue.eu/plan\">el plan</a>:</p>" +
			"<ul><li>Punto <i>uno</i></li><li>Punto dos</li></ul>" +
			"<blockquote>Cita anterior</blockquote>" +
			"<p></p><p>-- </p><p>Ana López</p><p>Sytue</p>"
	)
	adjunto := eml.Adjunto{Nombre: "acta.txt", Tipo: "text/plain", Datos: []byte("contenido del acta")}

	comprobarEnvio := func(t *testing.T, crudo []byte, etiqueta string) {
		t.Helper()
		m, err := eml.Leer(bytes.NewReader(crudo))
		if err != nil {
			t.Fatalf("%s: eml.Leer: %v", etiqueta, err)
		}
		if m.De != "ventas@acme.eu" {
			t.Errorf("%s: De = %q, quería ventas@acme.eu", etiqueta, m.De)
		}
		for _, aguja := range []string{"<b>equipo</b>", "<i>uno</i>", "https://sytue.eu/plan", "<ul>", "<blockquote>"} {
			if !strings.Contains(m.HTML, aguja) {
				t.Errorf("%s: falta %q en HTML: %q", etiqueta, aguja, m.HTML)
			}
		}
		if n := strings.Count(m.HTML, "Ana López"); n != 1 {
			t.Errorf("%s: la firma aparece %d veces en HTML (esperaba 1): %q", etiqueta, n, m.HTML)
		}
		if n := strings.Count(m.Texto, "Ana López"); n != 1 {
			t.Errorf("%s: la firma aparece %d veces en texto (esperaba 1): %q", etiqueta, n, m.Texto)
		}
		if len(m.Adjuntos) != 1 || m.Adjuntos[0].Nombre != "acta.txt" || string(m.Adjuntos[0].Datos) != "contenido del acta" {
			t.Errorf("%s: adjuntos = %+v", etiqueta, m.Adjuntos)
		}
	}

	t.Run("cola del servidor", func(t *testing.T) {
		s := servicioConTodas()
		s.alias = []string{"ventas@acme.eu"}
		s.firma = firma
		b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 744))
		b.cargarIdentidad()
		b.Redactar()
		rd := b.redaccion
		rd.r.B.De = "ventas@acme.eu"
		rd.r.B.Para = "luis@acme.eu"
		rd.r.B.Asunto = "Propuesta Q4"
		rd.r.cambiarCuerpo(htmlRico)
		rd.r.Adjuntar(adjunto)

		// Primer envío con ventana de deshacer.
		b.enviar(rd, avisosVistos{adjunto: true})
		if b.redaccion != nil || s.pidio("Send") != 1 {
			t.Fatalf("primer envío: abierto=%v Send=%d", b.redaccion != nil, s.pidio("Send"))
		}
		comprobarEnvio(t, []byte(s.enviado), "primer envío")

		// Pulsar «Deshacer» en el aviso.
		av := ultimoAvisoCompleto(b)
		if av.AlPulsarAccion == nil {
			t.Fatal("el aviso de envío no ofrece «Deshacer»")
		}
		av.AlPulsarAccion()
		if b.redaccion == nil {
			t.Fatal("deshacer no reabrió el redactor")
		}
		reabierto := b.redaccion.r.B
		if reabierto.De != "ventas@acme.eu" || len(reabierto.Adjuntos) != 1 || reabierto.Adjuntos[0].Nombre != "acta.txt" {
			t.Fatalf("borrador reabierto perdió remitente o adjuntos: %+v", reabierto)
		}
		if n := strings.Count(reabierto.HTML, "Ana López"); n != 1 {
			t.Errorf("borrador reabierto duplicó/perdió la firma (%d): %q", n, reabierto.HTML)
		}
		for _, aguja := range []string{"<b>equipo</b>", "<i>uno</i>", "https://sytue.eu/plan", "<ul>", "<blockquote>"} {
			if !strings.Contains(reabierto.HTML, aguja) {
				t.Errorf("borrador reabierto perdió %q: %q", aguja, reabierto.HTML)
			}
		}

		// Volver a enviar manda el formato íntegro, el alias, el adjunto y UNA sola firma.
		s.enviado = ""
		b.enviar(b.redaccion, avisosVistos{adjunto: true})
		if b.redaccion != nil || s.pidio("Send") != 2 {
			t.Fatalf("segundo envío: abierto=%v Send=%d", b.redaccion != nil, s.pidio("Send"))
		}
		comprobarEnvio(t, []byte(s.enviado), "segundo envío tras deshacer")
	})

	t.Run("correo en la bóveda", func(t *testing.T) {
		base := servicioConTodas()
		base.alias = []string{"ventas@acme.eu"}
		base.firma = firma
		probe := &outgoingUIProbe{queued: true}
		srv := &privateOutgoingUIService{privateDraftService: &privateDraftService{servicioFalso: base, port: &draftRevisionUIProbe{}}, outbox: probe}
		b, w, _ := buzonConVentana(t, srv, fyne.NewSize(1280, 744))
		b.cargarIdentidad()
		b.Redactar()
		rd := b.redaccion
		rd.r.B.De = "ventas@acme.eu"
		rd.r.B.Para = "luis@acme.eu"
		rd.r.B.Asunto = "Propuesta Q4"
		rd.r.cambiarCuerpo(htmlRico)
		rd.r.Adjuntar(adjunto)

		b.enviar(rd, avisosVistos{adjunto: true})
		tapPrivateConsent(t, b, w, "privateMail.smtpConsentConfirm")
		if b.redaccion != nil || len(probe.inputs) != 1 {
			t.Fatalf("primer envío privado: abierto=%v entradas=%d", b.redaccion != nil, len(probe.inputs))
		}
		comprobarEnvio(t, probe.inputs[0].MIME, "primer envío privado")

		av := ultimoAvisoCompleto(b)
		if av.AlPulsarAccion == nil {
			t.Fatal("el aviso privado en cola no ofrece «Deshacer»")
		}
		av.AlPulsarAccion()
		if b.redaccion == nil {
			t.Fatal("deshacer privado no reabrió el redactor")
		}
		b.enviar(b.redaccion, avisosVistos{adjunto: true})
		tapPrivateConsent(t, b, w, "privateMail.smtpConsentConfirm")
		if b.redaccion != nil || len(probe.inputs) != 2 {
			t.Fatalf("segundo envío privado: abierto=%v entradas=%d", b.redaccion != nil, len(probe.inputs))
		}
		comprobarEnvio(t, probe.inputs[1].MIME, "segundo envío privado tras deshacer")
	})
}

// Si la persona borró el cuerpo y la firma antes de enviar, deshacer no la vuelve a poner.
func TestDeshacerEnvioSinFirmaNoLaVuelveAPoner(t *testing.T) {
	s := servicioConTodas()
	s.firma = "Ana López\nSytue"
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 744))
	b.cargarIdentidad()
	b.Redactar()
	rd := b.redaccion
	rd.r.B.Para = "luis@example.org"
	rd.r.B.Asunto = "Corto"
	rd.r.cambiarCuerpo("<p>Sin firma</p>")
	b.enviar(rd, avisosVistos{adjunto: true})
	ultimoAvisoCompleto(b).AlPulsarAccion()
	if b.redaccion == nil {
		t.Fatal("no reabrió")
	}
	if strings.Contains(b.redaccion.r.B.HTML, "Ana López") || strings.Contains(b.redaccion.r.B.Cuerpo, "Ana López") {
		t.Fatalf("deshacer volvió a añadir la firma borrada: HTML=%q Cuerpo=%q", b.redaccion.r.B.HTML, b.redaccion.r.B.Cuerpo)
	}
}
