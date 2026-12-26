// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Verificar lo RECIBIDO no es lo mismo que decidir qué se emite. La suite no firma
// ni acepta SHA-1 en nada suyo (hashFromOID), pero un contrato de 2012 o un boletín
// oficial de 2009 están firmados con SHA-1 y quien los abre quiere saber dos cosas
// que siguen siendo ciertas: quién lo firmó y si los bytes son los mismos. Contestar
// «no se sabe comprobar» a millones de documentos legítimos empuja a la gente a otro
// lector; contestar «válida» sin más sería callar que SHA-1 ya no resiste a quien
// quiera fabricar dos documentos con el mismo resumen.
//
// Por eso este camino va APARTE y marca lo que encuentra (Signature.ResumenDebil):
// quien llama lo enseña y no da la firma por plenamente válida. MD5 y MD2 siguen
// fuera: ahí la falsificación es trivial y no hay nada que contar.
//
// Lo mismo vale para RIPEMD-160, que ISO 32000-2 sigue listando y con el que
// firma iText en sus pruebas de PDF 2.0: no está roto, pero sus 160 bits dan la
// misma resistencia a colisiones que SHA-1 sobre el papel, y se marca igual. Y
// para las claves DSA, que ISO 32000-1 admitía y crypto/x509 ya no comprueba.
package cms

import (
	"crypto"
	"crypto/dsa" //nolint:staticcheck // SA1019: solo para VERIFICAR firmas recibidas con claves DSA (ISO 32000-1)
	"crypto/ecdsa"
	"crypto/rsa"
	_ "crypto/sha1" //nolint:gosec // G505: solo para VERIFICAR firmas antiguas recibidas, marcadas como débiles
	"crypto/subtle"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"

	_ "golang.org/x/crypto/ripemd160" //nolint:staticcheck,gosec // SA1019, G507: solo para VERIFICAR firmas recibidas (ISO 32000-2), marcadas como débiles
)

var (
	oidSHA1 = asn1.ObjectIdentifier{1, 3, 14, 3, 2, 26}
	// oidRIPEMD160 es el de TeleTrusT, que es el que usa CMS (RFC 3370 no lo
	// nombra; ISO 32000-2, tabla 261, sí lista el algoritmo).
	oidRIPEMD160 = asn1.ObjectIdentifier{1, 3, 36, 3, 2, 1}
	// oidRevocacionArchivada es adbe-revocationInfoArchival, el atributo firmado
	// donde Acrobat guarda las CRL y respuestas OCSP con las que comprobó al firmar.
	oidRevocacionArchivada = asn1.ObjectIdentifier{1, 2, 840, 113583, 1, 1, 8}
	// oidOCSPEnCRLs es id-ri-ocsp-response (RFC 5940): una respuesta OCSP dentro
	// del campo crls del SignedData.
	oidOCSPEnCRLs = asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 16, 2}
)

// maxDatosRevocacion acota cuántas CRL y respuestas OCSP se sacan de una firma.
const maxDatosRevocacion = 64

// InspectRecibida es [Inspect] para una firma que llega de fuera: además de lo que
// admite aquel, verifica las que resumen con SHA-1 y lo dice en ResumenDebil.
func InspectRecibida(der, content []byte) (*Signature, error) {
	if len(content) == 0 {
		return nil, errors.New("cms: no hay contenido contra el que verificar")
	}
	sd, err := signedDataDe(der)
	if err != nil {
		return nil, err
	}
	if len(sd.EncapContentInfo.Content.FullBytes) != 0 {
		return nil, errors.New("cms: la firma lleva el contenido dentro y aquí solo se admiten firmas desprendidas")
	}
	return integridad(sd, content, oidData, true)
}

