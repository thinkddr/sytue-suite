// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/lienzo"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

// drivePrivadoDePrueba es el Drive de la bóveda de Ana con lo que acaba de subir.
type drivePrivadoDePrueba struct {
	api.DriveData
	nombre string
}

func (drivePrivadoDePrueba) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: "org", Subject: "ana", Product: "drive"}
}

func (drivePrivadoDePrueba) Root(context.Context) (api.Folder, error) {
	return api.Folder{ID: "raiz"}, nil
}

func (d drivePrivadoDePrueba) Children(context.Context, string, string) (api.Children, error) {
	return api.Children{Files: []api.File{{ID: "f", Name: d.nombre, SizeBytes: 1}}}, nil
}

// TestElWidgetDeDriveLeeElDrivePrivadoAbierto: el Drive de la cuenta vive en la bóveda (o
// en Matrix) y su fuente del servidor está congelada. Sin la vista montada —iOS en segundo
// plano, sin la clave— no se publica nada (ni lo congelado); con la vista montada se
// publica lo que hay en el Drive privado, con la ruta de cada fila; y al cerrarla (otra
// cuenta, cerrar sesión) lo publicado se queda, con su antigüedad.
func TestElWidgetDeDriveLeeElDrivePrivadoAbierto(t *testing.T) {
	t.Cleanup(widgets.SimularLector(true))
	aparte(t)
	app := test.NewApp()
	defer app.Quit()
	s := suiteConSesion(t, appDeWidget{App: app, id: "eu.sytue.drive", esquema: "sytue-drive"}, "ana")
	reloj := widgets.NuevoRelojDePrueba(time.Now())
	s.ProbarWidgetsCon(reloj.Opciones(widgets.OpcionesPublicador{}))
	pub := s.PublicadorWidget(s.FuenteWidget(nil))
	if pub == nil {
		t.Fatal("Drive sin publicador")
	}
	// El servidor, congelado, enseñaría lo de antes de pasar a la bóveda.
	congelado := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/quota" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		t.Errorf("el widget de Drive leyó el servidor congelado: %s", r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer congelado.Close()

	pub.Avisar()
	reloj.Avanzar(2 * time.Second)
	if _, err := widgets.Read("eu.sytue.drive"); err == nil {
		t.Fatal("sin el Drive privado abierto se publicó algo")
	}

	cuenta := api.NewDrive(congelado.URL, nil, nil)
	datos, err := cuenta.WithPrivateData(drivePrivadoDePrueba{nombre: "Recién subido.pdf"})
	if err != nil {
		t.Fatal(err)
	}
	vida, cerrar := context.WithCancel(context.Background())
	s.WidgetDesdeDrivePrivado(vida, datos, cuenta)
	reloj.Avanzar(2 * time.Second)
	snap, err := widgets.Read("eu.sytue.drive")
	if err != nil || len(snap.Items) != 1 || snap.Items[0].Title != "Recién subido.pdf" || !snap.SoloConLaApp ||
		snap.Items[0].Route != "/?preview=%2FReci%C3%A9n%20subido.pdf" {
		t.Fatalf("con el Drive privado abierto: %+v, %v", snap, err)
	}

	cerrar()
	pub.Avisar()
	reloj.Avanzar(2 * time.Second)
	if snap, err := widgets.Read("eu.sytue.drive"); err != nil || len(snap.Items) != 1 {
		t.Fatalf("al cerrar el Drive privado se perdió lo publicado: %+v, %v", snap, err)
	}
}

// basesPrivadasDePrueba es el repositorio de Bases de Ana, ya en Matrix.
type basesPrivadasDePrueba struct {
	api.BasesData
	nombre string
}

func (basesPrivadasDePrueba) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: "org", Subject: "ana", Product: "bases"}
}

func (b basesPrivadasDePrueba) ListBases(context.Context) ([]api.BasesBase, error) {
	return []api.BasesBase{{ID: "0b5c6f3e-1d2a-4c8e-9f00-112233445566", Name: b.nombre}}, nil
}

