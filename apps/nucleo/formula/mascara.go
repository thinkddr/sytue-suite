// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	_ "embed"
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Máscaras de formato de número: «#,##0.00», «dd/mm/yyyy», «[Red]-0.0;[Blue]0.0»… Es lo que
// aplican TEXT y el formato personalizado de una celda. Es mascara.ts, que cuenta qué
// entiende: las dos dan el mismo texto (testdata/mascaras.json).

// Region es con qué separadores y en qué idioma sale lo que se formatea.
type Region struct {
	Decimal, Miles string
	// Idioma es la etiqueta BCP 47 de los nombres de meses y días.
	Idioma string
}

// RegionCanonica es la de las fórmulas: TEXT la usa si nadie dice otra.
var RegionCanonica = Region{Decimal: ".", Miles: ",", Idioma: "en"}

var coloresMascara = map[string]string{
	"black": "#000000", "negro": "#000000",
	"blue": "#2563EB", "azul": "#2563EB",
	"cyan": "#0891B2", "cian": "#0891B2",
	"green": "#16A34A", "verde": "#16A34A",
	"magenta": "#DB2777",
	"red":     "#DC2626", "rojo": "#DC2626",
	"white": "#FFFFFF", "blanco": "#FFFFFF",
	"yellow": "#CA8A04", "amarillo": "#CA8A04",
}

// coloresIndexados son los ocho primeros por número, que son los de arriba, y los de la
// paleta de Excel.
var coloresIndexados = strings.Fields(`000000 FFFFFF DC2626 16A34A 2563EB CA8A04 DB2777 0891B2
	800000 008000 000080 808000 800080 008080 C0C0C0 808080 9999FF 993366 FFFFCC CCFFFF
	660066 FF8080 0066CC CCCCFF 000080 FF00FF FFFF00 00FFFF 800080 800000 008080 0000FF
	00CCFF CCFFFF CCFFCC FFFF99 99CCFF FF99CC CC99FF FFCC99 3366FF 33CCCC 99CC00 FFCC00
	FF9900 FF6600 666699 969696 003366 339966 003300 333300 993300 993366 333399 333333`)

var (
	reColorN     = expresion.Perezosa(`^color` + jsS + `*(\d{1,2})$`)
	reCondicion  = expresion.Perezosa(`(?i)^` + jsS + `*(<=|>=|<>|<|>|=)` + jsS + `*(-?\d+(?:\.\d+)?(?:e[-+]?\d+)?)` + jsS + `*$`)
	reTotal      = expresion.Perezosa(`^(h+|m+|s+)$`)
	reLetras     = expresion.Perezosa(`^(?:am/pm|a/p|general|y+|m+|d+|h+|s+)`)
	reExponente  = expresion.Perezosa(`^e([-+])([0#?]+)`)
	reUnoANueve  = expresion.Perezosa(`[1-9]`)
	reHexInicial = expresion.Perezosa(`^[0-9a-fA-F]+`)
)

func colorDe(nombre string) string {
	if c := coloresMascara[nombre]; c != "" {
		return c
	}
	m := reColorN.FindStringSubmatch(nombre)
	if m == nil {
		return ""
	}
	if i, _ := strconv.Atoi(m[1]); i >= 1 && i <= len(coloresIndexados) {
		return "#" + coloresIndexados[i-1]
	}
	return ""
}

// idiomasMascara es el idioma de `[$-C0A]`, por los diez bits bajos del identificador de
// Windows.
var idiomasMascara = map[int64]string{
	0x02: "bg", 0x03: "ca", 0x05: "cs", 0x06: "da", 0x07: "de", 0x08: "el", 0x09: "en", 0x0a: "es",
	0x0b: "fi", 0x0c: "fr", 0x0e: "hu", 0x10: "it", 0x13: "nl", 0x14: "nb", 0x15: "pl", 0x16: "pt",
	0x18: "ro", 0x1a: "hr", 0x1b: "sk", 0x1d: "sv", 0x22: "uk", 0x24: "sl", 0x25: "et", 0x26: "lv",
	0x27: "lt", 0x2d: "eu", 0x3a: "mt", 0x3c: "ga", 0x56: "gl",
}

/* ---------- Troceado ---------- */

type claseFicha uint8

