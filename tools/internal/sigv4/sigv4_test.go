// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sigv4

import (
	"net/http"
	"testing"
	"time"
)

// Las firmas esperadas las calcularon los guiones de Python que esto sustituye
// (vaciar-bucket.py y cerrar-buckets-publicos.py), con el reloj fijado en el
// mismo instante y urlopen interceptado: mismas cabeceras, byte a byte.
func TestFirmaComoLosGuionesDePython(t *testing.T) {
	ahora := time.Date(2026, 12, 21, 9, 8, 7, 0, time.UTC)
	cred := Credenciales{Acceso: "AKIDEXAMPLE", Secreto: "secreto/de+prueba", Region: "fr-par"}
	for _, c := range []struct {
		nombre string
		p      Peticion
		firma  string
		hash   string
	}{
		{
			"listar versiones (vaciar-bucket)",
			Peticion{"GET", "s3.fr-par.scw.cloud", "/mi-bucket", "key-marker=a%20b%2F%C3%B1%40%3A%2B~&max-keys=1000&versions=", nil},
			"78b65d8cef9f5c1773a7476f9eb548610448b7aca3f062d51031d04c628410bd", Vacio,
		},
		{
			"borrar una versión (vaciar-bucket)",
			Peticion{"DELETE", "s3.fr-par.scw.cloud", "/mi-bucket/carpeta/%C3%B1and%C3%BA%20%24%26.txt", "versionId=3%2FHL%2Bx%3D", nil},
			"7c7b4ce274c8b0bbdc6004bdf30bbba12c5506822c2f77ce37152d94263aa7f7", Vacio,
		},
		{
			"escribir política (cerrar-buckets-publicos)",
			Peticion{"PUT", "sytue-git-lfs.s3.fr-par.scw.cloud", "/", "policy=", []byte(`{"Version": "2023-04-17", "Statement": []}`)},
			"443e38d6efa11f1ddd7d2c42ebea013d4ecbc37e4674b026a779b3b0591042bf",
			"609f03d366c19ff1de5cdf4bd0249355a921c46a41c013ab29ccfb6a705b9db2",
		},
		{
			"leer política (cerrar-buckets-publicos)",
			Peticion{"GET", "sytue-one-app.s3.fr-par.scw.cloud", "/", "policy=", nil},
			"812013557cb302bc1311b20977ba42dac60527b75a0683faa134af8c7834a376", Vacio,
		},
	} {
		got := Firmar(c.p, cred, ahora)
		quiero := "AWS4-HMAC-SHA256 Credential=AKIDEXAMPLE/20261221/fr-par/s3/aws4_request, " +
			"SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature=" + c.firma
		if got.Autorizacion != quiero || got.HashCuerpo != c.hash || got.Fecha != "20261221T090807Z" {
			t.Errorf("%s:\n got %+v\nquiero Authorization %s, hash %s", c.nombre, got, quiero, c.hash)
		}
	}
}

func TestPonerCabeceras(t *testing.T) {
	h := http.Header{}
	Cabeceras{Fecha: "f", HashCuerpo: "h", Autorizacion: "a"}.Poner(h)
	if h.Get("X-Amz-Date") != "f" || h.Get("X-Amz-Content-Sha256") != "h" || h.Get("Authorization") != "a" {
		t.Errorf("cabeceras: %v", h)
	}
	if Vacio != "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
		t.Errorf("Vacio = %s", Vacio)
	}
}
