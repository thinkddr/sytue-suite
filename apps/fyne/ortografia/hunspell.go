// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package ortografia

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding/htmlindex"
)

// Los diccionarios que traen las distribuciones de Linux son de Hunspell: una lista de raíces
// (.dic) y, aparte (.aff), los afijos que admite cada una y cómo se hacen las compuestas. Aquí se
// leen con lo que usan los de los idiomas de la suite; el formato es el de hunspell(5).

type afijo struct {
	bandera     uint32
	cruza       bool
	quita, pone string
	siguen      []uint32
	condicion   []clase
}

// clase es una letra de la condición de un afijo: «.», «a», «[aeo]» o «[^aeo]».
type clase struct {
	letras string
	niega  bool
}

func (c clase) vale(r rune) bool { return strings.ContainsRune(c.letras, r) != c.niega }

type entrada struct {
	banderas []uint32
	otra     int32 // la que se escribe igual, o -1
}

type cambio struct{ de, a string }

type patronDeCompuesta struct {
	fin, principio   string
	banFin, banPrinc uint32
}

type hunspell struct {
	raices   map[string]int32
	entradas []entrada
	// mixtas son las que llevan mayúsculas por dentro, todas en mayúsculas: «OPENOFFICE».
	mixtas map[string]bool

	sufijos, prefijos     map[string][]*afijo
	masSufijo, masPrefijo int
	// siguen son las banderas que algún sufijo admite detrás.
	siguen map[uint32]bool
	// deBandera son los sufijos por su bandera; se llena al sugerir.
	deBandera               map[uint32][]*afijo
	alias                   [][]uint32
	modoBandera             string
	enBytes                 bool // el fichero va en UTF-8
	cambios, entran, salen  []cambio
	parecidas               [][]string
	prueba, teclas, ignora  string
	cortes                  []string
	sinPartir, eszett       bool
	quitaEntera             bool
	necesita, prohibida     uint32
	circunfijo, conservaCaj uint32
	noSugerir, soloEnComp   uint32

	enComp, primera, media, ultima, permite, noComp, fuerzaMay uint32
	minComp, maxComp                                           int
	noRepite, noTriple, tripleSimple, noCaja, noCambio         bool
	patrones                                                   []patronDeCompuesta
	reglas                                                     [][]paso
	enReglas                                                   []uint32
	maxSilabas                                                 int
	vocales                                                    string
}

// topeDeDiccionario es lo más que se lee de cada fichero; el mayor de la suite ocupa 7 MB.
const topeDeDiccionario = 64 << 20

func leerHunspell(aff, dic io.Reader) (*hunspell, error) {
	h := &hunspell{
		raices: map[string]int32{}, mixtas: map[string]bool{},
		sufijos: map[string][]*afijo{}, prefijos: map[string][]*afijo{}, siguen: map[uint32]bool{},
		minComp: 3, cortes: []string{"-", "^-", "-$"},
	}
	reglas, err := io.ReadAll(io.LimitReader(aff, topeDeDiccionario))
	if err != nil {
		return nil, err
	}
	juego := juegoDe(reglas)
	if reglas, err = enUTF8(reglas, juego); err != nil {
		return nil, err
	}
	h.enBytes = strings.EqualFold(juego, "UTF-8")
	h.leerReglas(string(reglas))
	palabras, err := io.ReadAll(io.LimitReader(dic, topeDeDiccionario))
	if err != nil {
		return nil, err
	}
	if palabras, err = enUTF8(palabras, juego); err != nil {
		return nil, err
	}
	h.leerPalabras(string(palabras))
	if len(h.raices) == 0 {
		return nil, errors.New("ortografia: diccionario vacío")
	}
	return h, nil
}

func juegoDe(aff []byte) string {
	for l := range bytes.Lines(aff) {
		if v, ok := bytes.CutPrefix(bytes.TrimPrefix(l, []byte("\ufeff")), []byte("SET ")); ok {
			return strings.TrimSpace(string(v))
		}
	}
	return "ISO8859-1"
}

