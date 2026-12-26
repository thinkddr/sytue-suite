// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package codigos

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// QR (ISO/IEC 18004) en modo byte, de la versión 1 a la 40 y con los cuatro niveles de
// corrección. Nació en Sytue ID para el URI otpauth:// del enrolamiento TOTP.

// Los niveles de corrección, en el orden del /ECC de un campo de código de barras.
const (
	NivelL = iota // recupera un 7 %
	NivelM        // un 15 %
	NivelQ        // un 25 %
	NivelH        // un 30 %
)

// eccPorBloque y bloques son, por nivel y versión, las palabras de corrección de cada bloque
// y cuántos bloques hay (tabla 9). Lo demás se deduce de la capacidad de la versión.
var (
	eccPorBloque = [4][40]int{
		{7, 10, 15, 20, 26, 18, 20, 24, 30, 18, 20, 24, 26, 30, 22, 24, 28, 30, 28, 28, 28, 28, 30, 30, 26, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},
		{10, 16, 26, 18, 24, 16, 18, 22, 22, 26, 30, 22, 22, 24, 24, 28, 28, 26, 26, 26, 26, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28},
		{13, 22, 18, 26, 18, 24, 18, 22, 20, 24, 28, 26, 24, 20, 30, 24, 28, 28, 26, 30, 28, 30, 30, 30, 30, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},
		{17, 28, 22, 16, 22, 28, 26, 26, 24, 28, 24, 28, 22, 24, 24, 30, 28, 28, 26, 28, 30, 24, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},
	}
	bloques = [4][40]int{
		{1, 1, 1, 1, 1, 2, 2, 2, 2, 4, 4, 4, 4, 4, 6, 6, 6, 6, 7, 8, 8, 9, 9, 10, 12, 12, 12, 13, 14, 15, 16, 17, 18, 19, 19, 20, 21, 22, 24, 25},
		{1, 1, 1, 2, 2, 4, 4, 4, 5, 5, 5, 8, 9, 9, 10, 10, 11, 13, 14, 16, 17, 17, 18, 20, 21, 23, 25, 26, 28, 29, 31, 33, 35, 37, 38, 40, 43, 45, 47, 49},
		{1, 1, 2, 2, 4, 4, 6, 6, 8, 8, 8, 10, 12, 16, 12, 17, 16, 18, 21, 20, 23, 23, 25, 27, 29, 34, 34, 35, 38, 40, 43, 45, 48, 51, 53, 56, 59, 62, 65, 68},
		{1, 1, 2, 4, 4, 4, 5, 6, 8, 8, 11, 11, 16, 16, 18, 16, 19, 21, 25, 25, 25, 34, 30, 32, 35, 37, 40, 42, 45, 48, 51, 54, 57, 60, 63, 66, 70, 74, 77, 81},
	}
)

// ecSpec es lo que cabe en una versión y un nivel: las palabras de datos y cómo se reparten.
// Los primeros bloques llevan una menos que los demás cuando no salen justas.
type ecSpec struct {
	dataCodewords, ecPerBlock, blocks int
}

func specDe(version, nivel int) ecSpec {
	s := ecSpec{ecPerBlock: eccPorBloque[nivel][version-1], blocks: bloques[nivel][version-1]}
	s.dataCodewords = palabrasDe(version) - s.ecPerBlock*s.blocks
	return s
}

// palabrasDe son las que caben en una versión: sus módulos sin los patrones fijos.
func palabrasDe(version int) int {
	modulos := (16*version+128)*version + 64
	if version >= 2 {
		n := version/7 + 2
		modulos -= (25*n-10)*n - 55
		if version >= 7 {
			modulos -= 36
		}
	}
	return modulos / 8
}

// alineacion son los centros (fila = columna, por simetría) de los patrones de alineación.
func alineacion(version int) []int {
	if version == 1 {
		return nil
	}
	n := version/7 + 2
	paso := (version*4 + n*2 + 1) / (n*2 - 2) * 2
	if version == 32 {
		paso = 26
	}
	pos := make([]int, n)
	pos[0] = 6
	for i, p := n-1, 4*version+10; i > 0; i, p = i-1, p-paso {
		pos[i] = p
	}
	return pos
}

