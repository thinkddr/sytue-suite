// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package merge

import (
	"errors"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

// Cada familia de tablas ligadas al ámbito sale con su tipo, y una tabla que no
// encaja en ninguna sale como «otro»: omitirla dejaría al operador sin saber por
// qué no puede fusionar.
//
// VISTO EN ROJO (2026-12-07): con la rama de `_private_storage_states` detrás de la
// de `_private_storage_`, la fuente congelada salía como «copia»; y sin la rama de
// BlockKeyCollision, la clave repetida de drive_folders salía como «otro».
func TestTipoDeCadaFamiliaDeTablas(t *testing.T) {
	casos := []struct {
		tabla, razon, tipo string
	}{
		{"drive_private_storage_states", pg.BlockState, TipoFuente},
		{"notes_private_storage_snapshot", pg.BlockCapture, TipoCopia},
		{"calendar_private_storage_aliases", pg.BlockCapture, TipoCopia},
		{"photos_private_storage_preflight_inventory", pg.BlockScopeBound, TipoCopia},
		{"hub_private_storage_states", pg.BlockSharedState, TipoEnLasDos},
		{"pq_vault_records", pg.BlockScopeBound, TipoBoveda},
		{"private_ingress_key_plans", pg.BlockScopeBound, TipoEntrada},
		{"mail_private_submission_recipients", pg.BlockScopeBound, TipoEntrada},
		{"matrix_storage_rooms", pg.BlockScopeBound, TipoMatrix},
		{"resource_e2e_epochs", pg.BlockScopeBound, TipoDocumentos},
		{"drive_folders", pg.BlockKeyCollision, TipoChoque},
		{"tabla_nueva_ligada", pg.BlockScopeBound, TipoOtro},
	}
	for _, c := range casos {
		if got := tipoDe(pg.ScopeBoundBlocker{Table: c.tabla, Reason: c.razon}); got != c.tipo {
			t.Errorf("%s (%s): tipo %q, quiero %q", c.tabla, c.razon, got, c.tipo)
		}
	}
}

// Una persona con bóveda en tres tablas es UNA persona. Sumar por tabla le diría
// al operador que hay tres personas que no existen.
//
// VISTO EN ROJO (2026-12-07): sumando len(Subjects) por tabla salían 4 personas.
func TestAgregarCuentaPersonasDistintasPorLinea(t *testing.T) {
	found := []pg.ScopeBoundBlocker{
		{Table: "pq_vaults", Org: "source", Reason: pg.BlockScopeBound, Product: "notes", Rows: 1, Subjects: []string{"ana"}},
		{Table: "pq_vault_keys", Org: "source", Reason: pg.BlockScopeBound, Product: "notes", Rows: 2, Subjects: []string{"ana"}},
		{Table: "pq_vault_records", Org: "source", Reason: pg.BlockScopeBound, Product: "notes", Rows: 7, Subjects: []string{"ana", "luis"}},
		// Otro producto y la otra organización son otras líneas.
		{Table: "pq_vaults", Org: "source", Reason: pg.BlockScopeBound, Product: "mail", Rows: 1, Subjects: []string{"ana"}},
		{Table: "pq_vaults", Org: "target", Reason: pg.BlockScopeBound, Product: "notes", Rows: 1, Subjects: []string{"eva"}},
	}
	got := agregar(nil, "drive", found, nil)
	if len(got) != 3 {
		t.Fatalf("líneas: %d, quiero 3: %+v", len(got), got)
	}
	b := got[0]
	if b.Org != "source" || b.Service != "drive" || b.Product != "notes" || b.Kind != TipoBoveda {
		t.Fatalf("primera línea mal agrupada: %+v", b)
	}
	if b.People != 2 || b.Rows != 10 || strings.Join(b.Tables, ",") != "pq_vaults,pq_vault_keys,pq_vault_records" {
		t.Fatalf("personas=%d filas=%d tablas=%v, quiero 2, 10 y las tres", b.People, b.Rows, b.Tables)
	}
}

// Una fuente del DESTINO en un producto cuyas capturas no están ligadas al ámbito
// (Notes, Contacts, Calendar, Drive) deja de bloquear si la persona la suelta, y el
// texto lo dice sin mandarla soltar. En el origen no: sus capturas se quedan y
// bloquean como «copia». Ni en un producto con capturas ligadas (Docs), que
// bloquean en las dos organizaciones.
//
// VISTO EN ROJO (2026-12-07): sin mirar la organización, la fuente del origen
// salía soltable; y sin mirar las capturas ligadas, también la de Docs.
func TestSoltarDesbloqueaSoloLaFuenteDelDestinoSinCapturasLigadas(t *testing.T) {
	inventory := pg.TenantMergeInventory{
		Releasable: []string{"notes_private_storage_states", "docs_private_storage_states"},
		ScopeBound: []string{"docs_private_storage_snapshot", "pq_vaults"},
	}
	soltables := soltarDesbloqueaEnDestino(inventory)
	got := agregar(nil, "notes", []pg.ScopeBoundBlocker{
		{Table: "notes_private_storage_states", Org: "target", Reason: pg.BlockState, Rows: 1, Subjects: []string{"ana"}},
		{Table: "notes_private_storage_states", Org: "source", Reason: pg.BlockState, Rows: 1, Subjects: []string{"luis"}},
	}, soltables)
	got = agregar(got, "docs", []pg.ScopeBoundBlocker{
		{Table: "docs_private_storage_states", Org: "target", Reason: pg.BlockState, Rows: 1, Subjects: []string{"eva"}},
	}, soltables)
	if len(got) != 3 {
		t.Fatalf("líneas: %+v", got)
	}
	destino, origen, docs := got[0], got[1], got[2]
	if !destino.Releasable || origen.Releasable || docs.Releasable {
		t.Fatalf("soltable: destino de notes %v, origen de notes %v, destino de docs %v; quiero true, false, false",
			destino.Releasable, origen.Releasable, docs.Releasable)
	}
	txt := nuevoInforme(got, nil).Texto()
	if strings.Count(txt, "esta línea deja de bloquear la fusión") != 1 || strings.Count(txt, "soltar no desbloquea") != 2 {
		t.Fatalf("el texto no distingue la fuente que se puede soltar: %q", txt)
	}
	if strings.Contains(strings.ToLower(txt), "pide") {
		t.Fatalf("el texto manda soltar: %q", txt)
	}
}

// Un choque de claves dice qué índice choca: la tabla sola no basta para saber si
// es la raíz del Drive o el nombre de un calendario.
//
// VISTO EN ROJO (2026-12-07): sin añadir el índice, la línea decía solo «drive_folders».
func TestChoqueDiceElIndice(t *testing.T) {
	got := agregar(nil, "drive", []pg.ScopeBoundBlocker{
		{Table: "drive_folders", Org: "source", Reason: pg.BlockKeyCollision, Constraint: "drive_folders_root_per_owner", Rows: 2, Subjects: []string{"ana", "luis"}},
	}, nil)
	if len(got) != 1 || got[0].Kind != TipoChoque || got[0].People != 2 || strings.Join(got[0].Tables, ",") != "drive_folders (drive_folders_root_per_owner)" {
		t.Fatalf("choque mal contado: %+v", got)
	}
}

// El producto sale de la columna `product`, o del prefijo de las tablas del
// almacenamiento privado (Sheets vive en la base de docs), o del servicio.
//
// VISTO EN ROJO (2026-12-07): sin la rama del prefijo salían «docs» y «syphotos»
// donde tocaba «sheets» y «photos».
func TestProductoDe(t *testing.T) {
	casos := []struct {
		servicio string
		b        pg.ScopeBoundBlocker
		want     string
	}{
		{"drive", pg.ScopeBoundBlocker{Table: "pq_vaults", Product: "mail"}, "mail"},
		{"docs", pg.ScopeBoundBlocker{Table: "sheets_private_storage_snapshot"}, "sheets"},
		{"syphotos", pg.ScopeBoundBlocker{Table: "photos_private_storage_preflights"}, "photos"},
		{"rooms", pg.ScopeBoundBlocker{Table: "matrix_draft_rooms"}, "rooms"},
	}
	for _, c := range casos {
		if got := productoDe(c.servicio, c.b); got != c.want {
			t.Errorf("%s/%s: %q, quiero %q", c.servicio, c.b.Table, got, c.want)
		}
	}
}

// Cada persona cae en uno de cuatro montones, y solo uno de ellos es «ida»: la
// viva no cuenta, la que tiene la baja aún restaurable va aparte (un administrador
// puede devolverle la cuenta) y un `sub` que no es un id de cuenta (un destinatario
// por correo, un cliente OAuth) tampoco es una cuenta que se haya ido. Un id que
// Sytue ID no conoce sí cuenta como ido.
//
// VISTO EN ROJO (2026-12-07): con la clasificación anterior (todo lo que no fuera
// viva, ido) salían 4 idas y ninguna restaurable ni externa.
func TestContarCuentasSeparaRestaurablesYExternas(t *testing.T) {
	const (
		viva        = "7c4213a8-680e-4938-88a3-f71223282841"
		restaurable = "5d1c2a1e-4f43-4b8e-9b0e-2a1f0c3d4e5f"
		purgada     = "0b6f6e0a-9a43-4a55-8f0e-6a9f4b8d2c11"
		desconocida = "c5f1d7a2-3b4e-4f6a-8c9d-0e1f2a3b4c5d"
	)
	b := []Bloqueo{{subjects: map[string]struct{}{
		viva: {}, restaurable: {}, purgada: {}, desconocida: {}, "email:ana@example.test": {},
	}}}
	canon := map[string]string{viva: viva, restaurable: restaurable, purgada: purgada, desconocida: desconocida, "email:ana@example.test": ""}
	contarCuentas(b, canon, map[string]string{viva: cuentaViva, restaurable: cuentaRestaurable, purgada: "ida"})
	if b[0].Gone != 2 || b[0].Restorable != 1 || b[0].External != 1 {
		t.Fatalf("idas=%d restaurables=%d externas=%d, quiero 2 (purgada y desconocida), 1 y 1",
			b[0].Gone, b[0].Restorable, b[0].External)
	}
}

// El texto que guarda `org_merges.error` es en español, dice organización, tipo y
// personas, y conserva el nombre de la tabla para quien diagnostica. Y sigue
// siendo un ErrScopeBoundMerge para quien lo comprueba con errors.Is.
//
// VISTO EN ROJO (2026-12-07): sin el método Is, errors.Is(err, ErrScopeBoundMerge)
// era falso.
func TestPreflightErrorSeLeeYSigueSiendoUnBloqueo(t *testing.T) {
	err := &PreflightError{nuevoInforme([]Bloqueo{{
		Org: "target", Service: "rooms", Product: "photos", Kind: TipoMatrix,
		People: 3, Gone: 1, Rows: 4, Tables: []string{"matrix_storage_rooms"},
	}}, []Problema{{Service: "hub", Kind: "sin_politica", Detail: "private_ingress_tasks"}})}
	msg := err.Error()
	for _, want := range []string{"rooms, destino: Matrix de Rooms de photos", "3 personas", "1 sin cuenta", "matrix_storage_rooms", "hub: sin política de fusión en private_ingress_tasks"} {
		if !strings.Contains(msg, want) {
			t.Errorf("falta %q en %q", want, msg)
		}
	}
	if !errors.Is(err, pg.ErrScopeBoundMerge) {
		t.Fatal("un informe con bloqueos dejó de ser ErrScopeBoundMerge")
	}
	if errors.Is(&PreflightError{nuevoInforme(nil, []Problema{{Service: "hub", Kind: "sin_conexion"}})}, pg.ErrScopeBoundMerge) {
		t.Fatal("un servicio sin conexión no es un bloqueo de datos")
	}
}

// Para «fuente», el qué hacer NO puede ser «que suelte»: en esta versión soltar
// deja las copias y la fusión sigue bloqueada. Y para quien ya no tiene cuenta, el
// texto dice que nadie puede liberarlo.
//
// VISTO EN ROJO (2026-12-07): con el texto «pide a cada persona que la suelte» y
// sin la frase de las cuentas idas.
func TestTextoNoMandaSoltarParaNada(t *testing.T) {
	txt := nuevoInforme([]Bloqueo{
		{Org: "source", Service: "notes", Product: "notes", Kind: TipoFuente, People: 2, Gone: 1, Tables: []string{"notes_private_storage_states"}},
	}, nil).Texto()
	if strings.Contains(strings.ToLower(txt), "pide") || !strings.Contains(txt, "soltar no desbloquea") {
		t.Fatalf("el texto empuja a soltar para nada: %q", txt)
	}
	if !strings.Contains(txt, "quien ya no tiene cuenta no puede liberar nada") {
		t.Fatalf("el texto no separa a quien ya no tiene cuenta: %q", txt)
	}
}

// Un informe vacío dice OK y lleva listas vacías, no null: la consola las recorre.
//
// VISTO EN ROJO (2026-12-07): sin normalizar, Blockers salía nil; y con OK mirando
// solo los bloqueos, un servicio sin comprobar daba el informe por bueno.
func TestInformeVacioEsOKConListas(t *testing.T) {
	i := nuevoInforme(nil, nil)
	if !i.OK || i.Blockers == nil || i.Problems == nil {
		t.Fatalf("informe vacío: %+v", i)
	}
	if nuevoInforme(nil, []Problema{{Service: "hub"}}).OK {
		t.Fatal("lo que no se pudo comprobar se dio por bueno")
	}
}
