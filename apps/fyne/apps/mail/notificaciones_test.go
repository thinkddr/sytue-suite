// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestNotificacionesNativasDeBuzonesExternos verifica que los correos nuevos en una
// cuenta externa (Gmail/IMAP/etc.) disparan avisos del sistema operativo aunque la
// persona esté mirando la Entrada de Sytue o con la app en segundo plano, sin ráfaga
// inicial, sin duplicados, acotando el delta inicial si había correos viejos sin leer,
// agrupando ráfagas de >3 y abriendo el mensaje externo al pulsar.
func TestNotificacionesNativasDeBuzonesExternos(t *testing.T) {
	ext := &correoFalso{
		cuentas: cuentaGmailNueva(),
		carpetas: map[string][]api.ExternalMailFolder{
			"nueva": {
				{ID: "INBOX", Name: "INBOX", Role: "inbox", Total: 20, Unread: 5},
				{ID: "SENT", Name: "Sent", Role: "sent"},
			},
		},
		paginas: map[string]api.ExternalMailPage{
			"nueva/INBOX/": {Items: []api.ExternalMailMessage{
				{ID: "g-viejo-1", Subject: "Viejo 1", Date: "2026-09-10T09:00:00Z", From: []api.ExternalMailAddress{{Name: "Antiguo", Email: "old@empresa.eu"}}},
				{ID: "g-viejo-2", Subject: "Viejo 2", Date: "2026-09-09T09:00:00Z", From: []api.ExternalMailAddress{{Name: "Antiguo", Email: "old@empresa.eu"}}},
			}},
		},
		leido: api.ExternalMailMessage{ID: "g-nuevo-1", Text: "Cuerpo del nuevo correo."},
	}
	b := correoDePrueba(t, ext).b
	w := test.NewWindow(b.P.Objeto())
	t.Cleanup(w.Close)

	type reloj struct {
		d time.Duration
		f func()
	}
	var relojes []reloj
	b.Esperar = func(d time.Duration, f func()) func() {
		relojes = append(relojes, reloj{d: d, f: f})
		return func() {}
	}
	var avisos []AvisoCorreo
	b.ConNotificacionesSistema(func(a AvisoCorreo) { avisos = append(avisos, a) })

	// 1) Arranque en la Entrada de Sytue: los 5 no leídos históricos NO disparan aviso.
	b.Arrancar(context.Background())
	if len(avisos) != 0 {
		t.Fatalf("el arranque no debe anunciar correos históricos: %+v", avisos)
	}
	if b.externa != nil {
		t.Fatal("la prueba debe permanecer en la Entrada de Sytue")
	}

	// 2) Llega 1 correo nuevo en Gmail (Unread 5 → 6) con la app en SEGUNDO PLANO.
	b.EnSegundoPlano()
	ultimo := relojes[len(relojes)-1]
	if ultimo.d != VigiliaExternaFondo {
		t.Fatalf("en segundo plano la vigilia externa usa %v, quiero %v", ultimo.d, VigiliaExternaFondo)
	}
	ext.carpetas["nueva"][0].Unread = 6
	ext.paginas["nueva/INBOX/"] = api.ExternalMailPage{Items: []api.ExternalMailMessage{
		{ID: "g-nuevo-1", Subject: "Factura marzo", Date: "2026-09-12T10:00:00Z", From: []api.ExternalMailAddress{{Name: "Mercadona", Email: "facturas@mercadona.es"}}},
		{ID: "g-viejo-1", Subject: "Viejo 1", Date: "2026-09-10T09:00:00Z", From: []api.ExternalMailAddress{{Name: "Antiguo", Email: "old@empresa.eu"}}},
		{ID: "g-viejo-2", Subject: "Viejo 2", Date: "2026-09-09T09:00:00Z", From: []api.ExternalMailAddress{{Name: "Antiguo", Email: "old@empresa.eu"}}},
	}}
	ultimo.f()

	if len(avisos) != 1 {
		t.Fatalf("se esperaba 1 aviso (solo el nuevo, no los viejos), llegaron %d: %+v", len(avisos), avisos)
	}
	av := avisos[0]
	if !strings.Contains(av.Titulo, "Mercadona") || !strings.Contains(av.Cuerpo, "Factura marzo") || !strings.Contains(av.Cuerpo, "ana@example.eu") {
		t.Fatalf("texto del aviso externo inesperado: titulo=%q cuerpo=%q", av.Titulo, av.Cuerpo)
	}
	if av.CuentaExterna != "nueva" || av.CarpetaExterna != "INBOX" || av.MensajeID != "g-nuevo-1" || av.AlAbrir == nil {
		t.Fatalf("destino del aviso externo incompleto: %+v", av)
	}

	// 3) Otra ronda sin cambios: NO duplica.
	relojes[len(relojes)-1].f()
	if len(avisos) != 1 {
		t.Fatalf("aviso duplicado en segunda ronda: %d", len(avisos))
	}

	// Otra persona lee uno al mismo tiempo que llega otro. Unread no cambia.
	ext.carpetas["nueva"][0].Total++
	ext.paginas["nueva/INBOX/"] = api.ExternalMailPage{Items: []api.ExternalMailMessage{{ID: "g-nuevo-2"}}}
	relojes[len(relojes)-1].f()
	if len(avisos) != 2 || avisos[1].MensajeID != "g-nuevo-2" {
		t.Fatalf("se perdió una llegada sin cambio de no leídos: %+v", avisos)
	}

	// 4) Pulsar el aviso abre la carpeta externa y el mensaje recién llegado.
	b.EnPrimerPlano()
	av.AlAbrir()
	if b.externa == nil || b.externa.Cuenta != "nueva" || b.externa.Carpeta != "INBOX" {
		t.Fatalf("pulsar el aviso no abrió la carpeta externa: %+v", b.externa)
	}
	if want := "msg:" + idExterno(OrigenExterno{Cuenta: "nueva", Carpeta: "INBOX", ID: "g-nuevo-1"}); b.hiloID != want {
		t.Fatalf("pulsar el aviso no abrió el mensaje externo: hiloID=%q, quiero %q", b.hiloID, want)
	}

	if len(ext.leidos) != 1 || ext.leidos[0] != "nueva/INBOX/g-nuevo-1 <ana@example.eu>" {
		t.Fatalf("no leyó el mensaje que había salido de la primera página: %v", ext.leidos)
	}

	// 5) Ráfaga de 4 correos nuevos a la vez: se agrupa en un solo aviso, incluso con un
	// correo abierto en el lector.
	avisos = nil
	ext.carpetas["nueva"][0].Unread = 10
	ext.paginas["nueva/INBOX/"] = api.ExternalMailPage{Items: []api.ExternalMailMessage{
		{ID: "r1", Subject: "R1", From: []api.ExternalMailAddress{{Email: "a@x.eu"}}},
		{ID: "r2", Subject: "R2", From: []api.ExternalMailAddress{{Email: "b@x.eu"}}},
		{ID: "r3", Subject: "R3", From: []api.ExternalMailAddress{{Email: "c@x.eu"}}},
		{ID: "r4", Subject: "R4", From: []api.ExternalMailAddress{{Email: "d@x.eu"}}},
		{ID: "g-nuevo-1", Subject: "Factura marzo", From: []api.ExternalMailAddress{{Name: "Mercadona", Email: "facturas@mercadona.es"}}},
	}}
	b.vueltaVigiliaExterna()
	if len(avisos) != 1 || !strings.Contains(avisos[0].Titulo, "4") || avisos[0].Cuerpo != "ana@example.eu" {
		t.Fatalf("ráfaga externa mal agrupada: %+v", avisos)
	}
}

