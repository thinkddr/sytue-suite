// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import "git.sytue.eu/sytue/one/apps/fyne/local"

// textos son los textos propios de esta edición de Bases, que no están en el catálogo de
// la pantalla compartida (`catalogos.Bases`). Las traducciones, en textos_idiomas.go.
var textos = map[string][2]string{ // clave: {es, en}
	// La primera vez sobre la base SQLite (§5.6, plan B): lo del almacén de antes pasa a
	// ella.
	"migrar": {"Poniendo al día tus bases", "Updating your bases"},
	"migrar.texto": {
		"Sytue Dashboards está pasando tus bases a su almacenamiento nuevo, más rápido. Solo se hace una vez, y el de antes se guarda.",
		"Sytue Dashboards is moving your bases to its new, faster storage. This happens only once, and the old one is kept.",
	},
	"migrar.fallo": {
		"No se han podido pasar tus bases al almacenamiento nuevo. Siguen como estaban; se volverá a intentar al abrir Sytue Dashboards.",
		"Your bases could not be moved to the new storage. They are as they were; it will be tried again when you open Sytue Dashboards.",
	},
}

// texto es el texto propio de clave en el idioma de la app; lo que falte cae al inglés.
func texto(l *local.App, clave string) string {
	return local.Propios{Base: textos, Traducciones: traducciones}.En(l.Idioma(), clave)
}
