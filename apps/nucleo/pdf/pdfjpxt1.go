// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// EBCOT Tier-1 (ISO 15444-1 §D): decodificar UN code-block.
//
// El descompresor aritmético es el MQ que ya estaba escrito para JBIG2
// (`pdfjbig2.go`); lo que hay encima es contabilidad. Un code-block se
// decodifica plano de bits a plano de bits, del más significativo al menos, y
// cada plano en TRES pasadas:
//
//  1. propagación de significancia: los coeficientes aún en cero que tienen
//     algún vecino ya significativo — son los que probablemente despierten ahora;
//  2. refinamiento: un bit más de precisión para los que ya eran significativos;
//  3. limpieza: todo lo demás, con una codificación de rachas para las columnas
//     de cuatro que siguen enteras a cero.
//
// Lo que manda es el NÚMERO DE PASADAS que trae el bloque, no el de planos: una
// capa de calidad puede cortar a mitad de un plano, y decodificar el plano
// entero lee basura de relleno como si fueran bits.
//
// Los coeficientes salen con UN bit fraccionario de más: cada valor es el doble
// del real, y el último plano leído deja su punto medio (§E.1.1.2, r = ½). Es
// lo que hace que una imagen truncada se reconstruya centrada y no sesgada
// hacia cero, y lo que se deshace al cuantificar.
package pdf

// Contextos del decodificador (§D.3): 0-8 significancia, 9-13 signo, 14-16
// refinamiento, 17 racha y 18 uniforme.
const (
	ctxRacha       = 17
	ctxUniforme    = 18
	numContextosT1 = 19
)

// Orientaciones de subbanda, que cambian la tabla de contextos: una subbanda HL
// tiene los bordes verticales y la LH los horizontales, así que lo que predice
// que un vecino despierte no es lo mismo.
const (
	bandaLL = 0
	bandaHL = 1
	bandaLH = 2
	bandaHH = 3
)

// Banderas de cada coeficiente. Las doce bajas son de los VECINOS —cuál es
// significativo y, de los cuatro en cruz, cuál negativo—, y se actualizan cuando
// un vecino despierta: así el contexto es una consulta a una tabla y no ocho
// lecturas por coeficiente y pasada, que es el bucle más caliente del códec.
const (
	fSigO  = 1 << 0 // oeste
	fSigE  = 1 << 1 // este
	fSigN  = 1 << 2 // norte
	fSigS  = 1 << 3 // sur
	fSigNO = 1 << 4
	fSigNE = 1 << 5
	fSigSO = 1 << 6
	fSigSE = 1 << 7
	fNegO  = 1 << 8
	fNegE  = 1 << 9
	fNegN  = 1 << 10
	fNegS  = 1 << 11

	fSig       = 1 << 12 // el propio coeficiente es significativo
	fVisitado  = 1 << 13 // ya tratado en la pasada de significancia de ESTE plano
	fRefinado  = 1 << 14 // ya ha pasado por refinamiento alguna vez
	fNegativo  = 1 << 15
	fVecinos   = 0xFF
	fDelSur    = fSigS | fSigSO | fSigSE | fNegS
	fSignoCruz = 0x0F
)

// tablaZC da el contexto de significancia por clase de subbanda —0 LL y LH, 1
// HL, 2 HH— y patrón de vecinos.
var tablaZC = func() (t [3][256]uint8) {
	for nb := 0; nb < 256; nb++ {
		bit := func(f int) int {
			if nb&f != 0 {
				return 1
			}
			return 0
		}
		h := bit(fSigO) + bit(fSigE)
		v := bit(fSigN) + bit(fSigS)
		d := bit(fSigNO) + bit(fSigNE) + bit(fSigSO) + bit(fSigSE)
		t[0][nb] = uint8(contextoLL(h, v, d))
		// En HL se intercambian los papeles de horizontal y vertical: la
		// subbanda guarda detalle vertical, así que la correlación va por el
		// otro eje.
		t[1][nb] = uint8(contextoLL(v, h, d))
		t[2][nb] = uint8(contextoHH(h+v, d))
	}
	return t
}()

// contextoLL es la tabla D.1 para LL y LH.
func contextoLL(h, v, d int) int {
	switch {
	case h == 2:
		return 8
	case h == 1 && v >= 1:
		return 7
	case h == 1 && d >= 1:
		return 6
	case h == 1:
		return 5
	case v == 2:
		return 4
	case v == 1:
		return 3
	case d >= 2:
		return 2
	case d == 1:
		return 1
	}
	return 0
}

