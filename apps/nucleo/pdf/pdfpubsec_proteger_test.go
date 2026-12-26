// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/pkcs12"
)

// destinatarioDePrueba es un `.p12` de prueba con su contraseña y su certificado.
type destinatarioDePrueba struct {
	p12   []byte
	clave string
	cert  *x509.Certificate
}

func destinatarioDe(t *testing.T, ruta, clave string) destinatarioDePrueba {
	t.Helper()
	p12, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	cadena, _, err := pkcs12.Leer(p12, clave)
	if err != nil {
		t.Fatal(err)
	}
	return destinatarioDePrueba{p12: p12, clave: clave, cert: cadena[0]}
}

// pemsDe son varios certificados en un PEM, como llega el campo `certificados`.
func pemsDe(certs ...*x509.Certificate) string {
	var b strings.Builder
	for _, c := range certs {
		b.Write(pemDe(c))
	}
	return b.String()
}

// Lo protegido con certificado solo lo abren sus destinatarios, cada uno con su
// `.p12`, y se lee lo mismo que antes; sin certificado se pide el certificado, y
// con uno que no es destinatario se dice eso. Eva tiene un certificado de curva
// elíptica: su sobre es un acuerdo ECDH, en el mismo documento que los RSA.
func TestProtegerConCertificado(t *testing.T) {
	ana := destinatarioDe(t, "../pkcs12/testdata/moderno.p12", "secreta")
	luis := destinatarioDe(t, "testdata/pubsec/PDFBOX-5249.p12", "")
	eva := destinatarioDe(t, "../pkcs12/testdata/curva.p12", "secreta")
	otro := destinatarioDe(t, "testdata/pubsec/PDFBOX-4421-keystore.pfx", "w!z%C*F-JaNdRgUk")

	protegido, err := ProtegerConCertificadoPDF(contratoDePrueba(t), OpcionesCertificado{
		Destinatarios: []*x509.Certificate{ana.cert, luis.cert, eva.cert},
		Permitir:      PermisosTodos(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(protegido, []byte("Contrato confidencial")) {
		t.Fatal("el texto sigue en claro dentro del PDF protegido")
	}
	if _, err := LeerPDF(protegido); !errors.Is(err, ErrPDFCertificadoNecesario) {
		t.Fatalf("sin certificado: %v", err)
	}
	for _, d := range []destinatarioDePrueba{ana, luis, eva} {
		ficha, err := FichaDeCertificadoPDF(protegido, CertificadoApertura{PKCS12: d.p12, ClaveDelPKCS12: d.clave})
		if err != nil {
			t.Fatalf("%s: %v", d.cert.Subject.CommonName, err)
		}
		doc, err := LeerPDFConClave(protegido, ficha)
		if err != nil {
			t.Fatal(err)
		}
		texto, err := doc.TextoPlano(0)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(texto, "Contrato confidencial") {
			t.Errorf("%s lee %q", d.cert.Subject.CommonName, texto)
		}
		if doc.PermisosDelDocumento().SoloConClaveDeDueno {
			t.Errorf("con todo permitido se le aplican permisos: %+v", doc.PermisosDelDocumento())
		}
	}
	_, err = FichaDeCertificadoPDF(protegido, CertificadoApertura{PKCS12: otro.p12, ClaveDelPKCS12: otro.clave})
	if !errors.Is(err, ErrPDFCertificadoAjeno) {
		t.Errorf("quien no es destinatario: %v", err)
	}

	// Lo que dice el /Encrypt: certificado, V5 con AES-256 y sin /P (los permisos van
	// en el sobre), como lo escriben Acrobat y PDFBox.
	d, _, err := leerEstructura(protegido)
	if err != nil {
		t.Fatal(err)
	}
	enc, _ := d.resolver(d.trailer["Encrypt"]).(pdfDict)
	cf, _ := d.resolver(enc["CF"]).(pdfDict)
	filtro, _ := d.resolver(cf["DefaultCryptFilter"]).(pdfDict)
	if enc["Filter"] != pdfName("Adobe.PubSec") || enc["SubFilter"] != pdfName("adbe.pkcs7.s5") ||
		enc["V"] != int64(5) || enc["P"] != nil || filtro["CFM"] != pdfName("AESV3") {
		t.Errorf("/Encrypt %v", enc)
	}
}

// Los permisos que se eligen van en el sobre y aplican al abrirlo, como con la
// contraseña de usuario.
func TestProtegerConCertificadoLosPermisosViajan(t *testing.T) {
	ana := destinatarioDe(t, "../pkcs12/testdata/moderno.p12", "secreta")
	permitir := PermisosTodos()
	permitir.Imprimir, permitir.Copiar = false, false
	protegido, err := ProtegerConCertificadoPDF(contratoDePrueba(t), OpcionesCertificado{
		Destinatarios: []*x509.Certificate{ana.cert}, Permitir: permitir,
	})
	if err != nil {
		t.Fatal(err)
	}
	ficha, err := FichaDeCertificadoPDF(protegido, CertificadoApertura{PKCS12: ana.p12, ClaveDelPKCS12: ana.clave})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := LeerPDFConClave(protegido, ficha)
	if err != nil {
		t.Fatal(err)
	}
	if p := doc.PermisosDelDocumento(); p.Imprimir || p.Copiar || !p.Modificar || !p.SoloConClaveDeDueno {
		t.Errorf("permisos %+v", p)
	}
}

// La operación compartida (servicio, edición local y dispositivo) con el campo
// `certificados` en PEM, y sus rechazos con el código que la pantalla traduce.
func TestOperacionProtegerConCertificado(t *testing.T) {
	ana := destinatarioDe(t, "../pkcs12/testdata/moderno.p12", "secreta")
	eva := destinatarioDe(t, "../pkcs12/testdata/curva.p12", "secreta")
	r, err := ApplyProtectionOperation(contratoDePrueba(t), map[string]string{
		"op": "proteger", "certificados": pemsDe(ana.cert, eva.cert), "permisos": "imprimir,copiar,modificar,anotar,rellenar,ensamblar",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []destinatarioDePrueba{ana, eva} {
		if _, err := FichaDeCertificadoPDF(r.Data, CertificadoApertura{PKCS12: d.p12, ClaveDelPKCS12: d.clave}); err != nil {
			t.Fatalf("lo protegido por la operación no lo abre %s: %v", d.cert.Subject.CommonName, err)
		}
	}

	// Ed25519 solo firma: no cifra ni acuerda claves.
	pub, clave, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	plantilla := &x509.Certificate{
		SerialNumber: big.NewInt(7), Subject: pkix.Name{CommonName: "solo firma"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, plantilla, plantilla, pub, clave)
	if err != nil {
		t.Fatal(err)
	}
	firma, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		que, quiero string
		campos      map[string]string
	}{
		{"contraseña y certificados", "bad_request", map[string]string{"op": "proteger", "certificados": pemsDe(ana.cert), "usuario": "x"}},
		{"un PEM roto", "pdf_recipient_unusable", map[string]string{"op": "proteger", "certificados": "-----BEGIN CERTIFICATE-----\nAAAA\n-----END CERTIFICATE-----\n"}},
		// Cada destinatario es un sobre con su RSA: el número tiene techo.
		{"demasiados", "pdf_recipient_unusable", map[string]string{"op": "proteger", "certificados": strings.Repeat(pemsDe(ana.cert), maxDestinatariosAlProteger+1)}},
	} {
		_, err := ApplyProtectionOperation(contratoDePrueba(t), c.campos)
		if got := DescribeOperationError(err).Code; got != c.quiero {
			t.Errorf("%s: %v → %q, quería %q", c.que, err, got, c.quiero)
		}
	}
	_, err = ApplyProtectionOperation(contratoDePrueba(t), map[string]string{"op": "proteger", "certificados": pemsDe(ana.cert, firma)})
	if f := DescribeOperationError(err); f.Code != "pdf_recipient_unusable" || f.Status != 422 {
		t.Errorf("un destinatario Ed25519: %v → %+v", err, f)
	}
}

// El /Size del tráiler cuenta TODOS los objetos, el /Encrypt incluido, como la
// tabla xref: con uno menos, pyHanko no abría ningún documento protegido.
func TestElTrailerDeLoProtegidoCuentaElEncrypt(t *testing.T) {
	ana := destinatarioDe(t, "../pkcs12/testdata/moderno.p12", "secreta")
	conClave, err := ProtegerPDF(contratoDePrueba(t), OpcionesProteccion{ContrasenaUsuario: "x", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	conCert, err := ProtegerConCertificadoPDF(contratoDePrueba(t), OpcionesCertificado{
		Destinatarios: []*x509.Certificate{ana.cert}, Permitir: PermisosTodos(),
	})
	if err != nil {
		t.Fatal(err)
	}
	for nombre, b := range map[string][]byte{"contraseña": conClave, "certificado": conCert} {
		m := regexp.MustCompile(`xref\n0 (\d+)\n`).FindSubmatch(b)
		if m == nil {
			t.Fatalf("%s: sin tabla xref", nombre)
		}
		entradas, _ := strconv.Atoi(string(m[1]))
		d, _, err := leerEstructura(b)
		if err != nil {
			t.Fatal(err)
		}
		if size, _ := d.trailer["Size"].(int64); int(size) != entradas {
			t.Errorf("%s: /Size %d y la xref tiene %d entradas", nombre, size, entradas)
		}
	}
}

// En el dispositivo (wasm) la sesión filtra los campos que llegan del host: sin
// `certificados` en su lista, proteger con certificado se quedaría en «falta una
// contraseña».
func TestDeviceSessionProtegeConCertificado(t *testing.T) {
	ana := destinatarioDe(t, "../pkcs12/testdata/moderno.p12", "secreta")
	s := NewDeviceSession()
	id, _ := abrirEnSesion(t, s, bytesDePrueba("Contrato confidencial"))
	r, err := s.Protect(id, map[string]string{"op": "proteger", "certificados": pemsDe(ana.cert), "permisos": "imprimir"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := FichaDeCertificadoPDF(r.Data, CertificadoApertura{PKCS12: ana.p12, ClaveDelPKCS12: ana.clave}); err != nil {
		t.Fatalf("lo protegido en el dispositivo no lo abre su destinataria: %v", err)
	}
}

// Un sobre dirigido a nuestro certificado que no se abre —aquí, con un cifrado de
// contenido que no se conoce— es cosa del documento: se dice «cifrado que no se
// admite», no que el certificado no sirva para firmar, que es lo que contaba la
// pantalla cuando el fallo llegaba envuelto en ErrCertificadoNoUsable.
//
// VISTO EN ROJO: con el fallo envuelto otra vez en ErrCertificadoNoUsable, el
// código sale pdf_recipient_unusable.
func TestUnSobreQueNoSeAbreEsDelDocumento(t *testing.T) {
	luis := destinatarioDe(t, "testdata/pubsec/PDFBOX-5249.p12", "")
	protegido, err := ProtegerConCertificadoPDF(contratoDePrueba(t), OpcionesCertificado{
		Destinatarios: []*x509.Certificate{luis.cert},
		Permitir:      PermisosTodos(),
	})
	if err != nil {
		t.Fatal(err)
	}
	// El sobre va en hexadecimal; el OID de AES-256-CBC (2.16.840.1.101.3.4.1.42)
	// pasa a ser el de AES-256-OFB (…1.43), que no se admite.
	aes256 := []byte("060960864801650304012A")
	if n := bytes.Count(protegido, aes256); n != 1 {
		t.Fatalf("el OID del cifrado aparece %d veces", n)
	}
	raro := bytes.Replace(protegido, aes256, []byte("060960864801650304012B"), 1)

	_, err = FichaDeCertificadoPDF(raro, CertificadoApertura{PKCS12: luis.p12, ClaveDelPKCS12: luis.clave})
	if !errors.Is(err, ErrPDFCifrado) || errors.Is(err, ErrCertificadoNoUsable) {
		t.Fatalf("un sobre con un cifrado desconocido: %v", err)
	}
	if got := DescribeUnlockError(err, "x.pdf").Code; got != "pdf_encryption_unsupported" {
		t.Errorf("%v → %q", err, got)
	}
}
