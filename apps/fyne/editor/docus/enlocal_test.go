// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/biblioteca"
)

// TestEnLocalSeGuardaSinSecuenciaNiCanal: en el equipo no coedita nadie más, así que no se lleva
// la secuencia letra a letra ni se llama a un servicio que no existe; lo escrito se guarda, se
// encadena con el guardado siguiente y vuelve al abrirlo.
//
// VISTO EN ROJO sin mirar Coedita (lleva la secuencia) y sin mirar HayCanal (abre el canal).
func TestEnLocalSeGuardaSinSecuenciaNiCanal(t *testing.T) {
	b, err := biblioteca.Abrir(t.TempDir(), "docs", biblioteca.Persona{ID: "yo"})
	if err != nil {
		t.Fatal(err)
	}
	svc, err := api.NewDocs("", nil, nil).WithPrivateData(b)
	if err != nil {
		t.Fatal(err)
	}
	d, _, err := b.CreateDocumentFromSource(t.Context(), api.DocText, "Carta", "")
	if err != nil {
		t.Fatal(err)
	}
	a := appDePrueba(t, &servicioDocs{rol: "editor"})
	a.Svc, a.EnVivo = svc, true
	a.AbrirID(d.ID, "")
	ab := a.abierto
	if ab == nil || ab.ctx.SoloLectura {
		t.Fatal("no se abre para escribir")
	}
	if ab.co != nil {
		t.Error("lleva la secuencia de la coedición")
	}
	if ab.cerrarCanal != nil {
		ab.cerrarCanal()
		t.Error("abre un canal en vivo sin servicio")
	}
	for _, letra := range "hola" {
		ab.folio.pag.TypedRune(letra)
		a.guardar(ab)
		if ab.conflicto || ab.ctx.Guardado != editor.Limpio {
			t.Fatalf("al guardar tras %q: conflicto %v, estado %v", letra, ab.conflicto, ab.ctx.Guardado)
		}
	}
	a.sondear(ab)
	c, err := b.DocumentContent(t.Context(), d.ID, "doc:html")
	if err != nil || !strings.Contains(c.Value, "hola") {
		t.Errorf("la biblioteca tiene %q (%v)", c.Value, err)
	}
	a.AbrirID(d.ID, "")
	if got := a.abierto.folio.Serializar(); !strings.Contains(got, "hola") {
		t.Errorf("al volver a abrirlo dice %q", got)
	}
}
