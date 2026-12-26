// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package widgets

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var pequena = Superficie{Familia: "small", Ancho: 170, Alto: 170, Escala: 2}

// pintorDePrueba pinta un PNG del tamaño justo con las zonas dadas.
func pintorDePrueba(zonas ...Zona) Pintor {
	return func(_ context.Context, _ Snapshot, sup []Superficie) ([]Pintura, error) {
		var out []Pintura
		for _, x := range sup {
			for _, oscuro := range []bool{false, true} {
				var buf bytes.Buffer
				if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, int(x.Ancho*x.Escala), int(x.Alto*x.Escala)))); err != nil {
					return nil, err
				}
				out = append(out, Pintura{Superficie: x, Oscuro: oscuro, PNG: buf.Bytes(), Zonas: zonas})
			}
		}
		return out, nil
	}
}

func TestElLienzoEsDelSnapshotYCaducaConEl(t *testing.T) {
	v := vistaTareas(t, fixture(t), "", "t1")
	pintadas := 0
	pintor := func(ctx context.Context, s Snapshot, sup []Superficie) ([]Pintura, error) {
		pintadas++
		return pintorDePrueba(
			Zona{X: 10, Y: 10, Ancho: 20, Alto: 20, Tipo: ZonaAccion, Ref: "t1", Accion: AccionCompletar, Etiqueta: "Completar"},
			Zona{X: 30, Y: 10, Ancho: 100, Alto: 20, Tipo: ZonaFila, Ruta: "/?note=t1"},
			Zona{Ancho: 170, Alto: 170, Tipo: ZonaAbrir},
			Zona{Ancho: 20, Alto: 20, Tipo: ZonaRuta, Ruta: "create"},
		)(ctx, s, sup)
	}
	// Sin ningún widget puesto no se pinta.
	if _, err := publicarLienzo(context.Background(), v, pintor); !errors.Is(err, ErrSinLienzo) || pintadas != 0 {
		t.Fatalf("sin superficies: %v, %d pinturas", err, pintadas)
	}
	if err := PedirSuperficies(v.bundle, v.seccion, pequena, Superficie{Familia: "bad/", Ancho: 1, Alto: 1, Escala: 9}); err != nil {
		t.Fatal(err)
	}
	if nuevo, err := publicarLienzo(context.Background(), v, pintor); err != nil || !nuevo {
		t.Fatal(nuevo, err)
	}
	dir, _ := carpetaLienzo(v.bundle, v.seccion)
	m := manifiestoDe(dir)
	s, _ := Read(bundleNotas)
	if m.Generation != s.Generation || m.UpdatedAt != s.UpdatedAt || len(m.Renders) != 2 {
		t.Fatalf("manifiesto: %+v", m)
	}
	if m.ValidUntil > s.UpdatedAt+int64(Fresco/time.Second) {
		t.Fatalf("el lienzo vale más allá de lo fresco: %d > %d", m.ValidUntil, s.UpdatedAt+900)
	}
	for _, r := range m.Renders {
		if _, err := os.Stat(filepath.Join(dir, r.fichero())); err != nil || r.Superficie != pequena || len(r.SHA256) != 64 || len(r.Zonas) != 4 {
			t.Fatalf("render %+v: %v", r, err)
		}
	}
	// El mismo snapshot no se repinta; con otra superficie sí, y la que sobra se va.
	if nuevo, _ := publicarLienzo(context.Background(), v, pintor); nuevo || pintadas != 1 {
		t.Fatalf("el mismo lienzo se pinta %d veces", pintadas)
	}
	if err := PedirSuperficies(v.bundle, v.seccion, Superficie{Familia: "large", Ancho: 338, Alto: 354, Escala: 2}); err != nil {
		t.Fatal(err)
	}
	if nuevo, err := publicarLienzo(context.Background(), v, pintor); err != nil || !nuevo {
		t.Fatalf("otra superficie no se pinta: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "small.light.png")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("queda la imagen de una superficie que ya no se pide")
	}
}

func TestUnLienzoConZonasFalsasNoSePublica(t *testing.T) {
	v := vistaTareas(t, fixture(t), "", "t1")
	if err := PedirSuperficies(v.bundle, v.seccion, pequena); err != nil {
		t.Fatal(err)
	}
	for _, z := range []Zona{
		{Ancho: 10, Alto: 10, Tipo: ZonaAccion, Ref: "otra", Accion: AccionCompletar},
		{Ancho: 10, Alto: 10, Tipo: ZonaAccion},
		{Ancho: 10, Alto: 10, Tipo: ZonaRuta, Ruta: "https://x"},
		{Ancho: 10, Alto: 10, Tipo: ZonaFila, Ruta: "/?note=otra"},
		{Ancho: 10, Alto: 10, Tipo: ZonaRuta, Ruta: "create", Ref: "t1", Accion: AccionCompletar},
		{Ancho: 10, Alto: 10, Tipo: ZonaFila},
		{X: 150, Ancho: 50, Alto: 10, Tipo: ZonaAbrir},
	} {
		if _, err := publicarLienzo(context.Background(), v, pintorDePrueba(z)); !errors.Is(err, ErrInvalid) {
			t.Errorf("zona %+v: %v", z, err)
		}
	}
}

// Pintar va fuera del cerrojo: si entretanto se cierra la sesión, la imagen no se queda en
// el disco.
func TestElLienzoDeUnaSesionCerradaNoSePublica(t *testing.T) {
	v := vistaTareas(t, fixture(t), "", "t1")
	if err := PedirSuperficies(v.bundle, v.seccion, pequena); err != nil {
		t.Fatal(err)
	}
	pintor := func(ctx context.Context, s Snapshot, sup []Superficie) ([]Pintura, error) {
		if err := Clear(ctx); err != nil {
			t.Fatal(err)
		}
		return pintorDePrueba()(ctx, s, sup)
	}
	if nuevo, err := publicarLienzo(context.Background(), v, pintor); !errors.Is(err, ErrPrivate) || nuevo {
		t.Fatalf("lienzo de una sesión cerrada: %v %v", nuevo, err)
	}
	dir, _ := carpetaLienzo(v.bundle, v.seccion)
	if imagenes, _ := filepath.Glob(filepath.Join(dir, "*.png")); len(imagenes) != 0 {
		t.Fatalf("quedan imágenes: %v", imagenes)
	}
}

func TestElLienzoNoPasaDeMedianoche(t *testing.T) {
	ahora := time.Date(2026, 11, 16, 23, 50, 0, 0, time.UTC)
	s := Snapshot{UpdatedAt: ahora.Unix(), ExpiresAt: ahora.Add(24 * time.Hour).Unix()}
	if got := validoHasta(s, ahora); got != ahora.Add(10*time.Minute).Unix() {
		t.Fatalf("válido hasta %d", got)
	}
}
