// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// CAMPOS CALCULADOS de una tabla dinámica: el puerto de `sheets/pivot-calculo.ts`. Cada nombre de
// la fórmula («=Importe/Unidades») vale la SUMA de ese campo en los registros de la casilla, así
// que el total es la fórmula hecha con los totales, como en Excel. Un nombre con espacios u otros
// signos va entre comillas simples. La fórmula no ve la hoja: ni celdas ni nombres definidos.

var (
	fichaCalculo = regexp.MustCompile(`(?s)"(?:[^"]|"")*"|'(?:[^']|'')+'|(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?|[\p{L}_][\p{L}\p{N}_.]*|\s+|.`)
	palabra      = regexp.MustCompile(`^[\p{L}_][\p{L}\p{N}_.]*$`)
	logico       = regexp.MustCompile(`(?i)^(?:true|false)$`)
)

// calculo es `Calculo`: los campos que lee la fórmula y sus trozos, el texto tal cual y, en su
// sitio, el índice de cada campo. Sin trozos no se entiende y da siempre #NAME?.
type calculo struct {
	campos []int
	trozos []any // string o int
	motor  *formula.Engine
}

// NombreEnFormula es `nombreEnFormula`: cómo se escribe el nombre de un campo en una fórmula.
func NombreEnFormula(n string) string {
	if palabra.MatchString(n) && !logico.MatchString(n) {
		return n
	}
	return "'" + strings.ReplaceAll(n, "'", "''") + "'"
}

// CitasDeCalculo recorre la fórmula y da sus trozos con cada nombre de campo cambiado por lo que
// diga `campo`. false si nombra algo que no es un campo o una función.
func CitasDeCalculo(f string, campo func(nombre string) (any, bool)) ([]any, bool) {
	fichas := fichaCalculo.FindAllString(strings.TrimPrefix(strings.TrimLeft(f, " \t\r\n"), "="), -1)
	var out []any
	algo := false
	for i, x := range fichas {
		comillas := len(x) > 1 && x[0] == '\''
		if !comillas && !palabra.MatchString(x) {
			if slices.Contains([]string{":", "!", "$", "[", "]", "'"}, x) {
				return nil, false
			}
			algo = algo || strings.TrimSpace(x) != ""
			out = append(out, x)
			continue
		}
		algo = true
		sigue := slices.IndexFunc(fichas[i+1:], func(s string) bool { return strings.TrimSpace(s) != "" })
		if llama := sigue >= 0 && fichas[i+1+sigue] == "("; !comillas && (llama || logico.MatchString(x)) {
			out = append(out, x)
			continue
		}
		if comillas {
			x = strings.ReplaceAll(x[1:len(x)-1], "''", "'")
		}
		c, ok := campo(strings.TrimSpace(x))
		if !ok {
			return nil, false
		}
		out = append(out, c)
	}
	return out, algo
}

// calculoDe es `calculoDe`.
func calculoDe(f string, nombres []string) *calculo {
	trozos, ok := CitasDeCalculo(f, func(n string) (any, bool) {
		n = strings.ToLower(n)
		k := slices.IndexFunc(nombres, func(x string) bool { return strings.ToLower(strings.TrimSpace(x)) == n })
		return k, k >= 0
	})
	if !ok {
		return &calculo{}
	}
	c := &calculo{trozos: trozos, motor: formula.New(formula.Options{})}
	for _, x := range trozos {
		if k, ok := x.(int); ok && !slices.Contains(c.campos, k) {
			c.campos = append(c.campos, k)
		}
	}
	return c
}

// CalculoVale es `calculoVale`: si se entiende la fórmula con esos campos.
func CalculoVale(f string, nombres []string) bool {
	c := calculoDe(f, nombres)
	unos := make([]float64, len(c.campos))
	for i := range unos {
		unos[i] = 1
	}
	return c.valor(unos) != "#NAME?"
}

// valor es la fórmula con la suma de cada uno de sus campos: un número o el código de un error.
func (c *calculo) valor(sumas []float64) any {
	if c.trozos == nil {
		return "#NAME?"
	}
	var b strings.Builder
	b.WriteByte('=')
	for _, x := range c.trozos {
		switch x := x.(type) {
		case int:
			b.WriteString("(" + strconv.FormatFloat(sumas[slices.Index(c.campos, x)], 'g', -1, 64) + ")")
		case string:
			b.WriteString(x)
		}
	}
	switch v := c.motor.EvaluarMatriz("", b.String(), 0, 0)[0][0].(type) {
	case formula.Error:
		return string(v)
	case bool:
		if v {
			return 1.0
		}
		return 0.0
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "#NUM!"
		}
		return v
	case string:
		if v != "" {
			return "#VALUE!"
		}
	}
	return 0.0
}

// sanearCalculo es la fórmula de un valor calculado, o "" si no vale.
func sanearCalculo(crudo any) string {
	s, _ := crudo.(string)
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "=") || strings.TrimSpace(s[1:]) == "" || cortar(s, 8192) != s {
		return ""
	}
	return s
}

// lectorDinamica dice qué campos del origen lee cada valor —el suyo o, si es calculado, los de su
// fórmula—, todos seguidos, y qué da con ellos.
type lectorDinamica struct {
	valores  []ValorDinamica
	calculos []*calculo // nil en los que no lo son
	campos   []int
	desde    []int // dónde empiezan los de cada valor
}