func enUTF8(b []byte, juego string) ([]byte, error) {
	b = bytes.TrimPrefix(b, []byte("\ufeff"))
	if strings.EqualFold(juego, "UTF-8") {
		return b, nil
	}
	nombre := strings.ToLower(juego)
	nombre = strings.Replace(nombre, "iso8859-", "iso-8859-", 1)
	nombre = strings.Replace(nombre, "microsoft-cp", "windows-", 1)
	e, err := htmlindex.Get(nombre)
	if err != nil {
		return nil, fmt.Errorf("ortografia: juego de letras %q: %w", juego, err)
	}
	return e.NewDecoder().Bytes(b)
}

// letrasDeBandera son las de s. Salvo con FLAG UTF-8 son bytes, y en un fichero que no iba en UTF-8
// cada uno es ya una letra.
func (h *hunspell) letrasDeBandera(s string) []uint32 {
	out := make([]uint32, 0, len(s))
	if h.enBytes && h.modoBandera != "UTF-8" {
		for _, b := range []byte(s) {
			out = append(out, uint32(b))
		}
		return out
	}
	for _, r := range s {
		out = append(out, uint32(r)) //nolint:gosec // G115: una letra no es negativa
	}
	return out
}

// leeBanderas: por defecto cada letra es una; con FLAG long, cada dos; con num, números con comas.
func (h *hunspell) leeBanderas(s string) []uint32 {
	switch h.modoBandera {
	case "num":
		var out []uint32
		for n := range strings.SplitSeq(s, ",") {
			if v, err := strconv.ParseUint(n, 10, 32); err == nil {
				out = append(out, uint32(v))
			}
		}
		return out
	case "long":
		ls := h.letrasDeBandera(s)
		out := make([]uint32, 0, len(ls)/2)
		for i := 0; i+1 < len(ls); i += 2 {
			out = append(out, ls[i]<<16|ls[i+1])
		}
		return out
	default:
		return h.letrasDeBandera(s)
	}
}

// banderasDe es leeBanderas, o el alias que dice el número si el fichero los tiene.
func (h *hunspell) banderasDe(s string) []uint32 {
	if len(h.alias) > 0 {
		if n, err := strconv.Atoi(s); err == nil && n > 0 && n <= len(h.alias) {
			return h.alias[n-1]
		}
	}
	return h.leeBanderas(s)
}

func (h *hunspell) bandera(s string) uint32 {
	if b := h.leeBanderas(s); len(b) > 0 {
		return b[0]
	}
	return 0
}

func (h *hunspell) leerReglas(texto string) {
	cuenta := map[string]bool{} // de qué listas se ha leído ya cuántas son
	cruza := map[string]bool{}
	sinCortes := false
	for l := range strings.Lines(texto) {
		c := strings.Fields(l)
		if len(c) < 2 || strings.HasPrefix(c[0], "#") {
			if len(c) == 1 {
				h.ponerSi(c[0])
			}
			continue
		}
		switch c[0] {
		case "SFX", "PFX":
			if !cuenta[c[0]+c[1]] {
				cuenta[c[0]+c[1]] = true
				cruza[c[0]+c[1]] = len(c) > 2 && c[2] == "Y"
				continue
			}
			if len(c) >= 4 {
				h.leerAfijo(c, cruza[c[0]+c[1]])
			}
		case "REP", "MAP", "ICONV", "OCONV", "BREAK", "AF", "CHECKCOMPOUNDPATTERN", "COMPOUNDRULE":
			if !cuenta[c[0]] {
				cuenta[c[0]] = true
				if _, err := strconv.Atoi(c[1]); err == nil {
					sinCortes = sinCortes || c[0] == "BREAK"
					continue
				}
			}
			h.leerLista(c)
		default:
			h.leerAjuste(c)
		}
	}
	if sinCortes {
		h.cortes = h.cortes[3:]
	}
}

