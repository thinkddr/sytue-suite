// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Sobres CMS (EnvelopedData, RFC 5652 §6): abrir lo que se cifró PARA un
// certificado. Es lo que lleva dentro un PDF protegido con certificado
// (Adobe.PubSec): cada destinatario recibe la semilla del documento en un sobre
// que solo abre su clave privada.
//
// Se lee lo que emiten los que protegen PDF con certificado: el transporte de
// clave con RSA (PKCS#1 v1.5, el de Acrobat, iText y PDFBox, y RSAES-OAEP), el
// acuerdo de claves ECDH para certificados de curva elíptica (sobre_ecdh.go, el
// de pyHanko y openssl) y el contenido en AES-CBC (PDFBox 3, pyHanko), 3DES
// (Acrobat), RC2 (iText y PDFBox hasta la 2.x) o RC4.
//
// Y se escribe lo que todos abren (sobre_cifrar.go): AES-256-CBC con el
// transporte RSA PKCS#1 v1.5, o el acuerdo ECDH para un certificado EC, para
// «Proteger con certificado».
package cms

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/des" //nolint:gosec // G502: 3DES lo eligió quien cifró el sobre; solo se lee
	"crypto/rand"
	"crypto/rc4" //nolint:gosec // G503: ídem con RC4, el contenido de los sobres antiguos
	"crypto/rsa"
	"crypto/x509"
	"encoding/asn1"
	"errors"
	"fmt"
	"math/big"

	"git.sytue.eu/sytue/one/apps/nucleo/rc2"
)

var (
	oidEnvelopedData = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 3}
	oidRSAOAEP       = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 7}
	oidPSpecified    = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 9}
	oidAES128CBC     = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, 2}
	oidAES192CBC     = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, 22}
	oidAES256CBC     = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, 42}
	oidDESEDE3CBC    = asn1.ObjectIdentifier{1, 2, 840, 113549, 3, 7}
	oidRC2CBC        = asn1.ObjectIdentifier{1, 2, 840, 113549, 3, 2}
	oidRC4           = asn1.ObjectIdentifier{1, 2, 840, 113549, 3, 4}
)

var (
	// ErrNoEsDestinatario: el sobre no va dirigido a este certificado. Es lo que
	// distingue «este certificado no es» de «el sobre está roto».
	ErrNoEsDestinatario = errors.New("cms: el sobre no va dirigido a este certificado")
	// ErrSobre cubre lo demás: un sobre ilegible, un algoritmo que no se conoce o
	// una clave que no lo abre.
	ErrSobre = errors.New("cms: el sobre no se puede abrir")
)

type envelopedData struct {
	Version              int
	OriginatorInfo       asn1.RawValue `asn1:"optional,tag:0"`
	RecipientInfos       asn1.RawValue
	EncryptedContentInfo encryptedContentInfo
	UnprotectedAttrs     asn1.RawValue `asn1:"optional,tag:1"`
}

type encryptedContentInfo struct {
	ContentType asn1.ObjectIdentifier
	Algorithm   algorithmIdentifier
	Content     asn1.RawValue `asn1:"optional,tag:0"`
}

type keyTransRecipientInfo struct {
	Version      int
	RID          asn1.RawValue
	Algorithm    algorithmIdentifier
	EncryptedKey []byte
}

type parametrosOAEP struct {
	Hash   algorithmIdentifier `asn1:"optional,explicit,tag:0"`
	MGF    algorithmIdentifier `asn1:"optional,explicit,tag:1"`
	Fuente algorithmIdentifier `asn1:"optional,explicit,tag:2"`
}

// maxDestinatarios acota cuántos destinatarios se recorren: un sobre con miles
// es un sobre hecho para hacer trabajar al que lo abre.
const maxDestinatarios = 1024

