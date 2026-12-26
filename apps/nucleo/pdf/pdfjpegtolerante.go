// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Decodificador de JPEG propio (ITU-T T.81, procesos base, secuencial extendido
// y progresivo, con Huffman) para lo que image/jpeg rechaza y PDFium pinta.
//
// La biblioteca de Go es estricta: un error en los datos y no hay imagen.
// libjpeg —la que lleva PDFium— avisa y sigue, y el visor enseña lo que se pudo
// leer. La diferencia se ve en cuatro casos, y en los cuatro aquí salía el
// recuadro gris de la imagen ilegible:
//
//   - Un JPEG CORTADO, de una descarga o una copia a medias. libjpeg pinta lo
//     que llegó y deja el resto a cero, que tras la DCT es gris 128; en un
//     progresivo, lo que dieron los barridos que llegaron, más borroso.
//   - Un CÓDIGO HUFFMAN QUE NO EXISTE en la tabla. libjpeg lo lee como el símbolo
//     0 —en un coeficiente de continua, diferencia 0; en uno de alterna, fin de
//     bloque— y sigue; la imagen sale con un borrón y se recupera en el siguiente
//     marcador de reinicio.
//   - Un MUESTREO que no es de los corrientes: Go solo admite seis proporciones
//     en tres componentes y dos en cuatro, y libjpeg cualquiera entera
//     (bug_1646.pdf de PDFium: CMYK con el cian a 2×2 y el resto a 1×1).
//   - CUATRO COMPONENTES SIN LA MARCA DE ADOBE. Go no sabe si es CMYK o YCCK y
//     se niega; libjpeg, como dice la norma del PDF para /ColorTransform, lo
//     lee como CMYK.
//
// Donde PDFium no sigue a libjpeg, manda PDFium, que es lo medido: lee un JPEG
// sin EOI como si le faltaran los dos últimos bytes, y ante un marcador de
// reinicio que no es el que toca deja de leer (libjpeg se resincronizaría) y
// pinta de negro lo que no llegó. Un JPEG de varios barridos —un progresivo—
// lo absorbe entero antes de entregar nada, y ahí un error fatal o un reinicio
// que no cuadra dejan un rectángulo negro; aquí, el recuadro de lo ilegible,
// como cualquier imagen que no se puede leer.
//
// Solo entra cuando image/jpeg falla, así que lo que Go lee sale como siempre. Y
// devuelve los mismos tipos que Go con su misma convención —gris, YCbCr, RGBA y
// el CMYK con las tintas invertidas—, para que el resto del lector no distinga
// de dónde viene. Lo que libjpeg tampoco lee —sin SOI, aritmético, sin pérdida,
// de 12 bits, un muestreo fraccionario— sigue siendo un error.
package pdf

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math"
	"slices"
)

// errJPEGIlegible es lo que devuelve el decodificador propio cuando tampoco lee
// el JPEG: libjpeg lo tendría por un error fatal.
var errJPEGIlegible = errors.New("pdf: JPEG ilegible")

// maxBarridosJPEG acota el trabajo de un progresivo: cada barrido recorre la
// imagen entera aunque solo traiga unos bytes, y uno hecho a mala idea podría
// llevar miles. Los codificadores usan una decena.
const maxBarridosJPEG = 500

// naturalJPEG da, para el k-ésimo coeficiente en zigzag, su posición en el
// bloque. Las 16 últimas apuntan al 63: un barrido dañado puede saltar más allá
// del final con una racha de ceros, y libjpeg lo escribe ahí en vez de fuera.
var naturalJPEG = [80]uint8{
	0, 1, 8, 16, 9, 2, 3, 10, 17, 24, 32, 25, 18, 11, 4, 5,
	12, 19, 26, 33, 40, 48, 41, 34, 27, 20, 13, 6, 7, 14, 21, 28,
	35, 42, 49, 56, 57, 50, 43, 36, 29, 22, 15, 23, 30, 37, 44, 51,
	58, 59, 52, 45, 38, 31, 39, 46, 53, 60, 61, 54, 47, 55, 62, 63,
	63, 63, 63, 63, 63, 63, 63, 63, 63, 63, 63, 63, 63, 63, 63, 63,
}

// tablaHuffJPEG es una tabla de Huffman lista para decodificar: los códigos de
// hasta ocho bits salen de una búsqueda directa y los más largos, bit a bit.
type tablaHuffJPEG struct {
	definida bool
	mala     bool      // sus códigos no caben: solo es fatal si un barrido la usa
	maxcode  [18]int32 // el mayor código de cada longitud; -1 si no hay
	desfase  [17]int32 // de un código de esa longitud a su índice en valores
	valores  [256]byte
	rapida   [256]uint16 // largo<<8 | símbolo de los códigos de hasta 8 bits
	maxSimb  byte
}

// construir monta la tabla con los recuentos por longitud de DHT. Si los
// códigos no caben en su longitud queda mala, que libjpeg tiene por tabla
// corrupta cuando va a usarla.
func (t *tablaHuffJPEG) construir(cuentas [17]int, valores []byte) {
	*t = tablaHuffJPEG{definida: true}
	t.mala = !t.montar(cuentas, valores)
}

