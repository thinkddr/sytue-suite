// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"
	"time"
)

// TestLasFechasDeMailSonLasDeLaWeb fija los textos de `shortDate`, `fullDate` (utils.ts),
// `fechaCorta` (PosponerMenu.tsx) y `cuando` (InvitacionCalendario.tsx). La nativa los
// escribía con la fecha media: «9 sept», «9 sept 2026, 5:30», «mar 8 sept, 8:00» y, en una
// invitación de día entero, «9 sept 2026, 0:00 · Todo el día».
func TestLasFechasDeMailSonLasDeLaWeb(t *testing.T) {
	antes := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = antes })
	dia := func(d, h, m int) time.Time { return time.Date(2026, 9, d, h, m, 0, 0, time.UTC) }
	ahora := dia(11, 9, 30)
	es := traductor(t)
	for _, c := range []struct{ que, sale, quiero string }{
		{"hoy, la hora", FechaCorta("es", dia(11, 5, 30), ahora), "5:30"},
		{"este año, el día a dos cifras", FechaCorta("es", dia(9, 5, 30), ahora), "09 sept"},
		{"otro año", FechaCorta("es", dia(9, 5, 30).AddDate(-1, 0, 0), ahora), "09 sept 2025"},
		{"en alemán", FechaCorta("de", dia(9, 5, 30), ahora), "09. Sept."},
		{"la fecha larga", FechaLarga("es", dia(9, 5, 30)), "9 de septiembre de 2026 a las 5:30"},
		{"la larga, en inglés", FechaLarga("en", dia(9, 5, 30)), "9 September 2026 at 05:30"},
		{"una opción de posponer", FechaDeOpcion("es", dia(8, 8, 0)), "mar, 8:00"},
		{
			"una invitación", cuandoInvitacion(es, "es", &ResumenInvitacion{Inicio: dia(8, 8, 0), Fin: dia(8, 9, 0)}),
			"martes, 8 de septiembre de 2026, 8:00–9:00",
		},
		{
			"la que acaba otro día", cuandoInvitacion(es, "es", &ResumenInvitacion{Inicio: dia(8, 8, 0), Fin: dia(9, 18, 0)}),
			"martes, 8 de septiembre de 2026, 8:00–9 sept 2026, 18:00",
		},
	} {
		if c.sale != c.quiero {
			t.Errorf("%s: %q y la web escribe %q", c.que, c.sale, c.quiero)
		}
	}
}
