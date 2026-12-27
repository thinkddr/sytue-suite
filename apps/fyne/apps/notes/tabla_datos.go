// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// LOS DATOS DE UNA TABLA, como texto: leer un número escrito a mano, ordenar por una
// columna, sumar, y pasar de CSV o TSV a celdas y al revés. Es `client/tabla-datos.ts` de la
// web, con los mismos casos (`testdata/tabla_datos.json`): una suma que saliera distinta en
// el teléfono y en el navegador no valdría en ninguno.

// numero es un número escrito a mano y lo que lleva alrededor («12,50 €»).
type numero struct {
	n              float64
	decimales      int
	antes, despues string
}

var (
	reConSimbolo    = expresion.Perezosa(`^(\p{Sc}? ?)([-−+]?\d[\d., '’]*?)( ?(?:\p{Sc}|%)?)$`)
	reMilesConHueco = expresion.Perezosa(`^\d{1,3}(?:[ '’]\d{3})+(?:[.,]\d+)?$`)
	reMiles         = map[string]*expresion.Regexp{
		".": expresion.Perezosa(`^\d{1,3}(?:\.\d{3})+$`),
		",": expresion.Perezosa(`^\d{1,3}(?:,\d{3})+$`),
	}
)

// cifrasMaximas son las que caben exactas en un número: un IBAN no se suma.
const cifrasMaximas = 15

// unBlanco deja el texto en una línea con un espacio donde hubiera blancos, el duro incluido.
func unBlanco(s string) string { return strings.Join(strings.Fields(s), " ") }

// numeroDe es el número que hay escrito en `texto`. `decimal` es el separador del idioma,
// que solo decide lo ambiguo: «1.234» es mil y pico donde se escribe con coma y uno coma dos
// donde se escribe con punto. Una fecha («12.03.2026») o una versión («1.2.3») no lo son.
func numeroDe(texto, decimal string) (numero, bool) {
	m := reConSimbolo.FindStringSubmatch(unBlanco(texto))
	if m == nil {
		return numero{}, false
	}
	cuerpo, signo := m[2], 1.0
	if resto := strings.TrimLeft(cuerpo, "-−+"); resto != cuerpo {
		if cuerpo[0] != '+' {
			signo = -1
		}
		cuerpo = resto
	}
	if strings.ContainsAny(cuerpo, " '’") {
		if !reMilesConHueco.MatchString(cuerpo) {
			return numero{}, false
		}
		cuerpo = strings.NewReplacer(" ", "", "'", "", "’", "").Replace(cuerpo)
	}
	entero, fraccion, ok := partirNumero(cuerpo, decimal)
	if !ok || entero == "" || len(entero)+len(fraccion) > cifrasMaximas {
		return numero{}, false
	}
	escrito := entero
	if fraccion != "" {
		escrito += "." + fraccion
	}
	n, err := strconv.ParseFloat(escrito, 64)
	if err != nil {
		return numero{}, false
	}
	return numero{n: signo * n, decimales: len(fraccion), antes: m[1], despues: m[3]}, true
}

// partirNumero separa la parte entera (sin los millares) y los decimales.
func partirNumero(cuerpo, decimal string) (entero, fraccion string, ok bool) {
	punto, coma := strings.LastIndex(cuerpo, "."), strings.LastIndex(cuerpo, ",")
	if punto < 0 && coma < 0 {
		return cuerpo, "", true
	}
	sep, otro := ",", "."
	if punto > coma {
		sep, otro = ".", ","
	}
	corte := max(punto, coma)
	unico := strings.Index(cuerpo, sep) == corte
	conOtro := strings.Contains(cuerpo, otro)
	// Un solo separador con tres cifras detrás es lo ambiguo: manda el idioma.
	if !conOtro && reMiles[sep].MatchString(cuerpo) && (!unico || sep != decimal) {
		return strings.ReplaceAll(cuerpo, sep, ""), "", true
	}
	entero, fraccion = cuerpo[:corte], cuerpo[corte+1:]
	if !unico || fraccion == "" || conOtro && !reMiles[otro].MatchString(entero) {
		return "", "", false
	}
	return strings.ReplaceAll(entero, otro, ""), fraccion, true
}

