// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cms

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/subtle"
	"crypto/x509"
	"encoding/asn1"
	"encoding/binary"
	"errors"
	"fmt"
)

// SOBRES PARA CERTIFICADOS DE CURVA ELÍPTICA: el KeyAgreeRecipientInfo de RFC 5753
// (ECDH efímero-estático, «dhSinglePass»). Una clave EC no cifra: acuerda. Quien
// cifra crea una clave efímera en la curva del destinatario y, con la pública de
// este, saca un secreto que solo los dos pueden calcular. De ese secreto deriva (KDF
// de ANSI X9.63) la clave que envuelve la de sesión (AES key wrap, RFC 3394), y deja
// en el sobre su clave pública efímera. Quien abre hace el mismo acuerdo con su
// clave privada.
//
// Se lee lo que escriben openssl (con el KDF de SHA-1 por defecto) y pyHanko, y se
// escribe lo mismo que pyHanko: el KDF y la envoltura a la medida de la curva.

var (
	// dhSinglePass-stdDH-sha*kdf-scheme (SEC 1 y RFC 5753 §7.1.4) y las variantes con
	// cofactor, que en las curvas de NIST (cofactor 1) son el mismo cálculo.
	oidECDHSHA1KDF           = asn1.ObjectIdentifier{1, 3, 133, 16, 840, 63, 0, 2}
	oidECDHCofactorSHA1KDF   = asn1.ObjectIdentifier{1, 3, 133, 16, 840, 63, 0, 3}
	oidECDHSHA256KDF         = asn1.ObjectIdentifier{1, 3, 132, 1, 11, 1}
	oidECDHSHA384KDF         = asn1.ObjectIdentifier{1, 3, 132, 1, 11, 2}
	oidECDHSHA512KDF         = asn1.ObjectIdentifier{1, 3, 132, 1, 11, 3}
	oidECDHSHA224KDF         = asn1.ObjectIdentifier{1, 3, 132, 1, 11, 0}
	oidECDHCofactorSHA224KDF = asn1.ObjectIdentifier{1, 3, 132, 1, 14, 0}
	oidECDHCofactorSHA256KDF = asn1.ObjectIdentifier{1, 3, 132, 1, 14, 1}
	oidECDHCofactorSHA384KDF = asn1.ObjectIdentifier{1, 3, 132, 1, 14, 2}
	oidECDHCofactorSHA512KDF = asn1.ObjectIdentifier{1, 3, 132, 1, 14, 3}
	oidAES128Wrap            = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, 5}
	oidAES192Wrap            = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, 25}
	oidAES256Wrap            = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, 45}
	kdfDeAcuerdo             = []struct {
		oid  asn1.ObjectIdentifier
		hash crypto.Hash
	}{
		// SHA-1 aquí no firma nada: deriva una clave de un secreto que nadie más
		// conoce, y es lo que openssl escribe si no se le pide otra cosa.
		{oidECDHSHA1KDF, crypto.SHA1},
		{oidECDHCofactorSHA1KDF, crypto.SHA1},
		{oidECDHSHA224KDF, crypto.SHA224},
		{oidECDHCofactorSHA224KDF, crypto.SHA224},
		{oidECDHSHA256KDF, crypto.SHA256},
		{oidECDHCofactorSHA256KDF, crypto.SHA256},
		{oidECDHSHA384KDF, crypto.SHA384},
		{oidECDHCofactorSHA384KDF, crypto.SHA384},
		{oidECDHSHA512KDF, crypto.SHA512},
		{oidECDHCofactorSHA512KDF, crypto.SHA512},
	}
	envolturas = []struct {
		oid asn1.ObjectIdentifier
		tam int
	}{{oidAES128Wrap, 16}, {oidAES192Wrap, 24}, {oidAES256Wrap, 32}}
)

// keyAgreeRecipientInfo (RFC 5652 §6.2.2) va en el SET como [1] IMPLICIT.
type keyAgreeRecipientInfo struct {
	Version int
	// Originator es el [0] EXPLICIT: dentro, la clave pública efímera ([1]
	// originatorKey), que es lo único que usa el ECDH efímero-estático.
	Originator asn1.RawValue `asn1:"explicit,tag:0"`
	UKM        []byte        `asn1:"optional,explicit,tag:1"`
	Algorithm  algorithmIdentifier
	Claves     []recipientEncryptedKey
}

