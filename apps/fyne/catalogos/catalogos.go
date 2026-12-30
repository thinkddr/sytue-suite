// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package catalogos son los catálogos de idioma POR APP del módulo `apps/fyne`, listos
// para `i18n.New`. Es EL sitio: no hay un segundo.
//
// # Por qué uno y no uno por paquete
//
// Por dos razones medidas, y la primera es la que obliga:
//
//  1. **Un catálogo no es de un binario, es de la WEB.** Docus, Calcus, Diapos y
//     CertiPDF son cuatro binarios nativos que comparten en la web el catálogo de la
//     ofimática (`apps/frontend/packages/office`): los 2.195 mensajes. Si cada binario
//     se trae su copia, la primera corrección de una cadena se queda en tres de los
//     cuatro. Por eso el directorio se llama como su fuente en la web —la app, o
//     `office` para el paquete—, que es la unidad real, y no como el paquete Go que lo usa.
//  2. **Repartidos, divergen.** El 2026-09-22 convivían CINCO maneras de resolver esto
//     —dos guiones generadores casi iguales, dos copias hechas a mano y este paquete—
//     porque el generador de catálogos por app escribía en una ruta que no existía.
//     Es exactamente el caso de `docs/CONVENTIONS.md` §13.2.
//
// El catálogo COMÚN de la suite NO está aquí: ese lo da `i18n.Common()`, lo embebe
// `apps/nucleo/i18n` y lo genera `apps/nucleo/scripts/gen-i18n.ts`.
//
// # Son una copia GENERADA, no se editan a mano
//
//	bun apps/fyne/scripts/gen-i18n.ts            # todos los que ya hay
//	bun apps/fyne/scripts/gen-i18n.ts mail       # uno solo (lo crea si no está)
//
// Salen de `apps/frontend/apps/<app>/src/i18n/messages` (los de `office`, del paquete
// `apps/frontend/packages/office`), que es la fuente de verdad
// mientras la web exista. Corregir una cadena se hace allí y se regenera. El generador
// corre SOLO en Linux: el ICU de macOS es otro y los vectores salen distintos.
// `TestLosCatalogosSonLosDeLaWeb` compara clave a clave, en los dos sentidos.
//
// Un idioma que la web todavía no tenga NO se escribe, y eso es correcto: a `i18n.New`
// le basta el inglés de respaldo, igual que a `createAppTranslator`. Por eso `docs`
// trae cinco idiomas y `mail` veintiséis.
//
// # Cada uno en su variable
//
// Son 22 MB en claro y una app usa uno o dos. El enlazador solo quita del binario lo que
// nadie alcanza, así que cada catálogo tiene su `embed` y su función, y no hay ninguna
// tabla que los nombre todos: con una, cada app cargaba con los de las quince
// (TestCadaAppLlevaSoloSusCatalogos).
//
// Al empaquetar van además comprimidos (comprimidos.go, etiqueta `comprimido`).
package catalogos

import (
	"io/fs"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lo ya leído de cada catálogo (i18n.Catalogo). Su `embed` está en embebidos.go.
var (
	deDocs, deMail, dePortal, deConsole, deDrive, dePhotos, deCalendar,
	deContacts, deRooms, deERP, deNotes, deCast, deBases i18n.Catalogo
)

// Docs es el catálogo de Sytue Docus, Calcus, Diapos y CertiPDF: en la web lo comparten
// en el paquete de la ofimática (`apps/frontend/packages/office`).
func Docs() fs.FS { return deDocs.Desde(func() (fs.FS, error) { return abrir(office, "office") }) }

// Mail es el catálogo de Sytue Mail.
func Mail() fs.FS { return deMail.Desde(func() (fs.FS, error) { return abrir(mail, "mail") }) }

// Portal es el catálogo de Sytue Hub. Se llama como la app de la web
// (`apps/frontend/apps/portal`), que es la fuente; el producto se llama Hub.
func Portal() fs.FS { return dePortal.Desde(func() (fs.FS, error) { return abrir(portal, "portal") }) }

// Console provides the shared native OAuth catalogue with the same source copy.
func Console() fs.FS {
	return deConsole.Desde(func() (fs.FS, error) { return abrir(console, "console") })
}

// Drive es el catálogo de Sytue Drive.
func Drive() fs.FS { return deDrive.Desde(func() (fs.FS, error) { return abrir(drive, "drive") }) }

// Photos es el catálogo de Sytue Photos.
func Photos() fs.FS { return dePhotos.Desde(func() (fs.FS, error) { return abrir(photos, "photos") }) }

// Calendar es el catálogo de Sytue Calendar.
func Calendar() fs.FS {
	return deCalendar.Desde(func() (fs.FS, error) { return abrir(calendar, "calendar") })
}

// Contacts es el catálogo de Sytue Contacts.
func Contacts() fs.FS {
	return deContacts.Desde(func() (fs.FS, error) { return abrir(contacts, "contacts") })
}

// Rooms es el catálogo de Sytue Rooms. El directorio se llama como la app de la WEB
// (`apps/frontend/apps/rooms`); el `client_id` del producto sigue siendo `sytue-chat`,
// herencia del nombre viejo, y eso no toca al catálogo.
func Rooms() fs.FS { return deRooms.Desde(func() (fs.FS, error) { return abrir(rooms, "rooms") }) }

// ERP es el catálogo de Sytue ERP.
func ERP() fs.FS { return deERP.Desde(func() (fs.FS, error) { return abrir(erp, "erp") }) }

// Notes es el catálogo de Sytue Notepads. Se llama como la app de la web
// (`apps/frontend/apps/notes`), que es la fuente; el producto se llama Notepads.
func Notes() fs.FS { return deNotes.Desde(func() (fs.FS, error) { return abrir(notes, "notes") }) }

// Cast es el catálogo de Sytue Cast.
func Cast() fs.FS { return deCast.Desde(func() (fs.FS, error) { return abrir(cast, "cast") }) }

// Bases es el catálogo de Sytue Bases.
func Bases() fs.FS { return deBases.Desde(func() (fs.FS, error) { return abrir(bases, "bases") }) }

var (
	registradosMu sync.Mutex
	registrados   = map[string][]func() fs.FS{}
)

// Registrar dice qué catálogos de app carga un producto (el esquema de su app sin
// «sytue-») además del común, y en ese orden. Va en el `init` del paquete de la app, como
// sesion.RegistrarTareaEnFondo: lo pide quien traduce sin el `main` de la app, que es el
// refresco sin ventana del widget en Android (apps/fyne/sesion, fondo_sinventana.go).
func Registrar(producto string, catalogos ...func() fs.FS) {
	registradosMu.Lock()
	defer registradosMu.Unlock()
	registrados[producto] = catalogos
}

// DeProducto son los catálogos registrados de `producto`, sin el común, listos para
// `i18n.New(l, i18n.Common(), DeProducto(p)...)`. Uno que no está en este binario, ninguno.
func DeProducto(producto string) []fs.FS {
	registradosMu.Lock()
	defer registradosMu.Unlock()
	out := make([]fs.FS, 0, len(registrados[producto]))
	for _, c := range registrados[producto] {
		out = append(out, c())
	}
	return out
}
