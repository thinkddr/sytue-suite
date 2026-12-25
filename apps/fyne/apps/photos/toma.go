// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/exif"
)

// textoDeToma es «1/250 s · f/1,8 · ISO 100 · 26 mm», con el decimal del idioma. Lo que el
// fichero no trae no sale. La web escribe lo mismo (`lib/toma.ts`), con los mismos casos
// (`testdata/toma.json`).
func textoDeToma(t exif.Toma, l i18n.Locale) string {
	// Un decimal como mucho, redondeando hacia arriba en la mitad, como la web.
	decimal := func(v float64) string { return i18n.FormatNumber(l, math.Floor(v*10+0.5)/10) }
	var partes []string
	if t.Tiempo > 0 {
		tiempo := decimal(t.Tiempo)
		if t.Tiempo < 0.3 {
			tiempo = "1/" + strconv.Itoa(int(math.Floor(1/t.Tiempo+0.5)))
		}
		partes = append(partes, tiempo+" s")
	}
	if t.Apertura > 0 {
		partes = append(partes, "f/"+decimal(t.Apertura))
	}
	if t.ISO > 0 {
		partes = append(partes, "ISO "+strconv.Itoa(t.ISO))
	}
	if t.Focal > 0 {
		focal := decimal(t.Focal)
		if t.Focal >= 10 {
			focal = strconv.Itoa(int(math.Floor(t.Focal + 0.5)))
		}
		partes = append(partes, focal+" mm")
	}
	return strings.Join(partes, " · ")
}
