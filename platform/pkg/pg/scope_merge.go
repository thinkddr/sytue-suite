// SPDX-License-Identifier: Apache-2.0
package pg

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

//go:embed scope_merge_v1.sql
var scopeMergeV1 []byte

// WithScopeBoundMergeDDL installs the common non-writing merge contract only
// where an explicit versioned migration requests it.
func WithScopeBoundMergeDDL(source fs.FS) fs.FS {
	return withMigrationDDL(source, migrationDDLFragment{marker: "-- sytue:scope-bound-merge-v1", sql: scopeMergeV1})
}

var ErrScopeBoundMerge = errors.New("pg: scope-bound storage blocks organization merge")

// TenantMergeInventory distinguishes movable rows from tables whose identity
// must never be relabelled. A missing contract remains an error, not a blocker
// that can silently be skipped.
type TenantMergeInventory struct {
	Tables        []string
	Movable       []string
	ScopeBound    []string
	PrivateStates []string
	Missing       []string
	// Captures son las tablas con el guardián inmutable de las capturas de una
	// fuente privada (`sytue_private_storage_snapshot_immutable`) que no están
	// registradas como ligadas al ámbito. Siguen en Movable —su política de fusión
	// existe y un UPDATE de cero filas es inocuo—, pero una sola fila del ORIGEN hace
	// fallar ese UPDATE con PST01, o la FK hacia su fila de estado con 23503. Por eso
	// CheckScopeBoundMerge las cuenta antes de mover nada.
	Captures []string
	// Releasable son las tablas de estado con «soltar la fuente» instalado (guardián
	// v2). Soltar devuelve la fila a `legacy` y deja las capturas de la época.
	Releasable []string
}

