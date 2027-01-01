// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package merge

import (
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	drivedb "git.sytue.eu/sytue/one/services/drive/db"
)

// Segunda revisión de D2, hallazgos 2 y 6: dos organizaciones que han usado Drive
// tienen las dos su fila de `quotas` (la crea el servicio en la primera petición),
// y quien está en las dos tiene raíz personal en las dos. Las dos cosas chocaban
// con el UPDATE de `tenant`, así que casi cualquier fusión real salía «no
// soportada» sin nada que el operador pudiese hacer. El gancho de Drive (0048) las
// junta: con el esquema de verdad, el ensayo no ve choques y la fusión sale entera.
//
// VISTO EN ROJO (2026-12-07): sin la migración del gancho, el ensayo daba choques en
// quotas_pkey, quota_external_usage_pkey y folders_one_root_per_owner.
func TestDriveJuntaCuotaUsoYRaicesAlFusionar(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, drivedb.Migrations, drivedb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	for _, sql := range []string{
		`INSERT INTO quotas(tenant,limit_bytes,used_bytes) VALUES($1,100,10),($2,200,5)`,
		`INSERT INTO quota_external_usage(tenant,app,bytes) VALUES($1,'cast',3),($2,'cast',4),($1,'photos',7)`,
		// Alicia está en las dos; Bruno solo en el origen. En la raíz del destino
		// de Alicia ya hay una carpeta con el nombre que tocaría.
		`INSERT INTO folders(tenant,name,is_root,owner_sub) VALUES($1,'',true,'alicia'),($2,'',true,'alicia'),($1,'',true,'bruno')`,
	} {
		if _, err := admin.Exec(ctx, sql, origen, destino); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	if _, err := admin.Exec(ctx, `INSERT INTO folders(tenant,parent_id,name,owner_sub)
	    SELECT $1, id, 'Mi unidad de '||$2, 'alicia' FROM folders WHERE tenant=$1 AND is_root AND owner_sub='alicia'`, destino, origen); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `INSERT INTO folders(tenant,parent_id,name,owner_sub)
	    SELECT $1, id, 'Facturas', 'alicia' FROM folders WHERE tenant=$1 AND is_root AND owner_sub='alicia'`, origen); err != nil {
		t.Fatal(err)
	}

	if choques := choquesDe(t, h.Pool); len(choques) != 0 {
		t.Fatalf("lo que junta el gancho de Drive sigue chocando: %+v", choques)
	}
	res, err := MoveService(ctx, h.Pool, origen, destino)
	if err != nil {
		t.Fatalf("la fusión de Drive falló: %v", err)
	}
	if res.Prepared == "" {
		t.Fatal("el gancho no dijo lo que había juntado")
	}
	var limite, usado int64
	if err := admin.QueryRow(ctx, `SELECT limit_bytes, used_bytes FROM quotas WHERE tenant=$1`, destino).Scan(&limite, &usado); err != nil || limite != 200 || usado != 15 {
		t.Fatalf("cuota del destino: límite %d, usado %d, %v (quiero 200 y 15)", limite, usado, err)
	}
	usos := map[string]int64{}
	rows, err := admin.Query(ctx, `SELECT app, bytes FROM quota_external_usage WHERE tenant=$1`, destino)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var app string
		var b int64
		if err := rows.Scan(&app, &b); err != nil {
			t.Fatal(err)
		}
		usos[app] = b
	}
	// Cada app declara su total, no un incremento: se queda el mayor (tercera revisión
	// de D2), no la suma.
	if rows.Err() != nil || len(usos) != 2 || usos["cast"] != 4 || usos["photos"] != 7 {
		t.Fatalf("uso de otras apps en el destino: %v %v", usos, rows.Err())
	}
	var raicesAlicia, raicesBruno int
	var colgada string
	if err := admin.QueryRow(ctx, `SELECT
	    (SELECT count(*) FROM folders WHERE tenant=$1 AND is_root AND owner_sub='alicia'),
	    (SELECT count(*) FROM folders WHERE tenant=$1 AND is_root AND owner_sub='bruno'),
	    (SELECT h.name FROM folders h JOIN folders f ON f.parent_id=h.id WHERE f.tenant=$1 AND f.name='Facturas')`,
		destino).Scan(&raicesAlicia, &raicesBruno, &colgada); err != nil {
		t.Fatal(err)
	}
	if raicesAlicia != 1 || raicesBruno != 1 || colgada != "Mi unidad de "+origen+" (2)" {
		t.Fatalf("raíces: alicia %d, bruno %d; «Facturas» cuelga de %q", raicesAlicia, raicesBruno, colgada)
	}
	for _, tabla := range []string{"quotas", "quota_external_usage", "folders"} {
		if n := cuenta(ctx, t, admin, tabla, origen); n != 0 {
			t.Fatalf("quedan %d filas de %s en el origen", n, tabla)
		}
	}
}

