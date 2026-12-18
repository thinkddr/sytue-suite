// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package merge

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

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

// Una fuente con «soltar» deja de bloquear si la persona la suelta, y el texto lo
// dice sin mandarla soltar: en las dos organizaciones si todas las capturas de su
// producto tienen regla de «lo muerto no bloquea» (Bases); solo en el destino si
// alguna no la tiene pero ninguna está ligada al ámbito (Notes sin regla); y en
// ninguna si una ligada al ámbito no la tiene (Docs sin regla).
//
// VISTO EN ROJO (2026-12-07): sin mirar la organización, la fuente del origen
// salía soltable; y sin mirar las capturas ligadas, también la de Docs.
// VISTO EN ROJO (2026-12-13): sin mirar las reglas, la fuente de Bases del origen
// y la del destino salían no soltables.
func TestSoltarDesbloqueaSegunLasReglasDeSusCapturas(t *testing.T) {
	inventory := pg.TenantMergeInventory{
		Releasable: []string{"notes_private_storage_states", "docs_private_storage_states", "bases_private_storage_states", "calendar_private_storage_states"},
		ScopeBound: []string{"bases_private_storage_snapshot", "docs_private_storage_snapshot", "pq_vaults"},
		Captures:   []string{"calendar_private_storage_aliases", "calendar_private_storage_snapshot", "notes_private_storage_snapshot"},
		DeadRules: map[string]string{
			"bases_private_storage_snapshot":    pg.DeadCapture,
			"calendar_private_storage_snapshot": pg.DeadCapture,
		},
	}
	soltables := soltarDesbloquea(inventory)
	if soltables["calendar_private_storage_states"] != soltableEnDestino {
		t.Fatalf("Calendar con los alias sin regla: %q, quiero solo en el destino", soltables["calendar_private_storage_states"])
	}
	got := agregar(nil, "notes", []pg.ScopeBoundBlocker{
		{Table: "notes_private_storage_states", Org: "target", Reason: pg.BlockState, Rows: 1, Subjects: []string{"ana"}},
		{Table: "notes_private_storage_states", Org: "source", Reason: pg.BlockState, Rows: 1, Subjects: []string{"luis"}},
	}, soltables)
	got = agregar(got, "docs", []pg.ScopeBoundBlocker{
		{Table: "docs_private_storage_states", Org: "target", Reason: pg.BlockState, Rows: 1, Subjects: []string{"eva"}},
	}, soltables)
	got = agregar(got, "bases", []pg.ScopeBoundBlocker{
		{Table: "bases_private_storage_states", Org: "source", Reason: pg.BlockState, Rows: 1, Subjects: []string{"rosa"}},
		{Table: "bases_private_storage_states", Org: "target", Reason: pg.BlockState, Rows: 1, Subjects: []string{"juan"}},
	}, soltables)
	if len(got) != 5 {
		t.Fatalf("líneas: %+v", got)
	}
	quiero := []bool{true, false, false, true, true}
	for i, b := range got {
		if b.Releasable != quiero[i] {
			t.Errorf("%s %s: soltable %v, quiero %v", b.Service, b.Org, b.Releasable, quiero[i])
		}
	}
	txt := nuevoInforme(got, nil).Texto()
	if strings.Count(txt, "esta línea deja de bloquear la fusión") != 3 || strings.Count(txt, "no se puede asegurar que soltarla desbloquee") != 2 {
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

// Para una «fuente» que soltar no desbloquea (el correo no se suelta), el qué hacer
// NO puede ser «que suelte». Tampoco puede seguir diciendo que las copias se quedan:
// desde «lo muerto no bloquea» las de una época soltada no cuentan. Y para quien ya
// no tiene cuenta, el texto dice que nadie puede liberarlo.
//
// VISTO EN ROJO (2026-12-07): con el texto «pide a cada persona que la suelte» y
// sin la frase de las cuentas idas.
// VISTO EN ROJO (2026-12-13): con el texto anterior, «soltar no desbloquea la fusión
// porque las copias se quedan».
func TestTextoNoMandaSoltarParaNada(t *testing.T) {
	txt := nuevoInforme([]Bloqueo{
		{Org: "source", Service: "mail", Product: "mail", Kind: TipoFuente, People: 2, Gone: 1, Tables: []string{"mail_private_storage_states"}},
	}, nil).Texto()
	if strings.Contains(strings.ToLower(txt), "pide") || !strings.Contains(txt, "no se puede asegurar que soltarla desbloquee") {
		t.Fatalf("el texto empuja a soltar para nada: %q", txt)
	}
	if strings.Contains(txt, "las copias se quedan") || strings.Contains(txt, "no sabe retirarlas") {
		t.Fatalf("el texto sigue diciendo que las copias bloquean siempre: %q", txt)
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

// Solo lo que puede pasarse solo es «error» (y la consola manda reintentar); lo
// que el servidor rechaza siempre igual es «error_persistente». Segunda revisión
// de D2, hallazgo 9.
func TestProblemaDeErrorSeparaLoPasajero(t *testing.T) {
	casos := map[error]string{
		errors.New("context deadline exceeded"):                    "error",
		&pgconn.PgError{Code: "40P01"}:                             "error",
		&pgconn.PgError{Code: "55P03"}:                             "error",
		&pgconn.PgError{Code: "08006"}:                             "error",
		&pgconn.PgError{Code: "53300"}:                             "error",
		&pgconn.PgError{Code: "57P01"}:                             "error",
		&pgconn.PgError{Code: "P0001"}:                             ProblemaErrorPersistente,
		&pgconn.PgError{Code: "42P01"}:                             ProblemaErrorPersistente,
		fmt.Errorf("envuelto: %w", &pgconn.PgError{Code: "42501"}): ProblemaErrorPersistente,
	}
	for err, want := range casos {
		if got := problemaDeError("drive", err).Kind; got != want {
			t.Errorf("%v: %s, quiero %s", err, got, want)
		}
	}
	if (Informe{Problems: []Problema{{Kind: "sin_conexion"}, {Kind: "sin_politica"}}}).SoloPasajeros() {
		t.Error("una tabla sin política no se pasa sola")
	}
	if !(Informe{Problems: []Problema{{Kind: "sin_conexion"}, {Kind: "error"}}}).SoloPasajeros() {
		t.Error("sin conexión y un error pasajero sí se pueden reintentar")
	}
}

// Tercera revisión de D2: en Cloud, el origen con plan de pago hace que el gancho se
// niegue, y además las dos organizaciones tienen la misma clave en otra tabla. El
// informe tiene que enseñar las dos cosas y los índices que no se saben comprobar,
// no solo el rechazo: si no, el operador resuelve el rechazo, vuelve a pedir la
// firma y se encuentra lo demás.
//
// VISTO EN ROJO (2026-12-13): sin las claves pendientes del rechazo, el informe solo
// traía el rechazo; y sin el índice sin comprobar, tampoco ese problema.
func TestUnRechazoNoTapaLoDemasDelServicio(t *testing.T) {
	rechazo := &rechazoDelGancho{
		err: &pgconn.PgError{Code: "P0001", Message: "la organización de origen tiene facturación propia"},
		pendientes: []pg.ScopeBoundBlocker{
			{Table: "organizations", Constraint: "organizations_tenant_key", Reason: pg.BlockKeyCollision, Rows: 1},
			{Table: "billing_accounts", Constraint: "billing_accounts_pkey", Reason: pg.BlockKeyCollision, Rows: 1},
		},
	}
	r := clasificarComprobacion("cloud", nil, nil, []string{"domains.domains_por_tenant: expresión"}, fmt.Errorf("ensayo: %w", rechazo))
	if len(r.rechazos) != 1 || r.rechazos[0].Kind != TipoRechazo || r.rechazos[0].Detail != "la organización de origen tiene facturación propia" {
		t.Fatalf("rechazos: %+v", r.rechazos)
	}
	tipos := make([]string, 0, len(r.problemas))
	for _, p := range r.problemas {
		tipos = append(tipos, p.Kind)
	}
	if strings.Join(tipos, ",") != ProblemaTrasRechazo+","+ProblemaClaveNoComprobable {
		t.Fatalf("problemas %+v: quiero las claves que chocaban antes del gancho y el índice sin comprobar", r.problemas)
	}
	if d := r.problemas[0].Detail; d != "billing_accounts (billing_accounts_pkey), organizations (organizations_tenant_key)" {
		t.Fatalf("detalle de las claves pendientes: %q", d)
	}
	if (Informe{Blockers: r.rechazos, Problems: r.problemas}).SoloPasajeros() {
		t.Fatal("con un rechazo, reintentar no sirve")
	}
}

// Un fallo pasajero del ensayo no es un rechazo, aunque venga del gancho: se dice
// que vuelvan a intentarlo, y lo que chocaba antes se verá entonces.
func TestUnFalloPasajeroDelGanchoNoEsRechazo(t *testing.T) {
	rechazo := &rechazoDelGancho{
		err:        &pgconn.PgError{Code: "55P03"},
		pendientes: []pg.ScopeBoundBlocker{{Table: "organizations", Reason: pg.BlockKeyCollision}},
	}
	r := clasificarComprobacion("cloud", nil, nil, nil, rechazo)
	if len(r.rechazos) != 0 || len(r.problemas) != 1 || r.problemas[0].Kind != "error" {
		t.Fatalf("rechazos %+v, problemas %+v: quiero un solo problema pasajero", r.rechazos, r.problemas)
	}
}

// Lo muerto no bloquea, pero se dice: qué es, de cuántas personas y qué le pasará al
// fusionar. Solo las copias del origen se borran; las del destino y la entrada se
// quedan donde están. Y un informe solo con lo muerto sigue siendo OK.
//
// VISTO EN ROJO (2026-12-13): marcando como «la fusión las borra» toda línea, la
// entrada del Hub y las copias del destino salían como borradas.
func TestLoMuertoNoBloqueaYSeDiceQueLeVaAPasar(t *testing.T) {
	muertas := agregarMuertas(nil, "notes", []pg.DeadScopeRows{
		{Table: "notes_private_storage_snapshot", Org: "source", Kind: pg.DeadCapture, Reason: pg.BlockCapture, Rows: 2, Subjects: []string{"ana"}},
	})
	muertas = agregarMuertas(muertas, "hub", []pg.DeadScopeRows{
		{Table: "private_ingress_tasks", Org: "source", Kind: pg.DeadIngress, Reason: pg.BlockScopeBound, Product: "hub", Rows: 3, Subjects: []string{"luis"}},
		{Table: "private_ingress_bodies", Org: "source", Kind: pg.DeadIngress, Reason: pg.BlockScopeBound, Product: "hub", Rows: 1, Subjects: []string{"luis"}},
	})
	muertas = agregarMuertas(muertas, "bases", []pg.DeadScopeRows{
		{Table: "bases_private_storage_snapshot", Org: "target", Kind: pg.DeadCapture, Reason: pg.BlockScopeBound, Rows: 5, Subjects: []string{"eva", "juan"}},
	})
	if len(muertas) != 3 {
		t.Fatalf("líneas: %+v", muertas)
	}
	notes, hub, bases := muertas[0], muertas[1], muertas[2]
	if !notes.Purge || notes.Kind != TipoCopia || notes.People != 1 || notes.Rows != 2 {
		t.Fatalf("copias del origen: %+v", notes)
	}
	if hub.Purge || hub.Kind != TipoEntrada || hub.People != 1 || hub.Rows != 4 || len(hub.Tables) != 2 {
		t.Fatalf("entrada del Hub: %+v", hub)
	}
	if bases.Purge || bases.Org != "target" || bases.People != 2 {
		t.Fatalf("copias del destino: %+v", bases)
	}
	informe := nuevoInforme(nil, nil)
	informe.Dead = muertas
	if !informe.OK {
		t.Fatal("lo muerto bloqueó el informe")
	}
	txt := informe.TextoDeLoMuerto()
	if strings.Count(txt, "la fusión las borra") != 1 || strings.Count(txt, "se quedan donde están") != 2 || strings.Count(txt, "no bloquea") != 3 {
		t.Fatalf("el texto no dice qué pasa con cada cosa: %q", txt)
	}
	if strings.Contains(txt, "ana") || strings.Contains(txt, "luis") || strings.Contains(txt, "eva") {
		t.Fatalf("el texto nombra a alguien: %q", txt)
	}
	if nuevoInforme(nil, nil).Dead == nil {
		t.Fatal("la lista de lo muerto sale null y la consola la recorre")
	}
}

// Lo que no bloquea no se mezcla con lo que sí: Texto son los bloqueos y los
// problemas, y lo muerto va en TextoDeLoMuerto, que `id rename-org` pone bajo su
// propia cabecera. Antes iba todo seguido bajo «no soportado», y una línea de copias
// que la fusión borra se leía como un bloqueo más.
//
// VISTO EN ROJO (2026-12-13): con las líneas de lo muerto al final de Texto.
func TestLoMuertoVaAparteDeLosBloqueos(t *testing.T) {
	informe := nuevoInforme([]Bloqueo{
		{Org: "source", Service: "rooms", Product: "rooms", Kind: TipoMatrix, People: 1, Rows: 1, Tables: []string{"matrix_storage_rooms"}},
	}, nil)
	informe.Dead = agregarMuertas(nil, "notes", []pg.DeadScopeRows{
		{Table: "notes_private_storage_snapshot", Org: "source", Kind: pg.DeadCapture, Reason: pg.BlockCapture, Rows: 2, Subjects: []string{"ana"}},
	})
	bloqueos, muerto := informe.Texto(), informe.TextoDeLoMuerto()
	if strings.Contains(bloqueos, "notes_private_storage_snapshot") || strings.Contains(bloqueos, "no bloquea") {
		t.Fatalf("lo muerto sale entre los bloqueos: %q", bloqueos)
	}
	if !strings.Contains(bloqueos, "matrix_storage_rooms") || !strings.Contains(muerto, "notes_private_storage_snapshot") || strings.Contains(muerto, "matrix") {
		t.Fatalf("bloqueos %q, lo muerto %q", bloqueos, muerto)
	}
	if nuevoInforme(nil, nil).TextoDeLoMuerto() != "" {
		t.Fatal("sin nada muerto, el texto no sale vacío")
	}
}

// Una fuente solo se da por soltable si lo es para TODAS sus personas: soltar
// cuesta lo escrito desde que congeló, y la consola no puede prometer que
// desbloquea a quien después se quedaría igual. No lo es si la persona:
//   - tiene en la otra organización historia de soltar o la fuente fuera de legacy
//     (Tied): al soltar tendría historia en las dos;
//   - sale en otro bloqueo del servicio que soltar no quita: la entrada privada de
//     Calendar, el preflight del destino atado a su estado en Photos, o una captura
//     de la otra organización.
//
// Sus capturas de la época vigente en la misma organización sí mueren al soltar.
//
// VISTO EN ROJO (2026-12-13): con la comprobación por tabla de antes, las cinco
// líneas salían soltables.
func TestUnaFuenteSoloEsSoltableSiLoEsParaTodasSusPersonas(t *testing.T) {
	soltables := map[string]string{
		"bases_private_storage_states":    soltableEnLasDos,
		"calendar_private_storage_states": soltableEnLasDos,
		"photos_private_storage_states":   soltableEnLasDos,
	}
	got := agregar(nil, "bases", []pg.ScopeBoundBlocker{
		// Ana: congelada en el origen y con historia de soltar en el destino.
		{Table: "bases_private_storage_states", Org: "source", Reason: pg.BlockState, Rows: 2, Subjects: []string{"ana", "luis"}, Tied: []string{"ana"}},
		// Juan: congelado en el destino, con su captura de la época vigente, que
		// muere al soltar.
		{Table: "bases_private_storage_states", Org: "target", Reason: pg.BlockState, Rows: 1, Subjects: []string{"juan"}},
		{Table: "bases_private_storage_snapshot", Org: "target", Reason: pg.BlockScopeBound, Rows: 3, Subjects: []string{"juan"}},
		// Rosa: congelada en el destino, y con una captura viva en el origen.
		{Table: "bases_private_storage_states", Org: "target", Reason: pg.BlockState, Rows: 1, Subjects: []string{"rosa"}},
		{Table: "bases_private_storage_snapshot", Org: "source", Reason: pg.BlockScopeBound, Rows: 1, Subjects: []string{"rosa"}},
	}, soltables)
	got = agregar(got, "calendar", []pg.ScopeBoundBlocker{
		{Table: "calendar_private_storage_states", Org: "source", Reason: pg.BlockState, Rows: 1, Subjects: []string{"eva"}},
		{Table: "private_ingress_tasks", Org: "source", Reason: pg.BlockScopeBound, Product: "calendar", Rows: 4, Subjects: []string{"eva"}},
	}, soltables)
	got = agregar(got, "syphotos", []pg.ScopeBoundBlocker{
		{Table: "photos_private_storage_states", Org: "source", Reason: pg.BlockState, Rows: 1, Subjects: []string{"sara"}},
		{Table: "photos_private_storage_preflights", Org: "target", Reason: pg.BlockSharedState, Rows: 1, Subjects: []string{"sara"}},
	}, soltables)
	fuentes := slices.DeleteFunc(slices.Clone(got), func(b Bloqueo) bool { return b.Kind != TipoFuente })
	if len(fuentes) != 4 {
		t.Fatalf("líneas de fuente: %+v", fuentes)
	}
	for _, b := range fuentes {
		if b.Releasable {
			t.Errorf("%s %s: se promete que soltar desbloquea y no es verdad para todas sus personas", b.Service, b.Org)
		}
	}
	solo := agregar(nil, "bases", []pg.ScopeBoundBlocker{
		{Table: "bases_private_storage_states", Org: "target", Reason: pg.BlockState, Rows: 1, Subjects: []string{"juan"}},
		{Table: "bases_private_storage_snapshot", Org: "target", Reason: pg.BlockScopeBound, Rows: 3, Subjects: []string{"juan"}},
	}, soltables)
	if !solo[0].Releasable || solo[0].Kind != TipoFuente {
		t.Fatalf("con sus capturas de la misma organización, soltar sí desbloquea: %+v", solo[0])
	}
	if txt := nuevoInforme(got, nil).Texto(); strings.Contains(txt, "esta línea deja de bloquear") {
		t.Fatalf("el texto promete lo que no es: %q", txt)
	}
}

// Lo muerto del origen de una persona con una retención legal bloquea con su
// propio tipo, con texto y con qué hacer, y no como «copia», que diría que son
// copias en uso. Y a una fuente congelada del origen de una persona retenida no se
// le promete que soltar desbloquee: al soltar, sus capturas morirían retenidas.
//
// VISTO EN ROJO (2026-12-13): sin la rama de BlockLegalHold en tipoDe salía como
// «copia»; sin mirar f.Held en soltarLeDesbloquea, la fuente de «ana» salía
// soltable.
func TestLoRetenidoBloqueaConSuTipoYNoSePrometeSoltar(t *testing.T) {
	retenida := pg.ScopeBoundBlocker{Table: "notes_private_storage_snapshot", Org: "source", Reason: pg.BlockLegalHold, Rows: 2, Subjects: []string{"ana"}}
	if got := tipoDe(retenida); got != TipoRetencion {
		t.Fatalf("lo retenido sale como %q", got)
	}
	got := agregar(nil, "notes", []pg.ScopeBoundBlocker{retenida}, nil)
	if txt := nuevoInforme(got, nil).Texto(); !strings.Contains(txt, tipoEnEspanol[TipoRetencion]) || !strings.Contains(txt, queHacer[TipoRetencion]) || queHacer[TipoRetencion] == "" {
		t.Fatalf("el informe no lo explica: %q", txt)
	}

	soltables := map[string]string{"notes_private_storage_states": soltableEnLasDos}
	fuente := agregar(nil, "notes", []pg.ScopeBoundBlocker{
		{Table: "notes_private_storage_states", Org: "source", Reason: pg.BlockState, Rows: 1, Subjects: []string{"ana"}, Held: []string{"ana"}},
	}, soltables)
	if len(fuente) != 1 || fuente[0].Kind != TipoFuente || fuente[0].Releasable {
		t.Fatalf("se promete soltar a quien una retención dejaría bloqueada: %+v", fuente)
	}
}

// Cuando lo que falta en una tabla es que una política RESTRICTIVE deje pasar a la
// fusión, el informe dice cuál: sin su nombre, quien lo lee buscaría una política de
// fusión permisiva que ya existe.
//
// VISTO EN ROJO (2026-12-14): con el detalle de antes (las tablas unidas sin más),
// `matrix_native_consents` salía sola y sin el nombre de su política.
func TestSinPoliticaDiceQueRestrictivaEsconde(t *testing.T) {
	inv := pg.TenantMergeInventory{
		Missing:      []string{"teams", "matrix_native_consents"},
		Restrictivas: map[string][]string{"matrix_native_consents": {"matrix_native_consents_consumer_contract"}},
	}
	got := tablasSinPolitica(inv)
	want := "matrix_native_consents (política restrictiva que esconde filas a la fusión: matrix_native_consents_consumer_contract), teams"
	if got != want {
		t.Fatalf("detalle = %q\nquiero    %q", got, want)
	}
	if !slices.Equal(inv.Missing, []string{"teams", "matrix_native_consents"}) {
		t.Fatalf("el detalle no puede reordenar el inventario: %v", inv.Missing)
	}
}