func (t *tablaHuffJPEG) montar(cuentas [17]int, valores []byte) bool {
	copy(t.valores[:], valores)
	codigo, k := int32(0), int32(0)
	for l := 1; l <= 16; l++ {
		n := int32(cuentas[l]) //nolint:gosec // G115: un recuento de DHT, hasta 256
		// Ningún código puede ser todo unos; libjpeg tiene la tabla por corrupta.
		if codigo+n >= 1<<l {
			return false
		}
		t.desfase[l] = k - codigo
		t.maxcode[l] = -1
		if n > 0 {
			t.maxcode[l] = codigo + n - 1
		}
		for i := range n {
			if l <= 8 {
				c := codigo + i
				for ext := range 1 << (8 - l) {
					t.rapida[int(c)<<(8-l)|ext] = uint16(l)<<8 | uint16(valores[k+i])
				}
			}
		}
		codigo += n
		k += n
		codigo <<= 1
	}
	t.maxcode[17] = math.MaxInt32
	for _, v := range valores {
		t.maxSimb = max(t.maxSimb, v)
	}
	return true
}

// bitsJPEG lee los datos de un barrido como lo hace libjpeg: FF 00 es un FF de
// datos, los FF de relleno se saltan, y al llegar a un marcador o al final ya no
// lee más. Lo que se pida de ahí en adelante son ceros, y faltan lo anota: el
// resto del segmento se deja a cero.
type bitsJPEG struct {
	d       []byte
	pos     int    // siguiente byte; con enMarca, el FF del marcador
	acc     uint64 // los n bits de abajo son los que quedan por leer
	n       int
	enMarca bool
	faltan  bool
}

// cargar mete un byte de datos más. false si lo que sigue es un marcador o el
// final.
func (b *bitsJPEG) cargar() bool {
	if b.enMarca {
		return false
	}
	if b.pos >= len(b.d) {
		b.enMarca = true
		return false
	}
	c := b.d[b.pos]
	if c == 0xFF {
		j := b.pos + 1
		for j < len(b.d) && b.d[j] == 0xFF {
			j++
		}
		if j >= len(b.d) || b.d[j] != 0 {
			b.pos, b.enMarca = j-1, true
			return false
		}
		b.pos = j
	}
	b.pos++
	b.acc = b.acc<<8 | uint64(c)
	b.n += 8
	return true
}

// asegurar deja al menos k bits de datos en el acumulador, si los hay.
func (b *bitsJPEG) asegurar(k int) bool {
	for b.n < k {
		if !b.cargar() {
			return false
		}
	}
	return true
}

func (b *bitsJPEG) bit() int {
	if b.n == 0 && !b.cargar() {
		b.faltan = true
		return 0
	}
	b.n--
	return int(b.acc>>b.n) & 1 //nolint:gosec // G115: solo cuenta el bit de abajo
}

// bits lee k bits (k ≤ 16), con ceros detrás si los datos se acaban.
func (b *bitsJPEG) bits(k int) int {
	if k == 0 {
		return 0
	}
	if b.asegurar(k) {
		b.n -= k
		return int(b.acc>>b.n) & (1<<k - 1) //nolint:gosec // G115: solo cuentan los k bits de abajo
	}
	v := 0
	for range k {
		v = v<<1 | b.bit()
	}
	return v
}

// decodificar lee un símbolo. Un código que no está en la tabla consume 17 bits
// y da 0, como en libjpeg.
func (b *bitsJPEG) decodificar(t *tablaHuffJPEG) int {
	if b.asegurar(8) {
		if v := t.rapida[b.acc>>(b.n-8)&0xFF]; v != 0 {
			b.n -= int(v >> 8)
			return int(v & 0xFF)
		}
	}
	codigo := int32(0)
	for l := 1; l <= 16; l++ {
		codigo = codigo<<1 | int32(b.bit()) //nolint:gosec // G115: un bit
		if codigo <= t.maxcode[l] {
			return int(t.valores[codigo+t.desfase[l]])
		}
	}
	b.bit()
	return 0
}

// extenderJPEG da el valor con signo de los s bits de una diferencia (F.12).
func extenderJPEG(v, s int) int {
	if s > 0 && v < 1<<(s-1) {
		return v - (1 << s) + 1
	}
	return v
}

// compJPEG es una componente del marco.
type compJPEG struct {
	id          byte
	h, v, tq    int
	q           [64]int32 // la tabla de cuantificación, en orden natural
	conTabla    bool      // ya se fijó su tabla, en su primer barrido
	bw, bh      int       // bloques por fila y por columna, con el relleno
	ancho, alto int       // muestras útiles
	plano       []byte    // bw·8 × bh·8 muestras
	coef        []int16   // progresivo: 64 por bloque, en orden natural
	pred        int
	td, ta      int
}

