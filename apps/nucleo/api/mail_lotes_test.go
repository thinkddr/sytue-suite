// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// loteFixture es el núcleo del correo en la bóveda reducido a su regla de los lotes: UN
// mensaje por cambio, o `ErrPrivateMailOperation` (`changeMessage`; la fija
// TestPrivateMailFlagAndFolderChangesRetainExactUnknownEnvelopeJSON en nucleo/mail).
// Apunta lo que hace y puede fallar en un mensaje.
type loteFixture struct {
	privateMailFixture
	hechos []string
	falla  string
}

func (f *loteFixture) cambio(que string, ids []string) error {
	if len(ids) != 1 {
		return ErrPrivateMailOperation
	}
	if ids[0] == f.falla {
		return errors.New("se cortó la conexión")
	}
	f.hechos = append(f.hechos, que+" "+ids[0])
	return nil
}

func (f *loteFixture) SetFlagMany(_ context.Context, ids []string, marca string, poner bool) error {
	return f.cambio(fmt.Sprintf("marca %s %v", marca, poner), ids)
}

func (f *loteFixture) MoveMany(_ context.Context, ids []string, carpeta string) error {
	return f.cambio("mover a "+carpeta, ids)
}

func (f *loteFixture) ApplyLabel(_ context.Context, etiqueta string, ids []string, poner bool) error {
	return f.cambio(fmt.Sprintf("etiqueta %s %v", etiqueta, poner), ids)
}

// TestLosLotesDeLaBovedaVanMensajeAMensaje: con el correo en la bóveda, archivar o mover
// una conversación de varios mensajes, marcar varios y etiquetarlos fallaban enteros,
// porque el núcleo solo acepta un mensaje por cambio. Ahora van de uno en uno, en orden;
// si uno falla se para y se devuelve el error, con lo anterior ya hecho, y repetirlo
// termina el resto (los tres cambios son idempotentes).
//
// PEDIDO (roadmap, «Mail, 5 + 5 mejoras»): «los lotes del núcleo privado (`changeMessage`
// acepta un solo mensaje, así que `batchSetFlag`, `batchMove` y `SetFlagMany` fallan con
// más de uno)».
// VISTO EN ROJO (2026-12-06): pasando los ids tal cual a `m.data`, «mover tres mensajes:
// mail: operation unavailable through private data».
func TestLosLotesDeLaBovedaVanMensajeAMensaje(t *testing.T) {
	data := &loteFixture{privateMailFixture: privateMailFixture{scope: storage.Scope{Tenant: "acme", Subject: "alice", Product: "mail"}}}
	m, err := NewMail("https://closed.invalid", nil, nil).WithPrivateData(data)
	if err != nil {
		t.Fatal(err)
	}
	tres := []string{"m1", "m2", "m3"}
	if err := m.MoveMany(t.Context(), tres, "archive"); err != nil {
		t.Fatalf("mover tres mensajes: %v", err)
	}
	if err := m.SetFlagMany(t.Context(), tres[:2], MailFlagSeen, true); err != nil {
		t.Fatalf("marcar dos mensajes: %v", err)
	}
	if err := m.ApplyLabel(t.Context(), "viaje", tres[1:], true); err != nil {
		t.Fatalf("etiquetar dos mensajes: %v", err)
	}
	quiero := []string{
		"mover a archive m1", "mover a archive m2", "mover a archive m3",
		"marca " + MailFlagSeen + " true m1", "marca " + MailFlagSeen + " true m2",
		"etiqueta viaje true m2", "etiqueta viaje true m3",
	}
	if !slices.Equal(data.hechos, quiero) {
		t.Fatalf("se hizo\n  %q\ny se quería\n  %q", data.hechos, quiero)
	}

	// Falla el segundo: el primero queda hecho, el tercero no se intenta y vuelve el error.
	data.hechos, data.falla = nil, "m2"
	if err := m.MoveMany(t.Context(), tres, "trash"); err == nil {
		t.Fatal("un fallo a medias se dio por bueno")
	}
	if !slices.Equal(data.hechos, []string{"mover a trash m1"}) {
		t.Fatalf("tras fallar el segundo se hizo %q", data.hechos)
	}
	// Repetirlo, ya sin fallo, termina el resto.
	data.hechos, data.falla = nil, ""
	if err := m.MoveMany(t.Context(), tres, "trash"); err != nil || len(data.hechos) != 3 {
		t.Fatalf("repetir no terminó: %q, %v", data.hechos, err)
	}
	// Sin mensajes no hay nada que hacer ni que pedir.
	data.hechos = nil
	if err := m.MoveMany(t.Context(), nil, "trash"); err != nil || len(data.hechos) != 0 {
		t.Fatalf("sin mensajes: %q, %v", data.hechos, err)
	}
}
