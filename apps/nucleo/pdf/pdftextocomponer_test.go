// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"testing"
)

// Lo que no cambia de un texto sigue siendo lo de antes, letra a letra, y lo nuevo toma el
// estilo de lo que sustituye.
func TestCasarElTexto(t *testing.T) {
	// En quiere, un punto es un carácter de antes, y otro, aquel de quien toma el estilo.
	for _, c := range []struct{ antes, nuevo, quiere string }{
		{"abc", "abc", "..."},
		{"el gato negro", "el perro negro", "...gggg......."},
		{"casa roja y perro", "casita roja y perrito", "...ss.............rr."},
		{"1 dos 3", "4 dos 5", "1.....3"},
		{"uno dos tres", "uno tres", "........"},
		{"uno, dos, tres", "tres, dos, uno", "uuuu.......ttt"},
		{"uno dos, tres; cuatro", "dos tres y cuatro cinco", "........;;.......oooooo"},
		{"an\u0303o malo", "un an\u0303o bueno", "aaa.....mmmm."},
		{"hola", "¡hola", "h...."},
		{"hola", "hola!", "....a"},
		{"uno\ndos", "uno!\ndos", "...o...."},
		{"uno\ndos", "uno\n¡dos", "....d..."},
		{"", "algo", "----"},
		{"algo", "", ""},
	} {
		us := make([]unidad, 0, len(c.antes))
		for i, r := range []rune(c.antes) {
			us = append(us, unidad{r: r, letra: i})
		}
		nuevo := []rune(c.nuevo)
		viene, estilo := casarTexto(us, nuevo)
		hay, ultimo := make([]rune, len(nuevo)), -1
		for i, u := range viene {
			switch {
			case u >= 0:
				if us[u].r != nuevo[i] || u <= ultimo {
					t.Errorf("%q → %q: el %d no puede venir del %d", c.antes, c.nuevo, i, u)
				}
				hay[i], ultimo = '.', u
			case len(us) == 0:
				hay[i] = '-'
			default:
				hay[i] = us[estilo[i]].r
			}
		}
		if string(hay) != c.quiere {
			t.Errorf("%q → %q: %q y no %q", c.antes, c.nuevo, string(hay), c.quiere)
		}
	}
}
