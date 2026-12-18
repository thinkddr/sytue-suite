// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestCapturasEsteticas deja con SYTUE_CAPTURAS un PDF abierto en las ocho
// combinaciones de la auditoría del 2026-11-24 (ver `montaje.Capturar`), y la hoja
// «Firmar» encima.
func TestCapturasEsteticas(t *testing.T) {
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
