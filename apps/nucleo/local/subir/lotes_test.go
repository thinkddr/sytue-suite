// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package subir

// VISTO EN ROJO (2026-12-29): cada una ha fallado con ofrecer siempre lo ya subido, sin parar
// cuando no hay red, sin guardar los apuntes, subiendo otra vez la foto que ya está, dejando la
// ficha del vídeo a medias, o borrando la base a medias que la persona ha renombrado.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almanaque"
	"git.sytue.eu/sytue/one/apps/nucleo/local/biblioteca"
	"git.sytue.eu/sytue/one/apps/nucleo/local/cuadernos"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/fototeca"
	"git.sytue.eu/sytue/one/apps/nucleo/local/libreta"
	"git.sytue.eu/sytue/one/apps/nucleo/local/tablas"
	"git.sytue.eu/sytue/one/apps/nucleo/local/videoteca"
)

const sinServidor = "https://sin-servidor.invalid"

type sesion struct{}

func (sesion) AccessToken(context.Context) (string, error) { return "t", nil }
func (sesion) Invalidate(string)                           {}

// equipo es el espacio de una persona que ha usado las apps sin cuenta en este equipo.
func equipo(t *testing.T) *espacio.Espacio {
	t.Helper()
	casa := t.TempDir()
	t.Setenv("SYTUE_OFFICE_DATOS", "")
	for k, v := range map[string]string{"HOME": "", "XDG_CONFIG_HOME": ".config", "XDG_CACHE_HOME": ".cache", "AppData": "AppData", "LocalAppData": "LocalAppData", "USERPROFILE": ""} {
		t.Setenv(k, filepath.Join(casa, v))
	}
	return bien(espacio.Abrir(""))(t)
}

// subirTodo sube lo que falta y dice cómo ha ido. Al acabar, volver a mirar no ofrece nada.
func subirTodo(t *testing.T, dir string, abrir func() (*Lote, error)) Parte {
	t.Helper()
	tr := Nuevo(memoria(t, dir), bien(abrir())(t))
	parte, err := tr.Subir(t.Context(), nil)
	tr.Cerrar()
	if err != nil || len(parte.Fallidos) != 0 || parte.Faltan != 0 {
		t.Fatalf("%+v %v", parte, err)
	}
	otra := Nuevo(memoria(t, dir), bien(abrir())(t))
	defer otra.Cerrar()
	if n := otra.Pendientes(); n != 0 {
		t.Fatalf("recién subido quedan %d", n)
	}
	return parte
}

