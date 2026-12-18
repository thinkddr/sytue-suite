// SPDX-License-Identifier: Apache-2.0
package pg

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// «Lo muerto no bloquea» llega a las migraciones de los servicios por los dos
// envoltorios (almacenamiento privado y entrada privada, que usan Calendar y el
// Hub): la subida en .up.sql y la bajada en .down.sql, y nunca al revés.
//
// VISTO EN ROJO (2026-12-13): sin registrar los dos fragmentos en
// privateStorageFragments, la migración con el marcador fallaba con «unexpanded
// private migration marker».
func TestLaPurgaDeLoMuertoSeExpandeEnLasMigraciones(t *testing.T) {
	input := fstest.MapFS{
		"migrations/0005_muerto.up.sql":   &fstest.MapFile{Data: []byte(privateStorageMergePurgeMarkerV1 + "\nSELECT 1;\n")},
		"migrations/0005_muerto.down.sql": &fstest.MapFile{Data: []byte("SELECT 1;\n" + privateStorageMergePurgeDownMarkerV1 + "\n")},
	}
	for nombre, wrapped := range map[string]fs.FS{"almacenamiento": WithPrivateStorageDDL(input), "entrada": WithPrivateIngressDDL(input)} {
		up, err := fs.ReadFile(wrapped, "migrations/0005_muerto.up.sql")
		if err != nil || !bytes.Contains(up, privateStorageMergePurgeV1) || bytes.Contains(up, []byte("-- sytue:private-")) {
			t.Fatalf("%s: la subida no recibió el SQL compartido: %v", nombre, err)
		}
		down, err := fs.ReadFile(wrapped, "migrations/0005_muerto.down.sql")
		if err != nil || !bytes.Contains(down, privateStorageMergePurgeDownV1) || bytes.Contains(down, privateStorageMergePurgeV1) {
			t.Fatalf("%s: la bajada no recibió su SQL: %v", nombre, err)
		}
	}
	wrapped := WithPrivateStorageDDL(input)
	input["migrations/0006_mal.down.sql"] = &fstest.MapFile{Data: []byte(privateStorageMergePurgeMarkerV1)}
	input["migrations/0007_mal.up.sql"] = &fstest.MapFile{Data: []byte(privateStorageMergePurgeDownMarkerV1)}
	for _, name := range []string{"migrations/0006_mal.down.sql", "migrations/0007_mal.up.sql"} {
		if _, err := fs.ReadFile(wrapped, name); err == nil {
			t.Fatalf("un marcador de lo muerto se aceptó donde no va: %s", name)
		}
	}
}

// Ninguna función ni política de este fragmento puede llevar el prefijo
// `sytue_scope_merge_`. El inventario de la fusión (fusion.go) da por declarada a
// medias —y por tanto ausente— cualquier tabla con una política que nombre una
// función así sin el contrato ligado al ámbito: las lecturas que se ponen en las
// tablas de estado y de captura habrían parado TODA fusión con «sin política».
//
// VISTO EN ROJO (2026-12-13): llamando sytue_scope_merge_purging a la función de la
// purga, como decía el diseño.
func TestLoMuertoNoSeLlamaComoElContratoLigadoAlAmbito(t *testing.T) {
	for nombre, sql := range map[string][]byte{"subida": privateStorageMergePurgeV1, "bajada": privateStorageMergePurgeDownV1} {
		if bytes.Contains(sql, []byte("sytue_scope_merge_")) {
			t.Errorf("la %s nombra sytue_scope_merge_*: el inventario sacaría de la fusión las tablas de estado", nombre)
		}
		if bytes.Contains(sql, []byte("-- sytue:private-")) {
			t.Errorf("la %s lleva un marcador sin expandir", nombre)
		}
	}
}

