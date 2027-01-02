// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Reintentos de red y caché verificada de las fuentes públicas de AOSP que baja la
// comprobación cruzada del contexto de trabajo Android contra el escritor JSON de
// Android fijado. Se sustituyen la red y las esperas: ni red ni esperas de verdad.
// Vivían en tools/pruebasfyne (android_work_context_download_test.go) contra el guion de
// Python, con urlopen y sleep sustituidos; cada una conserva lo que comprobaba.

var datos = []byte("synthetic public source bytes")

func huellaDe(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// respuesta es una respuesta de gitiles: el código, Retry-After si lo lleva y el cuerpo.
func respuesta(codigo int, retryAfter string, cuerpo []byte) *http.Response {
	h := http.Header{}
	if retryAfter != "" {
		h.Set("Retry-After", retryAfter)
	}
	return &http.Response{StatusCode: codigo, Header: h, Body: io.NopCloser(bytes.NewReader(cuerpo))}
}

func bien(b []byte) *http.Response {
	return respuesta(200, "", []byte(base64.StdEncoding.EncodeToString(b)))
}

// paso es lo que devuelve cada petición, en orden.
type paso struct {
	resp *http.Response
	err  error
}

// falso es un descargador sin red ni reloj que apunta lo que se le pide.
type falso struct {
	t        *testing.T
	pasos    []paso
	pedidas  []string
	esperas  []time.Duration
	sinPasos error // lo que devuelve si se acaban los pasos; nil hace fallar la prueba
}

func (f *falso) descargador() *descargador {
	return &descargador{
		pedir: func(u string) (*http.Response, error) {
			f.pedidas = append(f.pedidas, u)
			if len(f.pasos) == 0 {
				if f.sinPasos != nil {
					return nil, f.sinPasos
				}
				f.t.Fatalf("petición de más: %s", u)
			}
			p := f.pasos[0]
			f.pasos = f.pasos[1:]
			return p.resp, p.err
		},
		dormir: func(d time.Duration) { f.esperas = append(f.esperas, d) },
		ahora:  func() time.Time { return time.Unix(10, 0) },
	}
}

func segundos(s ...int) []time.Duration {
	d := make([]time.Duration, 0, len(s))
	for _, x := range s {
		d = append(d, time.Duration(x)*time.Second)
	}
	return d
}

func TestDescargaLimiteDeRitmoYLuegoExitoRespetaRetryAfter(t *testing.T) {
	f := &falso{t: t, pasos: []paso{{resp: respuesta(429, "2", nil)}, {resp: bien(datos)}}}
	got, err := f.descargador().descargar("source")
	if err != nil || !bytes.Equal(got, datos) || len(f.pedidas) != 2 || !reflect.DeepEqual(f.esperas, segundos(2)) {
		t.Fatalf("datos %q (%v), %d peticiones, esperas %v; se esperaba los datos, 2 y [2s]", got, err, len(f.pedidas), f.esperas)
	}
	if f.pedidas[0] != origen+"source?format=TEXT" {
		t.Fatalf("pide %s", f.pedidas[0])
	}
}

func TestDescargaRetryAfterConFechaAcotadoYCabecerasInvalidasUsanBackoff(t *testing.T) {
	cab := func(v string) http.Header { return http.Header{"Retry-After": {v}} }
	ahora := time.Unix(10, 0)
	got := []time.Duration{
		esperaTras(cab("Thu, 01 Jan 1970 00:01:40 GMT"), 0, ahora), // a 90 s: tope de 5
		esperaTras(cab("invalid"), 1, ahora),                       // inválida en el intento 1: 2**1
		esperaTras(cab("9999999999"), 0, ahora),                    // enorme: tope
		esperaTras(cab("0"), 0, ahora),                             // 0: 0
	}
	if !reflect.DeepEqual(got, segundos(5, 2, 5, 0)) {
		t.Fatalf("esperas %v, no [5s 2s 5s 0s]", got)
	}
	// Una fecha pasada no espera; una de correo con zona numérica también vale; once
	// cifras ya no son segundos (como en Python, pasan al reintento por intentos).
	for _, c := range []struct {
		valor   string
		intento int
		quiero  time.Duration
	}{
		{"Thu, 01 Jan 1970 00:00:05 GMT", 0, 0},
		{"Thu, 01 Jan 1970 00:00:13 +0000", 2, 3 * time.Second},
		{"  3 ", 2, 3 * time.Second},
		{"99999999999", 2, 4 * time.Second},
		{"", 2, 4 * time.Second},
		{"-1", 0, time.Second},
		{"٣", 0, time.Second}, // un 3 árabe: no es ASCII
	} {
		if got := esperaTras(cab(c.valor), c.intento, ahora); got != c.quiero {
			t.Errorf("Retry-After %q en el intento %d: %v, no %v", c.valor, c.intento, got, c.quiero)
		}
	}
	if got := esperaTras(nil, 3, ahora); got != 5*time.Second {
		t.Errorf("sin cabeceras en el intento 3: %v, no 5s", got)
	}
}

func TestDescargaAgotarLosIntentosConservaElErrorHTTP(t *testing.T) {
	f := &falso{t: t}
	for range 4 {
		f.pasos = append(f.pasos, paso{resp: respuesta(503, "", nil)})
	}
	_, err := f.descargador().descargar("source")
	var h *errorHTTP
	if !errors.As(err, &h) || h.codigo != 503 || len(f.pedidas) != 4 || !reflect.DeepEqual(f.esperas, segundos(1, 2, 4)) {
		t.Fatalf("error %v, %d peticiones, esperas %v; se esperaba HTTP 503, 4 y [1s 2s 4s]", err, len(f.pedidas), f.esperas)
	}
}

func TestDescarga404YFallosNoTransitoriosNoSeOcultan(t *testing.T) {
	for nombre, p := range map[string]paso{
		"404":                  {resp: respuesta(404, "", nil)},
		"no-transitorio":       {err: &url.Error{Op: "Get", URL: origen, Err: errors.New("not transient")}},
		"nombre que no existe": {err: &url.Error{Op: "Get", URL: origen, Err: &net.DNSError{Err: "no such host", Name: "android.googlesource.com", IsNotFound: true}}},
	} {
		t.Run(nombre, func(t *testing.T) {
			f := &falso{t: t, pasos: []paso{p}}
			_, err := f.descargador().descargar("source")
			if err == nil || len(f.pedidas) != 1 || len(f.esperas) != 0 {
				t.Fatalf("error %v, %d peticiones, esperas %v; se esperaba el error, 1 y ninguna", err, len(f.pedidas), f.esperas)
			}
			// El mismo error que se produjo, no otro.
			if p.err != nil {
				if !errors.Is(err, p.err) {
					t.Fatalf("se devuelve %v, no %v", err, p.err)
				}
				return
			}
			var h *errorHTTP
			if !errors.As(err, &h) || h.codigo != 404 {
				t.Fatalf("se devuelve %v, no el HTTP 404", err)
			}
		})
	}
}

func TestDescargaUnTimeoutDeRedTransitorioSeReintenta(t *testing.T) {
	for nombre, fallo := range map[string]error{
		"timeout":           &url.Error{Op: "Get", URL: origen, Err: os.ErrDeadlineExceeded},
		"conexión cortada":  &url.Error{Op: "Get", URL: origen, Err: syscall.ECONNRESET},
		"conexión rehusada": &url.Error{Op: "Get", URL: origen, Err: syscall.ECONNREFUSED},
		"red inalcanzable":  &url.Error{Op: "Get", URL: origen, Err: syscall.ENETUNREACH},
		"DNS temporal":      &url.Error{Op: "Get", URL: origen, Err: &net.DNSError{Err: "try again", Name: "android.googlesource.com", IsTemporary: true}},
	} {
		t.Run(nombre, func(t *testing.T) {
			f := &falso{t: t, pasos: []paso{{err: fallo}, {resp: bien(datos)}}}
			got, err := f.descargador().descargar("source")
			if err != nil || !bytes.Equal(got, datos) || !reflect.DeepEqual(f.esperas, segundos(1)) {
				t.Fatalf("datos %q (%v), esperas %v; se esperaban los datos y [1s]", got, err, f.esperas)
			}
		})
	}
	// Un corte a mitad del cuerpo también es de red y se reintenta.
	cortada := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(io.MultiReader(strings.NewReader("c3lu"), lectorRoto{syscall.ECONNRESET}))}
	f := &falso{t: t, pasos: []paso{{resp: cortada}, {resp: bien(datos)}}}
	if got, err := f.descargador().descargar("source"); err != nil || !bytes.Equal(got, datos) || len(f.pedidas) != 2 {
		t.Fatalf("un corte del cuerpo: %q, %v, %d peticiones", got, err, len(f.pedidas))
	}
}

