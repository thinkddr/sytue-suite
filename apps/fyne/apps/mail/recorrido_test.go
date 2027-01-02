// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestRecorridoConSesion pulsa todo lo que se ve con los datos del servicio falso y
// cierra con Escape cada modal que se abre (ver `ui/recorrido`).
func TestRecorridoConSesion(t *testing.T) {
	if dir := os.Getenv("SYTUE_CAPTURAS_PLAY"); dir != "" {
		capturarEscenasTiendaMail(t, dir)
		return
	}
	b, _ := buzonDePrueba(t, servicioDeEjemplo())
	w := test.NewTempWindow(t, b.P.Objeto())
	w.Resize(fyne.NewSize(1280, 800))
	b.Arrancar(context.Background())
	montaje.ComprobarRotacion(t, w, "mail/buzon", iconos.Mail, true)
	recorrido.Comprobar(t, w, 400)
}

func capturarEscenasTiendaMail(t *testing.T, dir string) {
	t.Helper()
	ahora := time.Date(2026, 9, 24, 11, 15, 0, 0, time.UTC)
	m1 := api.MailMessage{
		ID: "tm1", ThreadID: "th1", MailboxID: "in", Subject: "Propuesta de diseño v4 — revisión final",
		From: "elena.ruiz@sytue.eu", FromName: "Elena Ruiz", To: []string{"daniel@sytue.eu"},
		Preview:       "Hemos cerrado las pantallas de escritorio y móvil con la nueva paleta fría.",
		HasAttachment: true, Size: 284000, ReceivedAt: ahora, Date: ahora,
	}
	m2 := api.MailMessage{
		ID: "tm2", ThreadID: "th2", MailboxID: "in", Subject: "Revisión trimestral de producto",
		From: "carlos.mendoza@sytue.eu", FromName: "Carlos Mendoza", To: []string{"daniel@sytue.eu", "equipo@sytue.eu"},
		Preview:  "Te comparto el resumen de objetivos de Q4 antes del comité del jueves.",
		Keywords: []string{api.MailFlagSeen}, Size: 42100, ReceivedAt: ahora.Add(-55 * time.Minute), Date: ahora.Add(-55 * time.Minute),
	}
	m3 := api.MailMessage{
		ID: "tm3", ThreadID: "th3", MailboxID: "in", Subject: "Confirmación de viaje a Lisboa",
		From: "lucia.navarro@estudio-norte.eu", FromName: "Lucía Navarro", To: []string{"daniel@sytue.eu"},
		Preview:       "Reserva confirmada para el martes 29 en el hotel de Chiado. Adjunto billetes.",
		HasAttachment: true, Keywords: []string{api.MailFlagSeen, api.MailFlagFlagged}, Size: 196000,
		ReceivedAt: ahora.Add(-3 * time.Hour), Date: ahora.Add(-3 * time.Hour),
	}
	m4 := api.MailMessage{
		ID: "tm4", ThreadID: "th4", MailboxID: "in", Subject: "Presupuesto estudio de arquitectura",
		From: "javier.ortega@ortega-arq.es", FromName: "Javier Ortega", To: []string{"daniel@sytue.eu"},
		Preview:  "Adjuntamos el desglose actualizado de la reforma e iluminación acústica.",
		Keywords: []string{api.MailFlagSeen}, Size: 88200, ReceivedAt: ahora.Add(-5 * time.Hour), Date: ahora.Add(-5 * time.Hour),
	}
	m5 := api.MailMessage{
		ID: "tm5", ThreadID: "th5", MailboxID: "in", Subject: "Resumen de la reunión con clientes",
		From: "marta.soler@sytue.eu", FromName: "Marta Soler", To: []string{"daniel@sytue.eu"},
		Preview:  "Muy buena acogida de la sincronización sin conexión y el cifrado extremo a extremo.",
		Keywords: []string{api.MailFlagSeen}, Size: 19400, ReceivedAt: ahora.Add(-24 * time.Hour), Date: ahora.Add(-24 * time.Hour),
	}
	m6 := api.MailMessage{
		ID: "tm6", ThreadID: "th6", MailboxID: "in", Subject: "Factura diseño gráfico — septiembre",
		From: "sofia.herrera@tallertipo.eu", FromName: "Sofía Herrera", To: []string{"daniel@sytue.eu"},
		Preview:       "Envío la factura de los iconos y láminas editoriales de este mes.",
		HasAttachment: true, Keywords: []string{api.MailFlagSeen}, Size: 152000,
		ReceivedAt: ahora.Add(-29 * time.Hour), Date: ahora.Add(-29 * time.Hour),
	}
	s := &servicioFalso{
		carpetas: []api.Mailbox{
			{ID: "in", Name: "INBOX", Role: "inbox", UnreadEmails: 1},
			{ID: "pr", Name: "Proyectos", UnreadEmails: 2},
			{ID: "cl", Name: "Clientes"},
			{ID: "ar", Name: "Archive", Role: "archive"},
			{ID: "tr", Name: "Trash", Role: "trash"},
		},
		etiquetasLista: []api.MailLabel{
			{ID: "e1", Name: "Producto", Color: "teal", UnreadEmails: 2},
			{ID: "e2", Name: "Diseño", Color: "blue", UnreadEmails: 1},
			{ID: "e3", Name: "Viajes", Color: "amber"},
		},
		paginas: map[string][]api.MailMessage{"": {m1, m2, m3, m4, m5, m6}},
		hilos: map[string][]api.MailMessage{
			"th1": {m1},
			"th2": {m2},
			"th3": {m3},
		},
		porEtiqueta: []api.MailMessage{m1, m2, m5},
		crudo: map[string]string{
			"tm1": "From: Elena Ruiz <elena.ruiz@sytue.eu>\r\nTo: Daniel Delgado <daniel@sytue.eu>\r\nSubject: Propuesta de diseño v4 — revisión final\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nHola Daniel,\r\n\r\nHemos cerrado las pantallas de escritorio y móvil con la nueva paleta fría y el modo oscuro nativo.\r\n\r\nResumen de cambios:\r\n• Tipografía unificada y mejor contraste en barra lateral\r\n• Vista compacta optimizada para móvil y tableta\r\n• Respuestas rápidas y firmas listas para pruebas\r\n\r\nSi te parece bien, lo dejamos aprobado hoy para el envío de esta semana.\r\n\r\nUn abrazo,\r\nElena\r\n",
			"tm2": "From: Carlos Mendoza <carlos.mendoza@sytue.eu>\r\nTo: Daniel Delgado <daniel@sytue.eu>\r\nSubject: Revisión trimestral de producto\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nHola equipo,\r\n\r\nOs comparto las prioridades del trimestre antes del comité del jueves a las 10:00:\r\n\r\n1. Publicación estable en las cinco tiendas oficiales\r\n2. Copias cifradas y acceso sin conexión en móvil\r\n3. Mejoras de rendimiento en documentos y hojas grandes\r\n\r\nNos vemos el jueves.\r\nCarlos\r\n",
			"tm3": "From: Lucía Navarro <lucia.navarro@estudio-norte.eu>\r\nTo: Daniel Delgado <daniel@sytue.eu>\r\nSubject: Confirmación de viaje a Lisboa\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nHola Daniel,\r\n\r\nConfirmado el vuelo de ida el martes 29 a las 08:40 y la reunión con el estudio a las 11:30 en Chiado.\r\n\r\nUn saludo,\r\nLucía\r\n",
		},
	}
	b, _ := buzonDePrueba(t, s)
	b.P.Lector.PrimeraVez = nil
	w := test.NewTempWindow(t, b.P.Objeto())
	recorrido.AMedida(w)
	b.Arrancar(context.Background())
	estrecha := w.Canvas().Size().Width < 640
	if !estrecha && len(b.P.Bandeja.Conversaciones) > 0 {
		b.Abrir(b.P.Bandeja.Conversaciones[0])
	}
	recorrido.GuardarEscena(t, w, dir, "901-recibidos")

	if estrecha && len(b.P.Bandeja.Conversaciones) > 0 {
		b.Abrir(b.P.Bandeja.Conversaciones[0])
	} else if len(b.P.Bandeja.Conversaciones) > 1 {
		b.Abrir(b.P.Bandeja.Conversaciones[1])
	}
	recorrido.GuardarEscena(t, w, dir, "902-hilo")

	b.ElegirEtiqueta(Etiqueta{ID: "e1", Nombre: "Producto", Color: "teal", SinLeer: 2})
	recorrido.GuardarEscena(t, w, dir, "903-etiqueta")

	b.Redactar()
	recorrido.GuardarEscena(t, w, dir, "904-redactar")
}