// decJPEG es el estado del decodificador.
type decJPEG struct {
	b                  bitsJPEG
	cuant              [4][64]int32
	hayCuant           [4]bool
	dc, ac             [4]tablaHuffJPEG
	comps              []compJPEG
	ancho, alto        int
	hmax, vmax         int
	mcux, mcuy         int
	progresivo, marco  bool
	intervalo, proxRST int
	eobrun             int
	lect               lecturaJPEG // JFIF, Adobe y los nombres, para decidir el color
	barridos           int
	variosBarridos     bool // progresivo, o el primer barrido no lleva todas las componentes
	detenido           bool // un reinicio que no era el que tocaba paró la lectura
	corte              int  // y desde esta fila de la imagen no se entregó nada
}

// jpegTolerante decodifica un JPEG con la tolerancia de libjpeg.
func jpegTolerante(d []byte) (image.Image, error) {
	if len(d) < 4 || d[0] != 0xFF || d[1] != 0xD8 {
		return nil, errJPEGIlegible
	}
	// PDFium lee un JPEG que no acaba en EOI como si le faltaran los dos últimos
	// bytes: cortado a cualquier altura, lo que pinta coincide píxel a píxel con
	// leerlo así, y no con leerlo entero (medido en 4:4:4, donde no interviene
	// la ampliación de la croma).
	if !bytes.HasSuffix(d, finJPEG) {
		d = d[:len(d)-2]
	}
	j := &decJPEG{b: bitsJPEG{d: d, pos: 2}}
	for {
		m, ok := j.proximaMarca()
		// Al acabarse los datos, libjpeg se inventa un EOI. Y un JPEG de un solo
		// barrido lo entrega fila a fila mientras lo lee: lo que venga detrás ya
		// no cambia la imagen.
		if !ok || m == 0xD9 || j.detenido || (j.barridos > 0 && !j.variosBarridos) {
			break
		}
		// Uno de varios barridos lo absorbe entero antes de entregar nada, y un
		// error fatal en cualquier punto lo deja sin imagen; también un segmento
		// que el final deja a medias (PDFium pinta un rectángulo negro).
		seg, ok := j.segmento(m)
		if !ok || !j.atender(m, seg) {
			return nil, errJPEGIlegible
		}
	}
	// De varios barridos, parar en un reinicio es como un error fatal: PDFium
	// tampoco entrega nada.
	if j.barridos == 0 || (j.detenido && j.variosBarridos) {
		return nil, errJPEGIlegible
	}
	return j.imagen()
}

// proximaMarca salta hasta el siguiente marcador y lo consume. false si se
// acaban los datos, que libjpeg lee como un EOI.
func (j *decJPEG) proximaMarca() (byte, bool) {
	d, p := j.b.d, j.b.pos
	for {
		for p < len(d) && d[p] != 0xFF {
			p++
		}
		q := p + 1
		for q < len(d) && d[q] == 0xFF {
			q++
		}
		if q >= len(d) {
			j.b.pos = len(d)
			return 0, false
		}
		if d[q] != 0 {
			j.b.pos = q + 1
			return d[q], true
		}
		p = q + 1
	}
}

// segmento devuelve el cuerpo del segmento del marcador recién leído y avanza
// detrás. Los marcadores sin parámetros (RSTn, TEM) dan uno vacío.
func (j *decJPEG) segmento(m byte) ([]byte, bool) {
	if m == 0x01 || (m >= 0xD0 && m <= 0xD7) {
		return nil, true
	}
	d, p := j.b.d, j.b.pos
	if p+2 > len(d) {
		return nil, false
	}
	n := int(d[p])<<8 | int(d[p+1])
	if n < 2 || p+n > len(d) {
		return nil, false
	}
	j.b.pos = p + n
	return d[p+2 : p+n], true
}

// atender interpreta un segmento. false si libjpeg lo tendría por fatal: un
// segundo SOF o SOI, un SOF sin pérdida, jerárquico o aritmético, una tabla o
// un barrido mal formados, y los marcadores reservados (JPG, DHP, EXP, JPGn y
// RESn), que libjpeg rechaza por si anuncian una extensión que no conoce.
func (j *decJPEG) atender(m byte, seg []byte) bool {
	switch {
	case m == 0xC0 || m == 0xC1 || m == 0xC2:
		return !j.marco && j.leerSOF(seg, m == 0xC2)
	case m == 0xC4:
		return j.leerDHT(seg)
	case m == 0xDB:
		return j.leerDQT(seg)
	case m == 0xDD:
		if len(seg) != 2 {
			return false
		}
		j.intervalo = int(seg[0])<<8 | int(seg[1])
	case m == 0xDA:
		return j.marco && j.barrido(seg)
	case m == 0xE0 || m == 0xEE:
		j.lect.segmento(m, seg)
	case m == 0xCC:
		return dacValido(seg)
	case m == 0x01, m >= 0xD0 && m <= 0xD7, m == 0xDC, m >= 0xE1 && m <= 0xEF, m == 0xFE:
		// TEM, RSTn sueltos, DNL, APPn y COM: se saltan.
	default:
		return false
	}
	return true
}

