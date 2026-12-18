// SPDX-License-Identifier: Apache-2.0
package pg

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

//go:embed scope_admission_v1.sql
var scopeAdmissionV1 []byte

func WithScopeAdmissionDDL(source fs.FS) fs.FS {
	return withMigrationDDL(source, migrationDDLFragment{marker: "-- sytue:scope-admission-v1", sql: scopeAdmissionV1})
}

// BindScopeAdmissionSnapshot captures authority's transaction boundary before
// application callbacks. The trigger compares transition XIDs with this original
// snapshot, including when Read Committed subsequently sees a reopened row.
func BindScopeAdmissionSnapshot(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SELECT set_config('app.scope_admission_snapshot',pg_current_snapshot()::text,true)`)
	if err != nil {
		return fmt.Errorf("pg: bind scope admission snapshot: %w", err)
	}
	return nil
}

func ScopeAdmissionInstalled(ctx context.Context, q Querier) (bool, error) {
	var installed bool
	err := q.QueryRow(ctx, `SELECT to_regclass('private_scope_admission_control') IS NOT NULL AND to_regprocedure('sytue_scope_admission_transition(uuid,text,text,text)') IS NOT NULL`).Scan(&installed)
	return installed, err
}

// TransitionScopeAdmission only changes infrastructure admission metadata.
// It never rewrites an application's tenant, pin, root, reference or content.
func TransitionScopeAdmission(ctx context.Context, tx pgx.Tx, job uuid.UUID, source, target, phase string) error {
	if job == uuid.Nil || !tenancy.ValidSlug(source) || !tenancy.ValidSlug(target) || source == target {
		return fmt.Errorf("pg: invalid scope admission merge")
	}
	if phase != "close" && phase != "abort" && phase != "complete" {
		return fmt.Errorf("pg: invalid scope admission phase")
	}
	if err := SetMerge(ctx, tx); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `SELECT sytue_scope_admission_transition($1,$2,$3,$4)`, job, source, target, phase)
	return err
}

// RequireScopeAdmissionCoverage rejects a partially deployed or disabled guard.
// A table being Scope-bound is not proof that its future writes are fenced.
func RequireScopeAdmissionCoverage(ctx context.Context, q Querier, inventory TenantMergeInventory) error {
	installed, err := ScopeAdmissionInstalled(ctx, q)
	if err != nil {
		return err
	}
	if !installed {
		return fmt.Errorf("pg: scope admission schema is required")
	}
	for _, group := range []struct {
		tables []string
		class  string
	}{{inventory.ScopeBound, "bound"}, {inventory.PrivateStates, "state"}} {
		for _, table := range group.tables {
			if group.class == "state" {
				var immutable bool
				if err := q.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_trigger t WHERE t.tgrelid=to_regclass($1) AND NOT t.tgisinternal AND t.tgenabled IN('O','A') AND t.tgtype=27 AND t.tgfoid IN (to_regprocedure('sytue_private_storage_state_scope_guard()'),to_regprocedure('sytue_private_storage_state_scope_guard_v2()')))`, table).Scan(&immutable); err != nil {
					return err
				}
				if !immutable {
					return fmt.Errorf("pg: immutable storage state guard missing or disabled on %s", table)
				}
			}
			args := append([]byte(group.class), 0)
			var covered bool
			err := q.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_trigger t WHERE t.tgrelid=to_regclass($1) AND NOT t.tgisinternal AND t.tgenabled IN('O','A') AND t.tgname='scope_bound_admission' AND t.tgtype=23 AND t.tgfoid=to_regprocedure('sytue_scope_admission_data_guard()') AND t.tgargs=$2::bytea)
 AND EXISTS(SELECT 1 FROM pg_trigger t WHERE t.tgrelid=to_regclass($1) AND NOT t.tgisinternal AND t.tgenabled IN('O','A') AND t.tgname='scope_bound_admission_commit' AND t.tgtype=21 AND t.tgdeferrable AND t.tginitdeferred AND t.tgfoid=to_regprocedure('sytue_scope_admission_data_guard()') AND t.tgargs=$2::bytea)`, table, args).Scan(&covered)
			if err != nil {
				return err
			}
			if !covered {
				return fmt.Errorf("pg: scope admission guard missing or disabled on %s", table)
			}
		}
	}
	return nil
}

// ScopeAdmissionHeldBy dice si el par (origen, destino) está cerrado por este mismo
// trabajo en esta base. La fusión lo mira al prepararse: si un intento anterior lo
// dejó cerrado, pudo mover datos, y un fallo ahora no debe reabrirlo (ver
// merge.ErrFusionDetenida). Solo lee; la marca interna que pide la RLS de la tabla de
// control vuelve a como estaba antes de salir.
func ScopeAdmissionHeldBy(ctx context.Context, tx pgx.Tx, job uuid.UUID, source, target string) (held bool, err error) {
	if job == uuid.Nil || !tenancy.ValidSlug(source) || !tenancy.ValidSlug(target) || source == target {
		return false, fmt.Errorf("pg: invalid scope admission merge")
	}
	err = conAdmisionInterna(ctx, tx, func() error {
		return tx.QueryRow(ctx, `SELECT count(*)=2 FROM private_scope_admission_control
		 WHERE state='closed' AND merge_id=$1
		   AND ((scope_key=$2 AND merge_role='source' AND peer=$3) OR (scope_key=$3 AND merge_role='target' AND peer=$2))`,
			job, source, target).Scan(&held)
	})
	return held, err
}

// conAdmisionInterna ejecuta fn con la marca interna que pide la RLS de la tabla
// de control de la admisión, y la deja después como estaba, también si fn falla.
// Es solo para leer: la marca también deja escribir esa tabla.
func conAdmisionInterna(ctx context.Context, tx pgx.Tx, fn func() error) (err error) {
	var previous string
	if err := tx.QueryRow(ctx, `SELECT coalesce(current_setting('app.scope_admission_internal',true),'')`).Scan(&previous); err != nil {
		return err
	}
	defer func() {
		if _, restore := tx.Exec(ctx, `SELECT set_config('app.scope_admission_internal',$1,true)`, previous); err == nil {
			err = restore
		}
	}()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.scope_admission_internal','on',true)`); err != nil {
		return err
	}
	return fn()
}

