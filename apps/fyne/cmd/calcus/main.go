// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command calcus es Sytue Calcus, la hoja de cálculo, como aplicación propia de
// escritorio y móvil.
//
// Es su propio binario y no una pantalla de otro programa: en nativo cada producto de
// la suite se instala por separado, igual que en la web cada uno tiene su subdominio
// (`docs/CONVENTIONS.md` §13.6). Las demás apps lo invocan por el esquema de URL que
// declara su `FyneApp.toml`.
//
// Lo que monta es la sección de `secciones/calcus` —la misma que Sytue One lleva dentro
// en las tiendas de Apple—, y lo que es de la app suelta (sesión, ventana, barra de la
// suite y bucle) lo pone `conjunto.Solo`, igual para todos los `cmd`.
// paridad-web: apps/frontend/apps/calcus/src/pages/auth/matrix/callback.astro
package main

// La portada y la papelera son las de `editor`, montadas con el tipo de este producto
// en `secciones/calcus`.
//
// paridad-web: apps/frontend/apps/calcus/src/pages/index.astro
// paridad-web: apps/frontend/apps/calcus/src/pages/trash.astro

import (
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/calcus"
)

func main() { conjunto.Solo(calcus.Seccion) }