// dacValido dice si libjpeg admite un DAC, las condiciones de la codificación
// aritmética: aunque aquí no se use, lo lee, y uno mal formado es fatal. Van
// por parejas de índice (16 tablas de continua y 16 de alterna) y valor, y en
// las de continua el límite inferior no puede pasar del superior.
func dacValido(seg []byte) bool {
	if len(seg)%2 != 0 {
		return false
	}
	for k := 0; k < len(seg); k += 2 {
		indice, v := seg[k], seg[k+1]
		if indice >= 32 || (indice < 16 && v&15 > v>>4) {
			return false
		}
	}
	return true
}

// leerSOF lee el marco: tamaño y componentes, de 8 bits.
func (j *decJPEG) leerSOF(seg []byte, progresivo bool) bool {
	if len(seg) < 6 || seg[0] != 8 {
		return false
	}
	j.alto, j.ancho = int(seg[1])<<8|int(seg[2]), int(seg[3])<<8|int(seg[4])
	n := int(seg[5])
	if j.ancho == 0 || j.alto == 0 || (n != 1 && n != 3 && n != 4) || len(seg) < 6+3*n ||
		!imagenDentroDelLimite(j.ancho, j.alto) {
		return false
	}
	j.comps = make([]compJPEG, 4)[:n] // n es 1, 3 o 4
	for i := range j.comps {
		c := &j.comps[i]
		c.id, c.h, c.v, c.tq = seg[6+3*i], int(seg[7+3*i]>>4), int(seg[7+3*i]&15), int(seg[8+3*i])
		if c.h < 1 || c.h > 4 || c.v < 1 || c.v > 4 || c.tq > 3 {
			return false
		}
		if i < 3 {
			j.lect.ids[i] = c.id
		}
		j.hmax, j.vmax = max(j.hmax, c.h), max(j.vmax, c.v)
	}
	j.mcux = (j.ancho + 8*j.hmax - 1) / (8 * j.hmax)
	j.mcuy = (j.alto + 8*j.vmax - 1) / (8 * j.vmax)
	for i := range j.comps {
		c := &j.comps[i]
		// Un muestreo que no divide al mayor no se sabe ampliar, tampoco en
		// libjpeg.
		if j.hmax%c.h != 0 || j.vmax%c.v != 0 {
			return false
		}
		c.bw, c.bh = j.mcux*c.h, j.mcuy*c.v
		c.ancho = (j.ancho*c.h + j.hmax - 1) / j.hmax
		c.alto = (j.alto*c.v + j.vmax - 1) / j.vmax
	}
	j.progresivo, j.marco = progresivo, true
	return true
}

// reservar pide la memoria de las componentes al llegar al primer barrido: en
// un progresivo, los coeficientes; en uno secuencial, las muestras, en gris 128,
// que es lo que da un bloque a cero y lo que queda donde no lleguen los datos.
func (j *decJPEG) reservar() {
	for i := range j.comps {
		c := &j.comps[i]
		if j.progresivo {
			c.coef = make([]int16, 64*c.bw*c.bh)
			continue
		}
		c.plano = make([]byte, 64*c.bw*c.bh)
		for k := range c.plano {
			c.plano[k] = 128
		}
	}
}

func (j *decJPEG) leerDQT(seg []byte) bool {
	for len(seg) > 0 {
		pq, tq := int(seg[0]>>4), int(seg[0]&15)
		if pq > 1 {
			pq = 1 // libjpeg lee de 16 bits cualquier precisión que no sea 0
		}
		largo := 1 + 64*(pq+1)
		if tq > 3 || len(seg) < largo {
			return false
		}
		for k := range 64 {
			v := int32(seg[1+k])
			if pq == 1 {
				v = int32(seg[1+2*k])<<8 | int32(seg[2+2*k])
			}
			j.cuant[tq][naturalJPEG[k]] = v
		}
		j.hayCuant[tq] = true
		seg = seg[largo:]
	}
	return true
}

func (j *decJPEG) leerDHT(seg []byte) bool {
	for len(seg) > 0 {
		if len(seg) < 17 {
			return false
		}
		tc, th := seg[0]>>4, int(seg[0]&15)
		var cuentas [17]int
		total := 0
		for l := 1; l <= 16; l++ {
			cuentas[l] = int(seg[l])
			total += cuentas[l]
		}
		if tc > 1 || th > 3 || total > 256 || len(seg) < 17+total {
			return false
		}
		t := &j.dc[th]
		if tc == 1 {
			t = &j.ac[th]
		}
		t.construir(cuentas, seg[17:17+total])
		seg = seg[17+total:]
	}
	return true
}

// barrido lee la cabecera de un SOS y decodifica sus datos, que empiezan justo
// detrás.
func (j *decJPEG) barrido(seg []byte) bool {
	b, ok := j.leerSOS(seg)
	if !ok || j.barridos >= maxBarridosJPEG || !j.fijarTablas(b) {
		return false
	}
	if j.barridos == 0 {
		j.reservar()
		j.variosBarridos = j.progresivo || len(b.en) < len(j.comps)
	}
	j.b.acc, j.b.n, j.b.enMarca, j.b.faltan = 0, 0, false, false
	j.eobrun, j.proxRST = 0, 0
	j.barridos++
	j.decodificarBarrido(b)
	// Detrás vienen los marcadores: desde el que haya parado la lectura o desde
	// donde se quedó, saltando lo que sobre.
	j.b.n = 0
	return true
}

