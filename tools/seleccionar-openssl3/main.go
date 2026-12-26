// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command seleccionar-openssl3 selecciona un OpenSSL 3 YA instalado en el Mac,
// sin instalar ni modificar nada ni leer su configuración, y lo deja solo para
// este job: SYTUE_OPENSSL y OPENSSL_CONF=/dev/null en $GITHUB_ENV y su
// directorio en $GITHUB_PATH. Cuál sirve lo decide
// tools/internal/openssl3.
//
// Fue .github/actions/apple/seleccionar-openssl3.py. Sale 0 o 1 con `::error::`.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/openssl3"
)

func anadir(ruta string, lineas ...string) error {
	f, err := os.OpenFile(ruta, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o666) //nolint:gosec // G302,G304: los ficheros del job que da el runner.
	if err != nil {
		return err
	}
	_, err = f.WriteString(strings.Join(lineas, ""))
	if cerrar := f.Close(); err == nil {
		err = cerrar
	}
	return err
}

func correr(candidatos []string, ejecutar openssl3.Ejecutor, salida, errores io.Writer) int {
	err := func() error {
		ruta, err := openssl3.Seleccionar(candidatos, ejecutar)
		if err != nil {
			return err
		}
		env, path := os.Getenv("GITHUB_ENV"), os.Getenv("GITHUB_PATH")
		if env == "" || path == "" {
			return errors.New("se requieren los ficheros de entorno del job")
		}
		if err := anadir(env, "SYTUE_OPENSSL="+ruta+"\n", "OPENSSL_CONF="+os.DevNull+"\n"); err != nil {
			return err
		}
		return anadir(path, filepath.Dir(ruta)+"\n")
	}()
	if err != nil {
		fmt.Fprintln(errores, "::error::se requiere OpenSSL 3 existente y verificable para leer perfiles Apple.")
		return 1
	}
	fmt.Fprintln(salida, "OpenSSL 3 existente validado y seleccionado únicamente para este job.")
	return 0
}

func main() {
	os.Exit(correr(openssl3.Candidatos(), openssl3.Ejecutar, os.Stdout, os.Stderr))
}
