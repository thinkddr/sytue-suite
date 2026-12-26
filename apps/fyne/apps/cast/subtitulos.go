// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// Frase es una frase de unos subtítulos propios: un .srt o .vtt que la persona abre desde
// su dispositivo y que no sale de él. Es solo TEXTO —las etiquetas (`<i>`, `{\an8}`) se
// quitan, no se interpretan—. Es la pareja de lib/subtitulos.ts, con los mismos casos
// (testdata/subtitulos.json).
type Frase struct {
	Desde, Hasta time.Duration
	Texto        string
}

const (
	// SubtitulosMax: un largometraje subtitulado no llega a 200 KB; 2 MiB ya no lo son.
	SubtitulosMax = 2 << 20
	// fraseMax es lo que se pinta de una frase: el resto taparía el vídeo.
	fraseMax = 400
)

var (
	tiemposFrase = regexp.MustCompile(`^\s*(?:(\d{1,3}):)?(\d{1,2}):(\d{2})[.,](\d{1,3})\s*-->\s*(?:(\d{1,3}):)?(\d{1,2}):(\d{2})[.,](\d{1,3})`)
	etiquetas    = regexp.MustCompile(`<[^>]*>|\{\\[^}]*\}`)
	entidades    = strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&nbsp;", " ", "&lrm;", "", "&rlm;", "")
)

func tiempoFrase(h, m, s, ms string) time.Duration {
	n := func(x string) int { v, _ := strconv.Atoi(x); return v }
	return time.Duration(((n(h)*60+n(m))*60+n(s))*1000+n((ms + "00")[:3])) * time.Millisecond
}

// LeerSubtitulos son las frases del fichero, por su principio; false si no tiene ninguna
// que valga (no es un .srt ni un .vtt, o está roto). Un bloque suelto mal escrito se salta
// y lo demás sirve.
func LeerSubtitulos(contenido string) ([]Frase, bool) {
	contenido = strings.TrimPrefix(contenido, "\ufeff")
	lineas := strings.Split(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(contenido), "\n")
	var out []Frase
	for i := 0; i < len(lineas); i++ {
		m := tiemposFrase.FindStringSubmatch(lineas[i])
		if m == nil {
			continue
		}
		f := Frase{Desde: tiempoFrase(m[1], m[2], m[3], m[4]), Hasta: tiempoFrase(m[5], m[6], m[7], m[8])}
		var texto []string
		for i++; i < len(lineas) && strings.TrimSpace(lineas[i]) != ""; i++ {
			if l := strings.TrimSpace(entidades.Replace(etiquetas.ReplaceAllString(lineas[i], ""))); l != "" {
				texto = append(texto, l)
			}
		}
		if f.Hasta > f.Desde && len(texto) > 0 {
			f.Texto = recortar(strings.Join(texto, "\n"), fraseMax)
			out = append(out, f)
		}
	}
	slices.SortStableFunc(out, func(x, y Frase) int { return cmp.Compare(x.Desde, y.Desde) })
	return out, len(out) > 0
}

// FraseEn es lo que se lee en ese momento; "" entre frases.
func FraseEn(frases []Frase, pos time.Duration) string {
	var ahora []string
	for _, f := range frases {
		if f.Desde <= pos && pos < f.Hasta {
			ahora = append(ahora, f.Texto)
		}
	}
	return strings.Join(ahora, "\n")
}

// textoDeFichero es el fichero como texto: UTF-8 o, si no lo es, Windows-1252, que es lo que
// traen los viejos.
func textoDeFichero(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	s, err := charmap.Windows1252.NewDecoder().Bytes(b)
	if err != nil {
		return strings.ToValidUTF8(string(b), "?")
	}
	return string(s)
}