// barridoJPEG es la cabecera de un barrido: sus componentes y, en un
// progresivo, la banda de coeficientes y la aproximación sucesiva.
type barridoJPEG struct {
	en             []*compJPEG
	ss, se, ah, al int
}

// leerSOS lee la cabecera de un barrido. false si libjpeg la rechaza.
func (j *decJPEG) leerSOS(seg []byte) (barridoJPEG, bool) {
	var b barridoJPEG
	if len(seg) < 1 {
		return b, false
	}
	ns := int(seg[0])
	if ns < 1 || ns > 4 || len(seg) != 4+2*ns {
		return b, false
	}
	b.en = make([]*compJPEG, ns)
	bloques := 0
	for i := range ns {
		var c *compJPEG
		for k := range j.comps {
			if j.comps[k].id == seg[1+2*i] {
				c = &j.comps[k]
			}
		}
		if c == nil || slices.Contains(b.en[:i], c) {
			return b, false
		}
		c.td, c.ta = int(seg[2+2*i]>>4), int(seg[2+2*i]&15)
		if c.td > 3 || c.ta > 3 {
			return b, false
		}
		b.en[i] = c
		bloques += c.h * c.v
	}
	if ns > 1 && bloques > 10 {
		return b, false
	}
	if !j.progresivo {
		b.se = 63
		return b, true
	}
	b.ss, b.se = int(seg[1+2*ns]), int(seg[2+2*ns])
	b.ah, b.al = int(seg[3+2*ns]>>4), int(seg[3+2*ns]&15)
	return b, b.bandaValida()
}

// bandaValida dice si un progresivo admite esos parámetros: la continua va sola
// y la alterna de una en una componente, y cada refinado baja un bit.
func (b barridoJPEG) bandaValida() bool {
	if b.al > 13 || (b.ah != 0 && b.al != b.ah-1) {
		return false
	}
	if b.ss == 0 {
		return b.se == 0
	}
	return b.ss <= b.se && b.se <= 63 && len(b.en) == 1
}

// fijarTablas comprueba que están las tablas que va a usar el barrido —la de
// continua, con diferencias de hasta 15 bits— y deja en cada componente la de
// cuantificación, que se queda con la de su primer barrido.
func (j *decJPEG) fijarTablas(b barridoJPEG) bool {
	necesitaDC, necesitaAC := b.ss == 0 && b.ah == 0, b.se > 0
	for _, c := range b.en {
		if dc := &j.dc[c.td]; necesitaDC && (!dc.definida || dc.mala || dc.maxSimb > 15) {
			return false
		}
		if ac := &j.ac[c.ta]; necesitaAC && (!ac.definida || ac.mala) {
			return false
		}
		if !c.conTabla {
			if !j.hayCuant[c.tq] {
				return false
			}
			c.q, c.conTabla = j.cuant[c.tq], true
		}
		c.pred = 0
	}
	return true
}

// decodificarBarrido recorre los datos del barrido hasta el final, o hasta un
// reinicio que no es el que toca.
func (j *decJPEG) decodificarBarrido(b barridoJPEG) {
	en, ns := b.en, len(b.en)
	// Una componente sola va bloque a bloque, solo los que cubren la imagen;
	// varias, por unidades (MCU) con sus h×v bloques cada una.
	var ancho, alto int
	if ns == 1 {
		ancho, alto = (en[0].ancho+7)/8, (en[0].alto+7)/8
	} else {
		ancho, alto = j.mcux, j.mcuy
	}
	for m := range ancho * alto {
		if j.intervalo > 0 && m > 0 && m%j.intervalo == 0 && !j.reiniciar(en) {
			// Lo que no se entregó es la fila de MCU entera en que se paró: libjpeg
			// entrega de una en una. Con una sola componente, la fila es de v
			// bloques.
			fila := m / ancho
			if ns == 1 {
				fila /= en[0].v
			}
			j.detenido, j.corte = true, fila*8*j.vmax
			break
		}
		if j.b.faltan {
			if j.intervalo == 0 {
				break // nada puede devolver los datos: el resto queda como está
			}
			continue
		}
		mx, my := m%ancho, m/ancho
		for _, c := range en {
			if ns == 1 {
				j.bloque(c, mx, my, b)
				continue
			}
			for by := range c.v {
				for bx := range c.h {
					j.bloque(c, mx*c.h+bx, my*c.v+by, b)
				}
			}
		}
	}
}

// reiniciar atiende un marcador de reinicio. false si no es el que toca: libjpeg
// se resincroniza (jpeg_resync_to_restart), pero PDFium deja ahí la lectura, y
// tanto da que el marcador falte, sea otro reinicio u otro marcador, o que los
// datos se acaben antes (medido con uno de cada). Lo que va antes del marcador
// sin descodificar se salta, como en libjpeg.
func (j *decJPEG) reiniciar(en []*compJPEG) bool {
	j.b.n, j.b.enMarca = 0, false
	esperado := byte(0xD0 + j.proxRST) //nolint:gosec // G115: de D0 a D7
	j.proxRST = (j.proxRST + 1) & 7
	if m, ok := j.proximaMarca(); !ok || m != esperado {
		return false
	}
	for _, c := range en {
		c.pred = 0
	}
	j.eobrun = 0
	j.b.faltan = false
	return true
}

