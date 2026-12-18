// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pg

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// LAS POLÍTICAS RESTRICTIVE TAMBIÉN CUENTAN (decisión D2, cabos de la tanda 9).
//
// El inventario de la fusión mira que cada tabla con `tenant` tenga una política
// PERMISSIVE que la deje escribir con `app.merge`, o el contrato completo de ámbito
// ligado. Las RESTRICTIVE no las miraba, y una RESTRICTIVE se suma con AND a todas
// las demás: la permisiva de fusión no la abre. Si esconde filas en el contexto en
// que la fusión lee o escribe esa tabla, pasa todo a la vez y en silencio: el ensayo
// no ve sus claves, el UPDATE de `tenant` no la mueve, el gancho no la borra, el
// recuento de restos no la cuenta y Verify da la fusión por buena. Las filas se
// quedan en una organización retirada sin que nada lo diga. Es lo que pasaba con los
// consentimientos nativos de Rooms con consumidor o propósito (0068 y 0074) y con
// las publicaciones de almacenamiento (0072), que el ensayo de una tabla ligada al
// ámbito no veía y por eso no bloqueaban.
//
// Se juzga cada RESTRICTIVE por lo que hace en el contexto de la fusión que toca a
// su tabla, igual que las permisivas: deja pasar si, en la expresión que esa orden
// aplica, uno de los términos OR de primer nivel es exactamente el del contexto. Es
// un chequeo de FORMA, como el de las permisivas, y por eso solo acepta la forma
// canónica; cualquier otra no la sabe juzgar y la tabla va a Missing, que para la
// fusión antes de pedir la firma de nadie (informe «sin_politica», MoveService se
// niega y pgtest.ExigirPoliticaDeFusion falla en el servicio que la declara).
//
// Los contextos, por tabla:
//
//   - movible: `app.merge='on'`, para leer (ensayo, restos, Verify) y para escribir
//     (UPDATE de `tenant` y los ganchos, que insertan y borran);
//   - ligada al ámbito o tabla de estado de una regla de lo muerto: la lectura del
//     ensayo, `sytue_scope_merge_preflight(tenant)`;
//   - con regla de lo muerto o su tabla de estado: la purga, `app.merge_purge='on'`
//     con la fusión apagada, que lee y borra.
//
// La RESTRICTIVE del propio contrato de ámbito ligado (`sytue_scope_merge_allowed()`
// en USING y WITH CHECK) no se juzga aquí: es la que el inventario ya exige.
//
// ORDEN DE DESPLIEGUE (revisión de D2, 2026-12-14). Este juicio corre en Sytue ID
// sobre la base de cada servicio, así que un Sytue ID con él frente a un Rooms sin su
// migración 0090 ve las tres políticas de antes, que esconden filas, y Rooms sale
// «sin_politica»: ninguna fusión pasa el informe, y una ya firmada que arranque en
// esa ventana falla en el preflight, antes de marcar ningún servicio, con la
// admisión reabierta (se reanuda o se cancela con `id cancel-merge`). No se acepta
// la política vieja por su nombre: es justo la que deja los consentimientos y las
// publicaciones en el origen sin que nadie lo sepa. Por eso Rooms (0090) se
// despliega antes que Sytue ID, o a la vez, y la ventana solo frena.

// Los términos de cada contexto, tal como los publica pg_policies.
const (
	terminoFusion    = `current_setting('app.merge'::text, true) = 'on'::text`
	terminoPreflight = `sytue_scope_merge_preflight(tenant)`
	terminoPurga     = `current_setting('app.merge_purge'::text, true) = 'on'::text`
)

const consultaRestrictivas = `
	SELECT p.tablename, p.policyname, p.cmd, coalesce(p.qual, ''), coalesce(p.with_check, '')
	  FROM pg_policies p
	 WHERE p.schemaname = current_schema()
	   AND p.permissive = 'RESTRICTIVE'
	   AND NOT (p.cmd = 'ALL' AND p.qual = 'sytue_scope_merge_allowed()' AND p.with_check = 'sytue_scope_merge_allowed()')
	 ORDER BY p.tablename, p.policyname`

// politicaRestrictiva es una fila de pg_policies. Check vacío en ALL o UPDATE quiere
// decir que la escritura usa el USING (así lo publica el catálogo).
type politicaRestrictiva struct {
	Tabla, Nombre, Cmd, Using, Check string
}

func cargarRestrictivas(ctx context.Context, q Querier, inventory *TenantMergeInventory) error {
	rows, err := q.Query(ctx, consultaRestrictivas)
	if err != nil {
		return fmt.Errorf("pg: listar las políticas restrictivas: %w", err)
	}
	defer rows.Close()
	var politicas []politicaRestrictiva
	for rows.Next() {
		var p politicaRestrictiva
		if err := rows.Scan(&p.Tabla, &p.Nombre, &p.Cmd, &p.Using, &p.Check); err != nil {
			return fmt.Errorf("pg: leer las políticas restrictivas: %w", err)
		}
		politicas = append(politicas, p)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("pg: leer las políticas restrictivas: %w", err)
	}
	juzgarRestrictivas(inventory, politicas)
	return nil
}

