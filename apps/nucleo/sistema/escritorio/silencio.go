// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import "strings"

// # No molestar en Linux, lo que se decide
//
// Plasma lo dice por D-Bus (`Inhibited`); GNOME, con un ajuste suyo que el portal no da, y
// que se lee con `gsettings`. El cambio de ese ajuste sí se oye: dconf avisa por D-Bus de
// qué claves ha escrito.

// claveAvisosGNOME es «Avisos emergentes» de GNOME, que es lo que apaga No molestar, tal
// como la nombra dconf.
const claveAvisosGNOME = "/org/gnome/desktop/notifications/show-banners"

// silencioPedido junta las dos respuestas. `gnome` es lo que imprime gsettings; vacío, sin
// él, no pide nada.
func silencioPedido(inhibido bool, gnome string) bool {
	return inhibido || strings.TrimSpace(gnome) == "false"
}

// dconfToca dice si un aviso de dconf (`Notify`: prefijo y cambios relativos a él) puede
// haber cambiado `clave`. Restablecer una carpeta entera nombra solo la carpeta.
func dconfToca(clave, prefijo string, cambios []string) bool {
	for _, c := range cambios {
		if p := prefijo + c; p == clave || (strings.HasSuffix(p, "/") && strings.HasPrefix(clave, p)) {
			return true
		}
	}
	return false
}
