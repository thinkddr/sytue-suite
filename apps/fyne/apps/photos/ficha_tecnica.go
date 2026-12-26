// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"math"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/exif"
)

// Lo que la ficha del visor dice de una foto y no viene ya escrito: el tipo, los megapíxeles
// y los ajustes de la toma (`lib/fichaDeFoto.ts` de la web).

// tipoDeFoto es «JPEG» de `image/jpeg` y «SVG» de `image/svg+xml`; "", no se sabe.
func tipoDeFoto(contentType string) string {
	tipo, _, _ := strings.Cut(contentType, ";")
	tipo, _, _ = strings.Cut(tipo, "+")
	_, sub, _ := strings.Cut(tipo, "/")
	return strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(sub, "x-")))
}

// megapixeles es «12» o «8,3»: un decimal por debajo de 10, y nada por debajo de 0,1.
func megapixeles(l i18n.Locale, ancho, alto int) string {
	mp := float64(ancho) * float64(alto) / 1e6
	switch {
	case mp < 0.1:
		return ""
	case mp < 10:
		return i18n.FormatNumber(l, math.Floor(mp*10+0.5)/10)
	}
	return i18n.FormatNumber(l, math.Floor(mp+0.5))
}

// lineaArchivo es «IMG_2041.jpg · JPEG».
func lineaArchivo(f api.Photo) string {
	if tipo := tipoDeFoto(f.ContentType); tipo != "" {
		return f.Name + " · " + tipo
	}
	return f.Name
}

// lineaDimensiones es «4032 × 3024 · 12 MP».
func lineaDimensiones(v Vista, f api.Photo) string {
	lados := fmtLados(f.Width, f.Height)
	if mp := megapixeles(v.T.Locale(), f.Width, f.Height); mp != "" {
		return lados + " · " + v.T.T("viewer.infoMegapixels", i18n.Vars{"count": mp})
	}
	return lados
}

// pedirToma lee del original, con la ficha abierta, los ajustes con los que se hizo la foto.
// Lo leído dura lo que la app, también el «no trae»; un fallo no se dice ni se recuerda, y
// se vuelve a intentar al volver a la foto. Solo un JPEG los lleva donde se leen.
//
//nolint:contextcheck // el trabajo va ligado a la vida de la sesión, no al contexto de quien lo pide.
func (a *App) pedirToma(f api.Photo) {
	e, fuente := a.vis, a.fuenteDe(f)
	_, leida := a.tomas[f.ID]
	if !e.conFicha || leida || e.leyendoToma == f.ID || tipoDeFoto(f.ContentType) != "JPEG" || !fuente.hayFichero(f) {
		return
	}
	e.leyendoToma = f.ID
	gen := a.gen
	c, cancelar := context.WithTimeout(a.vida, time.Minute)
	e.cancelarToma = cancelar
	a.enSesion(func(context.Context) {
		defer cancelar()
		datos, err := fuente.fichero(c, f, exif.BytesDeCabecera)
		toma, _ := exif.LeerToma(datos)
		clear(datos)
		if err != nil {
			return
		}
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.hilo(gen, func() {
			if a.tomas == nil {
				a.tomas = map[string]exif.Toma{}
			}
			a.tomas[f.ID] = toma
			if toma != (exif.Toma{}) && a.vis == e && e.conFicha && enLaFoto(e, f.ID) {
				a.pintarVisor()
			}
		})
	})
}
