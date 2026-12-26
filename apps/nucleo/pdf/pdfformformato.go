// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Ponerle a un campo de texto su formato y su cálculo: los guiones que escriben los
// diálogos de Acrobat en /AA —/K y /F, /C—, que son los que entienden los demás
// lectores. Aquí se escriben y se reconocen; lo que hacen está en pdfformreglas.go y
// en pdfformcalculo.go.
package pdf

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// FormatoPuesto es el formato de un campo de texto tal y como se elige.
type FormatoPuesto struct {
	// Clase es "numero", "porcentaje", "fecha", "hora" o "especial"; vacía, sin formato.
	// "propio" solo se lee: un guion que no es de esos.
	Clase string `json:"clase"`
	// Decimales y Separadores son de un número y de un porcentaje. Los separadores van
	// como en Acrobat: 0 «1,234.56», 1 «1234.56», 2 «1.234,56», 3 «1234,56», 4 «1'234.56».
	Decimales   int `json:"decimales,omitempty"`
	Separadores int `json:"separadores,omitempty"`
	// Negativos: 0 con el signo, 2 entre paréntesis; 1 y 3, lo mismo en rojo.
	Negativos     int    `json:"negativos,omitempty"`
	Moneda        string `json:"moneda,omitempty"`
	MonedaDelante bool   `json:"moneda_delante,omitempty"`
	// Patron es el de la fecha o la hora, o la máscara de uno especial.
	Patron string `json:"patron,omitempty"`
}

// formatoPropio es la clase de lo que no se reconoce.
const formatoPropio = "propio"

// CuentaDeCampo es lo que calcula un campo de texto con otros.
type CuentaDeCampo struct {
	// Operacion es "suma", "producto", "media", "minimo" o "maximo"; vacía, sin cuenta.
	// "propio" solo se lee.
	Operacion string `json:"operacion"`
	// Campos son los nombres completos de los que se usan; uno de un grupo vale por
	// todos los que cuelgan de él.
	Campos []string `json:"campos,omitempty"`
}

var operacionesAF = map[string]string{"suma": "SUM", "producto": "PRD", "media": "AVG", "minimo": "MIN", "maximo": "MAX"}

// formatoPuesto reconoce el formato de un campo por sus dos guiones. Nil si no lleva.
func formatoPuesto(pulsacion, formato string) *FormatoPuesto {
	pulsacion, formato = strings.TrimSpace(pulsacion), strings.TrimSpace(formato)
	if pulsacion == "" && formato == "" {
		return nil
	}
	k, hayK := formatoDeLlamada(pulsacion, "Keystroke")
	f, hayF := formatoDeLlamada(formato, "Format")
	switch {
	case hayF && (pulsacion == "" || hayK && k.Clase == f.Clase):
		return &f
	case hayK && formato == "":
		return &k
	}
	return &FormatoPuesto{Clase: formatoPropio}
}

func formatoDeLlamada(codigo, sufijo string) (FormatoPuesto, bool) {
	nombre, args, ok := llamadaAF(codigo)
	if !ok {
		return FormatoPuesto{}, false
	}
	if clase, patron, ok := esperaFechaAF(nombre, args, sufijo); ok {
		return FormatoPuesto{Clase: clase, Patron: patron}, true
	}
	switch nombre {
	case "AFNumber_" + sufijo, "AFPercent_" + sufijo:
		return numeroDeLlamada(nombre, args)
	case "AFSpecial_" + sufijo:
		if n, ok := argEntero(args, 0); ok && len(args) == 1 && n < len(especialesAF) {
			return FormatoPuesto{Clase: "especial", Patron: especialesAF[n].patron}, true
		}
	case "AFSpecial_KeystrokeEx":
		if m, ok := argTexto(args, 0); ok && len(args) == 1 && sufijo == "Keystroke" && m != "" {
			return FormatoPuesto{Clase: "especial", Patron: m}, true
		}
	}
	return FormatoPuesto{}, false
}