func (h *hunspell) ponerSi(clave string) {
	switch clave {
	case "FULLSTRIP":
		h.quitaEntera = true
	case "CHECKSHARPS":
		h.eszett = true
	case "NOSPLITSUGS":
		h.sinPartir = true
	case "CHECKCOMPOUNDDUP":
		h.noRepite = true
	case "CHECKCOMPOUNDTRIPLE":
		h.noTriple = true
	case "SIMPLIFIEDTRIPLE":
		h.tripleSimple = true
	case "CHECKCOMPOUNDCASE":
		h.noCaja = true
	case "CHECKCOMPOUNDREP":
		h.noCambio = true
	}
}

func (h *hunspell) leerAjuste(c []string) {
	banderas := map[string]*uint32{
		"NEEDAFFIX": &h.necesita, "PSEUDOROOT": &h.necesita, "FORBIDDENWORD": &h.prohibida, "CIRCUMFIX": &h.circunfijo,
		"KEEPCASE": &h.conservaCaj, "NOSUGGEST": &h.noSugerir, "ONLYINCOMPOUND": &h.soloEnComp, "COMPOUNDFLAG": &h.enComp,
		"COMPOUNDBEGIN": &h.primera, "COMPOUNDMIDDLE": &h.media, "COMPOUNDEND": &h.ultima, "COMPOUNDLAST": &h.ultima,
		"COMPOUNDPERMITFLAG": &h.permite, "COMPOUNDFORBIDFLAG": &h.noComp, "FORCEUCASE": &h.fuerzaMay,
	}
	if b := banderas[c[0]]; b != nil {
		*b = h.bandera(c[1])
		return
	}
	n, _ := strconv.Atoi(c[1])
	switch c[0] {
	case "FLAG":
		h.modoBandera = c[1]
	case "TRY":
		h.prueba = c[1]
	case "KEY":
		h.teclas = c[1]
	case "IGNORE":
		h.ignora = c[1]
	case "COMPOUNDMIN":
		h.minComp = max(n, 1)
	case "COMPOUNDWORDMAX":
		h.maxComp = n
	case "COMPOUNDSYLLABLE":
		if len(c) > 2 {
			h.maxSilabas, h.vocales = n, c[2]
		}
	default:
		h.ponerSi(c[0]) // con un comentario detrás
	}
}

func (h *hunspell) leerLista(c []string) {
	switch c[0] {
	case "AF":
		h.alias = append(h.alias, h.leeBanderas(c[1]))
	case "BREAK":
		h.cortes = append(h.cortes, c[1])
	case "MAP":
		h.parecidas = append(h.parecidas, trozosDeMapa(c[1]))
	case "COMPOUNDRULE":
		r := h.leerRegla(c[1])
		h.reglas = append(h.reglas, r)
		for _, p := range r {
			h.enReglas = append(h.enReglas, p.bandera)
		}
	case "REP", "ICONV", "OCONV":
		x := cambio{de: c[1]}
		if len(c) > 2 && c[2] != "0" {
			x.a = c[2]
		}
		if c[0] == "REP" {
			x.de, x.a = strings.ReplaceAll(x.de, "_", " "), strings.ReplaceAll(x.a, "_", " ")
			h.cambios = append(h.cambios, x)
		} else if x.de, x.a = strings.Trim(x.de, "_"), strings.Trim(x.a, "_"); c[0] == "ICONV" {
			h.entran = append(h.entran, x)
		} else {
			h.salen = append(h.salen, x)
		}
	case "CHECKCOMPOUNDPATTERN":
		if len(c) < 3 {
			return
		}
		var p patronDeCompuesta
		fin, b, _ := strings.Cut(c[1], "/")
		p.fin, p.banFin = fin, h.bandera(b)
		principio, b, _ := strings.Cut(c[2], "/")
		p.principio, p.banPrinc = principio, h.bandera(b)
		h.patrones = append(h.patrones, p)
	}
}

