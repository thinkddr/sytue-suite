// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Volver a componer un bloque de texto con otro texto, otra letra u otro ancho.
//
// El texto nuevo se compara con el de antes: las letras que siguen conservan su glifo, su
// kerning y su estilo, y las nuevas toman el de sus vecinas. Los renglones que no cambian se
// quedan como estaban; desde el primero que cambia se reparten las palabras otra vez, hasta
// que un renglón vuelve a empezar donde empezaba uno de antes.

// unidad es un carácter del texto de un bloque.
type unidad struct {
	r       rune
	renglon int
	letra   int  // en su renglón, o -1 si no es de ninguna: el espacio de una línea partida
	parte   int  // cuál de los caracteres de la letra es
	guion   bool // detrás tiene un guion que solo se pinta al final del renglón
}

// unidades son los caracteres del bloque y dónde empieza y acaba cada renglón, sin contar
// lo que lo une al siguiente. El guion con que uno enlazado sigue en otro se lee en el suyo.
func (b *bloqueDeTexto) unidades() (us []unidad, tramos [][2]int) {
	for i, r := range b.renglones {
		ini := len(us)
		ls := r.letras
		if r.sigue == saltoGuion && i < len(b.renglones)-1 {
			ls = ls[:len(ls)-1]
		}
		for j, l := range ls {
			for k, c := range []rune(l.texto) {
				if c == '\u00a0' {
					c = ' '
				}
				us = append(us, unidad{r: c, renglon: i, letra: j, parte: k})
			}
		}
		acaba := len(us)
		tramos = append(tramos, [2]int{ini, acaba})
		if i == len(b.renglones)-1 {
			break
		}
		switch r.sigue {
		case saltoDuro:
			us = append(us, unidad{r: '\n', renglon: i, letra: -1})
		case saltoGuion:
			if acaba > ini {
				us[acaba-1].guion = true
			}
		case saltoSuave:
			siguiente := textoDeLetras(b.renglones[i+1].letras)
			if acaba > ini && hayEspacioEntre(string(us[acaba-1].r), siguiente) && !trasGuion(textoDeLetras(ls), siguiente) {
				us = append(us, unidad{r: ' ', renglon: i, letra: -1})
			}
		}
	}
	return us, tramos
}

func textoDeUnidades(us []unidad) string {
	var b strings.Builder
	for _, u := range us {
		b.WriteRune(u.r)
	}
	return b.String()
}

// limpiarTexto deja lo que se puede escribir: sin controles, y con las letras compuestas.
func limpiarTexto(s string) []rune {
	s = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\u2028", "\n", "\u2029", "\n", "\u00a0", " ").Replace(s)
	return slices.DeleteFunc([]rune(norm.NFC.String(s)), func(r rune) bool {
		return r != '\n' && r != '\t' && (unicode.IsControl(r) || r == '\u200b' || r == '\ufeff' || r == '\u00ad' || r == unicode.ReplacementChar)
	})
}

// --- Qué cambia -------------------------------------------------------------------

// maxPalabrasComparadas acota la comparación palabra a palabra de lo que cambia; con más, se
// toma por un solo cambio.
const maxPalabrasComparadas = 1500

// casarTexto dice de qué unidad de antes viene cada carácter nuevo, o -1, y de cuál toma el
// estilo si es nuevo.
func casarTexto(antes []unidad, nuevo []rune) (viene, estilo []int) {
	viene, estilo = make([]int, len(nuevo)), make([]int, len(nuevo))
	todo := make([]rune, len(antes))
	for i, u := range antes {
		todo[i] = u.r
	}
	ini, igual := loDeLosLados(todo, nuevo)
	// Por palabras enteras: «cuatro» no deja de ser la de antes porque ahora acabe en «cinco».
	for ini > 0 && (enPalabra(todo, ini) || enPalabra(nuevo, ini)) {
		ini--
	}
	for igual > 0 && (enPalabra(todo, len(todo)-igual) || enPalabra(nuevo, len(nuevo)-igual)) {
		igual--
	}
	finA, finN := len(antes)-igual, len(nuevo)-igual
	for i := range ini {
		viene[i] = i
	}
	for i := range igual {
		viene[finN+i] = finA + i
	}
	viejo := todo[ini:finA]
	pv, pn := palabrasDe(viejo), palabrasDe(nuevo[ini:finN])
	cambio := func(a0, a1, n0, n1 int) { // dentro de lo que cambia, lo que sigue igual por los lados
		delante, detras := loDeLosLados(viejo[a0:a1], nuevo[ini+n0:ini+n1])
		for i := range delante {
			viene[ini+n0+i] = ini + a0 + i
		}
		for i := range detras {
			viene[ini+n1-1-i] = ini + a1 - 1 - i
		}
		a0, n0, a1, n1 = a0+delante, n0+delante, a1-detras, n1-detras
		como := ini + a0 // lo que sustituye, o lo de delante
		if a0 == a1 && (como > 0 && antes[como-1].r != '\n' || como == len(antes)) {
			como--
		}
		for n := n0; n < n1; n++ {
			viene[ini+n], estilo[ini+n] = -1, como
		}
	}
	a0, n0 := 0, 0
	for _, par := range palabrasComunes(viejo, nuevo[ini:finN], pv, pn) {
		a, n := pv[par[0]], pn[par[1]]
		cambio(a0, a[0], n0, n[0])
		for i := range a[1] - a[0] {
			viene[ini+n[0]+i] = ini + a[0] + i
		}
		a0, n0 = a[1], n[1]
	}
	cambio(a0, len(viejo), n0, finN-ini)
	return viene, estilo
}

// loDeLosLados es cuánto sigue igual al principio y al final.
func loDeLosLados(antes, nuevo []rune) (delante, detras int) {
	n := min(len(antes), len(nuevo))
	for delante < n && antes[delante] == nuevo[delante] {
		delante++
	}
	for detras < n-delante && antes[len(antes)-1-detras] == nuevo[len(nuevo)-1-detras] {
		detras++
	}
	return delante, detras
}

func deUnaPalabra(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) }

// enPalabra dice si por ahí se partiría una palabra.
func enPalabra(rs []rune, i int) bool {
	return i > 0 && i < len(rs) && deUnaPalabra(rs[i-1]) && deUnaPalabra(rs[i])
}