type lectorRoto struct{ err error }

func (l lectorRoto) Read([]byte) (int, error) { return 0, l.err }

// Un base64 con saltos de línea o caracteres fuera del alfabeto se rechaza (validate=True)
// y no se reintenta: repetir no lo arregla.
func TestDescargaBase64EstrictoSinReintentos(t *testing.T) {
	for _, cuerpo := range []string{"c3lu\ndGhl", "c3lu dGhl", "c3l*", "c3l=a"} {
		f := &falso{t: t, pasos: []paso{{resp: respuesta(200, "", []byte(cuerpo))}}}
		if _, err := f.descargador().descargar("source"); err == nil || len(f.pedidas) != 1 || len(f.esperas) != 0 {
			t.Errorf("%q: error %v, %d peticiones, esperas %v", cuerpo, err, len(f.pedidas), f.esperas)
		}
	}
}

func TestDescargaCorruptaNiSeReintentaNiSeGuarda(t *testing.T) {
	cache := t.TempDir()
	f := &falso{t: t, pasos: []paso{{resp: bien([]byte("wrong bytes"))}}}
	_, err := f.descargador().leerFuente(fuente{"fixture", "source", huellaDe(datos)}, cache)
	entradas, _ := os.ReadDir(cache)
	if err == nil || !strings.Contains(err.Error(), "source hash mismatch") {
		t.Fatalf("error %v, no «source hash mismatch»", err)
	}
	if len(entradas) != 0 || len(f.pedidas) != 1 || len(f.esperas) != 0 {
		t.Fatalf("caché %v, %d peticiones, esperas %v; se esperaba vacía, 1 y ninguna", entradas, len(f.pedidas), f.esperas)
	}
}

