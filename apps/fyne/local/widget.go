// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// alPublicarWidget es PonerWidgets.
var alPublicarWidget func(l *App, t *i18n.Translator, datos any)

// PonerWidgets dice cómo publican su widget nativo las apps de aquí. Lo pone `sincuenta`: los
// binarios de siempre llevan widgets y los de la edición no, y publicar arrastra código de la
// sesión que la edición no lleva (R-SIN-SYTUE).
func PonerWidgets(f func(l *App, t *i18n.Translator, datos any)) { alPublicarWidget = f }

// Widget da al widget nativo de la app de dónde leer: `datos`, la fachada que acaba de montar
// sobre su almacén, y `t`, el traductor de sus pantallas. One no lee de ninguna: nil. Lo llama
// cada app en cuanto tiene su almacén abierto (TestTodasLasAppsPublicanSuWidget).
func (l *App) Widget(t *i18n.Translator, datos any) {
	if alPublicarWidget != nil {
		alPublicarWidget(l, t, datos)
	}
}
