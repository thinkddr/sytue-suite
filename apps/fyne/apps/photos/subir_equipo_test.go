// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/subir"
)

var _ subir.CarpetaDeFotos = (*DestinoDelEquipo)(nil)

// TestLoDelEquipoVaDondeAñadirFotos: la carpeta «Fotos» de Drive y la galería, o el Drive de la
// bóveda, que se ordena solo; sin sustituir en ninguno la que ya se llame igual.
func TestLoDelEquipoVaDondeAñadirFotos(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "original")
	if err := os.WriteFile(ruta, []byte("mar"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &driveFalso{yaHabia: map[string]string{"playa.jpg": "suma-de-otra"}}
	a := appConCopia(t, nuevaGaleria(t), d)
	x := a.DestinoDelEquipo()
	hay, err := x.Contenido(t.Context())
	if err != nil || hay["suma-de-otra"] != "playa.jpg" {
		t.Fatalf("contenido %v, %v", hay, err)
	}
	fichero, err := x.Subir(t.Context(), ruta, "playa.jpg", "image/jpeg")
	if err != nil || d.subidos["playa (2).jpg"] != "mar" {
		t.Fatalf("sube %q a %v, %v", fichero, d.subidos, err)
	}
	if foto, err := x.Apuntar(t.Context(), fichero); err != nil || foto != "nueva" {
		t.Errorf("apuntar da %q, %v", foto, err)
	}
	d.noIndexable = true
	if foto, err := x.Apuntar(t.Context(), fichero); err != nil || foto != "" {
		t.Errorf("la que la galería no sabe enseñar da %q, %v: el fichero ya está arriba", foto, err)
	}

	privado := &drivePrivadoFalso{t: t, fotos: map[string]string{"playa.jpg": "otra"}, carpeta: true}
	drive, err := api.NewDrive("http://sin.servidor", nil, nil).WithPrivateData(privado)
	if err != nil {
		t.Fatal(err)
	}
	a.DriveDeSubida = func(context.Context) (*api.Drive, error) { return drive, nil }
	x = a.DestinoDelEquipo()
	fichero, err = x.Subir(t.Context(), ruta, "playa.jpg", "text/plain")
	if err != nil || privado.fotos["playa.jpg"] != "otra" || len(privado.fotos) != 2 {
		t.Fatalf("en la bóveda queda %v, %v", privado.fotos, err)
	}
	if foto, err := x.Apuntar(t.Context(), fichero); err != nil || foto != "" {
		t.Errorf("en la bóveda apuntar da %q, %v", foto, err)
	}
}
