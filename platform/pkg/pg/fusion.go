// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pg

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// consultaTablasConTenant lista las tablas con columna `tenant` y si tienen política de
// fusión. Se consulta el catálogo en vez de mantener una lista: una tabla nueva
// aparece sola y, si le falta la política, el preflight lo dice.
//
// SE RECONOCE POR LO QUE HACE, NO POR CÓMO SE LLAMA. Antes se exigía el nombre
// exacto `<tabla>_platform_merge`, y eso convertía una convención de nombres en
// un requisito de funcionamiento: `wopi_locks` llevaba desde su primer día una
// política de fusión correcta llamada `wopi_locks_merge`, y el preflight la
// declaraba ausente y abortaba la fusión entera. El nombre no protege nada; lo
// que protege es que exista una política PERMISSIVE que habilite la escritura
// cuando `app.merge` está fijado. Eso es lo que se comprueba.
//
// De paso cierra el agujero contrario, que era el peligroso: una política con el
// nombre canónico pero con la condición equivocada pasaba el preflight, y el
// fallo aparecía como «movidas 0 filas» sin que nada gritara.
//
// COALESCE(with_check, qual): una política sin WITH CHECK explícito aplica su
// USING también a la escritura, y el catálogo la publica como NULL.
//
// Es un chequeo de FORMA, no una prueba semántica: comprueba que la política
// mira `app.merge` y concede sobre todos los comandos, no evalúa la expresión.
// Quien prueba de verdad que una fila se mueve es el test de integración.
//
// TABLAS PARTICIONADAS: se toma la MADRE ('p') y se descartan las particiones
// (relispartition). Antes solo se miraba 'r', y con eso `analytics_events` —la
// única tabla particionada de la suite, una partición por día— entraba justo al
// revés: la madre se ignoraba y se listaban sus particiones diarias una a una.
// Habría movido las mismas filas hoy, pero el preflight exige política POR TABLA
// listada y la partición que `analytics_ensure_partitions` crea cada mañana nace
// sin ella: la fusión habría empezado a abortar sola al día siguiente de
// desplegarse. Actualizar por la madre alcanza a todas sus particiones y solo
// necesita una política.
// A Scope-bound table instead declares the complete restrictive guard,
// CHECK and read-only source/target preflight policy. It remains in the
// inventory, but is never added to Movable. Partial declarations fail closed.
//
// LA TABLA DE ESTADO SE RECONOCE POR CUALQUIERA DE SUS DOS GUARDIANES. «Soltar la
// fuente» (private_storage_release_v1.sql) cambia el disparador v1 por
// `sytue_private_storage_state_scope_guard_v2`, con otro nombre. La admisión ya los
// reconocía a los dos (release_v1.sql:154) y este inventario solo al primero: hoy
// no se notaba porque las tablas de estado llevan además el guardián de admisión
// `('state')`, que las delata por la segunda rama. Una tabla con solo el v2 habría
// salido del inventario de estados y su fuente congelada habría pasado por movible.
//
// LAS CAPTURAS SE RECONOCEN POR SU GUARDIÁN INMUTABLE. Una tabla con
// `sytue_private_storage_snapshot_immutable` (o una versión posterior del mismo
// guardián) rechaza todo UPDATE con PST01, también el de `tenant`, y lleva una FK
// sin cascada hacia la fila de estado. En notes, contacts, calendar, drive y mail no
// está registrada como ligada al ámbito, así que el inventario la daba por movible
// y nada la miraba antes de mover: tras soltar una fuente, la fila de estado vuelve
// a `legacy` y sus capturas se quedan. La fusión empezaba y MoveService fallaba en
// ese servicio después de haber confirmado los anteriores. La columna sirve para que
// CheckScopeBoundMerge cuente esas filas del origen ANTES de mover nada.
//
// LA ÚLTIMA COLUMNA DICE SI SE PUEDE SOLTAR: la tabla de estado lleva el guardián v2,
// el que trae «soltar la fuente». Mail no lo tiene (nunca suelta). El informe de
// Sytue ID lo usa para no decirle al operador que algo se desbloquea soltando donde
// soltar no existe.
const consultaTablasConTenant = `
	SELECT c.relname,
	       EXISTS (
	           SELECT 1 FROM pg_policies p
	           WHERE p.schemaname = n.nspname
	             AND p.tablename = c.relname
	             AND p.permissive = 'PERMISSIVE'
	             AND p.cmd = 'ALL'
	             AND p.qual LIKE '%app.merge%'
	             AND COALESCE(p.with_check, p.qual) LIKE '%app.merge%'
	       ),
        c.relrowsecurity AND c.relforcerowsecurity AND EXISTS (SELECT 1 FROM pg_constraint k WHERE k.conrelid=c.oid AND k.conname='scope_bound_merge_contract' AND pg_get_constraintdef(k.oid)='CHECK (sytue_scope_merge_allowed())') AND EXISTS (
         SELECT 1 FROM pg_policies p WHERE p.schemaname=n.nspname AND p.tablename=c.relname
         AND p.permissive='RESTRICTIVE' AND p.cmd='ALL'
         AND p.qual='sytue_scope_merge_allowed()' AND p.with_check='sytue_scope_merge_allowed()'
        ) AND EXISTS (
         SELECT 1 FROM pg_policies p WHERE p.schemaname=n.nspname AND p.tablename=c.relname
         AND p.permissive='PERMISSIVE' AND p.cmd='SELECT' AND p.qual='sytue_scope_merge_preflight(tenant)'
        ),
        EXISTS(SELECT 1 FROM pg_trigger t JOIN pg_proc f ON f.oid=t.tgfoid
         WHERE t.tgrelid=c.oid AND NOT t.tgisinternal
         AND (f.proname IN ('sytue_private_storage_state_scope_guard','sytue_private_storage_state_scope_guard_v2') OR (f.proname='sytue_scope_admission_data_guard' AND t.tgargs=convert_to('state','UTF8')||decode('00','hex')))),
        EXISTS(SELECT 1 FROM pg_constraint k WHERE k.conrelid=c.oid AND k.conname='scope_bound_merge_contract')
        OR EXISTS(SELECT 1 FROM pg_policies p WHERE p.schemaname=n.nspname AND p.tablename=c.relname
        AND (p.qual LIKE '%sytue_scope_merge_%' OR p.with_check LIKE '%sytue_scope_merge_%')),
        EXISTS(SELECT 1 FROM pg_trigger t JOIN pg_proc f ON f.oid=t.tgfoid
         WHERE t.tgrelid=c.oid AND NOT t.tgisinternal
         AND f.proname ~ '^sytue_private_storage_snapshot_immutable(_v[0-9]+)?$'),
        EXISTS(SELECT 1 FROM pg_trigger t JOIN pg_proc f ON f.oid=t.tgfoid
         WHERE t.tgrelid=c.oid AND NOT t.tgisinternal
         AND f.proname='sytue_private_storage_state_scope_guard_v2')
	FROM pg_class c
	JOIN pg_namespace n ON n.oid = c.relnamespace
	JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'tenant' AND a.attnum > 0
	WHERE c.relkind IN ('r', 'p')
	  AND NOT c.relispartition
	  AND n.nspname = current_schema()
	ORDER BY c.relname`

