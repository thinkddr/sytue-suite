// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package puntas

import (
	"encoding/json"
	"os"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

const deEditar = "testdata/editar.json"

// Los mismos que pasa `editor/punta.test.ts`. Con ACTUALIZAR_EDITAR=1 se escribe lo que queda, que hay
// que leer antes de darlo por bueno.
func TestUnPincelSeCambiaIgualQueEnLaWeb(t *testing.T) {
	crudo, err := os.ReadFile(deEditar)
	if err != nil {
		t.Fatal(err)
	}
	var casos []struct {
		Que    string             `json:"que"`
		Punta  model.Punta        `json:"punta"`
		Orden  string             `json:"orden"`
		Cual   int                `json:"cual"`
		Params map[string]float64 `json:"params,omitempty"`
		Varia  *model.Variacion   `json:"varia,omitempty"`
		Curva  []float64          `json:"curva,omitempty"`
		Texto  string             `json:"texto,omitempty"`
		I      int                `json:"i,omitempty"`
		Queda  model.Punta        `json:"queda"`
	}
	if err := json.Unmarshal(crudo, &casos); err != nil {
		t.Fatal(err)
	}
	actualizar := os.Getenv("ACTUALIZAR_EDITAR") != ""
	for i := range casos {
		c := &casos[i]
		antes := enTexto(t, c.Punta)
		var p model.Punta
		switch c.Orden {
		case "params":
			p = ConParams(c.Punta, c.Cual, c.Params)
		case "varia":
			p = ConVariacion(c.Punta, c.Cual, *c.Varia)
		case "mojado":
			p = ConMojado(c.Punta, c.Cual, c.Curva)
		case "mezcla":
			p = ConMezcla(c.Punta, c.Cual, c.Texto)
		case "otra":
			p = ConOtra(c.Punta)
		case "sinOtra":
			p = SinOtra(c.Punta, c.Cual)
		case "serie":
			p = ConSerie(c.Punta, c.Cual, c.Texto)
		case "sinDibujo":
			p = SinDibujo(c.Punta, c.Cual, c.I)
		case "papel":
			p = SobrePapel(c.Punta, c.Cual, c.Texto)
		default:
			t.Fatalf("no se sabe qué es %q", c.Orden)
		}
		if err := p.Valida(); err != nil {
			t.Errorf("%s: %v", c.Que, err)
		}
		if actualizar {
			c.Queda = p
		}
		if a, b := enTexto(t, p), enTexto(t, c.Queda); a != b {
			t.Errorf("%s:\n%s\ny tocaba\n%s", c.Que, a, b)
		}
		if enTexto(t, c.Punta) != antes {
			t.Errorf("%s: ha cambiado la que se le ha dado", c.Que)
		}
	}
	if actualizar {
		b, _ := json.MarshalIndent(casos, "", " ")
		if err := os.WriteFile(deEditar, append(b, '\n'), 0o644); err != nil { //nolint:gosec // un fichero del repositorio
			t.Fatal(err)
		}
	}
}
