// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package portapapeles

import (
	"net/url"
	"path/filepath"
	"runtime"
	"strings"
)

// formatoGNOME es la lista de ficheros de los gestores de GNOME y sus derivados: `copy` (o
// `cut`) y una dirección por línea.
const formatoGNOME = "x-special/gnome-copied-files"

// maxFicheros es cuántos se aceptan de una vez. La lista la escribe otro programa.
const maxFicheros = 10_000

// rutasDeLista saca las rutas de una `text/uri-list` (RFC 2483): una dirección por línea, y
// las que empiezan por `#` son comentarios. Solo ficheros de este equipo.
func rutasDeLista(lista []byte) []string {
	var r []string
	for l := range strings.Lines(string(lista)) {
		l = strings.TrimSpace(l)
		if l == "" || l[0] == '#' {
			continue
		}
		u, err := url.Parse(l)
		if err != nil || !strings.EqualFold(u.Scheme, "file") || (u.Host != "" && !strings.EqualFold(u.Host, "localhost")) {
			continue
		}
		p := u.Path
		if runtime.GOOS == "windows" {
			p = strings.TrimPrefix(p, "/") // `file:///C:/x`
		}
		if p = filepath.FromSlash(p); !filepath.IsAbs(p) || strings.ContainsRune(p, 0) {
			continue
		}
		if r = append(r, filepath.Clean(p)); len(r) == maxFicheros {
			break
		}
	}
	return r
}

// rutasDeGNOME saca las rutas de una lista `x-special/gnome-copied-files` (`copy\nfile://…`).
func rutasDeGNOME(datos []byte) []string {
	texto := strings.TrimSpace(string(datos))
	primera, resto, ok := strings.Cut(texto, "\n")
	if !ok {
		return nil
	}
	accion := strings.TrimSpace(primera)
	if accion != "copy" && accion != "cut" {
		return nil
	}
	return rutasDeLista([]byte(resto))
}

// listaDeRutas escribe esas rutas en los dos formatos, o nil si alguna no es absoluta: medio
// copiado sería peor que nada.
func listaDeRutas(rutas []string) (uris, gnome []byte) {
	if len(rutas) == 0 || len(rutas) > maxFicheros {
		return nil, nil
	}
	l := make([]string, len(rutas))
	for i, r := range rutas {
		if !filepath.IsAbs(r) {
			return nil, nil
		}
		p := filepath.ToSlash(filepath.Clean(r))
		if !strings.HasPrefix(p, "/") {
			p = "/" + p // `C:/x`
		}
		l[i] = (&url.URL{Scheme: "file", Path: p}).String()
	}
	return []byte(strings.Join(l, "\r\n") + "\r\n"), []byte("copy\n" + strings.Join(l, "\n"))
}
