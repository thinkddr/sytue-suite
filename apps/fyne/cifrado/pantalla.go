// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"errors"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Las pantallas del desbloqueo, sobre la única tarjeta que hay (ui.Desbloqueo): la puerta
// (boveda.go), lo que se espera mientras abre, el fallo de quien la monta, la confirmación
// de vaciar y la fuente retenida. `franja` es la forma de lo que va ENCIMA de un editor o
// de una galería que siguen a la vista (AplicacionDriveConfig.Franja).

// marcaDe es el nombre del producto cuyos datos se abren («Sytue Drive»), o nada.
func marcaDe(producto string) string {
	if p, ok := iconos.ProductoDe(producto); ok {
		return p.Nombre()
	}
	return ""
}

// PantallaAbriendo es lo que se enseña mientras se descifra: la puerta en marcha y, ya
// entregada la bóveda, la espera a su diario local y a su repositorio. Las dos dicen lo
// mismo, y no se nota el paso de una a otra.
func PantallaAbriendo(translate func(string) string, producto string) *ui.Desbloqueo {
	d := ui.NuevoDesbloqueo(ui.DesbloqueoAbriendo, translate("matrix.unlocking"), translate("vault.gateOpeningBody"))
	d.Tarda = translate("vault.gateSlow")
	d.Marca, d.Nota = marcaDe(producto), translate("vault.gateNote")
	return d
}

// PantallaDeFallo es lo que enseña una app de la bóveda que no pudo abrir o cargar lo
// suyo: el aviso y, debajo, el código corto (CodigoFallo), que también va al registro
// con `donde` («el Drive de la bóveda»). Durante una fusión de la organización
// (api.ErrFusionEnCurso) no hay fallo ni código, como en la puerta (PuertaBoveda.fusion):
// lo guardado está bien, dice que se está fusionando (vault.releaseMerging) y
// «Reintentar» sirve cuando acabe. Las acciones las pone quien la enseña.
func PantallaDeFallo(translate func(string) string, producto, donde string, err error) *ui.Desbloqueo {
	var d *ui.Desbloqueo
	if errors.Is(err, api.ErrFusionEnCurso) {
		d = ui.NuevoDesbloqueo(ui.DesbloqueoEspera, translate("vault.gateLater"), translate("vault.releaseMerging"))
	} else {
		d = ui.NuevoDesbloqueo(ui.DesbloqueoFallo, translate("vault.attention"), translate("matrix.failed"))
		d.Codigo = avisarFallo(donde, err)
	}
	d.Marca = marcaDe(producto)
	return d
}

// botonDesbloqueo es una acción de la tarjeta, a lo ancho y grande; en una franja, el
// botón de siempre.
func botonDesbloqueo(texto string, variante ui.Variante, franja bool, hacer func()) *ui.Boton {
	talla := ui.TallaLG
	if franja {
		talla = ui.TallaMD
	}
	return ui.NuevoBoton(texto, hacer).Con(variante, talla)
}

// casillaDesbloqueo es una casilla de «Entiendo…», que se reparte en líneas.
func casillaDesbloqueo(texto string, cambiar func(bool)) *ui.Eleccion {
	c := ui.NuevaCasilla(texto, cambiar)
	c.AnchoEtiqueta = ui.AnchoDesbloqueo
	return c
}

// objetosDe pasa los que haya a la lista de una tarjeta.
func objetosDe[T fyne.CanvasObject](objs ...T) []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, 0, len(objs))
	for _, o := range objs {
		out = append(out, o)
	}
	return out
}
