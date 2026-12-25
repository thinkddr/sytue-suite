// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/galeriacifrada"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// bovedaEnMemoria es el almacén en memoria de la galería cifrada hecho Drive privado (la
// bóveda), lo que devuelve App.GaleriaCifrada abierto. Lo demás de la fachada no se usa.
type bovedaEnMemoria struct {
	api.DriveData
	a *almacenCifrado
}

func (bovedaEnMemoria) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: "acme", Subject: "ana", Product: "drive"}
}

func (b bovedaEnMemoria) Root(ctx context.Context) (api.Folder, error) { return b.a.Root(ctx) }

func (b bovedaEnMemoria) Children(ctx context.Context, carpeta, cursor string) (api.Children, error) {
	return b.a.Children(ctx, carpeta, cursor)
}

func (b bovedaEnMemoria) CreateFolder(ctx context.Context, padre, nombre string) (api.Folder, error) {
	return b.a.CreateFolder(ctx, padre, nombre)
}

func (b bovedaEnMemoria) Upload(ctx context.Context, carpeta, nombre, tipo string, r io.Reader, n int64) (api.File, error) {
	return b.a.Upload(ctx, carpeta, nombre, tipo, r, n)
}

func (b bovedaEnMemoria) Download(ctx context.Context, id string) (io.ReadCloser, error) {
	return b.a.Download(ctx, id)
}

