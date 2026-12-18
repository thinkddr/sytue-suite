// SPDX-License-Identifier: Apache-2.0
package pg

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// txSinTocar es una transacción que no se debe usar: quien valida antes de ir a la
// base no llega a ella. Cualquier sentencia se cuenta y falla; el resto de pgx.Tx
// (nil) haría saltar un pánico.
type txSinTocar struct {
	pgx.Tx
	usada *int
}

var errTocada = errors.New("se usó la transacción")

func (t txSinTocar) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	*t.usada++
	return pgconn.CommandTag{}, errTocada
}

func (t txSinTocar) Query(context.Context, string, ...any) (pgx.Rows, error) {
	*t.usada++
	return nil, errTocada
}

func (t txSinTocar) QueryRow(context.Context, string, ...any) pgx.Row {
	*t.usada++
	return filaQueFalla{}
}

type filaQueFalla struct{}

func (filaQueFalla) Scan(...any) error { return errTocada }

// La purga de lo muerto de quien no vuelve solo admite sus cuatro motivos: una
// cuenta borrada por su titular, la misma ya anonimizada, una supresión RGPD y la
// purga del tenant. Los de la suelta que dejan a la persona con vuelta (ex
// miembro, cuenta cerrada, administración) no borran nada aunque ya no sea
// miembro. Mail, fuera. Y nada de eso llega a la transacción.
//
// VISTO EN ROJO (2026-12-13): validando con la lista de la suelta (departedReasons)
// en vez de la suya, membership_removed, account_closed y admin se aceptaban. Y
// quitando la validación de PurgeDepartedDeadPrivateStorage (dejando solo la
// comprobación de tx nil), los ocho casos malos llegaban a la transacción.
func TestLaPurgaDeQuienNoVuelveSoloConSusMotivos(t *testing.T) {
	for _, motivo := range []string{DepartedAccountDeleted, DepartedAccountPurged, DepartedErasure, DepartedTenantPurge} {
		r := DepartedPurge{Table: "photos_private_storage_states", Tenant: "acme", Owner: "ada", Reason: motivo}
		if _, err := r.validate(); err != nil {
			t.Errorf("%s: %v", motivo, err)
		}
	}
	malas := map[string]DepartedPurge{
		"ex miembro":     {Table: "notes_private_storage_states", Tenant: "acme", Owner: "ada", Reason: DepartedMembershipRemoved},
		"cuenta cerrada": {Table: "notes_private_storage_states", Tenant: "acme", Owner: "ada", Reason: DepartedAccountClosed},
		"administración": {Table: "notes_private_storage_states", Tenant: "acme", Owner: "ada", Reason: DepartedAdmin},
		"sin motivo":     {Table: "notes_private_storage_states", Tenant: "acme", Owner: "ada"},
		"mail":           {Table: "mail_private_storage_states", Tenant: "acme", Owner: "ada", Reason: DepartedErasure},
		"otra tabla":     {Table: "notes_private_storage_snapshot", Tenant: "acme", Owner: "ada", Reason: DepartedErasure},
		"tenant":         {Table: "notes_private_storage_states", Tenant: "Acme!", Owner: "ada", Reason: DepartedErasure},
		"sin dueño":      {Table: "notes_private_storage_states", Tenant: "acme", Reason: DepartedErasure},
	}
	for nombre, r := range malas {
		if _, err := r.validate(); !errors.Is(err, ErrPrivateStorageScope) {
			t.Errorf("%s: se aceptó %+v", nombre, r)
		}
		usada := 0
		if _, err := PurgeDepartedDeadPrivateStorage(t.Context(), txSinTocar{usada: &usada}, r); !errors.Is(err, ErrPrivateStorageScope) || usada != 0 {
			t.Errorf("%s: llegó a la transacción (%d sentencias): %v", nombre, usada, err)
		}
	}
}