// palabrasDe parte un texto en palabras y en lo que hay entre ellas, carácter a carácter.
func palabrasDe(rs []rune) [][2]int {
	var out [][2]int
	for i := 0; i < len(rs); {
		j := i + 1
		for j < len(rs) && deUnaPalabra(rs[i]) && deUnaPalabra(rs[j]) {
			j++
		}
		out = append(out, [2]int{i, j})
		i = j
	}
	return out
}

// palabrasComunes es la subsecuencia común más larga, contada en letras.
func palabrasComunes(a, b []rune, pa, pb [][2]int) [][2]int {
	n, m := len(pa), len(pb)
	if n == 0 || m == 0 || n > maxPalabrasComparadas || m > maxPalabrasComparadas {
		return nil
	}
	iguales := func(i, j int) bool { return slices.Equal(a[pa[i][0]:pa[i][1]], b[pb[j][0]:pb[j][1]]) }
	largo := make([]int32, (n+1)*(m+1))
	en := func(i, j int) *int32 { return &largo[i*(m+1)+j] }
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			v := max(*en(i+1, j), *en(i, j+1))
			if iguales(i, j) {
				peso := int32(2 * (pa[i][1] - pa[i][0])) //nolint:gosec // G115: una palabra cabe
				if !unicode.IsLetter(a[pa[i][0]]) && !unicode.IsDigit(a[pa[i][0]]) {
					peso = 1
				}
				v = max(v, *en(i+1, j+1)+peso)
			}
			*en(i, j) = v
		}
	}
	var out [][2]int
	for i, j := 0, 0; i < n && j < m; {
		switch {
		case *en(i, j) == *en(i+1, j):
			i++
		case *en(i, j) == *en(i, j+1):
			j++
		default:
			out = append(out, [2]int{i, j})
			i++
			j++
		}
	}
	return out
}

// --- Componer ---------------------------------------------------------------------

// renglonNuevo es un renglón del bloque compuesto: uno de antes, movido o no, o letras.
type renglonNuevo struct {
	deAntes int // cuál de los de antes es, tal cual, o -1
	letras  []letraPuesta
	a, b    float64
	extra   float64 // lo que se suma a cada espacio
	hasta   float64
	// viene es el renglón de antes de su primera letra, o -1: en su sitio se escribe.
	viene int
	guion bool  // acaba en uno que no es del texto
	sigue salto // cómo sigue en el siguiente
	// caja es, en una cadena, en cuál de sus bloques queda, y enCaja, cuál de sus renglones es.
	caja, enCaja int
}

// compositor reparte el texto nuevo de un bloque en renglones.
type compositor struct {
	b *bloqueDeTexto
	c *contextoFuente
	// cambio es el estilo que toman los caracteres de esas zonas, y escala, lo que crece el
	// bloque entero.
	cambio    cambioDeEstilo
	zonas     [][2]int
	escala    float64
	todo      bool // nada se queda como estaba
	otroAncho bool // ni se parte por donde se partía
	// izquierda y ancho son los de la columna, y cabe, lo que puede ocupar un renglón, que en
	// un texto suelto llega hasta el borde de la hoja.
	izquierda, ancho, cabe      float64
	suelto, guardarAncho, celda bool
	alinear                     string
	resto                       float64 // lo que entran los renglones del párrafo, menos el primero
	otraSangria                 bool    // y ya no es lo que entraban
	espaciado                   espaciadoDeBloque
	palabras                    float64 // lo que tenía de más un espacio
	entero                      bool    // el cambio es de todo el texto
	desde                       int     // el primer renglón del párrafo
	// cajas son los bloques de una cadena, que se compone entera, y abierta, en cuál se está
	// (pdftextocadena.go).
	cajas   []cajaDeCadena
	abierta int

	antes  []unidad
	tramos [][2]int
	nuevo  []rune
	viene  []int
	estilo []int

	out []renglonNuevo
}

// trozoDeRenglon es lo que no se parte: una palabra o un espacio.
type trozoDeRenglon struct {
	ini, fin int // en el texto nuevo
	letras   []letraPuesta
	ancho    float64
	espacio  bool
	guion    *letraPuesta // el que lleva si el renglón acaba en él
}

func (c *compositor) componer() error {
	c.sinIlegiblesNuevas()
	inicio := 0
	for i := 0; i <= len(c.nuevo); i++ {
		if i == len(c.nuevo) || c.nuevo[i] == '\n' {
			desde := len(c.out)
			if err := c.parrafo(inicio, i); err != nil {
				return err
			}
			for k := desde; k < len(c.out)-1; k++ {
				if c.out[k].sigue = saltoSuave; c.out[k].guion {
					c.out[k].sigue = saltoGuion
				}
			}
			inicio = i + 1
		}
	}
	return nil
}

// sinIlegiblesNuevas quita las marcas de glifo ilegible que no son de ninguno de antes.
func (c *compositor) sinIlegiblesNuevas() {
	n, quitadas := 0, 0
	zonas := slices.Clone(c.zonas)
	for i := range len(c.nuevo) + 1 {
		for k, z := range c.zonas { // corren lo que se haya quitado delante
			if z[0] == i {
				zonas[k][0] -= quitadas
			}
			if z[1] == i {
				zonas[k][1] -= quitadas
			}
		}
		if i == len(c.nuevo) {
			break
		}
		r := c.nuevo[i]
		if string(r) == letraIlegible && c.viene[i] < 0 {
			quitadas++
			continue
		}
		c.nuevo[n], c.viene[n], c.estilo[n] = r, c.viene[i], c.estilo[i]
		n++
	}
	c.nuevo, c.viene, c.estilo, c.zonas = c.nuevo[:n], c.viene[:n], c.estilo[:n], zonas
}

// sangrias es cuánto entran el primer renglón del párrafo que empieza en ese carácter y los
// demás: como el suyo o, si es nuevo, como el anterior.
func (c *compositor) sangrias(ini, fin int) (primero, resto float64) {
	n := c.deQueRenglon(ini, fin)
	if n < 0 || c.alinear != alinearIzquierda && c.alinear != justificado {
		return 0, 0
	}
	primero, resto = c.b.sangrias(n)
	return primero * c.escala, resto * c.escala
}

