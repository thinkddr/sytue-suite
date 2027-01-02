// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Las listas de un texto: una viñeta o un número delante de cada párrafo, con un tabulador detrás.

// sinLista le quita al texto lo que lo hace una.
const sinLista = "no"

// Las viñetas que se ofrecen: las tienen todas nuestras letras de reserva.
const vinetas = "•◦▪–"

// emDeLista es dónde empieza lo de detrás del punto en una lista nueva.
const emDeLista = 2

// listaValida: una viñeta, o cómo es el primero de sus números: «1.», «1)», «(a)», «A.», «i)», «I.».
func listaValida(lista string) error {
	if lista == "" || lista == sinLista || slices.Contains(strings.Split(vinetas, ""), lista) {
		return nil
	}
	switch _, primero, _ := partesDelPunto(lista); primero {
	case "1", "a", "A", "i", "I":
		return nil
	}
	return inputError("That kind of list is not valid.")
}

// partesDelPunto separa el número de sus signos; vacío si no lleva los de una lista.
func partesDelPunto(s string) (delante, numero, detras string) {
	numero = strings.TrimPrefix(s, "(")
	delante = s[:len(s)-len(numero)]
	n := len(numero) - 1
	if n < 1 || numero[n] != '.' && numero[n] != ')' || delante != "" && numero[n] != ')' {
		return "", "", ""
	}
	return delante, numero[:n], numero[n:]
}

// puntoDeLista es el número k de una lista como esa, o su viñeta.
func puntoDeLista(lista string, k int) string {
	delante, primero, detras := partesDelPunto(lista)
	switch primero {
	case "1":
		return delante + strconv.Itoa(k) + detras
	case "a":
		return delante + enLetras(k) + detras
	case "A":
		return delante + strings.ToUpper(enLetras(k)) + detras
	case "i":
		return delante + enRomanos(k) + detras
	case "I":
		return delante + strings.ToUpper(enRomanos(k)) + detras
	}
	return lista
}

func enLetras(k int) string {
	s := ""
	for ; k > 0; k = (k - 1) / 26 {
		s = string(rune('a'+(k-1)%26)) + s
	}
	return s
}

func enRomanos(k int) string {
	var b strings.Builder
	for _, x := range []struct {
		n int
		s string
	}{{1000, "m"}, {900, "cm"}, {500, "d"}, {400, "cd"}, {100, "c"}, {90, "xc"}, {50, "l"}, {40, "xl"}, {10, "x"}, {9, "ix"}, {5, "v"}, {4, "iv"}, {1, "i"}} {
		for ; k >= x.n; k -= x.n {
			b.WriteString(x.s)
		}
	}
	return b.String()
}

// puntoDelante es lo que hace de un párrafo el elemento de una lista, y cuánto ocupa con lo que lo
// separa del texto. «A. Smith» no lo es: con un espacio detrás, solo una viñeta o una cifra.
func puntoDelante(p []rune) (que string, largo int) {
	k := slices.IndexFunc(p, func(r rune) bool { return r == '\t' || r == ' ' })
	if k < 1 || !esPuntoSuelto(strings.Trim(string(p[:k]), anchoCero)) || p[k] == ' ' && slices.ContainsFunc(p[:k], unicode.IsLetter) {
		return "", 0
	}
	for largo = k + 1; largo < len(p) && p[k] == ' ' && p[largo] == ' '; {
		largo++
	}
	return string(p[:k]), largo
}

// marcaDePunto envuelve el punto que escribimos: así es de lo que tiene detrás aunque eso empiece por
// una cifra, o el tabulador no deje más hueco que el que ya llevan sus letras.
const marcaDePunto = "SytuePunto"

// punto es cuántas de sus letras son el punto de una lista, con su tabulador detrás.
func (r renglonNuevo) punto() int {
	k := slices.IndexFunc(r.letras, letraPuesta.esTabulador)
	if k < 1 || !esPuntoSuelto(strings.TrimSpace(textoDeLetras(r.letras[:k]))) {
		return 0
	}
	return k
}

// suPunto es cuál de las marcas abiertas dice que es un punto, o -1.
func (x *textoMostrado) suPunto() int {
	if i := slices.IndexFunc(x.marcas, func(m int) bool { return x.nivel.ops[m].nombre(0) == marcaDePunto }); i >= 0 {
		return x.marcas[i]
	}
	return -1
}

// sinPunto quita la marca de un punto que se quita o se escribe de nuevo, con la suya.
func (w *escritorDeTexto) sinPunto(x *textoMostrado) {
	if k := x.suPunto(); k >= 0 && x.nivel.finDeMarca(k) >= 0 {
		w.junto(x, k).quitar, w.junto(x, x.nivel.finDeMarca(k)).quitar = true, true
	}
}

