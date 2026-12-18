// SPDX-License-Identifier: Apache-2.0
package pg

import (
	"context"
	_ "embed"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// LO MUERTO NO BLOQUEA (decisión D2 del dueño, tanda 2; 2026-12-13).
//
// Tras soltar una fuente, sus capturas se quedan: la fila de estado vuelve a
// `legacy` con `epoch=NULL` y ningún lector vuelve a servirlas. Pero bloqueaban la
// fusión y el renombrado para siempre: las ligadas al ámbito en las dos
// organizaciones, y las demás en el origen, porque llevan una FK sin cascada hacia
// la fila de estado y un guardián que rechaza todo UPDATE. Este fragmento declara
// por datos qué está muerto, y la fusión lo borra del origen en la misma
// transacción en la que mueve el servicio. Lo que no está claramente muerto sigue
// contando como vivo y bloqueando.

//go:embed private_storage_merge_purge_v1.sql
var privateStorageMergePurgeV1 []byte

//go:embed private_storage_merge_purge_down_v1.sql
var privateStorageMergePurgeDownV1 []byte

const (
	privateStorageMergePurgeMarkerV1     = "-- sytue:private-storage-merge-purge-v1"
	privateStorageMergePurgeDownMarkerV1 = "-- sytue:private-storage-merge-purge-down-v1"
)

// Tipos de regla de sytue_merge_dead_rules.
const (
	// DeadCapture: captura retenida de una fuente. Muerta si su época no es la
	// vigente; la fusión borra las del origen.
	DeadCapture = "captura"
	// DeadIngress: entrada privada de una época ya soltada. No bloquea y NO se
	// borra: se queda con el nombre retirado.
	DeadIngress = "entrada"
)

// deadRule es la regla de una tabla, como la usa scopeRows.
type deadRule struct {
	// kind es DeadCapture o DeadIngress.
	kind string
	// state es su tabla de estado; vacía si el inventario no la trae.
	state string
}

// deadRuleFor es la regla de `table`, o nil si no tiene.
func (i TenantMergeInventory) deadRuleFor(table string) *deadRule {
	kind, ok := i.DeadRules[table]
	if !ok {
		return nil
	}
	return &deadRule{kind: kind, state: i.DeadStates[table]}
}

// DeadScopeRows son las filas muertas de una tabla y una organización.
type DeadScopeRows struct {
	Table string
	// Org es "source" o "target".
	Org string
	// Kind es DeadCapture o DeadIngress.
	Kind string
	// Reason es el Block* con el que bloquearían si no se pudieran borrar.
	Reason  string
	Product string
	Rows    int
	// Subjects son las personas dueñas, sin repetir. No salen de Sytue ID.
	Subjects []string
}

// Purgeable: la fusión las borra. Solo las capturas del origen: las del destino no
// se mueven y no estorban, y la entrada se queda.
func (d DeadScopeRows) Purgeable() bool { return d.Org == "source" && d.Kind == DeadCapture }

// ScopeMergeInspection es lo que encuentra InspectScopeBoundMerge.
type ScopeMergeInspection struct {
	Blockers []ScopeBoundBlocker
	Dead     []DeadScopeRows
}

// pendingPurge son las filas muertas que la fusión tiene que borrar.
func (i ScopeMergeInspection) pendingPurge() []DeadScopeRows {
	var out []DeadScopeRows
	for _, d := range i.Dead {
		if d.Purgeable() {
			out = append(out, d)
		}
	}
	return out
}

// PurgedRows es lo que la purga ha borrado de una tabla: cuántas filas y de cuántas
// personas, sin quiénes.
type PurgedRows struct {
	Table  string `json:"table"`
	People int    `json:"people"`
	Rows   int    `json:"rows"`
}

// PurgeDeadScopeBound borra del origen las capturas muertas que ha encontrado
// `inspection`, dentro de la transacción de MoveService y antes de mover nada.
//
// Pone `app.merge='off'`, `app.merge_purge='on'`, el origen y el destino, y deja los
// cinco ajustes como estaban al salir. La base decide si puede (sytue_merge_purging:
// la admisión del origen cerrada por una fusión con este destino) y qué se borra
// (sytue_merge_row_dead, en la política y en el guardián).
//
// SI LA BASE NO DEJA, NO SE BORRA NADA Y BLOQUEA. Devuelve *ScopeBoundError con
// esas filas como bloqueos, con el mismo motivo que tenían antes de esta versión:
// sin purga no se pueden mover, y en la duda no se borra.
//
// CON UNA RETENCIÓN LEGAL, TAMPOCO (2026-12-13). sytue_merge_purge_dead borra todo
// lo muerto del origen sin mirar `legal_holds`. La inspección ya saca como
// BlockLegalHold lo de una persona retenida (o de toda la organización), y con
// eso la fusión no llega aquí; pero esto vuelve a leer las retenciones en la misma
// transacción, justo antes de borrar, y si alguna alcanza a lo pendiente no borra
// nada y bloquea con BlockLegalHold. Sin migración: la función es la misma en diez
// bases y solo la llama esto.
func PurgeDeadScopeBound(ctx context.Context, tx pgx.Tx, inspection ScopeMergeInspection, source, target string) (purged []PurgedRows, err error) {
	if !tenancy.ValidSlug(source) || !tenancy.ValidSlug(target) || source == target {
		return nil, fmt.Errorf("pg: invalid merge scopes")
	}
	pending := inspection.pendingPurge()
	if len(pending) == 0 {
		return nil, nil
	}
	var previous [5]string
	if err := tx.QueryRow(ctx, `SELECT coalesce(current_setting('app.merge',true),''),coalesce(current_setting('app.merge_purge',true),''),
coalesce(current_setting('app.merge_preflight',true),''),coalesce(current_setting('app.merge_source',true),''),coalesce(current_setting('app.merge_target',true),'')`).
		Scan(&previous[0], &previous[1], &previous[2], &previous[3], &previous[4]); err != nil {
		return nil, err
	}
	defer func() {
		if _, restore := tx.Exec(ctx, `SELECT set_config('app.merge',$1,true),set_config('app.merge_purge',$2,true),set_config('app.merge_preflight',$3,true),set_config('app.merge_source',$4,true),set_config('app.merge_target',$5,true)`,
			previous[0], previous[1], previous[2], previous[3], previous[4]); err == nil {
			err = restore
		}
	}()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.merge','off',true),set_config('app.merge_purge','on',true),set_config('app.merge_preflight','off',true),set_config('app.merge_source',$1,true),set_config('app.merge_target',$2,true)`, source, target); err != nil {
		return nil, err
	}
	var allowed bool
	if err := tx.QueryRow(ctx, `SELECT coalesce(sytue_merge_purging($1),false)`, source).Scan(&allowed); err != nil {
		return nil, fmt.Errorf("pg: comprobar la purga de lo muerto: %w", err)
	}
	if !allowed {
		return nil, &ScopeBoundError{Blockers: blockersOf(pending)}
	}
	holds, err := ActiveLegalHolds(ctx, tx, source)
	if err != nil {
		return nil, fmt.Errorf("pg: leer las retenciones legales antes de purgar: %w", err)
	}
	if retenidas := retenidasDe(pending, holds); len(retenidas) > 0 {
		return nil, &ScopeBoundError{Blockers: retenidas}
	}
	rows, err := tx.Query(ctx, `SELECT tabla,personas,filas FROM sytue_merge_purge_dead($1)`, source)
	if err != nil {
		return nil, fmt.Errorf("pg: purgar lo muerto: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var p PurgedRows
		var people, n int64
		if err := rows.Scan(&p.Table, &people, &n); err != nil {
			return nil, err
		}
		p.People, p.Rows = int(people), int(n)
		purged = append(purged, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("pg: purgar lo muerto: %w", err)
	}
	sort.Slice(purged, func(a, b int) bool { return purged[a].Table < purged[b].Table })
	return purged, nil
}

// blockersOf: lo muerto que no se ha podido borrar vuelve a ser un bloqueo, con su
// motivo de siempre.
func blockersOf(dead []DeadScopeRows) []ScopeBoundBlocker {
	out := make([]ScopeBoundBlocker, 0, len(dead))
	for _, d := range dead {
		out = append(out, ScopeBoundBlocker{Table: d.Table, Org: d.Org, Reason: d.Reason, Product: d.Product, Rows: d.Rows, Subjects: d.Subjects})
	}
	return out
}

// retenidasDe: lo pendiente de purgar que alcanza una retención legal, como
// bloqueos BlockLegalHold con solo esas personas. Las filas son las de la línea
// entera: la inspección no las separa por persona.
func retenidasDe(pending []DeadScopeRows, holds LegalHolds) []ScopeBoundBlocker {
	var out []ScopeBoundBlocker
	for _, d := range pending {
		var quienes []string
		for _, s := range d.Subjects {
			if holds.Covers(s) {
				quienes = append(quienes, s)
			}
		}
		if len(quienes) > 0 || (holds.Tenant && d.Rows > 0) {
			out = append(out, ScopeBoundBlocker{Table: d.Table, Org: d.Org, Reason: BlockLegalHold, Product: d.Product, Rows: d.Rows, Subjects: quienes})
		}
	}
	return out
}

// consultaReglasDeMuertas lee las reglas con lo que hace falta para fiarse de
// ellas: que existan la tabla y su tabla de estado, y que una captura ya no lleve
// el guardián v1, que no deja borrar nada. Si algo de eso falla, la regla está a
// medias y la tabla va a Missing: la fusión no empieza.
const consultaReglasDeMuertas = `
	SELECT r.scope_table, r.kind, r.state_table,
	       to_regclass(format('%I', r.scope_table)) IS NOT NULL AND to_regclass(format('%I', r.state_table)) IS NOT NULL,
	       r.kind = 'captura' AND EXISTS (
	           SELECT 1 FROM pg_trigger t
	           WHERE t.tgrelid = to_regclass(format('%I', r.scope_table)) AND NOT t.tgisinternal
	             AND t.tgfoid = to_regprocedure('sytue_private_storage_snapshot_immutable()'))
	FROM sytue_merge_dead_rules r
	ORDER BY r.scope_table`

// cargarReglasDeMuertas añade las reglas al inventario, si la base las tiene.
func cargarReglasDeMuertas(ctx context.Context, q Querier, inventory *TenantMergeInventory) error {
	var installed bool
	if err := q.QueryRow(ctx, `SELECT to_regclass('sytue_merge_dead_rules') IS NOT NULL`).Scan(&installed); err != nil {
		return fmt.Errorf("pg: buscar las reglas de lo muerto: %w", err)
	}
	if !installed {
		return nil
	}
	rows, err := q.Query(ctx, consultaReglasDeMuertas)
	if err != nil {
		return fmt.Errorf("pg: leer las reglas de lo muerto: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var table, kind, state string
		var present, stillV1 bool
		if err := rows.Scan(&table, &kind, &state, &present, &stillV1); err != nil {
			return fmt.Errorf("pg: leer las reglas de lo muerto: %w", err)
		}
		if !present || stillV1 {
			inventory.Missing = appendMissing(inventory.Missing, table)
			continue
		}
		if inventory.DeadRules == nil {
			inventory.DeadRules, inventory.DeadStates = map[string]string{}, map[string]string{}
		}
		inventory.DeadRules[table] = kind
		inventory.DeadStates[table] = state
	}
	return rows.Err()
}

func appendMissing(missing []string, table string) []string {
	for _, m := range missing {
		if m == table {
			return missing
		}
	}
	return append(missing, table)
}