// TestElWidgetDeUnaAppDeRegistrosLeeSuRepositorioEnMatrix: lo mismo que Drive para las
// apps de registros con la cuenta en Matrix (Calendar, Contacts, Notes, Photos, Bases,
// ERP, Cast y la ofimática). Sin el repositorio montado no se publica lo del servidor
// congelado; montado, lo que hay en él; y con la vista ya cerrada lo publicado se queda.
func TestElWidgetDeUnaAppDeRegistrosLeeSuRepositorioEnMatrix(t *testing.T) {
	t.Cleanup(widgets.SimularLector(true))
	aparte(t)
	app := test.NewApp()
	defer app.Quit()
	s := suiteConSesion(t, appDeWidget{App: app, id: "eu.sytue.bases", esquema: "sytue-bases"}, "ana")
	reloj := widgets.NuevoRelojDePrueba(time.Now())
	s.ProbarWidgetsCon(reloj.Opciones(widgets.OpcionesPublicador{}))
	pub := s.PublicadorWidget(s.FuenteWidget(nil))
	if pub == nil {
		t.Fatal("Bases sin publicador")
	}
	pub.Avisar()
	reloj.Avanzar(2 * time.Second)
	if _, err := widgets.Read("eu.sytue.bases"); err == nil {
		t.Fatal("sin el repositorio ni el modo de la fuente se publicó algo")
	}

	congelado := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("el widget de Bases leyó el servidor congelado: %s", r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer congelado.Close()
	datos, err := api.NewBases(congelado.URL, nil, nil).WithPrivateData(basesPrivadasDePrueba{nombre: "Inventario"})
	if err != nil {
		t.Fatal(err)
	}
	vida, cerrar := context.WithCancel(context.Background())
	// Una fachada que no es la de su producto no monta nada.
	s.WidgetDesdeRegistrosPrivados(vida, nil, api.NewDocs(congelado.URL, nil, nil))
	s.WidgetDesdeRegistrosPrivados(vida, nil, datos)
	reloj.Avanzar(2 * time.Second)
	snap, err := widgets.Read("eu.sytue.bases")
	if err != nil || len(snap.Items) != 1 || snap.Items[0].Title != "Inventario" || !snap.SoloConLaApp ||
		snap.Items[0].Route != "/base/0b5c6f3e-1d2a-4c8e-9f00-112233445566" {
		t.Fatalf("con el repositorio abierto: %+v, %v", snap, err)
	}

	cerrar()
	pub.Avisar()
	reloj.Avanzar(2 * time.Second)
	if snap, err := widgets.Read("eu.sytue.bases"); err != nil || len(snap.Items) != 1 {
		t.Fatalf("al cerrar el repositorio se perdió lo publicado: %+v, %v", snap, err)
	}
}

// calendarioDeOneDePrueba es el repositorio de Calendar de Ana, ya en Matrix, que One
// abre para su agenda.
type calendarioDeOneDePrueba struct {
	api.CalendarData
	cuando time.Time
}

func (calendarioDeOneDePrueba) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: "org", Subject: "ana", Product: "calendar"}
}

func (calendarioDeOneDePrueba) List(context.Context) ([]api.Calendar, error) {
	return []api.Calendar{{ID: "personal"}}, nil
}

func (c calendarioDeOneDePrueba) Instances(context.Context, string, time.Time, time.Time) ([]api.Instance, error) {
	return []api.Instance{{Event: api.Event{ID: "e1", Summary: "Revisión"}, Start: c.cuando, End: c.cuando.Add(time.Hour)}}, nil
}

// TestElWidgetDeOneLeeElCalendarioQueAbre: la agenda del widget de One es la de Calendar.
// Con la cuenta de Calendar en Matrix el servidor está congelado, así que One abre ese
// calendario, como Mail la libreta, y su widget lo lee mientras esté abierto; cerrado, lo
// publicado se queda.
//
// VISTO EN ROJO con One fuera de esWidgetPrivado: no se publicó nada (eu.sytue.one.json no
// existía).
func TestElWidgetDeOneLeeElCalendarioQueAbre(t *testing.T) {
	t.Cleanup(widgets.SimularLector(true))
	aparte(t)
	app := test.NewApp()
	defer app.Quit()
	s := suiteConSesion(t, appDeWidget{App: app, id: "eu.sytue.one", esquema: "sytue-one"}, "ana")
	reloj := widgets.NuevoRelojDePrueba(time.Now())
	s.ProbarWidgetsCon(reloj.Opciones(widgets.OpcionesPublicador{}))
	pub := s.PublicadorWidget(s.FuenteWidget(nil))
	if pub == nil {
		t.Fatal("One sin publicador")
	}
	caido := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer caido.Close()
	datos, err := api.NewCalendars(caido.URL, nil, nil).WithPrivateData(calendarioDeOneDePrueba{cuando: time.Now().Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	vida, cerrar := context.WithCancel(context.Background())
	s.WidgetDesdeRegistrosPrivados(vida, nil, datos)
	reloj.Avanzar(2 * time.Second)
	snap, err := widgets.Read("eu.sytue.one")
	if err != nil || len(snap.Items) != 1 || snap.Items[0].Title != "Revisión" || !snap.SoloConLaApp {
		t.Fatalf("con el calendario abierto: %+v, %v", snap, err)
	}

	cerrar()
	pub.Avisar()
	reloj.Avanzar(2 * time.Second)
	if snap, err := widgets.Read("eu.sytue.one"); err != nil || len(snap.Items) != 1 {
		t.Fatalf("al cerrar el calendario se perdió lo publicado: %+v, %v", snap, err)
	}
}

// notasPrivadasDePrueba es el repositorio de Notes de Ana, ya en Matrix, con una tarea.
type notasPrivadasDePrueba struct {
	api.NotesData
	hecha bool
}

func (*notasPrivadasDePrueba) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: "org", Subject: "ana", Product: "notes"}
}