const (
	fLit     claseFicha = iota // s
	fDig                       // c: '0', '#' o '?'
	fPunto                     // el decimal
	fComa                      // miles, o escala
	fPct                       // %
	fBarra                     // /
	fTexto                     // @
	fGeneral                   // General
	fExp                       // «E+00»: mas, el signo que se escribe siempre, y n cifras
	fFecha                     // la letra c, n veces; 'a' es la marca de mañana y tarde
	fTotal                     // `[h]`, `[mm]`: el total, que no da la vuelta
	fDecimas                   // «.00» detrás de los segundos
)

type ficha struct {
	t   claseFicha
	s   string
	c   rune
	n   int
	mas bool
}

type claseSeccion uint8

const (
	sNumero claseSeccion = iota
	sFecha
	sGeneral
	sTexto
	sVacia
)

type seccion struct {
	fichas    []ficha
	color     string
	condicion func(n float64) bool
	idioma    string
	clase     claseSeccion
}

// SeccionesDeMascara divide la máscara por los «;» que no van entre comillas, tras «\» ni
// entre corchetes.
func SeccionesDeMascara(mascara string) []string {
	var out []string
	r, ini := []rune(mascara), 0
	for i := 0; i < len(r); i++ {
		switch r[i] {
		case ';':
			out = append(out, string(r[ini:i]))
			ini = i + 1
		case '"':
			i = hasta(r, i+1, '"')
		case '[':
			i = hasta(r, i+1, ']')
		case '\\':
			i++
		}
	}
	return append(out, string(r[min(ini, len(r)):]))
}

// hasta es la posición de `c` desde `i`, o el final.
func hasta(r []rune, i int, c rune) int {
	for i < len(r) && r[i] != c {
		i++
	}
	return i
}

func condicionDe(inner string) func(n float64) bool {
	m := reCondicion.FindStringSubmatch(inner)
	if m == nil {
		return nil
	}
	ref := jsNumber(m[2])
	switch m[1] {
	case "<":
		return func(n float64) bool { return n < ref }
	case ">":
		return func(n float64) bool { return n > ref }
	case "<=":
		return func(n float64) bool { return n <= ref }
	case ">=":
		return func(n float64) bool { return n >= ref }
	case "<>":
		return func(n float64) bool { return n != ref }
	}
	return func(n float64) bool { return n == ref }
}

// corchete lee lo que va entre corchetes: un color, una condición, la moneda y el idioma, o el
// tiempo transcurrido. Lo que no es nada de eso se ignora, como en Excel.
func (sec *seccion) corchete(inner string) {
	clave := strings.ToLower(jsTrim(inner))
	if c := colorDe(clave); c != "" {
		if sec.color == "" {
			sec.color = c
		}
		return
	}
	if cond := condicionDe(inner); cond != nil {
		if sec.condicion == nil {
			sec.condicion = cond
		}
		return
	}
	if moneda, ok := strings.CutPrefix(inner, "$"); ok {
		simbolo, codigo := moneda, ""
		if i := strings.LastIndexByte(moneda, '-'); i >= 0 {
			simbolo, codigo = moneda[:i], moneda[i+1:]
		}
		if simbolo != "" {
			sec.fichas = append(sec.fichas, ficha{t: fLit, s: simbolo})
		}
		if n, err := strconv.ParseInt(reHexInicial.FindString(codigo), 16, 64); err == nil {
			if id := idiomasMascara[n&0x3ff]; id != "" {
				sec.idioma = id
			}
		}
		return
	}
	if reTotal.MatchString(clave) {
		sec.fichas = append(sec.fichas, ficha{t: fTotal, c: rune(clave[0]), n: len(clave)})
	}
}

var signosMascara = map[rune]claseFicha{'0': fDig, '#': fDig, '?': fDig, '.': fPunto, ',': fComa, '%': fPct, '/': fBarra, '@': fTexto}

