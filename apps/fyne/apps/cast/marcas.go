// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Las marcas de tiempo de la web (apps/frontend/apps/cast/src/lib/marcas.ts), con los
// mismos casos en marcas_test.go: los capítulos de una descripción, el «?t=» de
// «Empezar en…» y las teclas del reproductor que llevan a un sitio.

// Capitulo es una línea «1:30 Demo» de la descripción.
type Capitulo struct {
	Inicio time.Duration
	Titulo string
}

var lineaCapitulo = regexp.MustCompile(`^\s*(?:[-–—•*]\s*)?[(\[]?(?:(\d{1,2}):)?(\d{1,2}):(\d{2})[)\]]?\s*(?:[-–—:|]\s*)?(\S.*?)\s*$`)

// segundosDe valida «h:mm:ss» o «m:ss»: segundos por debajo de 60, y los minutos
// también si hay horas.
func segundosDe(h, m, s string) (time.Duration, bool) {
	hh, _ := strconv.Atoi(h)
	mm, _ := strconv.Atoi(m)
	ss, _ := strconv.Atoi(s)
	if ss >= 60 || (h != "" && mm >= 60) {
		return 0, false
	}
	return time.Duration(hh*3600+mm*60+ss) * time.Second, true
}

// CapitulosDe son los capítulos de una descripción: las líneas que EMPIEZAN por una
// marca. Solo cuentan si son al menos dos, el primero en 0:00 y cada uno después del
// anterior; si no, son horas sueltas en el texto, no un índice.
func CapitulosDe(desc string) []Capitulo {
	out := LineasDeCapitulo(desc)
	if len(out) < 2 || out[0].Inicio != 0 {
		return nil
	}
	for i := 1; i < len(out); i++ {
		if out[i].Inicio <= out[i-1].Inicio {
			return nil
		}
	}
	return out
}

// capituloDeLinea es el capítulo de una línea, si empieza por una marca y trae un título.
func capituloDeLinea(linea string) (Capitulo, bool) {
	m := lineaCapitulo.FindStringSubmatch(linea)
	if m == nil {
		return Capitulo{}, false
	}
	inicio, ok := segundosDe(m[1], m[2], m[3])
	return Capitulo{Inicio: inicio, Titulo: m[4]}, ok
}

// LineasDeCapitulo son las líneas que empiezan por una marca, en el orden del texto y
// valgan o no como índice: es lo que enseña el editor, que tiene que poder arreglar uno
// a medias.
func LineasDeCapitulo(desc string) []Capitulo {
	var out []Capitulo
	for linea := range strings.SplitSeq(desc, "\n") {
		if c, ok := capituloDeLinea(linea); ok {
			out = append(out, c)
		}
	}
	return out
}

// PonerCapitulo es la descripción con un capítulo en ese momento. Solo toca líneas de
// capítulo: si ya había uno ahí le cambia el título (con su viñeta y su hora como
// estuvieran escritas); si no, entra delante del primero posterior, o al final. Los
// capítulos no cuentan sin uno en 0:00, así que si falta se pone con `principio`.
func PonerCapitulo(desc string, momento time.Duration, titulo, principio string) string {
	momento = max(momento, 0).Truncate(time.Second)
	titulo = strings.Join(strings.Fields(titulo), " ")
	if titulo == "" {
		return desc
	}
	lineas := strings.Split(desc, "\n")
	primero, posterior, ultimo, hayCero := -1, -1, -1, false
	for i, linea := range lineas {
		c, ok := capituloDeLinea(linea)
		if !ok {
			continue
		}
		if c.Inicio == momento {
			linea = strings.TrimRightFunc(linea, unicode.IsSpace)
			lineas[i] = strings.TrimSuffix(linea, c.Titulo) + titulo
			return strings.Join(lineas, "\n")
		}
		if primero < 0 {
			primero = i
		}
		if posterior < 0 && c.Inicio > momento {
			posterior = i
		}
		hayCero = hayCero || c.Inicio == 0
		ultimo = i
	}
	nueva := Duracion(momento) + " " + titulo
	conCero := momento > 0 && !hayCero
	cero := "0:00 " + principio
	if primero < 0 {
		// Sin capítulos: un bloque al final, separado de lo que hubiera por una línea en blanco.
		if conCero {
			nueva = cero + "\n" + nueva
		}
		switch {
		case desc == "" || dobleSalto.MatchString(desc):
		case strings.HasSuffix(desc, "\n"):
			desc += "\n"
		default:
			desc += "\n\n"
		}
		return desc + nueva
	}
	sitio := posterior
	if sitio < 0 {
		sitio = ultimo + 1
	}
	lineas = slices.Insert(lineas, sitio, nueva)
	if conCero {
		lineas = slices.Insert(lineas, primero, cero)
	}
	return strings.Join(lineas, "\n")
}

var dobleSalto = regexp.MustCompile(`\n\s*\n$`)

// QuitarCapitulo es la descripción sin la línea del capítulo de ese momento; lo demás,
// tal cual.
func QuitarCapitulo(desc string, momento time.Duration) string {
	lineas := strings.Split(desc, "\n")
	i := slices.IndexFunc(lineas, func(l string) bool {
		c, ok := capituloDeLinea(l)
		return ok && c.Inicio == momento.Truncate(time.Second)
	})
	if i < 0 {
		return desc
	}
	return strings.Join(slices.Delete(lineas, i, i+1), "\n")
}

