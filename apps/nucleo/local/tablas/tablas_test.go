// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package tablas_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/bases"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/tablas"
)

const sujeto = "instalacion-1"

// comoLaApp pone a repo lo que le pone `local/apps/bases`: la actividad junto a la base
// y soltar los adjuntos borrados.
func comoLaApp(repo *bases.Repository, dir string) *bases.Repository {
	repo.Actividad = bases.NuevaActividad(filepath.Join(dir, bases.FicheroActividad))
	repo.SoltarAdjuntos = true
	return repo
}

// abrir es el repositorio de Bases sobre las tablas de dir, como lo abre la app.
func abrir(t *testing.T, dir string, o tablas.Opciones) *bases.Repository {
	t.Helper()
	repo, err := tablas.AbrirRepositorio(t.Context(), dir, sujeto, o)
	if err != nil {
		t.Fatal(err)
	}
	return comoLaApp(repo, dir)
}

// debe(f())(t) es lo que da f, y falla la prueba si f falla.
func debe[T any](v T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		hecho(t, err)
		return v
	}
}

// hecho falla la prueba si err no es nil.
func hecho(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// llenar deja en repo lo que tiene una base de trabajo: dos tablas enlazadas con campos
// de varios tipos (también una fórmula), registros con celdas cambiadas,
// una vista, comentarios (una raíz que se queda como lápida), un CSV importado, adjuntos
// (uno borrado, y dos con los mismos bytes), un registro borrado y una base borrada.
func llenar(t *testing.T, repo *bases.Repository) {
	t.Helper()
	ctx := t.Context()
	base := debe(repo.CreateBase(ctx, "Tienda"))(t)
	hecho(t, repo.UpdateBase(ctx, base.ID, "Tienda", "Lo que vendemos"))
	otra := debe(repo.CreateBase(ctx, "Borrador"))(t)
	debe(repo.CreateTable(ctx, otra.ID, "Nada"))(t)
	hecho(t, repo.DeleteBase(ctx, otra.ID))

	clientes := debe(repo.CreateTable(ctx, base.ID, "Clientes"))(t)
	pedidos := debe(repo.CreateTable(ctx, base.ID, "Pedidos"))(t)
	nombre := debe(repo.CreateField(ctx, clientes.ID, api.BasesNewField{Name: "Nombre", Kind: "text"}))(t)
	cliente := debe(repo.CreateField(ctx, pedidos.ID, api.BasesNewField{Name: "Cliente", Kind: "link", LinkTableID: clientes.ID}))(t)
	importe := debe(repo.CreateField(ctx, pedidos.ID, api.BasesNewField{Name: "Importe", Kind: "currency"}))(t)
	estado := debe(repo.CreateField(ctx, pedidos.ID, api.BasesNewField{Name: "Estado", Kind: "select", Choices: []string{"nuevo", "hecho"}}))(t)
	ficheros := debe(repo.CreateField(ctx, pedidos.ID, api.BasesNewField{Name: "Ficheros", Kind: "attachment"}))(t)
	debe(repo.CreateField(ctx, pedidos.ID, api.BasesNewField{Name: "Doble", Kind: "formula", Formula: "{" + importe.ID + "}*2"}))(t)
	ana := debe(repo.CreateRecord(ctx, clientes.ID, map[string]any{nombre.ID: "Ana Núñez"}, nil))(t)
	luis := debe(repo.CreateRecord(ctx, clientes.ID, map[string]any{nombre.ID: "Luis"}, nil))(t)
	hechos := make([]api.BasesRecord, 0, 5)
	for i := range 5 {
		hechos = append(hechos, debe(repo.CreateRecord(ctx, pedidos.ID, map[string]any{
			importe.ID: 10 * (i + 1), estado.ID: []string{"nuevo", "hecho"}[i%2],
		}, map[string][]string{cliente.ID: {[]string{ana.ID, luis.ID}[i%2]}}))(t))
	}
	debe(repo.WriteCell(ctx, hechos[0].ID, importe.ID, api.BasesCell{Value: 99}, ""))(t)
	debe(repo.WriteCell(ctx, hechos[1].ID, cliente.ID, api.BasesCell{Links: []string{ana.ID, luis.ID}}, ""))(t)
	debe(repo.CreateView(ctx, pedidos.ID, "Grandes", "grid", api.BasesViewConfig{
		Filters: []api.BasesFilter{{Field: importe.ID, Op: "gt", Value: 20}},
		Sort:    []api.BasesSort{{Field: importe.ID, Dir: "desc"}},
	}))(t)
	raiz := debe(repo.CreateComment(ctx, hechos[0].ID, "¿Pagado?", ""))(t)
	debe(repo.CreateComment(ctx, hechos[0].ID, "Sí", raiz.ID))(t)
	hecho(t, repo.DeleteComment(ctx, raiz.ID))
	debe(repo.ImportCSV(ctx, base.ID, "Proveedores", []byte("Nombre,Ciudad\nÁlvaro,Cádiz\nNuria,Lugo\n")))(t)
	debe(repo.UploadAttachment(ctx, hechos[0].ID, ficheros.ID, "factura.txt", []byte("factura de Ana")))(t)
	debe(repo.UploadAttachment(ctx, hechos[1].ID, ficheros.ID, "copia.txt", []byte("factura de Ana")))(t)
	debe(repo.UploadAttachment(ctx, hechos[3].ID, ficheros.ID, "recibo.txt", []byte("recibo de Luis")))(t)
	borrado := debe(repo.UploadAttachment(ctx, hechos[2].ID, ficheros.ID, "borrado.txt", []byte("lo que se borra")))(t)
	hecho(t, repo.DeleteAttachment(ctx, hechos[2].ID, borrado.ID))
	hecho(t, repo.DeleteRecord(ctx, hechos[4].ID, false))
	hecho(t, repo.RenameField(ctx, nombre.ID, "Quién"))
}

// vista es lo que enseña Bases de repo: cada base, sus tablas con sus campos, sus
// vistas, los registros de cada tabla y de cada vista (enteros, con sus comentarios y
// los bytes de sus adjuntos), cada tabla exportada y la actividad.
func vista(t *testing.T, repo *bases.Repository) []string {
	t.Helper()
	ctx := t.Context()
	var out []string
	poner := func(que string, v any) {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, que+" "+string(raw))
	}
	registros := func(tabla, vista string) {
		cursor := ""
		for {
			p := debe(repo.ListRecordsCon(ctx, tabla, vista, cursor, 2, api.BasesLectura{}))(t)
			for _, r := range p.Records {
				poner("registro", debe(repo.GetRecord(ctx, r.ID))(t))
				poner("comentarios", debe(repo.ListComments(ctx, r.ID))(t))
				for _, as := range r.Attachments {
					for _, a := range as {
						rc := debe(repo.DownloadAttachment(ctx, r.ID, a.ID))(t)
						datos := debe(io.ReadAll(rc))(t)
						out = append(out, "bytes "+a.ID+" "+string(datos))
					}
				}
			}
			if cursor = p.NextCursor; cursor == "" {
				return
			}
		}
	}
	for _, b := range debe(repo.ListBases(ctx))(t) {
		poner("base", b)
		for _, tabla := range debe(repo.ListTables(ctx, b.ID))(t) {
			poner("tabla", tabla)
			registros(tabla.ID, "")
			for _, v := range debe(repo.ListViews(ctx, tabla.ID))(t) {
				poner("vista", v)
				registros(tabla.ID, v.ID)
			}
			csv := debe(io.ReadAll(debe(repo.Export(ctx, tabla.ID, "csv"))(t)))(t)
			out = append(out, "csv "+string(csv))
		}
		poner("actividad", debe(repo.ListAudit(ctx, b.ID, 0, 200))(t))
	}
	return out
}