// almacenConUnaFoto es «Fotos» del Drive de la bóveda con una foto ya indexada.
func almacenConUnaFoto(t *testing.T) (*almacenCifrado, *galeriacifrada.Galeria) {
	t.Helper()
	ctx := t.Context()
	almacen := nuevoAlmacenCifrado()
	g := galeriacifrada.Nueva(almacen, nil)
	fotos, err := almacen.CreateFolder(ctx, "raiz", galeriacifrada.CarpetaFotos)
	if err != nil {
		t.Fatal(err)
	}
	datos := jpegDePrueba(t, 30, 20)
	f, err := almacen.Upload(ctx, fotos.ID, "IMG_1.jpg", "image/jpeg", bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Indexar(ctx, f, datos); err != nil {
		t.Fatal(err)
	}
	return almacen, g
}

// TestLaGaleriaAbreSolaElDriveCifradoAlEntrar: con el Drive en la bóveda (ADR 0086) y la
// clave de desbloqueo en el dispositivo, entrar en Fotos pide abrirlo sin que nadie pulse
// nada; mientras la puerta lo abre, la sección dice «Descifrando…» y no ofrece «Mostrar»,
// y en cuanto abre se leen las fotos cifradas. Se pide UNA vez: ir a Álbumes y volver no
// lo pide otra (pedirlo a medio abrir reinicia la puerta).
//
// VISTO EN ROJO (2026-12-05): al entrar se leía la galería cifrada sin pedir abrir el
// Drive (`cargarCifradas(false)`); cerrado, la sección se quedaba en «En tu Drive
// cifrado» con «Mostrar», y hasta pulsarlo no se veía ninguna foto cifrada.
func TestLaGaleriaAbreSolaElDriveCifradoAlEntrar(t *testing.T) {
	test.NewTempApp(t)
	almacen, _ := almacenConUnaFoto(t)
	boveda, err := api.NewDrive("http://drive.invalid", nil, nil).WithPrivateData(bovedaEnMemoria{a: almacen})
	if err != nil {
		t.Fatal(err)
	}
	a := Nueva(nil, vistaDePrueba(t, NuevaFototeca()), nil)
	var abierto atomic.Bool
	var pedidas atomic.Int32
	a.GaleriaCifrada = func(_ context.Context, abrir bool) (*api.Drive, error) {
		if abierto.Load() {
			return boveda, nil
		}
		if abrir {
			pedidas.Add(1) // la puerta lo abre fuera de esta llamada
		}
		return nil, ErrDriveCifradoCerrado
	}
	a.ClaveEnDispositivo = func() bool { return true }
	abriendo, mostrar := a.v.Traduce("gallery.encrypted.opening"), a.v.Traduce("gallery.encrypted.show")

	a.Ir(RutaFotos)
	esperar(t, "al entrar no se pidió abrir el Drive cifrado", func() bool { return pedidas.Load() == 1 })
	var botones []string
	esperar(t, "mientras abre, la sección no dice «Descifrando…»", func() bool {
		s := a.seccionCifradas()
		if s == nil {
			return false
		}
		botones = rotulosDeBotones(s)
		return slices.Contains(textosDePantalla(s), abriendo)
	})
	if slices.Contains(botones, mostrar) {
		t.Fatalf("mientras abre se ofrece «Mostrar»: %q", botones)
	}

	abierto.Store(true)
	fyne.DoAndWait(a.DriveCifradoAbierto)
	esperar(t, "abierto, no se leyeron las fotos cifradas", func() bool {
		return !a.cif.cargando && len(a.cif.indice.Fotos) == 1
	})
	var textos []string
	fyne.DoAndWait(func() {
		s := a.seccionCifradas()
		textos, botones = textosDePantalla(s), rotulosDeBotones(s)
	})
	// Solo queda el «Entendido» de la nota.
	if slices.Contains(textos, abriendo) || !slices.Equal(botones, []string{a.v.Traduce("gallery.encrypted.hideNote")}) || a.cif.cerrada || a.cif.fallo != "" {
		t.Fatalf("abierto, la sección sigue cerrada: %q, botones %q", textos, botones)
	}

	a.Ir(RutaAlbumes)
	a.Ir(RutaFotos)
	if n := pedidas.Load(); n != 1 {
		t.Fatalf("se pidió abrir el Drive cifrado %d veces", n)
	}
}

// TestAnyadirFotosEsperaAQueAbraElDriveCifrado: con el Drive cifrado abriéndose (pedido,
// la puerta aún sin terminar), «Añadir fotos» espera a que abra y sube cifrado, en vez de
// decir que hay que desbloquearlo. Lo pide una sola vez: esperar no es volver a pedirlo.
// La copia con la app abierta sube por el mismo sitio (destinoSubida).
//
// VISTO EN ROJO (2026-12-05): DriveDeSubida pedía abrir el Drive cifrado y contestaba
// ErrDriveCifradoCerrado al momento; la subida acababa ahí, con «Desbloquéalo arriba y
// añade de nuevo las fotos» (`gallery.uploadVaultLocked`), aunque la puerta lo abriese
// un instante después.
func TestAnyadirFotosEsperaAQueAbraElDriveCifrado(t *testing.T) {
	g, servidor := nuevaGaleria(t), &driveFalso{}
	a := appConCopia(t, g, servidor)
	// La subida espera fuera del hilo de la interfaz, que es por donde llega la apertura.
	a.lanzar = func(f func()) { go f() }
	privado := &drivePrivadoFalso{t: t, fotos: map[string]string{}, carpeta: true}
	var abierto atomic.Bool
	var pedidas atomic.Int32
	a.DriveDeSubida = func(context.Context) (*api.Drive, error) {
		if abierto.Load() {
			return a.Drive.WithPrivateData(privado)
		}
		pedidas.Add(1)
		return nil, ErrDriveCifradoCerrado
	}
	a.Arrancar()
	ruta := filepath.Join(t.TempDir(), "IMG_0003.jpg")
	if err := os.WriteFile(ruta, []byte("la nueva"), 0o600); err != nil {
		t.Fatal(err)
	}
	a.subir([]string{ruta})
	esperar(t, "no se pidió abrir el Drive cifrado", func() bool { return pedidas.Load() == 1 })

	// La puerta termina de abrirlo.
	abierto.Store(true)
	fyne.DoAndWait(a.DriveCifradoAbierto)
	quiero := a.v.T.T("gallery.uploadedEncrypted", i18n.Vars{"count": 1})
	esperar(t, "no esperó a que abriera el Drive cifrado para subir", func() bool {
		return a.sub == nil && ultimoAviso(a).Titulo == quiero
	})
	privado.mu.Lock()
	subidas := len(privado.fotos)
	privado.mu.Unlock()
	if subidas != 1 || pedidas.Load() != 1 {
		t.Fatalf("subidas cifradas %d, pedido abrir %d veces", subidas, pedidas.Load())
	}
	servidor.mu.Lock()
	defer servidor.mu.Unlock()
	if len(servidor.subidos) != 0 {
		t.Fatalf("subió al Drive del servidor: %v", servidor.subidos)
	}
}
