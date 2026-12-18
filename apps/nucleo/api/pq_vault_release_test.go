// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqc"
)

// Vaciar con la época que se vio (WithPQVaultRelease) suelta la fuente del Drive en
// la misma petición (ADR 0091, D17): la época viaja con su confirmación, solo al
// vaciar, solo en el Drive, y los rechazos de soltar llegan con los errores de
// siempre (ErrReautenticacion, ErrFuenteCambiada).
//
// VISTO EN ROJO (2026-12-13): sin `release` en el cuerpo, el vaciado con época no la
// mandaba; sin traducir los rechazos, el 401 y el 409 llegaban como *Error.
func TestVaciarConLaEpocaSueltaLaFuenteEnElMismoPaso(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "drive"}
	const epoca = "12345678-1234-4234-8234-123456789abc"
	var cuerpos []map[string]any
	respuesta := http.StatusOK
	codigo := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/v1/pq-vault/"+scope.Product+"/keys" {
			t.Errorf("petición %s %s", r.Method, r.URL.Path)
		}
		var cuerpo map[string]any
		_ = json.NewDecoder(r.Body).Decode(&cuerpo)
		cuerpos = append(cuerpos, cuerpo)
		if respuesta != http.StatusOK {
			w.WriteHeader(respuesta)
			_, _ = w.Write([]byte(`{"error":{"code":"` + codigo + `"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"vault_id":"!pqv_` + "AAAAAAAAAAAAAAAAAAAAAAAAAA" + `","version":2}`))
	}))
	defer server.Close()
	d := NewDrive(server.URL, nil, nil)
	envoltorio := envoltorioDePrueba(t, scope)
	visto := &PQVaultExpect{VaultID: "!pqv_BBBBBBBBBBBBBBBBBBBBBBBBBB", Version: 7}
	suelta := WithPQVaultRelease(t.Context(), epoca)

	if _, err := d.PutPQVaultKey(suelta, scope, envoltorio, true, visto); err != nil {
		t.Fatal(err)
	}
	release, _ := cuerpos[len(cuerpos)-1]["release"].(map[string]any)
	if release["epoch"] != epoca || release["discard_private_writes"] != true || cuerpos[len(cuerpos)-1]["reset"] != true {
		t.Fatalf("el vaciado no soltó la época vista: %+v", cuerpos[len(cuerpos)-1])
	}
	// Sin época, el vaciado de siempre; sin vaciar (la clave de firma que se añade
	// al abrir), nunca se suelta nada aunque el contexto la lleve.
	for _, tc := range []struct {
		nombre string
		ctx    *PQVaultExpect
		con    bool
	}{{"sin época", visto, false}, {"sin vaciar", nil, true}} {
		ctx := t.Context()
		if tc.con {
			ctx = suelta
		}
		if _, err := d.PutPQVaultKey(ctx, scope, envoltorio, true, tc.ctx); err != nil {
			t.Fatal(tc.nombre, err)
		}
		if _, hay := cuerpos[len(cuerpos)-1]["release"]; hay {
			t.Fatalf("%s: soltó la fuente: %+v", tc.nombre, cuerpos[len(cuerpos)-1])
		}
	}
	// Los rechazos de soltar, con los errores de soltar; los de la bóveda, los suyos.
	for _, tc := range []struct {
		status int
		code   string
		quiero func(error) bool
	}{
		{http.StatusUnauthorized, "insufficient_user_authentication", func(err error) bool { return errors.Is(err, ErrReautenticacion) }},
		{http.StatusConflict, "private_storage_release_stale", func(err error) bool { return errors.Is(err, ErrFuenteCambiada) }},
		{http.StatusConflict, CodePQVaultChanged, func(err error) bool { return IsPQVaultCode(err, CodePQVaultChanged) }},
		// VISTO EN ROJO (2026-12-13) sin traducir el 503 de una fusión: «503
		// private_storage_admission_closed: HTTP 503 Service Unavailable en …».
		{http.StatusServiceUnavailable, "private_storage_admission_closed", func(err error) bool { return errors.Is(err, ErrFusionEnCurso) }},
	} {
		respuesta, codigo = tc.status, tc.code
		if _, err := d.PutPQVaultKey(suelta, scope, envoltorio, true, visto); !tc.quiero(err) {
			t.Fatalf("%d %s: %v", tc.status, tc.code, err)
		}
	}
	// Otro producto, o una época que no lo es: no se pide nada.
	antes := len(cuerpos)
	notas := storage.Scope{Tenant: "acme", Subject: "alice", Product: "notes"}
	if _, err := d.PutPQVaultKey(suelta, notas, envoltorioDePrueba(t, notas), true, visto); !errors.Is(err, storage.ErrRecord) {
		t.Fatal("soltar fuera del Drive:", err)
	}
	if _, err := d.PutPQVaultKey(WithPQVaultRelease(t.Context(), "no-es-una-época"), scope, envoltorio, true, visto); !errors.Is(err, storage.ErrRecord) {
		t.Fatal("una época que no lo es:", err)
	}
	if len(cuerpos) != antes {
		t.Fatalf("se pidió vaciar sin poder soltar: %+v", cuerpos[antes:])
	}
}

