// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/apps/drive"
	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

type sesionPruebaDrive struct{}

func (sesionPruebaDrive) AccessToken(context.Context) (string, error) { return "tok-drive", nil }
func (sesionPruebaDrive) Invalidate(string)                           {}

type repoServidorPrueba struct {
	repoPantalla
	mu       sync.Mutex
	subidos  map[string]string
	avisos   atomic.Int32
	descarga atomic.Int32
}

func (r *repoServidorPrueba) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: "org", Subject: "owner", Product: "drive"}
}

func (r *repoServidorPrueba) Root(context.Context) (api.Folder, error) {
	return api.Folder{ID: "vault-root", Name: "Mi unidad", IsRoot: true}, nil
}

func (r *repoServidorPrueba) Children(context.Context, string, string) (api.Children, error) {
	return api.Children{}, nil
}

func (r *repoServidorPrueba) Upload(_ context.Context, carpeta, nombre, _ string, cuerpo io.Reader, _ int64) (api.File, error) {
	raw, err := io.ReadAll(cuerpo)
	if err != nil {
		return api.File{}, err
	}
	r.mu.Lock()
	if r.subidos == nil {
		r.subidos = map[string]string{}
	}
	r.subidos[carpeta+"/"+nombre] = string(raw)
	r.mu.Unlock()
	return api.File{ID: "vf-1", FolderID: carpeta, Name: nombre, SizeBytes: int64(len(raw))}, nil
}

func (r *repoServidorPrueba) Download(context.Context, string) (io.ReadCloser, error) {
	r.descarga.Add(1)
	return nil, api.ErrPrivateDriveOperation
}

// D7 fase 2: el cableado de secciones/drive separa el cliente original de la cuenta
// (`account`, sin WithPrivateData) de la fachada privada (`data`, WithPrivateData), de
// modo que «Lo que sigue en el servidor» (ServerItems, Revoke, Peticiones, Delete y
// Purge) siempre va por `screen.Cuenta` y nunca por la fachada privada.
func TestClientesDrivePrivadoSeparaCuentaOriginalParaServidorPropio(t *testing.T) {
	var mu sync.Mutex
	var rutas []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		rutas = append(rutas, r.Method+" "+r.URL.Path)
		mu.Unlock()
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/private-storage/server-items":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{{
					"id": "f-srv", "kind": "file", "name": "compartido.txt",
					"path": "/compartido.txt", "shared": true, "in_vault": false,
					"shares": []map[string]any{{"id": "sh-1", "kind": "link", "permission": "read"}},
				}},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/shared-with-me":
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/files/f-srv/edit-requests":
			_ = json.NewEncoder(w).Encode(map[string]any{"requests": []any{}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/files/f-srv/content":
			_, _ = w.Write([]byte("contenido-del-servidor"))
		case r.Method == http.MethodDelete && (r.URL.Path == "/api/v1/shares/sh-1" || r.URL.Path == "/api/v1/files/f-srv" || r.URL.Path == "/api/v1/trash/files/f-srv"):
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	repo := &repoServidorPrueba{}
	data, account, err := clientesDrivePrivado(srv.URL, sesionPruebaDrive{}, repo, func() { repo.avisos.Add(1) })
	if err != nil {
		t.Fatalf("clientesDrivePrivado: %v", err)
	}
	if !data.Privado() {
		t.Fatal("data no es una fachada privada (WithPrivateData)")
	}
	if account == nil || account.Privado() {
		t.Fatal("account debe ser el cliente original sin WithPrivateData")
	}

	// `ServerItems`, `Revoke`, `Delete` y `Purge` deben fallar cerrados en `data` y
	// funcionar en `account`.
	if _, err := data.ServerItems(t.Context()); err == nil {
		t.Fatal("data (WithPrivateData) aceptó ServerItems en lugar de fallar cerrado")
	}
	items, err := account.ServerItems(t.Context())
	if err != nil || len(items) != 1 || items[0].ID != "f-srv" {
		t.Fatalf("account.ServerItems: %+v, err=%v", items, err)
	}

	// Cableado de la pantalla igual que en secciones/drive/seccion.go:
	// al navegar a «Compartido» carga «Lo que sigue en el servidor» por `screen.Cuenta`.
	app := test.NewApp()
	app.Settings().SetTheme(tema.Sytue{})
	t.Cleanup(app.Quit)
	tr, err := i18n.New("es", i18n.Common(), catalogos.Drive())
	if err != nil {
		t.Fatal(err)
	}
	screen := drive.NuevaPantalla(tr, data, nil, nil)
	screen.Cuenta = account
	screen.Vida = t.Context()
	defer screen.Cerrar()

	screen.IrASeccion(drive.CompartidoConmigo)
	deadline := time.Now().Add(3 * time.Second)
	visto := false
	for time.Now().Before(deadline) {
		mu.Lock()
		for _, ruta := range rutas {
			if strings.Contains(ruta, "GET /api/v1/private-storage/server-items") {
				visto = true
				break
			}
		}
		mu.Unlock()
		if visto {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !visto {
		mu.Lock()
		defer mu.Unlock()
		t.Fatalf("IrASeccion(SecCompartido) no consultó server-items por screen.Cuenta; rutas=%q", rutas)
	}
	if repo.descarga.Load() != 0 {
		t.Fatal("se tocó Download de la bóveda privada al consultar lo que sigue en el servidor")
	}
}
