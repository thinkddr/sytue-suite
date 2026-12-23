// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"time"

	"golang.org/x/text/encoding/charmap"
)

// # Un ZIP por dentro (`lib/zip-lectura.ts`)
//
// El ZIP es hostil. Lo que dice su índice no se cree: se cuentan los bytes según salen y se
// corta al pasar de lo declarado, del tope o de una razón de compresión que ningún fichero
// de verdad alcanza («bomba» ZIP), y ninguna ruta sale de la carpeta donde se extrae («zip
// slip»). El CRC lo comprueba `archive/zip` al llegar al final. Los topes y las rutas, los
// de la web, con sus casos en `testdata/mejoras.json`.
//
// Se lee en memoria: lo que sale de la bóveda no se deja descifrado en un temporal.

const (
	// MaxEntradasZip son las que se admiten en el índice.
	MaxEntradasZip = 5000
	// MaxDescomprimido es lo que se descomprime de una vez: una entrada o el ZIP entero.
	MaxDescomprimido = 256 << 20
	// MaxRazonZip: deflate no pasa de unas 1032 veces; un texto muy repetitivo ronda 100.
	MaxRazonZip = 200
	// razonDesde: por debajo la razón no dice nada; un megabyte de ceros es inofensivo.
	razonDesde = 1 << 20
	// TopeZipDentro es el ZIP más grande que se abre para mirarlo.
	TopeZipDentro = 128 << 20
)

// Los fallos de un ZIP que se dicen de otra manera.
var (
	errZipIlegible = errors.New("drive: ZIP ilegible")
	errZipGrande   = errors.New("drive: ZIP demasiado grande")
	errZipCifrado  = errors.New("drive: entrada con contraseña")
)

// EntradaZip es lo que se enseña de una entrada; Ruta ya va saneada.
type EntradaZip struct {
	Ruta    string
	Carpeta bool
	Tamano  int64
	Fecha   time.Time
	Cifrada bool
	fichero *zip.File
}

// RutaSegura es la ruta de una entrada, segura para extraer: `..`, `.` y segmentos vacíos
// fuera, «\» como «/», sin letra de unidad y sin nada que un sistema lea de otra manera.
// Vacía si no queda nada.
func RutaSegura(nombre string) string {
	nombre = strings.ReplaceAll(nombre, "\\", "/")
	if len(nombre) > 1 && nombre[1] == ':' && (nombre[0]|0x20) >= 'a' && (nombre[0]|0x20) <= 'z' {
		nombre = nombre[2:]
	}
	var out []string
	for s := range strings.SplitSeq(nombre, "/") {
		s = strings.TrimSpace(s)
		if s == "" || s == "." || s == ".." {
			continue
		}
		out = append(out, strings.Map(func(r rune) rune {
			if r < 0x20 || r == 0x7f || r == ':' {
				return '_'
			}
			return r
		}, s))
	}
	return strings.Join(out, "/")
}

// PasaDeRazon dice si `salida` es demasiado para lo que ocupa comprimido.
func PasaDeRazon(comprimido, salida int64) bool {
	return salida > razonDesde && salida > comprimido*MaxRazonZip
}

// AbrirZip lee el índice, sin descomprimir nada.
func AbrirZip(datos []byte) ([]EntradaZip, error) {
	r, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	// ErrInsecurePath solo dice que hay nombres con «..»: aquí se sanean todos.
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return nil, errZipIlegible
	}
	if len(r.File) > MaxEntradasZip {
		return nil, errZipGrande
	}
	out := make([]EntradaZip, 0, len(r.File))
	for _, f := range r.File {
		nombre := f.Name
		if f.NonUTF8 { // un ZIP antiguo de Windows: los nombres se ven aunque baile un acento
			if s, err := charmap.Windows1252.NewDecoder().String(nombre); err == nil {
				nombre = s
			}
		}
		ruta := RutaSegura(nombre)
		if ruta == "" {
			continue
		}
		out = append(out, EntradaZip{
			Ruta: ruta, Carpeta: strings.HasSuffix(nombre, "/") || strings.HasSuffix(nombre, "\\"),
			Tamano: int64(f.UncompressedSize64), //nolint:gosec // se compara con los topes antes de usarse
			Fecha:  fechaZip(f.Modified), Cifrada: f.Flags&1 != 0, fichero: f,
		})
	}
	return out, nil
}

// Extraer saca una entrada. `maximo` es lo que queda del tope cuando se sacan varias.
func (e EntradaZip) Extraer(ctx context.Context, maximo int64) ([]byte, error) {
	switch {
	case e.fichero == nil:
		return nil, errZipIlegible
	case e.Cifrada:
		return nil, errZipCifrado
	case e.Tamano < 0 || e.Tamano > maximo || PasaDeRazon(int64(e.fichero.CompressedSize64), e.Tamano): //nolint:gosec // idem
		return nil, errZipGrande
	}
	r, err := e.fichero.Open()
	if err != nil {
		return nil, errZipIlegible
	}
	defer func() { _ = r.Close() }()
	var b bytes.Buffer
	// Uno más de lo declarado: si sale, el índice miente.
	n, err := io.Copy(&b, io.LimitReader(lectorCtx{ctx, r}, e.Tamano+1))
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil || n != e.Tamano {
		return nil, errZipIlegible
	}
	return b.Bytes(), nil
}

// lectorCtx deja de leer al cancelarse el contexto.
type lectorCtx struct {
	ctx context.Context
	r   io.Reader
}

func (l lectorCtx) Read(p []byte) (int, error) {
	if err := l.ctx.Err(); err != nil {
		return 0, err
	}
	return l.r.Read(p)
}

// fechaZip quita la que no está puesta: un ZIP sin fecha lleva ceros, que se leerían como
// noviembre de 1979.
func fechaZip(f time.Time) time.Time {
	if f.Year() < 1980 {
		return time.Time{}
	}
	return f
}