// InspectEncapsulatedRecibida es [InspectEncapsulated] con la misma tolerancia que
// [InspectRecibida].
func InspectEncapsulatedRecibida(der []byte, tipo asn1.ObjectIdentifier) (*Signature, []byte, error) {
	sd, err := signedDataDe(der)
	if err != nil {
		return nil, nil, err
	}
	if !sd.EncapContentInfo.ContentType.Equal(tipo) {
		return nil, nil, fmt.Errorf("cms: el contenido es %v y se esperaba %v", sd.EncapContentInfo.ContentType, tipo)
	}
	return encapsulado(sd, tipo, true)
}

// resumenDe es hashFromOID, y con `legado` también SHA-1 y RIPEMD-160.
func resumenDe(oid asn1.ObjectIdentifier, legado bool) (crypto.Hash, error) {
	switch {
	case legado && oid.Equal(oidSHA1):
		return crypto.SHA1, nil
	case legado && oid.Equal(oidRIPEMD160):
		return crypto.RIPEMD160, nil
	}
	return hashFromOID(oid)
}

// resumenDebil dice si el resumen es de los de 160 bits que solo se aceptan en
// lo recibido y se marcan (Signature.ResumenDebil).
func resumenDebil(h crypto.Hash) bool { return h == crypto.SHA1 || h == crypto.RIPEMD160 }

// resumenDeX509 dice si x509.CheckSignature sabe comprobar con ese resumen.
func resumenDeX509(h crypto.Hash) bool {
	return h == crypto.SHA256 || h == crypto.SHA384 || h == crypto.SHA512
}

// claveDeX509 dice si x509.CheckSignature sabe comprobar con esa clave: DSA ya
// no (Go 1.16).
func claveDeX509(c *x509.Certificate) bool {
	_, esDSA := c.PublicKey.(*dsa.PublicKey)
	return !esDSA
}

// comprobarSinX509 verifica una firma sobre el resumen `hash` de `datos` sin
// pasar por x509.CheckSignature, que rechaza SHA-1 sin distinguir emitir de
// leer y no conoce SHA-3, RIPEMD-160 ni las claves DSA.
func comprobarSinX509(signer *x509.Certificate, sigAlg algorithmIdentifier, hash crypto.Hash, datos, firma []byte) error {
	resumen := resumir(hash, datos)
	var cuadra bool
	switch pub := signer.PublicKey.(type) {
	case *rsa.PublicKey:
		switch {
		case sigAlg.Algorithm.Equal(oidRSAPSS) && resumenDebil(hash):
			return fmt.Errorf("cms: RSASSA-PSS con %v no se admite", hash)
		case sigAlg.Algorithm.Equal(oidRSAPSS):
			return comprobarPSS(pub, sigAlg.Parameters, hash, datos, firma)
		case claveRSACorta(signer):
			// Las de menos de 1024 bits solo en lo recibido, y por comprobarValorDe.
			return errors.New("cms: clave RSA de menos de 1024 bits")
		}
		_, err := VerifyPKCS1v15Recibida(pub, hash, resumen, firma)
		return err
	case *ecdsa.PublicKey:
		cuadra = ecdsa.VerifyASN1(pub, resumen, firma)
	case *dsa.PublicKey:
		if claveDebil(signer) {
			// Como las RSA cortas: solo en lo recibido, y por comprobarValorDe.
			return errors.New("cms: clave DSA de menos de 1024 bits")
		}
		cuadra = verificarDSA(pub, resumen, firma)
	default:
		return fmt.Errorf("cms: tipo de clave no admitido al verificar: %T", signer.PublicKey)
	}
	if !cuadra {
		return fmt.Errorf("%w: la firma no cuadra", ErrNoCorresponde)
	}
	return nil
}

// maxBitsDSA acota el módulo de una clave DSA recibida: la norma llega a 3072
// (FIPS 186-4), y uno enorme solo sirve para hacer esperar.
const maxBitsDSA = 4096

