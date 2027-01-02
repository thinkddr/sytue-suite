// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almanaque"
	"git.sytue.eu/sytue/one/apps/nucleo/local/archivos"
	"git.sytue.eu/sytue/one/apps/nucleo/local/biblioteca"
	"git.sytue.eu/sytue/one/apps/nucleo/local/chat"
	"git.sytue.eu/sytue/one/apps/nucleo/local/correo"
	"git.sytue.eu/sytue/one/apps/nucleo/local/cuadernos"
	"git.sytue.eu/sytue/one/apps/nucleo/local/erp"
	"git.sytue.eu/sytue/one/apps/nucleo/local/fototeca"
	"git.sytue.eu/sytue/one/apps/nucleo/local/libreta"
	basesLocales "git.sytue.eu/sytue/one/apps/nucleo/local/tablas"
	"git.sytue.eu/sytue/one/apps/nucleo/local/videoteca"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets/fuentes"
)

const sinServidor = "https://sin-servidor.invalid"

type sinSecretos struct{}

func (sinSecretos) Guardar(string, string) error { return nil }
func (sinSecretos) Leer(string) (string, error)  { return "", errors.New("sin secretos") }
func (sinSecretos) Borrar(string) error          { return nil }

// bien es el valor, o el fin de la prueba.
func bien[T any](v T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

// Cada app, con su almacén de verdad y algo guardado en él: su widget lo enseña sin ningún
// servidor, y pulsar la fila (`sytue-<producto>:<ruta>`, lo que abre el lector nativo) lleva
// a ESE elemento con la clase que su `ejecutar.go` atiende.
//
// VISTO EN ROJO (2026-12-29): sin elementoDeRuta en recibir, a ninguna le llega su elemento;
// con la foto por su original de Drive, la fila va sin ruta.
func TestElWidgetDeCadaAppEnsenaYAbreLoDeEsteEquipo(t *testing.T) {
	ctx := t.Context()
	hoy := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	cerrar := func(t *testing.T, f func()) { t.Helper(); t.Cleanup(f) }
	disco := func(t *testing.T) *archivos.Archivos {
		t.Helper()
		return bien(archivos.Abrir(t.TempDir(), archivos.Opciones{Instalacion: "yo"}))(t)
	}
	ofimatica := func(producto string, kind api.DocKind) func(*testing.T) (any, string, string) {
		return func(t *testing.T) (any, string, string) {
			t.Helper()
			bib := bien(biblioteca.Abrir(t.TempDir(), producto, biblioteca.Persona{}))(t)
			docs := bien(api.NewPrivateDocs().WithPrivateData(bib))(t)
			if producto == "slides" {
				d := bien(api.NewPrivateSlides().WithPrivateData(bib))(t)
				return d, "documento", bien(d.Create(ctx, "Uno"))(t).ID
			}
			return docs, "documento", bien(docs.Create(ctx, kind, "Uno"))(t).ID
		}
	}
	for _, c := range []struct {
		producto string
		// datos crea una cosa en el almacén y dice con qué clase e identificador se abre; sin
		// clase, la fila la lee la app de su enlace.
		datos func(t *testing.T) (datos any, clase, id string)
	}{
		{"docs", ofimatica("docs", api.DocText)},
		{"sheets", ofimatica("sheets", api.DocSheet)},
		{"slides", ofimatica("slides", api.DocSlides)},
		{"contacts", func(t *testing.T) (any, string, string) {
			repo := bien(libreta.Abrir(ctx, t.TempDir(), "yo"))(t)
			cerrar(t, repo.Close)
			f := bien(api.NewContacts("", nil, nil).WithPrivateData(repo))(t)
			l := bien(f.CreateAddressBook(ctx, "Personal"))(t)
			return f, "contacto", bien(f.Create(ctx, l.ID, api.ContactInput{FormattedName: "Ana"}))(t).ID
		}},
		{"bases", func(t *testing.T) (any, string, string) {
			repo := bien(basesLocales.AbrirRepositorio(ctx, t.TempDir(), "yo", basesLocales.Opciones{}))(t)
			cerrar(t, repo.Close)
			f := bien(api.NewBases(sinServidor, nil, nil).WithPrivateData(repo))(t)
			return f, "base", bien(f.CreateBase(ctx, "Obras"))(t).ID
		}},
		{"photos", func(t *testing.T) (any, string, string) {
			repo := bien(fototeca.Abrir(ctx, t.TempDir(), "yo", fototeca.Opciones{}))(t)
			cerrar(t, repo.Close)
			f := bien(api.NewPhotos(sinServidor, nil, nil).WithPrivateData(repo))(t)
			var b bytes.Buffer
			if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
				t.Fatal(err)
			}
			return f, "foto", bien(f.ImportarFoto(ctx, "0b5c6f3e-1d2a-4c8e-9f00-112233445566", "playa.png", "image/png", &b, int64(b.Len())))(t).ID
		}},
		{"drive", func(t *testing.T) (any, string, string) {
			d := bien(api.NewDrive(sinServidor, nil, nil).WithPrivateData(disco(t)))(t)
			raiz := bien(d.Root(ctx))(t)
			bien(d.Upload(ctx, raiz.ID, "Q3 & Q4 · ñ+1.txt", "text/plain", strings.NewReader("x"), 1))(t)
			return d, "fichero", "/Q3 & Q4 · ñ+1.txt"
		}},
		{"pdf", func(t *testing.T) (any, string, string) {
			d := disco(t)
			p := bien(api.NewPDF(sinServidor, sinServidor, nil, nil).WithPrivateDrive(d))(t)
			ruta := filepath.Join(d.Raiz(), "PDF", "Contrato firmado.pdf")
			if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(ruta, []byte("%PDF-1.4"), 0o600); err != nil {
				t.Fatal(err)
			}
			return p, "fichero", ruta
		}},
		{"cast", func(t *testing.T) (any, string, string) {
			d := t.TempDir()
			teca := bien(videoteca.Abrir(videoteca.Opciones{Carpeta: filepath.Join(d, "v"), Datos: filepath.Join(d, "d"), Cache: filepath.Join(d, "c")}))(t)
			cerrar(t, teca.Cerrar)
			ruta := filepath.Join(d, "charla.webm")
			if err := os.WriteFile(ruta, []byte("\x1aE\xdf\xa3"), 0o600); err != nil {
				t.Fatal(err)
			}
			return bien(api.NewPrivateCast(teca))(t), "video", bien(teca.Apuntar(ctx, ruta))(t).ID
		}},
		{"erp", func(t *testing.T) (any, string, string) {
			cat, obl, err := erp.Cargar()
			if err != nil {
				t.Fatal(err)
			}
			alm := bien(erp.Abrir(t.TempDir(), cat))(t)
			cerrar(t, func() { _ = alm.Cerrar() })
			f := api.NewERP(erp.Base, nil, erp.NuevoServidor(cat, obl, alm).Cliente(), "es")
			r := bien(f.Crear(ctx, "contacto", map[string]any{"nombre": "Acme", "tipo": "organizacion"}))(t)
			if err := f.CrearActividad(ctx, "contacto", r.ID, "tarea", "Llamar", "2026-12-28"); err != nil {
				t.Fatal(err)
			}
			return f, "vista", "tareas"
		}},
		{"rooms", func(t *testing.T) (any, string, string) {
			d := t.TempDir()
			agg := chat.NuevoAgregador(filepath.Join(d, "preferencias.json"))
			agg.Poner(chat.CuentaNotas, bien(chat.AbrirNotas(filepath.Join(d, "notas"), "Notas", "general", ""))(t))
			cs := bien(agg.Channels(ctx, ""))(t)
			return agg, "canal", cs[0].ID
		}},
		{"mail", func(t *testing.T) (any, string, string) {
			b := bien(correo.Abrir(t.TempDir(), sinSecretos{}, correo.Red{}))(t)
			cerrar(t, b.Cerrar)
			return b, "", "" // sin cuentas no hay filas; la ruta, abajo
		}},
		{"calendar", func(t *testing.T) (any, string, string) {
			repo := bien(almanaque.AbrirRepositorio(ctx, t.TempDir(), "yo", almanaque.Opciones{}))(t)
			cerrar(t, repo.Close)
			f := bien(api.NewCalendars("", nil, nil).WithPrivateData(repo))(t)
			cal := bien(f.CreateCalendar(ctx, api.CalendarInput{Name: "personal", DisplayName: "Personal"}))(t)
			bien(f.CreateEvent(ctx, cal.ID, api.EventInput{Summary: "Dentista", Start: hoy.Add(time.Hour), End: hoy.Add(2 * time.Hour)}))(t)
			return f, "", "sytueoffice-calendar:/?date=2026-12-29"
		}},
		{"notes", func(t *testing.T) (any, string, string) {
			repo := bien(cuadernos.AbrirRepositorio(ctx, t.TempDir(), "yo", cuadernos.Opciones{}))(t)
			cerrar(t, repo.Close)
			f := bien(api.NewNotes("", nil, nil).WithPrivateData(repo))(t)
			c := bien(f.CreateNotebook(ctx, api.NotebookInput{Title: "Casa"}))(t)
			n := bien(f.CreateNote(ctx, c.ID, api.NoteInput{Kind: "text", Title: "Compra", Content: "Pan"}))(t)
			return f, "", "sytueoffice-notes:/notebooks/" + c.ID + "?note=" + n.ID
		}},
	} {
		t.Run(c.producto, func(t *testing.T) {
			datos, clase, id := c.datos(t)
			leer, ok := fuentes.DeEquipo(c.producto, fuentes.Comunes{
				Ahora: func() time.Time { return hoy }, Zona: func() *time.Location { return time.UTC },
			}, datos, "")
			if !ok {
				t.Fatal("sin fuente")
			}
			d, err := leer(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if !d.SoloConLaApp || len(d.Counters) == 0 && c.producto != "drive" {
				t.Errorf("el widget no dice que es de este equipo o no cuenta nada: %+v", d)
			}
			if c.producto == "mail" {
				return
			}
			if len(d.Items) == 0 || d.Items[0].Route == "" {
				t.Fatalf("sin filas que abrir: %+v", d.Items)
			}
			gotClase, got := recibido(t, c.producto, d.Items[0].Route)
			if gotClase != clase || got != id {
				t.Errorf("%s abre %q %q; quiero %q %q", d.Items[0].Route, gotClase, got, clase, id)
			}
		})
	}
}

// recibido es lo que recibe la app al abrir una ruta de la suite: clase e identificador si es
// un elemento, o el enlace entero.
func recibido(t *testing.T, producto, ruta string) (clase, id string) {
	t.Helper()
	if !widgets.ValidRoute(ruta) {
		t.Fatalf("ruta %q", ruta)
	}
	u, err := url.Parse(api.EsquemaOffice + producto + ":" + ruta)
	if err != nil {
		t.Fatal(err)
	}
	a := test.NewApp()
	defer a.Quit()
	l := &App{A: a, arrancada: true}
	l.AlAbrirElemento(func(c, i string) { clase, id = c, i })
	l.AlAbrirEnlace(func(u *url.URL) { id = u.String() })
	l.recibir(u)
	return clase, id
}

// Lo que no sale de un almacén de arriba: el hilo de Mail, la agenda y la actividad de One,
// las carpetas de Drive, los álbumes, los canales con barras y las acciones rápidas.
func TestLasDireccionesDeLaSuiteAbrenSuElemento(t *testing.T) {
	dia := time.Date(2026, 12, 29, 18, 0, 0, 0, time.UTC)
	for _, c := range [][4]string{
		{"mail", fuentes.RutaHilo("<t1@sytue.eu>"), "hilo", "<t1@sytue.eu>"},
		{"one", fuentes.RutaAgenda(dia, false), ClaseDia, "2026-12-29"},
		{"one", fuentes.RutaAgenda(dia, true), ClaseDia, "2026-12-29"},
		{"drive", fuentes.RutaDrive("Proyectos 2026", true), "carpeta", "/Proyectos 2026"},
		{"drive", "/?preview=%2F..%2F..%2Fetc%2Fpasswd", "fichero", "/etc/passwd"}, // desde la raíz de Drive
		{"photos", fuentes.RutaAlbum("al1"), "album", "al1"},
		{"rooms", fuentes.RutaCanal("google|spaces/AAA"), "canal", "google|spaces/AAA"},
		{"contacts", "/?action=create", ClaseAccion, AccionCrear},
		{"notes", "/?action=create", ClaseAccion, AccionCrear},
		{"docs", "/?action=create", ClaseAccion, AccionCrear},
		{"sheets", "/?action=create", ClaseAccion, AccionCrear},
		{"slides", "/?action=create", ClaseAccion, AccionCrear},
		{"rooms", "/?action=create", ClaseAccion, AccionCrear},
		{"photos", "/?action=upload", ClaseAccion, AccionSubir},
		{"drive", "/?action=upload", ClaseAccion, AccionSubir},
		{"one", "/?action=search", ClaseAccion, AccionBuscar},
		{"calendar", "/?action=create", "", "sytueoffice-calendar:/?action=create"},
		{"mail", "/?action=compose", "", "sytueoffice-mail:/?action=compose"},
		{"one", fuentes.RutaActividad(), "", "sytueoffice-one:/actividad"},
		{"rooms", "/cuentas?accion=quitar&id=c1", "", "sytueoffice-rooms:/cuentas?accion=quitar&id=c1"},
	} {
		if clase, id := recibido(t, c[0], c[1]); clase != c[2] || id != c[3] {
			t.Errorf("%s %s abre %q %q; quiero %q %q", c[0], c[1], clase, id, c[2], c[3])
		}
	}
}

// Docus, Calcus y Diapos: «nuevo», desde su icono, y un documento, desde una fila.
func TestAlAbrirDocumento(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	l, creados, abiertos := &App{A: a, arrancada: true}, 0, []string{}
	l.AlAbrirDocumento(func() { creados++ }, func(id string) { abiertos = append(abiertos, id) })
	l.entregarElemento(ClaseAccion, AccionCrear)
	l.entregarElemento(ClaseAccion, AccionBuscar)
	l.entregarElemento("documento", "d1")
	if creados != 1 || !slices.Equal(abiertos, []string{"d1"}) {
		t.Errorf("crea %d y abre %v", creados, abiertos)
	}
}

// Cada app publica su widget y, si el widget o su icono ofrecen acciones, las atiende.
//
// VISTO EN ROJO (2026-12-29): quitando `l.Widget` de una, y `ClaseAccion` de otra.
func TestTodasLasAppsPublicanSuWidget(t *testing.T) {
	dirs := bien(filepath.Glob(filepath.Join("apps", "*", "ejecutar.go")))(t)
	conWidget := fuentes.Registradas()
	if len(dirs) != len(conWidget) {
		t.Errorf("%d apps y %d widgets", len(dirs), len(conWidget))
	}
	conAccion := []string{"calcus", "contacts", "diapos", "docus", "drive", "hub", "notes", "photos", "rooms"}
	for _, f := range dirs {
		app, codigo := filepath.Base(filepath.Dir(f)), string(bien(os.ReadFile(f))(t))
		if !strings.Contains(codigo, "l.Widget(") {
			t.Errorf("%s no publica su widget", app)
		}
		if slices.Contains(conAccion, app) && !strings.Contains(codigo, "local.ClaseAccion") && !strings.Contains(codigo, "l.AlAbrirDocumento(") {
			t.Errorf("%s no atiende las acciones de su icono", app)
		}
	}
}
