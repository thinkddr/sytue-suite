// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestLaPortadaVaYVuelveDeWord: cada diseño, en el control de contenido de las portadas de Word, y de vuelta
// con su salto en su sitio.
func TestLaPortadaVaYVuelveDeWord(t *testing.T) {
	t.Parallel()
	var casos []struct {
		Que, Queda string
		Valor      any
	}
	if err := json.Unmarshal([]byte(webref.Read(t, "apps/frontend/packages/office/test/vectores/docus-portadas.json")), &casos); err != nil {
		t.Fatal(err)
	}
	for _, c := range casos {
		if c.Valor == "" {
			continue
		}
		partes, vuelta := idaYVueltaDocx(t, "Portada", c.Queda)
		xml := partes["word/document.xml"]
		abre, cierra := strings.Index(xml, abrirPortadaDocx), strings.Index(xml, cerrarProteccionDocx)
		salto := strings.Index(xml, `<w:br w:type="page"/>`)
		if abre < 0 || salto < abre || cierra < salto || strings.Count(xml, "<w:sdt>") != 1 {
			t.Errorf("%s: el control va en %d, el salto en %d y acaba en %d", c.Que, abre, salto, cierra)
		}
		antes, _, hay := strings.Cut(vuelta, HTMLSaltoDePortada)
		if !hay || strings.Contains(antes, "<h1") || strings.Contains(antes, "<h2") || !strings.Contains(antes, "<p") {
			t.Errorf("%s: vuelve\n%s", c.Que, vuelta)
		}
	}
}

// TestUnSaltoCorrienteNoEsUnaPortada, ni el que tiene delante unas columnas, que no caben en el control.
func TestUnSaltoCorrienteNoEsUnaPortada(t *testing.T) {
	t.Parallel()
	for _, h := range []string{
		`<p>Uno</p>` + htmlSaltoPagina + `<p>Dos</p>`,
		dosColumnas + `<p>a</p><p>b</p></div>` + HTMLSaltoDePortada + `<p>Dos</p>`,
	} {
		if partes, _ := idaYVueltaDocx(t, "Portada", h); strings.Contains(partes["word/document.xml"], "<w:sdt>") {
			t.Errorf("%s lleva un control de contenido", h)
		}
	}
}
