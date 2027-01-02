// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	photoView "git.sytue.eu/sytue/one/apps/fyne/apps/photos"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/auth/authtest"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvaulttest"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/vaultfiles"
)

const raizBovedaPrueba = "0b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5e60"

type fuenteDriveMigrada struct {
	mu    sync.Mutex
	state storage.LegacyMigrationState
}

func (f *fuenteDriveMigrada) PrivateStorageState(context.Context, storage.Scope) (storage.LegacyMigrationState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.state, nil
}

func (f *fuenteDriveMigrada) BeginPrivateStorageMigration(_ context.Context, s storage.Scope, epoch string) (storage.LegacyMigrationState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.state.Mode == "legacy" {
		now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
		f.state = storage.LegacyMigrationState{Scope: s, Mode: "frozen", Epoch: epoch, StartedAt: &now, Rows: 1}
	}
	return f.state, nil
}

func (f *fuenteDriveMigrada) PrivateStorageSourcePage(_ context.Context, s storage.Scope, epoch string, _ storage.LegacySourceCursor) (storage.LegacySourcePage, error) {
	stamp := `"created_at":"2026-01-01T10:00:00Z","updated_at":"2026-01-02T10:00:00Z"`
	return storage.LegacySourcePage{Scope: s, Epoch: epoch, Rows: []storage.LegacySourceRow{
		{Kind: "folder", ID: raizBovedaPrueba, Payload: []byte(`{"id":"` + raizBovedaPrueba + `","parent_id":null,"name":"Mi unidad","is_root":true,` + stamp + `}`)},
	}}, nil
}

func (*fuenteDriveMigrada) OpenPrivateStorageSource(context.Context, storage.Scope, string, string, string, int64) (io.ReadCloser, error) {
	return nil, privateDrive.ErrSource
}

// bovedaDriveLista prepara una bóveda PQ ya migrada (con su recibo de corte) y devuelve
// un servidor HTTP que atiende tanto el estado de migración (`private`) como la bóveda y
// los bloques cifrados con el token «artificial».
func bovedaDriveLista(t *testing.T, scope storage.Scope, clave []byte) (*pqvaulttest.Fake, string) {
	t.Helper()
	fake, gateway, account := pqvaulttest.New(t, scope)
	journal, err := offline.OpenWithSecrets(t.TempDir(), &authtest.Secrets{})
	if err != nil {
		t.Fatal(err)
	}
	vault, err := pqvault.Open(t.Context(), pqvault.Config{
		Scope: scope, Server: gateway, Registry: account, UnlockKey: clave,
	})
	if err != nil {
		t.Fatal(err)
	}
	store, err := vaultfiles.New(vault)
	if err != nil {
		vault.Close()
		t.Fatal(err)
	}
	fuente := &fuenteDriveMigrada{state: storage.LegacyMigrationState{Scope: scope, Mode: "legacy"}}
	repo, err := privateDrive.New(privateDrive.Config{
		Context: t.Context(), Scope: scope, Crypto: store, Gateway: gateway, Source: fuente, Journal: journal, DirectImport: true,
	})
	if err != nil {
		vault.Close()
		t.Fatal(err)
	}
	if err := repo.Initialize(t.Context()); err != nil {
		repo.Close()
		vault.Close()
		t.Fatal(err)
	}
	estado := storage.LegacyMigrationState{Scope: scope, Mode: "private", Epoch: fuente.state.Epoch, StartedAt: fuente.state.StartedAt, Rows: 1}
	repo.Close()
	vault.Close()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/private-storage/migration") {
			if r.Header.Get("Authorization") != "Bearer artificial" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(estado)
			return
		}
		fake.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return fake, srv.URL
}

func sesionFondoDePrueba(t *testing.T, url string, clave []byte) (sesion.EnFondo, *auth.AlmacenSesion) {
	t.Helper()
	oidc := &auth.OIDC{Issuer: "https://id.example", Cliente: auth.ClientID}
	almacen := oidc.Almacen()
	tok := auth.Tokens{
		Access: "artificial", Refresh: "r-ana", Issuer: "https://id.example", Cliente: auth.ClientID,
		Subject: "ana", Organizacion: "acme", Expiry: time.Now().Add(time.Hour),
	}
	if len(clave) > 0 {
		tok.Desbloqueo = &auth.Desbloqueo{Clave: append([]byte(nil), clave...)}
	}
	if err := almacen.Guardar(tok); err != nil {
		t.Fatal(err)
	}
	ses := auth.NewSession(tok, func(_ context.Context, prev auth.Tokens) (auth.Tokens, error) {
		prev.Access, prev.Expiry = "artificial", time.Now().Add(time.Hour)
		return prev, nil
	}, almacen.Guardar)
	f := sesion.EnFondo{
		Sesion:  ses,
		Auth:    ses,
		Almacen: almacen,
		App:     "photos",
		URL:     func(string) string { return url },
		Cuenta:  sesion.IdentidadDeCuenta("https://id.example", "ana", "acme"),
	}
	return f, almacen
}