// verificarDSA comprueba una firma DSA (Dss-Sig-Value, RFC 3279 §2.2.2) con el
// resumen recortado al largo del subgrupo, como pide FIPS 186-4 §4.6 y no hace
// dsa.Verify.
func verificarDSA(pub *dsa.PublicKey, resumen, firma []byte) bool {
	var rs struct{ R, S *big.Int }
	if rest, err := asn1.Unmarshal(firma, &rs); err != nil || len(rest) != 0 || rs.R == nil || rs.S == nil {
		return false
	}
	if pub.P == nil || pub.Q == nil || pub.P.BitLen() > maxBitsDSA {
		return false
	}
	if n := (pub.Q.BitLen() + 7) / 8; len(resumen) > n {
		resumen = resumen[:n]
	}
	return dsa.Verify(pub, resumen, rs.R, rs.S)
}

// clavePSSComoRSA da su clave RSA a un certificado cuya clave pública se
// declara id-RSASSA-PSS en el SubjectPublicKeyInfo (RFC 4055 §1.2): la clave es
// un RSAPublicKey como cualquier otra, pero crypto/x509 no la lee y deja
// PublicKey vacío. Las restricciones de sus parámetros no hacen falta para
// comprobar: la firma declara los suyos (comprobarPSS). Lo emite iText con su
// raíz de pruebas «RSASSA», y algunas autoridades europeas.
func clavePSSComoRSA(c *x509.Certificate) {
	if c.PublicKey != nil {
		return
	}
	var spki struct {
		Algoritmo pkix.AlgorithmIdentifier
		Clave     asn1.BitString
	}
	if rest, err := asn1.Unmarshal(c.RawSubjectPublicKeyInfo, &spki); err != nil || len(rest) != 0 ||
		!spki.Algoritmo.Algorithm.Equal(oidRSAPSS) {
		return
	}
	var k struct {
		N *big.Int
		E int
	}
	if rest, err := asn1.Unmarshal(spki.Clave.RightAlign(), &k); err != nil || len(rest) != 0 ||
		k.N == nil || k.N.Sign() <= 0 || k.E < 3 {
		return
	}
	c.PublicKey = &rsa.PublicKey{N: k.N, E: k.E}
	c.PublicKeyAlgorithm = x509.RSA
}

// revocacionDeSignedData saca las CRL y las respuestas OCSP del campo crls
// (RevocationInfoChoices, RFC 5652 §10.2.1). Lo ilegible se salta: no lo cubre la
// firma y no puede invalidarla.
func revocacionDeSignedData(raw asn1.RawValue) (crls, ocsps [][]byte) {
	resto := raw.Bytes
	for len(resto) > 0 && len(crls)+len(ocsps) < maxDatosRevocacion {
		var v asn1.RawValue
		var err error
		if resto, err = asn1.Unmarshal(resto, &v); err != nil {
			break
		}
		switch {
		case v.Class == asn1.ClassUniversal && v.Tag == asn1.TagSequence:
			crls = append(crls, v.FullBytes)
		case v.Class == asn1.ClassContextSpecific && v.Tag == 1:
			// OtherRevocationInfoFormat ::= SEQUENCE { format OID, info ANY }, con la
			// etiqueta implícita en lugar del SEQUENCE.
			var formato asn1.ObjectIdentifier
			info, err := asn1.Unmarshal(v.Bytes, &formato)
			if err == nil && formato.Equal(oidOCSPEnCRLs) && len(info) > 0 {
				ocsps = append(ocsps, info)
			}
		}
	}
	return crls, ocsps
}