func numeroDeLlamada(nombre string, args []any) (FormatoPuesto, bool) {
	dec, ok1 := argEntero(args, 0)
	sep, ok2 := argEntero(args, 1)
	f := FormatoPuesto{Clase: "porcentaje", Decimales: dec, Separadores: sep}
	if !ok1 || !ok2 {
		return f, false
	}
	if strings.HasPrefix(nombre, "AFPercent") {
		return f, len(args) <= 3
	}
	neg, ok1 := argEntero(args, 2)
	moneda, ok2 := argTexto(args, 4)
	if !ok1 || !ok2 || len(args) != 6 {
		return f, false
	}
	delante, ok := args[5].(bool)
	f.Clase, f.Negativos, f.Moneda, f.MonedaDelante = "numero", neg, moneda, delante
	return f, ok
}

// guiones son los de las pulsaciones y el formato, como los escribe Acrobat.
func (f FormatoPuesto) guiones() (pulsacion, formato string, err error) {
	switch f.Clase {
	case "":
		return "", "", nil
	case "numero", "porcentaje":
		return f.guionesDeNumero()
	case "fecha":
		if !slices.ContainsFunc(piezasDeFecha(f.Patron), func(p piezaFecha) bool { return p.campo != 0 }) || strings.ContainsFunc(f.Patron, unicode.IsControl) {
			return formatoMalo("date format")
		}
		patron := strconv.Quote(f.Patron)
		return "AFDate_KeystrokeEx(" + patron + ");", "AFDate_FormatEx(" + patron + ");", nil
	case "hora":
		n := slices.Index(formatosDeHora, f.Patron)
		if n < 0 {
			return formatoMalo("time format")
		}
		return fmt.Sprintf("AFTime_Keystroke(%d);", n), fmt.Sprintf("AFTime_Format(%d);", n), nil
	case "especial":
		return f.guionesDeMascara()
	}
	return formatoMalo("format")
}

func formatoMalo(que string) (pulsacion, formato string, err error) {
	return "", "", inputError("That is not a valid " + que + ".")
}

func (f FormatoPuesto) guionesDeNumero() (pulsacion, formato string, err error) {
	if f.Decimales < 0 || f.Decimales > 10 || f.Separadores < 0 || f.Separadores > 4 || f.Negativos < 0 || f.Negativos > 3 {
		return formatoMalo("number format")
	}
	args := fmt.Sprintf("(%d, %d", f.Decimales, f.Separadores)
	if f.Clase == "porcentaje" {
		return "AFPercent_Keystroke" + args + ");", "AFPercent_Format" + args + ");", nil
	}
	if len([]rune(f.Moneda)) > maxMascara || strings.ContainsFunc(f.Moneda, unicode.IsControl) {
		return formatoMalo("currency")
	}
	args += fmt.Sprintf(", %d, 0, %s, %t);", f.Negativos, strconv.Quote(f.Moneda), f.MonedaDelante)
	return "AFNumber_Keystroke" + args, "AFNumber_Format" + args, nil
}

// guionesDeMascara: el de una máscara propia es solo el de las pulsaciones, que no hay
// función que la dibuje.
func (f FormatoPuesto) guionesDeMascara() (pulsacion, formato string, err error) {
	if n := slices.IndexFunc(especialesAF, func(e especialAF) bool { return e.patron == f.Patron }); n >= 0 {
		return fmt.Sprintf("AFSpecial_Keystroke(%d);", n), fmt.Sprintf("AFSpecial_Format(%d);", n), nil
	}
	if !strings.ContainsAny(f.Patron, "9AOX*") || len([]rune(f.Patron)) > maxMascara || strings.ContainsFunc(f.Patron, unicode.IsControl) {
		return formatoMalo("mask")
	}
	return "AFSpecial_KeystrokeEx(" + strconv.Quote(f.Patron) + ");", "", nil
}

// accionJS es la acción que ejecuta un guion.
func accionJS(codigo string) pdfDict {
	return pdfDict{"S": pdfName("JavaScript"), "JS": cadenaDeTexto(codigo)}
}

// ponerGuiones deja esos guiones en el /AA de un campo; uno vacío se quita.
func ponerGuiones(aa pdfDict, guiones map[pdfName]string) {
	for clave, codigo := range guiones {
		if codigo == "" {
			delete(aa, clave)
			continue
		}
		aa[clave] = accionJS(codigo)
	}
}

