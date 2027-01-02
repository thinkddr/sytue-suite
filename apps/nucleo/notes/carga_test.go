// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen/cargaprueba"
	"git.sytue.eu/sytue/one/apps/nucleo/local/cuadernos"
	"git.sytue.eu/sytue/one/apps/nucleo/notes"
)

// # Prueba de carga del almacén: Notepads (PLAN-EDICION-LOCAL §5.6, R-MEDIR)
//
// 5.000 notas en 50 cuadernos, escritas con el repositorio de la edición conectada
// (NewLocal) sobre el puerto real en disco, y medidas en los dos sitios donde las abre
// `local/apps/notes`:
//
//   - «motor»: el almacén de registros, de donde migra Notepads y lo que siguen abriendo
//     las instalaciones que aún no lo han hecho.
//   - «sqlite»: los cuadernos SQLite (`local/cuadernos`, plan B de §5.6), lo de hoy. Se
//     mide también pasar a ellos el almacén, que es lo que espera la persona la primera
//     vez que abre Notepads (con la barra de avance).
//
// En los dos: apertura en frío en un proceso nuevo (preparar y la primera pantalla: los
// cuadernos y las notas del primero), su memoria, guardar una nota, abrir otro cuaderno y
// buscar. Las cifras están en SYTUE-OFFICE.md («Notepads sobre SQLite» y «Pendiente →
// Compactar el almacén»):
//
//	SYTUE_CARGA=1 go test -tags goolm -run 'CargaNotas' -v -timeout 0 ./notes/

const sujetoCarga = "instalacion-carga"

// palabrasDeNotas son lo que se busca: palabras de las notas de la carga (frases).
var palabrasDeNotas = []string{"fontanero", "presupuesto", "harina", "capítulo", "estación", "tutoría", "plantilla", "dentista"}

// TestCargaNotas mide 5.000 notas en 50 cuadernos, en el motor y en SQLite.
func TestCargaNotas(t *testing.T) {
	if _, hija := cargaprueba.Hija(); hija {
		// El proceso de una apertura en frío: solo corre la subprueba que lo pidió.
		t.Run("motor", func(t *testing.T) { responderEnFrio(t, abrirNotasMidiendo) })
		t.Run("sqlite", func(t *testing.T) { responderEnFrio(t, abrirCuadernosMidiendo) })
		return
	}
	cargaprueba.Activa(t)
	dir := plantillaNotas(t)
	t.Run("motor", func(t *testing.T) { cargaDelMotor(t, dir) })
	t.Run("sqlite", func(t *testing.T) { cargaDeLosCuadernos(t, dir) })
}

// responderEnFrio es la parte del proceso hijo de cargaprueba.EnFrio: abrir la carga
// de su carpeta con abrir y contestar lo medido.
func responderEnFrio(t *testing.T, abrir func(dir string, r *cargaprueba.Reloj) (func(), error)) {
	dir, _ := cargaprueba.Hija()
	cargaprueba.Responder(t, func(r *cargaprueba.Reloj) (func(), error) { return abrir(dir, r) })
}

// cargaDelMotor mide la carga dir en el almacén de registros.
func cargaDelMotor(t *testing.T, dir string) {
	const carga = "5.000 notas, 50 cuadernos"
	veces := cargaprueba.Veces()
	frio := cargaprueba.EnFrio(t, dir, veces)

	// Lo demás, sobre una copia y con la app ya abierta en un cuaderno.
	copia := cargaprueba.Copia(t, dir)
	repo, cerrar := abrirNotasEn(t, copia)
	defer cerrar()
	filas := filasDeNotas(t, carga, "motor", frio, repo, veces)
	// Guardar una nota sincroniza seis escrituras: cuatro del diario de mutaciones del
	// motor y dos del diario del almacén (contadas con strace el 2026-12-05).
	cargaprueba.Informar(t, append(filas,
		cargaprueba.Fila{Carga: carga, Medida: "· sincronizar una escritura en el disco (guardar hace seis)", Valor: sincronizarUna(t, copia, veces).String()},
	)...)
}