// DescifrarSobre abre un EnvelopedData con la clave privada del certificado y
// devuelve su contenido. Si el sobre no va dirigido a cert, ErrNoEsDestinatario.
//
// La clave es un crypto.Decrypter RSA para los sobres de transporte de clave, o
// una clave de curva elíptica (*ecdsa.PrivateKey, como la da un `.p12`, o
// *ecdh.PrivateKey) para los de acuerdo de claves.
func DescifrarSobre(der []byte, cert *x509.Certificate, clave crypto.PrivateKey) ([]byte, error) {
	if cert == nil || clave == nil {
		return nil, fmt.Errorf("%w: falta el certificado o su clave", ErrSobre)
	}
	plano, err := berADer(der)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSobre, err)
	}
	var ci contentInfo
	if _, err := asn1.Unmarshal(plano, &ci); err != nil || !ci.ContentType.Equal(oidEnvelopedData) {
		return nil, fmt.Errorf("%w: no es un EnvelopedData", ErrSobre)
	}
	var ed envelopedData
	if _, err := asn1.Unmarshal(ci.Content.Bytes, &ed); err != nil {
		return nil, fmt.Errorf("%w: EnvelopedData ilegible", ErrSobre)
	}
	d, ok := destinatarioDe(ed.RecipientInfos.Bytes, cert)
	if !ok {
		return nil, ErrNoEsDestinatario
	}
	var sesion []byte
	if d.acuerdo != nil {
		sesion, err = abrirAcuerdo(d.acuerdo, d.envuelta, clave)
	} else {
		sesion, err = abrirClave(d.transporte, clave)
	}
	if err != nil {
		return nil, err
	}
	defer clear(sesion)
	return descifrarContenido(ed.EncryptedContentInfo, sesion)
}

// suSobre es el RecipientInfo dirigido al certificado: de transporte de clave
// (RSA), o de acuerdo de claves (ECDH) con la clave envuelta que le toca.
type suSobre struct {
	transporte keyTransRecipientInfo
	acuerdo    *keyAgreeRecipientInfo
	envuelta   []byte
}

// destinatarioDe busca, entre los RecipientInfo, el dirigido a cert, por emisor y
// serie o por el identificador de su clave: uno de transporte de clave
// (KeyTransRecipientInfo), o una de las claves de un acuerdo
// (KeyAgreeRecipientInfo, [1]). Los de contraseña o de clave compartida no son de
// un certificado y se saltan.
func destinatarioDe(set []byte, cert *x509.Certificate) (suSobre, bool) {
	for resto, n := set, 0; len(resto) > 0 && n < maxDestinatarios; n++ {
		var ri asn1.RawValue
		var err error
		if resto, err = asn1.Unmarshal(resto, &ri); err != nil {
			break
		}
		switch {
		case ri.Class == asn1.ClassUniversal && ri.Tag == asn1.TagSequence:
			var k keyTransRecipientInfo
			if _, err := asn1.Unmarshal(ri.FullBytes, &k); err == nil && esDe(k.RID, cert) {
				return suSobre{transporte: k}, true
			}
		case ri.Class == asn1.ClassContextSpecific && ri.Tag == 1 && ri.IsCompound:
			var k keyAgreeRecipientInfo
			if _, err := asn1.UnmarshalWithParams(ri.FullBytes, &k, "tag:1"); err != nil {
				continue
			}
			// Un acuerdo lleva una clave por destinatario, y cuentan para el techo.
			for _, c := range k.Claves {
				n++
				if n >= maxDestinatarios {
					break
				}
				if esDe(c.RID, cert) {
					return suSobre{acuerdo: &k, envuelta: c.EncryptedKey}, true
				}
			}
		}
	}
	return suSobre{}, false
}

