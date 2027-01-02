// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/connectors"
	"git.sytue.eu/sytue/one/services/bases/internal/domain"
)

// Datos es lo que ha contestado un origen.
type Datos struct {
	Columnas []domain.ColumnaDeOrigen
	Filas    [][]any
	// Cortados: el origen tenía más filas de las que se traen.
	Cortados bool
}

// Refresco es lo que ha cambiado al aplicarlos.
type Refresco struct {
	Rows      int  `json:"rows"`
	Added     int  `json:"added"`
	Updated   int  `json:"updated"`
	Removed   int  `json:"removed"`
	Rejected  int  `json:"rejected"`
	Truncated bool `json:"truncated"`
}

// Tarea es un refresco tomado: a dónde ir, con qué credencial y qué pedir.
type Tarea struct {
	Origen  Origen
	Sellada []byte
	Spec    json.RawMessage
	tarea
	hasta time.Time // el arrendamiento
}

type tarea struct {
	base, tabla string
	clase       connectors.Kind
	clave       string
	columnas    []domain.ColumnaAlimentada
}

// TablaPendiente es una tabla a la que le toca refrescarse, de cualquier organización.
type TablaPendiente struct{ Tenant, Tabla string }

// RefrescosPendientes da las tablas a las que ya les toca.
func (s *Store) RefrescosPendientes(ctx context.Context) ([]TablaPendiente, error) {
	var out []TablaPendiente
	err := s.pool.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.bases_publico', 'on', true)`); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT tenant, table_id::text FROM base_feeds
			 WHERE next_run_at <= now() AND (running_until IS NULL OR running_until < now())
			 ORDER BY next_run_at LIMIT 10`)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[TablaPendiente])
		return err
	})
	return out, err
}

// TomarRefresco arrienda el refresco de una tabla. A mano lo pide quien edita la base; el
// bucle (`solo`) no es nadie, y solo se lleva lo que ya toca.
func (s *Store) TomarRefresco(ctx context.Context, a domain.Actor, tabla string, solo bool) (Tarea, error) {
	var t Tarea
	err := s.en(ctx, a, func(tx pgx.Tx) error {
		if !solo {
			if _, err := autorizarTabla(ctx, tx, a, tabla, domain.AccGestionVistas); err != nil {
				return err
			}
		}
		var origen string
		var columnas []byte
		var libre, toca bool
		if err := errNoFilas(tx.QueryRow(ctx, `
			SELECT table_id::text, base_id::text, source_id::text, spec, columns, key_column,
			       running_until IS NULL OR running_until < now(), coalesce(next_run_at <= now(), false)
			  FROM base_feeds WHERE tenant = $1 AND table_id = $2 FOR UPDATE`, a.Tenant, tabla).
			Scan(&t.tabla, &t.base, &origen, &t.Spec, &columnas, &t.clave, &libre, &toca)); err != nil {
			return err
		}
		if !libre || (solo && !toca) {
			return ErrRefrescando
		}
		_ = json.Unmarshal(columnas, &t.columnas)
		if err := tx.QueryRow(ctx, `SELECT `+columnasOrigen+`, credentials FROM base_sources WHERE id = $1 AND tenant = $2`, origen, a.Tenant).
			Scan(&t.Origen.ID, &t.Origen.BaseID, &t.Origen.Name, &t.Origen.Kind, &t.Origen.Config, &t.Origen.HasCredentials,
				&t.Origen.CreatedAt, &t.Origen.UpdatedAt, &t.Sellada); err != nil {
			return err
		}
		t.clase = t.Origen.Kind
		return tx.QueryRow(ctx, `UPDATE base_feeds SET running_until = now() + $3::interval WHERE tenant = $1 AND table_id = $2 RETURNING running_until`,
			a.Tenant, tabla, arrendamiento).Scan(&t.hasta)
	})
	return t, err
}

// AplicarRefresco deja en la tabla lo que ha contestado el origen.
func (s *Store) AplicarRefresco(ctx context.Context, a domain.Actor, t Tarea, d Datos) (Refresco, error) {
	var r Refresco
	err := s.en(ctx, a, func(tx pgx.Tx) error {
		if err := sigueSiendoSuyo(ctx, tx, a, t); err != nil {
			return err
		}
		var err error
		r, err = aplicarDatos(ctx, tx, a, t.tarea, d)
		return err
	})
	if errors.Is(err, errTarde) {
		return r, ErrRefrescando
	}
	return r, err
}

// FallarRefresco anota por qué no ha salido y cuándo se vuelve a probar: cada fallo seguido
// dobla la espera, hasta un día.
func (s *Store) FallarRefresco(ctx context.Context, a domain.Actor, t Tarea, codigo string) error {
	err := s.en(ctx, a, func(tx pgx.Tx) error {
		if err := sigueSiendoSuyo(ctx, tx, a, t); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE base_feeds SET running_until = NULL, last_run_at = now(), last_error = $3, failures = failures + 1,
			       next_run_at = CASE WHEN refresh_minutes IS NOT NULL THEN
			           now() + make_interval(mins => greatest(refresh_minutes, least(refresh_minutes * (2 ^ least(failures, 10))::integer, 1440))) END
			 WHERE tenant = $1 AND table_id = $2`, a.Tenant, t.tabla, codigo)
		return err
	})
	if errors.Is(err, errTarde) {
		return nil // otro lo ha retomado: el resultado que cuenta es el suyo
	}
	return err
}

