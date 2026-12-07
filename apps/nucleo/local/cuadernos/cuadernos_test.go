// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cuadernos_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/cuadernos"
	"git.sytue.eu/sytue/one/apps/nucleo/notes"
)

const sujeto = "instalacion-1"

// llenar deja en repo lo que tiene un Notepads usado: un cuaderno con otro dentro, uno
// archivado, notas, una en la papelera, otra borrada del todo, una etiqueta con estados
// marcada en una nota y un recordatorio.
func llenar(t *testing.T, repo *notes.Repository) {
	t.Helper()
	ctx := t.Context()
	cuaderno := func(titulo string, padre *string) api.Notebook {
		nb, err := repo.CreateNotebook(ctx, api.NotebookInput{Title: titulo, ParentID: padre})
		if err != nil {
			t.Fatal(err)
		}
		return nb
	}
	nota := func(nb, titulo, contenido string) api.Note {
		n, err := repo.CreateNote(ctx, nb, api.NoteInput{Title: titulo, Content: contenido})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	ideas := cuaderno("Ideas", nil)
	sub := cuaderno("Viajes", &ideas.ID)
	archivo := cuaderno("Archivo", nil)
	lista := nota(ideas.ID, "Lista", "<p>pan y aceite</p>")
	nota(sub.ID, "Cádiz", "<p>#vacaciones en la playa</p>")
	nota(archivo.ID, "Viejo", "<p>de otro año</p>")
	papelera := nota(ideas.ID, "A la papelera", "<p>pan duro</p>")
	secreta := nota(ideas.ID, "Secreta", "<p>contraseña del trastero</p>")
	for _, err := range []error{
		repo.DeleteNote(ctx, papelera.ID),
		repo.DeleteNote(ctx, secreta.ID),
		repo.PurgeNote(ctx, secreta.ID),
		repo.ArchiveNotebook(ctx, archivo.ID, true),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	tag, err := repo.SaveTag(ctx, "", api.TagInput{Name: "Estado", States: []api.TagStateInput{{Name: "Hecho", Color: "#2e7d32"}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.SetNoteState(ctx, lista.ID, tag.ID, tag.States[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetReminder(ctx, lista.ID, api.NoteReminderInput{DueAt: time.Date(2030, 1, 4, 9, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
}

// vista es lo que enseña Notepads de repo: los cuadernos con sus notas, la papelera, lo
// que da buscar, las etiquetas y los recordatorios.
func vista(t *testing.T, repo *notes.Repository) []string {
	t.Helper()
	ctx := t.Context()
	libros, err := repo.ListNotebooks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, nb := range libros {
		out = append(out, fmt.Sprintf("cuaderno %s archivado=%v", nb.Title, nb.ArchivedAt != nil))
		ns, err := repo.ListNotes(ctx, nb.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range ns {
			out = append(out, fmt.Sprintf("  %s %s %d estados", n.Title, n.Content, len(n.States)))
		}
	}
	papelera, err := repo.ListTrash(ctx, 50)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range papelera {
		out = append(out, "papelera "+n.Title+" de "+n.NotebookTitle)
	}
	hits, err := repo.Search(ctx, "pan", 10, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range hits {
		out = append(out, "buscar "+h.Title)
	}
	tags, err := repo.ListTags(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, tg := range tags {
		out = append(out, fmt.Sprintf("etiqueta %s %d", tg.Name, len(tg.States)))
	}
	rs, err := repo.ListReminders(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rs {
		out = append(out, "recordatorio "+r.DueAt.UTC().Format(time.DateTime))
	}
	return out
}

// almacenDeAntes llena un almacén de registros en dir como lo dejaba Notepads antes de
// la base, y da lo que enseñaba y sus filas.
func almacenDeAntes(t *testing.T, dir string) ([]string, []notes.Fila) {
	t.Helper()
	ctx := t.Context()
	rec, err := almacen.Abrir(ctx, dir, "notes", sujeto)
	if err != nil {
		t.Fatal(err)
	}
	defer rec.Cerrar()
	repo, err := notes.NewLocal(rec.Config)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	if err := almacen.Preparar(ctx, repo); err != nil {
		t.Fatal(err)
	}
	llenar(t, repo)
	filas, err := repo.TodasLasFilas(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return vista(t, repo), filas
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

func mismasFilas(a, b notes.Fila) bool {
	return a.Kind == b.Kind && a.ID == b.ID && a.State == b.State && bytes.Equal(a.JSON, b.JSON)
}

// La primera vez, la base se queda con lo del almacén de antes tal cual: las mismas
// filas, byte a byte y con su estado, y Notepads enseña lo mismo. El almacén no se toca,
// la marca dice qué pasó y con qué huella, y abrir otra vez no vuelve a migrar.
// VISTO EN ROJO (2026-12-06): dejando atrás la última fila al copiar, la comprobación no
// confirma nada («la base no tiene lo mismo que el almacén de antes … quería … tag_state:1»).
func TestPasaElAlmacenDeAntesTalCual(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	antes, filas := almacenDeAntes(t, dir)
	almacenSinTocar := entradasDe(t, dir)
	if !cuadernos.HayQueMigrar(dir) {
		t.Fatal("con un almacén al lado, hay que migrar")
	}
	var fases []string
	repo, err := cuadernos.AbrirRepositorio(ctx, dir, sujeto, cuadernos.Opciones{Avance: func(a almacen.Avance) {
		if len(fases) == 0 || fases[len(fases)-1] != a.Fase {
			fases = append(fases, a.Fase)
		}
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got := vista(t, repo); !slices.Equal(got, antes) {
		t.Fatalf("la base no enseña lo de antes:\n%s\nquería\n%s", strings.Join(got, "\n"), strings.Join(antes, "\n"))
	}
	got, err := repo.TodasLasFilas(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(got, filas, mismasFilas) {
		t.Fatalf("las filas no son las de antes: %d frente a %d", len(got), len(filas))
	}
	if !slices.Equal(fases, []string{almacen.FaseAbrir, almacen.FaseCopiar, almacen.FaseComprobar}) {
		t.Fatalf("las fases de la migración: %q", fases)
	}
	repo.Close()

	sinLaBase := slices.DeleteFunc(entradasDe(t, dir), func(e string) bool { return strings.HasPrefix(e, cuadernos.Fichero) })
	if !slices.Equal(sinLaBase, almacenSinTocar) {
		t.Fatalf("la migración tocó el almacén de antes:\n%q\n%q", almacenSinTocar, sinLaBase)
	}
	x, err := cuadernos.AbrirLectura(ctx, dir, sujeto)
	if err != nil {
		t.Fatal(err)
	}
	inf, ok, err := x.Migracion(ctx)
	x.Close()
	if err != nil || !ok || inf.Origen != "registros" || inf.Huella == "" || inf.Filas["note"] != 5 || inf.Filas["notebook"] != 3 {
		t.Fatalf("la marca: %+v %v %v", inf, ok, err)
	}
	if cuadernos.HayQueMigrar(dir) {
		t.Fatal("migrado, no hay que volver a migrar")
	}
	repo, err = cuadernos.AbrirRepositorio(ctx, dir, sujeto, cuadernos.Opciones{Avance: func(almacen.Avance) { t.Error("vuelve a migrar") }})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	if got := vista(t, repo); !slices.Equal(got, antes) {
		t.Fatalf("al volver a abrir:\n%s", strings.Join(got, "\n"))
	}
}

// Sin almacén al lado no hay nada que pasar: la marca lo dice y la base se usa ya.
// VISTO EN ROJO (2026-12-06): con la marca diciendo siempre «registros», «la marca:
// {… Origen:registros …}».
func TestSinAlmacenEmpiezaVacio(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	if cuadernos.HayQueMigrar(dir) {
		t.Fatal("sin almacén no hay que migrar")
	}
	repo, err := cuadernos.AbrirRepositorio(ctx, dir, sujeto, cuadernos.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	llenar(t, repo)
	quiero := vista(t, repo)
	repo.Close()
	x, err := cuadernos.AbrirLectura(ctx, dir, sujeto)
	if err != nil {
		t.Fatal(err)
	}
	inf, ok, err := x.Migracion(ctx)
	x.Close()
	if err != nil || !ok || inf.Origen != "ninguno" || inf.Huella != "" {
		t.Fatalf("la marca: %+v %v %v", inf, ok, err)
	}
	repo, err = cuadernos.AbrirRepositorio(ctx, dir, sujeto, cuadernos.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	if got := vista(t, repo); !slices.Equal(got, quiero) {
		t.Fatalf("al volver a abrir:\n%s\nquería\n%s", strings.Join(got, "\n"), strings.Join(quiero, "\n"))
	}
}

// Un corte a mitad de migrar (aquí, cancelar mientras se copia) no deja nada: ni filas
// ni marca. Los lectores siguen con el almacén y la próxima vez se migra entera.
// VISTO EN ROJO (2026-12-06): confirmando la marca en su propia transacción antes de
// copiar, «tras el corte, quien lee ve la base».
func TestUnCorteAlMigrarNoDejaNada(t *testing.T) {
	dir := t.TempDir()
	antes, _ := almacenDeAntes(t, dir)
	ctx, cancelar := context.WithCancel(t.Context())
	_, err := cuadernos.AbrirRepositorio(ctx, dir, sujeto, cuadernos.Opciones{Avance: func(a almacen.Avance) {
		if a.Fase == almacen.FaseCopiar {
			cancelar()
		}
	}})
	if err == nil {
		t.Fatal("cancelada a mitad, la migración no falla")
	}
	if _, err := cuadernos.AbrirLectura(t.Context(), dir, sujeto); !errors.Is(err, cuadernos.ErrSinMigrar) {
		t.Fatal("tras el corte, quien lee ve la base:", err)
	}
	if !cuadernos.HayQueMigrar(dir) {
		t.Fatal("tras el corte, ya no hay que migrar")
	}
	repo, err := cuadernos.AbrirRepositorio(t.Context(), dir, sujeto, cuadernos.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	if got := vista(t, repo); !slices.Equal(got, antes) {
		t.Fatalf("tras el corte, la migración de nuevo:\n%s", strings.Join(got, "\n"))
	}
}

// filasConIntruso es la base de un proceso en el que, la primera vez que va a escribir,
// otro proceso escribe justo antes: entre que leyó y escribe.
type filasConIntruso struct {
	*cuadernos.Cuadernos
	intruso func()
	hecho   atomic.Bool
}

func (f *filasConIntruso) Escribir(ctx context.Context, antes uint64, fila notes.Fila) (uint64, error) {
	if f.hecho.CompareAndSwap(false, true) {
		f.intruso()
	}
	return f.Cuadernos.Escribir(ctx, antes, fila)
}

// Si otro proceso escribe entre que este lee y escribe, lo de este se prepara otra vez
// sobre lo nuevo: no pisa lo del otro. Aquí este archiva un cuaderno (cambia solo
// archived_at y deja lo demás como lo leyó) mientras el otro le cambia el título.
// VISTO EN ROJO (2026-12-06): sin comprobar la revisión en Escribir, el título que puso
// el otro se perdía («este ve: {… Title:Ideas …}»).
func TestEscribirSobreLoQueOtroAcabaDeEscribir(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	otro, err := cuadernos.AbrirRepositorio(ctx, dir, sujeto, cuadernos.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	defer otro.Close()
	nb, err := otro.CreateNotebook(ctx, api.NotebookInput{Title: "Ideas"})
	if err != nil {
		t.Fatal(err)
	}
	x, err := cuadernos.Abrir(ctx, dir, sujeto)
	if err != nil {
		t.Fatal(err)
	}
	f := &filasConIntruso{Cuadernos: x, intruso: func() {
		in := nb.Input()
		in.Title = "Del otro"
		if _, err := otro.UpdateNotebook(ctx, nb.ID, in); err != nil {
			t.Error(err)
		}
	}}
	este, err := notes.NewSobre(cuadernos.Alcance(sujeto), f)
	if err != nil {
		t.Fatal(err)
	}
	defer este.Close()
	if err := este.ArchiveNotebook(ctx, nb.ID, true); err != nil {
		t.Fatal(err)
	}
	for quien, repo := range map[string]*notes.Repository{"este": este, "el otro": otro} {
		got, err := repo.GetNotebook(ctx, nb.ID)
		if err != nil || got.Title != "Del otro" || got.ArchivedAt == nil {
			t.Fatalf("%s ve: %+v %v", quien, got, err)
		}
	}
}

// Quien lee desde otra app (el Hub) no ve una base sin migrar, lee lo confirmado (Vivas:
// sin lo de la papelera) y no puede escribir.
// VISTO EN ROJO (2026-12-06): con Vivas leyendo todas las filas, «vivas: 12 de 12
// (quería 10)».
func TestLaLecturaNoEscribe(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	if _, err := cuadernos.AbrirLectura(ctx, dir, sujeto); !errors.Is(err, cuadernos.ErrSinMigrar) {
		t.Fatal("sin base:", err)
	}
	if _, err := os.Stat(filepath.Join(dir, cuadernos.Fichero)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("leer ha creado la base:", err)
	}
	repo, err := cuadernos.AbrirRepositorio(ctx, dir, sujeto, cuadernos.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	llenar(t, repo)
	x, err := cuadernos.AbrirLectura(ctx, dir, sujeto)
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	c, err := x.Leer(ctx)
	if err != nil {
		t.Fatal(err)
	}
	todas, err := repo.TodasLasFilas(ctx)
	if err != nil || len(c.Filas) != len(todas) {
		t.Fatalf("lee %d filas y Notepads tiene %d: %v", len(c.Filas), len(todas), err)
	}
	vivas, err := x.Vivas(ctx)
	if err != nil {
		t.Fatal(err)
	}
	quiero := slices.DeleteFunc(slices.Clone(todas), func(f notes.Fila) bool { return f.State != "live" })
	if len(vivas) != len(quiero) || len(quiero) == len(todas) || slices.ContainsFunc(vivas, func(f notes.Fila) bool { return f.State != "live" }) {
		t.Fatalf("vivas: %d de %d (quería %d)", len(vivas), len(todas), len(quiero))
	}
	if _, err := x.Escribir(ctx, c.Revision, c.Filas[0]); !errors.Is(err, cuadernos.ErrSoloLectura) {
		t.Fatal("escribir en solo lectura:", err)
	}
}

// «Borrar los datos de antes de la migración» (Ajustes → Datos): sin la migración no se
// borra nada; migrado, se va el almacén de registros, y la base y el diario sellado de
// la pantalla (`diario`, con los borradores del editor y la cola de capturas) se
// quedan: Notepads se ve igual. Con el almacén abierto en otra app, nada.
// VISTO EN ROJO (2026-12-06): borrando también `diario` y `diario.clave` (todo
// almacen.Restos), «se ha ido el borrador del editor».
func TestBorrarLoDeAntesNoTocaLosCuadernos(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	antes, _ := almacenDeAntes(t, dir)
	if a, err := cuadernos.MedirAntes(ctx, dir); err != nil || a.Migrada || a.Ficheros != 0 {
		t.Fatal("sin migrar:", a, err)
	}
	todo := entradasDe(t, dir)
	if _, err := cuadernos.BorrarAntes(ctx, dir); !errors.Is(err, cuadernos.ErrSinMigrar) {
		t.Fatal("borrar sin migrar:", err)
	}
	if got := entradasDe(t, dir); !slices.Equal(got, todo) {
		t.Fatalf("sin migrar se ha tocado algo:\n%v\n%v", todo, got)
	}
	repo, err := cuadernos.AbrirRepositorio(ctx, dir, sujeto, cuadernos.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	// Un borrador del editor en el diario sellado, como lo deja la pantalla.
	diario, err := almacen.AbrirDiario(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := diario.Write("persona", "borradores", "nota-1", map[string]string{"titulo": "a medias"}); err != nil {
		t.Fatal(err)
	}
	medido, err := cuadernos.MedirAntes(ctx, dir)
	if err != nil || !medido.Migrada || medido.Ficheros == 0 || medido.Bytes == 0 {
		t.Fatal("medir:", medido, err)
	}
	soltar, err := almacen.CerrojoExclusivo(dir)
	if err != nil {
		t.Fatal(err)
	}
	todo = entradasDe(t, dir)
	if _, err := cuadernos.BorrarAntes(ctx, dir); !errors.Is(err, cuadernos.ErrEnUso) {
		t.Fatal("con el almacén abierto:", err)
	}
	soltar()
	if got := entradasDe(t, dir); !slices.Equal(got, todo) {
		t.Fatalf("con el almacén abierto se ha tocado algo:\n%v\n%v", todo, got)
	}
	borrado, err := cuadernos.BorrarAntes(ctx, dir)
	if err != nil || borrado.Ficheros != medido.Ficheros || borrado.Bytes != medido.Bytes {
		t.Fatalf("borrar: %+v (medido %+v) %v", borrado, medido, err)
	}
	if almacen.EsAlmacen(dir) {
		t.Fatalf("queda el almacén: %v", entradasDe(t, dir))
	}
	diario, err = almacen.AbrirDiario(ctx, dir)
	if err != nil {
		t.Fatal("el diario sellado ya no se abre:", err)
	}
	var borrador map[string]string
	if ok, err := diario.Read("persona", "borradores", "nota-1", &borrador); err != nil || !ok || borrador["titulo"] != "a medias" {
		t.Fatalf("se ha ido el borrador del editor: %v %v %v", borrador, ok, err)
	}
	if got := vista(t, repo); !slices.Equal(got, antes) {
		t.Fatalf("tras borrar lo de antes:\n%s", strings.Join(got, "\n"))
	}
	if a, err := cuadernos.MedirAntes(ctx, dir); err != nil || !a.Migrada || a.Ficheros != 0 {
		t.Fatal("después:", a, err)
	}
}

// Lo que se reescribe y lo borrado del todo se van del disco —la base y su diario— poco
// después, sin cerrar Notepads: es lo que hacía la compactación en el acto del almacén
// al «Eliminar para siempre».
// VISTO EN ROJO (2026-12-06): sin vaciar el diario tras escribir, «lo borrado del todo
// sigue en el disco con Notepads abierto: muy privada en cuadernos.sqlite-wal».
func TestLoBorradoDelTodoSeVaDelDisco(t *testing.T) {
	antes := almacen.EsperaVaciar
	almacen.EsperaVaciar = 10 * time.Millisecond
	t.Cleanup(func() { almacen.EsperaVaciar = antes })
	ctx := t.Context()
	dir := t.TempDir()
	repo, err := cuadernos.AbrirRepositorio(ctx, dir, sujeto, cuadernos.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	nb, err := repo.CreateNotebook(ctx, api.NotebookInput{Title: "Personal"})
	if err != nil {
		t.Fatal(err)
	}
	n, err := repo.CreateNote(ctx, nb.ID, api.NoteInput{Title: "Claves", Content: "<p>contraseña secretísima</p>"})
	if err != nil {
		t.Fatal(err)
	}
	editada := n.Input()
	editada.Content = "<p>la del banco es muy privada</p>"
	if _, err := repo.UpdateNote(ctx, n.ID, nb.ID, editada); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteNote(ctx, n.ID); err != nil {
		t.Fatal(err)
	}
	if err := repo.PurgeNote(ctx, n.ID); err != nil {
		t.Fatal(err)
	}
	limite := time.Now().Add(10 * time.Second)
	for {
		sigue := ""
		for _, f := range []string{cuadernos.Fichero, cuadernos.Fichero + "-wal"} {
			raw, _ := os.ReadFile(filepath.Join(dir, f))
			for _, secreto := range []string{"secretísima", "muy privada"} {
				if bytes.Contains(raw, []byte(secreto)) {
					sigue = secreto + " en " + f
				}
			}
		}
		if sigue == "" {
			break
		}
		if time.Now().After(limite) {
			t.Fatal("lo borrado del todo sigue en el disco con Notepads abierto:", sigue)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if papelera, err := repo.ListTrash(ctx, 10); err != nil || len(papelera) != 0 {
		t.Fatal("tras vaciar", papelera, err)
	}
}