func ConsultaInventarioDeFusion(ctx context.Context, q Querier) (TenantMergeInventory, error) {
	var inventory TenantMergeInventory
	rows, err := q.Query(ctx, consultaTablasConTenant)
	if err != nil {
		return inventory, fmt.Errorf("pg: listar contrato de fusión: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var table string
		var movable, bound, states, declared, capture, releasable bool
		if err := rows.Scan(&table, &movable, &bound, &states, &declared, &capture, &releasable); err != nil {
			return inventory, fmt.Errorf("pg: leer contrato de fusión: %w", err)
		}
		inventory.Tables = append(inventory.Tables, table)
		switch {
		case bound:
			inventory.ScopeBound = append(inventory.ScopeBound, table)
		case declared:
			inventory.Missing = append(inventory.Missing, table)
		case movable:
			inventory.Movable = append(inventory.Movable, table)
		default:
			inventory.Missing = append(inventory.Missing, table)
		}
		if states {
			inventory.PrivateStates = append(inventory.PrivateStates, table)
		}
		// Una captura registrada como ligada al ámbito ya la cuenta el recorrido de
		// ScopeBound, en las dos organizaciones; contarla dos veces inflaría el informe.
		if capture && !bound {
			inventory.Captures = append(inventory.Captures, table)
		}
		if states && releasable {
			inventory.Releasable = append(inventory.Releasable, table)
		}
	}
	return inventory, rows.Err()
}

// Por qué bloquea una fila. El informe de Sytue ID lo usa para decir de qué tipo es
// cada bloqueo; aquí solo dice de qué consulta salió.
const (
	// BlockScopeBound: fila de una tabla ligada al ámbito, de cualquiera de las dos.
	BlockScopeBound = "scope_bound"
	// BlockState: fuente privada fuera de `legacy`, de cualquiera de las dos.
	BlockState = "state"
	// BlockCapture: captura retenida del ORIGEN en una tabla movible con el guardián
	// inmutable. La del destino no se mueve y no estorba.
	BlockCapture = "capture"
	// BlockSharedState: la misma persona tiene fila de estado CON HISTORIA de soltar
	// en las dos. El UPDATE de `tenant` chocaría con la clave primaria (tenant,
	// owner_sub) y quedarse con una tiraría la historia de la otra. Si una de las dos
	// no tiene historia no bloquea: la junta JuntarEstadoSinHistoria.
	BlockSharedState = "shared_state"
	// BlockKeyCollision: una clave única del origen ya existe en el destino
	// (ClavesRepetidas). El UPDATE de `tenant` daría 23505 con los servicios
	// anteriores ya movidos.
	BlockKeyCollision = "key_collision"
)

// ScopeBoundBlocker es una tabla que impide empezar la fusión, con lo que hace falta
// para contárselo al operador sin nombrar a nadie.
type ScopeBoundBlocker struct {
	Table string
	// Constraint es el índice único que chocaría; solo en BlockKeyCollision.
	Constraint string
	// Org dice de cuál de las dos son las filas: "source" o "target".
	Org string
	// Reason es una de las constantes Block*.
	Reason string
	// Product es el valor de la columna `product` cuando la tabla la tiene (la
	// bóveda, la entrada, Matrix, los documentos E2E); vacío si no.
	Product string
	Rows    int
	// Subjects son las personas dueñas de esas filas (owner_sub o subject), sin
	// repetir. Vacío si la tabla no tiene ninguna de las dos columnas. NO SALEN de
	// Sytue ID: el informe solo dice cuántas son y cuántas tienen la cuenta dada de
	// baja, que es lo que decide si alguien puede hacer algo.
	Subjects []string
}

// ScopeBoundError lleva TODOS los bloqueos, no el primero: el operador tiene que
// ver el problema entero antes de pedir la firma de nadie, y descubrirlos de uno en
// uno, reintentando, es pedir una firma por cada uno.
type ScopeBoundError struct{ Blockers []ScopeBoundBlocker }

func (e *ScopeBoundError) Error() string {
	seen := make(map[string]bool, len(e.Blockers))
	tables := make([]string, 0, len(e.Blockers))
	for _, b := range e.Blockers {
		if !seen[b.Table] {
			seen[b.Table] = true
			tables = append(tables, b.Table)
		}
	}
	return ErrScopeBoundMerge.Error() + ": " + strings.Join(tables, ", ")
}

// Is mantiene el contrato de siempre: errors.Is(err, ErrScopeBoundMerge).
func (e *ScopeBoundError) Is(target error) bool { return target == ErrScopeBoundMerge }

// CheckScopeBoundMerge inspects both organizations before hooks or domain writes.
// It never treats the read-only preflight capability as permission to retag a
// cryptographic scope. Cross-service admission fencing is a separate lifecycle.
//
// Devuelve *ScopeBoundError con todos los bloqueos, o nil. Además de lo ligado al
// ámbito y de las fuentes fuera de `legacy`, mira dos cosas que el UPDATE de
// MoveService no sabe resolver y que, sin mirarlas aquí, solo aparecían a mitad de
// la fusión, con los servicios anteriores ya confirmados y sin vuelta atrás:
//   - las capturas retenidas del origen (inventory.Captures), y
//   - la persona con fila de estado con historia en las dos organizaciones.
func CheckScopeBoundMerge(ctx context.Context, tx pgx.Tx, inventory TenantMergeInventory, source, target string) (err error) {
	if !tenancy.ValidSlug(source) || !tenancy.ValidSlug(target) || source == target {
		return fmt.Errorf("pg: invalid merge scopes")
	}
	var previous string
	if err := tx.QueryRow(ctx, `SELECT coalesce(current_setting('app.merge',true),'')`).Scan(&previous); err != nil {
		return err
	}
	defer func() {
		if _, restore := tx.Exec(ctx, `SELECT set_config('app.merge',$1,true),set_config('app.merge_preflight','off',true),set_config('app.merge_source','',true),set_config('app.merge_target','',true)`, previous); err == nil {
			err = restore
		}
	}()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.merge','off',true),set_config('app.merge_preflight','on',true),set_config('app.merge_source',$1,true),set_config('app.merge_target',$2,true)`, source, target); err != nil {
		return err
	}
	orgs := mergeOrgs{source: source, target: target}
	var blockers []ScopeBoundBlocker
	bound := make(map[string]bool, len(inventory.ScopeBound))
	for _, table := range inventory.ScopeBound {
		bound[table] = true
		found, err := scopeBoundRows(ctx, tx, table, BlockScopeBound, orgs, []string{source, target}, "")
		if err != nil {
			return err
		}
		blockers = append(blockers, found...)
	}
	// Lo que sigue solo se ve con la fusión encendida: sus políticas de fusión son
	// las permisivas de siempre.
	if err := SetMerge(ctx, tx); err != nil {
		return err
	}
	for _, table := range inventory.PrivateStates {
		if bound[table] {
			continue
		}
		found, err := scopeBoundRows(ctx, tx, table, BlockState, orgs, []string{source, target}, " AND mode<>'legacy'")
		if err != nil {
			return err
		}
		blockers = append(blockers, found...)
		shared, err := sharedStateRows(ctx, tx, table, source, target)
		if err != nil {
			return err
		}
		blockers = append(blockers, shared...)
	}
	for _, table := range inventory.Captures {
		found, err := scopeBoundRows(ctx, tx, table, BlockCapture, orgs, []string{source}, "")
		if err != nil {
			return err
		}
		blockers = append(blockers, found...)
	}
	if len(blockers) > 0 {
		return &ScopeBoundError{Blockers: blockers}
	}
	return nil
}

