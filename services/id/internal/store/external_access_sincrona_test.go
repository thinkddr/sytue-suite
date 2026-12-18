// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// Rooms deshace la revocación que marcó si Synapse falla, pero solo cuando Sytue
// ID se lo dice: en una orden síncrona, en la que aquí no cambia nada si Rooms no
// confirma y se compensa. Suspender, cerrar por administración y quitar de una
// organización lo son. La baja que pide la persona no: si Rooms no contesta, su
// revocación se queda en el outbox y la baja sigue; deshacerla dejaría la puerta
// abierta hasta el siguiente reintento.
//
// Tampoco la de una cuenta que ya no está activa aquí (suspendida): si falla,
// Sytue ID no la compensa (compensarRevocacion solo mira las vigentes), y si Rooms
// deshiciera la marca de la nueva perdería con ella la de cualquier revocación
// anterior que diera por entregada mientras tanto. Una cuenta ya borrada no manda
// nada (TestUnaCuentaBorradaNoMandaNadaARooms).
//
// VISTO EN ROJO (2026-12-13): sin `r.Sincrona = true` en applyExternalRevocation,
// «suspender: Rooms vio Sincrona=false; quiero true», y lo mismo al cerrar por
// administración y al quitar de una organización; poniéndolo también en
// revocarCuentaSinEsperar, «baja propia con Rooms caído: Rooms vio Sincrona=true;
// quiero false», y lo mismo con Rooms en pie. Y marcando como síncronas todas las
// de suspendExternalAccount, «un DELETE de SCIM sobre una cuenta suspendida: Rooms
// vio Sincrona=true; quiero false», y lo mismo al suspender una cuenta ya
// suspendida y al cerrar por administración una suspendida.
func TestSoloLasRevocacionesQueEsperanASytueIDVanComoSincronas(t *testing.T) {
	const sub = "0c2d7f55-3b9e-4a1c-8f60-5e4d1a2b3c4d"
	caido := errors.New("rooms encrypted access could not be revoked")
	for _, caso := range []struct {
		nombre   string
		rooms    error
		inactiva bool
		cambio   func(context.Context, *Store) error
		sincrona bool
	}{
		{
			nombre: "suspender", sincrona: true,
			cambio: func(ctx context.Context, s *Store) error {
				_, err := s.SetUserStatus(ctx, nil, sub, domain.StatusSuspended)
				return err
			},
		},
		{
			nombre: "cerrar por administración", rooms: caido, sincrona: true,
			cambio: func(ctx context.Context, s *Store) error {
				_, err := s.CloseUser(ctx, nil, sub, "", "por administración")
				return err
			},
		},
		{
			nombre: "quitar de una organización", sincrona: true,
			cambio: func(ctx context.Context, s *Store) error {
				return s.InTx(ctx, func(q pg.Querier) error {
					return s.removeExternalOrgAccess(ctx, q, "acme", sub)
				})
			},
		},
		{
			nombre: "un DELETE de SCIM sobre una cuenta suspendida", rooms: caido, inactiva: true,
			cambio: func(ctx context.Context, s *Store) error {
				return s.DeleteUser(ctx, nil, sub)
			},
		},
		{
			nombre: "suspender una cuenta ya suspendida", inactiva: true,
			cambio: func(ctx context.Context, s *Store) error {
				_, err := s.SetUserStatus(ctx, nil, sub, domain.StatusSuspended)
				return err
			},
		},
		{
			nombre: "cerrar por administración una cuenta suspendida", rooms: caido, inactiva: true,
			cambio: func(ctx context.Context, s *Store) error {
				_, err := s.CloseUser(ctx, nil, sub, "", "por administración")
				return err
			},
		},
		{
			nombre: "baja propia con Rooms caído", rooms: caido,
			cambio: func(ctx context.Context, s *Store) error {
				_, err := s.cerrarCuenta(ctx, nil, sub, sub, "self-service", true)
				return err
			},
		},
		{
			nombre: "baja propia con Rooms en pie",
			cambio: func(ctx context.Context, s *Store) error {
				_, err := s.cerrarCuenta(ctx, nil, sub, sub, "self-service", true)
				return err
			},
		},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			s := nuevoStore(&bdFalsa{vigentes: !caso.inactiva}, nil)
			var vistas []MatrixAccessChange
			s.SetExternalAccessGuard(ExternalAccessGuard{Apply: func(_ context.Context, c MatrixAccessChange) error {
				vistas = append(vistas, c)
				return caso.rooms
			}})
			_ = caso.cambio(context.Background(), s)
			if len(vistas) != 1 {
				t.Fatalf("Rooms vio %+v; quiero una revocación", vistas)
			}
			if vistas[0].Status == "active" || vistas[0].Sincrona != caso.sincrona {
				t.Fatalf("%s: Rooms vio Sincrona=%v; quiero %v", caso.nombre, vistas[0].Sincrona, caso.sincrona)
			}
		})
	}
}
