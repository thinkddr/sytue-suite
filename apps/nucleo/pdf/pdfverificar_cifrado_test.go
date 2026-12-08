// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"crypto/x509"
	"os"
	"testing"
)

// Los PDF de testdata/cifrado-firmado los cifró y firmó pyHanko (generar.sh): una
// página cifrada con AES-256, AES-128 o RC4 y firmada en una revisión incremental,
// como hace un lector al firmar un documento protegido. pyHanko los da por válidos.
//
// En un PDF cifrado las cadenas van cifradas —también /Reason, /Name y /Location
// del diccionario de la firma— salvo el /Contents de la firma (§7.6.2), y lo
// firmado son los bytes cifrados.
func TestFirmaEnUnPDFCifrado(t *testing.T) {
	const dir = "testdata/cifrado-firmado/"
	anclas := x509.NewCertPool()
	b, err := os.ReadFile(dir + "autoridad.crt")
	if err != nil {
		t.Fatal(err)
	}
	if !anclas.AppendCertsFromPEM(b) {
		t.Fatal("la autoridad no se lee")
	}
	for _, c := range []struct{ nombre, apertura string }{
		{"aes256", ""}, {"aes256-con-clave", "abrir"}, {"aes128", ""}, {"rc4", ""},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			datos, err := os.ReadFile(dir + "firmado-" + c.nombre + ".pdf")
			if err != nil {
				t.Fatal(err)
			}
			verificar := func(datos []byte) FirmaVerificada {
				t.Helper()
				doc, err := LeerPDFConClave(datos, c.apertura)
				if err != nil {
					t.Fatalf("no se abre: %v", err)
				}
				if !doc.EstaCifrado() {
					t.Fatal("no está cifrado")
				}
				fs := doc.VerificarFirmas(OpcionesVerificacion{Anclas: anclas})
				if len(fs) != 1 {
					t.Fatalf("%d firmas", len(fs))
				}
				return fs[0]
			}
			f := verificar(datos)
			if f.Tipo != "pades" || !f.Integra || f.Confianza != ConfianzaConfiable || f.Veredicto != VeredictoValida {
				t.Fatalf("tipo %q, íntegra %v, confianza %q, veredicto %q, motivos %v", f.Tipo, f.Integra, f.Confianza, f.Veredicto, f.Motivos)
			}
			if f.Nombre != "Ana Prueba" || f.Motivo != "Motivo cifrado" || f.Lugar != "Madrid" {
				t.Fatalf("nombre %q, motivo %q, lugar %q: no se descifran", f.Nombre, f.Motivo, f.Lugar)
			}
			// Un octeto cambiado en el flujo cifrado de la página rompe la firma.
			i := bytes.Index(datos, []byte("stream")) + len("stream\n") + 4
			alterado := bytes.Clone(datos)
			alterado[i] ^= 1
			if f := verificar(alterado); f.Integra || f.Veredicto != VeredictoInvalida {
				t.Fatalf("alterado: íntegra %v, veredicto %q", f.Integra, f.Veredicto)
			}
		})
	}
	// Sin la contraseña de apertura no hay documento que verificar.
	datos, err := os.ReadFile(dir + "firmado-aes256-con-clave.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LeerPDFConClave(datos, "otra"); err == nil {
		t.Fatal("se abre con otra contraseña")
	}
}