// revocacionArchivada lee adbe-revocationInfoArchival:
//
//	RevocationInfoArchival ::= SEQUENCE {
//	  crl  [0] EXPLICIT SEQUENCE OF CertificateList OPTIONAL,
//	  ocsp [1] EXPLICIT SEQUENCE OF OCSPResponse   OPTIONAL, … }
func revocacionArchivada(attrs []attribute) (crls, ocsps [][]byte) {
	v, ok := attrValue(attrs, oidRevocacionArchivada)
	if !ok {
		return nil, nil
	}
	var archivo struct {
		CRL  []asn1.RawValue `asn1:"explicit,optional,tag:0"`
		OCSP []asn1.RawValue `asn1:"explicit,optional,tag:1"`
		Otro asn1.RawValue   `asn1:"explicit,optional,tag:2"`
	}
	if _, err := asn1.Unmarshal(v, &archivo); err != nil {
		return nil, nil
	}
	for _, c := range archivo.CRL {
		if len(crls) < maxDatosRevocacion {
			crls = append(crls, c.FullBytes)
		}
	}
	for _, o := range archivo.OCSP {
		if len(ocsps) < maxDatosRevocacion {
			ocsps = append(ocsps, o.FullBytes)
		}
	}
	return crls, ocsps
}

// minimoRSA es el tamaño de clave por debajo del cual crypto/rsa ya no verifica
// (Go 1.24): devuelve un error sin mirar la firma.
const minimoRSA = 1024

// claveRSACorta dice si el certificado tiene una clave RSA de menos de minimoRSA bits.
func claveRSACorta(c *x509.Certificate) bool {
	pub, ok := c.PublicKey.(*rsa.PublicKey)
	return ok && pub.N.BitLen() < minimoRSA
}

// claveDebil es claveRSACorta y, con el mismo listón, una clave DSA de módulo
// más corto.
func claveDebil(c *x509.Certificate) bool {
	if pub, ok := c.PublicKey.(*dsa.PublicKey); ok {
		return pub.P == nil || pub.P.BitLen() < minimoRSA
	}
	return claveRSACorta(c)
}

// maxExponenteGo es el exponente público más grande con el que crypto/rsa verifica:
// con uno mayor devuelve un error sin mirar la firma.
const maxExponenteGo = 1<<31 - 1

// exponenteGrande dice si la clave tiene un exponente que crypto/rsa no admite. No
// es una debilidad —RFC 8017 §3.1 admite cualquier impar entre 3 y n − 1— y lo
// llevan certificados cualificados alemanes (el de Mentana-Claimsoft de las pruebas
// de DSS, 0x875D8FA3): el verificador daba por manipulado un documento intacto.
func exponenteGrande(pub *rsa.PublicKey) bool { return pub.E > maxExponenteGo }

// comprobarValorDe es comprobarValor y, en lo recibido (`legado`), además las
// claves RSA y DSA de menos de 1024 bits de las firmas de antes de 2010, con SHA-1
// o con SHA-2. crypto/rsa las rechaza sin comprobar nada, y el verificador lo
// contaba como «no es lo que se firmó»: un documento intacto salía manipulado.
func comprobarValorDe(signer *x509.Certificate, si signerInfo, hash crypto.Hash, datos []byte, legado bool) error {
	if !legado || !claveDebil(signer) {
		return comprobarValor(signer, si, hash, datos)
	}
	switch pub := signer.PublicKey.(type) {
	case *dsa.PublicKey:
		if !verificarDSA(pub, resumir(hash, datos), si.Signature) {
			return fmt.Errorf("%w: la firma no cuadra", ErrNoCorresponde)
		}
		return nil
	case *rsa.PublicKey:
		if si.SignatureAlgorithm.Algorithm.Equal(oidRSAPSS) {
			return errors.New("cms: RSASSA-PSS con una clave de menos de 1024 bits no se admite")
		}
		_, err := VerifyPKCS1v15Recibida(pub, hash, resumir(hash, datos), si.Signature)
		return err
	}
	return comprobarValor(signer, si, hash, datos)
}

