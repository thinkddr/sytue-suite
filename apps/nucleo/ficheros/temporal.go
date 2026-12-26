// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ficheros

import (
	"io"
	"os"
	"path/filepath"
	"time"
)

const (
	prefijoTemporal = "sytue-fuera-"
	// caducaTemporal es a partir de cuándo una copia que nadie borró es de otra vez.
	caducaTemporal = 24 * time.Hour
)

// Temporal guarda `contenido` en una carpeta temporal propia, para dárselo a otro programa o
// al sistema sin que quede en Descargas: nadie ha pedido guardarlo. `borrar` la quita. Lo que
// dejara una app que se cerró de golpe se limpia aquí, pasado un día.
func Temporal(nombre string, contenido io.Reader) (ruta string, borrar func(), err error) {
	viejas, _ := filepath.Glob(filepath.Join(os.TempDir(), prefijoTemporal+"*"))
	for _, v := range viejas {
		if i, err := os.Lstat(v); err == nil && time.Since(i.ModTime()) > caducaTemporal {
			_ = os.RemoveAll(v)
		}
	}
	dir, err := os.MkdirTemp("", prefijoTemporal) // solo de quien ejecuta la app
	if err != nil {
		return "", nil, err
	}
	borrar = func() { _ = os.RemoveAll(dir) }
	if ruta, err = Guardar(dir, nombre, contenido); err != nil {
		borrar()
		return "", nil, err
	}
	return ruta, borrar, nil
}
