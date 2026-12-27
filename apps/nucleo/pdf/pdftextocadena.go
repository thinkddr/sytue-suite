// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"slices"
	"strings"
)

// Componer una cadena de bloques enlazados (pdftextounir.go).
//
// Es un solo texto: se compone entero, y cada renglón va en el primer bloque en que cabe, con el
// ancho de ese. Para eso los renglones de antes se miden desde el borde de su bloque, y al acabar
// vuelven a su sitio. Los que no cambian y siguen en un bloque igual de ancho se quedan como
// estaban, o se mueven enteros.

// cajaDeCadena es un bloque de los enlazados: dónde queda, y cómo era.
type cajaDeCadena struct {
	cajaDeTexto
	b         *bloqueDeTexto
	alinear   string
	todo      bool // nada se queda como estaba en ella
	otroAncho bool // ni se parte por donde se partía
	// corre es lo que se mueve la columna, y antes, lo que medía.
	corre, antes float64
	espaciado    espaciadoDeBloque
	primero      int // cuál de los renglones de la cadena es el suyo primero
	lugar        int64
}

// paso es lo que baja hasta el renglón n con la letra de siempre.
func (k *cajaDeCadena) paso(n int) float64 {
	if rs := k.b.renglones; n < len(rs) && k.espaciado.entre == 0 {
		return rs[n-1].b - rs[n].b
	}
	return k.entre
}

// crece es cuánto mayor es una letra de ese cuerpo que la que llevaba el renglón n; uno, si es
// más pequeña.
func (k *cajaDeCadena) crece(n int, em float64) float64 {
	de := k.b.em
	if rs := k.b.renglones; n < len(rs) {
		de = rs[n].em
	}
	return max(1, em/de)
}

// cadena cambia el texto, la letra o el ancho de unos bloques enlazados, y con ellos, los demás.
func (w *escritorDeTexto) cadena(e *cadenaDeBloques, elegidos []*bloqueDeTexto, c CambioDeTextoPuesto) error {
	if slices.ContainsFunc(e.bloques, func(b *bloqueDeTexto) bool { return b.soloMover != "" }) {
		return errSoloMover
	}
	da, db := alRenglon(e.bloques[0].cx, e.bloques[0].sy, c.Mover[0], c.Mover[1])
	co := &compositor{escala: 1}
	todo := &bloqueDeTexto{cx: e.bloques[0].cx, sy: e.bloques[0].sy, bloque: e.bloques[0].bloque} // con cada renglón en su sitio
	parte := c.Hasta > c.Desde
	var medidos []*renglonDeTexto // desde el borde de su bloque
	var letras []letraPuesta
	for _, b := range e.bloques {
		k := cajaDeCadena{cajaDeTexto: b.caja(), b: b, alinear: b.alinear, primero: len(medidos), espaciado: b.espaciado}
		k.antes = k.ancho
		for _, r := range b.renglones {
			m := *r
			m.a, m.hasta = r.a-k.izquierda, r.hasta-k.izquierda
			medidos = append(medidos, &m)
			letras = append(letras, r.letras...)
		}
		todo.renglones = append(todo.renglones, b.renglones...)
		if slices.Contains(elegidos, b) {
			k.corre = da
			k.izquierda, k.base = k.izquierda+da, k.base+db
			if c.Ancho != 0 {
				k.ancho = max(c.Ancho, b.em)
			}
			if c.Alinear != "" {
				k.alinear = c.Alinear
			}
			k.todo = c.Ancho != 0 || c.Alinear != ""
			k.otroAncho = c.otroReparto()
			k.espaciado = b.espaciado.con(c.EspaciadoDeTexto, b, 1, !parte)
			if color, ok := colorDeHex(c.Color); ok {
				co.cambio.color = &color
			}
			if parte {
				co.cambio.tamano = c.Tamano
			} else if co.cambio.escala == 0 {
				co.cambio.escala = c.Tamano / b.em
			}
		}
		if k.espaciado.entre != 0 {
			k.entre = k.espaciado.entre
		}
		co.cajas = append(co.cajas, k)
	}
	co.cambio.negrita, co.cambio.cursiva, co.cambio.familia = c.Negrita, c.Cursiva, c.Fuente
	co.cambio.subrayado, co.cambio.tachado, co.cambio.posicion = c.Subrayado, c.Tachado, c.Posicion
	co.cambio.letras, co.cambio.palabras, co.cambio.ancho = c.Letras, c.Palabras, c.AnchoDeLetra
	todo.dominante = estiloDominante(letras)
	todo.em, todo.interlineado = todo.dominante.em(), co.cajas[0].entre
	co.cambio.em = todo.em
	todo.huecosDePalabra(letras)
	medido := *todo
	medido.renglones, medido.alinear = medidos, alinearIzquierda
	if slices.ContainsFunc(e.bloques, func(b *bloqueDeTexto) bool { return b.alinear == justificado }) {
		medido.alinear = justificado
	}
	medido.ajustes = ajustesDelTJ(medidos)
	medido.espaciado = e.bloques[0].espaciado
	if v, sabe := medido.entrePalabras(); sabe {
		medido.espaciado.palabras = v
	}
	co.b, co.c, co.palabras, co.cambio.ajustes = &medido, w.contexto(todo.primero().pagina, todo.primero().nivel), medido.espaciado.palabras, medido.ajustes
	co.antes, co.tramos = medido.unidades()
	co.textoDeCadena(elegidos, c)
	co.viene, co.estilo = casarTexto(co.antes, co.nuevo)
	co.abrir(0)
	return w.reescribir(todo, co, 0, 0)
}