// trozosDeMapa parte «aáà(ss)ß» en lo que se confunde entre sí.
func trozosDeMapa(s string) []string {
	var out []string
	for s != "" {
		if dentro, ok := strings.CutPrefix(s, "("); ok {
			if t, resto, ok := strings.Cut(dentro, ")"); ok {
				out, s = append(out, t), resto
				continue
			}
		}
		_, n := utf8.DecodeRuneInString(s)
		out, s = append(out, s[:n]), s[n:]
	}
	return out
}

func (h *hunspell) leerAfijo(c []string, cruza bool) {
	a := &afijo{bandera: h.bandera(c[1]), cruza: cruza, quita: c[2]}
	pone, siguen, _ := strings.Cut(c[3], "/")
	a.siguen = h.banderasDe(siguen)
	if pone != "0" {
		a.pone = h.sinIgnorar(pone)
	}
	if a.quita == "0" {
		a.quita = ""
	}
	if len(c) > 4 && c[4] != "." {
		a.condicion = leerCondicion(c[4])
	}
	if c[0] == "SFX" {
		h.sufijos[a.pone] = append(h.sufijos[a.pone], a)
		h.masSufijo = max(h.masSufijo, len(a.pone))
		for _, b := range a.siguen {
			h.siguen[b] = true
		}
	} else {
		h.prefijos[a.pone] = append(h.prefijos[a.pone], a)
		h.masPrefijo = max(h.masPrefijo, len(a.pone))
	}
}

func leerCondicion(s string) []clase {
	var out []clase
	for s != "" {
		if dentro, ok := strings.CutPrefix(s, "["); ok {
			letras, resto, _ := strings.Cut(dentro, "]")
			var c clase
			c.letras, c.niega = strings.CutPrefix(letras, "^")
			out, s = append(out, c), resto
			continue
		}
		_, n := utf8.DecodeRuneInString(s)
		c := clase{letras: s[:n]}
		if s[:n] == "." {
			c = clase{niega: true}
		}
		out, s = append(out, c), s[n:]
	}
	return out
}

// cumple mira la condición en la raíz: al principio para un prefijo, al final para un sufijo.
func (a *afijo) cumple(raiz string, sufijo bool) bool {
	if len(a.condicion) == 0 {
		return true
	}
	if !sufijo {
		for _, c := range a.condicion {
			r, n := utf8.DecodeRuneInString(raiz)
			if n == 0 || !c.vale(r) {
				return false
			}
			raiz = raiz[n:]
		}
		return true
	}
	for _, c := range slices.Backward(a.condicion) {
		r, n := utf8.DecodeLastRuneInString(raiz)
		if n == 0 || !c.vale(r) {
			return false
		}
		raiz = raiz[:len(raiz)-n]
	}
	return true
}

func (h *hunspell) sinIgnorar(s string) string {
	if h.ignora == "" || !strings.ContainsAny(s, h.ignora) {
		return s
	}
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(h.ignora, r) {
			return -1
		}
		return r
	}, s)
}

func (h *hunspell) leerPalabras(texto string) {
	sc := bufio.NewScanner(strings.NewReader(texto))
	sc.Buffer(nil, 1<<20)
	vistas := map[string][]uint32{}
	for primera := true; sc.Scan(); primera = false {
		l := sc.Text()
		if primera {
			if _, err := strconv.Atoi(strings.TrimSpace(l)); err == nil {
				continue
			}
		}
		l, _, _ = strings.Cut(l, "\t")
		palabra, banderas := partirEntrada(l)
		// Detrás van datos de la palabra: «po:verb».
		banderas, _, _ = strings.Cut(banderas, " ")
		if banderas == "" {
			palabra = sinDatos(palabra)
		}
		if palabra = h.sinIgnorar(strings.TrimSpace(palabra)); palabra == "" {
			continue
		}
		b, ok := vistas[banderas]
		if !ok {
			b = h.banderasDe(banderas)
			vistas[banderas] = b
		}
		h.anadir(palabra, b)
	}
}

