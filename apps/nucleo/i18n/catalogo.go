// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package i18n

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"sync"
	"unicode/utf8"
	"unsafe"
	"weak"
)

// Catalogo es un directorio embebido con un `<idioma>.json` por idioma, y lo ya leído de
// él. Una app arma varios traductores —la pantalla, el menú, la barra, la cáscara— y cada
// uno leía otra vez los mismos ficheros: era el 30 % de lo que reservaba al arrancar. Aquí
// cada idioma se lee una vez y lo comparten todos; cuando ninguno lo usa (la persona ha
// cambiado de idioma), el recolector se lo lleva.
//
// El valor cero sirve, y tiene que servir: con una variable de paquete que se inicializa
// llamando a una función, el enlazador no puede descartar el catálogo de otra app.
type Catalogo struct {
	una sync.Once
	fs  fs.FS

	mu     sync.Mutex
	leidos map[Locale]weak.Pointer[capa]
}

// Desde pone de dónde se lee, la primera vez que se llama, y devuelve el catálogo listo
// para New. Entra en pánico si no trae el inglés: los ficheros van embebidos, así que es
// un error de programa y no de datos.
func (c *Catalogo) Desde(abrir func() (fs.FS, error)) *Catalogo {
	c.una.Do(func() {
		f, err := abrir()
		if err == nil {
			_, err = fs.Stat(f, string(Default)+".json")
		}
		if err != nil {
			panic("i18n: catálogo embebido: " + err.Error())
		}
		c.fs = f
	})
	return c
}

// Open, ReadFile y ReadDir lo dejan leer como el directorio que es.
func (c *Catalogo) Open(nombre string) (fs.File, error) { return c.fs.Open(nombre) }

func (c *Catalogo) ReadFile(nombre string) ([]byte, error)       { return fs.ReadFile(c.fs, nombre) }
func (c *Catalogo) ReadDir(nombre string) ([]fs.DirEntry, error) { return fs.ReadDir(c.fs, nombre) }

// capa son los mensajes de un fichero. Es de solo lectura: la comparten los traductores.
type capa map[string]entrada

// leer es la capa de un idioma, la que ya hay en uso o una nueva.
func (c *Catalogo) leer(l Locale) (*capa, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p := c.leidos[l].Value(); p != nil {
		return p, nil
	}
	p, err := leerCapa(c.fs, l)
	if err != nil {
		return nil, err
	}
	if c.leidos == nil {
		c.leidos = map[Locale]weak.Pointer[capa]{}
	}
	c.leidos[l] = weak.Make(p)
	return p, nil
}

func leerCapa(f fs.FS, l Locale) (*capa, error) {
	datos, err := fs.ReadFile(f, string(l)+".json")
	if err != nil {
		return nil, fmt.Errorf("i18n: %w", err)
	}
	if m, ok := capaSinCopiar(datos); ok {
		return &m, nil
	}
	var m capa
	if err := json.Unmarshal(datos, &m); err != nil {
		return nil, fmt.Errorf("i18n: %s.json: %w", l, err)
	}
	return &m, nil
}

// capaSinCopiar lee un catálogo dejando sus textos donde están: son trozos de `datos`, que
// no se puede tocar después. encoding/json reserva cada clave y cada texto por separado,
// unas 5.000 veces en la ofimática. Ante cualquier cosa que no sea un objeto de textos y
// de plurales dice que no, y lo lee (o lo rechaza) encoding/json.
func capaSinCopiar(datos []byte) (capa, bool) {
	if !utf8.Valid(datos) {
		return nil, false
	}
	r := lector{s: unsafe.String(unsafe.SliceData(datos), len(datos))}
	m := make(capa, strings.Count(r.s, `":`))
	ok := r.objeto(func(clave string) bool {
		if r.mira() == '{' {
			formas := map[string]string{}
			ok := r.objeto(func(categoria string) (ok bool) {
				formas[categoria], ok = r.cadena()
				return ok
			})
			m[clave] = entrada{formas: formas}
			return ok
		}
		texto, ok := r.cadena()
		m[clave] = entrada{texto: texto}
		return ok
	})
	return m, ok && r.mira() == 0 && r.i == len(r.s)
}

// lector recorre un JSON.
type lector struct {
	s string
	i int
}

// mira salta los blancos y da el byte que viene, o 0 si no queda ninguno.
func (r *lector) mira() byte {
	for ; r.i < len(r.s); r.i++ {
		switch c := r.s[r.i]; c {
		case ' ', '\t', '\n', '\r':
		default:
			return c
		}
	}
	return 0
}

// come pasa de largo c si es lo que viene.
func (r *lector) come(c byte) bool {
	if r.mira() != c {
		return false
	}
	r.i++
	return true
}

// objeto recorre un objeto: llama a valor con cada clave, y valor lee lo suyo.
func (r *lector) objeto(valor func(clave string) bool) bool {
	if !r.come('{') {
		return false
	}
	if r.come('}') {
		return true
	}
	for {
		clave, ok := r.cadena()
		if !ok || !r.come(':') || !valor(clave) {
			return false
		}
		if r.come('}') {
			return true
		}
		if !r.come(',') {
			return false
		}
	}
}

// cadena lee un texto. Solo el que lleva escapes se copia.
func (r *lector) cadena() (string, bool) {
	if r.mira() != '"' {
		return "", false
	}
	inicio, escapes := r.i, false
	for r.i++; r.i < len(r.s); r.i++ {
		switch c := r.s[r.i]; {
		case c == '"':
			r.i++
			if !escapes {
				return r.s[inicio+1 : r.i-1], true
			}
			var v string
			err := json.Unmarshal([]byte(r.s[inicio:r.i]), &v)
			return v, err == nil
		case c == '\\':
			escapes = true
			r.i++
		case c < ' ':
			return "", false
		}
	}
	return "", false
}
