// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package formula

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// formatoJSON es un formato como lo escribe la web.
type formatoJSON struct {
	ID        string `json:"id"`
	Decimales *int   `json:"decimals"`
	Mascara   string `json:"mask"`
}

func (f *formatoJSON) entrada() *FormatoDeEntrada {
	if f == nil {
		return nil
	}
	return &FormatoDeEntrada{ID: f.ID, Decimales: f.Decimales, Mascara: f.Mascara}
}

// tecleado es [lo tecleado, lo que se guarda].
type tecleado struct {
	texto string
	deja  Entrada
}

func (c *tecleado) UnmarshalJSON(b []byte) error {
	var e struct {
		Raw     string       `json:"raw"`
		Formato *formatoJSON `json:"formato"`
	}
	err := json.Unmarshal(b, &[2]any{&c.texto, &e})
	c.deja = Entrada{Raw: e.Raw, Formato: e.Formato.entrada()}
	return err
}

// TestLoTecleadoEsLoDeLaWeb: en los 26 idiomas, lo que se guarda al teclear en una celda y lo
// que se enseña al volver a editarla son los mismos que en la web.
func TestLoTecleadoEsLoDeLaWeb(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("testdata/entradas.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos map[string]struct {
		Entradas []tecleado `json:"entradas"`
		Celdas   []struct {
			Raw     string       `json:"raw"`
			Formato *formatoJSON `json:"formato"`
			Visto   string       `json:"visto"`
			Deja    []tecleado   `json:"deja"`
		} `json:"celdas"`
	}
	if err := json.Unmarshal(b, &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos) != 26 {
		t.Fatalf("hay %d idiomas", len(casos))
	}
	for id, x := range casos {
		r := RegionDe(id)
		mira := func(raw string, f *FormatoDeEntrada, c tecleado) {
			if got := EntradaDeCelda(c.texto, raw, f, r, 2026); !reflect.DeepEqual(got, c.deja) {
				t.Errorf("%s: %q sobre %q deja %s; la web, %s", id, c.texto, raw, enJSON(got), enJSON(c.deja))
			}
		}
		for _, c := range x.Entradas {
			mira("", nil, c)
		}
		for _, c := range x.Celdas {
			if got := TextoParaEditar(c.Raw, c.Formato.entrada(), r); got != c.Visto {
				t.Errorf("%s: %q se edita como %q; en la web, %q", id, c.Raw, got, c.Visto)
			}
			for _, d := range c.Deja {
				mira(c.Raw, c.Formato.entrada(), d)
			}
		}
	}
}

func enJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