// partirEntrada separa la palabra de sus banderas; «\/» es una barra de la palabra.
func partirEntrada(l string) (palabra, banderas string) {
	for i := 1; i < len(l); i++ {
		if l[i] == '/' && l[i-1] != '\\' {
			return strings.ReplaceAll(l[:i], `\/`, "/"), l[i+1:]
		}
	}
	return strings.ReplaceAll(l, `\/`, "/"), ""
}

func sinDatos(l string) string {
	c := strings.Split(l, " ")
	n := len(c)
	for n > 1 && len(c[n-1]) > 3 && c[n-1][2] == ':' {
		n--
	}
	return strings.Join(c[:n], " ")
}

func (h *hunspell) anadir(palabra string, banderas []uint32) {
	e := entrada{banderas: banderas, otra: -1}
	if i, ok := h.raices[palabra]; ok {
		e.otra = i
	}
	h.raices[strings.Clone(palabra)] = int32(len(h.entradas)) //nolint:gosec // G115: caben, ver topeDeDiccionario
	h.entradas = append(h.entradas, e)
	if c := cajaDe(palabra); (c == cajaMixta || c == cajaTodas) && !h.tiene(banderas, h.prohibida) {
		h.mixtas[strings.ToUpper(palabra)] = true
	}
}

func (h *hunspell) tiene(banderas []uint32, b uint32) bool {
	return b != 0 && slices.Contains(banderas, b)
}

// ---- mirar una palabra ----

type caja uint8

const (
	cajaBaja   caja = iota
	cajaInicio      // Madrid
	cajaTodas       // MADRID
	cajaMixta       // McDonald, iPad
)

func cajaDe(s string) caja {
	altas, letras, primera := 0, 0, false
	for i, r := range s {
		if unicode.IsUpper(r) {
			altas++
			primera = primera || i == 0
		}
		if unicode.IsLetter(r) && (unicode.IsUpper(r) || unicode.ToUpper(r) != r) {
			letras++
		}
	}
	switch {
	case altas == 0:
		return cajaBaja
	case primera && altas == 1:
		return cajaInicio
	case altas == letras:
		return cajaTodas
	}
	return cajaMixta
}

func enInicial(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToTitle(r)) + s[n:]
}

func sustituir(s string, cs []cambio) string {
	if len(cs) == 0 {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		mejor := -1
		for k, c := range cs {
			if strings.HasPrefix(s[i:], c.de) && c.de != "" && (mejor < 0 || len(c.de) > len(cs[mejor].de)) {
				mejor = k
			}
		}
		if mejor >= 0 {
			b.WriteString(cs[mejor].a)
			i += len(cs[mejor].de)
			continue
		}
		_, n := utf8.DecodeRuneInString(s[i:])
		b.WriteString(s[i : i+n])
		i += n
	}
	return b.String()
}

// Sabe dice si la palabra está bien escrita.
func (h *hunspell) Sabe(palabra string) bool {
	return h.sabe(h.sinIgnorar(sustituir(palabra, h.entran)), 0)
}

func (h *hunspell) sabe(p string, hondo int) bool {
	if p == "" || strings.IndexFunc(p, func(r rune) bool { return !strings.ContainsRune("0123456789.,-", r) }) < 0 {
		return true
	}
	if _, bien := h.segunSuCaja(p); bien {
		return true
	}
	if i, ok := h.raices[p]; hondo > 9 || ok && h.tiene(h.entradas[i].banderas, h.prohibida) {
		return false
	}
	return slices.ContainsFunc(h.cortes, func(c string) bool {
		return h.cortada(p, c, func(x string) bool { return h.sabe(x, hondo+1) })
	})
}

