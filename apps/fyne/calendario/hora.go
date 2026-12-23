// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"fmt"
	"strconv"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// periodos son la mañana y la tarde de cada idioma como las escribe `Intl` con
// `hourCycle: 'h12'`. `comunes.test.ts` compara esta tabla (testdata/horas12.json) con la
// de verdad, y si CLDR cambia lo dice.
var periodos = map[i18n.Locale][2]string{
	"bg": {"ч. am", "ч. pm"}, "cs": {"dop.", "odp."}, "da": {"AM", "PM"}, "de": {"AM", "PM"},
	"el": {"π.μ.", "μ.μ."}, "en": {"am", "pm"}, "es": {"a. m.", "p. m."}, "et": {"AM", "PM"},
	"fi": {"ap.", "ip."}, "fr": {"AM", "PM"}, "ga": {"r.n.", "i.n."}, "hr": {"AM", "PM"},
	"hu": {"de.", "du."}, "is": {"f.h.", "e.h."}, "it": {"AM", "PM"}, "lt": {"priešpiet", "popiet"},
	"lv": {"priekšp.", "pēcp."}, "mt": {"AM", "PM"}, "nb": {"a.m.", "p.m."}, "nl": {"a.m.", "p.m."},
	"pl": {"AM", "PM"}, "pt": {"a.m.", "p.m."}, "ro": {"a.m.", "p.m."}, "sk": {"AM", "PM"},
	"sl": {"dop.", "pop."}, "sv": {"fm", "em"},
}

// conPeriodo es la hora con su mañana o su tarde en el sitio en que la pone cada idioma.
func conPeriodo(l i18n.Locale, h int, hora string) string {
	p := periodos[l][0]
	if h >= 12 {
		p = periodos[l][1]
	}
	if l == "hu" {
		return p + " " + hora
	}
	return hora + " " + p
}

// textoHora es `timeLabel` de dates.ts: la hora con dos cifras, en el formato de Ajustes.
func textoHora(l i18n.Locale, t time.Time) string {
	if formatoHora.Load() != hora12 {
		return i18n.FormatTimeDigits(l, t)
	}
	separador := ":"
	if l == "da" || l == "fi" {
		separador = "."
	}
	return conPeriodo(l, t.Hour(), fmt.Sprintf("%02d%s%02d", (t.Hour()+11)%12+1, separador, t.Minute()))
}

// horaEje es `hourLabel`: la hora en punto del eje de la rejilla («15:00», «3 p. m.»).
func horaEje(l i18n.Locale, h int) string {
	if formatoHora.Load() != hora12 {
		return fmt.Sprintf("%02d:00", h)
	}
	n := strconv.Itoa((h+11)%12 + 1)
	if l == "lt" {
		n = fmt.Sprintf("%02d", (h+11)%12+1)
	}
	return conPeriodo(l, h, n)
}

// horaEjeZona es `zoneHourLabel`: la del segundo eje, con minutos si allí no cae en punto.
func horaEjeZona(l i18n.Locale, t time.Time) string {
	switch {
	case t.Minute() == 0:
		return horaEje(l, t.Hour())
	case formatoHora.Load() != hora12:
		return t.Format("15:04")
	}
	return conPeriodo(l, t.Hour(), t.Format("3:04"))
}
