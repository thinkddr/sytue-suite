// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/bases"
	"git.sytue.eu/sytue/one/apps/nucleo/bases/dominio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen/cargaprueba"
	"git.sytue.eu/sytue/one/apps/nucleo/local/tablas"
)

// # Prueba de carga del almacén: Bases (PLAN-EDICION-LOCAL §5.6, R-MEDIR)
//
// Una base de pedidos de unos años: 20.000 registros en tablas de 10.000 (lo más que
// entra en un CSV), importadas como las importaría la persona (ImportCSV) con el
// repositorio de la edición conectada como lo abre `local/apps/bases` (su actividad y
// soltar adjuntos) sobre el puerto real en disco. Se mide la apertura en frío en un
// proceso nuevo (preparar el motor y la primera pantalla: las bases, sus tablas y la
// primera página de la primera, como `apps/bases`), su memoria, la página siguiente, una
// vista con filtro y orden, buscar, escribir una celda y dar de alta un registro. Los
// umbrales son los de las cargas parecidas de §5.6 (abrir como Contacts, escribir como
// Notepads, la página como la de Photos):
//
//	SYTUE_CARGA=1 go test -tags goolm -run 'CargaBases' -v -timeout 0 ./bases/
//
// Desde el 2026-12-06 Sytue Office guarda las bases en SQLite (`local/tablas`, el plan B
// de §5.6), que se mide con la misma carga (TestCargaTablas); el almacén de registros
// de TestCargaBases es lo que tienen las bases de antes y de lo que parte la migración.
//
// SYTUE_CARGA_REGISTROS cambia el número de registros (múltiplo de 1.000).

const sujetoCargaBases = "instalacion-carga"

