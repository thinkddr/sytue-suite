// SPDX-License-Identifier: Apache-2.0
package pg

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// Solo el PST03 de una época vieja es «la fuente cambió». El de la valla de
// admisión (una fusión tiene el tenant cerrado) se reintenta: traducirlo a stale
// mandaría a la persona a recargar una pantalla que no ha cambiado.
//
// VISTO EN ROJO (2026-12-13): con la traducción anterior (cualquier PST03 a
// stale) el PST03 de la admisión salía como ErrPrivateStorageReleaseStale.
func TestSoloElPST03DeLaEpocaEsStale(t *testing.T) {
	stale := &pgconn.PgError{Code: "PST03", Message: "private_storage_release_stale"}
	if !errors.Is(mapReleaseError(fmt.Errorf("envuelto: %w", stale)), ErrPrivateStorageReleaseStale) {
		t.Fatal("una época vieja no se traduce a stale")
	}
	admision := &pgconn.PgError{Code: "PST03", Message: "scope admission closed or retired"}
	if got := mapReleaseError(admision); errors.Is(got, ErrPrivateStorageReleaseStale) || !errors.Is(got, admision) {
		t.Fatalf("el PST03 de la admisión de ámbitos se tradujo a stale: %v", got)
	}
	if got := mapReleaseError(&pgconn.PgError{Code: "PST01"}); errors.Is(got, ErrPrivateStorageReleaseStale) {
		t.Fatal("un PST01 salió como stale")
	}
}

// La valla cerrada tiene su propio error: sin él, quien soltaba lo suyo durante
// una fusión recibía un 500 genérico en vez de «reintenta después». Los demás
// PST03 de la admisión (historia, pareja, generación) siguen siendo errores.
//
// VISTO EN ROJO (2026-12-13): antes de ErrPrivateStorageAdmissionClosed el PST03
// «scope admission closed or retired» salía tal cual, sin nada que lo distinguiera
// de un fallo interno.
func TestLaVallaCerradaSeDistingue(t *testing.T) {
	cerrada := &pgconn.PgError{Code: "PST03", Message: "scope admission closed or retired"}
	got := mapReleaseError(fmt.Errorf("envuelto: %w", cerrada))
	if !errors.Is(got, ErrPrivateStorageAdmissionClosed) || !errors.Is(got, cerrada) {
		t.Fatalf("la valla cerrada no se distingue: %v", got)
	}
	for _, otro := range []*pgconn.PgError{
		{Code: "PST03", Message: "scope admission pair mismatch"},
		{Code: "PST01", Message: "scope admission closed or retired"},
	} {
		if errors.Is(mapReleaseError(otro), ErrPrivateStorageAdmissionClosed) {
			t.Errorf("%s %q salió como valla cerrada", otro.Code, otro.Message)
		}
	}
}

// La valla cerrada se reconoce venga de donde venga: de soltar (ya traducida), de
// cualquier otra escritura en una tabla bajo la valla (el PST03 tal cual, o
// envuelto por quien lo devuelve) o del COMMIT, donde la comprobación diferida da
// el mismo PST03. Los demás PST03 de la valla, y nada, no lo son.
//
// VISTO EN ROJO (2026-12-14): con la función devolviendo siempre false fallaban los
// tres primeros; con `errors.Is(err, ErrPrivateStorageAdmissionClosed)` a secas
// (sin pasar por mapReleaseError), el PST03 tal cual y el envuelto.
func TestLaVallaCerradaSeReconoceFueraDeSoltar(t *testing.T) {
	cerrada := &pgconn.PgError{Code: "PST03", Message: "scope admission closed or retired"}
	for nombre, err := range map[string]error{
		"tal cual":  cerrada,
		"envuelta":  fmt.Errorf("pq vault: append: %w", cerrada),
		"traducida": mapReleaseError(cerrada),
	} {
		if !IsPrivateStorageAdmissionClosed(err) {
			t.Errorf("%s: la valla cerrada no se reconoce: %v", nombre, err)
		}
	}
	for nombre, err := range map[string]error{
		"sin error":   nil,
		"otra valla":  &pgconn.PgError{Code: "PST03", Message: "scope admission pair mismatch"},
		"época vieja": &pgconn.PgError{Code: "PST03", Message: "private_storage_release_stale"},
		"congelada":   &pgconn.PgError{Code: "PST01", Message: "scope admission closed or retired"},
		"cualquiera":  errors.New("scope admission closed or retired"),
	} {
		if IsPrivateStorageAdmissionClosed(err) {
			t.Errorf("%s: salió como valla cerrada: %v", nombre, err)
		}
	}
}

