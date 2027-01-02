// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"slices"
	"strconv"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// Repartir otra vez lo mismo no vuelve a medirlo, y recortar lo que se ha dado no estropea lo guardado.
//
// VISTO EN ROJO sin guardarlo, sin copiarlo al darlo y sin tirar la tanda vieja.
func TestRepartirNoMideDosVecesLoMismo(t *testing.T) {
	const texto = "Un párrafo que no cabe en una línea y se parte en unas cuantas para probarlo"
	quiero := partirEnLineas(texto, tema.TextoSM, Normal, 90)
	if len(quiero) < 4 {
		t.Fatalf("sale en %d líneas", len(quiero))
	}
	p := NuevoParrafo(texto, tema.TextoSM, Normal, "text", tema.Claro).Recortado(2)
	LineasDe(p, 90)
	Repartir(texto, tema.TextoSM, Normal, 90)[0] = "otra cosa"
	if hay := Repartir(texto, tema.TextoSM, Normal, 90); !slices.Equal(hay, quiero) {
		t.Errorf("la segunda vez da %q y no %q", hay, quiero)
	}
	if n := testing.AllocsPerRun(20, func() { Repartir(texto, tema.TextoSM, Normal, 90) }); n > 1 {
		t.Errorf("la segunda vez reserva %v veces", n)
	}
	for i := range 3 * topeRepartos {
		Repartir(strconv.Itoa(i), tema.TextoSM, Normal, 90)
	}
	if n := len(repartos.ultimos) + len(repartos.antes); n > 2*topeRepartos {
		t.Errorf("se guardan %d repartos", n)
	}
}

func BenchmarkRepartir(b *testing.B) {
	const texto = "Un párrafo que no cabe en una línea y se parte en unas cuantas para probarlo"
	b.Run("midiendo", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			partirEnLineas(texto, tema.TextoSM, Normal, 90)
		}
	})
	b.Run("guardado", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			Repartir(texto, tema.TextoSM, Normal, 90)
		}
	})
}
