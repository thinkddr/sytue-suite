// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"errors"
	"log/slog"
	"slices"
	"sync/atomic"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// AppDentro es una de las apps de un binario que lleva varias (Sytue One y Sytue Mail en las
// tiendas de Apple, `conjunto`). Abrir la trae delante y le da el enlace, si hay.
type AppDentro struct {
	Marca iconos.Producto
	Abrir func(enlace string) error
}

var (
	appsDentro []AppDentro
	// abiertaLaPrimera: en un binario con varias, ya se ha abierto una.
	abiertaLaPrimera atomic.Bool
)

// ErrOtraCopia es el error de Abrir cuando la app ya está abierta en otro proceso, al que se
// ha traído delante, y este no puede salir: lleva más apps dentro.
var ErrOtraCopia = errors.New("local: la app ya está abierta en otra ventana")

// PonerAppsDentro dice qué apps lleva este binario. Lo llama el conjunto antes de abrir la
// primera; en los demás binarios, nadie.
func PonerAppsDentro(apps []AppDentro) {
	appsDentro = apps
	abiertaLaPrimera.Store(false)
}

// AppsDentro son las apps de este binario; nil si solo lleva una.
func AppsDentro() []AppDentro { return appsDentro }

// vaDentro dice si una de las apps de este binario atiende ese esquema.
func vaDentro(esquema string) bool {
	return slices.ContainsFunc(appsDentro, func(x AppDentro) bool { return api.EsquemaOfficeInstalado(x.Marca.Clave()) == esquema })
}

// botonDeApps es el selector de la barra en un binario con varias apps: el sistema solo ve
// una, así que ir de una a otra es cosa suya. nil en los demás.
func (l *App) botonDeApps() fyne.CanvasObject {
	if len(appsDentro) < 2 {
		return nil
	}
	var b *ui.Boton
	b = BotonDeBarra("", iconos.Rejilla, func() {
		items := make([]fyne.CanvasObject, 0, len(appsDentro))
		for _, x := range appsDentro {
			if x.Marca.Clave() == l.Producto {
				continue
			}
			items = append(items, ui.NuevoElementoMenu(x.Marca.Nombre(), iconos.Ninguno, func() {
				if err := x.Abrir(""); err != nil {
					slog.Warn("local: no se pudo abrir la app", "app", x.Marca.Clave(), "error", err)
				}
			}))
		}
		ui.NuevoMenu(items...).Mostrar(b)
	})
	b.Rotulo = ui.TextoModo(l.Idioma(), "apps")
	return b
}
