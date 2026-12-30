// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
)

const rutaVectoresSangria = "../../../frontend/packages/office/test/vectores/docus-sangria.json"

// TestSangriaSegunLosVectores: «Aumentar/Disminuir sangría» deja el mismo documento en la web y aquí,
// también en los que traen la sangría que ponía el navegador.
func TestSangriaSegunLosVectores(t *testing.T) {
	datos, err := os.ReadFile(rutaVectoresSangria)
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Version int    `json:"version"`
		Nota    string `json:"nota"`
		Casos   []struct {
			Nombre string `json:"nombre"`
			Antes  string `json:"antes"`
			Desde  int    `json:"desde"`
			Hasta  int    `json:"hasta"`
			Menos  bool   `json:"menos,omitempty"`
			Margen int    `json:"margen"`
			Sale   string `json:"sale"`
		} `json:"casos"`
	}
	if err := json.Unmarshal(datos, &v); err != nil || len(v.Casos) == 0 {
		t.Fatalf("sin vectores: %v", err)
	}
	escribir := os.Getenv("SYTUE_ACTUALIZAR") == "1" // y después, leer el diff del JSON
	for i := range v.Casos {
		c := &v.Casos[i]
		t.Run(c.Nombre, func(t *testing.T) {
			f := folioCon(t, c.Antes)
			f.mover(punto{c.Desde, 0}, false)
			f.mover(punto{c.Hasta, 1}, true)
			margen := int(f.bloques[c.Desde].Base.MargenIzq)
			orden := editor.MasSangria
			if c.Menos {
				orden = editor.MenosSangria
			}
			f.Mandar(orden, "")
			sale := f.doc.HTML()
			if escribir {
				c.Margen, c.Sale = margen, sale
				return
			}
			if margen != c.Margen || sale != c.Sale {
				t.Errorf("%d: %s\nquiero %d: %s", margen, sale, c.Margen, c.Sale)
			}
			f.deshacer()
			if got := f.doc.HTML(); got != rico.Parse(c.Antes).HTML() {
				t.Errorf("deshacer: %s", got)
			}
		})
	}
	if escribir {
		var b bytes.Buffer
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(false)
		e.SetIndent("", "  ")
		if err := e.Encode(v); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(rutaVectoresSangria, b.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
