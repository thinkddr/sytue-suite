// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// MensajeComoTexto es un mensaje listo para copiar: sus cabeceras ya escritas y su texto.
type MensajeComoTexto struct {
	Cabeceras []string
	Texto     string
}

const rayaEntreMensajes = "\n\n----------------------------------------\n\n"

// ConversacionComoTexto es la conversación entera para pegarla en otro sitio: el asunto y
// los mensajes en el orden en que se le dan, separados por una raya.
//
// Casos con la web en testdata/conversacion-como-texto.json.
func ConversacionComoTexto(asunto string, mensajes []MensajeComoTexto) string {
	partes := make([]string, 0, len(mensajes))
	for _, m := range mensajes {
		parte := strings.Join(m.Cabeceras, "\n")
		if texto := strings.TrimRightFunc(m.Texto, unicode.IsSpace); texto != "" {
			parte += "\n\n" + texto
		}
		partes = append(partes, parte)
	}
	return asunto + "\n\n" + strings.Join(partes, rayaEntreMensajes)
}

// copiarConversacion es «Copiar la conversación como texto». Lee antes lo que falte, y si algo
// no se puede leer no copia nada: una conversación a la que le falta un mensaje parece entera.
func (b *Buzon) copiarConversacion() {
	l := b.P.Lector
	c, t := l.Conversacion, b.P.T
	ids := make([]string, 0, len(c.Mensajes))
	for _, m := range c.Mensajes {
		ids = append(ids, m.ID)
	}
	b.conCuerpos(ids, func(todos bool) {
		if !todos {
			b.avisar(ui.AvisoPeligro, "reader.bodyFailed", nil)
			return
		}
		mensajes := make([]MensajeComoTexto, 0, len(c.Mensajes))
		for _, m := range slices.Backward(c.Mensajes) {
			mensajes = append(mensajes, MensajeComoTexto{b.cabecerasDeTexto(m), b.cuerpos[m.ID].textoLeido()})
		}
		asunto := c.Ultimo.Asunto
		if asunto == "" {
			asunto = t.T("common.noSubject", nil)
		}
		b.copiar(ConversacionComoTexto(asunto, mensajes))
	})
}

// cabecerasDeTexto son las de un mensaje, sin la copia oculta: lo copiado se pega donde lo
// lee otra gente.
func (b *Buzon) cabecerasDeTexto(m Mensaje) []string {
	t := b.P.T
	out := []string{t.T("reader.unknownSender", nil)}
	if len(m.De) > 0 {
		out[0] = t.T("reader.from", i18n.Vars{"address": direccionDeCampo(m.De[0])})
	}
	if len(m.Para) > 0 {
		out = append(out, t.T("reader.to", i18n.Vars{"addresses": UnirDirecciones(m.Para)}))
	}
	if len(m.CC) > 0 {
		out = append(out, t.T("reader.cc", i18n.Vars{"addresses": UnirDirecciones(m.CC)}))
	}
	out = append(out, FechaLarga(b.P.Locale, m.Recibido))
	adjuntos := adjuntosVistos(b.cuerpos[m.ID], b.fmto != nil)
	nombres := make([]string, 0, len(adjuntos))
	for _, a := range adjuntos {
		nombres = append(nombres, nombreAdjunto(a.Adjunto))
	}
	if len(nombres) > 0 {
		out = append(out, t.T("reader.attachments", nil)+": "+strings.Join(nombres, ", "))
	}
	return out
}

// copiar lleva un texto al portapapeles y dice si ha podido.
func (b *Buzon) copiar(texto string) {
	if ui.Copiar(fyne.CurrentApp().Clipboard(), texto) {
		b.avisar(ui.AvisoExito, "ui.copy.copied", nil)
		return
	}
	b.avisar(ui.AvisoPeligro, "ui.copy.failed", nil)
}
