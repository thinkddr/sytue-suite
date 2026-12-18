// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cms

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"errors"
	"math/big"
	"os"
	"testing"
)

// TestClaveRSACortaDeOpenSSL: OpenSSL firma con una clave RSA de 512 bits (testdata,
// con SHA-256 y con SHA-1, `openssl cms -sign`). crypto/rsa no la comprueba y antes
// salía «la firma no corresponde a lo firmado»; ahora se comprueba y se dice que es
// corta.
func TestClaveRSACortaDeOpenSSL(t *testing.T) {
	contenido, err := os.ReadFile("testdata/rsa512-contenido.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, md := range []string{"sha256", "sha1", "sinatributos"} {
		t.Run(md, func(t *testing.T) {
			der, err := os.ReadFile("testdata/rsa512-" + md + ".p7s")
			if err != nil {
				t.Fatal(err)
			}
			sig, err := InspectRecibida(der, contenido)
			if err != nil {
				t.Fatalf("no se lee: %v", err)
			}
			// «sinatributos» es `openssl cms -noattr`: la firma va sobre el contenido.
			if !sig.ClaveCorta || !sig.Debil() || sig.ResumenDebil != (md == "sha1") ||
				sig.SinAtributosFirmados != (md == "sinatributos") {
				t.Fatalf("corta %v, débil %v, resumen débil %v, sin atributos %v",
					sig.ClaveCorta, sig.Debil(), sig.ResumenDebil, sig.SinAtributosFirmados)
			}
			if sig.Signer.Subject.CommonName != "Firmante RSA 512" {
				t.Fatalf("firmante %q", sig.Signer.Subject.CommonName)
			}
			// Con otro contenido o con la firma tocada, no corresponde.
			otro := bytes.Replace(contenido, []byte("512"), []byte("513"), 1)
			if _, err := InspectRecibida(der, otro); !errors.Is(err, ErrNoCorresponde) {
				t.Fatalf("otro contenido: %v", err)
			}
			falsa := bytes.Clone(der)
			falsa[len(falsa)-5] ^= 1
			if _, err := InspectRecibida(falsa, contenido); !errors.Is(err, ErrNoCorresponde) {
				t.Fatalf("firma tocada: %v", err)
			}
			// Y lo que no es lo recibido (lo que la suite emite o acepta) la sigue
			// rechazando.
			if md == "sha256" {
				if _, err := Inspect(der, contenido); err == nil {
					t.Fatal("Inspect acepta una clave de 512 bits")
				}
			}
		})
	}
}

// TestClaveRSACortaConUnExponenteQueNoVale: con e = 1 la firma es el mensaje mismo.
// Sin la comprobación del exponente, cualquiera fabricaría una que cuadra.
func TestClaveRSACortaConUnExponenteQueNoVale(t *testing.T) {
	n, _ := new(big.Int).SetString("C4F3B1D7E2A95F6083C1D7E2A95F6083C1D7E2A95F6083C1D7E2A95F6083C1D7E2A95F6083C1D7E2A95F6083C1D7E2A95F6083C1D7E2A95F6083C1D7E2A95F61", 16)
	resumen := sha256.Sum256([]byte("lo que sea"))
	k := (n.BitLen() + 7) / 8
	t2 := append(append([]byte(nil), prefijosDigestInfo[crypto.SHA256]...), resumen[:]...)
	em := make([]byte, k)
	em[1] = 1
	for i := 2; i < k-len(t2)-1; i++ {
		em[i] = 0xFF
	}
	copy(em[k-len(t2):], t2)
	// Con e = 1, s = EM «verifica»: es justo lo que se tiene que rechazar.
	if _, err := VerifyPKCS1v15Recibida(&rsa.PublicKey{N: n, E: 1}, crypto.SHA256, resumen[:], em); err == nil {
		t.Fatal("con e = 1 se acepta una firma que es el mensaje")
	}
	if _, err := VerifyPKCS1v15Recibida(&rsa.PublicKey{N: n, E: 4}, crypto.SHA256, resumen[:], em); err == nil {
		t.Fatal("se acepta un exponente par")
	}
}