// sincronizarUna es lo que es del disco al guardar: lo que tarda en sincronizarse una
// escritura en el mismo disco que la carga dir.
func sincronizarUna(t *testing.T, dir string, veces int) cargaprueba.Serie {
	t.Helper()
	sinc, err := os.CreateTemp(filepath.Dir(dir), "sincronizar-")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sinc.Close() }()
	return cargaprueba.Repetir(t, 4*veces, nil, func(int) error {
		if _, err := sinc.Write(make([]byte, 512)); err != nil {
			return err
		}
		return sinc.Sync()
	})
}

// cargaDeLosCuadernos mide la carga dir en los cuadernos SQLite: primero pasarla a
// ellos, en disco y desde una copia nueva del almacén cada vez (copiar no se mide), y
// después lo mismo que en el motor.
func cargaDeLosCuadernos(t *testing.T, antes string) {
	const carga = "5.000 notas, 50 cuadernos (SQLite)"
	veces := cargaprueba.Veces()
	var dir string
	migrar := cargaprueba.Repetir(t, veces, func(int) {
		if dir != "" {
			if err := os.RemoveAll(filepath.Dir(dir)); err != nil {
				t.Fatal(err)
			}
		}
		dir = cargaprueba.Copia(t, antes)
	}, func(int) error {
		x, err := cuadernos.Abrir(context.Background(), dir, sujetoCarga)
		if err != nil {
			return err
		}
		return x.Cerrar()
	})
	frio := cargaprueba.EnFrio(t, dir, veces)

	copia := cargaprueba.Copia(t, dir)
	repo, err := cuadernos.AbrirRepositorio(t.Context(), copia, sujetoCarga, cuadernos.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	migrada := cargaprueba.Fila{Carga: carga, Medida: "pasar el almacén a los cuadernos (la primera vez)", Valor: migrar.String()}
	filas := append([]cargaprueba.Fila{migrada}, filasDeNotas(t, carga, "base", frio, repo, veces)...)
	// Guardar una nota sincroniza una escritura, la del diario WAL (contadas con strace el
	// 2026-12-06: cincuenta guardados, cincuenta más); vaciarlo después, una vez para
	// varias, no se espera.
	cargaprueba.Informar(t, append(filas,
		cargaprueba.Fila{Carga: carga, Medida: "· sincronizar una escritura en el disco (guardar hace una)", Valor: sincronizarUna(t, copia, veces).String()},
	)...)
}

// filasDeNotas son las filas del informe de una carga: la apertura en frío (frio, con
// «preparar» y «primera pantalla»: preparar es abrir lo de base, el motor o la base
// SQLite) y, con repo ya abierto en el primer cuaderno, buscar la primera vez, guardar
// una nota distinta cada vez, abrir otro cuaderno y buscar.
func filasDeNotas(t *testing.T, carga, base string, frio []cargaprueba.Medidas, repo *notes.Repository, veces int) []cargaprueba.Fila {
	t.Helper()
	abrir := cargaprueba.Suma(frio, "preparar", "primera pantalla")
	heap := cargaprueba.Memoria(frio, func(m cargaprueba.Medidas) uint64 { return m.HeapInuse })
	rss := cargaprueba.Memoria(frio, func(m cargaprueba.Medidas) uint64 { return m.PicoRSS })
	ctx := t.Context()
	libros, err := repo.ListNotebooks(ctx)
	if err != nil || len(libros) != 50 {
		t.Fatal(len(libros), err)
	}
	lista, err := repo.ListNotes(ctx, libros[0].ID)
	if err != nil || len(lista) != 100 {
		t.Fatal(len(lista), err)
	}
	// Buscar la primera vez con la app abierta: en los cuadernos es la que saca lo
	// buscable de cada nota (paraBuscar); las siguientes ya lo tienen.
	buscar := func(i int) error {
		hits, err := repo.Search(ctx, palabrasDeNotas[i%len(palabrasDeNotas)], 50, false)
		if err == nil && len(hits) == 0 {
			err = fmt.Errorf("«%s» no encuentra nada", palabrasDeNotas[i%len(palabrasDeNotas)])
		}
		return err
	}
	primera := cargaprueba.Repetir(t, 1, nil, buscar)
	guardar := cargaprueba.Repetir(t, 4*veces, nil, func(i int) error {
		n := lista[i%len(lista)]
		_, err := repo.UpdateNote(ctx, n.ID, n.NotebookID, api.NoteInput{Kind: n.Kind, Title: n.Title, Content: n.Content + fmt.Sprintf("<p>Cambio %d.</p>", i)})
		return err
	})
	listar := cargaprueba.Repetir(t, 4*veces, nil, func(i int) error {
		_, err := repo.ListNotes(ctx, libros[i%len(libros)].ID)
		return err
	})
	// Y después de guardar, que cambia las notas guardadas.
	buscadas := cargaprueba.Repetir(t, 4*veces, nil, buscar)
	preparar := "· preparar el motor"
	if base != "motor" {
		preparar = "· abrir la " + base
	}
	return []cargaprueba.Fila{
		{Carga: carga, Medida: "abrir en frío (" + base + " + primera pantalla)", Valor: abrir.String(), Umbral: "< 1,5 s", Cumple: abrir.Mediana() < 1500},
		{Carga: carga, Medida: preparar, Valor: cargaprueba.Tiempo(frio, "preparar").String()},
		{Carga: carga, Medida: "· primera pantalla", Valor: cargaprueba.Tiempo(frio, "primera pantalla").String()},
		{Carga: carga, Medida: "memoria: montón en uso / pico RSS", Valor: cargaprueba.MiB(heap) + " / " + cargaprueba.MiB(rss)},
		{Carga: carga, Medida: "guardar una nota", Valor: guardar.String(), Umbral: "< 50 ms", Cumple: guardar.Mediana() < 50},
		{Carga: carga, Medida: "abrir otro cuaderno (listar sus notas)", Valor: listar.String()},
		{Carga: carga, Medida: "buscar", Valor: buscadas.String(), Umbral: "< 100 ms", Cumple: buscadas.Mediana() < 100},
		{Carga: carga, Medida: "· la primera vez con la app abierta", Valor: primera.String()},
	}
}

// plantillaNotas es la carga de 5.000 notas en 50 cuadernos.
func plantillaNotas(t *testing.T) string {
	t.Helper()
	return cargaprueba.Plantilla(t, "notas-5000", func(dir string) error {
		return cargaprueba.EnMemoria(dir, func(dir string) error { return generarNotas(dir, 50, 100) })
	})
}

// abrirNotasMidiendo es lo que hace `local/apps/notes` al arrancar, cronometrado: el
// almacén, el repositorio y su catálogo, y la primera pantalla.
func abrirNotasMidiendo(dir string, r *cargaprueba.Reloj) (func(), error) {
	ctx := context.Background()
	var (
		rec  *almacen.Recursos
		repo *notes.Repository
	)
	err := r.Medir("preparar", func() error {
		var err error
		if rec, err = almacen.Abrir(ctx, dir, "notes", sujetoCarga); err != nil {
			return err
		}
		if repo, err = notes.NewLocal(rec.Config); err != nil {
			return err
		}
		return almacen.Preparar(ctx, repo)
	})
	if err != nil {
		return nil, err
	}
	cerrar := func() { repo.Close(); rec.Cerrar() }
	err = r.Medir("primera pantalla", func() error { return primeraPantalla(ctx, repo) })
	if err != nil {
		cerrar()
		return nil, err
	}
	return cerrar, nil
}

// abrirCuadernosMidiendo es lo que hace hoy `local/apps/notes` al arrancar, con la base ya
// migrada, cronometrado: abrir los cuadernos y su repositorio, y la primera pantalla.
func abrirCuadernosMidiendo(dir string, r *cargaprueba.Reloj) (func(), error) {
	ctx := context.Background()
	var repo *notes.Repository
	err := r.Medir("preparar", func() error {
		var err error
		repo, err = cuadernos.AbrirRepositorio(ctx, dir, sujetoCarga, cuadernos.Opciones{})
		return err
	})
	if err != nil {
		return nil, err
	}
	if err := r.Medir("primera pantalla", func() error { return primeraPantalla(ctx, repo) }); err != nil {
		repo.Close()
		return nil, err
	}
	return repo.Close, nil
}

// primeraPantalla es lo que pide la pantalla de Notepads al abrirse: los cuadernos y las
// notas del primero.
func primeraPantalla(ctx context.Context, repo *notes.Repository) error {
	libros, err := repo.ListNotebooks(ctx)
	if err != nil {
		return err
	}
	if len(libros) == 0 {
		return fmt.Errorf("sin cuadernos")
	}
	_, err = repo.ListNotes(ctx, libros[0].ID)
	return err
}

func abrirNotasEn(t *testing.T, dir string) (*notes.Repository, func()) {
	t.Helper()
	rec, err := almacen.Abrir(context.Background(), dir, "notes", sujetoCarga)
	if err != nil {
		t.Fatal(err)
	}
	repo, err := notes.NewLocal(rec.Config)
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

// generarNotas escribe libros × porCuaderno notas con el repositorio, como las
// escribiría la pantalla.
func generarNotas(dir string, libros, porCuaderno int) error {
	ctx := context.Background()
	rec, err := almacen.Abrir(ctx, dir, "notes", sujetoCarga)
	if err != nil {
		return err
	}
	defer rec.Cerrar()
	repo, err := notes.NewLocal(rec.Config)
	if err != nil {
		return err
	}
	defer repo.Close()
	if err := almacen.Preparar(ctx, repo); err != nil {
		return err
	}
	r := rand.New(rand.NewPCG(2026, 5)) //nolint:gosec // G404: datos de prueba repetibles
	for c := range libros {
		pos := c
		nb, err := repo.CreateNotebook(ctx, api.NotebookInput{Title: fmt.Sprintf("%s %d", temas[c%len(temas)], c+1), Position: &pos})
		if err != nil {
			return err
		}
		for i := range porCuaderno {
			if _, err := repo.CreateNote(ctx, nb.ID, notaRealista(r, i)); err != nil {
				return fmt.Errorf("nota %d del cuaderno %d: %w", i, c, err)
			}
		}
	}
	return nil
}

var (
	temas    = []string{"Casa", "Trabajo", "Viajes", "Recetas", "Lecturas", "Proyecto", "Clase", "Ideas", "Salud", "Compras"}
	frases   = []string{"Llamar al fontanero antes del jueves para lo del baño.", "Revisar el presupuesto con la gestoría y pedir la factura rectificada.", "La reunión se mueve al martes a las diez; llevar las cifras del trimestre.", "Comprar harina de fuerza, levadura fresca y aceite de oliva virgen extra.", "El capítulo tres explica bien la diferencia entre índice y catálogo.", "Reservar el hotel cerca de la estación; el tren sale a las 7:42.", "Apuntar las dudas para la tutoría: ejercicios 4, 7 y 12.", "Idea: una plantilla para las actas con los acuerdos arriba.", "Cita con el dentista el día 14 a las 17:30.", "Devolver el libro a la biblioteca antes de fin de mes."}
	listados = []string{"Pan", "Leche", "Huevos", "Tomates", "Café", "Papel", "Pilas", "Fruta"}
)

// notaRealista es una nota como las de un cuaderno de verdad: un título y de uno a ocho
// párrafos, a veces con una lista.
func notaRealista(r *rand.Rand, i int) api.NoteInput {
	var b strings.Builder
	for range 1 + r.IntN(8) {
		fmt.Fprintf(&b, "<p>%s</p>", frases[r.IntN(len(frases))])
	}
	if r.IntN(4) == 0 {
		b.WriteString("<ul>")
		for range 2 + r.IntN(5) {
			fmt.Fprintf(&b, "<li>%s</li>", listados[r.IntN(len(listados))])
		}
		b.WriteString("</ul>")
	}
	return api.NoteInput{Kind: "text", Title: fmt.Sprintf("Nota %d", i+1), Content: b.String()}
}
