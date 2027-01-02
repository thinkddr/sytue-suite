// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build (darwin && !ios) || (linux && !android)

package ficheros

import (
	"os"
	"os/user"
	"sync"
	"testing"
)

// casaDeQuien es la carpeta personal de la que cuelgan [Carpeta] y [CarpetaImagenes]. En un
// `go test` que no haya puesto la suya con HOME es una temporal: las pruebas de Mail y de
// CertiPDF dejaban sus adjuntos en las descargas de quien usa el equipo (2026-12-27).
func casaDeQuien() (string, error) {
	casa, err := os.UserHomeDir()
	if err != nil || !testing.Testing() {
		return casa, err
	}
	if yo, err := user.Current(); err == nil && yo.HomeDir == casa {
		return casaDePruebas()
	}
	return casa, nil
}

// casaDePruebas es una por proceso; la limpia el sistema, como el resto de temporales.
var casaDePruebas = sync.OnceValues(func() (string, error) {
	return os.MkdirTemp("", "sytue-casa-pruebas-")
})
