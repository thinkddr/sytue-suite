// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"math"
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// # Los minigráficos: `sparklineGeom` y `sparklineSvg`
//
// Se pintan con el MISMO SVG que la web, dentro de la celda anfitriona: el `<svg>` es
// un bloque de `100%` de ancho y 18 de alto arriba del todo de la caja de contenido
// (`px-1`), con `preserveAspectRatio="none"`. Aquí el lienzo se declara ya al ancho
// real (en vez de 84 estirado), que es la misma transformación salvo el grosor del
// trazo, que el navegador ensancha un 5 % y aquí no.

// svgMinigrafico es `sparklineSvg` con el lienzo declarado a `ancho` px de CSS.
func svgMinigrafico(valores []float64, tipo, color string, ancho float64) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ` + numSVG(ancho) + ` ` + numSVG(altoMini) +
		`" width="` + numSVG(ancho) + `" height="` + numSVG(altoMini) + `">`)
	for _, x := range aspecto.MarcasMini(valores, tipo, color, ancho) {
		b.WriteString(x.SVG())
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// valoresMinigrafico es `sparkValues`: los números del rango en orden de lectura, con lo
// que no es número como 0, dentro de la rejilla.
func (l *Libro) valoresMinigrafico(rango string) []float64 {
	r, ok := formula.ParseRangeRef(rango)
	if !ok {
		return nil
	}
	var out []float64
	for f := r.R1; f <= min(r.R2, MaxFilas-1); f++ {
		for c := r.C1; c <= min(r.C2, MaxColumnas-1); c++ {
			x, _ := l.Valor(c, f).(float64)
			if math.IsNaN(x) || math.IsInf(x, 0) {
				x = 0
			}
			out = append(out, x)
		}
	}
	return out
}

// Minigraficos son los de la hoja activa.
func (l *Libro) Minigraficos() []Minigrafico { return l.h().minis }

// minigraficosPorCelda es `sparkByCell`: el de cada celda anfitriona (el último gana).
func (l *Libro) minigraficosPorCelda() map[Celda]Minigrafico {
	if len(l.h().minis) == 0 {
		return nil
	}
	out := map[Celda]Minigrafico{}
	for _, m := range l.h().minis {
		if k, ok := celdaDe(m.Cell); ok {
			out[k] = m
		}
	}
	return out
}

// AnadirMinigrafico es `sparkadd`: uno por celda, así que sustituye al que hubiera.
func (l *Libro) AnadirMinigrafico(crudo minigraficoCrudo) bool {
	m, ok := crudo.Sanear()
	if !ok {
		return false
	}
	l.anotar()
	h := l.h()
	h.minis = append(slices.DeleteFunc(slices.Clone(h.minis), func(x Minigrafico) bool { return x.Cell == m.Cell }), m)
	l.version++
	return true
}

// QuitarMinigrafico es `sparkdel`: el de esa celda anfitriona.
func (l *Libro) QuitarMinigrafico(celda string) bool {
	h := l.h()
	lista := slices.DeleteFunc(slices.Clone(h.minis), func(x Minigrafico) bool { return x.Cell == celda })
	if len(lista) == len(h.minis) {
		return false
	}
	l.anotar()
	if len(lista) == 0 {
		lista = nil
	}
	l.h().minis = lista
	l.version++
	return true
}

// pintarMinigrafico coloca el de la celda: `width="100%" height="18"` en la caja de
// contenido, arriba del todo.
func (rr *rejillaRenderer) pintarMinigrafico(r *rasterSVG, m Minigrafico, x, y, anchoRelleno, z float32) {
	margen := MargenCelda * z
	ancho := (anchoRelleno - 2*margen) / z
	if ancho <= 0 {
		r.raster.Hide()
		return
	}
	r.poner(svgMinigrafico(rr.r.L.valoresMinigrafico(m.Range), m.Type, m.Color, float64(ancho)))
	r.raster.Move(fyne.NewPos(x+margen, y))
	r.raster.Resize(fyne.NewSize(ancho*z, float32(altoMini)*z))
	r.raster.Show()
}