// Un services/drive anterior a D17 no conoce `release` y contesta 400 bad_request sin
// tocar nada. Ahí se vacía como antes: se suelta la misma época por su ruta y se vacía
// después con lo mismo visto. Sin esto, una app nueva frente a ese servidor (un
// despliegue a medias, una vuelta atrás) se quedaba sin «Vaciar» del Drive.
//
// VISTO EN ROJO (2026-12-13) sin el camino de dos pasos: «soltar sin identificación
// reciente: HTTP 400 Bad Request en …/api/v1/pq-vault/drive/keys».
func TestVaciarContraUnServicioAnteriorSueltaPorSuRutaYVacia(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "drive"}
	const epoca = "12345678-1234-4234-8234-123456789abc"
	now := time.Now()
	soltar := http.StatusOK
	var pasos []string
	var vaciados []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/pq-vault/drive/keys":
			var cuerpo map[string]any
			_ = json.NewDecoder(r.Body).Decode(&cuerpo)
			if _, hay := cuerpo["release"]; hay {
				// Como DecodeJSONLimit con DisallowUnknownFields en el manejador de antes.
				pasos = append(pasos, "vaciar+soltar")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":{"code":"bad_request"}}`))
				return
			}
			pasos = append(pasos, "vaciar")
			vaciados = append(vaciados, cuerpo)
			_, _ = w.Write([]byte(`{"vault_id":"!pqv_AAAAAAAAAAAAAAAAAAAAAAAAAA","version":8}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/private-storage/migration":
			pasos = append(pasos, "leer")
			_ = json.NewEncoder(w).Encode(storage.LegacyMigrationState{Scope: scope, Mode: "frozen", Epoch: epoca, StartedAt: &now, Rows: 3})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/private-storage/migration/release":
			pasos = append(pasos, "soltar")
			if soltar != http.StatusOK {
				w.WriteHeader(soltar)
				_, _ = w.Write([]byte(`{"error":{"code":"insufficient_user_authentication"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"mode":"legacy","released_epoch":"` + epoca + `"}`))
		default:
			t.Errorf("petición %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()
	d := NewDrive(server.URL, nil, nil)
	visto := &PQVaultExpect{VaultID: "!pqv_BBBBBBBBBBBBBBBBBBBBBBBBBB", Version: 7}
	suelta := WithPQVaultRelease(t.Context(), epoca)

	// Soltar por la ruta de antes pide identificarse: no se vacía nada.
	soltar = http.StatusUnauthorized
	if _, err := d.PutPQVaultKey(suelta, scope, envoltorioDePrueba(t, scope), true, visto); !errors.Is(err, ErrReautenticacion) {
		t.Fatal("soltar sin identificación reciente:", err)
	}
	if want := []string{"vaciar+soltar", "leer", "soltar"}; !slices.Equal(pasos, want) {
		t.Fatalf("pasos %v, quiero %v", pasos, want)
	}
	pasos = nil
	soltar = http.StatusOK
	state, err := d.PutPQVaultKey(suelta, scope, envoltorioDePrueba(t, scope), true, visto)
	if err != nil {
		t.Fatal("vaciar contra un servicio anterior:", err)
	}
	if want := []string{"vaciar+soltar", "leer", "soltar", "vaciar"}; !slices.Equal(pasos, want) {
		t.Fatalf("pasos %v, quiero %v", pasos, want)
	}
	expect, _ := vaciados[0]["expect"].(map[string]any)
	if state.VaultID == "" || vaciados[0]["reset"] != true || expect["vault_id"] != visto.VaultID || expect["version"] != float64(visto.Version) {
		t.Fatalf("el vaciado no fue contra lo visto: %+v", vaciados[0])
	}
}

func envoltorioDePrueba(t *testing.T, scope storage.Scope) recoverywrap.PQVaultWrapper {
	t.Helper()
	id, err := pqc.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	auk := make([]byte, recoverywrap.UnlockKeyLen)
	envoltorio, err := recoverywrap.WrapPQVault(auk, scope.Tenant, scope.Product, scope.Subject, recoverywrap.PQVaultSecret{
		V: recoverywrap.PQVaultVersion, Profile: id.Profile(), Identity: id.String(),
		OwnerKey: base64.StdEncoding.EncodeToString(make([]byte, 32)),
	})
	if err != nil {
		t.Fatal(err)
	}
	return envoltorio
}
