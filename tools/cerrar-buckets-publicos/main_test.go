// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/tools/guiontest"
	"git.sytue.eu/sytue/one/tools/internal/sigv4"
)

// Cada caso: bucket, política leída, y lo que devolvió corregir() en el guion de
// Python con esa misma entrada (la política resultante con las claves
// ordenadas, que es como la serializa Go).
var casosCorregir = []struct {
	bucket            string
	entrada           string
	cambiada, abierto bool
	resultado         string
}{
	{
		"sytue-one-app", `{"Version":"2023-04-17","Statement":[{"Sid":"AllowTLSRequestsOnly","Effect":"Allow","Principal":"*","Action":"s3:*","Resource":["sytue-one-app","sytue-one-app/*"],"Condition":{"Bool":{"aws:SecureTransport":"true"}}},{"Sid":"AllowNamedReaders","Effect":"Allow","Principal":{"SCW":["application_id:x"]},"Action":["s3:GetObject","s3:ListBucket"],"Resource":["sytue-one-app/*"]}]}`, true, true,
		`{"Statement":[{"Action":"s3:*","Condition":{"Bool":{"aws:SecureTransport":"false"}},"Effect":"Deny","Principal":"*","Resource":["sytue-one-app","sytue-one-app/*"],"Sid":"DenyNonTLSRequests"},{"Action":["s3:GetObject","s3:ListBucket"],"Effect":"Allow","Principal":{"SCW":["application_id:x"]},"Resource":["sytue-one-app/*"],"Sid":"AllowNamedReaders"},{"Action":"s3:*","Effect":"Allow","Principal":{"SCW":["user_id:1267c666-f29b-4a61-99d6-a187c23eb8fb","application_id:c09fb787-ed8d-4668-bbb7-a0d66ee62ee5","application_id:f4aeee88-3c21-4a93-b664-b7fb9565cf0c","application_id:8d26e530-6b55-41ab-95d6-7f33c9abc793","application_id:6af022da-e883-4789-bfa1-efa2ed5ee34a"]},"Resource":["sytue-one-app","sytue-one-app/*"],"Sid":"AllowInternalIdentities"}],"Version":"2023-04-17"}`,
	},
	{
		"sytue-one-app", `{"Version":"2023-04-17","Statement":[{"Sid":"DenyNonTLSRequests","Effect":"Deny","Principal":"*","Action":"s3:*","Resource":["sytue-one-app","sytue-one-app/*"],"Condition":{"Bool":{"aws:SecureTransport":"false"}}},{"Sid":"AllowInternalIdentities","Effect":"Allow","Principal":{"SCW":["application_id:6af022da-e883-4789-bfa1-efa2ed5ee34a","application_id:8d26e530-6b55-41ab-95d6-7f33c9abc793","application_id:c09fb787-ed8d-4668-bbb7-a0d66ee62ee5","application_id:f4aeee88-3c21-4a93-b664-b7fb9565cf0c","user_id:1267c666-f29b-4a61-99d6-a187c23eb8fb"]},"Action":"s3:*","Resource":["sytue-one-app","sytue-one-app/*"]}]}`, false, false,
		`{"Statement":[{"Action":"s3:*","Condition":{"Bool":{"aws:SecureTransport":"false"}},"Effect":"Deny","Principal":"*","Resource":["sytue-one-app","sytue-one-app/*"],"Sid":"DenyNonTLSRequests"},{"Action":"s3:*","Effect":"Allow","Principal":{"SCW":["user_id:1267c666-f29b-4a61-99d6-a187c23eb8fb","application_id:c09fb787-ed8d-4668-bbb7-a0d66ee62ee5","application_id:f4aeee88-3c21-4a93-b664-b7fb9565cf0c","application_id:8d26e530-6b55-41ab-95d6-7f33c9abc793","application_id:6af022da-e883-4789-bfa1-efa2ed5ee34a"]},"Resource":["sytue-one-app","sytue-one-app/*"],"Sid":"AllowInternalIdentities"}],"Version":"2023-04-17"}`,
	},
	{
		"sytue-one-app", `{"Version":"2023-04-17","Statement":[{"Sid":"DenyNonTLSRequests","Effect":"Deny","Principal":"*","Action":"s3:*","Resource":["sytue-one-app","sytue-one-app/*"],"Condition":{"Bool":{"aws:SecureTransport":"false"}}},{"Sid":"AllowInternalIdentities","Effect":"Allow","Principal":{"SCW":["user_id:1267c666-f29b-4a61-99d6-a187c23eb8fb"]},"Action":"s3:*","Resource":["sytue-one-app","sytue-one-app/*"]}]}`, true, false,
		`{"Statement":[{"Action":"s3:*","Condition":{"Bool":{"aws:SecureTransport":"false"}},"Effect":"Deny","Principal":"*","Resource":["sytue-one-app","sytue-one-app/*"],"Sid":"DenyNonTLSRequests"},{"Action":"s3:*","Effect":"Allow","Principal":{"SCW":["user_id:1267c666-f29b-4a61-99d6-a187c23eb8fb","application_id:c09fb787-ed8d-4668-bbb7-a0d66ee62ee5","application_id:f4aeee88-3c21-4a93-b664-b7fb9565cf0c","application_id:8d26e530-6b55-41ab-95d6-7f33c9abc793","application_id:6af022da-e883-4789-bfa1-efa2ed5ee34a"]},"Resource":["sytue-one-app","sytue-one-app/*"],"Sid":"AllowInternalIdentities"}],"Version":"2023-04-17"}`,
	},
	{
		"sytue-git-lfs", `{"Version":"2023-04-17","Statement":[{"Sid":"DenyNonTLSRequests","Effect":"Deny","Principal":"*","Action":"s3:*","Resource":"sytue-git-lfs/*","Condition":{"Bool":{"aws:SecureTransport":"false"}}},{"Sid":"AllowInternalIdentities","Effect":"Allow","Principal":{"SCW":["application_id:6af022da-e883-4789-bfa1-efa2ed5ee34a","application_id:8d26e530-6b55-41ab-95d6-7f33c9abc793","application_id:c09fb787-ed8d-4668-bbb7-a0d66ee62ee5","application_id:f4aeee88-3c21-4a93-b664-b7fb9565cf0c","user_id:1267c666-f29b-4a61-99d6-a187c23eb8fb"]},"Action":"s3:*","Resource":"sytue-git-lfs/*"}]}`, true, false,
		`{"Statement":[{"Action":"s3:*","Condition":{"Bool":{"aws:SecureTransport":"false"}},"Effect":"Deny","Principal":"*","Resource":"sytue-git-lfs/*","Sid":"DenyNonTLSRequests"},{"Action":"s3:*","Effect":"Allow","Principal":{"SCW":["user_id:1267c666-f29b-4a61-99d6-a187c23eb8fb","application_id:38ceffc2-03c9-48b8-ac21-7f285719e584","application_id:aa5d0dd5-95ce-4337-86bf-7bc193e8b360","application_id:0129960a-6810-400b-8652-c9d7b11555b5"]},"Resource":"sytue-git-lfs/*","Sid":"AllowInternalIdentities"}],"Version":"2023-04-17"}`,
	},
	{
		"sytue-one-app", `{"Version":"2023-04-17"}`, false, false,
		`{"Statement":[],"Version":"2023-04-17"}`,
	},
	{
		"sytue-one-app", `{"Version":"2023-04-17","Statement":[{"Effect":"Allow","Principal":"*","Action":"s3:*","Resource":["a"],"Condition":{"Bool":{"aws:SecureTransport":true}}},{"Sid":"AllowInternalIdentities","Effect":"Allow","Principal":{"SCW":[]},"Action":"s3:*","Resource":["old"]},{"Sid":"AllowInternalIdentities","Resource":["dup"]}]}`, true, false,
		`{"Statement":[{"Action":"s3:*","Condition":{"Bool":{"aws:SecureTransport":true}},"Effect":"Allow","Principal":"*","Resource":["a"]},{"Action":"s3:*","Effect":"Allow","Principal":{"SCW":["user_id:1267c666-f29b-4a61-99d6-a187c23eb8fb","application_id:c09fb787-ed8d-4668-bbb7-a0d66ee62ee5","application_id:f4aeee88-3c21-4a93-b664-b7fb9565cf0c","application_id:8d26e530-6b55-41ab-95d6-7f33c9abc793","application_id:6af022da-e883-4789-bfa1-efa2ed5ee34a"]},"Resource":["a"],"Sid":"AllowInternalIdentities"}],"Version":"2023-04-17"}`,
	},
}

