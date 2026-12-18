// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/base64"
	"errors"
	"os"
	"strings"
	"testing"
)

// Los ficheros de testdata/pubsec son de los tests de Apache PDFBox (Apache-2.0,
// pdfbox/src/test/resources/org/apache/pdfbox/encryption), con sus keystores de
// prueba: los cifró otro (no PDFBox, dice su propio test) y los abre PDFBox, que
// comprueba el mismo texto que aquí.
//
//   - AESkeylength128.pdf: V4, AES-128, metadatos cifrados. Su keystore cifra el
//     certificado con RC2-40, como los que exporta Windows.
//   - AES256ExposedMeta.pdf: V5, AES-256 (SHA-256 en la derivación) y
//     /EncryptMetadata false en el filtro, no en el /Encrypt.
var casosPubSec = []struct {
	pdf, p12, clave, texto string
}{
	{"AESkeylength128.pdf", "PDFBOX-4421-keystore.pfx", "w!z%C*F-JaNdRgUk", "Key length: 128"},
	{"AES256ExposedMeta.pdf", "PDFBOX-5249.p12", "", "AES key length: 256 \nwith exposed Metadata"},
}

func leerPubSec(t *testing.T, nombre string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/pubsec/" + nombre)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func fichaDe(t *testing.T, pdf []byte, p12, clave string) string {
	t.Helper()
	ficha, err := FichaDeCertificadoPDF(pdf, CertificadoApertura{PKCS12: leerPubSec(t, p12), ClaveDelPKCS12: clave})
	if err != nil {
		t.Fatal(err)
	}
	return ficha
}

// Sin el certificado se pide el certificado (no una contraseña); con él, el
// documento se abre y se lee lo mismo que lee PDFBox.
func TestAbrirConCertificado(t *testing.T) {
	for _, c := range casosPubSec {
		t.Run(c.pdf, func(t *testing.T) {
			pdf := leerPubSec(t, c.pdf)
			_, err := LeerPDF(pdf)
			if !errors.Is(err, ErrPDFCertificadoNecesario) {
				t.Fatalf("sin ficha: %v", err)
			}
			if f := DescribeReadError(err, "x.pdf"); f.Code != "pdf_certificate_required" {
				t.Errorf("código %q", f.Code)
			}
			// Una contraseña cualquiera tampoco abre nada: no hay contraseña.
			if _, err := LeerPDFConClave(pdf, "w!z%C*F-JaNdRgUk"); !errors.Is(err, ErrPDFCertificadoNecesario) {
				t.Errorf("con una contraseña: %v", err)
			}

			ficha := fichaDe(t, pdf, c.p12, c.clave)
			d, err := LeerPDFConClave(pdf, ficha)
			if err != nil {
				t.Fatal(err)
			}
			texto, err := d.TextoPlano(0)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimSpace(texto); got != c.texto {
				t.Errorf("texto %q, quería %q", got, c.texto)
			}
			if p := d.PermisosDelDocumento(); p.SoloConClaveDeDueno {
				t.Errorf("el destinatario lo tiene todo permitido y se le aplican permisos: %+v", p)
			}
			// Desproteger escribe una copia que se abre sin nada.
			claro, err := DesprotegerPDF(d)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := LeerPDF(claro); err != nil {
				t.Errorf("la copia sin protección no se abre sola: %v", err)
			}
		})
	}
}

// La ficha abre su documento y ningún otro, aunque vaya al mismo certificado.
func TestLaFichaEsDeSuDocumento(t *testing.T) {
	a, b := casosPubSec[0], casosPubSec[1]
	ficha := fichaDe(t, leerPubSec(t, a.pdf), a.p12, a.clave)
	if _, err := LeerPDFConClave(leerPubSec(t, b.pdf), ficha); !errors.Is(err, ErrPDFCertificadoNecesario) {
		t.Errorf("la ficha de %s abrió %s: %v", a.pdf, b.pdf, err)
	}
	if _, err := LeerPDFConClave(leerPubSec(t, a.pdf), ficha[:len(ficha)-2]); !errors.Is(err, ErrPDFCertificadoNecesario) {
		t.Errorf("una ficha recortada: %v", err)
	}
}

