// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

const glifosDeLaWeb = "../../../frontend/apps/photos/src/editor/glifos-de-formas.json"

var unNumero = regexp.MustCompile(`\d*\.\d+`)

// TestLasFormasSeDibujanEnElSelectorComoSon: el dibujo de cada una sale de quien las pinta, y la web lleva la
// copia. Para rehacerla: `ACTUALIZAR_GLIFOS=1 go test -tags goolm ./apps/photos -run Selector`.
func TestLasFormasSeDibujanEnElSelectorComoSon(t *testing.T) {
	son := map[string]string{}
	for i := range catalogo().Formas.Cuales {
		f := &catalogo().Formas.Cuales[i]
		son[f.ID] = unNumero.ReplaceAllStringFunc(glifoDeForma(f), func(s string) string {
			v, _ := strconv.ParseFloat(s, 64)
			corto, _ := strconv.ParseFloat(strconv.FormatFloat(v, 'f', 3, 64), 64)
			return strconv.FormatFloat(corto, 'f', -1, 64)
		})
		if son[f.ID] == "" {
			t.Errorf("%s no tiene dibujo", f.ID)
		}
	}
	if os.Getenv("ACTUALIZAR_GLIFOS") != "" {
		b, err := json.MarshalIndent(son, "", "  ")
		if err == nil {
			err = os.WriteFile(glifosDeLaWeb, append(b, '\n'), 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(glifosDeLaWeb)
	if err != nil {
		t.Fatal(err)
	}
	var web map[string]string
	if err := json.Unmarshal(b, &web); err != nil {
		t.Fatal(err)
	}
	if len(web) != len(son) {
		t.Errorf("la web tiene %d dibujos, y hay %d formas", len(web), len(son))
	}
	for id, d := range son {
		if web[id] != d {
			t.Errorf("%s: la web dibuja %q, y es %q", id, web[id], d)
		}
	}
}

// TestLasFormasDelCatalogoSeDejanGuardar: con lo que empieza cada una, y con los dos extremos de cada mando.
func TestLasFormasDelCatalogoSeDejanGuardar(t *testing.T) {
	c := catalogo().Formas
	vale := func(que string, p model.Paso) {
		t.Helper()
		if err := (model.Receta{Version: 1, Pasos: []model.Paso{p}}).Valida(); err != nil {
			t.Errorf("%s: %v", que, err)
		}
	}
	for i := range c.Cuales {
		f := &c.Cuales[i]
		p := conParams(f.paso(), map[string]float64{"x": 0.5, "y": 0.5, "ancho": 0.4})
		vale(f.ID, p)
		vale(f.ID+" con su estilo", conParams(p, c.Estilo))
		mandos := c.Figuras[f.Figura]
		for _, g := range c.Grupos {
			mandos = append(mandos[:len(mandos):len(mandos)], g.Mandos...)
		}
		for _, m := range mandos {
			for _, v := range extremosDe(&m) {
				vale(f.ID+" "+m.P, conParams(p, map[string]float64{m.P: v}))
			}
		}
	}
}

func extremosDe(m *mandoDeCapa) []float64 {
	switch {
	case m.Medida != "": // no es el parámetro, sino una cuenta con él
		return nil
	case m.Que == mandoDeslizador:
		return m.Limites[:]
	case m.Que == mandoLista:
		return []float64{0, float64(len(m.Opciones) - 1)}
	case m.Que == mandoInterruptor:
		return []float64{0, 1}
	}
	return nil
}
