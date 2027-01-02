// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"slices"
	"testing"
	"time"
)

// En «Invitar», una coma o un punto y coma confirman el correo, como en el «Para:» de
// cualquier programa, y una lista pegada entra entera (CampoInvitado.tsx). VISTO EN ROJO:
// solo confirmaban Intro y salir del campo, y al pegar una lista con saltos de línea el
// campo los cambiaba por espacios y no se entendía ni un correo.
func TestLaComaYLaListaPegadaAnadenInvitados(t *testing.T) {
	s := servicioConComite()
	a, _ := appConAlmacen(t, s, almacenMemoria{})
	e := Edicion{Inicio: a.P.Cursor, Fin: a.P.Cursor.Add(time.Hour), Zona: "UTC"}
	f := a.P.nuevoFormulario(e, a.destinos(), a.accionesFormulario(e))
	teclear := func(s string) {
		for _, r := range s {
			f.correo.TypedRune(r)
		}
	}
	queda := func(caso, campo string, invitados ...string) {
		t.Helper()
		if f.correo.Texto() != campo || !slices.Equal(f.e.Invitados, invitados) {
			t.Errorf("%s: el campo dice %q y los invitados son %v; quiero %q y %v", caso, f.correo.Texto(), f.e.Invitados, campo, invitados)
		}
	}
	teclear("ana@sytue.eu,")
	queda("coma", "", "ana@sytue.eu")
	teclear("luis@example.org;")
	queda("punto y coma", "", "ana@sytue.eu", "luis@example.org")
	teclear(",")
	queda("una coma sola", "", "ana@sytue.eu", "luis@example.org")

	// Una dirección sola se pega como siempre, para retocarla antes de añadirla.
	if f.correo.AlPegar == nil || f.correo.AlPegar("eva@example.org") {
		t.Fatal("una sola dirección pegada la coge el campo, no la lista")
	}
	if !f.correo.AlPegar("eva@example.org\nBob <bob@example.org>\r\nnada, tampoco") {
		t.Fatal("una lista con saltos de línea se la queda el campo y los pierde")
	}
	dentro := []string{"ana@sytue.eu", "luis@example.org", "eva@example.org", "bob@example.org"}
	queda("lista pegada", "nada, tampoco", dentro...)
	if f.errCorreo == "" {
		t.Error("lo que no se entiende se queda en el campo sin decir por qué")
	}
	// Corregirlo letra a letra no lo confirma a medias aunque lleve una coma dentro.
	teclear("@x.eu")
	queda("corrigiendo", "nada, tampoco@x.eu", dentro...)
}
