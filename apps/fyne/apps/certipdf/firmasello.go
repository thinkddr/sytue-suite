// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

/*
EL SELLO DE TIEMPO DE LO QUE SE FIRMA AQUÍ con un fichero de certificado y el Drive en la
bóveda: quién lo pone, antes de firmar, y si lo ha puesto, después (`FirmarEnDispositivo`
de la web). Con el certificado del sistema ya lo dice la firma preparada (`loQueSeFirma`);
con el fichero, una autoridad caída dejaba la firma sin sello y nadie se enteraba.
*/

// selloDelServicio es lo que se sabe de la autoridad del despliegue.
type selloDelServicio struct {
	preguntado, sabido bool
	autoridad          string
}

// notaDelSello dice con qué sello saldrá la firma, o nil si aquí no sella el servicio.
func (d *dialogoFirmar) notaDelSello(ancho float32) fyne.CanvasObject {
	a := d.a
	if a.p.doc == nil || a.p.SelloDeTiempo != nil || d.sistema.prep != nil {
		return nil
	}
	servicio := a.p.doc.pdf.SelloDelServicio()
	if servicio == nil {
		return nil
	}
	if !d.sello.sabido {
		d.preguntarPorElSello(servicio)
		return nil
	}
	if d.sello.autoridad != "" {
		return notaDialogo(a.p.tv("pdf.device.stamp.on", i18n.Vars{"authority": d.sello.autoridad}), ancho)
	}
	return ui.NuevoParrafo(a.t("pdf.device.stamp.off"), tema.Texto2XS, ui.Normal, "warning-text",
		tema.De(fyne.CurrentApp().Settings().ThemeVariant())).A(ancho)
}

// preguntarPorElSello pregunta una vez por diálogo. No manda nada del documento.
func (d *dialogoFirmar) preguntarPorElSello(servicio *api.PDFSelloDelServicio) {
	if d.sello.preguntado {
		return
	}
	d.sello.preguntado = true
	p := d.a.p
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		autoridad := servicio.Autoridad(ctx)
		fyne.Do(func() {
			d.sello.sabido, d.sello.autoridad = true, autoridad
			d.a.rehacer()
		})
	}()
}

// avisoDelSello es qué ha pasado con el sello de una firma hecha aquí, o "".
func (p *Pantalla) avisoDelSello(r api.PDFAplicado) string {
	caido := r.Cabecera.Get("X-Sytue-Sello-Fallido") == "true"
	switch {
	case p.SelloDeTiempo != nil && caido:
		// La edición local no guarda en Drive: la frase de la web no le vale.
		return p.propio("selloNinguno") + ". " + p.t("pdf.error.timestampUnavailable")
	case p.SelloDeTiempo != nil:
		return ""
	case caido:
		return p.tv("pdf.device.signedNoStamp", i18n.Vars{"name": r.Fichero.Name})
	case r.Cabecera.Get("X-Sytue-Sello") == "si":
		return p.tv("pdf.device.signedStamped", i18n.Vars{"name": r.Fichero.Name})
	}
	return ""
}
