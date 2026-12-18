// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cms

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"math/big"
	"testing"
	"time"
)

// firmaDePrueba devuelve una firma desprendida buena hecha con Sign y sus piezas
// ya abiertas, para retocarlas como las emiten otros firmadores.
func firmaDePrueba(t *testing.T, contenido []byte) (signedData, *x509.Certificate) {
	t.Helper()
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	plantilla := &x509.Certificate{
		SerialNumber: big.NewInt(77), Subject: pkix.Name{CommonName: "Firmante de prueba"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, SubjectKeyId: []byte{1, 2, 3, 4, 5, 6, 7, 8},
	}
	der, err := x509.CreateCertificate(rand.Reader, plantilla, plantilla, &clave.PublicKey, clave)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	firma, err := Sign(clave, []*x509.Certificate{cert}, contenido)
	if err != nil {
		t.Fatal(err)
	}
	sd, err := signedDataDe(firma)
	if err != nil {
		t.Fatal(err)
	}
	return sd, cert
}

func empaquetar(t *testing.T, sd signedData) []byte {
	t.Helper()
	dentro, err := asn1.Marshal(sd)
	if err != nil {
		t.Fatal(err)
	}
	der, err := asn1.Marshal(contentInfo{
		ContentType: oidSignedData,
		Content:     asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: dentro},
	})
	if err != nil {
		t.Fatal(err)
	}
	return der
}

// El firmante puede venir identificado por su subjectKeyIdentifier en lugar de por
// emisor y serie (RFC 5652 §5.3). Antes se rechazaba sin mirar.
func TestFirmantePorIdentificadorDeClave(t *testing.T) {
	contenido := []byte("contenido firmado")
	sd, cert := firmaDePrueba(t, contenido)
	sd.SignerInfos[0].Version = 3
	sd.SignerInfos[0].SID = asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, Bytes: cert.SubjectKeyId}
	sig, err := Inspect(empaquetar(t, sd), contenido)
	if err != nil {
		t.Fatalf("firma con subjectKeyIdentifier: %v", err)
	}
	if !sig.Signer.Equal(cert) {
		t.Fatal("el firmante no es el del identificador")
	}

	sd.SignerInfos[0].SID = asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, Bytes: []byte{9, 9, 9}}
	if _, err := Inspect(empaquetar(t, sd), contenido); err == nil {
		t.Fatal("un identificador que no es de ningún certificado tiene que fallar")
	}
}

// Un certificado de atributos o uno ilegible entre los incrustados no impide leer
// el del firmante: lo traen autoridades de sellado reales y tumbaba el sello.
func TestCertificadosQueNoSonX509SeSaltan(t *testing.T) {
	contenido := []byte("contenido firmado")
	sd, cert := firmaDePrueba(t, contenido)
	deAtributos, _ := asn1.Marshal(asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 1, IsCompound: true, Bytes: []byte{0x02, 0x01, 0x01}})
	roto, _ := asn1.Marshal(asn1.RawValue{Class: asn1.ClassUniversal, Tag: asn1.TagSequence, IsCompound: true, Bytes: []byte{0x02, 0x01, 0x01}})
	sd.Certificates = asn1.RawValue{
		Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true,
		Bytes: bytes.Join([][]byte{deAtributos, roto, cert.Raw}, nil),
	}
	sig, err := Inspect(empaquetar(t, sd), contenido)
	if err != nil {
		t.Fatalf("con un certificado de atributos delante: %v", err)
	}
	if len(sig.Certificates) != 1 || !sig.Signer.Equal(cert) {
		t.Fatalf("certificados leídos: %d", len(sig.Certificates))
	}

	// Si el ilegible es el único, el error lo dice en vez de «no viene en la firma».
	sd.Certificates.Bytes = roto
	if _, err := Inspect(empaquetar(t, sd), contenido); err == nil || !bytes.Contains([]byte(err.Error()), []byte("no se pueden leer")) {
		t.Fatalf("error = %v", err)
	}
}