func nuevoLector(valores []ValorDinamica, cabecera []formula.Value, nombre func(int) string) *lectorDinamica {
	l := &lectorDinamica{valores: valores, calculos: make([]*calculo, len(valores)), desde: make([]int, len(valores))}
	nombres := make([]string, len(cabecera))
	for f := range cabecera {
		nombres[f] = nombre(f)
	}
	for i, v := range valores {
		l.desde[i] = len(l.campos)
		if v.Formula == "" {
			l.campos = append(l.campos, v.Field)
			continue
		}
		l.calculos[i] = calculoDe(v.Formula, nombres)
		l.campos = append(l.campos, l.calculos[i].campos...)
	}
	return l
}

func (l *lectorDinamica) nuevos() []*acumulado {
	out := make([]*acumulado, len(l.campos))
	for i := range out {
		out[i] = &acumulado{}
	}
	return out
}

func (l *lectorDinamica) anotar(a []*acumulado, celda func(campo int) formula.Value) {
	for k, f := range l.campos {
		a[k].anotar(celda(f))
	}
}

// hojaD es `Hoja`: lo que resume una casilla. Es un registro del origen o, con `mas`, lo que da un
// elemento calculado en una combinación de los demás campos, un resultado por campo leído.
type hojaD struct {
	els      []elemento // los de los campos de filas y, detrás, los de columnas
	registro int
	mas      []any
}

func (h *hojaD) claves(desde, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = h.els[desde+i].clave
	}
	return out
}

// sumar anota lo de un elemento calculado.
func (l *lectorDinamica) sumar(a []*acumulado, mas []any) {
	for k := range l.campos {
		x, _ := mas[k].(float64)
		if s, roto := mas[k].(string); roto && a[k].err == "" {
			a[k].err = s
		}
		a[k].mas = append(a[k].mas, x)
	}
}

// elemento es el rótulo de un elemento calculado (`itemCalculado`).
func (c ElementoCalculado) elemento() elemento {
	return elemento{clave: "c:" + c.Name, rango: 1, texto: c.Name, rotulo: c.Name}
}

// calculadas son las hojas de un elemento calculado del campo `d` de los ejes: una por cada
// combinación de los demás, con la fórmula hecha con lo que da cada elemento ahí. El que no está
// vale cero, y donde no está ninguno de los que cita no sale. `citables` son los nombres del
// origen; también se cita uno calculado antes.
func (l *lectorDinamica) calculadas(hojas []*hojaD, d int, c ElementoCalculado, citables []string, anotar func([]*acumulado, *hojaD)) []*hojaD {
	type grupo struct {
		h   *hojaD
		por map[string][]*acumulado
	}
	grupos := map[string]*grupo{}
	var orden, suyos []string
	for _, h := range hojas {
		otros := h.claves(0, len(h.els))
		otros[d] = ""
		k := strings.Join(otros, sep)
		g := grupos[k]
		if g == nil {
			g = &grupo{h, map[string][]*acumulado{}}
			grupos[k], orden = g, append(orden, k)
		}
		e := h.els[d].clave
		if h.els[d].rango == 1 {
			e = h.els[d].texto
		}
		if g.por[e] == nil {
			g.por[e] = l.nuevos()
			suyos = append(suyos, e)
		}
		anotar(g.por[e], h)
	}
	citables = append(suyos, citables...)
	calc := calculoDe(c.Formula, citables)
	var out []*hojaD
	for _, k := range orden {
		g := grupos[k]
		citados := make([][]*acumulado, len(calc.campos))
		alguno := len(citados) == 0
		for i, f := range calc.campos {
			citados[i] = g.por[citables[f]]
			alguno = alguno || citados[i] != nil
		}
		if !alguno {
			continue
		}
		h := &hojaD{els: slices.Clone(g.h.els), mas: make([]any, len(l.campos))}
		h.els[d] = c.elemento()
		for i := range l.campos {
			h.mas[i] = calc.con(citados, i, l.fn(i))
		}
		out = append(out, h)
	}
	return out
}

// con es la fórmula con lo que resume cada elemento citado del campo leído `i`.
func (c *calculo) con(citados [][]*acumulado, i int, fn string) any {
	vale := make([]float64, len(citados))
	for k, a := range citados {
		if a == nil {
			continue
		}
		switch x := resumir(a[i], fn).(type) {
		case string:
			return x
		case float64:
			vale[k] = x
		}
	}
	return c.valor(vale)
}

// fn es la función con la que se resume el campo leído `k`: la de su valor o, si es de uno
// calculado, la suma.
func (l *lectorDinamica) fn(k int) string {
	i := len(l.desde) - 1
	for l.desde[i] > k {
		i--
	}
	if l.calculos[i] != nil {
		return "sum"
	}
	return l.valores[i].Fn
}

// resumen es lo que da el valor i con esos registros. nil si no hay ninguno.
func (l *lectorDinamica) resumen(a []*acumulado, i int) any {
	if a == nil {
		return nil
	}
	c := l.calculos[i]
	if c == nil {
		return resumir(a[l.desde[i]], l.valores[i].Fn)
	}
	sumas := make([]float64, len(c.campos))
	for k := range sumas {
		n, ok := resumir(a[l.desde[i]+k], "sum").(float64)
		if !ok {
			return resumir(a[l.desde[i]+k], "sum")
		}
		sumas[k] = n
	}
	return c.valor(sumas)
}