// La función de quien se va es un tercer fragmento: una migración con su marcador
// recibe el SQL compartido entero, y un marcador en una bajada se rechaza como
// los de soltar.
//
// VISTO EN ROJO (2026-12-13): sin registrar el fragmento, la migración con el
// marcador fallaba con «unexpanded private migration marker».
func TestLaSueltaDeQuienSeVaSeExpandeEnLasMigraciones(t *testing.T) {
	input := fstest.MapFS{
		"migrations/0003_departed.up.sql":   &fstest.MapFile{Data: []byte(privateStorageReleaseDepartedMarkerV1 + "\n")},
		"migrations/0003_departed.down.sql": &fstest.MapFile{Data: []byte("DROP FUNCTION IF EXISTS x();\n")},
	}
	wrapped := WithPrivateStorageDDL(input)
	got, err := fs.ReadFile(wrapped, "migrations/0003_departed.up.sql")
	if err != nil || !bytes.Contains(got, privateStorageReleaseDepartedV1) || bytes.Contains(got, []byte("-- sytue:private-")) {
		t.Fatalf("la migración de quien se va no recibió el SQL compartido: %v", err)
	}
	// El marcador de soltar no se confunde con el de quien se va (comparten prefijo).
	if bytes.Contains(got, privateStorageReleaseV1) {
		t.Fatal("el marcador de quien se va expandió también el de soltar")
	}
	input["migrations/0004_bad.down.sql"] = &fstest.MapFile{Data: []byte(privateStorageReleaseDepartedMarkerV1)}
	if _, err := fs.ReadFile(wrapped, "migrations/0004_bad.down.sql"); err == nil {
		t.Fatal("un marcador de quien se va en una bajada se aceptó")
	}
	if !bytes.Contains(privateStorageReleaseDepartedV1, []byte("relation='mail_private_storage_states'")) {
		t.Fatal("el SQL compartido ya no rechaza Mail por nombre")
	}
}

// Lo que se valida en Go antes de llegar a SQL: la tabla sin el tenant del
// contexto (Sytue ID no corre en el de nadie), Mail fuera, y actor e
// identificación solo con el «soltar» de administración.
//
// VISTO EN ROJO (2026-12-13): quitando la comprobación de Mail de
// departedStateTable, mail_private_storage_states se aceptaba.
func TestLaSueltaDeQuienSeVaValidaAntesDeTocarNada(t *testing.T) {
	now := time.Now()
	ok := DepartedRelease{Table: "calendar_private_storage_states", Tenant: "acme", Owner: "ada", Reason: DepartedMembershipRemoved}
	if _, err := ok.validate(); err != nil {
		t.Fatal(err)
	}
	admin := DepartedRelease{
		Table: "drive_private_storage_states", Tenant: "acme", Owner: "ada", Reason: DepartedAdmin,
		Actor: "root", AuthTime: now, AMR: []string{"pwd", "otp"},
	}
	if _, err := admin.validate(); err != nil {
		t.Fatal(err)
	}
	malas := map[string]DepartedRelease{
		"mail":                {Table: "mail_private_storage_states", Tenant: "acme", Owner: "ada", Reason: DepartedAccountDeleted},
		"otra tabla":          {Table: "accounts", Tenant: "acme", Owner: "ada", Reason: DepartedAccountDeleted},
		"inyección":           {Table: "x_private_storage_states;DROP", Tenant: "acme", Owner: "ada", Reason: DepartedAccountDeleted},
		"esquema":             {Table: "public.calendar_private_storage_states", Tenant: "acme", Owner: "ada", Reason: DepartedAccountDeleted},
		"tenant":              {Table: "calendar_private_storage_states", Tenant: "Acme!", Owner: "ada", Reason: DepartedAccountDeleted},
		"sin dueño":           {Table: "calendar_private_storage_states", Tenant: "acme", Reason: DepartedAccountDeleted},
		"motivo":              {Table: "calendar_private_storage_states", Tenant: "acme", Owner: "ada", Reason: "merge"},
		"admin sin actor":     {Table: "calendar_private_storage_states", Tenant: "acme", Owner: "ada", Reason: DepartedAdmin, AuthTime: now},
		"admin sin identidad": {Table: "calendar_private_storage_states", Tenant: "acme", Owner: "ada", Reason: DepartedAdmin, Actor: "root"},
		"actor sin admin":     {Table: "calendar_private_storage_states", Tenant: "acme", Owner: "ada", Reason: DepartedAccountClosed, Actor: "root"},
		"identidad sin admin": {Table: "calendar_private_storage_states", Tenant: "acme", Owner: "ada", Reason: DepartedAccountClosed, AuthTime: now},
		"amr sin admin":       {Table: "calendar_private_storage_states", Tenant: "acme", Owner: "ada", Reason: DepartedAccountClosed, AMR: []string{"pwd"}},
		"amr vacío":           {Table: "calendar_private_storage_states", Tenant: "acme", Owner: "ada", Reason: DepartedAdmin, Actor: "root", AuthTime: now, AMR: []string{""}},
	}
	for nombre, r := range malas {
		if _, err := r.validate(); !errors.Is(err, ErrPrivateStorageScope) {
			t.Errorf("%s: se aceptó %+v", nombre, r)
		}
	}
}

// Las personas que el listado deja fuera se validan como las demás antes de
// llegar a SQL, y su número tiene tope.
//
// VISTO EN ROJO (2026-12-13): sin validarlas, una vacía llegaba a la consulta
// (aquí, a una transacción nil: pánico).
func TestLasPersonasExcluidasSeValidan(t *testing.T) {
	const tabla = "calendar_private_storage_states"
	muchas := make([]string, maxExcludedOwners+1)
	for i := range muchas {
		muchas[i] = "x"
	}
	for nombre, excluir := range map[string][]string{
		"vacía":   {"ada", ""},
		"con NUL": {"a\x00b"},
		"de más":  muchas,
	} {
		_, err := RetainedPrivateStorageIn(t.Context(), nil, tabla, RetainedFilter{Tenant: "acme", Limit: 10, ExcludeOwners: excluir})
		if !errors.Is(err, ErrPrivateStorageScope) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
}
