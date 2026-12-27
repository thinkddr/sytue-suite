// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/auth/authtest"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvaulttest"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/vaultfiles"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets/fuentes"
)

// One abre los repositorios de Notes, Bases y el ERP con el plan que comparte con la app
// de cada uno (cifrado, planesCompartidos en sesion) y sin aviso de escritura —no escribe
// en ellos y su widget no es el suyo—, y abre «Mi unidad» de Drive en estricto solo
// lectura (cifrado.AbrirDriveSoloLecturaDeSesion + api.RecientesDeDrive, nunca
// PuertaDriveDeSesion). Su portada y su widget leen la actividad de lo que monta
// (api.HubConPrivados, fuentes.DeOne), la portada la vuelve a pedir al abrir o cerrar
// uno, y Cerrar suelta todos los lectores al desmontar.
//
// VISTO EN ROJO (2026-12-06): pasándole s.AvisarEscritura al plan de Bases, «One abre
// sus repositorios sin `cifrado.NewBasesApplicationPlan(ctx, resources, s, nil)`»; y con
// la Vista sobre s.Hub, «main.go no dice `Con(actividad)`» (hoy seccion.go, desde que el Hub es una sección).
func TestOneLeeLaActividadDeLosRepositoriosQueAbre(t *testing.T) {
	leer := func(fichero string) string {
		t.Helper()
		texto, err := os.ReadFile(fichero)
		if err != nil {
			t.Fatal(err)
		}
		return string(texto)
	}
	actividad := leer("actividad.go")
	for _, llamada := range []string{
		"cifrado.NewNotesApplicationPlan(ctx, resources, s, nil, privateNotes.New)",
		"cifrado.NewBasesApplicationPlan(ctx, resources, s, nil)",
		"cifrado.NewERPApplicationPlan(ctx, resources, s, idioma, nil)",
		"actividad.Poner(producto, lector(repository))",
		"cifrado.AbrirDriveSoloLecturaDeSesion(ctx, s)",
		"api.RecientesDeDrive(abierto.datos, apex)",
		"d.actividad.Poner(\"drive\",",
	} {
		if !strings.Contains(actividad, llamada) {
			t.Errorf("One abre sus repositorios sin `%s`", llamada)
		}
	}
	for _, prohibida := range []string{
		"PuertaDriveDeSesion",
		"AvisarEscritura",
	} {
		if strings.Contains(actividad, prohibida) {
			t.Errorf("actividad.go no debe usar `%s` (es estrictamente solo lectura)", prohibida)
		}
	}
	principal := leer("seccion.go")
	for _, trozo := range []string{
		"Con(actividad)",
		"actividad.AlCambiar(v.RecargarReciente)",
		"fuentes.DeOne{Calendario: cal, Recientes: actividad}",
		"AbrirHit: v.AbrirHit",
		"Cerrar:",
	} {
		if !strings.Contains(principal, trozo) {
			t.Errorf("seccion.go no dice `%s`", trozo)
		}
	}
}

const (
	hubDriveRaizID    = "2b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5e60"
	hubDriveCarpetaID = "2b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5e61"
	hubDriveFicheroID = "2b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5e62"
)

type fuenteDriveHubPrueba struct {
	mu     sync.Mutex
	state  storage.LegacyMigrationState
	rows   []storage.LegacySourceRow
	datos  []byte
	begins atomic.Int32
	pages  atomic.Int32
	opens  atomic.Int32
}

func nuevaFuenteDriveHubPrueba(scope storage.Scope, nombre string, contenido []byte, cuando time.Time) *fuenteDriveHubPrueba {
	sum := sha256.Sum256(contenido)
	ts := cuando.UTC().Format(time.RFC3339)
	stamp := `"created_at":"` + ts + `","updated_at":"` + ts + `"`
	return &fuenteDriveHubPrueba{
		state: storage.LegacyMigrationState{Scope: scope, Mode: cifrado.FuenteLegacy},
		datos: contenido,
		rows: []storage.LegacySourceRow{
			{Kind: "file", ID: hubDriveFicheroID, Payload: []byte(`{"id":"` + hubDriveFicheroID + `","folder_id":"` + hubDriveCarpetaID + `","name":"` + nombre + `","size_bytes":` + strconv.Itoa(len(contenido)) + `,"content_type":"text/plain","checksum":"` + hex.EncodeToString(sum[:]) + `","version":1,` + stamp + `}`)},
			{Kind: "folder", ID: hubDriveRaizID, Payload: []byte(`{"id":"` + hubDriveRaizID + `","parent_id":null,"name":"Mi unidad","is_root":true,` + stamp + `}`)},
			{Kind: "folder", ID: hubDriveCarpetaID, Payload: []byte(`{"id":"` + hubDriveCarpetaID + `","parent_id":"` + hubDriveRaizID + `","name":"Proyectos","is_root":false,` + stamp + `}`)},
		},
	}
}

