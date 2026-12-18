// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

// La baja que pide la persona («Borrar mi cuenta») y la supresión RGPD no
// esperan a Rooms (ADR 0091, enmienda del 2026-12-07): con Rooms o Synapse
// caídos fallaban con un 500 y la persona no tenía forma de irse. Lo intentan
// en el momento y, si no contesta, la revocación queda en el outbox con la MISMA
// versión que vio Rooms y la baja se confirma. Las bajas de administración
// siguen fallando cerradas, y una baja aplazada que no confirma se deshace
// entera y se compensa como cualquier otra.
//
// VISTO EN ROJO (2026-12-07): con cerrarCuenta llamando siempre a
// suspendExternalAccount, «baja_propia_con_Rooms_caído: error = rooms encrypted
// access could not be revoked; quiero <nil>», y lo mismo en «la baja aplazada
// que no confirma se deshace entera»; sin el límite de tres segundos, «Rooms
// esperó sin límite: quiero como mucho 3s»; y con CloseUser sin esperar,
// «baja_de_administración_con_Rooms_caído: error = <nil>; quiero rooms
// encrypted access could not be revoked».
func TestLaBajaPedidaPorLaPersonaNoEsperaARooms(t *testing.T) {
	const sub = "6f0e5c1a-1d2b-4f61-8a3e-0b7f2c9d4e15"
	caido := errors.New("rooms encrypted access could not be revoked")
	otroFallo := errors.New("otro paso de la baja falló")

	for _, caso := range []struct {
		nombre string
		rooms  error
		// propia es una baja que pide la persona: espera a Rooms como mucho
		// esperaRevocacionDeBaja.
		propia bool
		cambio func(context.Context, *Store) error
		// quiereErr es el error que tiene que devolver la baja.
		quiereErr error
		// aplazada dice si tiene que quedar en el outbox la revocación que vio Rooms.
		aplazada bool
		// compensada dice si tiene que quedar una activación de versión mayor.
		compensada bool
	}{
		{
			nombre: "baja propia con Rooms caído", rooms: caido, propia: true, aplazada: true,
			cambio: func(ctx context.Context, s *Store) error {
				_, err := s.cerrarCuenta(ctx, nil, sub, sub, "self-service", true)
				return err
			},
		},
		{
			nombre: "baja propia con Rooms en pie", propia: true,
			cambio: func(ctx context.Context, s *Store) error {
				_, err := s.cerrarCuenta(ctx, nil, sub, sub, "self-service", true)
				return err
			},
		},
		{
			nombre: "baja de administración con Rooms caído", rooms: caido, quiereErr: caido, compensada: true,
			cambio: func(ctx context.Context, s *Store) error {
				_, err := s.CloseUser(ctx, nil, sub, "", "por administración")
				return err
			},
		},
		{
			nombre: "la baja aplazada que no confirma se deshace entera", rooms: caido, propia: true, quiereErr: otroFallo, compensada: true,
			cambio: func(ctx context.Context, s *Store) error {
				return s.InTx(ctx, func(q pg.Querier) error {
					if _, err := s.cerrarCuenta(ctx, q, sub, sub, "self-service", true); err != nil {
						return err
					}
					return otroFallo
				})
			},
		},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			bd := &bdFalsa{vigentes: true}
			s := nuevoStore(bd, nil)
			var vista MatrixAccessChange
			s.SetExternalAccessGuard(ExternalAccessGuard{Apply: func(ctx context.Context, c MatrixAccessChange) error {
				vista = c
				if limite, ok := ctx.Deadline(); caso.propia && (!ok || time.Until(limite) > esperaRevocacionDeBaja) {
					t.Errorf("Rooms esperó sin límite: quiero como mucho %s", esperaRevocacionDeBaja)
				}
				return caso.rooms
			}})
			if err := caso.cambio(context.Background(), s); !errors.Is(err, caso.quiereErr) {
				t.Fatalf("error = %v; quiero %v", err, caso.quiereErr)
			}
			if vista.Subject != sub || vista.Tenant != "" || vista.Status != "suspended" || vista.Version <= 0 {
				t.Fatalf("Rooms vio %+v; quiero la revocación global de %s", vista, sub)
			}
			var revocaciones, activaciones []eventoFalso
			for _, e := range bd.confirmados {
				switch e.Tipo {
				case MatrixAccessRevoked:
					revocaciones = append(revocaciones, e)
				case MatrixAccessActive:
					activaciones = append(activaciones, e)
				}
			}
			if !caso.aplazada && len(revocaciones) != 0 {
				t.Fatalf("revocaciones en el outbox = %+v; no quiero ninguna", revocaciones)
			}
			if caso.aplazada {
				if len(revocaciones) != 1 || revocaciones[0].MatrixAccessChange != vista {
					t.Fatalf("revocaciones en el outbox = %+v; quiero solo la que vio Rooms, %+v, con su misma versión", revocaciones, vista)
				}
			}
			if !caso.compensada && len(activaciones) != 0 {
				t.Fatalf("activaciones en el outbox = %+v; no quiero ninguna", activaciones)
			}
			if caso.compensada {
				if len(activaciones) != 1 || activaciones[0].Status != "active" || activaciones[0].Version <= vista.Version {
					t.Fatalf("activaciones en el outbox = %+v; quiero una que deshaga la revocación %d", activaciones, vista.Version)
				}
			}
		})
	}
}

