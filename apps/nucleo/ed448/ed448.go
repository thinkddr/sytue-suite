// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

/*
Package ed448 verifica firmas Ed448 (RFC 8032 §5.2), la mitad de EdDSA que no trae
la biblioteca estándar de Go.

La extensión de firmas de PDF 2.0 (ISO/TS 32002) admite EdDSA con Ed25519 y con
Ed448, y CMS las define en RFC 8419. Ed25519 está en crypto/ed25519 y x509 la
conoce; Ed448 no: x509 lee su certificado sin clave (PublicKey nil), y lo que
firma no se podía comprobar.

Solo para VERIFICAR. La aritmética, sobre math/big, no es de tiempo constante, que
no importa con datos públicos —una clave pública, una firma— y sí con una clave
privada: no se firma con ella.
*/
package ed448

import (
	"bytes"
	"crypto/sha3"
	"encoding/asn1"
	"math/big"
	"slices"

	"golang.org/x/crypto/cryptobyte"
	cbasn1 "golang.org/x/crypto/cryptobyte/asn1"
)

const (
	// TamanoClave es lo que ocupa una clave pública, y la mitad de una firma (R ‖ S).
	TamanoClave = 57
	// TamanoFirma es lo que ocupa una firma (RFC 8032 §5.2.6).
	TamanoFirma = 2 * TamanoClave
)

// OID es id-Ed448 (RFC 8410 §3): el algoritmo de la clave y el de la firma.
var OID = asn1.ObjectIdentifier{1, 3, 101, 113}

// Los parámetros de edwards448 (RFC 8032 §5.2): x² + y² = 1 + d·x²·y² sobre
// p = 2⁴⁴⁸ − 2²²⁴ − 1, con d = −39081; el punto base y su orden primo.
var (
	p = func() *big.Int {
		v := new(big.Int).Lsh(big.NewInt(1), 448)
		v.Sub(v, new(big.Int).Lsh(big.NewInt(1), 224))
		return v.Sub(v, big.NewInt(1))
	}()
	d = new(big.Int).Sub(p, big.NewInt(39081))
	l = func() *big.Int {
		v := new(big.Int).Lsh(big.NewInt(1), 446)
		return v.Sub(v, decimal("13818066809895115352007386748515426880336692474882178609894547503885"))
	}()
	base = punto{
		decimal("224580040295924300187604334099896036246789641632564134246125461686950415467406032909029192869357953282578032075146446173674602635247710"),
		decimal("298819210078481492676017930443930673437544040154080242095928241372331506189835876003536878655418784733982303233503462500531545062832660"),
		big.NewInt(1),
	}
)

func decimal(s string) *big.Int {
	v, ok := new(big.Int).SetString(s, 10)
	if !ok {
		panic("ed448: constante mal escrita: " + s)
	}
	return v
}

// Verify dice si `firma` es la firma Ed448 de `mensaje` con la clave pública
// `clave` (RFC 8032 §5.2.7), sin contexto: es lo que usan CMS (RFC 8419) y PDF.
func Verify(clave, mensaje, firma []byte) bool {
	if len(firma) != TamanoFirma {
		return false
	}
	a, ok := decodificar(clave) // y una clave de otro largo no se decodifica
	if !ok {
		return false
	}
	r, ok := decodificar(firma[:TamanoClave])
	if !ok {
		return false
	}
	// S < L: con S + L la ecuación sigue cuadrando, y la firma sería maleable.
	s := littleEndian(firma[TamanoClave:])
	if s.Cmp(l) >= 0 {
		return false
	}
	// k = SHAKE256(dom4(0, "") ‖ R ‖ A ‖ M, 114 octetos).
	h := sha3.NewSHAKE256()
	h.Write([]byte("SigEd448\x00\x00"))
	h.Write(firma[:TamanoClave])
	h.Write(clave)
	h.Write(mensaje)
	resumen := make([]byte, TamanoFirma)
	_, _ = h.Read(resumen) // SHAKE no falla al leer
	// Reducir k módulo L no cambia [4][k]A y ahorra la mitad de las vueltas.
	k := littleEndian(resumen)
	k.Mod(k, l)
	// [4][S]B = [4]R + [4][k]A, la ecuación con cofactor que da RFC 8032.
	return base.por(s).por4().igual(r.sumar(a.por(k)).por4())
}