// esDe compara el RecipientIdentifier con el certificado. El [0] es el
// identificador de clave: suelto en un transporte de clave, y al principio de un
// RecipientKeyIdentifier en un acuerdo.
func esDe(rid asn1.RawValue, cert *x509.Certificate) bool {
	if rid.Class == asn1.ClassContextSpecific && rid.Tag == 0 {
		ski := rid.Bytes
		if rid.IsCompound {
			if _, err := asn1.Unmarshal(rid.Bytes, &ski); err != nil {
				return false
			}
		}
		return len(cert.SubjectKeyId) > 0 && bytes.Equal(ski, cert.SubjectKeyId)
	}
	var ias struct {
		Issuer asn1.RawValue
		Serial *big.Int
	}
	if _, err := asn1.Unmarshal(rid.FullBytes, &ias); err != nil || ias.Serial == nil {
		return false
	}
	return bytes.Equal(ias.Issuer.FullBytes, cert.RawIssuer) && ias.Serial.Cmp(cert.SerialNumber) == 0
}

// abrirClave descifra la clave de contenido con la clave privada RSA.
func abrirClave(k keyTransRecipientInfo, privada crypto.PrivateKey) ([]byte, error) {
	clave, ok := privada.(crypto.Decrypter)
	if !ok {
		return nil, fmt.Errorf("%w: el sobre es para una clave RSA", ErrSobre)
	}
	if _, esRSA := clave.Public().(*rsa.PublicKey); !esRSA {
		return nil, fmt.Errorf("%w: el sobre es para una clave RSA", ErrSobre)
	}
	var opts crypto.DecrypterOpts
	switch {
	case k.Algorithm.Algorithm.Equal(oidRSAEncryption):
		// Lo que escriben Acrobat, Foxit, iText y PDFBox. Sin oráculo de relleno que
		// temer: la clave privada es la de quien abre, y descifra lo suyo.
		opts = &rsa.PKCS1v15DecryptOptions{} //nolint:staticcheck // SA1019: lo fija el formato de los sobres que se abren
	case k.Algorithm.Algorithm.Equal(oidRSAOAEP):
		o, err := opcionesOAEP(k.Algorithm.Parameters)
		if err != nil {
			return nil, err
		}
		opts = o
	default:
		return nil, fmt.Errorf("%w: transporte de clave %v desconocido", ErrSobre, k.Algorithm.Algorithm)
	}
	sesion, err := clave.Decrypt(rand.Reader, k.EncryptedKey, opts)
	if err != nil {
		return nil, fmt.Errorf("%w: la clave privada no abre el sobre", ErrSobre)
	}
	return sesion, nil
}

// opcionesOAEP lee RSAES-OAEP-params (RFC 4055 §4.1): SHA-1 y la etiqueta vacía
// si no dice otra cosa.
func opcionesOAEP(raw asn1.RawValue) (*rsa.OAEPOptions, error) {
	o := &rsa.OAEPOptions{Hash: crypto.SHA1, MGFHash: crypto.SHA1}
	if len(raw.FullBytes) == 0 || raw.Tag == asn1.TagNull {
		return o, nil
	}
	var p parametrosOAEP
	if _, err := asn1.Unmarshal(raw.FullBytes, &p); err != nil {
		return nil, fmt.Errorf("%w: parámetros OAEP ilegibles", ErrSobre)
	}
	if p.Hash.Algorithm != nil {
		h, err := hashFromOIDLegado(p.Hash.Algorithm)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrSobre, err)
		}
		o.Hash = h
	}
	if p.MGF.Algorithm != nil {
		var dentro algorithmIdentifier
		if !p.MGF.Algorithm.Equal(oidMGF1) {
			return nil, fmt.Errorf("%w: función de máscara desconocida", ErrSobre)
		}
		if _, err := asn1.Unmarshal(p.MGF.Parameters.FullBytes, &dentro); err != nil {
			return nil, fmt.Errorf("%w: parámetros de MGF1 ilegibles", ErrSobre)
		}
		h, err := hashFromOIDLegado(dentro.Algorithm)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrSobre, err)
		}
		o.MGFHash = h
	}
	if p.Fuente.Algorithm != nil {
		if !p.Fuente.Algorithm.Equal(oidPSpecified) {
			return nil, fmt.Errorf("%w: etiqueta OAEP desconocida", ErrSobre)
		}
		var etiqueta []byte
		if _, err := asn1.Unmarshal(p.Fuente.Parameters.FullBytes, &etiqueta); err != nil {
			return nil, fmt.Errorf("%w: etiqueta OAEP ilegible", ErrSobre)
		}
		o.Label = etiqueta
	}
	return o, nil
}