func TestCorregirComoElGuionDePython(t *testing.T) {
	for i, c := range casosCorregir {
		politica, err := leerPolitica([]byte(c.entrada))
		if err != nil {
			t.Fatal(err)
		}
		cambiada, abierto := corregir(politica, principalesDe(c.bucket, ""))
		got, _ := json.Marshal(politica)
		if cambiada != c.cambiada || abierto != c.abierto || string(got) != c.resultado {
			t.Errorf("caso %d (%s): cambiada=%v abierto=%v\n got %s\nquiero cambiada=%v abierto=%v\n      %s",
				i, c.bucket, cambiada, abierto, got, c.cambiada, c.abierto, c.resultado)
		}
	}
}

func TestPrincipalExtraEntraEnLasDosFamilias(t *testing.T) {
	for _, b := range []string{"sytue-git-lfs", "sytue-one-app"} {
		p := principalesDe(b, "application_id:nuevo")
		if p[len(p)-1] != "application_id:nuevo" || p[0] != iac {
			t.Errorf("%s: %v", b, p)
		}
	}
	if len(suite) != 5 || len(git) != 4 {
		t.Error("--principal no puede cambiar las listas de base")
	}
	op := leerOpciones([]string{"x", "--aplicar", "--principal", "user_id:u", "--otra"})
	if !op.aplicar || op.restaurar || op.principal != "user_id:u" {
		t.Errorf("opciones: %+v", op)
	}
	if op := leerOpciones([]string{"x", "--principal"}); op.principal != "" {
		t.Errorf("--principal sin valor: %+v", op)
	}
}

