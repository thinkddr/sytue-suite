// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command mail abre Sytue Mail en una ventana de verdad.
//
// Es SU PROPIA aplicación, como en la web es su propio subdominio: un binario
// instalable por producto (`docs/CONVENTIONS.md` §13.6). Ir a otro producto de la
// suite no es una pantalla de aquí, es invocar a su aplicación por el esquema de URL
// que declara su `FyneApp.toml`. Lo que monta es la sección de `secciones/mail`, y lo
// que es de la app suelta (sesión, ventana, barra de la suite y bucle) lo pone
// `conjunto.Solo`, igual para todos los `cmd`.
//
// La excepción son las tiendas de Apple (decisión del dueño, 2026-12-06): ahí se
// compila con la etiqueta `conjunto` y Sytue Mail lleva a Contacts dentro, con Mail como
// sección principal (conjunto.go). En Android, en el .dmg, en Linux y en Windows sigue
// siendo solo Mail (conjunto_no.go).
//
// Para VERLA hace falta una máquina con pantalla; el piloto no la tiene. Lo que sí
// corre en cualquier sitio, sin CGO y sin servidor gráfico, es
// `go test ./apps/mail/...`, que pinta lo mismo con el pintor de software y compara
// los píxeles contra lo medido en producción.
// paridad-web: apps/frontend/apps/mail/src/pages/auth/matrix/callback.astro
package main

import (
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/mail"
)

func main() {
	if len(secciones) == 0 {
		conjunto.Solo(mail.Seccion)
		return
	}
	// La app de siempre, con el ID de su `FyneApp.toml` (`eu.sytue.mail`): la de Contacts
	// suelta (`app.NewWithID`) es de su propio binario. Con SelectorSuperior el cambio
	// Mail ↔ Contacts vive en la marca de la barra superior, sin carril ni pestañas.
	conjunto.Ejecutar(conjunto.Config{App: local.NuevaApp(""), Principal: mail.Seccion, Secciones: secciones, SelectorSuperior: true})
}
