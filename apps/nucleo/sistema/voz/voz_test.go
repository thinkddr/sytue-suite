// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package voz

import (
	"slices"
	"testing"
)

// TestLaVozEsLaDelIdioma: de la lista de `say -v '?'` —nombres con espacios y paréntesis
// incluidos— sale la voz de la región pedida, o si no la primera de la lengua; y ninguna
// si no hay de esa lengua (se lee con la del sistema).
func TestLaVozEsLaDelIdioma(t *testing.T) {
	const lista = `Alice               it_IT    # Ciao! Mi chiamo Alice.
Eddy (Spanish (Mexico)) es_MX    # ¡Hola! Me llamo Eddy.
Mónica              es_ES    # ¡Hola! Me llamo Mónica.
Samantha            en_US    # Hello! My name is Samantha.
Nora                nb_NO    # Hei! Jeg heter Nora.
`
	for _, c := range []struct{ idioma, quiero string }{
		{"es-ES", "Mónica"},
		{"es-MX", "Eddy (Spanish (Mexico))"},
		{"es", "Eddy (Spanish (Mexico))"},
		{"es_AR", "Eddy (Spanish (Mexico))"},
		{"de-DE", ""},
		{"en", "Samantha"},
		{"no", "Nora"},
	} {
		if got := vozDe(lista, c.idioma); got != c.quiero {
			t.Errorf("vozDe(%q) = %q; quiero %q", c.idioma, got, c.quiero)
		}
	}
}

// TestSinTextoNoSeHabla: un documento sin texto no arranca nada (la app ya lo dice con
// `pdf.speak.noText`).
func TestSinTextoNoSeHabla(t *testing.T) {
	callar, err := Leer(" \n\t", "es", func() { t.Error("se ha llamado a alAcabar sin leer nada") })
	if err != nil || callar == nil {
		t.Fatalf("Leer de nada: callar nil = %v, error %v", callar == nil, err)
	}
	callar()
}

// TestLasVocesDelIdioma: solo las de esa lengua, sin repetir y con el nombre entero, de las
// dos listas que dan los sistemas.
func TestLasVocesDelIdioma(t *testing.T) {
	const say = `Alice               it_IT    # Ciao! Mi chiamo Alice.
Eddy (Spanish (Mexico)) es_MX    # ¡Hola! Me llamo Eddy.
Mónica              es_ES    # ¡Hola! Me llamo Mónica.
Mónica              es_ES    # ¡Hola! Me llamo Mónica.
`
	if got := vocesDe(say, "es-ES"); !slices.Equal(got, []string{"Eddy (Spanish (Mexico))", "Mónica"}) {
		t.Errorf("de say salen %q", got)
	}
	const spd = `                 NAME            LANGUAGE            VARIANT
           Afrikaans                  af               none
     Spanish (Spain)                  es               none
Spanish (Latin America)          es-419               none
`
	if got := vocesDeSpd(spd, "es-ES"); !slices.Equal(got, []string{"Spanish (Spain)", "Spanish (Latin America)"}) {
		t.Errorf("de spd-say salen %q", got)
	}
}

// TestLaVelocidadEnCadaSistema: la normal es la de cada voz, más deprisa es más y los
// extremos no se salen del recorrido que admite cada uno.
func TestLaVelocidadEnCadaSistema(t *testing.T) {
	if palabrasPorMinuto(1) != 175 || ritmoDeSpd(1) != 0 || ritmoDeSAPI(1) != 0 {
		t.Errorf("la velocidad 1 no es la normal: %d, %d, %d", palabrasPorMinuto(1), ritmoDeSpd(1), ritmoDeSAPI(1))
	}
	if palabrasPorMinuto(2) != 350 || ritmoDeSpd(2) != 64 || ritmoDeSAPI(2) != 6 {
		t.Errorf("al doble: %d, %d, %d", palabrasPorMinuto(2), ritmoDeSpd(2), ritmoDeSAPI(2))
	}
	if ritmoDeSpd(0.75) != -46 || ritmoDeSAPI(0.75) != -3 || ritmoDeSpd(9) != 100 || ritmoDeSAPI(99) != 10 {
		t.Errorf("fuera de lo normal: %d, %d, %d, %d", ritmoDeSpd(0.75), ritmoDeSAPI(0.75), ritmoDeSpd(9), ritmoDeSAPI(99))
	}
}
