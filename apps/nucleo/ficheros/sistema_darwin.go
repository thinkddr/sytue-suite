// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package ficheros

import (
	"context"
	"os"
	"path/filepath"
)

// Carpeta es «~/Downloads». En macOS esa ruta NO se traduce —lo que se traduce es cómo la
// enseña el Finder, con un .localized dentro—, así que aquí no hay nada que consultar:
// componerla es la respuesta correcta, no un atajo.
func Carpeta() (string, error) {
	casa, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(casa, "Downloads"), nil
}

// CarpetaImagenes es «~/Pictures», por lo mismo que [Carpeta]. La fototeca de la app
// Fotos NO es esta carpeta: a esa se llega con PhotoKit (`apps/nucleo/carrete`).
func CarpetaImagenes() (string, error) {
	casa, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(casa, "Pictures"), nil
}

// Revelar abre el Finder con el fichero ya seleccionado (`open -R`). Es parte del sistema:
// no hay caso de fallback que valga la pena, y si `open` fallara vuelve su error.
func Revelar(ruta string) error {
	abs, err := local(ruta)
	if err != nil {
		return err
	}
	return lanzar("open", "-R", abs)
}

// abrirConContexto entrega el fichero a la aplicación que LaunchServices tenga asociada a su tipo: es
// el doble clic del Finder, y quien elige es la configuración de la persona, no Sytue.
func abrirConContexto(ctx context.Context, ruta string) error {
	abs, err := local(ruta)
	if err != nil {
		return err
	}
	return lanzarConContexto(ctx, "open", abs)
}

// Imprimir enseña el panel de impresión del sistema sobre la ventana de la app
// (imprimir_darwin.go). Lo que no sea un PDF que se pueda leer, o sin ventana, se abre en su
// visor, donde ⌘P es ese mismo panel. Nunca `lp` a la impresora por defecto sin preguntar:
// imprimir es irreversible y gasta papel de alguien.
func Imprimir(ruta string) error {
	abs, err := local(ruta)
	if err != nil {
		return err
	}
	if panelImprimir(abs) {
		return nil
	}
	return enVisor(abs)
}

// enVisor es [Abrir]; las pruebas lo cambian para no abrir nada.
var enVisor = Abrir

// elegirApple es el `choose file` de AppleScript con selección múltiple: el panel de
// abrir del Finder, el mismo que abre el navegador con `<input type="file" multiple>`.
const elegirApple = `set elegidos to choose file with multiple selections allowed
set salida to ""
repeat with f in elegidos
	set salida to salida & POSIX path of f & linefeed
end repeat
return salida`

// Elegir abre el panel de abrir del sistema, con selección múltiple, y devuelve las
// rutas elegidas. Cancelar devuelve nada, sin error. BLOQUEA: desde una rutina propia.
func Elegir() ([]string, error) {
	if panelPropio != nil {
		return panelPropio("", nil)
	}
	return elegirCon("osascript", "-e", elegirApple)
}
