// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package tablas

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

func escrito(a Aspecto) string {
	raya := func(r Raya) string {
		if r.Px == 0 {
			return ""
		}
		return strconv.Itoa(r.Px) + " " + r.Color
	}
	negrita := ""
	if a.Negrita {
		negrita = "n"
	}
	return strings.Join([]string{a.Fondo, a.Tinta, negrita, raya(a.Bordes[0]), raya(a.Bordes[1]), raya(a.Bordes[2]), raya(a.Bordes[3])}, "|")
}

// TestLosVectoresDeLaWeb: el estilo, su orden y el aspecto de cada celda salen igual que en la web.
func TestLosVectoresDeLaWeb(t *testing.T) {
	var v struct {
		Atributos []struct{ V, Escrito string }
		Ordenes   []struct {
			Orden, De, Da string
			Vale          bool
		}
		Tablas []struct {
			Estilo          string
			Filas, Columnas int
			Celdas          [][4]int
			Da              []string
		}
	}
	if err := json.Unmarshal([]byte(webref.Read(t, "apps/frontend/packages/office/test/vectores/tablas.json")), &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Atributos) == 0 || len(v.Ordenes) == 0 || len(v.Tablas) == 0 {
		t.Fatal("no hay casos")
	}
	for _, c := range v.Atributos {
		if got := Leer(c.V).String(); got != c.Escrito {
			t.Errorf("%q se lee %q y es %q", c.V, got, c.Escrito)
		}
	}
	for _, c := range v.Ordenes {
		e, ok := Leer(c.De).ConOrden(c.Orden)
		if ok != c.Vale || ok && e.String() != c.Da {
			t.Errorf("%q sobre %q da %q (%v) y es %q (%v)", c.Orden, c.De, e, ok, c.Da, c.Vale)
		}
	}
	for _, c := range v.Tablas {
		sitios := make([]Sitio, 0, len(c.Celdas))
		for _, s := range c.Celdas {
			sitios = append(sitios, Sitio{s[0], s[1], s[2], s[3]})
		}
		e := Leer(c.Estilo)
		for k, a := range e.Aspectos(sitios, c.Filas, c.Columnas) {
			if got := escrito(a); got != c.Da[k] {
				t.Errorf("%s, celda %v: %q y es %q", c.Estilo, c.Celdas[k], got, c.Da[k])
			}
			if !e.EsFondo(a.Fondo) || !e.EsTinta(a.Tinta) {
				t.Errorf("%s: sus colores %q y %q no son suyos", c.Estilo, a.Fondo, a.Tinta)
			}
		}
	}
	if e := Leer("media-blue"); e.EsFondo("FEF08A") || e.EsTinta("DC2626") {
		t.Error("un color puesto a mano no es del estilo")
	}
}