// --- Codificación de datos a codewords intercalados -------------------------

// chooseVersion elige la versión más pequeña en la que caben esos bytes.
func chooseVersion(largo, nivel int, conECI bool) (int, ecSpec, error) {
	for v := 1; v <= 40; v++ {
		spec := specDe(v, nivel)
		bits := 4 + bitsDeCuenta(v) + 8*largo
		if conECI {
			bits += 12
		}
		if bits <= spec.dataCodewords*8 {
			return v, spec, nil
		}
	}
	return 0, ecSpec{}, ErrNoCabe
}

// bitsDeCuenta son los de la longitud en modo byte.
func bitsDeCuenta(version int) int {
	if version >= 10 {
		return 16
	}
	return 8
}

// makeCodewords construye el flujo de codewords (datos + EC intercalados) para el
// texto en modo byte y la versión/spec dadas.
func makeCodewords(data []byte, version int, spec ecSpec, conECI bool) []byte {
	var bits []bool
	put := func(val, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, (val>>i)&1 != 0)
		}
	}
	if conECI {
		put(0b0111, 4)
		put(eciUTF8, 8)
	}
	put(0b0100, 4) // indicador de modo byte
	put(len(data), bitsDeCuenta(version))
	for _, b := range data {
		put(int(b), 8)
	}
	// Terminador: hasta 4 ceros (menos si no cabe), y relleno a frontera de byte.
	put(0, min(spec.dataCodewords*8-len(bits), 4))
	put(0, (8-len(bits)%8)%8)
	dataCW := make([]byte, 0, spec.dataCodewords)
	for i := 0; i < len(bits); i += 8 {
		var b byte
		for j := range 8 {
			if bits[i+j] {
				b |= 1 << (7 - j)
			}
		}
		dataCW = append(dataCW, b)
	}
	// Bytes de relleno alternos (0xEC, 0x11) hasta completar la capacidad.
	pad := []byte{0xEC, 0x11}
	for i := 0; len(dataCW) < spec.dataCodewords; i++ {
		dataCW = append(dataCW, pad[i%2])
	}
	return interleave(dataCW, spec)
}

// interleave divide los codewords de datos en bloques, calcula el EC de cada uno e
// intercala datos y EC en el orden que exige el estándar (por columnas).
func interleave(dataCW []byte, spec ecSpec) []byte {
	var dataBlocks, ecBlocks [][]byte
	cortos := spec.blocks - spec.dataCodewords%spec.blocks
	for idx, b := 0, 0; b < spec.blocks; b++ {
		largo := spec.dataCodewords / spec.blocks
		if b >= cortos {
			largo++
		}
		blk := dataCW[idx : idx+largo]
		idx += largo
		dataBlocks = append(dataBlocks, blk)
		ecBlocks = append(ecBlocks, campoQR.resto(blk, spec.ecPerBlock, 0))
	}
	maxData := 0
	for _, b := range dataBlocks {
		if len(b) > maxData {
			maxData = len(b)
		}
	}
	out := make([]byte, 0, len(dataCW)+spec.ecPerBlock*len(ecBlocks))
	for i := 0; i < maxData; i++ {
		for _, b := range dataBlocks {
			if i < len(b) {
				out = append(out, b[i])
			}
		}
	}
	for i := 0; i < spec.ecPerBlock; i++ {
		for _, e := range ecBlocks {
			out = append(out, e[i])
		}
	}
	return out
}

// --- Matriz de módulos ------------------------------------------------------

// qrMatrix es la retícula de módulos. `dark` es el color (true=oscuro) e `isFn`
// marca los módulos de función (patrones fijos y áreas de formato/versión), que ni
// llevan datos ni se enmascaran. Coordenadas (x=columna, y=fila).
type qrMatrix struct {
	size  int
	nivel int
	dark  []bool
	isFn  []bool
}

func newMatrix(size int) *qrMatrix {
	return &qrMatrix{size: size, dark: make([]bool, size*size), isFn: make([]bool, size*size)}
}

func (m *qrMatrix) get(x, y int) bool    { return m.dark[y*m.size+x] }
func (m *qrMatrix) isFunc(x, y int) bool { return m.isFn[y*m.size+x] }

