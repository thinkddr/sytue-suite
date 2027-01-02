// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Los números y las fechas que hay en los textos de un PDF. Un «1.234» no dice por sí solo si es
// mil doscientos o uno con algo: lo dicen los demás de su columna, el resto del documento y, si
// nadie lo aclara, su idioma. Ante la duda se queda en texto: un texto se ve y se corrige, y un
// número equivocado se suma sin que nadie lo note.

// dato es el valor de una celda y el formato con el que se lee como en el PDF. Sin valor es un
// texto; el formato «@» es entonces el de uno que parece un número, para que siga siendo texto al
// editarlo.
type dato struct{ valor, formato string }

const formatoTexto = "@"

// maxCifras son las que guarda un número de una hoja de cálculo sin perder ninguna.
const maxCifras = 15

// cifra es un texto que solo es un número, sin haber decidido cuál de sus separadores es el
// decimal.
type cifra struct {
	antes, cuerpo, despues string
	negativo, mas          bool
	parentesis, porciento  bool
	moneda                 bool
}

var (
	reCifra  = expresion.Perezosa(`^(\D*)(\d(?:[\d.,' ]*\d)?)(\D*)$`)
	reMoneda = expresion.Perezosa(`(?i)^(?:[a-z]{0,2}\p{Sc}|euros?|eur|usd|gbp|chf|sek|nok|dkk|pln|czk|huf|ron|bgn|isk|jpy|kr\.?|zł|kč|ft|lei|лв\.?)$`)

	aCifra = strings.NewReplacer("\u00a0", " ", "\u202f", " ", "\u2009", " ", "\u2007", " ", "−", "-", "–", "-", "’", "'")
)

const signosDeCifra = "+-()%"

// leerCifra dice si un texto solo es un número, con su signo y su moneda.
func leerCifra(s string) (cifra, bool) {
	m := reCifra.FindStringSubmatch(strings.TrimSpace(aCifra.Replace(s)))
	if m == nil {
		return cifra{}, false
	}
	c := cifra{antes: m[1], cuerpo: m[2], despues: m[3]}
	signos := quedarse(c.antes, signosDeCifra) + "#" + quedarse(c.despues, signosDeCifra)
	c.porciento = strings.Count(signos, "%") == 1
	if c.porciento {
		signos = strings.Replace(signos, "%", "", 1)
	}
	switch signos {
	case "#":
	case "+#":
		c.mas = true
	case "-#":
		c.negativo = true
	case "#-": // «12,50-», como en contabilidad; «2-» es un apartado
		if !c.separada() {
			return c, false
		}
		c.negativo = true
	case "(#)":
		c.negativo, c.parentesis = true, true
	default:
		return c, false
	}
	a, b := strings.TrimSpace(quitar(c.antes, signosDeCifra)), strings.TrimSpace(quitar(c.despues, signosDeCifra))
	c.moneda = a+b != ""
	if c.moneda && (a != "" && b != "" || c.porciento || !reMoneda.MatchString(a+b)) {
		return c, false
	}
	return c, true
}

func quedarse(s, de string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(de, r) {
			return r
		}
		return -1
	}, s)
}

func quitar(s, de string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(de, r) {
			return -1
		}
		return r
	}, s)
}

func soloCifras(s string) bool { return s != "" && strings.Trim(s, "0123456789") == "" }

// con lo lee con ese separador decimal, si puede ser el suyo. Los demás son de millares, y van
// siempre de tres en tres.
func (c cifra) con(decimal string) (entero, fraccion string, agrupada, ok bool) {
	entero = c.cuerpo
	if decimal != "" {
		var hay bool
		if entero, fraccion, hay = strings.Cut(c.cuerpo, decimal); hay && !soloCifras(fraccion) {
			return "", "", false, false
		}
	} else if c.separada() {
		return "", "", false, false
	}
	if i := strings.IndexAny(entero, "., '"); i >= 0 {
		grupos := strings.Split(entero, entero[i:i+1])
		if i > 3 || slices.ContainsFunc(grupos[1:], func(g string) bool { return len(g) != 3 || !soloCifras(g) }) {
			return "", "", false, false
		}
		entero, agrupada = strings.Join(grupos, ""), true
	}
	if len(entero) > 1 && entero[0] == '0' || len(entero)+len(fraccion) > maxCifras {
		return "", "", false, false
	}
	return entero, fraccion, agrupada, true
}

