// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !edicionlocal

package ui

import (
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
)

// TestLaEntradaDeUnaAppSaleSoloConElla: lo que una app pone en el menú de la cuenta se ve
// mientras es la que está al frente y hay sesión, y se va al quitarla.
func TestLaEntradaDeUnaAppSaleSoloConElla(t *testing.T) {
	c := nuevaCuentaBarra(traductorPrueba(t), suiteConSesion(t))
	alFrente := iconos.Contacts
	c.producto = func() iconos.Producto { return alFrente }
	hechas := 0
	vieja := PonerEnMenuDeCuenta("contacts", "Lo de aquí", iconos.Subir, func() {})
	quitar := PonerEnMenuDeCuenta("contacts", "Lo de aquí", iconos.Subir, func() { hechas++ })
	t.Cleanup(quitar)
	entrada := func() *ElementoMenu {
		for _, o := range c.contenido() {
			if e, ok := o.(*ElementoMenu); ok && e.Texto == "Lo de aquí" {
				return e
			}
		}
		return nil
	}
	vieja() // la sustituida ya no quita nada
	e := entrada()
	if e == nil {
		t.Fatal("no sale en el menú")
	}
	e.Tapped(nil)
	if hechas != 1 {
		t.Error("no hace lo suyo")
	}
	alFrente = iconos.Notes
	if entrada() != nil {
		t.Error("sale con otra app al frente")
	}
	alFrente = iconos.Contacts
	c.estado = estadoSesion{}
	if entrada() != nil {
		t.Error("sale sin sesión")
	}
	c.estado = c.s.Estado()
	quitar()
	if entrada() != nil {
		t.Error("sigue tras quitarla")
	}
}
