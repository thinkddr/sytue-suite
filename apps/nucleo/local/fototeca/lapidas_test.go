// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fototeca_test

import (
	"bytes"
	"database/sql"
	"encoding/binary"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/basesqlite"
	"git.sytue.eu/sytue/one/apps/nucleo/local/fototeca"
	"git.sytue.eu/sytue/one/apps/nucleo/photos"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/contrato"
)

// traza es algo que una foto o un álbum dicen de la persona, como queda en los bytes de
// la base.
type traza struct {
	que string
	b   []byte
}

// doble es v como guarda SQLite un REAL: ocho bytes big-endian.
func doble(v float64) []byte { return binary.BigEndian.AppendUint64(nil, math.Float64bits(v)) }

// importarJPEG importa a f una foto con esos bytes.
func importarJPEG(t *testing.T, f *fototeca.Fototeca, nombre string, jpg []byte) api.Photo {
	t.Helper()
	x, err := f.ImportarFoto(t.Context(), uuid.NewString(), nombre, "image/jpeg", bytes.NewReader(jpg), int64(len(jpg)))
	if err != nil {
		t.Fatal("importar:", err)
	}
	return x
}

// fotoConRastro importa a f una foto que dice dónde y cuándo se hizo, con un nombre, una
// descripción y una etiqueta, y devuelve lo que de ella queda en la base: tal cual y
// plegado para buscar.
func fotoConRastro(t *testing.T, f *fototeca.Fototeca) (api.Photo, []traza) {
	t.Helper()
	ctx := t.Context()
	jpg := contrato.ConExif(contrato.JPEG(60, 40, 7), time.Date(2017, 3, 21, 7, 13, 9, 0, time.UTC), 0, &contrato.Lugar{Lat: 43.3045678, Lon: -2.2512345})
	x := importarJPEG(t, f, "Txingudi-ikurrina.jpg", jpg)
	if err := f.SetDescription(ctx, x.ID, "Cumpleaños de Itziar en Zumaia", []string{"Mutrikukoa"}); err != nil {
		t.Fatal(err)
	}
	x, err := f.Photo(ctx, x.ID)
	if err != nil || x.Location == nil || !x.TakenFromEXIF {
		t.Fatal("la foto no tiene su lugar o su fecha de captura:", x, err)
	}
	return x, []traza{
		{"el nombre", []byte("Txingudi")},
		{"el nombre plegado", []byte("txingudi")},
		{"la descripción", []byte("Itziar")},
		{"la descripción plegada", []byte("itziar")},
		{"la etiqueta", []byte("Mutrikukoa")},
		{"la etiqueta plegada", []byte("mutrikukoa")},
		{"la latitud", doble(x.Location.Lat)},
		{"la longitud", doble(x.Location.Lon)},
		{"la fecha de captura", []byte(x.TakenAt.UTC().Format("2006-01-02T15:04:05.000000000Z"))},
	}
}

// sigue dice qué de rastro sigue en la base de dir o en su diario, y dónde; vacío si
// nada. Lee primero el diario (-wal) y después la base: si un vaciado concurrente
// mueve páginas del diario a la base entre ambas lecturas, leer al revés podría perder
// un dato ya confirmado.
func sigue(t *testing.T, dir string, rastro []traza) string {
	t.Helper()
	for _, fichero := range []string{fototeca.Fichero + "-wal", fototeca.Fichero} {
		raw, err := os.ReadFile(filepath.Join(dir, fichero))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range rastro {
			if bytes.Contains(raw, x.b) {
				return x.que + " en " + fichero
			}
		}
	}
	return ""
}

// estaTodo falla si algo de rastro no está en la base ni en su diario antes de borrarlo:
// si la prueba no lo encuentra entonces, que no lo encuentre después no dice nada.
func estaTodo(t *testing.T, dir string, rastro []traza) {
	t.Helper()
	for _, x := range rastro {
		if sigue(t, dir, []traza{x}) == "" {
			t.Fatalf("antes de borrar no se encuentra %s en la base: la prueba no busca bien", x.que)
		}
	}
}

