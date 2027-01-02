// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command comprimir-embebidos hace los zip que las apps nativas embeben con la etiqueta
// `comprimido`: los catálogos de idioma y las letras de los PDF, que en claro son la
// mitad de lo que pesa un binario por sus datos.
//
//	go run ./tools/comprimir-embebidos      # desde la raíz del repo
//
// Lo corre `apps/fyne/scripts/empaquetar.sh` antes de compilar. Los zip no van a git: son
// una copia de lo que está al lado, y cada cambio de una cadena sería un binario nuevo y un
// conflicto. La salida es determinista: ficheros en orden y sin fecha.
package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// carpetas da las que se embeben. La de cada app es un directorio de catalogos/.
func carpetas(raiz string) ([]string, error) {
	jsons, err := filepath.Glob(filepath.Join(raiz, "apps", "fyne", "catalogos", "*", "en.json"))
	if err != nil {
		return nil, err
	}
	out := []string{
		filepath.Join(raiz, "apps", "nucleo", "i18n", "locales"),
		filepath.Join(raiz, "apps", "nucleo", "pdffuente", "datos"),
	}
	for _, j := range jsons {
		out = append(out, filepath.Dir(j))
	}
	return out, nil
}

// comprimir escribe `<carpeta>.zip` con sus ficheros y dice cuánto ocupa antes y después.
func comprimir(carpeta string) (antes, despues int, err error) {
	entradas, err := os.ReadDir(carpeta)
	if err != nil {
		return 0, 0, err
	}
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	z.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(w, flate.BestCompression)
	})
	for _, e := range entradas {
		datos, err := os.ReadFile(filepath.Join(carpeta, e.Name())) //nolint:gosec // G304: herramienta de build, carpetas fijas del repo.
		if err != nil {
			return 0, 0, err
		}
		w, err := z.CreateHeader(&zip.FileHeader{Name: e.Name(), Method: zip.Deflate})
		if err != nil {
			return 0, 0, err
		}
		if _, err := w.Write(datos); err != nil {
			return 0, 0, err
		}
		antes += len(datos)
	}
	if err := z.Close(); err != nil {
		return 0, 0, err
	}
	return antes, b.Len(), escribir(carpeta+".zip", b.Bytes())
}

// escribir no deja nunca un zip a medias: dos empaquetados pueden correr a la vez.
func escribir(destino string, datos []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(destino), "."+filepath.Base(destino)+".*")
	if err != nil {
		return err
	}
	_, err = tmp.Write(datos)
	err = errors.Join(err, tmp.Chmod(0o644), tmp.Close())
	if err == nil {
		err = os.Rename(tmp.Name(), destino)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
	}
	return err
}

func main() {
	todas, err := carpetas(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "comprimir-embebidos:", err)
		os.Exit(1)
	}
	var (
		espera         sync.WaitGroup
		mu             sync.Mutex
		antes, despues int
		fallos         []error
	)
	for _, c := range todas {
		espera.Go(func() {
			a, d, err := comprimir(c)
			mu.Lock()
			defer mu.Unlock()
			antes, despues = antes+a, despues+d
			fallos = append(fallos, err)
		})
	}
	espera.Wait()
	if err := errors.Join(fallos...); err != nil {
		fmt.Fprintln(os.Stderr, "comprimir-embebidos:", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "comprimir-embebidos: %d carpetas, de %d a %d KB\n", len(todas), antes/1000, despues/1000)
}
