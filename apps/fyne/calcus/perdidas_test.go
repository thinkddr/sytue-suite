// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestSeDiceLoQueElFicheroTraia: una vez, y al guardar no se olvida.
func TestSeDiceLoQueElFicheroTraia(t *testing.T) {
	c := lienzoTraducido(t)
	var avisos []string
	c.AlAviso = func(_ ui.TonoAviso, _, detalle string) { avisos = append(avisos, detalle) }
	const libro = `{"active":0,"lost":["print","macros","otra"],"sheets":[{"name":"H","cells":{"A1":"1"}}]}`
	for range 2 {
		if !c.Cargar(libro) {
			t.Fatal("no se entiende")
		}
	}
	if len(avisos) != 1 || !strings.Contains(avisos[0], "las macros y los saltos de página puestos a mano") {
		t.Errorf("%q", avisos)
	}
	if s := c.Serializar(); !strings.Contains(s, `"lost":["macros","print"]`) {
		t.Error(s)
	}
}

// TestLasMacrosDeSuFichero: se dice que no se ejecutan, y lo que las ata a sus hojas va y vuelve; una
// hoja duplicada no lleva el código de la suya.
func TestLasMacrosDeSuFichero(t *testing.T) {
	c := lienzoTraducido(t)
	var avisos []string
	c.AlAviso = func(tono ui.TonoAviso, titulo, detalle string) {
		if tono == ui.AvisoInfo {
			avisos = append(avisos, titulo+". "+detalle)
		}
	}
	const libro = `{"active":0,"macros":true,"codeName":"EsteLibro","sheets":[{"name":"H","codeName":"Hoja1","cells":{"A1":"1"}}]}`
	for range 2 {
		if !c.Cargar(libro) {
			t.Fatal("no se entiende")
		}
	}
	if len(avisos) != 1 || avisos[0] != c.t("sheet.macros.title", nil)+". "+c.t("sheet.macros.detail", nil) {
		t.Errorf("%q", avisos)
	}
	c.DuplicarHoja()
	s := c.Serializar()
	if !strings.Contains(s, `"macros":true,"codeName":"EsteLibro"`) || strings.Count(s, `"codeName":"Hoja1"`) != 1 || c.Libro.f.hojas[1].codigo != "" {
		t.Error(s)
	}
}

// TestLoQueNoSePodriaGuardarNoEntra: pegar una tabla más grande de lo que el servicio acepta se
// deshace y se dice; una que cabe, entra.
func TestLoQueNoSePodriaGuardarNoEntra(t *testing.T) {
	c := lienzoTraducido(t)
	aviso := ""
	c.AlAviso = func(_ ui.TonoAviso, _, detalle string) { aviso = detalle }
	c.Cargar(`{"active":0,"sheets":[{"name":"H","cells":{"A1":"1"}}]}`)
	r := c.Rejilla
	fila := strings.Repeat("x", 99) + "\n"
	r.Seleccionar(0, 2, false)
	r.Pegar(strings.Repeat(fila, 3000), false)
	if aviso != "" || c.Libro.Texto(0, 3001) == "" {
		t.Errorf("300 kB no caben: %q", aviso)
	}
	r.Seleccionar(1, 2, false)
	r.Pegar(strings.Repeat(fila, 9000), false)
	if aviso != c.t("sheet.msg.bookTooBig", nil) || c.Libro.Texto(1, 2) != "" || c.Libro.PuedeRehacer() {
		t.Errorf("aviso %q, B3 %q", aviso, c.Libro.Texto(1, 2))
	}
	if c.Libro.Texto(0, 3001) == "" || c.Libro.Texto(0, 0) != "1" {
		t.Error("se ha ido lo que ya estaba")
	}
}
