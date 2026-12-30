// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"path/filepath"
	"runtime"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
)

// raizMovil es la carpeta de la app en un teléfono, donde va su espacio; vacía en un
// escritorio, donde está en las del sistema. Dentro de una app de siempre va aparte de lo que
// guarde cuando trabaja con cuenta.
func raizMovil(a fyne.App, incrustada bool) string {
	if !Tactil() {
		return ""
	}
	raiz := a.Storage().RootURI().Path()
	if incrustada {
		raiz = filepath.Join(raiz, espacio.Carpeta)
	}
	return raiz
}

// EspacioSinCuenta es lo que esta app, ahora con cuenta, guardó aquí mientras trabajaba sin
// ella; nil si nunca lo hizo. No crea ni cambia nada.
func EspacioSinCuenta(a fyne.App) (*espacio.Espacio, error) {
	return espacio.Localizar(raizMovil(a, true))
}

// CarpetaDrive es la de los ficheros de Drive, con esos datos: `<datos>/Drive`
// (`~/Sytue Office/Drive`). En iOS, `Drive` directamente en los Documentos de la app, que es lo
// que la app «Archivos» enseña de ella (DR-12).
func CarpetaDrive(a fyne.App, datos string) string {
	if runtime.GOOS == "ios" {
		// La raíz de Fyne en iOS es `<Documentos>/fyne`.
		return filepath.Join(filepath.Dir(a.Storage().RootURI().Path()), "Drive")
	}
	return filepath.Join(datos, "Drive")
}
