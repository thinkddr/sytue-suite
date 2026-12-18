// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ed448

import (
	"bytes"
	"crypto/sha3"
	"encoding/hex"
	"math/big"
	"slices"
	"testing"
)

func deHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// vectores: el primero es el «Blank» de RFC 8032 §7.4; los otros los firmó OpenSSL
// 3.0 (por python-cryptography) con una clave suya.
var vectores = []struct{ clave, mensaje, firma string }{
	{
		"5fd7449b59b461fd2ce787ec616ad46a1da1342485a70e1f8a0ea75d80e96778edf124769b46c7061bd6783df1e50f6cd1fa1abeafe8256180",
		"",
		"533a37f6bbe457251f023c0d88f976ae2dfb504a843e34d2074fd823d41a591f2b233f034f628281f2fd7a22ddd47d7828c59bd0a21bfd3980ff0d2028d4b18a9df63e006c5d1c2d345b925d8dc00b4104852db99ac5c7cdda8530a113a0f4dbb61149f05a7363268c71d95808ff2e652600",
	},
	{
		"266dcccedf823d6e23931dd363c028acf0105f5eb582a15dca327494e6c131a338c7d1dfe59777fc0bd2f9bf816e837097425661319ee87e80",
		"",
		"2058e453cdf972e6d2d3d1385b885f37b28cb3b4c3c27eff8dc9e27b8b781853e6ec4826b9805560513d075a1448312bd612e59fdf94d4e5806057b0d98a21c4526e9ad17bdf32285b0955e4b53b4e5c77ad11ccb534abf7ab1bd1d25139615f0fef888c97f04cb9340e9776208f4a883d00",
	},
	{
		"266dcccedf823d6e23931dd363c028acf0105f5eb582a15dca327494e6c131a338c7d1dfe59777fc0bd2f9bf816e837097425661319ee87e80",
		"616263",
		"5db6294450186ae472d9b62e93a1935ced9b2bddcb32c2bf6f990afd1c1083016ef4e9420c1ea34bf6e267619bd1169ad0c4101beddeae1a00dac8cf40e4596a3695d21714f642c2626481f882835067cb8dcc99bed6c29c18dc1202688672cf89471dfa2ecc8be1e2bf48e41ee745c41b00",
	},
	{
		"266dcccedf823d6e23931dd363c028acf0105f5eb582a15dca327494e6c131a338c7d1dfe59777fc0bd2f9bf816e837097425661319ee87e80",
		hex.EncodeToString(bytes.Repeat([]byte("Contenido firmado con EdDSA.\n"), 10)),
		"9029a076020bd7fec81d634279c6c5996c3ebcdea9aeaa273cd754ee653da92a71459d32bce8e0d310085504ec0bb9c66e9c9cf6b0cb88e08014bf16bcf97dfc2ed7069253277d2a4d5fa89d3b8075357b702c907b62b6e6adbc79f1b05e1699f393a4478c0f66acd804607e92667f953300",
	},
}

func TestVerifyConLoQueFirmanOtros(t *testing.T) {
	for i, v := range vectores {
		clave, mensaje, firma := deHex(t, v.clave), deHex(t, v.mensaje), deHex(t, v.firma)
		if !Verify(clave, mensaje, firma) {
			t.Fatalf("%d: una firma buena no vale", i)
		}
		// Otro mensaje, otra clave, un bit cambiado en R o en S: no.
		if Verify(clave, append(slices.Clone(mensaje), 'x'), firma) {
			t.Fatalf("%d: vale para otro mensaje", i)
		}
		otra := deHex(t, vectores[(i+1)%len(vectores)].clave)
		if !bytes.Equal(otra, clave) && Verify(otra, mensaje, firma) {
			t.Fatalf("%d: vale con otra clave", i)
		}
		for _, j := range []int{0, TamanoClave + 1} {
			mal := slices.Clone(firma)
			mal[j] ^= 2
			if Verify(clave, mensaje, mal) {
				t.Fatalf("%d: vale con el octeto %d cambiado", i, j)
			}
		}
		// El largo, justo.
		if Verify(clave[1:], mensaje, firma) || Verify(clave, mensaje, firma[1:]) ||
			Verify(clave, mensaje, append(slices.Clone(firma), 0)) {
			t.Fatalf("%d: vale con un largo que no es el suyo", i)
		}
	}
}