// foto es lo que hay en la carpeta de datos, para comprobar que subir no la toca. Los ficheros
// de trabajo de SQLite no cuentan: leer una base los puede crear, vacíos.
func foto(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	if err := filepath.WalkDir(dir, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || strings.HasSuffix(ruta, "-shm") || strings.HasSuffix(ruta, "-wal") {
			return err
		}
		if d.IsDir() {
			out[ruta] = "carpeta"
			return nil
		}
		out[ruta], err = sumaDe(ruta)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

func igualQueAntes(t *testing.T, dir string, antes map[string]string) {
	t.Helper()
	for ruta, suma := range foto(t, dir) {
		if antes[ruta] != suma {
			t.Errorf("subir ha tocado %s", ruta)
		}
		delete(antes, ruta)
	}
	for ruta := range antes {
		t.Errorf("subir ha quitado %s", ruta)
	}
}

// Quien nunca usó una app sin cuenta no tiene nada, y mirarlo no crea ningún fichero.
func TestSinNadaGuardadoNoHayLote(t *testing.T) {
	e := equipo(t)
	antes := foto(t, e.Rutas.Datos)
	for nombre, abrir := range map[string]func() (*Lote, error){
		"contactos":  func() (*Lote, error) { return Contactos(t.Context(), e, nil) },
		"calendario": func() (*Lote, error) { return Calendario(t.Context(), e, nil, Importador{}) },
		"cuadernos":  func() (*Lote, error) { return Cuadernos(t.Context(), e, nil) },
		"documentos": func() (*Lote, error) { return Documentos(t.Context(), e, "docs", nil) },
		"bases":      func() (*Lote, error) { return Bases(t.Context(), e, nil) },
		"fotos":      func() (*Lote, error) { return Fotos(t.Context(), e, nil, nil) },
		"videos":     func() (*Lote, error) { return Videos(e, nil) },
		"ficheros":   func() (*Lote, error) { return Ficheros(t.Context(), filepath.Join(e.Rutas.Datos, "Drive"), "", nil) },
		"pdf":        func() (*Lote, error) { return Ficheros(t.Context(), filepath.Join(e.Rutas.Datos, "Drive"), "PDF", nil) },
	} {
		l, err := abrir()
		if err != nil || l != nil && len(l.Elementos) > 0 {
			t.Errorf("%s: %+v %v", nombre, l, err)
		}
	}
	igualQueAntes(t, e.Rutas.Datos, antes)
}

func TestSubirContactos(t *testing.T) {
	ctx, e, dir := t.Context(), equipo(t), t.TempDir()
	abierta := func(carpeta, sujeto string) (*api.Contacts, func()) {
		repo := bien(libreta.Abrir(ctx, carpeta, sujeto))(t)
		return bien(api.NewContacts("", nil, nil).WithPrivateData(repo))(t), repo.Close
	}
	aqui, cerrar := abierta(e.Rutas.Producto("contacts"), e.ID)
	personal := bien(aqui.AddressBooks(ctx))(t)
	if len(personal) == 0 {
		personal = append(personal, bien(aqui.CreateAddressBook(ctx, "Personal"))(t))
	}
	trabajo := bien(aqui.CreateAddressBook(ctx, "Trabajo"))(t)
	ana := bien(aqui.Create(ctx, personal[0].ID, api.ContactInput{FormattedName: "Ana", Emails: []api.ContactEmail{{Email: "ana@x.eu"}}, Note: "la del 3.º"}))(t)
	bien(aqui.Create(ctx, personal[0].ID, api.ContactInput{FormattedName: "Luis", Phones: []api.ContactPhone{{Phone: "+34 600 11 22 33"}}}))(t)
	eva := bien(aqui.Create(ctx, trabajo.ID, api.ContactInput{FormattedName: "Eva"}))(t)
	if err := aqui.SetFavorite(ctx, ana.UID, true); err != nil {
		t.Fatal(err)
	}
	socios := bien(aqui.CreateGroup(ctx, trabajo.ID, "Socios"))(t)
	if err := aqui.BatchGroupMembers(ctx, socios.ID, []string{eva.UID}, true); err != nil {
		t.Fatal(err)
	}
	cerrar()
	antes := foto(t, e.Rutas.Datos)

	alla, fin := abierta(t.TempDir(), "cuenta")
	defer fin()
	suya := bien(alla.AddressBooks(ctx))(t)
	if len(suya) == 0 {
		suya = append(suya, bien(alla.CreateAddressBook(ctx, "Mis contactos"))(t))
	}
	// Luis ya está en la cuenta, con el teléfono escrito de otra manera.
	bien(alla.Create(ctx, suya[0].ID, api.ContactInput{FormattedName: "luis", Phones: []api.ContactPhone{{Phone: "+34600112233"}}}))(t)

	abrir := func() (*Lote, error) { return Contactos(ctx, e, alla) }
	if p := subirTodo(t, dir, abrir); p.Subidos != 2 || p.YaEstaban != 1 {
		t.Errorf("%+v", p)
	}
	igualQueAntes(t, e.Rutas.Datos, antes)
	libros := bien(alla.AddressBooks(ctx))(t)
	i := slices.IndexFunc(libros, func(b api.AddressBook) bool { return nombreDeLibro(b) == "Trabajo" })
	if len(libros) != 2 || i < 0 {
		t.Fatalf("libretas %+v", libros)
	}
	deTrabajo := bien(alla.InBookPage(ctx, libros[i].ID, ""))(t).Contacts
	grupos := bien(alla.Groups(ctx, libros[i].ID))(t)
	if len(deTrabajo) != 1 || deTrabajo[0].DisplayName() != "Eva" || len(grupos) != 1 || grupos[0].Name != "Socios" || !slices.Equal(grupos[0].Members, []string{deTrabajo[0].UID}) {
		t.Errorf("trabajo %+v, etiquetas %+v", deTrabajo, grupos)
	}
	personales := bien(alla.InBookPage(ctx, suya[0].ID, ""))(t).Contacts
	j := slices.IndexFunc(personales, func(c api.Contact) bool { return c.DisplayName() == "Ana" })
	if len(personales) != 2 || j < 0 || personales[j].Note != "la del 3.º" || !slices.Equal(bien(alla.Favorites(ctx))(t), []string{personales[j].UID}) {
		t.Errorf("personales %+v", personales)
	}
	// Aun sin memoria (otro ordenador, un ajuste borrado) no se duplica nada.
	if p := subirTodo(t, t.TempDir(), abrir); p.Subidos != 0 || p.YaEstaban != 3 {
		t.Errorf("sin memoria: %+v", p)
	}
}

func TestSubirCalendario(t *testing.T) {
	ctx, e, dir := t.Context(), equipo(t), t.TempDir()
	abierto := func(carpeta, sujeto string) (*api.Calendars, func()) {
		repo := bien(almanaque.AbrirRepositorio(ctx, carpeta, sujeto, almanaque.Opciones{}))(t)
		return bien(api.NewCalendars("", nil, nil).WithPrivateData(repo))(t), repo.Close
	}
	aqui, cerrar := abierto(e.Rutas.Producto("calendar"), e.ID)
	obra := bien(aqui.CreateCalendar(ctx, api.CalendarInput{Name: "obra", DisplayName: "Obra", Color: "#D50000"}))(t)
	otro := bien(aqui.CreateCalendar(ctx, api.CalendarInput{Name: "casa", DisplayName: "Casa"}))(t)
	dia := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	bien(aqui.CreateEvent(ctx, obra.ID, api.EventInput{Summary: "Visita, planta 2", Start: dia, End: dia.Add(time.Hour), RRule: "FREQ=WEEKLY"}))(t)
	bien(aqui.CreateEvent(ctx, otro.ID, api.EventInput{UID: "repe", Summary: "Dentista", Start: dia, End: dia.Add(time.Hour)}))(t)
	bien(aqui.CreateEvent(ctx, otro.ID, api.EventInput{Summary: "Cena", Start: dia, End: dia.Add(time.Hour)}))(t)
	cerrar()
	antes := foto(t, e.Rutas.Datos)

	alla, fin := abierto(t.TempDir(), "cuenta")
	defer fin()
	suya := bien(alla.CreateCalendar(ctx, api.CalendarInput{Name: "c", DisplayName: "casa"}))(t)
	bien(alla.CreateEvent(ctx, suya.ID, api.EventInput{UID: "repe", Summary: "Dentista", Start: dia, End: dia.Add(time.Hour)}))(t)
	con := Importador{
		Separar: func(ics string) []Evento { return []Evento{{ICS: ics}} },
		Crear: func(ctx context.Context, cals *api.Calendars, cal, ics string) (bool, error) {
			_, err := cals.CreateEvent(ctx, cal, api.EventInput{Summary: resumenDe(ics), Start: dia, End: dia.Add(time.Hour)})
			return false, err
		},
	}
	abrir := func() (*Lote, error) { return Calendario(ctx, e, alla, con) }
	if p := subirTodo(t, dir, abrir); p.Subidos != 2 || p.YaEstaban != 1 {
		t.Errorf("%+v", p)
	}
	igualQueAntes(t, e.Rutas.Datos, antes)
	cals := bien(alla.List(ctx))(t)
	i := slices.IndexFunc(cals, func(c api.Calendar) bool { return c.Title() == "Obra" })
	if i < 0 || !strings.EqualFold(cals[i].Color, "#D50000") {
		t.Fatalf("calendarios %+v", cals)
	}
	if ics := string(bien(alla.ExportICS(ctx, cals[i].ID))(t)); !strings.Contains(ics, `Visita\, planta 2`) {
		t.Errorf("obra: %s", ics)
	}
	if ics := string(bien(alla.ExportICS(ctx, suya.ID))(t)); strings.Count(ics, "BEGIN:VEVENT") != 2 {
		t.Errorf("casa: %s", ics)
	}
}

const imagenEnLinea = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

func TestSubirCuadernos(t *testing.T) {
	ctx, e, dir := t.Context(), equipo(t), t.TempDir()
	abierto := func(carpeta, sujeto string) (*api.Notes, func()) {
		repo := bien(cuadernos.AbrirRepositorio(ctx, carpeta, sujeto, cuadernos.Opciones{}))(t)
		return bien(api.NewNotes("", nil, nil).WithPrivateData(repo))(t), repo.Close
	}
	aqui, cerrar := abierto(e.Rutas.Producto("notes"), e.ID)
	casa := bien(aqui.CreateNotebook(ctx, api.NotebookInput{Title: "Casa", Emoji: "🏠"}))(t)
	cocina := bien(aqui.CreateNotebook(ctx, api.NotebookInput{Title: "Cocina", ParentID: &casa.ID}))(t)
	bien(aqui.CreateNotebook(ctx, api.NotebookInput{Title: "Vacío"}))(t)
	compra := bien(aqui.CreateNote(ctx, cocina.ID, api.NoteInput{Kind: "text", Title: "Compra", Content: `<p>Pan <a href="file:///tmp/x.txt">lista</a></p>`}))(t)
	datos := json.RawMessage(`{"attachments":[{"id":"1-a","name":"plano.png","dataUrl":"` + imagenEnLinea + `"}]}`)
	bien(aqui.CreateNote(ctx, cocina.ID, api.NoteInput{Kind: "image", Title: "Plano", Data: datos}))(t)
	tarea := bien(aqui.CreateNote(ctx, cocina.ID, api.NoteInput{Kind: "todo", Title: "Pintar"}))(t)
	bien(aqui.SetReminder(ctx, tarea.ID, api.NoteReminderInput{DueAt: time.Now().Add(48 * time.Hour), TZID: "Europe/Madrid"}))(t)
	prioridad := bien(aqui.SaveTag(ctx, "", api.TagInput{Name: "Prioridad", States: []api.TagStateInput{{Name: "Alta", Color: "#d50000"}, {Name: "Baja", Color: "#0000d5"}}}))(t)
	if err := aqui.SetNoteState(ctx, tarea.ID, prioridad.ID, prioridad.States[0].ID); err != nil {
		t.Fatal(err)
	}
	bien(aqui.CreateNote(ctx, cocina.ID, api.NoteInput{Kind: "crossref", Title: "Ver", Links: []api.NoteLink{{TargetKind: "note", TargetID: compra.ID, Label: "Compra de hoy"}}}))(t)
	hoy := bien(aqui.DailyNotebook(ctx, "2026-12-29", "29 de diciembre", false))(t)
	bien(aqui.CreateNote(ctx, hoy.ID, api.NoteInput{Kind: "text", Title: "Hoy"}))(t)
	cerrar()
	antes := foto(t, e.Rutas.Datos)

	alla, fin := abierto(t.TempDir(), "cuenta")
	defer fin()
	diario := bien(alla.DailyNotebook(ctx, "2026-12-29", "Mi diario", false))(t)
	abrir := func() (*Lote, error) { return Cuadernos(ctx, e, alla) }
	if p := subirTodo(t, dir, abrir); p.Subidos != 3 || p.Sin != 0 {
		t.Errorf("%+v", p)
	}
	igualQueAntes(t, e.Rutas.Datos, antes)

	libros := map[string]api.Notebook{}
	for _, nb := range bien(alla.ListNotebooks(ctx))(t) {
		libros[nb.Title] = nb
	}
	if len(libros) != 3 || libros["Casa"].Emoji != "🏠" || libros["Cocina"].ParentID == nil || *libros["Cocina"].ParentID != libros["Casa"].ID {
		t.Fatalf("cuadernos %+v", libros)
	}
	if ns := bien(alla.ListNotes(ctx, diario.ID))(t); len(ns) != 1 || ns[0].Title != "Hoy" {
		t.Errorf("el diario %+v", ns)
	}
	notas := map[string]api.Note{}
	for _, n := range bien(alla.ListNotes(ctx, libros["Cocina"].ID))(t) {
		notas[n.Title] = n
	}
	if c := notas["Compra"].Content; !strings.Contains(c, "lista") || strings.Contains(c, "file:") {
		t.Errorf("la compra %q", c)
	}
	if n := notas["Plano"]; n.Kind != "text" || !strings.Contains(n.Content, `src="adjunto:1-a"`) || !strings.Contains(string(n.Data), imagenEnLinea) {
		t.Errorf("la imagen %+v", n)
	}
	if n := notas["Pintar"]; n.Kind != "todo" || len(n.States) != 1 || n.States[0].Name != "Alta" {
		t.Errorf("la tarea %+v", n)
	}
	if n := notas["Ver"]; n.Kind != "text" || n.Content != "<p>Compra de hoy</p>" || len(n.Links) != 0 {
		t.Errorf("la que enlazaba %+v", n)
	}
	if rs := bien(alla.ListReminders(ctx))(t); len(rs) != 1 || rs[0].NoteID != notas["Pintar"].ID {
		t.Errorf("recordatorios %+v", rs)
	}

	// Una nota nueva y otra cambiada: suben solas al mismo cuaderno, y la de allí se queda.
	otraVez, cerrar := abierto(e.Rutas.Producto("notes"), e.ID)
	bien(otraVez.CreateNote(ctx, cocina.ID, api.NoteInput{Kind: "text", Title: "Nueva"}))(t)
	contenido := "<p>Pan y leche</p>"
	in := compra.Input()
	in.Content = contenido
	bien(otraVez.UpdateNote(ctx, compra.ID, cocina.ID, in))(t)
	cerrar()
	if p := subirTodo(t, dir, abrir); p.Subidos != 1 {
		t.Errorf("la segunda vez %+v", p)
	}
	ns := bien(alla.ListNotes(ctx, libros["Cocina"].ID))(t)
	compras := 0
	for _, n := range ns {
		if n.Title == "Compra" {
			compras++
		}
	}
	if len(ns) != 6 || compras != 2 {
		t.Errorf("quedan %d notas y %d compras", len(ns), compras)
	}
}

func TestSubirDocumentos(t *testing.T) {
	ctx, e, dir := t.Context(), equipo(t), t.TempDir()
	abierta := func(carpeta string) *api.Docs {
		return bien(api.NewPrivateDocs().WithPrivateData(bien(biblioteca.Abrir(carpeta, "docs", biblioteca.Persona{ID: "yo", Nombre: "Yo"}))(t)))(t)
	}
	clave := api.DocContentKey(api.DocText)
	guardar := func(d *api.Docs, id, texto string, contador uint64) {
		t.Helper()
		bien(d.SaveContent(ctx, id, clave, texto, api.DocDot{Actor: "a", Counter: contador}, 1, false))(t)
	}
	aqui := abierta(e.Rutas.Biblioteca())
	carta := bien(aqui.Create(ctx, api.DocText, "Carta"))(t)
	guardar(aqui, carta.ID, "<p>Hola</p>", 1)
	bien(aqui.Create(ctx, api.DocText, "En blanco"))(t)
	acta := bien(aqui.Create(ctx, api.DocText, "Acta"))(t)
	guardar(aqui, acta.ID, "<p>Punto 1</p>", 1)
	padre := bien(aqui.CreateComment(ctx, acta.ID, "", "¿Seguro?"))(t)
	bien(aqui.CreateComment(ctx, acta.ID, padre.ID, "Sí"))(t)
	antes := foto(t, e.Rutas.Datos)

	alla := abierta(t.TempDir())
	abrir := func() (*Lote, error) { return Documentos(ctx, e, "docs", alla) }
	if p := subirTodo(t, dir, abrir); p.Subidos != 2 {
		t.Errorf("%+v", p)
	}
	igualQueAntes(t, e.Rutas.Datos, antes)
	enLaCuenta := func() map[string][]string {
		out := map[string][]string{}
		docs, _, err := alla.List(ctx, api.DocsFilter{Kind: api.DocText})
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range docs {
			out[d.Title] = append(out[d.Title], bien(alla.Content(ctx, d.ID, clave))(t).Value)
			if d.Title == "Acta" {
				cs := bien(alla.Comments(ctx, d.ID, true))(t)
				slices.SortFunc(cs, func(a, b api.DocComment) int { return len(a.ParentID) - len(b.ParentID) })
				if len(cs) != 2 || cs[0].Body != "¿Seguro?" || cs[1].ParentID != cs[0].ID {
					t.Errorf("comentarios %+v", cs)
				}
			}
		}
		return out
	}
	if d := enLaCuenta(); len(d) != 2 || !slices.Equal(d["Carta"], []string{"<p>Hola</p>"}) {
		t.Errorf("%+v", d)
	}
	// Cambia aquí y allí sigue como se dejó: se pone al día, sin otra copia.
	guardar(abierta(e.Rutas.Biblioteca()), carta.ID, "<p>Hola a todos</p>", 2)
	subirTodo(t, dir, abrir)
	if d := enLaCuenta(); !slices.Equal(d["Carta"], []string{"<p>Hola a todos</p>"}) {
		t.Errorf("al día: %+v", d)
	}
	// Cambia en los dos sitios: la de allí no se pisa.
	docs, _, _ := alla.List(ctx, api.DocsFilter{})
	i := slices.IndexFunc(docs, func(d api.Document) bool { return d.Title == "Carta" })
	guardar(alla, docs[i].ID, "<p>Allí</p>", 9)
	guardar(abierta(e.Rutas.Biblioteca()), carta.ID, "<p>Aquí</p>", 3)
	subirTodo(t, dir, abrir)
	d := enLaCuenta()["Carta"]
	slices.Sort(d)
	if !slices.Equal(d, []string{"<p>Allí</p>", "<p>Aquí</p>"}) {
		t.Errorf("en los dos sitios: %+v", d)
	}
}

func TestSubirBases(t *testing.T) {
	ctx, e, dir := t.Context(), equipo(t), t.TempDir()
	abiertas := func(carpeta, sujeto string) (*api.Bases, func()) {
		repo := bien(tablas.AbrirRepositorio(ctx, carpeta, sujeto, tablas.Opciones{}))(t)
		return bien(api.NewBases(sinServidor, nil, nil).WithPrivateData(repo))(t), repo.Close
	}
	aqui, cerrar := abiertas(e.Rutas.Producto("bases"), e.ID)
	obras := bien(aqui.CreateBase(ctx, "Obras"))(t)
	bien(aqui.CreateBase(ctx, "Vacía"))(t)
	pisos := bien(aqui.CreateTable(ctx, obras.ID, "Pisos"))(t)
	gente := bien(aqui.CreateTable(ctx, obras.ID, "Gente"))(t)
	campo := func(tabla string, c api.BasesNewField) string { return bien(aqui.CreateField(ctx, tabla, c))(t).ID }
	nombre := campo(gente.ID, api.BasesNewField{Name: "Nombre", Kind: api.BasesKindText})
	metros := campo(pisos.ID, api.BasesNewField{Name: "Metros", Kind: api.BasesKindNumber})
	campo(pisos.ID, api.BasesNewField{Name: "Doble", Kind: api.BasesKindFormula, Formula: "{" + metros + "} * 2"})
	dueno := campo(pisos.ID, api.BasesNewField{Name: "Dueño", Kind: api.BasesKindLink, LinkTableID: gente.ID})
	planos := campo(pisos.ID, api.BasesNewField{Name: "Planos", Kind: api.BasesKindAttachment})
	bien(aqui.CreateView(ctx, pisos.ID, "Grandes", "grid", api.BasesViewConfig{Sort: []api.BasesSort{{Field: metros, Dir: "asc"}}}))(t)
	ana := bien(aqui.CreateRecord(ctx, gente.ID, map[string]any{nombre: "Ana"}, nil))(t)
	piso := bien(aqui.CreateRecord(ctx, pisos.ID, map[string]any{metros: 80.0}, map[string][]string{dueno: {ana.ID}}))(t)
	bien(aqui.UploadAttachment(ctx, piso.ID, planos, "plano.txt", []byte("aquí")))(t)
	bien(aqui.CreateComment(ctx, piso.ID, "Con terraza", ""))(t)
	cerrar()
	antes := foto(t, e.Rutas.Datos)

	alla, fin := abiertas(t.TempDir(), "cuenta")
	defer fin()
	abrir := func() (*Lote, error) { return Bases(ctx, e, alla) }
	// De una copia que se cortó al cerrar la app: se quita la que quedó a medias.
	cortada, suya := bien(alla.CreateBase(ctx, "Obras"+aMedias))(t), bien(alla.CreateBase(ctx, "La mía"))(t)
	if err := memoria(t, dir).apuntar(Apunte{Clave: obras.ID + medias, Destino: cortada.ID}); err != nil {
		t.Fatal(err)
	}
	if p := subirTodo(t, dir, abrir); p.Subidos != 1 || p.Sin != 0 {
		t.Errorf("%+v", p)
	}
	igualQueAntes(t, e.Rutas.Datos, antes)
	bs := slices.DeleteFunc(bien(alla.ListBases(ctx))(t), func(b api.BasesBase) bool { return b.ID == suya.ID })
	if len(bs) != 1 || bs[0].Name != "Obras" {
		t.Fatalf("bases %+v", bs)
	}
	got := bien(leerBase(ctx, alla, bs[0]))(t)
	if len(got.tablas) != 2 || got.tablas[0].Name != "Pisos" || len(got.tablas[0].registros) != 1 || len(got.tablas[1].registros) != 1 {
		t.Fatalf("tablas %+v", got.tablas)
	}
	porNombre := map[string]string{}
	for _, c := range got.tablas[0].Fields {
		porNombre[c.Name] = c.ID
	}
	r := got.tablas[0].registros[0]
	if r.Data[porNombre["Metros"]] != 80.0 || r.Data[porNombre["Doble"]] != 160.0 || !slices.Equal(r.Links[porNombre["Dueño"]], []string{got.tablas[1].registros[0].ID}) {
		t.Errorf("el piso %+v", r)
	}
	as := r.Attachments[porNombre["Planos"]]
	if len(as) != 1 || as[0].Name != "plano.txt" {
		t.Fatalf("adjuntos %+v", as)
	}
	cuerpo := bien(alla.DownloadAttachment(ctx, r.ID, as[0].ID))(t)
	if b := bien(io.ReadAll(cuerpo))(t); string(b) != "aquí" {
		t.Errorf("adjunto %q", b)
	}
	_ = cuerpo.Close()
	if cs := bien(alla.ListComments(ctx, r.ID))(t); len(cs) != 1 || cs[0].Body != "Con terraza" {
		t.Errorf("comentarios %+v", cs)
	}
	if !slices.ContainsFunc(got.tablas[0].vistas, func(v api.BasesView) bool {
		return v.Name == "Grandes" && len(v.Config.Sort) == 1 && v.Config.Sort[0].Field == porNombre["Metros"]
	}) {
		t.Errorf("vistas %+v", got.tablas[0].vistas)
	}

	// La que quedó a medias y la persona ha hecho suya, poniéndole otro nombre, no se toca.
	otra := t.TempDir()
	if err := memoria(t, otra).apuntar(Apunte{Clave: obras.ID + medias, Destino: suya.ID}); err != nil {
		t.Fatal(err)
	}
	subirTodo(t, otra, abrir)
	if !slices.ContainsFunc(bien(alla.ListBases(ctx))(t), func(b api.BasesBase) bool { return b.ID == suya.ID }) {
		t.Error("ha borrado una base que ya era de la persona")
	}
}

// carpetaDePrueba es la carpeta de fotos de una cuenta cuya galería es otra fototeca.
type carpetaDePrueba struct {
	fotos    *api.Photos
	ficheros map[string]string
	subidas  int
}

func (c *carpetaDePrueba) Contenido(context.Context) (map[string]string, error) {
	return c.ficheros, nil
}

func (c *carpetaDePrueba) Subir(ctx context.Context, ruta, nombre, tipo string) (string, error) {
	raw, err := os.ReadFile(ruta)
	if err != nil {
		return "", err
	}
	c.subidas++
	f, err := c.fotos.ImportarFoto(ctx, uuid.NewString(), nombre, tipo, bytes.NewReader(raw), int64(len(raw)))
	return f.ID, err
}

func (c *carpetaDePrueba) Apuntar(_ context.Context, fichero string) (string, error) {
	return fichero, nil
}

func TestSubirFotos(t *testing.T) {
	ctx, e, dir := t.Context(), equipo(t), t.TempDir()
	abierta := func(carpeta, sujeto string) (*api.Photos, *fototeca.Fototeca) {
		repo := bien(fototeca.Abrir(ctx, carpeta, sujeto, fototeca.Opciones{}))(t)
		return bien(api.NewPhotos(sinServidor, nil, nil).WithPrivateData(repo))(t), repo
	}
	aqui, repo := abierta(e.Rutas.Producto("photos"), e.ID)
	ids := make([]string, 0, 3)
	for i := range 3 {
		var b bytes.Buffer
		m := image.NewRGBA(image.Rect(0, 0, 8, 8))
		m.Set(i, i, color.RGBA{R: 255, A: 255})
		if err := png.Encode(&b, m); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, bien(aqui.ImportarFoto(ctx, uuid.NewString(), "f"+strconv.Itoa(i)+".png", "image/png", &b, int64(b.Len())))(t).ID)
	}
	if err := aqui.SetFavorite(ctx, ids[0], true); err != nil {
		t.Fatal(err)
	}
	if err := aqui.SetDescription(ctx, ids[0], "La playa", []string{"mar"}); err != nil {
		t.Fatal(err)
	}
	verano := bien(aqui.CreateAlbum(ctx, "Verano"))(t)
	bien(aqui.AddToAlbum(ctx, verano.ID, ids[:2]))(t)
	repetida := bien(repo.HuellaOriginal(ctx, ids[2]))(t)
	repo.Close()
	antes := foto(t, e.Rutas.Datos)

	alla, suRepo := abierta(t.TempDir(), "cuenta")
	defer suRepo.Close()
	carpeta := &carpetaDePrueba{fotos: alla, ficheros: map[string]string{repetida: "ya-estaba"}}
	abrir := func() (*Lote, error) { return Fotos(ctx, e, alla, carpeta) }
	if p := subirTodo(t, dir, abrir); p.Subidos != 2 || p.YaEstaban != 1 || carpeta.subidas != 2 {
		t.Errorf("%+v, %d ficheros", p, carpeta.subidas)
	}
	igualQueAntes(t, e.Rutas.Datos, antes)
	favoritas, _, err := alla.Timeline(ctx, "", 0, true, "")
	if err != nil || len(favoritas) != 1 || favoritas[0].Name != "f0.png" || favoritas[0].Description != "La playa" || !slices.Equal(favoritas[0].Tags, []string{"mar"}) {
		t.Errorf("la favorita %+v %v", favoritas, err)
	}
	as := bien(alla.Albums(ctx))(t)
	if len(as) != 1 || as[0].Title != "Verano" || as[0].Count != 2 {
		t.Errorf("álbumes %+v", as)
	}
}

// driveDePrueba es el Drive de una cuenta: lo que usa [Ficheros] de su API.
type driveDePrueba struct {
	mu       sync.Mutex
	carpetas map[string]api.Folder
	ficheros map[string]api.File
	datos    map[string][]byte
	lleno    bool
}

func (d *driveDePrueba) servir(t *testing.T) *api.Drive {
	t.Helper()
	d.carpetas, d.ficheros, d.datos = map[string]api.Folder{"raiz": {ID: "raiz"}}, map[string]api.File{}, map[string][]byte{}
	mux := http.NewServeMux()
	contestar := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
	mux.HandleFunc("GET /folders/root", func(w http.ResponseWriter, _ *http.Request) { contestar(w, d.carpetas["raiz"]) })
	mux.HandleFunc("GET /folders/{id}/children", func(w http.ResponseWriter, r *http.Request) {
		d.mu.Lock()
		defer d.mu.Unlock()
		out := api.Children{}
		for _, c := range d.carpetas {
			if c.ParentID != nil && *c.ParentID == r.PathValue("id") {
				out.Folders = append(out.Folders, c)
			}
		}
		for _, f := range d.ficheros {
			if f.FolderID == r.PathValue("id") {
				out.Files = append(out.Files, f)
			}
		}
		contestar(w, out)
	})
	mux.HandleFunc("POST /folders", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Padre  string `json:"parent_id"`
			Nombre string `json:"name"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		d.mu.Lock()
		defer d.mu.Unlock()
		c := api.Folder{ID: uuid.NewString(), ParentID: &in.Padre, Name: in.Nombre}
		d.carpetas[c.ID] = c
		contestar(w, c)
	})
	mux.HandleFunc("POST /folders/{id}/files", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.lleno {
			w.WriteHeader(http.StatusInsufficientStorage)
			return
		}
		contestar(w, d.poner(r.PathValue("id"), r.URL.Query().Get("name"), raw))
	})
	srv := httptest.NewServer(http.StripPrefix("/api/v1", mux))
	t.Cleanup(srv.Close)
	return api.NewDrive(srv.URL, sesion{}, srv.Client())
}

// poner guarda un fichero, o una versión nueva del que tenga ese nombre.
func (d *driveDePrueba) poner(carpeta, nombre string, raw []byte) api.File {
	suma := sha256.Sum256(raw)
	f := api.File{ID: uuid.NewString(), FolderID: carpeta, Name: nombre}
	for _, x := range d.ficheros {
		if x.FolderID == carpeta && x.Name == nombre {
			f = x
		}
	}
	f.Version++
	f.Checksum = hex.EncodeToString(suma[:])
	d.ficheros[f.ID], d.datos[f.ID] = f, raw
	return f
}

// arbol son los ficheros de la cuenta, por su ruta: lo que tienen y qué versión es.
func (d *driveDePrueba) arbol() map[string]string {
	out := map[string]string{}
	for id, f := range d.ficheros {
		ruta := f.Name
		for c := d.carpetas[f.FolderID]; c.ParentID != nil; c = d.carpetas[*c.ParentID] {
			ruta = c.Name + "/" + ruta
		}
		out[ruta] = string(d.datos[id]) + " v" + strconv.Itoa(f.Version)
	}
	return out
}

func TestSubirFicheros(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	raiz := filepath.Join(t.TempDir(), "Drive")
	escribir := func(ruta, texto string) {
		t.Helper()
		ruta = filepath.Join(raiz, filepath.FromSlash(ruta))
		if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for ruta, texto := range map[string]string{
		"nota.txt": "n", "Obras/plano.txt": "p", "Obras/2026/acta.txt": "a", "PDF/contrato.pdf": "c",
		"igual.txt": "mismo", "otro.txt": "de aquí", ".papelera/tirado.txt": "t", "Obras/.oculto": "o",
	} {
		escribir(ruta, texto)
	}
	antes := foto(t, raiz)
	d := &driveDePrueba{}
	alla := d.servir(t)
	d.poner("raiz", "igual.txt", []byte("mismo"))
	d.poner("raiz", "otro.txt", []byte("de allí"))

	// CertiPDF sube lo suyo a su carpeta; Drive, después, lo que queda.
	pdf := func() (*Lote, error) { return Ficheros(ctx, raiz, "PDF", alla) }
	if p := subirTodo(t, dir, pdf); p.Subidos != 1 {
		t.Errorf("pdf %+v", p)
	}
	todo := func() (*Lote, error) { return Ficheros(ctx, raiz, "", alla) }
	if p := subirTodo(t, dir, todo); p.Subidos != 4 || p.YaEstaban != 1 {
		t.Errorf("%+v", p)
	}
	igualQueAntes(t, raiz, antes)
	quiero := map[string]string{
		"nota.txt": "n v1", "Obras/plano.txt": "p v1", "Obras/2026/acta.txt": "a v1", "PDF/contrato.pdf": "c v1",
		"igual.txt": "mismo v1", "otro.txt": "de allí v1", "otro (2).txt": "de aquí v1",
	}
	comparar := func() {
		t.Helper()
		got := d.arbol()
		for ruta, x := range quiero {
			if got[ruta] != x {
				t.Errorf("%s: %q; quiero %q", ruta, got[ruta], x)
			}
			delete(got, ruta)
		}
		if len(got) > 0 {
			t.Errorf("de más: %v", got)
		}
	}
	comparar()
	// Cambia aquí: una versión nueva del que se dejó allí, si nadie lo ha tocado; si no, al lado.
	escribir("nota.txt", "n nueva")
	escribir("Obras/plano.txt", "p nuevo")
	for id, f := range d.ficheros {
		if f.Name == "plano.txt" {
			d.poner(d.ficheros[id].FolderID, "plano.txt", []byte("tocado allí"))
		}
	}
	subirTodo(t, dir, todo)
	quiero["nota.txt"], quiero["Obras/plano.txt"], quiero["Obras/plano (2).txt"] = "n nueva v2", "tocado allí v2", "p nuevo v1"
	comparar()
	// Sin sitio: se dice, y sigue pendiente.
	d.lleno = true
	escribir("grande.txt", "g")
	tr := Nuevo(memoria(t, dir), bien(todo())(t))
	if p, err := tr.Subir(ctx, nil); err != nil || len(p.Fallidos) != 1 || !SinSitio(p.Fallidos[0].Err) || tr.Pendientes() != 1 {
		t.Errorf("sin sitio %+v %v", p, err)
	}
}

func TestSubirVideos(t *testing.T) {
	ctx, e, dir := t.Context(), equipo(t), t.TempDir()
	datos := e.Rutas.Producto("cast")
	teca := bien(videoteca.Abrir(videoteca.Opciones{Carpeta: filepath.Join(e.Rutas.Datos, "Vídeos"), Datos: datos, Cache: t.TempDir()}))(t)
	for _, n := range []string{"charla.webm", "borrado.webm"} {
		ruta := filepath.Join(t.TempDir(), n)
		if err := os.WriteFile(ruta, []byte("\x1aE\xdf\xa3"+n), 0o600); err != nil {
			t.Fatal(err)
		}
		bien(teca.Apuntar(ctx, ruta))(t)
		if n == "borrado.webm" {
			if err := os.Remove(ruta); err != nil {
				t.Fatal(err)
			}
		}
	}
	teca.Cerrar()
	antes := foto(t, e.Rutas.Datos)

	var creado api.CastNew
	var pedidos []string
	falla := true
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		pedidos = append(pedidos, r.Method+" "+strings.TrimPrefix(r.URL.Path, "/api/v1"))
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost:
			_ = json.NewDecoder(r.Body).Decode(&creado)
		case strings.HasSuffix(r.URL.Path, "/original"):
			if raw, _ := io.ReadAll(r.Body); falla || !strings.HasSuffix(string(raw), "charla.webm") {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		}
		_, _ = w.Write([]byte(`{"id":"v1","status":"uploading"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	alla := api.NewCast(srv.URL, sesion{}, srv.Client())
	abrir := func() (*Lote, error) { return Videos(e, alla) }
	// Si el vídeo no entra, su ficha no se queda en la cuenta.
	tr := Nuevo(memoria(t, dir), bien(abrir())(t))
	if p, _ := tr.Subir(ctx, nil); len(p.Fallidos) != 1 || pedidos[len(pedidos)-1] != "DELETE /videos/v1" {
		t.Errorf("%+v %v", p, pedidos)
	}
	pedidos = nil
	tr = Nuevo(memoria(t, dir), bien(abrir())(t))
	if _, _ = tr.Subir(ctx, nil); len(pedidos) < 2 || pedidos[0] != "GET /videos/v1" || pedidos[1] != "DELETE /videos/v1" {
		t.Errorf("la ficha de antes: %v", pedidos)
	}
	falla, pedidos = false, nil
	if p := subirTodo(t, dir, abrir); p.Subidos != 1 || creado.Title != "charla" || creado.Visibility != api.CastPeople {
		t.Errorf("%+v %+v %v", p, creado, pedidos)
	}
	igualQueAntes(t, e.Rutas.Datos, antes)
}

// Lo que vino de Sytue («Traer desde Sytue») vuelve a su cuaderno: solo entra lo que se
// escribió o se cambió aquí. Si allí ya no está, sube como cualquier otro.
func TestUnCuadernoTraidoVuelveAlSuyo(t *testing.T) {
	ctx, e, dir := t.Context(), equipo(t), t.TempDir()
	cuentaRepo := bien(cuadernos.AbrirRepositorio(ctx, t.TempDir(), "cuenta", cuadernos.Opciones{}))(t)
	defer cuentaRepo.Close()
	alla := bien(api.NewNotes("", nil, nil).WithPrivateData(cuentaRepo))(t)
	casa := bien(alla.CreateNotebook(ctx, api.NotebookInput{Title: "Casa"}))(t)
	uno := bien(alla.CreateNote(ctx, casa.ID, api.NoteInput{Kind: "text", Title: "Uno", Content: "<p>1</p>"}))(t)
	bien(alla.CreateNote(ctx, casa.ID, api.NoteInput{Kind: "text", Title: "Dos", Content: "<p>2</p>"}))(t)
	r, _, err := alla.ExportNotebook(ctx, casa.ID, "", "onex")
	if err != nil {
		t.Fatal(err)
	}
	volcado := bien(io.ReadAll(r))(t)
	_ = r.Close()

	repo := bien(cuadernos.AbrirRepositorio(ctx, e.Rutas.Producto("notes"), e.ID, cuadernos.Opciones{}))(t)
	traido := bien(repo.TraerCuaderno(ctx, nil, volcado, "Casa.onex", ""))(t)
	abrir := func() (*Lote, error) { return Cuadernos(ctx, e, alla) }
	if p := subirTodo(t, dir, abrir); p.Subidos != 0 || p.YaEstaban != 1 {
		t.Errorf("sin tocar: %+v", p)
	}
	aqui := bien(api.NewNotes("", nil, nil).WithPrivateData(repo))(t)
	bien(aqui.CreateNote(ctx, traido.Notebook.ID, api.NoteInput{Kind: "text", Title: "Tres"}))(t)
	repo.Close()
	if p := subirTodo(t, dir, abrir); p.Subidos != 1 {
		t.Errorf("con una nueva: %+v", p)
	}
	titulos := func(cuaderno string) string {
		ns := bien(alla.ListNotes(ctx, cuaderno))(t)
		out := make([]string, 0, len(ns))
		for _, n := range ns {
			out = append(out, n.Title)
		}
		slices.Sort(out)
		return strings.Join(out, " ")
	}
	if libros := bien(alla.ListNotebooks(ctx))(t); len(libros) != 1 || titulos(casa.ID) != "Dos Tres Uno" || uno.ID == "" {
		t.Errorf("%+v: %s", libros, titulos(casa.ID))
	}
	// En otra cuenta no está: sube entero.
	otroRepo := bien(cuadernos.AbrirRepositorio(ctx, t.TempDir(), "otra", cuadernos.Opciones{}))(t)
	defer otroRepo.Close()
	alla = bien(api.NewNotes("", nil, nil).WithPrivateData(otroRepo))(t)
	if p := subirTodo(t, t.TempDir(), abrir); p.Subidos != 1 {
		t.Errorf("a otra cuenta: %+v", p)
	}
	if libros := bien(alla.ListNotebooks(ctx))(t); len(libros) != 1 || titulos(libros[0].ID) != "Dos Tres Uno" {
		t.Errorf("%+v", libros)
	}
}
