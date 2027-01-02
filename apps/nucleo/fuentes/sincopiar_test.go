// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fuentes

import (
	"bytes"
	"io/fs"
	"path"
	"testing"
)

// TestLeerNoCopiaLasCaras: los bytes de una cara son los del ejecutable. Con
// `embed.FS.ReadFile` cada app llevaba 3 MB de letras copiados en el montón desde el
// arranque, y 10,7 MB más en cuanto pintaba un emoji.
//
// Recorre FS y no una lista propia: una cara nueva que se quede fuera del `switch` de
// Leer se sigue leyendo bien, solo que copiada, y nadie se enteraría.
//
// VISTO EN ROJO quitando un `case` de Leer: esa cara asigna sus 200 KB en cada lectura.
func TestLeerNoCopiaLasCaras(t *testing.T) {
	entradas, err := fs.ReadDir(FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	caras := 0
	for _, e := range entradas {
		if path.Ext(e.Name()) != ".ttf" {
			continue
		}
		caras++
		quiero, err := fs.ReadFile(FS, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		tengo := Leer(e.Name())
		if !bytes.Equal(tengo, quiero) {
			t.Errorf("%s: Leer no devuelve el fichero que hay en FS", e.Name())
		}
		if cap(tengo) != len(tengo) {
			t.Errorf("%s: un append escribiría en el ejecutable (cap %d, len %d)", e.Name(), cap(tengo), len(tengo))
		}
		if n := testing.AllocsPerRun(10, func() { Leer(e.Name()) }); n != 0 {
			t.Errorf("%s se copia en cada lectura (%.0f asignaciones)", e.Name(), n)
		}
	}
	if quiero := len(Nombres) + len(Documento) + 2; caras != quiero {
		t.Errorf("hay %d caras embebidas y %d declaradas", caras, quiero)
	}
	if n := testing.AllocsPerRun(10, func() { Emoji() }); n != 0 {
		t.Errorf("Emoji copia sus 10,7 MB en cada lectura (%.0f asignaciones)", n)
	}
}