func trocearSeccion(texto string) seccion {
	var sec seccion
	r := []rune(texto)
	for i := 0; i < len(r); {
		switch r[i] {
		case '"':
			fin := hasta(r, i+1, '"')
			sec.fichas = append(sec.fichas, ficha{t: fLit, s: string(r[i+1 : fin])})
			i = fin + 1
		case '[':
			fin := hasta(r, i+1, ']')
			sec.corchete(string(r[i+1 : fin]))
			i = fin + 1
		case '\\', '_':
			if i+1 < len(r) {
				s := " "
				if r[i] == '\\' {
					s = string(r[i+1])
				}
				sec.fichas = append(sec.fichas, ficha{t: fLit, s: s})
			}
			i += 2
		case '*':
			i += 2
		default:
			f, largo := fichaDe(string(r[i:min(i+40, len(r))]), r[i])
			sec.fichas = append(sec.fichas, f)
			i += largo
		}
	}
	sec.clase = claseDe(sec.fichas)
	if sec.clase == sFecha {
		sec.fichas = conDecimas(sec.fichas)
		return sec
	}
	for i, f := range sec.fichas {
		if f.t == fFecha {
			sec.fichas[i] = ficha{t: fLit, s: f.s}
		}
	}
	return sec
}

// fichaDe es la ficha con la que empieza `resto`, y cuántos caracteres ocupa.
func fichaDe(resto string, c rune) (ficha, int) {
	bajo := strings.ToLower(resto)
	if m := reExponente.FindStringSubmatch(bajo); m != nil {
		return ficha{t: fExp, mas: m[1] == "+", n: len(m[2])}, len(m[0])
	}
	if letras := reLetras.FindString(bajo); letras == "general" {
		return ficha{t: fGeneral}, len(letras)
	} else if letras != "" {
		u := rune(letras[0])
		if strings.Contains(letras, "/") {
			u = 'a'
		}
		return ficha{t: fFecha, c: u, n: len(letras), s: resto[:len(letras)]}, len(letras)
	}
	if t, ok := signosMascara[c]; ok {
		return ficha{t: t, c: c}, 1
	}
	return ficha{t: fLit, s: string(c)}, 1
}

func claseDe(fichas []ficha) claseSeccion {
	hay := func(t claseFicha) bool { return slices.ContainsFunc(fichas, func(f ficha) bool { return f.t == t }) }
	if !slices.ContainsFunc(fichas, func(f ficha) bool { return f.t != fLit || jsTrim(f.s) != "" }) {
		return sVacia
	}
	cifras := hay(fDig)
	// Una «m» suelta entre cifras es un literal («0 m»); con cualquier otra letra, una fecha.
	deFecha := func(f ficha) bool { return f.t == fFecha && (f.c != 'm' || !cifras) && f.c != 'a' }
	switch {
	case hay(fTotal), slices.ContainsFunc(fichas, deFecha):
		return sFecha
	case hay(fGeneral):
		return sGeneral
	case hay(fTexto) && !cifras:
		return sTexto
	}
	return sNumero
}

// conDecimas junta el «.00» que sigue a los segundos en una ficha: es parte de la hora.
func conDecimas(f []ficha) []ficha {
	out := make([]ficha, 0, len(f))
	for i := 0; i < len(f); i++ {
		if n := len(out); f[i].t == fPunto && n > 0 && (out[n-1].t == fFecha || out[n-1].t == fTotal) && out[n-1].c == 's' {
			k := 0
			for i+1+k < len(f) && f[i+1+k].t == fDig {
				k++
			}
			if k > 0 {
				out = append(out, ficha{t: fDecimas, n: min(k, 3)})
				i += k
				continue
			}
		}
		out = append(out, f[i])
	}
	return out
}

var (
	cacheMascaras   = map[string][]seccion{}
	cerrojoMascaras sync.Mutex
)

func seccionesDe(mascara string) []seccion {
	cerrojoMascaras.Lock()
	defer cerrojoMascaras.Unlock()
	s, ok := cacheMascaras[mascara]
	if !ok {
		for _, texto := range SeccionesDeMascara(mascara) {
			s = append(s, trocearSeccion(texto))
		}
		if len(cacheMascaras) > 500 {
			clear(cacheMascaras)
		}
		cacheMascaras[mascara] = s
	}
	return s
}

/* ---------- Números ---------- */

