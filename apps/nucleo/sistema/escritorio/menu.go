// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

// Orden es lo que pide una entrada del menú de macOS que atiende la app.
type Orden int

const (
	OrdenAjustes Orden = iota
	OrdenAtajos
	OrdenDeshacer
	OrdenRehacer
	OrdenCortar
	OrdenCopiar
	OrdenPegar
	OrdenSeleccionar
)

// Menu es la barra de menús de macOS: el de la app, Archivo, Edición, Ventana y Ayuda.
type Menu struct {
	// Textos son los de TextosDelMenu, ya en el idioma de la persona.
	Textos map[string]string
	// Acciones son las primeras de Archivo, las mismas que las del icono.
	Acciones []AccionRapida
	// Hacer atiende una entrada, en el hilo principal. `ventana` es la NSWindow que tiene el
	// teclado, o cero: puede ser un panel del sistema y no una de la app.
	Hacer func(o Orden, ventana uintptr)
}

// TextosDelMenu es qué clave del catálogo lleva cada entrada. Las que acaban en dos puntos
// son el selector de AppKit de las que ya pone GLFW, en inglés; las demás, las que se añaden.
var TextosDelMenu = map[string]string{
	"orderFrontStandardAboutPanel:": "shell.os.about",
	"hide:":                         "shell.os.hide",
	"hideOtherApplications:":        "shell.os.hideOthers",
	"unhideAllApplications:":        "shell.os.showAll",
	"terminate:":                    "shell.os.quit",
	"performMiniaturize:":           "shell.os.minimize",
	"performZoom:":                  "shell.os.zoom",
	"arrangeInFront:":               "shell.os.bringAll",
	"toggleFullScreen:":             "shell.os.fullscreen",

	"servicios":   "shell.os.services",
	"ventana":     "shell.os.window",
	"ajustes":     "shell.os.settings",
	"archivo":     "shell.os.file",
	"recientes":   "shell.os.recent",
	"vaciar":      "shell.os.clearRecent",
	"cerrar":      "shell.os.closeWindow",
	"edicion":     "shell.os.edit",
	"deshacer":    "shell.os.undo",
	"rehacer":     "shell.os.redo",
	"cortar":      "shell.os.cut",
	"copiar":      "ui.copy.copy",
	"pegar":       "shell.os.paste",
	"seleccionar": "shell.os.selectAll",
	"ayuda":       "shell.os.help",
	"atajos":      "shell.shortcuts.title",
}

// HayMenu dice si el sistema tiene una barra de menús fuera de la ventana: solo macOS. En
// Windows y Linux, Fyne la dibujaría dentro.
func HayMenu() bool { return hayMenu() }

// PonerMenu pone el menú, o cambia el que puso. Con la primera ventana ya creada, que es
// cuando nace la barra.
func PonerMenu(m Menu) error { return ponerMenu(m) }
