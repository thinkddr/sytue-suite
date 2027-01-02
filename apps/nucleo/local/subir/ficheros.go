// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package subir

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"mime"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// ficheros es la carpeta de Drive de este equipo camino del Drive de la cuenta.
type ficheros struct {
	raiz    string
	destino *api.Drive
	// carpetas son las de la cuenta, por su ruta de aquí; "" es la raíz.
	carpetas map[string]*carpeta
}

// carpeta es una de la cuenta con lo que tiene.
type carpeta struct {
	id       string
	carpetas map[string]string
	ficheros map[string]api.File
}

// Ficheros es la carpeta de Drive de este equipo, raiz, o solo su carpeta dentro (la «PDF» de
// CertiPDF). Cada fichero sube a la carpeta de la cuenta que tiene su misma ruta.
//
// Uno que ya esté allí igual no se repite, y nada de la cuenta se pisa: con el mismo nombre y
// otro contenido entra al lado, «informe (2).pdf». Solo el que se subió otra vez desde aquí y
// allí sigue como se dejó recibe una versión nueva. Lo oculto (que empieza por punto) no sube.
//
// Drive y CertiPDF comparten memoria: lo que sube una ya está para la otra.
func Ficheros(ctx context.Context, raiz, dentro string, destino *api.Drive) (*Lote, error) {
	f := &ficheros{raiz: raiz, destino: destino, carpetas: map[string]*carpeta{}}
	var es []Elemento
	err := filepath.WalkDir(filepath.Join(raiz, dentro), func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			if d == nil || errors.Is(err, fs.ErrNotExist) {
				return nil // no hay carpeta, o se ha borrado mientras se recorría
			}
			return fs.SkipDir // una que no se deja leer no para las demás
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if ruta != raiz && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil //nolint:nilerr // se ha borrado mientras se recorría
		}
		rel, err := filepath.Rel(raiz, ruta)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		es = append(es, Elemento{
			Clave: "f/" + rel, Huella: strconv.FormatInt(info.Size(), 10) + ":" + strconv.FormatInt(info.ModTime().UnixNano(), 10),
			Nombre: rel, Plazo: PlazoDe(info.Size()),
			Subir: func(ctx context.Context, m *Memoria) (Resultado, error) { return f.subir(ctx, m, rel) },
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &Lote{Elementos: es}, nil
}

// PlazoDe es lo más que se espera por un fichero de ese tamaño: a 100 KiB/s, y diez minutos
// como poco.
func PlazoDe(bytes int64) time.Duration {
	const porSegundo = 100 << 10
	return max(10*time.Minute, time.Duration(bytes/porSegundo)*time.Second)
}

func (f *ficheros) subir(ctx context.Context, m *Memoria, rel string) (Resultado, error) {
	ruta := filepath.Join(f.raiz, filepath.FromSlash(rel))
	suma, err := sumaDe(ruta)
	if err != nil {
		return Resultado{}, err
	}
	dir, nombre := path.Split(rel)
	donde, err := f.carpeta(ctx, strings.TrimSuffix(dir, "/"))
	if err != nil {
		return Resultado{}, err
	}
	nombre = storage.FitDriveName(nombre)
	hay, ocupado := donde.ficheros[nombre]
	if ocupado && hay.Checksum == suma {
		return Resultado{Destino: hay.ID, Suma: suma, YaEstaba: true}, nil
	}
	antes, _ := m.Apunte("f/" + rel)
	esElMismo := ocupado && antes.Destino == hay.ID && antes.Suma != "" && antes.Suma == hay.Checksum
	if !esElMismo {
		nombre = nombreLibre(nombre, func(n string) bool {
			_, hayFichero := donde.ficheros[n]
			_, hayCarpeta := donde.carpetas[n]
			return hayFichero || hayCarpeta
		})
	}
	r, err := os.Open(ruta) //nolint:gosec // G304: un fichero de la carpeta de Drive de la persona
	if err != nil {
		return Resultado{}, err
	}
	defer func() { _ = r.Close() }()
	info, err := r.Stat()
	if err != nil {
		return Resultado{}, err
	}
	tipo := mime.TypeByExtension(filepath.Ext(nombre))
	poner := f.destino.UploadConservando
	if esElMismo {
		poner = f.destino.Upload // una versión nueva del que se dejó allí
	}
	nuevo, err := poner(ctx, donde.id, nombre, tipo, r, info.Size())
	if err != nil {
		return Resultado{}, err
	}
	donde.ficheros[nuevo.Name] = nuevo
	return Resultado{Destino: nuevo.ID, Suma: suma}, nil
}

// carpeta es la de la cuenta que tiene la ruta dir, con lo que hay dentro. Las que faltan se
// crean.
func (f *ficheros) carpeta(ctx context.Context, dir string) (*carpeta, error) {
	if c := f.carpetas[dir]; c != nil {
		return c, nil
	}
	id, err := f.idDeCarpeta(ctx, dir)
	if err != nil {
		return nil, err
	}
	c := &carpeta{id: id, carpetas: map[string]string{}, ficheros: map[string]api.File{}}
	for cursor := ""; ; {
		hijos, err := f.destino.Children(ctx, id, cursor)
		if err != nil {
			return nil, err
		}
		for _, x := range hijos.Folders {
			c.carpetas[x.Name] = x.ID
		}
		for _, x := range hijos.Files {
			c.ficheros[x.Name] = x
		}
		if cursor = hijos.NextCursor; cursor == "" {
			break
		}
	}
	f.carpetas[dir] = c
	return c, nil
}

// idDeCarpeta es el identificador en la cuenta de la carpeta dir, que se crea si falta.
func (f *ficheros) idDeCarpeta(ctx context.Context, dir string) (string, error) {
	if dir == "" {
		raiz, err := f.destino.Root(ctx)
		return raiz.ID, err
	}
	arriba, nombre := path.Split(dir)
	padre, err := f.carpeta(ctx, strings.TrimSuffix(arriba, "/"))
	if err != nil {
		return "", err
	}
	nombre = nombreLibre(storage.FitDriveName(nombre), func(n string) bool {
		_, esFichero := padre.ficheros[n]
		return esFichero && padre.carpetas[n] == ""
	})
	if id := padre.carpetas[nombre]; id != "" {
		return id, nil
	}
	nueva, err := f.destino.CreateFolder(ctx, padre.id, nombre)
	if err != nil {
		return "", err
	}
	padre.carpetas[nombre] = nueva.ID
	return nueva.ID, nil
}

// nombreLibre es nombre o, si está cogido, «nombre (2).ext», «nombre (3).ext», etc.
func nombreLibre(nombre string, cogido func(string) bool) string {
	ext := path.Ext(nombre)
	base := strings.TrimSuffix(nombre, ext)
	for n := 2; cogido(nombre); n++ {
		nombre = base + " (" + strconv.Itoa(n) + ")" + ext
	}
	return nombre
}

// sumaDe es el SHA-256 de un fichero, como lo da Drive.
func sumaDe(ruta string) (string, error) {
	f, err := os.Open(ruta) //nolint:gosec // G304: un fichero de la persona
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