// textoDeCadena junta el de todos los bloques, con el nuevo del que cambia, y dice a qué
// caracteres les cambia la letra. Uno que se queda sin texto no deja dos huecos seguidos.
func (c *compositor) textoDeCadena(elegidos []*bloqueDeTexto, cambio CambioDeTextoPuesto) {
	todo := []rune(textoDeUnidades(c.antes))
	var hueco []rune
	desde := 0
	for i, k := range c.cajas {
		ini, fin := c.tramos[k.primero][0], c.tramos[k.primero+len(k.b.renglones)-1][1]
		if entre := todo[desde:ini]; i == 0 || len(hueco) == 0 || slices.Contains(entre, '\n') {
			hueco = entre
		}
		desde = fin
		suyo := todo[ini:fin]
		elegido := slices.Contains(elegidos, k.b)
		if elegido && cambio.Texto != nil {
			suyo = limpiarTexto(*cambio.Texto)
			if n := len(suyo) - 1; i+1 < len(c.cajas) && k.b.ultimo().sigue == saltoGuion && n >= 0 && (suyo[n] == '-' || suyo[n] == '\u2010') {
				suyo = suyo[:n] // la palabra sigue en el siguiente
			}
		}
		if elegido && cambio.Lista != "" {
			suyo = conLista(suyo, cambio.Lista, cambio.Desde, cambio.Hasta)
		}
		if strings.TrimSpace(string(suyo)) == "" {
			continue
		}
		if len(c.nuevo) > 0 {
			c.nuevo = append(c.nuevo, hueco...)
		}
		hueco = nil
		n := len(c.nuevo)
		c.nuevo = append(c.nuevo, suyo...)
		switch {
		case !elegido:
		case cambio.Hasta > cambio.Desde:
			c.zonas = append(c.zonas, [2]int{n + min(cambio.Desde, len(suyo)), n + min(cambio.Hasta, len(suyo))})
		default:
			c.zonas = append(c.zonas, [2]int{n, len(c.nuevo)})
		}
	}
}

// --- En qué bloque va cada renglón ------------------------------------------------

// siguiente dice dónde va el próximo renglón, con una letra de ese cuerpo: en qué bloque, cuál de
// sus renglones es y a qué altura. El último no se llena nunca.
func (c *compositor) siguiente(em float64) (caja, renglon int, b float64) {
	if len(c.out) == 0 {
		return 0, 0, c.cajas[0].base
	}
	ult := c.out[len(c.out)-1]
	k := &c.cajas[ult.caja]
	n := ult.enCaja + 1
	b = ult.b - k.paso(n)*k.crece(n, em)
	if k.espaciado.entre != 0 && c.desde == len(c.out) {
		b -= k.espaciado.parrafos
	}
	if ult.caja+1 < len(c.cajas) && b < k.base-k.fondo-0.1*k.b.em {
		return ult.caja + 1, 0, c.cajas[ult.caja+1].base
	}
	return ult.caja, n, b
}

