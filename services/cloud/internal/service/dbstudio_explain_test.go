// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
)

// Explicar una consulta no puede ejecutar nada, y el texto lo escribe la persona: cada
// caso de aquí es una forma de que «EXPLAIN » + texto acabara ejecutando algo.
func TestSentenciaExplicableRechaza(t *testing.T) {
	t.Parallel()
	for nombre, sql := range map[string]string{
		"vacía":                         " \n\t ",
		"solo comentarios":              "-- select 1\n/* select 2 */ ;",
		"ANALYZE delante":               "ANALYZE DELETE FROM pedidos",
		"analyze en minúsculas":         "  analyze delete from pedidos",
		"ANALYZE tras un comentario":    "/* a */ -- b\n ANALYZE DELETE FROM pedidos",
		"opciones propias":              "(ANALYZE) DELETE FROM pedidos",
		"opciones con espacio":          "( ANALYZE true ) DELETE FROM pedidos",
		"VERBOSE delante":               "VERBOSE DELETE FROM pedidos",
		"otro EXPLAIN":                  "EXPLAIN ANALYZE DELETE FROM pedidos",
		"EXECUTE":                       "EXECUTE preparada",
		"DDL":                           "DROP TABLE pedidos",
		"CREATE TABLE AS":               "CREATE TABLE copia AS SELECT * FROM pedidos",
		"DO":                            "DO $$ BEGIN DELETE FROM pedidos; END $$",
		"COPY":                          "COPY pedidos TO PROGRAM 'x'",
		"dos sentencias":                "select 1; delete from pedidos",
		"dos con comentario en medio":   "select 1; /* ; */ delete from pedidos",
		"commit y otra":                 "select 1; commit; delete from pedidos",
		"la cadena se cierra antes":     `select 'a'; delete from pedidos; --'`,
		"barra en una cadena normal":    `select '\'; delete from pedidos; --'`,
		"comentario de línea con \\r":   "select 1 --\r; delete from pedidos",
		"comentario anidado cerrado":    "select 1 /* /* */ */; delete from pedidos",
		"dólar con otra etiqueta":       "select $a$ $b$ $a$; delete from pedidos -- $b$",
		"dólar dentro de un nombre":     "select a$$; delete from pedidos; select b$$",
		"comillas dobles ya cerradas":   `select 1 as "a""b"; delete from pedidos`,
		"empieza por un punto y coma":   "; delete from pedidos",
		"símbolo delante de la palabra": "$1 select 1",
	} {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			if got, ok := sentenciaExplicable(sql); ok {
				t.Fatalf("se explicaría %q", got)
			}
		})
	}
}

func TestSentenciaExplicableAdmite(t *testing.T) {
	t.Parallel()
	for sql, quiero := range map[string]string{
		"select 1":                             "select 1",
		"  SELECT 1 ; \n -- fin\n ; ":          "SELECT 1",
		"(select 1) union (select 2)":          "(select 1) union (select 2)",
		"with a as (select 1) select * from a": "with a as (select 1) select * from a",
		"delete from pedidos where id = 1":     "delete from pedidos where id = 1",
		"insert into t values ('a;b')":         "insert into t values ('a;b')",
		`select E'it\'s; ok'`:                  `select E'it\'s; ok'`,
		`select 'it''s; ok'`:                   `select 'it''s; ok'`,
		`select ";" from "a;b"`:                `select ";" from "a;b"`,
		"select $x$ ; delete $x$":              "select $x$ ; delete $x$",
		"select $1 + 1":                        "select $1 + 1",
		"select 1 /* ; /* ; */ ; */ + 1":       "select 1 /* ; /* ; */ ; */ + 1",
		"values (1);":                          "values (1)",
		"table pedidos":                        "table pedidos",
	} {
		t.Run(sql, func(t *testing.T) {
			t.Parallel()
			got, ok := sentenciaExplicable(sql)
			if !ok || got != quiero {
				t.Fatalf("sentenciaExplicable(%q) = %q, %v", sql, got, ok)
			}
		})
	}
}

// Las opciones van explícitas: con `EXPLAIN ` a secas, el ANALYZE de la persona contaría.
func TestExplicarNoAnaliza(t *testing.T) {
	t.Parallel()
	if !strings.HasPrefix(explicarPrefijo, "EXPLAIN (ANALYZE false,") {
		t.Fatalf("prefijo = %q", explicarPrefijo)
	}
}

// Lo que no vale se rechaza ANTES de abrir conexión (por eso el Service va vacío).
func TestExplainDbQueryEntradaInvalida(t *testing.T) {
	t.Parallel()
	s := &Service{}
	for nombre, sql := range map[string]string{
		"analyze":     "ANALYZE DELETE FROM pedidos",
		"varias":      "select 1; delete from pedidos",
		"desmesurada": "select " + strings.Repeat("1", dbStudioMaxSQLLen),
	} {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			if _, err := s.ExplainDbQuery(context.Background(), uuid.New(), sql); !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("esperado ErrInvalidInput, obtenido %v", err)
			}
		})
	}
}
