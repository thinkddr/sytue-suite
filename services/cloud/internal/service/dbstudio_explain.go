// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
)

// explicarPrefijo lleva las opciones entre paréntesis y con ANALYZE en false A PROPÓSITO.
// `EXPLAIN` a secas acepta que lo siguiente sea `ANALYZE`, y el texto que sigue lo escribe
// la persona: con «ANALYZE DELETE FROM pedidos» se ejecutaría el borrado. Tras una lista de
// opciones, Postgres solo admite ya la sentencia.
const explicarPrefijo = "EXPLAIN (ANALYZE false, COSTS true, FORMAT TEXT) "

// explicables son las sentencias con plan. Fuera quedan ANALYZE, EXPLAIN, EXECUTE y el DDL.
var explicables = []string{"select", "with", "insert", "update", "delete", "merge", "values", "table"}

// ExplainDbQuery devuelve el plan de una consulta SIN ejecutarla. Lo impiden tres cosas
// independientes: solo pasa UNA sentencia de `explicables` (sentenciaExplicable); el
// protocolo extendido no admite varias en un mensaje; y todo ocurre en una transacción de
// solo lectura que se deshace, porque el planificador sí llega a llamar a las funciones
// que alguien declaró IMMUTABLE.
func (s *Service) ExplainDbQuery(ctx context.Context, projectID uuid.UUID, sql string) (SQLResult, error) {
	if len(sql) > dbStudioMaxSQLLen {
		return SQLResult{}, fmt.Errorf("%w: consulta demasiado larga", domain.ErrInvalidInput)
	}
	sentencia, ok := sentenciaExplicable(sql)
	if !ok {
		return SQLResult{}, fmt.Errorf("%w: solo se explica una sentencia con plan", domain.ErrInvalidInput)
	}
	target, err := s.resolveDbTarget(ctx, projectID)
	if err != nil {
		return SQLResult{}, err
	}
	conn, err := dbStudioConnect(ctx, target.dsn)
	if err != nil {
		return SQLResult{}, err
	}
	defer conn.Close(context.WithoutCancel(ctx))

	// Como en RunDbQuery: queda quién y cuándo, sin el texto.
	s.audit(ctx, "db.explain", projectID.String(), map[string]any{"sql_len": len(sql)})

	return explicar(ctx, conn, sentencia)
}

func explicar(ctx context.Context, conn *pgx.Conn, sentencia string) (SQLResult, error) {
	start := time.Now()
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return SQLResult{}, fmt.Errorf("db studio: abrir la transacción de solo lectura: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	// El modo se escribe y no se hereda: con el protocolo simple, un `;` que se le escapara
	// al analizador volvería a ser otra sentencia.
	rows, err := tx.Query(ctx, explicarPrefijo+sentencia, pgx.QueryExecModeDescribeExec, pgx.QueryResultFormats{pgx.TextFormatCode})
	if err != nil {
		return sqlFailure(err, time.Since(start)), nil
	}
	cols, recs, truncated := collectRows(rows.FieldDescriptions(), rows.Next, rows.RawValues, dbStudioMaxRows)
	rows.Close()
	if err := rows.Err(); err != nil {
		return sqlFailure(err, time.Since(start)), nil
	}
	return SQLResult{
		Columns: cols, Rows: recs, RowCount: len(recs), Truncated: truncated,
		ElapsedMs: time.Since(start).Milliseconds(),
	}, nil
}

// sentenciaExplicable devuelve la única sentencia del texto, sin su `;` final, y si se
// puede explicar. Lee lo justo del léxico de Postgres para saber qué `;` separa sentencias
// y cuál está dentro de una cadena, un identificador entre comillas o un comentario.
func sentenciaExplicable(sql string) (string, bool) {
	fin := -1 // dónde acaba la primera sentencia
	primera := ""
	for i := 0; i < len(sql); {
		c, resto := sql[i], sql[i:]
		if n := largoBlanco(resto); n > 0 {
			i += n
			continue
		}
		if c == ';' {
			if fin < 0 {
				fin = i
			}
			i++
			continue
		}
		if fin >= 0 {
			return "", false // hay algo más detrás del primer `;`
		}
		if primera == "" && c != '(' {
			if !esLetra(c) {
				return "", false // delante solo puede ir el paréntesis de «(select 1)»
			}
			primera = strings.ToLower(resto[:largoPalabra(resto)])
		}
		i += largoPieza(resto)
	}
	if fin < 0 {
		fin = len(sql)
	}
	return strings.TrimSpace(sql[:fin]), slices.Contains(explicables, primera)
}

// largoBlanco mide el espacio o el comentario con que empieza s; 0 si no empieza por uno.
func largoBlanco(s string) int {
	switch {
	case strings.HasPrefix(s, "--"):
		return hasta(s, "\n\r")
	case strings.HasPrefix(s, "/*"):
		return largoComentario(s)
	case strings.IndexByte(" \t\n\r\f\v", s[0]) >= 0:
		return 1
	}
	return 0
}

// largoPieza mide la cadena, el nombre o el símbolo con que empieza s.
func largoPieza(s string) int {
	switch c := s[0]; {
	case c == '\'' || c == '"':
		return largoCadena(s, c, false)
	case c == '$':
		return largoDolar(s)
	case esLetra(c):
		n := largoPalabra(s)
		if strings.EqualFold(s[:n], "e") && n < len(s) && s[n] == '\'' {
			n += largoCadena(s[n:], '\'', true) // E'…': aquí \' no cierra
		}
		return n
	}
	return 1
}

func largoPalabra(s string) int {
	n := 1
	for n < len(s) && (esLetra(s[n]) || esDigito(s[n]) || s[n] == '$') {
		n++
	}
	return n
}

func esLetra(c byte) bool {
	return c == '_' || c >= 0x80 || (c|0x20 >= 'a' && c|0x20 <= 'z')
}

func esDigito(c byte) bool { return c >= '0' && c <= '9' }

// hasta es la distancia al primero de esos caracteres, o al final.
func hasta(s, cualquiera string) int {
	if n := strings.IndexAny(s, cualquiera); n >= 0 {
		return n
	}
	return len(s)
}

// largoCadena mide un literal con sus comillas; la comilla doblada no lo cierra. Uno sin
// cerrar llega hasta el final, y de decirlo se encarga Postgres.
func largoCadena(s string, comilla byte, escapes bool) int {
	for i := 1; i < len(s); i++ {
		switch {
		case escapes && s[i] == '\\':
			i++
		case s[i] == comilla && i+1 < len(s) && s[i+1] == comilla:
			i++
		case s[i] == comilla:
			return i + 1
		}
	}
	return len(s)
}

// largoComentario mide un /* … */, que en Postgres se anidan.
func largoComentario(s string) int {
	hondo := 0
	for i := 0; i+1 < len(s); i++ {
		switch s[i : i+2] {
		case "/*":
			hondo++
			i++
		case "*/":
			hondo--
			i++
			if hondo == 0 {
				return i + 1
			}
		}
	}
	return len(s)
}

// largoDolar mide un $etiqueta$…$etiqueta$, o 1 si ese dólar no abre ninguno ($1).
func largoDolar(s string) int {
	n := 1
	for n < len(s) && (esLetra(s[n]) || (n > 1 && esDigito(s[n]))) {
		n++
	}
	if n >= len(s) || s[n] != '$' {
		return 1
	}
	marca := s[:n+1]
	if cierre := strings.Index(s[n+1:], marca); cierre >= 0 {
		return n + 1 + cierre + len(marca)
	}
	return len(s)
}
