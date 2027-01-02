// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Las FECHAS y HORAS de un formulario, escritas con los patrones de Acrobat.
//
// «dd/mm/yyyy», «d-mmm-yy», «h:MM tt»: es la notación con la que un impreso dice
// cómo se escribe una fecha, y la misma en sus cuatro usos —AFDate_*, AFTime_*,
// util.printd y util.scand—, así que se entiende UNA vez, aquí.
//
// Leer es tan permisivo como Acrobat (AFParseDateEx): se toman los números en el
// orden del patrón y da igual qué los separe, así que «1-2-26» vale para
// «dd/mm/yyyy» y se enseña «01/02/2026». Lo que no se admite es una fecha que no
// existe: un 31 de febrero o un mes 13.
package pdf

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// maxPatronFecha acota un patrón: los de verdad caben en veinte letras.
const maxPatronFecha = 64

// piezaFecha es un trozo de un patrón: un campo de la fecha o un literal. `campo`
// dice cuál: 'd' día, 'D' día de la semana, 'm' mes en número, 'N' nombre del
// mes, 'y' año, 'H' hora 0-23, 'h' hora 1-12, 'M' minuto, 's' segundo y 't'
// am/pm; 0 es un literal. `largo` es cuántas letras: «d» 1, «dd» 2, etc.
type piezaFecha struct {
	campo byte
	largo int
	texto string
}