// ConsultaTablasConTenant devuelve las tablas con columna `tenant` del esquema
// actual y los contratos ausentes. Un bloqueo explícito Scope-bound también
// satisface el inventario; nunca concede permiso para mover esa tabla. Los
// escritores deben usar ConsultaInventarioDeFusion.Movable. La usan el preflight de la fusión de Sytue ID
// (services/id/internal/merge) y el guardián de cada servicio,
// pgtest.ExigirPoliticaDeFusion: la misma consulta en los dos, para que el test no
// dé por buena una política que el preflight rechazaría.
func ConsultaTablasConTenant(ctx context.Context, q Querier) (tablas, sinPolitica []string, err error) {
	inventory, err := ConsultaInventarioDeFusion(ctx, q)
	return inventory.Tables, inventory.Missing, err
}

// CLAVES QUE CHOCARÍAN AL MOVER (decisión D2, 2026-12-07).
//
// MoveService reescribe `tenant` con un UPDATE por tabla y no resuelve colisiones:
// si el destino ya tiene una fila con la misma clave única, falla con 23505. Y como
// cada servicio confirma por su cuenta, eso pasa con los servicios anteriores ya
// movidos: la fusión queda a medias y cada reanudación vuelve a fallar en el mismo
// sitio. Pasa con cosas tan corrientes como una persona que está en las dos
// organizaciones y tiene la raíz de su Drive en las dos (`folders_one_root_per_owner`),
// su calendario por defecto en las dos o los ajustes de Photos de cada organización
// (`org_settings`, con `tenant` como clave).
//
// Mientras las tablas `private_ingress_*` del Hub no tenían contrato, toda fusión se
// paraba en el preflight y esto no se veía. Con el contrato puesto (hub 0017), hay
// que mirarlo antes de pedir la firma de nadie: por cada índice único que incluye
// `tenant` como columna, cuántas claves del origen existen ya en el destino.