// Solo se purgan las capturas muertas del ORIGEN: las del destino no se mueven y la
// entrada se queda. Sin nada que purgar no se toca la transacción. Lo que no se pudo
// purgar lo prueba TestLaPurgaSinPermisoNoBorraYBloquea.
//
// VISTO EN ROJO (2026-12-13): con Purgeable cierto para toda fila muerta, la
// entrada del Hub y la copia del destino llegaban a la purga (aquí, a una
// transacción nil: pánico).
func TestSoloSePurganLasCapturasMuertasDelOrigen(t *testing.T) {
	sinNada := ScopeMergeInspection{Dead: []DeadScopeRows{
		{Table: "private_ingress_tasks", Org: "source", Kind: DeadIngress, Reason: BlockScopeBound, Product: "hub", Rows: 3},
		{Table: "bases_private_storage_snapshot", Org: "target", Kind: DeadCapture, Reason: BlockScopeBound, Rows: 1},
	}}
	purged, err := PurgeDeadScopeBound(context.Background(), nil, sinNada, "origen", "destino")
	if err != nil || purged != nil {
		t.Fatalf("sin capturas muertas del origen se purgó algo: %v %v", purged, err)
	}
	if _, err := PurgeDeadScopeBound(context.Background(), nil, sinNada, "origen", "origen"); err == nil {
		t.Fatal("una fusión de una organización consigo misma se aceptó")
	}
	conCopias := sinNada
	conCopias.Dead = append(conCopias.Dead, DeadScopeRows{Table: "notes_private_storage_snapshot", Org: "source", Kind: DeadCapture, Reason: BlockCapture, Rows: 2, Subjects: []string{"ana"}})
	pending := conCopias.pendingPurge()
	if len(pending) != 1 || pending[0].Table != "notes_private_storage_snapshot" {
		t.Fatalf("pendiente de purgar: %+v", pending)
	}
}

// txDeLaPurga es una transacción de mentira para PurgeDeadScopeBound: contesta a la
// lectura de los cinco ajustes y a sytue_merge_purging con `permitida`, apunta cada
// Exec y falla la prueba si alguien llega a la purga.
type txDeLaPurga struct {
	pgx.Tx
	t         *testing.T
	permitida bool
	previos   [5]string
	execs     [][]any
	purgo     bool
}

type filaDeLaPurga struct{ scan func(dest ...any) error }

func (f filaDeLaPurga) Scan(dest ...any) error { return f.scan(dest...) }

func (tx *txDeLaPurga) QueryRow(_ context.Context, sql string, _ ...any) pgx.Row {
	switch {
	case strings.Contains(sql, "sytue_merge_purging"):
		return filaDeLaPurga{func(dest ...any) error { *dest[0].(*bool) = tx.permitida; return nil }}
	case strings.Contains(sql, "current_setting('app.merge_purge'"):
		return filaDeLaPurga{func(dest ...any) error {
			for i := range dest {
				*dest[i].(*string) = tx.previos[i]
			}
			return nil
		}}
	}
	tx.t.Fatalf("consulta inesperada: %s", sql)
	return nil
}

func (tx *txDeLaPurga) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	tx.execs = append(tx.execs, args)
	return pgconn.CommandTag{}, nil
}

func (tx *txDeLaPurga) Query(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
	tx.purgo = true
	return nil, errors.New("la purga no debía llegar a la base: " + sql)
}

// Si la base dice que no se puede purgar (la admisión del origen no está cerrada
// por esta fusión), no se borra nada: lo muerto vuelve a bloquear con su motivo de
// siempre, y los cinco ajustes de la transacción se quedan como estaban.
//
// VISTO EN ROJO (2026-12-13): invirtiendo a mano la comprobación de `allowed` en
// PurgeDeadScopeBound, la purga llegaba a la base sin permiso.
func TestLaPurgaSinPermisoNoBorraYBloquea(t *testing.T) {
	inspection := ScopeMergeInspection{Dead: []DeadScopeRows{
		{Table: "notes_private_storage_snapshot", Org: "source", Kind: DeadCapture, Reason: BlockCapture, Rows: 2, Subjects: []string{"ana"}},
		{Table: "private_ingress_tasks", Org: "source", Kind: DeadIngress, Reason: BlockScopeBound, Product: "hub", Rows: 3},
	}}
	tx := &txDeLaPurga{t: t, previos: [5]string{"on", "", "off", "origen", "destino"}}
	purged, err := PurgeDeadScopeBound(context.Background(), tx, inspection, "origen", "destino")
	if tx.purgo || purged != nil {
		t.Fatalf("se purgó sin permiso: %+v", purged)
	}
	var bound *ScopeBoundError
	if !errors.As(err, &bound) || !errors.Is(err, ErrScopeBoundMerge) || len(bound.Blockers) != 1 {
		t.Fatalf("sin permiso tenía que bloquear con lo que no se pudo borrar: %v", err)
	}
	if b := bound.Blockers[0]; b.Table != "notes_private_storage_snapshot" || b.Reason != BlockCapture || b.Org != "source" || b.Rows != 2 || len(b.Subjects) != 1 {
		t.Fatalf("el bloqueo perdió su motivo o sus filas: %+v", b)
	}
	if len(tx.execs) < 2 {
		t.Fatalf("no se pusieron ni se restauraron los ajustes: %v", tx.execs)
	}
	ultimo := tx.execs[len(tx.execs)-1]
	if len(ultimo) != 5 {
		t.Fatalf("la restauración no lleva los cinco ajustes: %v", ultimo)
	}
	for i, v := range ultimo {
		if v != tx.previos[i] {
			t.Fatalf("el ajuste %d se quedó en %v, estaba en %q", i, v, tx.previos[i])
		}
	}
}

