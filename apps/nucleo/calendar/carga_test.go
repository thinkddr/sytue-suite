// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendar_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen/cargaprueba"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almanaque"
)

// # Prueba de carga del almacén: Calendar (PLAN-EDICION-LOCAL §5.6, R-MEDIR)
//
// Calendar estaba sobre el motor de registros y no tenía prueba de carga; con ella se vio
// que abrir 20.000 eventos en frío pasaba de 2 s en el runner, y pasó al almanaque SQLite
// (`local/almanaque`), que se mide con la misma carga (TestCargaAlmanaque). Diez años de
// una agenda de trabajo llena: 20.000 eventos en
// cinco calendarios, uno de cada veinte una serie semanal y uno de cada cuatro con
// recordatorio, escritos con el repositorio de la edición conectada como lo abre
// `local/apps/calendar` (sus tres opciones) sobre el puerto real en disco. Se mide la
// apertura en frío en un proceso nuevo (preparar el motor y la primera pantalla: los
// calendarios y la semana de cada uno, a la vez, como `calendario.App`), su memoria,
// pasar a otra semana, guardar un evento y buscar. Los umbrales son la propuesta de
// partida, los de las cargas parecidas de §5.6 (abrir como Contacts, guardar como
// Notepads, la semana como la página de Photos), y se ajustan con la medición:
//
//	SYTUE_CARGA=1 go test -tags goolm -run 'CargaCalendario' -v -timeout 0 ./calendar/
//
// SYTUE_CARGA_EVENTOS cambia el número de eventos (múltiplo de cinco).

const sujetoCargaCalendario = "instalacion-carga"

// semanaDeCarga es la semana que enseña la primera pantalla: dentro de los diez años
// generados, para que tenga eventos (la de hoy, pasado 2026, estaría vacía).
var semanaDeCarga = time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)