// hashFromOIDLegado es hashFromOID más SHA-1, que en un sobre (a diferencia de
// una firma) no es un riesgo: OAEP con SHA-1 sigue siendo seguro, y es su valor
// por defecto.
func hashFromOIDLegado(oid asn1.ObjectIdentifier) (crypto.Hash, error) {
	if oid.Equal(oidSHA1) {
		return crypto.SHA1, nil
	}
	return hashFromOID(oid)
}

// descifrarContenido abre el contenido cifrado con la clave de sesión.
func descifrarContenido(eci encryptedContentInfo, clave []byte) ([]byte, error) {
	cifrado := octetosImplicitos(eci.Content)
	alg := eci.Algorithm.Algorithm
	var bloques []cipher.Block
	var iv []byte
	var err error
	switch {
	case alg.Equal(oidAES128CBC), alg.Equal(oidAES192CBC), alg.Equal(oidAES256CBC):
		var b cipher.Block
		b, err = aes.NewCipher(clave)
		bloques = append(bloques, b)
		iv, _ = octetos(eci.Algorithm.Parameters)
	case alg.Equal(oidDESEDE3CBC):
		var b cipher.Block
		b, err = tripleDES(clave)
		bloques = append(bloques, b)
		iv, _ = octetos(eci.Algorithm.Parameters)
	case alg.Equal(oidRC2CBC):
		var bits []int
		bits, iv, err = parametrosRC2(eci.Algorithm.Parameters, len(clave))
		for _, n := range bits {
			if err != nil {
				break
			}
			var b cipher.Block
			b, err = rc2.New(clave, n)
			bloques = append(bloques, b)
		}
	case alg.Equal(oidRC4):
		return descifrarRC4(clave, cifrado)
	default:
		return nil, fmt.Errorf("%w: cifrado de contenido %v desconocido", ErrSobre, alg)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSobre, err)
	}
	t := bloques[0].BlockSize()
	if len(iv) != t || len(cifrado) == 0 || len(cifrado)%t != 0 {
		return nil, fmt.Errorf("%w: contenido cifrado con longitud inválida", ErrSobre)
	}
	out := make([]byte, len(cifrado))
	for _, bloque := range bloques {
		cipher.NewCBCDecrypter(bloque, iv).CryptBlocks(out, cifrado)
		if claro, ok := quitarRelleno(out, t); ok {
			return claro, nil
		}
	}
	// Con la clave de sesión equivocada (una clave privada que no es la del sobre
	// y que el relleno de PKCS#1 dejó pasar), el relleno sale mal.
	return nil, fmt.Errorf("%w: la clave privada no abre el sobre", ErrSobre)
}

// quitarRelleno quita el relleno PKCS#7 de CMS (RFC 5652 §6.3), si lo hay.
func quitarRelleno(out []byte, t int) ([]byte, bool) {
	ultimo := out[len(out)-1]
	n := int(ultimo)
	if n < 1 || n > t || !bytes.Equal(out[len(out)-n:], bytes.Repeat([]byte{ultimo}, n)) {
		return nil, false
	}
	return out[:len(out)-n], true
}