// El informe de fusión decide lo muerto por grupo (organización, persona, época,
// producto) y no fila a fila: sytue_merge_row_dead es SQL dinámico y su respuesta
// solo depende de eso. Sin regla no se llama. Y lo atado (filasAtadasSQL) solo se
// mira cuando el destino está entre las organizaciones recorridas y se sabe la
// tabla de estado.
//
// VISTO EN ROJO (2026-12-13): con la llamada dentro de la consulta de la tabla, como
// estaba (una por fila), y mirando lo atado también en el recorrido del origen.
func TestLoMuertoSeDecidePorGrupoYNoPorFila(t *testing.T) {
	orgs := mergeOrgs{source: "origen", target: "destino"}
	cols := columnasDeFilas{owner: true, product: true, epoch: true}
	const tabla = `"private_ingress_bodies"`
	rule := &deadRule{kind: DeadIngress, state: "hub_private_storage_states"}

	sql, args := filasLigadasSQL(tabla, cols, orgs, []string{"origen", "destino"}, "", rule)
	if strings.Count(sql, "sytue_merge_row_dead(") != 1 {
		t.Fatalf("la función de lo muerto no sale una sola vez: %s", sql)
	}
	_, escaneo, ok := strings.Cut(sql, "FROM "+tabla)
	escaneo, _, ok2 := strings.Cut(escaneo, ") g")
	if !ok || !ok2 {
		t.Fatalf("la consulta no recorre la tabla en un grupo propio: %s", sql)
	}
	if strings.Contains(escaneo, "sytue_merge_row_dead") || !strings.Contains(escaneo, "GROUP BY 1,2,3,4,5") {
		t.Fatalf("la tabla no se agrupa antes de decidir lo muerto: %s", escaneo)
	}
	if !strings.Contains(sql, "sytue_merge_row_dead($2::text::regclass,g.tenant,g.who,g.epoch,g.rawprod)") {
		t.Fatalf("lo muerto no se decide sobre el grupo: %s", sql)
	}
	if !strings.Contains(sql, `"hub_private_storage_states" d`) || len(args) != 4 || args[2] != "destino" || args[3] != "origen" {
		t.Fatalf("en las dos organizaciones se mira lo atado del destino: %v %s", args, sql)
	}

	sql, args = filasLigadasSQL(tabla, cols, orgs, []string{"origen"}, "", rule)
	if strings.Contains(sql, "hub_private_storage_states") || len(args) != 2 {
		t.Fatalf("solo en el origen no hay nada atado que mirar: %v %s", args, sql)
	}
	sql, args = filasLigadasSQL(tabla, cols, orgs, []string{"origen", "destino"}, "", nil)
	if strings.Contains(sql, "sytue_merge_row_dead") || len(args) != 1 {
		t.Fatalf("sin regla no hay nada muerto: %v %s", args, sql)
	}
	sql, _ = filasLigadasSQL(tabla, columnasDeFilas{subject: true, epoch: true}, orgs, []string{"origen", "destino"}, "", rule)
	if strings.Contains(sql, "sytue_merge_row_dead") {
		t.Fatalf("sin owner_sub no se puede decidir lo muerto: %s", sql)
	}
}