// eventosDeCarga es SYTUE_CARGA_EVENTOS, o 20.000.
func eventosDeCarga(t *testing.T) int {
	t.Helper()
	v := os.Getenv("SYTUE_CARGA_EVENTOS")
	if v == "" {
		return 20000
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 || n%5 != 0 {
		t.Fatalf("SYTUE_CARGA_EVENTOS=%q: un múltiplo de 5", v)
	}
	return n
}

// TestCargaCalendario mide 20.000 eventos en cinco calendarios sobre el almacén de
// registros: es el punto de partida del almanaque (TestCargaAlmanaque) y lo que siguen
// abriendo las instalaciones que aún no han migrado.
func TestCargaCalendario(t *testing.T) {
	if dir, hija := cargaprueba.Hija(); hija {
		cargaprueba.Responder(t, func(r *cargaprueba.Reloj) (func(), error) { return abrirCalendarioMidiendo(dir, r) })
		return
	}
	cargaprueba.Activa(t)
	n := eventosDeCarga(t)
	carga := fmt.Sprintf("%d eventos, 5 calendarios", n)
	dir := plantillaDeEventos(t, n)
	veces := cargaprueba.Veces()
	frio := cargaprueba.EnFrio(t, dir, veces)

	// Lo demás, sobre una copia y con la app ya abierta en la semana de la carga.
	repo, cerrar := abrirCalendarioEn(t, cargaprueba.Copia(t, dir))
	defer cerrar()
	cargaprueba.Informar(t, filasDeCarga(t, carga, "motor", frio, repo, veces)...)
}

// TestCargaAlmanaque mide la misma carga en el almanaque SQLite (`local/almanaque`, el
// plan B de §5.6), como la abre hoy `local/apps/calendar`. Primero se pasa a él el
// almacén de TestCargaCalendario, que es lo que espera la persona la primera vez que
// abre Calendar (con la barra de avance), y eso también se mide, en disco y desde una
// copia nueva cada vez; después, lo mismo que en el almacén.
//
//	SYTUE_CARGA=1 go test -tags goolm -run 'CargaAlmanaque' -v -timeout 0 ./calendar/
func TestCargaAlmanaque(t *testing.T) {
	if dir, hija := cargaprueba.Hija(); hija {
		cargaprueba.Responder(t, func(r *cargaprueba.Reloj) (func(), error) { return abrirAlmanaqueMidiendo(dir, r) })
		return
	}
	cargaprueba.Activa(t)
	n := eventosDeCarga(t)
	carga := fmt.Sprintf("%d eventos, 5 calendarios (SQLite)", n)
	antes := plantillaDeEventos(t, n)
	veces := cargaprueba.Veces()

	// Cada migración sobre una copia recién hecha del almacén (copiar no se mide); la
	// anterior se borra, que cada una son unos 150 MiB.
	var dir string
	migrar := cargaprueba.Repetir(t, veces, func(int) {
		if dir != "" {
			if err := os.RemoveAll(filepath.Dir(dir)); err != nil {
				t.Fatal(err)
			}
		}
		dir = cargaprueba.Copia(t, antes)
	}, func(int) error {
		x, err := almanaque.Abrir(context.Background(), dir, sujetoCargaCalendario)
		if err != nil {
			return err
		}
		return x.Cerrar()
	})
	frio := cargaprueba.EnFrio(t, dir, veces)

	repo, err := almanaque.AbrirRepositorio(t.Context(), cargaprueba.Copia(t, dir), sujetoCargaCalendario, almanaque.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	migrada := cargaprueba.Fila{Carga: carga, Medida: "pasar el almacén al almanaque (la primera vez)", Valor: migrar.String()}
	cargaprueba.Informar(t, append([]cargaprueba.Fila{migrada}, filasDeCarga(t, carga, "almanaque", frio, repo, veces)...)...)
}

// plantillaDeEventos es la carga de n eventos en el almacén de registros, generada una
// vez (cargaprueba.Plantilla).
func plantillaDeEventos(t *testing.T, n int) string {
	t.Helper()
	return cargaprueba.Plantilla(t, fmt.Sprintf("eventos-%d", n), func(dir string) error {
		return cargaprueba.EnMemoria(dir, func(dir string) error { return generarEventos(dir, 5, n/5) })
	})
}

// filasDeCarga son las filas del informe de una carga: la apertura en frío (frio, con
// «preparar» y «primera pantalla»: preparar es abrir lo de base, que es el motor o el
// almanaque) y, con repo ya abierto en la semana de la carga, pasar a otra semana,
// guardar un evento y buscar.
func filasDeCarga(t *testing.T, carga, base string, frio []cargaprueba.Medidas, repo *calendar.Repository, veces int) []cargaprueba.Fila {
	t.Helper()
	abrir := cargaprueba.Suma(frio, "preparar", "primera pantalla")
	heap := cargaprueba.Memoria(frio, func(m cargaprueba.Medidas) uint64 { return m.HeapInuse })
	rss := cargaprueba.Memoria(frio, func(m cargaprueba.Medidas) uint64 { return m.PicoRSS })
	ctx := t.Context()
	cals, err := repo.List(ctx)
	if err != nil || len(cals) != 5 {
		t.Fatal(len(cals), err)
	}
	inst, err := semana(ctx, repo, cals, semanaDeCarga)
	if err != nil || len(inst) == 0 {
		t.Fatal(len(inst), err)
	}
	// Pasar a otra semana: una distinta cada vez, hacia atrás.
	otra := cargaprueba.Repetir(t, 4*veces, nil, func(i int) error {
		_, err := semana(ctx, repo, cals, semanaDeCarga.AddDate(0, 0, -7*(i+1)))
		return err
	})
	// Guardar: cambiar el título de un evento distinto de la semana cada vez (las series
	// no, que al guardar piden «solo este» o «todos»).
	sueltos := make([]api.Event, 0, len(inst))
	for _, i := range inst {
		if i.Event.RRule == "" {
			sueltos = append(sueltos, i.Event)
		}
	}
	if len(sueltos) == 0 {
		t.Fatal("la semana de la carga no tiene eventos sueltos")
	}
	guardar := cargaprueba.Repetir(t, 4*veces, nil, func(i int) error {
		e := sueltos[i%len(sueltos)]
		_, err := repo.UpdateEvent(ctx, e.ID, api.EventInput{
			Summary: fmt.Sprintf("%s (%d)", e.Summary, i), Description: e.Description, Location: e.Location,
			Start: e.DTStart, End: e.DTEnd, TZID: e.TZID, AllDay: e.AllDay,
		})
		return err
	})
	buscar := cargaprueba.Repetir(t, 4*veces, nil, func(i int) error {
		_, err := repo.SearchEvents(ctx, palabras[i%len(palabras)], 50)
		return err
	})
	return []cargaprueba.Fila{
		{Carga: carga, Medida: "abrir en frío (" + base + " + calendarios + su semana)", Valor: abrir.String(), Umbral: "< 2 s", Cumple: abrir.Mediana() < 2000},
		{Carga: carga, Medida: "· preparar el " + base, Valor: cargaprueba.Tiempo(frio, "preparar").String()},
		{Carga: carga, Medida: "· primera pantalla", Valor: cargaprueba.Tiempo(frio, "primera pantalla").String()},
		{Carga: carga, Medida: "memoria: montón en uso / pico RSS", Valor: cargaprueba.MiB(heap) + " / " + cargaprueba.MiB(rss)},
		{Carga: carga, Medida: "pasar a otra semana", Valor: otra.String(), Umbral: "< 100 ms", Cumple: otra.Mediana() < 100},
		{Carga: carga, Medida: "guardar un evento", Valor: guardar.String(), Umbral: "< 50 ms", Cumple: guardar.Mediana() < 50},
		{Carga: carga, Medida: "buscar", Valor: buscar.String(), Umbral: "< 100 ms", Cumple: buscar.Mediana() < 100},
	}
}

// semana son las ocurrencias de la semana que empieza en lunes en todos los
// calendarios, pedidas a la vez como las pide `calendario.App`.
func semana(ctx context.Context, repo *calendar.Repository, cals []api.Calendar, lunes time.Time) ([]api.Instance, error) {
	type par struct {
		inst []api.Instance
		err  error
	}
	pares := make(chan par, len(cals))
	for _, c := range cals {
		go func() {
			inst, err := repo.Instances(ctx, c.ID, lunes, lunes.AddDate(0, 0, 7))
			pares <- par{inst, err}
		}()
	}
	todas := make([]api.Instance, 0, len(cals))
	var primero error
	for range cals {
		p := <-pares
		if p.err != nil && primero == nil {
			primero = p.err
		}
		todas = append(todas, p.inst...)
	}
	return todas, primero
}

// abrirCalendarioMidiendo es lo que hace `local/apps/calendar` al arrancar, cronometrado:
// el almacén, el repositorio y su catálogo, y la primera pantalla.
func abrirCalendarioMidiendo(dir string, r *cargaprueba.Reloj) (func(), error) {
	ctx := context.Background()
	var (
		rec  *almacen.Recursos
		repo *calendar.Repository
	)
	err := r.Medir("preparar", func() error {
		var err error
		if rec, err = almacen.Abrir(ctx, dir, "calendar", sujetoCargaCalendario); err != nil {
			return err
		}
		if repo, err = repositorioDeCarga(rec.Config); err != nil {
			return err
		}
		return almacen.Preparar(ctx, repo)
	})
	if err != nil {
		return nil, err
	}
	return primeraPantalla(r, repo, func() { repo.Close(); rec.Cerrar() })
}

// abrirAlmanaqueMidiendo es lo que hace hoy `local/apps/calendar` al arrancar con el
// almanaque ya migrado, cronometrado: abrirlo con su repositorio y la primera pantalla.
func abrirAlmanaqueMidiendo(dir string, r *cargaprueba.Reloj) (func(), error) {
	var repo *calendar.Repository
	err := r.Medir("preparar", func() error {
		var err error
		repo, err = almanaque.AbrirRepositorio(context.Background(), dir, sujetoCargaCalendario, almanaque.Opciones{})
		return err
	})
	if err != nil {
		return nil, err
	}
	return primeraPantalla(r, repo, repo.Close)
}

// primeraPantalla cronometra la primera pantalla de Calendar sobre repo: los
// calendarios y la semana de la carga de cada uno. Si falla, cierra con cerrar.
func primeraPantalla(r *cargaprueba.Reloj, repo *calendar.Repository, cerrar func()) (func(), error) {
	ctx := context.Background()
	err := r.Medir("primera pantalla", func() error {
		cals, err := repo.List(ctx)
		if err != nil {
			return err
		}
		if len(cals) == 0 {
			return fmt.Errorf("sin calendarios")
		}
		_, err = semana(ctx, repo, cals, semanaDeCarga)
		return err
	})
	if err != nil {
		cerrar()
		return nil, err
	}
	return cerrar, nil
}

// repositorioDeCarga es el repositorio como lo monta `local/apps/calendar`
// (nuevoRepositorio), con sus tres opciones.
func repositorioDeCarga(cfg calendar.Config) (*calendar.Repository, error) {
	repo, err := calendar.New(cfg)
	if err != nil {
		return nil, err
	}
	repo.ConservarRespuestas = true
	repo.ConservarForma = true
	repo.SerieALasExcepciones = true
	return repo, nil
}

func abrirCalendarioEn(t *testing.T, dir string) (*calendar.Repository, func()) {
	t.Helper()
	rec, err := almacen.Abrir(context.Background(), dir, "calendar", sujetoCargaCalendario)
	if err != nil {
		t.Fatal(err)
	}
	repo, err := repositorioDeCarga(rec.Config)
	if err != nil {
		rec.Cerrar()
		t.Fatal(err)
	}
	if err := almacen.Preparar(t.Context(), repo); err != nil {
		repo.Close()
		rec.Cerrar()
		t.Fatal("preparar:", err)
	}
	return repo, func() { repo.Close(); rec.Cerrar() }
}

// generarEventos escribe calendarios × porCalendario eventos con el repositorio, como
// los escribiría la pantalla: repartidos en días laborables de 2017 a 2026, de 8 a 19 h.
func generarEventos(dir string, calendarios, porCalendario int) error {
	ctx := context.Background()
	rec, err := almacen.Abrir(ctx, dir, "calendar", sujetoCargaCalendario)
	if err != nil {
		return err
	}
	defer rec.Cerrar()
	repo, err := repositorioDeCarga(rec.Config)
	if err != nil {
		return err
	}
	defer repo.Close()
	if err := almacen.Preparar(ctx, repo); err != nil {
		return err
	}
	r := rand.New(rand.NewPCG(2026, 12)) //nolint:gosec // G404: datos de prueba repetibles
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		return err
	}
	inicio := time.Date(2017, 1, 2, 0, 0, 0, 0, madrid)
	dias := int(time.Date(2026, 12, 31, 0, 0, 0, 0, madrid).Sub(inicio).Hours() / 24)
	for c := range calendarios {
		cal, err := repo.CreateCalendar(ctx, api.CalendarInput{
			Name: fmt.Sprintf("agenda-%d", c+1), DisplayName: agendas[c%len(agendas)], Timezone: "Europe/Madrid",
		})
		if err != nil {
			return err
		}
		for i := range porCalendario {
			if _, err := repo.CreateEvent(ctx, cal.ID, eventoRealista(r, inicio, dias, madrid, i)); err != nil {
				return fmt.Errorf("evento %d del calendario %d: %w", i, c, err)
			}
		}
	}
	return nil
}

var (
	agendas  = []string{"Trabajo", "Personal", "Familia", "Deporte", "Clientes"}
	titulos  = []string{"Reunión de equipo", "Llamada con la gestoría", "Revisión del presupuesto", "Dentista", "Comida con Marta", "Entrega del proyecto", "Clase de inglés", "Partido de pádel", "Visita al cliente", "Tutoría"}
	lugares  = []string{"", "", "Sala 2", "Oficina", "Calle Mayor 12", "Videollamada"}
	notas    = []string{"", "", "Llevar las cifras del trimestre.", "Pedir la factura rectificada.", "Confirmar la hora el día antes."}
	palabras = []string{"presupuesto", "dentista", "cliente", "inglés", "marta"}
)

// eventoRealista es un evento como los de una agenda de trabajo: un día laborable entre
// inicio e inicio+dias, de media hora a dos horas entre las 8 y las 19 h; uno de cada
// veinte, una serie semanal de treinta semanas, y uno de cada cuatro con recordatorio.
func eventoRealista(r *rand.Rand, inicio time.Time, dias int, zona *time.Location, i int) api.EventInput {
	dia := inicio.AddDate(0, 0, r.IntN(dias))
	for dia.Weekday() == time.Saturday || dia.Weekday() == time.Sunday {
		dia = dia.AddDate(0, 0, 1)
	}
	empieza := time.Date(dia.Year(), dia.Month(), dia.Day(), 8+r.IntN(11), 30*r.IntN(2), 0, 0, zona)
	in := api.EventInput{
		Summary:     titulos[r.IntN(len(titulos))],
		Description: notas[r.IntN(len(notas))],
		Location:    lugares[r.IntN(len(lugares))],
		Start:       empieza,
		End:         empieza.Add(time.Duration(30*(1+r.IntN(4))) * time.Minute),
		TZID:        "Europe/Madrid",
	}
	if i%20 == 0 {
		in.RRule = "FREQ=WEEKLY;COUNT=30"
	}
	if r.IntN(4) == 0 {
		in.Reminders = &[]int{10}
	}
	return in
}