// tripleDES admite, además de las tres claves de des-ede3-cbc, la de 16 bytes:
// dos claves, con la primera otra vez al final (K1 K2 K1). pubkey-3des-test.pdf
// (pyHanko) trae así su sobre, que pyHanko abre y openssl no.
func tripleDES(clave []byte) (cipher.Block, error) {
	if len(clave) == 16 {
		tres := make([]byte, 0, 24)
		tres = append(append(tres, clave...), clave[:8]...)
		defer clear(tres)
		return des.NewTripleDESCipher(tres) //nolint:gosec // G401: ver el import
	}
	return des.NewTripleDESCipher(clave) //nolint:gosec // G401: ver el import
}

// descifrarRC4 abre un contenido en RC4, que es de flujo: sin vector inicial ni
// relleno que delate una clave equivocada. Eso ya lo dice el relleno de PKCS#1 de
// la clave de sesión, y lo que se lee después con ella. Lo abre pyHanko
// (minimal-pubkey-rc4-envelope.pdf).
func descifrarRC4(clave, cifrado []byte) ([]byte, error) {
	flujo, err := rc4.NewCipher(clave) //nolint:gosec // G405: ver el import
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSobre, err)
	}
	if len(cifrado) == 0 {
		return nil, fmt.Errorf("%w: contenido cifrado con longitud inválida", ErrSobre)
	}
	out := make([]byte, len(cifrado))
	flujo.XORKeyStream(out, cifrado)
	return out, nil
}

// octetosImplicitos es el contenido de un [0] IMPLICIT OCTET STRING, que en
// BER puede venir troceado en varios OCTET STRING.
func octetosImplicitos(v asn1.RawValue) []byte {
	if !v.IsCompound {
		return v.Bytes
	}
	var out []byte
	for resto := v.Bytes; len(resto) > 0; {
		var trozo asn1.RawValue
		var err error
		if resto, err = asn1.Unmarshal(resto, &trozo); err != nil {
			return nil
		}
		out = append(out, octetosImplicitos(trozo)...)
	}
	return out
}

func octetos(v asn1.RawValue) ([]byte, error) {
	var b []byte
	_, err := asn1.Unmarshal(v.FullBytes, &b)
	return b, err
}

// parametrosRC2 lee RC2-CBCParameter (RFC 2268 §6) y devuelve los bits efectivos
// que se prueban, en orden. La versión los codifica con una tabla propia, de la que
// solo se usan tres valores: 40, 64 y 128 bits. Si falta, la norma dice 32 (RFC
// 8018 §B.2.3); pero los sobres que llegan sin versión usan la longitud de la clave
// (pubkey-rc2-test.pdf de pyHanko: con 32 bits sale ruido y con 128 la semilla), y
// RC2 de 32 bits no lo escribe nadie. Se prueba primero esa longitud y después 32:
// el relleno dice cuál era.
func parametrosRC2(v asn1.RawValue, largoClave int) ([]int, []byte, error) {
	sinVersion := func() []int {
		if largoClave*8 == 32 {
			return []int{32}
		}
		return []int{largoClave * 8, 32}
	}
	if v.Tag == asn1.TagOctetString {
		iv, err := octetos(v)
		return sinVersion(), iv, err
	}
	var p struct {
		Version int `asn1:"optional"`
		IV      []byte
	}
	p.Version = -1
	if _, err := asn1.Unmarshal(v.FullBytes, &p); err != nil {
		return nil, nil, errors.New("parámetros de RC2 ilegibles")
	}
	switch {
	case p.Version < 0:
		return sinVersion(), p.IV, nil
	case p.Version >= 256:
		return []int{p.Version}, p.IV, nil
	}
	if bits, ok := bitsDeVersionRC2[p.Version]; ok {
		return []int{bits}, p.IV, nil
	}
	return nil, nil, fmt.Errorf("versión de RC2 %d desconocida", p.Version)
}

// bitsDeVersionRC2 son las entradas de la tabla de RFC 2268 §6 que se usan.
var bitsDeVersionRC2 = map[int]int{160: 40, 120: 64, 58: 128}
