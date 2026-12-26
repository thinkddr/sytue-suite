// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Doble EXCLUSIVO de pruebas de semántica de apple-perfil; no forma parte del
// flujo de firma ni lo compila ningún workflow.
//
// Los fixtures de las pruebas de los guiones son plist sin firma: este binario
// es apple-perfil con el límite CMS cambiado por la lectura directa del plist
// (lo que hacía apps/fyne/scripts/apple_perfil_test_fixtures.py). Todo lo demás
// —argumentos, guardas de derechos, mensajes y códigos— es el código real de
// tools/internal/perfilcms. La firma, la cadena y el rol se ejercitan con CMS
// reales en las pruebas de perfilcms. No hay flag, variable de entorno ni modo
// de bypass en el binario de producto.
package main

import (
	"os"

	"git.sytue.eu/sytue/one/tools/internal/perfilcms"
)

func main() {
	os.Exit(perfilcms.Principal(os.Args[1:], os.Stdout, os.Stderr, func(ruta, _ string) (any, error) {
		return perfilcms.LeerPlist(ruta)
	}))
}