// separada: lleva un punto o una coma.
func (c cifra) separada() bool { return strings.ContainsAny(c.cuerpo, ".,") }

// decimalSuyo es el único separador decimal con el que se puede leer; vacío, si valen los dos o no
// lleva ninguno.
func (c cifra) decimalSuyo() string {
	if !c.separada() {
		return ""
	}
	_, _, _, coma := c.con(",")
	_, _, _, punto := c.con(".")
	switch {
	case coma && !punto:
		return ","
	case punto && !coma:
		return "."
	}
	return ""
}

// dato es su valor y su formato. agrupa: en su columna los hay con separador de millares.
func (c cifra) dato(decimal string, agrupa bool) (dato, bool) {
	entero, fraccion, agrupada, ok := c.con(decimal)
	if !ok {
		return dato{}, false
	}
	s := entero + "." + fraccion
	if c.porciento {
		s += "e-2"
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return dato{}, false
	}
	if c.negativo && v != 0 {
		v = -v
	}
	num := "0"
	if agrupada || agrupa && len(entero) <= 3 {
		num = "#,##0"
	}
	if fraccion != "" {
		num += "." + strings.Repeat("0", len(fraccion))
	}
	formato := literal(strings.TrimLeft(quitar(c.antes, "+-()"), " ")) + num + literal(strings.TrimRight(quitar(c.despues, "+-()"), " "))
	tal := literal(c.antes) + num + literal(c.despues)
	switch {
	case c.mas:
		formato = tal + ";-" + formato
	case c.negativo && !strings.HasPrefix(c.antes, "-"):
		// El signo que pone por su cuenta la hoja de cálculo va delante de todo.
		formato += ";" + tal
	}
	return dato{valor: strconv.FormatFloat(v, 'f', -1, 64), formato: formato}, true
}

// literal es un texto fijo dentro de un formato. El tanto por ciento va fuera de las comillas: es
// lo que hace que 0,12 se lea «12 %».
func literal(s string) string {
	if s == "" {
		return ""
	}
	return strings.ReplaceAll(`"`+strings.ReplaceAll(s, "%", `"%"`)+`"`, `""`, "")
}

// fecha es un texto que solo es una, con el año de cuatro cifras: con dos no se sabe de qué lado
// está.
type fecha struct {
	campos [3]string // como se leen
	sep    string
	iso    bool // el año va delante
}

var reFecha = expresion.Perezosa(`^(?:(\d{4})([-/.])(\d{1,2})([-/.])(\d{1,2})|(\d{1,2})([-/.])(\d{1,2})([-/.])(\d{4}))$`)

func leerFecha(s string) (fecha, bool) {
	m := reFecha.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return fecha{}, false
	}
	switch {
	case m[2] != m[4] || m[7] != m[9]:
		return fecha{}, false
	case m[1] != "":
		return fecha{campos: [3]string{m[1], m[3], m[5]}, sep: m[2], iso: true}, true
	}
	return fecha{campos: [3]string{m[6], m[8], m[10]}, sep: m[7]}, true
}

// Los órdenes de una fecha con el año detrás.
const (
	diaMes = "dm"
	mesDia = "md"
)

// orden es el único que puede ser el suyo, o vacío si valen los dos. Con puntos, el día va delante en
// todas partes.
func (f fecha) orden() string {
	a, _ := strconv.Atoi(f.campos[0])
	b, _ := strconv.Atoi(f.campos[1])
	switch {
	case f.iso:
		return ""
	case f.sep == "." || a > 12:
		return diaMes
	case b > 12:
		return mesDia
	}
	return ""
}