// fn fija un módulo de función (color + marca).
func (m *qrMatrix) fn(x, y int, dark bool) {
	m.dark[y*m.size+x] = dark
	m.isFn[y*m.size+x] = true
}

func (m *qrMatrix) clone() *qrMatrix {
	c := newMatrix(m.size)
	c.nivel = m.nivel
	copy(c.dark, m.dark)
	copy(c.isFn, m.isFn)
	return c
}

// encode construye la matriz QR completa (con la mejor máscara ya aplicada).
func encode(text string, nivel int) (*qrMatrix, error) {
	conECI := !esASCII(text)
	version, spec, err := chooseVersion(len(text), nivel, conECI)
	if err != nil {
		return nil, err
	}
	cw := makeCodewords([]byte(text), version, spec, conECI)
	m := newMatrix(17 + 4*version)
	m.nivel = nivel
	drawFunctionPatterns(m, version)
	drawCodewords(m, cw)
	applyBestMask(m, version)
	return m, nil
}

// QR es el código QR del texto, de la versión más pequeña en la que cabe.
func QR(texto string, nivel int) (*Codigo, error) {
	m, err := encode(texto, min(max(nivel, NivelL), NivelH))
	if err != nil {
		return nil, err
	}
	return &Codigo{Ancho: m.size, Alto: m.size, AltoDeFila: 1, Margen: 4, oscuro: m.dark}, nil
}

func drawFunctionPatterns(m *qrMatrix, version int) {
	size := m.size
	// Patrones de temporización (fila 6 y columna 6).
	for i := range size {
		dark := i%2 == 0
		m.fn(6, i, dark)
		m.fn(i, 6, dark)
	}
	// Localizadores (con separador) en las tres esquinas.
	drawFinder(m, 3, 3)
	drawFinder(m, size-4, 3)
	drawFinder(m, 3, size-4)
	// Patrones de alineación (omitiendo los que solapan los localizadores).
	pos := alineacion(version)
	n := len(pos)
	for i := range n {
		for j := range n {
			if (i == 0 && j == 0) || (i == 0 && j == n-1) || (i == n-1 && j == 0) {
				continue
			}
			drawAlignment(m, pos[i], pos[j])
		}
	}
	// Reservar las áreas de formato y versión (los valores se escriben luego, ya
	// marcadas como función para que datos y máscara las respeten).
	drawFormatBits(m, 0)
	drawVersionInfo(m, version)
}

func drawFinder(m *qrMatrix, cx, cy int) {
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			x, y := cx+dx, cy+dy
			if x < 0 || x >= m.size || y < 0 || y >= m.size {
				continue
			}
			d := max(abs(dx), abs(dy)) // distancia de Chebyshev
			m.fn(x, y, d != 2 && d != 4)
		}
	}
}

func drawAlignment(m *qrMatrix, cx, cy int) {
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			m.fn(cx+dx, cy+dy, max(abs(dx), abs(dy)) != 1)
		}
	}
}

