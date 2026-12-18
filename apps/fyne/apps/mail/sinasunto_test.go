// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"

	"fyne.io/fyne/v2"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): «Enviar sin asunto». Un correo sin asunto casi siempre
// es un olvido y llega al otro lado como «(Sin asunto)»; el redactor lo enviaba sin
// más, en la web y aquí. Ahora pregunta una vez antes de enviar, como con el adjunto
// olvidado.
//
// Vigila: sin asunto se pregunta y no se envía hasta confirmar; con asunto no se
// pregunta; y con las dos cosas se pregunta primero por el asunto, luego por el
// adjunto, y sale UN envío. Web: `sin-asunto.test.tsx`.
func TestEnviarSinAsuntoPregunta(t *testing.T) {
	s := servicioConTodas()
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 744))
	tr := traductor(t)
	b.abrirRedactor(Borrador{Para: "grace@example.org", Asunto: "  ", Cuerpo: "Hola, Grace."})

	b.enviar(b.redaccion, avisosVistos{})

	if s.pidio("Send") != 0 {
		t.Fatal("se ha enviado sin asunto sin preguntar")
	}
	if !hayDialogo(w.Canvas(), tr.T("compose.noSubjectTitle", nil)) {
		t.Fatal("no se pregunta por el asunto vacío")
	}
	guardarCaptura(t, w.Canvas().Capture(), "mail-escritorio-enviar-sin-asunto")
	confirmarEncolado(t, w.Canvas(), tr.T("compose.noSubjectSend", nil))()
	if s.pidio("Send") != 1 {
		t.Errorf("«Enviar igual» ha hecho %d envíos", s.pidio("Send"))
	}
}

func TestConAsuntoNoSePregunta(t *testing.T) {
	s := servicioConTodas()
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 744))
	b.abrirRedactor(Borrador{Para: "grace@example.org", Asunto: "Presupuesto", Cuerpo: "Hola, Grace."})

	b.enviar(b.redaccion, avisosVistos{})

	if hayDialogo(w.Canvas(), traductor(t).T("compose.noSubjectTitle", nil)) {
		t.Error("con asunto se pregunta igual")
	}
	if s.pidio("Send") != 1 {
		t.Errorf("con asunto ha habido %d envíos", s.pidio("Send"))
	}
}

func TestSinAsuntoYSinAdjuntoPreguntaLasDosEnOrden(t *testing.T) {
	s := servicioConTodas()
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 744))
	tr := traductor(t)
	b.abrirRedactor(Borrador{Para: "grace@example.org", Cuerpo: "Te adjunto el presupuesto."})

	b.enviar(b.redaccion, avisosVistos{})
	if !hayDialogo(w.Canvas(), tr.T("compose.noSubjectTitle", nil)) || hayDialogo(w.Canvas(), tr.T("compose.noAttachmentTitle", nil)) {
		t.Fatal("la primera pregunta no es la del asunto")
	}
	confirmarEncolado(t, w.Canvas(), tr.T("compose.noSubjectSend", nil))()
	if s.pidio("Send") != 0 || !hayDialogo(w.Canvas(), tr.T("compose.noAttachmentTitle", nil)) {
		t.Fatal("tras confirmar el asunto no se pregunta por el adjunto que no va")
	}
	confirmarEncolado(t, w.Canvas(), tr.T("compose.noAttachmentSend", nil))()
	if s.pidio("Send") != 1 {
		t.Errorf("tras las dos preguntas ha habido %d envíos", s.pidio("Send"))
	}
	if hayDialogo(w.Canvas(), tr.T("compose.noSubjectTitle", nil)) {
		t.Error("tras el adjunto se vuelve a preguntar por el asunto")
	}
}
