// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
)

const rutaVectoresTabulador = "../../../frontend/packages/office/test/vectores/docus-tabulador.json"

// TestTabSegunLosVectores: Tab deja el mismo documento, y lo mismo elegido, en la web y aquí.
func TestTabSegunLosVectores(t *testing.T) {
	datos, err := os.ReadFile(rutaVectoresTabulador)
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Version int    `json:"version"`
		Nota    string `json:"nota"`
		Casos   []struct {
			Nombre  string `json:"nombre"`
			Antes   string `json:"antes"`
			Desde   [2]int `json:"desde"`
			Hasta   [2]int `json:"hasta"`
			Atras   bool   `json:"atras,omitempty"`
			Sale    string `json:"sale"`
			Elegido string `json:"elegido"`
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
			f.mover(punto{c.Desde[0], c.Desde[1]}, false)
			f.mover(punto{c.Hasta[0], c.Hasta[1]}, true)
			f.mayus = c.Atras
			if !f.pag.AcceptsTab() {
				t.Fatal("escribiendo, Tab es del folio")
			}
			f.pag.TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
			sale, elegido := f.doc.HTML(), ""
			if f.haySeleccion() {
				elegido = strings.ReplaceAll(f.textoSeleccionado(), "\n", "")
			}
			if escribir {
				c.Sale, c.Elegido = sale, elegido
				return
			}
			if sale != c.Sale || elegido != c.Elegido {
				t.Errorf("%s [%s]\nquiero %s [%s]", sale, elegido, c.Sale, c.Elegido)
			}
			if sale == rico.Parse(c.Antes).HTML() {
				return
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
		if err := os.WriteFile(rutaVectoresTabulador, b.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// TestEscapeDejaSalirDelTexto: sin esa salida, el teclado no podría llegar a nada más.
func TestEscapeDejaSalirDelTexto(t *testing.T) {
	f := folioCon(t, "<p>hola</p>")
	f.mover(punto{0, 0}, false)
	f.pag.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if f.pag.AcceptsTab() {
		t.Fatal("tras Escape, Tab es del foco")
	}
	f.pag.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if !f.pag.AcceptsTab() {
		t.Fatal("al seguir escribiendo vuelve a ser del texto")
	}
}

// TestElTabuladorConElControlDeCambios queda insertado, no puesto sin más.
func TestElTabuladorConElControlDeCambios(t *testing.T) {
	f := folioCon(t, "<p>hola</p>")
	f.doc.PonerRastreo(true)
	f.mover(punto{0, 2}, false)
	f.pag.TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
	if got := f.doc.HTML(); !strings.Contains(got, "data-track") || !strings.Contains(got, "\t</ins>") {
		t.Errorf("%s", got)
	}
}