// esPuntoSuelto dice si, delante de un párrafo, eso es un punto que se puede cambiar por otro: ni el
// «2.1» de un apartado, que no es la cuenta de una sola lista, ni un signo que es del texto, como «©».
func esPuntoSuelto(s string) bool {
	if !esPunto(s) {
		return false
	}
	if _, numero, _ := partesDelPunto(s); numero != "" {
		return !strings.Contains(numero, ".")
	}
	r, n := utf8.DecodeRuneInString(s)
	return n == len(s) && !strings.ContainsRune("©®™°§¶†‡@&#<>¿¡…", r) &&
		(r == '»' || r == '›' || !unicode.In(r, unicode.Ps, unicode.Pe, unicode.Pi, unicode.Pf))
}

// conLista pone delante de cada párrafo la viñeta o el número que le toca, en lugar del que tenga, o
// se lo quita. Con desde y hasta, solo a los párrafos de esa parte, que siguen la cuenta del anterior.
// Uno en blanco no lleva punto, salvo que solo se pida ese.
func conLista(texto []rune, lista string, desde, hasta int) []rune {
	if lista == "" {
		return texto
	}
	todos := hasta <= desde
	if todos {
		desde, hasta = 0, len(texto)
	}
	var out []rune
	k := 0
	for ini := 0; ini <= len(texto); {
		fin := ini + slices.Index(texto[ini:], '\n')
		if fin < ini {
			fin = len(texto)
		}
		p := texto[ini:fin]
		que, largo := puntoDelante(p)
		switch suyo := ini < hasta && fin >= desde; {
		case !suyo:
			if k = 0; que != "" {
				k = cualDeLista(que, lista)
			}
		case lista == sinLista:
			p = p[largo:]
		case strings.TrimSpace(string(p)) != "" || !todos && ini <= desde && hasta <= fin+1:
			k++
			p = slices.Concat([]rune(puntoDeLista(lista, k)+"\t"), p[largo:])
		}
		if out = append(out, p...); fin < len(texto) {
			out = append(out, '\n')
		}
		ini = fin + 1
	}
	return out
}

// cualDeLista es cuál de los de una lista como esa es, o cero.
func cualDeLista(que, lista string) int {
	for k := 1; k < 1000; k++ {
		if puntoDeLista(lista, k) == que {
			return k
		}
	}
	return 0
}

// listaDe es cómo es la lista que hacen los párrafos de un texto, si todos son elementos suyos.
func listaDe(texto string) string {
	lista := ""
	for p := range strings.SplitSeq(texto, "\n") {
		if strings.TrimSpace(p) == "" {
			continue
		}
		que, _ := puntoDelante([]rune(p))
		if que == "" {
			return ""
		}
		if lista == "" {
			lista = comoEsElPunto(que)
		}
	}
	return lista
}

// comoEsElPunto es el primero de una lista con ese. Una viñeta que no ofrecemos es la redonda.
func comoEsElPunto(que string) string {
	que = strings.Trim(que, anchoCero)
	delante, numero, detras := partesDelPunto(que)
	switch {
	case numero == "" && strings.Contains(vinetas, que):
		return que
	case numero == "":
		return "•"
	}
	primero := "a"
	switch minusculas := strings.ToLower(numero); {
	case numero[0] >= '0' && numero[0] <= '9':
		primero = "1"
	case minusculas == "i" || len(numero) > 1:
		primero = "i"
	}
	if primero != "1" && numero != strings.ToLower(numero) {
		primero = strings.ToUpper(primero)
	}
	return delante + primero + detras
}

// Lo de aquí abajo es para el texto que se está escribiendo, antes de guardarlo: el motor hace una
// lista de lo que lleve delante un punto con su tabulador. Las posiciones son runas.

// PonerEnLista hace una lista de los párrafos de [desde, hasta), o de todos; con «no», deja de serlo.
// Devuelve el texto y dónde quedan esas dos posiciones.
func PonerEnLista(texto, lista string, desde, hasta int) (string, int, int) {
	out := string(conLista([]rune(texto), lista, desde, hasta))
	return out, conOtrosPuntos(texto, out, desde), conOtrosPuntos(texto, out, hasta)
}

// conOtrosPuntos es dónde queda esa posición del texto en el mismo con otros puntos: la que caía en
// uno, detrás del nuevo.
func conOtrosPuntos(antes, ahora string, en int) int {
	ini, nuevos := 0, strings.Split(ahora, "\n")
	for i, p := range strings.Split(antes, "\n") {
		largo, nuevo := utf8.RuneCountInString(p), utf8.RuneCountInString(nuevos[i])
		if en > largo {
			en, ini = en-largo-1, ini+nuevo+1
			continue
		}
		if p != nuevos[i] {
			_, quita := puntoDelante([]rune(p))
			en = nuevo - largo + max(en, quita)
		}
		return ini + en
	}
	return utf8.RuneCountInString(ahora)
}

