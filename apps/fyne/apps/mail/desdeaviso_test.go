// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Los botones del aviso de un correo actúan sobre la conversación entera, aunque no esté en
// la lista que se ve, y no traen la ventana si no hace falta.
//
// VISTO EN ROJO (24-12-2026) sin quitar lo que no está en Recibidos: la respuesta de
// Enviados se iba al Archivo con el resto.
func TestLosBotonesDelAvisoDeUnCorreo(t *testing.T) {
	preparar := func() (*servicioFalso, *Buzon, *int) {
		s := servicioConTodas()
		s.carpetas = append(s.carpetas, api.Mailbox{ID: "se", Name: "Sent", Role: "sent"})
		s.hilo = []api.MailMessage{
			sobre("m1", "h9", "in", "Calendario", false, 0),
			sobre("m8", "h9", "se", "Calendario", true, time.Hour),
			sobre("m9", "h9", "in", "Calendario", false, 2*time.Hour),
		}
		b := buzonConAvisos(t, s)
		b.Arrancar(context.Background())
		return s, b, new(int)
	}

	s, b, traida := preparar()
	if !b.DesdeAviso("h9", ui.AccionArchivar, func() { *traida++ }) {
		t.Error("el buzón no atiende «Archivar»")
	}
	if !slices.Contains(s.llamadas, "MoveMany(ar,m1,m9)") {
		t.Errorf("archivar desde el aviso: %v; quería MoveMany(ar,m1,m9)", s.llamadas)
	}
	if *traida != 0 {
		t.Error("archivar desde el aviso trae la ventana: para eso ya está pulsarlo")
	}

	s, b, traida = preparar()
	b.DesdeAviso("h9", ui.AccionLeer, func() { *traida++ })
	if want := []string{"m1", "m8", "m9"}; !slices.Equal(s.marcados, want) || *traida != 0 {
		t.Errorf("marcar leída desde el aviso marca %v; quería %v (ventana traída %d veces)", s.marcados, want, *traida)
	}

	_, b, traida = preparar()
	b.DesdeAviso("h9", ui.AccionResponder, func() { *traida++ })
	if b.redaccion == nil || *traida != 1 {
		t.Fatalf("contestar desde el aviso no deja el redactor a la vista (ventana traída %d veces)", *traida)
	}
	if br := b.redaccion.r.B; br.Responde != "m1" || !strings.Contains(br.Cuerpo, "Os paso las ventanas.") {
		t.Errorf("el redactor contesta a %q y cita %q", br.Responde, br.Cuerpo)
	}
}

// VISTO EN ROJO sin abrir la conversación al fallar: el aviso se daba por hecho y el correo
// seguía sin archivar, sin que nadie lo supiera.
func TestUnBotonDelAvisoQueNoSePuedeHacerAbreElCorreo(t *testing.T) {
	s := servicioConTodas()
	s.hilo = nil // el servicio ya no da la conversación
	b := buzonConAvisos(t, s)
	b.Arrancar(context.Background())
	traida := 0
	b.DesdeAviso("h9", ui.AccionArchivar, func() { traida++ })
	if traida != 1 || b.hiloID != "h9" {
		t.Errorf("la ventana se ha traído %d veces y está abierta %q", traida, b.hiloID)
	}
	if b.DesdeAviso("h9", "borrar", func() {}) {
		t.Error("el buzón dice que ha hecho un botón que no conoce")
	}
}
