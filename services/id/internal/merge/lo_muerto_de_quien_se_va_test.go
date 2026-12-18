// SPDX-License-Identifier: Apache-2.0

package merge

import (
	"errors"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// Lo muerto de una persona solo se borra fuera de la purga del tenant si su cuenta
// no vuelve: la borró ella o la suprimió una solicitud RGPD. Una baja por
// administración o por SCIM, una cuenta viva que ya no es miembro o una que Sytue
// ID no conoce, no. La supresión manda sobre la baja propia, y la baja propia ya
// anonimizada sale como account_purged: con esos dos se borra también lo que
// `alive_if` daría por vivo.
//
// VISTO EN ROJO (2026-12-13): tomando cualquier cuenta borrada por una baja
// propia (el caso por defecto devolvía account_deleted), «cerrada por
// administración» y «scim» borraban; y mirando la baja propia antes que la
// supresión, «supresión de una baja propia» salía como account_deleted. Sin el
// caso de la anonimizada, «baja propia anonimizada» salía como account_deleted;
// y sin exigir la baja propia para él, «anonimizada sin baja propia» borraba.
func TestSoloSeBorraLoMuertoDeQuienNoVuelve(t *testing.T) {
	hace := time.Now().Add(-365 * 24 * time.Hour)
	borrada := QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusDeleted}
	casos := []struct {
		nombre string
		q      QuienSeFue
		motivo string
	}{
		{"miembro", QuienSeFue{OrgExiste: true, CuentaExiste: true, Miembro: true, Estado: domain.StatusActive}, ""},
		{"ex miembro con la cuenta viva", QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusActive}, ""},
		{"suspendida", QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusSuspended}, ""},
		{"cerrada por administración", func() QuienSeFue { q := borrada; q.CerradaEn = &hace; q.DatosBorrados = true; return q }(), ""},
		{"scim", borrada, ""},
		{"cuenta desconocida", QuienSeFue{OrgExiste: true, BajaPropia: true, Supresion: true}, ""},
		{"supresión con la cuenta viva", QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusActive, Supresion: true}, ""},
		{"baja propia", func() QuienSeFue { q := borrada; q.BajaPropia = true; return q }(), pg.DepartedAccountDeleted},
		{"baja propia sin la organización", func() QuienSeFue { q := borrada; q.OrgExiste = false; q.BajaPropia = true; return q }(), pg.DepartedAccountDeleted},
		{"supresión", func() QuienSeFue { q := borrada; q.Supresion = true; return q }(), pg.DepartedErasure},
		{"supresión de una baja propia", func() QuienSeFue { q := borrada; q.BajaPropia = true; q.Supresion = true; return q }(), pg.DepartedErasure},
		{"baja propia anonimizada", func() QuienSeFue { q := borrada; q.BajaPropia = true; q.Purgada = true; return q }(), pg.DepartedAccountPurged},
		{"supresión anonimizada", func() QuienSeFue { q := borrada; q.Supresion = true; q.Purgada = true; return q }(), pg.DepartedErasure},
		{"anonimizada sin baja propia", func() QuienSeFue { q := borrada; q.Purgada = true; return q }(), ""},
		{"anonimizada con la cuenta viva", QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusActive, BajaPropia: true, Purgada: true}, ""},
	}
	for _, c := range casos {
		motivo, ok := DecidirPurgaDeLoMuerto(c.q)
		if motivo != c.motivo || ok != (c.motivo != "") {
			t.Errorf("%s: %q %v; quiero %q", c.nombre, motivo, ok, c.motivo)
		}
	}
}

// El contrato de lo muerto tampoco tumba nunca la purga del tenant: aunque la base
// falle, devuelve nil y anota una vez por fuente de esa base. En una base sin
// fuentes (Mail) no hace nada.
//
// VISTO EN ROJO (2026-12-13): devolviendo el error del SAVEPOINT en vez de
// anotarlo, sobre la base de docs: «el contrato abortó la purga: base caída».
func TestElContratoDeLoMuertoNoAbortaLaPurga(t *testing.T) {
	var anotadas []LoMuertoEnPurga
	contrato := ContratoPurgarLoMuertoDelTenant("docs", "acme", func(m LoMuertoEnPurga) { anotadas = append(anotadas, m) })
	if err := contrato(t.Context(), txQueFalla{}); err != nil {
		t.Fatalf("el contrato abortó la purga: %v", err)
	}
	if len(anotadas) != 3 {
		t.Fatalf("anotadas %d; quiero las tres fuentes de docs", len(anotadas))
	}
	for _, a := range anotadas {
		if !errors.Is(a.Err, errBaseCaida) || a.Filas != 0 {
			t.Errorf("%s: %+v", a.Producto, a)
		}
	}
	anotadas = nil
	if err := ContratoPurgarLoMuertoDelTenant("mail", "acme", func(m LoMuertoEnPurga) { anotadas = append(anotadas, m) })(t.Context(), txQueFalla{}); err != nil || len(anotadas) != 0 {
		t.Fatalf("mail: %v %+v", err, anotadas)
	}
}
