// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command bases abre Sytue Dashboards —las tablas relacionales colaborativas del ADR 0068—
// en una ventana de verdad.
//
// Es SU PROPIA aplicación, como en la web es su propio subdominio: un binario
// instalable por producto (`docs/CONVENTIONS.md` §13.6). Lo que monta es la sección de
// `secciones/bases` —la misma que Sytue One lleva dentro en las tiendas de Apple—, y lo
// que es de la app suelta (sesión, ventana, barra de la suite y bucle) lo pone
// `conjunto.Solo`, igual para todos los `cmd`.
//
// Para VERLA hace falta una máquina con pantalla. Lo que corre en cualquier sitio, sin
// servidor gráfico, es `go test ./apps/bases/...`, que pinta las mismas pantallas con el
// pintor de software.
// paridad-web: apps/frontend/apps/bases/src/pages/auth/matrix/callback.astro
package main

import (
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/bases"
)

func main() { conjunto.Solo(bases.Seccion) }
