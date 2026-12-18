// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package brainpool

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/asn1"
	"encoding/pem"
	"math/big"

	"golang.org/x/crypto/cryptobyte"
	cbasn1 "golang.org/x/crypto/cryptobyte/asn1"
)

// oidClavePublicaEC es id-ecPublicKey (RFC 5480) tal como va en DER, con su
// cabecera: así se encuentra en el SubjectPublicKeyInfo.
var oidClavePublicaEC = []byte{0x06, 0x07, 0x2A, 0x86, 0x48, 0xCE, 0x3D, 0x02, 0x01}

// ParseCertificate es x509.ParseCertificate, que además lee las claves Brainpool.
//
// x509 rechaza el certificado entero si no conoce la curva. Aquí se le da una
// copia en la que el algoritmo de la clave es un OID que no conoce —del mismo
// largo, para que nada más se mueva—: la lee sin clave, como hace con cualquier
// algoritmo desconocido, y luego se le pone la clave Brainpool y los bytes
// originales. Lo demás (sujeto, extensiones, la firma del emisor) es lo que x509
// leyó, y la firma del emisor se comprueba sobre los bytes de verdad.
func ParseCertificate(der []byte) (*x509.Certificate, error) {
	c, err := x509.ParseCertificate(der)
	if err == nil {
		return c, nil
	}
	tbs, spki, clave, ok := claveBrainpool(der)
	if !ok {
		return nil, err
	}
	donde := bytes.Index(der, spki)
	oid := bytes.Index(spki, oidClavePublicaEC)
	if donde < 0 || oid < 0 {
		return nil, err
	}
	copia := bytes.Clone(der)
	copia[donde+oid+len(oidClavePublicaEC)-1] = 0x7F // 1.2.840.10045.2.127: ninguno
	c, err = x509.ParseCertificate(copia)
	if err != nil {
		return nil, err
	}
	c.Raw, c.RawTBSCertificate, c.RawSubjectPublicKeyInfo = der, tbs, spki
	c.PublicKeyAlgorithm, c.PublicKey = x509.ECDSA, clave
	return c, nil
}

// claveBrainpool busca en el certificado un SubjectPublicKeyInfo con clave en una
// curva Brainpool y la lee. Devuelve también el TBSCertificate y el SPKI enteros,
// que son trozos de `der`.
func claveBrainpool(der []byte) (tbs, spki []byte, clave *ecdsa.PublicKey, ok bool) {
	entrada := cryptobyte.String(der)
	var cert, elemento, cuerpo cryptobyte.String
	if !entrada.ReadASN1(&cert, cbasn1.SEQUENCE) ||
		!cert.ReadASN1Element(&elemento, cbasn1.SEQUENCE) {
		return nil, nil, nil, false
	}
	tbs = elemento
	if !elemento.ReadASN1(&cuerpo, cbasn1.SEQUENCE) ||
		!cuerpo.SkipOptionalASN1(cbasn1.Tag(0).Constructed().ContextSpecific()) ||
		!cuerpo.SkipASN1(cbasn1.INTEGER) || // serie
		!cuerpo.SkipASN1(cbasn1.SEQUENCE) || // algoritmo de la firma
		!cuerpo.SkipASN1(cbasn1.SEQUENCE) || // emisor
		!cuerpo.SkipASN1(cbasn1.SEQUENCE) || // vigencia
		!cuerpo.SkipASN1(cbasn1.SEQUENCE) || // sujeto
		!cuerpo.ReadASN1Element(&elemento, cbasn1.SEQUENCE) {
		return nil, nil, nil, false
	}
	spki = elemento
	clave, ok = ClavePublica(spki)
	return tbs, spki, clave, ok
}

// ClavePublica lee un SubjectPublicKeyInfo con clave en una curva Brainpool: el
// punto, comprimido o no, tiene que ser de la curva.
func ClavePublica(spki []byte) (*ecdsa.PublicKey, bool) {
	s := cryptobyte.String(spki)
	var cuerpo, algoritmo cryptobyte.String
	var tipo, nombre asn1.ObjectIdentifier
	var bits asn1.BitString
	if !s.ReadASN1(&cuerpo, cbasn1.SEQUENCE) || !s.Empty() ||
		!cuerpo.ReadASN1(&algoritmo, cbasn1.SEQUENCE) ||
		!algoritmo.ReadASN1ObjectIdentifier(&tipo) || !tipo.Equal(asn1.ObjectIdentifier{1, 2, 840, 10045, 2, 1}) ||
		!algoritmo.ReadASN1ObjectIdentifier(&nombre) || !algoritmo.Empty() ||
		!cuerpo.ReadASN1BitString(&bits) || !cuerpo.Empty() || bits.BitLength%8 != 0 {
		return nil, false
	}
	c, _ := CurvaDeOID(nombre).(*curva)
	if c == nil {
		return nil, false
	}
	x, y, ok := c.leerPunto(bits.Bytes)
	if !ok {
		return nil, false
	}
	// X e Y están en desuso desde Go 1.26, pero son la única forma de darle a
	// ecdsa una clave en una curva que no es suya: ParseUncompressedPublicKey solo
	// conoce las de NIST.
	return &ecdsa.PublicKey{Curve: c, X: x, Y: y}, true //nolint:staticcheck // SA1019: ver arriba
}

// leerPunto lee un punto en SEC 1 (§2.3.4): 04‖x‖y, o 02/03‖x con la paridad de y.
func (c *curva) leerPunto(b []byte) (x, y *big.Int, ok bool) {
	n := (c.params.BitSize + 7) / 8
	switch {
	case len(b) == 1+2*n && b[0] == 4:
		x, y = new(big.Int).SetBytes(b[1:1+n]), new(big.Int).SetBytes(b[1+n:])
	case len(b) == 1+n && (b[0] == 2 || b[0] == 3):
		x = new(big.Int).SetBytes(b[1:])
		if x.Cmp(c.params.P) >= 0 {
			return nil, nil, false
		}
		y = new(big.Int).ModSqrt(c.ladoDerecho(x), c.params.P)
		if y == nil {
			return nil, nil, false
		}
		if y.Bit(0) != uint(b[0]&1) {
			y.Sub(c.params.P, y)
		}
	default:
		return nil, nil, false
	}
	// El cofactor de las curvas Brainpool es 1: todo punto de la curva, salvo el
	// infinito (que no es de la curva), está en el grupo.
	if !c.IsOnCurve(x, y) {
		return nil, nil, false
	}
	return x, y, true
}

// AppendCertsFromPEM es x509.CertPool.AppendCertsFromPEM con [ParseCertificate]: lo
// que no es un CERTIFICATE o no se sabe leer se salta, y dice si añadió alguno.
func AppendCertsFromPEM(pool *x509.CertPool, datos []byte) bool {
	alguno := false
	for {
		var bloque *pem.Block
		bloque, datos = pem.Decode(datos)
		if bloque == nil {
			return alguno
		}
		if bloque.Type != "CERTIFICATE" || len(bloque.Headers) != 0 {
			continue
		}
		c, err := ParseCertificate(bloque.Bytes)
		if err != nil {
			continue
		}
		pool.AddCert(c)
		alguno = true
	}
}
