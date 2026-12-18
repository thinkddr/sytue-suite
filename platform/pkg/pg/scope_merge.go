// SPDX-License-Identifier: Apache-2.0
package pg

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"slices"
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
	// DeadRules son las tablas declaradas por «lo muerto no bloquea»
	// (private_storage_merge_purge_v1.sql), con su tipo: DeadCapture o DeadIngress.
	// En ellas la comprobación separa lo muerto de lo vivo, y la purga borra las
	// capturas muertas del origen. Solo las reglas sanas: una regla sobre una tabla
	// que falta, o una captura que conserva el guardián v1, va a Missing.
	DeadRules map[string]string
	// DeadStates es la tabla de estado de cada una de DeadRules: de su fila se
	// decide si está muerta y si cuelga de una fila que la fusión quitaría.
	DeadStates map[string]string
	// Restrictivas son las tablas con una política RESTRICTIVE que esconde filas en
	// el contexto en que la fusión las toca, con el nombre de cada política (ver
	// fusion_restrictivas.go). Esas tablas están en Missing.
	Restrictivas map[string][]string
}

func ConsultaInventarioDeFusion(ctx context.Context, q Querier) (TenantMergeInventory, error) {
	inventory, err := consultarTablasDeFusion(ctx, q)
	if err != nil {
		return inventory, err
	}
	if err := cargarReglasDeMuertas(ctx, q, &inventory); err != nil {
		return inventory, err
	}
	// Después de las reglas de lo muerto: de ellas sale qué tablas purga la fusión.
	err = cargarRestrictivas(ctx, q, &inventory)
	return inventory, err
}