type mergeOrgs struct{ source, target string }

func (o mergeOrgs) label(tenant string) string {
	if tenant == o.source {
		return "source"
	}
	return "target"
}

// scopeBoundRows agrupa las filas de UNA tabla por organización y producto, con sus
// personas. Las columnas de persona y de producto se leen del catálogo: cada familia
// de tablas usa las suyas (owner_sub en la bóveda y la entrada, subject en Matrix,
// ninguna en los documentos E2E) y una lista escrita a mano se quedaría atrás con la
// primera tabla nueva.
func scopeBoundRows(ctx context.Context, tx pgx.Tx, table, reason string, orgs mergeOrgs, tenants []string, predicate string) ([]ScopeBoundBlocker, error) {
	quoted := pgx.Identifier{table}.Sanitize()
	var owner, subject, product bool
	if err := tx.QueryRow(ctx, `SELECT coalesce(bool_or(attname='owner_sub'),false),coalesce(bool_or(attname='subject'),false),coalesce(bool_or(attname='product'),false)
FROM pg_attribute WHERE attrelid=to_regclass($1) AND attnum>0 AND NOT attisdropped`, quoted).Scan(&owner, &subject, &product); err != nil {
		return nil, fmt.Errorf("pg: columnas de %s: %w", table, err)
	}
	person := "''"
	switch {
	case owner:
		person = "owner_sub::text"
	case subject:
		person = "subject::text"
	}
	productExpr := "''"
	if product {
		productExpr = "coalesce(product::text,'')"
	}
	sql := fmt.Sprintf("SELECT tenant,%s,%s,count(*) FROM %s WHERE tenant=ANY($1)%s GROUP BY 1,2,3 ORDER BY 1,2,3", productExpr, person, quoted, predicate)
	rows, err := tx.Query(ctx, sql, tenants)
	if err != nil {
		return nil, fmt.Errorf("pg: contar %s: %w", table, err)
	}
	defer rows.Close()
	var out []ScopeBoundBlocker
	index := map[[2]string]int{}
	for rows.Next() {
		var tenant, prod, who string
		var n int
		if err := rows.Scan(&tenant, &prod, &who, &n); err != nil {
			return nil, err
		}
		key := [2]string{tenant, prod}
		i, ok := index[key]
		if !ok {
			i = len(out)
			index[key] = i
			out = append(out, ScopeBoundBlocker{Table: table, Org: orgs.label(tenant), Reason: reason, Product: prod})
		}
		out[i].Rows += n
		if who != "" {
			out[i].Subjects = append(out[i].Subjects, who)
		}
	}
	return out, rows.Err()
}

// sinHistoria es la condición de una fila de estado que nunca ha salido de `legacy`:
// sin `releases` (o sin la columna, donde no se instaló «soltar»). Una fila así no
// lleva nada de nadie: no tiene época, ni capturas (solo se crean con la fila en
// `building`, y ninguna guarda deja volver de `building`), ni historia de soltar
// (que solo crece al soltar y nunca encoge). La crea sola el guardián de escritura,
// o el Hub al dar un aviso, y se vuelve a crear igual la próxima vez que haga falta.
func sinHistoria(alias string) string {
	return fmt.Sprintf("coalesce(to_jsonb(%s)->'releases','[]'::jsonb)='[]'::jsonb", alias)
}