// hastaQueSeVaya espera, con Photos abierta, a que no quede nada de rastro en la base ni
// en su diario; falla si a los 10 s sigue algo.
func hastaQueSeVaya(t *testing.T, dir string, rastro []traza, que string) {
	t.Helper()
	limite := time.Now().Add(10 * time.Second)
	for {
		s := sigue(t, dir, rastro)
		if s == "" {
			return
		}
		if time.Now().After(limite) {
			t.Fatalf("%s sigue en el disco con Photos abierta: %s", que, s)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// vaciarEnSeguida acorta la espera para vaciar el diario mientras dura la prueba.
func vaciarEnSeguida(t *testing.T) {
	antes := almacen.EsperaVaciar
	almacen.EsperaVaciar = 10 * time.Millisecond
	t.Cleanup(func() { almacen.EsperaVaciar = antes })
}

// Borrar para siempre deja de la foto solo su lápida: cerrada Photos, nada de lo que
// decía sigue en la base, y su huella se sigue reconociendo.
// VISTO EN ROJO (2026-12-06): con Purgar marcando solo `purgada`, «lo borrado para
// siempre sigue en la base cerrada: el nombre en fototeca.sqlite».
func TestLoBorradoParaSiempreNoQuedaEnLaBase(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	f := abrirEn(t, dir)
	x, rastro := fotoConRastro(t, f)
	huella, err := f.HuellaOriginal(ctx, x.ID)
	if err != nil {
		t.Fatal(err)
	}
	estaTodo(t, dir, rastro)
	if err := f.Trash(ctx, x.ID); err != nil {
		t.Fatal(err)
	}
	if n, err := f.Purgar(ctx, x.ID); err != nil || n != 1 {
		t.Fatal("purgar:", n, err)
	}
	f.Close()
	if s := sigue(t, dir, rastro); s != "" {
		t.Fatal("lo borrado para siempre sigue en la base cerrada:", s)
	}

	f = abrirEn(t, dir)
	defer f.Close()
	if h, err := f.HuellaOriginal(ctx, x.ID); err != nil || h != huella {
		t.Fatal("la huella de la purgada:", h, err)
	}
	if hs, err := f.HuellasConocidas(ctx); err != nil || !hs[huella] {
		t.Fatal("la purgada ya no se reconoce:", hs, err)
	}
	if _, err := f.Photo(ctx, x.ID); !errors.Is(err, photos.ErrNotFound) {
		t.Fatal("la purgada se ve:", err)
	}
}

// Y sin cerrar Photos: lo que tenía la página de antes de borrarla se va también del
// diario, poco después.
// VISTO EN ROJO (2026-12-06): sin vaciar el diario tras escribir, «lo borrado para
// siempre sigue en el disco con Photos abierta: el nombre en fototeca.sqlite-wal»; con
// Purgar marcando solo `purgada`, lo mismo «en fototeca.sqlite».
func TestLoBorradoParaSiempreSeVaConPhotosAbierta(t *testing.T) {
	vaciarEnSeguida(t)
	ctx := t.Context()
	dir := t.TempDir()
	f := abrirEn(t, dir)
	defer f.Close()
	x, rastro := fotoConRastro(t, f)
	estaTodo(t, dir, rastro)
	if err := f.Trash(ctx, x.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Purgar(ctx, ""); err != nil {
		t.Fatal(err)
	}
	hastaQueSeVaya(t, dir, rastro, "lo borrado para siempre")
}

// Una descripción cambiada se va del disco sin cerrar Photos, también del diario.
// VISTO EN ROJO (2026-12-06): sin vaciar el diario tras escribir, «la descripción de
// antes sigue en el disco con Photos abierta: la descripción en fototeca.sqlite-wal».
func TestLaDescripcionCambiadaSeVaConPhotosAbierta(t *testing.T) {
	vaciarEnSeguida(t)
	ctx := t.Context()
	dir := t.TempDir()
	f := abrirEn(t, dir)
	defer f.Close()
	x, _ := fotoConRastro(t, f)
	antes := []traza{
		{"la descripción", []byte("Itziar")},
		{"la descripción plegada", []byte("itziar")},
		{"la etiqueta", []byte("Mutrikukoa")},
		{"la etiqueta plegada", []byte("mutrikukoa")},
	}
	estaTodo(t, dir, antes)
	if err := f.SetDescription(ctx, x.ID, "Playa", nil); err != nil {
		t.Fatal(err)
	}
	hastaQueSeVaya(t, dir, antes, "la descripción de antes")
	if x, err := f.Photo(ctx, x.ID); err != nil || x.Description != "Playa" {
		t.Fatal("la descripción nueva:", x.Description, err)
	}
}

// Un álbum borrado deja su origen (lo traído de Sytue que la persona borró no vuelve) y
// nada más: ni su título ni quién estaba en él.
// VISTO EN ROJO (2026-12-06): con DeleteAlbum marcando solo `borrado`, «el álbum
// borrado sigue en la base cerrada: el título en fototeca.sqlite».
func TestUnAlbumBorradoSoloDejaSuOrigen(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	f := abrirEn(t, dir)
	x := importarJPEG(t, f, "a.jpg", contrato.JPEG(60, 40, 1))
	a, err := f.CrearAlbumDe(ctx, "Escapada a Mutriku", "sytue:album-1")
	if err != nil {
		t.Fatal(err)
	}
	if n, err := f.AddToAlbum(ctx, a.ID, []string{x.ID}); err != nil || n != 1 {
		t.Fatal("añadir:", n, err)
	}
	rastro := []traza{{"el título", []byte("Escapada a Mutriku")}}
	estaTodo(t, dir, rastro)
	if err := f.DeleteAlbum(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if s := sigue(t, dir, rastro); s != "" {
		t.Fatal("el álbum borrado sigue en la base cerrada:", s)
	}
	if n := miembros(t, dir, a.ID); n != 0 {
		t.Fatal("el álbum borrado sigue con sus fotos:", n)
	}

	f = abrirEn(t, dir)
	defer f.Close()
	por, err := f.AlbumesPorOrigen(ctx)
	if err != nil || por["sytue:album-1"] != (photos.AlbumDeOrigen{ID: a.ID, Borrado: true}) {
		t.Fatal("el origen del álbum borrado:", por, err)
	}
	if _, err := f.Photo(ctx, x.ID); err != nil {
		t.Fatal("borrar el álbum ha tocado su foto:", err)
	}
}

// miembros es cuántas fotos tiene en la base el álbum id, leído de ella.
func miembros(t *testing.T, dir, album string) int {
	t.Helper()
	db, err := basesqlite.Lectura(filepath.Join(dir, fototeca.Fichero), time.Second, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var n int
	if err := db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM album_fotos WHERE album = ?`, album).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Lo que se borró para siempre, se borró o se cambió ANTES de las lápidas, cuando la
// fototeca aún no tenía secure_delete, se va del disco la primera vez que se abre con
// ellas: la fila de la purgada y la del álbum quedan en lápida, y lo que quedaba en el
// espacio libre de las páginas (la fila de antes de purgar, la descripción de antes) se
// va al rehacer la base.
// VISTO EN ROJO (2026-12-06): sin rehacer la base (VACUUM), «lo de antes sigue en la
// base: la descripción de antes en fototeca.sqlite»; sin dejar en lápida lo de antes, o
// sin lapidasAlDia, «lo de antes sigue en la base: el nombre en fototeca.sqlite».
func TestLoBorradoAntesDeLasLapidasSeVaAlAbrir(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	f := abrirEn(t, dir)
	x, rastro := fotoConRastro(t, f)
	huella, err := f.HuellaOriginal(ctx, x.ID)
	if err != nil {
		t.Fatal(err)
	}
	// La de la descripción cambiada, unas páginas más allá: rehacer en lápida la fila de
	// la purgada reescribe su página, y lo que se busca aquí es lo que queda en las que
	// nadie vuelve a tocar.
	for i := range 40 {
		importarJPEG(t, f, "relleno.jpg", contrato.JPEG(60, 40, uint8(100+i)))
	}
	y := importarJPEG(t, f, "b.jpg", contrato.JPEG(60, 40, 90))
	if err := f.SetDescription(ctx, y.ID, "Cena con Garazi en Getaria."+strings.Repeat(" Una noche larga.", 25), nil); err != nil {
		t.Fatal(err)
	}
	a, err := f.CreateAlbum(ctx, "Escapada a Mutriku")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.AddToAlbum(ctx, a.ID, []string{y.ID}); err != nil {
		t.Fatal(err)
	}
	if err := f.Trash(ctx, x.ID); err != nil {
		t.Fatal(err)
	}
	f.Close()

	// Lo que hacía la fototeca de antes, sin secure_delete: purgar y borrar un álbum solo
	// marcaban la fila, y cambiar una descripción larga por otra corta dejaba el principio
	// de la fila de antes, con la descripción, en el espacio libre de la página.
	nueva := "Playa"
	db, err := sql.Open("sqlite3", basesqlite.Direccion(filepath.Join(dir, fototeca.Fichero), "_journal_mode=WAL&_secure_delete=false"))
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	var seguro int
	if err := db.QueryRowContext(ctx, `PRAGMA secure_delete`).Scan(&seguro); err != nil || seguro != 0 {
		_ = db.Close()
		t.Fatal("la base de antes tiene que escribir sin secure_delete:", seguro, err)
	}
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`UPDATE fotos SET purgada = borrada, editada = borrada WHERE id = ?`, []any{x.ID}},
		{`DELETE FROM derivadas WHERE foto = ?`, []any{x.ID}},
		{`UPDATE fotos SET descripcion = ?, texto = ? WHERE id = ?`, []any{nueva, photos.TextoDeBusqueda("b.jpg", nueva, nil), y.ID}},
		{`UPDATE albumes SET borrado = editado WHERE id = ?`, []any{a.ID}},
		{`DELETE FROM meta WHERE clave = 'lapidas'`, nil},
	} {
		if _, err := db.ExecContext(ctx, q.sql, q.args...); err != nil {
			_ = db.Close()
			t.Fatal(q.sql, err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	rastro = append(rastro,
		traza{"la descripción de antes", []byte("Garazi")}, traza{"la descripción de antes plegada", []byte("garazi")},
		traza{"el título del álbum borrado", []byte("Escapada a Mutriku")})
	estaTodo(t, dir, rastro)

	f = abrirEn(t, dir)
	if got, err := f.Photo(ctx, y.ID); err != nil || got.Description != nueva {
		t.Fatal("la foto viva:", got.Description, err)
	}
	if h, err := f.HuellaOriginal(ctx, x.ID); err != nil || h != huella {
		t.Fatal("la huella de la purgada de antes:", h, err)
	}
	if todos, err := f.Albums(ctx); err != nil || len(todos) != 0 {
		t.Fatal("los álbumes:", todos, err)
	}
	f.Close()
	if s := sigue(t, dir, rastro); s != "" {
		t.Fatal("lo de antes sigue en la base:", s)
	}
	if n := miembros(t, dir, a.ID); n != 0 {
		t.Fatal("el álbum borrado antes sigue con sus fotos:", n)
	}
}