// cifrasDe son la parte entera (sin ceros delante; "" si es 0) y `dec` decimales de un número
// ≥ 0, redondeando la mitad hacia arriba sobre sus 15 cifras significativas, que es lo que
// Excel guarda y enseña: 1,005 con dos decimales es 1,01 aunque el binario se quede debajo.
func cifrasDe(n float64, dec int) (ent, frac string) {
	mantisa, e, _ := strings.Cut(aPrecision15(n), "e")
	d := strings.Replace(mantisa, ".", "", 1)
	punto, _ := strconv.Atoi(e)
	punto++ // cuántas cifras van antes de la coma
	if punto < 1 {
		d = strings.Repeat("0", min(1-punto, dec+2)) + d
		punto = 1
	}
	corte := punto + dec
	if corte >= len(d) {
		d += strings.Repeat("0", corte-len(d))
	} else {
		sube := d[corte] >= '5'
		d = d[:corte]
		if sube {
			i := corte - 1
			for i >= 0 && d[i] == '9' {
				i--
			}
			ceros := strings.Repeat("0", corte-1-i)
			if i < 0 {
				d = "1" + ceros
				punto++
			} else {
				d = d[:i] + string(d[i]+1) + ceros
			}
		}
	}
	return strings.TrimLeft(d[:punto], "0"), d[punto:]
}

// repartirEntero reparte las cifras enteras entre sus marcadores, de derecha a izquierda; el
// primero se lleva las que sobran. Un marcador sin cifra es un 0, un espacio («?») o nada
// («#»).
func repartirEntero(ent string, marcas []rune, miles string) []string {
	out := make([]string, len(marcas))
	puestas := 0
	separa := func() string {
		if puestas > 0 && puestas%3 == 0 {
			return miles
		}
		return ""
	}
	for k := len(marcas) - 1; k >= 0; k-- {
		quedan := len(ent) - puestas
		if quedan <= 0 {
			switch marcas[k] {
			case '#':
				continue
			case '0':
				out[k] = "0" + separa()
			default:
				out[k] = strings.Repeat(" ", utf8.RuneCountInString(separa())+1)
			}
			puestas++
			continue
		}
		j := 1
		if k == 0 {
			j = quedan
		}
		var trozos []string
		for ; j > 0; j-- {
			sep := separa()
			trozos = append(trozos, string(ent[len(ent)-1-puestas])+sep)
			puestas++
		}
		slices.Reverse(trozos)
		out[k] = strings.Join(trozos, "")
	}
	return out
}

// repartirDecimales son los decimales, uno por marcador: el cero final que cae en un «#» no se
// escribe y el que cae en un «?» es un espacio.
func repartirDecimales(frac string, marcas []rune) []string {
	out := make([]string, len(marcas))
	for i := range out {
		out[i] = string(frac[i])
	}
	for k := len(marcas) - 1; k >= 0 && out[k] == "0" && marcas[k] != '0'; k-- {
		out[k] = ""
		if marcas[k] == '?' {
			out[k] = " "
		}
	}
	return out
}

func esFichaDig(f ficha) bool { return f.t == fDig }

// planNumero son los marcadores de la parte entera y de la decimal, y qué dicen las comas.
type planNumero struct {
	ent, dec []rune
	miles    bool
	escala   int
}

func planDe(f []ficha) planNumero {
	var p planNumero
	punto := slices.IndexFunc(f, func(x ficha) bool { return x.t == fPunto })
	if punto < 0 {
		punto = len(f)
	}
	primera, ultima, finEntero := -1, -1, -1
	for i, x := range f {
		if x.t != fDig {
			continue
		}
		if primera < 0 {
			primera = i
		}
		ultima = i
		if i < punto {
			finEntero = i
			p.ent = append(p.ent, x.c)
		} else {
			p.dec = append(p.dec, x.c)
		}
	}
	for i, x := range f {
		// Entre las cifras enteras separa los miles; pegada al final —del entero o de los
		// decimales— divide por mil.
		if x.t != fComa || primera < 0 || i < primera {
			continue
		}
		if i < finEntero {
			p.miles = true
		} else if i > ultima || i < punto {
			p.escala++
		}
	}
	return p
}

// escalado es n·10^e sin el ruido de multiplicar por una potencia inexacta.
func escalado(n float64, e int) float64 {
	m, x, _ := strings.Cut(aPrecision15(n), "e")
	k, _ := strconv.Atoi(x)
	return jsNumber(m + "e" + strconv.Itoa(k+e))
}

// exponenteDe es el exponente con el que se escribe v, y v dividido por él. «##0.0E+0» es de
// ingeniería: el exponente va de tres en tres, los enteros que haya.
func exponenteDe(v float64, plan planNumero) (float64, int) {
	paso := max(len(plan.ent), 1)
	_, x, _ := strings.Cut(aPrecision15(v), "e")
	k, _ := strconv.Atoi(x)
	e := int(math.Floor(float64(k)/float64(paso))) * paso
	if ent, _ := cifrasDe(escalado(v, -e), len(plan.dec)); len(ent) > paso {
		e += paso
	}
	return escalado(v, -e), e
}