// eslabonDeAdmision es lo que la admisión de ámbito dice de un nombre: su estado,
// su papel en la última fusión y el otro nombre de esa fusión.
type eslabonDeAdmision struct{ estado, rol, otro string }

// maxSucesores acota la cadena de nombres de una organización: cada fusión o
// renombrado retira un nombre para siempre, así que una cadena más larga no es de
// verdad y se trata como una fusión en curso.
const maxSucesores = 32

// SucesoresDelAmbito dice con qué nombres hay que buscar hoy lo que se guardó con
// `slug`: el propio slug y, si una fusión o un renombrado lo retiró, el nombre al
// que pasó, y así sucesivamente. Lo necesita quien guarda un slug fuera del
// inventario de la fusión —porque lo que nombra no se mueve, como un objeto bajo
// tenants/<slug>/— y tiene que mirar algo que la fusión sí mueve, como legal_holds.
// enFusion dice que alguno de esos nombres está cerrado por una fusión en curso (o
// que la cadena no se entiende): no se sabe todavía dónde acabará cada fila, y quien
// pregunta para borrar debe esperar. Sin admisión en la base, el slug y nada más.
func SucesoresDelAmbito(ctx context.Context, tx pgx.Tx, slug string) (nombres []string, enFusion bool, err error) {
	if !tenancy.ValidSlug(slug) {
		return nil, false, fmt.Errorf("pg: slug inválido para seguir la admisión: %q", slug)
	}
	installed, err := ScopeAdmissionInstalled(ctx, tx)
	if err != nil || !installed {
		return []string{slug}, false, err
	}
	err = conAdmisionInterna(ctx, tx, func() error {
		var e error
		nombres, enFusion, e = seguirSucesores(slug, func(nombre string) (eslabonDeAdmision, bool, error) {
			var l eslabonDeAdmision
			err := tx.QueryRow(ctx, `SELECT state, coalesce(merge_role,''), coalesce(peer,'')
			 FROM private_scope_admission_control WHERE scope_key=$1`, nombre).Scan(&l.estado, &l.rol, &l.otro)
			if errors.Is(err, pgx.ErrNoRows) {
				return l, false, nil
			}
			return l, err == nil, err
		})
		return e
	})
	if err != nil {
		return nil, false, err
	}
	return nombres, enFusion, nil
}

// seguirSucesores recorre la cadena de nombres desde `slug` con `leer`, que dice lo
// que la admisión guarda de un nombre (y si guarda algo). Un nombre sin fila o
// abierto es el último; uno cerrado, una fusión en curso; uno retirado como origen
// pasa al otro nombre de su fusión. Cualquier otra cosa —un retirado sin destino,
// una vuelta, una cadena sin fin— se trata como una fusión en curso: en la duda,
// quien pregunta para borrar espera.
func seguirSucesores(slug string, leer func(string) (eslabonDeAdmision, bool, error)) (nombres []string, enFusion bool, err error) {
	nombres = []string{slug}
	for actual := slug; ; {
		l, hay, err := leer(actual)
		switch {
		case err != nil:
			return nil, false, err
		case !hay || l.estado == "open":
			return nombres, false, nil
		case l.estado != "retired" || l.rol != "source" || !tenancy.ValidSlug(l.otro) ||
			slices.Contains(nombres, l.otro) || len(nombres) >= maxSucesores:
			return nombres, true, nil
		}
		nombres = append(nombres, l.otro)
		actual = l.otro
	}
}

