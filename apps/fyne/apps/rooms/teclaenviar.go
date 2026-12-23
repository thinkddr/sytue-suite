// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

// Con qué tecla se envía, gemelo de lib/teclaEnviar.ts con los mismos casos
// (testdata/compartido.json). Por defecto Intro; quien escribe mensajes de varias líneas
// puede pedir Ctrl/⌘+Intro, y entonces Intro parte la línea.

// ClaveCtrlIntro es el ajuste en el almacén por persona.
const ClaveCtrlIntro = "sytue-rooms-enviar-con-ctrl-intro"

// EnviaLaTecla dice si un Intro envía, con Mayús o Ctrl/⌘ puestas y según el ajuste.
func EnviaLaTecla(mayus, ctrl, conCtrl bool) bool {
	return !mayus && (!conCtrl || ctrl)
}