// guiones pone o quita guiones del /AA de un campo, sin tocar los demás.
func (c *editorDeCampos) guiones(campo CampoFormulario, guiones map[pdfName]string) {
	for _, num := range campo.objetos {
		dict := c.dict(num)
		aa := c.dentro(dict, "AA")
		ponerGuiones(aa, guiones)
		if len(aa) == 0 {
			delete(dict, "AA")
		}
	}
}

func (c *editorDeCampos) formato(campo CampoFormulario, f FormatoPuesto) error {
	pulsacion, formato, err := f.guiones()
	if err == nil && campo.Tipo != CampoTexto {
		err = inputError("Only a text field has a format.")
	}
	if err != nil {
		return err
	}
	c.guiones(campo, map[pdfName]string{"K": pulsacion, "F": formato})
	return nil
}

// ErrCuentaEnCirculo: un campo que se calcula con otro que se calcula con él no acaba nunca.
var ErrCuentaEnCirculo = &OperationFailure{Status: 422, Code: "pdf_field_loop", Message: "That calculation would use its own result."}

// cuentaDeCampo reconoce el cálculo de un campo. Nil si no lleva.
func cuentaDeCampo(codigo string) *CuentaDeCampo {
	if strings.TrimSpace(codigo) == "" {
		return nil
	}
	if m := reCalculoSimple.FindStringSubmatch(codigo); m != nil {
		if campos, ok := cadenasDeLista(m[2]); ok {
			for nombre, op := range operacionesAF {
				if op == m[1] {
					return &CuentaDeCampo{Operacion: nombre, Campos: campos}
				}
			}
		}
	}
	return &CuentaDeCampo{Operacion: formatoPropio}
}

// guion es el de la cuenta, como lo escribe Acrobat.
func (q CuentaDeCampo) guion() string {
	if q.Operacion == "" {
		return ""
	}
	return fmt.Sprintf(`AFSimple_Calculate(%q, new Array (%s));`, operacionesAF[q.Operacion], listaDeCadenas(q.Campos))
}

// listaDeCadenas son los argumentos de un new Array; la lee cadenasDeLista.
func listaDeCadenas(campos []string) string {
	entre := make([]string, len(campos))
	for i, n := range campos {
		entre[i] = strconv.Quote(n)
	}
	return strings.Join(entre, ", ")
}

// cuenta le pone a un campo su cálculo, y su turno en el orden de cálculo.
func (c *editorDeCampos) cuenta(campos []CampoFormulario, campo CampoFormulario, q CuentaDeCampo) error {
	if campo.Tipo != CampoTexto {
		return inputError("Only a text field can be calculated.")
	}
	if q.Operacion != "" && (operacionesAF[q.Operacion] == "" || len(q.Campos) == 0 || len(q.Campos) > maxOperandosCalculo) {
		return inputError("That is not a valid calculation.")
	}
	return c.calcularCon(campos, campo, q.Campos, q.guion())
}

// calcularCon le pone a un campo el guion que lo calcula con esos otros.
func (c *editorDeCampos) calcularCon(campos []CampoFormulario, campo CampoFormulario, con []string, guion string) error {
	for _, n := range con {
		if !slices.ContainsFunc(campos, func(f CampoFormulario) bool { return cuelgaDe(f.Nombre, n) }) {
			return inputError(fmt.Sprintf("The form has no field called %q.", n))
		}
	}
	if len(guion) > maxCodigoJSCampo {
		return inputError("Those are too many fields.")
	}
	campos = slices.Clone(campos)
	k := slices.IndexFunc(campos, func(f CampoFormulario) bool { return f.Nombre == campo.Nombre })
	campos[k].calculo = guion
	if seCalculaConsigo(campos, k) {
		return ErrCuentaEnCirculo
	}
	c.guiones(campo, map[pdfName]string{"C": campos[k].calculo})
	c.ordenDeCalculo(campos, k)
	c.recalcular = true
	return nil
}

// cuelgaDe dice si un campo es ese o de ese grupo.
func cuelgaDe(nombre, grupo string) bool {
	return nombre == grupo || strings.HasPrefix(nombre, grupo+".")
}

