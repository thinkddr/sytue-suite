// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// apple-perfil autentica un perfil de aprovisionamiento de Apple (CMS firmado
// por Apple, verificado con OpenSSL 3 contra la raíz fijada por su huella) y
// valida sus derechos, sin tocar ningún llavero. Sustituye a
// apps/fyne/scripts/apple_perfil.py con la misma CLI:
//
//	apple-perfil decodificar <fichero> <ios|macappstore|developerid>
//	apple-perfil verificar <fichero> <appid> <plataforma> <grupo> [protección [llavero [derechos.plist]]]
//
// Busca apps/fyne en SYTUE_APPLE_FYNE o subiendo desde el directorio actual.
// Ver tools/internal/perfilcms.
package main

import (
	"os"

	"git.sytue.eu/sytue/one/tools/internal/perfilcms"
)

func main() {
	os.Exit(perfilcms.Principal(os.Args[1:], os.Stdout, os.Stderr, perfilcms.DesdeArchivo))
}
