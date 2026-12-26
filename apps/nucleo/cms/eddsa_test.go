// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cms

import (
	"bytes"
	"crypto"
	"crypto/x509"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"os"
	"testing"
)

// Lo de testdata/eddsa-* lo hicieron otros (generar-eddsa.sh): OpenSSL emitió la
// autoridad (Ed25519) y un firmante en cada curva, y pyHanko firmó con cada uno
// una firma CMS separada —SHA-512 con Ed25519, SHAKE256 de 512 bits con Ed448,
// como pide RFC 8419— y un PDF que él mismo da por válido.

func autoridadEdDSA(t *testing.T) *x509.Certificate {
	t.Helper()
	b, err := os.ReadFile("testdata/eddsa-autoridad.crt")
	if err != nil {
		t.Fatal(err)
	}
	bloque, _ := pem.Decode(b)
	c, err := x509.ParseCertificate(bloque.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestFirmasEdDSADePyHanko(t *testing.T) {
	contenido, err := os.ReadFile("testdata/eddsa-contenido.txt")
	if err != nil {
		t.Fatal(err)
	}
	anclas := x509.NewCertPool()
	anclas.AddCert(autoridadEdDSA(t))
	for _, curva := range []string{"ed25519", "ed448"} {
		t.Run(curva, func(t *testing.T) {
			der, err := os.ReadFile("testdata/eddsa-" + curva + ".p7s")
			if err != nil {
				t.Fatal(err)
			}
			// Lo recibido y lo de la suite: EdDSA no es débil.
			sig, err := InspectRecibida(der, contenido)
			if err != nil {
				t.Fatalf("no se lee: %v", err)
			}
			if sig.Signer.Subject.CommonName != "Firmante "+curva || sig.Debil() {
				t.Fatalf("firmante %q, débil %v", sig.Signer.Subject.CommonName, sig.Debil())
			}
			sig, err = Verify(der, contenido, x509.VerifyOptions{Roots: anclas})
			if err != nil {
				t.Fatalf("no se verifica: %v", err)
			}
			if len(sig.Chains) != 1 || len(sig.Chains[0]) != 2 {
				t.Fatalf("cadenas %d", len(sig.Chains))
			}
			// Con otro contenido o con la firma tocada, no corresponde.
			otro := bytes.Replace(contenido, []byte("EdDSA"), []byte("EdDSa"), 1)
			if _, err := InspectRecibida(der, otro); !errors.Is(err, ErrNoCorresponde) {
				t.Fatalf("otro contenido: %v", err)
			}
			falsa := bytes.Clone(der)
			falsa[len(falsa)-5] ^= 1
			if _, err := InspectRecibida(falsa, contenido); !errors.Is(err, ErrNoCorresponde) {
				t.Fatalf("firma tocada: %v", err)
			}
		})
	}
}

// TestEdDSAConOtroAlgoritmo: la firma tiene que ser del algoritmo de la clave. El
// OID de Ed25519 y el de Ed448 solo difieren en el último octeto.
func TestEdDSAConOtroAlgoritmo(t *testing.T) {
	contenido, err := os.ReadFile("testdata/eddsa-contenido.txt")
	if err != nil {
		t.Fatal(err)
	}
	for curva, cambio := range map[string][2][]byte{
		"ed25519": {{0x06, 0x03, 0x2b, 0x65, 0x70}, {0x06, 0x03, 0x2b, 0x65, 0x71}},
		"ed448":   {{0x06, 0x03, 0x2b, 0x65, 0x71}, {0x06, 0x03, 0x2b, 0x65, 0x70}},
	} {
		der, err := os.ReadFile("testdata/eddsa-" + curva + ".p7s")
		if err != nil {
			t.Fatal(err)
		}
		// El algoritmo de la firma es el último que aparece: el de la clave va antes,
		// en el certificado.
		i := bytes.LastIndex(der, cambio[0])
		mal := bytes.Clone(der)
		copy(mal[i:], cambio[1])
		if _, err := InspectRecibida(mal, contenido); err == nil || errors.Is(err, ErrNoCorresponde) {
			t.Fatalf("%s con el algoritmo de la otra curva: %v", curva, err)
		}
	}
}

// TestResumenSHAKE256: SHAKE256 solo con 512 bits de salida, que es lo que pide
// RFC 8419 (id-shake256-len con 512) o RFC 8702 (id-shake256 sin parámetros).
func TestResumenSHAKE256(t *testing.T) {
	entero := func(v int) asn1.RawValue {
		b, err := asn1.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return asn1.RawValue{FullBytes: b}
	}
	nulo := asn1.RawValue{FullBytes: []byte{0x05, 0x00}}
	for _, c := range []struct {
		nombre string
		alg    algorithmIdentifier
		vale   bool
	}{
		{"id-shake256-len 512", algorithmIdentifier{oidSHAKE256Len, entero(512)}, true},
		{"id-shake256", algorithmIdentifier{Algorithm: oidSHAKE256}, true},
		{"id-shake256-len 256", algorithmIdentifier{oidSHAKE256Len, entero(256)}, false},
		{"id-shake256-len sin largo", algorithmIdentifier{Algorithm: oidSHAKE256Len}, false},
		{"id-shake256-len con algo detrás", algorithmIdentifier{oidSHAKE256Len, asn1.RawValue{FullBytes: append(entero(512).FullBytes, 0)}}, false},
		// RFC 8702 pide los parámetros ausentes, pero Bouncy Castle pone NULL
		// (las firmas Ed448 de las pruebas de iText) y no cambia la salida.
		{"id-shake256 con NULL", algorithmIdentifier{oidSHAKE256, nulo}, true},
		{"id-shake256 con un entero", algorithmIdentifier{oidSHAKE256, entero(512)}, false},
	} {
		h, err := resumenDelFirmante(c.alg, true)
		if (err == nil) != c.vale || (c.vale && h != shake256de512) {
			t.Errorf("%s: %v, %v", c.nombre, h, err)
		}
	}
	if h, err := resumenDelFirmante(algorithmIdentifier{Algorithm: oidSHA256}, false); err != nil || h != crypto.SHA256 {
		t.Fatalf("SHA-256: %v, %v", h, err)
	}
	if len(resumir(shake256de512, []byte("x"))) != 64 {
		t.Fatal("SHAKE256 no da 64 octetos")
	}

	// Con SHAKE256 en el ed448 de pyHanko cambiado a 256 bits, la firma no se lee.
	contenido, err := os.ReadFile("testdata/eddsa-contenido.txt")
	if err != nil {
		t.Fatal(err)
	}
	der, err := os.ReadFile("testdata/eddsa-ed448.p7s")
	if err != nil {
		t.Fatal(err)
	}
	de512 := append(append([]byte(nil), oidSHAKE256LenDER...), 0x02, 0x02, 0x02, 0x00)
	if bytes.Count(der, de512) == 0 {
		t.Fatal("el resumen no está donde se esperaba")
	}
	mal := bytes.ReplaceAll(der, de512, append(append([]byte(nil), oidSHAKE256LenDER...), 0x02, 0x02, 0x01, 0x00))
	if _, err := InspectRecibida(mal, contenido); err == nil {
		t.Fatal("se lee con SHAKE256 de 256 bits")
	}
}

var oidSHAKE256LenDER = []byte{0x06, 0x09, 0x60, 0x86, 0x48, 0x01, 0x65, 0x03, 0x04, 0x02, 0x12}

// TestSHAKE256ConOtraClave: SHAKE256 no es un crypto.Hash de verdad; con RSA o
// ECDSA se dice que no se admite, sin que reviente nada.
func TestSHAKE256ConOtraClave(t *testing.T) {
	b, err := os.ReadFile("testdata/rsa512-sha256.p7s")
	if err != nil {
		t.Fatal(err)
	}
	sd, err := signedDataDe(b)
	if err != nil {
		t.Fatal(err)
	}
	si, signer, _, err := firmanteDe(sd)
	if err != nil {
		t.Fatal(err)
	}
	for _, legado := range []bool{false, true} {
		if err := comprobarValorDe(signer, si, shake256de512, []byte("x"), legado); err == nil {
			t.Fatalf("legado %v: RSA con SHAKE256 vale", legado)
		}
	}
}

// TestEdDSAConUnaClaveRSA: una firma que se dice EdDSA con una clave que no lo es
// es un error de formato, no «lo firmado no corresponde».
func TestEdDSAConUnaClaveRSA(t *testing.T) {
	b, err := os.ReadFile("testdata/rsa512-sha256.p7s")
	if err != nil {
		t.Fatal(err)
	}
	sd, err := signedDataDe(b)
	if err != nil {
		t.Fatal(err)
	}
	si, signer, _, err := firmanteDe(sd)
	if err != nil {
		t.Fatal(err)
	}
	for _, oid := range []asn1.ObjectIdentifier{oidEd25519, {1, 3, 101, 113}} {
		si.SignatureAlgorithm = algorithmIdentifier{Algorithm: oid}
		if err := comprobarValor(signer, si, crypto.SHA256, []byte("x")); err == nil || errors.Is(err, ErrNoCorresponde) {
			t.Fatalf("%v con una clave RSA: %v", oid, err)
		}
	}
}
