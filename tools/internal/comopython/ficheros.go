// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package comopython

import (
	"errors"
	"io/fs"
	"os"
)

// Los modos de Python al crear: 0o777 las carpetas y 0o666 los ficheros, y la umask de
// quien llama decide el resto (con la habitual, 022, quedan 755 y 644).
const (
	modoCarpeta = 0o777
	modoFichero = 0o666
)

// CrearCarpetas es `os.makedirs(ruta, exist_ok=True)`.
func CrearCarpetas(ruta string) error {
	return os.MkdirAll(ruta, modoCarpeta) //nolint:gosec // G301: como os.makedirs, la umask decide.
}

// CrearCarpeta es `Path(ruta).mkdir(exist_ok=True)`: sin crear las de encima, y sin
// error si ya es una carpeta.
func CrearCarpeta(ruta string) error {
	err := os.Mkdir(ruta, modoCarpeta) //nolint:gosec // G301: como Path.mkdir, la umask decide.
	if errors.Is(err, fs.ErrExist) {
		if info, e := os.Stat(ruta); e == nil && info.IsDir() {
			return nil
		}
	}
	return err
}

// Escribir es `Path(ruta).write_bytes(datos)`: crea o vacía el fichero, sin tocar el
// modo de uno que ya existe.
func Escribir(ruta string, datos []byte) error {
	return os.WriteFile(ruta, datos, modoFichero) //nolint:gosec // G306: como open("wb"), la umask decide.
}