// contextoHH es la mitad de la tabla §D.1 que corresponde a la subbanda HH,
// donde manda la DIAGONAL: ahí el detalle es diagonal por construcción, así que
// los vecinos en cruz solo desempatan.
func contextoHH(hv, d int) int {
	switch {
	case d >= 3:
		return 8
	case d == 2 && hv >= 1:
		return 7
	case d == 2:
		return 6
	case d == 1 && hv >= 2:
		return 5
	case d == 1 && hv == 1:
		return 4
	case d == 1:
		return 3
	case hv >= 2:
		return 2
	case hv == 1:
		return 1
	}
	return 0
}

// tablaSC da contexto y XOR del signo para el patrón de los cuatro vecinos en
// cruz: los cuatro bits de significancia y, encima, los cuatro de signo.
var tablaSC = func() (t [256]struct {
	ctx uint8
	xor uint8
},
) {
	for i := 0; i < 256; i++ {
		f := i&fSignoCruz | (i>>4)<<8
		contrib := func(sig, neg int) int {
			if f&sig == 0 {
				return 0
			}
			if f&neg != 0 {
				return -1
			}
			return 1
		}
		h := recorta1(contrib(fSigO, fNegO) + contrib(fSigE, fNegE))
		v := recorta1(contrib(fSigN, fNegN) + contrib(fSigS, fNegS))
		e := tablaSigno[(h+1)*3+(v+1)]
		t[i].ctx, t[i].xor = uint8(e.ctx), e.xor
	}
	return t
}()

// recorta1 lleva la suma de dos vecinos al rango {-1, 0, 1} de la tabla D.3.
func recorta1(n int) int {
	switch {
	case n > 1:
		return 1
	case n < -1:
		return -1
	}
	return n
}

// tablaSigno es la tabla D.3 —(h, v) → contexto y XOR— indexada por
// `(h+1)*3 + (v+1)`, con h y v ya recortados a {-1, 0, 1}.
var tablaSigno = [9]struct {
	ctx int
	xor uint8
}{
	{13, 1}, {12, 1}, {11, 1}, // h = -1, con v = -1, 0, +1
	{10, 1}, {9, 0}, {10, 0}, // h =  0
	{11, 0}, {12, 0}, {13, 0}, // h = +1
}

// lectorCrudoT1 lee los bits de una pasada en bypass: sin MQ, con un 0 de
// relleno tras cada 0xFF.
type lectorCrudoT1 struct {
	datos []byte
	pos   int
	c     uint32
	ct    int
}

func (r *lectorCrudoT1) bit() uint32 {
	if r.ct == 0 {
		b := uint32(0xFF)
		if r.pos < len(r.datos) {
			b = uint32(r.datos[r.pos])
		}
		if r.c == 0xFF {
			if b > 0x8F {
				r.c, r.ct = 0xFF, 8
			} else {
				r.c, r.ct = b, 7
				r.pos++
			}
		} else {
			r.c, r.ct = b, 8
			r.pos++
		}
	}
	r.ct--
	return (r.c >> uint(r.ct)) & 1
}

// t1JPX es el estado de un code-block mientras se decodifica.
type t1JPX struct {
	ancho, alto int
	paso        int // anchura de la rejilla con borde
	// banderas y magnitudes van en rejillas con UN borde de una celda alrededor,
	// para que actualizar a los ocho vecinos no tenga que comprobar los límites.
	flags  []uint32
	mag    []int32
	clase  int
	causal bool
	cx     [numContextosT1]contextoMQ
	mq     decodificadorMQ
	crudo  lectorCrudoT1
}

func (t *t1JPX) reiniciarContextos() {
	t.cx = [numContextosT1]contextoMQ{}
	// Estados iniciales de la norma (tabla D.7): la mayoría a cero, pero el de
	// racha, el uniforme y el contexto 0 arrancan sesgados.
	t.cx[0] = contextoMQ{i: 4}
	t.cx[ctxRacha] = contextoMQ{i: 3}
	t.cx[ctxUniforme] = contextoMQ{i: 46}
}