// almacenDeAntes llena un almacén de registros en dir como lo dejaba Bases antes de las
// tablas, y da lo que enseñaba y sus filas.
func almacenDeAntes(t *testing.T, dir string) ([]string, []bases.Fila) {
	t.Helper()
	ctx := t.Context()
	rec, err := almacen.Abrir(ctx, dir, "bases", sujeto)
	if err != nil {
		t.Fatal(err)
	}
	defer rec.Cerrar()
	repo, err := bases.New(rec.Config)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	comoLaApp(repo, dir)
	if err := almacen.Preparar(ctx, repo); err != nil {
		t.Fatal(err)
	}
	llenar(t, repo)
	return vista(t, repo), debe(repo.Volcar(ctx))(t)
}

// entradasDe son las rutas (relativas) de lo que hay bajo raiz con su tamaño.
func entradasDe(t *testing.T, raiz string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(raiz, ruta)
		if rel == "." {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if d.IsDir() {
			out = append(out, filepath.ToSlash(rel)+"/")
		} else {
			out = append(out, fmt.Sprintf("%s %d", filepath.ToSlash(rel), info.Size()))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(out)
	return out
}

// sinLaBase son las entradas de dir menos la base SQLite y su diario.
func sinLaBase(t *testing.T, dir string) []string {
	t.Helper()
	return slices.DeleteFunc(entradasDe(t, dir), func(e string) bool { return strings.HasPrefix(e, tablas.Fichero) })
}

// La primera vez, las tablas se quedan con lo del almacén de antes tal cual: las mismas
// filas, byte a byte (también las de la papelera), los mismos ficheros sin copiar, y
// Bases enseña lo mismo, con los bytes de los adjuntos y la actividad. El almacén no se
// toca, la marca dice qué pasó y con qué huella, y abrir otra vez no vuelve a migrar.
// VISTO EN ROJO (2026-12-06): dejando atrás la última fila al copiar, la comprobación no
// confirmaba la migración («la base no tiene lo mismo que el almacén de antes (filas
// map[… table:4], quería map[… table:4 view:1])»); y quitando además la comprobación,
// «las tablas no enseñan lo de antes».
func TestPasaElAlmacenDeAntesTalCual(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	antes, filas := almacenDeAntes(t, dir)
	almacenSinTocar := entradasDe(t, dir)
	if !tablas.HayQueMigrar(dir) {
		t.Fatal("con un almacén al lado, hay que migrar")
	}
	var fases []string
	repo := abrir(t, dir, tablas.Opciones{Avance: func(a almacen.Avance) {
		if len(fases) == 0 || fases[len(fases)-1] != a.Fase {
			fases = append(fases, a.Fase)
		}
	}})
	if got := vista(t, repo); !slices.Equal(got, antes) {
		t.Fatalf("las tablas no enseñan lo de antes:\n%s\nquería\n%s", strings.Join(got, "\n"), strings.Join(antes, "\n"))
	}
	if !slices.Equal(fases, []string{almacen.FaseAbrir, almacen.FaseCopiar, almacen.FaseComprobar}) {
		t.Fatalf("las fases de la migración: %q", fases)
	}
	repo.Close()

	if got := sinLaBase(t, dir); !slices.Equal(got, almacenSinTocar) {
		t.Fatalf("la migración tocó el almacén de antes:\n%q\n%q", almacenSinTocar, got)
	}
	x, err := tablas.AbrirLectura(ctx, dir, sujeto)
	if err != nil {
		t.Fatal(err)
	}
	_, escritas, err := x.Vivas(ctx)
	if err != nil {
		t.Fatal(err)
	}
	vivas := slices.DeleteFunc(slices.Clone(filas), func(f bases.Fila) bool { return f.Estado != "live" })
	if !slices.EqualFunc(escritas, vivas, func(a, b bases.Fila) bool {
		return a.Kind == b.Kind && a.ID == b.ID && a.Fichero == b.Fichero && bytes.Equal(a.JSON, b.JSON)
	}) {
		t.Fatalf("las filas vivas no son las de antes: %d frente a %d", len(escritas), len(vivas))
	}
	inf, ok, err := x.Migracion(ctx)
	x.Close()
	if err != nil || !ok || inf.Origen != "registros" || inf.Huella == "" || inf.Filas["record"] != 9 || inf.Filas["file"] != 4 || inf.Ficheros != 3 {
		t.Fatalf("la marca: %+v %v %v", inf, ok, err)
	}
	if tablas.HayQueMigrar(dir) {
		t.Fatal("migrado, no hay que volver a migrar")
	}
	repo = abrir(t, dir, tablas.Opciones{Avance: func(almacen.Avance) { t.Error("vuelve a migrar") }})
	defer repo.Close()
	if got := vista(t, repo); !slices.Equal(got, antes) {
		t.Fatalf("al volver a abrir:\n%s", strings.Join(got, "\n"))
	}
}

// Sin almacén al lado no hay nada que pasar: la marca lo dice y la base se usa ya.
// VISTO EN ROJO (2026-12-06): sin poner la marca cuando no hay almacén, quien lee no
// veía la base («tablas: todavía no hay base SQLite de Bases en esta carpeta»).
func TestSinAlmacenEmpiezaVacio(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	if tablas.HayQueMigrar(dir) {
		t.Fatal("sin almacén no hay que migrar")
	}
	repo := abrir(t, dir, tablas.Opciones{Avance: func(almacen.Avance) { t.Error("migra sin almacén") }})
	llenar(t, repo)
	quiero := vista(t, repo)
	repo.Close()
	x, err := tablas.AbrirLectura(ctx, dir, sujeto)
	if err != nil {
		t.Fatal(err)
	}
	inf, ok, err := x.Migracion(ctx)
	x.Close()
	if err != nil || !ok || inf.Origen != "ninguno" || inf.Huella != "" {
		t.Fatalf("la marca: %+v %v %v", inf, ok, err)
	}
	repo = abrir(t, dir, tablas.Opciones{})
	defer repo.Close()
	if got := vista(t, repo); !slices.Equal(got, quiero) {
		t.Fatalf("al volver a abrir:\n%s\nquería\n%s", strings.Join(got, "\n"), strings.Join(quiero, "\n"))
	}
}

// Un corte a mitad de migrar (aquí, cancelar con las filas ya copiadas, antes de
// comprobarlas y de la marca) no deja nada: ni filas ni marca. Los lectores siguen con
// el almacén y la próxima vez se migra entera.
// VISTO EN ROJO (2026-12-06): poniendo la marca en su propia transacción antes de
// copiar, la migración cortada ni siquiera fallaba («cancelada a mitad, la migración no
// falla»).
func TestUnCorteAlMigrarNoDejaNada(t *testing.T) {
	dir := t.TempDir()
	antes, _ := almacenDeAntes(t, dir)
	ctx, cancelar := context.WithCancel(t.Context())
	_, err := tablas.AbrirRepositorio(ctx, dir, sujeto, tablas.Opciones{Avance: func(a almacen.Avance) {
		if a.Fase == almacen.FaseCopiar && a.Hechas == a.Total {
			cancelar()
		}
	}})
	if err == nil {
		t.Fatal("cancelada a mitad, la migración no falla")
	}
	if _, err := tablas.AbrirLectura(t.Context(), dir, sujeto); !errors.Is(err, tablas.ErrSinMigrar) {
		t.Fatal("tras el corte, quien lee ve la base:", err)
	}
	if !tablas.HayQueMigrar(dir) {
		t.Fatal("tras el corte, ya no hay que migrar")
	}
	repo := abrir(t, dir, tablas.Opciones{})
	defer repo.Close()
	if got := vista(t, repo); !slices.Equal(got, antes) {
		t.Fatalf("tras el corte, la migración de nuevo:\n%s", strings.Join(got, "\n"))
	}
}

// filasConIntruso son las tablas de un proceso en el que, la primera vez que va a
// escribir, otro proceso escribe justo antes: entre que leyó y escribe.
type filasConIntruso struct {
	*tablas.Tablas
	intruso func()
	hecho   atomic.Bool
}

func (f *filasConIntruso) Escribir(ctx context.Context, antes uint64, x bases.Fila, datos []byte) (uint64, error) {
	if f.hecho.CompareAndSwap(false, true) {
		f.intruso()
	}
	return f.Tablas.Escribir(ctx, antes, x, datos)
}

// Dos procesos sobre la misma base: si el otro escribe entre que este lee y escribe, la
// revisión ha cambiado y lo de este se prepara otra vez sobre lo nuevo: no pisa lo del
// otro, y los dos ven lo de los dos.
// VISTO EN ROJO (2026-12-06): sin comprobar la revisión en Escribir, lo de este pisaba
// la celda del otro («lo escrito sobre lo del otro: {Record:{… Data:map[…:Ana (de
// este)] … Rev:2 …}»).
func TestEscribirSobreLoQueOtroAcabaDeEscribir(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	otro := abrir(t, dir, tablas.Opciones{})
	defer otro.Close()
	base := debe(otro.CreateBase(ctx, "Compartida"))(t)
	tabla := debe(otro.CreateTable(ctx, base.ID, "Cosas"))(t)
	nombre := debe(otro.CreateField(ctx, tabla.ID, api.BasesNewField{Name: "Nombre", Kind: "text"}))(t)
	notas := debe(otro.CreateField(ctx, tabla.ID, api.BasesNewField{Name: "Notas", Kind: "text"}))(t)
	ana := debe(otro.CreateRecord(ctx, tabla.ID, map[string]any{nombre.ID: "Ana"}, nil))(t)

	x, err := tablas.Abrir(ctx, dir, sujeto)
	if err != nil {
		t.Fatal(err)
	}
	f := &filasConIntruso{Tablas: x, intruso: func() {
		if _, err := otro.WriteCell(ctx, ana.ID, notas.ID, api.BasesCell{Value: "del otro"}, ""); err != nil {
			t.Error(err)
		}
	}}
	este, err := bases.NewSobre(tablas.Alcance(sujeto), f)
	if err != nil {
		t.Fatal(err)
	}
	defer este.Close()
	// Este lee antes de escribir: lo guardado es de antes de lo del otro.
	if r := debe(este.GetRecord(ctx, ana.ID))(t); r.Data[notas.ID] != nil {
		t.Fatal(r.Data)
	}
	res, err := este.WriteCell(ctx, ana.ID, nombre.ID, api.BasesCell{Value: "Ana (de este)", Expected: "Ana"}, "")
	if err != nil || res.Conflict || res.Record.Rev != 3 || res.Record.Data[notas.ID] != "del otro" {
		t.Fatalf("lo escrito sobre lo del otro: %+v %v", res, err)
	}
	for quien, repo := range map[string]*bases.Repository{"este": este, "el otro": otro} {
		r, err := repo.GetRecord(ctx, ana.ID)
		if err != nil || r.Data[nombre.ID] != "Ana (de este)" || r.Data[notas.ID] != "del otro" || r.Rev != 3 {
			t.Fatalf("%s ve: %+v %v", quien, r.Data, err)
		}
	}
}

// Quien lee desde otra app (el Hub, «Exportar todo») no ve una base sin migrar, lee lo
// confirmado (también los adjuntos) y no puede escribir.
// VISTO EN ROJO (2026-12-06): abriendo para leer también un escritor, «escribir en solo
// lectura: <nil>».
func TestLaLecturaNoEscribe(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	if _, err := tablas.AbrirLectura(ctx, dir, sujeto); !errors.Is(err, tablas.ErrSinMigrar) {
		t.Fatal("sin base:", err)
	}
	if _, err := os.Stat(filepath.Join(dir, tablas.Fichero)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("leer ha creado la base:", err)
	}
	repo := abrir(t, dir, tablas.Opciones{})
	defer repo.Close()
	llenar(t, repo)
	x, err := tablas.AbrirLectura(ctx, dir, sujeto)
	if err != nil {
		t.Fatal(err)
	}
	lector, err := bases.NewSobre(x.Scope(), x)
	if err != nil {
		t.Fatal(err)
	}
	defer lector.Close()
	lector.Actividad = repo.Actividad
	if got, quiero := vista(t, lector), vista(t, repo); !slices.Equal(got, quiero) {
		t.Fatalf("quien lee ve otra cosa:\n%s\nquería\n%s", strings.Join(got, "\n"), strings.Join(quiero, "\n"))
	}
	revision, filas, err := x.Vivas(ctx, "base")
	if err != nil || len(filas) != 1 {
		t.Fatal(filas, err)
	}
	if _, err := x.Escribir(ctx, revision, filas[0], nil); !errors.Is(err, tablas.ErrSoloLectura) {
		t.Fatal("escribir en solo lectura:", err)
	}
	if _, err := lector.CreateBase(ctx, "Otra"); !errors.Is(err, tablas.ErrSoloLectura) {
		t.Fatal("crear una base en solo lectura:", err)
	}
}

// ficherosEn son los ficheros de objetos/ de dir, por su nombre.
func ficherosEn(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	for _, e := range entradasDe(t, filepath.Join(dir, "objetos")) {
		if !strings.HasSuffix(e, "/") {
			nombre, _, _ := strings.Cut(filepath.Base(e), " ")
			out = append(out, nombre)
		}
	}
	slices.Sort(out)
	return out
}

func huella(datos string) string {
	s := sha256.Sum256([]byte(datos))
	return hex.EncodeToString(s[:])
}

// Un adjunto borrado se va del disco en el acto (Bases de Sytue Office no los recupera),
// salvo que otro adjunto tenga los mismos bytes: el fichero es de los dos.
// VISTO EN ROJO (2026-12-06): borrando sin mirar si otra ficha cita el fichero, se iba
// también el de los mismos bytes («tras borrar: []»).
func TestUnAdjuntoBorradoSeVaDelDisco(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	repo := abrir(t, dir, tablas.Opciones{})
	defer repo.Close()
	base := debe(repo.CreateBase(ctx, "Fichas"))(t)
	tabla := debe(repo.CreateTable(ctx, base.ID, "Cosas"))(t)
	campo := debe(repo.CreateField(ctx, tabla.ID, api.BasesNewField{Name: "Ficheros", Kind: "attachment"}))(t)
	fila := debe(repo.CreateRecord(ctx, tabla.ID, nil, nil))(t)
	uno := debe(repo.UploadAttachment(ctx, fila.ID, campo.ID, "uno.txt", []byte("compartido")))(t)
	dos := debe(repo.UploadAttachment(ctx, fila.ID, campo.ID, "dos.txt", []byte("compartido")))(t)
	solo := debe(repo.UploadAttachment(ctx, fila.ID, campo.ID, "solo.txt", []byte("solo")))(t)
	if got, quiero := ficherosEn(t, dir), []string{huella("compartido"), huella("solo")}; !slices.Equal(got, sorted(quiero)) {
		t.Fatalf("los ficheros: %q, quería %q", got, quiero)
	}
	hecho(t, repo.DeleteAttachment(ctx, fila.ID, solo.ID))
	hecho(t, repo.DeleteAttachment(ctx, fila.ID, uno.ID))
	if got := ficherosEn(t, dir); !slices.Equal(got, []string{huella("compartido")}) {
		t.Fatalf("tras borrar: %q", got)
	}
	rc, err := repo.DownloadAttachment(ctx, fila.ID, dos.ID)
	if err != nil {
		t.Fatal(err)
	}
	if datos, _ := io.ReadAll(rc); string(datos) != "compartido" {
		t.Fatalf("el que comparte el fichero: %q", datos)
	}
}

func sorted(s []string) []string {
	slices.Sort(s)
	return s
}

// envejecer pone a ruta una fecha de hace una hora: lo que un corte dejó hace rato.
func envejecer(t *testing.T, ruta string) {
	t.Helper()
	viejo := time.Now().Add(-time.Hour)
	if err := os.Chtimes(ruta, viejo, viejo); err != nil {
		t.Fatal(err)
	}
}

// Lo que un corte deja en objetos/ sin citar —un temporal de una subida, o un fichero
// en su sitio cuya transacción no se confirmó— se barre al abrir, si es de hace rato; lo
// reciente (puede ser de una subida en curso en otro proceso) y lo citado se quedan.
// VISTO EN ROJO (2026-12-06): sin quitar lo que sobra al barrer, «tras abrir:
// [.subida-cortada .subida-en-curso 625e… 765a… 7812…]»; y sin mirar la edad, se iba
// también lo reciente («tras abrir: [625e…]»).
func TestAbrirBarreLoQueDejoUnCorte(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	repo := abrir(t, dir, tablas.Opciones{})
	base := debe(repo.CreateBase(ctx, "Fichas"))(t)
	tabla := debe(repo.CreateTable(ctx, base.ID, "Cosas"))(t)
	campo := debe(repo.CreateField(ctx, tabla.ID, api.BasesNewField{Name: "Ficheros", Kind: "attachment"}))(t)
	fila := debe(repo.CreateRecord(ctx, tabla.ID, nil, nil))(t)
	debe(repo.UploadAttachment(ctx, fila.ID, campo.ID, "citado.txt", []byte("citado")))(t)
	repo.Close()
	envejecer(t, filepath.Join(dir, "objetos", huella("citado")[:2], huella("citado")))
	poner := func(nombre, contenido string, viejo bool) {
		t.Helper()
		ruta := filepath.Join(dir, "objetos", nombre)
		if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
			t.Fatal(err)
		}
		if viejo {
			envejecer(t, ruta)
		}
	}
	poner(".subida-cortada", "a medias", true)
	poner(".subida-en-curso", "subiendo", false)
	poner(filepath.Join(huella("huérfano")[:2], huella("huérfano")), "huérfano", true)
	poner(filepath.Join(huella("reciente")[:2], huella("reciente")), "reciente", false)
	repo = abrir(t, dir, tablas.Opciones{})
	defer repo.Close()
	quiero := sorted([]string{".subida-en-curso", huella("citado"), huella("reciente")})
	if got := ficherosEn(t, dir); !slices.Equal(got, quiero) {
		t.Fatalf("tras abrir: %q, quería %q", got, quiero)
	}
}

// «Borrar los datos de antes de la migración» (Ajustes → Datos): sin la migración no se
// borra nada; migrado, se va el almacén de registros y, de objetos/, lo que ya no cita
// Bases —un adjunto borrado después de migrar sigue en el disco hasta entonces: el
// almacén de antes lo cita—; la base, los ficheros de los adjuntos y la actividad se
// quedan, y Bases se ve igual. Con el almacén abierto en otra app, nada.
// VISTO EN ROJO (2026-12-06): sin tomar el cerrojo del almacén, se borraba con él
// abierto («con el almacén abierto: <nil>»); sin apuntar al migrar los ficheros de
// antes, borrar un adjunto migrado lo quitaba ya del almacén de antes («el almacén de
// antes perdió un fichero al borrar un adjunto migrado: [86b0… bcab… e80c…] → [bcab…
// e80c…]»); y dejando los ficheros de antes por recientes, como lo que barre Abrir, se
// quedaban («de objetos/ queda [86b0… bcab… e80c…]»).
func TestBorrarLoDeAntesNoTocaLasTablas(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	almacenDeAntes(t, dir)
	if a, err := tablas.MedirAntes(ctx, dir); err != nil || a.Migrada || a.Ficheros != 0 {
		t.Fatal("sin migrar:", a, err)
	}
	todo := entradasDe(t, dir)
	if _, err := tablas.BorrarAntes(ctx, dir); !errors.Is(err, tablas.ErrSinMigrar) {
		t.Fatal("borrar sin migrar:", err)
	}
	if got := entradasDe(t, dir); !slices.Equal(got, todo) {
		t.Fatalf("sin migrar se ha tocado algo:\n%v\n%v", todo, got)
	}
	repo := abrir(t, dir, tablas.Opciones{})
	defer repo.Close()
	// Se borra un adjunto migrado que no comparte bytes con otro: su fichero es también
	// del almacén de antes.
	var registro, adjunto string
	for _, b := range debe(repo.ListBases(ctx))(t) {
		for _, tabla := range debe(repo.ListTables(ctx, b.ID))(t) {
			for _, r := range debe(repo.ListRecords(ctx, tabla.ID, "", "", 0))(t).Records {
				for _, as := range r.Attachments {
					for _, a := range as {
						if a.Name == "recibo.txt" {
							registro, adjunto = r.ID, a.ID
						}
					}
				}
			}
		}
	}
	if adjunto == "" {
		t.Fatal("no está el adjunto migrado")
	}
	compartido := ficherosEn(t, dir)
	hecho(t, repo.DeleteAttachment(ctx, registro, adjunto))
	if got := ficherosEn(t, dir); !slices.Equal(got, compartido) {
		t.Fatalf("el almacén de antes perdió un fichero al borrar un adjunto migrado: %q → %q", compartido, got)
	}
	antes := vista(t, repo)
	medido, err := tablas.MedirAntes(ctx, dir)
	if err != nil || !medido.Migrada || medido.Ficheros == 0 || medido.Bytes == 0 {
		t.Fatal("medir:", medido, err)
	}
	soltar, err := almacen.CerrojoExclusivo(dir)
	if err != nil {
		t.Fatal(err)
	}
	todo = entradasDe(t, dir)
	if _, err := tablas.BorrarAntes(ctx, dir); !errors.Is(err, tablas.ErrEnUso) {
		t.Fatal("con el almacén abierto:", err)
	}
	soltar()
	if got := entradasDe(t, dir); !slices.Equal(got, todo) {
		t.Fatalf("con el almacén abierto se ha tocado algo:\n%v\n%v", todo, got)
	}
	// De objetos/ se van, con el almacén, el fichero del adjunto borrado antes de migrar
	// (ya solo lo citaba el almacén) y el del borrado ahora.
	borrado, err := tablas.BorrarAntes(ctx, dir)
	if err != nil || borrado.Ficheros != medido.Ficheros || borrado.Bytes != medido.Bytes {
		t.Fatalf("borrar: %+v (medido %+v) %v", borrado, medido, err)
	}
	if almacen.EsAlmacen(dir) {
		t.Fatalf("queda el almacén: %v", entradasDe(t, dir))
	}
	if got := ficherosEn(t, dir); !slices.Equal(got, []string{huella("factura de Ana")}) {
		t.Fatalf("de objetos/ queda %q: solo el fichero del adjunto que sigue", got)
	}
	if _, err := os.Stat(filepath.Join(dir, bases.FicheroActividad)); err != nil {
		t.Fatal("se ha ido la actividad:", err)
	}
	if got := vista(t, repo); !slices.Equal(got, antes) {
		t.Fatalf("tras borrar lo de antes:\n%s", strings.Join(got, "\n"))
	}
	if a, err := tablas.MedirAntes(ctx, dir); err != nil || !a.Migrada || a.Ficheros != 0 {
		t.Fatal("después:", a, err)
	}
}

// Lo que se reescribe se va del disco —la base y su diario— poco después, sin cerrar
// Bases: es lo que hacía la compactación del almacén al cerrar.
// VISTO EN ROJO (2026-12-06): sin vaciar el diario tras escribir, «lo reescrito sigue en
// el disco con Bases abierto: muy privada en tablas.sqlite-wal».
func TestLoReescritoSeVaDelDisco(t *testing.T) {
	antes := almacen.EsperaVaciar
	almacen.EsperaVaciar = 10 * time.Millisecond
	t.Cleanup(func() { almacen.EsperaVaciar = antes })
	ctx := t.Context()
	dir := t.TempDir()
	repo := abrir(t, dir, tablas.Opciones{})
	defer repo.Close()
	base := debe(repo.CreateBase(ctx, "Notas"))(t)
	tabla := debe(repo.CreateTable(ctx, base.ID, "Cosas"))(t)
	campo := debe(repo.CreateField(ctx, tabla.ID, api.BasesNewField{Name: "Texto", Kind: "text"}))(t)
	fila := debe(repo.CreateRecord(ctx, tabla.ID, map[string]any{campo.ID: "Nota muy privada"}, nil))(t)
	debe(repo.WriteCell(ctx, fila.ID, campo.ID, api.BasesCell{Value: "Dentista"}, ""))(t)
	limite := time.Now().Add(10 * time.Second)
	for {
		sigue := ""
		for _, f := range []string{tablas.Fichero, tablas.Fichero + "-wal"} {
			raw, _ := os.ReadFile(filepath.Join(dir, f))
			if bytes.Contains(raw, []byte("muy privada")) {
				sigue = "muy privada en " + f
			}
		}
		if sigue == "" {
			break
		}
		if time.Now().After(limite) {
			t.Fatal("lo reescrito sigue en el disco con Bases abierto:", sigue)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if r := debe(repo.GetRecord(ctx, fila.ID))(t); r.Data[campo.ID] != "Dentista" {
		t.Fatal("tras vaciar", r.Data)
	}
}