// juzgarRestrictivas pasa a Missing las tablas con una RESTRICTIVE que esconde
// filas en el contexto en que la fusión las toca, y apunta en Restrictivas cuáles
// son, para que el informe lo diga.
//
// SOLO AÑADE A Missing Y A Restrictivas (revisión de D2, 2026-12-14). Tables,
// Movable, ScopeBound y PrivateStates no son solo de la fusión: la purga de un
// tenant (tablasDelTenant) decide con ScopeBound con qué modo borra cada tabla, y
// la admisión (RequireScopeAdmissionCoverage, admissionServices) exige su guardián
// en las de ScopeBound y PrivateStates. Sacar de ScopeBound una tabla ligada por una
// RESTRICTIVE que el juicio no entiende la purgaba con `app.merge='on'`, donde su
// propio contrato de ámbito esconde todas las filas: el DELETE daba 0, la purga se
// daba por completa con las filas dentro y la admisión dejaba de vigilarla. Con
// Missing basta para parar la fusión: el informe, MoveService y
// pgtest.ExigirPoliticaDeFusion se niegan antes de mirar Movable o ScopeBound, igual
// que con una regla de lo muerto rota (cargarReglasDeMuertas).
func juzgarRestrictivas(inventory *TenantMergeInventory, politicas []politicaRestrictiva) {
	conTenant := make(map[string]bool, len(inventory.Tables))
	for _, t := range inventory.Tables {
		conTenant[t] = true
	}
	movible := make(map[string]bool, len(inventory.Movable))
	for _, t := range inventory.Movable {
		movible[t] = true
	}
	lectura := make(map[string]bool, len(inventory.ScopeBound))
	for _, t := range inventory.ScopeBound {
		lectura[t] = true
	}
	purga := map[string]bool{}
	for tabla := range inventory.DeadRules {
		purga[tabla] = true
		purga[inventory.DeadStates[tabla]] = true
		lectura[inventory.DeadStates[tabla]] = true
	}
	for _, p := range politicas {
		if !conTenant[p.Tabla] {
			continue
		}
		lee, escribe := expresionesDe(p)
		var cerrada bool
		if movible[p.Tabla] {
			cerrada = cerrada || !dejaPasarTodas(lee, terminoFusion) || !dejaPasarTodas(escribe, terminoFusion)
		}
		if lectura[p.Tabla] && (p.Cmd == "ALL" || p.Cmd == "SELECT") {
			cerrada = cerrada || !dejaPasar(p.Using, terminoPreflight)
		}
		if purga[p.Tabla] {
			cerrada = cerrada || !dejaPasarTodas(lee, terminoPurga)
		}
		if !cerrada {
			continue
		}
		inventory.Missing = appendMissing(inventory.Missing, p.Tabla)
		if inventory.Restrictivas == nil {
			inventory.Restrictivas = map[string][]string{}
		}
		inventory.Restrictivas[p.Tabla] = append(inventory.Restrictivas[p.Tabla], p.Nombre)
	}
}

// expresionesDe devuelve lo que la política aplica al leer (y borrar) filas y lo
// que aplica a las filas que se escriben, según su orden.
func expresionesDe(p politicaRestrictiva) (lee, escribe []string) {
	check := p.Check
	if check == "" {
		check = p.Using
	}
	switch p.Cmd {
	case "SELECT", "DELETE":
		return []string{p.Using}, nil
	case "INSERT":
		return nil, []string{p.Check}
	default: // ALL, UPDATE
		return []string{p.Using}, []string{check}
	}
}

func dejaPasarTodas(exprs []string, token string) bool {
	for _, e := range exprs {
		if !dejaPasar(e, token) {
			return false
		}
	}
	return true
}

// dejaPasar dice si uno de los términos OR de primer nivel de la expresión es
// exactamente el del contexto. Dentro de un AND no vale: si el otro lado es falso,
// la fila sigue escondida.
func dejaPasar(expr, token string) bool {
	return slices.Contains(disyuntos(expr), token)
}

// disyuntos parte una expresión de pg_get_expr en sus términos OR de primer nivel,
// sin los paréntesis que envuelven a cada uno. El analizador de PostgreSQL ya junta
// `a OR b OR c` en un solo OR, y pg_get_expr lo escribe como `(a OR b OR c)`. Lo que
// va entre comillas (literales e identificadores) no parte nada.
func disyuntos(expr string) []string {
	expr = sinParentesis(expr)
	var partes []string
	nivel, inicio := 0, 0
	var comilla byte
	for i := 0; i < len(expr); i++ {
		c := expr[i]
		switch {
		case comilla != 0:
			if c == comilla {
				comilla = 0
			}
		case c == '\'' || c == '"':
			comilla = c
		case c == '(':
			nivel++
		case c == ')':
			nivel--
		case nivel == 0 && strings.HasPrefix(expr[i:], " OR "):
			partes = append(partes, sinParentesis(expr[inicio:i]))
			inicio = i + len(" OR ")
			i += len(" OR ") - 1
		}
	}
	partes = append(partes, sinParentesis(expr[inicio:]))
	if len(partes) == 1 {
		return partes
	}
	// `(a OR b) OR c` es lo mismo que `a OR b OR c`. El analizador ya lo aplana, pero
	// no cuesta nada no depender de ello.
	var todas []string
	for _, p := range partes {
		todas = append(todas, disyuntos(p)...)
	}
	return todas
}

// sinParentesis quita los paréntesis que envuelven la expresión entera, todos.
func sinParentesis(s string) string {
	s = strings.TrimSpace(s)
	for len(s) >= 2 && s[0] == '(' && cierraEn(s) == len(s)-1 {
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	return s
}

// cierraEn devuelve dónde se cierra el paréntesis con que empieza s, o -1.
func cierraEn(s string) int {
	nivel := 0
	var comilla byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case comilla != 0:
			if c == comilla {
				comilla = 0
			}
		case c == '\'' || c == '"':
			comilla = c
		case c == '(':
			nivel++
		case c == ')':
			nivel--
			if nivel == 0 {
				return i
			}
		}
	}
	return -1
}