// formatBits calcula los 15 bits de información de formato para el nivel y la
// máscara dados: BCH(15,5) con g(x)=0x537 y XOR con la máscara fija 0x5412.
func formatBits(nivel, mask int) int {
	data := [4]int{0b01, 0b00, 0b11, 0b10}[nivel]<<3 | mask
	rem := data
	for range 10 {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	return ((data << 10) | rem) ^ 0x5412
}

func drawFormatBits(m *qrMatrix, mask int) {
	bits := formatBits(m.nivel, mask)
	size := m.size
	// Copia 1, alrededor del localizador superior izquierdo.
	for i := 0; i <= 5; i++ {
		m.fn(8, i, bit(bits, i))
	}
	m.fn(8, 7, bit(bits, 6))
	m.fn(8, 8, bit(bits, 7))
	m.fn(7, 8, bit(bits, 8))
	for i := 9; i < 15; i++ {
		m.fn(14-i, 8, bit(bits, i))
	}
	// Copia 2, repartida entre los localizadores superior derecho e inferior izq.
	for i := range 8 {
		m.fn(size-1-i, 8, bit(bits, i))
	}
	for i := 8; i < 15; i++ {
		m.fn(8, size-15+i, bit(bits, i))
	}
	m.fn(8, size-8, true) // módulo oscuro fijo
}

// versionBits calcula los 18 bits de información de versión: BCH(18,6) con
// g(x)=0x1F25 (sin XOR). Solo se dibuja para versiones ≥ 7.
func versionBits(version int) int {
	rem := version
	for range 12 {
		rem = (rem << 1) ^ ((rem >> 11) * 0x1F25)
	}
	return (version << 12) | rem
}

func drawVersionInfo(m *qrMatrix, version int) {
	if version < 7 {
		return
	}
	bits := versionBits(version)
	size := m.size
	for i := range 18 {
		b := bit(bits, i)
		a := size - 11 + i%3
		c := i / 3
		m.fn(a, c, b) // bloque superior derecho
		m.fn(c, a, b) // bloque inferior izquierdo (simétrico)
	}
}

// drawCodewords coloca el flujo de bits en zigzag por pares de columnas, de derecha
// a izquierda, saltando la columna de temporización y los módulos de función.
func drawCodewords(m *qrMatrix, data []byte) {
	size := m.size
	i := 0 // índice de bit
	for right := size - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5 // saltar la columna de temporización
		}
		for vert := range size {
			for j := range 2 {
				x := right - j
				upward := (right+1)&2 == 0
				y := vert
				if upward {
					y = size - 1 - vert
				}
				if !m.isFunc(x, y) && i < len(data)*8 {
					if (data[i>>3]>>(7-(i&7)))&1 != 0 {
						m.dark[y*m.size+x] = true
					}
					i++
				}
			}
		}
	}
}

// maskCondition indica si el módulo (x,y) se invierte con la máscara dada.
func maskCondition(mask, x, y int) bool {
	switch mask {
	case 0:
		return (x+y)%2 == 0
	case 1:
		return y%2 == 0
	case 2:
		return x%3 == 0
	case 3:
		return (x+y)%3 == 0
	case 4:
		return (x/3+y/2)%2 == 0
	case 5:
		return (x*y)%2+(x*y)%3 == 0
	case 6:
		return ((x*y)%2+(x*y)%3)%2 == 0
	default: // 7
		return ((x+y)%2+(x*y)%3)%2 == 0
	}
}

func applyMask(m *qrMatrix, mask int) {
	for y := 0; y < m.size; y++ {
		for x := 0; x < m.size; x++ {
			if !m.isFunc(x, y) && maskCondition(mask, x, y) {
				m.dark[y*m.size+x] = !m.dark[y*m.size+x]
			}
		}
	}
}

// applyBestMask prueba las 8 máscaras (cada una con su formato/versión) y deja
// aplicada la de menor penalización, como recomienda el estándar para máxima
// legibilidad del lector.
func applyBestMask(m *qrMatrix, version int) {
	best := m
	bestScore := 1 << 30
	for mask := range 8 {
		c := m.clone()
		applyMask(c, mask)
		drawFormatBits(c, mask)
		drawVersionInfo(c, version)
		if s := penalty(c); s < bestScore {
			bestScore = s
			best = c
		}
	}
	*m = *best
}

// penalty puntúa una matriz según las cuatro reglas del estándar (menor = mejor).
func penalty(m *qrMatrix) int {
	size := m.size
	score := 0
	// Regla 1: rachas de 5+ módulos del mismo color en filas y columnas.
	run := func(get func(k int) bool) {
		color := get(0)
		length := 1
		for k := 1; k < size; k++ {
			if get(k) == color {
				length++
				if length == 5 {
					score += 3
				} else if length > 5 {
					score++
				}
			} else {
				color = get(k)
				length = 1
			}
		}
	}
	for y := range size {
		run(func(k int) bool { return m.get(k, y) })
	}
	for x := range size {
		run(func(k int) bool { return m.get(x, k) })
	}
	// Regla 2: bloques 2x2 del mismo color.
	for y := 0; y < size-1; y++ {
		for x := 0; x < size-1; x++ {
			c := m.get(x, y)
			if c == m.get(x+1, y) && c == m.get(x, y+1) && c == m.get(x+1, y+1) {
				score += 3
			}
		}
	}
	// Regla 3: patrón 1:1:3:1:1 tipo localizador con 4 claros a un lado.
	score += 40 * finderLike(m)
	// Regla 4: desviación de la proporción de módulos oscuros respecto al 50%.
	dark := 0
	for _, b := range m.dark {
		if b {
			dark++
		}
	}
	percent := dark * 100 / (size * size)
	score += (abs(percent-50) / 5) * 10
	return score
}

