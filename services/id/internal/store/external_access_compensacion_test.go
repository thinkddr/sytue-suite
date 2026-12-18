// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// bdFalsa es lo justo de pg.Database para seguir una transacción de Sytue ID
// sin PostgreSQL: cuenta versiones de matrix_access_version_seq y guarda los
// cambios de acceso que el outbox publicaría, solo de las transacciones que
// confirman. Lo que no se espera aquí revienta (pgx.Tx y pg.Database a nil).
type bdFalsa struct {
	pg.Database
	vigentes    bool
	version     int64
	confirmados []eventoFalso
	// outbox es lo que contesta to_regclass('events_outbox'): si la tabla existe.
	outbox bool
	// anonimizar es el UPDATE con el que PurgarCuentaPropia anonimizó la ficha.
	anonimizar string
	// estado es el de la cuenta que lee suspendExternalAccount con la fila
	// bloqueada. Vacío: activa si vigentes, suspendida si no.
	estado domain.Status
}

// eventoFalso es un cambio de acceso publicado en el outbox, con su tipo.
type eventoFalso struct {
	Tipo string
	MatrixAccessChange
}

type txFalsa struct {
	pgx.Tx
	bd      *bdFalsa
	eventos []eventoFalso
}

func (b *bdFalsa) InTx(_ context.Context, fn func(pgx.Tx) error) error {
	tx := &txFalsa{bd: b}
	if err := fn(tx); err != nil {
		return err
	}
	b.confirmados = append(b.confirmados, tx.eventos...)
	return nil
}

func (t *txFalsa) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if strings.Contains(sql, "purged_at = now()") {
		t.bd.anonimizar = sql
	}
	if strings.Contains(sql, "INSERT INTO events_outbox") {
		e := eventoFalso{Tipo: args[2].(string)}
		if err := json.Unmarshal(args[4].(json.RawMessage), &e.MatrixAccessChange); err != nil {
			return pgconn.CommandTag{}, err
		}
		t.eventos = append(t.eventos, e)
	}
	return pgconn.NewCommandTag("UPDATE 1"), nil
}

func (t *txFalsa) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	switch {
	case strings.Contains(sql, "nextval('matrix_access_version_seq')"):
		t.bd.version++
		return filaFalsa{t.bd.version}
	case strings.Contains(sql, "SELECT status FROM users"):
		return filaFalsa{t.bd.estadoDeLaCuenta()}
	case strings.Contains(sql, "status='active'"):
		// La compensación mira, con el cerrojo tomado, si sigue vigente.
		return filaFalsa{t.bd.vigentes}
	case strings.Contains(sql, "FOR UPDATE"):
		return filaFalsa{args[0]}
	case strings.Contains(sql, "to_regclass('events_outbox')"):
		return filaFalsa{t.bd.outbox}
	}
	panic("consulta inesperada: " + sql)
}

func (b *bdFalsa) estadoDeLaCuenta() domain.Status {
	switch {
	case b.estado != "":
		return b.estado
	case b.vigentes:
		return domain.StatusActive
	}
	return domain.StatusSuspended
}

// Query no devuelve filas: lo justo para que la purga siga adelante (no hay
// cuenta personal que vaciar).
func (t *txFalsa) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return filasVacias{}, nil
}

type filasVacias struct{ pgx.Rows }

func (filasVacias) Next() bool { return false }
func (filasVacias) Close()     {}
func (filasVacias) Err() error { return nil }

type filaFalsa struct{ v any }

func (f filaFalsa) Scan(dest ...any) error {
	switch d := dest[0].(type) {
	case *int64:
		*d = f.v.(int64)
	case *string:
		*d = f.v.(string)
	case *domain.Status:
		*d = f.v.(domain.Status)
	case *bool:
		*d = f.v.(bool)
	default:
		return errors.New("destino inesperado")
	}
	return nil
}

