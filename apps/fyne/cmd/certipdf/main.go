// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command certipdf es Sytue CertiPDF de escritorio y móvil.
//
// Es SU PROPIA aplicación, no una pantalla de un binario que las contenga a todas:
// `docs/CONVENTIONS.md` §13.6 excepción 2. Lo que en la web es ir a otro subdominio,
// aquí es invocar a la otra app por su esquema de URL, que está declarado en
// `FyneApp.toml` y del que la cadena de empaquetado hace las cinco copias que cada
// sistema necesita. Lo que monta es la sección de `secciones/certipdf` —la misma que
// Sytue One lleva dentro en las tiendas de Apple, con la excepción del dueño del
// 2026-12-06 (`apps/fyne/conjunto`)—, y lo que es de la app suelta (sesión, ventana,
// barra de la suite y bucle) lo pone `conjunto.Solo`, igual para todos los `cmd`.
//
// Es el CUARTO binario de la ofimática, con Docus, Calcus y Diapos.
//
// Para VERLA hace falta una máquina con pantalla. Lo que corre en cualquier sitio, sin
// CGO y sin servidor gráfico, es `go test ./apps/certipdf/...`, que pinta lo mismo con
// el pintor de software y compara los píxeles.
// paridad-web: apps/frontend/apps/certipdf/src/pages/auth/matrix/callback.astro
package main

// La portada y el estudio son los de `apps/certipdf`; esta es su app, como en la web
// la de `apps/certipdf` monta la vista `Pdf` de `@sytue/office` en su portada y en `/pdf`.
//
// paridad-web: apps/frontend/apps/certipdf/src/pages/index.astro
// paridad-web: apps/frontend/apps/certipdf/src/pages/pdf.astro

import (
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/certipdf"
)

func main() { conjunto.Solo(certipdf.Seccion) }