// abrirLaSiguiente deja las medidas del bloque en que va el próximo renglón, y dice si son otras.
func (c *compositor) abrirLaSiguiente(em float64) bool {
	if c.cajas == nil {
		return false
	}
	antes := c.abierta
	k, _, _ := c.siguiente(em)
	c.abrir(k)
	return k != antes
}

func (c *compositor) abrir(k int) {
	if c.cajas != nil {
		c.abierta = k
		c.ancho, c.cabe, c.alinear = c.cajas[k].ancho, c.cajas[k].ancho, c.cajas[k].alinear
	}
}

// emDe es el cuerpo de la letra de un renglón compuesto, o cero si está vacío.
func (c *compositor) emDe(r renglonNuevo) float64 {
	switch {
	case r.deAntes >= 0:
		return c.b.renglones[r.deAntes].em
	case len(r.letras) == 0:
		return 0
	}
	return estiloDominante(r.letras).em()
}

// deQueCaja es el bloque en que estaba uno de los renglones de antes.
func (c *compositor) deQueCaja(n int) *cajaDeCadena {
	i := len(c.cajas) - 1
	for c.cajas[i].primero > n {
		i--
	}
	return &c.cajas[i]
}

// vaIgual dice si un renglón de antes, que no cambia, cabe tal cual donde le toca ahora.
func (c *compositor) vaIgual(n int) bool {
	if c.cajas == nil {
		return true
	}
	c.abrirLaSiguiente(c.b.renglones[n].em)
	k, de := &c.cajas[c.abierta], c.deQueCaja(n)
	return k.b.pagina == de.b.pagina && !k.todo && k.alinear == de.b.alinear && math.Abs(k.ancho-de.antes) < 0.01*k.b.em
}

// otraColumna: ese renglón de antes no se partiría ahora por donde se partía.
func (c *compositor) otraColumna(n int) bool {
	if c.cajas == nil {
		return false
	}
	k, de := &c.cajas[c.abierta], c.deQueCaja(n)
	return k.otroAncho || de.otroAncho || math.Abs(k.ancho-de.antes) >= 0.01*k.b.em
}

// derechaDe es hasta dónde llegaba la columna de ese renglón de antes.
func (c *compositor) derechaDe(n int) float64 {
	if c.cajas == nil {
		return c.b.derecha
	}
	return c.deQueCaja(n).antes
}

// enSusCajas lleva cada renglón compuesto de la columna en que se ha medido a la de su bloque, y
// numera los que tienen algo.
func (c *compositor) enSusCajas() {
	lugar := int64(0)
	for i := range c.out {
		r := &c.out[i]
		if c.cajas == nil {
			return
		}
		k := &c.cajas[r.caja]
		r.a, r.hasta = r.a+k.izquierda, r.hasta+k.izquierda
		if k.lugar == 0 && (r.deAntes >= 0 || strings.TrimSpace(textoDeLetras(r.letras)) != "") {
			lugar++
			k.lugar = lugar
		}
	}
	if lugar < 2 { // ya no hay con qué enlazarlo
		for i := range c.cajas {
			c.cajas[i].lugar = 0
		}
	}
}

// apuntarCaja añade a lo que dice la marca del renglón de qué bloque enlazado es.
func (c *compositor) apuntarCaja(i int, a *apunteDeRenglon) {
	if c.cajas == nil {
		return
	}
	r := c.out[i]
	k := &c.cajas[r.caja]
	a.alinear, a.bloque, a.renglon = k.alinear, k.b.bloque, int64(r.enCaja)
	if k.lugar == 0 {
		return
	}
	empieza, em := r.a, c.emDe(r)
	if em == 0 {
		return
	}
	for _, l := range r.letras {
		if !l.esEspacio() {
			break
		}
		empieza += l.ancho + l.tras
	}
	caja := k.cajaDeTexto
	caja.entre *= max(1, em/k.b.em)
	a.cadena, a.lugar, a.global, a.caja = k.b.enlace.n, k.lugar, k.b.enlace.global, caja.apuntada(empieza, em)
}
