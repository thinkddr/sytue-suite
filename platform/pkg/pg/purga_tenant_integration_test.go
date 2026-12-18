// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package pg_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
)

// El esquema reproduce, en pequeño, todo lo que una purga se encuentra en la
// suite. El orden alfabético —el del catálogo— está elegido para que salgan mal
// a la primera: el padre va antes que su hija sin cascada, y la cola que llena un
// disparador al borrar va antes que la tabla que la llena.
const purgaFixtureDDL = `
-- sytue:scope-bound-merge-v1
-- sytue:tenant-purge-v1
CREATE TABLE a_padre (tenant text NOT NULL, id int, PRIMARY KEY (tenant, id));
CREATE TABLE b_hija (tenant text NOT NULL, id int, padre int,
    FOREIGN KEY (tenant, padre) REFERENCES a_padre (tenant, id));
CREATE TABLE a_cola (tenant text NOT NULL, que text);
CREATE TABLE d_origen (tenant text NOT NULL, id int);
CREATE FUNCTION d_origen_encolar() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN INSERT INTO a_cola (tenant, que) VALUES (OLD.tenant, 'borrado'); RETURN OLD; END $$;
CREATE TRIGGER d_origen_encolar AFTER DELETE ON d_origen FOR EACH ROW EXECUTE FUNCTION d_origen_encolar();
CREATE TABLE c_inmutable (tenant text NOT NULL, asiento int);
CREATE FUNCTION c_inmutable_guardia() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'asiento inmutable'; END $$;
CREATE TRIGGER c_inmutable_guardia BEFORE DELETE ON c_inmutable FOR EACH ROW EXECUTE FUNCTION c_inmutable_guardia();
CREATE TABLE e_ligada (tenant text NOT NULL, clave text);
CREATE TABLE legal_holds (tenant text NOT NULL, subject text, released_at timestamptz);
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['a_padre','b_hija','a_cola','d_origen','c_inmutable','e_ligada','legal_holds'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
    EXECUTE format('CREATE POLICY %I ON %I USING (tenant = current_setting(''app.tenant'', true)) WITH CHECK (tenant = current_setting(''app.tenant'', true))', t || '_aislamiento', t);
    IF t <> 'e_ligada' THEN
      EXECUTE format('CREATE POLICY %I ON %I USING (current_setting(''app.merge'', true) = ''on'') WITH CHECK (current_setting(''app.merge'', true) = ''on'')', t || '_platform_merge', t);
    END IF;
  END LOOP;
END $$;
SELECT sytue_scope_merge_register('e_ligada'::regclass);
-- Como Sytue Integrations: el slug en org_id, sin política de fusión.
CREATE TABLE f_por_org (org_id text NOT NULL, dato text);
ALTER TABLE f_por_org ENABLE ROW LEVEL SECURITY;
ALTER TABLE f_por_org FORCE ROW LEVEL SECURITY;
CREATE POLICY f_por_org_aislamiento ON f_por_org
    USING (org_id = current_setting('app.tenant', true)) WITH CHECK (org_id = current_setting('app.tenant', true));
`

func purgaHarness(t *testing.T, gancho string) (*pgtest.Harness, *pg.Pool) {
	t.Helper()
	fsys := pg.WithTenantPurgeDDL(pg.WithScopeBoundMergeDDL(fstest.MapFS{
		"migrations/0001_fixture.up.sql": {Data: []byte(purgaFixtureDDL + gancho)},
	}))
	h := pgtest.New(t, fsys, "migrations")
	admin := h.PoolSinRLS(t)
	for _, slug := range []string{"p-se-va", "se-queda"} {
		sembrarPurga(t, admin, slug)
	}
	return h, admin
}