// bloque decodifica un bloque de la componente c en el barrido en curso.
func (j *decJPEG) bloque(c *compJPEG, bx, by int, b barridoJPEG) {
	if !j.progresivo {
		var blk [64]int16
		j.bloqueBase(c, &blk)
		idctJPEG(&blk, &c.q, c.plano[by*8*c.bw*8+bx*8:], c.bw*8)
		return
	}
	i := 64 * (by*c.bw + bx)
	blk := (*[64]int16)(c.coef[i : i+64])
	switch {
	case b.ss == 0 && b.ah == 0:
		s := j.b.decodificar(&j.dc[c.td])
		c.pred += extenderJPEG(j.b.bits(s), s)
		blk[0] = int16(c.pred << b.al) //nolint:gosec // G115: libjpeg lo guarda en 16 bits
	case b.ss == 0:
		if j.b.bit() != 0 {
			blk[0] |= 1 << b.al
		}
	case b.ah == 0:
		j.acPrimero(c, blk, b.ss, b.se, b.al)
	default:
		j.acRefinar(c, blk, b.ss, b.se, b.al)
	}
}

// bloqueBase decodifica un bloque secuencial entero.
func (j *decJPEG) bloqueBase(c *compJPEG, blk *[64]int16) {
	s := j.b.decodificar(&j.dc[c.td])
	c.pred += extenderJPEG(j.b.bits(s), s)
	blk[0] = int16(c.pred) //nolint:gosec // G115: libjpeg lo guarda en 16 bits
	t := &j.ac[c.ta]
	for k := 1; k < 64; k++ {
		rs := j.b.decodificar(t)
		r, s := rs>>4, rs&15
		if s == 0 {
			if r != 15 {
				return
			}
			k += 15
			continue
		}
		k += r
		blk[naturalJPEG[k]] = int16(extenderJPEG(j.b.bits(s), s)) //nolint:gosec // G115: cabe en 16 bits
	}
}

// acPrimero es la primera pasada de una banda de alterna (G.1.2.2).
func (j *decJPEG) acPrimero(c *compJPEG, blk *[64]int16, ss, se, al int) {
	if j.eobrun > 0 {
		j.eobrun--
		return
	}
	t := &j.ac[c.ta]
	for k := ss; k <= se; k++ {
		rs := j.b.decodificar(t)
		r, s := rs>>4, rs&15
		if s == 0 {
			if r == 15 {
				k += 15
				continue
			}
			j.eobrun = 1<<r + j.b.bits(r) - 1
			return
		}
		k += r
		blk[naturalJPEG[k]] = int16(extenderJPEG(j.b.bits(s), s) << al) //nolint:gosec // G115: libjpeg lo guarda en 16 bits
	}
}

// acRefinar es una pasada de refinamiento de una banda de alterna (G.1.2.3): un
// bit más de cada coeficiente ya distinto de cero y los que dejan de serlo.
func (j *decJPEG) acRefinar(c *compJPEG, blk *[64]int16, ss, se, al int) {
	p1, m1 := int16(1)<<al, int16(-1)<<al
	k := ss
	if j.eobrun == 0 {
		t := &j.ac[c.ta]
		for ; k <= se; k++ {
			rs := j.b.decodificar(t)
			r, s := rs>>4, rs&15
			var nuevo int16
			if s != 0 {
				nuevo = m1
				if j.b.bit() != 0 {
					nuevo = p1
				}
			} else if r != 15 {
				j.eobrun = 1<<r + j.b.bits(r)
				break
			}
			k = j.corregirBanda(blk, k, se, r, p1)
			if nuevo != 0 {
				blk[naturalJPEG[k]] = nuevo
			}
		}
	}
	if j.eobrun > 0 {
		j.corregirBanda(blk, k, se, 64, p1)
		j.eobrun--
	}
}

// corregirBanda da su bit de refinamiento a cada coeficiente que ya no es cero,
// desde k, hasta pasar `ceros` que lo son. Devuelve dónde se queda: el
// siguiente cero, o se+1.
func (j *decJPEG) corregirBanda(blk *[64]int16, k, se, ceros int, p1 int16) int {
	for ; k <= se; k++ {
		z := naturalJPEG[k]
		if blk[z] == 0 {
			if ceros == 0 {
				break
			}
			ceros--
			continue
		}
		if j.b.bit() == 0 || blk[z]&p1 != 0 {
			continue
		}
		if blk[z] > 0 {
			blk[z] += p1
		} else {
			blk[z] -= p1
		}
	}
	return k
}

// cosIDCT[x][u] = C(u)/2 · cos((2x+1)uπ/16), con C(0) = 1/√2.
var cosIDCT = func() (t [8][8]float64) {
	for x := range 8 {
		for u := range 8 {
			c := 0.5
			if u == 0 {
				c = 0.5 / math.Sqrt2
			}
			t[x][u] = c * math.Cos(float64(2*x+1)*float64(u)*math.Pi/16)
		}
	}
	return t
}()