func formatNumero(f []ficha, n float64, r Region) string {
	if s, ok := formatFraccion(f, n, r); ok {
		return s
	}
	plan := planDe(f)
	pct := 0.0
	conExp := false
	for _, x := range f {
		switch x.t {
		case fPct:
			pct++
		case fExp:
			conExp = true
		default:
		}
	}
	v := (n * math.Pow(100, pct)) / math.Pow(1000, float64(plan.escala))
	if !esFinito(v) {
		return FormatNumber(v) // «0%%%%%» con un 1E+300
	}
	e := 0
	if conExp && v > 0 {
		v, e = exponenteDe(v, plan)
	}
	ent, frac := cifrasDe(v, len(plan.dec))
	miles := ""
	if plan.miles {
		miles = r.Miles
	}
	enteros := repartirEntero(ent, plan.ent, miles)
	return componer(f, componentes{enteros, repartirDecimales(frac, plan.dec), ent, e}, r)
}

// componentes es lo que se reparte entre las fichas de una sección numérica.
type componentes struct {
	enteros, decimales []string
	ent                string // el entero, si no tiene marcadores: «.00»
	e                  int
}

func componer(f []ficha, k componentes, r Region) string {
	var out strings.Builder
	i, j, conPunto := 0, 0, false
	for _, x := range f {
		switch x.t {
		case fLit:
			out.WriteString(x.s)
		case fDig:
			if conPunto {
				out.WriteString(k.decimales[j])
				j++
			} else {
				out.WriteString(k.enteros[i])
				i++
			}
		case fPunto:
			if conPunto {
				out.WriteByte('.')
				continue
			}
			if len(k.enteros) == 0 {
				out.WriteString(k.ent)
			}
			out.WriteString(r.Decimal)
			conPunto = true
		case fPct:
			out.WriteByte('%')
		case fBarra:
			out.WriteByte('/')
		case fExp:
			signo := ""
			if k.e < 0 {
				signo = "-"
			} else if x.mas {
				signo = "+"
			}
			out.WriteString("E" + signo + padStart(strconv.Itoa(max(k.e, -k.e)), x.n))
		default: // comas, ya contadas
		}
	}
	return out.String()
}

// fraccionDe es la fracción más cercana a x con denominador de 1 a tope.
func fraccionDe(x float64, tope int) (p, q float64) {
	p, q = jsRound(x), 1
	err := math.Abs(x - p)
	for d := 2; d <= tope && err > 1e-12; d++ {
		n := jsRound(x * float64(d))
		if e := math.Abs(x - n/float64(d)); e < err-1e-12 {
			p, q, err = n, float64(d), e
		}
	}
	return p, q
}

// huecoFraccion es dónde están el numerador, la barra y el denominador de una sección
// (fichas ini a fin), y el denominador fijo de «# ?/8» o 0.
func huecoFraccion(f []ficha) (ini, barra, fin int, den float64, ok bool) {
	barra = -1
	for i, x := range f {
		if x.t == fBarra && i > 0 && f[i-1].t == fDig {
			barra = i
			break
		}
	}
	if barra < 0 {
		return 0, 0, 0, 0, false
	}
	ini, fin = barra, barra+1
	for ini > 0 && f[ini-1].t == fDig {
		ini--
	}
	fijo := ""
	for ; fin < len(f); fin++ {
		if x := f[fin]; x.t == fLit && len(x.s) == 1 && x.s[0] >= '0' && x.s[0] <= '9' {
			fijo += x.s
		} else if x.t == fDig {
			fijo += "0"
		} else {
			break
		}
	}
	return ini, barra, fin, jsNumber(fijo), fin > barra+1
}

