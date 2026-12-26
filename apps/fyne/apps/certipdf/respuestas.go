// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// franjaRespuestas es la de lo escrito en el formulario y sin guardar.
func (p *Pantalla) franjaRespuestas() fyne.CanvasObject {
	if !p.hayEnElFormulario() {
		return nil
	}
	descartar := accionDeFranja(p.t("pdf.fill.discard"), "info-text", false, func() { p.panel.respuestas().descartar() })
	descartar.PY = tema.Espacio(1)
	descartar.Inerte = p.Trabajando
	guardar := NuevaAccion(p.t("pdf.fields.save"), p.guardarRespuestas)
	guardar.PX, guardar.PY = tema.Espacio(3), tema.Espacio(1)
	guardar.Fondo, guardar.FondoEncima, guardar.Tinta = "primary", "primary-hover", "on-primary"
	guardar.Inerte = p.Trabajando
	f := nuevaFranja("info-bg", "info-text", p.t("pdf.fill.pending"), p.anchoVentana, descartar, guardar)
	f.entreAcciones = tema.Espacio(2)
	return f
}

// loSinGuardar dice que hay algo sin guardar: respuestas o, si se escribe en la página o en las
// etiquetas, cambios.
func (p *Pantalla) loSinGuardar() string {
	if p.escribe != nil && p.escribe.sinGuardar() || p.hayEtiquetas() || p.hayRepaso() {
		return p.t("header.save.dirty")
	}
	return p.t("pdf.fill.pending")
}

// PreguntarSiHayRespuestas pregunta antes de seguir —abrir otro documento, cerrar la
// ventana— si hay algo escrito sin guardar, y dice si lo había. Al descartarlo, sigue.
func (p *Pantalla) PreguntarSiHayRespuestas(seguir func()) bool {
	if !p.HayRespuestas() {
		return false
	}
	if p.preguntandoRespuestas {
		return true
	}
	p.preguntandoRespuestas = true
	p.confirmarO(p.loSinGuardar(), p.t("pdf.fill.discard"), func() {
		p.preguntandoRespuestas = false
		p.escribe = nil
		p.panel.accesibleP.descartar()
		p.panel.repasoP.descartar()
		p.panel.respuestas().descartar()
		seguir()
	}, func() { p.preguntandoRespuestas = false })
	return true
}