func sigueSiendoSuyo(ctx context.Context, tx pgx.Tx, a domain.Actor, t Tarea) error {
	var suyo bool
	err := tx.QueryRow(ctx, `SELECT coalesce(running_until = $3, false) FROM base_feeds WHERE tenant = $1 AND table_id = $2 FOR UPDATE`,
		a.Tenant, t.tabla, t.hasta).Scan(&suyo)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !suyo) {
		return errTarde
	}
	return err
}

// aplicarDatos deja la tabla igual que `d` tocando SOLO lo que cambia: un registro que sigue
// en el origen conserva su id, y con él los comentarios y los enlaces que otras tablas tengan
// hacia él. Las filas se reconocen por la columna clave o, sin ella, por ser iguales; las
// repetidas, por orden.
func aplicarDatos(ctx context.Context, tx pgx.Tx, a domain.Actor, t tarea, d Datos) (Refresco, error) {
	r := Refresco{Rows: len(d.Filas), Truncated: d.Cortados}
	campos, err := camposDe(ctx, tx, a, t.tabla)
	if err != nil {
		return r, err
	}
	destinos, err := camposParaColumnas(ctx, tx, a, &t, d, campos)
	if err != nil {
		return r, err
	}
	filas, rechazados := registrosDeFilas(d.Filas, destinos)
	r.Rejected = rechazados
	// Lo que hay en la tabla y no viene de fuera (las fórmulas) no cuenta para comparar.
	var suyos, ajenos []string
	for _, c := range campos {
		if !slices.ContainsFunc(t.columnas, func(x domain.ColumnaAlimentada) bool { return x.Field == c.ID }) {
			ajenos = append(ajenos, c.ID)
		}
	}
	clave := ""
	for _, c := range t.columnas {
		suyos = append(suyos, c.Field)
		if c.Name == t.clave && t.clave != "" {
			clave = c.Field
		}
	}
	if err := sincronizar(ctx, tx, a, t, filas, suyos, ajenos, clave, &r); err != nil {
		return r, err
	}
	if r.Added+r.Updated+r.Removed > 0 {
		rc, err := nuevoRecalculo(ctx, tx, a, t.base)
		if err != nil {
			return r, err
		}
		if rc != nil {
			if err := rc.tablaEntera(ctx, t.tabla); err != nil {
				return r, err
			}
		}
	}
	if _, err := tx.Exec(ctx, `
		UPDATE base_feeds SET columns = $3::jsonb, running_until = NULL, last_run_at = now(), last_ok_at = now(), last_error = '',
		       failures = 0, rejected = $4, truncated = $5, next_run_at = now() + make_interval(mins => refresh_minutes)
		 WHERE tenant = $1 AND table_id = $2`, a.Tenant, t.tabla, jsonDe(t.columnas), r.Rejected, r.Truncated); err != nil {
		return r, err
	}
	if r.Added+r.Updated+r.Removed == 0 {
		return r, nil // nada que contar: ni en la traza ni a quien la tiene abierta
	}
	return r, auditar(ctx, tx, a, t.base, &t.tabla, nil, nil, "table.refresh", nil, jsonDe(r))
}

