// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fyneDelArbol es apps/fyne desde esta carpeta.
var fyneDelArbol = filepath.Join("..", "..", "apps", "fyne")

func TestElArbolFijado(t *testing.T) {
	filas, err := leerFijado(rutaFijado(fyneDelArbol))
	if err != nil {
		t.Fatal(err)
	}
	vistos := map[ga]bool{}
	for _, f := range filas {
		if vistos[f.ga()] {
			t.Errorf("%s:%s dos veces", f.grupo, f.artefacto)
		}
		vistos[f.ga()] = true
		if strings.TrimSpace(f.licencia) == "-" {
			t.Errorf("%s:%s:%s sin licencia revisada", f.grupo, f.artefacto, f.version)
		}
		if f.tipo == "pom" && f.suma != "-" {
			t.Errorf("%s:%s:%s es un POM con suma %q", f.grupo, f.artefacto, f.version, f.suma)
		}
	}
	if !vistos[raizMaven.ga()] {
		t.Errorf("falta %v", raizMaven)
	}
	// Una sola stdlib de Kotlin: con las jdk7/jdk8 viejas al lado, d8 ve clases repetidas.
	if vistos[ga{"org.jetbrains.kotlin", "kotlin-stdlib-jdk7"}] {
		t.Error("kotlin-stdlib-jdk7 no debe estar en el árbol")
	}
}

