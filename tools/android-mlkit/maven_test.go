// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mavenDePrueba sirve testdata/maven (un repositorio «google» y otro «central» hechos a
// mano), con los ficheros de cambiados por encima.
func mavenDePrueba(t *testing.T, cambiados map[string]string) *mlkit {
	t.Helper()
	ficheros := http.FileServer(http.Dir(filepath.Join("testdata", "maven")))
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, pedido *http.Request) {
		if datos, ok := cambiados[pedido.URL.Path]; ok {
			_, _ = w.Write([]byte(datos))
			return
		}
		ficheros.ServeHTTP(w, pedido)
	}))
	t.Cleanup(servidor.Close)
	m := nuevoMLKit(t.TempDir(), &bytes.Buffer{})
	m.urls = map[string]string{"google": servidor.URL + "/google", "central": servidor.URL + "/central"}
	return m
}

// TestResolverComoElGuion: con testdata/maven, `resolver` escribe las mismas filas que
// android-mlkit.py (testdata/resuelto.tsv). El repositorio de juguete tiene lo que el
// árbol de verdad usa: propiedades y <dependencyManagement> heredadas de padres y
// abuelos, versiones exactas «[x]», alcances y opcionales que no entran, dos versiones
// de una biblioteca (y una vieja cuyas dependencias no deben salir), restricciones de
// `.module` (con variantes que no cuentan), BOM con y sin `.module`, un grupo de Google
// que solo está en Central y POM con y sin espacio de nombres.
func TestResolverComoElGuion(t *testing.T) {
	m := mavenDePrueba(t, nil)
	var salida bytes.Buffer
	m.salida = &salida
	destino := filepath.Join(t.TempDir(), "dependencias.tsv")
	if err := m.resolver(destino); err != nil {
		t.Fatal(err)
	}
	datos, err := os.ReadFile(destino)
	if err != nil {
		t.Fatal(err)
	}
	filas, ok := strings.CutPrefix(string(datos), cabeceraFijado)
	if !ok {
		t.Fatalf("sin la cabecera:\n%s", datos)
	}
	quiero, err := os.ReadFile(filepath.Join("testdata", "resuelto.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if filas != string(quiero) {
		t.Fatalf("resolver escribe:\n%s\nquiero:\n%s", filas, quiero)
	}
	if s := salida.String(); s != "18 bibliotecas en "+destino+"\n" {
		t.Fatalf("salida %q", s)
	}
	// Y lo que escribe se lee: la raíz está y las sumas son válidas.
	if _, err := leerFijado(destino); err != nil {
		t.Fatal(err)
	}
}

func TestResolverParaConLoQueNoSabe(t *testing.T) {
	raiz := "/google/com/google/mlkit/genai-prompt/1.0.0-beta5/genai-prompt-1.0.0-beta5.pom"
	pomCon := func(deps string) string {
		return `<project xmlns="http://maven.apache.org/POM/4.0.0"><packaging>aar</packaging><dependencies>` +
			deps + `</dependencies></project>`
	}
	for nombre, c := range map[string]struct{ pom, quiero string }{
		"intervalo": {
			pomCon(`<dependency><groupId>org.example</groupId><artifactId>lib-b</artifactId><version>[2.0,3.0)</version></dependency>`),
			"com.google.mlkit:genai-prompt:1.0.0-beta5 pide org.example:lib-b con versión «[2.0,3.0)», que no sé resolver",
		},
		"sin versión": {
			pomCon(`<dependency><groupId>org.example</groupId><artifactId>lib-b</artifactId></dependency>`),
			"com.google.mlkit:genai-prompt:1.0.0-beta5 pide org.example:lib-b con versión «», que no sé resolver",
		},
		"propiedad sin definir": {
			pomCon(`<dependency><groupId>org.example</groupId><artifactId>lib-b</artifactId><version>${nada}</version></dependency>`),
			"com.google.mlkit:genai-prompt:1.0.0-beta5 pide org.example:lib-b con versión «${nada}», que no sé resolver",
		},
		"no está en ningún repositorio": {
			pomCon(`<dependency><groupId>org.example</groupId><artifactId>no-existe</artifactId><version>1.0</version></dependency>`),
			"no encuentro el POM de org.example:no-existe:1.0 (HTTP Error 404: Not Found)",
		},
	} {
		m := mavenDePrueba(t, map[string]string{raiz: c.pom})
		err := m.resolver(filepath.Join(t.TempDir(), "dependencias.tsv"))
		var fin errSalida
		if !errors.As(err, &fin) || fin.mensaje != c.quiero {
			t.Errorf("%s: err = %v, quiero %q", nombre, err, c.quiero)
		}
	}
}

func TestLosRepositoriosDeCadaGrupo(t *testing.T) {
	for grupo, quiero := range map[string]string{
		"com.google.mlkit":       "google central",
		"com.google.android.gms": "google central",
		"com.google.firebase":    "google central",
		"androidx.core":          "google central",
		"com.google.guava":       "central google",
		"org.jetbrains.kotlin":   "central google",
		"androidxe":              "central google",
	} {
		if r := strings.Join(repositoriosDe(grupo), " "); r != quiero {
			t.Errorf("%s: %s, quiero %s", grupo, r, quiero)
		}
	}
}
