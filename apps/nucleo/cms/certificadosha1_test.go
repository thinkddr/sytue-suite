// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cms

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // G505: el certificado se nombra por su SHA-1 como en la firma recibida
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"math/big"
	"testing"
	"time"
)

// Una firma con SHA-256 cuyo signing-certificate-v2 nombra el certificado por su
// SHA-1 (el firmador de ANF de 2010, pkcs7_sha1.pdf de las pruebas de DSS). Antes
// salía ilegible («algoritmo de resumen no admitido»): en lo recibido se comprueba
// y se marca débil; lo que la suite acepta la sigue rechazando.
func TestCertificadoNombradoConSHA1(t *testing.T) {
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	plantilla := &x509.Certificate{
		SerialNumber: big.NewInt(7), Subject: pkix.Name{CommonName: "Firmante de 2010"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, plantilla, plantilla, clave.Public(), clave)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	contenido := []byte("convenio de 2010")
	firmar := func(huella []byte) []byte {
		t.Helper()
		resumen := sha256.Sum256(contenido)
		attrs, err := signedAttributes(cert, resumen[:], time.Now().UTC())
		if err != nil {
			t.Fatal(err)
		}
		scv2, err := asn1.Marshal(signingCertificateV2{Certs: []essCertIDv2{{
			HashAlgorithm: algorithmIdentifier{Algorithm: oidSHA1, Parameters: asn1.NullRawValue},
			CertHash:      huella,
		}}})
		if err != nil {
			t.Fatal(err)
		}
		attrs[3] = attribute{Type: oidSigningCertV2, Values: set(scv2)}
		out, err := firmarAtributos(clave, []*x509.Certificate{cert}, oidECDSAWithSHA256, attrs)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}

	huella := sha1.Sum(cert.Raw) //nolint:gosec // G401: ver el import
	buena := firmar(huella[:])
	sig, err := InspectRecibida(buena, contenido)
	if err != nil {
		t.Fatalf("no se lee: %v", err)
	}
	if !sig.ResumenDebil || !sig.Debil() {
		t.Fatalf("resumen débil %v", sig.ResumenDebil)
	}
	if _, err := Inspect(buena, contenido); err == nil || errors.Is(err, ErrNoCorresponde) {
		t.Fatalf("Inspect la aceptó o la dio por manipulada: %v", err)
	}
	// Otro certificado: la atadura no cuadra.
	otra := huella
	otra[0] ^= 1
	if _, err := InspectRecibida(firmar(otra[:]), contenido); !errors.Is(err, ErrNoCorresponde) {
		t.Fatalf("otro certificado: %v", err)
	}
}