// deQueRenglon es el primero del párrafo de antes de donde sale ese, o el anterior; -1 si no había.
func (c *compositor) deQueRenglon(ini, fin int) int {
	if len(c.b.renglones) == 0 {
		return -1
	}
	de := 0
	if i := slices.IndexFunc(c.viene[ini:fin], func(u int) bool { return u >= 0 }); i >= 0 {
		de = c.viene[ini+i]
	} else {
		for i := ini - 1; i >= 0 && de == 0; i-- {
			de = max(0, c.viene[i])
		}
	}
	n := c.antes[de].renglon
	for n > 0 && c.b.renglones[n-1].sigue != saltoDuro {
		n--
	}
	return n
}

// sangrias son las del párrafo de ese renglón.
func (b *bloqueDeTexto) sangrias(n int) (primero, resto float64) {
	for n > 0 && b.renglones[n-1].sigue != saltoDuro {
		n--
	}
	r := b.renglones[n]
	primero = r.a - b.izquierda
	switch d := trasElPunto(r); {
	case r.sigue != saltoDuro && n+1 < len(b.renglones):
		return primero, b.renglones[n+1].a - b.izquierda
	case d > 0:
		return primero, primero + d
	}
	// De uno solo no se sabe: como los que empiezan donde él.
	for i, q := range b.renglones[:len(b.renglones)-1] {
		if q.sigue != saltoDuro && (i == 0 || b.renglones[i-1].sigue == saltoDuro) && math.Abs(q.a-r.a) <= emMismoBorde*b.em {
			return primero, b.renglones[i+1].a - b.izquierda
		}
	}
	return primero, primero
}

func (c *compositor) parrafo(ini, fin int) error {
	c.desde = len(c.out)
	c.abrirLaSiguiente(0)
	primero, resto := c.sangrias(ini, fin)
	antes := resto - primero
	primero, resto = c.sangriaDeLista(ini, fin, primero, resto)
	c.otraSangria = resto-primero != antes
	c.resto = resto - primero
	desde := c.desde
	entra := func() float64 {
		if len(c.out) == desde {
			return primero
		}
		return resto
	}
	if ini == fin {
		c.poner(renglonNuevo{deAntes: -1, a: c.izquierda, hasta: c.izquierda, viene: -1})
		return nil
	}
	for i := ini; i < fin; {
		if n, sigue := c.seguido(i, fin); n >= 0 && c.intacto(i, n) && c.vaIgual(n) {
			r := c.b.renglones[n]
			c.poner(renglonNuevo{deAntes: n, a: r.a, hasta: r.hasta, viene: n, guion: r.sigue == saltoGuion})
			i = sigue
			continue
		}
		sube := false
		if len(c.out) > desde {
			var j int
			if j, sube = c.cabeEnElDeAntes(i, fin, len(c.out)-1 == desde, primero, resto); sube {
				c.out = c.out[:len(c.out)-1]
				i = j
			}
		}
		sigue, err := c.renglon(i, fin, entra(), sube)
		if err != nil {
			return err
		}
		i = sigue
	}
	return nil
}

// intacto dice si el renglón n, que viene entero desde ese carácter, se queda como estaba.
func (c *compositor) intacto(i, n int) bool {
	t := c.tramos[n]
	return !c.todo && !c.otraSangria && (!c.cambio.hay() || !slices.ContainsFunc(c.zonas, func(z [2]int) bool { return i < z[1] && i+t[1]-t[0] > z[0] }))
}

// seguido dice si desde ese carácter viene entero un renglón de antes, cuál, y dónde sigue el
// texto detrás de él.
func (c *compositor) seguido(i, fin int) (int, int) {
	if c.viene[i] < 0 {
		return -1, 0
	}
	u := c.viene[i]
	n := c.antes[u].renglon
	t := c.tramos[n]
	if t[0] != u || i+t[1]-t[0] > fin {
		return -1, 0
	}
	for k := range t[1] - t[0] {
		if c.viene[i+k] != u+k {
			return -1, 0
		}
	}
	j := i + t[1] - t[0]
	if j == fin {
		return n, j
	}
	if c.viene[j] != t[1] {
		return -1, 0
	}
	if c.antes[t[1]].renglon == n { // lo que lo une al siguiente
		j++
	}
	return n, j
}

// cabeEnElDeAntes dice si la primera palabra de lo que cambia cabe ahora al final del renglón
// anterior, que es uno de los de antes, y desde dónde habría que volver a componerlo.
func (c *compositor) cabeEnElDeAntes(i, fin int, elPrimero bool, primero, resto float64) (int, bool) {
	ult := c.out[len(c.out)-1]
	if ult.deAntes < 0 || c.suelto {
		return 0, false
	}
	c.abrir(ult.caja)
	t := c.tramos[ult.deAntes]
	desde := i
	for desde > 0 && c.viene[desde-1] >= t[0] {
		desde--
	}
	trozos, err := c.trozos(desde, fin)
	if err != nil {
		return 0, false
	}
	entra := resto
	if elPrimero {
		entra = primero
	}
	ancho := 0.0
	cambia := false
	for _, z := range trozos {
		ancho += z.ancho
		if z.fin > i && !z.espacio {
			for k := z.ini; k < z.fin; k++ {
				cambia = cambia || c.viene[k] < 0 || k > z.ini && c.viene[k] != c.viene[k-1]+1
			}
			return desde, cambia && ancho <= c.cabe-entra
		}
	}
	return 0, false
}

// trozos parte en palabras y espacios lo que va de ini a fin, con la letra de cada carácter.
func (c *compositor) trozos(ini, fin int) ([]trozoDeRenglon, error) {
	var out []trozoDeRenglon
	for i := ini; i < fin; {
		j := i + 1
		espacio := c.nuevo[i] == ' '
		for !espacio && j < fin && c.nuevo[j] != ' ' && !c.partible(i, j) {
			j++
		}
		ls, err := c.letrasDe(i, j)
		if err != nil {
			return nil, err
		}
		if i == ini {
			c.tabular(ls)
		}
		z := trozoDeRenglon{ini: i, fin: j, letras: ls, espacio: espacio, guion: c.guion(j - 1)}
		for _, l := range ls {
			z.ancho += l.ancho + l.tras
		}
		out = append(out, z)
		i = j
	}
	return out, nil
}

// tabular coloca lo que va detrás del punto de una lista donde estaba, si el punto cabe.
func (c *compositor) tabular(ls []letraPuesta) {
	en := 0.0
	for i, l := range ls {
		if l.esTabulador() {
			ls[i].ancho, ls[i].tras = max(l.parada-en, 0.25*c.b.em*c.escala), 0
		}
		en += ls[i].ancho + ls[i].tras
	}
}