// claveCorta fabrica a mano una clave RSA de `bits` bits (rsa.GenerateKey ya no da
// menos de 1024) y firma de libro con ella.
func claveCorta(t *testing.T, bits int) (*rsa.PublicKey, func(h crypto.Hash, resumen []byte) []byte) {
	t.Helper()
	e, uno := big.NewInt(65537), big.NewInt(1)
	for {
		p, err := rand.Prime(rand.Reader, bits/2)
		if err != nil {
			t.Fatal(err)
		}
		q, err := rand.Prime(rand.Reader, bits/2)
		if err != nil {
			t.Fatal(err)
		}
		n := new(big.Int).Mul(p, q)
		d := new(big.Int).ModInverse(e, new(big.Int).Mul(new(big.Int).Sub(p, uno), new(big.Int).Sub(q, uno)))
		if p.Cmp(q) == 0 || n.BitLen() != bits || d == nil {
			continue
		}
		firmar := func(h crypto.Hash, resumen []byte) []byte {
			k := (bits + 7) / 8
			t2 := append(append([]byte(nil), prefijosDigestInfo[h]...), resumen...)
			em := make([]byte, k)
			em[1] = 1
			for i := 2; i < k-len(t2)-1; i++ {
				em[i] = 0xFF
			}
			copy(em[k-len(t2):], t2)
			return new(big.Int).Exp(new(big.Int).SetBytes(em), d, n).FillBytes(make([]byte, k))
		}
		return &rsa.PublicKey{N: n, E: 65537}, firmar
	}
}

func TestVerifyPKCS1v15RecibidaDeLibro(t *testing.T) {
	pub, firmar := claveCorta(t, 512)
	for i := 0; ; i++ {
		resumen := sha256.Sum256([]byte{byte(i)})
		firma := firmar(crypto.SHA256, resumen[:])
		if corta, err := VerifyPKCS1v15Recibida(pub, crypto.SHA256, resumen[:], firma); err != nil || !corta {
			t.Fatalf("una firma buena: corta %v, %v", corta, err)
		}
		// La misma firma con otro resumen, o leída como SHA-1, no cuadra.
		otro := sha256.Sum256([]byte("otro"))
		if _, err := VerifyPKCS1v15Recibida(pub, crypto.SHA256, otro[:], firma); !errors.Is(err, ErrNoCorresponde) {
			t.Fatalf("otro resumen: %v", err)
		}
		// Firmado sobre un resumen recortado tampoco vale: el DigestInfo de SHA-256
		// dice 32 octetos, y crypto/rsa también lo rechaza.
		if _, err := VerifyPKCS1v15Recibida(pub, crypto.SHA256, resumen[:31], firmar(crypto.SHA256, resumen[:31])); err == nil {
			t.Fatal("se acepta un resumen de 31 octetos como SHA-256")
		}
		// Un cero delante es el mismo número, pero RFC 8017 pide k octetos justos.
		if _, err := VerifyPKCS1v15Recibida(pub, crypto.SHA256, resumen[:], append([]byte{0}, firma...)); err == nil {
			t.Fatal("se acepta una firma de k+1 octetos")
		}
		// s + n da lo mismo módulo n: tiene que ser s < n. Solo se puede probar si
		// s + n cabe en k octetos; si no, otra firma.
		mas := new(big.Int).Add(new(big.Int).SetBytes(firma), pub.N)
		if mas.BitLen() > 512 {
			if i > 200 {
				t.Fatal("ninguna firma deja probar s + n")
			}
			continue
		}
		if _, err := VerifyPKCS1v15Recibida(pub, crypto.SHA256, resumen[:], mas.FillBytes(make([]byte, 64))); err == nil {
			t.Fatal("se acepta s + n")
		}
		break
	}

	// Con una clave de 256 bits el DigestInfo de SHA-512 no cabe: se dice, sin
	// leer fuera del búfer.
	diminuta, _ := claveCorta(t, 256)
	resumen := sha512.Sum512([]byte("x"))
	if _, err := VerifyPKCS1v15Recibida(diminuta, crypto.SHA512, resumen[:], make([]byte, 32)); err == nil {
		t.Fatal("se acepta un DigestInfo que no cabe en la clave")
	}

	// Desde 1024 bits manda crypto/rsa, y no es corta.
	grande, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	r := sha256.Sum256([]byte("y"))
	firma, err := rsa.SignPKCS1v15(rand.Reader, grande, crypto.SHA256, r[:])
	if err != nil {
		t.Fatal(err)
	}
	if corta, err := VerifyPKCS1v15Recibida(&grande.PublicKey, crypto.SHA256, r[:], firma); err != nil || corta {
		t.Fatalf("1024 bits: corta %v, %v", corta, err)
	}
}