var (
	nombresDeMes = [...]string{
		"January", "February", "March", "April", "May", "June", "July",
		"August", "September", "October", "November", "December",
	}
	nombresDeDia = [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
)

// letrasDeFecha son las letras que nombran un campo en un patrón.
const letrasDeFecha = "dmyHhMst"

// piezasDeFecha parte un patrón. Nil si es demasiado largo.
func piezasDeFecha(patron string) []piezaFecha {
	letras := []rune(patron)
	if len(letras) == 0 || len(letras) > maxPatronFecha {
		return nil
	}
	var out []piezaFecha
	literal := func(r rune) {
		if n := len(out); n > 0 && out[n-1].campo == 0 {
			out[n-1].texto += string(r)
			return
		}
		out = append(out, piezaFecha{texto: string(r)})
	}
	for i := 0; i < len(letras); i++ {
		r := letras[i]
		if r == '\\' && i+1 < len(letras) {
			i++
			literal(letras[i])
			continue
		}
		k := strings.IndexRune(letrasDeFecha, r)
		if k < 0 {
			literal(r)
			continue
		}
		n := 1
		for i+n < len(letras) && letras[i+n] == r {
			n++
		}
		i += n - 1
		if p, ok := piezaDeLetras(letrasDeFecha[k], n); ok {
			out = append(out, p)
		} else {
			literal(r)
		}
	}
	return out
}

// piezaDeLetras es el campo que nombran `n` letras `r` seguidas.
func piezaDeLetras(r byte, n int) (piezaFecha, bool) {
	switch r {
	case 'd':
		if n >= 3 {
			return piezaFecha{campo: 'D', largo: min(n, 4)}, true
		}
	case 'm':
		if n >= 3 {
			return piezaFecha{campo: 'N', largo: min(n, 4)}, true
		}
	case 'y':
		if n == 1 {
			return piezaFecha{}, false // «y» sola no es nada en Acrobat
		}
		if n >= 3 {
			return piezaFecha{campo: 'y', largo: 4}, true
		}
	}
	return piezaFecha{campo: r, largo: min(n, 2)}, true
}

// escribirFecha es util.printd: la fecha escrita con el patrón.
func escribirFecha(patron string, t time.Time) string {
	var sb strings.Builder
	dos := func(v int) { fmt.Fprintf(&sb, "%02d", v) }
	for _, p := range piezasDeFecha(patron) {
		v, nombre := valorDePieza(p, t)
		switch {
		case p.campo == 0:
			sb.WriteString(p.texto)
		case nombre != "":
			sb.WriteString(nombre)
		case p.campo == 'y' && p.largo == 4:
			fmt.Fprintf(&sb, "%04d", v)
		case p.largo == 2:
			dos(v)
		default:
			sb.WriteString(strconv.Itoa(v))
		}
	}
	return sb.String()
}

// valorDePieza es lo que vale un campo en una fecha: un número o, para los
// nombres y el am/pm, un texto.
func valorDePieza(p piezaFecha, t time.Time) (int, string) {
	switch p.campo {
	case 'd':
		return t.Day(), ""
	case 'D':
		return 0, recortarNombre(nombresDeDia[t.Weekday()], p.largo)
	case 'm':
		return int(t.Month()), ""
	case 'N':
		return 0, recortarNombre(nombresDeMes[t.Month()-1], p.largo)
	case 'y':
		if p.largo == 2 {
			return t.Year() % 100, ""
		}
		return t.Year(), ""
	case 'H':
		return t.Hour(), ""
	case 'h':
		if h := t.Hour() % 12; h != 0 {
			return h, ""
		}
		return 12, ""
	case 'M':
		return t.Minute(), ""
	case 's':
		return t.Second(), ""
	case 't':
		marca := "am"
		if t.Hour() >= 12 {
			marca = "pm"
		}
		return 0, marca[:p.largo]
	}
	return 0, ""
}

func recortarNombre(nombre string, largo int) string {
	if largo == 3 {
		return nombre[:3]
	}
	return nombre
}

// fechaLeida son los campos de una fecha que se han leído, antes de ver si existe.
type fechaLeida struct {
	ano, mes, dia, hora, minuto, segundo int
	cifrasAno                            int
	marca                                byte // 'a', 'p' o 0
}

// leerFecha es util.scand y AFParseDateEx: la fecha que dice `texto` según el
// patrón, o falso si no se puede leer o no existe. Los números se toman en el
// orden del patrón; la hora se puede omitir si el patrón tiene fecha, y los
// segundos, siempre. Un año de dos cifras es de 1950 a 2049. Si el patrón lleva
// el mes con nombre, vale escrito con nombre o con número en su sitio.
func leerFecha(patron, texto string) (time.Time, bool) {
	piezas := piezasDeFecha(patron)
	if piezas == nil || len(texto) > maxPatronFecha {
		return time.Time{}, false
	}
	numeros, palabras := trocearFecha(texto)
	orden, conNombre, conMarca := ordenDeFecha(piezas)
	f := fechaLeida{ano: 2000, mes: 1, dia: 1} // sin año, uno bisiesto: el 29/02 existe
	meses, ok := f.palabras(sinLiterales(palabras, piezas), conNombre, conMarca || tieneHora(orden))
	if !ok {
		return time.Time{}, false
	}
	orden = conMesEscrito(orden, meses > 0)
	if !cuentaAdmitida(len(numeros), orden) {
		return time.Time{}, false
	}
	for i, n := range numeros {
		if !f.poner(orden[i], n) {
			return time.Time{}, false
		}
	}
	return f.fecha()
}

// trocearFecha separa los números y las palabras de un texto; lo demás separa.
func trocearFecha(texto string) (numeros, palabras []string) {
	var actual []rune
	cifra := false
	cortar := func() {
		if len(actual) > 0 {
			if cifra {
				numeros = append(numeros, string(actual))
			} else {
				palabras = append(palabras, strings.ToLower(string(actual)))
			}
		}
		actual = actual[:0]
	}
	for _, r := range texto {
		esCifra, esLetra := r >= '0' && r <= '9', unicode.IsLetter(r)
		if (!esCifra && !esLetra) || (len(actual) > 0 && esCifra != cifra) {
			cortar()
		}
		if esCifra || esLetra {
			actual, cifra = append(actual, r), esCifra
		}
	}
	cortar()
	return numeros, palabras
}

// ordenDeFecha son los campos del patrón que se escriben con números, en su
// orden ('N', el mes con nombre, también: puede venir en número), y si lleva el
// mes con nombre o la marca am/pm.
func ordenDeFecha(piezas []piezaFecha) (orden []byte, conNombre, conMarca bool) {
	for _, p := range piezas {
		switch p.campo {
		case 'd', 'm', 'y', 'H', 'h', 'M', 's':
			orden = append(orden, p.campo)
		case 'N':
			orden, conNombre = append(orden, 'N'), true
		case 't':
			conMarca = true
		}
	}
	return orden, conNombre, conMarca
}

// conMesEscrito quita del orden el mes con nombre si vino escrito con letras, o
// lo deja como un número en su sitio si no.
func conMesEscrito(orden []byte, conLetras bool) []byte {
	out := make([]byte, 0, len(orden))
	for _, c := range orden {
		switch {
		case c != 'N':
			out = append(out, c)
		case !conLetras:
			out = append(out, 'm')
		}
	}
	return out
}

func esCampoDeHora(c byte) bool { return c == 'H' || c == 'h' || c == 'M' || c == 's' }

func tieneHora(orden []byte) bool {
	return slices.ContainsFunc(orden, esCampoDeHora)
}

// cuentasAdmitidas son cuántos números puede traer un valor para un patrón:
// todos; sin los segundos si van al final; y sin la hora entera si va detrás
// de la fecha.
func cuentasAdmitidas(orden []byte) []int {
	n := len(orden)
	cuentas := []int{n}
	if n > 1 && orden[n-1] == 's' {
		cuentas = append(cuentas, n-1)
	}
	primeraHora := -1
	for i, c := range orden {
		if esCampoDeHora(c) {
			primeraHora = i
			break
		}
	}
	if primeraHora > 0 {
		cuentas = append(cuentas, primeraHora)
	}
	return cuentas
}

func cuentaAdmitida(n int, orden []byte) bool {
	return slices.Contains(cuentasAdmitidas(orden), n)
}

// sinLiterales quita las palabras que el patrón escribe tal cual («día» en
// «\d\í\a d»): no son parte de la fecha.
func sinLiterales(palabras []string, piezas []piezaFecha) []string {
	var literal strings.Builder
	for _, p := range piezas {
		if p.campo == 0 {
			literal.WriteString(" " + p.texto)
		}
	}
	_, propias := trocearFecha(literal.String())
	out := palabras[:0:0]
	for _, w := range palabras {
		if !slices.Contains(propias, w) {
			out = append(out, w)
		}
	}
	return out
}

// palabras admite, de las letras del valor, solo un nombre de mes (si el patrón
// lo lleva), am/pm si hay hora y nombres de día, que no dicen nada que no digan
// los números. Devuelve cuántos meses con nombre ha visto.
func (f *fechaLeida) palabras(palabras []string, conNombre, conMarca bool) (int, bool) {
	meses := 0
	for _, w := range palabras {
		switch {
		case conNombre && f.nombreDeMes(w):
			meses++
		case conMarca && (w == "am" || w == "a" || w == "pm" || w == "p"):
			f.marca = w[0]
		case esNombreDe(w, nombresDeDia[:]) >= 0:
		default:
			return 0, false
		}
	}
	return meses, meses <= 1
}

func (f *fechaLeida) nombreDeMes(w string) bool {
	if i := esNombreDe(w, nombresDeMes[:]); i >= 0 {
		f.mes = i + 1
		return true
	}
	return false
}

// esNombreDe busca `w` entre unos nombres, entero o por sus tres primeras letras
// en adelante («sep», «sept», «september»). -1 si no está.
func esNombreDe(w string, nombres []string) int {
	if len(w) < 3 {
		return -1
	}
	for i, n := range nombres {
		if strings.HasPrefix(strings.ToLower(n), w) {
			return i
		}
	}
	return -1
}

// poner guarda el número de un campo. Falso si no es un número que ese campo
// pueda tener.
func (f *fechaLeida) poner(campo byte, texto string) bool {
	if len(texto) > 4 {
		return false
	}
	v, err := strconv.Atoi(texto)
	if err != nil {
		return false
	}
	switch campo {
	case 'y':
		f.ano, f.cifrasAno = v, len(texto)
		return len(texto) != 3
	case 'm':
		f.mes = v
	case 'd':
		f.dia = v
	case 'H', 'h':
		f.hora = v
	case 'M':
		f.minuto = v
	case 's':
		f.segundo = v
	}
	return len(texto) <= 2
}

// fecha comprueba que lo leído existe y lo convierte.
func (f *fechaLeida) fecha() (time.Time, bool) {
	if f.cifrasAno > 0 && f.cifrasAno <= 2 {
		if f.ano < 50 {
			f.ano += 2000
		} else {
			f.ano += 1900
		}
	}
	switch {
	case f.marca != 0 && (f.hora < 1 || f.hora > 12):
		return time.Time{}, false
	case f.marca == 'p' && f.hora < 12:
		f.hora += 12
	case f.marca == 'a' && f.hora == 12:
		f.hora = 0
	}
	if f.mes < 1 || f.mes > 12 || f.dia < 1 || f.hora > 23 || f.minuto > 59 || f.segundo > 59 {
		return time.Time{}, false
	}
	t := time.Date(f.ano, time.Month(f.mes), f.dia, f.hora, f.minuto, f.segundo, 0, time.UTC)
	if t.Day() != f.dia { // 31 de febrero: time.Date lo pasa a marzo
		return time.Time{}, false
	}
	return t, true
}

// reFechaISO es una fecha guardada como la escriben otras herramientas
// («2026-12-31», «2026-12-31T14:30:00»): al enseñarla, se entiende también.
var reFechaISO = expresion.Perezosa(`^\s*(\d{4})-(\d{2})-(\d{2})(?:[T ](\d{2}):(\d{2})(?::(\d{2}))?)?`)

// fechaGuardada lee el valor GUARDADO de un campo con fecha para enseñarlo: con
// su patrón y, si no sale, como fecha ISO.
func fechaGuardada(patron, valor string) (time.Time, bool) {
	if t, ok := leerFecha(patron, valor); ok {
		return t, true
	}
	m := reFechaISO.FindStringSubmatch(valor)
	if m == nil {
		return time.Time{}, false
	}
	return leerFecha("yyyy-mm-dd HH:MM:ss", strings.Join(m[1:], " "))
}

// fechaDeEjemplo es la que se usa para enseñar un patrón: un día mayor que 12 y
// una hora de tarde, para que no haya duda de qué número es qué.
var fechaDeEjemplo = time.Date(2026, time.December, 31, 14, 30, 45, 0, time.UTC)

// admiteFecha es la expresión que cumple un valor que se puede leer con el
// patrón: tantos números como admite. Es necesaria, no suficiente —que la fecha
// exista lo mira el motor—, y vale igual en Go y en JavaScript.
func admiteFecha(patron string) string {
	orden, _, _ := ordenDeFecha(piezasDeFecha(patron))
	if len(orden) == 0 {
		return ""
	}
	// Con el mes con nombre, un número menos si se escribe con letras.
	cuentas := append(cuentasAdmitidas(conMesEscrito(orden, false)), cuentasAdmitidas(conMesEscrito(orden, true))...)
	menos, mas := cuentas[0], cuentas[0]
	for _, c := range cuentas {
		menos, mas = min(menos, c), max(mas, c)
	}
	switch {
	case mas == 0:
		return `^\D*$`
	case menos == 0:
		return fmt.Sprintf(`^(?:\D*|\D*(?:\d+\D+){0,%d}\d+\D*)$`, mas-1)
	}
	return fmt.Sprintf(`^\D*(?:\d+\D+){%d,%d}\d+\D*$`, menos-1, mas-1)
}

// EligeDia dice si lo que se escribe se puede elegir en un calendario. Lo mismo, con Dia y
// ConDia, hace la web en fechaDeCampo.ts.
func (f *FormatoCampo) EligeDia() bool {
	return f != nil && f.Clase == "fecha" && slices.ContainsFunc(piezasDeFecha(f.Patron), func(p piezaFecha) bool {
		return p.campo == 'd' || p.campo == 'm' || p.campo == 'N' || p.campo == 'y'
	})
}

// Dia es la fecha que hay escrita.
func (f *FormatoCampo) Dia(escrito string) (time.Time, bool) { return fechaGuardada(f.Patron, escrito) }

// ConDia escribe ese día con el patrón. La hora sigue siendo la que hubiera.
func (f *FormatoCampo) ConDia(escrito string, dia time.Time) string {
	antes, _ := f.Dia(escrito)
	return escribirFecha(f.Patron, time.Date(dia.Year(), dia.Month(), dia.Day(), antes.Hour(), antes.Minute(), antes.Second(), 0, time.UTC))
}
