// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/services/bases/internal/domain"
)

// FichaDeInforme es un informe en la lista de la base.
type FichaDeInforme struct {
	ID        string    `json:"id"`
	BaseID    string    `json:"base_id"`
	Name      string    `json:"name"`
	Rev       int64     `json:"rev"`
	UpdatedBy string    `json:"updated_by"`
	UpdatedAt time.Time `json:"updated_at"`
}

// InformeGuardado es un informe con lo que lleva dentro.
type InformeGuardado struct {
	FichaDeInforme
	Content domain.Informe `json:"content"`
}

const columnasInforme = `id::text, base_id::text, name, rev, updated_by, updated_at`

func (f *FichaDeInforme) destinos() []any {
	return []any{&f.ID, &f.BaseID, &f.Name, &f.Rev, &f.UpdatedBy, &f.UpdatedAt}
}

// esUUID evita que un id mal formado llegue a Postgres como un error suyo: no existe, sin más.
func esUUID(id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return domain.ErrNoExiste
	}
	return nil
}

// ListarInformes da los informes de una base (lector).
func (s *Store) ListarInformes(ctx context.Context, a domain.Actor, base string) ([]FichaDeInforme, error) {
	out := []FichaDeInforme{}
	err := s.en(ctx, a, func(tx pgx.Tx) error {
		if err := autorizar(ctx, tx, a, base, "", domain.AccLeer); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT `+columnasInforme+` FROM base_reports WHERE tenant = $1 AND base_id = $2 ORDER BY position, created_at, id LIMIT $3`,
			a.Tenant, base, domain.MaxInformesPorBase)
		if err != nil {
			return err
		}
		out, err = pgx.AppendRows(out, rows, func(row pgx.CollectableRow) (f FichaDeInforme, err error) {
			return f, row.Scan(f.destinos()...)
		})
		return err
	})
	return out, err
}

// ObtenerInforme abre un informe (lector).
func (s *Store) ObtenerInforme(ctx context.Context, a domain.Actor, base, id string) (InformeGuardado, error) {
	var i InformeGuardado
	err := s.en(ctx, a, func(tx pgx.Tx) error {
		if err := autorizar(ctx, tx, a, base, "", domain.AccLeer); err != nil {
			return err
		}
		return i.leer(ctx, tx, a, base, id, "")
	})
	return i, err
}

func (i *InformeGuardado) leer(ctx context.Context, tx pgx.Tx, a domain.Actor, base, id, bloqueo string) error {
	var crudo []byte
	if err := errNoFilas(tx.QueryRow(ctx, `SELECT `+columnasInforme+`, content FROM base_reports WHERE id = $1 AND tenant = $2 AND base_id = $3`+bloqueo,
		id, a.Tenant, base).Scan(append(i.destinos(), &crudo)...)); err != nil {
		return err
	}
	return json.Unmarshal(crudo, &i.Content)
}

// CrearInforme guarda un informe nuevo al final de la lista (editor).
func (s *Store) CrearInforme(ctx context.Context, a domain.Actor, base, nombre string, contenido domain.Informe) (InformeGuardado, error) {
	i := InformeGuardado{}
	nombre, err := domain.LimpiarNombre(nombre)
	if err != nil {
		return i, err
	}
	if i.Content, err = domain.ValidarInforme(contenido); err != nil {
		return i, err
	}
	err = s.en(ctx, a, func(tx pgx.Tx) error {
		if err := autorizar(ctx, tx, a, base, "", domain.AccGestionVistas); err != nil {
			return err
		}
		var n, sitio int
		if err := tx.QueryRow(ctx, `SELECT count(*), coalesce(max(position), 0) + 1 FROM base_reports WHERE tenant = $1 AND base_id = $2`, a.Tenant, base).Scan(&n, &sitio); err != nil {
			return err
		}
		if n >= domain.MaxInformesPorBase {
			return domain.ErrLimite
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO base_reports (tenant, base_id, name, content, position, created_by, updated_by)
			VALUES ($1, $2, $3, $4::jsonb, $5, $6, $6) RETURNING `+columnasInforme,
			a.Tenant, base, nombre, jsonDe(i.Content), sitio, a.Sub).Scan(i.destinos()...); err != nil {
			return err
		}
		return auditar(ctx, tx, a, base, nil, nil, nil, "report.create", nil, jsonDe(map[string]string{"name": nombre}))
	})
	return i, err
}

// CambioDeInforme es lo que cambia de un informe; lo nil se queda como estaba. Rev es la
// versión sobre la que se ha trabajado: si ya no es la última, ErrConflicto.
type CambioDeInforme struct {
	Rev     int64           `json:"rev"`
	Name    *string         `json:"name"`
	Content *domain.Informe `json:"content"`
}

// ActualizarInforme guarda los cambios de un informe (editor).
func (s *Store) ActualizarInforme(ctx context.Context, a domain.Actor, base, id string, c CambioDeInforme) (FichaDeInforme, error) {
	if c.Name == nil && c.Content == nil {
		return FichaDeInforme{}, domain.ErrInvalido
	}
	var i InformeGuardado
	err := s.en(ctx, a, func(tx pgx.Tx) error {
		if err := autorizar(ctx, tx, a, base, "", domain.AccGestionVistas); err != nil {
			return err
		}
		if err := i.leer(ctx, tx, a, base, id, " FOR UPDATE"); err != nil {
			return err
		}
		if i.Rev != c.Rev {
			return domain.ErrConflicto
		}
		antes := i.Name
		var err error
		if c.Name != nil {
			if i.Name, err = domain.LimpiarNombre(*c.Name); err != nil {
				return err
			}
		}
		if c.Content != nil {
			if i.Content, err = domain.ValidarInforme(*c.Content); err != nil {
				return err
			}
		}
		if err := tx.QueryRow(ctx, `
			UPDATE base_reports SET name = $4, content = $5::jsonb, rev = rev + 1, updated_by = $6, updated_at = now()
			 WHERE id = $1 AND tenant = $2 AND base_id = $3 RETURNING `+columnasInforme,
			id, a.Tenant, base, i.Name, jsonDe(i.Content), a.Sub).Scan(i.destinos()...); err != nil {
			return err
		}
		// El contenido no va a la traza: se guarda solo mientras se diseña, y cada copia
		// pesaría lo que el informe.
		return auditar(ctx, tx, a, base, nil, nil, nil, "report.update", jsonDe(map[string]string{"name": antes}), jsonDe(map[string]any{"name": i.Name, "rev": i.Rev}))
	})
	return i.FichaDeInforme, err
}

// BorrarInforme borra un informe (editor). Las tablas de las que bebe no se tocan.
func (s *Store) BorrarInforme(ctx context.Context, a domain.Actor, base, id string) error {
	return s.en(ctx, a, func(tx pgx.Tx) error {
		if err := autorizar(ctx, tx, a, base, "", domain.AccGestionVistas); err != nil {
			return err
		}
		var nombre string
		if err := errNoFilas(tx.QueryRow(ctx, `DELETE FROM base_reports WHERE id = $1 AND tenant = $2 AND base_id = $3 RETURNING name`, id, a.Tenant, base).Scan(&nombre)); err != nil {
			return err
		}
		return auditar(ctx, tx, a, base, nil, nil, nil, "report.delete", jsonDe(map[string]string{"name": nombre}), nil)
	})
}