func (*notasPrivadasDePrueba) ListNotebooks(context.Context) ([]api.Notebook, error) {
	return []api.Notebook{{ID: "nb", Title: "Diario"}}, nil
}

func (n *notasPrivadasDePrueba) ListNotes(context.Context, string) ([]api.Note, error) {
	return []api.Note{{ID: "t1", Kind: "task", Title: "Llamar", Checked: n.hecha}}, nil
}

func (n *notasPrivadasDePrueba) UpdateNote(_ context.Context, _, _ string, in api.NoteInput) (api.Note, error) {
	n.hecha = in.Checked != nil && *in.Checked
	return api.Note{}, nil
}

// TestCompletarDesdeElWidgetConLaAppAbierta: el widget de Notes sale con su casilla y su
// lienzo; lo que se pide desde él lo hace la app en su repositorio en menos de medio
// minuto, y lo publica.
func TestCompletarDesdeElWidgetConLaAppAbierta(t *testing.T) {
	const id = "eu.sytue.notes"
	t.Cleanup(widgets.SimularLector(true))
	lienzo.Encendido = true
	t.Cleanup(func() { lienzo.Encendido = false })
	aparte(t)
	app := test.NewApp()
	defer app.Quit()
	s := suiteConSesion(t, appDeWidget{App: app, id: id, esquema: "sytue-notes"}, "ana")
	reloj := widgets.NuevoRelojDePrueba(time.Now())
	s.ProbarWidgetsCon(reloj.Opciones(widgets.OpcionesPublicador{}))
	if s.PublicadorWidget(s.FuenteWidget(nil)) == nil {
		t.Fatal("Notes sin publicador")
	}
	if err := widgets.PedirSuperficies(id, "", widgets.Superficie{Familia: "small", Ancho: 158, Alto: 158, Escala: 1}); err != nil {
		t.Fatal(err)
	}
	repositorio := &notasPrivadasDePrueba{}
	fachada, err := api.NewNotes("http://127.0.0.1:9", nil, nil).WithPrivateData(repositorio)
	if err != nil {
		t.Fatal(err)
	}
	s.WidgetDesdeRegistrosPrivados(t.Context(), nil, fachada)
	reloj.Avanzar(2 * time.Second)
	snap, err := widgets.Read(id)
	if err != nil || len(snap.Items) != 1 || snap.Items[0].Ref != "t1" || snap.Items[0].Action != widgets.AccionCompletar {
		t.Fatalf("la tarea sale sin casilla: %+v, %v", snap.Items, err)
	}
	dir, err := ajustes.Carpeta()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "widgets", "lienzos", id, "small.dark.png")); err != nil {
		t.Fatalf("Notes se diseña con Fyne y no hay lienzo: %v", err)
	}

	if err := widgets.PedirAccion(id, "", widgets.Accion{Ref: "t1", Action: widgets.AccionCompletar, At: time.Now().Unix()}); err != nil {
		t.Fatal(err)
	}
	reloj.Avanzar(widgets.VigiaAccionesWidget + 2*time.Second)
	if !repositorio.hecha {
		t.Fatal("lo pedido desde el widget no se ha hecho")
	}
	if snap, err := widgets.Read(id); err != nil || snap.Items[0].Badge != "✓" || snap.Items[0].Action != "" {
		t.Fatalf("no se ha publicado: %+v, %v", snap.Items, err)
	}
}
