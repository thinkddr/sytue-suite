// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cms

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"testing"
)

// TestExponenteGrandeDeOpenSSL: OpenSSL firma con una clave RSA-2048 de exponente
// 0x875D8FA3 (testdata, generar-exponente.sh). crypto/rsa no la mira —«public
// exponent too large»— y el verificador daba por manipulado un documento intacto.
// Ahora se comprueba, y no es débil: el exponente no lo es.
func TestExponenteGrandeDeOpenSSL(t *testing.T) {
	contenido, err := os.ReadFile("testdata/exponente-contenido.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, firma := range []string{"sha256", "pss", "sha1"} {
		t.Run(firma, func(t *testing.T) {
			der, err := os.ReadFile("testdata/exponente-" + firma + ".p7s")
			if err != nil {
				t.Fatal(err)
			}
			sig, err := InspectRecibida(der, contenido)
			if err != nil {
				t.Fatalf("no se lee: %v", err)
			}
			pub, _ := sig.Signer.PublicKey.(*rsa.PublicKey)
			if pub == nil || !exponenteGrande(pub) {
				t.Fatalf("la clave del fixture no tiene un exponente grande: %T", sig.Signer.PublicKey)
			}
			if sig.ClaveCorta || sig.Debil() != (firma == "sha1") {
				t.Fatalf("corta %v, débil %v", sig.ClaveCorta, sig.Debil())
			}
			otro := bytes.Replace(contenido, []byte("mayor"), []byte("menor"), 1)
			if _, err := InspectRecibida(der, otro); !errors.Is(err, ErrNoCorresponde) {
				t.Fatalf("otro contenido: %v", err)
			}
			falsa := bytes.Clone(der)
			falsa[len(falsa)-5] ^= 1
			if _, err := InspectRecibida(falsa, contenido); !errors.Is(err, ErrNoCorresponde) {
				t.Fatalf("firma tocada: %v", err)
			}
			if firma != "pss" {
				h := map[string]crypto.Hash{"sha256": crypto.SHA256, "sha1": crypto.SHA1}[firma]
				sd, _ := signedDataDe(der)
				si := sd.SignerInfos[0]
				corta, err := VerifyPKCS1v15Recibida(pub, h, resumir(h, retag(si.SignedAttrs.FullBytes, 0x31)), si.Signature)
				if err != nil || corta {
					t.Fatalf("VerifyPKCS1v15Recibida: corta %v, %v", corta, err)
				}
			}
			// Lo que la suite acepta también la admite, salvo con SHA-1.
			if _, err := Inspect(der, contenido); (err == nil) != (firma != "sha1") {
				t.Fatalf("Inspect: %v", err)
			}
		})
	}
}

