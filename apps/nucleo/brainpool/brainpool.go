// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

/*
Package brainpool lee los certificados con clave en una curva Brainpool (RFC 5639)
y deja que se verifique lo que firman.

Las curvas Brainpool son las de las tarjetas de firma cualificada alemanas y de
otros prestadores europeos, y la extensión de firmas de PDF 2.0 (ISO/TS 32002) las
pone junto a las de NIST. Acrobat y Foxit verifican lo firmado con ellas; la
biblioteca estándar de Go no las conoce y rechaza el certificado ENTERO
(«x509: unsupported elliptic curve»), así que una firma alemana válida salía como
ilegible.

Lo que hace falta es poco, porque Go sigue verificando ECDSA sobre una curva que no
es suya por la interfaz genérica [elliptic.Curve]: [ParseCertificate] lee el
certificado y le pone una clave [*ecdsa.PublicKey] con su curva, y a partir de ahí
la firma CMS, la cadena con x509.Verify, las CRL y el OCSP van por el camino de
siempre.

Solo para VERIFICAR. La aritmética de este paquete no es de tiempo constante, que
no importa con datos públicos —una clave pública, una firma— y sí con una clave
privada: no se firma con ella.
*/
package brainpool

import (
	"crypto/elliptic"
	"encoding/asn1"
	"math/big"
)

// Los OID de las curvas «r1» (RFC 5639 §4.1). Las «t1», con otra forma de la misma
// curva, no se usan en certificados; de 160 a 224 bits quedan cortas para firmar.
var (
	oidP256r1 = asn1.ObjectIdentifier{1, 3, 36, 3, 3, 2, 8, 1, 1, 7}
	oidP320r1 = asn1.ObjectIdentifier{1, 3, 36, 3, 3, 2, 8, 1, 1, 9}
	oidP384r1 = asn1.ObjectIdentifier{1, 3, 36, 3, 3, 2, 8, 1, 1, 11}
	oidP512r1 = asn1.ObjectIdentifier{1, 3, 36, 3, 3, 2, 8, 1, 1, 13}
)

// curva es una curva de Weierstrass y² = x³ + a·x + b sobre un primo. Brainpool no
// tiene a = −3, que es lo que supone elliptic.CurveParams: por eso no se usa la
// suya.
type curva struct {
	params *elliptic.CurveParams
	a      *big.Int
}

var (
	p256r1 = nuevaCurva("brainpoolP256r1", 256,
		"A9FB57DBA1EEA9BC3E660A909D838D726E3BF623D52620282013481D1F6E5377",
		"7D5A0975FC2C3057EEF67530417AFFE7FB8055C126DC5C6CE94A4B44F330B5D9",
		"26DC5C6CE94A4B44F330B5D9BBD77CBF958416295CF7E1CE6BCCDC18FF8C07B6",
		"8BD2AEB9CB7E57CB2C4B482FFC81B7AFB9DE27E1E3BD23C23A4453BD9ACE3262",
		"547EF835C3DAC4FD97F8461A14611DC9C27745132DED8E545C1D54C72F046997",
		"A9FB57DBA1EEA9BC3E660A909D838D718C397AA3B561A6F7901E0E82974856A7")
	p320r1 = nuevaCurva("brainpoolP320r1", 320,
		"D35E472036BC4FB7E13C785ED201E065F98FCFA6F6F40DEF4F92B9EC7893EC28FCD412B1F1B32E27",
		"3EE30B568FBAB0F883CCEBD46D3F3BB8A2A73513F5EB79DA66190EB085FFA9F492F375A97D860EB4",
		"520883949DFDBC42D3AD198640688A6FE13F41349554B49ACC31DCCD884539816F5EB4AC8FB1F1A6",
		"43BD7E9AFB53D8B85289BCC48EE5BFE6F20137D10A087EB6E7871E2A10A599C710AF8D0D39E20611",
		"14FDD05545EC1CC8AB4093247F77275E0743FFED117182EAA9C77877AAAC6AC7D35245D1692E8EE1",
		"D35E472036BC4FB7E13C785ED201E065F98FCFA5B68F12A32D482EC7EE8658E98691555B44C59311")
	p384r1 = nuevaCurva("brainpoolP384r1", 384,
		"8CB91E82A3386D280F5D6F7E50E641DF152F7109ED5456B412B1DA197FB71123ACD3A729901D1A71874700133107EC53",
		"7BC382C63D8C150C3C72080ACE05AFA0C2BEA28E4FB22787139165EFBA91F90F8AA5814A503AD4EB04A8C7DD22CE2826",
		"04A8C7DD22CE28268B39B55416F0447C2FB77DE107DCD2A62E880EA53EEB62D57CB4390295DBC9943AB78696FA504C11",
		"1D1C64F068CF45FFA2A63A81B7C13F6B8847A3E77EF14FE3DB7FCAFE0CBD10E8E826E03436D646AAEF87B2E247D4AF1E",
		"8ABE1D7520F9C2A45CB1EB8E95CFD55262B70B29FEEC5864E19C054FF99129280E4646217791811142820341263C5315",
		"8CB91E82A3386D280F5D6F7E50E641DF152F7109ED5456B31F166E6CAC0425A7CF3AB6AF6B7FC3103B883202E9046565")
	p512r1 = nuevaCurva("brainpoolP512r1", 512,
		"AADD9DB8DBE9C48B3FD4E6AE33C9FC07CB308DB3B3C9D20ED6639CCA703308717D4D9B009BC66842AECDA12AE6A380E62881FF2F2D82C68528AA6056583A48F3",
		"7830A3318B603B89E2327145AC234CC594CBDD8D3DF91610A83441CAEA9863BC2DED5D5AA8253AA10A2EF1C98B9AC8B57F1117A72BF2C7B9E7C1AC4D77FC94CA",
		"3DF91610A83441CAEA9863BC2DED5D5AA8253AA10A2EF1C98B9AC8B57F1117A72BF2C7B9E7C1AC4D77FC94CADC083E67984050B75EBAE5DD2809BD638016F723",
		"81AEE4BDD82ED9645A21322E9C4C6A9385ED9F70B5D916C1B43B62EEF4D0098EFF3B1F78E2D0D48D50D1687B93B97D5F7C6D5047406A5E688B352209BCB9F822",
		"7DDE385D566332ECC0EABFA9CF7822FDF209F70024A57B1AA000C55B881F8111B2DCDE494A5F485E5BCA4BD88A2763AED1CA2B2FA8F0540678CD1E0F3AD80892",
		"AADD9DB8DBE9C48B3FD4E6AE33C9FC07CB308DB3B3C9D20ED6639CCA70330870553E5C414CA92619418661197FAC10471DB1D381085DDADDB58796829CA90069")
)

