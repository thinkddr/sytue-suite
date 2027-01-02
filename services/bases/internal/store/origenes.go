// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/connectors"
	"git.sytue.eu/sytue/one/services/bases/internal/domain"
)

// Orígenes de datos externos y tablas alimentadas desde ellos (ADR 0103).
//
// Aquí solo está lo que se guarda. Ir a buscar los datos es cosa del paquete `origenes`, y
// ocurre SIEMPRE fuera de una transacción: un origen puede tardar un minuto en contestar.
// Por eso un refresco son dos transacciones —tomarlo (TomarRefresco) y aplicar lo que ha
// contestado (AplicarRefresco)— unidas por un arrendamiento: si entretanto otro lo ha
// tomado, o alguien ha cambiado la consulta, lo que llega tarde no se aplica.

// Límites de los orígenes.
const (
	MaxOrigenesPorBase = 20
	// MinutosMinimos es lo más a menudo que se refresca sola una tabla (el CHECK de la
	// migración 0040 dice lo mismo), y MinutosMaximos, lo menos: una semana.
	MinutosMinimos = 15
	MinutosMaximos = 7 * 24 * 60
	// arrendamiento es lo que un refresco puede tardar, de sobra: pasado, otro lo retoma.
	arrendamiento = 5 * time.Minute
)

// ActorDeRefresco firma lo que escribe un refresco, lo pida quien lo pida.
const ActorDeRefresco = "system:refresh"

// Errores de los refrescos.
var (
	// ErrRefrescando: ya hay uno en curso.
	ErrRefrescando = errors.New("bases: la tabla ya se está actualizando")
	// errTarde: el arrendamiento ya no es de quien lo tomó.
	errTarde = errors.New("bases: el refresco ha llegado tarde")
)

// Origen es una conexión a un sitio de fuera. Config es lo público; la credencial no sale
// nunca, solo se dice si la hay.
type Origen struct {
	ID             string          `json:"id"`
	BaseID         string          `json:"base_id"`
	Name           string          `json:"name"`
	Kind           connectors.Kind `json:"kind"`
	Config         json.RawMessage `json:"config"`
	HasCredentials bool            `json:"has_credentials"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// Alimentacion es de dónde se llena una tabla y cómo fue la última vez. Spec solo la ve
// quien administra la base: dice qué se pregunta y a quién.
type Alimentacion struct {
	TableID        string          `json:"table_id"`
	SourceID       string          `json:"source_id"`
	SourceName     string          `json:"source_name"`
	SourceKind     connectors.Kind `json:"source_kind"`
	Spec           json.RawMessage `json:"spec,omitempty"`
	KeyColumn      string          `json:"key_column"`
	RefreshMinutes *int            `json:"refresh_minutes"`
	LastRunAt      *time.Time      `json:"last_run_at"`
	LastOKAt       *time.Time      `json:"last_ok_at"`
	LastError      string          `json:"last_error"`
	Rejected       int             `json:"rejected"`
	Truncated      bool            `json:"truncated"`
	Running        bool            `json:"running"`
}

// noAlimentada exige que la tabla no se llene desde fuera: lo que alguien escribiera en ella
// desaparecería en el refresco siguiente.
func noAlimentada(ctx context.Context, tx pgx.Tx, a domain.Actor, tabla string) error {
	var hay bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM base_feeds WHERE tenant = $1 AND table_id = $2)`, a.Tenant, tabla).Scan(&hay); err != nil {
		return err
	}
	if hay {
		return domain.ErrAlimentada
	}
	return nil
}

const columnasOrigen = `id::text, base_id::text, name, kind, config, credentials IS NOT NULL, created_at, updated_at`

func leerOrigen(row pgx.CollectableRow) (o Origen, err error) {
	err = row.Scan(&o.ID, &o.BaseID, &o.Name, &o.Kind, &o.Config, &o.HasCredentials, &o.CreatedAt, &o.UpdatedAt)
	return o, err
}

