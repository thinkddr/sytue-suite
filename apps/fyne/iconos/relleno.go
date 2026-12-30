// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package iconos

import (
	"fmt"
	"image/color"
	"math"
	"strconv"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// RellenoDeRuta es un glifo de SOLO relleno: `<svg fill="currentColor"><path d/></svg>`
// sin trazo, como el play y la pausa del pase de Sytue Photos.
//
// No es TrazoDeRutaRelleno: ese traza además el contorno con el grosor de `Glifo`, que
// engorda la forma —un triángulo de play que en la web mide 12×14 salía más grande—.
func RellenoDeRuta(d string, lado float32, c color.NRGBA) *Dibujo {
	if d == "" {
		panic("iconos: RellenoDeRuta sin ruta")
	}
	return nuevoDibujo(lado, c, func(p pintura) []byte {
		c := p.tinta
		return fmt.Appendf(nil,
			`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d">`+
				`<path d="%s" fill="#%02x%02x%02x" fill-opacity="%.4f"/></svg>`,
			rejilla, rejilla, rejilla, rejilla, d, c.R, c.G, c.B, float32(c.A)/255)
	})
}

// numeroDeFigura es cada una de las coordenadas de un camino en partes de uno.
var numeroDeFigura = expresion.Perezosa(`-?\d*\.?\d+`)

// DeFigura es el dibujo de una de las formas de Sytue Photos, que viene en un cuadrado de lado uno y con
// todas sus coordenadas absolutas: relleno por la regla par-impar, o solo su línea. Es el
// `viewBox="-0.06 -0.06 1.12 1.12"` de `SelectorDeFigura.tsx`, con la rejilla mil veces más fina: `oksvg`
// redondea las coordenadas a 1/64.
func DeFigura(d string, soloLinea bool, lado float32, c color.NRGBA) *Dibujo {
	d = numeroDeFigura.ReplaceAllStringFunc(d, func(n string) string {
		v, _ := strconv.ParseFloat(n, 64)
		return strconv.FormatFloat(math.Round(v*1000)+60, 'f', -1, 64)
	})
	return nuevoDibujo(lado, c, func(p pintura) []byte {
		tono := fmt.Sprintf(`"#%02x%02x%02x"`, p.tinta.R, p.tinta.G, p.tinta.B)
		tapa := float32(p.tinta.A) / 255
		como := fmt.Sprintf(`fill=%s fill-opacity="%.4f" fill-rule="evenodd"`, tono, tapa)
		if soloLinea {
			como = fmt.Sprintf(`fill="none" stroke=%s stroke-opacity="%.4f" stroke-width="80"`, tono, tapa)
		}
		return fmt.Appendf(nil, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1120 1120" width="1120" height="1120"><path d="%s" %s/></svg>`, d, como)
	})
}
