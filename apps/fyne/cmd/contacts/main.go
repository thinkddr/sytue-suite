// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command contacts es Sytue Contacts de escritorio y móvil.
//
// Su propio binario, como Calendar: cada producto de la suite se instala por separado
// también aquí (`docs/CONVENTIONS.md` §13.6). Comparten los estados de pantalla
// y el catálogo de `apps/fyne/ui`, no el ejecutable. Lo que monta es la sección de
// `secciones/contacts` —la misma que Sytue One lleva dentro en las tiendas de Apple—,
// y lo que es de la app suelta (sesión, ventana, barra de la suite y bucle) lo pone
// `conjunto.SoloCon`.
// paridad-web: apps/frontend/apps/contacts/src/pages/auth/matrix/callback.astro
package main

import (
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/contacts"
)

// El identificador es el de FyneApp.toml, también sin empaquetar: con él guarda sus
// preferencias (el ancho del panel, el orden de la libreta) donde las dejó siempre.
func main() { conjunto.SoloCon(local.NuevaApp("eu.sytue.contacts"), contacts.Seccion) }