// partible dice si el renglón se puede partir entre esos dos caracteres sin espacio: tras un
// guion, donde ya se partía una palabra, o en una escritura que no separa las palabras.
func (c *compositor) partible(ini, j int) bool {
	antes, r := c.nuevo[j-1], c.nuevo[j]
	if sinEspaciosEntrePalabras(string(antes)) || sinEspaciosEntrePalabras(string(r)) {
		return !strings.ContainsRune("、。，．：；！？）」』】〕,.:;!?)", r) && !strings.ContainsRune("（「『【〔(", antes)
	}
	if u := c.viene[j-1]; u >= 0 && c.viene[j] == u+1 && (c.antes[u].guion || c.antes[u].renglon != c.antes[u+1].renglon) {
		return true
	}
	return (antes == '-' || antes == '\u2010') && j-1 > ini && unicode.IsLetter(r)
}

// guion es la letra del guion que tenía detrás ese carácter, si partía la palabra.
func (c *compositor) guion(i int) *letraPuesta {
	u := c.viene[i]
	if u < 0 || !c.antes[u].guion || i+1 >= len(c.nuevo) || c.viene[i+1] != u+1 {
		return nil
	}
	ls := c.b.renglones[c.antes[u].renglon].letras
	g := ls[len(ls)-1]
	if !c.cambia(i) {
		return &g
	}
	suya := c.cambio.conSuLetra(g.estilo)
	if g = c.cambio.letra(g, false); suya {
		return &g
	}
	nueva, err := c.c.letraNueva('-', g.estilo)
	if err != nil {
		return nil
	}
	nueva.base, nueva.rayas = g.base, g.rayas
	return &nueva
}

// renglon compone uno desde ese carácter y dice dónde sigue. Con sube, no se parte por donde se
// partía: le cabe algo del siguiente.
func (c *compositor) renglon(i, fin int, entra float64, sube bool) (int, error) {
	c.abrirLaSiguiente(0)
	r, sigue, err := c.compuesto(i, fin, entra, sube)
	if err == nil && c.abrirLaSiguiente(c.emDe(r)) { // con esa letra ya no cabe en su bloque
		r, sigue, err = c.compuesto(i, fin, entra, sube)
	}
	if err != nil {
		return 0, err
	}
	c.poner(r)
	return sigue, nil
}

func (c *compositor) compuesto(i, fin int, entra float64, sube bool) (renglonNuevo, int, error) {
	trozos, err := c.trozos(i, fin)
	if err != nil {
		return renglonNuevo{}, 0, err
	}
	cabe := c.cabe - entra
	n, guion := hastaDonde(trozos, cabe, c.alinear == justificado)
	alBorde := false
	if k, r := c.comoAntes(i, fin, trozos); k > 0 && !sube {
		n, guion = k, trozos[k-1].guion != nil
		alBorde = c.derechaDe(r)-c.b.renglones[r].hasta <= emMismoBorde*c.b.em // el párrafo sigue en otra parte
	}
	if n == 0 { // ni la primera palabra: se parte por donde llegue
		for trozos[n].espacio {
			n++
		}
		trozos[n] = partida(trozos[n], cabe)
		n++
	}
	var ls []letraPuesta
	for _, z := range trozos[:n] {
		ls = append(ls, z.letras...)
	}
	if guion {
		ls = append(ls, *trozos[n-1].guion)
	}
	// Los espacios por los que se parte no se pintan.
	sigue := trozos[n-1].fin
	for sigue < fin && c.nuevo[sigue] == ' ' {
		sigue++
	}
	for len(ls) > 0 && ls[len(ls)-1].esEspacio() && sigue < fin {
		ls = ls[:len(ls)-1]
	}
	ancho := 0.0
	for k, l := range ls {
		if k == len(ls)-1 {
			ls[k].tras, l.tras = 0, 0
		}
		ancho += l.ancho + l.tras
	}
	r := renglonNuevo{deAntes: -1, letras: ls, viene: c.renglonDe(i, sigue), guion: guion}
	c.colocar(&r, ancho, entra, sigue < fin || alBorde)
	return r, sigue, nil
}

// comoAntes dice cuántos trozos hacen un renglón de antes que sigue entero, para partirlo
// por donde estaba, y cuál es; cero si no es el caso.
func (c *compositor) comoAntes(i, fin int, trozos []trozoDeRenglon) (cuantos, renglon int) {
	if c.otroAncho || c.otraSangria {
		return 0, 0
	}
	n, _ := c.seguido(i, fin)
	if n < 0 || c.otraColumna(n) {
		return 0, 0
	}
	acaba := i + c.tramos[n][1] - c.tramos[n][0]
	return 1 + slices.IndexFunc(trozos, func(z trozoDeRenglon) bool { return z.fin == acaba }), n
}

// Lo que puede encoger el espacio de un renglón justificado, y lo que le cuesta crecer, en
// partes de su ancho.
const (
	encogeEspacio = 0.3
	creceEspacio  = 0.5
)

// hastaDonde dice cuántos trozos caben, y si detrás del último hace falta su guion. Cero si
// no cabe ni la primera palabra.
func hastaDonde(trozos []trozoDeRenglon, cabe float64, encoge bool) (n int, guion bool) {
	const holgura = 1e-6
	ancho, blancos, palabras := 0.0, 0.0, 0
	falta, blancosDelCorte := 0.0, 0.0
	for k, z := range trozos {
		if z.espacio {
			ancho += z.ancho
			blancos += z.ancho
			continue
		}
		if palabras > 0 {
			blanco, g := 0.0, 0.0
			if trozos[k-1].espacio {
				blanco = trozos[k-1].ancho
			}
			if trozos[k-1].guion != nil {
				g = trozos[k-1].guion.ancho
			}
			if acaba := ancho - blanco + g; acaba <= cabe+holgura { // el espacio del corte no se pinta
				n, guion = k, g > 0
				falta, blancosDelCorte = cabe-acaba, blancos-blanco
			}
		}
		ancho += z.ancho
		palabras++
		if ancho <= cabe+holgura {
			continue
		}
		acaba := k+1 == len(trozos) || trozos[k+1].espacio
		if sobra := ancho - cabe; encoge && acaba && n > 0 && sobra <= encogeEspacio*blancos &&
			sobra/encogeEspacio*blancosDelCorte <= falta/creceEspacio*blancos {
			return k + 1, false
		}
		return n, guion
	}
	return len(trozos), false
}

