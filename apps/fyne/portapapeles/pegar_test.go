// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package portapapeles

import (
	"context"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// Pegar en un campo: unos ficheros se los queda, y un texto entra como siempre, sin esperar a
// nadie si no puede ser una lista de ficheros.
//
// VISTO EN ROJO (24-12-2026) sin mirar antes el texto: con «hola» también se preguntaba
// por los ficheros, y en Linux eso tarda más que un Intro.
func TestPegarEnUnCampoQueAdmiteFicheros(t *testing.T) {
	test.NewTempApp(t)
	for _, c := range []struct {
		aparte bool
		texto  string
		hay    []string
		quiero string
	}{
		{false, "acta.pdf", []string{"/x/acta.pdf"}, "ficheros"},
		{false, "acta.pdf", nil, "campo"},
		{true, "/x/acta.pdf\n/x/b", []string{"/x/acta.pdf", "/x/b"}, "ficheros"},
		{true, "file:///x/acta.pdf\r\n", []string{"/x/acta.pdf"}, "ficheros"},
		{true, "", []string{"/x/acta.pdf"}, "ficheros"},
		{true, "/usr/bin/env", nil, "luego"},
		{true, "hola", []string{"/x/no-se-mira"}, "campo"},
		{true, "/x/a\ny otra línea", []string{"/x/no-se-mira"}, "campo"},
	} {
		hecho := make(chan string, 1)
		var rutas []string
		if !pegarEnCampo(c.aparte, func(context.Context) []string { return c.hay }, c.texto,
			func(rs []string) { rutas = rs; hecho <- "ficheros" }, func() { hecho <- "luego" }) {
			hecho <- "campo"
		}
		// Lo leído aparte vuelve por la cola del hilo de la interfaz, que aquí es esta prueba.
		got, fin := "", time.Now().Add(10*time.Second)
		for got == "" && time.Now().Before(fin) {
			fyne.DoAndWait(func() {})
			select {
			case got = <-hecho:
			case <-time.After(time.Millisecond):
			}
		}
		if got != c.quiero || (got == "ficheros" && !slices.Equal(rutas, c.hay)) {
			t.Errorf("aparte=%v %q: %s %q, quiero %s", c.aparte, c.texto, got, rutas, c.quiero)
		}
	}
}