// VerifyPKCS1v15Recibida verifica una firma RSASSA-PKCS1-v1_5 recibida sobre un
// resumen. Es rsa.VerifyPKCS1v15 salvo con las claves que crypto/rsa no mira —de
// menos de 1024 bits o con un exponente mayor de 2³¹ − 1—, que se comprueban aquí
// (RFC 8017 §8.2.2). La corta se dice en `corta`: quien llama la marca como débil;
// el exponente grande no debilita nada. Solo para VERIFICAR lo que firmaron otros;
// la suite no firma con ellas.
func VerifyPKCS1v15Recibida(pub *rsa.PublicKey, h crypto.Hash, resumen, firma []byte) (corta bool, err error) {
	corta = pub.N.BitLen() < minimoRSA
	if !corta && !exponenteGrande(pub) {
		err := rsa.VerifyPKCS1v15(pub, h, resumen, firma)
		if err == nil {
			return false, nil
		}
		if h != crypto.RIPEMD160 {
			return false, fmt.Errorf("%w: la firma no cuadra: %w", ErrNoCorresponde, err)
		}
		// crypto/rsa pone en el DigestInfo de RIPEMD-160 el OID de ISO
		// (1.0.10118.3.0.49); iText y Bouncy Castle, el de TeleTrusT, que es el
		// que se prueba abajo.
	}
	s, err := operacionPublica(pub, firma)
	if err != nil {
		return corta, err
	}
	// El DigestInfo declara el largo del resumen: uno de otro largo no es de h.
	prefijo, ok := prefijosDigestInfo[h]
	if !ok || len(resumen) != h.Size() {
		return corta, fmt.Errorf("cms: resumen no admitido al verificar: %v", h)
	}
	k := (pub.N.BitLen() + 7) / 8
	t := append(append([]byte(nil), prefijo...), resumen...)
	if k < len(t)+11 {
		return corta, fmt.Errorf("%w: la firma no cuadra", ErrNoCorresponde)
	}
	em := s.FillBytes(make([]byte, k))
	// EM = 00 ‖ 01 ‖ FF…FF ‖ 00 ‖ DigestInfo: se construye y se compara entero, sin
	// leerlo campo a campo (así no cabe la falsificación de Bleichenbacher de 2006).
	esperado := make([]byte, k)
	esperado[1] = 1
	for i := 2; i < k-len(t)-1; i++ {
		esperado[i] = 0xFF
	}
	copy(esperado[k-len(t):], t)
	if subtle.ConstantTimeCompare(em, esperado) != 1 {
		return corta, fmt.Errorf("%w: la firma no cuadra", ErrNoCorresponde)
	}
	return corta, nil
}

// operacionPublica es RSAVP1 (RFC 8017 §5.2.2): firma^e mod n, para las claves que
// crypto/rsa no mira. La firma tiene que medir lo que el módulo y ser menor que él.
func operacionPublica(pub *rsa.PublicKey, firma []byte) (*big.Int, error) {
	// Con e = 1 la «firma» es el mensaje mismo y la falsifica cualquiera; un
	// exponente par no es RSA. crypto/rsa también los rechaza.
	if pub.E < 3 || pub.E%2 == 0 {
		return nil, errors.New("cms: clave RSA con un exponente que no vale")
	}
	s := new(big.Int).SetBytes(firma)
	if len(firma) != (pub.N.BitLen()+7)/8 || s.Cmp(pub.N) >= 0 {
		return nil, fmt.Errorf("%w: la firma no cuadra", ErrNoCorresponde)
	}
	return s.Exp(s, big.NewInt(int64(pub.E)), pub.N), nil
}

