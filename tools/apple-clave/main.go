// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// apple-clave materializa la clave de la integración de App Store Connect
// (APP_STORE_CONNECT_PRIVATE_KEY) como un PEM nuevo con permisos 600, para
// notarytool. Admite las mismas formas que el cliente de la API
// (tools/internal/appstore.NormalizarClave): PEM, saltos escapados, base64 del
// PEM o del DER y referencias @file:/@env:. Nunca imprime la credencial ni la
// ruta de la que sale.
//
//	apple-clave <fichero nuevo>
//
// Puerto a Go de `apps/fyne/scripts/apple_clave.py <fichero>`: mismo mensaje de
// error y mismo código (1). El fichero no puede existir (O_EXCL).
package main

import (
	"fmt"
	"io"
	"os"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
)

const fallo = "::error::APP_STORE_CONNECT_PRIVATE_KEY: no se pudo preparar el PEM de la integración para notarytool"

func main() {
	os.Exit(correr(os.Args[1:], os.LookupEnv, os.Stderr))
}

func correr(args []string, entorno appstore.Entorno, errores io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(errores, "uso: apple-clave <fichero nuevo>")
		return 1
	}
	if err := guardar(args[0], entorno); err != nil {
		fmt.Fprintln(errores, fallo)
		return 1
	}
	return 0
}

// guardar escribe el PEM normalizado en un fichero nuevo con permisos 600.
func guardar(ruta string, entorno appstore.Entorno) error {
	crudo, ok := entorno(appstore.VarPEM)
	if !ok {
		return fmt.Errorf("falta %s", appstore.VarPEM)
	}
	clave, err := appstore.NormalizarClave(crudo, entorno)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(ruta, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // G304: ruta que pasa apple-firma.sh.
	if err != nil {
		return err
	}
	if _, err := f.WriteString(clave); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
