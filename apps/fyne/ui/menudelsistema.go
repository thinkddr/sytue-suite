// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"cmp"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// MenuDeLaApp es lo que cada app pone en la barra de menús de macOS; lo demás es igual en
// todas y lo hace `escritorio`. Es nativo entero, y no de Fyne, para que «Copiar» y «Pegar»
// funcionen también en los paneles del sistema.
type MenuDeLaApp struct {
	T *i18n.Translator
	// Nombre, si la app no trae el suyo en el paquete (`go run`).
	Nombre string
	// Acciones son las del icono ([ventana.AccionesRapidas]), que aquí van en Archivo.
	Acciones []escritorio.AccionRapida
	// Ajustes es lo de «Ajustes…» (⌘,). Atajos abre la hoja de atajos: sin ella, sin Ayuda.
	Ajustes, Atajos func()
}

// PonerMenuDelSistema pone la barra de menús. Con la ventana ya creada; se puede repetir. No
// hace nada fuera de macOS.
func PonerMenuDelSistema(m MenuDeLaApp) {
	if !escritorio.HayMenu() {
		return
	}
	_ = ponerMenu(escritorio.Menu{Textos: textosDelMenu(m), Acciones: m.Acciones, Hacer: m.hacer})
}

// ponerMenu es la puerta al sistema; los guardianes la sustituyen.
var ponerMenu = escritorio.PonerMenu

func textosDelMenu(m MenuDeLaApp) map[string]string {
	app := i18n.Vars{"app": cmp.Or(fyne.CurrentApp().Metadata().Name, m.Nombre)}
	r := make(map[string]string, len(escritorio.TextosDelMenu))
	for k, clave := range escritorio.TextosDelMenu {
		r[k] = m.T.T(clave, app)
	}
	if m.Atajos == nil {
		delete(r, "atajos")
	}
	return r
}

// hacer atiende una entrada. Va derecho, sin `fyne.Do`: ya llega por el hilo de la interfaz,
// como una tecla, y esperar un turno pegaría detrás de lo que se teclee a continuación.
func (m MenuDeLaApp) hacer(o escritorio.Orden, nativa uintptr) {
	switch o {
	case escritorio.OrdenAjustes:
		if m.Ajustes != nil {
			m.Ajustes()
		}
	case escritorio.OrdenAtajos:
		if m.Atajos != nil {
			m.Atajos()
		}
	default:
		if w := ventanaConTeclado(nativa); w != nil {
			darEdicion(o, w.Canvas())
		}
	}
}

// ventanaConTeclado es la ventana de la app que es esa del sistema, o nil si es un panel.
var ventanaConTeclado = func(nativa uintptr) fyne.Window {
	for _, w := range fyne.CurrentApp().Driver().AllWindows() {
		if nativa != 0 && ventana.Nativa(w) == nativa {
			return w
		}
	}
	return nil
}

// darEdicion hace con la entrada de Edición lo que haría Fyne con su tecla
// (`triggersShortcut`, internal/driver/glfw/window.go): el menú se queda la tecla antes de
// que ella la vea.
func darEdicion(o escritorio.Orden, c fyne.Canvas) {
	portapapeles := fyne.CurrentApp().Clipboard()
	foco, conFoco := c.Focused().(fyne.Shortcutable)
	var s fyne.Shortcut
	switch o {
	case escritorio.OrdenDeshacer:
		s = &fyne.ShortcutUndo{}
	case escritorio.OrdenRehacer:
		s = &fyne.ShortcutRedo{}
		if !conFoco {
			// Las apps apuntan ⇧⌘Z en el lienzo, que Fyne no traduce a «rehacer».
			s = &desktop.CustomShortcut{KeyName: fyne.KeyZ, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift}
		}
	case escritorio.OrdenCortar:
		s = &fyne.ShortcutCut{Clipboard: portapapeles}
	case escritorio.OrdenCopiar:
		s = &fyne.ShortcutCopy{Clipboard: portapapeles}
	case escritorio.OrdenPegar:
		s = &fyne.ShortcutPaste{Clipboard: portapapeles}
	case escritorio.OrdenSeleccionar:
		s = &fyne.ShortcutSelectAll{}
	default:
		return
	}
	if !conFoco {
		if l, ok := c.(fyne.Shortcutable); ok {
			l.TypedShortcut(s)
		}
		return
	}
	apagado, ok := foco.(interface {
		fyne.Disableable
		SelectedText() string
	})
	if !ok || !apagado.Disabled() || o == escritorio.OrdenCopiar {
		foco.TypedShortcut(s)
	}
}

// atajoAjustes es ⌘, que Mail tiene para los suyos.
var atajoAjustes = &desktop.CustomShortcut{KeyName: fyne.KeyComma, Modifier: fyne.KeyModifierShortcutDefault}

// PonerMenu pone la barra de menús de macOS de la app de `producto`, montada en `w` con esta
// barra. `t` lleva también el catálogo de la app.
func (b *BarraSuite) PonerMenu(w fyne.Window, producto string, t *i18n.Translator) {
	PonerMenuDelSistema(MenuDeLaApp{
		T: t, Nombre: b.marca.producto.Nombre(),
		Acciones: ventana.AccionesRapidas(producto, false, t),
		Ajustes: func() {
			// Mail tiene los suyos, y solo con alguien dentro; los de las demás son la cuenta.
			if l, ok := w.Canvas().(fyne.Shortcutable); ok && producto == "mail" && b.s != nil && b.s.Estado().Dentro() {
				l.TypedShortcut(atajoAjustes)
				return
			}
			base := api.ServiceURL(api.ApexProd, "id")
			if b.s != nil {
				base = b.s.URL("id")
			}
			_ = api.AbrirFuera(fyne.CurrentApp(), base+"/account")
		},
		Atajos: func() {
			if c := w.Canvas(); c.Overlays().Top() == nil {
				b.VerAtajos(c)
			}
		},
	})
}