// partida es el principio de una palabra más larga que el renglón entero.
func partida(z trozoDeRenglon, cabe float64) trozoDeRenglon {
	ancho, caracteres := 0.0, 0
	trasTab := trasElTabulador(z.letras)
	for k, l := range z.letras {
		if k > trasTab && !l.pegada && ancho+l.ancho > cabe {
			z.letras, z.ancho, z.fin, z.guion = z.letras[:k], ancho, z.ini+caracteres, nil
			return z
		}
		ancho += l.ancho + l.tras
		caracteres += len([]rune(l.texto))
	}
	return z
}

func (c *compositor) renglonDe(ini, fin int) int {
	for i := ini; i < fin; i++ {
		if c.viene[i] >= 0 {
			return c.antes[c.viene[i]].renglon
		}
	}
	return -1
}

// marcaDeRenglon envuelve cada renglón compuesto y apunta lo que al leerlo otra vez no se sabría:
// cómo se alinea, y cómo sigue en él el de antes (Viene) y él en el siguiente (Sigue).
const marcaDeRenglon = "SytueTexto"

// Un renglón solo que no va centrado ni a la derecha se lee como lo que es: no la lleva.
func (c *compositor) marca(i int) string {
	ancho := c.anchoApuntado()
	cuerpo := c.cuerpoApuntado(c.out[i])
	if c.b.bloque == 0 && len(c.out) == 1 && c.alinear != alinearCentro && c.alinear != alinearDerecha && ancho == 0 && cuerpo == 0 {
		return ""
	}
	a := apunteDeRenglon{
		alinear: c.alinear, viene: sinSalto, sigue: sinSalto, bloque: c.b.bloque, renglon: int64(i),
		ancho: ancho, cuerpo: cuerpo,
	}
	if i > 0 {
		a.viene = int(c.out[i-1].sigue)
	}
	if i+1 < len(c.out) {
		a.sigue = int(c.out[i].sigue)
	}
	a.espaciado, a.em = c.suyo(c.out[i]), c.emDe(c.out[i])
	c.apuntarCaja(i, &a)
	return a.marca()
}

// anchoApuntado es el de la columna si hay que recordarlo para que quitar una lista no la estreche.
func (c *compositor) anchoApuntado() float64 {
	if !c.guardarAncho || c.suelto || c.cajas != nil || c.ancho <= 0 {
		return 0
	}
	maxAncho := 0.0
	for _, r := range c.out {
		hasta := r.hasta
		if r.deAntes >= 0 {
			hasta = c.b.renglones[r.deAntes].hasta
		}
		maxAncho = max(maxAncho, hasta-c.izquierda)
	}
	if c.ancho > maxAncho+0.01*c.b.em {
		return c.ancho
	}
	return 0
}

// cuerpoApuntado es la relación entre el cuerpo del bloque y el del renglón cuando todo va subido o
// bajado con Ts: así se vuelve a leer con su tamaño original y su subida.
func (c *compositor) cuerpoApuntado(r renglonNuevo) float64 {
	if c.cajas != nil {
		return 0
	}
	em := c.emDe(r)
	if em <= 0 {
		return 0
	}
	ls := r.letras
	if r.deAntes >= 0 {
		ls = c.b.renglones[r.deAntes].letras
	}
	hay := false
	for _, l := range ls {
		if l.esEspacio() {
			continue
		}
		if math.Abs(l.estilo.ts*l.estilo.lin[3]) <= 0.05*em {
			return 0
		}
		hay = true
	}
	if !hay {
		return 0
	}
	orig := c.b.em * c.escala
	if c.cambio.em > 0 && c.cambio.solo && c.cambio.posicion != "" && c.cambio.posicion != posicionNormal {
		orig = c.cambio.em
	}
	if orig > em*1.01 {
		return orig / em
	}
	return 0
}

// apuntado es lo de la marca del renglón, y qué operador la abre.
func (r *renglonDeTexto) apuntado() (k int, props pdfDict) { return r.ops[0].apuntado() }

func (x *textoMostrado) apuntado() (k int, props pdfDict) {
	for _, m := range slices.Backward(x.marcas) {
		if o := x.nivel.ops[m]; o.op == "BDC" && o.nombre(0) == marcaDeRenglon {
			_, props = x.nivel.d.propiedadesDeMarca(x.nivel.recursos, o.operandos)
			return m, props
		}
	}
	return -1, nil
}

// apuntadoComoSigue es cómo sigue r en s, si está apuntado.
func apuntadoComoSigue(r, s *renglonDeTexto) (salto, bool) {
	_, deUno := r.apuntado()
	n, hay := comoEntero(deUno["Sigue"])
	if !hay {
		_, delOtro := s.apuntado()
		n, hay = comoEntero(delOtro["Viene"])
	}
	como := salto(n)
	if como == saltoGuion && !acabaEnGuion(textoDeLetras(r.letras), textoDeLetras(s.letras)) {
		como = saltoSuave
	}
	return como, hay && como >= saltoDuro && como <= saltoGuion
}

// colocar alinea un renglón de ese ancho. Partido, el justificado llega hasta el borde.
func (c *compositor) colocar(r *renglonNuevo, ancho, entra float64, partido bool) {
	r.a = c.izquierda + entra
	switch c.alinear {
	case alinearDerecha:
		r.a = c.izquierda + c.ancho - ancho
	case alinearCentro:
		r.a = c.izquierda + (c.ancho-ancho)/2
	case justificado:
		espacios, blancos := 0, 0.0
		for _, l := range r.letras {
			if l.esEspacio() {
				espacios++
				blancos += l.ancho
			}
		}
		if falta := c.ancho - entra - ancho; espacios > 0 && (partido && falta > 0 || falta < 0 && -falta < blancos/2) {
			r.extra = falta / float64(espacios)
			ancho += falta
		}
	}
	r.hasta = r.a + ancho
}