// ListarOrigenes da los orígenes de una base (propietario).
func (s *Store) ListarOrigenes(ctx context.Context, a domain.Actor, base string) ([]Origen, error) {
	out := []Origen{}
	err := s.en(ctx, a, func(tx pgx.Tx) error {
		if err := autorizar(ctx, tx, a, base, "", domain.AccEsquema); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT `+columnasOrigen+` FROM base_sources WHERE tenant = $1 AND base_id = $2 ORDER BY created_at, id LIMIT $3`,
			a.Tenant, base, MaxOrigenesPorBase)
		if err != nil {
			return err
		}
		out, err = pgx.AppendRows(out, rows, leerOrigen)
		return err
	})
	return out, err
}

// CrearOrigen guarda un origen (propietario). Llega ya saneado y con su id puesto, porque la
// credencial `sellada` va atada a él.
func (s *Store) CrearOrigen(ctx context.Context, a domain.Actor, o Origen, sellada []byte) (Origen, error) {
	err := s.en(ctx, a, func(tx pgx.Tx) error {
		if err := autorizar(ctx, tx, a, o.BaseID, "", domain.AccEsquema); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM base_sources WHERE tenant = $1 AND base_id = $2`, a.Tenant, o.BaseID).Scan(&n); err != nil {
			return err
		}
		if n >= MaxOrigenesPorBase {
			return domain.ErrLimite
		}
		o.HasCredentials = len(sellada) > 0
		if err := tx.QueryRow(ctx, `
			INSERT INTO base_sources (id, tenant, base_id, name, kind, config, credentials, created_by)
			VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7, $8) RETURNING created_at, updated_at`,
			o.ID, a.Tenant, o.BaseID, o.Name, o.Kind, []byte(o.Config), sellada, a.Sub).Scan(&o.CreatedAt, &o.UpdatedAt); err != nil {
			return err
		}
		return auditar(ctx, tx, a, o.BaseID, nil, nil, nil, "source.create", nil, jsonDe(map[string]any{"name": o.Name, "kind": o.Kind}))
	})
	return o, err
}

// CambioDeOrigen es lo que `ActualizarOrigen` guarda. CambiaCredencial con Sellada nil la quita.
type CambioDeOrigen struct {
	Name             string
	Config           json.RawMessage
	CambiaCredencial bool
	Sellada          []byte
}

// ActualizarOrigen cambia un origen (propietario). `cambiar` decide a partir del que hay,
// con la fila bloqueada, y no puede ir a la red.
func (s *Store) ActualizarOrigen(ctx context.Context, a domain.Actor, id string, cambiar func(Origen) (CambioDeOrigen, error)) (Origen, error) {
	var o Origen
	err := s.en(ctx, a, func(tx pgx.Tx) error {
		var err error
		if o, _, err = origenDe(ctx, tx, a, id); err != nil {
			return err
		}
		c, err := cambiar(o)
		if err != nil {
			return err
		}
		o.Name, o.Config = c.Name, c.Config
		if c.CambiaCredencial {
			o.HasCredentials = len(c.Sellada) > 0
		}
		if err := tx.QueryRow(ctx, `
			UPDATE base_sources SET name = $3, config = $4::jsonb, updated_at = now(),
			       credentials = CASE WHEN $5 THEN $6 ELSE credentials END
			 WHERE id = $1 AND tenant = $2 RETURNING updated_at`,
			id, a.Tenant, o.Name, []byte(o.Config), c.CambiaCredencial, c.Sellada).Scan(&o.UpdatedAt); err != nil {
			return err
		}
		return auditar(ctx, tx, a, o.BaseID, nil, nil, nil, "source.update", nil, jsonDe(map[string]any{"name": o.Name, "credentials": c.CambiaCredencial}))
	})
	return o, err
}