type recipientEncryptedKey struct {
	RID          asn1.RawValue
	EncryptedKey []byte
}

// clavePublica es el OriginatorPublicKey, que tiene la forma de un
// SubjectPublicKeyInfo.
type clavePublica struct {
	Algorithm algorithmIdentifier
	PublicKey asn1.BitString
}

// infoCompartida es el ECC-CMS-SharedInfo (RFC 5753 §7.2), lo que el KDF mezcla con
// el secreto para que la clave derivada dependa del algoritmo y del tamaño.
type infoCompartida struct {
	KeyInfo     asn1.RawValue
	EntityUInfo []byte `asn1:"optional,explicit,tag:0"`
	SuppPubInfo []byte `asn1:"explicit,tag:2"`
}

// abrirAcuerdo saca la clave de sesión envuelta para el destinatario con su clave
// privada de curva elíptica.
func abrirAcuerdo(k *keyAgreeRecipientInfo, envuelta []byte, clave crypto.PrivateKey) ([]byte, error) {
	priv, err := claveDeAcuerdo(clave)
	if err != nil {
		return nil, err
	}
	hash, ok := hashDeKDF(k.Algorithm.Algorithm)
	if !ok {
		return nil, fmt.Errorf("%w: acuerdo de claves %v desconocido", ErrSobre, k.Algorithm.Algorithm)
	}
	var envoltura algorithmIdentifier
	if resto, err := asn1.Unmarshal(k.Algorithm.Parameters.FullBytes, &envoltura); err != nil || len(resto) > 0 {
		return nil, fmt.Errorf("%w: el acuerdo no dice cómo se envuelve la clave", ErrSobre)
	}
	tam, ok := tamDeEnvoltura(envoltura.Algorithm)
	if !ok {
		return nil, fmt.Errorf("%w: envoltura de clave %v desconocida", ErrSobre, envoltura.Algorithm)
	}
	var origen clavePublica
	if _, err := asn1.UnmarshalWithParams(k.Originator.Bytes, &origen, "tag:1"); err != nil {
		// Un emisor identificado por su certificado es ECDH estático-estático, que no
		// escribe nadie que proteja PDF.
		return nil, fmt.Errorf("%w: el sobre no trae una clave pública efímera", ErrSobre)
	}
	efimera, err := priv.Curve().NewPublicKey(origen.PublicKey.RightAlign())
	if err != nil {
		return nil, fmt.Errorf("%w: la clave efímera no es de la curva del certificado", ErrSobre)
	}
	secreto, err := priv.ECDH(efimera)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSobre, err)
	}
	defer clear(secreto)
	kek, err := derivarX963(hash, secreto, k.Algorithm.Parameters.FullBytes, k.UKM, tam)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSobre, err)
	}
	defer clear(kek)
	sesion, err := desenvolverAES(kek, envuelta)
	if err != nil {
		return nil, fmt.Errorf("%w: la clave privada no abre el sobre", ErrSobre)
	}
	return sesion, nil
}

// claveDeAcuerdo es la clave privada como clave ECDH. Llega como la da el `.p12`
// (ECDSA), o ya como ECDH.
func claveDeAcuerdo(clave crypto.PrivateKey) (*ecdh.PrivateKey, error) {
	switch k := clave.(type) {
	case *ecdh.PrivateKey:
		return k, nil
	case *ecdsa.PrivateKey:
		p, err := k.ECDH()
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrSobre, err)
		}
		return p, nil
	}
	return nil, fmt.Errorf("%w: el sobre es para una clave de curva elíptica", ErrSobre)
}

func hashDeKDF(oid asn1.ObjectIdentifier) (crypto.Hash, bool) {
	for _, k := range kdfDeAcuerdo {
		if k.oid.Equal(oid) {
			return k.hash, true
		}
	}
	return 0, false
}

