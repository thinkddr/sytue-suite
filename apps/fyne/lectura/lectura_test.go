// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package lectura

import (
	"errors"
	"slices"
	"testing"

	"fyne.io/fyne/v2/test"
)

// vozMuda apunta lo que se le manda decir y acaba cuando se le dice.
func vozMuda(t *testing.T) (dicho *[]string, fin func()) {
	t.Helper()
	test.NewTempApp(t)
	a, b, c := HablarCon, Voces, FraseImposible
	t.Cleanup(func() { HablarCon, Voces, FraseImposible = a, b, c })
	dicho = &[]string{}
	var acabar func()
	HablarCon = func(texto, _, _ string, _ float64, fin func()) (func(), error) {
		*dicho, acabar = append(*dicho, texto), fin
		return func() {}, nil
	}
	Voces, FraseImposible = func(string) []string { return nil }, 0
	return dicho, func() { acabar() }
}

// TestSeSaltaDeUnParrafoAOtro: son los pasos de «se empieza por la frase del cursor» de la web.
func TestSeSaltaDeUnParrafoAOtro(t *testing.T) {
	dicho, fin := vozMuda(t)
	larga := "Una frase que pasa de las ochenta letras para que el trozo se corte en su punto, aquí."
	var l Lectura
	var marcados []Trozo
	acabada := false
	l.AlDecir = func(x Trozo, _ bool) { marcados = append(marcados, x) }
	l.AlAcabar = func(err error) { acabada = err == nil }
	textos := []string{"Uno.", "", "  " + larga + " Y otra.", " ", "Fin."}
	if err := l.Empezar(textos, 2, 95, []string{"es"}, Ajustes{}); err != nil {
		t.Fatal(err)
	}
	l.Saltar(-1) // al principio del suyo, y luego al de antes
	l.Saltar(-1)
	l.Saltar(-1) // no hay otro: se repite
	l.Pausar(true)
	l.Saltar(1) // en pausa, sigue leyendo desde allí
	if l.EnPausa() {
		t.Error("al saltar sigue en pausa")
	}
	l.Saltar(1)
	if quiero := []string{"Y otra.", larga, "Uno.", "Uno.", larga, "Fin."}; !slices.Equal(*dicho, quiero) {
		t.Errorf("dice %q", *dicho)
	}
	if x := marcados[1]; x.Unidad != 2 || x.Desde != 2 || x.Hasta != 2+len([]rune(larga)) {
		t.Errorf("la frase está en %+v", x)
	}
	fin()
	if !acabada || l.EnMarcha() {
		t.Error("al acabar el último no termina")
	}
	if err := l.Empezar(textos, 5, 0, []string{"es"}, Ajustes{}); !errors.Is(err, ErrSinTexto) {
		t.Errorf("sin nada detrás da %v", err)
	}
}