// TestSMasLNoVale: S + L cuadra en la ecuación igual que S (B tiene orden L), así
// que sin la comprobación S < L la misma firma tendría dos formas.
func TestSMasLNoVale(t *testing.T) {
	v := vectores[0]
	clave, firma := deHex(t, v.clave), deHex(t, v.firma)
	s := littleEndian(firma[TamanoClave:])
	mas := append(slices.Clone(firma[:TamanoClave]), aLittleEndian(new(big.Int).Add(s, l))...)
	if Verify(clave, nil, mas) {
		t.Fatal("vale con S + L")
	}
}

// TestClaveONoPunto: R o la clave que no son un punto de la curva no valen.
func TestClaveONoPunto(t *testing.T) {
	v := vectores[0]
	clave, firma := deHex(t, v.clave), deHex(t, v.firma)
	y := noEsPunto(t)
	if Verify(y, nil, firma) {
		t.Fatal("vale con una clave que no es un punto")
	}
	if Verify(clave, nil, append(slices.Clone(y), firma[TamanoClave:]...)) {
		t.Fatal("vale con una R que no es un punto")
	}
}

// noEsPunto busca una y para la que no hay x.
func noEsPunto(t *testing.T) []byte {
	t.Helper()
	for y := int64(2); y < 100; y++ {
		b := aLittleEndian(big.NewInt(y))
		if _, ok := decodificar(b); !ok {
			return b
		}
	}
	t.Fatal("ninguna y pequeña se queda sin x")
	return nil
}

func TestLaCurva(t *testing.T) {
	// El punto base es de la curva y su orden es L.
	if !enLaCurva(base) {
		t.Fatal("el punto base no es de la curva")
	}
	if !base.por(l).igual(neutro()) || base.por(new(big.Int).Sub(l, big.NewInt(1))).igual(neutro()) {
		t.Fatal("el orden del punto base no es L")
	}
	// Sumar es lo mismo por cualquier camino: [2]B + [3]B = [5]B, y B + 0 = B.
	dos, tres := base.por(big.NewInt(2)), base.por(big.NewInt(3))
	if !dos.sumar(tres).igual(base.por(big.NewInt(5))) || !base.sumar(neutro()).igual(base) {
		t.Fatal("la suma no cuadra")
	}
	if !enLaCurva(dos.sumar(tres)) {
		t.Fatal("[5]B no es de la curva")
	}
}

func enLaCurva(q punto) bool {
	zi := new(big.Int).ModInverse(q.z, p)
	x, y := mul(q.x, zi), mul(q.y, zi)
	x2, y2 := mul(x, x), mul(y, y)
	return add(x2, y2).Cmp(add(big.NewInt(1), mul(mul(d, x2), y2))) == 0
}

func TestDecodificar(t *testing.T) {
	// Lo que se codifica se lee igual, con su x y con la opuesta.
	for _, q := range []punto{base, base.por(big.NewInt(7))} {
		zi := new(big.Int).ModInverse(q.z, p)
		x, y := mul(q.x, zi), mul(q.y, zi)
		for _, xx := range []*big.Int{x, sub(new(big.Int), x)} {
			r, ok := decodificar(codificar(xx, y))
			if !ok || r.x.Cmp(xx) != 0 || r.y.Cmp(y) != 0 {
				t.Fatalf("no se lee lo que se codificó: %v", ok)
			}
		}
	}
	// y ≥ p no es una coordenada.
	if _, ok := decodificar(aLittleEndian(p)); ok {
		t.Fatal("se lee y = p")
	}
	// El neutro (0, 1) con el bit de signo puesto: x = 0 no tiene opuesta.
	b := codificar(new(big.Int), big.NewInt(1))
	if _, ok := decodificar(b); !ok {
		t.Fatal("no se lee el neutro")
	}
	b[TamanoClave-1] |= 0x80
	if _, ok := decodificar(b); ok {
		t.Fatal("se lee x = 0 con el signo puesto")
	}
	if _, ok := decodificar(b[1:]); ok {
		t.Fatal("se lee un punto de 56 octetos")
	}
}

