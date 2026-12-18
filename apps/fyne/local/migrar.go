// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
)

// PantallaDeMigrar pone en la ventana que la app está pasando lo suyo del almacén de antes
// a su base SQLite (§5.6, plan B), y da con qué mover la barra: sin medida mientras se lee
// lo de antes y con ella al copiarlo. Con decenas de miles de filas son segundos, y una
// ventana en blanco durante ellos parece colgada.
//
// Es una sola para Contacts (libreta), Photos (fototeca), Calendar (almanaque), Notepads
// (cuadernos) y Bases (tablas): las cinco migraciones dan el mismo almacen.Avance.
// cuenta, si no es nil, pone el rótulo de la
// barra («%d de %d fotos»); sin él, el porcentaje.
//
// La barra se mueve con fyne.Do: el avance llega desde la goroutine que migra.
func (l *App) PantallaDeMigrar(w fyne.Window, p iconos.Producto, titulo, texto string, cuenta func(hechas, total int) string) func(almacen.Avance) {
	barra := widget.NewProgressBarInfinite()
	medida := widget.NewProgressBar()
	medida.Hide()
	cuerpo := container.NewVBox(ui.NuevoVacio(titulo, texto), container.NewStack(barra, medida))
	w.SetContent(l.Montar(w, p, container.NewCenter(container.NewGridWrap(fyne.NewSize(520, cuerpo.MinSize().Height), cuerpo))))
	return func(a almacen.Avance) {
		if a.Fase != almacen.FaseCopiar || a.Total == 0 {
			return
		}
		fyne.Do(func() {
			if barra.Visible() {
				barra.Stop()
				barra.Hide()
				medida.Show()
			}
			if cuenta != nil {
				medida.TextFormatter = func() string { return cuenta(a.Hechas, a.Total) }
			}
			medida.SetValue(float64(a.Hechas) / float64(a.Total))
		})
	}
}
