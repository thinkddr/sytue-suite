// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestCapturasEsteticas deja con SYTUE_CAPTURAS un PDF abierto en las ocho
// combinaciones de la auditoría del 2026-11-24 (ver `montaje.Capturar`), y la hoja
// «Firmar» encima.
func TestCapturasEsteticas(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	p, w := documentoDeRecorrido(t)
	montaje.Capturar(t, w, "certipdf-documento", iconos.PDF)
	// El panel de páginas como cajón en el teléfono (en escritorio va siempre a la vista).
	p.PanelAbierto = true
	p.Recomponer()
	montaje.Capturar(t, w, "certipdf-paginas", iconos.PDF)
	p.PanelAbierto = false
	p.Recomponer()
	montaje.Capturar(t, w, "certipdf-firmar", iconos.PDF, func(montaje.MedidaCaptura) {
		if p.dialogo != nil {
			p.dialogo.cerrar()
		}
		p.abrirDialogo(DialogoFirmar)
	})
}

// TestCapturasEsteticasPortada deja con SYTUE_CAPTURAS la portada —con recientes, uno
// de nombre largo, y sin ninguno— en las mismas ocho combinaciones.
func TestCapturasEsteticasPortada(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	p, w := portadaMontada(t, fyne.NewSize(1280, 800))
	dia := func(d int) time.Time { return time.Date(2026, 11, d, 10, 0, 0, 0, time.UTC) }
	p.Portada.Lista = []api.File{
		{ID: "1", Name: "Contrato de arrendamiento.pdf", UpdatedAt: dia(29)},
		{ID: "2", Name: "Factura 2026-0412 — Suministros Industriales del Norte, S. L. (rectificativa).pdf", UpdatedAt: dia(24)},
		{ID: "3", Name: "Nómina octubre.pdf", UpdatedAt: dia(19)},
		{ID: "4", Name: "Escritura de constitución.pdf", UpdatedAt: dia(14)},
		{ID: "5", Name: "Modelo 303.pdf", UpdatedAt: dia(9)},
	}
	recomponer := func(montaje.MedidaCaptura) { p.Portada.Recomponer() }
	montaje.Capturar(t, w, "certipdf-portada", iconos.PDF, recomponer)
	p.Portada.Lista = []api.File{}
	montaje.Capturar(t, w, "certipdf-portada-vacia", iconos.PDF, recomponer)
}

// TestCapturasDePedirFirma deja con SYTUE_CAPTURAS «Pedir firma» con tres personas, sus
// plazos y una cadena ya pedida, que es cuando el diálogo tiene más que repartir a 390.
func TestCapturasDePedirFirma(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	p, w := documentoDeRecorrido(t)
	caduca := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	montaje.Capturar(t, w, "certipdf-pedir-firma", iconos.PDF, func(montaje.MedidaCaptura) {
		if p.dialogo != nil {
			p.dialogo.cerrar()
		}
		p.abrirDialogo(DialogoPedirFirma)
		doc := p.doc
		p.doc = nil // que no pida las de verdad: son las de abajo
		d := nuevoDialogoPedirFirma(p.dialogo)
		p.doc = doc
		d.cargadas, d.caduca, d.recordar = true, 2, 1
		d.firmantes = []*ui.Entrada{d.nuevoFirmante(), d.nuevoFirmante(), d.nuevoFirmante()}
		d.firmantes[0].PonerTexto("irati.etxeberria@acme.eu")
		d.firmantes[1].PonerTexto("@leire")
		d.pedidas = [][]api.PDFPeticionFirma{{
			{ID: "1", CorreoDestino: "irati.etxeberria.arrizabalaga@acme.eu", Estado: api.PDFFirmaFirmada, RutaFirmada: "/PDF/b.pdf", Caduca: &caduca},
			{ID: "2", CorreoDestino: "leire@acme.eu", Estado: api.PDFFirmaPendiente, Turno: 1},
			{ID: "3", CorreoDestino: "ana@acme.eu", Estado: api.PDFFirmaEnEspera, Turno: 2},
		}}
		p.dialogo.pintar = d.vista
		p.dialogo.rehacer()
	})
}