// TestNotificacionesNativasDeBovedaPrivada verifica que los correos descifrados en la
// bóveda de Sytue (ComprobarLlegadasPrivadas) anuncian solo los mensajes nuevos sin leer,
// ignorando el historial inicial y los mensajes ya leídos o salientes.
func TestNotificacionesNativasDeBovedaPrivada(t *testing.T) {
	s := servicioDeEjemplo()
	b, _ := buzonDePrueba(t, s)
	var avisos []AvisoCorreo
	b.ConNotificacionesSistema(func(a AvisoCorreo) { avisos = append(avisos, a) })
	b.Arrancar(context.Background())

	if len(avisos) != 0 {
		t.Fatalf("la base inicial de Sytue no debe avisar: %+v", avisos)
	}

	// Llega un correo nuevo sin leer y otro ya leído (p. ej. importado o leído en otro sitio).
	nuevo := api.MailMessage{
		ID: "priv-1", ThreadID: "h-priv-1", MailboxID: "in",
		From: "soporte@empresa.es", FromName: "Soporte Empresa",
		Subject: "Pedido confirmado", ReceivedAt: time.Now(),
	}
	leido := api.MailMessage{
		ID: "priv-2", ThreadID: "h-priv-2", MailboxID: "in",
		From: "otro@empresa.es", Subject: "Ya visto",
		Keywords: []string{api.MailFlagSeen}, ReceivedAt: time.Now(),
	}
	s.paginas[""] = append([]api.MailMessage{nuevo, leido}, s.paginas[""]...)
	// La lista puede acabar de refrescarse antes de la consulta de avisos.
	b.registrarBaseSytue("in", s.paginas[""])
	b.ComprobarLlegadasPrivadas()

	if len(avisos) != 1 {
		t.Fatalf("se esperaba 1 aviso privado (solo el nuevo sin leer), llegaron %d: %+v", len(avisos), avisos)
	}
	if !strings.Contains(avisos[0].Titulo, "Soporte Empresa") || avisos[0].Cuerpo != "Pedido confirmado" || avisos[0].HiloID != "h-priv-1" {
		t.Fatalf("aviso privado inesperado: %+v", avisos[0])
	}

	// Al reanudar, un histórico que aparece al final de la página no es una llegada.
	b.EnSegundoPlano()
	s.paginas[""] = append(s.paginas[""], api.MailMessage{ID: "anterior", MailboxID: "in"})
	b.EnPrimerPlano()

	// Otra llamada tras un envío saliente no repite el aviso ya emitido.
	b.ComprobarLlegadasPrivadas()
	if len(avisos) != 1 {
		t.Fatalf("aviso privado duplicado: %d", len(avisos))
	}
}