// poner lo añade debajo del último.
func (c *compositor) poner(r renglonNuevo) {
	n := len(c.out)
	b := c.b
	switch m := len(b.renglones); {
	case c.cajas != nil:
		r.caja, r.enCaja, r.b = c.siguiente(c.emDe(r))
	case c.espaciado.entre != 0 && n > 0:
		if r.b = c.out[n-1].b - c.espaciado.entre; n == c.desde {
			r.b -= c.espaciado.parrafos
		}
	case m == 0:
		r.b = -float64(n) * b.interlineado * c.escala
	case n < m:
		r.b = b.renglones[0].b - (b.renglones[0].b-b.renglones[n].b)*c.escala
	default:
		r.b = b.renglones[0].b - (b.renglones[0].b-b.renglones[m-1].b+float64(n-m+1)*b.interlineado)*c.escala
	}
	c.out = append(c.out, r)
}

// letrasDe son las de esos caracteres: las de antes, si están enteras y con su estilo, y si
// no, otras.
func (c *compositor) letrasDe(ini, fin int) ([]letraPuesta, error) {
	var out []letraPuesta
	for i := ini; i < fin; {
		u := c.viene[i]
		if c.nuevo[i] == '\t' {
			out = append(out, c.tabulador(i))
			i++
			continue
		}
		if u >= 0 && c.antes[u].letra >= 0 && c.antes[u].parte == 0 {
			ls := c.b.renglones[c.antes[u].renglon].letras
			l := ls[c.antes[u].letra]
			n := len([]rune(l.texto))
			entera := i+n <= fin
			for k := 1; k < n && entera; k++ {
				entera = c.viene[i+k] == u+k
			}
			if entera && (!c.cambia(i) || c.cambio.conSuLetra(l.estilo)) {
				seguida := i+n < len(c.nuevo) && c.viene[i+n] == u+n && u+n < len(c.antes) && c.antes[u+n].letra >= 0 &&
					c.cambia(i) == c.cambia(i+n)
				desde := len(out)
				out = c.conservar(out, ls, c.antes[u].letra, seguida)
				for k := desde; k < len(out) && c.cambia(i); k++ {
					out[k] = c.cambiada(out[k], k+1 < len(out))
				}
				i += n
				continue
			}
		}
		de := u
		if u < 0 {
			de = c.estilo[i]
		}
		estilo, base, rayas := c.estiloEn(de, c.cambia(i))
		l, err := c.c.letraNueva(c.nuevo[i], estilo)
		if err != nil {
			return nil, err
		}
		if l.esEspacio() {
			l = c.espacioNuevo(l, c.cambia(i))
		} else {
			l.tras += c.ajuste(estilo)
		}
		l.base, l.rayas = base, rayas
		out = append(out, l)
		i++
	}
	return c.c.conLaMisma(out), nil
}

// tabulador es el hueco de detrás del punto de una lista: el que había o, en un elemento
// nuevo, como los de los demás.
func (c *compositor) tabulador(i int) letraPuesta {
	if u := c.viene[i]; u >= 0 && c.antes[u].letra >= 0 {
		l := c.b.renglones[c.antes[u].renglon].letras[c.antes[u].letra]
		if c.cambia(i) {
			l = c.cambio.letra(l, false)
		}
		return l
	}
	e, _, _ := c.estiloEn(c.estilo[i], c.cambia(i))
	return letraPuesta{texto: "\t", clase: letraHueco, ancho: 0.25 * e.em(), parada: c.resto, estilo: e}
}

// conservar añade una letra de antes, con las que van pegadas a ella.
func (c *compositor) conservar(out, ls []letraPuesta, j int, seguida bool) []letraPuesta {
	l := ls[j]
	if l.esEspacio() {
		return append(out, c.espacio(l, l.estilo))
	}
	out = append(out, l)
	en, acaba := l.ancho, l.ancho // el punto en que va, y lo más lejos que llega el grupo
	for k := j + 1; k < len(ls) && ls[k].pegada; k++ {
		en += ls[k-1].tras + ls[k].ancho
		acaba = max(acaba, en)
		out = append(out, ls[k])
	}
	if ult := &out[len(out)-1]; !seguida || math.Abs(en+ult.tras-acaba) > emHuecoLinea*l.estilo.em() {
		ult.tras = acaba - en + c.ajuste(ult.estilo)
	}
	return out
}

// espacio le da a uno su ancho natural, si el que tenía era para llenar su renglón.
func (c *compositor) espacio(l letraPuesta, e *estiloDeTexto) letraPuesta {
	if l.esTabulador() || c.alinear != justificado && c.b.alinear != justificado && l.ancho+l.tras > 0 {
		return l
	}
	if c.palabras != 0 {
		return c.espacioNuevo(l, false)
	}
	l.tras = 0
	if l.clase != letraHueco {
		l.ancho = e.avance(l.mil)
	} else if l.ancho < emHuecoLinea*c.b.em || c.b.em == 0 {
		l.ancho = max(c.b.hueco, 0.2*c.b.em)
	}
	return l
}

func (c *compositor) cambia(i int) bool {
	return c.cambio.hay() && slices.ContainsFunc(c.zonas, func(z [2]int) bool { return i >= z[0] && i < z[1] })
}

// estiloEn es el de una unidad de antes, ya cambiado si hace falta, lo que sube y sus rayas.
func (c *compositor) estiloEn(u int, cambia bool) (e *estiloDeTexto, base float64, rayas []rayaDeLetra) {
	e = c.b.dominante
	if u >= 0 && u < len(c.antes) {
		r := c.b.renglones[c.antes[u].renglon]
		j := c.antes[u].letra
		if j < 0 {
			j = len(r.letras) - 1
		}
		e, base, rayas = r.letras[j].estilo, r.letras[j].base, r.letras[j].rayas
		if c.antes[u].letra < 0 && u+1 < len(c.antes) && c.antes[u+1].letra >= 0 { // la raya llega al siguiente, o no llega
			rayas = lasDeLosDos(rayas, c.b.renglones[c.antes[u+1].renglon].letras[c.antes[u+1].letra])
		}
	}
	if !cambia {
		return e, base, rayas
	}
	l := c.cambio.letra(letraPuesta{estilo: e, base: base, rayas: rayas, clase: letraHueco}, false)
	return l.estilo, l.base, l.rayas
}

// --- Otro estilo ------------------------------------------------------------------

