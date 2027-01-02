// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
)

// errOtroTipo es que nada de lo elegido es de lo que se pedía: no todos los selectores del
// sistema filtran como el `accept` de la web.
var errOtroTipo = errors.New("contacts: el fichero elegido no es de los que se piden")

// ElegirDelSistema es App.ElegirFichero con el selector del sistema: se queda con el primer
// fichero elegido de esas extensiones y pasa lo leído a `listo`, en el hilo de la interfaz.
// Cancelar no hace nada.
func ElegirDelSistema(extensiones []string, listo func(datos []byte, err error)) {
	go func() {
		rutas, err := ficheros.Elegir()
		if err != nil {
			if !errors.Is(err, ficheros.ErrNoDisponible) {
				slog.Warn("contacts: el selector de ficheros ha fallado", "error", err)
			}
			return
		}
		if len(rutas) == 0 {
			return
		}
		datos, err := leerElegido(rutas, extensiones)
		if err != nil {
			slog.Warn("contacts: no se puede leer el fichero elegido", "error", err)
		}
		fyne.Do(func() { listo(datos, err) })
	}()
}

// leerElegido lee el primero de esas extensiones.
func leerElegido(rutas, extensiones []string) ([]byte, error) {
	i := slices.IndexFunc(rutas, func(r string) bool {
		return slices.Contains(extensiones, strings.ToLower(filepath.Ext(r)))
	})
	if i < 0 {
		return nil, errOtroTipo
	}
	return os.ReadFile(rutas[i])
}
