// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package expresion

import (
	"regexp"
	"sync"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion/expresiontest"
)

func TestPerezosaSeCompilaUnaVezYAlUsarla(t *testing.T) {
	mala := Perezosa(`(`) // no entra en pánico todavía
	if mala.String() != "(" {
		t.Errorf("String() = %q", mala.String())
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("usar una expresión mal escrita no entra en pánico")
			}
		}()
		mala.MatchString("x")
	}()

	re := Perezosa(`(\d+)-(\w+)`)
	if re.re != nil {
		t.Error("se ha compilado sin usarla")
	}
	compiladas := make([]*regexp.Regexp, 8)
	var wg sync.WaitGroup
	for i := range compiladas {
		wg.Go(func() { compiladas[i] = re.Regexp() })
	}
	wg.Wait()
	for _, c := range compiladas {
		if c == nil || c != compiladas[0] {
			t.Fatal("dos gorrutinas han compilado dos expresiones")
		}
	}
	if m := re.FindStringSubmatch("a 12-xy"); len(m) != 3 || m[1] != "12" || m[2] != "xy" {
		t.Errorf("FindStringSubmatch = %q", m)
	}
	if s := re.ReplaceAllString("12-xy", "$2-$1"); s != "xy-12" {
		t.Errorf("ReplaceAllString = %q", s)
	}
	if v := Perezosas(`a`, `b`); len(v) != 2 || !v[1].MatchString("b") {
		t.Error("Perezosas no conserva el orden")
	}
}

// VISTO EN ROJO quitando un paréntesis a `reRGBA` de tokens: «missing closing )».
func TestLasPerezosasDelNucleoCompilan(t *testing.T) { expresiontest.Comprobar(t, "..", 280) }
