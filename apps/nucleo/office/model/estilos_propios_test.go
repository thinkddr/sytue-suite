// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

const rutaVectoresEstilos = "../../../frontend/packages/office/test/vectores/docus-estilos.json"

// Los vectores de los estilos propios: los recorren este paquete y la web (docs-estilos.test.ts).
type vectoresEstilos struct {
	Version int    `json:"version"`
	Nota    string `json:"nota"`
	Leer    []struct {
		Nombre string `json:"nombre"`
		Capa   string `json:"capa"`
		Sale   string `json:"sale"`
	} `json:"leer"`
	// Valores son una propiedad de un estilo: la que tiene, y su CSS al ponerle otra.
	Valores []struct {
		Nombre  string          `json:"nombre"`
		Estilos json.RawMessage `json:"estilos"`
		ID      string          `json:"id"`
		Prop    string          `json:"prop"`
		Valor   string          `json:"valor"`
		Pone    string          `json:"pone"`
		CSS     string          `json:"css"`
	} `json:"valores"`
	Casos []struct {
		Nombre string `json:"nombre"`
		// Que es «poner» (el estilo ID a cada bloque), «reaplicar» (de Estilos a Ahora), «borrar» (ID)
		// o «crear» (uno llamado ID con el formato del primer bloque, y ponérselo).
		Que     string          `json:"que"`
		Estilos json.RawMessage `json:"estilos"`
		Ahora   json.RawMessage `json:"ahora,omitempty"`
		ID      string          `json:"id,omitempty"`
		Entra   string          `json:"entra"`
		Sale    string          `json:"sale"`
		// Quedan son los estilos después.
		Quedan string `json:"quedan"`
	} `json:"casos"`
}

func TestEstilosPropiosSegunLosVectores(t *testing.T) {
	t.Parallel()
	datos, err := os.ReadFile(rutaVectoresEstilos)
	if err != nil {
		t.Fatal(err)
	}
	var v vectoresEstilos
	if err := json.Unmarshal(datos, &v); err != nil || len(v.Casos) == 0 {
		t.Fatalf("sin vectores: %v", err)
	}
	escribir := os.Getenv("SYTUE_ACTUALIZAR") == "1" // y después, leer el diff del JSON
	for i, c := range v.Leer {
		got := LeerEstilos(c.Capa).JSON()
		if escribir {
			v.Leer[i].Sale = got
		} else if got != c.Sale {
			t.Errorf("leer %s:\n%s\ny se esperaba\n%s", c.Nombre, got, c.Sale)
		}
	}
	for i, c := range v.Valores {
		es := LeerEstilos(string(c.Estilos))
		valor, css := es.Valor(c.ID, c.Prop), es.ConValor(c.ID, c.Prop, c.Pone)
		if escribir {
			v.Valores[i].Valor, v.Valores[i].CSS = valor, css
		} else if valor != c.Valor || css != c.CSS {
			t.Errorf("%s: %q y %q, y se esperaba %q y %q", c.Nombre, valor, css, c.Valor, c.CSS)
		}
	}
	for i, c := range v.Casos {
		raiz, es := raizCruda(c.Entra), LeerEstilos(string(c.Estilos))
		quedan := es
		switch c.Que {
		case "poner":
			for n := raiz.FirstChild; n != nil; n = n.NextSibling {
				if n.Type == html.ElementNode {
					es.PonerEstilo(n, c.ID)
				}
			}
		case "reaplicar":
			quedan = LeerEstilos(string(c.Ahora))
			ReaplicarEstilos(raiz, es, quedan, func(n *html.Node) bool { return n.Parent != raiz && hasAttr(n.Parent, atrSeccion) })
		case "borrar":
			quedan = es.Sin(c.ID)
			ReaplicarEstilos(raiz, es, quedan, nil)
		case "crear":
			n := raiz.FirstChild
			e := EstiloPropio{ID: es.NuevoID(c.ID), Nombre: c.ID, Tipo: DeParrafo, Base: es.EstiloDeBloque(n)}
			e.CSS = es.Frente(FormatoDeBloque(n), e.Base)
			quedan = append(quedan, e)
			AbsorberLetra(n)
			quedan.PonerEstilo(n, e.ID)
		default:
			t.Fatalf("%s: %q", c.Nombre, c.Que)
		}
		got := pintado(raiz)
		if escribir {
			v.Casos[i].Sale, v.Casos[i].Quedan = got, quedan.JSON()
			continue
		}
		if got != c.Sale {
			t.Errorf("%s:\n%s\ny se esperaba\n%s", c.Nombre, got, c.Sale)
		}
		if quedan.JSON() != c.Quedan {
			t.Errorf("%s: quedan\n%s\ny se esperaba\n%s", c.Nombre, quedan.JSON(), c.Quedan)
		}
	}
	if !escribir {
		return
	}
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rutaVectoresEstilos, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