// Los datos de revocación que la firma trae en su campo crls salen aparte: las CRL
// tal cual y las respuestas OCSP de dentro de su envoltorio (RFC 5940).
func TestRevocacionDelCampoCRLs(t *testing.T) {
	contenido := []byte("contenido firmado")
	sd, _ := firmaDePrueba(t, contenido)
	crl, _ := asn1.Marshal(asn1.RawValue{Class: asn1.ClassUniversal, Tag: asn1.TagSequence, IsCompound: true, Bytes: []byte{0x02, 0x01, 0x07}})
	respuesta, _ := asn1.Marshal(asn1.RawValue{Class: asn1.ClassUniversal, Tag: asn1.TagSequence, IsCompound: true, Bytes: []byte{0x0a, 0x01, 0x00}})
	formato, _ := asn1.Marshal(oidOCSPEnCRLs)
	otro, _ := asn1.Marshal(asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 1, IsCompound: true, Bytes: append(formato, respuesta...)})
	ajeno, _ := asn1.Marshal(asn1.ObjectIdentifier{1, 2, 3, 4})
	desconocido, _ := asn1.Marshal(asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 1, IsCompound: true, Bytes: append(ajeno, respuesta...)})
	sd.CRLs = asn1.RawValue{
		Class: asn1.ClassContextSpecific, Tag: 1, IsCompound: true,
		Bytes: bytes.Join([][]byte{crl, otro, desconocido}, nil),
	}
	sig, err := Inspect(empaquetar(t, sd), contenido)
	if err != nil {
		t.Fatal(err)
	}
	if len(sig.CRLs) != 1 || !bytes.Equal(sig.CRLs[0], crl) {
		t.Fatalf("CRLs = %x", sig.CRLs)
	}
	if len(sig.OCSPs) != 1 || !bytes.Equal(sig.OCSPs[0], respuesta) {
		t.Fatalf("OCSPs = %x", sig.OCSPs)
	}
}

// adbe-revocationInfoArchival: lo que Acrobat guarda como atributo firmado.
func TestRevocacionArchivadaDeAdobe(t *testing.T) {
	crl, _ := asn1.Marshal(asn1.RawValue{Class: asn1.ClassUniversal, Tag: asn1.TagSequence, IsCompound: true, Bytes: []byte{0x02, 0x01, 0x07}})
	respuesta, _ := asn1.Marshal(asn1.RawValue{Class: asn1.ClassUniversal, Tag: asn1.TagSequence, IsCompound: true, Bytes: []byte{0x0a, 0x01, 0x00}})
	archivo, err := asn1.Marshal(struct {
		CRL  []asn1.RawValue `asn1:"explicit,optional,tag:0"`
		OCSP []asn1.RawValue `asn1:"explicit,optional,tag:1"`
	}{CRL: []asn1.RawValue{{FullBytes: crl}}, OCSP: []asn1.RawValue{{FullBytes: respuesta}, {FullBytes: respuesta}}})
	if err != nil {
		t.Fatal(err)
	}
	crls, ocsps := revocacionArchivada([]attribute{{
		Type:   oidRevocacionArchivada,
		Values: asn1.RawValue{Class: asn1.ClassUniversal, Tag: asn1.TagSet, IsCompound: true, Bytes: archivo},
	}})
	if len(crls) != 1 || !bytes.Equal(crls[0], crl) || len(ocsps) != 2 || !bytes.Equal(ocsps[1], respuesta) {
		t.Fatalf("crls=%x ocsps=%x", crls, ocsps)
	}
	if c, o := revocacionArchivada(nil); c != nil || o != nil {
		t.Fatal("sin el atributo no hay nada que sacar")
	}
}

// El camino estricto sigue sin SHA-1; el de lo recibido lo admite.
func TestSHA1SoloEnLoRecibido(t *testing.T) {
	if _, err := resumenDe(oidSHA1, false); err == nil {
		t.Fatal("el camino estricto no debe admitir SHA-1")
	}
	if h, err := resumenDe(oidSHA1, true); err != nil || h.Size() != 20 {
		t.Fatalf("lo recibido con SHA-1: %v", err)
	}
	if _, err := resumenDe(asn1.ObjectIdentifier{1, 2, 840, 113549, 2, 5}, true); err == nil {
		t.Fatal("MD5 no se admite ni en lo recibido")
	}
}