// almacen es el Object Storage de mentira: una política por bucket (por Host
// virtual), que comprueba la firma de cada petición y guarda lo escrito.
type almacen struct {
	t         *testing.T
	mu        sync.Mutex
	politicas map[string]string
	escritas  map[string]string
	rechazar  string // bucket cuyo PUT devuelve 403
	ahora     time.Time
}

func (a *almacen) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	bucket := strings.TrimSuffix(r.Host, ".s3.fr-par.scw.cloud")
	cuerpo, _ := io.ReadAll(r.Body)
	quiero := sigv4.Firmar(sigv4.Peticion{Metodo: r.Method, Host: r.Host, Ruta: "/", Consulta: "policy=", Cuerpo: cuerpo},
		sigv4.Credenciales{Acceso: "AK", Secreto: "SK", Region: "fr-par"}, a.ahora)
	if r.URL.RequestURI() != "/?policy=" || r.Header.Get("Authorization") != quiero.Autorizacion {
		a.t.Errorf("%s %s%s: petición mal firmada", r.Method, r.Host, r.URL.RequestURI())
	}
	switch r.Method {
	case http.MethodGet:
		p, ok := a.politicas[bucket]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		io.WriteString(w, p)
	case http.MethodPut:
		if bucket == a.rechazar {
			w.WriteHeader(http.StatusForbidden)
			io.WriteString(w, "<?xml version='1.0'?><Error><Code>AccessDenied</Code></Error>")
			return
		}
		a.escritas[bucket] = string(cuerpo)
		w.WriteHeader(http.StatusNoContent)
	}
}

func lanzar(t *testing.T, a *almacen, args ...string) (int, string) {
	t.Helper()
	srv := httptest.NewServer(a)
	t.Cleanup(srv.Close)
	a.t, a.ahora, a.escritas = t, time.Date(2026, 12, 21, 9, 8, 7, 0, time.UTC), map[string]string{}
	destino := srv.Listener.Addr().String()
	cliente := &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, red, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, red, destino)
		},
	}}
	// `scw` de mentira: solo lista los buckets.
	dir := t.TempDir()
	nombres := make([]string, 0, len(a.politicas)+1)
	for b := range a.politicas {
		nombres = append(nombres, `{"Name":"`+b+`"}`)
	}
	nombres = append(nombres, `{"name":"sytue-sin-politica"}`)
	guiontest.Doble(t, dir, "scw", `[ "$*" = "object bucket list -o json" ] || exit 9
echo '[`+strings.Join(nombres, ",")+`]'`)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("SCW_ACCESS_KEY", "AK")
	t.Setenv("SCW_SECRET_KEY", "SK")
	var salida bytes.Buffer
	codigo := ejecutar(append([]string{"cerrar-buckets-publicos"}, args...), &salida, &s3{
		dominio: "s3.fr-par.scw.cloud", esquema: "http", http: cliente, ahora: func() time.Time { return a.ahora },
	})
	return codigo, salida.String()
}

