// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package sigv4 firma a mano peticiones al Object Storage de Scaleway (S3)
// con AWS Signature Version 4, como hacían los guiones de recuperación que había
// antes en Python (vaciar-bucket, cerrar-buckets-publicos).
//
// A MANO A PROPÓSITO. La máquina desde la que se opera no tiene aws-cli,
// rclone ni boto3, y en mitad de una recuperación no se instala una cadena de
// dependencias nueva; tampoco se añade un SDK de S3 al go.mod para firmar tres
// cabeceras. Se firman SOLO `host`, `x-amz-content-sha256` y `x-amz-date`, que
// es lo que esas peticiones llevan: sin Range, sin Content-Type, sin cabeceras
// x-amz-* adicionales.
package sigv4

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"
)

// Vacio es el SHA-256 del cuerpo vacío, el de toda petición sin cuerpo.
var Vacio = Hash(nil)

const (
	algoritmo = "AWS4-HMAC-SHA256"
	servicio  = "s3"
	firmadas  = "host;x-amz-content-sha256;x-amz-date"
)

// Peticion es lo que entra en la firma. Ruta y Consulta van YA codificadas,
// exactamente como se escriben en la URL: la firma las usa tal cual y la
// petición tiene que llevar esos mismos bytes.
type Peticion struct {
	Metodo   string
	Host     string
	Ruta     string
	Consulta string
	Cuerpo   []byte
}

// Credenciales de la cuenta y región del Object Storage.
type Credenciales struct {
	Acceso  string
	Secreto string
	Region  string
}

// Cabeceras son las tres que lleva una petición firmada.
type Cabeceras struct {
	Fecha        string // x-amz-date
	HashCuerpo   string // x-amz-content-sha256
	Autorizacion string // Authorization
}

// Hash es el SHA-256 en hexadecimal.
func Hash(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func firmar(clave []byte, msg string) []byte {
	m := hmac.New(sha256.New, clave)
	m.Write([]byte(msg))
	return m.Sum(nil)
}

// Firmar calcula las cabeceras para esa petición en ese instante.
func Firmar(p Peticion, c Credenciales, ahora time.Time) Cabeceras {
	ahora = ahora.UTC()
	amz := ahora.Format("20060102T150405Z")
	dia := ahora.Format("20060102")
	hashCuerpo := Hash(p.Cuerpo)

	canonica := strings.Join([]string{
		p.Metodo, p.Ruta, p.Consulta,
		"host:" + p.Host, "x-amz-content-sha256:" + hashCuerpo, "x-amz-date:" + amz, "",
		firmadas, hashCuerpo,
	}, "\n")
	ambito := dia + "/" + c.Region + "/" + servicio + "/aws4_request"
	porFirmar := strings.Join([]string{algoritmo, amz, ambito, Hash([]byte(canonica))}, "\n")

	clave := []byte("AWS4" + c.Secreto)
	for _, parte := range []string{dia, c.Region, servicio, "aws4_request"} {
		clave = firmar(clave, parte)
	}
	firma := hex.EncodeToString(firmar(clave, porFirmar))

	return Cabeceras{
		Fecha:      amz,
		HashCuerpo: hashCuerpo,
		Autorizacion: algoritmo + " Credential=" + c.Acceso + "/" + ambito +
			", SignedHeaders=" + firmadas + ", Signature=" + firma,
	}
}

// Poner escribe las tres cabeceras en h.
func (c Cabeceras) Poner(h http.Header) {
	h.Set("x-amz-date", c.Fecha)
	h.Set("x-amz-content-sha256", c.HashCuerpo)
	h.Set("Authorization", c.Autorizacion)
}
