// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package almanaque_test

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
	"git.sytue.eu/sytue/one/apps/nucleo/calendar"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/model"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almanaque"
)

const sujeto = "instalacion-1"

var madrid = func() *time.Location {
	l, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		panic(err)
	}
	return l
}()

func enMadrid(m time.Month, d, h int) time.Time { return time.Date(2027, m, d, h, 0, 0, 0, madrid) }

func fachada(t *testing.T, repo *calendar.Repository) *api.Calendars {
	t.Helper()
	c, err := api.NewCalendars("", nil, nil).WithPrivateData(repo)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// llenar deja en c dos calendarios con lo que tiene una agenda: eventos sueltos, uno de
// todo el día, uno con recordatorio, una serie con una ocurrencia quitada, uno borrado y
// un calendario borrado con lo suyo.
func llenar(t *testing.T, c *api.Calendars) {
	t.Helper()
	ctx := t.Context()
	nuevo := func(nombre string) api.Calendar {
		cal, err := c.CreateCalendar(ctx, api.CalendarInput{Name: nombre, DisplayName: strings.ToUpper(nombre[:1]) + nombre[1:], Timezone: "Europe/Madrid"})
		if err != nil {
			t.Fatal(err)
		}
		return cal
	}
	evento := func(cal string, in api.EventInput) api.Event {
		ev, err := c.CreateEvent(ctx, cal, in)
		if err != nil {
			t.Fatal(err)
		}
		return ev
	}
	trabajo, casa, viejo := nuevo("trabajo"), nuevo("casa"), nuevo("viejo")
	evento(trabajo.ID, api.EventInput{Summary: "Reunión", Location: "Sala 2", Start: enMadrid(1, 4, 9), End: enMadrid(1, 4, 10), TZID: "Europe/Madrid"})
	evento(trabajo.ID, api.EventInput{Summary: "Con aviso", Start: enMadrid(1, 5, 9), End: enMadrid(1, 5, 10), TZID: "Europe/Madrid", Reminders: &[]int{10}})
	evento(trabajo.ID, api.EventInput{Summary: "Inglés", Start: enMadrid(1, 6, 18), End: enMadrid(1, 6, 19), TZID: "Europe/Madrid", RRule: "FREQ=WEEKLY;COUNT=6", UID: "serie@prueba"})
	if err := c.AmendRecurrence(ctx, trabajo.ID, "serie@prueba", enMadrid(1, 20, 18), api.RecorteExcluir); err != nil {
		t.Fatal(err)
	}
	evento(casa.ID, api.EventInput{Summary: "Vacaciones", Start: time.Date(2027, 1, 7, 0, 0, 0, 0, time.UTC), End: time.Date(2027, 1, 9, 0, 0, 0, 0, time.UTC), AllDay: true})
	borrado := evento(casa.ID, api.EventInput{Summary: "Cancelado", Start: enMadrid(1, 8, 12), End: enMadrid(1, 8, 13), TZID: "Europe/Madrid"})
	if err := c.DeleteEvent(ctx, borrado.ID); err != nil {
		t.Fatal(err)
	}
	evento(viejo.ID, api.EventInput{Summary: "De un calendario borrado", Start: enMadrid(1, 4, 12), End: enMadrid(1, 4, 13), TZID: "Europe/Madrid"})
	if err := c.DeleteCalendar(ctx, viejo.ID); err != nil {
		t.Fatal(err)
	}
}

// vista es lo que enseña Calendar de repo: los calendarios, las ocurrencias de enero
// de cada uno, lo que da buscar y el iCalendar guardado de cada objeto.
func vista(t *testing.T, repo *calendar.Repository) []string {
	t.Helper()
	ctx := t.Context()
	c := fachada(t, repo)
	cals, err := c.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, cal := range cals {
		out = append(out, "calendario "+cal.Name+" "+cal.DisplayName)
		is, err := c.Instances(ctx, cal.ID, enMadrid(1, 1, 0), enMadrid(2, 28, 0))
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range is {
			out = append(out, fmt.Sprintf("  %s %s %s", i.Start.In(madrid).Format("01-02 15:04"), i.Event.Summary, i.Event.Location))
		}
		objs, err := repo.ObjetosCrudos(ctx, cal.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range objs {
			out = append(out, "  objeto "+o.ID+" "+o.UID+" "+fmt.Sprint(len(o.Datos)))
		}
	}
	es, err := c.SearchEvents(ctx, "inglés", 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range es {
		out = append(out, "buscar "+e.Summary)
	}
	return out
}

// almacenDeAntes llena un almacén de registros en dir como lo dejaba Calendar antes del
// almanaque, y da lo que enseñaba y sus filas.
func almacenDeAntes(t *testing.T, dir string) ([]string, []model.Row) {
	t.Helper()
	ctx := t.Context()
	rec, err := almacen.Abrir(ctx, dir, "calendar", sujeto)
	if err != nil {
		t.Fatal(err)
	}
	defer rec.Cerrar()
	repo, err := calendar.New(rec.Config)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	repo.ConservarRespuestas, repo.ConservarForma, repo.SerieALasExcepciones = true, true, true
	if err := almacen.Preparar(ctx, repo); err != nil {
		t.Fatal(err)
	}
	llenar(t, fachada(t, repo))
	s, err := repo.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return vista(t, repo), s.Rows()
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

// La primera vez, el almanaque se queda con lo del almacén de antes tal cual: las
// mismas filas, byte a byte, y Calendar enseña lo mismo. El almacén no se toca, la marca
// dice qué pasó y con qué huella, y abrir otra vez no vuelve a migrar.
// VISTO EN ROJO (2026-12-06): dejando atrás la última fila al copiar, la comprobación
// no confirma nada («la base no tiene lo mismo que el almacén de antes … quería …
// reminder:1»).
func TestPasaElAlmacenDeAntesTalCual(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	antes, filas := almacenDeAntes(t, dir)
	almacenSinTocar := entradasDe(t, dir)
	if !almanaque.HayQueMigrar(dir) {
		t.Fatal("con un almacén al lado, hay que migrar")
	}
	var fases []string
	repo, err := almanaque.AbrirRepositorio(ctx, dir, sujeto, almanaque.Opciones{Avance: func(a almacen.Avance) {
		if len(fases) == 0 || fases[len(fases)-1] != a.Fase {
			fases = append(fases, a.Fase)
		}
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got := vista(t, repo); !slices.Equal(got, antes) {
		t.Fatalf("el almanaque no enseña lo de antes:\n%s\nquería\n%s", strings.Join(got, "\n"), strings.Join(antes, "\n"))
	}
	s, err := repo.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Rows(); !slices.EqualFunc(got, filas, func(a, b model.Row) bool {
		return a.Kind == b.Kind && a.ID == b.ID && bytes.Equal(a.JSON, b.JSON)
	}) {
		t.Fatalf("las filas no son las de antes: %d frente a %d", len(got), len(filas))
	}
	if !slices.Equal(fases, []string{almacen.FaseAbrir, almacen.FaseCopiar, almacen.FaseComprobar}) {
		t.Fatalf("las fases de la migración: %q", fases)
	}
	repo.Close()

	sinLaBase := slices.DeleteFunc(entradasDe(t, dir), func(e string) bool { return strings.HasPrefix(e, almanaque.Fichero) })
	if !slices.Equal(sinLaBase, almacenSinTocar) {
		t.Fatalf("la migración tocó el almacén de antes:\n%q\n%q", almacenSinTocar, sinLaBase)
	}
	x, err := almanaque.AbrirLectura(ctx, dir, sujeto)
	if err != nil {
		t.Fatal(err)
	}
	inf, ok, err := x.Migracion(ctx)
	x.Close()
	if err != nil || !ok || inf.Origen != "registros" || inf.Huella == "" || inf.Filas["event"] == 0 || inf.Filas["calendar"] != 3 {
		t.Fatalf("la marca: %+v %v %v", inf, ok, err)
	}
	if almanaque.HayQueMigrar(dir) {
		t.Fatal("migrado, no hay que volver a migrar")
	}
	repo, err = almanaque.AbrirRepositorio(ctx, dir, sujeto, almanaque.Opciones{Avance: func(almacen.Avance) { t.Error("vuelve a migrar") }})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	if got := vista(t, repo); !slices.Equal(got, antes) {
		t.Fatalf("al volver a abrir:\n%s", strings.Join(got, "\n"))
	}
}

// Sin almacén al lado no hay nada que pasar: la marca lo dice y la base se usa ya.
func TestSinAlmacenEmpiezaVacio(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	if almanaque.HayQueMigrar(dir) {
		t.Fatal("sin almacén no hay que migrar")
	}
	repo, err := almanaque.AbrirRepositorio(ctx, dir, sujeto, almanaque.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	llenar(t, fachada(t, repo))
	quiero := vista(t, repo)
	repo.Close()
	x, err := almanaque.AbrirLectura(ctx, dir, sujeto)
	if err != nil {
		t.Fatal(err)
	}
	inf, ok, err := x.Migracion(ctx)
	x.Close()
	if err != nil || !ok || inf.Origen != "ninguno" || inf.Huella != "" {
		t.Fatalf("la marca: %+v %v %v", inf, ok, err)
	}
	repo, err = almanaque.AbrirRepositorio(ctx, dir, sujeto, almanaque.Opciones{})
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
// VISTO EN ROJO (2026-12-06): poniendo la marca antes de copiar, la migración cortada
// ni siquiera fallaba («cancelada a mitad, la migración no falla»).
func TestUnCorteAlMigrarNoDejaNada(t *testing.T) {
	dir := t.TempDir()
	antes, _ := almacenDeAntes(t, dir)
	ctx, cancelar := context.WithCancel(t.Context())
	_, err := almanaque.AbrirRepositorio(ctx, dir, sujeto, almanaque.Opciones{Avance: func(a almacen.Avance) {
		if a.Fase == almacen.FaseCopiar {
			cancelar()
		}
	}})
	if err == nil {
		t.Fatal("cancelada a mitad, la migración no falla")
	}
	if _, err := almanaque.AbrirLectura(t.Context(), dir, sujeto); !errors.Is(err, almanaque.ErrSinMigrar) {
		t.Fatal("tras el corte, quien lee ve la base:", err)
	}
	if !almanaque.HayQueMigrar(dir) {
		t.Fatal("tras el corte, ya no hay que migrar")
	}
	repo, err := almanaque.AbrirRepositorio(t.Context(), dir, sujeto, almanaque.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	if got := vista(t, repo); !slices.Equal(got, antes) {
		t.Fatalf("tras el corte, la migración de nuevo:\n%s", strings.Join(got, "\n"))
	}
}

// filasConIntruso es el almanaque de un proceso en el que, la primera vez que va a
// escribir, otro proceso escribe justo antes: entre que leyó y escribe.
type filasConIntruso struct {
	*almanaque.Almanaque
	intruso func()
	hecho   atomic.Bool
}

func (f *filasConIntruso) Escribir(ctx context.Context, antes uint64, a model.Aggregate) (uint64, error) {
	if f.hecho.CompareAndSwap(false, true) {
		f.intruso()
	}
	return f.Almanaque.Escribir(ctx, antes, a)
}

// Si otro proceso escribe entre que este lee y escribe, lo de este se prepara otra vez
// sobre lo nuevo: no pisa lo del otro.
// VISTO EN ROJO (2026-12-06): sin comprobar la revisión en Escribir, el nombre que
// puso el otro proceso se perdía («Del otro» → «Trabajo»).
func TestEscribirSobreLoQueOtroAcabaDeEscribir(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	otro, err := almanaque.AbrirRepositorio(ctx, dir, sujeto, almanaque.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	defer otro.Close()
	cOtro := fachada(t, otro)
	cal, err := cOtro.CreateCalendar(ctx, api.CalendarInput{Name: "trabajo", DisplayName: "Trabajo", Timezone: "Europe/Madrid"})
	if err != nil {
		t.Fatal(err)
	}
	x, err := almanaque.Abrir(ctx, dir, sujeto)
	if err != nil {
		t.Fatal(err)
	}
	f := &filasConIntruso{Almanaque: x, intruso: func() {
		if _, err := cOtro.UpdateCalendar(ctx, cal.ID, api.CalendarInput{DisplayName: "Del otro"}); err != nil {
			t.Error(err)
		}
	}}
	este, err := calendar.NewSobre(almanaque.Alcance(sujeto), f)
	if err != nil {
		t.Fatal(err)
	}
	defer este.Close()
	if _, err := fachada(t, este).UpdateCalendar(ctx, cal.ID, api.CalendarInput{Color: "#123456"}); err != nil {
		t.Fatal(err)
	}
	for quien, repo := range map[string]*calendar.Repository{"este": este, "el otro": otro} {
		cals, err := fachada(t, repo).List(ctx)
		if err != nil || len(cals) != 1 || cals[0].DisplayName != "Del otro" || cals[0].Color != "#123456" {
			t.Fatalf("%s ve: %+v %v", quien, cals, err)
		}
	}
}

// Quien lee desde otra app (el Hub) no ve una base sin migrar, lee lo confirmado y no
// puede escribir.
func TestLaLecturaNoEscribe(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	if _, err := almanaque.AbrirLectura(ctx, dir, sujeto); !errors.Is(err, almanaque.ErrSinMigrar) {
		t.Fatal("sin base:", err)
	}
	if _, err := os.Stat(filepath.Join(dir, almanaque.Fichero)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("leer ha creado la base:", err)
	}
	repo, err := almanaque.AbrirRepositorio(ctx, dir, sujeto, almanaque.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	llenar(t, fachada(t, repo))
	x, err := almanaque.AbrirLectura(ctx, dir, sujeto)
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	c, err := x.Leer(ctx)
	if err != nil {
		t.Fatal(err)
	}
	s, err := repo.Snapshot(ctx)
	if err != nil || len(c.Filas) != len(s.Rows()) {
		t.Fatalf("lee %d filas y Calendar tiene %d: %v", len(c.Filas), len(s.Rows()), err)
	}
	if _, err := x.Escribir(ctx, c.Revision, model.Aggregate{}); !errors.Is(err, almanaque.ErrSoloLectura) {
		t.Fatal("escribir en solo lectura:", err)
	}
}

// «Borrar los datos de antes de la migración» (Ajustes → Datos): sin la migración no se
// borra nada; migrado, se va el almacén de registros entero, y la base y el estado de
// las cuentas (`agenda/`) se quedan: Calendar se ve igual. Con el almacén abierto en
// otra app, nada.
// VISTO EN ROJO (2026-12-06): sin tomar el cerrojo del almacén, se borraba con él
// abierto («con el almacén abierto: <nil>»).
func TestBorrarLoDeAntesNoTocaElAlmanaque(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	antes, _ := almacenDeAntes(t, dir)
	if a, err := almanaque.MedirAntes(ctx, dir); err != nil || a.Migrada || a.Ficheros != 0 {
		t.Fatal("sin migrar:", a, err)
	}
	todo := entradasDe(t, dir)
	if _, err := almanaque.BorrarAntes(ctx, dir); !errors.Is(err, almanaque.ErrSinMigrar) {
		t.Fatal("borrar sin migrar:", err)
	}
	if got := entradasDe(t, dir); !slices.Equal(got, todo) {
		t.Fatalf("sin migrar se ha tocado algo:\n%v\n%v", todo, got)
	}
	repo, err := almanaque.AbrirRepositorio(ctx, dir, sujeto, almanaque.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	if err := os.MkdirAll(filepath.Join(dir, "agenda"), 0o700); err != nil {
		t.Fatal(err)
	}
	cuenta := filepath.Join(dir, "agenda", "cuenta-1.json")
	if err := os.WriteFile(cuenta, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	medido, err := almanaque.MedirAntes(ctx, dir)
	if err != nil || !medido.Migrada || medido.Ficheros == 0 || medido.Bytes == 0 {
		t.Fatal("medir:", medido, err)
	}
	soltar, err := almacen.CerrojoExclusivo(dir)
	if err != nil {
		t.Fatal(err)
	}
	todo = entradasDe(t, dir)
	if _, err := almanaque.BorrarAntes(ctx, dir); !errors.Is(err, almanaque.ErrEnUso) {
		t.Fatal("con el almacén abierto:", err)
	}
	soltar()
	if got := entradasDe(t, dir); !slices.Equal(got, todo) {
		t.Fatalf("con el almacén abierto se ha tocado algo:\n%v\n%v", todo, got)
	}
	borrado, err := almanaque.BorrarAntes(ctx, dir)
	if err != nil || borrado.Ficheros != medido.Ficheros || borrado.Bytes != medido.Bytes {
		t.Fatalf("borrar: %+v (medido %+v) %v", borrado, medido, err)
	}
	if almacen.EsAlmacen(dir) {
		t.Fatalf("queda el almacén: %v", entradasDe(t, dir))
	}
	if _, err := os.Stat(cuenta); err != nil {
		t.Fatal("se ha ido el estado de la cuenta:", err)
	}
	if got := vista(t, repo); !slices.Equal(got, antes) {
		t.Fatalf("tras borrar lo de antes:\n%s", strings.Join(got, "\n"))
	}
	if a, err := almanaque.MedirAntes(ctx, dir); err != nil || !a.Migrada || a.Ficheros != 0 {
		t.Fatal("después:", a, err)
	}
}

// Lo que se reescribe se va del disco —la base y su diario— poco después, sin cerrar
// Calendar: es lo que hacía la compactación en el acto del almacén.
// VISTO EN ROJO (2026-12-06): sin vaciar el diario tras escribir, «lo reescrito sigue en
// el disco con Calendar abierto: muy privada en almanaque.sqlite-wal».
func TestLoReescritoSeVaDelDisco(t *testing.T) {
	antes := almacen.EsperaVaciar
	almacen.EsperaVaciar = 10 * time.Millisecond
	t.Cleanup(func() { almacen.EsperaVaciar = antes })
	ctx := t.Context()
	dir := t.TempDir()
	repo, err := almanaque.AbrirRepositorio(ctx, dir, sujeto, almanaque.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	c := fachada(t, repo)
	cal, err := c.CreateCalendar(ctx, api.CalendarInput{Name: "personal", DisplayName: "Personal", Timezone: "Europe/Madrid"})
	if err != nil {
		t.Fatal(err)
	}
	ev, err := c.CreateEvent(ctx, cal.ID, api.EventInput{Summary: "Cita secretísima", Description: "Nota muy privada", Start: enMadrid(1, 4, 9), End: enMadrid(1, 4, 10), TZID: "Europe/Madrid"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.UpdateEvent(ctx, ev.ID, api.EventInput{Summary: "Dentista", Start: enMadrid(1, 4, 9), End: enMadrid(1, 4, 10), TZID: "Europe/Madrid"}); err != nil {
		t.Fatal(err)
	}
	limite := time.Now().Add(10 * time.Second)
	for {
		sigue := ""
		for _, f := range []string{almanaque.Fichero, almanaque.Fichero + "-wal"} {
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
			t.Fatal("lo reescrito sigue en el disco con Calendar abierto:", sigue)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if got := vista(t, repo); !slices.Contains(got, "  01-04 09:00 Dentista ") {
		t.Fatal("tras vaciar", got)
	}
}