// registrosDeFilas convierte las filas del origen en registros, cada columna en su campo de
// `destinos`, y cuenta los valores que no han cabido. No toca la base de datos.
func registrosDeFilas(filas [][]any, destinos []domain.Campo) (registros []map[string]json.RawMessage, rechazados int) {
	registros = make([]map[string]json.RawMessage, len(filas))
	for i, f := range filas {
		m := make(map[string]json.RawMessage, len(destinos))
		for j, c := range destinos {
			if c.ID == "" || j >= len(f) {
				continue
			}
			v, ok := domain.CeldaDeOrigen(c.Kind, f[j])
			if !ok {
				rechazados++
			}
			if v != nil {
				m[c.ID] = v
			}
		}
		rechazados += domain.AjustarRegistro(m)
		registros[i] = m
	}
	return registros, rechazados
}

// camposParaColumnas dice en qué campo cae cada columna que ha venido, por su posición. Una
// columna nueva crea su campo; la de un campo que alguien borró se queda fuera (Campo vacío).
func camposParaColumnas(ctx context.Context, tx pgx.Tx, a domain.Actor, t *tarea, d Datos, campos []domain.Campo) ([]domain.Campo, error) {
	nombres := domain.NombresDeColumnas(d.Columnas)
	out := make([]domain.Campo, len(nombres))
	hay := len(campos)
	for j, n := range nombres {
		if i := slices.IndexFunc(t.columnas, func(c domain.ColumnaAlimentada) bool { return c.Name == n }); i >= 0 {
			if k := slices.IndexFunc(campos, func(c domain.Campo) bool { return c.ID == t.columnas[i].Field }); k >= 0 {
				out[j] = campos[k]
			}
			continue
		}
		if hay >= domain.MaxCamposPorTabla {
			continue // ya no cabe: se queda fuera hasta que se borre algún campo
		}
		// Una API o un fichero no declaran el tipo de lo que mandan como texto.
		adivinar := !t.clase.EsSQL()
		c := domain.Campo{TableID: t.tabla, Name: n, Kind: domain.TipoDeColumna(d.Columnas[j], d.Filas, j, adivinar)}
		if err := crearCampo(ctx, tx, a, t.base, &c); err != nil {
			return nil, err
		}
		hay++
		out[j] = c
		t.columnas = append(t.columnas, domain.ColumnaAlimentada{Name: n, Field: c.ID})
	}
	return out, nil
}