// decodificar decodifica un code-block y devuelve sus coeficientes con signo,
// al doble de su valor (ver el comentario del paquete), en `salida`. Reutiliza
// las rejillas del bloque anterior: un tile grande tiene miles de bloques y
// reservarlas en cada uno costaba más memoria que la imagen decodificada.
//
// `planos` es cuántos planos de bits tiene el bloque —Mb más el desplazamiento
// de ROI, menos los planos que el paquete declaró vacíos—.
func (t *t1JPX) decodificar(segs []segmentoCB, ancho, alto, planos, banda int, estilo byte, salida []int32) {
	if ancho <= 0 || alto <= 0 || planos <= 0 || planos > 30 {
		return
	}
	paso := ancho + 2
	n := paso * (alto + 2)
	if cap(t.flags) < n {
		t.flags, t.mag = make([]uint32, n), make([]int32, n)
	}
	t.flags, t.mag = t.flags[:n], t.mag[:n]
	clear(t.flags)
	clear(t.mag)
	t.ancho, t.alto, t.paso = ancho, alto, paso
	t.causal = estilo&cbCausal != 0
	t.clase = 0
	switch banda {
	case bandaHL:
		t.clase = 1
	case bandaHH:
		t.clase = 2
	}
	t.reiniciarContextos()

	pasada, tipo, plano := 0, 2, planos-1
	for _, s := range segs {
		if s.pasadas == 0 {
			continue
		}
		crudo := estilo&cbBypass != 0 && pasada >= 10 && tipo != 2
		if crudo {
			t.crudo = lectorCrudoT1{datos: s.datos}
		} else {
			t.mq = decodificadorMQ{datos: s.datos}
			t.mq.init()
		}
		for k := 0; k < s.pasadas && plano >= 0; k++ {
			t.pasada(tipo, plano, crudo, estilo)
			pasada++
			if tipo == 2 {
				tipo, plano = 0, plano-1
			} else {
				tipo++
			}
		}
	}
	t.volcar(salida)
}

// pasada decodifica una pasada: 0 significancia, 1 refinamiento, 2 limpieza.
func (t *t1JPX) pasada(tipo, plano int, crudo bool, estilo byte) {
	switch tipo {
	case 0:
		t.pasadaSignificancia(plano, crudo)
	case 1:
		t.pasadaRefinamiento(plano, crudo)
	default:
		t.pasadaLimpieza(plano)
		if estilo&cbSegmentos != 0 {
			// Cuatro símbolos en el contexto uniforme (1010) que solo
			// sirven para detectar errores.
			for range 4 {
				t.mq.decodificar(&t.cx[ctxUniforme])
			}
		}
	}
	if estilo&cbReset != 0 {
		t.reiniciarContextos()
	}
}

// volcar escribe los coeficientes con su signo, sin el marco de vecinos.
func (t *t1JPX) volcar(salida []int32) {
	for y := 0; y < t.alto; y++ {
		for x := 0; x < t.ancho; x++ {
			i := (y+1)*t.paso + x + 1
			v := t.mag[i]
			if t.flags[i]&fNegativo != 0 {
				v = -v
			}
			salida[y*t.ancho+x] = v
		}
	}
}

// vecinos devuelve las banderas de los vecinos, sin los del sur si el contexto
// es causal en vertical y el coeficiente está en la última fila de su banda de
// cuatro: esos son de la banda siguiente, que aún no se ha visto.
func (t *t1JPX) vecinos(f uint32, y int) uint32 {
	if t.causal && y&3 == 3 {
		return f &^ fDelSur
	}
	return f
}

// marcar pone el coeficiente como significativo y se lo cuenta a sus vecinos.
func (t *t1JPX) marcar(i int, negativo bool, plano int) {
	p := t.paso
	t.mag[i] = 3 << uint(plano) // 1,5 × 2^plano, al doble
	t.flags[i] |= fSig
	if negativo {
		t.flags[i] |= fNegativo
		t.flags[i-1] |= fSigE | fNegE
		t.flags[i+1] |= fSigO | fNegO
		t.flags[i-p] |= fSigS | fNegS
		t.flags[i+p] |= fSigN | fNegN
	} else {
		t.flags[i-1] |= fSigE
		t.flags[i+1] |= fSigO
		t.flags[i-p] |= fSigS
		t.flags[i+p] |= fSigN
	}
	t.flags[i-p-1] |= fSigSE
	t.flags[i-p+1] |= fSigSO
	t.flags[i+p-1] |= fSigNE
	t.flags[i+p+1] |= fSigNO
}

