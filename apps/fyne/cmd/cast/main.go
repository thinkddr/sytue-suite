// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command cast es Sytue Cast de escritorio y móvil: vídeo bajo demanda y directo
// (ADR 0061).
//
// Lo que monta es la sección de `secciones/cast` —la misma que Sytue One lleva dentro en
// las tiendas de Apple—, y lo que es de la app suelta (sesión, ventana, barra de la suite
// y bucle) lo pone `conjunto.Solo`, igual para todos los `cmd`.
//
// Para VERLA hace falta una máquina con pantalla. Lo que corre en cualquier sitio, sin
// servidor gráfico, es `go test ./apps/cast/...`, que pinta las mismas pantallas con el
// pintor de software y, con `SYTUE_CAPTURA=/ruta`, deja las capturas en disco.
// paridad-web: apps/frontend/apps/cast/src/pages/auth/matrix/callback.astro
package main

import (
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/cast"
)

func main() { conjunto.Solo(cast.Seccion) }
