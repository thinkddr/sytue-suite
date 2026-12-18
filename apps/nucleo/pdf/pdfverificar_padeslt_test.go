// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"crypto/x509"
	"os"
	"testing"
)

// Los PDF de testdata/pades-lt los firmó pyHanko en «largo plazo» (generar.sh):
// firma con sello de tiempo y, en una revisión posterior, el /DSS con los
// certificados y la CRL que bajó del punto de distribución (B-LT); en pades-lta,
// además, un sello de documento que cubre el /DSS (B-LTA). pyHanko los valida sin
// red, solo con lo que trae el /DSS. Aquí tampoco hay red: lo que diga de la
// revocación sale del documento.
func TestPAdESLargoPlazoDePyHanko(t *testing.T) {
	const dir = "testdata/pades-lt/"
	anclas := x509.NewCertPool()
	b, err := os.ReadFile(dir + "autoridad.crt")
	if err != nil {
		t.Fatal(err)
	}
	if !anclas.AppendCertsFromPEM(b) {
		t.Fatal("la autoridad no se lee")
	}
	opts := OpcionesVerificacion{Anclas: anclas, AnclasSello: anclas}
	verificar := func(t *testing.T, datos []byte) []FirmaVerificada {
		t.Helper()
		doc, err := LeerPDF(datos)
		if err != nil {
			t.Fatal(err)
		}
		return doc.VerificarFirmas(opts)
	}
	for _, c := range []struct {
		nombre string
		tipos  []string
	}{
		{"pades-lt", []string{"pades"}},
		{"pades-lta", []string{"pades", "sello_documento"}},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			datos, err := os.ReadFile(dir + c.nombre + ".pdf")
			if err != nil {
				t.Fatal(err)
			}
			fs := verificar(t, datos)
			if len(fs) != len(c.tipos) {
				t.Fatalf("%d firmas", len(fs))
			}
			for i, f := range fs {
				if f.Tipo != c.tipos[i] || !f.Integra || f.Confianza != ConfianzaConfiable || f.Veredicto != VeredictoValida {
					t.Fatalf("%d: tipo %q, íntegra %v, confianza %q, veredicto %q, motivos %v", i, f.Tipo, f.Integra, f.Confianza, f.Veredicto, f.Motivos)
				}
				// La CRL del /DSS dice que el certificado no está revocado.
				if f.Revocacion != RevocacionVigente || f.RevocacionOrigen != origenIncrustada || f.RevocacionFuente != fuenteCRL {
					t.Fatalf("%d: revocación %q, origen %q, fuente %q", i, f.Revocacion, f.RevocacionOrigen, f.RevocacionFuente)
				}
			}
			// La firma lleva su sello, y lo que vino después —el /DSS, el sello de
			// documento— no cambia el documento.
			f := fs[0]
			if f.Sello == nil || !f.Sello.Integro || f.Sello.Confianza != ConfianzaConfiable || f.Sello.Autoridad != "TSA de largo plazo" {
				t.Fatalf("sello %+v", f.Sello)
			}
			if f.Cambios.Alcance != AlcancePermitidos {
				t.Fatalf("cambios %q", f.Cambios.Alcance)
			}

			// Sin el /DSS —el documento tal como quedó al firmar— no hay de dónde
			// sacar la revocación.
			sinDSS := verificar(t, datos[:fs[0].Cambios.BytesFirmados])
			if len(sinDSS) != 1 || sinDSS[0].Revocacion != "" || !sinDSS[0].Integra {
				t.Fatalf("sin /DSS: %+v", sinDSS)
			}

			// Una letra cambiada en la página firmada rompe la firma.
			alterado := bytes.Replace(datos, []byte("Firmado a largo"), []byte("Firmado a corto"), 1)
			if bytes.Equal(alterado, datos) {
				t.Fatal("el texto de la página no está donde se esperaba")
			}
			if f := verificar(t, alterado)[0]; f.Integra || f.Veredicto != VeredictoInvalida {
				t.Fatalf("alterado: íntegra %v, veredicto %q", f.Integra, f.Veredicto)
			}
		})
	}
}
