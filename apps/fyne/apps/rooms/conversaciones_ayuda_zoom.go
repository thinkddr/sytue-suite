// SPDX-License-Identifier: Apache-2.0
package rooms

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// paridad-web: apps/frontend/apps/rooms/src/pages/zoom.html.astro
// Se puede consultar la guía antes del consentimiento y sin salir de la aplicación.
func (c *conversacionExterna) guiaZoom() []fyne.CanvasObject {
	t := c.sa.P.T
	hijos := []fyne.CanvasObject{c.boton("external.zoom.help", func() { c.ayudaZoom = !c.ayudaZoom; c.pintar() })}
	if !c.ayudaZoom {
		return hijos
	}
	zoom := i18n.Vars{"provider": "Zoom"}
	paso := func(titulo string, lineas ...string) {
		hijos = append(hijos, ui.NuevoRotulo(t.T(titulo, nil), tema.TextoBase, ui.SemiNegrita, "text"))
		for _, linea := range lineas {
			hijos = append(hijos, c.texto(linea))
		}
	}
	paso("appConnection.authorize", t.T("external.zoom.start", nil), t.T("appConnection.authorizeBody", zoom))
	paso("appConnection.channels", t.T("external.allChannels", nil)+" › "+t.T("action.edit", nil)+" › "+t.T("appConnection.channels", nil)+" › "+t.T("action.save", nil))
	paso("external.open", t.T("external.zoom.use", nil), t.T("external.protection", zoom))
	paso("external.meet.title", t.T("external.zoom.body", nil))
	paso("integrations.bridgeDisconnect", t.T("external.title", nil)+" › "+t.T("sidebar.directMessages", nil)+" › Zoom › "+t.T("integrations.bridgeDisconnect", nil), t.T("external.disconnectBody", zoom))
	paso("external.zoom.assistance", t.T("external.chatUnavailable", zoom), t.T("external.zoom.support", nil))
	const correo = "soporte@sytue.eu"
	return append(hijos, ui.NuevoBoton(correo, func() {
		if err := api.AbrirCorreo(c.sa.Abridor, correo, t.T("external.zoom.help", nil), ""); err != nil {
			c.sa.P.Avisar(ui.AvisoPeligro, t.T("share.failed", nil))
		}
	}).Con(ui.Secundario, ui.TallaSM))
}