// BorrarOrigen borra un origen (propietario); ErrReferenciado si alguna tabla se alimenta de él.
func (s *Store) BorrarOrigen(ctx context.Context, a domain.Actor, id string) error {
	return s.en(ctx, a, func(tx pgx.Tx) error {
		o, _, err := origenDe(ctx, tx, a, id)
		if err != nil {
			return err
		}
		var usado bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM base_feeds WHERE tenant = $1 AND source_id = $2)`, a.Tenant, id).Scan(&usado); err != nil {
			return err
		}
		if usado {
			return domain.ErrReferenciado
		}
		if _, err := tx.Exec(ctx, `DELETE FROM base_sources WHERE id = $1 AND tenant = $2`, id, a.Tenant); err != nil {
			return err
		}
		return auditar(ctx, tx, a, o.BaseID, nil, nil, nil, "source.delete", jsonDe(map[string]string{"name": o.Name}), nil)
	})
}

// OrigenConCredencial da un origen y su credencial cifrada, para ir a leerlo (propietario).
func (s *Store) OrigenConCredencial(ctx context.Context, a domain.Actor, id string) (o Origen, sellada []byte, err error) {
	err = s.en(ctx, a, func(tx pgx.Tx) error {
		o, sellada, err = origenDe(ctx, tx, a, id)
		return err
	})
	return o, sellada, err
}

// origenDe lee un origen, con la fila bloqueada, si el actor administra su base.
func origenDe(ctx context.Context, tx pgx.Tx, a domain.Actor, id string) (o Origen, sellada []byte, err error) {
	if err := errNoFilas(tx.QueryRow(ctx, `SELECT `+columnasOrigen+`, credentials FROM base_sources WHERE id = $1 AND tenant = $2 FOR UPDATE`, id, a.Tenant).
		Scan(&o.ID, &o.BaseID, &o.Name, &o.Kind, &o.Config, &o.HasCredentials, &o.CreatedAt, &o.UpdatedAt, &sellada)); err != nil {
		return o, nil, err
	}
	return o, sellada, autorizar(ctx, tx, a, o.BaseID, "", domain.AccEsquema)
}

// ---- tablas alimentadas ----

const consultaAlimentacion = `
	SELECT f.table_id::text, f.source_id::text, s.name, s.kind, f.key_column, f.refresh_minutes, f.last_run_at, f.last_ok_at,
	       f.last_error, f.rejected, f.truncated, coalesce(f.running_until > now(), false), f.spec
	  FROM base_feeds f JOIN base_sources s ON s.tenant = f.tenant AND s.id = f.source_id
	 WHERE f.tenant = $1 AND f.base_id = $2`

func leerAlimentacion(row pgx.CollectableRow) (f Alimentacion, err error) {
	err = row.Scan(&f.TableID, &f.SourceID, &f.SourceName, &f.SourceKind, &f.KeyColumn, &f.RefreshMinutes, &f.LastRunAt, &f.LastOKAt,
		&f.LastError, &f.Rejected, &f.Truncated, &f.Running, &f.Spec)
	return f, err
}

// alimentacionesDe da, por tabla, las que se llenan desde fuera, sin su consulta.
func alimentacionesDe(ctx context.Context, tx pgx.Tx, a domain.Actor, base string) (map[string]*Alimentacion, error) {
	rows, err := tx.Query(ctx, consultaAlimentacion+` LIMIT $3`, a.Tenant, base, domain.MaxTablasPorBase)
	if err != nil {
		return nil, err
	}
	todas, err := pgx.CollectRows(rows, leerAlimentacion)
	out := make(map[string]*Alimentacion, len(todas))
	for i := range todas {
		todas[i].Spec = nil
		out[todas[i].TableID] = &todas[i]
	}
	return out, err
}

// ObtenerAlimentacion da de dónde se llena una tabla, con su consulta (propietario).
func (s *Store) ObtenerAlimentacion(ctx context.Context, a domain.Actor, tabla string) (Alimentacion, error) {
	var f Alimentacion
	err := s.en(ctx, a, func(tx pgx.Tx) error {
		base, err := autorizarTabla(ctx, tx, a, tabla, domain.AccEsquema)
		if err != nil {
			return err
		}
		f, err = alimentacionDe(ctx, tx, a, base, tabla)
		return err
	})
	return f, err
}

func alimentacionDe(ctx context.Context, tx pgx.Tx, a domain.Actor, base, tabla string) (Alimentacion, error) {
	rows, err := tx.Query(ctx, consultaAlimentacion+` AND f.table_id = $3`, a.Tenant, base, tabla)
	if err != nil {
		return Alimentacion{}, err
	}
	f, err := pgx.CollectExactlyOneRow(rows, leerAlimentacion)
	return f, errNoFilas(err)
}

// EntradaAlimentacion es lo que elige quien administra la base al traer datos.
type EntradaAlimentacion struct {
	Spec           json.RawMessage // ya saneada
	KeyColumn      string
	RefreshMinutes *int // nil = solo a mano
}

func (e EntradaAlimentacion) valida(k connectors.Kind) error {
	if m := e.RefreshMinutes; m != nil && (*m < MinutosMinimos || *m > MinutosMaximos) {
		return fmt.Errorf("%w: se actualiza sola entre cada %d minutos y cada semana", domain.ErrInvalido, MinutosMinimos)
	}
	if e.RefreshMinutes != nil && !k.Programable() {
		return fmt.Errorf("%w: una aplicación conectada solo se actualiza a mano", domain.ErrInvalido)
	}
	if len([]rune(e.KeyColumn)) > domain.MaxLongNombre {
		return fmt.Errorf("%w: columna clave", domain.ErrInvalido)
	}
	return nil
}

// CrearTablaAlimentada crea una tabla con lo que acaba de contestar un origen: sus campos,
// con el tipo que les toca, y sus registros (propietario).
func (s *Store) CrearTablaAlimentada(ctx context.Context, a domain.Actor, origen, nombre string, e EntradaAlimentacion, d Datos) (TablaConCampos, Refresco, error) {
	var t TablaConCampos
	var r Refresco
	nombre, err := domain.LimpiarNombre(nombre)
	if err != nil {
		return t, r, err
	}
	err = s.en(ctx, a, func(tx pgx.Tx) error {
		o, _, err := origenDe(ctx, tx, a, origen)
		if err != nil {
			return err
		}
		if err := e.valida(o.Kind); err != nil {
			return err
		}
		if len(d.Columnas) == 0 {
			return fmt.Errorf("%w: el origen no ha devuelto ninguna columna", domain.ErrInvalido)
		}
		if len(d.Columnas) > domain.MaxCamposPorTabla {
			return fmt.Errorf("%w: más de %d columnas; elige cuáles traer", domain.ErrInvalido, domain.MaxCamposPorTabla)
		}
		t.Tabla = domain.Tabla{BaseID: o.BaseID, Name: nombre, Role: domain.RolPropietario}
		if err := crearTabla(ctx, tx, a, &t.Tabla); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO base_feeds (tenant, table_id, base_id, source_id, spec, key_column, refresh_minutes)
			VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7)`, a.Tenant, t.ID, o.BaseID, o.ID, []byte(e.Spec), e.KeyColumn, e.RefreshMinutes); err != nil {
			return err
		}
		if err := auditar(ctx, tx, a, o.BaseID, &t.ID, nil, nil, "table.feed", nil, jsonDe(map[string]string{"source": o.Name})); err != nil {
			return err
		}
		if r, err = aplicarDatos(ctx, tx, a, tarea{base: o.BaseID, tabla: t.ID, clase: o.Kind, clave: e.KeyColumn}, d); err != nil {
			return err
		}
		if t.Fields, err = camposDe(ctx, tx, a, t.ID); err != nil {
			return err
		}
		f, err := alimentacionDe(ctx, tx, a, o.BaseID, t.ID)
		t.Feed = &f
		return err
	})
	return t, r, err
}