func consultarTablasDeFusion(ctx context.Context, q Querier) (TenantMergeInventory, error) {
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
	// BlockSharedState: la misma persona tiene en las dos organizaciones un estado
	// que JuntarEstadoSinHistoria no sabe dejar en una fila:
	//   - fila de estado CON HISTORIA de soltar en las dos (sharedStateRows): el
	//     UPDATE de `tenant` chocaría con la clave primaria (tenant, owner_sub) y
	//     quedarse con una tiraría la historia de la otra;
	//   - una fila muerta del destino colgando de una fila de estado sin historia que
	//     Juntar tendría que quitar para quedarse con la del origen (filasAtadasSQL):
	//     su FK lo impediría a mitad de la fusión.
	// Si una de las dos no tiene historia ni nada colgando, no bloquea: la junta
	// JuntarEstadoSinHistoria.
	BlockSharedState = "shared_state"
	// BlockKeyCollision: una clave única del origen ya existe en el destino
	// (ClavesRepetidas). El UPDATE de `tenant` daría 23505 con los servicios
	// anteriores ya movidos.
	BlockKeyCollision = "key_collision"
	// BlockLegalHold: captura muerta del ORIGEN de una persona con una retención
	// legal activa en esa base (`legal_holds`: la suya o la de toda la
	// organización). Muerta, la fusión la borraría con sytue_merge_purge_dead, que
	// no mira retenciones; retenida, no se puede borrar ni mover, así que bloquea
	// hasta que se levante. Ver mergeOrgs.retenida.
	BlockLegalHold = "legal_hold"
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
	// Tied son las de Subjects a las que soltar esta fuente NO les desbloquea la
	// fusión, por lo que tienen en la otra organización: una fila de estado con
	// historia de soltar o fuera de `legacy`. Al soltar tendrían historia en las
	// dos, que bloquea como BlockSharedState. Solo en BlockState (marcarAtadas).
	Tied []string
	// Held son las de Subjects con una retención legal activa en el origen: al
	// soltar, sus capturas morirían y bloquearían como BlockLegalHold. Solo en
	// BlockState del origen (marcarRetenidas).
	Held []string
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
// Devuelve *ScopeBoundError con todos los bloqueos, o nil. Lo muerto no bloquea
// (InspectScopeBoundMerge): quien además tiene que borrarlo es MoveService, con
// PurgeDeadScopeBound.
func CheckScopeBoundMerge(ctx context.Context, tx pgx.Tx, inventory TenantMergeInventory, source, target string) error {
	inspection, err := InspectScopeBoundMerge(ctx, tx, inventory, source, target)
	if err != nil {
		return err
	}
	if len(inspection.Blockers) > 0 {
		return &ScopeBoundError{Blockers: inspection.Blockers}
	}
	return nil
}

// InspectScopeBoundMerge mira las dos organizaciones antes de los ganchos y de
// escribir nada, y separa lo que bloquea de lo que está muerto.
//
// Además de lo ligado al ámbito y de las fuentes fuera de `legacy`, mira dos cosas
// que el UPDATE de MoveService no sabe resolver y que, sin mirarlas aquí, solo
// aparecían a mitad de la fusión, con los servicios anteriores ya confirmados y sin
// vuelta atrás:
//   - las capturas retenidas del origen (inventory.Captures), y
//   - la persona con fila de estado con historia en las dos organizaciones.
//
// LO MUERTO NO BLOQUEA (D2, tanda 2). En las tablas con regla (inventory.DeadRules)
// cada grupo de filas se mira con sytue_merge_row_dead: una captura de una época que
// ya no es la vigente, o la entrada de una época soltada, va a Dead y no a Blockers.
// En la duda —sin regla, sin fila de estado visible— cuenta como viva y bloquea.
//
// Dead es lo que habría bloqueado sin esa regla, y nada más: las tablas ligadas al
// ámbito en las dos organizaciones y las capturas del origen. Las capturas del
// destino que no están ligadas al ámbito (Notes, Contacts, Calendar, Drive) no se
// miran, ni vivas ni muertas: no se mueven, no estorban y la fusión no las toca.
// Contarlas costaría recorrerlas para decir «se quedan donde están».
//
// Tres excepciones cierran en caso de duda:
//   - una fila muerta del destino que cuelga de una fila de estado que la fusión
//     tendría que quitar bloquea como BlockSharedState (filasAtadasSQL);
//   - una captura muerta del origen de una persona con una retención legal activa
//     en esa base bloquea como BlockLegalHold (mergeOrgs.retenida): la purga no
//     la puede borrar y PurgeDeadScopeBound vuelve a mirarlo antes de purgar;
//   - en una fuente fuera de `legacy`, Tied dice a quién no le serviría soltarla
//     (marcarAtadas), y Held a quién se lo impediría una retención
//     (marcarRetenidas).
func InspectScopeBoundMerge(ctx context.Context, tx pgx.Tx, inventory TenantMergeInventory, source, target string) (inspection ScopeMergeInspection, err error) {
	if !tenancy.ValidSlug(source) || !tenancy.ValidSlug(target) || source == target {
		return inspection, fmt.Errorf("pg: invalid merge scopes")
	}
	var previous string
	if err := tx.QueryRow(ctx, `SELECT coalesce(current_setting('app.merge',true),'')`).Scan(&previous); err != nil {
		return inspection, err
	}
	defer func() {
		if _, restore := tx.Exec(ctx, `SELECT set_config('app.merge',$1,true),set_config('app.merge_preflight','off',true),set_config('app.merge_source','',true),set_config('app.merge_target','',true)`, previous); err == nil {
			err = restore
		}
	}()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.merge','off',true),set_config('app.merge_preflight','on',true),set_config('app.merge_source',$1,true),set_config('app.merge_target',$2,true)`, source, target); err != nil {
		return inspection, err
	}
	// Las retenciones del origen, una vez: son las únicas que importan, porque solo
	// se purga el origen.
	holds, err := ActiveLegalHolds(ctx, tx, source)
	if err != nil {
		return inspection, err
	}
	orgs := mergeOrgs{source: source, target: target, holds: holds}
	bound := make(map[string]bool, len(inventory.ScopeBound))
	for _, table := range inventory.ScopeBound {
		bound[table] = true
		live, dead, err := scopeRows(ctx, tx, table, BlockScopeBound, orgs, []string{source, target}, "", inventory.deadRuleFor(table))
		if err != nil {
			return inspection, err
		}
		inspection.Blockers = append(inspection.Blockers, live...)
		inspection.Dead = append(inspection.Dead, dead...)
	}
	// Lo que sigue solo se ve con la fusión encendida: sus políticas de fusión son
	// las permisivas de siempre.
	if err := SetMerge(ctx, tx); err != nil {
		return inspection, err
	}
	for _, table := range inventory.PrivateStates {
		if bound[table] {
			continue
		}
		found, _, err := scopeRows(ctx, tx, table, BlockState, orgs, []string{source, target}, " AND mode<>'legacy'", nil)
		if err != nil {
			return inspection, err
		}
		if len(found) > 0 {
			if err := marcarAtadas(ctx, tx, table, orgs, found); err != nil {
				return inspection, err
			}
			orgs.marcarRetenidas(found)
		}
		inspection.Blockers = append(inspection.Blockers, found...)
		shared, err := sharedStateRows(ctx, tx, table, source, target)
		if err != nil {
			return inspection, err
		}
		inspection.Blockers = append(inspection.Blockers, shared...)
	}
	for _, table := range inventory.Captures {
		live, dead, err := scopeRows(ctx, tx, table, BlockCapture, orgs, []string{source}, "", inventory.deadRuleFor(table))
		if err != nil {
			return inspection, err
		}
		inspection.Blockers = append(inspection.Blockers, live...)
		inspection.Dead = append(inspection.Dead, dead...)
	}
	return inspection, nil
}