// Quitar el guardián de Matrix un rato (ROOMS_ACCESS_URL y
// MATRIX_LIFECYCLE_SECRET fuera del despliegue) es la salida de operations para
// una caída larga de Rooms. Con el guardián como única señal, la purga de una
// baja que venciera en ese hueco anonimizaba sin esperar la revocación que
// seguía en el outbox y sin encolar el «deleted», y las claves de recuperación
// que Rooms custodia de esa persona se quedaban allí para siempre. La señal es
// que haya outbox: con él, la purga espera y encola aunque falte el guardián, y
// lo encolado sale cuando vuelva; sin él —una instalación sin Rooms—, ni espera
// ni encola.
//
// VISTO EN ROJO (2026-12-07): con la espera y el borrado atados al guardián,
// «guardián quitado y outbox en la base: la purga espera a Rooms = false; quiero
// true» y «… la purga no pidió a Rooms que borre lo que custodia: []».
func TestLaPurgaEsperaARoomsAunqueSeQuiteElGuardian(t *testing.T) {
	const sub = "0d4c2f7e-5b8a-4c3e-9f1d-7a6b5c4d3e2f"
	for _, caso := range []struct {
		nombre   string
		guardian bool
		outbox   bool
		espera   bool
	}{
		{nombre: "con el guardián", guardian: true, outbox: true, espera: true},
		{nombre: "guardián quitado y outbox en la base", outbox: true, espera: true},
		{nombre: "instalación sin Rooms"},
	} {
		bd := &bdFalsa{outbox: caso.outbox}
		s := nuevoStore(bd, nil)
		if caso.guardian {
			s.SetExternalAccessGuard(ExternalAccessGuard{Apply: func(context.Context, MatrixAccessChange) error { return nil }})
		}
		if _, err := s.PurgarCuentaPropia(context.Background(), sub, time.Now()); err != nil {
			t.Fatalf("%s: %v", caso.nombre, err)
		}
		if espera := strings.Contains(bd.anonimizar, revocacionPendienteSQL); espera != caso.espera {
			t.Errorf("%s: la purga espera a Rooms = %v; quiero %v", caso.nombre, espera, caso.espera)
		}
		var borrados []eventoFalso
		for _, e := range bd.confirmados {
			if e.Tipo == MatrixAccessRevoked && e.Status == "deleted" {
				borrados = append(borrados, e)
			}
		}
		switch {
		case caso.espera && (len(borrados) != 1 || borrados[0].Subject != sub || borrados[0].Tenant != "" || borrados[0].Version <= 0):
			t.Errorf("%s: la purga no pidió a Rooms que borre lo que custodia: %+v", caso.nombre, borrados)
		case !caso.espera && len(borrados) != 0:
			t.Errorf("%s: sin outbox encoló %+v", caso.nombre, borrados)
		}
	}
}