// registrosDeCarga es SYTUE_CARGA_REGISTROS, o 20.000.
func registrosDeCarga(t *testing.T) int {
	t.Helper()
	v := os.Getenv("SYTUE_CARGA_REGISTROS")
	if v == "" {
		return 20000
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 || n%1000 != 0 {
		t.Fatalf("SYTUE_CARGA_REGISTROS=%q: un múltiplo de 1.000", v)
	}
	return n
}

// TestCargaBases mide 20.000 registros en una base.
func TestCargaBases(t *testing.T) {
	if dir, hija := cargaprueba.Hija(); hija {
		cargaprueba.Responder(t, func(r *cargaprueba.Reloj) (func(), error) { return abrirBasesMidiendo(dir, r) })
		return
	}
	cargaprueba.Activa(t)
	n := registrosDeCarga(t)
	carga := fmt.Sprintf("%d registros, %d tablas", n, tablasDeCarga(n))
	dir := plantillaDeRegistros(t, n)
	veces := cargaprueba.Veces()
	frio := cargaprueba.EnFrio(t, dir, veces)
	// Lo demás, sobre una copia.
	b, cerrar := abrirBasesEn(t, cargaprueba.Copia(t, dir))
	defer cerrar()
	cargaprueba.Informar(t, filasDeCargaBases(t, carga, "el motor", frio, b, veces)...)
}

// TestCargaTablas mide la misma carga en la base SQLite de Sytue Office (`local/tablas`,
// el plan B de §5.6). Antes de abrirla hay que pasar a ella el almacén de
// TestCargaBases, que es lo que espera la persona la primera vez que abre Bases (con la
// barra de avance), y eso también se mide, en disco y desde una copia nueva cada vez;
// después, lo mismo que en el almacén.
//
//	SYTUE_CARGA=1 go test -tags goolm -run 'CargaTablas' -v -timeout 0 ./bases/
//
// VISTO EN ROJO (2026-12-06): con la lectura de la base SQLite sin los registros (Vivas
// sin la clase record), la apertura en frío falló («la primera página tiene 0
// registros»).
func TestCargaTablas(t *testing.T) {
	if dir, hija := cargaprueba.Hija(); hija {
		cargaprueba.Responder(t, func(r *cargaprueba.Reloj) (func(), error) { return abrirTablasMidiendo(dir, r) })
		return
	}
	cargaprueba.Activa(t)
	n := registrosDeCarga(t)
	carga := fmt.Sprintf("%d registros, %d tablas (SQLite)", n, tablasDeCarga(n))
	antes := plantillaDeRegistros(t, n)
	veces := cargaprueba.Veces()

	// Cada migración sobre una copia recién hecha del almacén (copiar no se mide); la
	// anterior se borra, que cada una son cientos de MiB.
	var dir string
	migrar := cargaprueba.Repetir(t, veces, func(int) {
		if dir != "" {
			if err := os.RemoveAll(filepath.Dir(dir)); err != nil {
				t.Fatal(err)
			}
		}
		dir = cargaprueba.Copia(t, antes)
	}, func(int) error {
		x, err := tablas.Abrir(context.Background(), dir, sujetoCargaBases)
		if err != nil {
			return err
		}
		x.Close()
		return nil
	})
	frio := cargaprueba.EnFrio(t, dir, veces)
	b, cerrar := abrirTablasEn(t, cargaprueba.Copia(t, dir))
	defer cerrar()
	migrada := cargaprueba.Fila{Carga: carga, Medida: "pasar el almacén a la base SQLite (la primera vez)", Valor: migrar.String()}
	cargaprueba.Informar(t, append([]cargaprueba.Fila{migrada}, filasDeCargaBases(t, carga, "la base SQLite", frio, b, veces)...)...)
}

// tablasDeCarga es en cuántas tablas van n registros: las de un CSV como mucho cada una.
func tablasDeCarga(n int) int { return (n + dominio.MaxFilasCSV - 1) / dominio.MaxFilasCSV }

// plantillaDeRegistros es la carga de n registros en el almacén de registros, generada
// una vez (cargaprueba.Plantilla).
func plantillaDeRegistros(t *testing.T, n int) string {
	t.Helper()
	return cargaprueba.Plantilla(t, fmt.Sprintf("registros-%d", n), func(dir string) error {
		return cargaprueba.EnMemoria(dir, func(dir string) error { return generarRegistros(dir, n) })
	})
}

// filasDeCargaBases son las filas del informe de una carga: la apertura en frío (frio,
// con «preparar» y «primera pantalla»: preparar es abrir lo de base, que es el motor o
// la base SQLite) y, con b ya abierto en la primera tabla, la página siguiente, una vista
// con filtro y orden, buscar, escribir una celda y dar de alta un registro.
func filasDeCargaBases(t *testing.T, carga, base string, frio []cargaprueba.Medidas, b *api.Bases, veces int) []cargaprueba.Fila {
	t.Helper()
	abrir := cargaprueba.Suma(frio, "preparar", "primera pantalla")
	heap := cargaprueba.Memoria(frio, func(m cargaprueba.Medidas) uint64 { return m.HeapInuse })
	rss := cargaprueba.Memoria(frio, func(m cargaprueba.Medidas) uint64 { return m.PicoRSS })
	ctx := t.Context()
	tabla, pagina := primeraPantalla(t, b)
	campo := func(nombre string) string {
		for _, f := range pagina.Fields {
			if f.Name == nombre {
				return f.ID
			}
		}
		t.Fatalf("la tabla no tiene el campo %q", nombre)
		return ""
	}
	// La página siguiente: la segunda, la tercera… con el cursor de la anterior.
	cursor := pagina.NextCursor
	siguiente := cargaprueba.Repetir(t, 4*veces, nil, func(int) error {
		p, err := b.ListRecordsCon(ctx, tabla.ID, "", cursor, 100, api.BasesLectura{})
		if err == nil && len(p.Records) != 100 {
			err = fmt.Errorf("la página tiene %d registros", len(p.Records))
		}
		cursor = p.NextCursor
		return err
	})
	vista, err := b.CreateView(ctx, tabla.ID, "Grandes", "grid", api.BasesViewConfig{
		Filters: []api.BasesFilter{{Field: campo("Importe"), Op: "gt", Value: 500}},
		Sort:    []api.BasesSort{{Field: campo("Fecha"), Dir: "desc"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	conVista := cargaprueba.Repetir(t, 4*veces, nil, func(int) error {
		p, err := b.ListRecordsCon(ctx, tabla.ID, vista.ID, "", 100, api.BasesLectura{})
		if err == nil && len(p.Records) == 0 {
			err = fmt.Errorf("la vista no da nada")
		}
		return err
	})
	buscar := cargaprueba.Repetir(t, 4*veces, nil, func(i int) error {
		_, err := b.ListRecordsCon(ctx, tabla.ID, "", "", 100, api.BasesLectura{Q: clientes[i%len(clientes)]})
		return err
	})
	// Escribir una celda: las notas de un registro distinto de la página cada vez.
	notas := campo("Notas")
	escribir := cargaprueba.Repetir(t, 4*veces, nil, func(i int) error {
		r := pagina.Records[i%len(pagina.Records)]
		_, err := b.WriteCell(ctx, r.ID, notas, api.BasesCell{Value: fmt.Sprintf("Revisado (%d)", i)}, fmt.Sprintf("carga-%d", i))
		return err
	})
	alta := cargaprueba.Repetir(t, 4*veces, nil, func(i int) error {
		_, err := b.CreateRecord(ctx, tabla.ID, map[string]any{campo("Cliente"): clientes[i%len(clientes)], campo("Importe"): 100 + i}, nil)
		return err
	})
	return []cargaprueba.Fila{
		{Carga: carga, Medida: "abrir en frío (" + base + " + bases + tablas + primera página)", Valor: abrir.String(), Umbral: "< 2 s", Cumple: abrir.Mediana() < 2000},
		{Carga: carga, Medida: "· preparar " + base, Valor: cargaprueba.Tiempo(frio, "preparar").String()},
		{Carga: carga, Medida: "· primera pantalla", Valor: cargaprueba.Tiempo(frio, "primera pantalla").String()},
		{Carga: carga, Medida: "memoria: montón en uso / pico RSS", Valor: cargaprueba.MiB(heap) + " / " + cargaprueba.MiB(rss)},
		{Carga: carga, Medida: "página siguiente", Valor: siguiente.String(), Umbral: "< 100 ms", Cumple: siguiente.Mediana() < 100},
		{Carga: carga, Medida: "vista con filtro y orden", Valor: conVista.String(), Umbral: "< 100 ms", Cumple: conVista.Mediana() < 100},
		{Carga: carga, Medida: "buscar", Valor: buscar.String(), Umbral: "< 100 ms", Cumple: buscar.Mediana() < 100},
		{Carga: carga, Medida: "escribir una celda", Valor: escribir.String(), Umbral: "< 50 ms", Cumple: escribir.Mediana() < 50},
		{Carga: carga, Medida: "dar de alta un registro", Valor: alta.String(), Umbral: "< 50 ms", Cumple: alta.Mediana() < 50},
	}
}

// primeraPantalla es lo que pide `apps/bases` al abrir: las bases, las tablas de la
// primera y la primera página de su primera tabla.
func primeraPantalla(tb testing.TB, b *api.Bases) (api.BasesTable, api.BasesRecordPage) {
	tb.Helper()
	tabla, pagina, err := pedirPrimeraPantalla(context.Background(), b)
	if err != nil {
		tb.Fatal(err)
	}
	return tabla, pagina
}

func pedirPrimeraPantalla(ctx context.Context, b *api.Bases) (api.BasesTable, api.BasesRecordPage, error) {
	lista, err := b.ListBases(ctx)
	if err != nil {
		return api.BasesTable{}, api.BasesRecordPage{}, err
	}
	if len(lista) == 0 {
		return api.BasesTable{}, api.BasesRecordPage{}, fmt.Errorf("sin bases")
	}
	ts, err := b.ListTables(ctx, lista[0].ID)
	if err != nil {
		return api.BasesTable{}, api.BasesRecordPage{}, err
	}
	if len(ts) == 0 {
		return api.BasesTable{}, api.BasesRecordPage{}, fmt.Errorf("sin tablas")
	}
	pagina, err := b.ListRecordsCon(ctx, ts[0].ID, "", "", 100, api.BasesLectura{})
	if err == nil && len(pagina.Records) != 100 {
		err = fmt.Errorf("la primera página tiene %d registros", len(pagina.Records))
	}
	return ts[0], pagina, err
}

// repositorioDeCargaBases es el repositorio como lo monta `local/apps/bases` (abrirBases):
// la actividad en claro junto al almacén y soltar adjuntos.
func repositorioDeCargaBases(dir string, rec *almacen.Recursos) (*bases.Repository, error) {
	repo, err := bases.New(rec.Config)
	if err != nil {
		return nil, err
	}
	repo.Actividad = bases.NuevaActividad(filepath.Join(dir, bases.FicheroActividad))
	repo.SoltarAdjuntos = true
	return repo, nil
}

// abrirBasesMidiendo es lo que hace `local/apps/bases` al arrancar, cronometrado: el
// almacén, el repositorio y su catálogo, y la primera pantalla.
func abrirBasesMidiendo(dir string, r *cargaprueba.Reloj) (func(), error) {
	ctx := context.Background()
	var (
		rec     *almacen.Recursos
		repo    *bases.Repository
		fachada *api.Bases
	)
	err := r.Medir("preparar", func() error {
		var err error
		if rec, err = almacen.Abrir(ctx, dir, "bases", sujetoCargaBases); err != nil {
			return err
		}
		if repo, err = repositorioDeCargaBases(dir, rec); err != nil {
			return err
		}
		if err := almacen.Preparar(ctx, repo); err != nil {
			return err
		}
		fachada, err = api.NewBases("https://sin-red.invalid", nil, nil).WithPrivateData(repo)
		return err
	})
	if err != nil {
		return nil, err
	}
	cerrar := func() { repo.Close(); rec.Cerrar() }
	err = r.Medir("primera pantalla", func() error {
		_, _, err := pedirPrimeraPantalla(ctx, fachada)
		return err
	})
	if err != nil {
		cerrar()
		return nil, err
	}
	return cerrar, nil
}

// abrirTablasMidiendo es lo que hace hoy `local/apps/bases` al arrancar con las bases ya
// en SQLite, cronometrado: abrir la base con su repositorio y la primera pantalla.
func abrirTablasMidiendo(dir string, r *cargaprueba.Reloj) (func(), error) {
	ctx := context.Background()
	var (
		repo    *bases.Repository
		fachada *api.Bases
	)
	err := r.Medir("preparar", func() error {
		var err error
		if repo, err = repositorioDeCargaTablas(ctx, dir); err != nil {
			return err
		}
		fachada, err = api.NewBases("https://sin-red.invalid", nil, nil).WithPrivateData(repo)
		return err
	})
	if err != nil {
		return nil, err
	}
	err = r.Medir("primera pantalla", func() error {
		_, _, err := pedirPrimeraPantalla(ctx, fachada)
		return err
	})
	if err != nil {
		repo.Close()
		return nil, err
	}
	return repo.Close, nil
}

// repositorioDeCargaTablas es el repositorio sobre la base SQLite de dir como lo monta
// `local/apps/bases` (abrirBases): la actividad en claro junto a la base y soltar
// adjuntos.
func repositorioDeCargaTablas(ctx context.Context, dir string) (*bases.Repository, error) {
	repo, err := tablas.AbrirRepositorio(ctx, dir, sujetoCargaBases, tablas.Opciones{})
	if err != nil {
		return nil, err
	}
	repo.Actividad = bases.NuevaActividad(filepath.Join(dir, bases.FicheroActividad))
	repo.SoltarAdjuntos = true
	return repo, nil
}

func abrirTablasEn(t *testing.T, dir string) (*api.Bases, func()) {
	t.Helper()
	repo, err := repositorioDeCargaTablas(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	fachada, err := api.NewBases("https://sin-red.invalid", nil, nil).WithPrivateData(repo)
	if err != nil {
		repo.Close()
		t.Fatal(err)
	}
	return fachada, repo.Close
}

func abrirBasesEn(t *testing.T, dir string) (*api.Bases, func()) {
	t.Helper()
	rec, err := almacen.Abrir(context.Background(), dir, "bases", sujetoCargaBases)
	if err != nil {
		t.Fatal(err)
	}
	repo, err := repositorioDeCargaBases(dir, rec)
	if err != nil {
		rec.Cerrar()
		t.Fatal(err)
	}
	if err := almacen.Preparar(t.Context(), repo); err != nil {
		repo.Close()
		rec.Cerrar()
		t.Fatal("preparar:", err)
	}
	fachada, err := api.NewBases("https://sin-red.invalid", nil, nil).WithPrivateData(repo)
	if err != nil {
		t.Fatal(err)
	}
	return fachada, func() { repo.Close(); rec.Cerrar() }
}

// generarRegistros importa n registros en tablas de hasta 10.000, un CSV por tabla, como
// la persona que trae sus pedidos de una hoja de cálculo.
func generarRegistros(dir string, n int) error {
	ctx := context.Background()
	rec, err := almacen.Abrir(ctx, dir, "bases", sujetoCargaBases)
	if err != nil {
		return err
	}
	defer rec.Cerrar()
	repo, err := repositorioDeCargaBases(dir, rec)
	if err != nil {
		return err
	}
	defer repo.Close()
	if err := almacen.Preparar(ctx, repo); err != nil {
		return err
	}
	base, err := repo.CreateBase(ctx, "Ventas")
	if err != nil {
		return err
	}
	r := rand.New(rand.NewPCG(2026, 12)) //nolint:gosec // G404: datos de prueba repetibles
	for t := 0; n > 0; t++ {
		filas := min(n, dominio.MaxFilasCSV)
		n -= filas
		if _, err := repo.ImportCSV(ctx, base.ID, fmt.Sprintf("Pedidos %d", 2026-t), pedidosCSV(r, filas, 2026-t)); err != nil {
			return fmt.Errorf("tabla %d: %w", t, err)
		}
	}
	return nil
}

var (
	clientes  = []string{"Ferretería Ruiz", "Panadería Sol", "Talleres Vega", "Librería Mar", "Clínica Norte", "Bar Central", "Estudio Lago", "Viveros Pino"}
	productos = []string{"Tornillería", "Pintura", "Herramienta", "Papel", "Mantenimiento", "Transporte", "Instalación", "Revisión"}
	estados   = []string{"Pendiente", "Enviado", "Entregado", "Facturado", "Cobrado"}
)

// pedidosCSV es un CSV de filas pedidos de un año: cliente, producto, importe, fecha,
// estado y unas notas que casi siempre están vacías.
func pedidosCSV(r *rand.Rand, filas, anio int) []byte {
	var b strings.Builder
	b.WriteString("Cliente,Producto,Importe,Fecha,Estado,Notas\n")
	inicio := time.Date(anio, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range filas {
		nota := ""
		if r.IntN(10) == 0 {
			nota = "Llamar antes de entregar"
		}
		fmt.Fprintf(&b, "%s,%s,%d.%02d,%s,%s,%s\n",
			clientes[r.IntN(len(clientes))], productos[r.IntN(len(productos))], 10+r.IntN(990), r.IntN(100),
			inicio.AddDate(0, 0, i*365/filas).Format("2006-01-02"), estados[r.IntN(len(estados))], nota)
	}
	return []byte(b.String())
}
