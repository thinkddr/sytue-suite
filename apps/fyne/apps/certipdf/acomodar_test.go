// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"testing"
)

// Los mismos casos que `acomodar.test.ts`.
func TestAcomodar(t *testing.T) {
	hoja := Pagina{Ancho: 200, Alto: 100}
	cajas := []CajaSVG{{10, 10, 40, 10}, {150, 60, 20, 30}, {60, 20, 30, 20}}
	quiero := map[string][]CajaSVG{
		"alinear-left":    {{10, 10, 40, 10}, {10, 60, 20, 30}, {10, 20, 30, 20}},
		"alinear-hcenter": {{70, 10, 40, 10}, {80, 60, 20, 30}, {75, 20, 30, 20}},
		"alinear-right":   {{130, 10, 40, 10}, {150, 60, 20, 30}, {140, 20, 30, 20}},
		"alinear-top":     {{10, 10, 40, 10}, {150, 10, 20, 30}, {60, 10, 30, 20}},
		"alinear-vmiddle": {{10, 45, 40, 10}, {150, 35, 20, 30}, {60, 40, 30, 20}},
		"alinear-bottom":  {{10, 80, 40, 10}, {150, 60, 20, 30}, {60, 70, 30, 20}},
		"igualar-ancho":   {{10, 10, 40, 10}, {150, 60, 40, 30}, {60, 20, 40, 20}},
		"igualar-alto":    {{10, 10, 40, 10}, {150, 60, 20, 10}, {60, 20, 30, 10}},
		"igualar-todo":    {{10, 10, 40, 10}, {150, 60, 40, 10}, {60, 20, 40, 10}},
		"repartir-h":      {{10, 10, 40, 10}, {150, 60, 20, 30}, {85, 20, 30, 20}},
		"repartir-v":      {{10, 10, 40, 10}, {150, 60, 20, 30}, {60, 30, 30, 20}},
		"centrar-h":       {{20, 10, 40, 10}, {160, 60, 20, 30}, {70, 20, 30, 20}},
		"centrar-v":       {{10, 10, 40, 10}, {150, 60, 20, 30}, {60, 20, 30, 20}},
	}
	ofrecidos := 0
	for _, g := range acomodos {
		for _, o := range g.ops {
			ofrecidos++
			if quedan := acomodar(hoja, cajas, o.valor); !slices.Equal(quedan, quiero[o.valor]) {
				t.Errorf("%s: quedan %v, quiero %v", o.valor, quedan, quiero[o.valor])
			}
		}
	}
	if ofrecidos != len(quiero) {
		t.Errorf("se ofrecen %d", ofrecidos)
	}
	sinIgualar := 0
	for _, g := range acomodosSinIgualar {
		sinIgualar += len(g.ops)
	}
	if sinIgualar != ofrecidos-3 {
		t.Errorf("sin igualar se ofrecen %d", sinIgualar)
	}
	// En la página se centran juntas.
	arriba := []CajaSVG{{0, 0, 60, 20}, {70, 30, 20, 10}}
	if q := acomodar(hoja, arriba, "centrar-v"); !slices.Equal(q, []CajaSVG{{0, 30, 60, 20}, {70, 60, 20, 10}}) {
		t.Errorf("quedan en %v", q)
	}
	// Al repartir las que empiezan a la vez, la más estrecha va delante.
	if q := acomodar(hoja, []CajaSVG{{10, 0, 40, 9}, {10, 0, 20, 9}, {100, 0, 20, 9}}, "repartir-h"); !slices.Equal(q, []CajaSVG{{45, 0, 40, 9}, {10, 0, 20, 9}, {100, 0, 20, 9}}) {
		t.Errorf("empezando a la vez quedan en %v", q)
	}
	if e := envolvente(cajas); e != (CajaSVG{10, 10, 160, 80}) {
		t.Errorf("las abarca %v", e)
	}
	// Al igualarla, una caja no se sale de la página.
	if q := acomodar(hoja, []CajaSVG{{0, 0, 60, 50}, {180, 90, 20, 10}}, "igualar-todo"); q[1] != (CajaSVG{140, 50, 60, 50}) {
		t.Errorf("queda en %v", q[1])
	}
}