// CapituloEn es el índice del capítulo que suena en ese momento; -1 si no hay.
func CapituloEn(caps []Capitulo, pos time.Duration) int {
	en := -1
	for i, c := range caps {
		if c.Inicio <= pos {
			en = i
		}
	}
	return en
}

// MargenCapitulo: pasado esto de un capítulo, «anterior» vuelve a su principio.
const MargenCapitulo = 3 * time.Second

// CapituloVecino es el momento del capítulo siguiente (+1) o anterior (-1); false si no
// hay a dónde ir.
func CapituloVecino(caps []Capitulo, pos time.Duration, sentido int) (time.Duration, bool) {
	i := CapituloEn(caps, pos)
	switch {
	case sentido > 0:
		if i+1 < len(caps) {
			return caps[i+1].Inicio, true
		}
		return 0, false
	case i < 0:
		return 0, false
	case i == 0 || pos-caps[i].Inicio > MargenCapitulo:
		return caps[i].Inicio, true
	default:
		return caps[i-1].Inicio, true
	}
}

// EnlaceEn es el enlace con «?t=» en segundos enteros, o sin él en el segundo 0.
func EnlaceEn(enlace string, momento time.Duration) string {
	ruta, consulta, _ := strings.Cut(enlace, "?")
	q, err := url.ParseQuery(consulta)
	if err != nil {
		q = url.Values{}
	}
	if s := int(momento / time.Second); s > 0 {
		q.Set("t", strconv.Itoa(s))
	} else {
		q.Del("t")
	}
	if c := q.Encode(); c != "" {
		return ruta + "?" + c
	}
	return ruta
}

var (
	soloSegundos = regexp.MustCompile(`^\d+s?$`)
	horasMinutos = regexp.MustCompile(`^(?:(\d+)h)?(?:(\d+)m)?(?:(\d+)s)?$`)
)

// InicioDeEnlace lee el «?t=» de un enlace: «83», «83s», «1m23s», «1h2m3s» o «1:23». false
// si no dice ninguno, o si es el principio.
func InicioDeEnlace(valor string) (time.Duration, bool) {
	v := strings.TrimSpace(valor)
	var d time.Duration
	if soloSegundos.MatchString(v) {
		n, _ := strconv.Atoi(strings.TrimSuffix(v, "s"))
		d = time.Duration(n) * time.Second
	} else if m := horasMinutos.FindStringSubmatch(v); v != "" && m != nil {
		hh, _ := strconv.Atoi(m[1])
		mm, _ := strconv.Atoi(m[2])
		ss, _ := strconv.Atoi(m[3])
		d = time.Duration(hh)*time.Hour + time.Duration(mm)*time.Minute + time.Duration(ss)*time.Second
	} else if ms := MarcasDe(v); len(ms) == 1 && ms[0].Desde == 0 && ms[0].Hasta == len(v) {
		d = ms[0].En
	}
	// Un número disparatado se desborda, y no es ningún sitio del vídeo.
	return max(d, 0), d > 0
}

// conMarcas hace pulsables las marcas de tiempo de un párrafo (ConMarcas.tsx): «a partir del
// 12:05» salta allí. Sin `ir` —un directo, la página sin reproductor— se queda como texto.
func conMarcas(v Vista, p *ui.Parrafo, ir func(time.Duration)) *ui.Parrafo {
	if ir == nil || len(MarcasDe(p.Texto)) == 0 {
		return p
	}
	p.Trozos = func(lineas []string) [][]ui.TrozoDeParrafo {
		out := make([][]ui.TrozoDeParrafo, len(lineas))
		for i, l := range lineas {
			desde := 0
			for _, m := range MarcasDe(l) {
				texto := l[m.Desde:m.Hasta]
				out[i] = append(out[i], ui.TrozoDeParrafo{Texto: l[desde:m.Desde]}, ui.TrozoDeParrafo{
					Texto: texto, Peso: ui.Medio, Al: func() { ir(m.En) },
					Rotulo: v.Traduce("watch.jumpTo", i18n.Vars{"time": texto}),
				})
				desde = m.Hasta
			}
			out[i] = append(out[i], ui.TrozoDeParrafo{Texto: l[desde:]})
		}
		return out
	}
	return p
}

// PasoLargo es lo que mueven J y L: el doble que las flechas.
const PasoLargo = 10 * time.Second

// DestinoDeTecla es adónde lleva una tecla del reproductor: J y L 10 s atrás y
// adelante, Inicio y Fin a los extremos, y 0–9 al 0 %–90 %. false si no lleva a nada.
func DestinoDeTecla(k fyne.KeyName, pos, dur time.Duration) (time.Duration, bool) {
	if dur <= 0 {
		return 0, false
	}
	acotar := func(d time.Duration) time.Duration { return min(max(d, 0), dur) }
	switch k {
	case fyne.KeyJ:
		return acotar(pos - PasoLargo), true
	case fyne.KeyL:
		return acotar(pos + PasoLargo), true
	case fyne.KeyHome:
		return 0, true
	case fyne.KeyEnd:
		return dur, true
	default:
		if len(k) == 1 && k[0] >= '0' && k[0] <= '9' {
			return dur * time.Duration(k[0]-'0') / 10, true
		}
		return 0, false
	}
}
