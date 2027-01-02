// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/services/bases/internal/domain"
)

// Las preguntas de un informe (ADR 0103): agregados sobre TODA la tabla, calculados en
// Postgres, con los mismos filtros que las vistas. Aquí se escribe SQL, y rige la regla de
// filtros.go: nada de lo que manda el cliente se concatena. Los ids de campo salen de los
// campos reales de la tabla y viajan como parámetros; lo demás sale de listas cerradas.

// ErrConsultaLenta: los datos del informe no se han calculado a tiempo.
var ErrConsultaLenta = errors.New("bases: el cálculo del informe tarda demasiado; acota los datos con un filtro")

// plazoDeConsulta es lo que puede tardar UNA pregunta.
const plazoDeConsulta = 10 * time.Second

// Respuesta es lo que contesta una pregunta. Cada fila lleva primero los grupos (texto, o null
// si el registro no tiene valor) y luego las medidas; o, si se pidieron columnas, esas columnas.
type Respuesta struct {
	ID   string  `json:"id"`
	Rows [][]any `json:"rows"`
	// Labels da nombre a los registros enlazados cuando se agrupa por un enlace: el grupo es su id.
	Labels    map[string]string `json:"labels,omitempty"`
	Truncated bool              `json:"truncated,omitempty"`
	// Error dice por qué ESTA pregunta no se ha podido contestar: missing (la tabla o un campo
	// ya no están), forbidden o invalid. Las demás se contestan igual.
	Error string `json:"error,omitempty"`
}