func TestDescargaLaReproduccionCompruebaLaHuellaYNuncaTruncaNiReDescargaUnaCacheValida(t *testing.T) {
	cache := t.TempDir()
	huella := huellaDe(datos)
	f := &falso{t: t, pasos: []paso{{resp: bien(datos)}}}
	d := f.descargador()
	primera, err := d.leerFuente(fuente{"fixture", "source", huella}, cache)
	if err != nil || !bytes.Equal(primera, datos) || !reflect.DeepEqual(f.pedidas, []string{origen + "source?format=TEXT"}) {
		t.Fatalf("primera lectura %q (%v), peticiones %v; se esperaba una sola de «source»", primera, err, f.pedidas)
	}
	entradas, _ := os.ReadDir(cache)
	if len(entradas) != 1 || entradas[0].Name() != huella+".java" {
		t.Fatalf("caché %v, no [%s.java]", entradas, huella)
	}
	// Un acierto no toca la red (el falso, sin pasos, haría fallar la prueba).
	acierto, err := d.leerFuente(fuente{"fixture", "source", huella}, cache)
	if err != nil || !bytes.Equal(acierto, datos) || len(f.pedidas) != 1 {
		t.Fatalf("un acierto de caché: %q, %v, %d peticiones", acierto, err, len(f.pedidas))
	}
	enCache := filepath.Join(cache, huella+".java")
	if err := os.WriteFile(enCache, []byte("corrupt cached source"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := d.leerFuente(fuente{"fixture", "source", huella}, cache); err == nil || !strings.Contains(err.Error(), "source hash mismatch") {
		t.Fatalf("una caché corrupta: %v", err)
	}
	if conservada, _ := os.ReadFile(enCache); string(conservada) != "corrupt cached source" || len(f.pedidas) != 1 {
		t.Fatalf("la caché corrupta se tocó (%q) o se volvió a bajar (%d peticiones)", conservada, len(f.pedidas))
	}
	// Ni se trunca: lo que pase de 2 000 001 bytes no se lee, y la huella no cuadra.
	grande := bytes.Repeat([]byte("a"), maxCache+10)
	if err := os.WriteFile(filepath.Join(cache, huellaDe(grande)+".java"), grande, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := d.leerFuente(fuente{"grande", "source", huellaDe(grande)}, cache); err == nil || !strings.Contains(err.Error(), "source hash mismatch") || len(f.pedidas) != 1 {
		t.Fatalf("una fuente en caché de más de 2 MB: %v (%d peticiones)", err, len(f.pedidas))
	}
}

// --- la orden entera, con un JDK de verdad y fuentes de mentira ----------------------

// TestCruzarCompilaYCorreLaPrueba sustituye las fuentes de AOSP y las clases de Sytue por
// unas de juguete: así se ve, sin red, que compila en el orden de antes, pasa el JSON de
// apps/nucleo a la prueba y sale con 1 si la prueba falla.
func TestCruzarCompilaYCorreLaPrueba(t *testing.T) {
	// Se ejecuta, no solo se busca: macOS trae un /usr/bin/javac que sin JDK solo dice cómo instalarlo.
	if err := exec.CommandContext(t.Context(), "javac", "-version").Run(); err != nil {
		t.Skip("sin JDK")
	}
	raiz := t.TempDir()
	fyne := filepath.Join(raiz, "fyne")
	escribir := func(ruta, texto string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(ruta), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	juguete := []byte("package org.json; public class JSONObject { public static String saludo() { return \"hola\"; } }")
	viejas := fuentes
	t.Cleanup(func() { fuentes = viejas })
	fuentes = []fuente{{"JSONObject", "json/JSONObject.java", huellaDe(juguete)}}
	escribir(filepath.Join(fyne, "android", "java", "eu", "sytue", "nativo", "SesionContextoTrabajo.java"),
		"package eu.sytue.nativo; final class SesionContextoTrabajo { static String de() { return org.json.JSONObject.saludo(); } }")
	escribir(filepath.Join(fyne, "android", "prueba", "eu", "sytue", "nativo", "SesionContextoTrabajoPrueba.java"),
		`package eu.sytue.nativo;
public final class SesionContextoTrabajoPrueba {
    private SesionContextoTrabajoPrueba() {}
    public static void main(String[] args) throws Exception {
        String json = new String(java.nio.file.Files.readAllBytes(java.nio.file.Paths.get(args[0])), java.nio.charset.StandardCharsets.UTF_8);
        if (!json.contains(SesionContextoTrabajo.de())) { System.exit(3); }
    }
}`)
	fixture := filepath.Join(raiz, "nucleo", "auth", "testdata", "android-work-context.json")
	escribir(fixture, `{"saludo": "hola"}`)

	cache := filepath.Join(raiz, "cache")
	f := &falso{t: t, pasos: []paso{{resp: bien(juguete)}}}
	if err := cruzar(f.descargador(), cache, fyne); err != nil {
		t.Fatalf("la prueba de juguete no pasa: %v", err)
	}
	// Con la caché llena no hay red, y una prueba que falla es un error de la orden.
	escribir(fixture, `{"saludo": "adios"}`)
	err := cruzar(f.descargador(), cache, fyne)
	if err == nil || !strings.Contains(err.Error(), "java") || len(f.pedidas) != 1 {
		t.Fatalf("una prueba de Java que falla: %v (%d peticiones)", err, len(f.pedidas))
	}
}

func TestArgumentos(t *testing.T) {
	var errores bytes.Buffer
	if c := ejecutar([]string{"sobra"}, &errores); c != 2 {
		t.Errorf("un argumento suelto: código %d", c)
	}
	if c := ejecutar([]string{"--desconocida"}, &errores); c != 2 {
		t.Errorf("una opción desconocida: código %d", c)
	}
	if c := ejecutar([]string{"-h"}, &errores); c != 0 {
		t.Errorf("la ayuda: código %d", c)
	}
}