// Los motivos que exige el SQL son los mismos que valida Go, en los dos sitios
// donde se comprueban (la llave y la función), y los que saltan `alive_if` son
// exactamente los de quien no vuelve: un motivo que Go acepta y el SQL no daría un
// 22023 en cada purga, y uno que saltara `alive_if` sin estar en la lista de Go
// borraría lo vivo de alguien con vuelta.
//
// VISTO EN ROJO (2026-12-13): sin account_purged en el NOT IN de
// sytue_merge_row_dead, y aparte sin él en la lista de la llave.
func TestLosMotivosDelSQLSonLosDeGo(t *testing.T) {
	lista := func(re string) []string {
		m := regexp.MustCompile(re).FindSubmatch(privateStorageMergePurgeV1)
		if m == nil {
			t.Fatalf("no está %s", re)
		}
		partes := strings.Split(string(m[1]), ",")
		out := make([]string, 0, len(partes))
		for _, v := range partes {
			out = append(out, strings.Trim(v, "'"))
		}
		slices.Sort(out)
		return out
	}
	quiero := slices.Sorted(slices.Values(departedPurgeReasons))
	if got := lista(`coalesce\(k->>4,''\) NOT IN \(([^)]*)\)`); !slices.Equal(got, quiero) {
		t.Errorf("la llave acepta %v; Go %v", got, quiero)
	}
	if got := lista(`reason NOT IN \(([^)]*)\)`); !slices.Equal(got, quiero) {
		t.Errorf("la función acepta %v; Go %v", got, quiero)
	}
	sinVuelta := slices.Sorted(slices.Values(departedNoReturnReasons))
	if got := lista(`sytue_departed_purging\(tabla,t,o\),''\) NOT IN \(([^)]*)\)`); !slices.Equal(got, sinVuelta) {
		t.Errorf("alive_if se salta con %v; Go %v", got, sinVuelta)
	}
	for _, m := range departedNoReturnReasons {
		if m == DepartedAccountDeleted || !slices.Contains(departedPurgeReasons, m) {
			t.Errorf("%s no puede saltar alive_if", m)
		}
	}
}

// Con una retención legal activa sobre la persona o sobre todo el tenant, la purga
// de quien no vuelve no borra nada: lo mira en la base, con la fila de estado ya
// bloqueada y ANTES de armar la llave que abre la política y el guardián.
//
// VISTO EN ROJO (2026-12-13): quitando la consulta a legal_holds de la función, y
// aparte moviéndola detrás del set_config de la llave.
func TestLaPurgaDeQuienNoVuelveRespetaLasRetencionesLegales(t *testing.T) {
	borra := regexp.MustCompile(`(?s)FUNCTION sytue_private_storage_purge_departed\(.*?\nEND;`).Find(privateStorageMergePurgeV1)
	retencion := bytes.Index(borra, []byte("FROM public.legal_holds h WHERE h.tenant=$1 AND h.released_at IS NULL AND (h.subject IS NULL OR h.subject=$2)"))
	bloqueo := bytes.Index(borra, []byte("FOR UPDATE"))
	llave := bytes.Index(borra, []byte("set_config('app.departed_purge',jsonb_build_array"))
	if bloqueo < 0 || retencion <= bloqueo || llave <= retencion {
		t.Fatalf("bloqueo %d, retención %d, llave %d", bloqueo, retencion, llave)
	}
	if !bytes.Contains(borra[retencion:llave], []byte("MESSAGE='private_storage_purge_held'")) {
		t.Errorf("la retención no detiene la purga")
	}
}

