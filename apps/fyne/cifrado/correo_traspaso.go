// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// pantallaReidentificar pide volver a entrar en Sytue ID cuando la bóveda ya está
// abierta pero su clave de firma no es la activa: tras un vaciado o un traspaso,
// Sytue ID pide una identificación reciente. Al volver se termina sin vaciar otra
// vez. Las pantallas del traspaso son de Mail (apps/mail, PasarABoveda y
// OfertaTraspaso) y llevan su catálogo; esta usa solo el común.
func pantallaReidentificar(t func(string) string, entrar, reintentar func()) *ui.Desbloqueo {
	d := ui.NuevoDesbloqueo(ui.DesbloqueoLlave, t("vault.gateTitle"), t("matrix.signInBody")).Con(
		botonDesbloqueo(t("vault.signInAgain"), ui.Primario, false, entrar),
		botonDesbloqueo(t("action.retry"), ui.Secundario, false, reintentar))
	d.Marca = marcaDe("mail")
	return d
}