func TestUnaSumaMalaSeRechaza(t *testing.T) {
	for linea, quiero := range map[string]string{
		"com.google.mlkit:genai-prompt:1.0.0-beta5\taar\tgoogle\tnosuma\tML Kit\n": "suma inválida en ",
		"com.google.mlkit:genai-prompt:1.0.0-beta5\tzip\tgoogle\t-\tML Kit\n":      "fila inválida en ",
		"com.google.mlkit:genai-prompt:1.0.0-beta5\tpom\tjcenter\t-\tML Kit\n":     "fila inválida en ",
		"com.google.mlkit:otra:1.0.0-beta5\tpom\tgoogle\t-\tML Kit\n":              "no contiene com.google.mlkit:genai-prompt:1.0.0-beta5",
		"# solo un comentario\n\n": "no contiene com.google.mlkit:genai-prompt:1.0.0-beta5",
		"com.google.mlkit:genai-prompt:1.0.0-beta5\taar\tgoogle\t" + sumaCero + "\n":    "no tiene cinco campos",
		"com.google.mlkit:genai-prompt\taar\tgoogle\t" + sumaCero + "\tML Kit\n":        "no es grupo:artefacto:versión",
		"com.google.mlkit:genai-prompt:1.0.0-beta5\taar\tgoogle\t" + sumaCero + "\tx\n": "",
	} {
		ruta := filepath.Join(t.TempDir(), "dependencias.tsv")
		if err := os.WriteFile(ruta, []byte(linea), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := leerFijado(ruta)
		switch {
		case quiero == "" && err != nil:
			t.Errorf("%q: %v", linea, err)
		case quiero != "" && (err == nil || !strings.Contains(err.Error(), quiero)):
			t.Errorf("%q: err = %v, quiero %q", linea, err, quiero)
		}
	}
}

const sumaCero = "0000000000000000000000000000000000000000000000000000000000000000"

// repositorioFalso sirve ficheros por su ruta, contando las peticiones.
type repositorioFalso struct {
	ficheros map[string][]byte
	pedidos  []string
}

func (r *repositorioFalso) ServeHTTP(w http.ResponseWriter, pedido *http.Request) {
	r.pedidos = append(r.pedidos, pedido.URL.Path)
	datos, ok := r.ficheros[pedido.URL.Path]
	if !ok {
		http.NotFound(w, pedido)
		return
	}
	_, _ = w.Write(datos)
}

func TestBajarTraeLoQueFaltaYCompruebaLaSuma(t *testing.T) {
	aar, jar := []byte("un aar"), []byte("un jar")
	suma := func(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
	repo := &repositorioFalso{ficheros: map[string][]byte{
		"/google/com/google/mlkit/genai-prompt/1.0.0-beta5/genai-prompt-1.0.0-beta5.aar": aar,
		"/central/org/ejemplo/lib/2.0/lib-2.0.jar":                                       jar,
	}}
	servidor := httptest.NewServer(repo)
	defer servidor.Close()
	fyne := filepath.Join(t.TempDir(), "fyne")
	if err := os.MkdirAll(filepath.Dir(rutaFijado(fyne)), 0o750); err != nil {
		t.Fatal(err)
	}
	fijado := cabeceraFijado +
		"com.google.mlkit:genai-prompt:1.0.0-beta5\taar\tgoogle\t" + suma(aar) + "\tML Kit\n" +
		"org.ejemplo:bom:1.0\tpom\tcentral\t-\tApache\n" +
		"org.ejemplo:lib:2.0\tjar\tcentral\t" + suma(jar) + "\tApache\n"
	if err := os.WriteFile(rutaFijado(fyne), []byte(fijado), 0o600); err != nil {
		t.Fatal(err)
	}
	var salida bytes.Buffer
	m := nuevoMLKit(fyne, &salida)
	m.urls = map[string]string{"google": servidor.URL + "/google", "central": servidor.URL + "/central"}
	cache := filepath.Join(t.TempDir(), "caché", "anidada")
	if err := m.bajar(cache); err != nil {
		t.Fatal(err)
	}
	if quiero := "ML Kit: 2 bibliotecas bajadas, el resto de la caché " + cache + "\n"; salida.String() != quiero {
		t.Fatalf("salida = %q, quiero %q", salida.String(), quiero)
	}
	if datos, _ := os.ReadFile(filepath.Join(cache, suma(aar)+"-genai-prompt.aar")); !bytes.Equal(datos, aar) {
		t.Fatalf("el AAR en la caché es %q", datos)
	}
	// La segunda vez, todo sale de la caché.
	salida.Reset()
	repo.pedidos = nil
	if err := m.bajar(cache); err != nil {
		t.Fatal(err)
	}
	if len(repo.pedidos) != 0 || !strings.HasPrefix(salida.String(), "ML Kit: 0 bibliotecas bajadas") {
		t.Fatalf("con la caché llena pidió %v y dijo %q", repo.pedidos, salida.String())
	}
	// Un fichero que cambia en el repositorio no se usa, ni queda a medias.
	repo.ficheros["/central/org/ejemplo/lib/2.0/lib-2.0.jar"] = []byte("otro jar")
	if err := os.Remove(filepath.Join(cache, suma(jar)+"-lib.jar")); err != nil {
		t.Fatal(err)
	}
	err := m.bajar(cache)
	var fin errSalida
	quiero := "org.ejemplo:lib:2.0 no casa con su sha256 fijado (" + servidor.URL + "/central/org/ejemplo/lib/2.0/lib-2.0.jar): no se usa."
	if !errors.As(err, &fin) || fin.mensaje != quiero {
		t.Fatalf("err = %v, quiero %q", err, quiero)
	}
	if restos, _ := filepath.Glob(filepath.Join(cache, "*.parcial")); len(restos) != 0 {
		t.Fatalf("quedan ficheros a medias: %v", restos)
	}
}

func TestLosReintentosSonLosDelGuion(t *testing.T) {
	var veces int
	codigos := []int{429, 503, 200}
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		c := codigos[min(veces, len(codigos)-1)]
		veces++
		w.WriteHeader(c)
		_, _ = w.Write([]byte("cuerpo"))
	}))
	defer servidor.Close()
	var esperas []time.Duration
	r := red{cliente: servidor.Client(), dormir: func(d time.Duration) { esperas = append(esperas, d) }}
	datos, err := r.bajarBytes(servidor.URL)
	if err != nil || string(datos) != "cuerpo" || veces != 3 {
		t.Fatalf("datos %q, err %v, %d intentos", datos, err, veces)
	}
	if len(esperas) != 2 || esperas[0] != time.Second || esperas[1] != 2*time.Second {
		t.Fatalf("esperas %v, quiero [1s 2s]", esperas)
	}
	// Seis 429 seguidos: cinco esperas (1, 2, 4, 8 y 16 s) y el error de urllib.
	veces, codigos, esperas = 0, []int{429}, nil
	_, err = r.bajarBytes(servidor.URL)
	if err == nil || err.Error() != "HTTP Error 429: Too Many Requests" || veces != 6 {
		t.Fatalf("err %v tras %d intentos", err, veces)
	}
	if len(esperas) != 5 || esperas[4] != 16*time.Second {
		t.Fatalf("esperas %v", esperas)
	}
	// Un 404 no se reintenta.
	veces, codigos, esperas = 0, []int{404}, nil
	if _, err = r.bajarBytes(servidor.URL); codigoHTTP(err) != 404 || veces != 1 || len(esperas) != 0 {
		t.Fatalf("err %v tras %d intentos y %v", err, veces, esperas)
	}
}