// idctJPEG descuantifica un bloque y escribe sus 8×8 muestras en dst. Redondea
// la mitad hacia arriba, como libjpeg. Cada producto va convertido para que en
// arm64 no se fusione con la suma, que redondearía distinto que en amd64.
func idctJPEG(blk *[64]int16, q *[64]int32, dst []byte, paso int) {
	var f [64]float64
	soloContinua := true
	for i, v := range blk {
		f[i] = float64(int32(v) * q[i])
		if i > 0 && v != 0 {
			soloContinua = false
		}
	}
	if soloContinua {
		m := muestraJPEG(f[0] / 8)
		for y := range 8 {
			fila := dst[y*paso : y*paso+8]
			for x := range fila {
				fila[x] = m
			}
		}
		return
	}
	var t [64]float64
	for v := range 8 {
		fila := f[v*8 : v*8+8]
		for x := range 8 {
			s := 0.0
			for u, c := range cosIDCT[x] {
				s += float64(c * fila[u])
			}
			t[v*8+x] = s
		}
	}
	for y := range 8 {
		for x := range 8 {
			s := 0.0
			for v, c := range cosIDCT[y] {
				s += float64(c * t[v*8+x])
			}
			dst[y*paso+x] = muestraJPEG(s)
		}
	}
}

// muestraJPEG redondea una muestra de la IDCT, le suma 128 y la recorta. En las
// zonas de basura de un JPEG dañado libjpeg da otra cosa, que no se ha sabido
// imitar: dar la vuelta módulo 1024, como haría su tabla de límites, se parece
// aún menos (medido con PIL).
func muestraJPEG(s float64) byte {
	return byte(min(max(math.Floor(s+0.5)+128, 0), 255))
}

// imagen junta las componentes en la imagen de salida.
func (j *decJPEG) imagen() (image.Image, error) {
	if j.progresivo {
		j.transformar()
	}
	var img image.Image
	switch len(j.comps) {
	case 1:
		// Una sola componente se lee a su propia resolución.
		c := &j.comps[0]
		img = &image.Gray{Pix: c.plano, Stride: c.bw * 8, Rect: image.Rect(0, 0, j.ancho, j.alto)}
	case 3:
		img = j.imagenDeTres()
	case 4:
		img = j.imagenDeCuatro()
	default:
		return nil, errJPEGIlegible
	}
	if j.detenido {
		img = j.apagar(img)
	}
	return img, nil
}

// transformar pasa los coeficientes de un progresivo, ya completos, a muestras.
func (j *decJPEG) transformar() {
	for i := range j.comps {
		c := &j.comps[i]
		c.plano = make([]byte, 64*c.bw*c.bh)
		for by := range c.bh {
			for bx := range c.bw {
				k := 64 * (by*c.bw + bx)
				idctJPEG((*[64]int16)(c.coef[k:k+64]), &c.q, c.plano[by*8*c.bw*8+bx*8:], c.bw*8)
			}
		}
		c.coef = nil
	}
}

// plano es una componente como la amplía libjpeg.
func (j *decJPEG) plano(i int) planoJPEG {
	c := &j.comps[i]
	return planoJPEG{pix: c.plano, paso: c.bw * 8, ancho: c.ancho, alto: c.alto, fx: j.hmax / c.h, fy: j.vmax / c.v}
}

func (j *decJPEG) imagenDeTres() image.Image {
	r := image.Rect(0, 0, j.ancho, j.alto)
	rgb := j.lect.esRGB()
	// Con un submuestreo de los corrientes sale como lo da Go, en planos, que
	// ocupa la mitad.
	c0, c1, c2 := &j.comps[0], &j.comps[1], &j.comps[2]
	if prop := submuestreoDe(j.hmax/c1.h, j.vmax/c1.v); !rgb && prop >= 0 &&
		c0.h == j.hmax && c0.v == j.vmax && c1.h == c2.h && c1.v == c2.v {
		return &image.YCbCr{
			Y: c0.plano, Cb: c1.plano, Cr: c2.plano,
			YStride: c0.bw * 8, CStride: c1.bw * 8, SubsampleRatio: prop, Rect: r,
		}
	}
	out := image.NewRGBA(r)
	filas := j.filasAmpliadas()
	for y := range j.alto {
		m, dst := filas(y), out.Pix[y*out.Stride:]
		for x := range j.ancho {
			p := dst[4*x : 4*x+4 : 4*x+4]
			p[0], p[1], p[2], p[3] = m[0][x], m[1][x], m[2][x], 255
			if !rgb {
				p[0], p[1], p[2] = rgbDeYCC(p[0], p[1], p[2])
			}
		}
	}
	return out
}

// filasAmpliadas da una función que lee la fila y de todas las componentes a la
// resolución de la imagen. Lo que devuelve vale hasta la siguiente.
func (j *decJPEG) filasAmpliadas() func(y int) [4][]byte {
	var planos [4]planoJPEG
	var bufs [4][]byte
	for i := range j.comps {
		planos[i] = j.plano(i)
		bufs[i] = make([]byte, j.ancho+2*planos[i].fx)
	}
	return func(y int) (m [4][]byte) {
		for i := range j.comps {
			m[i] = planos[i].fila(bufs[i], 0, j.ancho, y)
		}
		return m
	}
}

