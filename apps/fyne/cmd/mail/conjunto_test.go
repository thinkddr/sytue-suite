// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/secciones/mail"
)

// enSytueMail son los productos que Sytue Mail puede llevar dentro con la etiqueta
// `conjunto` (decisión del dueño, 2026-12-06): Contacts y nada más. La ofimática y el
// resto van en Sytue One (`cmd/hub`); Calendar, Rooms y Cast, en sus propias apps.
var enSytueMail = map[string]bool{"contacts": true}

// TestElConjuntoSoloLlevaLoDecidido: cada sección de Sytue Mail es uno de los productos
// decididos, una sola vez, con su marca y con qué montarla; y Mail no está en la lista,
// porque es la principal. Corre con y sin la etiqueta (`go test -tags goolm,conjunto
// ./cmd/mail/`): sin ella no hay ninguna.
func TestElConjuntoSoloLlevaLoDecidido(t *testing.T) {
	vistas := map[string]bool{mail.Seccion.Producto: true}
	for _, s := range secciones {
		switch {
		case s.Producto == mail.Seccion.Producto:
			t.Errorf("Sytue Mail lleva a Mail como sección; ya es la principal")
		case !enSytueMail[s.Producto]:
			t.Errorf("Sytue Mail lleva %q, que no es uno de los productos decididos", s.Producto)
		case vistas[s.Producto]:
			t.Errorf("Sytue Mail lleva %q dos veces", s.Producto)
		case s.Marca.Clave() != s.Producto:
			t.Errorf("la sección %q lleva la marca de %q", s.Producto, s.Marca.Clave())
		case s.Traductor == nil || s.Montar == nil:
			t.Errorf("la sección %q no dice cómo traducirse o montarse", s.Producto)
		}
		vistas[s.Producto] = true
	}
}
