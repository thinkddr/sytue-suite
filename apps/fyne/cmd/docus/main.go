// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command docus abre Sytue Docus en una ventana de verdad.
//
// Es una aplicación PROPIA y no un modo de otra (`docs/CONVENTIONS.md` §13.6): Docus,
// Calcus y Diapos comparten el cromo —`apps/fyne/editor`— y son tres binarios, tres
// `FyneApp.toml` y tres esquemas de URL, como en la web son tres subdominios. Lo que
// monta es la sección de `secciones/docus` —la misma que Sytue One lleva dentro en las
// tiendas de Apple—, y lo que es de la app suelta (sesión, ventana, barra de la suite y
// bucle) lo pone `conjunto.Solo`, igual para todos los `cmd`.
//
// Para VERLA hace falta una máquina con pantalla; el piloto no la tiene. Lo que sí
// corre en cualquier sitio, sin CGO y sin servidor gráfico, es `go test ./editor/...`,
// que pinta lo mismo con el pintor de software y compara los píxeles.
// paridad-web: apps/frontend/apps/docus/src/pages/auth/matrix/callback.astro
package main

// La portada y la papelera son las de `editor`, montadas con el tipo de este producto
// en `secciones/docus`.
//
// paridad-web: apps/frontend/apps/docus/src/pages/index.astro
// paridad-web: apps/frontend/apps/docus/src/pages/trash.astro

import (
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/docus"
)

func main() { conjunto.Solo(docus.Seccion) }