func (f *fuenteDriveHubPrueba) PrivateStorageState(_ context.Context, s storage.Scope) (storage.LegacyMigrationState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if s != f.state.Scope {
		return storage.LegacyMigrationState{}, privateDrive.ErrSource
	}
	return f.state, nil
}

func (f *fuenteDriveHubPrueba) BeginPrivateStorageMigration(_ context.Context, s storage.Scope, epoch string) (storage.LegacyMigrationState, error) {
	f.begins.Add(1)
	f.mu.Lock()
	defer f.mu.Unlock()
	if s != f.state.Scope || !storage.MigrationEpoch(epoch) {
		return storage.LegacyMigrationState{}, privateDrive.ErrSource
	}
	if f.state.Mode == cifrado.FuenteLegacy {
		now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
		f.state = storage.LegacyMigrationState{Scope: s, Mode: "frozen", Epoch: epoch, StartedAt: &now, Rows: int64(len(f.rows)), Blobs: 1}
	}
	return f.state, nil
}

func (f *fuenteDriveHubPrueba) PrivateStorageSourcePage(_ context.Context, s storage.Scope, epoch string, cursor storage.LegacySourceCursor) (storage.LegacySourcePage, error) {
	f.pages.Add(1)
	f.mu.Lock()
	defer f.mu.Unlock()
	if s != f.state.Scope || epoch != f.state.Epoch || cursor != (storage.LegacySourceCursor{}) {
		return storage.LegacySourcePage{}, privateDrive.ErrSource
	}
	rows := make([]storage.LegacySourceRow, len(f.rows))
	for i, row := range f.rows {
		rows[i] = storage.LegacySourceRow{Kind: row.Kind, ID: row.ID, Payload: bytes.Clone(row.Payload)}
	}
	return storage.LegacySourcePage{Scope: s, Epoch: epoch, Rows: rows}, nil
}

func (f *fuenteDriveHubPrueba) OpenPrivateStorageSource(_ context.Context, s storage.Scope, epoch, kind, id string, size int64) (io.ReadCloser, error) {
	f.opens.Add(1)
	f.mu.Lock()
	defer f.mu.Unlock()
	if s != f.state.Scope || epoch != f.state.Epoch || kind != "file" || id != hubDriveFicheroID || size != int64(len(f.datos)) {
		return nil, privateDrive.ErrSource
	}
	return io.NopCloser(bytes.NewReader(f.datos)), nil
}

// bovedaDriveReal crea una bóveda de Drive ya migrada sobre pqvaulttest y un repositorio
// de escritura aparte para simular cambios hechos por la app Drive o la web.
type bovedaDriveReal struct {
	scope    storage.Scope
	clave    []byte
	gateway  *api.Drive
	fuente   *fuenteDriveHubPrueba
	escritor *privateDrive.Repository
	journal  *offline.Store
}