type mergeOrgs struct {
	source, target string
	// holds son las retenciones legales activas del origen en esta base.
	holds LegalHolds
}

// retenida: ¿es este grupo de filas muertas una captura del origen que la purga
// borraría y que una retención legal manda conservar? Solo las capturas del
// origen se purgan (DeadScopeRows.Purgeable); las del destino y la entrada muerta
// se quedan, con o sin retención.
func (o mergeOrgs) retenida(tenant, who string, rule *deadRule) bool {
	return rule != nil && rule.kind == DeadCapture && tenant == o.source && o.holds.Covers(who)
}

// marcarRetenidas apunta en Held, en las fuentes del origen fuera de `legacy`, a
// las personas con una retención legal: soltarla no les desbloquearía la fusión.
func (o mergeOrgs) marcarRetenidas(found []ScopeBoundBlocker) {
	for i := range found {
		if found[i].Org != "source" {
			continue
		}
		for _, who := range found[i].Subjects {
			if o.holds.Covers(who) {
				found[i].Held = append(found[i].Held, who)
			}
		}
	}
}

// motivoDelGrupo decide qué es un grupo de filas de scopeRows: muerto (no
// bloquea), o vivo con el motivo con el que bloquea. Atado al estado del destino,
// BlockSharedState; muerto pero retenido, BlockLegalHold.
func motivoDelGrupo(reason string, dead, pinned, held bool) (motivo string, muerto bool) {
	switch {
	case pinned:
		return BlockSharedState, false
	case dead && held:
		return BlockLegalHold, false
	case dead:
		return "", true
	}
	return reason, false
}

func (o mergeOrgs) label(tenant string) string {
	if tenant == o.source {
		return "source"
	}
	return "target"
}

// scopeRows agrupa las filas de UNA tabla por organización y producto, con sus
// personas. Las columnas de persona y de producto se leen del catálogo: cada familia
// de tablas usa las suyas (owner_sub en la bóveda y la entrada, subject en Matrix,
// ninguna en los documentos E2E) y una lista escrita a mano se quedaría atrás con la
// primera tabla nueva.
//
// Con regla de «lo muerto no bloquea» (`rule`) separa además las filas muertas, que
// salen aparte y no bloquean. Sin regla, todo es vivo. Y una fila muerta del
// DESTINO que cuelga de una fila de estado que la fusión tendría que quitar sale
// como bloqueo BlockSharedState (filasAtadasSQL), y una captura muerta del ORIGEN
// de una persona con retención legal, como BlockLegalHold (motivoDelGrupo).
func scopeRows(ctx context.Context, tx pgx.Tx, table, reason string, orgs mergeOrgs, tenants []string, predicate string, rule *deadRule) ([]ScopeBoundBlocker, []DeadScopeRows, error) {
	quoted := pgx.Identifier{table}.Sanitize()
	var owner, subject, product, epoch bool
	if err := tx.QueryRow(ctx, `SELECT coalesce(bool_or(attname='owner_sub'),false),coalesce(bool_or(attname='subject'),false),coalesce(bool_or(attname='product'),false),coalesce(bool_or(attname='epoch'),false)
FROM pg_attribute WHERE attrelid=to_regclass($1) AND attnum>0 AND NOT attisdropped`, quoted).Scan(&owner, &subject, &product, &epoch); err != nil {
		return nil, nil, fmt.Errorf("pg: columnas de %s: %w", table, err)
	}
	sql, args := filasLigadasSQL(quoted, columnasDeFilas{owner: owner, subject: subject, product: product, epoch: epoch}, orgs, tenants, predicate, rule)
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, nil, fmt.Errorf("pg: contar %s: %w", table, err)
	}
	defer rows.Close()
	var live []ScopeBoundBlocker
	var dead []DeadScopeRows
	liveIndex, deadIndex := map[[3]string]int{}, map[[2]string]int{}
	for rows.Next() {
		var tenant, prod, who string
		var isDead, pinned bool
		var n int64
		if err := rows.Scan(&tenant, &prod, &who, &isDead, &pinned, &n); err != nil {
			return nil, nil, err
		}
		motivo, muerto := motivoDelGrupo(reason, isDead, pinned, isDead && orgs.retenida(tenant, who, rule))
		if muerto {
			key := [2]string{tenant, prod}
			i, ok := deadIndex[key]
			if !ok {
				i = len(dead)
				deadIndex[key] = i
				dead = append(dead, DeadScopeRows{Table: table, Org: orgs.label(tenant), Kind: rule.kind, Reason: reason, Product: prod})
			}
			dead[i].Rows += int(n)
			if who != "" {
				dead[i].Subjects = append(dead[i].Subjects, who)
			}
			continue
		}
		key := [3]string{tenant, prod, motivo}
		i, ok := liveIndex[key]
		if !ok {
			i = len(live)
			liveIndex[key] = i
			live = append(live, ScopeBoundBlocker{Table: table, Org: orgs.label(tenant), Reason: motivo, Product: prod})
		}
		live[i].Rows += int(n)
		if who != "" {
			live[i].Subjects = append(live[i].Subjects, who)
		}
	}
	return live, dead, rows.Err()
}

