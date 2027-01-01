// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Ctrl/⌘+V sube la imagen del portapapeles, y Ctrl/⌘+A marca todo lo cargado. Van como
// atajos de la ventana: solo le llegan cuando no se los queda un campo enfocado.

// leerImagenPegada es [portapapeles.ImagenPNG], en variable para que las pruebas peguen sin
// un portapapeles de verdad.
var leerImagenPegada = portapapeles.ImagenPNG

// engancharAtajos pone esos dos en la ventana; soltarAtajos los quita.
func (a *App) engancharAtajos() {
	c := a.w.Canvas()
	poner := func(s fyne.Shortcut, hacer func()) {
		a.atajos = append(a.atajos, s)
		c.AddShortcut(s, func(fyne.Shortcut) {
			if !hayCapa(a.w) { // con el visor o un diálogo encima, el teclado es suyo
				hacer()
			}
		})
	}
	if portapapeles.CopiaImagenes { // el teléfono no deja leer una imagen copiada
		s := &fyne.ShortcutPaste{}
		a.atajos = append(a.atajos, s)
		c.AddShortcut(s, func(fyne.Shortcut) {
			if a.ed != nil || !hayCapa(a.w) { // en el editor se pone encima de la foto
				a.pegarImagen()
			}
		})
	}
	// ⌘ y Ctrl cuentan igual, como en la web: el driver da `ShortcutSelectAll` con la tecla
	// de atajos del sistema y un atajo propio con la otra.
	poner(&fyne.ShortcutSelectAll{}, a.marcarTodo)
	poner(&desktop.CustomShortcut{KeyName: fyne.KeyA, Modifier: fyne.KeyModifierControl}, a.marcarTodo)
	poner(&desktop.CustomShortcut{KeyName: fyne.KeyA, Modifier: fyne.KeyModifierSuper}, a.marcarTodo)
}

func (a *App) soltarAtajos() {
	for _, s := range a.atajos {
		a.w.Canvas().RemoveShortcut(s)
	}
	a.atajos = nil
}

// conAtajosDeSeleccion es donde valen las teclas de la selección: la galería, un álbum y
// un álbum cifrado abierto.
func (a *App) conAtajosDeSeleccion() bool {
	return a.enLineaDeTiempo() || a.ruta == RutaAlbum || (a.ruta == RutaAlbumes && a.cif.album != "")
}

// marcarTodo marca todo lo cargado; fuera de la selección, entra en ella. En la papelera
// también vale Ctrl/⌘+A aunque Supr siga apagado.
func (a *App) marcarTodo() {
	if (!a.conAtajosDeSeleccion() && a.ruta != RutaPapelera) || len(a.fotosALaVista()) == 0 {
		return
	}
	if a.marcas().seleccion == nil {
		a.entrarEnSeleccion()
	}
	a.seleccionarTodo()
}

// hayMarcadas es que la selección tiene algo con lo que hacer.
func (a *App) hayMarcadas() bool { return a.conAtajosDeSeleccion() && len(a.marcas().seleccion) > 0 }

// quitarLoMarcado es Supr: a la papelera y, dentro de un álbum o un álbum cifrado, fuera de él.
func (a *App) quitarLoMarcado() {
	switch {
	case a.ruta == RutaAlbum:
		a.quitarSeleccionDelAlbum()
	case a.ruta == RutaAlbumes && a.cif.album != "":
		a.quitarDelAlbumCifrado()
	default:
		a.tirarSeleccion()
	}
}

// pegarImagen sube la imagen del portapapeles; en un álbum, entra en él. Sin imagen no pasa
// nada: lo copiado puede ser cualquier cosa y no hay de qué avisar.
func (a *App) pegarImagen() {
	if a.ed == nil && !a.admiteSubir() {
		return
	}
	album, ahora := a.albumDeSubida(), time.Now()
	a.enSesion(func(vida context.Context) {
		datos, err := leerImagenPegada(vida)
		if err != nil || len(datos) == 0 {
			return
		}
		// La fecha, sin los dos puntos que Windows no admite en un nombre.
		nombre := a.v.T.T("gallery.pastedName", i18n.Vars{"date": ahora.Format("2006-01-02 15.04.05")}) + ".png"
		a.subirPegada(vida, nombre, datos, album)
	})
}

// subirPegada sube esos bytes por el camino de siempre, que lee de un fichero: uno temporal,
// que se borra al acabar. «Reintentar» lo vuelve a escribir. En el editor, se pone encima de la
// foto. Corre fuera del hilo de la interfaz.
func (a *App) subirPegada(vida context.Context, nombre string, datos []byte, album api.Album) {
	dir, err := os.MkdirTemp("", "sytue-pegada-")
	if err != nil {
		return
	}
	limpiar := func() { _ = os.RemoveAll(dir) }
	ruta := filepath.Join(dir, nombre)
	if err := os.WriteFile(ruta, datos, 0o600); err != nil {
		limpiar()
		return
	}
	//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
	fyne.Do(func() {
		if a.cerrada || vida.Err() != nil {
			limpiar()
			return
		}
		if a.ed != nil {
			a.ponerFicheros([]string{ruta}, limpiar)
			return
		}
		a.subirA(encargoSubida{rutas: []string{ruta}, album: album, alAcabar: limpiar, deNuevo: func() {
			a.enSesion(func(vida context.Context) { a.subirPegada(vida, nombre, datos, album) })
		}})
	})
}