// ListaDelTexto es cómo es la lista que hacen los párrafos de [desde, hasta), o todos: la viñeta, o el
// primero de sus números; vacío si no la hacen.
func ListaDelTexto(texto string, desde, hasta int) string {
	if hasta <= desde {
		return listaDe(texto)
	}
	var suyos []string
	ini := 0
	for p := range strings.SplitSeq(texto, "\n") {
		fin := ini + utf8.RuneCountInString(p)
		if ini < hasta && fin >= desde {
			suyos = append(suyos, p)
		}
		ini = fin + 1
	}
	return listaDe(strings.Join(suyos, "\n"))
}

// SeguirLaLista abre un párrafo en ese sitio de una lista, con el punto que toca, y los de detrás
// siguen la cuenta; en un elemento vacío, la acaba. Devuelve el texto y dónde queda el cursor, o false
// si ahí no hay ninguna.
func SeguirLaLista(texto string, en int) (string, int, bool) {
	rs := []rune(texto)
	en = min(en, len(rs))
	antes, ini := "", 0
	for i := slices.Index(rs[ini:en], '\n'); i >= 0; i = slices.Index(rs[ini:en], '\n') {
		antes, _ = puntoConTabulador(rs[ini : ini+i])
		ini += i + 1
	}
	fin := en + slices.Index(rs[en:], '\n')
	if fin < en {
		fin = len(rs)
	}
	que, largo := puntoConTabulador(rs[ini:fin])
	switch {
	case largo == 0 || en < ini+largo:
		return texto, en, false
	case strings.TrimSpace(string(rs[ini+largo:fin])) == "":
		return string(slices.Delete(rs, ini, fin)), ini, true
	}
	punto, k := enSuCuenta(que, antes)
	nuevo := "\n" + punto(k+1) + "\t"
	out := string(rs[:en]) + nuevo + string(rs[en:fin])
	detras := strings.SplitAfter(string(rs[fin:]), "\n")
	for i, p := range detras {
		if i == 0 {
			continue // el salto de línea
		}
		k++
		suyo, _ := puntoConTabulador([]rune(strings.TrimSuffix(p, "\n")))
		if suyo == "" || suyo != punto(k) {
			break
		}
		detras[i] = punto(k+1) + strings.TrimPrefix(p, suyo)
	}
	return out + strings.Join(detras, ""), en + utf8.RuneCountInString(nuevo), true
}

// puntoConTabulador es el punto de un párrafo, también el «2.1» de un apartado, y cuánto ocupa con su
// tabulador.
func puntoConTabulador(p []rune) (que string, largo int) {
	k := slices.Index(p, '\t')
	if k < 1 || !esPunto(string(p[:k])) {
		return "", 0
	}
	return string(p[:k]), k + 1
}

// enSuCuenta es cómo se cuenta la lista de ese punto y cuál es él. Una «i)» detrás de una «h)» es la
// novena letra, y no el primer número romano.
func enSuCuenta(que, antes string) (punto func(int) string, k int) {
	que, antes = strings.Trim(que, anchoCero), strings.Trim(antes, anchoCero)
	delante, numero, detras := partesDelPunto(que)
	if i := strings.LastIndexByte(numero, '.'); i >= 0 {
		if n, err := strconv.Atoi(numero[i+1:]); err == nil {
			return func(k int) string { return delante + numero[:i+1] + strconv.Itoa(k) + detras }, n
		}
	}
	lista := comoEsElPunto(que)
	if numero == "" || strings.Contains(numero, ".") {
		lista = que
	}
	letras := strings.NewReplacer("i", "a", "I", "A").Replace(lista)
	if k := cualDeLista(que, letras); lista != letras && k > 1 && cualDeLista(antes, letras) == k-1 {
		lista = letras
	}
	return func(k int) string { return puntoDeLista(lista, k) }, cualDeLista(que, lista)
}

// sangriaDeLista es lo que entran el primer renglón de ese párrafo y los demás si con el cambio empieza
// a ser el elemento de una lista, o deja de serlo: el que se hace con su tabulador cuelga de él, y al
// que se le quita su punto ya no le cuelga nada.
func (c *compositor) sangriaDeLista(ini, fin int, primero, resto float64) (float64, float64) {
	if c.alinear != alinearIzquierda && c.alinear != justificado {
		return primero, resto
	}
	n := c.deQueRenglon(ini, fin)
	era := n >= 0 && trasElPunto(c.b.renglones[n]) > 0
	que, largo := puntoDelante(c.nuevo[ini:fin])
	switch {
	case que == "" && era:
		return primero, primero
	case que != "" && !era && c.nuevo[ini+largo-1] == '\t':
		primero = min(primero, resto)
		em := c.b.em * c.escala
		sangria := emDeLista * em
		if c.celda && c.cabe > 0 && c.cabe-primero-sangria < 2.5*em {
			sangria = max(0.9*em, min(sangria, (c.cabe-primero)*0.35))
		}
		return primero, primero + sangria
	}
	return primero, resto
}