// Solo el PST03 de la propia purga es «la fuente sigue retenida», que quien purga
// se salta. Cualquier otro PST03 (la purga de la fusión cerrada, la valla de
// admisión) es un error de verdad.
//
// VISTO EN ROJO (2026-12-13): traduciendo por el código y no por el mensaje, el
// PST03 de la admisión cerrada salía como ErrPrivateStorageStillRetained, que la
// purga del tenant se habría tragado sin anotarlo.
func TestSoloElPST03DeLaPurgaEsRetenida(t *testing.T) {
	retenida := &pgconn.PgError{Code: "PST03", Message: "private_storage_purge_retained"}
	if !errors.Is(mapDepartedPurgeError(fmt.Errorf("envuelto: %w", retenida)), ErrPrivateStorageStillRetained) {
		t.Fatal("la fuente retenida no se traduce")
	}
	retencion := &pgconn.PgError{Code: "PST03", Message: "private_storage_purge_held"}
	if got := mapDepartedPurgeError(retencion); !errors.Is(got, ErrPrivateStorageLegalHold) || errors.Is(got, ErrPrivateStorageStillRetained) {
		t.Fatalf("la retención legal sale como %v", got)
	}
	for _, otro := range []*pgconn.PgError{
		{Code: "PST03", Message: "scope admission closed or retired"},
		{Code: "PST03", Message: "private_storage_merge_purge_closed"},
		{Code: "PST01", Message: "private_storage_purge_retained"},
		{Code: "PST01", Message: "private_storage_purge_held"},
	} {
		if got := mapDepartedPurgeError(otro); errors.Is(got, ErrPrivateStorageStillRetained) || errors.Is(got, ErrPrivateStorageLegalHold) || !errors.Is(got, otro) {
			t.Errorf("%s %q: %v", otro.Code, otro.Message, got)
		}
	}
}

// Los listados de lo muerto y de lo retenido validan con la misma regla antes de
// tocar la transacción. Excluir personas no tiene sentido en el de lo muerto: se
// borra lo muerto de todas o de una. La página siguiente (AfterOwner) solo existe
// dentro de un tenant y en orden: sin tenant, o barajado, no sabría dónde sigue.
//
// VISTO EN ROJO (2026-12-13): sin rechazar ExcludeOwners, el listado de lo muerto
// llegaba a la transacción; y sin exigir Tenant ni prohibir Shuffle con
// AfterOwner, los dos listados se la aceptaban.
func TestLosListadosValidanAntes(t *testing.T) {
	const tabla = "calendar_private_storage_states"
	comunes := map[string]RetainedFilter{
		"sin tope":               {Tenant: "acme"},
		"tope de más":            {Tenant: "acme", Limit: 10001},
		"tenant":                 {Tenant: "Acme!", Limit: 10},
		"persona":                {Owner: "a\x00b", Limit: 10},
		"página sin tenant":      {Owner: "ada", AfterOwner: "ada", Limit: 10},
		"página barajada":        {Tenant: "acme", AfterOwner: "ada", Shuffle: true, Limit: 10},
		"página tras nadie":      {Tenant: "acme", AfterOwner: "a\x00b", Limit: 10},
		"excluir a nadie":        {Tenant: "acme", Limit: 10, ExcludeOwners: []string{""}},
		"página tras uno enorme": {Tenant: "acme", AfterOwner: strings.Repeat("a", 1025), Limit: 10},
	}
	for nombre, filtro := range comunes {
		usada := 0
		if _, err := DeadPrivateStorageIn(t.Context(), txSinTocar{usada: &usada}, tabla, filtro); !errors.Is(err, ErrPrivateStorageScope) || usada != 0 {
			t.Errorf("lo muerto, %s: %v (%d sentencias)", nombre, err, usada)
		}
		usada = 0
		if _, err := RetainedPrivateStorageIn(t.Context(), txSinTocar{usada: &usada}, tabla, filtro); !errors.Is(err, ErrPrivateStorageScope) || usada != 0 {
			t.Errorf("lo retenido, %s: %v (%d sentencias)", nombre, err, usada)
		}
	}
	usada := 0
	if _, err := DeadPrivateStorageIn(t.Context(), txSinTocar{usada: &usada}, tabla, RetainedFilter{Tenant: "acme", Limit: 10, ExcludeOwners: []string{"ada"}}); !errors.Is(err, ErrPrivateStorageScope) || usada != 0 {
		t.Errorf("lo muerto excluyendo: %v", err)
	}
	if _, err := DeadPrivateStorageIn(t.Context(), txSinTocar{usada: &usada}, "mail_private_storage_states", RetainedFilter{Limit: 10}); !errors.Is(err, ErrPrivateStorageScope) || usada != 0 {
		t.Errorf("mail: %v", err)
	}
	// Una página bien pedida sí llega a la base.
	if _, err := DeadPrivateStorageIn(t.Context(), txSinTocar{usada: &usada}, tabla, RetainedFilter{Tenant: "acme", AfterOwner: "ada", Limit: 10}); !errors.Is(err, errTocada) || usada != 1 {
		t.Errorf("página válida: %v (%d sentencias)", err, usada)
	}
}