// formatFraccion es «# ?/?», «# ??/??», «?/?» o «# ?/8». false si no es una fracción.
func formatFraccion(f []ficha, n float64, r Region) (string, bool) {
	ini, barra, fin, den, ok := huecoFraccion(f)
	if !ok {
		return "", false
	}
	marcas := fin - barra - 1
	antes := f[:ini]
	conEntero := slices.ContainsFunc(antes, esFichaDig)
	ent := 0.0
	if conEntero {
		ent = math.Floor(n)
	}
	parte := n - ent
	p, q := jsRound(parte*den), den
	if !(den > 0) {
		p, q = fraccionDe(parte, int(math.Pow(10, float64(min(marcas, 4))))-1)
	}
	if conEntero && p == q {
		ent++
		p = 0
	}
	izq := literales(antes)
	if conEntero {
		izq = formatNumero(antes, ent, r)
	}
	medio := strings.Repeat(" ", barra-ini+1+marcas)
	if !conEntero || p != 0 {
		medio = rellenar(jsNumero(p), f[ini:barra], true) + "/" + rellenar(jsNumero(q), f[barra+1:fin], false)
	}
	return izq + medio + literales(f[fin:]), true
}

func literales(f []ficha) string {
	var b strings.Builder
	for _, x := range f {
		if x.t == fLit {
			b.WriteString(x.s)
		}
	}
	return b.String()
}

// rellenar pone un numerador o un denominador en el hueco de sus marcadores.
func rellenar(s string, marcas []ficha, izquierda bool) string {
	falta := len(marcas) - len(s)
	if falta <= 0 {
		return s
	}
	c := ""
	for _, x := range marcas {
		if x.t == fDig && x.c == '0' {
			c = "0"
			break
		}
		if x.t == fDig && x.c == '?' {
			c = " "
		}
	}
	if izquierda {
		return strings.Repeat(c, falta) + s
	}
	if c == " " {
		return s + strings.Repeat(c, falta)
	}
	return s
}

/* ---------- Fechas ---------- */

//go:embed nombres_de_fecha.json
var nombresDeFechaJSON []byte

// nombresDeFecha son, por idioma: los meses, los meses con su día (que en varios idiomas los
// declina, «5 stycznia» pero «styczeń»), los meses cortos, los días y los días cortos. Los
// escribe packages/formula/scripts/nombres-de-fecha.ts con lo que da Intl, para decir lo
// mismo que la web.
var nombresDeFecha = sync.OnceValue(func() map[string][5][]string {
	var crudo map[string][5]string
	if err := json.Unmarshal(nombresDeFechaJSON, &crudo); err != nil {
		panic(err) // está dentro del binario: solo puede fallar en las pruebas
	}
	out := make(map[string][5][]string, len(crudo))
	for id, listas := range crudo {
		var x [5][]string
		for i, l := range listas {
			x[i] = strings.Split(l, "|")
		}
		out[id] = x
	}
	return out
})

// nombreDeFecha es el elemento i de una de las listas de nombresDeFecha.
func nombreDeFecha(idioma string, lista, i int) string {
	x, ok := nombresDeFecha()[idioma]
	if !ok {
		x = nombresDeFecha()["en"]
	}
	if i < 0 || i >= len(x[lista]) {
		return ""
	}
	return x[lista][i]
}

// esMinuto: ¿es la «m» de la posición i un minuto? Lo es detrás de una hora o delante de unos
// segundos.
func esMinuto(f []ficha, i int) bool {
	unidad := func(x ficha) bool { return (x.t == fFecha && x.c != 'a') || x.t == fTotal }
	for j := i - 1; j >= 0; j-- {
		if unidad(f[j]) {
			if f[j].c == 'h' {
				return true
			}
			break
		}
	}
	for _, x := range f[i+1:] {
		if unidad(x) {
			return x.c == 's'
		}
	}
	return false
}

// instante es un número de serie partido en lo que escribe una fecha.
type instante struct {
	y, m, d, dow int
	seg          int // del día
	total        float64
	decimas      int // en las unidades de `cifras`
	cifras       int
	doce, conDia bool
	idioma       string
	decimal      string
}

