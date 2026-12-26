// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"strconv"
	"testing"
)

// El objetivo es de quien escribe y de cada documento, con la forma que guarda la web.
func TestElObjetivoDePalabras(t *testing.T) {
	antes := Personal
	t.Cleanup(func() { Personal = antes })
	Personal = nil
	FijarObjetivo("d1", 500) // sin sesión no hay dónde guardarlo, y no pasa nada
	if ObjetivoDe("d1") != 0 {
		t.Error("sin almacén no hay objetivo")
	}
	alm := &almacenDePrueba{persona: "sub-ana", datos: map[string]string{}}
	Personal = alm
	FijarObjetivo("d1", 500)
	FijarObjetivo("d2", 9_999_999)
	if alm.Leer(claveObjetivos) != `[["d2",1000000],["d1",500]]` {
		t.Errorf("guardado: %s", alm.Leer(claveObjetivos))
	}
	FijarObjetivo("d2", 0)
	if ObjetivoDe("d1") != 500 || ObjetivoDe("d2") != 0 {
		t.Errorf("d1 %d, d2 %d", ObjetivoDe("d1"), ObjetivoDe("d2"))
	}
	for i := range 80 {
		FijarObjetivo("x"+strconv.Itoa(i), 10)
	}
	if n := len(objetivos()); n != topeDeObjetivos || ObjetivoDe("x79") != 10 || ObjetivoDe("d1") != 0 {
		t.Errorf("se guardan los últimos %d y hay %d", topeDeObjetivos, n)
	}
	for _, roto := range []string{"", "{", `{"a":1}`, `[["a"],["b","x"],["c",-1],["d",1.5],["e",7]]`} {
		alm.Poner(claveObjetivos, roto)
		if ObjetivoDe("a") != 0 || ObjetivoDe("c") != 0 || roto != "" && len(roto) > 20 && ObjetivoDe("e") != 7 {
			t.Errorf("lo guardado mal se tolera: %s", roto)
		}
	}
}