func sembrarPurga(t *testing.T, admin *pg.Pool, slug string) {
	t.Helper()
	ctx := context.Background()
	for _, q := range []string{
		`INSERT INTO a_padre VALUES ($1, 1), ($1, 2)`,
		`INSERT INTO b_hija VALUES ($1, 1, 1)`,
		`INSERT INTO d_origen VALUES ($1, 1), ($1, 2)`,
		`INSERT INTO c_inmutable VALUES ($1, 7)`,
		`INSERT INTO e_ligada VALUES ($1, 'k')`,
		`INSERT INTO f_por_org VALUES ($1, 'x')`,
	} {
		if _, err := admin.Exec(ctx, q, slug); err != nil {
			t.Fatalf("sembrar %q: %v", q, err)
		}
	}
}

func filasDe(t *testing.T, admin *pg.Pool, tabla, slug string) int {
	t.Helper()
	columna := "tenant"
	if tabla == "f_por_org" {
		columna = "org_id"
	}
	var n int
	if err := admin.QueryRow(context.Background(), `SELECT count(*) FROM `+pgx.Identifier{tabla}.Sanitize()+` WHERE `+columna+` = $1`, slug).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPurgarTenantBorraTodoMenosLoQueGuardaUnGuardian(t *testing.T) {
	h, admin := purgaHarness(t, "")
	ctx := context.Background()

	res, err := pg.PurgarTenant(ctx, h.Pool, "p-se-va")
	if err != nil {
		t.Fatal(err)
	}
	// La FK sin cascada, la cola rellenada por un disparador y la tabla de ámbito
	// ligado: las tres se vacían aunque el catálogo las dé en mal orden.
	for _, tabla := range []string{"a_padre", "b_hija", "a_cola", "d_origen", "e_ligada", "f_por_org"} {
		if n := filasDe(t, admin, tabla, "p-se-va"); n != 0 {
			t.Errorf("%s: quedan %d filas del tenant purgado", tabla, n)
		}
	}
	// El guardián no se salta: su tabla queda entera y se informa con el motivo.
	if len(res.Retenidas) != 1 || res.Retenidas[0].Tabla != "c_inmutable" || res.Retenidas[0].Filas != 1 ||
		!strings.Contains(res.Retenidas[0].Motivo, "asiento inmutable") {
		t.Fatalf("retenidas = %+v; quiero solo c_inmutable con su motivo", res.Retenidas)
	}
	if res.Completa() || res.ObjetosEncolados {
		t.Fatal("con algo retenido no se puede ordenar el borrado de objetos")
	}
	// Lo de la otra organización, intacto.
	for tabla, quiero := range map[string]int{"a_padre": 2, "b_hija": 1, "d_origen": 2, "c_inmutable": 1, "e_ligada": 1, "a_cola": 0, "f_por_org": 1} {
		if n := filasDe(t, admin, tabla, "se-queda"); n != quiero {
			t.Errorf("%s de otra organización: %d filas, quiero %d", tabla, n, quiero)
		}
	}
	// Idempotente: repetirla no borra nada más y vuelve a decir lo mismo.
	otra, err := pg.PurgarTenant(ctx, h.Pool, "p-se-va")
	if err != nil || otra.Total != 0 || len(otra.Retenidas) != 1 {
		t.Fatalf("repetir: %+v, %v", otra, err)
	}
}

func TestPurgarTenantCompletaEncolaLosObjetos(t *testing.T) {
	h, admin := purgaHarness(t, "")
	ctx := context.Background()
	// Sin el asiento inmutable la base se puede vaciar entera.
	if _, err := admin.Exec(ctx, `ALTER TABLE c_inmutable DISABLE TRIGGER c_inmutable_guardia`); err != nil {
		t.Fatal(err)
	}
	res, err := pg.PurgarTenant(ctx, h.Pool, "p-se-va")
	if err != nil || !res.Completa() || !res.ObjetosEncolados {
		t.Fatalf("purga completa: %+v, %v", res, err)
	}
	estado, err := pg.ConsultarPurgaDeObjetos(ctx, h.Pool, "p-se-va")
	if err != nil || !estado.Pendiente || estado.Hecho() {
		t.Fatalf("recién encolada: %+v, %v", estado, err)
	}
	reclamadas, err := pg.ReclamarPurgasDeObjetos(ctx, h.Pool, 10, time.Minute)
	if err != nil || len(reclamadas) != 1 || reclamadas[0].Slug != "p-se-va" {
		t.Fatalf("reclamar: %+v, %v", reclamadas, err)
	}
	// Otra réplica que pregunta a la vez no se la lleva: el intento es reciente.
	if otra, err := pg.ReclamarPurgasDeObjetos(ctx, h.Pool, 10, time.Minute); err != nil || len(otra) != 0 {
		t.Fatalf("doble reclamo: %+v, %v", otra, err)
	}
	// Si Sytue ID reabre la orden mientras se barre (borró filas nuevas), marcar
	// con la generación vieja no la cierra.
	sembrarPurga(t, admin, "p-se-va")
	if _, err := admin.Exec(ctx, `UPDATE c_inmutable SET asiento = 8`); err != nil {
		t.Fatal(err)
	}
	if res, err := pg.PurgarTenant(ctx, h.Pool, "p-se-va"); err != nil || !res.Completa() || res.Total == 0 {
		t.Fatalf("segunda purga: %+v, %v", res, err)
	}
	if err := pg.MarcarObjetosPurgados(ctx, h.Pool, reclamadas[0]); err != nil {
		t.Fatal(err)
	}
	if estado, _ := pg.ConsultarPurgaDeObjetos(ctx, h.Pool, "p-se-va"); estado.Hecho() {
		t.Fatal("una generación vieja cerró la orden reabierta")
	}
	if _, err := admin.Exec(ctx, `UPDATE platform_tenant_purges SET last_attempt_at = now() - interval '1 hour'`); err != nil {
		t.Fatal(err)
	}
	nuevas, err := pg.ReclamarPurgasDeObjetos(ctx, h.Pool, 10, time.Minute)
	if err != nil || len(nuevas) != 1 {
		t.Fatalf("reclamar la reabierta: %+v, %v", nuevas, err)
	}
	if err := pg.AnotarFalloPurgaDeObjetos(ctx, h.Pool, "p-se-va", errors.New(strings.Repeat("é", 400))); err != nil {
		t.Fatal(err)
	}
	if err := pg.MarcarObjetosPurgados(ctx, h.Pool, nuevas[0]); err != nil {
		t.Fatal(err)
	}
	estado, err = pg.ConsultarPurgaDeObjetos(ctx, h.Pool, "p-se-va")
	if err != nil || !estado.Hecho() || estado.UltimoErr != "" {
		t.Fatalf("cerrada: %+v, %v", estado, err)
	}
	// Una base sin cola no espera a nadie.
	sinCola := pgtest.New(t, fstest.MapFS{"migrations/0001_x.up.sql": {Data: []byte(`CREATE TABLE x (tenant text)`)}}, "migrations")
	if e, err := pg.ConsultarPurgaDeObjetos(ctx, sinCola.Pool, "p-se-va"); err != nil || !e.SinCola || !e.Hecho() {
		t.Fatalf("sin cola: %+v, %v", e, err)
	}
}

func TestPurgarTenantRespetaLaRetencionLegalYElGancho(t *testing.T) {
	gancho := `
CREATE FUNCTION platform_tenant_purge_prepare(t text) RETURNS text LANGUAGE plpgsql AS $$
BEGIN
  IF t = 'p-retenido' THEN
    RAISE EXCEPTION 'quedan facturas en plazo legal' USING ERRCODE = 'PTP01';
  END IF;
  RETURN 'preparado ' || t;
END $$;`
	h, admin := purgaHarness(t, gancho)
	ctx := context.Background()

	if _, err := admin.Exec(ctx, `INSERT INTO legal_holds VALUES ('p-se-va', NULL, NULL)`); err != nil {
		t.Fatal(err)
	}
	_, err := pg.PurgarTenant(ctx, h.Pool, "p-se-va")
	var ret *pg.PurgaRetenidaError
	if !errors.Is(err, pg.ErrPurgaRetenida) || !errors.As(err, &ret) || !strings.Contains(ret.Motivo, "retenciones legales") {
		t.Fatalf("con retención legal activa: %v", err)
	}
	if n := filasDe(t, admin, "a_padre", "p-se-va"); n != 2 {
		t.Fatalf("una retención legal no deja borrar nada: quedan %d", n)
	}
	// Liberada, sigue; el gancho habla.
	if _, err := admin.Exec(ctx, `UPDATE legal_holds SET released_at = now()`); err != nil {
		t.Fatal(err)
	}
	res, err := pg.PurgarTenant(ctx, h.Pool, "p-se-va")
	if err != nil || res.Preparado != "preparado p-se-va" {
		t.Fatalf("tras liberar: %+v, %v", res, err)
	}
	sembrarPurga(t, admin, "p-retenido")
	if _, err := pg.PurgarTenant(ctx, h.Pool, "p-retenido"); !errors.Is(err, pg.ErrPurgaRetenida) || !strings.Contains(err.Error(), "plazo legal") {
		t.Fatalf("el gancho retiene: %v", err)
	}
	if n := filasDe(t, admin, "a_padre", "p-retenido"); n != 2 {
		t.Fatal("el gancho retuvo y aun así se borró")
	}
	if _, err := pg.PurgarTenant(ctx, h.Pool, "NO-VALE"); err == nil {
		t.Fatal("un slug inválido no se purga")
	}
}

// Una RESTRICTIVE que esconde filas con `app.merge='on'` se las esconde también al
// DELETE y al count(*) de la purga: la tabla daría 0 filas y la purga se daría por
// completa con filas dentro, y se mandaría borrar sus objetos. Con el juicio de la
// fusión, la tabla no se toca y sale retenida con el nombre de la política; el resto
// de la base se purga igual.
func TestPurgarTenantNoSeDaPorCompletaConUnaRestrictivaQueEscondeFilas(t *testing.T) {
	h, admin := purgaHarness(t, `
CREATE TABLE g_restringida (tenant text NOT NULL, consumidor text NOT NULL DEFAULT '');
ALTER TABLE g_restringida ENABLE ROW LEVEL SECURITY;
ALTER TABLE g_restringida FORCE ROW LEVEL SECURITY;
CREATE POLICY g_restringida_aislamiento ON g_restringida
    USING (tenant = current_setting('app.tenant', true)) WITH CHECK (tenant = current_setting('app.tenant', true));
CREATE POLICY g_restringida_platform_merge ON g_restringida
    USING (current_setting('app.merge', true) = 'on') WITH CHECK (current_setting('app.merge', true) = 'on');
CREATE POLICY g_restringida_contrato ON g_restringida AS RESTRICTIVE
    USING (consumidor = '' OR current_setting('app.contrato', true) = '1')
    WITH CHECK (consumidor = '' OR current_setting('app.contrato', true) = '1');`)
	ctx := context.Background()
	// Sin el asiento inmutable, lo único que puede retener la purga es la política.
	if _, err := admin.Exec(ctx, `ALTER TABLE c_inmutable DISABLE TRIGGER c_inmutable_guardia`); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `INSERT INTO g_restringida VALUES ('p-se-va', 'mail'), ('p-se-va', '')`); err != nil {
		t.Fatal(err)
	}

	res, err := pg.PurgarTenant(ctx, h.Pool, "p-se-va")
	if err != nil {
		t.Fatal(err)
	}
	if res.Completa() || res.ObjetosEncolados {
		t.Fatalf("con una política que esconde filas, la purga no se da por completa: %+v", res)
	}
	if len(res.Retenidas) != 1 || res.Retenidas[0].Tabla != "g_restringida" || !strings.Contains(res.Retenidas[0].Motivo, "g_restringida_contrato") {
		t.Fatalf("retenidas = %+v; quiero g_restringida con el nombre de su política", res.Retenidas)
	}
	// Ni la fila que la política deja ver se borra: la tabla se queda entera.
	if n := filasDe(t, admin, "g_restringida", "p-se-va"); n != 2 {
		t.Fatalf("g_restringida: quedan %d filas, quiero las 2", n)
	}
	// El resto de la base, purgado.
	for _, tabla := range []string{"a_padre", "b_hija", "c_inmutable", "e_ligada", "f_por_org"} {
		if n := filasDe(t, admin, tabla, "p-se-va"); n != 0 {
			t.Errorf("%s: quedan %d filas del tenant purgado", tabla, n)
		}
	}
}