func nuevaBovedaDriveReal(t *testing.T, subject, nombre string, cuando time.Time) *bovedaDriveReal {
	t.Helper()
	scope := storage.Scope{Tenant: "acme", Subject: subject, Product: "drive"}
	clave := bytes.Repeat([]byte{byte(len(subject) + 7)}, recoverywrap.UnlockKeyLen)
	_, gateway, account := pqvaulttest.New(t, scope)
	journal, err := offline.OpenWithSecrets(t.TempDir(), new(authtest.Secrets))
	if err != nil {
		t.Fatal(err)
	}
	vault, err := pqvault.Open(t.Context(), pqvault.Config{Scope: scope, Server: gateway, Registry: account, UnlockKey: clave})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(vault.Close)
	store, err := vaultfiles.New(vault)
	if err != nil {
		t.Fatal(err)
	}
	fuente := nuevaFuenteDriveHubPrueba(scope, nombre, []byte("contenido de "+nombre), cuando)
	repo, err := privateDrive.New(privateDrive.Config{
		Context: t.Context(), Scope: scope, Crypto: store, Gateway: gateway, Source: fuente, Journal: journal, DirectImport: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	if err := repo.Initialize(t.Context()); err != nil {
		t.Fatal(err)
	}
	return &bovedaDriveReal{scope: scope, clave: clave, gateway: gateway, fuente: fuente, escritor: repo, journal: journal}
}

func (b *bovedaDriveReal) abrirSoloLectura(ctx context.Context) (*cifrado.DriveSoloLectura, error) {
	return cifrado.AbrirDriveSoloLectura(ctx, cifrado.ConfigDriveSoloLectura{
		Context:   ctx,
		Scope:     b.scope,
		Gateway:   b.gateway,
		Source:    b.fuente,
		UnlockKey: b.clave,
	})
}

func servidorHubReciente(t *testing.T, resp func() api.HubBusqueda) *api.HubConPrivados {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/recent" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp())
	}))
	t.Cleanup(srv.Close)
	return api.NewHubConPrivados(api.NewHub(srv.URL, nil, nil))
}

func esperarCanal(t *testing.T, ch <-chan struct{}, que string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(5 * time.Second):
		t.Fatalf("agotado el tiempo esperando %s", que)
	}
}

func esperarHasta(t *testing.T, cond func() bool, que string) {
	t.Helper()
	limite := time.Now().Add(5 * time.Second)
	for time.Now().Before(limite) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("agotado el tiempo esperando %s", que)
}

// driveDataMemoria implementa solo api.DriveData.Recent para pruebas de ciclo de vida
// rápidas sin red ni criptografía.
type driveDataMemoria struct {
	api.DriveData
	mu     sync.Mutex
	items  api.Compartidos
	errRec error
}

func (d *driveDataMemoria) Recent(_ context.Context, _ string) (api.Compartidos, string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.errRec != nil {
		return nil, "", d.errRec
	}
	return slices.Clone(d.items), "", nil
}

// calendarioVacioWidget satisface fuentes.DeOne en pruebas del widget de One.
type calendarioVacioWidget struct {
	api.CalendarData
}

func (calendarioVacioWidget) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: "acme", Subject: "alice", Product: "calendar"}
}

func (calendarioVacioWidget) List(context.Context) ([]api.Calendar, error) { return nil, nil }

