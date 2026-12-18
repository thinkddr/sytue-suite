// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): la cabecera de un mensaje dice cuánto hace que llegó.
// Solo traía la fecha larga, y saber si eso era ayer o anteayer era echar la cuenta.
// Ahora, si es de la última semana, la acompaña «(hace 2 días)», como Gmail; más atrás,
// la fecha sola.
//
// Vigila la regla (con el redondeo de `FormatTimeAgo`: a los 6 días y 14 horas ya no
// cuenta) y que la tarjeta desplegada la use. Web: `fecha-hace.test.tsx`.

func TestFechaLargaConHaceEsLaDeLaWeb(t *testing.T) {
	ahora := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	hace := func(d time.Duration) time.Time { return ahora.Add(-d) }
	for _, c := range []struct {
		motivo string
		l      i18n.Locale
		cuando time.Time
		quiero string
	}{
		{"tres horas", "es", hace(3 * time.Hour), FechaLarga("es", hace(3*time.Hour)) + " (hace 3 h)"},
		{"dos días", "en", hace(48 * time.Hour), FechaLarga("en", hace(48*time.Hour)) + " (2 days ago)"},
		{"6 días y 14 horas ya son 7", "es", hace((6*24 + 14) * time.Hour), FechaLarga("es", hace((6*24+14)*time.Hour))},
		{"un mes", "es", hace(30 * 24 * time.Hour), FechaLarga("es", hace(30*24*time.Hour))},
		{"un reloj adelantado", "es", hace(-2 * time.Hour), FechaLarga("es", hace(-2*time.Hour))},
	} {
		if got := FechaLargaConHace(c.l, c.cuando, ahora); got != c.quiero {
			t.Errorf("%s: %q y la web dice %q", c.motivo, got, c.quiero)
		}
	}
}

func TestLaCabeceraDiceCuantoHace(t *testing.T) {
	s := servicioConTodas()
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.Abrir(b.P.Bandeja.Conversaciones[1]) // h2: m2, de unas horas antes del reloj
	_, r := tarjetaAbierta(t, b)

	quiero := FechaLargaConHace("es", b.P.Lector.Conversacion.Mensajes[0].Recibido, b.P.Lector.Ahora())
	if r.fecha.Text != quiero || !strings.Contains(quiero, "(hace ") {
		t.Errorf("la cabecera dice %q y no %q", r.fecha.Text, quiero)
	}
	guardarCaptura(t, w.Canvas().Capture(), "mail-escritorio-fecha-hace")
}
