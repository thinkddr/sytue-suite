// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package documentos

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// doble es un Drive en memoria: una raíz «r» con la carpeta «c1» y el fichero «f1».
type doble struct {
	contenido map[string]string
	subidas   []string // carpeta/nombre=contenido
	borrados  []string
	nombres   map[string]string
}

func nuevoDoble() *doble {
	return &doble{contenido: map[string]string{"f1": "hola"}, nombres: map[string]string{}}
}

var padreR = "r"

func (d *doble) Root(context.Context) (api.Folder, error) {
	return api.Folder{ID: "r", Name: "Mi unidad", IsRoot: true}, nil
}

func (d *doble) Children(_ context.Context, carpeta, cursor string) (api.Children, error) {
	if carpeta != "r" {
		return api.Children{}, errors.New("carpeta desconocida")
	}
	if cursor == "" { // dos páginas: que se sigan
		return api.Children{Folders: []api.Folder{{ID: "c1", Name: "Facturas", ParentID: &padreR}}, NextCursor: "2"}, nil
	}
	return api.Children{Files: []api.File{{ID: "f1", FolderID: "r", Name: "a.txt", SizeBytes: 4, ContentType: "text/plain"}}}, nil
}

func (d *doble) File(_ context.Context, id string) (api.File, error) {
	if id != "f1" {
		return api.File{}, errors.New("no existe")
	}
	return api.File{ID: "f1", FolderID: "r", Name: "a.txt", ContentType: "text/plain"}, nil
}

func (d *doble) Folder(_ context.Context, id string) (api.Folder, error) {
	switch id {
	case "c1":
		return api.Folder{ID: "c1", Name: "Facturas", ParentID: &padreR}, nil
	case "r":
		return api.Folder{ID: "r", Name: "Mi unidad", IsRoot: true}, nil
	}
	return api.Folder{}, errors.New("no existe")
}

func (d *doble) Download(_ context.Context, id string) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader(d.contenido[id])), nil
}

func (d *doble) Upload(_ context.Context, carpeta, nombre, _ string, cuerpo io.Reader, _ int64) (api.File, error) {
	b, _ := io.ReadAll(cuerpo)
	d.subidas = append(d.subidas, carpeta+"/"+nombre+"="+string(b))
	return api.File{ID: "f9", FolderID: carpeta, Name: nombre}, nil
}

func (d *doble) CreateFolder(_ context.Context, padre, nombre string) (api.Folder, error) {
	return api.Folder{ID: "c9", ParentID: &padre, Name: nombre}, nil
}

func (d *doble) Rename(_ context.Context, _ api.DriveKind, id, nombre string) error {
	d.nombres[id] = nombre
	return nil
}

func (d *doble) Delete(_ context.Context, _ api.DriveKind, id string) error {
	d.borrados = append(d.borrados, id)
	return nil
}

func (d *doble) Search(context.Context, string) (api.Children, error) {
	return api.Children{Files: []api.File{{ID: "f1", Name: "a.txt"}}}, nil
}