// numerosDe son los números de una columna si toda es de números: alguno, y nada que no lo
// sea. Los huecos no cuentan: van en nil.
func numerosDe(textos []string, decimal string) ([]*numero, bool) {
	out, hay := make([]*numero, len(textos)), false
	for i, x := range textos {
		if strings.TrimSpace(x) == "" {
			continue
		}
		n, ok := numeroDe(x, decimal)
		if !ok {
			return nil, false
		}
		out[i], hay = &n, true
	}
	return out, hay
}

// ordenDeFilas es en qué orden quedan las filas según el texto de una columna: por valor si
// toda es de números, y si no por la colación del idioma. Los huecos van al final en los dos
// sentidos, y lo que empata se queda como estaba.
func ordenDeFilas(textos []string, desc bool, decimal string, comparar func(a, b string) int) []int {
	nums, numerica := numerosDe(textos, decimal)
	out := make([]int, len(textos))
	for i := range out {
		out[i] = i
	}
	slices.SortStableFunc(out, func(a, b int) int {
		ta, tb := strings.TrimSpace(textos[a]), strings.TrimSpace(textos[b])
		if ta == "" || tb == "" {
			return cmp.Compare(btoi(ta == ""), btoi(tb == ""))
		}
		var c int
		if numerica {
			c = cmp.Compare(nums[a].n, nums[b].n)
		} else {
			c = comparar(ta, tb)
		}
		if desc {
			return -c
		}
		return c
	})
	return out
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// comparadorDe es el `Intl.Collator(locale, {numeric: true})` de la web. El bokmål va con la
// etiqueta del nynorsk por lo mismo que en Contacts (`contactos/iniciales.go`): x/text no
// aplica la noruega a «nb».
func comparadorDe(l i18n.Locale) func(a, b string) int {
	tag := l.Tag()
	if l == "nb" {
		tag = language.MustParse("nn-NO")
	}
	return collate.New(tag, collate.Numeric).CompareString
}

// Las operaciones de la fila de totales.
const (
	opSuma     = "suma"
	opMedia    = "media"
	opRecuento = "recuento"
)

func escribirNumero(n float64, decimales int, decimal string) string {
	p := math.Pow10(decimales)
	// Redondeado a mano: `toFixed` y Go deciden distinto los empates.
	s := strconv.FormatFloat(math.Floor(n*p+0.5)/p, 'f', decimales, 64)
	return strings.Replace(s, ".", decimal, 1)
}

// totalDe es el total de una columna, escrito como se escriben sus celdas.
func totalDe(op string, textos []string, decimal string) (string, bool) {
	if op == opRecuento {
		n := 0
		for _, x := range textos {
			n += btoi(strings.TrimSpace(x) != "")
		}
		return strconv.Itoa(n), true
	}
	nums, ok := numerosDe(textos, decimal)
	if !ok {
		return "", false
	}
	nums = slices.DeleteFunc(nums, func(n *numero) bool { return n == nil })
	valor, decimales, iguales := 0.0, 0, true
	for _, n := range nums {
		valor += n.n
		decimales = max(decimales, n.decimales)
		iguales = iguales && n.antes == nums[0].antes && n.despues == nums[0].despues
	}
	if op == opMedia {
		valor /= float64(len(nums))
		decimales = max(decimales, 2)
	}
	escrito := escribirNumero(valor, decimales, decimal)
	if op == opMedia && strings.Contains(escrito, decimal) {
		// Una media exacta no lleva ceros de adorno.
		escrito = strings.TrimSuffix(strings.TrimRight(escrito, "0"), decimal)
	}
	if iguales {
		escrito = nums[0].antes + escrito + nums[0].despues
	}
	return escrito, true
}

// filaDeTotales es el total de cada columna que lo tenga, y `rotulo` en la primera si no es
// de números. Falso si no hay nada que sumar.
func filaDeTotales(filas [][]string, op, rotulo, decimal string) ([]string, bool) {
	ancho := 0
	for _, f := range filas {
		ancho = max(ancho, len(f))
	}
	out, hay := make([]string, ancho), false
	for k := range ancho {
		columna := make([]string, len(filas))
		for i, f := range filas {
			if k < len(f) {
				columna[i] = f[k]
			}
		}
		if k == 0 && ancho > 1 {
			if _, numerica := numerosDe(columna, decimal); !numerica {
				out[k] = rotulo
				continue
			}
		}
		if total, ok := totalDe(op, columna, decimal); ok {
			out[k], hay = total, true
		}
	}
	return out, hay
}

// csvDe es un CSV (RFC 4180) con las celdas de una tabla.
func csvDe(filas [][]string) string {
	lineas := make([]string, len(filas))
	for i, f := range filas {
		celdas := make([]string, len(f))
		for k, c := range f {
			if strings.ContainsAny(c, "\",\r\n") {
				c = `"` + strings.ReplaceAll(c, `"`, `""`) + `"`
			}
			celdas[k] = c
		}
		lineas[i] = strings.Join(celdas, ",")
	}
	return strings.Join(lineas, "\r\n")
}

// Hasta dónde se convierte lo pegado: más grande que esto no es una tabla de una nota.
const (
	maxFilasPegadas    = 500
	maxColumnasPegadas = 50
)

// leerSeparado son las filas de un texto separado por `sep`, con sus comillas; falso si está
// mal formado. No es `encoding/csv` porque además rechaza lo que solo es una frase con comas.
func leerSeparado(texto string, sep byte) ([][]string, bool) {
	filas := [][]string{nil}
	var celda strings.Builder
	cerrar := func() {
		filas[len(filas)-1] = append(filas[len(filas)-1], celda.String())
		celda.Reset()
	}
	for i := 0; i < len(texto); {
		c := texto[i]
		if c == '"' && celda.Len() == 0 {
			for i++; ; {
				k := strings.IndexByte(texto[i:], '"')
				if k < 0 {
					return nil, false
				}
				celda.WriteString(texto[i : i+k])
				i += k + 1
				if i >= len(texto) || texto[i] != '"' {
					break
				}
				celda.WriteByte('"')
				i++
			}
			if i < len(texto) && texto[i] != sep && texto[i] != '\n' {
				return nil, false
			}
			continue
		}
		switch c {
		case sep:
			cerrar()
			// «Hola, Ana» es una frase: en un CSV el separador va pegado a lo que sigue.
			if sep != '\t' && i+1 < len(texto) && texto[i+1] == ' ' {
				return nil, false
			}
		case '\n':
			cerrar()
			filas = append(filas, nil)
		default:
			celda.WriteByte(c)
		}
		i++
	}
	cerrar()
	return filas, true
}

// tablaDeTexto son las celdas de un texto pegado si es una tabla: TSV (lo que copia una hoja
// de cálculo) o CSV con coma o punto y coma, de dos filas y dos columnas por lo menos y
// todas del mismo ancho. Con la menor duda, nil: entra como el texto que es.
func tablaDeTexto(texto string) [][]string {
	limpio := strings.TrimRight(strings.Join(lineasMd(texto), "\n"), "\n")
	for _, sep := range []byte{'\t', ';', ','} {
		if strings.IndexByte(limpio, sep) < 0 {
			continue
		}
		filas, ok := leerSeparado(limpio, sep)
		if !ok || len(filas) < 2 || len(filas) > maxFilasPegadas {
			continue
		}
		ancho := len(filas[0])
		if ancho < 2 || ancho > maxColumnasPegadas ||
			slices.ContainsFunc(filas, func(f []string) bool { return len(f) != ancho }) {
			continue
		}
		for _, f := range filas {
			for k := range f {
				f[k] = strings.TrimSpace(f[k])
			}
		}
		return filas
	}
	return nil
}
