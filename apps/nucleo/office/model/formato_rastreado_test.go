// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

const rutaVectoresFormato = "../../../frontend/packages/office/test/vectores/docus-formato-rastreado.json"

type vectoresFormato struct {
	Version int    `json:"version"`
	Nota    string `json:"nota"`
	Casos   []struct {
		Nombre    string `json:"nombre"`
		Antes     string `json:"antes"`
		Despues   string `json:"despues"`
		Luego     string `json:"luego,omitempty"`
		Sale      string `json:"sale"`
		Rechazado string `json:"rechazado"`
	} `json:"casos"`
}

func TestRastrearFormatoSegunLosVectores(t *testing.T) {
	t.Parallel()
	datos, err := os.ReadFile(rutaVectoresFormato)
	if err != nil {
		t.Fatal(err)
	}
	var v vectoresFormato
	if err := json.Unmarshal(datos, &v); err != nil || len(v.Casos) == 0 {
		t.Fatalf("sin vectores: %v", err)
	}
	escribir := os.Getenv("SYTUE_ACTUALIZAR") == "1" // y después, leer el diff del JSON
	for i, c := range v.Casos {
		t.Run(c.Nombre, func(t *testing.T) {
			raiz := raizCruda(c.Despues)
			RastrearFormato(raizCruda(c.Antes), raiz, autorPrueba)
			sale := pintado(raiz)
			if c.Luego != "" { // en el primer bloque
				b := raiz.FirstChild
				for b.FirstChild != nil {
					b.RemoveChild(b.FirstChild)
				}
				nuevo := raizCruda(c.Luego)
				for h := nuevo.FirstChild; h != nil; h = nuevo.FirstChild {
					nuevo.RemoveChild(h)
					b.AppendChild(h)
				}
			}
			for _, m := range Marcas(raiz) {
				if ClaseDeMarca(m) == MarcaFormato {
					ResolverMarca(m, false)
				}
			}
			rechazado := pintado(raiz)
			if escribir {
				v.Casos[i].Sale, v.Casos[i].Rechazado = sale, rechazado
				return
			}
			if sale != c.Sale {
				t.Errorf("sale:\n%s\n%s", sale, c.Sale)
			}
			if rechazado != c.Rechazado {
				t.Errorf("rechazado:\n%s\n%s", rechazado, c.Rechazado)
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
		if err := os.WriteFile(rutaVectoresFormato, b.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// TestLaMarcaConFormatoDentroCuenta: una palabra en negrita dentro de una inserción no la deja sin
// poder aceptarse.
func TestLaMarcaConFormatoDentroCuenta(t *testing.T) {
	t.Parallel()
	const doc = `<p>a<ins data-track="">h<b>ol</b>a</ins>b<del data-track=""><i>c</i></del></p>`
	raiz := raizCruda(doc)
	if n := len(Marcas(raiz)); n != 2 {
		t.Fatalf("%d marcas", n)
	}
	if got := resolverTodas(doc, true); got != "<p>ah<b>ol</b>ab</p>" {
		t.Errorf("aceptar: %s", got)
	}
	if got := resolverTodas(doc, false); got != "<p>ab<i>c</i></p>" {
		t.Errorf("rechazar: %s", got)
	}
}
