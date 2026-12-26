// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/carrete"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// textoGuardadas es «3 fotos guardadas en ~/Downloads», con la ruta de la última. Sin ruta
// es que el teléfono las ha dejado en su galería, en el álbum de Sytue Photos.
func (a *App) textoGuardadas(n int, ruta string) string {
	carpeta := carrete.AlbumPropio
	if ruta != "" {
		carpeta = carpetaDe(ruta)
	}
	return a.v.T.T("gallery.savedTo", i18n.Vars{"count": n, "path": carpeta})
}

// carpetaDe es la carpeta de un fichero, con la casa de la persona como «~».
func carpetaDe(ruta string) string {
	carpeta := filepath.Dir(ruta)
	if casa, err := os.UserHomeDir(); err == nil && runtime.GOOS != "windows" {
		if resto, ok := strings.CutPrefix(carpeta, casa+string(filepath.Separator)); ok {
			return "~" + string(filepath.Separator) + resto
		}
	}
	return carpeta
}

// bajarUna corre una descarga de la foto del visor y dice en él dónde ha quedado. `fallo`
// escribe el motivo si no sale.
func (a *App) bajarUna(hacer func(context.Context) (ruta string, err error), fallo func(error) string) {
	gen := a.gen
	a.avisarVisor(a.v.T.T("gallery.downloadingNative", i18n.Vars{"count": 1}))
	a.enSesion(func(vida context.Context) {
		ruta, err := hacer(vida)
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.hilo(gen, func() {
			if err != nil {
				a.avisarVisor(fallo(err))
				return
			}
			a.avisarVisor(a.textoGuardadas(1, ruta))
		})
	})
}

// descargar exporta la foto con su receta aplicada y la deja en la carpeta de
// descargas, que es lo que hace el navegador con `Content-Disposition: attachment`. La
// de una cifrada se descifra en memoria y se escribe solo ahí (fuenteCifrada).
func (a *App) descargar(f api.Photo, formato string) {
	fuente := a.fuenteDe(f)
	if a.Guardar == nil || !fuente.disponible() {
		return
	}
	a.bajarUna(func(vida context.Context) (string, error) { return a.bajarDe(vida, fuente, f, formato) }, a.textoDeFallo)
}

// descargarOriginal deja en la carpeta de descargas el fichero tal como se subió: sin la
// edición y con su nombre.
func (a *App) descargarOriginal(f api.Photo) {
	fuente := a.fuenteDe(f)
	if a.Guardar == nil || !fuente.hayFichero(f) {
		return
	}
	a.bajarUna(func(vida context.Context) (string, error) {
		c, fin := context.WithTimeout(vida, 2*time.Minute)
		defer fin()
		datos, err := fuente.fichero(c, f, 0)
		defer clear(datos)
		if err == nil {
			err = vida.Err()
		}
		if err != nil {
			return "", err
		}
		return a.Guardar(f.Name, datos)
	}, a.textoDeFallo)
}

// bajarDe trae la exportación de `fuente`, la guarda con [App.Guardar] y dice dónde. Es el
// único sitio al que va: lo exportado de una cifrada está descifrado y no se deja en ningún
// otro. Corre FUERA del hilo de la interfaz.
func (a *App) bajarDe(vida context.Context, fuente fuenteVisor, f api.Photo, formato string) (string, error) {
	c, fin := ctx(vida)
	defer fin()
	datos, err := fuente.exportar(c, f, formato)
	defer clear(datos)
	if err == nil {
		err = vida.Err()
	}
	if err != nil {
		return "", err
	}
	return a.Guardar(nombreDescarga(f.Name, formato), datos)
}

// nombreDescarga es el nombre de la foto con la extensión del formato exportado.
func nombreDescarga(nombre, formato string) string {
	ext := ".jpg"
	if formato == "png" {
		ext = ".png"
	}
	return strings.TrimSuffix(nombre, path.Ext(nombre)) + ext
}
