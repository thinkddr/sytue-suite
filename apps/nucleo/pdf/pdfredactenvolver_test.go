// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"testing"
)

// El recuadro se pinta aunque el contenido de la página esté roto: un «[» o un
// «<<» sin cerrar se tragaban los recuadros, que se escriben detrás, y un «Q»
// de más deshacía el «q» que envuelve el original, con lo que un «cm»
// posterior los movía (qpdf, content-stream-errors.pdf y terminate-parsing.pdf).
// Un «q» sin cerrar hacía lo mismo al revés: el «Q» del envoltorio cerraba el
// suyo y lo que el original cambió antes seguía puesto (pdf.js, bug1795263.pdf).
// La zona salía en blanco, también en PDFium y en Poppler. Lo de fuera se sigue
// pintando igual. Un BT sin su ET no se traga nada: ahí no hace falta envolver.
func TestCensurarPintaElRecuadroAunqueElContenidoNoSeCierre(t *testing.T) {
	t.Parallel()
	rojo := "1 0 0 rg 0 0 40 40 re f\n"
	for nombre, cola := range map[string]string{
		"array sin cerrar":        "[ /oops\n",
		"diccionario sin cerrar":  "/potato/Abort << sin cerrar\n",
		"cadena sin cerrar":       "(sin cerrar\n",
		"Q de más y un cm":        "Q 0.25 0 0 0.25 0 0 cm\n",
		"texto sin ET":            "BT /F1 12 Tf 10 10 Td\n",
		"un cm y un q sin cerrar": "0.25 0 0 0.25 0 0 cm q\n",
		"dos q sin cerrar":        "q 0.25 0 0 0.25 0 0 cm q 2 0 0 2 0 0 cm q\n",
	} {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			orig := pdfDe200(t, rojo+cola, "/Font << /F1 5 0 R >>", "", helveticaDePrueba)
			salida := redactarOK(t, orig, AreaRedaccion{Pagina: 0, X1: 100, Y1: 100, X2: 150, Y2: 150})
			img := renderPagina(t, salida)
			if r, g, b, _ := img.At(125, 200-125).RGBA(); r>>8 > 40 || g>>8 > 40 || b>>8 > 40 {
				t.Errorf("dentro de la zona = %d,%d,%d; quería negro", r>>8, g>>8, b>>8)
			}
			if r, g, _, _ := img.At(20, 200-20).RGBA(); r>>8 < 200 || g>>8 > 60 {
				t.Errorf("fuera de la zona = %d,%d; quería el rojo de antes", r>>8, g>>8)
			}
		})
	}
}

// Un contenido que se cierra no cambia de forma: va envuelto en q/Q como
// siempre y la página no gana un formulario.
func TestCensurarNoEnvuelveUnContenidoQueSeCierra(t *testing.T) {
	t.Parallel()
	orig := pdfDe200(t, "q 1 0 0 rg 0 0 40 40 re f\nBT /F1 12 Tf 110 120 Td (Juan) Tj ET [(no] es) ]pop\n",
		"/Font << /F1 5 0 R >>", "", helveticaDePrueba)
	salida := redactarOK(t, orig, AreaRedaccion{Pagina: 0, X1: 100, Y1: 100, X2: 150, Y2: 150})
	if bytes.Contains(todoElFichero(t, salida), []byte(nombreContenidoEnvuelto)) {
		t.Error("la página lleva el contenido en un formulario y no hacía falta")
	}
}