// EL PRINCIPAL DE LA SEGUNDA REVISIÓN DE D2: un renombrado (el destino empieza
// vacío) con alguien que tiene su unidad abierta. Drive se mueve el segundo; en
// cuanto ha pasado, la siguiente petición de WebDAV de esa persona, que sigue
// entrando por el origen, vuelve a crear la cuota y su raíz en el origen
// (EnsureBase), y lo que suba cae en esa raíz nueva. La verificación final lo
// encuentra y la fusión se para; al reanudar (y en cada ronda del barrido), el
// ensayo NO puede verlo como choque —entonces no se reanudaría nunca, con los datos
// en el destino y la identidad en el origen— y MoveService tiene que juntarlo con el
// gancho, dentro de su propia transacción.
//
// Sin línea de rojo: es de integración y no se ha podido ejecutar aquí (sin
// PostgreSQL); queda escrita y compilada.
func TestDriveRenacidoEnElOrigenNoImpideReanudar(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, drivedb.Migrations, drivedb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	for _, sql := range []string{
		`INSERT INTO quotas(tenant,limit_bytes,used_bytes) VALUES($1,100,10)`,
		`INSERT INTO quota_external_usage(tenant,app,bytes) VALUES($1,'photos',7)`,
		`INSERT INTO folders(tenant,name,is_root,owner_sub) VALUES($1,'',true,'alicia')`,
	} {
		if _, err := admin.Exec(ctx, sql, origen); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	if _, err := admin.Exec(ctx, `INSERT INTO folders(tenant,parent_id,name,owner_sub)
	    SELECT $1, id, 'Facturas', 'alicia' FROM folders WHERE tenant=$1 AND is_root AND owner_sub='alicia'`, origen); err != nil {
		t.Fatal(err)
	}
	if _, err := MoveService(ctx, h.Pool, origen, destino); err != nil {
		t.Fatalf("la primera pasada de Drive falló: %v", err)
	}

	// Lo que Drive vuelve a crear en el origen con la siguiente petición, como lo
	// crea Drive (ensureQuotaTx, ensureRootTx, la declaración de Photos), y lo que
	// Alicia sube a su raíz nueva. Photos, que todavía no se ha movido, declara en el
	// origen su TOTAL (8: los 7 de antes y uno nuevo), no lo que ha cambiado.
	for _, sql := range []string{
		`INSERT INTO quotas(tenant,limit_bytes) VALUES($1,555)`,
		`UPDATE quotas SET used_bytes = 3 WHERE tenant = $1`,
		`INSERT INTO quota_external_usage(tenant,app,bytes) VALUES($1,'photos',8)`,
		`INSERT INTO folders(tenant,parent_id,name,is_root,owner_sub) VALUES($1,NULL,'',true,'alicia')`,
	} {
		if _, err := admin.Exec(ctx, sql, origen); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	if _, err := admin.Exec(ctx, `INSERT INTO folders(tenant,parent_id,name,owner_sub)
	    SELECT $1, id, 'Nueva', 'alicia' FROM folders WHERE tenant=$1 AND is_root AND owner_sub='alicia'`, origen); err != nil {
		t.Fatal(err)
	}
	restos, err := LeftoversIn(ctx, h.Pool, "drive", origen)
	if err != nil || len(restos) == 0 {
		t.Fatalf("la verificación debía ver lo renacido: %v %v", restos, err)
	}

	// La reanudación pasa por el mismo ensayo que el preflight de la admisión.
	if choques := choquesDe(t, h.Pool); len(choques) != 0 {
		t.Fatalf("lo renacido sale como choque y la reanudación no pasaría nunca: %+v", choques)
	}
	res, err := MoveService(ctx, h.Pool, origen, destino)
	if err != nil {
		t.Fatalf("volver a mover Drive falló: %v", err)
	}
	if res.Prepared == "" {
		t.Fatal("el gancho no corrió dentro de MoveService (o no dijo lo que juntó)")
	}
	if restos, err := LeftoversIn(ctx, h.Pool, "drive", origen); err != nil || len(restos) != 0 {
		t.Fatalf("tras reanudar quedan restos: %v %v", restos, err)
	}

	var limite, usado, photos int64
	if err := admin.QueryRow(ctx, `SELECT q.limit_bytes, q.used_bytes, e.bytes FROM quotas q
	    JOIN quota_external_usage e ON e.tenant = q.tenant AND e.app = 'photos' WHERE q.tenant=$1`, destino).Scan(&limite, &usado, &photos); err != nil {
		t.Fatal(err)
	}
	// Lo usado por Drive es un contador que renace en cero, y se suma; lo de Photos es
	// su total, y sumarlo lo contaría dos veces (15): tercera revisión de D2.
	if limite != 100 || usado != 13 || photos != 8 {
		t.Fatalf("cuota del destino: límite %d, usado %d, photos %d (quiero 100, 13 y 8: el límite de la organización, lo usado sumado y el total de Photos sin contarlo dos veces)", limite, usado, photos)
	}
	var raices int
	var padreDeNueva, padreDeFacturas string
	if err := admin.QueryRow(ctx, `SELECT
	    (SELECT count(*) FROM folders WHERE tenant=$1 AND is_root AND owner_sub='alicia'),
	    (SELECT p.name FROM folders f JOIN folders p ON p.id = f.parent_id WHERE f.tenant=$1 AND f.name='Nueva'),
	    (SELECT CASE WHEN p.is_root THEN 'raíz' ELSE p.name END FROM folders f JOIN folders p ON p.id = f.parent_id WHERE f.tenant=$1 AND f.name='Facturas')`,
		destino).Scan(&raices, &padreDeNueva, &padreDeFacturas); err != nil {
		t.Fatal(err)
	}
	if raices != 1 || padreDeNueva != "Mi unidad de "+origen || padreDeFacturas != "raíz" {
		t.Fatalf("alicia: %d raíces; «Nueva» cuelga de %q y «Facturas» de %q", raices, padreDeNueva, padreDeFacturas)
	}
}
