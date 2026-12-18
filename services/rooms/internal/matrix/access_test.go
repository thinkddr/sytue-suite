// SPDX-License-Identifier: Apache-2.0
package matrix

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
)

func TestAccountWithdrawalLocksBeforeDeviceDeletionAndScopesReactivation(t *testing.T) {
	human := "@sytue_" + subject + ":matrix.sytue.eu"
	scoped := "@sytue_storage_drive_acme_" + subject + ":matrix.sytue.eu"
	orphan := "@sytue_storage_mail_beta_" + subject + ":matrix.sytue.eu"
	calls := map[string][]string{}
	enumerations := 0
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		base := "/_synapse/admin/v2/users/"
		if r.URL.Path == "/_synapse/admin/v2/users" {
			enumerations++
			if r.URL.Query().Get("locked") != "true" {
				t.Error("retry pagination excludes locked identities")
			}
			encode(t, w, map[string]any{"users": []map[string]string{{"name": human}, {"name": scoped}, {"name": orphan}, {"name": "@sytue_storage_mail_acme_other:matrix.sytue.eu"}}})
			return
		}
		mxid := strings.TrimPrefix(r.URL.Path, base)
		if strings.HasPrefix(r.URL.Path, "/_synapse/admin/v1/suspend/") {
			mxid = strings.TrimPrefix(r.URL.Path, "/_synapse/admin/v1/suspend/")
			var body map[string]bool
			_ = json.NewDecoder(r.Body).Decode(&body)
			label := "suspend"
			if !body["suspend"] {
				label = "resume"
			}
			calls[mxid] = append(calls[mxid], label)
			encode(t, w, map[string]any{})
			return
		}
		if strings.HasSuffix(mxid, "/devices") {
			mxid = strings.TrimSuffix(mxid, "/devices")
			calls[mxid] = append(calls[mxid], "devices")
			encode(t, w, map[string]any{"devices": []map[string]string{{"device_id": "ARTIFICIAL_A"}, {"device_id": "ARTIFICIAL_B"}}, "total": 2})
			return
		}
		if strings.HasSuffix(mxid, "/delete_devices") {
			mxid = strings.TrimSuffix(mxid, "/delete_devices")
			calls[mxid] = append(calls[mxid], "delete")
			var body struct {
				Devices []string `json:"devices"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if !slices.Equal(body.Devices, []string{"ARTIFICIAL_A", "ARTIFICIAL_B"}) {
				t.Error("incomplete token retirement")
			}
			encode(t, w, map[string]any{})
			return
		}
		if r.Method == http.MethodGet {
			calls[mxid] = append(calls[mxid], "get")
			encode(t, w, map[string]any{"name": mxid, "admin": false})
			return
		}
		if r.Method != http.MethodPut || !strings.HasPrefix(r.URL.Path, base) {
			t.Error("unexpected destructive account operation")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var body map[string]json.RawMessage
		_ = json.NewDecoder(r.Body).Decode(&body)
		if len(body) != 2 || string(body["logout_devices"]) != "false" {
			t.Error("access control touched profile, SSSS, password or recovery data")
		}
		label := "lock"
		if string(body["locked"]) == "false" {
			label = "unlock"
		}
		calls[mxid] = append(calls[mxid], label)
		encode(t, w, map[string]any{})
	})
	if err := c.SetAccountAccess(t.Context(), subject, "suspended"); err != nil {
		t.Fatal(err)
	}
	for _, mxid := range []string{human, scoped, orphan} {
		if !slices.Equal(calls[mxid], []string{"get", "lock", "suspend", "devices", "delete"}) {
			t.Fatal("unsafe access withdrawal order", mxid, calls[mxid])
		}
	}
	calls = map[string][]string{}
	if err := c.SetAccountAccess(t.Context(), subject, "active"); err != nil {
		t.Fatal(err)
	}
	if enumerations != 1 || len(calls) != 1 || !slices.Equal(calls[human], []string{"get", "resume", "unlock"}) {
		t.Fatal("global activation reopened tenant-scoped identities", calls)
	}
}

func TestStorageWithdrawalRetiresOrphansEvenWithoutLegacyHuman(t *testing.T) {
	scoped := "@sytue_storage_drive_acme_" + subject + ":matrix.sytue.eu"
	locked, deleted := false, false
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/_synapse/admin/v2/users" {
			encode(t, w, map[string]any{"users": []map[string]string{{"name": scoped}}})
			return
		}
		if strings.Contains(r.URL.Path, "@sytue_"+subject+":") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/devices") {
			if !locked {
				t.Error("listed before account lock")
			}
			encode(t, w, map[string]any{"devices": []map[string]string{{"device_id": "ARTIFICIAL"}}, "total": 1})
			return
		}
		if strings.HasSuffix(r.URL.Path, "/delete_devices") {
			deleted = true
			encode(t, w, map[string]any{})
			return
		}
		if strings.Contains(r.URL.Path, "/suspend/") {
			encode(t, w, map[string]any{})
			return
		}
		if r.Method == http.MethodGet {
			encode(t, w, map[string]any{"name": scoped, "admin": false})
			return
		}
		locked = true
		encode(t, w, map[string]any{})
	})
	if err := c.SetAccountAccess(t.Context(), subject, "deleted"); err != nil || !locked || !deleted {
		t.Fatal("missing human hid isolated storage", err)
	}
}

func TestStorageWithdrawalFailsClosedOnIncompleteDevicesAndSafeProviderErrors(t *testing.T) {
	for _, fixture := range []string{"{}", `{"devices":[],"total":1}`, `{"devices":[{"device_id":"same"},{"device_id":"same"}],"total":2}`, `{"devices":[{"device_id":""}],"total":1}`, "unavailable"} {
		t.Run(fixture, func(t *testing.T) {
			scoped := "@sytue_storage_drive_acme_" + subject + ":matrix.sytue.eu"
			deletes := 0
			c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.URL.Path == "/_synapse/admin/v2/users":
					encode(t, w, map[string]any{"users": []map[string]string{{"name": scoped}}})
				case strings.HasSuffix(r.URL.Path, "/devices"):
					if fixture == "unavailable" {
						http.Error(w, "provider-secret-fixture", http.StatusServiceUnavailable)
					} else {
						_, _ = w.Write([]byte(fixture))
					}
				case strings.HasSuffix(r.URL.Path, "/delete_devices"):
					deletes++
					encode(t, w, map[string]any{})
				case r.Method == http.MethodGet:
					encode(t, w, map[string]any{"name": scoped, "admin": false})
				default:
					encode(t, w, map[string]any{})
				}
			})
			err := c.RevokeStorageAccess(t.Context(), subject, "acme")
			if !errors.Is(err, domain.ErrMatrixUnavailable) || strings.Contains(err.Error(), "secret") || deletes != 0 {
				t.Fatal("incomplete revocation acknowledged", err)
			}
		})
	}
}

// Rooms dejó de abrir Matrix a los productos retirados (ADR 0091), pero sus
// identidades de almacenamiento siguen en Synapse, con sesión abierta en apps
// antiguas. Suspender una cuenta tiene que bloquearlas igual: la revocación recorre
// el catálogo entero (products.txt), no la lista de los que siguen en Matrix.
//
// VISTO EN ROJO (2026-12-06): «la suspensión dejó sin bloquear 13 de 15
// identidades» (con storageIdentity exigiendo storage.ProductoConMatrix).
func TestLaRevocacionBloqueaTambienLosProductosRetirados(t *testing.T) {
	products := storage.Products()
	users := make([]map[string]string, 0, len(products))
	pendientes := map[string]bool{}
	for _, product := range products {
		mxid := "@sytue_storage_" + product + "_acme_" + subject + ":matrix.sytue.eu"
		users = append(users, map[string]string{"name": mxid})
		pendientes[mxid] = true
	}
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		const base = "/_synapse/admin/v2/users/"
		switch {
		case r.URL.Path == "/_synapse/admin/v2/users":
			encode(t, w, map[string]any{"users": users})
		case strings.Contains(r.URL.Path, "@sytue_"+subject+":"):
			w.WriteHeader(http.StatusNotFound)
		case strings.HasPrefix(r.URL.Path, "/_synapse/admin/v1/suspend/"):
			encode(t, w, map[string]any{})
		case strings.HasSuffix(r.URL.Path, "/devices"):
			encode(t, w, map[string]any{"devices": []map[string]string{}, "total": 0})
		case r.Method == http.MethodGet:
			encode(t, w, map[string]any{"name": strings.TrimPrefix(r.URL.Path, base), "admin": false})
		case r.Method == http.MethodPut:
			var body map[string]bool
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["locked"] {
				delete(pendientes, strings.TrimPrefix(r.URL.Path, base))
			}
			encode(t, w, map[string]any{})
		default:
			t.Errorf("operación inesperada: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	if err := c.SetAccountAccess(t.Context(), subject, "suspended"); err != nil {
		t.Fatal(err)
	}
	if len(pendientes) != 0 {
		t.Fatalf("la suspensión dejó sin bloquear %d de %d identidades: %v", len(pendientes), len(users), pendientes)
	}
}

// Rooms no bloquea nunca a un administrador de Synapse: setUserAccess contesta
// 409 antes de cualquier PUT. Pero la activación con la que Sytue ID compensa esa
// suspensión fallida también pasaba por ahí y chocaba con el mismo 409, para
// siempre: el espejo de Rooms se quedaba denegado con la cuenta activa en Sytue
// ID. Desbloquear a un administrador que no está bloqueado ni suspendido no tiene
// nada que deshacer y vale como hecho; si lo está (no lo hizo Rooms) o Synapse no
// dice cómo está, sigue siendo un conflicto.
//
// VISTO EN ROJO (2026-12-13): con el código anterior, «activar a un administrador
// sin bloquear: chat: conflicto (nombre o estado), quiere <nil>»; dando por hecho
// todo desbloqueo de un administrador, los tres «activar a un administrador que
// otro bloqueó / suspendió / sin saber si está bloqueado» salían <nil>.
func TestDesbloquearAUnAdministradorSinBloquearNoHaceNada(t *testing.T) {
	human := "@sytue_" + subject + ":matrix.sytue.eu"
	casos := []struct {
		nombre string
		cuenta map[string]any
		estado string
		quiere error
	}{
		{"activar a un administrador sin bloquear", map[string]any{"name": human, "admin": true, "locked": false, "suspended": false}, "active", nil},
		{"suspender a un administrador", map[string]any{"name": human, "admin": true, "locked": false, "suspended": false}, "suspended", domain.ErrConflict},
		{"activar a un administrador que otro bloqueó", map[string]any{"name": human, "admin": true, "locked": true, "suspended": false}, "active", domain.ErrConflict},
		{"activar a un administrador que otro suspendió", map[string]any{"name": human, "admin": true, "locked": false, "suspended": true}, "active", domain.ErrConflict},
		{"activar a un administrador sin saber si está bloqueado", map[string]any{"name": human, "admin": true}, "active", domain.ErrConflict},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			cliente := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet && r.URL.Path == "/_synapse/admin/v2/users/"+human {
					encode(t, w, c.cuenta)
					return
				}
				t.Errorf("a un administrador no se le toca nada: %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusBadRequest)
			})
			err := cliente.SetAccountAccess(t.Context(), subject, c.estado)
			if c.quiere == nil && err != nil || c.quiere != nil && !errors.Is(err, c.quiere) {
				t.Fatalf("%s: %v, quiere %v", c.nombre, err, c.quiere)
			}
		})
	}
}