// P256r1, P320r1, P384r1 y P512r1 son las curvas, para quien tenga que nombrarlas.
func P256r1() elliptic.Curve { return p256r1 }

func P320r1() elliptic.Curve { return p320r1 }

func P384r1() elliptic.Curve { return p384r1 }

func P512r1() elliptic.Curve { return p512r1 }

// CurvaDeOID es la curva de un OID de RFC 5639, o nil si no es una de estas.
func CurvaDeOID(oid asn1.ObjectIdentifier) elliptic.Curve {
	switch {
	case oid.Equal(oidP256r1):
		return p256r1
	case oid.Equal(oidP320r1):
		return p320r1
	case oid.Equal(oidP384r1):
		return p384r1
	case oid.Equal(oidP512r1):
		return p512r1
	}
	return nil
}

func nuevaCurva(nombre string, bits int, p, a, b, gx, gy, n string) *curva {
	return &curva{
		params: &elliptic.CurveParams{
			P: hex(p), N: hex(n), B: hex(b), Gx: hex(gx), Gy: hex(gy), BitSize: bits, Name: nombre,
		},
		a: hex(a),
	}
}

func hex(s string) *big.Int {
	v, ok := new(big.Int).SetString(s, 16)
	if !ok {
		panic("brainpool: parámetro mal escrito")
	}
	return v
}

func (c *curva) Params() *elliptic.CurveParams { return c.params }

// IsOnCurve dice si (x, y) es un punto de la curva. El infinito, (0, 0), no lo es.
func (c *curva) IsOnCurve(x, y *big.Int) bool {
	p := c.params.P
	if x.Sign() < 0 || x.Cmp(p) >= 0 || y.Sign() < 0 || y.Cmp(p) >= 0 {
		return false
	}
	izquierda := new(big.Int).Mul(y, y)
	izquierda.Mod(izquierda, p)
	return izquierda.Cmp(c.ladoDerecho(x)) == 0
}

// ladoDerecho es x³ + a·x + b.
func (c *curva) ladoDerecho(x *big.Int) *big.Int {
	r := new(big.Int).Mul(x, x)
	r.Add(r, c.a)
	r.Mul(r, x)
	r.Add(r, c.params.B)
	return r.Mod(r, c.params.P)
}

func (c *curva) Add(x1, y1, x2, y2 *big.Int) (*big.Int, *big.Int) {
	return c.aAfin(c.sumar(aJacobiano(x1, y1), aJacobiano(x2, y2)))
}

func (c *curva) Double(x1, y1 *big.Int) (*big.Int, *big.Int) {
	return c.aAfin(c.doblar(aJacobiano(x1, y1)))
}

// ScalarMult es k·(x, y), con k en big-endian. El punto tiene que ser de la curva:
// quien lo trae de fuera lo comprueba antes, como hace [ParseCertificate].
func (c *curva) ScalarMult(x, y *big.Int, k []byte) (*big.Int, *big.Int) {
	base := aJacobiano(x, y)
	acumulado := infinito()
	for _, b := range k {
		for bit := 7; bit >= 0; bit-- {
			acumulado = c.doblar(acumulado)
			if b>>bit&1 == 1 {
				acumulado = c.sumar(acumulado, base)
			}
		}
	}
	return c.aAfin(acumulado)
}

