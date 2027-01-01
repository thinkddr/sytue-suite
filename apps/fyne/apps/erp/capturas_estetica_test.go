// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"os"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestCapturasEsteticas deja con SYTUE_CAPTURAS la lista de facturas en las ocho
// combinaciones de la auditoría del 2026-11-24 (ver `montaje.Capturar`).
func TestCapturasEsteticas(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	p, w := pantallaArnes(t, fyne.NewSize(1280, 800))
	t.Cleanup(w.Close)
	montaje.Capturar(t, w, "erp-lista", iconos.ERP, func(m montaje.MedidaCaptura) {
		p.Ventana = m.Tam
		p.Repintar()
	})
	// La ficha de una factura, con su barra de etapas.
	p.abrirFicha(&p.lista.Pagina.Registros[1], nil)
	montaje.Capturar(t, w, "erp-ficha", iconos.ERP, func(m montaje.MedidaCaptura) {
		p.Ventana = m.Tam
		p.Repintar()
	})
}

// TestCapturasEsteticasNombreLargo deja con SYTUE_CAPTURAS la lista con un cliente cuyo
// nombre no cabe: es lo que hacía encoger todas las columnas y partir las fechas y las
// referencias de todas las filas.
func TestCapturasEsteticasNombreLargo(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	p, w := pantallaArnes(t, fyne.NewSize(1280, 800))
	t.Cleanup(w.Close)
	p.lista.Pagina.Etiquetas["c1"] = "Suministros Industriales del Norte, Sociedad Limitada Unipersonal y Compañía de Distribución Comarcal"
	montaje.Capturar(t, w, "erp-lista-nombre-largo", iconos.ERP, func(m montaje.MedidaCaptura) {
		p.Ventana = m.Tam
		p.Repintar()
	})
}

// TestCapturasEsteticasInicio deja con SYTUE_CAPTURAS la portada del ERP —saludo,
// próximas obligaciones, resumen y áreas— en las mismas ocho combinaciones.
func TestCapturasEsteticasInicio(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	p, w := pantallaArnes(t, fyne.NewSize(1280, 800))
	t.Cleanup(w.Close)
	p.Abrir(Modelo{})
	arnes := portadaArnes(t, 1280)
	p.Catalogo.Modulos, p.Catalogo.Activos = arnes.Modulos, arnes.Activos
	p.Organizacion, p.SabeOrg = &api.ERPOrganizacion{Pais: "ES"}, true
	b := p.inicio
	b.Nombre, b.Resumen, b.Proximas, b.Hoy = arnes.Nombre, arnes.Resumen, arnes.Proximas, arnes.Hoy
	b.AlCambiar = func(Modulo, bool) {}
	montaje.Capturar(t, w, "erp-inicio", iconos.ERP, func(m montaje.MedidaCaptura) {
		p.Ventana = m.Tam
		p.Repintar()
	})
}