// fuenteDeFusion es una fila de la admisión que fue el origen de una fusión: su
// nombre, su estado y el nombre al que pasó.
type fuenteDeFusion struct{ nombre, estado, destino string }

// AbsorbidosPorElAmbito dice qué nombres absorbió `slug` por fusiones ya
// terminadas, también los que absorbieron estos antes (A→B→slug da A y B): la
// otra cara de SucesoresDelAmbito. Lo necesita la purga del tenant, porque una
// fusión mueve las filas y no los objetos, y lo que llegó del origen sigue bajo
// tenants/<origen>/ (D2, tanda 10).
//
// Solo cuenta lo que la admisión sabe, desde el 2026-11-26: de las fusiones
// anteriores no queda rastro y sus prefijos se quedan como están. Sin admisión en
// la base, nada. Ver seguirAbsorbidos para lo que no se devuelve.
func AbsorbidosPorElAmbito(ctx context.Context, tx pgx.Tx, slug string) (nombres []string, err error) {
	if !tenancy.ValidSlug(slug) {
		return nil, fmt.Errorf("pg: slug inválido para seguir la admisión: %q", slug)
	}
	installed, err := ScopeAdmissionInstalled(ctx, tx)
	if err != nil || !installed {
		return nil, err
	}
	err = conAdmisionInterna(ctx, tx, func() error {
		var propio eslabonDeAdmision
		err := tx.QueryRow(ctx, `SELECT state, coalesce(merge_role,''), coalesce(peer,'')
		 FROM private_scope_admission_control WHERE scope_key=$1`, slug).Scan(&propio.estado, &propio.rol, &propio.otro)
		hayPropio := err == nil
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		// Todas las fuentes de una vez: es una fila por organización que se fusionó
		// alguna vez, y la cadena se sigue en memoria sin una consulta por eslabón.
		rows, err := tx.Query(ctx, `SELECT scope_key, state, peer FROM private_scope_admission_control
		 WHERE merge_role='source' AND peer IS NOT NULL ORDER BY scope_key`)
		if err != nil {
			return err
		}
		fuentes, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (fuenteDeFusion, error) {
			var f fuenteDeFusion
			err := r.Scan(&f.nombre, &f.estado, &f.destino)
			return f, err
		})
		if err != nil {
			return err
		}
		nombres = seguirAbsorbidos(slug, propio, hayPropio, fuentes)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return nombres, nil
}

// seguirAbsorbidos recorre hacia atrás las fusiones que acabaron en `slug`, en
// orden. Solo sigue los orígenes RETIRADOS: una fusión en curso (closed) todavía
// tiene filas en su origen, y una abortada lo dejó abierto y vivo; sus objetos son
// suyos. Y nada si `slug` no está abierto: cerrado, una fusión en curso lo está
// moviendo; retirado, lo absorbió otro, cuyas filas usan ahora esos objetos. Una
// cadena de más de maxSucesores eslabones no es de verdad (cada nombre se retira
// una sola vez) y tampoco devuelve nada. En la duda no se borra: lo que no sale
// aquí se queda en el almacén. El ancho no se acota: una organización puede
// absorber muchas cuentas personales.
func seguirAbsorbidos(slug string, propio eslabonDeAdmision, hayPropio bool, fuentes []fuenteDeFusion) []string {
	if hayPropio && propio.estado != "open" {
		return nil
	}
	porDestino := map[string][]string{}
	for _, f := range fuentes {
		if f.estado == "retired" && tenancy.ValidSlug(f.nombre) {
			porDestino[f.destino] = append(porDestino[f.destino], f.nombre)
		}
	}
	var out []string
	visto := map[string]bool{slug: true}
	nivel := []string{slug}
	for profundidad := 0; len(nivel) > 0; profundidad++ {
		if profundidad >= maxSucesores {
			return nil
		}
		var siguiente []string
		for _, n := range nivel {
			for _, o := range porDestino[n] {
				if !visto[o] {
					visto[o] = true
					out = append(out, o)
					siguiente = append(siguiente, o)
				}
			}
		}
		nivel = siguiente
	}
	slices.Sort(out)
	return out
}
