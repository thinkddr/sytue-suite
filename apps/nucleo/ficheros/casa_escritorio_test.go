// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build (darwin && !ios) || (linux && !android)

package ficheros

import (
	"os/user"
	"path/filepath"
	"testing"
)

// TestUnaPruebaNoEscribeEnLaCasaDeNadie: con el HOME de verdad, las descargas y las imágenes
// de una prueba no son las de quien usa el equipo; con uno propio, se respeta.
func TestUnaPruebaNoEscribeEnLaCasaDeNadie(t *testing.T) {
	yo, err := user.Current()
	if err != nil {
		t.Skip("sin cuenta que mirar:", err)
	}
	t.Setenv("XDG_DOWNLOAD_DIR", "")
	t.Setenv("XDG_PICTURES_DIR", "")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	propia := t.TempDir()
	for nombre, f := range map[string]func() (string, error){"Carpeta": Carpeta, "CarpetaImagenes": CarpetaImagenes} {
		t.Setenv("HOME", yo.HomeDir)
		if hay, err := f(); err != nil || filepath.Dir(hay) == yo.HomeDir {
			t.Errorf("%s en una prueba es la de verdad: %q (%v)", nombre, hay, err)
		}
		t.Setenv("HOME", propia)
		if hay, err := f(); err != nil || filepath.Dir(hay) != propia {
			t.Errorf("%s no respeta el HOME de la prueba: %q (%v)", nombre, hay, err)
		}
	}
}