func (c *curva) ScalarBaseMult(k []byte) (*big.Int, *big.Int) {
	return c.ScalarMult(c.params.Gx, c.params.Gy, k)
}

// jacobiano es el punto (x/z², y/z³); z = 0 es el infinito. Así sumar y doblar no
// necesitan un inverso cada vez, solo al volver a coordenadas afines.
type jacobiano struct{ x, y, z *big.Int }

func infinito() jacobiano { return jacobiano{new(big.Int), new(big.Int), new(big.Int)} }

// aJacobiano sigue la convención de crypto/elliptic: (0, 0) es el infinito.
func aJacobiano(x, y *big.Int) jacobiano {
	if x.Sign() == 0 && y.Sign() == 0 {
		return infinito()
	}
	return jacobiano{new(big.Int).Set(x), new(big.Int).Set(y), big.NewInt(1)}
}

func (c *curva) aAfin(q jacobiano) (*big.Int, *big.Int) {
	if q.z.Sign() == 0 {
		return new(big.Int), new(big.Int)
	}
	p := c.params.P
	zi := new(big.Int).ModInverse(q.z, p)
	zi2 := new(big.Int).Mul(zi, zi)
	zi2.Mod(zi2, p)
	x := new(big.Int).Mul(q.x, zi2)
	x.Mod(x, p)
	zi3 := zi2.Mul(zi2, zi)
	zi3.Mod(zi3, p)
	y := new(big.Int).Mul(q.y, zi3)
	return x, y.Mod(y, p)
}

// doblar es 2·q con a general: M = 3x² + a·z⁴, S = 4x·y², x' = M² − 2S,
// y' = M(S − x') − 8y⁴, z' = 2y·z.
func (c *curva) doblar(q jacobiano) jacobiano {
	if q.z.Sign() == 0 || q.y.Sign() == 0 {
		return infinito()
	}
	p := c.params.P
	mod := func(v *big.Int) *big.Int { return v.Mod(v, p) }
	y2 := mod(new(big.Int).Mul(q.y, q.y))
	s := mod(new(big.Int).Lsh(mod(new(big.Int).Mul(q.x, y2)), 2))
	z2 := mod(new(big.Int).Mul(q.z, q.z))
	z4 := mod(new(big.Int).Mul(z2, z2))
	m := new(big.Int).Mul(q.x, q.x)
	m.Mul(m, big.NewInt(3))
	m = mod(m.Add(m, mod(new(big.Int).Mul(c.a, z4))))
	x := new(big.Int).Mul(m, m)
	x = mod(x.Sub(x, new(big.Int).Lsh(s, 1)))
	y4 := mod(new(big.Int).Mul(y2, y2))
	y := new(big.Int).Sub(s, x)
	y.Mul(y, m)
	y = mod(y.Sub(y, new(big.Int).Lsh(y4, 3)))
	z := new(big.Int).Mul(q.y, q.z)
	z = mod(z.Lsh(z, 1))
	return jacobiano{x, y, z}
}

// sumar es q + r: U1 = x₁z₂², U2 = x₂z₁², S1 = y₁z₂³, S2 = y₂z₁³, H = U2 − U1,
// R = S2 − S1, x₃ = R² − H³ − 2U1·H², y₃ = R(U1·H² − x₃) − S1·H³, z₃ = H·z₁·z₂.
func (c *curva) sumar(q, r jacobiano) jacobiano {
	if q.z.Sign() == 0 {
		return r
	}
	if r.z.Sign() == 0 {
		return q
	}
	p := c.params.P
	mod := func(v *big.Int) *big.Int { return v.Mod(v, p) }
	z1z1 := mod(new(big.Int).Mul(q.z, q.z))
	z2z2 := mod(new(big.Int).Mul(r.z, r.z))
	u1 := mod(new(big.Int).Mul(q.x, z2z2))
	u2 := mod(new(big.Int).Mul(r.x, z1z1))
	s1 := mod(new(big.Int).Mul(q.y, mod(new(big.Int).Mul(r.z, z2z2))))
	s2 := mod(new(big.Int).Mul(r.y, mod(new(big.Int).Mul(q.z, z1z1))))
	h := mod(new(big.Int).Sub(u2, u1))
	rr := mod(new(big.Int).Sub(s2, s1))
	if h.Sign() == 0 {
		if rr.Sign() == 0 {
			return c.doblar(q)
		}
		return infinito()
	}
	h2 := mod(new(big.Int).Mul(h, h))
	h3 := mod(new(big.Int).Mul(h2, h))
	u1h2 := mod(new(big.Int).Mul(u1, h2))
	x := new(big.Int).Mul(rr, rr)
	x.Sub(x, h3)
	x = mod(x.Sub(x, new(big.Int).Lsh(u1h2, 1)))
	y := new(big.Int).Sub(u1h2, x)
	y.Mul(y, rr)
	y = mod(y.Sub(y, mod(new(big.Int).Mul(s1, h3))))
	z := new(big.Int).Mul(h, q.z)
	z = mod(z.Mul(mod(z), r.z))
	return jacobiano{x, y, z}
}