// cambioDeEstilo es lo que cambia en la letra de un texto.
type cambioDeEstilo struct {
	escala  float64 // lo que crece; cero, nada
	tamano  float64 // el que toma, en vez de crecer
	color   *[3]float64
	negrita *bool
	cursiva *bool
	familia string

	subrayado, tachado *bool
	// posicion es lo que se les hace a las letras, y base, lo que suben entonces las de esta copia
	// (para). em es el cuerpo del bloque.
	posicion string
	base     *float64
	solo     bool // no hay más texto que el que sube
	em       float64
	copias   [2]*cambioDeEstilo
	// Lo que separa las letras y las palabras, en puntos, y lo anchas que van, en tanto por ciento.
	letras, palabras *float64
	ancho            float64
	// ajustes es lo que las separaba ya el TJ, y ajustados, lo que las separa con el estilo nuevo.
	ajustes, ajustados map[*estiloDeTexto]float64
	// parecida da la fuente de la página que va con ese estilo, si tiene todas las letras.
	parecida func(e *estiloDeTexto, negrita, cursiva bool) (pdfName, *fuentePDF)
	hechos   map[*estiloDeTexto]*estiloDeTexto
}

const (
	familiaSans   = "sans"
	familiaRemate = "remate"
)

func (c *cambioDeEstilo) hay() bool {
	return c.escala != 0 || c.tamano != 0 || c.color != nil || c.negrita != nil || c.cursiva != nil || c.familia != "" ||
		c.letras != nil || c.palabras != nil || c.ancho != 0 || c.posicion != "" || c.deRayas()
}

func (c *cambioDeEstilo) factor(e *estiloDeTexto) float64 {
	switch {
	case c.tamano != 0:
		return c.tamano / e.em()
	case c.escala != 0:
		return c.escala
	}
	return 1
}

// conSuLetra dice si ese estilo sigue con la misma fuente.
func (c *cambioDeEstilo) conSuLetra(e *estiloDeTexto) bool {
	otro := c.estilo(e)
	return otro.fuente == e.fuente && otro.reserva == e.reserva
}

func (c *cambioDeEstilo) estilo(e *estiloDeTexto) *estiloDeTexto {
	if otro := c.hechos[e]; otro != nil {
		return otro
	}
	otro := *e
	f := c.factor(e)
	if otro.tam, otro.ts = e.tam*f, e.ts*f; c.base != nil {
		if c.solo && *c.base != 0 && otro.lin[3] != 0 {
			otro.ts = *c.base / otro.lin[3]
		} else {
			otro.ts = 0
		}
	}
	c.separar(e, &otro)
	if c.color != nil {
		otro.ponerColor(*c.color)
	}
	c.otraLetra(&otro)
	if c.hechos == nil {
		c.hechos = map[*estiloDeTexto]*estiloDeTexto{}
	}
	c.hechos[e] = &otro
	return &otro
}

func (e *estiloDeTexto) ponerColor(color [3]float64) {
	e.color, e.trazo, e.colorHex = operadorDeColor(color, "rg"), operadorDeColor(color, "RG"), colorHex(color)
}

func operadorDeColor(c [3]float64, op string) string {
	return numPDF(c[0]) + " " + numPDF(c[1]) + " " + numPDF(c[2]) + " " + op
}

// otraLetra elige la fuente: la de la página que se llama igual y va en ese estilo, o la
// Liberation que se le parece.
func (c *cambioDeEstilo) otraLetra(e *estiloDeTexto) {
	n := e.deReserva()
	negrita, cursiva, remate := n&1 != 0, n&2 != 0, n&4 != 0
	antes := n
	poner := func(bit int, v bool) {
		if n &^= bit; v {
			n |= bit
		}
	}
	if c.negrita != nil {
		negrita = *c.negrita
	}
	if c.cursiva != nil {
		cursiva = *c.cursiva
	}
	if c.familia != "" {
		remate = c.familia == familiaRemate
	}
	poner(1, negrita)
	poner(2, cursiva)
	poner(4, remate)
	if n == antes && c.familia == "" {
		return
	}
	if c.familia == "" && e.reserva < 0 {
		if nombre, f := c.parecida(e, negrita, cursiva); f != nil {
			e.nombre, e.fuente, e.origen = nombre, f, f.origen
			return
		}
	}
	e.aReserva(n)
}

// letra es la misma con el estilo cambiado, que sigue con su fuente. Con otra pegada detrás, lo que
// se separan va detrás de la última.
func (c *cambioDeEstilo) letra(l letraPuesta, conOtra bool) letraPuesta {
	if c.posicion != "" {
		return c.para(l).letra(l, conOtra)
	}
	e, f := l.estilo, c.factor(l.estilo)
	a := f * c.estira(e)
	l.rayas = c.rayas(l, f)
	l.estilo = c.estilo(e)
	if l.ancho, l.tras, l.base, l.parada = l.ancho*a, l.tras*a, l.base*f, l.parada*f; c.base != nil {
		if c.solo && *c.base != 0 && l.estilo.lin[3] != 0 {
			l.base = 0
		} else {
			l.base = *c.base
		}
	}
	if l.clase != letraHueco && (c.letras != nil || c.ancho != 0) {
		mas := l.estilo.separacion() - e.separacion()*a
		if l.ancho += mas; conOtra {
			l.tras -= mas
		}
	}
	return l
}

// --- Las letras -------------------------------------------------------------------

// letraNueva es la de un carácter con ese estilo: con su fuente si la tiene, o con otra.
func (c *contextoFuente) letraNueva(r rune, e *estiloDeTexto) (letraPuesta, error) {
	l := letraPuesta{texto: string(r), estilo: e}
	if e.reserva < 0 {
		if v, ok := c.ed.vistas[letraDeFuente{e.fuente, r}]; ok && (r != ' ' || !e.conHueco) {
			l.codigo, l.mil, l.ancho = v.codigo, v.mil, e.avance(v.mil)
			return l, nil
		}
		inversa := c.inversaDe(e.fuente)
		if cod, ok := e.fuente.codigoDeRuna(r, inversa); ok {
			l.codigo = cod
			if gs := e.fuente.decodificar(e.fuente.anexarCodigo(nil, cod)); len(gs) > 0 {
				l.mil = gs[0].ancho
			}
			if r != ' ' || l.mil > 0 && !e.conHueco {
				l.ancho = e.avance(l.mil)
				return l, nil
			}
		}
		if r == ' ' {
			l.clase = letraHueco
			return l, nil
		}
		if o, ok := c.deUnHermano(e, r); ok {
			return o, nil
		}
		if r == '\u200b' || len(inversa) == 0 {
			return l, ErrLetrasDesconocidas
		}
		if cod, mil, ok := glifoAmpliable(e.fuente, r); ok {
			l.codigo, l.mil, l.clase, l.ancho = cod, mil, letraAmpliada, e.avance(mil)
			return l, nil
		}
	}
	return c.letraDeReserva(l, r)
}