// verificarPSSPropio exige la sal que declara la firma, el resumen de su largo y
// una firma del largo del módulo.
func TestPSSPropioRechazaLoQueNoCuadra(t *testing.T) {
	der, err := os.ReadFile("testdata/exponente-pss.p7s")
	if err != nil {
		t.Fatal(err)
	}
	sd, err := signedDataDe(der)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("testdata/exponente-firmante.crt")
	if err != nil {
		t.Fatal(err)
	}
	bloque, _ := pem.Decode(b)
	cert, err := x509.ParseCertificate(bloque.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	pub := cert.PublicKey.(*rsa.PublicKey)
	si := sd.SignerInfos[0]
	resumen := sha256.Sum256(retag(si.SignedAttrs.FullBytes, 0x31))
	if err := verificarPSSPropio(pub, crypto.SHA256, resumen[:], si.Signature, 32); err != nil {
		t.Fatalf("la buena: %v", err)
	}
	casos := map[string]func() error{
		"otra sal": func() error { return verificarPSSPropio(pub, crypto.SHA256, resumen[:], si.Signature, 20) },
		"sal sin sitio": func() error {
			return verificarPSSPropio(pub, crypto.SHA256, resumen[:], si.Signature, pub.Size())
		},
		"otro resumen": func() error {
			otro := sha256.Sum256([]byte("otro"))
			return verificarPSSPropio(pub, crypto.SHA256, otro[:], si.Signature, 32)
		},
		"resumen corto": func() error { return verificarPSSPropio(pub, crypto.SHA256, resumen[:31], si.Signature, 32) },
		"firma corta":   func() error { return verificarPSSPropio(pub, crypto.SHA256, resumen[:], si.Signature[1:], 32) },
		"firma ≥ n": func() error {
			return verificarPSSPropio(pub, crypto.SHA256, resumen[:], pub.N.FillBytes(make([]byte, pub.Size())), 32)
		},
	}
	for nombre, caso := range casos {
		if err := caso(); !errors.Is(err, ErrNoCorresponde) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	// Un exponente par o de 1 no es RSA.
	for _, e := range []int{1, 1 << 32} {
		mala := &rsa.PublicKey{N: pub.N, E: e}
		if err := verificarPSSPropio(mala, crypto.SHA256, resumen[:], si.Signature, 32); err == nil || errors.Is(err, ErrNoCorresponde) {
			t.Errorf("exponente %d: %v", e, err)
		}
	}
}

// claveDePrueba es una clave RSA con el exponente 0x875D8FA3 hecha en la prueba
// (no se guarda ninguna): N de 1028 bits, así que EM mide 129 bytes y sus 5 bits
// de la izquierda tienen que ser cero.
type claveDePrueba struct {
	pub *rsa.PublicKey
	d   *big.Int
}

func nuevaClaveDePrueba(t *testing.T) claveDePrueba {
	t.Helper()
	e := big.NewInt(2271055779)
	uno := big.NewInt(1)
	for {
		p, err := rand.Prime(rand.Reader, 512)
		if err != nil {
			t.Fatal(err)
		}
		q, err := rand.Prime(rand.Reader, 516)
		if err != nil {
			t.Fatal(err)
		}
		p1, q1 := new(big.Int).Sub(p, uno), new(big.Int).Sub(q, uno)
		lambda := new(big.Int).Div(new(big.Int).Mul(p1, q1), new(big.Int).GCD(nil, nil, p1, q1))
		if d := new(big.Int).ModInverse(e, lambda); d != nil {
			return claveDePrueba{pub: &rsa.PublicKey{N: new(big.Int).Mul(p, q), E: int(e.Int64())}, d: d}
		}
	}
}

// emPSS es EMSA-PSS-ENCODE (RFC 8017 §9.1.1) con SHA-256; `tocarDB` estropea DB
// antes de enmascararlo y `tocarEM`, el resultado.
func (k claveDePrueba) emPSS(resumen, sal []byte, tocarDB, tocarEM func([]byte)) []byte {
	emBits := k.pub.N.BitLen() - 1
	emLen, hLen := (emBits+7)/8, sha256.Size
	r := sha256.New()
	r.Write(make([]byte, 8))
	r.Write(resumen)
	r.Write(sal)
	h := r.Sum(nil)
	em := make([]byte, emLen)
	db := em[:emLen-hLen-1]
	db[len(db)-len(sal)-1] = 1
	copy(db[len(db)-len(sal):], sal)
	if tocarDB != nil {
		tocarDB(db)
	}
	for i, b := range mgf1(crypto.SHA256, h, len(db)) {
		db[i] ^= b
	}
	db[0] &= 0xff >> (8*emLen - emBits)
	copy(em[len(db):], h)
	em[emLen-1] = 0xbc
	if tocarEM != nil {
		tocarEM(em)
	}
	return em
}

// firmar es EM^d mod N, del largo del módulo; nil si EM no es menor que N.
func (k claveDePrueba) firmar(em []byte) []byte {
	m := new(big.Int).SetBytes(em)
	if m.Cmp(k.pub.N) >= 0 {
		return nil
	}
	return new(big.Int).Exp(m, k.d, k.pub.N).FillBytes(make([]byte, k.pub.Size()))
}

// Cada pieza de EM se comprueba: con una firma hecha con la clave de verdad, lo
// único que falla es lo que se ha estropeado.
func TestPSSPropioCadaComprobacion(t *testing.T) {
	k := nuevaClaveDePrueba(t)
	resumen := sha256.Sum256([]byte("contenido"))
	verifica := func(firma []byte) error {
		return verificarPSSPropio(k.pub, crypto.SHA256, resumen[:], firma, 32)
	}
	// Varias sales: el bit que limpia la máscara sale a 1 en la mayoría.
	for i := range 8 {
		sal := bytes.Repeat([]byte{byte(i)}, 32)
		if err := verifica(k.firmar(k.emPSS(resumen[:], sal, nil, nil))); err != nil {
			t.Fatalf("sal %d: la buena no verifica: %v", i, err)
		}
	}
	sal := bytes.Repeat([]byte{7}, 32)
	casos := map[string][]byte{
		"terminación": k.firmar(k.emPSS(resumen[:], sal, nil, func(em []byte) { em[len(em)-1] = 0xbd })),
		"relleno":     k.firmar(k.emPSS(resumen[:], sal, func(db []byte) { db[3] = 1 }, nil)),
		"separador":   k.firmar(k.emPSS(resumen[:], sal, func(db []byte) { db[len(db)-33] = 2 }, nil)),
		"H":           k.firmar(k.emPSS(resumen[:], sal, nil, func(em []byte) { em[len(em)-2] ^= 1 })),
		// La firma + N da lo mismo módulo N: sin exigir firma < N, una firma
		// tendría dos formas.
		"firma + n": new(big.Int).Add(new(big.Int).SetBytes(k.firmar(k.emPSS(resumen[:], sal, nil, nil))), k.pub.N).
			FillBytes(make([]byte, k.pub.Size())),
	}
	// Un bit de los que tienen que ser cero, encendido en una EM por lo demás
	// buena: la máscara lo apagaría y la firma pasaría. Hace falta que EM < N.
	for i := 0; casos["bit de más"] == nil && i < 256; i++ {
		otra := bytes.Repeat([]byte{byte(i)}, 32)
		casos["bit de más"] = k.firmar(k.emPSS(resumen[:], otra, nil, func(em []byte) {
			em[0] |= 1 << (k.pub.N.BitLen() - 1 - 8*(len(em)-1))
		}))
	}
	for nombre, firma := range casos {
		if firma == nil {
			t.Fatalf("%s: no se pudo firmar", nombre)
		}
		if err := verifica(firma); !errors.Is(err, ErrNoCorresponde) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
}
