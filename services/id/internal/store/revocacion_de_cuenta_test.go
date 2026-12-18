// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// Qué revocación de la cuenta entera sale hacia Rooms según el estado que tenía
// la cuenta (antes) y el que pide quien llama (nuevo).
//
//   - Una cuenta ya borrada no manda nada: su «deleted», encolado por la purga, es
//     lo último que Rooms tiene que aplicar, y una suspensión posterior con
//     versión mayor lo dejaba viejo y las claves custodiadas no se borraban.
//   - UpdateUser (soloAlCambiar) solo llama a Rooms al dejar de estar activa: SCIM
//     manda el estado en cada PATCH, y uno de atributos de una cuenta suspendida
//     fallaba con Rooms caído.
//   - Lo demás, como antes: síncrona solo si estaba activa.
//
// VISTO EN ROJO (2026-12-13): con la regla de antes (manda siempre que el estado
// nuevo no sea `active`), «deleted → suspended: manda = true; quiero false», y lo
// mismo en deleted → deleted y en las dos de soloAlCambiar desde deleted; y
// «suspended → suspended solo al cambiar: manda = true; quiero false».
func TestQueRevocacionDeCuentaSaleHaciaRooms(t *testing.T) {
	const (
		activa     = domain.StatusActive
		suspendida = domain.StatusSuspended
		borrada    = domain.StatusDeleted
	)
	for _, caso := range []struct {
		antes, nuevo    domain.Status
		soloAlCambiar   bool
		manda, sincrona bool
	}{
		// Suspender, cerrar por administración, DELETE de SCIM.
		{antes: activa, nuevo: suspendida, manda: true, sincrona: true},
		{antes: activa, nuevo: borrada, manda: true, sincrona: true},
		{antes: suspendida, nuevo: suspendida, manda: true},
		{antes: suspendida, nuevo: borrada, manda: true},
		{antes: activa, nuevo: activa},
		{antes: suspendida, nuevo: activa},
		// Una cuenta ya borrada (purgada o no).
		{antes: borrada, nuevo: suspendida},
		{antes: borrada, nuevo: borrada},
		// UpdateUser.
		{antes: activa, nuevo: suspendida, soloAlCambiar: true, manda: true, sincrona: true},
		{antes: suspendida, nuevo: suspendida, soloAlCambiar: true},
		{antes: suspendida, nuevo: activa, soloAlCambiar: true},
		{antes: activa, nuevo: activa, soloAlCambiar: true},
		{antes: borrada, nuevo: suspendida, soloAlCambiar: true},
		{antes: borrada, nuevo: borrada, soloAlCambiar: true},
	} {
		manda, sincrona := revocacionDeCuenta(caso.antes, caso.nuevo, caso.soloAlCambiar)
		nombre := string(caso.antes) + " → " + string(caso.nuevo)
		if caso.soloAlCambiar {
			nombre += " solo al cambiar"
		}
		if manda != caso.manda {
			t.Errorf("%s: manda = %v; quiero %v", nombre, manda, caso.manda)
		}
		if sincrona != caso.sincrona {
			t.Errorf("%s: síncrona = %v; quiero %v", nombre, sincrona, caso.sincrona)
		}
	}
}

// Una suspensión desde la plataforma, un DELETE de SCIM repetido o un cierre
// repetido sobre una cuenta ya borrada no llegan a Rooms, ni con Rooms caído ni
// con Rooms en pie, y no fallan: lo que Rooms tiene que aplicar de esa cuenta
// (la revocación de su baja y el «deleted» de la purga) ya está pedido.
//
// VISTO EN ROJO (2026-12-13): con la regla de antes, «suspender desde la
// plataforma una cuenta purgada con Rooms en pie: Rooms vio [{… Status:suspended
// Version:1 Sincrona:false}]; quiero nada», y con Rooms caído además «rooms
// encrypted access could not be revoked»; lo mismo con el DELETE de SCIM sobre una
// cuenta ya borrada y al cerrar por administración una ya cerrada.
func TestUnaCuentaBorradaNoMandaNadaARooms(t *testing.T) {
	const sub = "6f1a2b3c-4d5e-4f60-8a9b-0c1d2e3f4a5b"
	caido := errors.New("rooms encrypted access could not be revoked")
	for _, caso := range []struct {
		nombre string
		cambio func(context.Context, *Store) error
	}{
		{"suspender desde la plataforma una cuenta purgada", func(ctx context.Context, s *Store) error {
			_, err := s.SetUserStatus(ctx, nil, sub, domain.StatusSuspended)
			return err
		}},
		{"un DELETE de SCIM sobre una cuenta ya borrada", func(ctx context.Context, s *Store) error {
			return s.DeleteUser(ctx, nil, sub)
		}},
		{"cerrar por administración una cuenta ya cerrada", func(ctx context.Context, s *Store) error {
			_, err := s.CloseUser(ctx, nil, sub, "", "por administración")
			return err
		}},
	} {
		for _, rooms := range []error{caido, nil} {
			nombre := caso.nombre + " con Rooms en pie"
			if rooms != nil {
				nombre = caso.nombre + " con Rooms caído"
			}
			bd := &bdFalsa{estado: domain.StatusDeleted}
			s := nuevoStore(bd, nil)
			var vistas []MatrixAccessChange
			s.SetExternalAccessGuard(ExternalAccessGuard{Apply: func(_ context.Context, c MatrixAccessChange) error {
				vistas = append(vistas, c)
				return rooms
			}})
			err := caso.cambio(context.Background(), s)
			if len(vistas) != 0 {
				t.Errorf("%s: Rooms vio %+v; quiero nada", nombre, vistas)
			}
			if err != nil {
				t.Errorf("%s: %v", nombre, err)
			}
			if len(bd.confirmados) != 0 {
				t.Errorf("%s: se encoló %+v; quiero nada", nombre, bd.confirmados)
			}
		}
	}
}