// cortada dice si, partida por c (BREAK), los trozos valen: «^-» lo corta delante, «-$» detrás y
// «-» en medio.
func (h *hunspell) cortada(p, c string, vale func(string) bool) bool {
	if delante, ok := strings.CutPrefix(c, "^"); ok {
		resto, hay := strings.CutPrefix(p, delante)
		return delante != "" && hay && resto != "" && vale(resto)
	}
	if detras, ok := strings.CutSuffix(c, "$"); ok {
		resto, hay := strings.CutSuffix(p, detras)
		return detras != "" && hay && resto != "" && vale(resto)
	}
	for i := 1; c != "" && i+len(c) < len(p); i++ {
		if p[i:i+len(c)] == c && vale(p[:i]) && vale(p[i+len(c):]) {
			return true
		}
	}
	return false
}

// segunSuCaja mira la palabra como está y, si va con mayúsculas, también sin ellas.
func (h *hunspell) segunSuCaja(p string) (forma string, bien bool) {
	c := cajaDe(p)
	if ok, prohibida := h.exacta(p, c != cajaBaja, false); ok || prohibida {
		return p, ok
	}
	if c != cajaInicio && c != cajaTodas {
		return "", false
	}
	var formas []string
	baja := strings.ToLower(p)
	if c == cajaTodas {
		if h.mixtas[p] {
			return p, true
		}
		// «DELL'ARTE» puede ser «dell'Arte» y «Dell'Arte».
		if antes, luego, ok := strings.Cut(baja, "'"); ok && luego != "" {
			formas = append(formas, antes+"'"+enInicial(luego), enInicial(antes)+"'"+enInicial(luego))
		}
		if h.eszett && strings.Contains(baja, "ss") {
			for i := range baja {
				if strings.HasPrefix(baja[i:], "ss") {
					con := baja[:i] + "ß" + baja[i+2:]
					formas = append(formas, con, enInicial(con))
				}
			}
		}
		formas = append(formas, enInicial(baja))
	}
	for _, f := range append(formas, baja) {
		if ok, _ := h.exacta(f, true, f == baja || c == cajaTodas); ok {
			return f, true
		}
	}
	return "", false
}

// exacta mira la palabra tal cual: raíz, con sus afijos o compuesta. otraCaja es que se escribió
// con otras mayúsculas, que las raíces que las conservan no admiten.
func (h *hunspell) exacta(p string, mayuscula, otraCaja bool) (bien, prohibida bool) {
	vale := func(f forma) bool {
		if h.tiene(f.raiz, h.prohibida) {
			prohibida = true
			return true
		}
		return !h.tiene(f.raiz, h.soloEnComp) && !f.lleva(h.soloEnComp) &&
			(!otraCaja || !h.tiene(f.raiz, h.conservaCaj) && !f.lleva(h.conservaCaj))
	}
	if h.formas(p, vale) {
		return !prohibida, prohibida
	}
	return h.compuesta(p, mayuscula), false
}

// forma es una manera de llegar a una palabra: su raíz y sus afijos, nil los que no lleva.
type forma struct {
	raiz              []uint32
	pre, suf, segundo *afijo
}

func (f forma) lleva(b uint32) bool {
	if b == 0 {
		return false
	}
	for _, a := range []*afijo{f.pre, f.suf, f.segundo} {
		if a != nil && slices.Contains(a.siguen, b) {
			return true
		}
	}
	return false
}

