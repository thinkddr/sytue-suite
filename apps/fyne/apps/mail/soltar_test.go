// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"

	"fyne.io/fyne/v2"
)

// TestSoltarTextoEnElRedactor: con el redactor abierto, el texto soltado sobre el cuerpo
// entra en el cuerpo, y el soltado sobre el asunto, en el asunto; sin redactor no entra
// en ninguna parte.
func TestSoltarTextoEnElRedactor(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	if b.Soltar("nada", fyne.NewPos(600, 400)) {
		t.Fatal("sin redactor, lo soltado ha entrado en algún sitio")
	}
	b.abrirRedactor(Borrador{Para: "grace@example.org"})
	r := b.redaccion.r
	d := fyne.CurrentApp().Driver()
	zona := r.rico.Zona().(fyne.CanvasObject)
	if !b.Soltar("Hola, Grace", d.AbsolutePositionForObject(zona).AddXY(5, 5)) || r.B.Cuerpo != "Hola, Grace" {
		t.Errorf("el cuerpo queda %q", r.B.Cuerpo)
	}
	if !b.Soltar("Plano", d.AbsolutePositionForObject(r.asunto).AddXY(5, 5)) || r.asunto.Texto() != "Plano" {
		t.Errorf("el asunto queda %q", r.asunto.Texto())
	}
}

// TestSoltarDireccionesEnDestinatarios: soltar una dirección sobre Para, Cc o Cco entra
// en ese campo como ficha (y con Cc/Cco plegados no entra en ellos).
func TestSoltarDireccionesEnDestinatarios(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.abrirRedactor(Borrador{Para: "grace@example.org, ", Cc: "ada@example.org, "})
	r := b.redaccion.r
	d := fyne.CurrentApp().Driver()

	// Sobre el área del campo Para (incluso sobre una ficha existente), entra como ficha nueva.
	if !b.Soltar("linus@example.org", d.AbsolutePositionForObject(r.para).AddXY(5, 5)) {
		t.Fatal("soltar sobre Para devolvió false")
	}
	if fichas, _ := PartirDirecciones(r.B.Para); len(fichas) != 2 || fichas[1] != "linus@example.org" {
		t.Fatalf("Para tras soltar: %q (%v)", r.B.Para, fichas)
	}

	// Sobre Cc y Cco cuando están visibles.
	if !b.Soltar("margaret@example.org", d.AbsolutePositionForObject(r.cc).AddXY(5, 5)) {
		t.Fatal("soltar sobre Cc devolvió false")
	}
	if fichas, _ := PartirDirecciones(r.B.Cc); len(fichas) != 2 || fichas[1] != "margaret@example.org" {
		t.Fatalf("Cc tras soltar: %q (%v)", r.B.Cc, fichas)
	}
	if !b.Soltar("alan@example.org", d.AbsolutePositionForObject(r.cco).AddXY(5, 5)) {
		t.Fatal("soltar sobre Cco devolvió false")
	}
	if fichas, _ := PartirDirecciones(r.B.Cco); len(fichas) != 1 || fichas[0] != "alan@example.org" {
		t.Fatalf("Cco tras soltar: %q (%v)", r.B.Cco, fichas)
	}

	// Con Cc/Cco plegados, soltar donde estaban no escribe en ellos.
	posCc := d.AbsolutePositionForObject(r.cc).AddXY(5, 5)
	b.abrirRedactor(Borrador{Para: "grace@example.org, "})
	if b.Soltar("oculto@example.org", posCc) && b.redaccion.r.B.Cc != "" {
		t.Fatalf("Cc plegado recibió texto: %q", b.redaccion.r.B.Cc)
	}
}
