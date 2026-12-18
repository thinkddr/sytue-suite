// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cms

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/asn1"
	"errors"
	"fmt"
)

// ErrDestinatarioNoUsable: el certificado no sirve para cifrarle nada (su clave no
// es RSA ni de una curva de NIST, o su uso de clave no deja cifrar con ella).
var ErrDestinatarioNoUsable = errors.New("cms: el certificado no sirve para cifrarle un sobre")

// CifrarSobre mete contenido en un EnvelopedData para los certificados dados: el
// contenido en AES-256-CBC y, para cada destinatario, la clave de sesión cifrada
// con su clave pública RSA, o envuelta con un acuerdo ECDH si su clave es de curva
// elíptica (sobre_ecdh.go), identificado por emisor y número de serie.
//
// El transporte de clave es PKCS#1 v1.5, no OAEP: es el que abren Acrobat, Foxit,
// iText y PDFBox en un PDF protegido con certificado, y quien lo descifra es el
// propio destinatario con su clave, sin un servidor que conteste a terceros.
func CifrarSobre(contenido []byte, para []*x509.Certificate) ([]byte, error) {
	if len(para) == 0 {
		return nil, fmt.Errorf("%w: no hay destinatarios", ErrDestinatarioNoUsable)
	}
	sesion := make([]byte, 32)
	iv := make([]byte, aes.BlockSize)
	if _, err := rand.Read(sesion); err != nil {
		return nil, err
	}
	if _, err := rand.Read(iv); err != nil {
		return nil, err
	}
	defer clear(sesion)

	var ris []byte
	version := 0
	for _, c := range para {
		if c == nil {
			return nil, fmt.Errorf("%w: certificado vacío", ErrDestinatarioNoUsable)
		}
		var ri []byte
		var err error
		switch pub := c.PublicKey.(type) {
		case *rsa.PublicKey:
			ri, err = destinatarioRSA(c, pub, sesion)
		case *ecdsa.PublicKey:
			ri, err = destinatarioECDH(c, pub, sesion)
			// Un acuerdo de claves (versión 3) sube el sobre a la versión 2.
			version = 2
		default:
			err = fmt.Errorf("%w: la clave de %q no es RSA ni de curva elíptica", ErrDestinatarioNoUsable, c.Subject.CommonName)
		}
		if err != nil {
			return nil, err
		}
		ris = append(ris, ri...)
	}
	cifrado, err := cifrarAESCBC(sesion, iv, contenido)
	if err != nil {
		return nil, err
	}
	parametros, err := asn1.Marshal(iv)
	if err != nil {
		return nil, err
	}
	ed, err := asn1.Marshal(envelopedData{
		// RFC 5652 §6.1: sin originatorInfo ni atributos, 0 si todos son
		// KeyTransRecipientInfo de versión 0, y 2 si hay algún acuerdo.
		Version:        version,
		RecipientInfos: asn1.RawValue{Class: asn1.ClassUniversal, Tag: asn1.TagSet, IsCompound: true, Bytes: ris},
		EncryptedContentInfo: encryptedContentInfo{
			ContentType: oidData,
			Algorithm:   algorithmIdentifier{Algorithm: oidAES256CBC, Parameters: asn1.RawValue{FullBytes: parametros}},
			Content:     asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, Bytes: cifrado},
		},
	})
	if err != nil {
		return nil, err
	}
	return asn1.Marshal(contentInfo{
		ContentType: oidEnvelopedData,
		Content:     asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: ed},
	})
}

// destinatarioRSA es el KeyTransRecipientInfo de un certificado: versión 0, emisor y
// serie, rsaEncryption y la clave de sesión cifrada con su clave pública.
func destinatarioRSA(c *x509.Certificate, pub *rsa.PublicKey, sesion []byte) ([]byte, error) {
	// Un certificado que declara usos y no incluye cifrar claves no es para esto.
	if c.KeyUsage != 0 && c.KeyUsage&(x509.KeyUsageKeyEncipherment|x509.KeyUsageDataEncipherment) == 0 {
		return nil, fmt.Errorf("%w: el uso de la clave de %q no permite cifrar", ErrDestinatarioNoUsable, c.Subject.CommonName)
	}
	clave, err := rsa.EncryptPKCS1v15(rand.Reader, pub, sesion) //nolint:staticcheck // SA1019: el transporte que abren los lectores de PDF (ver CifrarSobre)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDestinatarioNoUsable, err)
	}
	rid, err := asn1.Marshal(issuerAndSerial{Issuer: asn1.RawValue{FullBytes: c.RawIssuer}, Serial: c.SerialNumber})
	if err != nil {
		return nil, err
	}
	return asn1.Marshal(keyTransRecipientInfo{
		Version:      0,
		RID:          asn1.RawValue{FullBytes: rid},
		Algorithm:    algorithmIdentifier{Algorithm: oidRSAEncryption, Parameters: asn1.NullRawValue},
		EncryptedKey: clave,
	})
}

// cifrarAESCBC cifra con relleno PKCS#7, que es el de CMS (RFC 5652 §6.3).
func cifrarAESCBC(clave, iv, datos []byte) ([]byte, error) {
	bloque, err := aes.NewCipher(clave)
	if err != nil {
		return nil, err
	}
	falta := aes.BlockSize - len(datos)%aes.BlockSize
	out := make([]byte, len(datos)+falta)
	copy(out, datos)
	for i := len(datos); i < len(out); i++ {
		out[i] = byte(falta) //nolint:gosec // G115: falta está entre 1 y 16
	}
	cipher.NewCBCEncrypter(bloque, iv).CryptBlocks(out, out)
	return out, nil
}