// Los permisos son los del sobre de ese destinatario: con alguno quitado,
// aplican, como con la contraseña de usuario.
func TestLosPermisosSonLosDelDestinatario(t *testing.T) {
	c := casosPubSec[0]
	pdf := leerPubSec(t, c.pdf)
	ficha := fichaDe(t, pdf, c.p12, c.clave)
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(ficha, prefijoFichaCertificado))
	if err != nil {
		t.Fatal(err)
	}
	// /P sin imprimir (bit 3) ni copiar (bit 5).
	b[tamSemillaPubSec+3] &^= 1<<2 | 1<<4
	d, err := LeerPDFConClave(pdf, prefijoFichaCertificado+base64.RawURLEncoding.EncodeToString(b))
	if err != nil {
		t.Fatal(err)
	}
	p := d.PermisosDelDocumento()
	if p.Imprimir || p.Copiar || !p.Modificar || !p.SoloConClaveDeDueno {
		t.Errorf("permisos %+v", p)
	}
}

// Con un certificado que no es destinatario, se dice eso; con la contraseña mal
// del `.p12`, eso otro. Ninguno de los dos es «el PDF está roto».
func TestCertificadoAjenoOContrasenaMal(t *testing.T) {
	c := casosPubSec[0]
	pdf := leerPubSec(t, c.pdf)
	otro, err := os.ReadFile("../pkcs12/testdata/heredado.p12")
	if err != nil {
		t.Fatal(err)
	}
	_, err = FichaDeCertificadoPDF(pdf, CertificadoApertura{PKCS12: otro, ClaveDelPKCS12: "secreta"})
	if !errors.Is(err, ErrPDFCertificadoAjeno) || DescribeOperationError(err).Code != "pdf_certificate_not_recipient" {
		t.Errorf("certificado ajeno: %v", err)
	}
	_, err = FichaDeCertificadoPDF(pdf, CertificadoApertura{PKCS12: leerPubSec(t, c.p12), ClaveDelPKCS12: "otra"})
	if DescribeOperationError(err).Code != "pdf_certificate_password" {
		t.Errorf("contraseña del .p12 mal: %v → %q", err, DescribeOperationError(err).Code)
	}
	claro, err := os.ReadFile("testdata/pdf/sin-firmas.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := FichaDeCertificadoPDF(claro, CertificadoApertura{PKCS12: otro, ClaveDelPKCS12: "secreta"}); !errors.Is(err, ErrPDFSinCertificado) {
		t.Errorf("un PDF sin cifrar: %v", err)
	}
}

// La operación compartida (servicio, edición local, dispositivo) con los campos
// de la firma, y sus errores con el código que la pantalla traduce.
func TestOperacionAbrirConCertificado(t *testing.T) {
	c := casosPubSec[1]
	pdf := leerPubSec(t, c.pdf)
	ficha, err := UnlockWithCertificate(pdf, map[string][]byte{"pkcs12": leerPubSec(t, c.p12)}, map[string]string{"clave_p12": c.clave})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LeerPDFConClave(pdf, ficha); err != nil {
		t.Errorf("la ficha de la operación no abre: %v", err)
	}
	casos := map[string]error{
		"bad_request": func() error { _, err := UnlockWithCertificate(pdf, nil, nil); return err }(),
		"pdf_not_pdf": func() error {
			_, err := UnlockWithCertificate([]byte("hola"), map[string][]byte{"pkcs12": leerPubSec(t, c.p12)}, nil)
			return err
		}(),
		"pdf_certificate_password": func() error {
			_, err := UnlockWithCertificate(pdf, map[string][]byte{"pkcs12": leerPubSec(t, c.p12)}, map[string]string{"clave_p12": "no"})
			return err
		}(),
		"pdf_certificate_not_recipient": func() error {
			_, err := UnlockWithCertificate(pdf, map[string][]byte{"pkcs12": leerPubSec(t, casosPubSec[0].p12)}, map[string]string{"clave_p12": casosPubSec[0].clave})
			return err
		}(),
	}
	for quiero, err := range casos {
		if got := DescribeUnlockError(err, "x.pdf").Code; got != quiero {
			t.Errorf("%v → %q, quería %q", err, got, quiero)
		}
	}
}