func formatFecha(sec seccion, serial float64, r Region) string {
	f := sec.fichas
	conTotal := slices.ContainsFunc(f, func(x ficha) bool { return x.t == fTotal })
	if enRango := serial >= 0 && math.Floor(serial) <= maxSerial; !conTotal && !enRango {
		return numeroGeneral(serial, r)
	}
	t := instante{idioma: r.Idioma, decimal: r.Decimal}
	if sec.idioma != "" {
		t.idioma = sec.idioma
	}
	for _, x := range f {
		switch {
		case x.t == fDecimas:
			t.cifras = max(t.cifras, x.n)
		case x.t == fFecha && x.c == 'a':
			t.doce = true
		case x.t == fFecha && x.c == 'd' && x.n <= 2:
			t.conDia = true
		}
	}
	// En la unidad más pequeña que se ve por debajo del segundo, redondeada: el ruido binario
	// de 10:30 no puede dar 10:29:59.
	u := math.Pow(10, float64(t.cifras))
	dia := math.Floor(math.Abs(serial))
	parte := jsRound((math.Abs(serial) - dia) * secsPorDia * u)
	if parte >= secsPorDia*u {
		parte = 0
		dia++
	}
	t.seg = int(math.Floor(parte / u))
	t.decimas = int(math.Mod(parte, u))
	t.total = dia*secsPorDia + float64(t.seg)
	if fecha := ymdFromSerial(dia); !math.IsNaN(fecha.y) {
		t.y, t.m, t.d, t.dow = int(fecha.y), int(fecha.m), int(fecha.d), int(dowSun(dia))
	}
	var out strings.Builder
	if serial < 0 {
		out.WriteByte('-')
	}
	for i, x := range f {
		out.WriteString(t.ficha(f, i, x))
	}
	return out.String()
}

func dosCifras(v, n int) string {
	if n >= 2 {
		return padStart(strconv.Itoa(v), 2)
	}
	return strconv.Itoa(v)
}

func (t instante) ficha(f []ficha, i int, x ficha) string {
	switch x.t {
	case fLit:
		return x.s
	case fDig:
		return string(x.c)
	case fPunto:
		return "."
	case fComa:
		return ","
	case fBarra:
		return "/"
	case fPct:
		return "%"
	case fDecimas:
		return t.decimal + padStart(strconv.Itoa(t.decimas), t.cifras)[:x.n]
	case fTotal:
		v := t.total
		switch x.c {
		case 'h':
			v /= 3600
		case 'm':
			v /= 60
		}
		return padStart(jsNumero(math.Floor(v)), x.n)
	case fFecha:
		if x.c == 'm' && x.n <= 2 && esMinuto(f, i) {
			return dosCifras(t.seg/60%60, x.n)
		}
		return t.letra(x)
	default:
		return ""
	}
}

// letra es lo que se escribe por una letra de fecha.
func (t instante) letra(x ficha) string {
	h := t.seg / 3600
	switch x.c {
	case 'y':
		if x.n <= 2 {
			return dosCifras(t.y%100, 2)
		}
		return padStart(strconv.Itoa(t.y), 4)
	case 'm':
		return t.mes(x.n)
	case 'd':
		switch {
		case x.n <= 2:
			return dosCifras(t.d, x.n)
		case x.n == 3:
			return nombreDeFecha(t.idioma, 4, t.dow)
		}
		return nombreDeFecha(t.idioma, 3, t.dow)
	case 'h':
		if t.doce {
			h = (h+11)%12 + 1
		}
		return dosCifras(h, x.n)
	case 's':
		return dosCifras(t.seg%60, x.n)
	}
	marca := "am"
	if h >= 12 {
		marca = "pm"
	}
	if x.n == 3 {
		marca = marca[:1]
	}
	if x.s[0] < 'a' {
		return strings.ToUpper(marca)
	}
	return marca
}

func (t instante) mes(n int) string {
	switch {
	case n <= 2:
		return dosCifras(t.m, n)
	case n == 3:
		return nombreDeFecha(t.idioma, 2, t.m-1)
	case n == 5:
		inicial, _ := utf8.DecodeRuneInString(nombreDeFecha(t.idioma, 0, t.m-1))
		return jsUpper(string(inicial))
	case t.conDia:
		return nombreDeFecha(t.idioma, 1, t.m-1)
	}
	return nombreDeFecha(t.idioma, 0, t.m-1)
}

/* ---------- Entrada ---------- */

// numeroGeneral es un número en formato General, con el decimal de la región.
func numeroGeneral(n float64, r Region) string {
	return strings.Replace(FormatNumber(n), ".", r.Decimal, 1)
}