// sharedStateRows cuenta las personas con fila `legacy` CON HISTORIA en las dos
// organizaciones; las de fuera de `legacy` ya salen como BlockState. Es el único
// choque de filas de estado que el motor no sabe resolver: quedarse con una de las
// dos tiraría la historia de soltar de la otra, y juntarlas no está soportado. Si
// una de las dos no tiene historia, MoveService se queda con la que la tiene
// (JuntarEstadoSinHistoria), así que eso no bloquea.
//
// La condición es estable mientras dura la fusión: la historia solo crece al soltar,
// y soltar pasa por la admisión, que está cerrada desde el preflight hasta el final.
// Una fila que nace durante la fusión (un aviso del Hub, la primera escritura en
// Drive) nace sin historia. Por eso esto sí se puede comprobar una vez y fiarse.
func sharedStateRows(ctx context.Context, tx pgx.Tx, table, source, target string) ([]ScopeBoundBlocker, error) {
	quoted := pgx.Identifier{table}.Sanitize()
	sql := fmt.Sprintf("SELECT s.owner_sub::text FROM %[1]s s WHERE s.tenant=$1 AND s.mode='legacy' AND NOT %[2]s AND EXISTS(SELECT 1 FROM %[1]s d WHERE d.tenant=$2 AND d.owner_sub=s.owner_sub AND d.mode='legacy' AND NOT %[3]s) ORDER BY 1",
		quoted, sinHistoria("s"), sinHistoria("d"))
	rows, err := tx.Query(ctx, sql, source, target)
	if err != nil {
		return nil, fmt.Errorf("pg: personas en las dos en %s: %w", table, err)
	}
	defer rows.Close()
	var who []string
	for rows.Next() {
		var sub string
		if err := rows.Scan(&sub); err != nil {
			return nil, err
		}
		who = append(who, sub)
	}
	if err := rows.Err(); err != nil || len(who) == 0 {
		return nil, err
	}
	return []ScopeBoundBlocker{{Table: table, Org: "source", Reason: BlockSharedState, Rows: len(who), Subjects: who}}, nil
}

// JuntarEstadoSinHistoria deja UNA fila de estado por persona antes de reetiquetar
// `table`, que tiene que ser una tabla de estado del inventario (PrivateStates).
// Corre dentro de la transacción de MoveService, con `app.merge` encendido, justo
// antes del UPDATE de esa tabla. Devuelve cuántas filas ha retirado.
//
// POR QUÉ. Una persona que está en las dos organizaciones suele tener fila `legacy`
// en las dos: el Hub la crea con cada aviso y Drive con cada escritura. El UPDATE
// de `tenant` chocaba con la clave (tenant, owner_sub) y daba 23505 con los
// servicios anteriores ya confirmados. Y comprobarlo una vez en el preflight no
// bastaba: con la admisión cerrada se pueden seguir creando filas `legacy`, así que
// la fila del destino podía nacer después del preflight y dejar la fusión a medias.
//
// QUÉ SE RETIRA. Solo filas sin historia (sinHistoria), que no llevan nada:
//  1. la del origen, si la persona ya tiene fila en el destino;
//  2. la del destino, si la del origen tiene historia: así la historia de soltar
//     viaja con su fila y no se pierde.
//
// Si las dos tienen historia, no se toca nada y el UPDATE falla: eso ya lo declara
// CheckScopeBoundMerge (BlockSharedState) antes de llegar aquí. Queda una carrera
// de microsegundos: si otra fila nace entre este DELETE y el UPDATE, el servicio
// entero vuelve atrás con 23505 y reanudar la fusión la resuelve, porque este paso
// se repite.
func JuntarEstadoSinHistoria(ctx context.Context, tx pgx.Tx, table, source, target string) (int, error) {
	if !tenancy.ValidSlug(source) || !tenancy.ValidSlug(target) || source == target {
		return 0, fmt.Errorf("pg: invalid merge scopes")
	}
	quoted := pgx.Identifier{table}.Sanitize()
	pasos := []string{
		fmt.Sprintf("DELETE FROM %[1]s s WHERE s.tenant=$1 AND s.mode='legacy' AND %[2]s AND EXISTS(SELECT 1 FROM %[1]s d WHERE d.tenant=$2 AND d.owner_sub=s.owner_sub)",
			quoted, sinHistoria("s")),
		fmt.Sprintf("DELETE FROM %[1]s d WHERE d.tenant=$2 AND d.mode='legacy' AND %[2]s AND EXISTS(SELECT 1 FROM %[1]s s WHERE s.tenant=$1 AND s.owner_sub=d.owner_sub AND s.mode='legacy')",
			quoted, sinHistoria("d")),
	}
	retiradas := 0
	for _, sql := range pasos {
		tag, err := tx.Exec(ctx, sql, source, target)
		if err != nil {
			return retiradas, fmt.Errorf("pg: juntar filas de estado en %s: %w", table, err)
		}
		retiradas += int(tag.RowsAffected())
	}
	return retiradas, nil
}
