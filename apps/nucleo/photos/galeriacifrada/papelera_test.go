// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package galeriacifrada

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// conPapelera es el almacén de memoria con la papelera del Drive de la bóveda: lo tirado
// deja de salir en su carpeta y vuelve a ella con el mismo id.
type conPapelera struct {
	*almacenEnMemoria
	tirados map[string]api.File
}

func (a *conPapelera) Delete(_ context.Context, k api.DriveKind, id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	f, ok := a.ficheros[id]
	if !ok || k != api.DriveFile {
		return errors.New("no está")
	}
	delete(a.ficheros, id)
	a.tirados[id] = f
	return nil
}

func (a *conPapelera) Restore(_ context.Context, k api.DriveKind, id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	f, ok := a.tirados[id]
	if !ok || k != api.DriveFile {
		return errors.New("no está")
	}
	delete(a.tirados, id)
	a.ficheros[id] = f
	return nil
}

// El Drive de verdad sabe tirar y devolver.
var _ papelera = (*api.Drive)(nil)

func galeriaConDosFotos(t *testing.T) (*conPapelera, *Galeria, [2]api.File, Album) {
	t.Helper()
	ctx := context.Background()
	a := &conPapelera{nuevoAlmacen(), map[string]api.File{}}
	g := Nueva(a, nil)
	datos := fotoConExif(t)
	var fotos [2]api.File
	for i, n := range []string{"una.jpg", "dos.jpg"} {
		fotos[i] = subirFoto(t, a.almacenEnMemoria, n, datos)
		if err := g.Indexar(ctx, fotos[i], datos); err != nil {
			t.Fatal(err)
		}
	}
	album, err := g.CrearAlbum(ctx, "Verano")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fotos {
		if _, err := g.PonerEnAlbum(ctx, f, album.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	return a, g, fotos, album
}

func leida(t *testing.T, g *Galeria) Indice {
	t.Helper()
	i, err := g.Leer(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return i
}

// Tirar una foto la quita de la galería y de su álbum en el acto, en este dispositivo y
// en otro; restaurarla desde Drive la devuelve con su fecha, su favorita y su álbum.
func TestTirarYRestaurarDesdeDrive(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, g, fotos, album := galeriaConDosFotos(t)
	if _, err := g.Actualizar(ctx, fotos[0], func(e *Entrada) { e.Favorita = true }); err != nil {
		t.Fatal(err)
	}
	if err := g.Tirar(ctx, fotos[0].ID); err != nil {
		t.Fatal(err)
	}
	for _, x := range []*Galeria{g, Nueva(a, nil)} {
		i := leida(t, x)
		if len(i.Fotos) != 1 || i.Fotos[0].Fichero.ID != fotos[1].ID || len(i.DelAlbum(album.ID)) != 1 || len(i.Favoritas()) != 0 {
			t.Fatalf("la tirada sigue en la galería: %+v", i)
		}
	}
	if _, ok := a.tirados[fotos[0].ID]; !ok || len(a.contenido[fotos[0].ID]) == 0 {
		t.Fatal("la foto no está en la papelera con su contenido")
	}
	// Desde la app de Drive, sin pasar por la galería.
	if err := a.Restore(ctx, api.DriveFile, fotos[0].ID); err != nil {
		t.Fatal(err)
	}
	i := leida(t, Nueva(a, nil))
	k := slices.IndexFunc(i.Fotos, func(f Foto) bool { return f.Fichero.ID == fotos[0].ID })
	if k < 0 {
		t.Fatal("la restaurada no vuelve")
	}
	f := i.Fotos[k]
	if f.Pendiente || !f.Entrada.Favorita || !f.Entrada.Exif || !slices.Contains(f.Entrada.Albumes, album.ID) {
		t.Fatalf("vuelve sin lo suyo: %+v", f.Entrada)
	}
	if m, err := g.LeerMiniatura(ctx, f.Entrada); err != nil || len(m) == 0 {
		t.Fatalf("sin miniatura: %v", err)
	}
	if err := Nueva(a.almacenEnMemoria, nil).Tirar(ctx, fotos[0].ID); !errors.Is(err, ErrSinPapelera) {
		t.Fatalf("sin papelera: %v", err)
	}
}

func TestRenombrarYBorrarUnAlbum(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, g, fotos, album := galeriaConDosFotos(t)
	nuevo, err := g.RenombrarAlbum(ctx, album.ID, "  Playa ")
	if err != nil || nuevo.Titulo != "Playa" || nuevo.ID != album.ID || !nuevo.Creado.Equal(album.Creado) {
		t.Fatalf("renombrar = %+v, %v", nuevo, err)
	}
	i := leida(t, Nueva(a, nil))
	if len(i.Albumes) != 1 || i.Albumes[0].Titulo != "Playa" || len(i.DelAlbum(album.ID)) != 2 {
		t.Fatalf("tras renombrar: %+v", i)
	}
	if _, err := g.RenombrarAlbum(ctx, album.ID, "   "); !errors.Is(err, ErrEntrada) {
		t.Fatalf("un título vacío: %v", err)
	}
	// Otro dispositivo mete y saca fotos mientras este renombra: no se pierde nada.
	otro := Nueva(a, nil)
	if _, err := otro.PonerEnAlbum(ctx, fotos[1], album.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := g.RenombrarAlbum(ctx, album.ID, "Playa 2026"); err != nil {
		t.Fatal(err)
	}
	if n := len(leida(t, g).DelAlbum(album.ID)); n != 1 {
		t.Fatalf("el álbum tiene %d fotos, quería 1", n)
	}

	ficheros := len(a.ficheros)
	if err := g.BorrarAlbum(ctx, album.ID); err != nil {
		t.Fatal(err)
	}
	i = leida(t, Nueva(a, nil))
	if len(i.Albumes) != 0 || len(i.Fotos) != 2 {
		t.Fatalf("tras borrar el álbum: %d álbumes y %d fotos", len(i.Albumes), len(i.Fotos))
	}
	if len(a.ficheros) != ficheros-1 {
		t.Fatalf("se ha tirado algo más que el registro del álbum")
	}
	if err := g.BorrarAlbum(ctx, album.ID); err != nil {
		t.Fatalf("repetirlo: %v", err)
	}
	if _, err := g.RenombrarAlbum(ctx, album.ID, "Otro"); !errors.Is(err, ErrSinAlbum) {
		t.Fatalf("renombrar uno borrado: %v", err)
	}
	if err := g.RecuperarAlbum(ctx, nuevo); err != nil {
		t.Fatal(err)
	}
	if i = leida(t, g); len(i.Albumes) != 1 || len(i.DelAlbum(album.ID)) != 1 {
		t.Fatalf("deshacer no devuelve el álbum con su foto: %+v", i.Albumes)
	}
}

// lento tarda en crear una carpeta, como la red: es la ventana en la que otra escritura
// también la echaría en falta.
type lento struct{ *almacenEnMemoria }

func (a lento) CreateFolder(ctx context.Context, padre, nombre string) (api.Folder, error) {
	time.Sleep(5 * time.Millisecond)
	return a.almacenEnMemoria.CreateFolder(ctx, padre, nombre)
}

// TestVariasALaVezEstrenanUnaSolaGaleria: marcar varias fotos a la vez en una galería sin
// estrenar crea sus carpetas una vez, y se leen todas. VISTO EN ROJO sin `buscando`: cada
// escritura creaba la suya y de cuatro favoritas se leía una.
func TestVariasALaVezEstrenanUnaSolaGaleria(t *testing.T) {
	t.Parallel()
	a := lento{nuevoAlmacen()}
	g := Nueva(a, nil)
	var espera sync.WaitGroup
	for _, n := range []string{"a.jpg", "b.jpg", "c.jpg", "d.jpg"} {
		f := subirFoto(t, a.almacenEnMemoria, n, fotoConExif(t))
		espera.Go(func() {
			if _, err := g.Actualizar(context.Background(), f, func(e *Entrada) { e.Favorita = true }); err != nil {
				t.Error(err)
			}
		})
	}
	espera.Wait()
	if n := len(leida(t, g).Favoritas()); n != 4 {
		t.Errorf("se leen %d favoritas de 4", n)
	}
}