// primerDia es el 1 de marzo de 1900, el 61 de Excel: antes cuenta un 29 de febrero que no existió.
var primerDia = time.Date(1900, 3, 1, 0, 0, 0, 0, time.UTC)

func (f fecha) dato(orden string) (dato, bool) {
	letras := orden + "y"
	switch {
	case f.iso:
		letras = "ymd"
	case orden == "" && f.campos[0] == f.campos[1]: // «07/07/2026» es el mismo día
		letras = diaMes + "y"
	case orden == "":
		return dato{}, false
	}
	var n [3]int // año, mes y día
	formato := make([]string, 3)
	for i, c := range f.campos {
		n[strings.IndexByte("ymd", letras[i])], _ = strconv.Atoi(c)
		formato[i] = strings.Repeat(letras[i:i+1], len(c))
	}
	t := time.Date(n[0], time.Month(n[1]), n[2], 0, 0, 0, 0, time.UTC)
	if int(t.Month()) != n[1] || t.Before(primerDia) { // un 31 de febrero cae en marzo
		return dato{}, false
	}
	return dato{
		valor:   strconv.Itoa(int(t.Sub(primerDia).Hours()/24) + 61),
		formato: strings.Join(formato, `\`+f.sep),
	}, true
}

// lectorDeCifras es lo que el documento entero dice de cómo escribe los números y las fechas:
// cuántos solo se pueden leer de cada manera.
type lectorDeCifras struct {
	idioma   string
	decimal  map[string]int
	orden    map[string]int
	espacios bool // separa los millares con espacios
}

var (
	// Los que dentro de una frase no dejan duda.
	reConComa  = expresion.Perezosa(`\d\.\d{3},\d|\d,\d{2}\s?\p{Sc}|\p{Sc}\s?\d+,\d{2}(?:\D|$)`)
	reConPunto = expresion.Perezosa(`\d,\d{3}\.\d|\d\.\d{2}\s?\p{Sc}|\p{Sc}\s?\d+\.\d{2}(?:\D|$)`)
	reUnaFecha = expresion.Perezosa(`\b\d{1,2}[-/]\d{1,2}[-/]\d{4}\b`)
	// Los idiomas que escriben el decimal con punto (CLDR). i18n lo sabe de los de la suite, pero
	// arrastra x/text al motor del navegador.
	idiomaConPunto = expresion.Perezosa(`(?i)^(?:en|ga|mt|cy|gd|he|hi|bn|ja|ko|zh|th|(?:de|it|fr)-(?:ch|li)|es-(?:419|mx|us|pr|gt|hn|ni|sv|do|pa|pe))(?:-|$)`)
	idiomaIngles   = expresion.Perezosa(`(?i)^en(?:-|$)`)
)

func lectorDe(d Documento) *lectorDeCifras {
	l := &lectorDeCifras{idioma: d.Idioma, decimal: map[string]int{}, orden: map[string]int{}}
	for _, h := range d.Hojas {
		for _, p := range h.Piezas {
			l.contar(p)
		}
	}
	return l
}

func (l *lectorDeCifras) contar(p Pieza) {
	for _, f := range p.Filas {
		for _, c := range f.Celdas {
			for _, q := range c.Piezas {
				l.contar(q)
			}
		}
	}
	t := p.Texto()
	for _, m := range reUnaFecha.FindAllString(t, -1) {
		if f, ok := leerFecha(m); ok {
			l.orden[f.orden()]++
		}
	}
	if c, ok := leerCifra(t); ok {
		l.decimal[c.decimalSuyo()]++
		l.espacios = l.espacios || c.agrupaConEspacios()
		return
	}
	l.decimal[","] += len(reConComa.FindAllString(t, -1))
	l.decimal["."] += len(reConPunto.FindAllString(t, -1))
}

// decimalDe es el separador decimal de una columna: el de los suyos que no dejan duda; si no los
// hay, el del resto del documento, y si no, el de su idioma. Vacío si no se sabe.
func (l *lectorDeCifras) decimalDe(cs []cifra) string {
	suyos, usados := map[string]int{}, ""
	for _, c := range cs {
		suyos[c.decimalSuyo()]++
		usados += quedarse(c.cuerpo, ".,")
	}
	coma, punto := suyos[","], suyos["."]
	resto := (l.decimal[","] - coma) - (l.decimal["."] - punto)
	documento := ""
	switch {
	case resto > 0 || resto == 0 && l.idioma != "" && !idiomaConPunto.MatchString(l.idioma):
		documento = ","
	case resto < 0 || l.idioma != "":
		documento = "."
	}
	switch {
	case coma > punto:
		return ","
	case punto > coma && documento == "," && sonApartados(cs):
		return ""
	case punto > coma:
		return "."
	case documento != "":
		return documento
	case !strings.Contains(usados, ","):
		return "," // «1.234», y nada que diga otra cosa: el punto es el de los millares
	case !strings.Contains(usados, "."):
		return "."
	}
	return ""
}

// sonApartados: en un documento que escribe los decimales con coma, «1.1», «1.2» y «1.10» son
// apartados o versiones, no números.
func sonApartados(cs []cifra) bool {
	largo := 0
	for _, c := range cs {
		_, fraccion, ok := strings.Cut(c.cuerpo, ".")
		switch {
		case !ok:
			continue
		case c.moneda || c.porciento || strings.Contains(c.cuerpo, ","):
			return false
		case len(fraccion) < 2 || largo != 0 && len(fraccion) != largo:
			return true
		}
		largo = len(fraccion)
	}
	return false
}

// identifican son las palabras que dicen que las cifras de al lado o de debajo son un código, no
// una cantidad.
var identifican = func() map[string]bool {
	m := map[string]bool{}
	for _, p := range strings.Fields(`cp plz zip postal postcode postleitzahl postnummer postinumero postikood psč pošta poštna
		pocztowy irányítószám poștal ταχυδρομικός пощенски iban bic swift ean isbn issn nif cif nie dni vat
		tel tél tlf tfno tfn tfnos fax gsm phone telephone téléphone teléfono teléfonos telefono telefon telefoon telefone
		telefón telefonas telefoni tālrunis puhelin móvil movil mobile mobil telemóvel τηλέφωνο τηλ телефон`) {
		m[p] = true
	}
	return m
}()

func esDeCodigos(etiqueta string) bool {
	palabras := strings.FieldsFunc(strings.ToLower(strings.ReplaceAll(etiqueta, ".", "")), func(r rune) bool { return !unicode.IsLetter(r) })
	return slices.ContainsFunc(palabras, func(p string) bool { return identifican[p] })
}

// reTelefono es «912 345 678»: también se lee como un número de tres grupos, y casi nunca lo es.
var reTelefono = expresion.Perezosa(`^\d{3} \d{3} \d{3}$`)

// codigos dice cuáles de las cifras de una columna no son una cantidad. etiquetas es lo que dice,
// para cada una, la cabecera de su columna y la celda de su izquierda. espacios: en el documento los
// hay entre los millares.
func codigos(cs []cifra, etiquetas []string, espacios bool) []bool {
	// «(1)», «(2)»: llamadas, no números negativos.
	notas := !slices.ContainsFunc(cs, func(c cifra) bool { return !c.parentesis || !c.pelada() })
	telefonos := !slices.ContainsFunc(cs, func(c cifra) bool { return strings.Contains(c.cuerpo, " ") && !reTelefono.MatchString(c.cuerpo) })
	espacios = espacios || slices.ContainsFunc(cs, cifra.agrupaConEspacios)
	seguidas := sonCodigos(cs)
	out := make([]bool, len(cs))
	for i, c := range cs {
		switch {
		case notas, seguidas && c.pelada():
			out[i] = true
		case c.entera():
			out[i] = len(c.cuerpo) >= 4 && esDeCodigos(etiquetas[i]) ||
				c.mas && len(c.cuerpo) >= 7 || // «+34912345678»
				telefonos && reTelefono.MatchString(c.cuerpo) ||
				!espacios && strings.Contains(c.cuerpo, " ") // «130 160»: dos números
		}
	}
	return out
}

// agrupaConEspacios: solo puede ser un número con espacios entre los millares, y no dos seguidos.
func (c cifra) agrupaConEspacios() bool {
	i := strings.Index(c.cuerpo, " ")
	_, _, agrupada, _ := c.con(c.decimalSuyo())
	return agrupada && i > 0 && (i < 3 || !c.entera())
}

// sonCodigos: las que son solo cifras tienen todas las mismas, y alguna empieza por cero o son
// demasiadas para ir sin separar los millares.
func sonCodigos(cs []cifra) bool {
	largo, ceros := 0, false
	for _, c := range cs {
		if !c.pelada() {
			continue
		}
		if largo != 0 && len(c.cuerpo) != largo {
			return false
		}
		largo = len(c.cuerpo)
		ceros = ceros || largo > 1 && c.cuerpo[0] == '0'
	}
	return ceros || largo >= 9
}

// entera: no lleva nada que diga que es una cantidad.
func (c cifra) entera() bool { return !c.separada() && !c.moneda && !c.porciento }

// pelada: son solo cifras seguidas, sin moneda ni nada que diga que son una cantidad.
func (c cifra) pelada() bool { return soloCifras(c.cuerpo) && c.entera() }

// columna lee los textos de una: cada uno, con su etiqueta.
func (l *lectorDeCifras) columna(textos, etiquetas []string) []dato {
	out := make([]dato, len(textos))
	var cs []cifra
	var suyas []string
	var de []int
	orden := l.ordenDe(textos)
	for i, t := range textos {
		t = strings.TrimSpace(t)
		if f, ok := leerFecha(t); ok {
			propio := f.orden()
			if propio == "" {
				propio = orden
			}
			if out[i], ok = f.dato(propio); ok {
				continue
			}
		}
		if c, ok := leerCifra(t); ok {
			cs, suyas, de = append(cs, c), append(suyas, etiquetas[i]), append(de, i)
			continue
		}
		if t != "" && len(t) <= 64 && strings.IndexAny(t, "=+-@(0123456789") == 0 {
			out[i].formato = formatoTexto
		}
	}
	decimal := l.decimalDe(cs)
	esCodigo := codigos(cs, suyas, l.espacios)
	agrupa := false
	for k, c := range cs {
		_, _, agrupada, _ := c.con(decimal)
		agrupa = agrupa || agrupada && !esCodigo[k]
	}
	for k, c := range cs {
		d, ok := c.dato(decimal, agrupa)
		if esCodigo[k] || !ok {
			d = dato{formato: formatoTexto}
		}
		out[de[k]] = d
	}
	return out
}

// ordenDe es el de las fechas de una columna que valen de las dos maneras: el de las suyas que no
// dejan duda, el de las del documento o el de su idioma. En inglés depende del país.
func (l *lectorDeCifras) ordenDe(textos []string) string {
	suyos := map[string]int{}
	for _, t := range textos {
		if f, ok := leerFecha(t); ok {
			suyos[f.orden()]++
		}
	}
	for _, v := range []map[string]int{suyos, l.orden} {
		switch dia, mes := v[diaMes] > 0, v[mesDia] > 0; {
		case dia && mes:
			return ""
		case dia:
			return diaMes
		case mes:
			return mesDia
		}
	}
	if l.idioma != "" && !idiomaIngles.MatchString(l.idioma) {
		return diaMes
	}
	return ""
}

// suelta lee un texto que no está en ninguna tabla. Uno de solo cifras puede ser cualquier cosa: el
// número de la página, un teléfono, un año.
func (l *lectorDeCifras) suelta(t string) dato {
	if c, ok := leerCifra(t); ok && c.entera() {
		return dato{formato: formatoTexto}
	}
	return l.columna([]string{t}, []string{""})[0]
}