// ClavePublica lee un SubjectPublicKeyInfo de Ed448 (RFC 8410 §4): el algoritmo sin
// parámetros y los 57 octetos de la clave, que tiene que ser un punto de la curva.
func ClavePublica(spki []byte) ([]byte, bool) {
	s := cryptobyte.String(spki)
	var cuerpo, algoritmo cryptobyte.String
	var oid asn1.ObjectIdentifier
	var bits asn1.BitString
	if !s.ReadASN1(&cuerpo, cbasn1.SEQUENCE) || !s.Empty() ||
		!cuerpo.ReadASN1(&algoritmo, cbasn1.SEQUENCE) ||
		!algoritmo.ReadASN1ObjectIdentifier(&oid) || !oid.Equal(OID) || !algoritmo.Empty() ||
		!cuerpo.ReadASN1BitString(&bits) || !cuerpo.Empty() || bits.BitLength != 8*TamanoClave {
		return nil, false
	}
	if _, ok := decodificar(bits.Bytes); !ok {
		return nil, false
	}
	return bytes.Clone(bits.Bytes), true
}

// punto es un punto de edwards448 en coordenadas proyectivas: x = X/Z, y = Y/Z.
type punto struct{ x, y, z *big.Int }

func neutro() punto { return punto{new(big.Int), big.NewInt(1), big.NewInt(1)} }

// sumar es la suma de RFC 8032 §5.2.4. En edwards448 es completa (d no es un
// cuadrado): vale igual para doblar un punto y con el neutro.
func (a punto) sumar(b punto) punto {
	pa := mul(a.z, b.z)
	pb := mul(pa, pa)
	pc := mul(a.x, b.x)
	pd := mul(a.y, b.y)
	pe := mul(mul(d, pc), pd)
	pf := sub(pb, pe)
	pg := add(pb, pe)
	ph := mul(add(a.x, a.y), add(b.x, b.y))
	return punto{
		mul(mul(pa, pf), sub(sub(ph, pc), pd)),
		mul(mul(pa, pg), sub(pd, pc)),
		mul(pf, pg),
	}
}

// por es [k]a, doblando y sumando desde el bit más alto.
func (a punto) por(k *big.Int) punto {
	r := neutro()
	for i := k.BitLen() - 1; i >= 0; i-- {
		r = r.sumar(r)
		if k.Bit(i) == 1 {
			r = r.sumar(a)
		}
	}
	return r
}

func (a punto) por4() punto {
	a = a.sumar(a)
	return a.sumar(a)
}

// igual compara dos puntos proyectivos sin pasarlos a afines.
func (a punto) igual(b punto) bool {
	return mul(a.x, b.z).Cmp(mul(b.x, a.z)) == 0 && mul(a.y, b.z).Cmp(mul(b.y, a.z)) == 0
}

// decodificar lee un punto (RFC 8032 §5.2.3): y en little-endian, y el bit más
// alto del último octeto es el bit bajo de x.
func decodificar(b []byte) (punto, bool) {
	if len(b) != TamanoClave {
		return punto{}, false
	}
	signo := uint(b[TamanoClave-1] >> 7)
	y := littleEndian(b)
	y.SetBit(y, 8*TamanoClave-1, 0)
	if y.Cmp(p) >= 0 {
		return punto{}, false
	}
	// x² = (y² − 1) / (d·y² − 1). El divisor no es 0 nunca: d no es un cuadrado.
	y2 := mul(y, y)
	u := sub(y2, big.NewInt(1))
	v := sub(mul(d, y2), big.NewInt(1))
	x := new(big.Int).ModSqrt(mul(u, new(big.Int).ModInverse(v, p)), p)
	if x == nil || (x.Sign() == 0 && signo == 1) {
		return punto{}, false
	}
	if x.Bit(0) != signo {
		x.Sub(p, x)
	}
	return punto{x, y, big.NewInt(1)}, true
}

func littleEndian(b []byte) *big.Int {
	be := slices.Clone(b)
	slices.Reverse(be)
	return new(big.Int).SetBytes(be)
}

func mul(a, b *big.Int) *big.Int { v := new(big.Int).Mul(a, b); return v.Mod(v, p) }
func add(a, b *big.Int) *big.Int { v := new(big.Int).Add(a, b); return v.Mod(v, p) }
func sub(a, b *big.Int) *big.Int { v := new(big.Int).Sub(a, b); return v.Mod(v, p) }