// calculadosQueUsa son los campos calculados con los que cuenta el cálculo de otro.
func calculadosQueUsa(campos []CampoFormulario, k int) []int {
	var out []int
	for _, n := range nombresDelCalculo(campos[k].calculo) {
		for i, f := range campos {
			if f.calculo != "" && cuelgaDe(f.Nombre, n) && !slices.Contains(out, i) {
				out = append(out, i)
			}
		}
	}
	return out
}

func seCalculaConsigo(campos []CampoFormulario, k int) bool {
	vistos := map[int]bool{}
	por := calculadosQueUsa(campos, k)
	for len(por) > 0 {
		i := por[0]
		if por = por[1:]; i == k {
			return true
		}
		if !vistos[i] {
			vistos[i] = true
			por = append(por, calculadosQueUsa(campos, i)...)
		}
	}
	return false
}

// ordenDeCalculo pone al día el /CO: el campo k entra en él, o sale, y cada uno va detrás
// de los calculados que usa.
func (c *editorDeCampos) ordenDeCalculo(campos []CampoFormulario, k int) {
	forma := c.forma()
	co := arrayResuelto(c.d, forma["CO"])
	suyo := func(o pdfObj) bool { return slices.Contains(campos[k].objetos, numDeRef(o)) }
	switch hay := slices.ContainsFunc(co, suyo); {
	case campos[k].calculo == "":
		co = slices.DeleteFunc(co, suyo)
	case !hay:
		co = append(co, pdfRef{Num: campos[k].objeto})
	}
	var out pdfArray
	puestos := map[int]bool{}
	var poner func(o pdfObj)
	poner = func(o pdfObj) {
		num := numDeRef(o)
		if puestos[num] {
			return
		}
		puestos[num] = true
		if i := slices.IndexFunc(campos, func(f CampoFormulario) bool { return slices.Contains(f.objetos, num) }); i >= 0 {
			for _, j := range calculadosQueUsa(campos, i) {
				if en := slices.IndexFunc(co, func(o pdfObj) bool { return slices.Contains(campos[j].objetos, numDeRef(o)) }); en >= 0 {
					poner(co[en])
				}
			}
		}
		out = append(out, o)
	}
	for _, o := range co {
		poner(o)
	}
	if forma["CO"] = out; len(out) == 0 {
		delete(forma, "CO")
	}
}

// sinElSumando quita un campo que se borra de las cuentas que lo usan.
func (c *editorDeCampos) sinElSumando(campos []CampoFormulario, borrado string) error {
	sinEl := func(n string) bool { return n == borrado }
	for _, f := range campos {
		q := f.Cuenta
		if q := f.Codigo; q != nil && f.Nombre != borrado && slices.Contains(q.Campos, borrado) {
			quedan := *q
			quedan.Campos = slices.DeleteFunc(slices.Clone(q.Campos), sinEl)
			if err := c.codigo(campos, f, quedan); err != nil {
				return err
			}
		}
		c.recalcular = c.recalcular || slices.ContainsFunc(nombresDelCalculo(f.calculo), func(n string) bool { return cuelgaDe(borrado, n) })
		if q == nil || f.Nombre == borrado || !slices.Contains(q.Campos, borrado) {
			continue
		}
		quedan := CuentaDeCampo{Operacion: q.Operacion, Campos: slices.DeleteFunc(slices.Clone(q.Campos), sinEl)}
		if len(quedan.Campos) == 0 {
			quedan.Operacion = ""
		}
		if err := c.cuenta(campos, f, quedan); err != nil {
			return err
		}
	}
	return nil
}

// ponerTotales deja escrito lo que dan los cálculos: uno recién puesto se vería vacío hasta
// que alguien rellenara un sumando.
func (c *editorDeCampos) ponerTotales() {
	campos := c.d.CamposDelFormulario()
	totales := c.d.conCalculados(campos, nil)
	for _, campo := range campos {
		valor, cambia := totales[campo.Nombre]
		if !cambia || slices.ContainsFunc(campo.objetos, func(n int) bool { return n <= 0 }) {
			continue
		}
		c.poner(campo, "V", cadenaDeTexto(valor))
		c.poner(campo, "RV", nil)
		for _, num := range c.widgetsDe(campo) {
			c.dibujar[num] = otroAspecto
		}
	}
}
