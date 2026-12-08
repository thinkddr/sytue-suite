// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package rc2 es el cifrado RC2 de RFC 2268, y existe SOLO para LEER formatos
// que lo llevan dentro:
//
//   - el `.p12` heredado: Windows (exportando sin «TripleDES-SHA1»), keytool de
//     Java hasta el JDK 11 y los gestores antiguos cifran la bolsa de
//     CERTIFICADOS con pbeWithSHA1And40BitRC2-CBC. Sin RC2 no se lee el
//     certificado, y quien lo tiene no puede firmar con él;
//   - el sobre CMS con el que iText (y PDFBox hasta la 2.x) cifra la semilla de
//     un PDF protegido con certificado: RC2-CBC de 128 bits.
//
// Nada nuevo se cifra con RC2: está roto para cualquier uso que no sea abrir lo
// que otros cifraron hace años. La biblioteca estándar no lo trae y el de
// golang.org/x/crypto es interno, así que se escribe aquí, contra los vectores de
// la propia RFC.
package rc2

import (
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"math/bits"
)

// BlockSize es el tamaño de bloque de RC2: 64 bits.
const BlockSize = 8

// piTable es PITABLE de RFC 2268 §2: una permutación de 0..255 sacada de las
// cifras de pi.
var piTable = [256]byte{
	0xd9, 0x78, 0xf9, 0xc4, 0x19, 0xdd, 0xb5, 0xed, 0x28, 0xe9, 0xfd, 0x79, 0x4a, 0xa0, 0xd8, 0x9d,
	0xc6, 0x7e, 0x37, 0x83, 0x2b, 0x76, 0x53, 0x8e, 0x62, 0x4c, 0x64, 0x88, 0x44, 0x8b, 0xfb, 0xa2,
	0x17, 0x9a, 0x59, 0xf5, 0x87, 0xb3, 0x4f, 0x13, 0x61, 0x45, 0x6d, 0x8d, 0x09, 0x81, 0x7d, 0x32,
	0xbd, 0x8f, 0x40, 0xeb, 0x86, 0xb7, 0x7b, 0x0b, 0xf0, 0x95, 0x21, 0x22, 0x5c, 0x6b, 0x4e, 0x82,
	0x54, 0xd6, 0x65, 0x93, 0xce, 0x60, 0xb2, 0x1c, 0x73, 0x56, 0xc0, 0x14, 0xa7, 0x8c, 0xf1, 0xdc,
	0x12, 0x75, 0xca, 0x1f, 0x3b, 0xbe, 0xe4, 0xd1, 0x42, 0x3d, 0xd4, 0x30, 0xa3, 0x3c, 0xb6, 0x26,
	0x6f, 0xbf, 0x0e, 0xda, 0x46, 0x69, 0x07, 0x57, 0x27, 0xf2, 0x1d, 0x9b, 0xbc, 0x94, 0x43, 0x03,
	0xf8, 0x11, 0xc7, 0xf6, 0x90, 0xef, 0x3e, 0xe7, 0x06, 0xc3, 0xd5, 0x2f, 0xc8, 0x66, 0x1e, 0xd7,
	0x08, 0xe8, 0xea, 0xde, 0x80, 0x52, 0xee, 0xf7, 0x84, 0xaa, 0x72, 0xac, 0x35, 0x4d, 0x6a, 0x2a,
	0x96, 0x1a, 0xd2, 0x71, 0x5a, 0x15, 0x49, 0x74, 0x4b, 0x9f, 0xd0, 0x5e, 0x04, 0x18, 0xa4, 0xec,
	0xc2, 0xe0, 0x41, 0x6e, 0x0f, 0x51, 0xcb, 0xcc, 0x24, 0x91, 0xaf, 0x50, 0xa1, 0xf4, 0x70, 0x39,
	0x99, 0x7c, 0x3a, 0x85, 0x23, 0xb8, 0xb4, 0x7a, 0xfc, 0x02, 0x36, 0x5b, 0x25, 0x55, 0x97, 0x31,
	0x2d, 0x5d, 0xfa, 0x98, 0xe3, 0x8a, 0x92, 0xae, 0x05, 0xdf, 0x29, 0x10, 0x67, 0x6c, 0xba, 0xc9,
	0xd3, 0x00, 0xe6, 0xcf, 0xe1, 0x9e, 0xa8, 0x2c, 0x63, 0x16, 0x01, 0x3f, 0x58, 0xe2, 0x89, 0xa9,
	0x0d, 0x38, 0x34, 0x1b, 0xab, 0x33, 0xff, 0xb0, 0xbb, 0x48, 0x0c, 0x5f, 0xb9, 0xb1, 0xcd, 0x2e,
	0xc5, 0xf3, 0xdb, 0x47, 0xe5, 0xa5, 0x9c, 0x77, 0x0a, 0xa6, 0x20, 0x68, 0xfe, 0x7f, 0xc1, 0xad,
}