// Una tabla ligada al ámbito que solo ve su dueño, como las de autoridad,
// publicaciones o recursos de Rooms (matrix_storage_device_fences y compañía): el
// DELETE de la purga, con la fusión apagada y `app.tenant`, no ve sus filas, y antes
// el recuento tampoco: la purga se daba por completa con ellas dentro y mandaba
// borrar los objetos. Contada como la lee el ensayo de la fusión, sale retenida con
// sus filas y su motivo, y sin orden de objetos. Una organización que nunca la usó
// no se queda retenida por ella.
//
// Sin VISTO EN ROJO: necesita PostgreSQL, que no había donde se escribió (la parte
// de unidad, TestLaPurgaCuentaUnaLigadaComoElEnsayoDeLaFusion, sí se vio en rojo).
func TestPurgarTenantRetieneLaLigadaQueSoloVeSuDueno(t *testing.T) {
	h, admin := purgaHarness(t, `
CREATE TABLE h_del_dueno (tenant text NOT NULL, subject text NOT NULL, prueba text);
ALTER TABLE h_del_dueno ENABLE ROW LEVEL SECURITY;
ALTER TABLE h_del_dueno FORCE ROW LEVEL SECURITY;
CREATE POLICY h_del_dueno_owner ON h_del_dueno
    USING (tenant = current_setting('app.tenant', true) AND subject = current_setting('app.matrix_authority_owner', true))
    WITH CHECK (tenant = current_setting('app.tenant', true) AND subject = current_setting('app.matrix_authority_owner', true));
CREATE FUNCTION h_del_dueno_guardia() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'storage device fence is retained' USING ERRCODE = '55000'; END $$;
CREATE TRIGGER h_del_dueno_guardia BEFORE DELETE ON h_del_dueno FOR EACH ROW EXECUTE FUNCTION h_del_dueno_guardia();
SELECT sytue_scope_merge_register('h_del_dueno'::regclass);`)
	ctx := context.Background()
	// Sin el asiento inmutable, lo único que puede retener la purga es la ligada.
	if _, err := admin.Exec(ctx, `ALTER TABLE c_inmutable DISABLE TRIGGER c_inmutable_guardia`); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `INSERT INTO h_del_dueno VALUES ('p-se-va', 'ana', 'a'), ('p-se-va', 'bea', 'b'), ('se-queda', 'eva', 'c')`); err != nil {
		t.Fatal(err)
	}
	sembrarPurga(t, admin, "sin-nada")

	res, err := pg.PurgarTenant(ctx, h.Pool, "p-se-va")
	if err != nil {
		t.Fatal(err)
	}
	if res.Completa() || res.ObjetosEncolados {
		t.Fatalf("con filas que la purga no alcanza, no se da por completa: %+v", res)
	}
	if len(res.Retenidas) != 1 || res.Retenidas[0].Tabla != "h_del_dueno" || res.Retenidas[0].Filas != 2 ||
		!strings.Contains(res.Retenidas[0].Motivo, "dueño") {
		t.Fatalf("retenidas = %+v; quiero h_del_dueno con sus 2 filas y el motivo", res.Retenidas)
	}
	if n := filasDe(t, admin, "h_del_dueno", "p-se-va"); n != 2 {
		t.Fatalf("h_del_dueno: quedan %d filas, quiero las 2", n)
	}
	// El resto de la base, purgado; la entrada de las demás, intacta.
	for _, tabla := range []string{"a_padre", "b_hija", "c_inmutable", "e_ligada", "f_por_org"} {
		if n := filasDe(t, admin, tabla, "p-se-va"); n != 0 {
			t.Errorf("%s: quedan %d filas del tenant purgado", tabla, n)
		}
	}
	if n := filasDe(t, admin, "h_del_dueno", "se-queda"); n != 1 {
		t.Fatalf("h_del_dueno de otra organización: %d filas, quiero 1", n)
	}

	// Sin filas suyas en la ligada, la purga termina y encola los objetos.
	limpia, err := pg.PurgarTenant(ctx, h.Pool, "sin-nada")
	if err != nil || !limpia.Completa() || !limpia.ObjetosEncolados {
		t.Fatalf("sin filas en la ligada: %+v, %v", limpia, err)
	}
}