// verificarPSSPropio es EMSA-PSS-VERIFY (RFC 8017 §9.1.2) sobre RSAVP1, para un
// exponente que crypto/rsa no admite. La sal es la que declara la firma.
func verificarPSSPropio(pub *rsa.PublicKey, h crypto.Hash, resumen, firma []byte, sal int) error {
	noCuadra := fmt.Errorf("%w: la firma no cuadra", ErrNoCorresponde)
	m, err := operacionPublica(pub, firma)
	if err != nil {
		return err
	}
	// EM mide emBits = bits del módulo − 1: si m no cabe, los bits de la izquierda
	// que tenían que ser cero no lo son.
	emBits := pub.N.BitLen() - 1
	emLen, hLen := (emBits+7)/8, h.Size()
	if m.BitLen() > emBits || emLen < hLen+sal+2 {
		return noCuadra
	}
	em := m.FillBytes(make([]byte, emLen))
	if em[emLen-1] != 0xbc {
		return noCuadra
	}
	db, hh := em[:emLen-hLen-1], em[emLen-hLen-1:emLen-1]
	for i, b := range mgf1(h, hh, len(db)) {
		db[i] ^= b
	}
	db[0] &= 0xff >> (8*emLen - emBits)
	// DB = PS (ceros) ‖ 01 ‖ sal.
	relleno := len(db) - sal - 1
	for _, b := range db[:relleno] {
		if b != 0 {
			return noCuadra
		}
	}
	if db[relleno] != 1 {
		return noCuadra
	}
	r := h.New()
	r.Write(make([]byte, 8))
	r.Write(resumen)
	r.Write(db[relleno+1:])
	if subtle.ConstantTimeCompare(r.Sum(nil), hh) != 1 {
		return noCuadra
	}
	return nil
}

// mgf1 es la función de máscara de RFC 8017 §B.2.1.
func mgf1(h crypto.Hash, semilla []byte, largo int) []byte {
	out := make([]byte, 0, largo+h.Size())
	var contador [4]byte
	for i := uint32(0); len(out) < largo; i++ {
		binary.BigEndian.PutUint32(contador[:], i)
		r := h.New()
		r.Write(semilla)
		r.Write(contador[:])
		out = r.Sum(out)
	}
	return out[:largo]
}

// prefijosDigestInfo es el DigestInfo en DER de cada resumen, sin el resumen (RFC
// 8017 §9.2, nota 1).
var prefijosDigestInfo = map[crypto.Hash][]byte{
	crypto.SHA1:     {0x30, 0x21, 0x30, 0x09, 0x06, 0x05, 0x2b, 0x0e, 0x03, 0x02, 0x1a, 0x05, 0x00, 0x04, 0x14},
	crypto.SHA256:   {0x30, 0x31, 0x30, 0x0d, 0x06, 0x09, 0x60, 0x86, 0x48, 0x01, 0x65, 0x03, 0x04, 0x02, 0x01, 0x05, 0x00, 0x04, 0x20},
	crypto.SHA384:   {0x30, 0x41, 0x30, 0x0d, 0x06, 0x09, 0x60, 0x86, 0x48, 0x01, 0x65, 0x03, 0x04, 0x02, 0x02, 0x05, 0x00, 0x04, 0x30},
	crypto.SHA512:   {0x30, 0x51, 0x30, 0x0d, 0x06, 0x09, 0x60, 0x86, 0x48, 0x01, 0x65, 0x03, 0x04, 0x02, 0x03, 0x05, 0x00, 0x04, 0x40},
	crypto.SHA3_256: {0x30, 0x31, 0x30, 0x0d, 0x06, 0x09, 0x60, 0x86, 0x48, 0x01, 0x65, 0x03, 0x04, 0x02, 0x08, 0x05, 0x00, 0x04, 0x20},
	crypto.SHA3_384: {0x30, 0x41, 0x30, 0x0d, 0x06, 0x09, 0x60, 0x86, 0x48, 0x01, 0x65, 0x03, 0x04, 0x02, 0x09, 0x05, 0x00, 0x04, 0x30},
	crypto.SHA3_512: {0x30, 0x51, 0x30, 0x0d, 0x06, 0x09, 0x60, 0x86, 0x48, 0x01, 0x65, 0x03, 0x04, 0x02, 0x0a, 0x05, 0x00, 0x04, 0x40},
	// RIPEMD-160 con el OID de TeleTrusT (1.3.36.3.2.1) y NULL.
	crypto.RIPEMD160: {0x30, 0x21, 0x30, 0x09, 0x06, 0x05, 0x2b, 0x24, 0x03, 0x02, 0x01, 0x05, 0x00, 0x04, 0x14},
}
