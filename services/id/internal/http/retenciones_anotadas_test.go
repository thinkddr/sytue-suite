// SPDX-License-Identifier: Apache-2.0

package http

import "testing"

// Una retención se anota la primera vez que se ve, no en cada pasada del barrido;
// otra persona, otro producto u otra acción son otra anotación, y una vez soltada o
// borrada (olvidar) una retención nueva vuelve a anotarse.
//
// VISTO EN ROJO (2026-12-13): con nueva devolviendo siempre true (lo de antes:
// auditar cada vez), la segunda pasada volvía a anotar; y con olvidar sin borrar,
// la retención posterior no se anotaba.
func TestLaRetencionSeAnotaUnaVez(t *testing.T) {
	var r retencionesAnotadas
	k := claveRetencion{accion: accionSueltaRetenida, producto: "drive", tenant: "acme", owner: "ana"}
	if !r.nueva(k) {
		t.Fatal("la primera vez no se anotó")
	}
	for range 3 {
		if r.nueva(k) {
			t.Fatal("la misma retención se anotó otra vez en la pasada siguiente")
		}
	}
	for _, otra := range []claveRetencion{
		{accion: accionPurgaRetenida, producto: "drive", tenant: "acme", owner: "ana"},
		{accion: accionSueltaRetenida, producto: "notes", tenant: "acme", owner: "ana"},
		{accion: accionSueltaRetenida, producto: "drive", tenant: "otra", owner: "ana"},
		{accion: accionSueltaRetenida, producto: "drive", tenant: "acme", owner: "bea"},
	} {
		if !r.nueva(otra) {
			t.Errorf("%+v es otra anotación y no se anotó", otra)
		}
	}
	r.olvidar(k)
	if !r.nueva(k) {
		t.Fatal("soltada la fuente, una retención posterior no se anotó")
	}
}
