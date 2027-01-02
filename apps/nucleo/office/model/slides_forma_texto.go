// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
	"git.sytue.eu/sytue/one/apps/nucleo/office/figuras"
)

// El texto de una forma de Diapos: va dentro de ella, a media altura, como lo escriben los
// exportadores (anchor="ctr"). Su tinta es la de la diapositiva salvo que sobre el relleno no se
// lea: entonces es blanca o negra, la que más contraste (`tintaDeForma` de slides/textoForma.ts).
// Es la regla de un fondo propio (TintaSobreFondoPropio) para un fondo que es la forma.
//
// ponytail: el texto ocupa la caja entera también en una elipse o una estrella; PowerPoint lo mete
// en el rectángulo que la geometría de cada forma le reserva.

// TintaDeForma es la tinta del texto que no dice la suya sobre ese relleno («#RRGGBB», «RRGGBB», o
// lo que no es un color: sin relleno). Devuelve `tinta` tal cual si se lee.
func TintaDeForma(relleno, tinta string) string {
	hex := func(v string) string { return cmp.Or(normalizeColor(v), normalizeColor("#"+v)) }
	if hex(tinta) == "" {
		return tinta
	}
	if t := figuras.TintaSobre(hex(escena.ColorMedio(relleno)), hex(tinta)); t != hex(tinta) {
		return t
	}
	return tinta
}

// tintaPropia es la tinta («RRGGBB») con la que se escribe el texto de una forma que no dice la
// suya, si no es la de la diapositiva; "" si lo es.
func tintaPropia(b slideBox, tinta string) string {
	if b.esLinea() {
		return ""
	}
	if t := normalizeColor(TintaDeForma(shapeColor(b.Fill, shapeFillDefault), tinta)); t != normalizeColor(tinta) {
		return t
	}
	return ""
}

// bloquesDeForma son los bloques del texto de una forma, con su tinta escrita donde haga falta: en
// un fichero no hay regla que la ponga.
func bloquesDeForma(b slideBox, tinta string) []xblock {
	blocks := bloquesDeCaja(b.HTML)
	if t := tintaPropia(b, tinta); t != "" {
		cambiarTinta(blocks, "", t)
	}
	return blocks
}

// sinTintaDeForma quita del texto leído de una forma la tinta que tendría sin decirla.
func sinTintaDeForma(b slideBox, blocks []xblock, tinta string) string {
	t := tintaPropia(b, tinta)
	if t == "" || !strings.Contains(strings.ToUpper(b.HTML), t) {
		return b.HTML
	}
	if !cambiarTinta(blocks, t, "") {
		return b.HTML
	}
	return blocksToHTML(blocks)
}

// cambiarTinta pone la tinta `a` en los tramos que llevan la `de`; dice si había alguno.
func cambiarTinta(blocks []xblock, de, a string) (hay bool) {
	for _, blk := range blocks {
		if blk.para == nil {
			continue
		}
		for i := range blk.para.runs {
			if r := &blk.para.runs[i]; r.link == "" && strings.EqualFold(r.color, de) {
				r.color, hay = a, true
			}
		}
	}
	return hay
}
