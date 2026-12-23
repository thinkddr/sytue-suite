// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cms

import (
	"bytes"
	"crypto/cipher"
	"crypto/des" //nolint:gosec // G502: el test escribe el sobre de 3DES que se tiene que abrir
	"crypto/rc4" //nolint:gosec // G503: ídem con RC4
	"crypto/rsa"
	"encoding/asn1"
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/rc2"
)

// sobreLegado arma a mano un sobre para d: la clave de sesión cifrada con su RSA y
// el contenido ya cifrado con alg. Es lo que openssl no escribe.
func sobreLegado(t *testing.T, d destinatario, sesion []byte, alg asn1.ObjectIdentifier, parametros asn1.RawValue, cifrado []byte) []byte {
	t.Helper()
	ri, err := destinatarioRSA(d.cert, d.clave.Public().(*rsa.PublicKey), sesion)
	if err != nil {
		t.Fatal(err)
	}
	ed, err := asn1.Marshal(envelopedData{
		RecipientInfos: asn1.RawValue{Class: asn1.ClassUniversal, Tag: asn1.TagSet, IsCompound: true, Bytes: ri},
		EncryptedContentInfo: encryptedContentInfo{
			ContentType: oidData,
			Algorithm:   algorithmIdentifier{Algorithm: alg, Parameters: parametros},
			Content:     asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, Bytes: cifrado},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	der, err := asn1.Marshal(contentInfo{
		ContentType: oidEnvelopedData,
		Content:     asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: ed},
	})
	if err != nil {
		t.Fatal(err)
	}
	return der
}

// rellenarCBC cifra en CBC con el relleno de CMS.
func rellenarCBC(t *testing.T, b cipher.Block, iv, claro []byte) []byte {
	t.Helper()
	n := b.BlockSize() - len(claro)%b.BlockSize()
	out := append(append([]byte(nil), claro...), bytes.Repeat([]byte{byte(n)}, n)...) //nolint:gosec // G115: n es de 1 a 8
	cipher.NewCBCEncrypter(b, iv).CryptBlocks(out, out)
	return out
}

func parametrosDER(t *testing.T, v any) asn1.RawValue {
	t.Helper()
	der, err := asn1.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return asn1.RawValue{FullBytes: der}
}

// Tres sobres que pyHanko abre y openssl no, armados como los de sus ficheros de
// prueba: el contenido en RC4 (minimal-pubkey-rc4-envelope.pdf), des-ede3-cbc con
// una clave de 16 bytes, dos claves y la primera otra vez al final
// (pubkey-3des-test.pdf), y RC2 de 128 bits con los parámetros sin la versión, que
// según la norma serían 32 (pubkey-rc2-test.pdf). Los tres llevan una clave de
// sesión de 16 bytes, que es lo que traen esos ficheros.
//
// VISTO EN ROJO: antes, «cifrado de contenido 1.2.840.113549.3.4 desconocido»,
// «crypto/des: invalid key size 16» y «la clave privada no abre el sobre».
func TestDescifrarSobresQueOpenSSLNoEscribe(t *testing.T) {
	ana := nuevoDestinatario(t, "ana")
	semilla := append(bytes.Repeat([]byte{0x5a}, 20), 0xFF, 0xFF, 0xFF, 0xD5)
	sesion := []byte("0123456789abcdef")
	iv := []byte("vector 8")

	flujo, err := rc4.NewCipher(sesion) //nolint:gosec // G405: ver el import
	if err != nil {
		t.Fatal(err)
	}
	enRC4 := make([]byte, len(semilla))
	flujo.XORKeyStream(enRC4, semilla)

	tres, err := des.NewTripleDESCipher(append(append([]byte(nil), sesion...), sesion[:8]...)) //nolint:gosec // G405: ver el import
	if err != nil {
		t.Fatal(err)
	}
	r2, err := rc2.New(sesion, 128)
	if err != nil {
		t.Fatal(err)
	}
	sinVersion := struct{ IV []byte }{iv}

	casos := []struct {
		nombre     string
		alg        asn1.ObjectIdentifier
		parametros asn1.RawValue
		cifrado    []byte
	}{
		{"RC4", oidRC4, asn1.RawValue{}, enRC4},
		{"3DES de dos claves", oidDESEDE3CBC, parametrosDER(t, iv), rellenarCBC(t, tres, iv, semilla)},
		{"RC2 de 128 sin versión", oidRC2CBC, parametrosDER(t, sinVersion), rellenarCBC(t, r2, iv, semilla)},
		{"RC2 de 128 con solo el IV", oidRC2CBC, parametrosDER(t, iv), rellenarCBC(t, r2, iv, semilla)},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			sobre := sobreLegado(t, ana, sesion, c.alg, c.parametros, c.cifrado)
			claro, err := DescifrarSobre(sobre, ana.cert, ana.clave)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(claro, semilla) {
				t.Errorf("contenido %x, quería %x", claro, semilla)
			}
		})
	}

	// RC2 de 32 bits, que es lo que la norma da por omisión, se sigue abriendo
	// detrás de la longitud de la clave: el relleno dice cuál era.
	r232, err := rc2.New(sesion, 32)
	if err != nil {
		t.Fatal(err)
	}
	sobre := sobreLegado(t, ana, sesion, oidRC2CBC, parametrosDER(t, sinVersion), rellenarCBC(t, r232, iv, semilla))
	if claro, err := DescifrarSobre(sobre, ana.cert, ana.clave); err != nil || !bytes.Equal(claro, semilla) {
		t.Errorf("RC2 de 32 sin versión: %x, %v", claro, err)
	}

	// Un cifrado que no se conoce sigue siendo un sobre que no se abre.
	otro := asn1.ObjectIdentifier{2, 999}
	sobre = sobreLegado(t, ana, sesion, otro, asn1.RawValue{}, enRC4)
	if _, err := DescifrarSobre(sobre, ana.cert, ana.clave); !errors.Is(err, ErrSobre) {
		t.Errorf("cifrado %v: %v", otro, err)
	}
}