// Cada cuenta tiene su propio historial. Total y Unread permanecen constantes
// porque salen tantos mensajes como entran. La segunda cuenta falla una ronda.
func TestAvisosDeDosCuentasTrasFalloSinCambioDeContadores(t *testing.T) {
	ext := &correoFalso{
		cuentas: cuentaGmailNueva(),
		caidas:  map[string]bool{},
		paginas: map[string]api.ExternalMailPage{},
	}
	ext.cuentas.Items = append(ext.cuentas.Items, cuentaExterna("otra", "dos@example.eu"))
	for _, id := range []string{"nueva", "otra"} {
		ext.paginas[id+"/INBOX/"] = api.ExternalMailPage{Items: []api.ExternalMailMessage{{ID: "previo"}}}
	}
	b := correoDePrueba(t, ext).b
	w := test.NewWindow(b.P.Objeto())
	t.Cleanup(w.Close)
	var avisos []AvisoCorreo
	b.ConNotificacionesSistema(func(a AvisoCorreo) { avisos = append(avisos, a) })
	b.Arrancar(t.Context())
	b.EnSegundoPlano()

	ext.caidas["otra"] = true
	for _, id := range []string{"nueva", "otra"} {
		// El último mensaje acaba de entrar en la página, pero es anterior a "previo".
		ext.paginas[id+"/INBOX/"] = api.ExternalMailPage{Items: []api.ExternalMailMessage{
			{ID: "nuevo"}, {ID: "previo"}, {ID: "antiguo"},
		}}
	}
	b.vueltaVigiliaExterna()
	if len(avisos) != 1 || avisos[0].CuentaExterna != "nueva" || avisos[0].MensajeID != "nuevo" {
		t.Fatalf("la caída de la otra cuenta afectó al primer buzón: %+v", avisos)
	}
	delete(ext.caidas, "otra")
	b.EnPrimerPlano()
	if len(avisos) != 2 || avisos[1].CuentaExterna != "otra" || avisos[1].MensajeID != "nuevo" || avisos[0].Clave == avisos[1].Clave {
		t.Fatalf("no recuperó la llegada pendiente al volver: %+v", avisos)
	}
	b.vueltaVigiliaExterna()
	if len(avisos) != 2 {
		t.Fatalf("avisos duplicados: %+v", avisos)
	}

	// Si se sustituye la cuenta, el historial de la nueva dirección no es correo nuevo.
	ext.cuentas.Items[1].Address = "sustituta@example.eu"
	ext.paginas["otra/INBOX/"] = api.ExternalMailPage{Items: []api.ExternalMailMessage{{ID: "histórico"}}}
	b.vueltaVigiliaExterna()
	if len(avisos) != 2 {
		t.Fatalf("anunció el historial de la nueva cuenta: %+v", avisos)
	}
}