type bloque struct{ k [64]uint16 }

// New devuelve RC2 con la clave dada (1 a 128 bytes) y bitsEfectivos de clave
// efectiva (1 a 1024). bitsEfectivos es lo que se negocia aparte de la clave:
// el «40» de RC2-40 lo es aunque la clave mida cinco bytes.
func New(clave []byte, bitsEfectivos int) (cipher.Block, error) {
	if len(clave) < 1 || len(clave) > 128 {
		return nil, errors.New("rc2: la clave tiene que medir entre 1 y 128 bytes")
	}
	if bitsEfectivos < 1 || bitsEfectivos > 1024 {
		return nil, errors.New("rc2: la clave efectiva tiene que medir entre 1 y 1024 bits")
	}
	// Expansión de la clave, RFC 2268 §2.
	var l [128]byte
	t := len(clave)
	copy(l[:], clave)
	for i := t; i < 128; i++ {
		l[i] = piTable[l[i-1]+l[i-t]]
	}
	t8 := (bitsEfectivos + 7) / 8
	tm := byte(0xff >> uint(8*t8-bitsEfectivos)) //nolint:gosec // G115: 0 ≤ 8*t8-bits < 8
	l[128-t8] = piTable[l[128-t8]&tm]
	for i := 127 - t8; i >= 0; i-- {
		l[i] = piTable[l[i+1]^l[i+t8]]
	}
	b := &bloque{}
	for i := range b.k {
		b.k[i] = uint16(l[2*i]) | uint16(l[2*i+1])<<8
	}
	return b, nil
}

func (*bloque) BlockSize() int { return BlockSize }

// rotaciones son los desplazamientos de cada palabra en una ronda de mezcla.
var rotaciones = [4]int{1, 2, 3, 5}

// palabras lee el bloque como cuatro palabras de 16 bits en little-endian.
func palabras(src []byte) [4]uint16 {
	le := binary.LittleEndian
	return [4]uint16{le.Uint16(src), le.Uint16(src[2:]), le.Uint16(src[4:]), le.Uint16(src[6:])}
}

func escribir(dst []byte, r [4]uint16) {
	for i, w := range r {
		binary.LittleEndian.PutUint16(dst[2*i:], w)
	}
}

// Encrypt cifra un bloque (RFC 2268 §3): cinco rondas de mezcla, una de
// trituración, seis de mezcla, una de trituración y cinco de mezcla.
func (b *bloque) Encrypt(dst, src []byte) {
	if len(src) < BlockSize || len(dst) < BlockSize {
		panic("rc2: bloque incompleto")
	}
	r := palabras(src)
	j := 0
	mezclar := func() {
		for i := range 4 {
			r[i] += b.k[j] + (r[(i+3)%4] & r[(i+2)%4]) + (^r[(i+3)%4] & r[(i+1)%4])
			j++
			r[i] = bits.RotateLeft16(r[i], rotaciones[i])
		}
	}
	triturar := func() {
		for i := range 4 {
			r[i] += b.k[r[(i+3)%4]&63]
		}
	}
	for ronda := range 16 {
		mezclar()
		if ronda == 4 || ronda == 10 {
			triturar()
		}
	}
	escribir(dst, r)
}

// Decrypt es Encrypt al revés (RFC 2268 §4).
func (b *bloque) Decrypt(dst, src []byte) {
	if len(src) < BlockSize || len(dst) < BlockSize {
		panic("rc2: bloque incompleto")
	}
	r := palabras(src)
	j := 63
	deshacerMezcla := func() {
		for i := 3; i >= 0; i-- {
			r[i] = bits.RotateLeft16(r[i], -rotaciones[i])
			r[i] -= b.k[j] + (r[(i+3)%4] & r[(i+2)%4]) + (^r[(i+3)%4] & r[(i+1)%4])
			j--
		}
	}
	deshacerTrituracion := func() {
		for i := 3; i >= 0; i-- {
			r[i] -= b.k[r[(i+3)%4]&63]
		}
	}
	for ronda := range 16 {
		deshacerMezcla()
		if ronda == 4 || ronda == 10 {
			deshacerTrituracion()
		}
	}
	escribir(dst, r)
}