// filasDeRetenciones son las filas de `SELECT subject FROM legal_holds` en la
// transacción de mentira: nil es una retención sobre toda la organización.
type filasDeRetenciones struct {
	pgx.Rows
	subjects []*string
	i        int
}

func (r *filasDeRetenciones) Next() bool { r.i++; return r.i <= len(r.subjects) }
func (r *filasDeRetenciones) Scan(dest ...any) error {
	*dest[0].(**string) = r.subjects[r.i-1]
	return nil
}
func (r *filasDeRetenciones) Err() error { return nil }
func (r *filasDeRetenciones) Close()     {}

// txConRetenciones es txDeLaPurga con `legal_holds`: contesta a su existencia, al
// app.tenant de antes y a la lectura de las retenciones; cualquier otra consulta es
// la purga, y la apunta.
type txConRetenciones struct {
	*txDeLaPurga
	retenciones []*string
}

func (tx *txConRetenciones) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	switch {
	case strings.Contains(sql, "to_regclass('legal_holds')"):
		return filaDeLaPurga{func(dest ...any) error { *dest[0].(*bool) = true; return nil }}
	case strings.Contains(sql, "current_setting('app.tenant'"):
		return filaDeLaPurga{func(dest ...any) error { *dest[0].(*string) = ""; return nil }}
	}
	return tx.txDeLaPurga.QueryRow(ctx, sql, args...)
}

func (tx *txConRetenciones) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if strings.Contains(sql, "FROM legal_holds") {
		return &filasDeRetenciones{subjects: tx.retenciones}, nil
	}
	return tx.txDeLaPurga.Query(ctx, sql, args...)
}

// Con la purga permitida, una retención legal sobre una persona con capturas
// muertas en el origen (o sobre toda la organización) para la purga: no se borra
// nada y bloquea con BlockLegalHold, solo con quien está retenido. Sin retenciones
// sobre nadie de lo pendiente, la purga sigue.
//
// VISTO EN ROJO (2026-12-13): sin la comprobación de retenidasDe en
// PurgeDeadScopeBound, la purga llegaba a la base con «ana» retenida.
func TestLaPurgaDeLaFusionNoBorraLoRetenido(t *testing.T) {
	inspection := ScopeMergeInspection{Dead: []DeadScopeRows{
		{Table: "notes_private_storage_snapshot", Org: "source", Kind: DeadCapture, Reason: BlockCapture, Rows: 3, Subjects: []string{"ana", "bea"}},
		{Table: "drive_private_storage_snapshot", Org: "source", Kind: DeadCapture, Reason: BlockCapture, Rows: 1, Subjects: []string{"bea"}},
	}}
	ana, otra := "ana", "carmen"
	tx := &txConRetenciones{txDeLaPurga: &txDeLaPurga{t: t, permitida: true}, retenciones: []*string{&ana}}
	purged, err := PurgeDeadScopeBound(context.Background(), tx, inspection, "origen", "destino")
	if tx.purgo || purged != nil {
		t.Fatalf("se purgó lo retenido: %+v", purged)
	}
	var bound *ScopeBoundError
	if !errors.As(err, &bound) || len(bound.Blockers) != 1 {
		t.Fatalf("lo retenido tenía que bloquear: %v", err)
	}
	if b := bound.Blockers[0]; b.Reason != BlockLegalHold || b.Table != "notes_private_storage_snapshot" || len(b.Subjects) != 1 || b.Subjects[0] != "ana" {
		t.Fatalf("el bloqueo no dice a quién retiene: %+v", b)
	}

	tx = &txConRetenciones{txDeLaPurga: &txDeLaPurga{t: t, permitida: true}, retenciones: []*string{nil}}
	if _, err := PurgeDeadScopeBound(context.Background(), tx, inspection, "origen", "destino"); !errors.As(err, &bound) || len(bound.Blockers) != 2 || tx.purgo {
		t.Fatalf("una retención de toda la organización tenía que bloquearlo todo: %v", err)
	}

	tx = &txConRetenciones{txDeLaPurga: &txDeLaPurga{t: t, permitida: true}, retenciones: []*string{&otra}}
	if _, err := PurgeDeadScopeBound(context.Background(), tx, inspection, "origen", "destino"); !tx.purgo {
		t.Fatalf("una retención sobre otra persona paró la purga: %v", err)
	}
}

