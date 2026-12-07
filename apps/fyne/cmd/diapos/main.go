// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command diapos es Sytue Diapos: el editor de presentaciones en Fyne.
//
// Es su propio binario y no una pantalla dentro de otro: en nativo cada producto de la
// suite es una aplicación (CONVENTIONS.md §13.6), con su identificador de paquete, su
// icono y su esquema de URL, que es como se llaman entre sí. Lo que monta es la sección
// de `secciones/diapos` —la misma que Sytue One lleva dentro en las tiendas de Apple—, y
// lo que es de la app suelta (sesión, ventana, barra de la suite y bucle) lo pone
// `conjunto.Solo`, igual para todos los `cmd`.
//
// Lo que corre en cualquier sitio, sin CGO y sin servidor gráfico, es
// `go test ./diapos/...`.
// paridad-web: apps/frontend/apps/diapos/src/pages/auth/matrix/callback.astro
package main

// La portada y la papelera son las de `editor`, montadas con el tipo de este producto
// en `secciones/diapos`.
//
// paridad-web: apps/frontend/apps/diapos/src/pages/index.astro
// paridad-web: apps/frontend/apps/diapos/src/pages/trash.astro

import (
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/diapos"
)

func main() { conjunto.Solo(diapos.Seccion) }