// indiceUnico describe un índice único tal como sale del catálogo.
type indiceUnico struct {
	nombre string
	// claves son las definiciones de cada columna clave, en orden: el nombre de la
	// columna o la expresión, tal como las da pg_get_indexdef.
	claves []string
	// columnas es el nombre de la columna en cada posición; "" si es una expresión.
	columnas []string
	// predicado es el WHERE de un índice parcial; "" si no lo es.
	predicado string
	// nullsIguales: NULLS NOT DISTINCT. Si no, dos NULL no chocan y se excluyen.
	nullsIguales bool
}

// consultaDeClaveRepetida arma la consulta que cuenta cuántas claves del índice ya
// tiene el destino, con las personas detrás cuando una columna de la clave es
// owner_sub o subject. Devuelve ok=false si `tenant` no es una columna de la clave:
// reetiquetar no cambia ese índice y no puede chocar. Va aparte para poder probarla
// sin base de datos.
//
// Es un INTERSECT de las claves del origen y del destino, sin correlacionar: las
// expresiones del catálogo nombran columnas sin alias y así se leen tal cual.
func consultaDeClaveRepetida(tabla string, ix indiceUnico) (sql string, ok bool) {
	quoted := pgx.Identifier{tabla}.Sanitize()
	posTenant := slices.Index(ix.columnas, "tenant")
	if posTenant < 0 || len(ix.claves) != len(ix.columnas) {
		return "", false
	}
	exprs := make([]string, 0, len(ix.claves))
	persona := ""
	for i, clave := range ix.claves {
		if i == posTenant {
			continue
		}
		exprs = append(exprs, "("+clave+")")
		if persona == "" && (ix.columnas[i] == "owner_sub" || ix.columnas[i] == "subject") {
			persona = fmt.Sprintf("c%d", len(exprs))
		}
	}
	var filtro strings.Builder
	if ix.predicado != "" {
		filtro.WriteString(" AND (" + ix.predicado + ")")
	}
	if !ix.nullsIguales {
		for _, e := range exprs {
			filtro.WriteString(" AND " + e + " IS NOT NULL")
		}
	}
	// Solo `tenant` en la clave (una fila por organización): basta con que las dos
	// tengan una.
	seleccion, sinAlias := "1 AS c1", "1"
	if len(exprs) > 0 {
		con := make([]string, len(exprs))
		for i, e := range exprs {
			con[i] = fmt.Sprintf("%s AS c%d", e, i+1)
		}
		seleccion, sinAlias = strings.Join(con, ","), strings.Join(exprs, ",")
	}
	personas := "'{}'::text[]"
	if persona != "" {
		personas = fmt.Sprintf("coalesce(array_agg(DISTINCT x.%s::text),'{}')", persona)
	}
	return fmt.Sprintf("SELECT count(*),%s FROM (SELECT %s FROM %s WHERE tenant=$1%s INTERSECT SELECT %s FROM %s WHERE tenant=$2%s) x",
		personas, seleccion, quoted, filtro.String(), sinAlias, quoted, filtro.String()), true
}

// mencionaTenant: la palabra `tenant` suelta en una expresión o un predicado del
// catálogo (no `tenant_id` ni `tenants`).
var mencionaTenant = regexp.MustCompile(`(^|[^A-Za-z0-9_$])tenant([^A-Za-z0-9_$]|$)`)

// claveSinComprobar dice por qué un índice único no se puede comprobar con
// consultaDeClaveRepetida, o "" si se puede (o si no le afecta reetiquetar).
//
// POR QUÉ NO SE SALTA (segunda revisión de D2, 2026-12-07). Esa consulta compara las
// claves SIN `tenant`, y eso solo es correcto si `tenant` es una columna suelta de la
// clave. Si va dentro de una expresión —`lower(tenant || name)`— o del WHERE de un
// índice parcial, reetiquetar cambia el valor indexado o qué filas entran, y el
// UPDATE puede chocar sin que la consulta lo vea. Antes esos índices se saltaban en
// silencio y el informe decía «nada impide»; ahora el servicio sale como no
// comprobado, que es lo que es.
func claveSinComprobar(ix indiceUnico) string {
	if len(ix.claves) != len(ix.columnas) {
		return "el catálogo no da una columna por clave"
	}
	if mencionaTenant.MatchString(ix.predicado) {
		return "tenant en el WHERE del índice parcial"
	}
	for i, clave := range ix.claves {
		if ix.columnas[i] == "" && mencionaTenant.MatchString(clave) {
			return "tenant dentro de una expresión de la clave"
		}
	}
	return ""
}