// TestLectorDriveMezclaRecientesYWidgetYQuitaAvisoEnDispositivo comprueba de punta a
// punta que los ficheros de una bóveda de Drive ya migrada se mezclan en la actividad de
// HubConPrivados y en el widget de One (fuentes.DeOne), desaparece Drive del aviso
// «en dispositivo» sin tocar el resto de orígenes privados, recoge ficheros nuevos al
// refrescar y jamás realiza escrituras ni migraciones.
func TestLectorDriveMezclaRecientesYWidgetYQuitaAvisoEnDispositivo(t *testing.T) {
	reloj := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	haceCorreo := reloj.Add(-2 * time.Hour)
	haceDrive := reloj.Add(-time.Hour)
	boveda := nuevaBovedaDriveReal(t, "alice", "memoria.txt", haceDrive)
	beginsAntes, pagesAntes, opensAntes := boveda.fuente.begins.Load(), boveda.fuente.pages.Load(), boveda.fuente.opens.Load()

	actividad := servidorHubReciente(t, func() api.HubBusqueda {
		return api.HubBusqueda{
			Hits: []api.HubHit{{Source: "mail", Kind: "message", ID: "m1", Title: "Asunto", Timestamp: &haceCorreo}},
			Sources: []api.HubOrigen{
				{Source: "mail"},
				{Source: "drive", Private: true},
				{Source: "notes", Private: true},
			},
		}
	})

	cambios := make(chan struct{}, 8)
	actividad.AlCambiar(func() { cambios <- struct{}{} })
	avisosWidget := make(chan struct{}, 8)

	var ultimoVault *pqvault.Vault
	est := sesionDrive{
		owner:    auth.IdentitySnapshot{Subject: "alice", Organization: "acme"},
		dentro:   true,
		epoca:    "ep-1",
		conClave: true,
	}
	l := nuevoLectorDrive(lectorDriveConfig{
		identidad: func() sesionDrive { return est },
		abrir: func(ctx context.Context) (*driveAbierto, error) {
			solo, err := boveda.abrirSoloLectura(ctx)
			if err != nil {
				return nil, err
			}
			ultimoVault = solo.Vault
			return &driveAbierto{datos: solo.Repository, refrescar: solo.Repository.Refresh, cerrar: solo.Close}, nil
		},
		apex:         func() string { return api.ApexProd },
		actividad:    actividad,
		avisarWidget: func() { avisosWidget <- struct{}{} },
	})
	t.Cleanup(l.Close)

	l.Start()
	esperarCanal(t, cambios, "montaje del lector de Drive en HubConPrivados")
	esperarCanal(t, avisosWidget, "aviso al widget de One tras montar Drive")

	res, err := actividad.RecentDe(t.Context(), nil, 20)
	if err != nil {
		t.Fatalf("RecentDe: %v", err)
	}
	if !slices.Equal(res.SinLeer(), []string{"notes"}) {
		t.Fatalf("SinLeer = %v; Drive debía salir del aviso y quedar solo [notes]", res.SinLeer())
	}
	if len(res.Hits) != 2 || res.Hits[0].Source != "drive" || res.Hits[0].Title != "memoria.txt" || !res.Hits[0].DelDispositivo || res.Hits[1].Source != "mail" {
		t.Fatalf("Hits mezclados = %+v; quería memoria.txt (drive, dispositivo) antes que mail", res.Hits)
	}
	if !strings.Contains(res.Hits[0].URL, "?preview=") {
		t.Fatalf("enlace de Drive = %q; debía apuntar a vista previa por ruta", res.Hits[0].URL)
	}

	// El widget de One (fuentes.DeOne) comparte `actividad` y enseña el fichero de Drive.
	srvWidget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(srvWidget.Close)
	cal, err := api.NewCalendars(srvWidget.URL, nil, nil).WithPrivateData(calendarioVacioWidget{})
	if err != nil {
		t.Fatal(err)
	}
	fWidget, ok := fuentes.Privados("one", fuentes.Comunes{Ahora: func() time.Time { return reloj }},
		fuentes.DeOne{Calendario: cal, Recientes: actividad}, func(string) string { return srvWidget.URL }, nil)
	if !ok {
		t.Fatal("One no tiene Fuente sobre fuentes.DeOne")
	}
	detalle, err := fWidget(t.Context())
	if err != nil {
		t.Fatalf("widget de One: %v", err)
	}
	encontrado := false
	for _, it := range detalle.Items {
		if it.Title == "memoria.txt" && it.Badge == "Drive" {
			encontrado = true
		}
	}
	if !encontrado {
		t.Fatalf("el widget de One no incluye memoria.txt de Drive: %+v", detalle.Items)
	}

	// Un fichero recién subido a la bóveda aparece en la siguiente lectura gracias al refresco incremental.
	nuevoContenido := []byte("factura revisada")
	if _, err := boveda.escritor.Upload(t.Context(), hubDriveCarpetaID, "factura.txt", "text/plain", bytes.NewReader(nuevoContenido), int64(len(nuevoContenido))); err != nil {
		t.Fatalf("Upload: %v", err)
	}
	res, err = actividad.RecentDe(t.Context(), nil, 20)
	if err != nil {
		t.Fatalf("RecentDe tras subida: %v", err)
	}
	titulos := make([]string, 0, len(res.Hits))
	for _, h := range res.Hits {
		titulos = append(titulos, h.Title)
	}
	if !slices.Contains(titulos, "factura.txt") || !slices.Contains(titulos, "memoria.txt") {
		t.Fatalf("tras refresco incremental = %v; faltan factura.txt y memoria.txt", titulos)
	}

	// Garantía de solo lectura: ni la fuente de migración ni el diario de subidas se tocaron.
	if boveda.fuente.begins.Load() != beginsAntes || boveda.fuente.pages.Load() != pagesAntes || boveda.fuente.opens.Load() != opensAntes {
		t.Fatal("la lectura desde Hub tocó la migración de Drive")
	}
	if n, _ := boveda.journal.CountOwner("acme\x00alice\x00drive", storage.PendingUploadsNamespace); n != 0 {
		t.Fatalf("quedaron %d subidas pendientes en el diario", n)
	}

	// Al desmontar (Close) se quita Drive de actividad y se cierra la bóveda real.
	l.Close()
	if ultimoVault == nil || !ultimoVault.Closed() {
		t.Fatal("Close no cerró la bóveda de Drive")
	}
	res, err = actividad.RecentDe(t.Context(), nil, 20)
	if err != nil {
		t.Fatalf("RecentDe tras Close: %v", err)
	}
	if !slices.Equal(res.SinLeer(), []string{"drive", "notes"}) {
		t.Fatalf("tras Close SinLeer = %v; Drive debía volver al aviso", res.SinLeer())
	}
}