// imagenDeCuatro sigue la convención de Go: el CMYK sale con las cuatro tintas
// invertidas, y un YCCK, con el RGB de su YCbCr en las tres primeras y el negro
// invertido.
func (j *decJPEG) imagenDeCuatro() image.Image {
	out := image.NewCMYK(image.Rect(0, 0, j.ancho, j.alto))
	ycck := j.lect.adobe && j.lect.transformada != 0
	filas := j.filasAmpliadas()
	for y := range j.alto {
		m, dst := filas(y), out.Pix[y*out.Stride:]
		for x := range j.ancho {
			p := dst[4*x : 4*x+4 : 4*x+4]
			p[0], p[1], p[2], p[3] = m[0][x], m[1][x], m[2][x], 255-m[3][x]
			if ycck {
				p[0], p[1], p[2] = rgbDeYCC(p[0], p[1], p[2])
			} else {
				p[0], p[1], p[2] = 255-p[0], 255-p[1], 255-p[2]
			}
		}
	}
	return out
}

// apagar pinta de negro, como PDFium, las filas que libjpeg no entregó. Si
// amplía la croma con las filas de alrededor, la última franja de la fila de MCU
// anterior, que espera a la siguiente, tampoco llegó.
//
// El negro de PDFium está en dos sitios según la imagen (medido con /Decode
// invertido): en una de gris es la muestra 0, y el /Decode [1 0] la deja
// blanca; en una de color es el píxel ya convertido, y no hay /Decode que lo
// cambie. Aquí se escribe en las muestras: el gris sale igual, y el color, negro
// salvo con un /Decode que invierta, que lo aclara.
func (j *decJPEG) apagar(img image.Image) image.Image {
	desde := j.corte
	if desde > 0 && j.ampliaConContexto() {
		desde -= j.vmax
	}
	switch m := img.(type) {
	case *image.Gray:
		clear(m.Pix[min(desde*m.Stride, len(m.Pix)):])
	case *image.CMYK:
		// En la convención de Go, las tintas a tope, invertidas.
		clear(m.Pix[min(desde*m.Stride, len(m.Pix)):])
	case *image.YCbCr:
		// La croma de la última franja que sí llegó se amplía con la de la
		// siguiente, que no se puede borrar: el negro va en RGB.
		return j.apagar(trozoRGBA(m, m.Rect))
	case *image.RGBA:
		draw.Draw(m, image.Rect(0, desde, j.ancho, j.alto), image.Black, image.Point{}, draw.Src)
	}
	return img
}

// ampliaConContexto dice si libjpeg amplía alguna componente con las filas de
// alrededor: la que va a la mitad en vertical, sola o en los dos sentidos.
func (j *decJPEG) ampliaConContexto() bool {
	for i := range j.comps {
		if p := j.plano(i); p.fy == 2 && p.suaviza() {
			return true
		}
	}
	return false
}

// configJPEG da el tamaño y el modelo de color de un JPEG como
// jpeg.DecodeConfig, y si Go no lo lee, como lo leería el decodificador propio.
func configJPEG(d []byte) (image.Config, error) {
	if cfg, err := jpeg.DecodeConfig(bytes.NewReader(d)); err == nil {
		return cfg, nil
	}
	j, ok := marcoJPEG(d)
	if !ok {
		return image.Config{}, errJPEGIlegible
	}
	cfg := image.Config{Width: j.ancho, Height: j.alto, ColorModel: color.GrayModel}
	switch len(j.comps) {
	case 3:
		cfg.ColorModel = color.YCbCrModel
		if j.lect.esRGB() {
			cfg.ColorModel = color.RGBAModel
		}
	case 4:
		cfg.ColorModel = color.CMYKModel
	}
	return cfg, nil
}

// marcoJPEG lee los segmentos hasta el marco: el tamaño y las componentes, sin
// reservar su memoria.
func marcoJPEG(d []byte) (*decJPEG, bool) {
	if len(d) < 4 || d[0] != 0xFF || d[1] != 0xD8 {
		return nil, false
	}
	j := &decJPEG{b: bitsJPEG{d: d, pos: 2}}
	for !j.marco {
		m, ok := j.proximaMarca()
		if !ok || m == 0xD9 || m == 0xDA {
			return nil, false
		}
		seg, ok := j.segmento(m)
		if !ok || !j.atender(m, seg) {
			return nil, false
		}
	}
	return j, true
}

// tintasReducidas dice si es un JPEG de cuatro componentes con alguna a menos
// resolución. Go las amplía repitiendo y las entrega ya juntas en un CMYK, cuando
// ya no se pueden suavizar.
func tintasReducidas(d []byte) bool {
	j, ok := marcoJPEG(d)
	return ok && len(j.comps) == 4 && slices.ContainsFunc(j.comps, func(c compJPEG) bool {
		return c.h != j.hmax || c.v != j.vmax
	})
}