// elegirSeccion es la sección que le toca a n, y si hay que escribir el signo. nil si ninguna.
func elegirSeccion(secs []seccion, n float64) (*seccion, bool) {
	if slices.ContainsFunc(secs, func(s seccion) bool { return s.condicion != nil }) {
		i := slices.IndexFunc(secs, func(s seccion) bool { return s.condicion != nil && s.condicion(n) })
		if i < 0 {
			i = slices.IndexFunc(secs, func(s seccion) bool { return s.condicion == nil })
		}
		if i < 0 {
			return nil, false
		}
		return &secs[i], n < 0
	}
	switch {
	case n < 0 && len(secs) > 1:
		return &secs[1], false
	case n == 0 && len(secs) > 2:
		return &secs[2], false
	}
	return &secs[0], n < 0
}

// quedaEnCero: ¿se queda en cero al redondearlo a lo que enseña la sección?
func quedaEnCero(sec *seccion, m float64, r Region) bool {
	if sec.clase != sNumero || (m >= 1 && !slices.ContainsFunc(sec.fichas, func(f ficha) bool { return f.t == fComa })) {
		return false
	}
	sin := slices.DeleteFunc(slices.Clone(sec.fichas), func(f ficha) bool { return f.t == fLit })
	return slices.ContainsFunc(sin, esFichaDig) && !reUnoANueve.MatchString(formatNumero(sin, m, r))
}

// ConMascara aplica una máscara a un número. El color es el de la sección (`[Red]`), o "".
func ConMascara(mascara string, n float64, r Region) (texto, color string) {
	if !esFinito(n) {
		return FormatNumber(n), ""
	}
	secs := seccionesDe(mascara)
	// La de texto no es para números: la cuarta, o la última si lleva la «@».
	if ultima := secs[len(secs)-1]; ultima.clase == sTexto || len(secs) > 3 {
		secs = secs[:len(secs)-1]
	}
	if len(secs) == 0 {
		return numeroGeneral(n, r), ""
	}
	sec, signo := elegirSeccion(secs, n)
	if sec == nil {
		return numeroGeneral(n, r), ""
	}
	m := math.Abs(n)
	switch sec.clase {
	case sVacia:
		return literales(sec.fichas), sec.color
	case sFecha:
		return formatFecha(*sec, n, r), sec.color
	case sGeneral:
		texto = componerGeneral(sec.fichas, fGeneral, numeroGeneral(m, r))
	default:
		texto = formatNumero(sec.fichas, m, r)
	}
	// «[<0]-0» ya escribe el suyo, y un cero redondeado no lo lleva: -0,4 sin decimales es 0.
	if signo && !strings.HasPrefix(strings.TrimLeftFunc(texto, jsEspacio), "-") && !quedaEnCero(sec, m, r) {
		texto = "-" + texto
	}
	return texto, sec.color
}

// componerGeneral son los literales con `s` donde esté la ficha de la clase t.
func componerGeneral(f []ficha, t claseFicha, s string) string {
	var b strings.Builder
	for _, x := range f {
		switch x.t {
		case fLit:
			b.WriteString(x.s)
		case t:
			b.WriteString(s)
		default:
		}
	}
	return b.String()
}

// TextoConMascara aplica una máscara a un texto: la sección de la «@», o el texto tal cual si
// no la hay.
func TextoConMascara(mascara, s string) (texto, color string) {
	secs := seccionesDe(mascara)
	sec := secs[len(secs)-1]
	if len(secs) > 3 {
		sec = secs[3]
	} else if sec.clase != sTexto {
		return s, ""
	}
	return componerGeneral(sec.fichas, fTexto, s), sec.color
}

// ClaseDeMascara es `claseDeMascara`: «fecha» si la máscara enseña el número como una fecha o una
// hora, «porcentaje» si como un porcentaje, o "".
func ClaseDeMascara(mascara string) string {
	secs := seccionesDe(mascara)
	switch {
	case len(secs) == 0:
		return ""
	case secs[0].clase == sFecha:
		return "fecha"
	case slices.ContainsFunc(secs[0].fichas, func(f ficha) bool { return f.t == fPct }):
		return "porcentaje"
	}
	return ""
}

// EnsenaElDia dice si la máscara enseña el día, el mes o el año, y no solo la hora.
func EnsenaElDia(mascara string) bool {
	secs := seccionesDe(mascara)
	if len(secs) == 0 || secs[0].clase != sFecha {
		return false
	}
	tipo, _ := fechaODF(secs[0].fichas)
	return tipo == "date"
}