// TestSincronizarCarpeta: sincronización bidireccional entre Sytue Drive y la carpeta local
// (en iOS ~/Documents, expuesta en la app «Archivos»).
func TestSincronizarCarpeta(t *testing.T) {
	ctx := context.Background()
	d := nuevoDoble()
	dir := t.TempDir()

	// 1. Primera sincronización: baja f1 ("a.txt") y crea la carpeta "Facturas"
	if err := Sincronizar(ctx, d, dir); err != nil {
		t.Fatalf("primera sincronización: %v", err)
	}

	ficLocal := filepath.Join(dir, "a.txt")
	b, err := os.ReadFile(ficLocal)
	if err != nil || string(b) != "hola" {
		t.Fatalf("a.txt no se descargó correctamente: %q, err=%v", string(b), err)
	}
	if fi, err := os.Stat(filepath.Join(dir, "Facturas")); err != nil || !fi.IsDir() {
		t.Fatalf("Facturas no se creó localmente: %v", err)
	}

	// 2. Modificación local (in-place en «Archivos»): debe subir la nueva versión
	// Cambiamos tiempo de modificación para garantizar detección
	if err := os.WriteFile(ficLocal, []byte("edición in-place"), 0o600); err != nil {
		t.Fatal(err)
	}
	ahora := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(ficLocal, ahora, ahora)

	if err := Sincronizar(ctx, d, dir); err != nil {
		t.Fatalf("segunda sincronización tras edición: %v", err)
	}
	if !slices.Contains(d.subidas, "r/a.txt=edición in-place") {
		t.Errorf("la edición local no se subió: %v", d.subidas)
	}

	// 3. Fichero nuevo añadido localmente en «Archivos»
	nuevoFic := filepath.Join(dir, "Facturas", "recibo.txt")
	if err := os.WriteFile(nuevoFic, []byte("total 42€"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Sincronizar(ctx, d, dir); err != nil {
		t.Fatalf("tercera sincronización tras añadir fichero: %v", err)
	}
	if !slices.Contains(d.subidas, "c1/recibo.txt=total 42€") {
		t.Errorf("el fichero nuevo no se subió a su carpeta: %v", d.subidas)
	}

	// 4. Borrado local: debe borrar en remoto
	if err := os.Remove(ficLocal); err != nil {
		t.Fatal(err)
	}
	if err := Sincronizar(ctx, d, dir); err != nil {
		t.Fatalf("cuarta sincronización tras borrado: %v", err)
	}
	if !slices.Contains(d.borrados, "f1") {
		t.Errorf("el fichero borrado localmente no se borró en remoto: %v", d.borrados)
	}
}

// dobleConGrande es la doble con un vídeo de más del tope en la raíz.
type dobleConGrande struct {
	*doble
	pedidos []string
}

func (d *dobleConGrande) Children(ctx context.Context, carpeta, cursor string) (api.Children, error) {
	h, err := d.doble.Children(ctx, carpeta, cursor)
	if err == nil && cursor != "" {
		h.Files = append(h.Files, api.File{ID: "v1", FolderID: "r", Name: "viaje.mp4", SizeBytes: topeFicheroCopia + 1, ContentType: "video/mp4"})
	}
	return h, err
}

func (d *dobleConGrande) Download(ctx context.Context, id string) (io.ReadCloser, error) {
	d.pedidos = append(d.pedidos, id)
	return d.doble.Download(ctx, id)
}

// Lo que pasa del tope no se copia a «En mi iPhone»: ni se pide ni se escribe. Lo demás,
// igual que siempre.
func TestLaCopiaNoBajaLosFicherosGrandes(t *testing.T) {
	d := &dobleConGrande{doble: nuevoDoble()}
	dir := t.TempDir()
	if err := Sincronizar(t.Context(), d, dir); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(d.pedidos, []string{"f1"}) {
		t.Fatalf("se pidieron %v", d.pedidos)
	}
	if _, err := os.Stat(filepath.Join(dir, "viaje.mp4")); !os.IsNotExist(err) {
		t.Fatalf("el fichero grande está en la copia: %v", err)
	}
	// Y una segunda pasada no lo da por borrado en el Drive ni lo vuelve a intentar.
	if err := Sincronizar(t.Context(), d, dir); err != nil {
		t.Fatal(err)
	}
	if len(d.borrados) != 0 || slices.Contains(d.pedidos[1:], "v1") {
		t.Fatalf("segunda pasada: borrados %v, pedidos %v", d.borrados, d.pedidos)
	}
}

// La copia no arranca al descifrar: espera, y luego va a su ritmo hasta que se cancela.
func TestLaCopiaEsperaYLuegoVaASuRitmo(t *testing.T) {
	ctx, cancelar := context.WithCancel(t.Context())
	pasadas := make(chan time.Time, 16)
	inicio := time.Now()
	fin := make(chan error, 1)
	go func() {
		fin <- servirCopia(ctx, 150*time.Millisecond, 50*time.Millisecond, func() { pasadas <- time.Now() })
	}()
	primera := <-pasadas
	if espera := primera.Sub(inicio); espera < 150*time.Millisecond {
		t.Fatalf("la primera pasada llegó a los %v, antes de la espera", espera)
	}
	segunda := <-pasadas
	if hueco := segunda.Sub(primera); hueco < 40*time.Millisecond {
		t.Fatalf("la segunda pasada llegó a los %v de la primera", hueco)
	}
	cancelar()
	if err := <-fin; !errors.Is(err, context.Canceled) {
		t.Fatalf("al cancelar devuelve %v", err)
	}
}

// Cancelada durante la espera, no hace ninguna pasada.
func TestLaCopiaCanceladaAntesDeEmpezarNoHaceNada(t *testing.T) {
	ctx, cancelar := context.WithCancel(t.Context())
	cancelar()
	hechas := 0
	if err := servirCopia(ctx, time.Hour, time.Hour, func() { hechas++ }); !errors.Is(err, context.Canceled) || hechas != 0 {
		t.Fatalf("devuelve %v tras %d pasadas", err, hechas)
	}
}

// Los ritmos de verdad: que nadie los vuelva a poner a 10 s ni a cero.
func TestLosRitmosDeLaCopiaSonLosAcordados(t *testing.T) {
	if esperaPrimeraCopia < time.Minute || cadaCopia < 5*time.Minute || topeFicheroCopia > 100<<20 {
		t.Fatalf("espera %v, cada %v, tope %d", esperaPrimeraCopia, cadaCopia, topeFicheroCopia)
	}
}

// La copia de iOS va a ~/Documents entera, salvo que la app la comparta con otras
// secciones (Sytue One): entonces a su subcarpeta, y nunca fuera de Documents.
func TestCarpetaCopiaIOS(t *testing.T) {
	casa := "/var/mobile/Containers/Data/Application/X"
	for _, c := range []struct{ sub, quiere string }{
		{"", casa + "/Documents"},
		{"Drive", casa + "/Documents/Drive"},
		{"../../etc", casa + "/Documents/etc"},
		{"/", casa + "/Documents"},
	} {
		if got := carpetaCopiaIOS(casa, Textos{Subcarpeta: c.sub}); got != c.quiere {
			t.Errorf("Subcarpeta %q: %s; se quería %s", c.sub, got, c.quiere)
		}
	}
}
