// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"os"
	"testing"

	"golang.org/x/crypto/ocsp"

	"git.sytue.eu/sytue/one/apps/nucleo/brainpool"
)

// Lo de ../brainpool/testdata lo hicieron otros: OpenSSL emitió la autoridad
// (brainpoolP384r1), el firmante (brainpoolP256r1) y el respondedor OCSP, y firmó
// las respuestas OCSP; pyHanko firmó el PDF (PAdES, ECDSA-SHA256) y lo valida él
// mismo como íntegro y de confianza.
const dirBrainpool = "../brainpool/testdata/"

func certificadoBrainpool(t *testing.T, nombre string) *x509.Certificate {
	t.Helper()
	b, err := os.ReadFile(dirBrainpool + nombre)
	if err != nil {
		t.Fatal(err)
	}
	bloque, _ := pem.Decode(b)
	c, err := brainpool.ParseCertificate(bloque.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestFirmaBrainpoolDePyHanko(t *testing.T) {
	datos, err := os.ReadFile(dirBrainpool + "pyhanko-p256.pdf")
	if err != nil {
		t.Fatal(err)
	}
	anclas := x509.NewCertPool()
	anclas.AddCert(certificadoBrainpool(t, "autoridad-p384.crt"))

	verificar := func(t *testing.T, datos []byte, opts OpcionesVerificacion) FirmaVerificada {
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

	f := verificar(t, datos, OpcionesVerificacion{Anclas: anclas})
	if f.Tipo != "pades" || !f.Integra || f.Confianza != ConfianzaConfiable || f.Veredicto != VeredictoValida {
		t.Fatalf("tipo %q, íntegra %v, confianza %q, veredicto %q, motivos %v", f.Tipo, f.Integra, f.Confianza, f.Veredicto, f.Motivos)
	}
	if f.Firmante == nil || f.Firmante.Sujeto != "Firmante brainpoolP256r1" || len(f.Cadena) != 2 ||
		f.Cadena[1].Sujeto != "Autoridad brainpool de prueba" {
		t.Fatalf("firmante %+v, cadena %+v", f.Firmante, f.Cadena)
	}

	// Sin anclas sigue siendo íntegra: lo que falta es saber de quién fiarse.
	if f := verificar(t, datos, OpcionesVerificacion{}); !f.Integra || f.Confianza != ConfianzaSinAnclas {
		t.Fatalf("sin anclas: íntegra %v, confianza %q", f.Integra, f.Confianza)
	}

	// Una letra cambiada en la página firmada rompe la firma.
	alterado := bytes.Replace(datos, []byte("Firmado con"), []byte("Firmado sin"), 1)
	if bytes.Equal(alterado, datos) {
		t.Fatal("el texto de la página no está donde se esperaba")
	}
	if f := verificar(t, alterado, OpcionesVerificacion{Anclas: anclas}); f.Integra || f.Veredicto != VeredictoInvalida {
		t.Fatalf("alterado: íntegra %v, veredicto %q", f.Integra, f.Veredicto)
	}
}

// TestOCSPDeUnRespondedorBrainpool: el paquete ocsp lee los certificados de la
// respuesta con x509 y la rechaza entera si el respondedor usa una curva Brainpool.
func TestOCSPDeUnRespondedorBrainpool(t *testing.T) {
	ca := certificadoBrainpool(t, "autoridad-p384.crt")
	firmante := certificadoBrainpool(t, "firmante-p256.crt")
	respondedor := certificadoBrainpool(t, "respondedor-p256.crt")
	for nombre, quien := range map[string]*x509.Certificate{"directo": ca, "delegado": respondedor} {
		t.Run(nombre, func(t *testing.T) {
			der, err := os.ReadFile(dirBrainpool + "ocsp-" + nombre + ".der")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := ocsp.ParseResponseForCert(der, firmante, nil); err == nil {
				t.Fatal("el paquete ocsp ya lee esto solo: ocspSinCertificados sobra")
			}
			r, err := ocspDelEmisor(der, firmante, ca)
			if err != nil {
				t.Fatalf("no se lee: %v", err)
			}
			if r.Status != ocsp.Good || !r.Certificate.Equal(quien) {
				t.Fatalf("estado %d, respondedor %v", r.Status, r.Certificate.Subject)
			}
			if !ocspDeAlguno(der, []*x509.Certificate{firmante}) {
				t.Fatal("la LTV no la reconoce como del firmante")
			}
			// De otro emisor no vale, aunque esté bien firmada.
			if _, err := ocspDelEmisor(der, firmante, respondedor); err == nil {
				t.Fatal("vale como respuesta de quien no la emitió")
			}
			// Y con la firma alterada, tampoco.
			_, certs := ocspSinCertificados(der)
			falsa := bytes.Clone(der)
			i := bytes.Index(falsa, certs[0].Raw) - 10
			falsa[i] ^= 1
			if _, err := ocspDelEmisor(falsa, firmante, ca); err == nil {
				t.Fatal("una respuesta con la firma alterada pasa por buena")
			}
		})
	}
}
