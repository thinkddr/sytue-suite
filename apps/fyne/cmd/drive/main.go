// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command drive es Sytue Drive de escritorio y móvil.
//
// Es SU PROPIA aplicación, no una pantalla de un binario que las contenga a todas:
// `docs/CONVENTIONS.md` §13.6 excepción 2. Lo que en la web es ir a otro subdominio,
// aquí es invocar a la otra app por su esquema de URL, que está declarado en
// `FyneApp.toml` y del que la cadena de empaquetado hace las cinco copias que cada
// sistema necesita. Lo que monta es la sección de `secciones/drive` —la misma que Sytue
// One lleva dentro en las tiendas de Apple—, y lo que es de la app suelta (sesión,
// ventana, barra de la suite y bucle) lo pone `conjunto.Solo`. Su bucle es el de la
// sección: en Windows, residente en la bandeja (Montada.Bucle). Y solo este paquete
// lleva la extensión File Provider del Finder y de Archivos.
//
// Para VERLA hace falta una máquina con pantalla. Lo que corre en cualquier sitio, sin
// CGO y sin servidor gráfico, es `go test ./apps/drive/...`, que pinta lo mismo con el
// pintor de software y compara los píxeles.
// paridad-web: apps/frontend/apps/drive/src/pages/auth/matrix/callback.astro
package main

import (
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/drive"
)

func main() { conjunto.Solo(drive.Seccion) }
