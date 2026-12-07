// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Los CÁLCULOS y FORMATOS de un formulario, sin ejecutar JavaScript.
//
// Un impreso con un «Total» lo calcula con un guion en /AA /C del campo, y lo
// enseña con dos decimales y su moneda con otro en /AA /F. Quien rellena los
// sumandos y deja el total con el valor de antes entrega un impreso que miente.
//
// Aquí NO hay intérprete: ejecutar el código de un PDF ajeno es la puerta por la
// que entran sus fallos. Se RECONOCEN las formas que Acrobat genera desde sus
// propios diálogos, que son casi todas las que hay en impresos reales:
//
//   - AFSimple_Calculate("SUM"|"PRD"|"AVG"|"MIN"|"MAX", new Array("a", "b"))
//   - la notación simplificada, que Acrobat guarda entre /** BVCALC … EVCALC **/
//     (campos, números, + - * / y paréntesis)
//   - AFNumber_Format(decimales, separadores, negativos, _, moneda, delante)
//   - AFPercent_Format(decimales, separadores)
//
// Un guion que no es una de esas pasa al evaluador de cálculos escritos a mano
// (pdfformguion.go), y si tampoco es suyo se deja en paz: el campo conserva lo
// que tenía, que es lo que pasaba antes con todos.
package pdf

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

const (
	// maxAccionesJSCampo acota la cadena de /Next de una acción.
	maxAccionesJSCampo = 8
	// maxCodigoJSCampo acota el guion que se mira: los que se reconocen son una línea.
	maxCodigoJSCampo = 16 << 10
	// maxOperandosCalculo acota los campos de un cálculo.
	maxOperandosCalculo = 2000
)

var (
	reCalculoSimple = regexp.MustCompile(`(?s)^\s*AFSimple_Calculate\(\s*"(SUM|PRD|AVG|MIN|MAX)"\s*,\s*new\s+Array\s*\((.*)\)\s*\)\s*;?\s*$`)
	reCadenaJS      = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)
	reNotacion      = regexp.MustCompile(`(?s)/\*\*\s*BVCALC\s+(.*?)\s+EVCALC\s*\*\*/`)
	reFormatoNumero = regexp.MustCompile(`(?s)^\s*AFNumber_Format\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*,\s*\d+\s*,\s*("(?:[^"\\]|\\.)*")\s*,\s*(true|false)\s*\)\s*;?\s*$`)
	reFormatoCiento = regexp.MustCompile(`(?s)^\s*AFPercent_Format\(\s*(\d+)\s*,\s*(\d+)\s*(?:,\s*(?:true|false)\s*)?\)\s*;?\s*$`)
)

// javascriptDeAccion devuelve el guion de UNA acción adicional del campo (/AA
// con la clave dada: C calcular, F formato), siguiendo sus /Next.
func (d *PDFDoc) javascriptDeAccion(dict pdfDict, clave pdfName) string {
	aa, _ := d.resolver(dict["AA"]).(pdfDict)
	var sb strings.Builder
	accion := d.resolver(aa[clave])
	for n := 0; accion != nil && n < maxAccionesJSCampo && sb.Len() < maxCodigoJSCampo; n++ {
		ad, ok := accion.(pdfDict)
		if !ok {
			break
		}
		switch js := d.resolver(ad["JS"]).(type) {
		case pdfString:
			sb.WriteString(decodificarTextoPDF(js))
		case *pdfStream:
			if b, err := d.datosDeFlujo(js); err == nil {
				sb.Write(b)
			}
		}
		accion = d.resolver(ad["Next"])
	}
	if sb.Len() > maxCodigoJSCampo {
		return ""
	}
	return sb.String()
}

// numeroDeCampo es AFMakeNumber: lo que vale un campo como número. Vacío o
// ilegible vale 0, y la coma decimal cuenta como punto.
func numeroDeCampo(s string) float64 {
	v, _ := numeroEstricto(s)
	return v
}