// Las dos puertas del borrado de quien no vuelve —la política y el guardián
// inmutable de las capturas— vuelven a mirar que la fila esté muerta. La llave
// sola, o la fila de estado en legacy sola, no bastan: el plan aceptado de Photos
// (alive_if) sigue vivo en legacy, y lo decide sytue_merge_row_dead.
//
// VISTO EN ROJO (2026-12-13): quitando sytue_merge_row_dead de la política
// departed_dead_purge, y aparte del guardián v2 (dejando solo
// sytue_dead_purge_open), cada una por separado.
func TestLasDosPuertasDeQuienNoVuelveMiranLaFila(t *testing.T) {
	politica := regexp.MustCompile(`CREATE POLICY departed_dead_purge ON %s FOR DELETE USING \([^\n]*\)'`).Find(privateStorageMergePurgeV1)
	if politica == nil {
		t.Fatal("no está la política departed_dead_purge")
	}
	for _, hace := range []string{"sytue_departed_purging(", "sytue_merge_row_dead(", "app.departed_purge"} {
		if !bytes.Contains(politica, []byte(hace)) {
			t.Errorf("la política no mira %s: %s", hace, politica)
		}
	}
	guardian := regexp.MustCompile(`(?s)FUNCTION sytue_private_storage_snapshot_immutable_v2\(\).*?\nEND;`).Find(privateStorageMergePurgeV1)
	abre := bytes.Index(guardian, []byte("sytue_dead_purge_open("))
	if abre < 0 || !bytes.Contains(guardian[abre:], []byte("sytue_merge_row_dead(")) {
		t.Errorf("el guardián v2 deja borrar sin mirar la fila: %s", guardian)
	}
	borra := regexp.MustCompile(`(?s)FUNCTION sytue_private_storage_purge_departed\(.*?\nEND;`).Find(privateStorageMergePurgeV1)
	if !bytes.Contains(borra, []byte("FOR UPDATE")) || !bytes.Contains(borra, []byte("<>'legacy'")) {
		t.Errorf("la purga de quien no vuelve no bloquea ni comprueba la fila de estado: %s", borra)
	}
}

// Toda función que la subida crea, la bajada la quita: si no, una bajada deja
// funciones que nombran tablas y GUC que ya no existen, y la siguiente subida las
// pisa sin decir nada.
//
// VISTO EN ROJO (2026-12-13): sin el DROP de sytue_departed_purge_key en la bajada.
func TestLaBajadaQuitaTodasLasFunciones(t *testing.T) {
	creadas := regexp.MustCompile(`CREATE OR REPLACE FUNCTION ([a-z_0-9]+)\(`).FindAllSubmatch(privateStorageMergePurgeV1, -1)
	if len(creadas) < 10 {
		t.Fatalf("solo %d funciones en la subida", len(creadas))
	}
	for _, m := range creadas {
		if !bytes.Contains(privateStorageMergePurgeDownV1, []byte("DROP FUNCTION IF EXISTS "+string(m[1])+"(")) {
			t.Errorf("la bajada no quita %s", m[1])
		}
	}
}