// leerSigno decodifica el signo con su contexto (§D.3.2) y marca el coeficiente.
func (t *t1JPX) leerSigno(i, y, plano int) {
	f := t.vecinos(t.flags[i], y)
	e := tablaSC[f&fSignoCruz|(f>>8&fSignoCruz)<<4]
	bit := t.mq.decodificar(&t.cx[e.ctx]) ^ e.xor
	t.marcar(i, bit == 1, plano)
}

// pasadaSignificancia (§D.3.1): los que aún son cero pero tienen vecinos.
func (t *t1JPX) pasadaSignificancia(plano int, crudo bool) {
	zc := &tablaZC[t.clase]
	paso, alto, causal := t.paso, t.alto, t.causal
	for y0 := 0; y0 < alto; y0 += 4 {
		base := (y0+1)*paso + 1
		if !causal && y0+3 < alto {
			t.significanciaFranjaRapida(y0, base, plano, crudo, zc)
			continue
		}
		t.significanciaFranja(y0, base, plano, crudo, zc)
	}
}

func (t *t1JPX) significanciaCelda(idx, y, plano int, nb uint32, crudo bool, zc *[256]uint8) {
	if crudo {
		if t.crudo.bit() == 1 {
			t.marcar(idx, t.crudo.bit() == 1, plano)
		}
	} else if t.mq.decodificar(&t.cx[zc[nb]]) == 1 {
		t.leerSigno(idx, y, plano)
	}
	// Visitado tanto si despertó como si no: la limpieza no debe volver
	// a mirarlo en este plano.
	t.flags[idx] |= fVisitado
}

func (t *t1JPX) significanciaFranjaRapida(y0, base, plano int, crudo bool, zc *[256]uint8) {
	flags, paso, ancho := t.flags, t.paso, t.ancho
	for x := 0; x < ancho; x++ {
		i := base + x
		if (flags[i]|flags[i+paso]|flags[i+2*paso]|flags[i+3*paso])&fVecinos == 0 {
			continue
		}
		for k := range 4 {
			idx := i + k*paso
			f := flags[idx]
			if f&fSig != 0 {
				continue
			}
			if nb := f & fVecinos; nb != 0 {
				t.significanciaCelda(idx, y0+k, plano, nb, crudo, zc)
			}
		}
	}
}

func (t *t1JPX) significanciaFranja(y0, base, plano int, crudo bool, zc *[256]uint8) {
	flags, paso, ancho, yFin := t.flags, t.paso, t.ancho, min(y0+4, t.alto)
	for x := 0; x < ancho; x++ {
		for y, i := y0, base+x; y < yFin; y, i = y+1, i+paso {
			f := flags[i]
			if f&fSig != 0 {
				continue
			}
			// Sin vecinos significativos no entra en esta pasada: le toca a la de limpieza.
			if nb := t.vecinos(f, y) & fVecinos; nb != 0 {
				t.significanciaCelda(i, y, plano, nb, crudo, zc)
			}
		}
	}
}

// pasadaRefinamiento (§D.3.3): un bit más para los que ya eran significativos.
func (t *t1JPX) pasadaRefinamiento(plano int, crudo bool) {
	medio := int32(1) << uint(plano)
	paso, alto := t.paso, t.alto
	for y0 := 0; y0 < alto; y0 += 4 {
		base := (y0+1)*paso + 1
		if y0+3 < alto {
			t.refinamientoFranjaRapida(base, medio, crudo)
			continue
		}
		t.refinamientoFranja(y0, base, medio, crudo)
	}
}

func (t *t1JPX) refinarCelda(idx int, f uint32, tieneVecino bool, medio int32, crudo bool) {
	var bit uint32
	if crudo {
		bit = t.crudo.bit()
	} else {
		ctx := 14
		switch {
		case f&fRefinado != 0:
			ctx = 16
		case tieneVecino:
			ctx = 15
		}
		bit = uint32(t.mq.decodificar(&t.cx[ctx]))
	}
	// El punto medio del plano anterior se mueve medio escalón arriba o
	// abajo según el bit.
	if bit == 1 {
		t.mag[idx] += medio
	} else {
		t.mag[idx] -= medio
	}
	t.flags[idx] |= fRefinado
}