// Preguntar contesta las preguntas de una página de informe sobre las tablas de una base
// (lector de cada tabla). Van en una transacción: todos los objetos ven los mismos datos.
func (s *Store) Preguntar(ctx context.Context, a domain.Actor, base, hoy string, ps []domain.Pregunta) ([]Respuesta, error) {
	if len(ps) > domain.MaxPreguntas {
		return nil, fmt.Errorf("%w: demasiadas consultas a la vez", domain.ErrInvalido)
	}
	out := make([]Respuesta, len(ps))
	err := s.en(ctx, a, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('statement_timeout', $1, true)`, strconv.FormatInt(plazoDeConsulta.Milliseconds(), 10)); err != nil {
			return err
		}
		campos := map[string][]domain.Campo{}
		for i, p := range ps {
			r, err := preguntar(ctx, tx, a, base, hoy, p, campos)
			switch {
			case errors.Is(err, domain.ErrNoExiste):
				r = Respuesta{Error: "missing"}
			case errors.Is(err, domain.ErrSinPermiso):
				r = Respuesta{Error: "forbidden"}
			case errors.Is(err, domain.ErrInvalido):
				r = Respuesta{Error: "invalid"}
			case err != nil:
				return err
			}
			r.ID = p.ID
			if r.Rows == nil {
				r.Rows = [][]any{}
			}
			out[i] = r
		}
		return nil
	})
	if e, ok := errors.AsType[*pgconn.PgError](err); ok && e.Code == "57014" { // query_canceled
		return nil, ErrConsultaLenta
	}
	return out, err
}

func preguntar(ctx context.Context, tx pgx.Tx, a domain.Actor, base, hoy string, p domain.Pregunta, leidos map[string][]domain.Campo) (Respuesta, error) {
	var r Respuesta
	campos, ok := leidos[p.Table]
	if !ok {
		if err := esUUID(p.Table); err != nil {
			return r, err
		}
		// El rol se mira sobre la base REAL de la tabla, que además tiene que ser esta.
		baseReal, err := autorizarTabla(ctx, tx, a, p.Table, domain.AccLeer)
		if err != nil {
			return r, err
		}
		if baseReal != base {
			return r, domain.ErrNoExiste
		}
		if campos, err = camposDe(ctx, tx, a, p.Table); err != nil {
			return r, err
		}
		leidos[p.Table] = campos
	}
	cfg, err := domain.ValidarPregunta(p, campos)
	if err != nil {
		return r, err
	}
	cfg.Today = hoy
	if len(p.Columns) > 0 {
		return registrosDeInforme(ctx, tx, a, p, campos, cfg)
	}
	return gruposDeInforme(ctx, tx, a, p, campos, cfg)
}

// registrosDeInforme da registros sueltos con las columnas pedidas, como los ve el conector.
func registrosDeInforme(ctx context.Context, tx pgx.Tx, a domain.Actor, p domain.Pregunta, campos []domain.Campo, cfg domain.ConfigVista) (Respuesta, error) {
	var r Respuesta
	elegidos := camposDeLaVista(campos, domain.ConfigVista{Fields: p.Columns})
	if o := p.Sort; o != nil {
		// Se ordena por la primera columna que lo admita.
		for _, c := range elegidos {
			if k := c.Efectivo().Kind; k != domain.TipoRelacion && k != domain.TipoMultiple && k != domain.TipoAdjunto {
				cfg.Sort = []domain.Orden{{Field: c.ID, Dir: o.Dir}}
				break
			}
		}
	}
	regs, sigue, err := leerRegistros(ctx, tx, a, p.Table, campos, cfg, domain.LimiteDePregunta(p), "")
	if err != nil {
		return r, err
	}
	etiquetas, err := etiquetasDeEnlaces(ctx, tx, a, elegidos, regs)
	if err != nil {
		return r, err
	}
	r.Rows, r.Truncated = tablaDeConector(elegidos, regs, etiquetas).Rows, sigue != ""
	return r, nil
}

// gruposDeInforme agrupa y mide.
func gruposDeInforme(ctx context.Context, tx pgx.Tx, a domain.Actor, p domain.Pregunta, campos []domain.Campo, cfg domain.ConfigVista) (Respuesta, error) {
	var r Respuesta
	sql, args := sqlDeGrupos(p, campos, cfg)
	rows, err := tx.Query(ctx, sql, append([]any{a.Tenant, p.Table}, args...)...)
	if err != nil {
		return r, err
	}
	defer rows.Close()
	limite := domain.LimiteDePregunta(p)
	for rows.Next() {
		claves := make([]*string, len(p.Group))
		medidas := make([]*float64, len(p.Values))
		destinos := make([]any, 0, len(claves)+len(medidas))
		for i := range claves {
			destinos = append(destinos, &claves[i])
		}
		for i := range medidas {
			destinos = append(destinos, &medidas[i])
		}
		if err := rows.Scan(destinos...); err != nil {
			return r, err
		}
		if len(r.Rows) == limite {
			r.Truncated = true
			break
		}
		fila := make([]any, 0, len(destinos))
		for _, c := range claves {
			fila = append(fila, c)
		}
		for _, m := range medidas {
			fila = append(fila, m)
		}
		r.Rows = append(r.Rows, fila)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return r, err
	}
	for i, d := range p.Group {
		c := campos[slices.IndexFunc(campos, func(c domain.Campo) bool { return c.ID == d.Field })]
		if c.Kind != domain.TipoRelacion {
			continue
		}
		ids := make([]string, 0, len(r.Rows))
		for _, f := range r.Rows {
			if id, ok := f[i].(*string); ok && id != nil && !slices.Contains(ids, *id) {
				ids = append(ids, *id)
			}
		}
		if r.Labels == nil {
			r.Labels = map[string]string{}
		}
		if err := nombrarRegistros(ctx, tx, a, c.LinkTableID, ids, r.Labels); err != nil {
			return r, err
		}
	}
	return r, nil
}

// sqlDeGrupos escribe la consulta de una pregunta ya validada. Los parámetros empiezan en $3.
func sqlDeGrupos(p domain.Pregunta, campos []domain.Campo, cfg domain.ConfigVista) (string, []any) {
	porID := make(map[string]domain.Campo, len(campos))
	for _, c := range campos {
		porID[c.ID] = c.Efectivo()
	}
	cfg.Sort = nil
	q := construirConsulta(campos, cfg)
	var de strings.Builder
	sel := make([]string, 0, len(p.Group)+len(p.Values))
	grupo := make([]string, 0, len(p.Group))
	var orden []string
	for i, d := range p.Group {
		c := porID[d.Field]
		g := "g" + strconv.Itoa(i+1)
		if filas := filasDeGrupo(c, q.add); filas != "" {
			de.WriteString(" LEFT JOIN LATERAL (" + filas + ") " + g + " ON true")
		} else {
			de.WriteString(" CROSS JOIN LATERAL (SELECT " + claveDeGrupo(c, d.Bucket, q.add) + " AS k) " + g)
		}
		sel, grupo = append(sel, g+".k"), append(grupo, g+".k")
		dir := " ASC"
		if i == 0 && p.Sort != nil && p.Sort.By == "category" && p.Sort.Dir == "desc" {
			dir = " DESC"
		}
		switch c.Kind { //nolint:exhaustive // el resto se ordena por su texto
		case domain.TipoNumero:
			orden = append(orden, g+".k::numeric"+dir+" NULLS LAST")
		case domain.TipoSeleccion: // el orden en que están escritas las opciones, no el alfabético
			orden = append(orden, "array_position(ARRAY(SELECT jsonb_array_elements_text("+q.add(string(jsonDe(append([]string{}, c.Choices...))))+"::jsonb)), "+g+".k)"+dir+" NULLS LAST")
		}
		orden = append(orden, g+".k"+dir+" NULLS LAST")
	}
	for _, m := range p.Values {
		sel = append(sel, medidaSQL(m, porID[m.Field], q.add))
	}
	sql := "SELECT " + strings.Join(sel, ", ") + " FROM base_records r" + de.String() + " WHERE r.tenant = $1 AND r.table_id = $2::uuid" + q.where
	if len(grupo) == 0 {
		return sql, q.args // un solo número: siempre una fila
	}
	if o := p.Sort; o != nil && o.By == "value" && len(p.Values) > 0 {
		dir := map[string]string{"asc": " ASC", "desc": " DESC"}[o.Dir]
		orden = append([]string{medidaSQL(p.Values[0], porID[p.Values[0].Field], q.add) + dir + " NULLS LAST"}, orden...)
	}
	// Uno de más: es como se sabe que había más sin contarlos.
	return sql + " GROUP BY " + strings.Join(grupo, ", ") + " ORDER BY " + strings.Join(orden, ", ") +
		" LIMIT " + strconv.Itoa(domain.LimiteDePregunta(p)+1), q.args
}

// filasDeGrupo es la subconsulta de un campo que puede tener varios valores en un registro
// (selección múltiple y enlaces), que cuenta en cada uno; "" en los demás.
func filasDeGrupo(c domain.Campo, add func(any) string) string {
	switch c.Kind { //nolint:exhaustive // el resto tiene un valor como mucho
	case domain.TipoMultiple:
		return `SELECT x.k FROM jsonb_array_elements_text(CASE WHEN jsonb_typeof(r.data -> ` + add(c.ID) + `) = 'array' THEN r.data -> ` + add(c.ID) + ` ELSE '[]'::jsonb END) AS x(k)`
	case domain.TipoRelacion:
		return `SELECT l.to_record::text AS k FROM base_links l WHERE l.tenant = r.tenant AND l.field_id = ` + add(c.ID) + `::uuid AND l.from_record = r.id`
	}
	return ""
}

// claveDeGrupo es la expresión de texto por la que se agrupa un campo de un solo valor.
func claveDeGrupo(c domain.Campo, tramo string, add func(any) string) string {
	col := func() string { return "(r.data ->> " + add(c.ID) + ")" }
	switch c.Kind { //nolint:exhaustive // el resto se agrupa por su texto
	case domain.TipoNumero:
		return "trim_scale(" + numeroSQL(c.ID, add) + ")::text"
	case domain.TipoCasilla:
		return "coalesce((r.data -> " + add(c.ID) + ") = 'true'::jsonb, false)::text"
	case domain.TipoFecha: // se guardan como AAAA-MM-DD
		switch tramo {
		case "year":
			return "left(" + col() + ", 4)"
		case "quarter":
			return "(left(" + col() + ", 4) || '-Q' || ((substr(" + col() + ", 6, 2)::integer + 2) / 3))"
		case "month":
			return "left(" + col() + ", 7)"
		}
	}
	return "left(" + col() + ", " + strconv.Itoa(domain.MaxLongClave) + ")"
}

// numeroSQL lee un campo como número. Una fórmula que da error guarda un texto, y convertirlo
// tumbaría la consulta entera: no cuenta.
func numeroSQL(campo string, add func(any) string) string {
	return "(CASE WHEN jsonb_typeof(r.data -> " + add(campo) + ") = 'number' THEN (r.data ->> " + add(campo) + ")::numeric END)"
}

func medidaSQL(m domain.Medida, c domain.Campo, add func(any) string) string {
	switch m.Agg {
	case "distinct":
		return "count(DISTINCT r.data -> " + add(m.Field) + ")::float8"
	case "sum", "avg", "min", "max":
		// numeric y no float8: sumar importes en coma flotante se come céntimos.
		return m.Agg + "(" + numeroSQL(m.Field, add) + ")::float8"
	}
	switch {
	case m.Field == "":
		return "count(*)::float8"
	case c.Kind == domain.TipoCasilla:
		return "count(*) FILTER (WHERE (r.data -> " + add(m.Field) + ") = 'true'::jsonb)::float8"
	}
	return "count(r.data -> " + add(m.Field) + ")::float8"
}

// condicionEnLista: el valor por el que se agruparía el registro está en la lista. Es la misma
// expresión con la que se agrupa, para que pulsar una barra deje exactamente sus registros.
func condicionEnLista(c domain.Campo, l domain.FiltroEnLista, add func(any) string) string {
	lista := func() string {
		return "ANY(ARRAY(SELECT jsonb_array_elements_text(" + add(string(jsonDe(l.Values))) + "::jsonb)))"
	}
	if c.Kind == domain.TipoMultiple || c.Kind == domain.TipoRelacion {
		w := "EXISTS (SELECT 1 FROM (" + filasDeGrupo(c, add) + ") g WHERE g.k = " + lista() + ")"
		if l.Vacio {
			w = "(" + w + " OR NOT EXISTS (" + filasDeGrupo(c, add) + "))"
		}
		return w
	}
	w := claveDeGrupo(c, l.Bucket, add) + " = " + lista()
	if l.Vacio {
		w = "(" + w + " OR " + claveDeGrupo(c, l.Bucket, add) + " IS NULL)"
	}
	return w
}