// formas recorre las maneras de llegar a p hasta que una vale.
func (h *hunspell) formas(p string, vale func(forma) bool) bool {
	if h.deRaiz(p, func(b []uint32) bool { return !h.tiene(b, h.necesita) && vale(forma{raiz: b}) }) {
		return true
	}
	if h.conSufijos(p, nil, vale) {
		return true
	}
	for n := 0; n <= min(h.masPrefijo, len(p)); n++ {
		for _, a := range h.prefijos[p[:n]] {
			raiz := a.quita + p[n:]
			if n == len(p) && !h.quitaEntera || !a.cumple(raiz, false) {
				continue
			}
			if !h.tiene(a.siguen, h.necesita) && !h.tiene(a.siguen, h.circunfijo) &&
				h.deRaiz(raiz, func(b []uint32) bool { return slices.Contains(b, a.bandera) && vale(forma{raiz: b, pre: a}) }) {
				return true
			}
			if a.cruza && h.conSufijos(raiz, a, vale) {
				return true
			}
		}
	}
	return false
}

func (h *hunspell) deRaiz(p string, vale func([]uint32) bool) bool {
	i, ok := h.raices[p]
	for ; ok && i >= 0; i = h.entradas[i].otra {
		if vale(h.entradas[i].banderas) {
			return true
		}
	}
	return false
}

// conSufijos son las de uno o dos sufijos, con el prefijo pre ya quitado si no es nil.
func (h *hunspell) conSufijos(p string, pre *afijo, vale func(forma) bool) bool {
	return h.cadaSufijo(p, func(raiz string, s *afijo) bool {
		return h.casanCircunfijos(pre, s) && (h.conUnSufijo(raiz, pre, s, vale) || h.conDosSufijos(raiz, pre, s, vale))
	})
}

// casanCircunfijos: el prefijo admite sufijos, y los que van por parejas (CIRCUMFIX) no van sueltos.
func (h *hunspell) casanCircunfijos(pre, s *afijo) bool {
	suyo := h.tiene(s.siguen, h.circunfijo)
	if pre == nil {
		return !suyo
	}
	return s.cruza && suyo == h.tiene(pre.siguen, h.circunfijo)
}

// admitePre dice si el prefijo, si lo hay, está entre las banderas de la raíz o de sus sufijos.
func admitePre(pre *afijo, banderas ...[]uint32) bool {
	return pre == nil || slices.ContainsFunc(banderas, func(b []uint32) bool { return slices.Contains(b, pre.bandera) })
}

func (h *hunspell) conUnSufijo(raiz string, pre, s *afijo, vale func(forma) bool) bool {
	if h.tiene(s.siguen, h.necesita) && (pre == nil || h.tiene(pre.siguen, h.necesita)) {
		return false
	}
	return h.deRaiz(raiz, func(b []uint32) bool {
		suyo := slices.Contains(b, s.bandera) || pre != nil && slices.Contains(b, pre.bandera) && slices.Contains(pre.siguen, s.bandera)
		return suyo && admitePre(pre, b, s.siguen) && vale(forma{raiz: b, pre: pre, suf: s})
	})
}

// conDosSufijos: s es el de fuera, que va detrás de otro que lo admite.
func (h *hunspell) conDosSufijos(raiz string, pre, s *afijo, vale func(forma) bool) bool {
	if !h.siguen[s.bandera] || h.tiene(s.siguen, h.necesita) {
		return false
	}
	return h.cadaSufijo(raiz, func(dentro string, t *afijo) bool {
		return slices.Contains(t.siguen, s.bandera) && (pre == nil || t.cruza) && h.deRaiz(dentro, func(b []uint32) bool {
			return slices.Contains(b, t.bandera) && admitePre(pre, b, t.siguen, s.siguen) && vale(forma{raiz: b, pre: pre, suf: t, segundo: s})
		})
	})
}

func (h *hunspell) cadaSufijo(p string, f func(raiz string, s *afijo) bool) bool {
	for n := 0; n <= min(h.masSufijo, len(p)); n++ {
		if n == len(p) && !h.quitaEntera {
			break
		}
		for _, s := range h.sufijos[p[len(p)-n:]] {
			if raiz := p[:len(p)-n] + s.quita; s.cumple(raiz, true) && f(raiz, s) {
				return true
			}
		}
	}
	return false
}