func numeroEstricto(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, ".") {
		s = strings.Replace(s, ",", ".", 1)
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

// textoDeNumero es como queda guardado un resultado: sin ceros de más y sin el
// ruido del coma flotante (0.1+0.2).
func textoDeNumero(v float64) string {
	v = math.Round(v*1e6) / 1e6
	if v == 0 {
		return "0" // nunca «-0»
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// operandos son los valores de los campos que nombra un cálculo: el campo con ese
// nombre o, si es un grupo, todos los que cuelgan de él.
func operandos(nombre string, orden []string, valores map[string]string) []float64 {
	if v, hay := valores[nombre]; hay {
		return []float64{numeroDeCampo(v)}
	}
	var out []float64
	for _, n := range orden {
		if strings.HasPrefix(n, nombre+".") && len(out) < maxOperandosCalculo {
			out = append(out, numeroDeCampo(valores[n]))
		}
	}
	return out
}

// calcular evalúa el guion de cálculo de un campo. Falso si no es de los que se
// reconocen.
func calcular(codigo string, orden []string, valores map[string]string) (string, bool) {
	if m := reNotacion.FindStringSubmatch(codigo); m != nil {
		p := &notacion{s: m[1], valor: func(nombre string) float64 {
			total := 0.0
			for _, v := range operandos(nombre, orden, valores) {
				total += v
			}
			return total
		}}
		v, ok := p.expresion(0)
		if !ok || p.resto() != "" || math.IsNaN(v) || math.IsInf(v, 0) {
			return "", false
		}
		return textoDeNumero(v), true
	}
	m := reCalculoSimple.FindStringSubmatch(codigo)
	if m == nil {
		return "", false
	}
	// Entre las cadenas solo puede haber comas: cualquier otra cosa es código.
	if strings.Trim(reCadenaJS.ReplaceAllString(m[2], ""), ", \t\r\n") != "" {
		return "", false
	}
	var nums []float64
	for _, c := range reCadenaJS.FindAllString(m[2], maxOperandosCalculo) {
		nombre, err := strconv.Unquote(c)
		if err != nil {
			return "", false
		}
		nums = append(nums, operandos(nombre, orden, valores)...)
	}
	if len(nums) == 0 {
		return "", false
	}
	r := nums[0]
	for _, v := range nums[1:] {
		switch m[1] {
		case "SUM", "AVG":
			r += v
		case "PRD":
			r *= v
		case "MIN":
			r = math.Min(r, v)
		case "MAX":
			r = math.Max(r, v)
		}
	}
	if m[1] == "AVG" {
		r /= float64(len(nums))
	}
	if math.IsNaN(r) || math.IsInf(r, 0) {
		return "", false
	}
	return textoDeNumero(r), true
}

// notacion evalúa la «notación de campos simplificada» de Acrobat: nombres de
// campo, números, + - * / y paréntesis. Nada más: ni llamadas ni asignaciones.
type notacion struct {
	s     string
	i     int
	valor func(string) float64
}

func (p *notacion) resto() string { return strings.TrimSpace(p.s[p.i:]) }

func (p *notacion) mirar() byte {
	for p.i < len(p.s) && strings.ContainsRune(" \t\r\n", rune(p.s[p.i])) {
		p.i++
	}
	if p.i >= len(p.s) {
		return 0
	}
	return p.s[p.i]
}

func (p *notacion) expresion(prof int) (float64, bool) {
	v, ok := p.termino(prof)
	for ok {
		op := p.mirar()
		if op != '+' && op != '-' {
			break
		}
		p.i++
		var w float64
		if w, ok = p.termino(prof); op == '+' {
			v += w
		} else {
			v -= w
		}
	}
	return v, ok
}

func (p *notacion) termino(prof int) (float64, bool) {
	v, ok := p.factor(prof)
	for ok {
		op := p.mirar()
		if op != '*' && op != '/' {
			break
		}
		p.i++
		var w float64
		if w, ok = p.factor(prof); op == '*' {
			v *= w
		} else {
			v /= w
		}
	}
	return v, ok
}

func (p *notacion) factor(prof int) (float64, bool) {
	c := p.mirar()
	switch {
	case prof > 32 || c == 0:
		return 0, false
	case c == '-':
		p.i++
		v, ok := p.factor(prof + 1)
		return -v, ok
	case c == '(':
		p.i++
		v, ok := p.expresion(prof + 1)
		if !ok || p.mirar() != ')' {
			return 0, false
		}
		p.i++
		return v, true
	case c >= '0' && c <= '9' || c == '.':
		return p.numero()
	}
	nombre := p.nombre()
	if nombre == "" {
		return 0, false
	}
	return p.valor(nombre), true
}

func (p *notacion) numero() (float64, bool) {
	ini := p.i
	for p.i < len(p.s) && (p.s[p.i] >= '0' && p.s[p.i] <= '9' || p.s[p.i] == '.') {
		p.i++
	}
	v, err := strconv.ParseFloat(p.s[ini:p.i], 64)
	return v, err == nil
}

// nombre lee un nombre de campo: letras, cifras, «_» y «.», y cualquier otro
// carácter escapado con «\» (así escribe Acrobat «Precio\ unitario»).
func (p *notacion) nombre() string {
	var nombre strings.Builder
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == '\\' && p.i+1 < len(p.s) {
			nombre.WriteByte(p.s[p.i+1])
			p.i += 2
			continue
		}
		if !esLetraDeNombre(c) {
			break
		}
		nombre.WriteByte(c)
		p.i++
	}
	return nombre.String()
}

func esLetraDeNombre(c byte) bool {
	return c == '_' || c == '.' || c >= 0x80 || (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

// conCalculados devuelve `valores` con los campos calculados puestos al día, en
// el orden de cálculo del formulario (/CO) y después en el del árbol.
func (d *PDFDoc) conCalculados(campos []CampoFormulario, valores map[string]string) map[string]string {
	porObjeto := map[int]int{}
	hay := false
	for i, c := range campos {
		porObjeto[c.objeto] = i
		hay = hay || c.calculo != ""
	}
	if !hay {
		return valores
	}
	orden := make([]string, 0, len(campos))
	actuales := make(map[string]string, len(campos))
	for _, c := range campos {
		orden = append(orden, c.Nombre)
		actuales[c.Nombre] = c.valorParaCalcular()
	}
	salida := make(map[string]string, len(valores))
	for k, v := range valores {
		salida[k], actuales[k] = v, v
	}

	turno := make([]int, 0, len(campos))
	visto := map[int]bool{}
	co, _ := d.resolver(d.formulario()["CO"]).(pdfArray)
	for _, r := range co {
		if i, ok := porObjeto[numDeRef(r)]; ok && numDeRef(r) > 0 && !visto[i] {
			visto[i] = true
			turno = append(turno, i)
		}
	}
	for i := range campos {
		if !visto[i] {
			turno = append(turno, i)
		}
	}
	for _, i := range turno {
		c := campos[i]
		if c.calculo == "" || c.Tipo != CampoTexto {
			continue
		}
		v, ok := calcular(c.calculo, orden, actuales)
		if !ok && !reNotacion.MatchString(c.calculo) && !reCalculoSimple.MatchString(c.calculo) {
			// No es de las formas de Acrobat: puede ser un cálculo escrito a mano.
			// Una forma de Acrobat que NO sale (dividir entre cero, un campo que
			// falta) no se reintenta por aquí: el código que la acompaña es un
			// relleno, y ejecutarlo daría un valor que Acrobat no da.
			v, ok = calcularConGuion(c.calculo, actuales[c.Nombre], func(nombre string) (string, bool) {
				valor, hay := actuales[nombre]
				return valor, hay
			})
		}
		if ok && v != actuales[c.Nombre] {
			salida[c.Nombre], actuales[c.Nombre] = v, v
		}
	}
	return salida
}

// valorParaCalcular es lo que un campo aporta a un cálculo: su valor guardado
// (el exportado en una lista), y nada si es una casilla sin marcar.
func (c CampoFormulario) valorParaCalcular() string {
	if c.valorCrudo == "Off" {
		return ""
	}
	return c.valorCrudo
}

// formatoVisible es el texto que se DIBUJA en un campo con guion de formato: el
// valor guardado no cambia. Lo que no es un número, o un formato que no se
// reconoce, se dibuja tal cual.
func (c CampoFormulario) formatoVisible(valor string) string {
	if c.Tipo != CampoTexto || c.formato == "" {
		return valor
	}
	v, ok := numeroEstricto(valor)
	if !ok {
		return valor
	}
	if m := reFormatoNumero.FindStringSubmatch(c.formato); m != nil {
		moneda, err := strconv.Unquote(m[4])
		if err != nil {
			return valor
		}
		dec, _ := strconv.Atoi(m[1])
		sep, _ := strconv.Atoi(m[2])
		neg, _ := strconv.Atoi(m[3])
		return numeroConFormato(v, dec, sep, neg, moneda, m[5] == "true")
	}
	if m := reFormatoCiento.FindStringSubmatch(c.formato); m != nil {
		dec, _ := strconv.Atoi(m[1])
		sep, _ := strconv.Atoi(m[2])
		return numeroConFormato(v*100, dec, sep, 0, "%", false)
	}
	return valor
}

// numeroConFormato es AFNumber_Format. Separadores: 0 «1,234.56», 1 «1234.56»,
// 2 «1.234,56», 3 «1234,56», 4 «1'234.56». Negativos: 2 y 3 van entre paréntesis
// (1 y 3 además en rojo, que aquí no cambia el texto).
func numeroConFormato(v float64, dec, sep, neg int, moneda string, delante bool) string {
	dec = min(max(dec, 0), 10)
	miles, coma := ",", "."
	switch sep {
	case 1:
		miles = ""
	case 2:
		miles, coma = ".", ","
	case 3:
		miles, coma = "", ","
	case 4:
		miles = "'"
	}
	// La mitad se redondea hacia arriba, como en Acrobat (1234,5 → 1235), y no al
	// par, que es lo que haría FormatFloat por su cuenta.
	escala := math.Pow(10, float64(dec))
	texto := strconv.FormatFloat(math.Round(math.Abs(v)*escala)/escala, 'f', dec, 64)
	negativo := v < 0 && strings.Trim(texto, "0.") != ""
	entero, fraccion, _ := strings.Cut(texto, ".")
	var sb strings.Builder
	for i, r := range entero {
		if i > 0 && (len(entero)-i)%3 == 0 {
			sb.WriteString(miles)
		}
		sb.WriteRune(r)
	}
	if fraccion != "" {
		sb.WriteString(coma + fraccion)
	}
	texto = sb.String()
	if delante {
		texto = moneda + texto
	} else {
		texto += moneda
	}
	switch {
	case negativo && (neg == 2 || neg == 3):
		return "(" + texto + ")"
	case negativo:
		return "-" + texto
	}
	return texto
}
