// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"crypto/x509"
	"os"
	"testing"
)

// Los PDF de ../cms/testdata/eddsa-*.pdf los firmó pyHanko (PAdES; SHA-512 con
// Ed25519, SHAKE256 de 512 bits con Ed448) con certificados que emitió OpenSSL, y
// él mismo los da por íntegros y de confianza con la autoridad como ancla.
func TestFirmaEdDSADePyHanko(t *testing.T) {
	anclas := x509.NewCertPool()
	b, err := os.ReadFile("../cms/testdata/eddsa-autoridad.crt")
	if err != nil {
		t.Fatal(err)
	}
	if !anclas.AppendCertsFromPEM(b) {
		t.Fatal("la autoridad no se lee")
	}
	for _, curva := range []string{"ed25519", "ed448"} {
		t.Run(curva, func(t *testing.T) {
			datos, err := os.ReadFile("../cms/testdata/eddsa-" + curva + ".pdf")
			if err != nil {
				t.Fatal(err)
			}
			verificar := func(datos []byte, opts OpcionesVerificacion) FirmaVerificada {
				t.Helper()
				doc, err := LeerPDF(datos)
				if err != nil {
					t.Fatal(err)
				}
				fs := doc.VerificarFirmas(opts)
				if len(fs) != 1 {
					t.Fatalf("%d firmas", len(fs))
				}
				return fs[0]
			}
			f := verificar(datos, OpcionesVerificacion{Anclas: anclas})
			if f.Tipo != "pades" || !f.Integra || f.Confianza != ConfianzaConfiable || f.Veredicto != VeredictoValida {
				t.Fatalf("tipo %q, íntegra %v, confianza %q, veredicto %q, motivos %v", f.Tipo, f.Integra, f.Confianza, f.Veredicto, f.Motivos)
			}
			if f.Firmante == nil || f.Firmante.Sujeto != "Firmante "+curva || len(f.Cadena) != 2 {
				t.Fatalf("firmante %+v, cadena %+v", f.Firmante, f.Cadena)
			}
			// Una letra cambiada en la página firmada rompe la firma.
			alterado := bytes.Replace(datos, []byte("Firmado con"), []byte("Firmado sin"), 1)
			if bytes.Equal(alterado, datos) {
				t.Fatal("el texto de la página no está donde se esperaba")
			}
			if f := verificar(alterado, OpcionesVerificacion{Anclas: anclas}); f.Integra || f.Veredicto != VeredictoInvalida {
				t.Fatalf("alterado: íntegra %v, veredicto %q", f.Integra, f.Veredicto)
			}
		})
	}
}