func tamDeEnvoltura(oid asn1.ObjectIdentifier) (int, bool) {
	for _, e := range envolturas {
		if e.oid.Equal(oid) {
			return e.tam, true
		}
	}
	return 0, false
}

// derivarX963 es el KDF de ANSI X9.63 (SEC 1 §3.6.1): resumen(secreto ‖ contador ‖
// SharedInfo) hasta tener tam bytes. El SharedInfo lleva el algoritmo que envuelve
// tal cual viene en el sobre, para derivar lo mismo que quien lo escribió.
func derivarX963(h crypto.Hash, secreto, envoltura, ukm []byte, tam int) ([]byte, error) {
	info, err := asn1.Marshal(infoCompartida{
		KeyInfo:     asn1.RawValue{FullBytes: envoltura},
		EntityUInfo: ukm,
		SuppPubInfo: binary.BigEndian.AppendUint32(nil, uint32(tam*8)), //nolint:gosec // G115: 16, 24 o 32 bytes
	})
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, tam+h.Size())
	for contador := uint32(1); len(out) < tam; contador++ {
		f := h.New()
		f.Write(secreto)
		f.Write(binary.BigEndian.AppendUint32(nil, contador))
		f.Write(info)
		out = f.Sum(out)
	}
	kek := bytes.Clone(out[:tam])
	clear(out)
	return kek, nil
}

// ivEnvoltura es el valor inicial por defecto de RFC 3394 §2.2.3.1: si al
// desenvolver no sale, la clave o los datos no son los buenos.
var ivEnvoltura = [8]byte{0xA6, 0xA6, 0xA6, 0xA6, 0xA6, 0xA6, 0xA6, 0xA6}

var errEnvoltura = errors.New("cms: la clave envuelta no se puede desenvolver")

// envolverAES es el AES key wrap de RFC 3394 §2.2.1.
func envolverAES(kek, clave []byte) ([]byte, error) {
	if len(clave) < 16 || len(clave)%8 != 0 {
		return nil, errEnvoltura
	}
	b, err := aes.NewCipher(kek)
	if err != nil {
		return nil, err
	}
	n := len(clave) / 8
	out := make([]byte, 8+len(clave))
	copy(out, ivEnvoltura[:])
	copy(out[8:], clave)
	var buf [16]byte
	defer clear(buf[:])
	for j := range 6 {
		for i := 1; i <= n; i++ {
			copy(buf[:8], out[:8])
			copy(buf[8:], out[8*i:8*i+8])
			b.Encrypt(buf[:], buf[:])
			t := uint64(n*j + i) //nolint:gosec // G115: n es pequeño
			binary.BigEndian.PutUint64(out[:8], binary.BigEndian.Uint64(buf[:8])^t)
			copy(out[8*i:8*i+8], buf[8:])
		}
	}
	return out, nil
}

// desenvolverAES es el inverso (RFC 3394 §2.2.2), con la comprobación del valor
// inicial en tiempo constante.
func desenvolverAES(kek, envuelta []byte) ([]byte, error) {
	if len(envuelta) < 24 || len(envuelta)%8 != 0 {
		return nil, errEnvoltura
	}
	b, err := aes.NewCipher(kek)
	if err != nil {
		return nil, err
	}
	n := len(envuelta)/8 - 1
	var a [8]byte
	copy(a[:], envuelta[:8])
	r := bytes.Clone(envuelta[8:])
	var buf [16]byte
	defer clear(buf[:])
	for j := 5; j >= 0; j-- {
		for i := n; i >= 1; i-- {
			t := uint64(n*j + i) //nolint:gosec // G115: n es pequeño
			binary.BigEndian.PutUint64(buf[:8], binary.BigEndian.Uint64(a[:])^t)
			copy(buf[8:], r[8*(i-1):8*i])
			b.Decrypt(buf[:], buf[:])
			copy(a[:], buf[:8])
			copy(r[8*(i-1):8*i], buf[8:])
		}
	}
	if subtle.ConstantTimeCompare(a[:], ivEnvoltura[:]) != 1 {
		clear(r)
		return nil, errEnvoltura
	}
	return r, nil
}

