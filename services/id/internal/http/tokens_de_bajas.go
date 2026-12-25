// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// LOS TOKENS DE SYTUE DEVX DE QUIEN SE VA DEJAN DE VALER SOLOS.
//
// Un token de DevX (`scl_…`) no es una sesión: vale lo que diga su fila, sin pasar por
// Sytue ID, y puede no caducar nunca. Quitarlo del equipo de DevX ya se lo llevaba;
// quitarlo de la ORGANIZACIÓN no, y quien se fue seguía desplegando en producción desde
// fuera con el que emitió.
//
// Se hace como lo demás de quien se va (fuentes_de_bajas.go): un reconciliador que mira
// el presente en cada pasada, por la misma vía a las bases de los servicios y sin
// endpoints ni secretos nuevos, y que alcanza también a lo que ya estaba así. No hay
// gracia de treinta días: aquella guarda lo de la persona por si vuelve, y esto es una
// llave. Quien vuelva emite otro.
//
// DevX recuerda un token resuelto un minuto (service.tokenTTL), que se suma a lo que
// tarde la pasada.

const (
	// cerrojoTokensDeBajas: una sola réplica barre a la vez.
	cerrojoTokensDeBajas = "sytue:barrido-tokens-de-bajas" //nolint:gosec // G101: nombre de un cerrojo
	// baseDeDevX es la de merge.Services que guarda los tokens.
	baseDeDevX = "cloud"
)

// sqlTokensEmitidos lista los que valen hoy, con quién los emitió. Los caducados ya no
// abren nada.
//
//nolint:gosec // G101: es SQL, sin ningún secreto
const sqlTokensEmitidos = `SELECT id::text, tenant, created_by FROM api_tokens
	WHERE created_by <> '' AND (expires_at IS NULL OR expires_at > now())`

// sqlRevocarTokens los borra y lo deja en la auditoría de DevX, donde mirará quien vea
// que su integración continua ha dejado de entrar.
//
//nolint:gosec // G101: es SQL, sin ningún secreto
const sqlRevocarTokens = `WITH fuera AS (
		DELETE FROM api_tokens WHERE tenant=$1 AND id = ANY($2::uuid[]) RETURNING id, name)
	INSERT INTO audit_events (tenant, action, resource, detail_json)
	SELECT $1, 'token.revoke', id::text, jsonb_build_object('name', name, 'reason', 'member_left') FROM fuera`

// BarrerTokensDeBajas es una pasada. Si otra réplica está en ello, o en este despliegue
// no hay DevX, no hace nada.
func (s *Server) BarrerTokensDeBajas(ctx context.Context) error {
	liberar, ok, err := s.store.CerrojoDeBarrido(ctx, cerrojoTokensDeBajas)
	if err != nil || !ok {
		return err
	}
	defer liberar()
	db, cerrar, err := s.abridor()(ctx, baseDeDevX)
	switch {
	case err != nil && baseInexistente(err):
		return nil
	case err != nil:
		return fmt.Errorf("tokens de quien se va: abrir la base de DevX: %w", err)
	}
	defer cerrar()
	emitidos, err := tokensEmitidos(ctx, db)
	if err != nil {
		return fmt.Errorf("tokens de quien se va: listar: %w", err)
	}
	var fallos []error
	for tenant, porAutor := range emitidos {
		if err := s.revocarTokensDeBajas(ctx, db, tenant, porAutor); err != nil {
			fallos = append(fallos, fmt.Errorf("tokens de quien se va en %s: %w", tenant, err))
		}
	}
	return errors.Join(fallos...)
}

// tokensEmitidos son los ids por organización y por quien los emitió.
func tokensEmitidos(ctx context.Context, db pg.Database) (map[string]map[string][]string, error) {
	out := map[string]map[string][]string{}
	err := db.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, sqlTokensEmitidos)
		if err != nil {
			return err
		}
		var id, tenant, autor string
		_, err = pgx.ForEachRow(rows, []any{&id, &tenant, &autor}, func() error {
			// Lo que no es un UUID no es una cuenta de Sytue ID: de ese no se puede decir
			// que se haya ido.
			if _, noEs := uuid.Parse(autor); noEs != nil {
				return nil //nolint:nilerr // saltarse la fila es lo que se quiere
			}
			if out[tenant] == nil {
				out[tenant] = map[string][]string{}
			}
			out[tenant][autor] = append(out[tenant][autor], id)
			return nil
		})
		return err
	})
	// La base existe y DevX aún no ha creado sus tablas.
	if pge, ok := errors.AsType[*pgconn.PgError](err); ok && pge.Code == "42P01" {
		return out, nil
	}
	return out, err
}

// revocarTokensDeBajas revoca los de quien ya no es de la organización `tenant`. Se
// borran los que se leyeron, y no «los de esa persona»: si vuelve mientras tanto, lo que
// emita ya no es de cuando se fue.
func (s *Server) revocarTokensDeBajas(ctx context.Context, db pg.Database, tenant string, porAutor map[string][]string) error {
	autores := make([]string, 0, len(porAutor))
	for autor := range porAutor {
		autores = append(autores, autor)
	}
	orgID, siguen, err := s.store.QuienesSiguen(ctx, tenant, autores)
	if err != nil {
		return err
	}
	if orgID == "" {
		// Sin organización con ese nombre no hay a quién preguntar: lo suyo lo borra la
		// purga del tenant, o lo está renombrando una fusión.
		return nil
	}
	for _, autor := range autores {
		if slices.Contains(siguen, autor) {
			continue
		}
		var n int64
		err := db.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
			if err := pg.SetTenant(ctx, tx, tenant); err != nil {
				return err
			}
			tag, err := tx.Exec(ctx, sqlRevocarTokens, tenant, porAutor[autor])
			n = tag.RowsAffected()
			return err
		})
		if err != nil {
			return err
		}
		if n == 0 {
			continue
		}
		s.log.InfoContext(ctx, "tokens de quien se va: revocados", "producto", baseDeDevX, "tenant", tenant, "tokens", n)
		_ = s.store.Audit(ctx, nil, store.AuditEntry{
			OrgID: orgID, Action: "org.api_tokens.revoked", Target: autor,
			Detail: map[string]any{"product": baseDeDevX, "tokens": n},
		})
	}
	return nil
}
