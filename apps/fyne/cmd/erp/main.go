// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command erp abre Sytue ERP en una ventana de verdad.
//
// Es SU PROPIA aplicación, como en la web es su propio subdominio: un binario
// instalable por producto (`docs/CONVENTIONS.md` §13.6). Su `client_id` en Sytue ID es
// `sytue-syerp` y su esquema de URL, el que declara `FyneApp.toml`. Lo que monta es la
// sección de `secciones/erp` —la misma que Sytue One lleva dentro en las tiendas de
// Apple—, y lo que es de la app suelta (sesión, ventana, barra de la suite y bucle) lo
// pone `conjunto.Solo`, igual para todos los `cmd`.
//
// Para VERLA hace falta una máquina con pantalla; el piloto no la tiene. Lo que sí
// corre en cualquier sitio, sin CGO y sin servidor gráfico, es `go test ./apps/erp/...`,
// que pinta lo mismo con el pintor de software y compara los píxeles contra lo medido.
// paridad-web: apps/frontend/apps/erp/src/pages/auth/matrix/callback.astro
package main

import (
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/erp"
)

func main() { conjunto.Solo(erp.Seccion) }