func (t *t1JPX) refinamientoFranjaRapida(base int, medio int32, crudo bool) {
	flags, paso, ancho, causal := t.flags, t.paso, t.ancho, t.causal
	for x := 0; x < ancho; x++ {
		i := base + x
		if (flags[i]|flags[i+paso]|flags[i+2*paso]|flags[i+3*paso])&fSig == 0 {
			continue
		}
		for k := range 4 {
			idx := i + k*paso
			f := flags[idx]
			if f&(fSig|fVisitado) != fSig {
				continue
			}
			tieneVecino := (!causal || k < 3) && f&fVecinos != 0 || causal && k == 3 && f&^fDelSur&fVecinos != 0
			t.refinarCelda(idx, f, tieneVecino, medio, crudo)
		}
	}
}

func (t *t1JPX) refinamientoFranja(y0, base int, medio int32, crudo bool) {
	flags, paso, ancho, yFin := t.flags, t.paso, t.ancho, min(y0+4, t.alto)
	for x := 0; x < ancho; x++ {
		for y, i := y0, base+x; y < yFin; y, i = y+1, i+paso {
			f := flags[i]
			if f&(fSig|fVisitado) != fSig {
				continue
			}
			t.refinarCelda(i, f, t.vecinos(f, y)&fVecinos != 0, medio, crudo)
		}
	}
}

// pasadaLimpieza (§D.3.4): el resto, con codificación de rachas.
//
// La racha es lo que hace que una zona vacía casi no ocupe: si una columna de
// cuatro está entera a cero, sin vecinos, se dice con UN símbolo en vez de
// con cuatro.
func (t *t1JPX) pasadaLimpieza(plano int) {
	zc := &tablaZC[t.clase]
	flags, paso, ancho, alto, causal := t.flags, t.paso, t.ancho, t.alto, t.causal
	for y0 := 0; y0 < alto; y0 += 4 {
		base := (y0+1)*paso + 1
		yFin := min(y0+4, alto)
		llena := y0+3 < alto
		for x := 0; x < ancho; x++ {
			y := y0
			i0 := base + x
			if llena && t.esColumnaLimpia(x, y0, i0) {
				if t.mq.decodificar(&t.cx[ctxRacha]) == 0 {
					continue // las cuatro siguen a cero
				}
				// Dos bits en el contexto uniforme dicen CUÁL de las cuatro
				// despierta; las de encima siguen a cero.
				k := int(t.mq.decodificar(&t.cx[ctxUniforme]))<<1 | int(t.mq.decodificar(&t.cx[ctxUniforme]))
				y = y0 + k
				t.leerSigno(i0+k*paso, y, plano)
				y++
			}
			t.limpiarColumna(y, yFin, i0+(y-y0)*paso, plano, causal, flags, paso, zc)
		}
	}
}

func (t *t1JPX) esColumnaLimpia(x, y0, i0 int) bool {
	if t.causal {
		return t.columnaLimpia(x, y0)
	}
	f, p := t.flags, t.paso
	return (f[i0]|f[i0+p]|f[i0+2*p]|f[i0+3*p])&(fSig|fVisitado|fVecinos) == 0
}

func (t *t1JPX) limpiarColumna(y, yFin, i, plano int, causal bool, flags []uint32, paso int, zc *[256]uint8) {
	for ; y < yFin; y, i = y+1, i+paso {
		f := flags[i]
		if f&(fSig|fVisitado) == 0 {
			nb := f & fVecinos
			if causal && y&3 == 3 {
				nb = f &^ fDelSur & fVecinos
			}
			if t.mq.decodificar(&t.cx[zc[nb]]) == 1 {
				t.leerSigno(i, y, plano)
			}
		}
		flags[i] &^= fVisitado
	}
}

// columnaLimpia dice si las cuatro celdas están a cero, sin visitar y sin
// ningún vecino significativo, que es la condición para usar la racha.
func (t *t1JPX) columnaLimpia(x, y0 int) bool {
	for k := 0; k < 4; k++ {
		f := t.flags[(y0+k+1)*t.paso+x+1]
		if f&(fSig|fVisitado) != 0 || t.vecinos(f, y0+k)&fVecinos != 0 {
			return false
		}
	}
	return true
}