// finderLike cuenta las apariciones del patrón tipo localizador (10111010000 y su
// reflejo) en todas las filas y columnas — la regla 3 de penalización.
func finderLike(m *qrMatrix) int {
	p1 := [...]bool{true, false, true, true, true, false, true, false, false, false, false}
	p2 := [...]bool{false, false, false, false, true, false, true, true, true, false, true}
	count := 0
	scan := func(get func(k int) bool, n int) {
		for i := 0; i+11 <= n; i++ {
			m1, m2 := true, true
			for k := range 11 {
				b := get(i + k)
				if b != p1[k] {
					m1 = false
				}
				if b != p2[k] {
					m2 = false
				}
			}
			if m1 {
				count++
			}
			if m2 {
				count++
			}
		}
	}
	size := m.size
	for y := range size {
		scan(func(k int) bool { return m.get(k, y) }, size)
	}
	for x := range size {
		scan(func(k int) bool { return m.get(x, k) }, size)
	}
	return count
}

func bit(v, i int) bool { return (v>>i)&1 != 0 }

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// --- Salida PNG -------------------------------------------------------------

// escalaPNG: píxeles por módulo. Ocho da ~520 px en la versión más grande, que se
// escanea de sobra y sigue pesando poco al ser indexado de dos colores. Menos de
// cuatro empieza a fallar en cámaras que reescalan la imagen.
const escalaPNG = 8

// maxLadoPNG es el de la versión 10: 213 bytes, lo que ocupan un URI otpauth con un correo
// largo o la URL de cotejo de la AEAT con holgura. Uno más denso no se lee bien en pantalla.
const maxLadoPNG = 57

// PNG genera el QR del texto como PNG con el nivel M, que es el que exige VERI*FACTU: oscuro
// sobre blanco fijo (no tokens de tema), para garantizar el contraste que cualquier lector
// necesita, y con una zona de silencio de 4 módulos.
//
// EXISTE PORQUE EL SVG NO SIRVE EN TODAS PARTES. Escanear con la cámara funciona
// igual, pero varios gestores de TOTP ofrecen «subir una imagen del código» y
// filtran el selector por PNG/JPEG: un SVG ni aparece en la lista. Y «guardar
// imagen» sobre un `data:image/svg+xml` acaba en un fichero que esas apps
// tampoco abren. Quien enrola desde el mismo dispositivo que muestra la pantalla
// —el caso más común en escritorio— se quedaba sin esa vía.
//
// Devuelve error si el texto no cabe (v10, nivel M): el llamante recurre a la
// clave/URI en texto, que siempre se enseña.
func PNG(text string) ([]byte, error) {
	m, err := encode(text, NivelM)
	if err == nil && m.size > maxLadoPNG {
		err = ErrNoCabe
	}
	if err != nil {
		return nil, err
	}
	const quiet = 4
	dim := (m.size + 2*quiet) * escalaPNG
	// Paleta de dos colores: el PNG sale indexado a 1 bit por píxel en vez de 8,
	// que para una rejilla en blanco y negro es la diferencia entre unos pocos KB
	// y bastantes más por algo que no aporta ni un tono.
	img := image.NewPaletted(image.Rect(0, 0, dim, dim), color.Palette{
		color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		color.RGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff},
	})
	for y := 0; y < m.size; y++ {
		for x := 0; x < m.size; x++ {
			if !m.get(x, y) {
				continue // el fondo ya es blanco: el índice 0 es el valor cero
			}
			px := (x + quiet) * escalaPNG
			py := (y + quiet) * escalaPNG
			for dy := range escalaPNG {
				fila := img.Pix[(py+dy)*img.Stride+px:]
				for dx := range escalaPNG {
					fila[dx] = 1
				}
			}
		}
	}
	var b bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&b, img); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