// CambiarAlimentacion cambia qué se pide, por qué columna se reconoce cada fila o cada cuánto
// (propietario). Lo que esté en curso ya no se aplica, y los datos nuevos llegan con el
// refresco siguiente.
func (s *Store) CambiarAlimentacion(ctx context.Context, a domain.Actor, tabla string, cambiar func(Alimentacion) (EntradaAlimentacion, error)) (Alimentacion, error) {
	var f Alimentacion
	err := s.en(ctx, a, func(tx pgx.Tx) error {
		base, err := autorizarTabla(ctx, tx, a, tabla, domain.AccEsquema)
		if err != nil {
			return err
		}
		if f, err = alimentacionDe(ctx, tx, a, base, tabla); err != nil {
			return err
		}
		e, err := cambiar(f)
		if err != nil {
			return err
		}
		if err := e.valida(f.SourceKind); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE base_feeds SET spec = $3::jsonb, key_column = $4, refresh_minutes = $5, running_until = NULL, failures = 0,
			       next_run_at = now() + make_interval(mins => $5)
			 WHERE tenant = $1 AND table_id = $2`, a.Tenant, tabla, []byte(e.Spec), e.KeyColumn, e.RefreshMinutes); err != nil {
			return err
		}
		if f, err = alimentacionDe(ctx, tx, a, base, tabla); err != nil {
			return err
		}
		return auditar(ctx, tx, a, base, &tabla, nil, nil, "table.feed", nil, jsonDe(map[string]any{"source": f.SourceName, "minutes": e.RefreshMinutes}))
	})
	return f, err
}

// Desligar deja la tabla con los datos que tiene y la devuelve a la edición (propietario).
func (s *Store) Desligar(ctx context.Context, a domain.Actor, tabla string) error {
	return s.en(ctx, a, func(tx pgx.Tx) error {
		base, err := autorizarTabla(ctx, tx, a, tabla, domain.AccEsquema)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM base_feeds WHERE tenant = $1 AND table_id = $2`, a.Tenant, tabla)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrNoExiste
		}
		return auditar(ctx, tx, a, base, &tabla, nil, nil, "table.unfeed", nil, nil)
	})
}