// TestLectorDriveFallaEnSilencioSinBloquearOtrosProductos comprueba que cuando Drive es
// legacy, aún no tiene bóveda, está bloqueado o falla al abrir, el lector falla en
// silencio, mantiene Drive donde corresponde (servidor en legacy, aviso en bóveda) y no
// interfiere con Notes, Bases ni el ERP; al desbloquear o volver con bóveda lista, abre.
func TestLectorDriveFallaEnSilencioSinBloquearOtrosProductos(t *testing.T) {
	reloj := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	hace := reloj.Add(-time.Hour)

	t.Run("legacy conserva los recientes del servidor", func(t *testing.T) {
		actividad := servidorHubReciente(t, func() api.HubBusqueda {
			return api.HubBusqueda{
				Hits:    []api.HubHit{{Source: "drive", ID: "d-leg", Title: "legacy.pdf", Timestamp: &hace}},
				Sources: []api.HubOrigen{{Source: "drive"}},
			}
		})
		var intentos atomic.Int32
		l := nuevoLectorDrive(lectorDriveConfig{
			identidad: func() sesionDrive {
				return sesionDrive{owner: auth.IdentitySnapshot{Subject: "alice", Organization: "acme"}, dentro: true, epoca: "ep-1", conClave: true}
			},
			abrir: func(context.Context) (*driveAbierto, error) {
				intentos.Add(1)
				return nil, cifrado.ErrSinBoveda
			},
			actividad: actividad,
		})
		t.Cleanup(l.Close)
		l.Start()
		esperarHasta(t, func() bool { return intentos.Load() == 1 }, "intento legacy")

		res, err := actividad.RecentDe(t.Context(), nil, 20)
		if err != nil {
			t.Fatalf("RecentDe legacy: %v", err)
		}
		if len(res.SinLeer()) != 0 || len(res.Hits) != 1 || res.Hits[0].Title != "legacy.pdf" {
			t.Fatalf("legacy = hits %+v, SinLeer %v; quería legacy.pdf del servidor sin aviso", res.Hits, res.SinLeer())
		}
	})

	casos := []struct {
		nombre   string
		conClave bool
		errAbrir error
		llamadas int32
	}{
		{nombre: "bloqueada sin clave en dispositivo", conClave: false, llamadas: 0},
		{nombre: "sin boveda creada", conClave: true, errAbrir: cifrado.ErrSinBoveda, llamadas: 1},
		{nombre: "clave incorrecta", conClave: true, errAbrir: pqvault.ErrWrong, llamadas: 1},
		{nombre: "migracion sin recibo", conClave: true, errAbrir: privateDrive.ErrNotReady, llamadas: 1},
		{nombre: "error de red", conClave: true, errAbrir: errors.New("sin conexión"), llamadas: 1},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			actividad := servidorHubReciente(t, func() api.HubBusqueda {
				return api.HubBusqueda{
					Sources: []api.HubOrigen{
						{Source: "drive", Private: true},
						{Source: "notes", Private: true},
						{Source: "bases", Private: true},
						{Source: "erp", Private: true},
					},
				}
			})
			// Notes, Bases y ERP siguen montados y dando su actividad aunque Drive falle.
			actividad.Poner("notes", func(context.Context, int) ([]api.HubHit, error) {
				return []api.HubHit{{Source: "notes", ID: "n1", Title: "Acta", Timestamp: &hace, DelDispositivo: true}}, nil
			})
			actividad.Poner("bases", func(context.Context, int) ([]api.HubHit, error) {
				return []api.HubHit{{Source: "bases", ID: "b1", Title: "Clientes", Timestamp: &hace, DelDispositivo: true}}, nil
			})
			actividad.Poner("erp", func(context.Context, int) ([]api.HubHit, error) {
				return []api.HubHit{{Source: "erp", ID: "e1", Title: "Pedido 1", Timestamp: &hace, DelDispositivo: true}}, nil
			})

			var mu sync.Mutex
			est := sesionDrive{
				owner:    auth.IdentitySnapshot{Subject: "alice", Organization: "acme"},
				dentro:   true,
				epoca:    "ep-1",
				conClave: c.conClave,
			}
			var llamadas atomic.Int32
			var listo atomic.Bool
			cambios := make(chan struct{}, 4)
			actividad.AlCambiar(func() { cambios <- struct{}{} })

			l := nuevoLectorDrive(lectorDriveConfig{
				identidad: func() sesionDrive {
					mu.Lock()
					defer mu.Unlock()
					return est
				},
				abrir: func(context.Context) (*driveAbierto, error) {
					llamadas.Add(1)
					if !listo.Load() {
						return nil, c.errAbrir
					}
					return &driveAbierto{
						datos: &driveDataMemoria{items: api.Compartidos{
							{File: api.File{ID: "f1", Name: "desbloqueado.pdf", Path: "/desbloqueado.pdf", UpdatedAt: hace}},
						}},
						cerrar: func() {},
					}, nil
				},
				actividad: actividad,
			})
			t.Cleanup(l.Close)

			l.Start()
			if c.llamadas > 0 {
				esperarHasta(t, func() bool { return llamadas.Load() >= c.llamadas }, "intento de apertura de Drive")
				esperarHasta(t, func() bool {
					l.mu.Lock()
					defer l.mu.Unlock()
					return !l.abriendo
				}, "fin del intento fallido")
			}
			if llamadas.Load() != c.llamadas {
				t.Fatalf("llamadas a abrir = %d, quería %d", llamadas.Load(), c.llamadas)
			}

			res, err := actividad.RecentDe(t.Context(), nil, 20)
			if err != nil {
				t.Fatalf("RecentDe: %v", err)
			}
			if !slices.Equal(res.SinLeer(), []string{"drive"}) {
				t.Fatalf("SinLeer = %v; quería solo [drive]", res.SinLeer())
			}
			if len(res.Hits) != 3 {
				t.Fatalf("Notes/Bases/ERP bloqueados por Drive: hits = %+v", res.Hits)
			}

			// Recuperación: al llegar la clave (adoptar) o al volver con la bóveda lista (Revisar),
			// Drive se monta sin reiniciar Hub y desaparece del aviso.
			listo.Store(true)
			if !c.conClave {
				mu.Lock()
				est.conClave = true
				mu.Unlock()
				l.adoptar()
			} else {
				l.Revisar()
			}
			esperarCanal(t, cambios, "montaje de Drive al recuperarse")
			res, err = actividad.RecentDe(t.Context(), nil, 20)
			if err != nil {
				t.Fatalf("RecentDe tras recuperación: %v", err)
			}
			if len(res.SinLeer()) != 0 {
				t.Fatalf("tras recuperarse, SinLeer = %v; debía quedar vacío", res.SinLeer())
			}
			if len(res.Hits) != 4 {
				t.Fatalf("tras recuperarse, hits = %d; quería 4 (Notes, Bases, ERP y Drive)", len(res.Hits))
			}
		})
	}
}

