// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios && cgo && !tienda

package ficheros

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoQueNoSePuedeImprimirAquiVaAlVisor: un PDF roto, algo que no es un PDF y una app sin
// ventana no se quedan sin imprimir. VISTO EN ROJO devolviendo sin ir al visor.
func TestLoQueNoSePuedeImprimirAquiVaAlVisor(t *testing.T) {
	var abiertos []string
	viejo := enVisor
	enVisor = func(r string) error { abiertos = append(abiertos, r); return nil }
	t.Cleanup(func() { enVisor = viejo })
	for nombre, datos := range map[string]string{"roto.pdf": "%PDF-1.7\nnada", "acta.odt": "PK"} {
		ruta := filepath.Join(t.TempDir(), nombre)
		if err := os.WriteFile(ruta, []byte(datos), 0o600); err != nil {
			t.Fatal(err)
		}
		abiertos = nil
		if err := Imprimir(ruta); err != nil || len(abiertos) != 1 || filepath.Base(abiertos[0]) != nombre {
			t.Errorf("%s: %v, y al visor ha ido %v", nombre, err, abiertos)
		}
	}
	abiertos = nil
	if err := Imprimir(filepath.Join(t.TempDir(), "no está.pdf")); err == nil || abiertos != nil {
		t.Errorf("un fichero que no existe: %v, %v", err, abiertos)
	}
}

// TestSoloSeImprimeAquiLoQueSePuede: lo que pide contraseña saldría en blanco, y lo roto no
// saldría. VISTO EN ROJO mirando solo si se ha cargado.
func TestSoloSeImprimeAquiLoQueSePuede(t *testing.T) {
	roto := filepath.Join(t.TempDir(), "roto.pdf")
	if err := os.WriteFile(roto, []byte("%PDF-1.7\nnada"), 0o600); err != nil {
		t.Fatal(err)
	}
	const muestras = "../pdf/testdata/"
	for ruta, si := range map[string]bool{
		muestras + "pades-lt/pades-lt.pdf":                        true,
		muestras + "cifrado-firmado/firmado-aes256-con-clave.pdf": false,
		roto: false,
	} {
		if sePuedeImprimir(ruta) != si {
			t.Errorf("%s: %v", ruta, !si)
		}
	}
}
