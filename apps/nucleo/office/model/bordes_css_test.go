// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"
	"testing"
)

// TestLosBordesQueJuntaUnNavegador: la forma en que Chromium y WebKit reescriben los bordes de una caja
// se lee lado a lado, y lo que ya venía así no cambia.
func TestLosBordesQueJuntaUnNavegador(t *testing.T) {
	t.Parallel()
	for css, quiero := range map[string]string{
		"border: 1px solid #abc":                       "border:1px solid #abc",
		"border-top: 2px solid rgb(37, 99, 235)":       "border-top:2px solid #2563EB",
		"border-collapse: collapse; border-radius:4px": "border-collapse:collapse;border-radius:4px",
		"border-width: 1px medium; color: red; border-style: solid none; border-color: rgb(21, 128, 61) currentcolor": "color:red;border-top:1px solid #15803D;border-right:none;border-bottom:1px solid #15803D;border-left:none",
		"border-width: 1px; border-style: solid; border-color: #DC2626; border-image: initial":                        "border-image:initial;border:1px solid #DC2626",
		"border-width: 1px 2px 3px; border-style: solid; border-color: currentcolor":                                  "border-top:1px solid;border-right:2px solid;border-bottom:3px solid;border-left:2px solid",
		"border: 1px solid #000; border-bottom-style: none":                                                           "border-top:1px solid #000000;border-right:1px solid #000000;border-bottom:none;border-left:1px solid #000000",
		"border-left-width: thick; border-left-style: dashed":                                                         "border-left:5px dashed",
		"border-width: 1px 1px 1px 1px 1px; border-style: solid":                                                      "border:3px solid",
	} {
		var got []string
		for _, d := range declaracionesCSS(css) {
			got = append(got, d[0]+":"+d[1])
		}
		if s := strings.Join(got, ";"); s != quiero {
			t.Errorf("%s\n sale %s\n es   %s", css, s, quiero)
		}
	}
}

// TestUnaTablaTocadaEnLaWebConservaSusBordes: cambiar el fondo de una celda junta sus bordes, y a Word
// llegan los mismos.
func TestUnaTablaTocadaEnLaWebConservaSusBordes(t *testing.T) {
	t.Parallel()
	_, resto := tcPrDocx("background-color: rgb(254, 240, 138); border-width: 1px medium; border-style: solid none; border-color: rgb(21, 128, 61) currentcolor")
	for _, quiero := range []string{`w:fill="FEF08A"`, `<w:top w:val="single" w:sz="6" w:space="0" w:color="15803D"/>`, `<w:left w:val="nil"/>`} {
		if !strings.Contains(resto, quiero) {
			t.Errorf("falta %s en %s", quiero, resto)
		}
	}
}