// La orden de borrar objetos lleva también el prefijo de cada nombre que el tenant
// absorbió por una fusión terminada, y de los que esos absorbieron antes: una
// fusión mueve las filas y no los objetos. No lleva el de una fusión en curso ni el
// de una abortada (sus organizaciones siguen vivas), ni el de lo que absorbió otra
// organización. Y una orden ya cumplida que la purga no reabre no gana claves.
//
// Sin VISTO EN ROJO: necesita PostgreSQL, que no había donde se escribió.
func TestPurgarTenantBarreLosPrefijosDeLoQueAbsorbio(t *testing.T) {
	fsys := pg.WithScopeAdmissionDDL(pg.WithTenantPurgeDDL(pg.WithScopeBoundMergeDDL(fstest.MapFS{
		"migrations/0001_fixture.up.sql":   {Data: []byte(purgaFixtureDDL)},
		"migrations/0002_admission.up.sql": {Data: []byte("-- sytue:scope-admission-v1\n")},
	})))
	h := pgtest.New(t, fsys, "migrations")
	admin := h.PoolSinRLS(t)
	ctx := context.Background()
	sembrarPurga(t, admin, "p-se-va")
	if _, err := admin.Exec(ctx, `ALTER TABLE c_inmutable DISABLE TRIGGER c_inmutable_guardia`); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `
		INSERT INTO private_scope_admission_control (scope_key, state, generation, merge_id, merge_role, peer, transition_xid)
		SELECT k, e, 1, gen_random_uuid(), r, p, pg_current_xact_id() FROM (VALUES
		    ('p-se-va',   'open',    'target', 'viejo'),
		    ('viejo',     'retired', 'source', 'p-se-va'),
		    ('mas-viejo', 'retired', 'source', 'viejo'),
		    ('en-curso',  'closed',  'source', 'p-se-va'),
		    ('abortado',  'open',    'source', 'p-se-va'),
		    ('ajeno',     'retired', 'source', 'se-queda')
		) AS v(k, e, r, p)`); err != nil {
		t.Fatal(err)
	}

	res, err := pg.PurgarTenant(ctx, h.Pool, "p-se-va")
	if err != nil || !res.Completa() || !res.ObjetosEncolados {
		t.Fatalf("purga completa: %+v, %v", res, err)
	}
	quiero := []string{"mas-viejo", "viejo"}
	if strings.Join(res.Absorbidos, ",") != strings.Join(quiero, ",") {
		t.Fatalf("absorbidos = %v; quiero %v", res.Absorbidos, quiero)
	}
	reclamadas, err := pg.ReclamarPurgasDeObjetos(ctx, h.Pool, 10, time.Minute)
	if err != nil || len(reclamadas) != 1 {
		t.Fatalf("reclamar: %+v, %v", reclamadas, err)
	}
	if got := strings.Join(reclamadas[0].Claves, ","); got != "tenants/mas-viejo/,tenants/viejo/" {
		t.Fatalf("claves de la orden = %s; quiero los dos prefijos absorbidos", got)
	}
	if err := pg.MarcarObjetosPurgados(ctx, h.Pool, reclamadas[0]); err != nil {
		t.Fatal(err)
	}

	// Repetirla sin filas nuevas no reabre la orden ni le añade claves.
	otra, err := pg.PurgarTenant(ctx, h.Pool, "p-se-va")
	if err != nil || otra.Total != 0 || len(otra.Absorbidos) != 0 {
		t.Fatalf("repetir: %+v, %v", otra, err)
	}
	var claves int
	if err := admin.QueryRow(ctx, `SELECT count(*) FROM platform_tenant_purge_keys`).Scan(&claves); err != nil || claves != 0 {
		t.Fatalf("claves en una orden cumplida: %d, %v", claves, err)
	}
}