// columnasDeFilas son las columnas que scopeRows sabe leer de una tabla.
type columnasDeFilas struct{ owner, subject, product, epoch bool }

// filasLigadasSQL es la consulta de scopeRows: una fila por organización, producto,
// persona, muerta o no y atada o no, con cuántas filas son.
//
// LO MUERTO SE DECIDE POR GRUPO, NO POR FILA. sytue_merge_row_dead es plpgsql con
// SQL dinámico, y su respuesta solo depende de (tabla, organización, persona, época,
// producto). Antes se llamaba una vez por fila, en las dos organizaciones y en
// tablas que pueden ser grandes (la entrada del Hub guarda cada aviso): el informe
// de fusión crecía con el número de filas. Ahora se agrupan primero y se llama una
// vez por grupo, que son unas pocas por persona.
//
// `rule` es la regla de la tabla, o nil. Sin ella, o sin owner_sub y epoch, no hay
// nada muerto.
func filasLigadasSQL(quoted string, cols columnasDeFilas, orgs mergeOrgs, tenants []string, predicate string, rule *deadRule) (string, []any) {
	person := "''"
	switch {
	case cols.owner:
		person = "owner_sub::text"
	case cols.subject:
		person = "subject::text"
	}
	productExpr := "''"
	if cols.product {
		productExpr = "coalesce(product::text,'')"
	}
	args := []any{tenants}
	if rule == nil || !cols.owner || !cols.epoch {
		return fmt.Sprintf("SELECT tenant,%s,%s,false,false,count(*) FROM %s WHERE tenant=ANY($1)%s GROUP BY 1,2,3 ORDER BY 1,2,3",
			productExpr, person, quoted, predicate), args
	}
	rawProduct := "NULL::text"
	if cols.product {
		rawProduct = "product::text"
	}
	args = append(args, quoted)
	pinned := "false"
	if rule.state != "" && slices.Contains(tenants, orgs.target) {
		args = append(args, orgs.target, orgs.source)
		pinned = filasAtadasSQL(pgx.Identifier{rule.state}.Sanitize(), "$3", "$4")
	}
	return fmt.Sprintf(`SELECT tenant,prod,who,dead,%[1]s,sum(n)::bigint FROM (
 SELECT g.tenant,g.prod,g.who,g.n,coalesce(sytue_merge_row_dead($2::text::regclass,g.tenant,g.who,g.epoch,g.rawprod),false) AS dead FROM (
  SELECT tenant,%[2]s AS prod,owner_sub::text AS who,epoch,%[3]s AS rawprod,count(*) AS n FROM %[4]s WHERE tenant=ANY($1)%[5]s GROUP BY 1,2,3,4,5
 ) g
) m GROUP BY 1,2,3,4,5 ORDER BY 1,2,3,4,5`, pinned, productExpr, rawProduct, quoted, predicate), args
}

// filasAtadasSQL: ¿cuelga esta fila muerta del destino (m.tenant = `target`) de una
// fila de estado que pg.JuntarEstadoSinHistoria quitaría? Es la del destino
// `legacy` sin historia cuando la misma persona tiene en el origen una con historia
// o fuera de `legacy` (que, al soltar, tendrá historia). Juntar se queda con la del
// origen para no perder su historia, y el DELETE de la del destino fallaría con
// 23503 por la FK de esta fila, que no se puede borrar: en el destino no se purga
// nada. Pasaría en mitad de la fusión, con los servicios anteriores ya movidos y la
// admisión cerrada, y cada reanudación fallaría igual.
//
// Hoy solo lo hacen los preflights de Photos, que nacen con la fuente en `legacy`
// (todas las demás capturas nacen en `building`, y al soltar la fila gana
// historia). La condición no nombra a Photos: mira la fila de estado, así que
// cubre también a quien haga lo mismo después.
//
// Lee la tabla de estado en la comprobación previa por su política merge_dead_read,
// la misma con la que sytue_merge_row_dead ha decidido que la fila está muerta.
func filasAtadasSQL(state, target, source string) string {
	return fmt.Sprintf(`(m.tenant=%[2]s AND m.dead AND EXISTS(SELECT 1 FROM %[1]s d WHERE d.tenant=m.tenant AND d.owner_sub=m.who AND d.mode='legacy' AND %[4]s)
  AND EXISTS(SELECT 1 FROM %[1]s s WHERE s.tenant=%[3]s AND s.owner_sub=m.who AND NOT (s.mode='legacy' AND %[5]s)))`,
		state, target, source, sinHistoria("d"), sinHistoria("s"))
}