// En la inspección, una captura muerta del ORIGEN de una persona retenida bloquea
// como BlockLegalHold; la del destino y la entrada muerta no se purgan, así que
// siguen muertas aunque estén retenidas. Y en una fuente del origen fuera de
// `legacy`, Held dice a quién la retención le impediría desbloquear soltando.
//
// VISTO EN ROJO (2026-12-13): con mergeOrgs.retenida sin mirar las retenciones, la
// captura muerta de «ana» salía muerta (la purga la habría borrado); sin
// marcarRetenidas, Held quedaba vacío.
func TestLoMuertoRetenidoBloqueaEnLaInspeccion(t *testing.T) {
	orgs := mergeOrgs{source: "origen", target: "destino", holds: LegalHolds{Subjects: map[string]bool{"ana": true}}}
	captura := &deadRule{kind: DeadCapture}
	entrada := &deadRule{kind: DeadIngress}
	casos := []struct {
		nombre, tenant, who string
		rule                *deadRule
		motivo              string
		muerto              bool
	}{
		{"captura del origen retenida", "origen", "ana", captura, BlockLegalHold, false},
		{"captura del origen sin retención", "origen", "bea", captura, "", true},
		{"captura del destino retenida", "destino", "ana", captura, "", true},
		{"entrada del origen retenida", "origen", "ana", entrada, "", true},
	}
	for _, c := range casos {
		motivo, muerto := motivoDelGrupo(BlockCapture, true, false, orgs.retenida(c.tenant, c.who, c.rule))
		if motivo != c.motivo || muerto != c.muerto {
			t.Errorf("%s: %q muerto=%v; quiero %q muerto=%v", c.nombre, motivo, muerto, c.motivo, c.muerto)
		}
	}
	if motivo, muerto := motivoDelGrupo(BlockCapture, false, false, false); motivo != BlockCapture || muerto {
		t.Errorf("lo vivo dejó de bloquear con su motivo: %q %v", motivo, muerto)
	}
	if motivo, _ := motivoDelGrupo(BlockCapture, true, true, true); motivo != BlockSharedState {
		t.Errorf("lo atado al destino dejó de bloquear como estado en las dos: %q", motivo)
	}

	found := []ScopeBoundBlocker{
		{Table: "notes_private_storage_states", Org: "source", Reason: BlockState, Subjects: []string{"ana", "bea"}},
		{Table: "notes_private_storage_states", Org: "target", Reason: BlockState, Subjects: []string{"ana"}},
	}
	orgs.marcarRetenidas(found)
	if len(found[0].Held) != 1 || found[0].Held[0] != "ana" || len(found[1].Held) != 0 {
		t.Fatalf("Held: origen %v, destino %v", found[0].Held, found[1].Held)
	}
}

// La purga de un tenant entero se para con cualquier retención activa, también con
// la de una sola persona, y dice cuántas hay; sin ninguna, sigue. Lee con
// ActiveLegalHolds, como la fusión y la supresión.
//
// VISTO EN ROJO (2026-12-13): parando solo con la retención de la organización
// (holds.Tenant en vez de Any), la de «ana» sola dejaba purgar el tenant; y sin
// contar las filas, el motivo decía «0 retenciones legales activas».
func TestLaPurgaDelTenantSeParaConCualquierRetencion(t *testing.T) {
	ana, bea := "ana", "bea"
	for _, c := range []struct {
		retenciones []*string
		motivo      string
	}{
		{[]*string{&ana}, "1 retenciones legales activas"},
		{[]*string{&ana, nil, &bea}, "3 retenciones legales activas"},
		{nil, ""},
	} {
		tx := &txConRetenciones{txDeLaPurga: &txDeLaPurga{t: t}, retenciones: c.retenciones}
		err := comprobarRetencionLegal(context.Background(), tx, "acme")
		var ret *PurgaRetenidaError
		switch {
		case c.motivo == "" && err != nil:
			t.Errorf("sin retenciones la purga se paró: %v", err)
		case c.motivo != "" && (!errors.As(err, &ret) || ret.Motivo != c.motivo):
			t.Errorf("con %d retenciones: %v; quiero %q", len(c.retenciones), err, c.motivo)
		}
	}
}
