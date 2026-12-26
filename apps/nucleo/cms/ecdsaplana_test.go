// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cms

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"io"
	"math/big"
	"testing"
	"time"
)

// firmantePlano firma ECDSA y devuelve r ‖ s, como una tarjeta alemana; con `ancho`
// cada mitad lleva ese número de bytes en lugar del de la curva: la misma firma,
// escrita de otra manera.
type firmantePlano struct {
	*ecdsa.PrivateKey
	ancho int
}

func (f firmantePlano) Sign(r io.Reader, resumen []byte, _ crypto.SignerOpts) ([]byte, error) {
	rr, ss, err := ecdsa.Sign(r, f.PrivateKey, resumen)
	if err != nil {
		return nil, err
	}
	n := (f.Params().N.BitLen() + 7) / 8
	if f.ancho != 0 {
		n = f.ancho
	}
	return append(rr.FillBytes(make([]byte, n)), ss.FillBytes(make([]byte, n))...), nil
}

func certificadoDePrueba(t *testing.T, clave crypto.Signer) *x509.Certificate {
	t.Helper()
	plantilla := &x509.Certificate{
		SerialNumber: big.NewInt(9), Subject: pkix.Name{CommonName: "Tarjeta de prueba"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, plantilla, plantilla, clave.Public(), clave)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

// Una firma ECDSA «plana» (BSI TR-03111) se comprueba como cualquier otra. Antes se
// leía r ‖ s como DER y el documento salía manipulado. Con el resumen equivocado o
// una clave que no es de curva elíptica no se sabe comprobar; con otro largo, o
// sobre otro contenido, no corresponde.
func TestFirmaECDSAPlana(t *testing.T) {
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert := certificadoDePrueba(t, clave)
	contenido := []byte("firmado con una tarjeta")
	plana := func(arco int) asn1.ObjectIdentifier {
		return append(append(asn1.ObjectIdentifier{}, oidECDSAPlana...), arco)
	}
	firmar := func(firmante crypto.Signer, c *x509.Certificate, oid asn1.ObjectIdentifier) []byte {
		t.Helper()
		resumen := sha256.Sum256(contenido)
		attrs, err := signedAttributes(c, resumen[:], time.Now().UTC())
		if err != nil {
			t.Fatal(err)
		}
		out, err := firmarAtributos(firmante, []*x509.Certificate{c}, oid, attrs)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}

	buena := firmar(firmantePlano{PrivateKey: clave}, cert, plana(3))
	for nombre, inspeccionar := range map[string]func([]byte, []byte) (*Signature, error){
		"recibida": InspectRecibida, "propia": Inspect,
	} {
		sig, err := inspeccionar(buena, contenido)
		if err != nil || sig.Debil() {
			t.Fatalf("%s: %v", nombre, err)
		}
	}
	if _, err := InspectRecibida(buena, []byte("otro contenido")); !errors.Is(err, ErrNoCorresponde) {
		t.Fatalf("otro contenido: %v", err)
	}
	// Un cero de más delante de r y de s: los mismos números, otra firma. Si se
	// admitiera, una firma tendría varias formas.
	if _, err := InspectRecibida(firmar(firmantePlano{PrivateKey: clave, ancho: 33}, cert, plana(3)), contenido); !errors.Is(err, ErrNoCorresponde) {
		t.Fatalf("firma ancha: %v", err)
	}
	// Más corta que el orden de la curva: se parte sin reventar, y no cuadra.
	der, plana3, err := ecdsaPlanaADER(cert, algorithmIdentifier{Algorithm: plana(3)}, crypto.SHA256, []byte{1, 2, 3})
	if err != nil || !plana3 || ecdsa.VerifyASN1(&clave.PublicKey, make([]byte, 32), der) {
		t.Fatalf("firma de 3 bytes: %v %v", plana3, err)
	}
	// ecdsa-plain-SHA384 sobre un resumen SHA-256, y ecdsa-plain-RIPEMD160: no
	// se sabe comprobar, que no es lo mismo que «no corresponde».
	for _, arco := range []int{4, 6} {
		if _, err := InspectRecibida(firmar(firmantePlano{PrivateKey: clave}, cert, plana(arco)), contenido); err == nil || errors.Is(err, ErrNoCorresponde) {
			t.Fatalf("arco %d: %v", arco, err)
		}
	}
	// Una clave RSA no firma ECDSA.
	rsaClave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := InspectRecibida(firmar(rsaClave, certificadoDePrueba(t, rsaClave), plana(3)), contenido); err == nil ||
		errors.Is(err, ErrNoCorresponde) {
		t.Fatalf("RSA: %v", err)
	}
}
