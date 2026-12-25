// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package portapapeles

import (
	"context"
	"runtime"
	"strings"

	"fyne.io/fyne/v2"
)

// PegarEnCampo es pegar en un campo de texto que también admite ficheros, como la caja de
// Rooms: si lo copiado son ficheros se los da a `con`, en el hilo de la interfaz, y dice que se
// los queda; si no, el campo pega su texto como siempre. leer es [Ficheros] (o el de una
// prueba) y texto, el del portapapeles.
//
// En Linux hay que preguntar fuera del hilo de la interfaz ([Ficheros]). Solo se hace con un
// texto que pueda ser una lista de ficheros, para que pegar un texto y darle a Intro no lo
// envíe sin él; si al final no los hay, lo pega `sin`.
func PegarEnCampo(leer func(context.Context) []string, texto string, con func([]string), sin func()) bool {
	return pegarEnCampo(runtime.GOOS == "linux", leer, texto, con, sin)
}

func pegarEnCampo(aparte bool, leer func(context.Context) []string, texto string, con func([]string), sin func()) bool {
	if !aparte {
		rutas := leer(context.Background())
		if len(rutas) > 0 {
			con(rutas)
		}
		return len(rutas) > 0
	}
	if !puedeSerLista(texto) {
		return false
	}
	go func() {
		rutas := leer(context.Background())
		fyne.Do(func() {
			if len(rutas) > 0 {
				con(rutas)
			} else {
				sin()
			}
		})
	}()
	return true
}

// puedeSerLista dice si ese texto es el que ponen los gestores de ficheros de Linux al copiar:
// una ruta o un `file:` por línea, o ninguno.
func puedeSerLista(texto string) bool {
	for l := range strings.Lines(texto) {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "/") && !strings.HasPrefix(l, "file:/") {
			return false
		}
	}
	return true
}