// TestAbrirDriveFondoSubeCifradoALaBovedaSinVentana: sin ventana, sin Suite y sin app
// abierta, abrirDriveFondo abre la bóveda existente con la clave del dispositivo, sube
// una foto cifrada a «/Fotos» y la lee intacta sin dejar ningún claro en los bloques;
// sin clave o con otra clave devuelve ErrCopiaEsperaBoveda sin reiniciar la bóveda; y si
// el testigo de sesión se pausa (cierre de sesión), rechaza el acceso con ErrTrabajoSesion.
func TestAbrirDriveFondoSubeCifradoALaBovedaSinVentana(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()

	scope := storage.Scope{Tenant: "acme", Subject: "ana", Product: "drive"}
	clave := bytes.Repeat([]byte{7}, recoverywrap.UnlockKeyLen)
	fake, url := bovedaDriveLista(t, scope, clave)

	// 1. Con la clave correcta en el dispositivo, abre la bóveda y sube cifrado.
	f, _ := sesionFondoDePrueba(t, url, clave)
	drive, cerrar, err := abrirDriveFondo(t.Context(), f, scope)
	if err != nil {
		t.Fatalf("abrirDriveFondo: %v", err)
	}
	defer cerrar()

	raiz, err := drive.Root(t.Context())
	if err != nil || raiz.ID != raizBovedaPrueba {
		t.Fatalf("Root = %+v, %v", raiz, err)
	}
	carpeta, err := drive.CreateFolder(t.Context(), raiz.ID, "Fotos")
	if err != nil {
		t.Fatalf("CreateFolder: %v", err)
	}
	const foto = "contenido-secreto-de-la-foto-en-segundo-plano"
	subido, err := drive.UploadConservando(t.Context(), carpeta.ID, "IMG_0001.JPG", "image/jpeg", strings.NewReader(foto), int64(len(foto)))
	if err != nil {
		t.Fatalf("UploadConservando: %v", err)
	}
	cuerpo, err := drive.Download(t.Context(), subido.ID)
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	leido, err := io.ReadAll(cuerpo)
	_ = cuerpo.Close()
	if err != nil || string(leido) != foto {
		t.Fatalf("leído = %q (%v), quiero %q", leido, err, foto)
	}
	cerrar()
	for id, blob := range fake.Blobs.Data {
		if bytes.Contains(blob, []byte(foto)) {
			t.Fatalf("el bloque %s contiene la foto en claro", id)
		}
	}

	// 2. Sin clave en el dispositivo -> ErrCopiaEsperaBoveda.
	fSinClave, _ := sesionFondoDePrueba(t, url, nil)
	if _, _, err := abrirDriveFondo(t.Context(), fSinClave, scope); !errors.Is(err, photoView.ErrCopiaEsperaBoveda) {
		t.Fatalf("sin clave: %v, quiero ErrCopiaEsperaBoveda", err)
	}

	// 3. Con clave distinta -> ErrCopiaEsperaBoveda y la bóveda NO se reinicia ni se vacía.
	resetsAntes := len(fake.Resets())
	fOtraClave, _ := sesionFondoDePrueba(t, url, bytes.Repeat([]byte{8}, recoverywrap.UnlockKeyLen))
	if _, _, err := abrirDriveFondo(t.Context(), fOtraClave, scope); !errors.Is(err, photoView.ErrCopiaEsperaBoveda) {
		t.Fatalf("con otra clave: %v, quiero ErrCopiaEsperaBoveda", err)
	}
	if len(fake.Resets()) != resetsAntes {
		t.Fatalf("abrirDriveFondo modificó las claves de la bóveda con otra clave: %v", fake.Resets())
	}

	// 4. Con el testigo pausado (cierre de sesión en curso) -> ErrTrabajoSesion.
	fActivo, almacen := sesionFondoDePrueba(t, url, clave)
	testigo, err := almacen.TestigoTrabajo(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	soltarCierre, err := testigo.CerrojoCierre(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(soltarCierre)
	if err := testigo.Pausar(t.Context(), true); err != nil {
		t.Fatal(err)
	}
	if _, _, err := abrirDriveFondo(t.Context(), fActivo, scope); !errors.Is(err, auth.ErrTrabajoSesion) {
		t.Fatalf("con testigo pausado: %v, quiero ErrTrabajoSesion", err)
	}
}
