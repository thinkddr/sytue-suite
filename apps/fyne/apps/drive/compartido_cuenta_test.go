// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// servidorDeLaCuenta contesta lo justo de «Compartido conmigo» y apunta cada petición
// como «MÉTODO ruta[?subpath]».
type servidorDeLaCuenta struct {
	mu       sync.Mutex
	peticion []string
}

func (s *servidorDeLaCuenta) servidor(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		clave := r.Method + " " + r.URL.Path
		if sub := r.URL.Query().Get("subpath"); sub != "" {
			clave += "?" + sub
		}
		s.mu.Lock()
		s.peticion = append(s.peticion, clave)
		s.mu.Unlock()
		switch r.URL.Path {
		case "/api/v1/shared-with-me":
			_, _ = io.WriteString(w, `{"items":[{"id":"r1","name":"Proyecto","is_directory":true,"permission":"view"}]}`)
		case "/api/v1/shared/r1/list":
			_, _ = io.WriteString(w, `{"permission":"edit","is_dir":true,"items":[]}`)
		case "/api/v1/shared/r1/content":
			_, _ = io.WriteString(w, "uno")
		case "/api/v1/shared/r1/files":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"id":"f9","name":"nuevo.txt"}`)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// esperar espera a que llegue `clave` al servidor.
func (s *servidorDeLaCuenta) esperar(t *testing.T, clave string) {
	t.Helper()
	for limite := time.Now().Add(5 * time.Second); time.Now().Before(limite); {
		esperar()
		s.mu.Lock()
		hay := slices.Contains(s.peticion, clave)
		s.mu.Unlock()
		if hay {
			return
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t.Errorf("no llegó %q al servidor de la cuenta; llegó %q", clave, s.peticion)
}

// TestCompartidoConmigoVaPorLaCuentaConLaBoveda: con la bóveda, `svc` es la fachada
// privada, que rechaza toda petición al servidor, y lo compartido contigo vive en el
// Drive de OTRA persona: listar, entrar, abrir, descargar, subir y pedir edición van
// por la cuenta (ADR 0091, D7). Antes salían por `svc` y fallaban todos, así que
// «Compartido conmigo» se quedaba vacío para quien ya estaba en la bóveda.
//
// VISTO EN ROJO (2026-12-07): con las seis llamadas otra vez por `p.svc`, al servidor de
// la cuenta no llegaba ninguna de las seis peticiones.
func TestCompartidoConmigoVaPorLaCuentaConLaBoveda(t *testing.T) {
	casa := t.TempDir()
	t.Setenv("HOME", casa)
	t.Setenv("XDG_DOWNLOAD_DIR", "")
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(casa, ".config"))

	s := &servidorDeLaCuenta{}
	cuenta := api.NewDrive(s.servidor(t).URL, sesionDoble{}, nil)
	privado, err := cuenta.WithPrivateData(datosDePrueba{})
	if err != nil {
		t.Fatal(err)
	}
	p := NuevaPantalla(traductor(t), privado, nil, nil)
	p.Cuenta = cuenta
	p.aparte = func(f func()) { f() }
	w := test.NewWindow(container.NewStack())
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1280, 800))
	p.win = w
	defer p.Cerrar()

	c := p.sec.compartido
	p.cargarCompartido()
	s.esperar(t, "GET /api/v1/shared-with-me")

	raiz := api.Compartido{File: api.File{ID: "r1", Name: "Proyecto"}, IsDir: true, Permission: "view"}
	fyne.DoAndWait(func() { c.Raiz, c.Subcamino, c.Permiso = &raiz, "", raiz.Permission })
	p.engancharPeticion(raiz)
	c.Peticion.Pedir()
	s.esperar(t, "POST /api/v1/shared/r1/edit-requests")

	p.cargarCarpetaCompartida()
	s.esperar(t, "GET /api/v1/shared/r1/list")

	p.verODescargarCompartido(api.Compartido{File: api.File{Name: "notas.txt", Path: "notas.txt", SizeBytes: 3}}, "r1", "notas.txt")
	s.esperar(t, "GET /api/v1/shared/r1/content?notas.txt")

	p.descargarCompartido("r1", "copia.zip", "copia.zip")
	s.esperar(t, "GET /api/v1/shared/r1/content?copia.zip")

	fichero := filepath.Join(t.TempDir(), "nuevo.txt")
	if err := os.WriteFile(fichero, []byte("hola"), 0o600); err != nil {
		t.Fatal(err)
	}
	p.ElegirFicheros = func(listo func([]Entrada)) { listo([]Entrada{{Ruta: fichero}}) }
	fyne.DoAndWait(func() { c.Permiso = "edit" })
	p.subirACompartida()
	s.esperar(t, "POST /api/v1/shared/r1/files")
}