// Cuando Sytue ID no confirma un cambio de ciclo de vida, Rooms puede haber
// aplicado ya la revocación: la confirma en su base antes de las revocaciones
// de salas y llamadas, y si una de esas falla, o la respuesta se corta o pasa de
// diez segundos, Sytue ID ve un error y deshace. La cuenta quedaba activa aquí
// y con la identidad de Matrix denegada en Rooms, sin Rooms ni el correo que aún
// va por Matrix, hasta que alguien de administración la tocara. Al deshacer, se
// encola una activación con versión nueva: Rooms solo la aplica si Sytue ID dice
// en vivo que la cuenta sigue activa.
//
// VISTO EN ROJO (2026-12-06): «Rooms_no_confirma_la_suspensión: activaciones
// confirmadas = []; quiero una que deshaga la revocación 1», y lo mismo en
// «Rooms_revoca_y_otro_paso_deshace».
func TestUnaRevocacionSinConfirmarSeCompensaConUnaActivacion(t *testing.T) {
	const sub = "4b1f3c1e-6a59-4d39-9d3f-2c8d3c6c2b1a"
	caido := errors.New("rooms encrypted access could not be revoked")
	otroFallo := errors.New("otro paso de la baja falló")

	for _, caso := range []struct {
		nombre     string
		rooms      error
		vigente    bool
		cambio     func(context.Context, *Store) error
		quiereErr  error
		compensada bool
	}{
		{
			nombre: "Rooms no confirma la suspensión", rooms: caido, vigente: true, quiereErr: caido, compensada: true,
			cambio: func(ctx context.Context, s *Store) error {
				_, err := s.SetUserStatus(ctx, nil, sub, domain.StatusSuspended)
				return err
			},
		},
		{
			nombre: "Rooms revoca y otro paso deshace", vigente: true, quiereErr: otroFallo, compensada: true,
			cambio: func(ctx context.Context, s *Store) error {
				return s.InTx(ctx, func(q pg.Querier) error {
					if err := s.suspendExternalAccount(ctx, q, sub, domain.StatusDeleted); err != nil {
						return err
					}
					return otroFallo
				})
			},
		},
		{
			nombre: "la cuenta ya no estaba activa", rooms: caido, quiereErr: caido,
			cambio: func(ctx context.Context, s *Store) error {
				_, err := s.SetUserStatus(ctx, nil, sub, domain.StatusSuspended)
				return err
			},
		},
		{
			nombre: "todo confirma",
			cambio: func(ctx context.Context, s *Store) error {
				return s.InTx(ctx, func(q pg.Querier) error {
					return s.suspendExternalAccount(ctx, q, sub, domain.StatusSuspended)
				})
			},
		},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			bd := &bdFalsa{}
			bd.vigentes = caso.vigente
			s := nuevoStore(bd, nil)
			var revocada int64
			s.SetExternalAccessGuard(ExternalAccessGuard{Apply: func(_ context.Context, c MatrixAccessChange) error {
				revocada = c.Version
				return caso.rooms
			}})
			if err := caso.cambio(context.Background(), s); !errors.Is(err, caso.quiereErr) {
				t.Fatalf("error = %v; quiero %v", err, caso.quiereErr)
			}
			if !caso.compensada {
				if len(bd.confirmados) != 0 {
					t.Fatalf("se encoló %+v sin nada que compensar", bd.confirmados)
				}
				return
			}
			if len(bd.confirmados) != 1 {
				t.Fatalf("activaciones confirmadas = %+v; quiero una que deshaga la revocación %d", bd.confirmados, revocada)
			}
			if a := bd.confirmados[0]; a.Tipo != MatrixAccessActive || a.Subject != sub || a.Tenant != "" || a.Status != "active" || a.Version <= revocada {
				t.Fatalf("activación %+v; quiero la de %s, global y con versión mayor que %d", a, sub, revocada)
			}
		})
	}
}