// letraDeFuente es una letra de una fuente del documento.
type letraDeFuente struct {
	fuente *fuentePDF
	r      rune
}

// letrasVistas son las que ya pintan esos operadores: su código se sabe que las dibuja,
// aunque la fuente no diga cuál es, o diga varios.
func letrasVistas(ts []*textoMostrado) map[letraDeFuente]letraPuesta {
	out := map[letraDeFuente]letraPuesta{}
	for _, x := range ts {
		for _, l := range x.letras {
			r, n := utf8.DecodeRuneInString(l.texto)
			clave := letraDeFuente{l.estilo.fuente, r}
			if _, ya := out[clave]; ya || n != len(l.texto) || l.marcada || l.pegada || l.clase != letraOriginal || !(l.mil > 0) || l.texto == letraIlegible {
				continue
			}
			out[clave] = l
		}
	}
	return out
}

// letraDeReserva es la misma con la Liberation que le toca.
func (c *contextoFuente) letraDeReserva(l letraPuesta, r rune) (letraPuesta, error) {
	e := l.estilo
	if motivo := motivoEscritura(r); motivo != "" {
		return l, &errorLetra{letra: r, motivo: motivo}
	}
	if e.reserva < 0 && e.fuente.type3 != nil {
		e = c.ed.deTipo3(e)
		l.estilo = e
	}
	f := c.ed.reserva(e.deReserva()).f
	g := f.Glifo(r)
	if g == 0 {
		return l, &errorLetra{letra: r, motivo: motivoSinReserva}
	}
	l.clase, l.codigo, l.mil = letraSustituida, 0, float64(f.Avance(g))
	l.ancho = e.avance(l.mil)
	return l, nil
}

// deTipo3 es el estilo con que la Liberation ocupa lo mismo que una fuente de tipo 3.
func (ed *editorFuentes) deTipo3(e *estiloDeTexto) *estiloDeTexto {
	clave := [2]*estiloDeTexto{e, e}
	if ed.parientes[clave] == nil {
		otro := *e
		otro.aReserva(e.deReserva())
		ed.emparentar(clave, &otro)
	}
	return ed.parientes[clave]
}

// aReserva pasa a escribir con esa Liberation. El cuerpo de una de tipo 3 depende de su
// matriz, que puede hasta darle la vuelta: vale lo que miden sus letras, derechas.
func (e *estiloDeTexto) aReserva(n int) {
	if e.reserva < 0 && e.fuente.type3 != nil {
		ancho := e.anchoDeLetra()
		e.tam, e.tc, e.ts = e.em(), e.separacion()/ancho, e.ts*e.lin[3]
		e.th, e.lin = ancho, identidad
	}
	e.reserva = n
}

func (ed *editorFuentes) emparentar(clave [2]*estiloDeTexto, e *estiloDeTexto) {
	if ed.parientes == nil {
		ed.parientes = map[[2]*estiloDeTexto]*estiloDeTexto{}
	}
	ed.parientes[clave] = e
}

// deUnHermano busca la letra en las otras fuentes del bloque: Chrome y otros reparten los
// glifos de una sola entre varias.
func (c *contextoFuente) deUnHermano(e *estiloDeTexto, r rune) (letraPuesta, bool) {
	for _, o := range c.delBloque {
		if o.fuente == e.fuente || estilo(o.fuente) != estilo(e.fuente) || math.Abs(o.em()-e.em()) > 0.02*e.em() {
			continue
		}
		l, ok := c.ed.vistas[letraDeFuente{o.fuente, r}]
		if !ok {
			cod, hay := o.fuente.codigoDeRuna(r, c.inversaDe(o.fuente))
			gs := o.fuente.decodificar(o.fuente.anexarCodigo(nil, cod))
			if !hay || len(gs) == 0 || !(gs[0].ancho > 0) {
				continue
			}
			l = letraPuesta{codigo: cod, mil: gs[0].ancho}
		}
		clave := [2]*estiloDeTexto{e, o}
		if c.ed.parientes[clave] == nil {
			otro := *o
			otro.color, otro.trazo, otro.colorHex = e.color, e.trazo, e.colorHex
			c.ed.emparentar(clave, &otro)
		}
		otro := c.ed.parientes[clave]
		return letraPuesta{texto: string(r), codigo: l.codigo, mil: l.mil, ancho: otro.avance(l.mil), estilo: otro}, true
	}
	return letraPuesta{}, false
}

// deReserva es el número de la Liberation que se le parece (estilo).
func (e *estiloDeTexto) deReserva() int {
	if e.reserva >= 0 {
		return e.reserva
	}
	return estilo(e.fuente)
}

// reserva es la Liberation de ese número, para escribir con ella.
func (ed *editorFuentes) reserva(n int) *letraAnot {
	if ed.reservas[n] == nil {
		f := pdffuenteDeReserva(n)
		ed.reservas[n] = &letraAnot{f: f, sub: f.NuevoSubconjunto()}
	}
	return ed.reservas[n]
}

func (c *contextoFuente) inversaDe(f *fuentePDF) map[rune]uint32 {
	if c.inversas == nil {
		c.inversas = map[*fuentePDF]map[rune]uint32{}
	}
	if c.inversas[f] == nil {
		c.inversas[f] = f.tablaInversa()
	}
	return c.inversas[f]
}

// conLaMisma escribe la palabra entera con la de reserva si a la fuente le falta más de la
// mitad: mezcladas parecerían un anónimo de recortes.
func (c *contextoFuente) conLaMisma(ls []letraPuesta) []letraPuesta {
	faltan := 0
	for _, l := range ls {
		if l.clase == letraSustituida {
			faltan++
		}
	}
	if faltan == len(ls) || 2*faltan <= len(ls) {
		return ls
	}
	var out []letraPuesta
	for _, l := range ls {
		if l.clase == letraSustituida || l.clase == letraHueco || l.pegada {
			if !l.pegada {
				out = append(out, l)
			}
			continue
		}
		for _, r := range l.texto {
			otra, err := c.letraDeReserva(letraPuesta{texto: string(r), estilo: l.estilo, base: l.base, rayas: l.rayas}, r)
			if err != nil {
				return ls
			}
			out = append(out, otra)
		}
	}
	return out
}