func codificar(x, y *big.Int) []byte {
	b := aLittleEndian(y)
	b[TamanoClave-1] |= byte(x.Bit(0)) << 7
	return b
}

func aLittleEndian(v *big.Int) []byte {
	b := v.FillBytes(make([]byte, TamanoClave))
	slices.Reverse(b)
	return b
}

func TestClavePublica(t *testing.T) {
	// La de los vectores de OpenSSL, como la escribe `openssl pkey -pubout`.
	spki := deHex(t, "3043300506032b6571033a00"+vectores[1].clave)
	clave, ok := ClavePublica(spki)
	if !ok || !bytes.Equal(clave, deHex(t, vectores[1].clave)) {
		t.Fatalf("no se lee: %v", ok)
	}
	for nombre, mal := range map[string][]byte{
		// Ed25519, de OpenSSL: otro OID.
		"Ed25519":        deHex(t, "302a300506032b6570032100905719193f874ca95febbdb63d03c3a54f75da3bfe31d31ef57cf0f671267374"),
		"con parámetro":  deHex(t, "3045300706032b65710500033a00"+vectores[1].clave),
		"más detrás":     append(slices.Clone(spki), 0),
		"más dentro":     deHex(t, "3045300506032b6571033a00"+vectores[1].clave+"0500"),
		"bits sobrantes": deHex(t, "3043300506032b6571033a01"+vectores[1].clave),
		// X448 (RFC 8410) es de acuerdo de claves, no de firma.
		"otro OID":    deHex(t, "3043300506032b656f033a00"+vectores[1].clave),
		"corta":       deHex(t, "3042300506032b65710339"+"00"+vectores[1].clave[2:]),
		"no es punto": append(deHex(t, "3043300506032b6571033a00"), noEsPunto(t)...),
		"basura":      []byte("no es DER"),
	} {
		if _, ok := ClavePublica(mal); ok {
			t.Errorf("%s: se lee", nombre)
		}
	}
}

// TestEcuacionConCofactor: RFC 8032 comprueba [4][S]B = [4]R + [4][k]A, que no ve
// la parte de orden pequeño de la clave. Con A = [a]B + T, T de orden 2, y k
// impar, [S]B = R + [k]A no cuadra, y la ecuación de la RFC sí.
func TestEcuacionConCofactor(t *testing.T) {
	torsion := punto{new(big.Int), new(big.Int).Sub(p, big.NewInt(1)), big.NewInt(1)} // (0, −1)
	if torsion.igual(neutro()) || !torsion.sumar(torsion).igual(neutro()) {
		t.Fatal("(0, −1) no es de orden 2")
	}
	secreto := big.NewInt(123456789)
	publica := base.por(secreto).sumar(torsion)
	clave := codificarPunto(publica)
	mensaje := []byte("con cofactor")
	for r := int64(1); r < 64; r++ {
		pr := base.por(big.NewInt(r))
		rb := codificarPunto(pr)
		h := sha3.NewSHAKE256()
		h.Write([]byte("SigEd448\x00\x00"))
		h.Write(rb)
		h.Write(clave)
		h.Write(mensaje)
		resumen := make([]byte, TamanoFirma)
		_, _ = h.Read(resumen)
		k := littleEndian(resumen)
		k.Mod(k, l)
		if k.Bit(0) == 0 {
			continue // con k par, [k]T es el neutro y cuadran las dos
		}
		s := new(big.Int).Mul(k, secreto)
		s.Add(s, big.NewInt(r)).Mod(s, l)
		if base.por(s).igual(pr.sumar(publica.por(k))) {
			t.Fatal("sin cofactor también cuadra: la prueba no prueba nada")
		}
		if !Verify(clave, mensaje, append(rb, aLittleEndian(s)...)) {
			t.Fatal("no vale lo que la ecuación de RFC 8032 da por bueno")
		}
		return
	}
	t.Fatal("ningún k impar")
}

func codificarPunto(q punto) []byte {
	zi := new(big.Int).ModInverse(q.z, p)
	return codificar(mul(q.x, zi), mul(q.y, zi))
}