// TestLectorDriveCicloDeVidaSalirCambiarCuentaYDesmontar verifica el cierre inmediato y
// determinista de la bóveda al salir de sesión, bloquear, cambiar de cuenta, cancelar una
// apertura en curso, sufrir un error terminal de bóveda o desmontar la sección.
func TestLectorDriveCicloDeVidaSalirCambiarCuentaYDesmontar(t *testing.T) {
	reloj := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

	t.Run("salir, bloquear y cambiar de cuenta sin fugas ni mezcla entre cuentas", func(t *testing.T) {
		actividad := servidorHubReciente(t, func() api.HubBusqueda {
			return api.HubBusqueda{Sources: []api.HubOrigen{{Source: "drive", Private: true}}}
		})
		cambios := make(chan struct{}, 16)
		actividad.AlCambiar(func() { cambios <- struct{}{} })

		var mu sync.Mutex
		est := sesionDrive{
			owner:    auth.IdentitySnapshot{Subject: "alice", Organization: "acme"},
			dentro:   true,
			epoca:    "ep-alice",
			conClave: true,
		}
		var cierresAlice, cierresBob, aperturas atomic.Int32
		var aliceCerradaAntesDeBob atomic.Bool

		l := nuevoLectorDrive(lectorDriveConfig{
			identidad: func() sesionDrive {
				mu.Lock()
				defer mu.Unlock()
				return est
			},
			abrir: func(context.Context) (*driveAbierto, error) {
				aperturas.Add(1)
				mu.Lock()
				quien := est.owner.Subject
				mu.Unlock()
				if quien == "alice" {
					return &driveAbierto{
						datos: &driveDataMemoria{items: api.Compartidos{
							{File: api.File{ID: "a1", Name: "secreto-alice.pdf", Path: "/secreto-alice.pdf", UpdatedAt: reloj}},
						}},
						cerrar: func() { cierresAlice.Add(1) },
					}, nil
				}
				aliceCerradaAntesDeBob.Store(cierresAlice.Load() > 0)
				return &driveAbierto{
					datos: &driveDataMemoria{items: api.Compartidos{
						{File: api.File{ID: "b1", Name: "publico-bob.pdf", Path: "/publico-bob.pdf", UpdatedAt: reloj}},
					}},
					cerrar: func() { cierresBob.Add(1) },
				}, nil
			},
			actividad: actividad,
		})
		t.Cleanup(l.Close)

		l.Start()
		esperarCanal(t, cambios, "montaje de alice")
		res, _ := actividad.RecentDe(t.Context(), nil, 10)
		if len(res.Hits) != 1 || res.Hits[0].Title != "secreto-alice.pdf" {
			t.Fatalf("alice = %+v", res.Hits)
		}

		// Una renovación de token o cambio de tema (misma cuenta y época) no reabre ni cierra la bóveda.
		l.adoptar()
		if aperturas.Load() != 1 || cierresAlice.Load() != 0 {
			t.Fatalf("cambio sin cambio de cuenta reabrió la bóveda: aperturas=%d cierres=%d", aperturas.Load(), cierresAlice.Load())
		}

		// Cambio de cuenta alice -> bob: cierra alice ANTES de abrir bob y nunca filtra ficheros de alice.
		mu.Lock()
		est = sesionDrive{owner: auth.IdentitySnapshot{Subject: "bob", Organization: "acme"}, dentro: true, epoca: "ep-bob", conClave: true}
		mu.Unlock()
		l.adoptar()
		esperarCanal(t, cambios, "retirada de alice")
		esperarCanal(t, cambios, "montaje de bob")
		if cierresAlice.Load() != 1 {
			t.Fatalf("cierres de alice = %d; quería 1", cierresAlice.Load())
		}
		if !aliceCerradaAntesDeBob.Load() {
			t.Fatal("bob se abrió antes de cerrar la bóveda de alice")
		}
		res, _ = actividad.RecentDe(t.Context(), nil, 10)
		if len(res.Hits) != 1 || res.Hits[0].Title != "publico-bob.pdf" {
			t.Fatalf("tras cambiar a bob = %+v; solo debía salir el fichero de bob", res.Hits)
		}

		// Bloqueo de sesión (se pierde la clave sin cambiar de usuario): cierra la bóveda y vuelve al aviso.
		mu.Lock()
		est.conClave = false
		mu.Unlock()
		l.adoptar()
		esperarCanal(t, cambios, "retirada al perder la clave")
		esperarHasta(t, func() bool { return cierresBob.Load() == 1 }, "cierre de la bóveda de bob al bloquear")
		res, _ = actividad.RecentDe(t.Context(), nil, 10)
		if len(res.Hits) != 0 || !slices.Equal(res.SinLeer(), []string{"drive"}) {
			t.Fatalf("tras bloquear = hits %+v, SinLeer %v", res.Hits, res.SinLeer())
		}

		// Desbloqueo y cierre de sesión: reabre bob y al salir cierra de nuevo.
		mu.Lock()
		est.conClave = true
		mu.Unlock()
		l.adoptar()
		esperarCanal(t, cambios, "reapertura de bob al desbloquear")
		mu.Lock()
		est = sesionDrive{}
		mu.Unlock()
		l.adoptar()
		esperarCanal(t, cambios, "retirada al salir de sesión")
		esperarHasta(t, func() bool { return cierresBob.Load() == 2 }, "cierre de la bóveda de bob al salir")
		res, _ = actividad.RecentDe(t.Context(), nil, 10)
		if len(res.Hits) != 0 || !slices.Equal(res.SinLeer(), []string{"drive"}) {
			t.Fatalf("tras salir = hits %+v, SinLeer %v", res.Hits, res.SinLeer())
		}
	})

	t.Run("apertura en vuelo cancelada al desmontar cierra el asa devuelta", func(t *testing.T) {
		actividad := servidorHubReciente(t, func() api.HubBusqueda {
			return api.HubBusqueda{Sources: []api.HubOrigen{{Source: "drive", Private: true}}}
		})
		enAbrir := make(chan struct{})
		soltarAbrir := make(chan struct{})
		var cancelado atomic.Bool
		var cerrado atomic.Bool

		l := nuevoLectorDrive(lectorDriveConfig{
			identidad: func() sesionDrive {
				return sesionDrive{owner: auth.IdentitySnapshot{Subject: "alice", Organization: "acme"}, dentro: true, epoca: "ep-1", conClave: true}
			},
			abrir: func(ctx context.Context) (*driveAbierto, error) {
				close(enAbrir)
				<-ctx.Done()
				cancelado.Store(true)
				<-soltarAbrir
				// Incluso si el proveedor devolviera un asa justo al cancelarse, debe cerrarse.
				return &driveAbierto{
					datos:  &driveDataMemoria{},
					cerrar: func() { cerrado.Store(true) },
				}, nil
			},
			actividad: actividad,
		})

		l.Start()
		esperarCanal(t, enAbrir, "entrada en abrir")

		cierreHecho := make(chan struct{})
		go func() {
			l.Close()
			close(cierreHecho)
		}()
		esperarHasta(t, cancelado.Load, "cancelación del contexto de apertura")
		close(soltarAbrir)
		esperarCanal(t, cierreHecho, "retorno de Close tras drenar goroutines")

		if !cerrado.Load() {
			t.Fatal("el asa devuelta durante Close no se cerró")
		}
		if l.Activo() {
			t.Fatal("lectorDrive siguió activo tras Close")
		}
		// Close es idempotente y las llamadas posteriores no reabren nada.
		l.Close()
		l.Start()
		l.Revisar()
		if l.Activo() {
			t.Fatal("lectorDrive reabrió después de Close")
		}
	})

	t.Run("error terminal de refresco desmonta y cierra el asa obsoleta", func(t *testing.T) {
		actividad := servidorHubReciente(t, func() api.HubBusqueda {
			return api.HubBusqueda{Sources: []api.HubOrigen{{Source: "drive", Private: true}}}
		})
		cambios := make(chan struct{}, 8)
		actividad.AlCambiar(func() { cambios <- struct{}{} })
		var cerrado atomic.Bool

		l := nuevoLectorDrive(lectorDriveConfig{
			identidad: func() sesionDrive {
				return sesionDrive{owner: auth.IdentitySnapshot{Subject: "alice", Organization: "acme"}, dentro: true, epoca: "ep-1", conClave: true}
			},
			abrir: func(context.Context) (*driveAbierto, error) {
				return &driveAbierto{
					datos: &driveDataMemoria{items: api.Compartidos{
						{File: api.File{ID: "f1", Name: "viejo.pdf", Path: "/viejo.pdf", UpdatedAt: reloj}},
					}},
					refrescar: func(context.Context) error { return pqvault.ErrIdentity },
					cerrar:    func() { cerrado.Store(true) },
				}, nil
			},
			actividad: actividad,
		})
		t.Cleanup(l.Close)

		l.Start()
		esperarCanal(t, cambios, "montaje inicial")
		_, _ = actividad.RecentDe(t.Context(), nil, 10)
		esperarCanal(t, cambios, "retirada automática tras error terminal")
		esperarHasta(t, cerrado.Load, "cierre del asa obsoleta")
		if l.Activo() {
			t.Fatal("el lector siguió activo tras un error terminal de bóveda")
		}
	})
}
