// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package ortografia

import (
	"bufio"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

// Hay dice si el sistema puede revisar alguno de esos idiomas.
func Hay(idiomas []string) bool {
	return slices.ContainsFunc(idiomas, func(i string) bool { return ficheroDe(i) != "" })
}

func delSistema(idioma string) diccionario {
	ruta := ficheroDe(idioma)
	if ruta == "" {
		return nil
	}
	h, err := abrirHunspell(ruta)
	if err != nil {
		return nil
	}
	p := &conPropias{hunspell: h, ruta: ficheroPropio(), son: map[string]bool{}}
	p.leer()
	return p
}

func abrirHunspell(sinExtension string) (*hunspell, error) {
	aff, err := os.Open(sinExtension + ".aff")
	if err != nil {
		return nil, err
	}
	defer aff.Close()
	dic, err := os.Open(sinExtension + ".dic")
	if err != nil {
		return nil, err
	}
	defer dic.Close()
	return leerHunspell(aff, dic)
}

// carpetas son las de los diccionarios: las del usuario y las del sistema (XDG).
func carpetas() []string {
	casa := os.Getenv("XDG_DATA_HOME")
	if casa == "" {
		if h, err := os.UserHomeDir(); err == nil {
			casa = filepath.Join(h, ".local", "share")
		}
	}
	del := os.Getenv("XDG_DATA_DIRS")
	if del == "" {
		del = "/usr/local/share:/usr/share"
	}
	var son []string
	for _, c := range append([]string{casa}, filepath.SplitList(del)...) {
		if filepath.IsAbs(c) {
			son = append(son, filepath.Join(c, "hunspell"), filepath.Join(c, "myspell"), filepath.Join(c, "myspell", "dicts"))
		}
	}
	return son
}

// ficheroDe es el diccionario del idioma, sin extensión: el de su región y, si no lo hay, el de la
// más propia o el que haya de ese idioma.
func ficheroDe(idioma string) string {
	base, region, _ := strings.Cut(idioma, "-")
	var nombres []string
	if region != "" {
		nombres = append(nombres, base+"_"+region)
	}
	for _, r := range deOtraRegion[base] {
		nombres = append(nombres, base+"_"+strings.ToUpper(r))
	}
	nombres = append(nombres, base+"_"+strings.ToUpper(base), base, base+"_*")
	if base == "nb" {
		nombres = append(nombres, "no_NO", "no")
	}
	donde := carpetas()
	for _, n := range nombres {
		for _, c := range donde {
			hay, _ := filepath.Glob(filepath.Join(c, n+".aff"))
			for _, f := range hay {
				f = strings.TrimSuffix(f, ".aff")
				if _, err := os.Stat(f + ".dic"); err == nil { //nolint:gosec // la carpeta la dice el usuario en su XDG_DATA_HOME
					return f
				}
			}
		}
	}
	return ""
}

// conPropias añade las palabras que se han dado por buenas, una por renglón en un fichero que
// comparten las aplicaciones de la suite.
type conPropias struct {
	*hunspell
	ruta string
	son  map[string]bool
}

func ficheroPropio() string {
	c, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(c, "sytue", "palabras")
}

func (p *conPropias) leer() {
	f, err := os.Open(p.ruta)
	if err != nil {
		return
	}
	defer f.Close()
	for s := bufio.NewScanner(f); s.Scan(); {
		p.son[strings.TrimSpace(s.Text())] = true
	}
}

// Sabe da por buena la propia como se escribió y también al empezar frase o en mayúsculas.
func (p *conPropias) Sabe(palabra string) bool {
	if p.son[palabra] || p.hunspell.Sabe(palabra) {
		return true
	}
	baja := strings.ToLower(palabra)
	switch cajaDe(palabra) {
	case cajaInicio:
		return p.son[baja]
	case cajaTodas:
		return p.son[baja] || p.son[enInicial(baja)]
	default:
		return false
	}
}

func (p *conPropias) Aprende(palabra string) {
	if palabra == "" || strings.ContainsFunc(palabra, unicode.IsSpace) || p.son[palabra] {
		return
	}
	p.son[palabra] = true
	if p.ruta == "" || os.MkdirAll(filepath.Dir(p.ruta), 0o700) != nil {
		return
	}
	f, err := os.OpenFile(p.ruta, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	_, _ = f.WriteString(palabra + "\n")
	_ = f.Close()
}
