// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/sigv4"
)

// s3Falso hace de Object Storage de Scaleway: lista versiones en páginas con el
// `xmlns=""` que pone Scaleway en cada <Version>/<DeleteMarker>, acepta DELETE
// con versionId y comprueba que cada petición llega firmada sobre los mismos
// bytes que lleva la URL.
type s3Falso struct {
	t         *testing.T
	mu        sync.Mutex
	paginas   []string // cuerpos de ListObjectVersions, por orden
	listados  []string // RawQuery de cada listado
	borrados  []string // ruta codificada ?versionId
	fallarEn  string   // clave cuyo DELETE responde 500
	estado    int      // si no es 0, el listado responde esto
	ahora     time.Time
	host      string
	credencia sigv4.Credenciales
}

func (s *s3Falso) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ruta := r.URL.EscapedPath()
	quiero := sigv4.Firmar(sigv4.Peticion{Metodo: r.Method, Host: s.host, Ruta: ruta, Consulta: r.URL.RawQuery}, s.credencia, s.ahora)
	if r.Header.Get("Authorization") != quiero.Autorizacion || r.Header.Get("X-Amz-Date") != quiero.Fecha ||
		r.Header.Get("X-Amz-Content-Sha256") != sigv4.Vacio {
		s.t.Errorf("%s %s: firma que no casa con la URL", r.Method, r.RequestURI)
	}
	switch r.Method {
	case http.MethodGet:
		s.listados = append(s.listados, r.URL.RawQuery)
		if s.estado != 0 {
			w.WriteHeader(s.estado)
			fmt.Fprint(w, "<Error><Code>AccessDenied</Code></Error>")
			return
		}
		fmt.Fprint(w, s.paginas[len(s.listados)-1])
	case http.MethodDelete:
		s.borrados = append(s.borrados, ruta+"?"+r.URL.RawQuery)
		if strings.HasSuffix(ruta, "/"+url.PathEscape(s.fallarEn)) && s.fallarEn != "" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

const paginaVersiones = `<?xml version="1.0" encoding="UTF-8"?>
<ListVersionsResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
  <Name>mi-bucket</Name>
  <IsTruncated>%s</IsTruncated>
  <NextKeyMarker>%s</NextKeyMarker>
  <NextVersionIdMarker>%s</NextVersionIdMarker>
  %s
</ListVersionsResult>`

func version(etiqueta, clave, id string) string {
	return fmt.Sprintf(`<%s xmlns=""><Key>%s</Key><VersionId>%s</VersionId><IsLatest>true</IsLatest></%s>`, etiqueta, clave, id, etiqueta)
}

func preparar(t *testing.T, s *s3Falso) (*cliente, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	s.t, s.host = t, u.Host
	s.ahora = time.Date(2026, 12, 21, 9, 8, 7, 0, time.UTC)
	s.credencia = sigv4.Credenciales{Acceso: "AK", Secreto: "SK", Region: "fr-par"}
	t.Setenv("SYTUE_S3_ACCESS_KEY", "AK")
	t.Setenv("SYTUE_S3_SECRET_KEY", "SK")
	c := &cliente{
		base: srv.URL, host: u.Host, cred: sigv4.Credenciales{Region: "fr-par"},
		http: srv.Client(), ahora: func() time.Time { return s.ahora },
	}
	return c, &bytes.Buffer{}, &bytes.Buffer{}
}

func TestVaciaVersionesYMarcasConXmlnsVacioYPaginas(t *testing.T) {
	s := &s3Falso{paginas: []string{
		fmt.Sprintf(paginaVersiones, "true", "b ñ.txt", "v2",
			version("Version", "a.txt", "v1")+version("DeleteMarker", "b ñ.txt", "v2")),
		fmt.Sprintf(paginaVersiones, "false", "", "", version("Version", "c/d.txt", "3/HL+x=")),
	}}
	c, salida, errores := preparar(t, s)
	if codigo := ejecutar([]string{"mi-bucket"}, salida, errores, c); codigo != 0 {
		t.Fatalf("salió %d\n%s%s", codigo, salida, errores)
	}
	if salida.String() != "mi-bucket: 3 versiones y marcas por borrar\nmi-bucket vaciado por completo\n" || errores.Len() != 0 {
		t.Errorf("salida:\n%s\nerrores:\n%s", salida, errores)
	}
	if strings.Join(s.listados, "\n") != "max-keys=1000&versions=\n"+
		"key-marker=b%20%C3%B1.txt&max-keys=1000&version-id-marker=v2&versions=" {
		t.Errorf("listados: %q", s.listados)
	}
	sort.Strings(s.borrados)
	if strings.Join(s.borrados, "\n") != "/mi-bucket/a.txt?versionId=v1\n"+
		"/mi-bucket/b%20%C3%B1.txt?versionId=v2\n/mi-bucket/c/d.txt?versionId=3%2FHL%2Bx%3D" {
		t.Errorf("borrados: %q", s.borrados)
	}
}

func TestBucketInexistenteVacioYListadoDenegado(t *testing.T) {
	s := &s3Falso{estado: http.StatusNotFound}
	c, salida, errores := preparar(t, s)
	if codigo := ejecutar([]string{"no-hay"}, salida, errores, c); codigo != 0 || salida.String() != "no-hay no existe; nada que vaciar\n" {
		t.Errorf("404: código %d, salida %q", codigo, salida)
	}

	s = &s3Falso{estado: http.StatusForbidden}
	c, salida, errores = preparar(t, s)
	if codigo := ejecutar([]string{"cerrado"}, salida, errores, c); codigo != 1 ||
		errores.String() != "no se pudo listar cerrado: 403 <Error><Code>AccessDenied</Code></Error>\n" {
		t.Errorf("403: código %d, errores %q", codigo, errores)
	}

	s = &s3Falso{paginas: []string{fmt.Sprintf(paginaVersiones, "false", "", "", "")}}
	c, salida, errores = preparar(t, s)
	if codigo := ejecutar([]string{"limpio"}, salida, errores, c); codigo != 0 || salida.String() != "limpio ya está vacío\n" {
		t.Errorf("vacío: código %d, salida %q", codigo, salida)
	}
}

func TestBorradoFallidoNoSeDaPorVaciado(t *testing.T) {
	s := &s3Falso{fallarEn: "malo.txt", paginas: []string{fmt.Sprintf(paginaVersiones, "false", "", "",
		version("Version", "bueno.txt", "1")+version("Version", "malo.txt", "2"))}}
	c, salida, errores := preparar(t, s)
	if codigo := ejecutar([]string{"b"}, salida, errores, c); codigo != 1 {
		t.Fatalf("salió %d", codigo)
	}
	if errores.String() != "  fallo: malo.txt: HTTP Error 500: Internal Server Error\n1 borrados fallaron; b sigue sin estar vacío\n" {
		t.Errorf("errores: %q", errores)
	}
}

func TestSinCredencialesNiArgumentos(t *testing.T) {
	c, salida, errores := preparar(t, &s3Falso{})
	if codigo := ejecutar(nil, salida, errores, c); codigo != 1 || errores.String() != "uso: vaciar-bucket <bucket>\n" {
		t.Errorf("sin bucket: %d %q", codigo, errores)
	}
	errores.Reset()
	for _, v := range []string{"SYTUE_S3_ACCESS_KEY", "SYTUE_S3_SECRET_KEY", "AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY"} {
		t.Setenv(v, "")
	}
	if codigo := ejecutar([]string{"b"}, salida, errores, c); codigo != 1 ||
		errores.String() != "faltan las credenciales S3 (SYTUE_S3_ACCESS_KEY/SECRET_KEY)\n" {
		t.Errorf("sin credenciales: %d %q", codigo, errores)
	}
}