// sinHistoria es la condición de una fila de estado que nunca ha salido de `legacy`:
// sin `releases` (o sin la columna, donde no se instaló «soltar»). Una fila así no
// lleva nada de nadie: no tiene época, ni historia de soltar (que solo crece al
// soltar y nunca encoge), ni capturas, que se crean con la fila en `building` y
// ninguna guarda deja volver de `building` sin soltar. La crea sola el guardián de
// escritura, o el Hub al dar un aviso, y se vuelve a crear igual la próxima vez.
//
// UNA EXCEPCIÓN: los preflights de Photos (y su inventario) nacen con la fila en
// `legacy`, antes de congelar. En el origen, si están muertos, la purga los borra
// antes de juntar; vivos (el plan aceptado), bloquean. En el destino no se borra
// nada: si Juntar tuviera que quitar su fila de estado, bloquea antes de empezar
// (filasAtadasSQL).
func sinHistoria(alias string) string {
	return fmt.Sprintf("coalesce(to_jsonb(%s)->'releases','[]'::jsonb)='[]'::jsonb", alias)
}

// EstadoVacio es la condición de una fila de estado que no lleva nada de nadie: en
// `legacy` y sin historia (sinHistoria). Es la que el Hub, Docs, Drive y los demás
// vuelven a crear solos (EnsurePrivateStorageState) en cuanto alguien abre la app o
// recibe un aviso. La usa el recuento de restos de la fusión, que no la cuenta: lo
// vacío que renace en el origen no es un resto mientras siga vacío.
func EstadoVacio(alias string) string {
	return fmt.Sprintf("((%s.mode = 'legacy') AND %s)", alias, sinHistoria(alias))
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

// marcarAtadas rellena Tied en los bloqueos BlockState de una tabla de estado: las
// personas que, si soltasen la fuente en esa organización, se quedarían con
// historia de soltar en las dos (o fuera de `legacy` en la otra, que es lo mismo en
// cuanto suelten las dos). Sytue ID no les promete que soltar desbloquee: es
// decisión de cada persona, le cuesta lo escrito después de congelar, y juntar dos
// historias no está soportado (sharedStateRows).
func marcarAtadas(ctx context.Context, tx pgx.Tx, table string, orgs mergeOrgs, found []ScopeBoundBlocker) error {
	quoted := pgx.Identifier{table}.Sanitize()
	sql := fmt.Sprintf(`SELECT a.tenant,a.owner_sub::text FROM %[1]s a JOIN %[1]s b ON b.owner_sub=a.owner_sub
 AND b.tenant=CASE WHEN a.tenant=$1 THEN $2 ELSE $1 END
 WHERE a.tenant IN ($1,$2) AND a.mode<>'legacy' AND NOT (b.mode='legacy' AND %[2]s)`, quoted, sinHistoria("b"))
	rows, err := tx.Query(ctx, sql, orgs.source, orgs.target)
	if err != nil {
		return fmt.Errorf("pg: personas atadas en %s: %w", table, err)
	}
	defer rows.Close()
	atadas := map[string]map[string]bool{}
	for rows.Next() {
		var tenant, who string
		if err := rows.Scan(&tenant, &who); err != nil {
			return err
		}
		org := orgs.label(tenant)
		if atadas[org] == nil {
			atadas[org] = map[string]bool{}
		}
		atadas[org][who] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range found {
		for _, who := range found[i].Subjects {
			if atadas[found[i].Org][who] {
				found[i].Tied = append(found[i].Tied, who)
			}
		}
	}
	return nil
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
// entero vuelve atrás con 23505 y MoveService lo repite (hasta tres veces), con lo
// que vuelve a pasar por aquí y la junta. Antes se decía que «reanudar la fusión la
// resuelve», y no era verdad: para reanudar, el servicio tenía que haber fallado ya
// con los anteriores confirmados.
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
