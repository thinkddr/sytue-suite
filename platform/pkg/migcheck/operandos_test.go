// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package migcheck_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// operandoPerdido son las huellas que deja un par de comillas que se pierde al
// reescribir SQL con comillas duplicadas (las de un literal dentro de un format():
// el shell, una sustitución o un editor se las comen y queda «coalesce(x,)<> AND
// …»): un argumento vacío, o una comparación sin su operando derecho. Ninguna es
// SQL válido, pero nadie lo nota hasta que la migración se aplica: sin un parser de
// SQL en el gate, es lo único que lo ve antes de desplegar.
var operandoPerdido = regexp.MustCompile(`(?i)\(\s*,|,\s*\)|(<>|!=|<=|>=|=|<|>)\s*(\)|;|\bAND\b|\bOR\b|\bTHEN\b)`)

// lineasConOperandoPerdido devuelve las líneas de src (numeradas desde 1) con una
// de esas huellas fuera de los comentarios de línea. Dentro de los literales sí se
// mira: es justo donde viven los format() que pierden las comillas.
func lineasConOperandoPerdido(src string) []int {
	var lineas []int
	for i, linea := range strings.Split(src, "\n") {
		if antes, _, ok := strings.Cut(linea, "--"); ok {
			linea = antes
		}
		if operandoPerdido.MatchString(linea) {
			lineas = append(lineas, i+1)
		}
	}
	return lineas
}

// Ninguna migración ni pieza de SQL compartida que se expande en ellas lleva un
// operando perdido. Medido al escribirla sobre los 1.223 ficheros .sql del
// repositorio: sin un solo falso positivo; el único que señalaba era el fallo real.
//
// VISTO EN ROJO (2026-12-14): con la 0047 de Mail de 45bac5340, cuyas dos políticas
// de purga habían perdido las comillas duplicadas del format() y no se podían
// aplicar (Mail no habría arrancado).
func TestNingunaMigracionPierdeUnOperando(t *testing.T) {
	t.Parallel()

	// La huella se reconoce donde debe y no donde no.
	for _, c := range []struct {
		sql  string
		mala bool
	}{
		{"USING (coalesce(current_setting('app.x',true),)<> AND f(tenant))", true},
		{"EXECUTE format('... USING (coalesce(current_setting(''app.x'',true),)<> AND f())',tab);", true},
		{"SELECT f(,a);", true},
		{"IF x= THEN", true},
		{"USING (coalesce(current_setting('app.x',true),'')<>'' AND f(tenant))", false},
		{"EXECUTE format('... USING (coalesce(current_setting(''app.x'',true),'''')<>'''' AND f())',tab);", false},
		{"SELECT f(a => 1), x->>'k' FROM t WHERE a<=b AND c>=d; -- (,) <> AND", false},
	} {
		if mala := len(lineasConOperandoPerdido(c.sql)) > 0; mala != c.mala {
			t.Errorf("%q: señalada %v, quiero %v", c.sql, mala, c.mala)
		}
	}

	raiz := filepath.Join("..", "..", "..")
	var ficheros []string
	for _, patron := range []string{
		filepath.Join(raiz, "services", "*", "db", "migrations", "*.sql"),
		filepath.Join(raiz, "platform", "pkg", "*", "migrations", "*.sql"),
		filepath.Join(raiz, "platform", "pkg", "pg", "*.sql"),
	} {
		m, err := filepath.Glob(patron)
		if err != nil {
			t.Fatalf("glob %s: %v", patron, err)
		}
		ficheros = append(ficheros, m...)
	}
	if len(ficheros) < 1000 {
		t.Fatalf("solo %d ficheros .sql encontrados: ¿han cambiado de sitio? el gate estaría desactivado", len(ficheros))
	}
	for _, f := range ficheros {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("leer %s: %v", f, err)
		}
		for _, n := range lineasConOperandoPerdido(string(src)) {
			rel, _ := filepath.Rel(raiz, f)
			t.Errorf("%s:%d: argumento vacío o comparación sin operando: ¿se perdió un par de comillas (`''''` dentro de un format())? "+
				"La migración no se aplicaría y el servicio no arrancaría.", rel, n)
		}
	}
}