// ajustesDeAcuerdo son el KDF y la envoltura que se escriben para cada curva, los de
// pyHanko (y RFC 5008): el resumen y la clave que envuelve, a la altura de la curva.
func ajustesDeAcuerdo(c ecdh.Curve) (kdf, envoltura asn1.ObjectIdentifier, hash crypto.Hash, tam int, ok bool) {
	switch c {
	case ecdh.P256():
		return oidECDHSHA256KDF, oidAES128Wrap, crypto.SHA256, 16, true
	case ecdh.P384():
		return oidECDHSHA384KDF, oidAES192Wrap, crypto.SHA384, 24, true
	case ecdh.P521():
		return oidECDHSHA512KDF, oidAES256Wrap, crypto.SHA512, 32, true
	}
	return nil, nil, 0, 0, false
}

// destinatarioECDH es el KeyAgreeRecipientInfo de un certificado de curva elíptica:
// versión 3, la clave pública efímera, el KDF con su envoltura y la clave de sesión
// envuelta para el destinatario, identificado por emisor y serie.
func destinatarioECDH(c *x509.Certificate, pub *ecdsa.PublicKey, sesion []byte) ([]byte, error) {
	// Con usos declarados, una clave EC que no acuerda claves es de firmar. RFC 5480
	// pide keyAgreement, pero hay emisores (y pyHanko, que lo exige) que ponen
	// keyEncipherment para decir lo mismo: cualquiera de los dos vale.
	if c.KeyUsage != 0 && c.KeyUsage&(x509.KeyUsageKeyAgreement|x509.KeyUsageKeyEncipherment) == 0 {
		return nil, fmt.Errorf("%w: el uso de la clave de %q no permite cifrar", ErrDestinatarioNoUsable, c.Subject.CommonName)
	}
	suya, err := pub.ECDH()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDestinatarioNoUsable, err)
	}
	kdf, oidEnvoltura, hash, tam, ok := ajustesDeAcuerdo(suya.Curve())
	if !ok {
		return nil, fmt.Errorf("%w: la curva de %q no se usa para cifrar", ErrDestinatarioNoUsable, c.Subject.CommonName)
	}
	efimera, err := suya.Curve().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	secreto, err := efimera.ECDH(suya)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDestinatarioNoUsable, err)
	}
	defer clear(secreto)
	envoltura, err := asn1.Marshal(algorithmIdentifier{Algorithm: oidEnvoltura})
	if err != nil {
		return nil, err
	}
	kek, err := derivarX963(hash, secreto, envoltura, nil, tam)
	if err != nil {
		return nil, err
	}
	defer clear(kek)
	envuelta, err := envolverAES(kek, sesion)
	if err != nil {
		return nil, err
	}
	// La clave efímera va como en un certificado: id-ecPublicKey con su curva.
	spki, err := x509.MarshalPKIXPublicKey(efimera.PublicKey())
	if err != nil {
		return nil, err
	}
	var origen clavePublica
	if _, err := asn1.Unmarshal(spki, &origen); err != nil {
		return nil, err
	}
	origenDER, err := asn1.MarshalWithParams(origen, "tag:1")
	if err != nil {
		return nil, err
	}
	rid, err := asn1.Marshal(issuerAndSerial{Issuer: asn1.RawValue{FullBytes: c.RawIssuer}, Serial: c.SerialNumber})
	if err != nil {
		return nil, err
	}
	return asn1.MarshalWithParams(keyAgreeRecipientInfo{
		Version: 3,
		// encoding/asn1 no envuelve un RawValue en su etiqueta EXPLICIT al escribir:
		// el [0] se pone a mano, y al leer llega entero (por eso se lee su .Bytes).
		Originator: asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: origenDER},
		Algorithm:  algorithmIdentifier{Algorithm: kdf, Parameters: asn1.RawValue{FullBytes: envoltura}},
		Claves:     []recipientEncryptedKey{{RID: asn1.RawValue{FullBytes: rid}, EncryptedKey: envuelta}},
	}, "tag:1")
}
