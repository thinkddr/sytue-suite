// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
)

// fila es una línea de dependencias.tsv.
type fila struct {
	coordenada
	tipo, repo, suma, licencia string
}

// fichero es su nombre en la caché: la suma delante, para que una versión nueva con el
// mismo nombre no pise a la vieja.
func (f fila) fichero() string { return f.suma + "-" + f.artefacto + "." + f.tipo }

var reSuma = regexp.MustCompile(`^[0-9a-f]{64}$`)

// leerFijado lee dependencias.tsv: sin las líneas vacías ni los comentarios, cada fila
// con cinco campos, un tipo y un repositorio conocidos y la suma de lo que no es POM.
func leerFijado(ruta string) ([]fila, error) {
	datos, err := os.ReadFile(ruta) //nolint:gosec // G304: el fichero fijado del árbol.
	if err != nil {
		return nil, err
	}
	var filas []fila
	for _, linea := range comopython.Lineas(string(datos)) {
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		campos := strings.Split(linea, "\t")
		if len(campos) != 5 {
			return nil, fmt.Errorf("%s: la fila «%s» no tiene cinco campos", ruta, linea)
		}
		partes := strings.Split(campos[0], ":")
		if len(partes) != 3 {
			return nil, fmt.Errorf("%s: «%s» no es grupo:artefacto:versión", ruta, campos[0])
		}
		f := fila{coordenada{partes[0], partes[1], partes[2]}, campos[1], campos[2], campos[3], campos[4]}
		if (f.tipo != "aar" && f.tipo != "jar" && f.tipo != "pom") || urlsMaven[f.repo] == "" {
			return nil, salir("fila inválida en %s: %s", ruta, linea)
		}
		if f.tipo != "pom" && !reSuma.MatchString(f.suma) {
			return nil, salir("suma inválida en %s: %s", ruta, linea)
		}
		filas = append(filas, f)
	}
	for _, f := range filas {
		if f.coordenada == raizMaven {
			return filas, nil
		}
	}
	return nil, salir("%s no contiene %s:%s:%s", ruta, raizMaven.grupo, raizMaven.artefacto, raizMaven.version)
}

// sumaDe es el sha256 de un fichero, en hexadecimal.
func sumaDe(ruta string) (string, error) {
	f, err := os.Open(ruta) //nolint:gosec // G304: un fichero de la caché.
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// enCache dice si la caché ya tiene el fichero de f con su suma.
func enCache(ruta, suma string) bool {
	s, err := sumaDe(ruta)
	return err == nil && s == suma
}

// bajar trae cada fichero del árbol fijado a la caché, comprobando su sha256.
func (m *mlkit) bajar(cache string) error {
	if err := comopython.CrearCarpetas(cache); err != nil {
		return err
	}
	filas, err := leerFijado(rutaFijado(m.fyne))
	if err != nil {
		return err
	}
	traidos := 0
	for _, f := range filas {
		if f.tipo == "pom" {
			continue
		}
		destino := filepath.Join(cache, f.fichero())
		if enCache(destino, f.suma) {
			continue
		}
		url := m.urls[f.repo] + "/" + rutaMaven(f.coordenada, f.tipo)
		temporal := strings.TrimSuffix(destino, filepath.Ext(destino)) + ".parcial"
		if err := m.bajarA(url, temporal); err != nil {
			return err
		}
		if !enCache(temporal, f.suma) {
			_ = os.Remove(temporal)
			return salir("%s:%s:%s no casa con su sha256 fijado (%s): no se usa.", f.grupo, f.artefacto, f.version, url)
		}
		if err := os.Rename(temporal, destino); err != nil {
			return err
		}
		traidos++
	}
	fmt.Fprintf(m.salida, "ML Kit: %d bibliotecas bajadas, el resto de la caché %s\n", traidos, ruta(cache))
	return nil
}

// bajarA escribe url en destino, sin reintentos: un fallo para el empaquetado. El
// fichero se crea al llegar el cuerpo, como hacía el guion tras abrir la URL.
func (m *mlkit) bajarA(url, destino string) error {
	w := &escritorPerezoso{ruta: destino}
	err := m.red.traer(url, 120*time.Second, w)
	if w.f != nil {
		if e := w.f.Close(); err == nil {
			err = e
		}
	}
	if err != nil {
		return fmt.Errorf("%s: %w", url, err)
	}
	return nil
}

// escritorPerezoso crea su fichero con el primer byte.
type escritorPerezoso struct {
	ruta string
	f    *os.File
}

func (e *escritorPerezoso) Write(p []byte) (int, error) {
	if e.f == nil {
		f, err := os.Create(e.ruta) //nolint:gosec // G304: dentro de la caché.
		if err != nil {
			return 0, err
		}
		e.f = f
	}
	return e.f.Write(p)
}