// sincronizar compara las filas con los registros de la tabla y escribe la diferencia. La
// comparación la hace Postgres sobre jsonb, donde 1 y 1.0 son lo mismo y el orden de las
// claves no cuenta.
func sincronizar(ctx context.Context, tx pgx.Tx, a domain.Actor, t tarea, filas []map[string]json.RawMessage, suyos, ajenos []string, clave string, r *Refresco) error {
	// El mismo orden de bloqueos que un alta: la tabla y luego sus registros.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM base_tables WHERE id = $1 AND tenant = $2 FOR NO KEY UPDATE`, t.tabla, a.Tenant); err != nil {
		return err
	}
	if ajenos == nil {
		ajenos = []string{}
	}
	rows, err := tx.Query(ctx, `
		WITH nuevo AS (
			SELECT n, d, c, row_number() OVER (PARTITION BY c ORDER BY n) AS k
			  FROM (SELECT n, d, CASE WHEN $5::text = '' THEN d ELSE coalesce(d -> $5::text, 'null'::jsonb) END AS c
			          FROM jsonb_array_elements($3::jsonb) WITH ORDINALITY AS x(d, n)) y
		), viejo AS (
			SELECT id, d, c, row_number() OVER (PARTITION BY c ORDER BY created_at, id) AS k
			  FROM (SELECT id, created_at, d, CASE WHEN $5::text = '' THEN d ELSE coalesce(d -> $5::text, 'null'::jsonb) END AS c
			          FROM (SELECT id, created_at, data - $4::text[] AS d FROM base_records WHERE tenant = $1 AND table_id = $2) z) y
		)
		SELECT coalesce(v.id::text, ''), coalesce(n.n, 0)::integer
		  FROM nuevo n FULL JOIN viejo v ON n.c = v.c AND n.k = v.k
		 WHERE v.id IS NULL OR n.n IS NULL OR n.d <> v.d
		 ORDER BY n.n`, a.Tenant, t.tabla, jsonDe(filas), ajenos, clave)
	if err != nil {
		return err
	}
	var id string
	var n int
	var sobran, cambian []string
	var faltan, cambios []map[string]json.RawMessage
	if _, err := pgx.ForEachRow(rows, []any{&id, &n}, func() error {
		switch {
		case n == 0:
			sobran = append(sobran, id)
		case id == "":
			faltan = append(faltan, filas[n-1])
		default:
			cambian, cambios = append(cambian, id), append(cambios, filas[n-1])
		}
		return nil
	}); err != nil {
		return err
	}
	r.Added, r.Updated, r.Removed = len(faltan), len(cambian), len(sobran)
	if err := quitarRegistros(ctx, tx, a, t, sobran); err != nil {
		return err
	}
	for tanda := range slices.Chunk(indices(len(cambian)), tandaDeRefresco) {
		i, j := tanda[0], tanda[len(tanda)-1]+1
		if _, err := tx.Exec(ctx, `
			UPDATE base_records r SET data = (r.data - $3::text[]) || x.d, rev = r.rev + 1, updated_by = $4, updated_at = now()
			  FROM (SELECT ($5::uuid[])[n] AS id, d FROM jsonb_array_elements($6::jsonb) WITH ORDINALITY AS y(d, n)) x
			 WHERE r.id = x.id AND r.tenant = $1 AND r.table_id = $2`,
			a.Tenant, t.tabla, suyos, ActorDeRefresco, cambian[i:j], jsonDe(cambios[i:j])); err != nil {
			return err
		}
	}
	for tanda := range slices.Chunk(indices(len(faltan)), tandaDeRefresco) {
		i, j := tanda[0], tanda[len(tanda)-1]+1
		// Un microsegundo entre fila y fila: el orden por defecto de la tabla es el del origen.
		if _, err := tx.Exec(ctx, `
			INSERT INTO base_records (tenant, base_id, table_id, data, created_by, updated_by, created_at)
			SELECT $1::text, $2::uuid, $3::uuid, d, $4::text, $4::text, now() + ((n + $6) * interval '1 microsecond')
			  FROM jsonb_array_elements($5::jsonb) WITH ORDINALITY AS y(d, n)`,
			a.Tenant, t.base, t.tabla, ActorDeRefresco, jsonDe(faltan[i:j]), i); err != nil {
			return err
		}
	}
	return nil
}

// tandaDeRefresco son los registros que se escriben de una vez.
const tandaDeRefresco = 5000

func indices(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// quitarRegistros borra los que ya no están en el origen. Quien enlazaba con ellos pierde el
// enlace: el origen manda, y no se le puede pedir que conserve una fila.
func quitarRegistros(ctx context.Context, tx pgx.Tx, a domain.Actor, t tarea, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	enlazaban, err := textos(ctx, tx, `
		WITH quitados AS (DELETE FROM base_links WHERE tenant = $1 AND to_record = ANY($2::uuid[]) RETURNING from_table_id)
		SELECT DISTINCT from_table_id::text FROM quitados`, a.Tenant, ids)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM base_records WHERE tenant = $1 AND table_id = $2 AND id = ANY($3::uuid[])`, a.Tenant, t.tabla, ids); err != nil {
		return fmt.Errorf("quitar registros: %w", err)
	}
	if len(enlazaban) == 0 {
		return nil
	}
	rc, err := nuevoRecalculo(ctx, tx, a, t.base)
	if rc == nil || err != nil {
		return err
	}
	for _, tabla := range enlazaban {
		if err := rc.encolar(ctx, tabla); err != nil {
			return err
		}
	}
	return nil
}