func almacenDePrueba() *almacen {
	return &almacen{politicas: map[string]string{
		"sytue-one-app": casosCorregir[0].entrada, // abierto
		"sytue-one-ok":  casosCorregir[1].entrada, // ya bien
		"sytue-git-lfs": casosCorregir[3].entrada, // cerrado, con las identidades de la suite
	}}
}

func TestInformeSinAplicarNoEscribe(t *testing.T) {
	a := almacenDePrueba()
	codigo, salida := lanzar(t, a)
	quiero := "  sytue-git-lfs              cerrado, pero le faltan identidades internas — se corregiría (usa --aplicar)\n" +
		"  sytue-one-app              PÚBLICO — se corregiría (usa --aplicar)\n" +
		"  sytue-one-ok               ya estaba bien\n" +
		"  sytue-sin-politica         sin política legible (404)\n" +
		"\n⚠ 1 bucket(s) ABIERTOS a internet — usa --aplicar\n"
	if codigo != 0 || salida != quiero {
		t.Errorf("código %d, salida:\n%s\nquiero:\n%s", codigo, salida, quiero)
	}
	if len(a.escritas) != 0 {
		t.Errorf("sin --aplicar se escribió: %v", a.escritas)
	}
}

func TestAplicarCorrigeYCuentaElFallo(t *testing.T) {
	a := almacenDePrueba()
	a.rechazar = "sytue-git-lfs"
	codigo, salida := lanzar(t, a, "--aplicar")
	quiero := "  sytue-git-lfs              ✗ error al escribir (403): b\"<?xml version='1.0'?><Error><Code>AccessDenied</Code></Error>\"\n" +
		"  sytue-one-app              ✓ corregido\n" +
		"  sytue-one-ok               ya estaba bien\n" +
		"  sytue-sin-politica         sin política legible (404)\n" +
		"\n⚠ 1 bucket(s) ABIERTOS a internet\n"
	if codigo != 1 || salida != quiero {
		t.Errorf("código %d, salida:\n%s\nquiero:\n%s", codigo, salida, quiero)
	}
	var escrita any
	if err := json.Unmarshal([]byte(a.escritas["sytue-one-app"]), &escrita); err != nil {
		t.Fatalf("lo escrito no es JSON: %v", err)
	}
	got, _ := json.Marshal(escrita)
	if string(got) != casosCorregir[0].resultado {
		t.Errorf("política escrita:\n%s\nquiero:\n%s", got, casosCorregir[0].resultado)
	}
}

func TestRestaurarReabre(t *testing.T) {
	a := &almacen{politicas: map[string]string{"sytue-one-app": casosCorregir[1].entrada}}
	codigo, salida := lanzar(t, a, "--restaurar")
	if codigo != 0 || !strings.HasPrefix(salida, "  sytue-one-app              ⚠ RESTAURADO A PÚBLICO (204)\n") {
		t.Errorf("código %d, salida:\n%s", codigo, salida)
	}
	if !strings.Contains(a.escritas["sytue-one-app"], `"Sid":"AllowTLSRequestsOnly"`) ||
		!strings.Contains(a.escritas["sytue-one-app"], `"aws:SecureTransport":"true"`) {
		t.Errorf("política restaurada: %s", a.escritas["sytue-one-app"])
	}
}

func TestSinCredenciales(t *testing.T) {
	dir := t.TempDir()
	guiontest.Doble(t, dir, "scw", "exit 1")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("SCW_ACCESS_KEY", "")
	t.Setenv("SCW_SECRET_KEY", "")
	var salida bytes.Buffer
	if codigo := ejecutar([]string{"x"}, &salida, &s3{}); codigo != 1 ||
		salida.String() != "✗ sin credenciales de Scaleway (SCW_ACCESS_KEY/SCW_SECRET_KEY o `scw config`)\n" {
		t.Errorf("código %d, salida %q", codigo, salida.String())
	}
}
