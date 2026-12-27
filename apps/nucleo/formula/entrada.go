// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package formula

import (
	_ "embed"
	"encoding/json"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Lo que se teclea en una celda y lo que se enseña al editarla, en el idioma de quien está
// delante. Gemelo de packages/formula/src/entrada.ts, que cuenta el porqué: contestan lo mismo
// a testdata/entradas.json, que escribe packages/formula/scripts/entradas.ts.

// RegionHoja es una región con lo que hace falta para leer lo que se teclea.
type RegionHoja struct {
	Region
	// Fecha es la máscara de una fecha corta; Euros, la de un importe sin decimales, y
	// Porcentaje, lo que va entre el número y el «%».
	Fecha, Euros, Porcentaje string
	// Separador va entre los argumentos de una función; Columnas, entre las columnas de una
	// matriz constante.
	Separador, Columnas byte
	// Funciones es el nombre en inglés de cada función → el de aquí; falta lo que se llama igual.
	Funciones map[string]string
	inversa   map[string]string
}

const duro = "\u00a0"

// regiones: por idioma, decimal, miles y fecha corta.
var regiones = map[string][3]string{
	"bg": {",", duro, "d.mm.yyyy"},
	"cs": {",", duro, "d. m. yyyy"},
	"da": {",", ".", "d.m.yyyy"},
	"de": {",", ".", "d.m.yyyy"},
	"el": {",", ".", "d/m/yyyy"},
	"en": {".", ",", "dd/mm/yyyy"},
	"es": {",", ".", "d/m/yyyy"},
	"et": {",", duro, "d.m.yyyy"},
	"fi": {",", duro, "d.m.yyyy"},
	"fr": {",", duro, "dd/mm/yyyy"},
	"ga": {".", ",", "dd/mm/yyyy"},
	"hr": {",", ".", "dd. mm. yyyy."},
	"hu": {",", duro, "yyyy. mm. dd."},
	"is": {",", ".", "d.m.yyyy"},
	"it": {",", ".", "dd/mm/yyyy"},
	"lt": {",", duro, "yyyy-mm-dd"},
	"lv": {",", duro, "d.mm.yyyy."},
	"mt": {".", ",", "dd/mm/yyyy"},
	"nb": {",", duro, "d.m.yyyy"},
	"nl": {",", ".", "d-m-yyyy"},
	"pl": {",", duro, "d.mm.yyyy"},
	"pt": {",", duro, "dd/mm/yyyy"},
	"ro": {",", ".", "dd.mm.yyyy"},
	"sk": {",", duro, "d. m. yyyy"},
	"sl": {",", ".", "d. m. yyyy"},
	"sv": {",", duro, "yyyy-mm-dd"},
}

var pctPegado = strings.Fields("bg el en et ga hu is it lv mt nl pl pt")

var euros = map[string]string{
	"en": "€#,##0", "ga": "€#,##0", "mt": "€#,##0", "nl": "€" + duro + "#,##0;€" + duro + "-#,##0",
}

//go:embed nombres_de_funcion.json
var nombresDeFuncionJSON []byte

// nombresDeFuncion es, por idioma, el nombre en inglés de cada función → el de aquí. Los que no
// están usan los ingleses, como en las hojas de cálculo que conocen.
var nombresDeFuncion = sync.OnceValue(func() map[string]map[string]string {
	var listas map[string]string
	if err := json.Unmarshal(nombresDeFuncionJSON, &listas); err != nil {
		panic(err) // está dentro del binario: solo puede fallar en las pruebas
	}
	out := make(map[string]map[string]string, len(listas))
	for id, l := range listas {
		p := strings.Fields(l)
		m := make(map[string]string, len(p)/2)
		for i := 0; i+1 < len(p); i += 2 {
			m[p[i]] = p[i+1]
		}
		out[id] = m
	}
	return out
})

var (
	regionesHechas   = map[string]*RegionHoja{}
	regionesHechasMu sync.Mutex
)

// RegionDe es la región de un idioma de la interfaz («es», «pt-PT»); la del inglés, si no se
// conoce.
func RegionDe(idioma string) *RegionHoja {
	id, _, _ := strings.Cut(strings.ToLower(strings.ReplaceAll(idioma, "_", "-")), "-")
	x, ok := regiones[id]
	if !ok {
		id, x = "en", regiones["en"]
	}
	regionesHechasMu.Lock()
	defer regionesHechasMu.Unlock()
	if r := regionesHechas[id]; r != nil {
		return r
	}
	r := &RegionHoja{
		Region: Region{Decimal: x[0], Miles: x[1], Idioma: id},
		Fecha:  x[2], Euros: euros[id], Separador: ',', Columnas: ',',
		Funciones: nombresDeFuncion()[id],
	}
	if r.Euros == "" {
		r.Euros = "#,##0" + duro + "€"
	}
	if !slices.Contains(pctPegado, id) {
		r.Porcentaje = duro
	}
	if r.Decimal == "," {
		r.Separador, r.Columnas = ';', '\\'
	}
	r.inversa = make(map[string]string, len(r.Funciones))
	for en, aqui := range r.Funciones {
		r.inversa[aqui] = en
	}
	regionesHechas[id] = r
	return r
}

// NombreIngles es el de una función en inglés, en mayúsculas: SUMA es SUM.
func (r *RegionHoja) NombreIngles(n string) string {
	up := jsUpper(n)
	if en := r.inversa[up]; en != "" {
		return en
	}
	return up
}

// NombreLocal es el de aquí de una función: SUM es SUMA.
func (r *RegionHoja) NombreLocal(n string) string {
	if aqui := r.Funciones[jsUpper(n)]; aqui != "" {
		return aqui
	}
	return n
}

// FormatoDeEntrada es el formato que pide lo tecleado, como el de una celda.
type FormatoDeEntrada struct {
	ID        string
	Decimales *int
	Mascara   string
}

func (f *FormatoDeEntrada) porcentaje() bool {
	return f.ID == "percent" || f.ID == "custom" && ClaseDeMascara(f.Mascara) == "porcentaje"
}

// Entrada es lo que se guarda en la celda y, si lo tecleado lo decía, con qué formato.
type Entrada struct {
	Raw     string
	Formato *FormatoDeEntrada
}

/* ---------- Números ---------- */

var (
	espaciosDuros  = strings.NewReplacer("\u00a0", " ", "\u202f", " ", "\u2009", " ")
	reCifras       = expresion.Perezosa(`^[-+]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][-+]?\d+)?$`)
	reConMiles     = expresion.Perezosa(`^([-+]?)([\d., ]*\d[.,]?)((?:[eE][-+]?\d+)?)$`)
	reGrupo1       = expresion.Perezosa(`^[1-9]\d{0,2}$`)
	reGrupo3       = expresion.Perezosa(`^\d{3}$`)
	reSoloCifras   = expresion.Perezosa(`^\d*$`)
	reCodigo       = expresion.Perezosa(`^(?:0\d+|\+\d{7,})$`)
	reLargo        = expresion.Perezosa(`^\d{16,}$`)
	reMonedaAntes  = expresion.Perezosa(`^([-+]?)` + jsS + `*([€$£])` + jsS + `*(.*)$`)
	reMonedaDetr   = expresion.Perezosa(`^([-+]?)(.*?)` + jsS + `*([€$£])$`)
	reExpFinal     = expresion.Perezosa(`^(.*?)(?:[eE]([-+]?\d+))?$`)
	reFraccionEscr = expresion.Perezosa(`^([-+]?)(\d+) (\d+)/(\d+)$`)
)

// cifrasLimpias son las cifras de un número de la región con el punto decimal y sin miles.
func cifrasLimpias(s string, r *RegionHoja) (limpias string, miles, ok bool) {
	m := reConMiles.FindStringSubmatch(s)
	if m == nil {
		return "", false, false
	}
	signo, cuerpo, exp := m[1], m[2], m[3]
	espacio, otro := r.Miles, ","
	if espacio == duro {
		espacio = " "
	}
	if r.Decimal == "," {
		otro = "."
	}
	// Los miles, de tres en tres; el decimal, uno y detrás.
	for _, x := range [2][2]string{
		{espacio, r.Decimal},
		{r.Decimal, otro}, // «1,234.5» en español: solo se puede leer de una forma
	} {
		mil, dec := x[0], x[1]
		partes := strings.Split(cuerpo, dec)
		if len(partes) > 2 || (mil == r.Decimal && len(partes) == 1) {
			continue
		}
		frac := ""
		if len(partes) == 2 {
			frac = partes[1]
		}
		grupos := strings.Split(partes[0], mil)
		if len(grupos) < 2 || !reGrupo1.MatchString(grupos[0]) || !reSoloCifras.MatchString(frac) ||
			slices.ContainsFunc(grupos[1:], func(g string) bool { return !reGrupo3.MatchString(g) }) {
			continue
		}
		n := strings.Join(grupos, "")
		if frac != "" {
			n += "." + frac
		}
		return signo + n + exp, true, true
	}
	plano := signo + strings.Replace(cuerpo, r.Decimal, ".", 1) + exp
	return plano, false, reCifras.MatchString(plano)
}

// esCodigo es un número que perdería cifras al guardarlo como tal, o que no lo es: un código
// postal («08001»), una cuenta o una tarjeta (más de 15 cifras) o un teléfono
// («+34600111222»).
func esCodigo(s string) bool {
	if reCodigo.MatchString(s) {
		return true
	}
	if !reLargo.MatchString(s) {
		return false
	}
	n, _ := new(big.Int).SetString(s, 10)
	f, _ := new(big.Float).SetFloat64(jsNumberDe(s)).Int(nil)
	return n.Cmp(f) != 0
}

// entreCien son las cifras de n entre cien, sin pasar por el binario: 7 es 0.07.
func entreCien(n string) string {
	x := reExpFinal.FindStringSubmatch(n)
	e, _ := strconv.Atoi(x[2])
	return jsNumero(jsNumberDe(x[1] + "e" + strconv.Itoa(e-2)))
}

// decimalesEnsenados son los que se enseñan: ninguno o, como en Excel, dos; más, si se han
// escrito más.
func decimalesEnsenados(s string) int {
	_, frac, _ := strings.Cut(s, ".")
	n := 0
	for n < len(frac) && frac[n] >= '0' && frac[n] <= '9' {
		n++
	}
	if n == 0 {
		return 0
	}
	return max(2, n)
}

// numeroVestido es lo tecleado sin lo que lleva alrededor: los paréntesis de un negativo, el
// tanto por ciento o la moneda. false si no puede llevar todo eso a la vez.
func numeroVestido(s string) (desnudo, moneda string, negativo, pct, ok bool) {
	negativo = strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") && len(s) > 1
	if negativo {
		s = jsTrim(s[1 : len(s)-1])
	}
	if s, pct = strings.CutSuffix(s, "%"); pct {
		s = jsTrim(s)
	}
	if m := reMonedaAntes.FindStringSubmatch(s); len(m) > 0 {
		moneda, s = m[2], m[1]+m[3]
	} else if m := reMonedaDetr.FindStringSubmatch(s); len(m) > 0 {
		moneda, s = m[3], m[1]+m[2]
	}
	signo := strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+")
	return s, moneda, negativo, pct, (!negativo || !signo) && (!pct || moneda == "")
}

func numeroTecleado(s string, r *RegionHoja) *Entrada {
	s, moneda, negativo, pct, ok := numeroVestido(s)
	if !ok {
		return nil
	}
	c, miles, ok := cifrasLimpias(s, r)
	if !ok || !esFinito(jsNumberDe(c)) {
		return nil
	}
	if !negativo && !pct && moneda == "" && !miles && esCodigo(c) {
		return nil
	}
	d := decimalesEnsenados(c)
	n := strings.TrimPrefix(c, "+")
	if negativo {
		n = "-" + n
	}
	if pct {
		return &Entrada{entreCien(n), &FormatoDeEntrada{ID: "percent", Decimales: &d}}
	}
	if strings.ContainsAny(n, "eE") {
		return &Entrada{n, &FormatoDeEntrada{ID: "custom", Mascara: "0.00E+00"}}
	}
	raw := strings.TrimSuffix(n, ".")
	if resto, ok := strings.CutPrefix(raw, "-."); ok {
		raw = "-0." + resto
	} else if strings.HasPrefix(raw, ".") {
		raw = "0" + raw
	}
	return &Entrada{raw, formatoDeCifras(moneda, miles, d)}
}

// formatoDeCifras es el que piden los símbolos con los que se ha escrito un número.
func formatoDeCifras(moneda string, miles bool, d int) *FormatoDeEntrada {
	switch {
	case moneda == "€":
		return &FormatoDeEntrada{ID: "currency", Decimales: &d}
	case moneda != "":
		mascara := `"` + moneda + `"#,##0`
		if d > 0 {
			mascara += "." + strings.Repeat("0", d)
		}
		return &FormatoDeEntrada{ID: "custom", Mascara: mascara}
	case miles:
		return &FormatoDeEntrada{ID: "thousands", Decimales: &d}
	}
	return nil
}

// fraccionTecleada es «3 1/2» o «0 1/4».
func fraccionTecleada(s string) *Entrada {
	m := reFraccionEscr.FindStringSubmatch(s)
	if len(m) == 0 || jsNumberDe(m[4]) == 0 {
		return nil
	}
	n := jsNumberDe(m[2]) + jsNumberDe(m[3])/jsNumberDe(m[4])
	if m[1] == "-" {
		n = -n
	}
	mascara := "# ?/?"
	if len(m[4]) > 1 {
		mascara = "# ??/??"
	}
	return &Entrada{jsNumero(n), &FormatoDeEntrada{ID: "custom", Mascara: mascara}}
}

/* ---------- Fechas y horas ---------- */

var (
	mesesDe   = map[string]map[string]int{}
	mesesDeMu sync.Mutex
)

// mesDicho es el mes (1 a 12) que dice un nombre en el idioma de la región o en inglés; 0 si
// ninguno.
func mesDicho(palabra string, r *RegionHoja) int {
	mesesDeMu.Lock()
	defer mesesDeMu.Unlock()
	m := mesesDe[r.Idioma]
	if m == nil {
		m = map[string]int{}
		for _, idioma := range []string{"en", r.Idioma} {
			for i := range 12 {
				largo := jsLower(nombreDeFecha(idioma, 0, i))
				m[jsLower(nombreDeFecha(idioma, 2, i))] = i + 1
				m[jsLower(nombreDeFecha(idioma, 1, i))] = i + 1
				m[largo] = i + 1
				m[jsSlice(largo, 0, 3)] = i + 1
			}
		}
		mesesDe[r.Idioma] = m
	}
	return m[strings.TrimSuffix(jsLower(palabra), ".")]
}

var (
	reFechaAnio  = expresion.Perezosa(`^(\d{4})([-/.])` + jsS + `?(\d{1,2})([-/.])` + jsS + `?(\d{1,2})\.?$`)
	reFechaDia   = expresion.Perezosa(`^(\d{1,2})([-/.])` + jsS + `?(\d{1,2})([-/.])` + jsS + `?(\d{4}|\d{2})\.?$`)
	reDiaMes     = expresion.Perezosa(`^(\d{1,2})/(\d{1,2})$`)
	reDiaNombre  = expresion.Perezosa(`^(\d{1,2})\.?([-/ ])(?:de )?(\p{L}+\.?)(?:[-/ ](?:del? )?(\d{4}|\d{2}))?$`)
	reMesAnio    = expresion.Perezosa(`^(\p{L}{3,4})-(\d{4}|\d{2})$`)
	reHoraEscr   = expresion.Perezosa(`(?i)^(\d{1,4}):([0-5]?\d)(?::([0-5]?\d)(?:[.,](\d{1,3}))?)?(?: ?([ap])\.?m\.?)?$`)
	reDiaYHora   = expresion.Perezosa(`^(.+?)(?:T|,? )(\d{1,2}:.*)$`)
	formatoFecha = FormatoDeEntrada{ID: "date"}
)

// diaTecleado es el número de serie de la fecha que dice s, y su formato.
func diaTecleado(s string, r *RegionHoja, anio int) (serial float64, f FormatoDeEntrada, ok bool) {
	con := func(y, m, d float64, f FormatoDeEntrada) (float64, FormatoDeEntrada, bool) {
		n, ok := checkedDate(y, m, d)
		return n, f, ok && n >= 1
	}
	custom := func(m string) FormatoDeEntrada { return FormatoDeEntrada{ID: "custom", Mascara: m} }
	num, ano := jsNumberDe, func(s string) float64 {
		if len(s) <= 2 {
			return expandYear(jsNumberDe(s))
		}
		return jsNumberDe(s)
	}
	if m := reFechaAnio.FindStringSubmatch(s); len(m) > 0 && m[2] == m[4] {
		return con(num(m[1]), num(m[3]), num(m[5]), formatoFecha)
	}
	if m := reFechaDia.FindStringSubmatch(s); len(m) > 0 && m[2] == m[4] {
		corto := len(m[5]) == 2
		// «10.4.12» solo es una fecha donde se escriben con punto; en el resto, una versión.
		if corto && m[2] == "." && !strings.Contains(r.Fecha, ".") {
			return 0, f, false
		}
		if corto && r.Fecha[0] == 'y' {
			return con(ano(m[1]), num(m[3]), num(m[5]), formatoFecha)
		}
		return con(ano(m[5]), num(m[3]), num(m[1]), formatoFecha)
	}
	// «15/3»: de este año. Con guion o con punto no: «3-1» es un resultado, y «1.5», un número.
	if m := reDiaMes.FindStringSubmatch(s); m != nil {
		return con(float64(anio), num(m[2]), num(m[1]), custom("d-mmm"))
	}
	// Con el nombre del mes: «15 mar 2024», «15 de marzo de 2024», «15-mar», «mar-24». «Marzo
	// 2024» no: es el rótulo de una columna, y como fecha perdería la mayúscula.
	if m := reDiaNombre.FindStringSubmatch(s); m != nil {
		mes := float64(mesDicho(m[3], r))
		switch {
		case mes == 0:
			return 0, f, false
		case m[4] == "":
			return con(float64(anio), mes, num(m[1]), custom("d-mmm"))
		case strings.Contains(s, " de "):
			return con(ano(m[4]), mes, num(m[1]), custom(`d "de" mmmm "de" yyyy`))
		}
		return con(ano(m[4]), mes, num(m[1]), custom("d-mmm-yy"))
	}
	if m := reMesAnio.FindStringSubmatch(s); m != nil {
		if mes := mesDicho(m[1], r); mes != 0 {
			return con(ano(m[2]), float64(mes), 1, custom("mmm-yy"))
		}
	}
	return 0, f, false
}

// horaTecleada es la parte del día que dice s, y su máscara.
func horaTecleada(s string) (parte float64, mascara string, ok bool) {
	m := reHoraEscr.FindStringSubmatch(s)
	if m == nil {
		return 0, "", false
	}
	h := jsNumberDe(m[1])
	if m[5] != "" {
		if h < 1 || h > 12 {
			return 0, "", false
		}
		h = math.Mod(h, 12)
		if strings.EqualFold(m[5], "p") {
			h += 12
		}
	}
	seg := 0.0
	mascara = "h:mm"
	if h >= 24 {
		mascara = "[h]:mm"
	}
	if m[3] != "" {
		seg = jsNumberDe(m[3])
		mascara += ":ss"
	}
	if m[4] != "" {
		seg += jsNumberDe("0." + m[4])
		mascara += "." + strings.Repeat("0", len(m[4]))
	}
	if m[5] != "" {
		mascara += " AM/PM"
	}
	return (h*3600 + jsNumberDe(m[2])*60 + seg) / 86400, mascara, true
}

func momentoTecleado(s string, r *RegionHoja, anio int) *Entrada {
	custom := func(n float64, m string) *Entrada {
		return &Entrada{jsNumero(n), &FormatoDeEntrada{ID: "custom", Mascara: m}}
	}
	if parte, mascara, ok := horaTecleada(s); ok {
		return custom(parte, mascara)
	}
	if n, f, ok := diaTecleado(s, r, anio); ok {
		return &Entrada{jsNumero(n), &f}
	}
	m := reDiaYHora.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	n, f, ok := diaTecleado(m[1], r, anio)
	parte, mascara, ok2 := horaTecleada(m[2])
	if !ok || !ok2 || parte >= 1 {
		return nil
	}
	if f.Mascara == "" {
		f.Mascara = r.Fecha
	}
	return custom(n+parte, f.Mascara+" "+mascara)
}

/* ---------- Fórmulas ---------- */

var (
	reNumeroFx     = expresion.Perezosa(`^(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][-+]?\d+)?`)
	reNumeroFxComa = expresion.Perezosa(`^(?:\d+(?:[.,]\d*)?(?:[eE][-+]?\d+)?|\.\d+(?:[eE][-+]?\d+)?)`)
	reLlama        = expresion.Perezosa(`^` + jsS + `*\(`)
)

// traductor cambia las palabras, los números y los separadores de una fórmula.
type traductor struct {
	palabra   func(p string, llama bool) string
	numero    func(n string) string
	separador func(c byte, enMatriz bool) string
}

// corchetesFx es dónde acaba lo que abre el corchete de f[i], con sus «'» de escape.
func corchetesFx(f string, i int) int {
	abiertos := 0
	for ; i < len(f); i++ {
		switch f[i] {
		case '\'':
			i++
		case '[':
			abiertos++
		case ']':
			abiertos--
		}
		if abiertos == 0 {
			return i + 1
		}
	}
	return len(f)
}

// traducir recorre una fórmula dejando pasar las cadenas, las hojas entre comillas y los
// corchetes.
func traducir(f string, comaDecimal bool, t traductor) string {
	var b strings.Builder
	numero := reNumeroFx
	if comaDecimal {
		numero = reNumeroFxComa
	}
	llaves := 0
	for i := 0; i < len(f); {
		c := f[i]
		if c == '"' || c == '\'' || c == '[' {
			j := len(f)
			if c == '[' {
				j = corchetesFx(f, i)
			} else if k := strings.IndexByte(f[i+1:], c); k >= 0 {
				j = i + 1 + k + 1 // una comilla doblada cierra y vuelve a abrir
			}
			b.WriteString(f[i:j])
			i = j
			continue
		}
		if n := largoPalabra(f[i:]); n > 0 {
			b.WriteString(t.palabra(f[i:i+n], reLlama.MatchString(f[i+n:])))
			i += n
			continue
		}
		if n := strings.TrimSuffix(numero.FindString(f[i:]), ","); n != "" { // «=SI(A1>5,"sí"…»: separa
			b.WriteString(t.numero(n))
			i += len(n)
			continue
		}
		switch c {
		case ',', ';', '\\':
			b.WriteString(t.separador(c, llaves > 0))
			i++
			continue
		case '{':
			llaves++
		case '}':
			llaves--
		}
		_, n := utf8.DecodeRuneInString(f[i:])
		b.WriteString(f[i : i+n])
		i += n
	}
	return b.String()
}

// aLaInglesa dice si una fórmula está escrita con la coma entre los argumentos: lo está si
// alguna coma no puede ser la de un decimal, o si llama a una función por su nombre inglés; un
// «;» entre argumentos dice que no.
func aLaInglesa(f string, r *RegionHoja) bool {
	inglesa, puntoYComa := false, false
	traducir(f, true, traductor{
		palabra: func(p string, llama bool) string {
			up := jsUpper(p)
			if llama && r.Funciones[up] != "" && r.inversa[up] == "" {
				inglesa = true
			}
			return p
		},
		numero: func(n string) string {
			inglesa = inglesa || strings.Contains(n, ".")
			return n
		},
		separador: func(c byte, enMatriz bool) string {
			inglesa = inglesa || c == ','
			puntoYComa = puntoYComa || c == ';' && !enMatriz
			return string(c)
		},
	})
	return !puntoYComa && inglesa
}

// AlGuardar es la fórmula tecleada como se guarda. Va con su «=».
func AlGuardar(f string, r *RegionHoja) string {
	inglesa := r.Decimal != "," || aLaInglesa(f, r)
	return traducir(f, !inglesa, traductor{
		palabra: func(p string, llama bool) string {
			if en := r.inversa[jsUpper(p)]; en != "" && (llama || en == "TRUE" || en == "FALSE") {
				return en
			}
			return p
		},
		numero: func(n string) string { return strings.Replace(n, ",", ".", 1) },
		separador: func(c byte, enMatriz bool) string {
			if c == '\\' && !enMatriz || c == ';' && enMatriz {
				return string(c)
			}
			return ","
		},
	})
}

// AlEnsenar es la fórmula guardada como la teclearía quien la mira.
func AlEnsenar(f string, r *RegionHoja) string {
	return traducir(f, false, traductor{
		palabra: func(p string, llama bool) string {
			up := jsUpper(p)
			if aqui := r.Funciones[up]; aqui != "" && (llama || up == "TRUE" || up == "FALSE") {
				return aqui
			}
			return p
		},
		numero: func(n string) string { return strings.Replace(n, ".", r.Decimal, 1) },
		separador: func(c byte, enMatriz bool) string {
			switch {
			case enMatriz && c == ',':
				return string(r.Columnas)
			case enMatriz || c == '\\':
				return string(c)
			}
			return string(r.Separador)
		},
	})
}

/* ---------- La celda ---------- */

// InterpretarEntrada es lo que se guarda al teclear `texto` en una celda sin formato. `anio` es
// el de las fechas sin él.
func InterpretarEntrada(texto string, r *RegionHoja, anio int) Entrada {
	if resto, ok := strings.CutPrefix(texto, "'"); ok {
		return Entrada{Raw: TextoForzado(resto)}
	}
	s := jsTrim(espaciosDuros.Replace(texto))
	if s == "" {
		return Entrada{}
	}
	if strings.HasPrefix(s, "=") && len(s) > 1 {
		return Entrada{Raw: AlGuardar(jsTrim(texto), r)}
	}
	up := jsUpper(s)
	if en := r.inversa[up]; en != "" {
		up = en
	}
	if up == "TRUE" || up == "FALSE" {
		return Entrada{Raw: up}
	}
	if e := numeroTecleado(s, r); e != nil {
		return *e
	}
	if e := fraccionTecleada(s); e != nil {
		return *e
	}
	if e := momentoTecleado(s, r, anio); e != nil {
		return *e
	}
	if s[0] == '-' || s[0] == '+' {
		f := AlGuardar("="+strings.TrimPrefix(s, "+"), r)
		if ast, err := parseFormula(f[1:]); err == nil && conCeldas(ast) {
			return Entrada{Raw: f}
		}
	}
	return Entrada{Raw: TextoForzado(texto)}
}

// conCeldas dice si lo tecleado con un signo delante es una fórmula: si nombra una celda o llama
// a una función. «-hola» es un texto, y «-B2 y más», también.
func conCeldas(ast *nodo) bool {
	con, sueltos := false, false
	recorrerNodos(ast, func(n *nodo) {
		con = con || n.clase == nRef || n.clase == nRange || n.clase == nCall || n.clase == nApply || n.clase == nStructured
		sueltos = sueltos || n.clase == nRefOp && n.str == " "
	})
	return con && !sueltos
}

// EntradaDeCelda es lo que queda en una celda al teclear en ella: InterpretarEntrada, sabiendo
// lo que había. Si no se ha cambiado nada, lo mismo que estaba, hasta la última cifra; una
// celda de texto («@») lo guarda todo como texto; en una de porcentaje, «7» es un 7 %, y el
// formato de lo tecleado solo se pone donde no había ninguno (`f` nil o general).
func EntradaDeCelda(texto, raw string, f *FormatoDeEntrada, r *RegionHoja, anio int) Entrada {
	if raw != "" && texto == TextoParaEditar(raw, f, r) {
		return Entrada{Raw: raw}
	}
	if f != nil && f.ID == "custom" && jsTrim(f.Mascara) == "@" {
		return Entrada{Raw: TextoForzado(strings.TrimPrefix(texto, "'"))}
	}
	e := InterpretarEntrada(texto, r, anio)
	if f == nil || f.ID == "general" {
		return e
	}
	if e.Formato == nil && f.porcentaje() {
		if n, ok := ValorLiteral(e.Raw).(float64); ok && math.Abs(n) >= 1 {
			return Entrada{Raw: entreCien(e.Raw)}
		}
	}
	return Entrada{Raw: e.Raw}
}

// TextoParaEditar es lo que se enseña al editar una celda y en la barra de fórmulas: lo
// contrario de EntradaDeCelda. `raw` es el texto guardado, y `f`, el formato de la celda.
func TextoParaEditar(raw string, f *FormatoDeEntrada, r *RegionHoja) string {
	if strings.HasPrefix(raw, "=") {
		return AlEnsenar(raw, r)
	}
	local := func(s string) string { return strings.Replace(s, ".", r.Decimal, 1) }
	switch v := ValorLiteral(raw).(type) {
	case bool:
		en := "FALSE"
		if v {
			en = "TRUE"
		}
		if aqui := r.Funciones[en]; aqui != "" {
			return aqui
		}
		return en
	case float64:
		if f == nil {
			f = &FormatoDeEntrada{}
		}
		if f.porcentaje() {
			return local(jsNumero(prec15(v*100))) + "%"
		}
		mascara := ""
		if f.ID == "custom" {
			mascara = f.Mascara
		}
		if (f.ID == "date" || ClaseDeMascara(mascara) == "fecha") && v >= 0 && v < maxSerial+1 {
			return fechaParaEditar(v, mascara, r)
		}
		return local(jsTrim(raw))
	}
	return raw
}

var reTotalDeHoras = expresion.Perezosa(`(?i)\[[hms]`)

func fechaParaEditar(v float64, mascara string, r *RegionHoja) string {
	seg := jsRound(math.Mod(v, 1)*86400*1000) / 1000
	reloj := ":mm:ss"
	if !esEntero(seg) {
		reloj = ":mm:ss.000"
	}
	switch {
	case reTotalDeHoras.MatchString(mascara): // una duración
		mascara = "[h]" + reloj
	case v < 1:
		mascara = "h" + reloj
	case seg == 0:
		mascara = r.Fecha
	default:
		mascara = r.Fecha + " h" + reloj
	}
	s, _ := ConMascara(mascara, v, r.Region)
	return s
}

// AnioDeHoy es el de las fechas que se teclean sin él.
func AnioDeHoy() int { return time.Now().Year() }
