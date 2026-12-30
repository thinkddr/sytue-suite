// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

// TestElEncabezadoSeLeeComoEnLaWeb recorre testdata/encabezado.json, el mismo que la web.
func TestElEncabezadoSeLeeComoEnLaWeb(t *testing.T) {
	datos, err := os.ReadFile("testdata/encabezado.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Nombres [len(CamposZona)]string
		Zonas   []struct {
			Nota, Crudo, Sana, Texto string
			B, I, U                  bool
		}
		Textos []struct {
			Nota, Texto, Zona string
			B, I, U           bool
		}
		Sanear []struct {
			Nota string
			V    any
			Sano json.RawMessage
		}
		Largo struct {
			Trozo  string
			Veces  int
			Largos [3]int
		}
	}
	if err := json.Unmarshal(datos, &v); err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Zonas {
		sana := (Zonas{c.Crudo}).sanas()[0]
		if sana != c.Sana || (Zonas{sana}).sanas()[0] != sana {
			t.Errorf("%s: %q, quiero %q", c.Nota, sana, c.Sana)
		}
		quiero := TextoZona{c.Texto, c.B, c.I, c.U}
		got := TextoDeZona(sana, v.Nombres)
		if got != quiero {
			t.Errorf("%s: se escribe %+v, quiero %+v", c.Nota, got, quiero)
		}
		if vuelta := got.Zona(v.Nombres); vuelta != sana {
			t.Errorf("%s: de vuelta, %q", c.Nota, vuelta)
		}
	}
	for _, c := range v.Textos {
		if got := (TextoZona{c.Texto, c.B, c.I, c.U}).Zona(v.Nombres); got != c.Zona {
			t.Errorf("%s: %q, quiero %q", c.Nota, got, c.Zona)
		}
	}
	for _, c := range v.Sanear {
		out, err := json.Marshal(sanearEncabezado(c.V))
		if err != nil {
			t.Fatal(err)
		}
		var got, quiero any
		if json.Unmarshal(out, &got) != nil || json.Unmarshal(c.Sano, &quiero) != nil || !reflect.DeepEqual(got, quiero) {
			t.Errorf("%s: %s, quiero %s", c.Nota, out, c.Sano)
		}
	}
	largo := strings.Repeat(v.Largo.Trozo, v.Largo.Veces)
	z := Zonas{largo, largo, largo}.sanas()
	for i, s := range z {
		if largoUTF16(s) != v.Largo.Largos[i] {
			t.Errorf("la zona %d mide %d, quiero %d", i, largoUTF16(s), v.Largo.Largos[i])
		}
	}
}

// TestQueEncabezadoLlevaCadaPagina: la primera y las pares, solo si van aparte.
func TestQueEncabezadoLlevaCadaPagina(t *testing.T) {
	todas, primera, pares := Zonas{"todas"}, Zonas{"primera"}, Zonas{"pares"}
	e := &EncabezadoHoja{CabeceraPie: CabeceraPie{Header: todas}}
	if e.De(1, true).Header != todas || e.De(2, false).Header != todas || (*EncabezadoHoja)(nil).De(1, true) != EncabezadoDeSerie {
		t.Error("sin nada aparte, todas llevan lo mismo")
	}
	e.First, e.Even = &CabeceraPie{Header: primera}, &CabeceraPie{Header: pares}
	for _, c := range []struct {
		pagina int
		inicio bool
		quiero Zonas
	}{{1, true, primera}, {2, false, pares}, {3, false, todas}, {4, true, primera}} {
		if got := e.De(c.pagina, c.inicio).Header; got != c.quiero {
			t.Errorf("la página %d: %v, quiero %v", c.pagina, got, c.quiero)
		}
	}
}