const consultaIndicesUnicos = `SELECT i.relname, x.indnullsnotdistinct, coalesce(pg_get_expr(x.indpred, x.indrelid), ''),
 array(SELECT pg_get_indexdef(x.indexrelid, k, false) FROM generate_series(1, x.indnkeyatts::int) k ORDER BY k),
 array(SELECT coalesce((SELECT a.attname::text FROM pg_attribute a
                         WHERE a.attrelid = x.indrelid AND a.attnum = x.indkey[k-1] AND x.indkey[k-1] <> 0), '')
       FROM generate_series(1, x.indnkeyatts::int) k ORDER BY k)
FROM pg_index x JOIN pg_class i ON i.oid = x.indexrelid
WHERE x.indrelid = to_regclass($1) AND x.indisunique
ORDER BY i.relname`

// ClavesRepetidas devuelve, para las tablas dadas, cada índice único en el que el
// origen ya tiene claves que existen en el destino: lo que haría fallar el UPDATE
// de MoveService con 23505. Necesita `app.merge` encendido para ver las dos
// organizaciones, y hay que llamarla DESPUÉS del gancho platform_merge_prepare de la
// base, que es quien resuelve las colisiones que tienen solución (la autoridad
// S/MIME de Mail, la política de firmas de Docs…): contarlas antes bloquearía
// fusiones que salen bien.
//
// Las tablas de estado y las capturas no se pasan: las primeras las junta
// JuntarEstadoSinHistoria y las segundas ya bloquean por sí mismas.
//
// sinComprobar son los índices que no se saben comprobar (claveSinComprobar), como
// «tabla.índice: motivo». No son un choque, pero tampoco se pueden dar por buenos:
// quien llama los dice como problema.
func ClavesRepetidas(ctx context.Context, tx pgx.Tx, tables []string, source, target string) (out []ScopeBoundBlocker, sinComprobar []string, err error) {
	for _, table := range tables {
		indices, err := indicesUnicos(ctx, tx, table)
		if err != nil {
			return nil, nil, err
		}
		// Sin filas en una de las dos no hay nada que pueda chocar: dos búsquedas por
		// `tenant` ahorran recorrer la tabla entera por cada índice, que es lo que
		// hacía pasar el informe de una organización grande de su plazo. Los índices
		// que no se saben comprobar se dicen igual: eso es del esquema, no de los datos.
		var lasDos *bool
		for _, ix := range indices {
			if motivo := claveSinComprobar(ix); motivo != "" {
				sinComprobar = append(sinComprobar, table+"."+ix.nombre+": "+motivo)
				continue
			}
			if lasDos == nil {
				lasDos = new(bool)
				quoted := pgx.Identifier{table}.Sanitize()
				if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM `+quoted+` WHERE tenant=$1) AND EXISTS(SELECT 1 FROM `+quoted+` WHERE tenant=$2)`,
					source, target).Scan(lasDos); err != nil {
					return nil, nil, fmt.Errorf("pg: filas de las dos en %s: %w", table, err)
				}
			}
			if !*lasDos {
				continue
			}
			sql, ok := consultaDeClaveRepetida(table, ix)
			if !ok {
				continue
			}
			var n int
			var who []string
			if err := tx.QueryRow(ctx, sql, source, target).Scan(&n, &who); err != nil {
				return nil, nil, fmt.Errorf("pg: claves repetidas en %s (%s): %w", table, ix.nombre, err)
			}
			if n > 0 {
				out = append(out, ScopeBoundBlocker{
					Table: table, Constraint: ix.nombre, Org: "source", Reason: BlockKeyCollision,
					Rows: n, Subjects: who,
				})
			}
		}
	}
	return out, sinComprobar, nil
}

func indicesUnicos(ctx context.Context, tx pgx.Tx, table string) ([]indiceUnico, error) {
	rows, err := tx.Query(ctx, consultaIndicesUnicos, pgx.Identifier{table}.Sanitize())
	if err != nil {
		return nil, fmt.Errorf("pg: índices únicos de %s: %w", table, err)
	}
	defer rows.Close()
	var out []indiceUnico
	for rows.Next() {
		var ix indiceUnico
		if err := rows.Scan(&ix.nombre, &ix.nullsIguales, &ix.predicado, &ix.claves, &ix.columnas); err != nil {
			return nil, err
		}
		out = append(out, ix)
	}
	return out, rows.Err()
}
