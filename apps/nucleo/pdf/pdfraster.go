// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// SALIDA RASTERIZADA de una página, que es una más y no sustituye al SVG.
//
// La web enseña un SVG con texto que se selecciona, se busca y lo lee un lector de pantalla
// (ADR-0033), y es la salida por defecto de `op: render`. La segunda, `formato=png`, es para
// quien no tiene un motor de SVG con texto: en Fyne todo el SVG pasa por `oksvg`, que no
// implementa `<text>`, y el escritorio enseñaba las rayas de una factura sin una sola cifra.
//
// El intérprete del contenido, los colores, las fuentes, las imágenes y los patrones son los
// mismos: aquí solo cambia el destino de cada operador, un mapa de bits rellenado con
// `golang.org/x/image/vector`.
//
// Y es la que manda en cómo se ve: se contrasta con PDFium, el SVG se hace con los contornos
// que salen de aquí (pdfsvgletra.go) y lo que SVG no sabe pintar igual va como imagen
// (pdfsvg.go).
package pdf

import (
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/f64"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// maxPixelesRaster acota el mapa de bits de UNA página. Son 4 bytes por píxel
// mientras se dibuja, así que el tope es también el tope de memoria: 16 Mpx =
// 64 MiB, que es un A4 a ×5,6. Sin él, `escala=16` sobre un A0 pide 2 GiB.
const maxPixelesRaster = 16 << 20

// errPaginaDemasiadoGrande se devuelve ANTES de reservar nada.
var errPaginaDemasiadoGrande = errors.New("la página pedida no cabe en el tope de píxeles")

// --- Recorte -----------------------------------------------------------------

// recorteRaster es el área donde se puede pintar. El caso corriente —un `re W n`
// que acota una caja— se guarda como rectángulo y no cuesta memoria; solo un
// recorte de forma libre paga una máscara.
//
// Es INMUTABLE: vive en el estado gráfico, que se copia con `q`/`Q`, así que el
// anidamiento de recortes sale gratis de la pila de PDF.
type recorteRaster struct {
	rect image.Rectangle
	mask *image.Alpha // nil = el rectángulo es todo el recorte
}

func (rc *recorteRaster) area(pagina image.Rectangle) image.Rectangle {
	if rc == nil {
		return pagina
	}
	return rc.rect.Intersect(pagina)
}

// --- Rasterizador -------------------------------------------------------------

// punto es un punto YA en píxeles del destino.
type punto struct{ x, y float32 }

// rasterizador es el destino de una página. Uno por página: no es concurrente.
type rasterizador struct {
	dst    *image.RGBA
	escala float64
	pagina image.Rectangle

	// estiroX y estiroY llevan la página a los píxeles enteros del mapa de bits
	// (`estirarAlMapa`).
	estiroX, estiroY float64

	// tmp es el búfer de la máscara de trabajo, REUTILIZADO: cada relleno escribe
	// su caja entera con `draw.Src`, así que no hace falta limpiarlo, y una página
	// con miles de caminos no reserva miles de máscaras.
	tmp []uint8
	z   vector.Rasterizer
	// rel es el subcamino relativo a la caja que `mascara` le pasa a `z`,
	// reutilizado por lo mismo que tmp.
	rel []punto
	buf sfnt.Buffer

	// niveles son las capas abiertas (una operación con modo de fusión o un grupo
	// de transparencia, `pdfraster_mezcla.go`); libres, las ya reservadas que
	// se reutilizan, y reservadas, cuántas hay en total. formasLibres son las
	// formas de grupo (`nivelCapa.forma`) que se reutilizan, a cero.
	niveles      []nivelCapa
	libres       []*image.RGBA
	reservadas   int
	sinSitio     bool // alguna no ha cabido
	formasLibres []*image.Alpha

	// reducidas guarda las imágenes ya promediadas por bloques para pintarlas
	// pequeñas (`pdfraster_reducir.go`).
	reducidas map[claveReducida]*image.RGBA
	// giradas son las filas que convirtió la última imagen girada bajo un
	// recorte, para la celda siguiente de un mosaico (`filasGiradas`).
	giradas filasGiradas

	// cajasGlifo guarda la caja de cada glifo ya leído, para no aplanar los que
	// caen fuera del recorte (`pdfraster_glifofuera.go`).
	cajasGlifo map[claveCajaGlifo]cajaGlifo

	// enGlifoType3 cuenta los glifos Type 3 que se están pintando: dentro de
	// uno, una imagen no se estira a los píxeles que toca (alPixelEntero).
	enGlifoType3 int
	// glifosType3 guarda el mapa de bits de cada glifo Type 3 ya pintado en la
	// página, para no reinterpretar ni rasterizar cientos de veces el mismo carácter.
	glifosType3  map[claveGlifoType3]glifoType3Pintado
	pixelesType3 int

	// capta, si no es nil, apunta el contorno de los glifos en vez de pintarlos
	// (`pdfsvgletra.go`).
	capta *[]segmentoT1
	// deSistema dice si alguno de los apuntados es de una fuente del sistema.
	deSistema bool

	// tintas es la tanda de planchas que se pinta, o nil (`pdftintas.go`).
	tintas *pasadaDeTintas
}

func nuevoRasterizador(anchoPt, altoPt, escala float64) (*rasterizador, error) {
	return rasterizadorDeTrozo(anchoPt, altoPt, escala, image.Rectangle{})
}

// pixelesDe son los que hacen falta para esos puntos: 792 a 300 por pulgada son 3300, aunque
// multiplicando salga una billonésima más.
func pixelesDe(puntos, escala float64) int { return int(math.Ceil(puntos*escala - 1e-6)) }

// rasterizadorDeTrozo es el de esos píxeles de la página; de todos, si el trozo está vacío.
func rasterizadorDeTrozo(anchoPt, altoPt, escala float64, trozo image.Rectangle) (*rasterizador, error) {
	w, h := pixelesDe(anchoPt, escala), pixelesDe(altoPt, escala)
	if w <= 0 || h <= 0 {
		return nil, errors.New("la página no tiene tamaño")
	}
	// La página se pinta sobre TRANSPARENTE y el papel blanco se pone al final
	// (`sobrePapel`), como Acrobat y Poppler: un modo de fusión se funde con lo
	// pintado debajo, no con el papel. Con «Diferencia» se ve: sobre el papel,
	// una figura sale con su color y no invertida (`transparency_group.pdf`).
	entera := image.Rect(0, 0, w, h)
	if trozo = trozo.Intersect(entera); trozo.Empty() {
		trozo = entera
	}
	if trozo.Dx()*trozo.Dy() > maxPixelesRaster {
		return nil, errPaginaDemasiadoGrande
	}
	dst := image.NewRGBA(trozo)
	return &rasterizador{
		dst:     dst,
		escala:  escala,
		pagina:  dst.Bounds(),
		estiroX: float64(w) / (anchoPt * escala),
		estiroY: float64(h) / (altoPt * escala),
	}, nil
}

// estirarAlMapa estira la matriz de la página para que llene el mapa de bits, que
// tiene los píxeles enteros de ⌈ancho × escala⌉ y no los 322,5 de una página de
// 215 pt a ×1,5. Es lo que hacen PDFium y Foxit, que pintan la página en el tamaño
// del mapa que se les pide: sin esto, lo que llega al borde de la página (un fondo
// a sangre, una imagen escaneada) deja en la última columna y la última fila una
// raya a medias con el papel, y todo lo demás cae hasta medio píxel más a la
// izquierda y arriba que en ellos. El grosor de las líneas y los tamaños siguen con
// la escala pedida: el estiro no llega a un píxel en toda la página.
func (r *rasterizador) estirarAlMapa(m matriz) matriz {
	return matriz{
		m[0] * r.estiroX, m[1] * r.estiroY,
		m[2] * r.estiroX, m[3] * r.estiroY,
		m[4] * r.estiroX, m[5] * r.estiroY,
	}
}

// sobrePapel compone la página sobre el papel BLANCO, como el fondo que el SVG
// declara: un PDF no trae fondo y un PNG transparente se vería negro sobre
// cualquier visor de tema oscuro. La página está premultiplicada, así que es
// sumar lo que falta hasta el opaco.
func (r *rasterizador) sobrePapel() {
	p := r.dst.Pix
	// La mayor parte de una página PDF es papel en blanco (`0,0,0,0` -> `255,255,255,255`)
	// o tinta opaca (`alpha==255`, sin cambios). Procesar dos píxeles por iteración en
	// palabras de 64 bits evita millones de accesos byte a byte con idéntico resultado.
	const (
		todosBlancos = ^uint64(0)
		mascaraAlfa  = uint64(0xff000000ff000000)
	)
	i := 0
	for ; i+7 < len(p); i += 8 {
		v := binary.LittleEndian.Uint64(p[i : i+8])
		if v == 0 {
			binary.LittleEndian.PutUint64(p[i:i+8], todosBlancos)
			continue
		}
		if v&mascaraAlfa == mascaraAlfa {
			continue
		}
		for j := i; j < i+8; j += 4 {
			falta := 255 - p[j+3]
			if falta == 0 {
				continue
			}
			// Acotado: un canal mayor que su alfa no es premultiplicado válido, pero
			// desbordar el byte lo volvería negro.
			p[j] = sumarSaturado(p[j], falta)
			p[j+1] = sumarSaturado(p[j+1], falta)
			p[j+2] = sumarSaturado(p[j+2], falta)
			p[j+3] = 255
		}
	}
	for ; i+3 < len(p); i += 4 {
		falta := 255 - p[i+3]
		if falta == 0 {
			continue
		}
		p[i] = sumarSaturado(p[i], falta)
		p[i+1] = sumarSaturado(p[i+1], falta)
		p[i+2] = sumarSaturado(p[i+2], falta)
		p[i+3] = 255
	}
}

func sumarSaturado(a, b byte) byte {
	if a > 255-b {
		return 255
	}
	return a + b
}

// punto lleva un punto del espacio de usuario a píxeles.
func (r *rasterizador) punto(m matriz, x, y float64) punto {
	return punto{
		x: acotarCoordenada((m[0]*x + m[2]*y + m[4]) * r.escala),
		y: acotarCoordenada((m[1]*x + m[3]*y + m[5]) * r.escala),
	}
}

// limiteCoordenada es hasta dónde llega un punto ya en píxeles: 16,7 millones,
// cientos de veces más que la página más grande a la mayor ampliación.
const limiteCoordenada = 1 << 24

// acotarCoordenada deja la coordenada dentro de ±limiteCoordenada. Más allá no
// cabe en un float32 ni en un int, y la caja de lo que había que pintar daba
// la vuelta y cubría la página entera: un rectángulo trasladado a −3,4·10³⁸
// (`TWG test suite A019-pdfa2-pass-b.pdf` de veraPDF), que no se ve, la
// llenaba de rojo. Un vértice tan lejano solo puede torcer la parte visible
// de una arista que llegue hasta él, y eso no lo dibuja nadie a propósito.
func acotarCoordenada(v float64) float32 {
	switch {
	case v > limiteCoordenada:
		return limiteCoordenada
	case v < -limiteCoordenada:
		return -limiteCoordenada
	case math.IsNaN(v):
		return 0
	}
	return float32(v)
}

// factor es cuánto agranda la matriz una longitud, que es lo que convierte un
// grosor de línea del espacio de usuario en píxeles. Con una matriz que estira
// distinto en X y en Y no hay un número único: la raíz del determinante es la
// media geométrica, que es lo que hace cualquier rasterizador.
func (r *rasterizador) factor(m matriz) float64 {
	det := math.Abs(m[0]*m[3] - m[1]*m[2])
	return math.Sqrt(det) * r.escala
}

// --- Caminos ------------------------------------------------------------------

// segCam es un trozo del camino en construcción, en espacio de USUARIO. Se guarda
// en paralelo al `d` del SVG en vez de volver a parsearlo: es la misma
// información y el parseo de una cadena que acabamos de escribir es trabajo
// tirado.
type segCam struct {
	op byte // 'M', 'L', 'C' o 'Z'
	p  [6]float64
}

// aplanar transforma el camino a píxeles y convierte las curvas en tramos. El
// número de tramos sale del tamaño EN PANTALLA de la curva: una curva de dos
// píxeles no necesita treinta trozos y una de mil sí.
func (r *rasterizador) aplanar(cam []segCam, m matriz) [][]punto {
	var subs [][]punto
	var act []punto
	cerrar := func() {
		if len(act) > 1 {
			subs = append(subs, act)
		}
		act = nil
	}
	for _, s := range cam {
		switch s.op {
		case 'M':
			cerrar()
			act = []punto{r.punto(m, s.p[0], s.p[1])}
		case 'L':
			act = append(act, r.punto(m, s.p[0], s.p[1]))
		case 'C':
			if len(act) == 0 {
				act = []punto{r.punto(m, s.p[0], s.p[1])}
			}
			p1 := r.punto(m, s.p[0], s.p[1])
			p2 := r.punto(m, s.p[2], s.p[3])
			p3 := r.punto(m, s.p[4], s.p[5])
			act = append(act, aplanarCubica(act[len(act)-1], p1, p2, p3)...)
		case 'Z':
			if len(act) > 1 {
				act = append(act, act[0])
				subs = append(subs, act)
				act = []punto{act[0]}
			}
		}
	}
	cerrar()
	return subs
}

// maxTramosCurva acota la subdivisión: más allá no se distingue y una página con
// miles de curvas se vuelve lenta sin que nadie lo vea.
const maxTramosCurva = 48

func aplanarCubica(p0, p1, p2, p3 punto) []punto {
	largo := distancia(p0, p1) + distancia(p1, p2) + distancia(p2, p3)
	n := min(max(int(largo/3), tramosParaTolerancia(p0, p1, p2, p3), 1), maxTramosCurva)
	out := make([]punto, 0, n)
	for i := 1; i <= n; i++ {
		t := float32(i) / float32(n)
		u := 1 - t
		out = append(out, punto{
			x: u*u*u*p0.x + 3*u*u*t*p1.x + 3*u*t*t*p2.x + t*t*t*p3.x,
			y: u*u*u*p0.y + 3*u*u*t*p1.y + 3*u*t*t*p2.y + t*t*t*p3.y,
		})
	}
	return out
}

// toleranciaCurva es lo más que un tramo se aparta de la curva, en píxeles. Con
// solo el largo, una curva corta salía de un tramo: la «o» de un texto de 10 pt a
// 15 px/em era un rombo de 12 puntos, y su trazo izquierdo se borraba en dos filas
// (issue-982-example.pdf de pdfplumber). Frente a PDFium, en dos muestras al azar
// del corpus (40 y 70 páginas), lo que difiere en la tinta baja de 14,6 a 12,4
// niveles y de 11,5 a 10,4 con 0,1 px; con 0,25 px se queda en 12,5 y 10,5, y con
// 0,05 ya no mejora. El tiempo de pintar no cambia.
const toleranciaCurva = 0.1

// tramosParaTolerancia es la fórmula de Wang: con n tramos iguales en t, la
// poligonal no se aparta de la cúbica más de ¾·M/n², con M la mayor de sus dos
// segundas diferencias.
func tramosParaTolerancia(p0, p1, p2, p3 punto) int {
	m := math.Max(
		math.Hypot(float64(p0.x-2*p1.x+p2.x), float64(p0.y-2*p1.y+p2.y)),
		math.Hypot(float64(p1.x-2*p2.x+p3.x), float64(p1.y-2*p2.y+p3.y)),
	)
	n := math.Ceil(math.Sqrt(0.75 * m / toleranciaCurva))
	if math.IsNaN(n) || n > maxTramosCurva {
		return maxTramosCurva
	}
	return int(n)
}

func distancia(a, b punto) float32 {
	return float32(math.Hypot(float64(b.x-a.x), float64(b.y-a.y)))
}

// caja es el rectángulo entero que cubre los puntos, acotado al recorte y a la
// página. Rellenar solo ahí es lo que hace que una firma de 2 cm en un A4 cueste
// lo que ocupa y no lo que ocupa la página.
func (r *rasterizador) caja(subs [][]punto, rc *recorteRaster) image.Rectangle {
	if len(subs) == 0 {
		return image.Rectangle{}
	}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, s := range subs {
		for _, p := range s {
			minX = math.Min(minX, float64(p.x))
			minY = math.Min(minY, float64(p.y))
			maxX = math.Max(maxX, float64(p.x))
			maxY = math.Max(maxY, float64(p.y))
		}
	}
	if math.IsInf(minX, 1) {
		return image.Rectangle{}
	}
	caja := image.Rect(
		int(math.Floor(minX))-1, int(math.Floor(minY))-1,
		int(math.Ceil(maxX))+1, int(math.Ceil(maxY))+1,
	)
	return caja.Intersect(rc.area(r.pagina))
}

// mascara rasteriza los subcaminos en la caja dada y devuelve la cobertura.
//
// LA REGLA DE RELLENO ES SIEMPRE NO-CERO: `vector` acumula área con signo y
// satura en 1, que es exactamente no-cero, y no tiene par-impar. Un `f*` con
// contornos internos del mismo sentido saldrá relleno donde el SVG deja hueco.
// Se releva el día que alguien traiga un rasterizador con las dos reglas; hasta
// entonces, el hueco que falta se ve, y el SVG —que es lo que usa la web— está
// bien.
func (r *rasterizador) mascara(subs [][]punto, caja image.Rectangle) *image.Alpha {
	n := caja.Dx() * caja.Dy()
	if cap(r.tmp) < n {
		r.tmp = make([]uint8, n)
	}
	if cubreLaCaja(subs, caja) {
		pix := r.tmp[:n]
		for i := range pix {
			pix[i] = 0xff
		}
		return &image.Alpha{Pix: pix, Stride: caja.Dx(), Rect: caja}
	}
	r.z.Reset(caja.Dx(), caja.Dy())
	r.z.DrawOp = draw.Src // Reset lo deja en Over, y aquí se ESCRIBE la cobertura
	ox, oy := float32(caja.Min.X), float32(caja.Min.Y)
	ancho, alto := float32(caja.Dx()), float32(caja.Dy())
	for _, s := range subs {
		if len(s) < 2 {
			continue
		}
		rel := r.rel[:0]
		for _, p := range s {
			rel = append(rel, punto{p.x - ox, p.y - oy})
		}
		r.rel = rel
		if !enVentana(rel, ancho, alto) {
			rel = recortarAVentana(rel, ancho, alto)
			if len(rel) < 2 {
				continue
			}
		}
		r.z.MoveTo(rel[0].x, rel[0].y)
		for _, p := range rel[1:] {
			r.z.LineTo(p.x, p.y)
		}
		r.z.ClosePath()
	}
	// La máscara es CONTIGUA (stride = ancho de la caja) y no una subimagen de un
	// búfer del tamaño de la página: cuando la caja empieza en (0,0), `vector`
	// toma un camino rápido que copia fila tras fila SIN mirar el stride, y con
	// una subimagen las filas salían cizalladas —medido: una banda lateral de
	// portada se pintaba en su primer quinto y rayada—.
	m := &image.Alpha{Pix: r.tmp[:n], Stride: caja.Dx(), Rect: caja}
	r.z.Draw(m, caja, image.Opaque, image.Point{})
	return m
}

func (r *rasterizador) mascaraRegla(subs [][]punto, caja image.Rectangle, parImpar bool) *image.Alpha {
	if parImpar {
		return r.mascaraParImpar(subs, caja)
	}
	return r.mascara(subs, caja)
}

type aristaParImpar struct {
	y0, y1 float32
	x0     float32
	invDy  float32
}

// mascaraParImpar rasteriza los subcaminos con la regla par-impar (`f*`, `B*`,
// `b*`, `W*`) mediante cobertura analítica horizontal sobre 8 sublíneas por fila.
func (r *rasterizador) mascaraParImpar(subs [][]punto, caja image.Rectangle) *image.Alpha {
	w, h := caja.Dx(), caja.Dy()
	n := w * h
	if cap(r.tmp) < n {
		r.tmp = make([]uint8, n)
	}
	pix := r.tmp[:n]
	clear(pix)
	aristas := recogerAristasParImpar(subs, float32(caja.Min.Y), float32(caja.Max.Y))
	if len(aristas) == 0 {
		return &image.Alpha{Pix: pix, Stride: w, Rect: caja}
	}
	fila := make([]uint16, w)
	dif := make([]int32, w+1)
	xs := make([]float32, 0, 32)
	activas := make([]aristaParImpar, 0, len(aristas))
	ox := float32(caja.Min.X)
	for y := caja.Min.Y; y < caja.Max.Y; y++ {
		yMin, yMax := float32(y), float32(y+1)
		activas = activas[:0]
		for _, a := range aristas {
			if a.y1 > yMin && a.y0 < yMax {
				activas = append(activas, a)
			}
		}
		if len(activas) == 0 {
			continue
		}
		lo, hi := w, 0
		for sub := 0; sub < 8; sub++ {
			ys := yMin + (float32(sub)+0.5)*0.125
			xs = interseccionesParImpar(activas, ys, xs[:0])
			l, h := acumularTramosParImpar(fila, dif, xs, ox, w)
			lo, hi = min(lo, l), max(hi, h)
		}
		if lo >= hi {
			continue
		}
		// Fuera de [lo, hi) la fila no tiene nada y pix ya está a cero.
		off := (y - caja.Min.Y) * w
		salida, cobertura, pasos := pix[off+lo:off+hi], fila[lo:hi], dif[lo:hi]
		var lleno int32
		for ix, acc := range cobertura {
			lleno += pasos[ix]
			acc += uint16(lleno)                     //nolint:gosec // G115: de 0 a 8·255
			salida[ix] = uint8(min((acc+4)>>3, 255)) //nolint:gosec // G115: acotado a 255
		}
		clear(cobertura)
		clear(dif[lo : hi+1])
	}
	return &image.Alpha{Pix: pix, Stride: w, Rect: caja}
}

func recogerAristasParImpar(subs [][]punto, yCajaMin, yCajaMax float32) []aristaParImpar {
	var out []aristaParImpar
	for _, s := range subs {
		if len(s) < 2 {
			continue
		}
		for i := range s {
			a, b := s[i], s[(i+1)%len(s)]
			if a.y > b.y {
				a, b = b, a
			}
			dy := b.y - a.y
			if dy < 1e-6 || b.y <= yCajaMin || a.y >= yCajaMax {
				continue
			}
			out = append(out, aristaParImpar{
				y0:    a.y,
				y1:    b.y,
				x0:    a.x,
				invDy: (b.x - a.x) / dy,
			})
		}
	}
	return out
}

func interseccionesParImpar(aristas []aristaParImpar, ys float32, xs []float32) []float32 {
	for _, a := range aristas {
		if ys >= a.y0 && ys < a.y1 {
			xs = append(xs, a.x0+(ys-a.y0)*a.invDy)
		}
	}
	slices.Sort(xs)
	return xs
}

// acumularTramosParImpar suma a la fila la cobertura de una sublínea: los
// tramos entre cada par de cortes xs, con lo que cubren de su primer y último
// píxel en fila, y los píxeles enteros de en medio en dif, como +255 donde
// empiezan y −255 donde acaban; quien llama los suma de izquierda a derecha al
// final de la fila. Píxel a píxel, un recorte de la página entera eran ocho
// recorridos de su ancho por fila. Devuelve el tramo [lo, hi) de la fila que ha
// tocado (en dif, hasta hi incluido); si no ha tocado nada, lo >= hi.
func acumularTramosParImpar(fila []uint16, dif []int32, xs []float32, ox float32, w int) (lo, hi int) {
	wf := float32(w)
	lo, hi = w, 0
	for k := 0; k+1 < len(xs); k += 2 {
		xL := max(xs[k]-ox, 0)
		xR := min(xs[k+1]-ox, wf)
		if xR <= xL {
			continue
		}
		i0, i1 := int(xL), int(xR)
		lo, hi = min(lo, max(i0, 0)), max(hi, min(i1+1, w))
		if i0 == i1 {
			if i0 >= 0 && i0 < w {
				fila[i0] += uint16((xR-xL)*255 + 0.5)
			}
			continue
		}
		if i0 >= 0 && i0 < w {
			fila[i0] += uint16((float32(i0+1)-xL)*255 + 0.5)
		}
		if a, b := max(i0+1, 0), min(i1, w); a < b {
			dif[a] += 255
			dif[b] -= 255
		}
		if i1 >= 0 && i1 < w && xR > float32(i1) {
			fila[i1] += uint16((xR-float32(i1))*255 + 0.5)
		}
	}
	return lo, hi
}

// rellenar pinta los subcaminos con un color liso y regla no-cero.
func (r *rasterizador) rellenar(subs [][]punto, c color.NRGBA, rc *recorteRaster) {
	r.rellenarRegla(subs, c, rc, false)
}

func (r *rasterizador) rellenarRegla(subs [][]punto, c color.NRGBA, rc *recorteRaster, parImpar bool) {
	if c.A == 0 || len(subs) == 0 {
		return
	}
	caja := r.caja(subs, rc)
	if caja.Empty() {
		return
	}
	m := r.mascaraRegla(subs, caja, parImpar)
	if rc != nil && rc.mask != nil {
		multiplicarMascara(m, rc.mask)
	}
	r.ensuciar(caja)
	sobreConMascara(r.dst, caja, c, m, caja.Min)
}

// rectanguloAlPixel encaja en píxeles enteros el relleno de un rectángulo
// alineado con los ejes, como PDFium: lo pinta sin suavizar, con max(1, ⌈w⌉)
// píxeles de ancho, y lo mismo de alto, centrados en él. Medido en caja negra con
// 432 rectángulos de tamaños y posiciones al azar, también bajo un `cm` de escala
// no entera, la regla acierta sus 1728 bordes; vale igual con transparencia, para
// un camino de `m`, tres `l` y `h`, y con un giro de 90°, y no para los trazos ni
// con otros giros. Un filete de 1,5 px sale de 2 nítidos y no de uno y medio con
// el borde gris, y uno de 0,4 px, de uno entero: es el ajuste de trazos finos de
// un visor de PDF, que deja las tablas con todas sus líneas (los fondos de franjas
// `-0.12 re f*`). No se aplica a contornos de glifos.
//
// Un rectángulo de alto o de ancho cero no cubre área, pero Acrobat, Foxit y
// PDFium pintan cada píxel que toca, y hay tablas enteras dibujadas así (`848
// 1085 10159 0 re f` en issue4260 de pdf.js; Poppler no las pinta): sale de un
// píxel de grueso, y a lo largo como es.
func rectanguloAlPixel(subs [][]punto) [][]punto {
	minX, minY, maxX, maxY, ok := cajaRecta(subs)
	if !ok {
		return subs
	}
	dx, dy := maxX-minX, maxY-minY
	switch {
	case dx > 1e-3 && dy > 1e-3:
		x0, x1 := encajarAlPixel(minX, maxX)
		y0, y1 := encajarAlPixel(minY, maxY)
		return [][]punto{{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}, {x0, y0}}}
	case dy <= 1e-3 && dx >= 2.0:
		py := float32(math.Floor(float64(minY+maxY) * 0.5))
		return [][]punto{{{minX, py}, {maxX, py}, {maxX, py + 1}, {minX, py + 1}, {minX, py}}}
	case dx <= 1e-3 && dy >= 2.0:
		px := float32(math.Floor(float64(minX+maxX) * 0.5))
		return [][]punto{{{px, minY}, {px + 1, minY}, {px + 1, maxY}, {px, maxY}, {px, minY}}}
	default:
		return subs
	}
}

// rectanguloHaciaFuera es el rectángulo que se rellena con un patrón (de mosaico o
// de sombreado): PDFium lo trata como un recorte y lo lleva hacia fuera a píxeles
// enteros, como rectanguloDe, en vez de encajarlo como un relleno liso. Medido:
// de 208,35 a 283,35 px, el liso va de la fila 208 a la 282 y el del patrón, a la
// 283.
func rectanguloHaciaFuera(subs [][]punto) [][]punto {
	minX, minY, maxX, maxY, ok := cajaRecta(subs)
	if !ok || maxX-minX <= 1e-3 || maxY-minY <= 1e-3 {
		return rectanguloAlPixel(subs)
	}
	c, _ := rectanguloDe(subs)
	x0, y0, x1, y1 := float32(c.Min.X), float32(c.Min.Y), float32(c.Max.X), float32(c.Max.Y)
	return [][]punto{{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}, {x0, y0}}}
}

// encajarAlPixel es el tramo [a, b] en píxeles enteros: max(1, ⌈b − a⌉) de largo,
// centrado en el tramo. El medio píxel va hacia abajo, como en PDFium: de 40,5 a
// 100,5, del 40 al 100. El techo no perdona nada, como en PDFium: un ancho de
// 7,00005 px (4.6667 a escala 1,5) es de 8. Uno de 30 exactos no pasa a 31 porque
// r.punto calcula en float64 y redondea a float32, que se come el ruido.
func encajarAlPixel(a, b float32) (float32, float32) {
	a64, b64 := float64(a), float64(b)
	n := max(1, math.Ceil(b64-a64))
	ini := math.Ceil((a64+b64)/2 - n/2 - 0.5)
	return float32(ini), float32(ini + n)
}

// cajaRecta reconoce un camino que es un rectángulo alineado con los ejes (el de
// `re`, o cuatro `l` que lo cierran) y devuelve sus esquinas.
func cajaRecta(subs [][]punto) (minX, minY, maxX, maxY float32, ok bool) {
	if len(subs) != 1 {
		return 0, 0, 0, 0, false
	}
	s := subs[0]
	// Cuatro `l` que vuelven al principio y una `h` dejan el primer punto dos
	// veces al final, el de la última `l` y el de la `h`. PDFium lo pinta como un
	// `re` (medido: los mismos bytes, de recorte y de relleno), y como máscara
	// costaba la página entera por cada recorte: `tiger-as-form-xobject.pdf` de
	// PDFBox pone uno así, del tamaño de la página, antes de cada uno de sus 320
	// trazos.
	if len(s) == 6 && mismoPunto(s[5], s[0]) {
		s = s[:5]
	}
	if len(s) != 4 && len(s) != 5 {
		return 0, 0, 0, 0, false
	}
	if len(s) == 5 && !mismoPunto(s[4], s[0]) {
		return 0, 0, 0, 0, false // un quinto vértice: no es un rectángulo
	}
	for i := range 4 {
		a, b := s[i], s[(i+1)%4]
		if math.Abs(float64(a.x-b.x)) > 0.02 && math.Abs(float64(a.y-b.y)) > 0.02 {
			return 0, 0, 0, 0, false
		}
	}
	minX, maxX = s[0].x, s[0].x
	minY, maxY = s[0].y, s[0].y
	for _, p := range s {
		minX, maxX = min(minX, p.x), max(maxX, p.x)
		minY, maxY = min(minY, p.y), max(maxY, p.y)
	}
	return minX, minY, maxX, maxY, true
}

// cubreLaCaja dice si es un rectángulo que la tapa entera: no hay bordes que suavizar.
func cubreLaCaja(subs [][]punto, caja image.Rectangle) bool {
	_, _, _, _, ok := cajaRecta(subs)
	if !ok {
		return false
	}
	x0, y0, x1, y1 := float32(caja.Min.X), float32(caja.Min.Y), float32(caja.Max.X), float32(caja.Max.Y)
	var izda, dcha, arriba, abajo bool
	for _, p := range subs[0] {
		switch {
		case p.x <= x0:
			izda = true
		case p.x >= x1:
			dcha = true
		default:
			return false
		}
		switch {
		case p.y <= y0:
			arriba = true
		case p.y >= y1:
			abajo = true
		default:
			return false
		}
	}
	return izda && dcha && arriba && abajo
}

// multiplicarMascara interseca dos coberturas. Es cómo se acumula un recorte
// sobre otro sin recalcular la intersección de las figuras.
func multiplicarMascara(dst, rec *image.Alpha) {
	b := dst.Bounds().Intersect(rec.Bounds())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		i := dst.PixOffset(b.Min.X, y)
		j := rec.PixOffset(b.Min.X, y)
		for x := 0; x < b.Dx(); x++ {
			dst.Pix[i+x] = uint8(uint32(dst.Pix[i+x]) * uint32(rec.Pix[j+x]) / 255) //nolint:gosec // G115: a·b/255 ≤ 255 con a, b ≤ 255
		}
	}
	// Lo que quede del destino fuera del recorte no se toca: la caja del relleno
	// ya venía intersecada con el rectángulo del recorte.
}

// nuevoRecorte interseca el recorte vigente con un camino.
func (r *rasterizador) nuevoRecorte(subs [][]punto, previo *recorteRaster, parImpar bool) *recorteRaster {
	caja := r.caja(subs, previo)
	if caja.Empty() {
		return &recorteRaster{rect: image.Rectangle{}}
	}
	if rect, ok := rectanguloDe(subs); ok {
		// El caso corriente: `re W n`. Un rectángulo alineado no necesita
		// máscara, y una página de texto trae cientos. Dentro de otro recorte
		// que sí la tiene, la recorta en píxeles enteros, sin suavizar el borde:
		// la /BBox de una celda en 112,5 deja entera la columna 112, como PDFium.
		zona := rect.Intersect(caja)
		if previo == nil || previo.mask == nil {
			return &recorteRaster{rect: zona}
		}
		m := image.NewAlpha(zona)
		copiarAlfa(m, previo.mask)
		return &recorteRaster{rect: zona, mask: m}
	}
	m := image.NewAlpha(caja)
	copiarAlfa(m, r.mascaraRegla(subs, caja, parImpar))
	if previo != nil && previo.mask != nil {
		multiplicarMascara(m, previo.mask)
	}
	return &recorteRaster{rect: caja, mask: m}
}

func copiarAlfa(dst, src *image.Alpha) {
	b := dst.Bounds().Intersect(src.Bounds())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		i := dst.PixOffset(b.Min.X, y)
		j := src.PixOffset(b.Min.X, y)
		copy(dst.Pix[i:i+b.Dx()], src.Pix[j:j+b.Dx()])
	}
}

// mismoPunto dice si a y b son el mismo vértice, con dos centésimas de píxel
// de holgura.
func mismoPunto(a, b punto) bool {
	return math.Abs(float64(a.x-b.x)) <= 0.02 && math.Abs(float64(a.y-b.y)) <= 0.02
}

// rectanguloDe reconoce un camino que es UN rectángulo alineado con los ejes,
// que es lo que produce `re` sin rotación. Devuelve su caja en píxeles enteros,
// hacia fuera: el píxel que el recorte toca entra entero, como en PDFium
// (medido con 144 recortes al azar, acierta los 288 bordes). Redondeando cada
// borde, un recorte perdía hasta un píxel por lado. Como en encajarAlPixel, sin
// perdonar nada: un borde en 15,99996 empieza en el 15 (y acierta 98 de 100 con
// los bordes a cinco centésimas de milésima de un entero).
func rectanguloDe(subs [][]punto) (image.Rectangle, bool) {
	minX, minY, maxX, maxY, ok := cajaRecta(subs)
	if !ok {
		return image.Rectangle{}, false
	}
	abajo := func(v float32) int { return int(math.Floor(float64(v))) }
	arriba := func(v float32) int { return int(math.Ceil(float64(v))) }
	return image.Rect(abajo(minX), abajo(minY), arriba(maxX), arriba(maxY)), true
}

// recorteDeCaja interseca el recorte con una /BBox ya transformada. Es lo que
// impide que un formulario —una apariencia de anotación, un sello— pinte fuera
// de su caja.
func (r *rasterizador) recorteDeCaja(v [4]float64, m matriz, previo *recorteRaster) *recorteRaster {
	x0, y0 := math.Min(v[0], v[2]), math.Min(v[1], v[3])
	x1, y1 := math.Max(v[0], v[2]), math.Max(v[1], v[3])
	subs := [][]punto{{
		r.punto(m, x0, y0), r.punto(m, x1, y0), r.punto(m, x1, y1), r.punto(m, x0, y1),
	}}
	return r.nuevoRecorte(subs, previo, false)
}

// --- Trazo --------------------------------------------------------------------

// trazar dibuja el contorno. No hay «rasterizador de líneas»: cada tramo se
// convierte en un polígono y se rellenan todos JUNTOS y con el MISMO sentido de
// giro, que es lo que hace que los solapes de dos tramos consecutivos no se
// resten entre sí con la regla no-cero.
func (r *rasterizador) trazar(subs [][]punto, e *ejecucion) {
	r.pintarTrazo(e, r.poligonosDeTrazo(subs, e))
}

func (r *rasterizador) pintarTrazo(e *ejecucion, polis [][]punto) {
	r.pintarConPatron(e, polis, false, e.estado.patTrazo, e.estado.trazo, e.estado.alfaTrazo)
}

// rellenarYTrazar pinta un camino que se rellena y se traza a la vez (`B`, `B*`,
// `b`, `b*` y el texto en modo 2 o 6). Con transparencia, la norma los compone
// como un grupo de extracción (§11.7.4.4): el trazo no deja ver el relleno de
// debajo, sino lo que había antes. PDFium lo hace así y Poppler no: un triángulo
// rojo al 50 % con un borde azul al 50 % sale con el borde (128, 128, 255) y no
// (127, 64, 191), como medía la página de `perf_structure_graphics_states.pdf`.
// Con el trazo opaco da lo mismo, y con su alfa a cero PDFium no lo pinta ni
// quita relleno.
func (r *rasterizador) rellenarYTrazar(e *ejecucion, subs [][]punto, rellenar func()) {
	polis := r.poligonosDeTrazo(subs, e)
	trazar := func() { r.pintarTrazo(e, polis) }
	if libres, delTrazo := e.dejaVer(false), e.dejaVer(true); libres != delTrazo {
		dentro, fuera := rellenar, trazar
		rellenar = func() { r.sobreimprimiendo(libres, dentro) }
		trazar = func() { r.sobreimprimiendo(delTrazo, fuera) }
	}
	if a := e.estado.alfaTrazo; a > 0 && a < 1 && len(polis) > 0 {
		previo := e.estado.recorte
		e.estado.recorte = r.recorteSinTrazo(subs, polis, previo)
		rellenar()
		e.estado.recorte = previo
	} else {
		rellenar()
	}
	trazar()
}

// recorteSinTrazo es el recorte vigente menos lo que cubre el trazo, en la caja
// del relleno.
func (r *rasterizador) recorteSinTrazo(subs, polis [][]punto, previo *recorteRaster) *recorteRaster {
	caja := r.caja(subs, previo)
	if caja.Empty() {
		return previo
	}
	m := image.NewAlpha(caja)
	for i, a := range r.mascara(polis, caja).Pix {
		m.Pix[i] = 255 - a
	}
	if previo != nil && previo.mask != nil {
		multiplicarMascara(m, previo.mask)
	}
	return &recorteRaster{rect: caja, mask: m}
}

// poligonosDeTrazo son los polígonos que cubre el trazo del camino con el grosor,
// los remates, las uniones y los guiones del estado.
func (r *rasterizador) poligonosDeTrazo(subs [][]punto, e *ejecucion) [][]punto {
	factor := r.factor(e.estado.ctm)
	w := float32(e.estado.grosor * factor)
	if e.estado.grosor <= 0 || w < 1 {
		// Grosor 0 en PDF es «lo más fino que el dispositivo sepa pintar» (§8.4.3.2),
		// y por debajo de un píxel una tabla se queda sin bordes.
		w = 1
	}
	// Con una CTM que estira distinto en cada eje, el contorno se calcula donde
	// la pluma es redonda y después se deforma con ella (§8.5.3.1): las puntas
	// de una línea gruesa ya no son perpendiculares a la línea en pantalla
	// (issue6769.pdf de pdf.js, «0.3 0 0 0.1 cm» y una línea de 50).
	ida, vuelta, deformada := plumaDeTrazo(e.estado.ctm)
	if deformada && w > 1 {
		subs = transformarPuntos(subs, ida)
	} else {
		deformada = false
	}
	if g := guionesEnPixeles(e.estado.guiones, factor); len(g) > 0 {
		subs = trocearConGuiones(subs, g, float32(e.estado.faseGuion*factor))
	}
	polis := make([][]punto, 0, len(subs))
	for _, s := range subs {
		polis = append(polis, poligonosDeTramo(s, w, e.estado.tapa, e.estado.union, e.estado.limite)...)
	}
	if deformada {
		polis = transformarPuntos(polis, vuelta)
	}
	return polis
}

// plumaDeTrazo separa de la CTM la deformación que no es un giro: su parte
// lineal dividida por la raíz del determinante, que conserva el área. En ese
// espacio un píxel sigue midiendo lo mismo en promedio, así que el grosor, los
// guiones y los lados de un círculo salen como siempre. Devuelve cómo ir y
// volver (filas a b / c d), y si hace falta: con un giro, un espejo o una
// escala igual en los dos ejes la pluma ya es redonda en pantalla.
func plumaDeTrazo(ctm matriz) (ida, vuelta [4]float32, deformada bool) {
	a, b, c, d := ctm[0], ctm[2], ctm[1], ctm[3] // x' = a·x + b·y, y' = c·x + d·y
	det := a*d - b*c
	if det == 0 || math.IsNaN(det) || math.IsInf(det, 0) {
		return ida, vuelta, false
	}
	s := math.Sqrt(math.Abs(det))
	a, b, c, d = a/s, b/s, c/s, d/s
	const tol = 1e-3
	if math.Abs(a*a+c*c-1) < tol && math.Abs(b*b+d*d-1) < tol && math.Abs(a*b+c*d) < tol {
		return ida, vuelta, false
	}
	signo := 1.0
	if det < 0 {
		signo = -1
	}
	vuelta = [4]float32{float32(a), float32(b), float32(c), float32(d)}
	ida = [4]float32{float32(d * signo), float32(-b * signo), float32(-c * signo), float32(a * signo)}
	return ida, vuelta, true
}

// transformarPuntos aplica una transformación lineal a cada punto, en copia.
func transformarPuntos(subs [][]punto, m [4]float32) [][]punto {
	out := make([][]punto, len(subs))
	for i, s := range subs {
		t := make([]punto, len(s))
		for j, p := range s {
			t[j] = punto{m[0]*p.x + m[1]*p.y, m[2]*p.x + m[3]*p.y}
		}
		out[i] = t
	}
	return out
}

// poligonosDeTramo convierte UNA polilínea en los polígonos que la dibujan: un
// rectángulo por tramo, una unión por vértice interior y un remate por punta.
func poligonosDeTramo(s []punto, w float32, tapa, union int, limite float64) [][]punto {
	hw := w / 2
	if len(s) == 0 {
		return nil
	}
	if tramoDegenerado(s) {
		return rematePuntoDegenerado(s[0], hw, tapa)
	}
	// Un punto repetido no tiene rumbo, y se quedaba sin su esquina: la del principio, cuando el
	// contorno ya había vuelto a él antes de cerrarse.
	for i := 1; i < len(s); i++ {
		if s[i] == s[i-1] {
			s = slices.Compact(slices.Clone(s))
			break
		}
	}
	var out [][]punto
	cerrado := len(s) > 2 && s[0] == s[len(s)-1]
	for i := 0; i+1 < len(s); i++ {
		a, b := s[i], s[i+1]
		if a == b {
			continue
		}
		dx, dy := unitario(b.x-a.x, b.y-a.y)
		if tapa == 2 && !cerrado && (i == 0 || i+2 == len(s)) {
			// Remate cuadrado: el tramo se alarga medio grosor por su punta.
			if i == 0 {
				a = punto{a.x - dx*hw, a.y - dy*hw}
			}
			if i+2 == len(s) {
				b = punto{b.x + dx*hw, b.y + dy*hw}
			}
		}
		nx, ny := -dy*hw, dx*hw
		out = append(out, orientar([]punto{
			{a.x + nx, a.y + ny},
			{b.x + nx, b.y + ny},
			{b.x - nx, b.y - ny},
			{a.x - nx, a.y - ny},
		}))
	}
	out = append(out, uniones(s, hw, union, limite, cerrado)...)
	if tapa == 1 && !cerrado {
		out = append(out, circulo(s[0], hw), circulo(s[len(s)-1], hw))
	}
	return out
}

// uniones cierra los vértices. Sin esto, un marco grueso sale con una muesca en
// cada esquina: los dos rectángulos se tocan en la línea central y por fuera
// dejan una cuña vacía.
func uniones(s []punto, hw float32, union int, limite float64, cerrado bool) [][]punto {
	var out [][]punto
	for i := 1; i+1 < len(s); i++ {
		out = append(out, unionEn(s[i-1], s[i], s[i+1], hw, union, limite)...)
	}
	if cerrado && len(s) > 3 {
		out = append(out, unionEn(s[len(s)-2], s[0], s[1], hw, union, limite)...)
	}
	return out
}

func unionEn(p, v, q punto, hw float32, union int, limite float64) [][]punto {
	d1x, d1y := unitario(v.x-p.x, v.y-p.y)
	d2x, d2y := unitario(q.x-v.x, q.y-v.y)
	cruz := d1x*d2y - d1y*d2x
	if math.Abs(float64(cruz)) < 1e-6 {
		if union == 1 && d1x*d2x+d1y*d2y < 0 {
			return [][]punto{circulo(v, hw)} // media vuelta
		}
		return nil // recto: no hay esquina que rellenar
	}
	lado := float32(1)
	if cruz > 0 {
		lado = -1
	}
	n1x, n1y := -d1y*hw*lado, d1x*hw*lado
	n2x, n2y := -d2y*hw*lado, d2x*hw*lado
	a := punto{v.x + n1x, v.y + n1y}
	b := punto{v.x + n2x, v.y + n2y}
	if union == 1 {
		return [][]punto{orientar(append([]punto{v}, arcoEntre(v, a, b, hw)...))}
	}
	if union == 0 {
		sx, sy := n1x+n2x, n1y+n2y
		if l2 := sx*sx + sy*sy; l2 > 1e-9 {
			// Punta en inglete: la longitud sale de 2/|n1+n2| veces el medio grosor.
			razon := float64(2 * hw / float32(math.Sqrt(float64(l2))))
			if limite <= 0 || razon <= limite {
				m := punto{v.x + sx*2*hw*hw/l2, v.y + sy*2*hw*hw/l2}
				return [][]punto{orientar([]punto{v, a, m, b})}
			}
		}
	}
	return [][]punto{orientar([]punto{v, a, b})} // bisel
}

// arcoEntre es el arco que une a con b alrededor de v por el lado corto. Una unión redonda solo rellena la
// cuña: con el disco entero, en una curva, cada quiebro tapaba el hueco de al lado de una raya
// discontinua sin remates.
func arcoEntre(v, a, b punto, radio float32) []punto {
	ini := math.Atan2(float64(a.y-v.y), float64(a.x-v.x))
	giro := math.Remainder(math.Atan2(float64(b.y-v.y), float64(b.x-v.x))-ini, 2*math.Pi)
	n := max(int(math.Ceil(math.Abs(giro)/(2*math.Pi)*float64(min(max(int(radio*2), 8), 32)))), 1)
	out := make([]punto, 0, n+1)
	out = append(out, a)
	for i := 1; i < n; i++ {
		t := ini + giro*float64(i)/float64(n)
		out = append(out, punto{v.x + radio*float32(math.Cos(t)), v.y + radio*float32(math.Sin(t))})
	}
	return append(out, b)
}

func unitario(x, y float32) (float32, float32) {
	l := float32(math.Hypot(float64(x), float64(y)))
	if l == 0 {
		return 0, 0
	}
	return x / l, y / l
}

// circulo aproxima un disco. Los lados salen del radio: a grosor fino ocho lados
// no se distinguen de una circunferencia y cuestan la mitad.
func circulo(c punto, r float32) []punto {
	n := min(max(int(r*2), 8), 32)
	out := make([]punto, 0, n+1)
	for i := 0; i <= n; i++ {
		a := 2 * math.Pi * float64(i) / float64(n)
		out = append(out, punto{c.x + r*float32(math.Cos(a)), c.y + r*float32(math.Sin(a))})
	}
	return orientar(out)
}

// orientar deja el polígono girando SIEMPRE en el mismo sentido. Es el detalle
// que hace correcta la unión de figuras solapadas con la regla no-cero: dos
// polígonos de sentidos opuestos se anularían justo donde se pisan, y una línea
// quebrada aparecería agujereada en cada vértice.
func orientar(p []punto) []punto {
	var area float64
	for i := range p {
		j := (i + 1) % len(p)
		area += float64(p[i].x*p[j].y - p[j].x*p[i].y)
	}
	if area < 0 {
		for i, j := 0, len(p)-1; i < j; i, j = i+1, j-1 {
			p[i], p[j] = p[j], p[i]
		}
	}
	return p
}

// guionesEnPixeles pasa el `stroke-dasharray` ya calculado para el SVG a píxeles.
func guionesEnPixeles(csv string, factor float64) []float32 {
	if csv == "" {
		return nil
	}
	var out []float32
	total := float32(0)
	for parte := range strings.SplitSeq(csv, ",") {
		v, err := strconv.ParseFloat(strings.TrimSpace(parte), 64)
		if err != nil {
			return nil
		}
		out = append(out, float32(v*factor))
		total += float32(v * factor)
	}
	if total <= 0.01 {
		return nil
	}
	if len(out)%2 == 1 {
		out = append(out, out...) // un patrón impar se repite para alternar bien
	}
	return out
}

func tramoDegenerado(s []punto) bool {
	p0 := s[0]
	for _, p := range s[1:] {
		if distancia(p0, p) > 1e-4 {
			return false
		}
	}
	return true
}

func rematePuntoDegenerado(p punto, hw float32, tapa int) [][]punto {
	switch tapa {
	case 1:
		return [][]punto{circulo(p, hw)}
	case 2:
		return [][]punto{orientar([]punto{
			{p.x - hw, p.y - hw},
			{p.x + hw, p.y - hw},
			{p.x + hw, p.y + hw},
			{p.x - hw, p.y + hw},
		})}
	default:
		return nil
	}
}

// trocearConGuiones parte las polilíneas en los trozos que sí se pintan,
// respetando la fase inicial y los guiones de longitud 0 (`[0 gap] d` + `1 J`).
func trocearConGuiones(subs [][]punto, patron []float32, fase float32) [][]punto {
	idxIni, restoIni, pintaIni := estadoInicialGuion(patron, fase)
	var out [][]punto
	for _, s := range subs {
		if len(s) > 0 {
			out = append(out, trocearPolilineaConGuiones(s, patron, idxIni, restoIni, pintaIni)...)
		}
	}
	return out
}

func trocearPolilineaConGuiones(
	s []punto, patron []float32, idx int, resto float32, pinta bool,
) [][]punto {
	var out [][]punto
	var act []punto
	if pinta {
		act = []punto{s[0]}
	}
	for i := 0; i+1 < len(s); i++ {
		a, b := s[i], s[i+1]
		largo := distancia(a, b)
		pasosCero := 0
		for largo > resto || (resto <= 0 && pasosCero < len(patron)) {
			corte, nuevoA, nuevoLargo := avanzarCorteGuion(a, b, largo, resto)
			if resto <= 0 {
				pasosCero++
			} else {
				a, largo, pasosCero = nuevoA, nuevoLargo, 0
			}
			if pinta {
				out = append(out, append(act, corte))
				act = nil
			} else {
				act = []punto{corte}
			}
			pinta = !pinta
			idx = (idx + 1) % len(patron)
			resto = max(patron[idx], 0)
		}
		resto -= largo
		if pinta {
			act = append(act, b)
		}
	}
	if len(act) > 1 {
		out = append(out, act)
	} else if len(act) == 1 && resto <= 0 {
		out = append(out, []punto{act[0], act[0]})
	}
	return out
}

func avanzarCorteGuion(a, b punto, largo, resto float32) (punto, punto, float32) {
	if resto <= 0 {
		return a, a, largo
	}
	t := resto / largo
	corte := punto{a.x + (b.x-a.x)*t, a.y + (b.y-a.y)*t}
	return corte, corte, largo - resto
}

func estadoInicialGuion(patron []float32, fase float32) (int, float32, bool) {
	var periodo float32
	for _, x := range patron {
		if x > 0 {
			periodo += x
		}
	}
	if periodo <= 0 {
		return 0, patron[0], true
	}
	f := float32(math.Mod(float64(fase), float64(periodo)))
	if f < 0 {
		f += periodo
	}
	idx, pinta := 0, true
	for pasos := 0; f > 0 && pasos < len(patron)*2; pasos++ {
		d := max(patron[idx], 0)
		if f < d {
			return idx, d - f, pinta
		}
		f -= d
		pinta = !pinta
		idx = (idx + 1) % len(patron)
	}
	return idx, max(patron[idx], 0), pinta
}

// --- Pintado de caminos ---------------------------------------------------------

// pintarRaster es lo que `pintar` hace en el mapa de bits: el MISMO camino, el
// MISMO estado gráfico y el mismo orden, con otro destino.
func (e *ejecucion) pintarRaster(hab, relleno, trazo, parImpar bool, pend int) {
	if !hab {
		return
	}
	r := e.l.r
	subs := r.aplanar(e.cam, e.estado.ctm)
	if len(subs) == 0 {
		if pend != 0 {
			// Un trazado sin área —un «m» suelto, «m h»— recorta todo hasta el Q,
			// como en PDFium y Poppler. «W n» sin trazado no llega aquí (hab).
			e.estado.recorte = &recorteRaster{rect: image.Rectangle{}}
		}
		return
	}
	rellenar := func() {
		r.pintarConPatron(e, subs, parImpar, e.estado.patRelleno, e.estado.relleno, e.estado.alfaRelleno)
	}
	switch {
	case relleno && trazo:
		r.rellenarYTrazar(e, subs, rellenar)
	case relleno && e.estado.patRelleno != nil:
		r.pintarConPatron(e, rectanguloHaciaFuera(subs), parImpar, e.estado.patRelleno, e.estado.relleno, e.estado.alfaRelleno)
	case relleno:
		r.pintarConPatron(e, rectanguloAlPixel(subs), parImpar, e.estado.patRelleno, e.estado.relleno, e.estado.alfaRelleno)
	case trazo:
		r.trazar(subs, e)
	}
	if pend != 0 {
		// El recorte entra en el estado gráfico vigente y lo deshace `Q`, igual que
		// en PDF. En el SVG eso mismo es un `<g clip-path>` que se cierra al salir
		// del nivel.
		e.estado.recorte = r.nuevoRecorte(subs, e.estado.recorte, pend == 2)
	}
}

func (r *rasterizador) pintarConPatron(
	e *ejecucion, subs [][]punto, parImpar bool, pat *patronPDF, css string, alfa float64,
) {
	switch {
	case pat != nil && pat.tipo == 1:
		r.rellenarConMosaico(e, subs, parImpar, pat, alfa)
	case pat != nil && len(pat.malla) > 0:
		r.dibujarMalla(pat.malla, pat.mp, alfa, r.nuevoRecorte(subs, e.estado.recorte, parImpar))
	case pat != nil && pat.deg != nil:
		r.rellenarConDegradadoRegla(subs, pat.deg.conAlfa(alfa), e.estado.recorte, parImpar)
	default:
		if c, ok := colorDePintura(css, pat, alfa); ok {
			r.rellenarRegla(subs, c, e.estado.recorte, parImpar)
		}
	}
}

func colorDePintura(css string, pat *patronPDF, alfa float64) (color.NRGBA, bool) {
	if pat != nil {
		if pat.aprox == "" {
			return color.NRGBA{}, false
		}
		return colorRaster(pat.aprox, alfa), true
	}
	c := colorRaster(css, alfa)
	return c, c.A != 0
}

// rellenarConMosaico pinta un patrón de tipo 1 en PNG: directamente celda por
// celda cuando caben pocas repeticiones (preserva degradados y fuentes anidadas
// con nitidez vectorial) y muestreando una celda periódica transparente cuando
// el rayado es denso.
func (r *rasterizador) rellenarConMosaico(
	e *ejecucion, subs [][]punto, parImpar bool, pat *patronPDF, alfa float64,
) {
	if pat == nil || pat.st == nil || alfa <= 0 || len(subs) == 0 || e.l.prof > maxProfundidadXObject {
		return
	}
	caja := r.caja(subs, e.estado.recorte)
	if caja.Empty() {
		return
	}
	mCopia := image.NewAlpha(caja)
	copiarAlfa(mCopia, r.mascaraRegla(subs, caja, parImpar))
	if e.estado.recorte != nil && e.estado.recorte.mask != nil {
		multiplicarMascara(mCopia, e.estado.recorte.mask)
	}
	r.mosaicoEnMascara(e, mCopia, zonaExacta(subs, caja), pat, alfa)
}

// mosaicoEnMascara pinta el mosaico donde dice la máscara, ya recortada: la de
// un trazado o la de una imagen de estarcido (dibujarEstarcido).
//
// zona es lo que se rellena en píxeles sin redondear (x0, y0, x1, y1): decide qué
// celdas entran cuando se estampan.
func (r *rasterizador) mosaicoEnMascara(
	e *ejecucion, mCopia *image.Alpha, zona [4]float64, pat *patronPDF, alfa float64,
) {
	if pat == nil || pat.st == nil || alfa <= 0 || e.l.prof > maxProfundidadXObject {
		return
	}
	caja := mCopia.Rect
	contenido, err := e.l.d.datosParaPintar(pat.st)
	if err != nil {
		return
	}
	if alfa < 1 {
		escalarMascara(mCopia, uint8(acotar01(alfa)*255))
	}
	recursos, _ := e.l.d.resolver(pat.st.Dict["Resources"]).(pdfDict)
	ruta := r.mosaicoEstampado(e, contenido, recursos, pat, caja, zona, mCopia)
	switch ruta {
	case mosaicoPintado:
		return
	case mosaicoOtro:
		pat = r.mosaicoEnPixelesEnteros(pat)
	case mosaicoDirecto:
	}
	inv, ok := pat.mp.inversa()
	if !ok {
		return
	}
	kxMin, kxMax, kyMin, kyMax := rangoCeldasMosaico(caja, r.escala, inv, pat.bbox, pat.ancho, pat.alto)
	nx, ny := kxMax-kxMin+1, kyMax-kyMin+1
	if nx <= 0 || ny <= 0 {
		return
	}
	// Celda a celda si son pocas; las de la ruta directa, aunque sean más, porque
	// muestrear una celda solo se acerca a lo que PDFium pinta exacto.
	if nx <= 16 && ny <= 16 && nx*ny <= 256 || ruta == mosaicoDirecto && nx*ny <= maxCeldasDirectas {
		r.reproducirCeldasMosaico(e, contenido, recursos, pat, &recorteRaster{rect: caja, mask: mCopia}, kxMin, kxMax, kyMin, kyMax)
		return
	}
	r.muestrearCeldaMosaico(e, contenido, recursos, pat, caja, mCopia, inv)
}

// estarcidoConMosaico pinta una imagen de estarcido con un patrón de mosaico:
// la máscara se pinta en una capa, de ella sale el alfa y ese alfa es lo que se
// rellena. Antes salía en negro, y en issue13561_reduced.pdf el diagrama, que
// era una imagen dentro del patrón, quedaba como manchas negras.
func (r *rasterizador) estarcidoConMosaico(e *ejecucion, img image.Image, m matriz, suavizar bool) {
	if !r.puedeAbrirCapa() {
		return
	}
	r.abrirCapa(false)
	r.imagen(img, m, e.estado.recorte, 1, suavizar)
	n, zona := r.sacarCapa()
	defer func() { r.libres = append(r.libres, n.capa) }()
	if zona.Empty() {
		return
	}
	mascara := image.NewAlpha(zona)
	for y := zona.Min.Y; y < zona.Max.Y; y++ {
		i := n.capa.PixOffset(zona.Min.X, y)
		fila := n.capa.Pix[i : i+4*zona.Dx()]
		for x := range zona.Dx() {
			mascara.Pix[mascara.PixOffset(zona.Min.X+x, y)] = fila[4*x+3]
		}
		clear(fila)
	}
	zonaImagen := [4]float64{float64(zona.Min.X), float64(zona.Min.Y), float64(zona.Max.X), float64(zona.Max.Y)}
	r.mosaicoEnMascara(e, mascara, zonaImagen, e.estado.patRelleno, e.estado.alfaRelleno)
}

func escalarMascara(m *image.Alpha, factor uint8) {
	f := uint32(factor)
	for i, a := range m.Pix {
		m.Pix[i] = uint8((uint32(a)*f + 127) / 255) //nolint:gosec // G115: a·f/255 ≤ 255
	}
}

// Topes de mosaicoEstampado: los píxeles del mapa de bits de una celda y los que
// se estampan en total (las celdas por su área). Pasado alguno, el mosaico va por
// la ruta de antes, que no reserva la celda a tamaño de dispositivo.
const (
	maxPixelesCeldaEstampada = 1 << 22
	maxPixelesEstampados     = 1 << 26
	// maxCeldasDirectas es cuántas celdas de mosaicoDirecto se pintan una a una.
	maxCeldasDirectas = 4096
)

// Lo que hizo mosaicoEstampado con un mosaico.
type rutaMosaico int

const (
	// mosaicoPintado: lo estampó.
	mosaicoPintado rutaMosaico = iota
	// mosaicoDirecto: su celda no cabe en lo que se rellena; se pinta celda a
	// celda sobre la página, donde cae cada una, sin redondear su sitio.
	mosaicoDirecto
	// mosaicoOtro: girado, sesgado o fuera de los topes.
	mosaicoOtro
)

// mosaicoEstampado pinta un mosaico derecho (sin giro ni sesgo) como PDFium: la
// celda se pinta UNA vez en su propio mapa de bits, a la resolución de la página y
// de ⌈ancho⌉ × ⌈alto⌉ píxeles de su /BBox, y ese mapa se estampa en píxeles
// enteros. Con la /BBox igual al paso, cada ⌈paso⌉ píxeles desde el más cercano
// al origen; con otra, cada celda en el píxel más cercano a donde cae. Medido en
// caja negra con 22 mosaicos de cajas iguales, mayores, menores, desplazadas,
// negativas o iguales en un solo eje: sale igual, píxel a píxel. Dentro de la
// celda, sus rectángulos se encajan al píxel como en la página, así que una raya
// de 5,35 px de alto, que llena una celda que se estampa cada 6, no deja hueco.
//
// Si el mapa de bits de la celda es más ancho o más alto que la caja en píxeles
// enteros de lo que se rellena, PDFium no lo hace así: pinta cada celda sobre la
// página, y su sitio no se redondea (el cuadrado de la celda en 112,5 empieza en
// el 112 y no en el 113). Medido con cajas de 75 a 150 px sobre un relleno de 75:
// 75 y 76 sobre 76 se estampan, 76 y 77 sobre 75 no. Entonces devuelve
// mosaicoDirecto, y mosaicoOtro si el patrón está girado o sesgado, o si la celda
// o lo estampado pasan de los topes: en los dos casos lo pinta
// reproducirCeldasMosaico o muestrearCeldaMosaico.
func (r *rasterizador) mosaicoEstampado(
	e *ejecucion, contenido []byte, recursos pdfDict, pat *patronPDF,
	caja image.Rectangle, zona [4]float64, mCopia *image.Alpha,
) rutaMosaico {
	m, s, b := pat.mp, r.escala, pat.bbox
	ex, ey, ok := ejesDeMosaico(pat, s)
	if !ok {
		return mosaicoOtro
	}
	w, h := ex.lado, ey.lado
	if w > int(math.Ceil(zona[2])-math.Floor(zona[0])) || h > int(math.Ceil(zona[3])-math.Floor(zona[1])) {
		return mosaicoDirecto
	}
	xs, okX := ex.celdas(caja.Min.X, caja.Max.X, zona[0], zona[2])
	ys, okY := ey.celdas(caja.Min.Y, caja.Max.Y, zona[1], zona[3])
	if !okX || !okY || float64(len(xs))*float64(len(ys))*float64(w*h) > maxPixelesEstampados {
		return mosaicoOtro
	}
	if len(xs) == 0 || len(ys) == 0 {
		return mosaicoPintado
	}

	// La celda 0: su /BBox llena su mapa de bits, con la esquina en el (0, 0).
	celda := image.NewRGBA(image.Rect(0, 0, w, h))
	rCelda := &rasterizador{dst: celda, escala: s, pagina: celda.Bounds(), estiroX: 1, estiroY: 1, tintas: e.l.tintas}
	sub := &lienzo{
		d:              e.l.d,
		opts:           e.l.opts,
		fuentes:        e.l.fuentes,
		ocgApagados:    e.l.ocgApagados,
		prof:           e.l.prof + 1,
		recursosPagina: e.l.recursosPagina,
		formularios:    e.l.cuentaDeFormularios(),
		r:              rCelda,
		tintas:         e.l.tintas,
		soloRaster:     true,
	}
	fx, fy := ex.estiro(), ey.estiro()
	ctm := m.por(matriz{fx, 0, 0, fy, -ex.minimo() / s * fx, -ey.minimo() / s * fy})
	est := e.l.estadoNuevo(ctm)
	est.recorte = rCelda.recorteDeCaja(b, ctm, nil)
	ignorar := pat.paintType == 2
	if ignorar {
		est.relleno, est.trazo = pat.colorBase, pat.colorBase
	}
	sub.ejecutarModo(contenido, recursos, est, ignorar)

	r.ensuciar(caja)
	for _, py := range ys {
		for _, px := range xs {
			r.estamparCelda(celda, image.Pt(px, py), caja, mCopia)
		}
	}
	return mosaicoPintado
}

// ejeMosaico es un eje de un mosaico derecho, en píxeles: la escala a y el
// origen o del patrón, los bordes b0 y b1 de su /BBox, su paso (XStep o YStep,
// sin escalar), el lado del mapa de bits de la celda y si la /BBox es
// [0 0 XStep YStep].
type ejeMosaico struct {
	a, o, b0, b1, paso float64
	lado               int
	justa              bool
}

// ejesDeMosaico devuelve los ejes de un mosaico derecho a la escala s, o false
// si está girado o sesgado, si es degenerado o si su celda pasa del tope.
func ejesDeMosaico(pat *patronPDF, s float64) (ejeMosaico, ejeMosaico, bool) {
	m, b := pat.mp, pat.bbox
	if math.Abs(m[1]) > 1e-12 || math.Abs(m[2]) > 1e-12 || m[0] == 0 || m[3] == 0 ||
		pat.ancho <= 0 || pat.alto <= 0 || b[2] <= b[0] || b[3] <= b[1] {
		return ejeMosaico{}, ejeMosaico{}, false
	}
	const tol = 1e-6
	justa := math.Abs(b[0]) < tol && math.Abs(b[1]) < tol &&
		math.Abs(b[2]-pat.ancho) < tol*max(1, pat.ancho) && math.Abs(b[3]-pat.alto) < tol*max(1, pat.alto)
	ex := nuevoEjeMosaico(m[0]*s, m[4]*s, b[0], b[2], pat.ancho, justa)
	ey := nuevoEjeMosaico(m[3]*s, m[5]*s, b[1], b[3], pat.alto, justa)
	ok := ex.lado*ey.lado <= maxPixelesCeldaEstampada &&
		math.Abs(ex.a*ex.paso) >= 1e-9 && math.Abs(ey.a*ey.paso) >= 1e-9
	return ex, ey, ok
}

func nuevoEjeMosaico(a, o, b0, b1, paso float64, justa bool) ejeMosaico {
	return ejeMosaico{a: a, o: o, b0: b0, b1: b1, paso: paso, justa: justa, lado: techoPixel(math.Abs(a) * (b1 - b0))}
}

// techoPixel es ⌈v⌉ en float32, al menos 1 y como mucho 2³⁰: el lado de un mapa
// de bits (los topes de mosaicoEstampado descartan los grandes).
func techoPixel(v float64) int {
	c := math.Ceil(float64(float32(v)))
	if !(c <= 1<<30) { // también NaN
		return 1 << 30
	}
	return max(1, int(c))
}

// minimo es el borde exacto de la celda 0 más cercano al píxel 0.
func (q ejeMosaico) minimo() float64 { return min(q.a*q.b0, q.a*q.b1) + q.o }

// estiro es lo que crece la /BBox para llenar los píxeles enteros de su mapa.
func (q ejeMosaico) estiro() float64 { return float64(q.lado) / (math.Abs(q.a) * (q.b1 - q.b0)) }

// avance son los píxeles que separan dos celdas estampadas con la /BBox igual al
// paso: ⌈paso⌉, con el signo del eje.
func (q ejeMosaico) avance() int {
	return int(math.Copysign(float64(techoPixel(math.Abs(q.a*q.paso))), q.a))
}

// posicion es el píxel donde empieza la celda k.
func (q ejeMosaico) posicion(k int) int {
	if q.justa {
		p := redondear32(float32(q.o)) + k*q.avance()
		if q.a < 0 {
			p -= q.lado
		}
		return p
	}
	borde := q.b0
	if q.a < 0 {
		borde = q.b1
	}
	return redondear32(enFloat32(q.a, q.o, k, q.paso, borde))
}

// celdas devuelve dónde empiezan las celdas que tocan [desde, hasta), o false si
// son demasiadas. Con la /BBox igual al paso cuenta la celda estampada, que avanza
// ⌈paso⌉ y se aleja de la exacta; con otra, la exacta (de zDesde a zHasta): una
// celda que acaba en 209,54 no entra en un relleno que empieza en 210 aunque,
// estampada en 205 con 6 de alto, llegara a él; una que acaba en 75, en uno que
// empieza en 75, sí.
func (q ejeMosaico) celdas(desde, hasta int, zDesde, zHasta float64) ([]int, bool) {
	var k0, k1 float64
	if q.justa {
		d, p0 := float64(q.avance()), float64(q.posicion(0))
		k0, k1 = (float64(desde-q.lado)-p0)/d, (float64(hasta)-p0)/d
	} else {
		d, c := q.a*q.paso, q.minimo()
		k0, k1 = (float64(desde-q.lado-2)-c)/d, (float64(hasta+2)-c)/d
	}
	desdeK, hastaK := math.Floor(min(k0, k1))-1, math.Ceil(max(k0, k1))+1
	if (hastaK-desdeK+1)*float64(q.lado) > maxPixelesEstampados {
		return nil, false
	}
	var pos []int
	for k := int(desdeK); k <= int(hastaK); k++ {
		p := q.posicion(k)
		toca := p < hasta && p+q.lado > desde
		if !q.justa {
			u, v := q.a*(float64(k)*q.paso+q.b0)+q.o, q.a*(float64(k)*q.paso+q.b1)+q.o
			toca = max(u, v) >= zDesde && min(u, v) <= zHasta
		}
		if toca {
			pos = append(pos, p)
		}
	}
	return pos, true
}

// enFloat32 es a·(k·paso + borde) + o calculado en float32, operación a
// operación, como sitúa PDFium la esquina de una celda de mosaico. Cada producto
// se convierte a float32 a propósito: así Go no lo funde en una FMA, que
// redondearía una sola vez. Medido: la celda que en float64 cae en 40,5 cae en
// 40,499996 y va al píxel 40, y la de 81,4999995 cae en 81,50001 y va al 82.
func enFloat32(a, o float64, k int, paso, borde float64) float32 {
	u := float32(float32(k)*float32(paso)) + float32(borde)
	return float32(float32(a)*u) + float32(o)
}

// redondear32 redondea al entero más cercano, con las mitades hacia fuera del
// cero, como math.Round.
func redondear32(v float32) int { return int(math.Round(float64(v))) }

// zonaExacta es la caja de los subcaminos sin redondear, dentro de caja.
func zonaExacta(subs [][]punto, caja image.Rectangle) [4]float64 {
	z := [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, s := range subs {
		for _, p := range s {
			z[0], z[1] = min(z[0], float64(p.x)), min(z[1], float64(p.y))
			z[2], z[3] = max(z[2], float64(p.x)), max(z[3], float64(p.y))
		}
	}
	z[0], z[1] = max(z[0], float64(caja.Min.X)), max(z[1], float64(caja.Min.Y))
	z[2], z[3] = min(z[2], float64(caja.Max.X)), min(z[3], float64(caja.Max.Y))
	return z
}

// estamparCelda compone el mapa de bits de una celda con su esquina en p, solo
// donde la figura que se rellena lo cubre (mCopia) y dentro de caja.
func (r *rasterizador) estamparCelda(celda *image.RGBA, p image.Point, caja image.Rectangle, mCopia *image.Alpha) {
	zona := celda.Bounds().Add(p).Intersect(caja)
	for y := zona.Min.Y; y < zona.Max.Y; y++ {
		mRow := mCopia.PixOffset(zona.Min.X, y)
		dRow := r.dst.PixOffset(zona.Min.X, y)
		cRow := celda.PixOffset(zona.Min.X-p.X, y-p.Y)
		for ix := 0; ix < zona.Dx(); ix++ {
			cob := uint32(mCopia.Pix[mRow+ix])
			c := cRow + 4*ix
			if cob == 0 || celda.Pix[c+3] == 0 {
				continue
			}
			sa := (uint32(celda.Pix[c+3])*cob + 127) / 255
			if sa == 0 {
				continue
			}
			sr := (uint32(celda.Pix[c])*cob + 127) / 255
			sg := (uint32(celda.Pix[c+1])*cob + 127) / 255
			sb := (uint32(celda.Pix[c+2])*cob + 127) / 255
			invA := 255 - sa
			o := dRow + 4*ix
			r.dst.Pix[o] = uint8(min(sr+(uint32(r.dst.Pix[o])*invA+127)/255, 255))     //nolint:gosec // G115: acotado a 255
			r.dst.Pix[o+1] = uint8(min(sg+(uint32(r.dst.Pix[o+1])*invA+127)/255, 255)) //nolint:gosec // G115: acotado a 255
			r.dst.Pix[o+2] = uint8(min(sb+(uint32(r.dst.Pix[o+2])*invA+127)/255, 255)) //nolint:gosec // G115: acotado a 255
			r.dst.Pix[o+3] = uint8(min(sa+(uint32(r.dst.Pix[o+3])*invA+127)/255, 255)) //nolint:gosec // G115: acotado a 255
		}
	}
}

// mosaicoEnPixelesEnteros encaja en la rejilla de píxeles el mosaico cuya celda
// es justo su paso (`/BBox [0 0 XStep YStep]`, lo corriente), como PDFium: pinta
// la celda en un mapa de bits de ancho y alto enteros, redondeados hacia arriba,
// y lo repite desde el píxel más cercano al origen. A 10,7 píxeles por celda,
// la décima empieza en el píxel 110 y no en el 107, y en un fondo rayado de
// media página la diferencia ya es de una raya entera (pattern_text_*.pdf de
// pdf.js). Con una /BBox mayor, menor o desplazada, PDFium coloca cada celda en
// su sitio, y aquí también. Solo en PNG, y solo con el patrón alineado con los
// ejes de la página: a otra escala, un SVG no tiene píxeles que respetar.
func (r *rasterizador) mosaicoEnPixelesEnteros(pat *patronPDF) *patronPDF {
	const tol = 1e-6
	b := pat.bbox
	if math.Abs(b[0]) > tol || math.Abs(b[1]) > tol ||
		math.Abs(b[2]-pat.ancho) > tol*max(1, pat.ancho) || math.Abs(b[3]-pat.alto) > tol*max(1, pat.alto) {
		return pat
	}
	d := matriz{
		pat.mp[0] * r.escala, pat.mp[1] * r.escala, pat.mp[2] * r.escala,
		pat.mp[3] * r.escala, pat.mp[4] * r.escala, pat.mp[5] * r.escala,
	}
	recto := math.Abs(d[1]) < tol && math.Abs(d[2]) < tol
	girado := math.Abs(d[0]) < tol && math.Abs(d[3]) < tol
	sx, sy := math.Hypot(d[0], d[1]), math.Hypot(d[2], d[3])
	if !recto && !girado || sx < tol || sy < tol {
		return pat
	}
	// Por float32 antes del techo, como alPixelEntero: un paso de 12 px exactos
	// calculado con ruido en float64 no pasa a 13.
	entero := func(v float64) float64 { return max(1, math.Ceil(float64(float32(v)))) }
	ajustado := *pat
	ajustado.ancho = entero(pat.ancho*sx) / sx
	ajustado.alto = entero(pat.alto*sy) / sy
	ajustado.mp[4] += (math.Round(d[4]) - d[4]) / r.escala
	ajustado.mp[5] += (math.Round(d[5]) - d[5]) / r.escala
	return &ajustado
}

func rangoCeldasMosaico(
	caja image.Rectangle, escala float64, inv matriz, bbox [4]float64, dx, dy float64,
) (int, int, int, int) {
	x0, y0 := float64(caja.Min.X)/escala, float64(caja.Min.Y)/escala
	x1, y1 := float64(caja.Max.X)/escala, float64(caja.Max.Y)/escala
	esquinas := [4][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
	uMin, vMin := math.Inf(1), math.Inf(1)
	uMax, vMax := math.Inf(-1), math.Inf(-1)
	for _, pt := range esquinas {
		u := inv[0]*pt[0] + inv[2]*pt[1] + inv[4]
		v := inv[1]*pt[0] + inv[3]*pt[1] + inv[5]
		uMin, uMax = math.Min(uMin, u), math.Max(uMax, u)
		vMin, vMax = math.Min(vMin, v), math.Max(vMax, v)
	}
	kxMin := int(math.Floor((uMin - bbox[2]) / dx))
	kxMax := int(math.Ceil((uMax - bbox[0]) / dx))
	kyMin := int(math.Floor((vMin - bbox[3]) / dy))
	kyMax := int(math.Ceil((vMax - bbox[1]) / dy))
	return kxMin, kxMax, kyMin, kyMax
}

func (r *rasterizador) reproducirCeldasMosaico(
	e *ejecucion, contenido []byte, recursos pdfDict, pat *patronPDF,
	recForma *recorteRaster, kxMin, kxMax, kyMin, kyMax int,
) {
	prevSolo := e.l.soloRaster
	e.l.soloRaster = true
	defer func() { e.l.soloRaster = prevSolo }()

	ignorar := pat.paintType == 2
	for ky := kyMin; ky <= kyMax; ky++ {
		for kx := kxMin; kx <= kxMax; kx++ {
			ctmCelda := matriz{1, 0, 0, 1, float64(kx) * pat.ancho, float64(ky) * pat.alto}.por(pat.mp)
			recCelda := r.recorteDeCaja(pat.bbox, ctmCelda, recForma)
			if recCelda.area(r.pagina).Empty() {
				continue
			}
			est := e.l.estadoNuevo(ctmCelda)
			est.recorte = recCelda
			if ignorar {
				est.relleno, est.trazo = pat.colorBase, pat.colorBase
			}
			e.l.prof++
			e.l.ejecutarModo(contenido, recursos, est, ignorar)
			e.l.prof--
		}
	}
}

func (r *rasterizador) muestrearCeldaMosaico(
	e *ejecucion, contenido []byte, recursos pdfDict, pat *patronPDF,
	caja image.Rectangle, mCopia *image.Alpha, inv matriz,
) {
	sx := math.Hypot(pat.mp[0], pat.mp[1]) * r.escala
	sy := math.Hypot(pat.mp[2], pat.mp[3]) * r.escala
	wC := min(max(int(math.Ceil(pat.ancho*max(sx*2, 4))), 4), 512)
	hC := min(max(int(math.Ceil(pat.alto*max(sy*2, 4))), 4), 512)

	dstCelda := image.NewRGBA(image.Rect(0, 0, wC, hC))
	rCelda := &rasterizador{dst: dstCelda, escala: 1, pagina: dstCelda.Bounds(), tintas: e.l.tintas}
	sub := &lienzo{
		d:              e.l.d,
		opts:           e.l.opts,
		fuentes:        e.l.fuentes,
		ocgApagados:    e.l.ocgApagados,
		prof:           e.l.prof + 1,
		recursosPagina: e.l.recursosPagina,
		formularios:    e.l.cuentaDeFormularios(),
		r:              rCelda,
		tintas:         e.l.tintas,
		soloRaster:     true,
	}
	escX, escY := float64(wC)/pat.ancho, float64(hC)/pat.alto
	mCelda := matriz{escX, 0, 0, escY, -pat.bbox[0] * escX, -pat.bbox[1] * escY}
	ox := min(max(int(math.Ceil((pat.bbox[2]-pat.bbox[0])/pat.ancho))-1, 0), 4)
	oy := min(max(int(math.Ceil((pat.bbox[3]-pat.bbox[1])/pat.alto))-1, 0), 4)
	ignorar := pat.paintType == 2
	for jy := -oy; jy <= 0; jy++ {
		for jx := -ox; jx <= 0; jx++ {
			ctmJ := matriz{1, 0, 0, 1, float64(jx) * pat.ancho, float64(jy) * pat.alto}.por(mCelda)
			est := e.l.estadoNuevo(ctmJ)
			est.recorte = rCelda.recorteDeCaja(pat.bbox, ctmJ, nil)
			if ignorar {
				est.relleno, est.trazo = pat.colorBase, pat.colorBase
			}
			sub.ejecutarModo(contenido, recursos, est, ignorar)
		}
	}
	r.aplicarMuestrasCelda(dstCelda, wC, hC, pat, caja, mCopia, inv)
}

func (r *rasterizador) aplicarMuestrasCelda(
	celda *image.RGBA, wC, hC int, pat *patronPDF,
	caja image.Rectangle, mCopia *image.Alpha, inv matriz,
) {
	bx0, by0, dx, dy := pat.bbox[0], pat.bbox[1], pat.ancho, pat.alto
	r.ensuciar(caja)
	for y := caja.Min.Y; y < caja.Max.Y; y++ {
		py := (float64(y) + 0.5) / r.escala
		mRow := mCopia.PixOffset(caja.Min.X, y)
		dRow := r.dst.PixOffset(caja.Min.X, y)
		for ix := 0; ix < caja.Dx(); ix++ {
			cob := uint32(mCopia.Pix[mRow+ix])
			if cob == 0 {
				continue
			}
			px := (float64(caja.Min.X+ix) + 0.5) / r.escala
			uu := math.Mod(inv[0]*px+inv[2]*py+inv[4]-bx0, dx)
			if uu < 0 {
				uu += dx
			}
			vv := math.Mod(inv[1]*px+inv[3]*py+inv[5]-by0, dy)
			if vv < 0 {
				vv += dy
			}
			cx := min(int(uu/dx*float64(wC)), wC-1)
			cy := min(int(vv/dy*float64(hC)), hC-1)
			cOff := celda.PixOffset(cx, cy)
			sa := (uint32(celda.Pix[cOff+3])*cob + 127) / 255
			if sa == 0 {
				continue
			}
			sr := (uint32(celda.Pix[cOff])*cob + 127) / 255
			sg := (uint32(celda.Pix[cOff+1])*cob + 127) / 255
			sb := (uint32(celda.Pix[cOff+2])*cob + 127) / 255
			invA := 255 - sa
			o := dRow + ix*4
			r.dst.Pix[o] = uint8(min(sr+(uint32(r.dst.Pix[o])*invA+127)/255, 255))     //nolint:gosec // G115: acotado a 255
			r.dst.Pix[o+1] = uint8(min(sg+(uint32(r.dst.Pix[o+1])*invA+127)/255, 255)) //nolint:gosec // G115: acotado a 255
			r.dst.Pix[o+2] = uint8(min(sb+(uint32(r.dst.Pix[o+2])*invA+127)/255, 255)) //nolint:gosec // G115: acotado a 255
			r.dst.Pix[o+3] = uint8(min(sa+(uint32(r.dst.Pix[o+3])*invA+127)/255, 255)) //nolint:gosec // G115: acotado a 255
		}
	}
}

// rellenarArea pinta todo el recorte vigente, que es lo que pide el operador
// `sh`: un sombreado se extiende por el área de recorte entera.
func (r *rasterizador) rellenarArea(rc *recorteRaster, c color.NRGBA) {
	area := rc.area(r.pagina)
	if area.Empty() || c.A == 0 {
		return
	}
	r.ensuciar(area)
	if rc != nil && rc.mask != nil {
		sobreConMascara(r.dst, area, c, rc.mask, area.Min)
		return
	}
	draw.Draw(r.dst, area, image.NewUniform(c), image.Point{}, draw.Over)
}

// rellenarAreaCon es rellenarArea con un degradado en vez de un color.
func (r *rasterizador) rellenarAreaCon(rc *recorteRaster, g *degradadoRaster) {
	area := rc.area(r.pagina)
	if rc != nil && rc.mask != nil {
		r.pintarDegradado(g, area, rc.mask)
		return
	}
	r.pintarDegradado(g, area, nil)
}

// rellenarConDegradadoRegla es rellenar con un degradado en vez de un color.
func (r *rasterizador) rellenarConDegradadoRegla(subs [][]punto, g *degradadoRaster, rc *recorteRaster, parImpar bool) {
	caja := r.caja(subs, rc)
	if caja.Empty() {
		return
	}
	m := r.mascaraRegla(subs, caja, parImpar)
	if rc != nil && rc.mask != nil {
		multiplicarMascara(m, rc.mask)
	}
	r.pintarDegradado(g, caja, m)
}

// --- Texto --------------------------------------------------------------------

// dibujarTexto pinta los contornos de los glifos. Es el motivo entero de este
// fichero: lo que `oksvg` no sabe hacer y por lo que una factura salía sin cifras.
func (e *ejecucion) dibujarTexto(f *fuentePDF, glifos []glifo) {
	r := e.l.r
	if r == nil || e.estado.modoRender == 3 || e.estado.modoRender == 7 || e.estado.tamano == 0 {
		return
	}
	cara, upem := f.caraSfnt()
	if cara == nil || upem <= 0 {
		return
	}
	trm := matriz{e.estado.escalaH, 0, 0, 1, 0, e.estado.subida}.por(e.tm).por(e.estado.ctm)
	relleno := colorRaster(e.estado.relleno, e.estado.alfaRelleno)
	trm, s := f.estrecharGlifos(cara, upem, &r.buf, trm)
	saltarFuera := e.textoSoloRelleno()
	area := e.estado.recorte.area(r.pagina)
	desplazamiento := 0.0
	sitio := glifoEnSuSitio{cara: cara, upem: upem, trm: trm, estrecho: s, relleno: relleno, extendida: f.reservaExtendida()}
	if saltarFuera {
		sitio.area = &area
	}
	for _, g := range glifos {
		sitio.dx, sitio.dy = desplazamiento/s, 0
		if f.vertical {
			sitio.dx = -g.vx / 1000 * e.estado.tamano
			sitio.dy = desplazamiento - g.vy/1000*e.estado.tamano
		}
		e.dibujarGlifo(f, g, sitio)
		desplazamiento += e.avanceDeGlifo(f, g)
	}
}

// reservaExtendida dice si la letra entera va por la de reserva extendida: una ZapfDingbats,
// una Symbol o una CJK sin incrustar.
func (f *fuentePDF) reservaExtendida() bool {
	return f.reserva && (esZapfDingbatsNombre(f.nombreBase) || esSymbolNombre(f.nombreBase) || f.cjkSinIncrustar())
}

// glifoEnSuSitio es con qué y dónde se dibuja un glifo: la cara, la matriz del texto ya
// estrechada y el desplazamiento.
type glifoEnSuSitio struct {
	cara     *sfnt.Font
	upem     float64
	trm      matriz
	estrecho float64
	dx, dy   float64
	relleno  color.NRGBA
	// area, si no es nil, es lo que se pinta: un glifo que cae fuera no se lee.
	area *image.Rectangle
	// extendida: la letra entera va por la de reserva extendida.
	extendida bool
}

// dibujarGlifo pinta un glifo, o apunta su contorno para la letra del SVG (`capta`).
func (e *ejecucion) dibujarGlifo(f *fuentePDF, g glifo, s glifoEnSuSitio) {
	r := e.l.r
	if s.extendida {
		// Un código que Symbol o ZapfDingbats no definen no pinta nada: salía lo que diga ahí
		// WinAnsi, una «ž» o unas comillas.
		if f.dosBytes || !f.sinLetra(byte(g.codigo&0xFF)) {
			e.pintarGlifoReservaExtendida(f, g, s.trm, s.dx, s.dy, s.relleno)
		}
	} else if gid, ok := f.indiceDeGlifoRecordado(s.cara, &r.buf, g); ok {
		tg, dxg := conEstrechoDeGlifo(s.trm, s.dx, f.estrecharGlifo(s.cara, s.upem, &r.buf, gid, g.ancho, s.estrecho))
		dxg += f.desplazamientoGlifo(gid) * e.estado.tamano / s.upem
		var subs [][]punto
		var err error
		if s.area == nil || !r.glifoFueraDe(*s.area, r.cajaDeGlifo(s.cara, gid, s.upem), tg, dxg, s.dy, e.estado.tamano, s.upem) {
			subs, err = r.contornoOError(s.cara, gid, s.upem, tg, dxg, s.dy, e.estado.tamano)
		}
		switch {
		case len(subs) > 0:
			e.pintarGlifo(subs, s.relleno)
		case err != nil && !f.reserva:
			e.pintarGlifoIlegible(f, g, s.trm, s.dx, s.dy, s.relleno)
		}
	} else if f.reserva && !f.sinGlifoDeReserva(g.codigo) {
		e.pintarGlifoReservaExtendida(f, g, s.trm, s.dx, s.dy, s.relleno)
	}
}

// avanceDeGlifo es lo que el glifo adelanta la posición en el espacio de texto
// (§9.4.4): su anchura, o su altura en vertical, al tamaño, más Tc, y Tw en el
// espacio de un byte.
func (e *ejecucion) avanceDeGlifo(f *fuentePDF, g glifo) float64 {
	paso := g.ancho
	if f.vertical {
		paso = g.alto
	}
	a := paso/1000*e.estado.tamano + e.estado.espCar
	if g.esEspacioSimple {
		a += e.estado.espPal
	}
	return a
}

// textoSoloRelleno dice si el texto solo se rellena, y sin patrón: entonces no
// deja más rastro que lo que pinta dentro del área de recorte, y el glifo que
// cae fuera se puede saltar sin leerlo (`glifoFueraDe`).
func (e *ejecucion) textoSoloRelleno() bool {
	return (e.estado.modoRender == 0 || e.estado.modoRender == 4) && e.estado.patRelleno == nil
}

// pintarGlifo aplica el modo de render del texto (§9.3.6) al contorno ya
// transformado. El recorte de los modos 4-7 se acumula en `acumularRecorteTexto`
// y se aplica al cerrar `ET`.
func (e *ejecucion) pintarGlifo(subs [][]punto, relleno color.NRGBA) {
	r := e.l.r
	if r.capta != nil {
		r.captarPoligonos(subs)
		return
	}
	rellenar := func() {
		if e.estado.patRelleno != nil {
			r.pintarConPatron(e, subs, false, e.estado.patRelleno, e.estado.relleno, e.estado.alfaRelleno)
			return
		}
		r.rellenar(subs, relleno, e.estado.recorte)
	}
	switch e.estado.modoRender {
	case 1, 5:
		r.trazar(subs, e)
	case 2, 6:
		r.rellenarYTrazar(e, subs, rellenar)
	default:
		rellenar()
	}
}

func (e *ejecucion) reiniciarRecorteTexto() {
	e.hayClipTexto = false
	e.clipTextoSVG.Reset()
	e.clipTextoPts = nil
}

// acumularRecorteTexto añade los contornos de los glifos mostrados con `Tr` 4-7
// para intersectarlos con el recorte vigente al ejecutar `ET` (§9.3.6). El
// recorte es la unión de los glifos, como en PDFium: cada uno va orientado en
// el mismo sentido (orientarParaUnir) y en SVG en su propio trazado del
// clipPath, que SVG une.
func (e *ejecucion) acumularRecorteTexto(f *fuentePDF, glifos []glifo) {
	cara, upem := f.caraSfnt()
	if cara == nil || upem <= 0 {
		return
	}
	e.hayClipTexto = true
	trm := matriz{e.estado.escalaH, 0, 0, 1, 0, e.estado.subida}.por(e.tm).por(e.estado.ctm)
	var bufLocal sfnt.Buffer
	buf := &bufLocal
	if e.l.r != nil {
		buf = &e.l.r.buf
	}
	trm, s := f.estrecharGlifos(cara, upem, buf, trm)
	desplazamiento := 0.0
	for _, g := range glifos {
		dx, dy := desplazamiento/s, 0.0
		if f.vertical {
			dx = -g.vx / 1000 * e.estado.tamano
			dy = desplazamiento - g.vy/1000*e.estado.tamano
		}
		caraGlifo, upemGlifo, gid, ok := resolverContornoRecorte(f, cara, upem, buf, g)
		if ok {
			tg, dxg := trm, dx
			if caraGlifo == cara {
				tg, dxg = conEstrechoDeGlifo(trm, dx, f.estrecharGlifo(cara, upem, buf, gid, g.ancho, s))
				dxg += f.desplazamientoGlifo(gid) * e.estado.tamano / upem
			}
			if e.l.r != nil {
				e.clipTextoPts = append(e.clipTextoPts,
					orientarParaUnir(e.l.r.contorno(caraGlifo, gid, upemGlifo, tg, dxg, dy, e.estado.tamano))...)
			}
			if !e.l.soloRaster {
				var d strings.Builder
				escribirContornoSVG(&d, caraGlifo, buf, gid, upemGlifo, tg, dxg, dy, e.estado.tamano)
				if d.Len() > 0 {
					e.clipTextoSVG.WriteString(`<path d="` + d.String() + `"/>`)
				}
			}
		}
		desplazamiento += e.avanceDeGlifo(f, g)
	}
}

// orientarParaUnir da la vuelta a los contornos de un glifo si su área con
// signo es negativa, para que todos los glifos de un recorte de texto giren en
// el mismo sentido y el devanado distinto de cero dé su unión. Una TrueType
// dibuja el contorno exterior en un sentido y una CFF en el otro: juntos, donde
// se solapaban una «B» de Times (Liberation Serif) y un «8» de Helvetica (TeX
// Gyre Heros) los devanados se anulaban y el recorte quedaba hueco
// (OverlappingGlyphClipping.pdf de pdf-differences). Un texto reflejado cambia
// de sentido igual, por eso se mira ya en la página.
func orientarParaUnir(subs [][]punto) [][]punto {
	area := 0.0
	for _, sub := range subs {
		for i := range sub {
			a, b := sub[i], sub[(i+1)%len(sub)]
			area += float64(a.x)*float64(b.y) - float64(b.x)*float64(a.y)
		}
	}
	if area < 0 {
		for _, sub := range subs {
			slices.Reverse(sub)
		}
	}
	return subs
}

func resolverContornoRecorte(
	f *fuentePDF, cara *sfnt.Font, upem float64, buf *sfnt.Buffer, g glifo,
) (*sfnt.Font, float64, sfnt.GlyphIndex, bool) {
	if gid, ok := f.indiceDeGlifo(cara, buf, g); ok {
		return cara, upem, gid, true
	}
	if !f.reserva || f.sinGlifoDeReserva(g.codigo) {
		return nil, 0, 0, false
	}
	uni := primeraRuna(g.texto)
	if uni <= ' ' {
		return nil, 0, 0, false
	}
	pila := pdffuente.Pila(f.negrita, f.italica)
	for _, p := range slices.Backward(pila) {
		caraExt := p.SFNT()
		if caraExt == nil {
			continue
		}
		if gid, err := caraExt.GlyphIndex(buf, uni); err == nil && gid != 0 {
			return caraExt, float64(caraExt.UnitsPerEm()), gid, true
		}
	}
	return nil, 0, 0, false
}

func escribirContornoSVG(
	b *strings.Builder, cara *sfnt.Font, buf *sfnt.Buffer, gid sfnt.GlyphIndex,
	upem float64, trm matriz, dx, dy, tamano float64,
) {
	segs, err := cara.LoadGlyph(buf, gid, fixed.Int26_6(int32(upem)<<6), nil)
	if err != nil || len(segs) == 0 {
		return
	}
	k := tamano / upem / 64
	pt := func(fx, fy fixed.Int26_6) (float64, float64) {
		lx, ly := dx+float64(fx)*k, dy-float64(fy)*k
		return trm[0]*lx + trm[2]*ly + trm[4], trm[1]*lx + trm[3]*ly + trm[5]
	}
	abierto := false
	for _, s := range segs {
		switch s.Op {
		case sfnt.SegmentOpMoveTo:
			if abierto {
				b.WriteByte('Z')
			}
			x0, y0 := pt(s.Args[0].X, s.Args[0].Y)
			b.WriteString("M" + num(x0) + " " + num(y0))
			abierto = true
		case sfnt.SegmentOpLineTo:
			x0, y0 := pt(s.Args[0].X, s.Args[0].Y)
			b.WriteString("L" + num(x0) + " " + num(y0))
		case sfnt.SegmentOpQuadTo:
			x0, y0 := pt(s.Args[0].X, s.Args[0].Y)
			x1, y1 := pt(s.Args[1].X, s.Args[1].Y)
			b.WriteString("Q" + num(x0) + " " + num(y0) + " " + num(x1) + " " + num(y1))
		case sfnt.SegmentOpCubeTo:
			x0, y0 := pt(s.Args[0].X, s.Args[0].Y)
			x1, y1 := pt(s.Args[1].X, s.Args[1].Y)
			x2, y2 := pt(s.Args[2].X, s.Args[2].Y)
			b.WriteString("C" + num(x0) + " " + num(y0) + " " + num(x1) + " " + num(y1) + " " + num(x2) + " " + num(y2))
		}
	}
	if abierto {
		b.WriteByte('Z')
	}
}

func (e *ejecucion) aplicarRecorteTexto() {
	if !e.hayClipTexto {
		return
	}
	dClip := e.clipTextoSVG.String()
	pts := e.clipTextoPts
	e.reiniciarRecorteTexto()

	if e.l.r != nil {
		e.estado.recorte = e.l.r.nuevoRecorte(pts, e.estado.recorte, false)
	}
	if !e.l.soloRaster {
		id := e.l.id("rec")
		if dClip == "" {
			e.l.defsEscribir(`<clipPath id="` + id + `"/>`)
		} else {
			e.l.defsEscribir(`<clipPath id="` + id + `">` + dClip + `</clipPath>`)
		}
		e.abrirGrupo(`<g clip-path="url(#` + id + `)">`)
	}
}

// contorno saca los segmentos del glifo y los lleva a píxeles. `sfnt` los
// devuelve con la Y hacia ABAJO y el espacio de glifo de PDF la tiene hacia
// arriba: sin ese volteo, el texto sale reflejado.
func (r *rasterizador) contorno(
	cara *sfnt.Font, gid sfnt.GlyphIndex, upem float64, trm matriz, dx, dy, tamano float64,
) [][]punto {
	subs, _ := r.contornoOError(cara, gid, upem, trm, dx, dy, tamano)
	return subs
}

// contornoOError es contorno con el error de leer el glifo: un glifo vacío (el
// espacio) no lo da, uno con los datos rotos sí.
func (r *rasterizador) contornoOError(
	cara *sfnt.Font, gid sfnt.GlyphIndex, upem float64, trm matriz, dx, dy, tamano float64,
) ([][]punto, error) {
	segs, err := cara.LoadGlyph(&r.buf, gid, fixed.Int26_6(int32(upem)<<6), nil)
	if err != nil || len(segs) == 0 {
		return nil, err
	}
	k := tamano / upem / 64
	return r.contornoDeSegmentos(segs, trm, func(x, y fixed.Int26_6) (float64, float64) {
		return dx + float64(x)*k, dy - float64(y)*k
	}), nil
}

// pintarGlifoIlegible pinta con la letra de reserva un glifo cuyos datos no se
// pueden leer en la tipografía incrustada, en vez de dejar su hueco. En la
// TrueType de bug1050040.pdf (pdf.js) falta un byte dentro de `glyf` y la «g»
// no se lee: salía «Bu 1050040». PDFium pinta la letra.
func (e *ejecucion) pintarGlifoIlegible(f *fuentePDF, g glifo, trm matriz, dx, dy float64, relleno color.NRGBA) {
	uni := primeraRuna(g.texto)
	if uni <= ' ' {
		return
	}
	r := e.l.r
	reserva := f.caraDeReserva()
	if gid, err := reserva.GlyphIndex(&r.buf, uni); err == nil && gid != 0 {
		upem := float64(reserva.UnitsPerEm())
		if subs := r.contorno(reserva, gid, upem, trm, dx, dy, e.estado.tamano); len(subs) > 0 {
			e.pintarGlifo(subs, relleno)
			return
		}
	}
	e.pintarGlifoReservaExtendida(f, g, trm, dx, dy, relleno)
}

// contornoDeSegmentos aplana los segmentos de un glifo; local lleva cada punto
// del glifo (con la y hacia abajo, como los da sfnt) al espacio de texto.
func (r *rasterizador) contornoDeSegmentos(
	segs []sfnt.Segment, trm matriz, local func(x, y fixed.Int26_6) (float64, float64),
) [][]punto {
	if r.capta != nil {
		r.captarSegmentos(segs, trm, local)
		return [][]punto{nil} // hay contorno, y ya está apuntado
	}
	var subs [][]punto
	var act []punto
	for _, s := range segs {
		switch s.Op {
		case sfnt.SegmentOpMoveTo:
			if len(act) > 1 {
				subs = append(subs, act)
			}
			x, y := local(s.Args[0].X, s.Args[0].Y)
			act = []punto{r.punto(trm, x, y)}
		case sfnt.SegmentOpLineTo:
			x, y := local(s.Args[0].X, s.Args[0].Y)
			act = append(act, r.punto(trm, x, y))
		case sfnt.SegmentOpQuadTo:
			act = r.cuadratica(act, trm, local, s)
		case sfnt.SegmentOpCubeTo:
			if len(act) == 0 {
				continue
			}
			x1, y1 := local(s.Args[0].X, s.Args[0].Y)
			x2, y2 := local(s.Args[1].X, s.Args[1].Y)
			x3, y3 := local(s.Args[2].X, s.Args[2].Y)
			act = append(act, aplanarCubica(act[len(act)-1],
				r.punto(trm, x1, y1), r.punto(trm, x2, y2), r.punto(trm, x3, y3))...)
		}
	}
	if len(act) > 1 {
		subs = append(subs, act)
	}
	return subs
}

// cuadratica eleva la curva de segundo grado a una de tercero, que es exacto, en
// vez de escribir un segundo aplanador.
func (r *rasterizador) cuadratica(
	act []punto, trm matriz, local func(x, y fixed.Int26_6) (float64, float64), s sfnt.Segment,
) []punto {
	if len(act) == 0 {
		return act
	}
	cx, cy := local(s.Args[0].X, s.Args[0].Y)
	fx, fy := local(s.Args[1].X, s.Args[1].Y)
	p0 := act[len(act)-1]
	c := r.punto(trm, cx, cy)
	p3 := r.punto(trm, fx, fy)
	p1 := punto{p0.x + 2.0/3.0*(c.x-p0.x), p0.y + 2.0/3.0*(c.y-p0.y)}
	p2 := punto{p3.x + 2.0/3.0*(c.x-p3.x), p3.y + 2.0/3.0*(c.y-p3.y)}
	return append(act, aplanarCubica(p0, p1, p2, p3)...)
}

// --- Tipografías ---------------------------------------------------------------

// caraSfnt devuelve la tipografía con la que dibujar, parseada una sola vez por
// documento. Es LA MISMA que el SVG incrusta en su `@font-face`, cmap
// reconstruida incluida: un Identity-H de InDesign se dibuja con su tipo, no con
// un sustituto.
func (f *fuentePDF) caraSfnt() (*sfnt.Font, float64) {
	if !f.caraLista {
		f.caraLista = true
		f.cargarCaraSfnt()
	}
	if f.cara == nil {
		return nil, 0
	}
	return f.cara, float64(f.cara.UnitsPerEm())
}

func (f *fuentePDF) cargarCaraSfnt() {
	if len(f.programa) > 0 {
		if f.crudo == nil && !f.yaEnvueltaCFF && !f.dosBytes {
			if limpia, ok := normalizarSfnt(f.programa, f.nombreBase); ok {
				f.crudo = leerTablasCrudasSfnt(limpia)
			}
		}
		cara, err := sfnt.Parse(f.programa)
		if err != nil {
			saneada := f.repararProgramaParaSfnt(f.programa)
			cara, err = sfnt.Parse(saneada)
			if err == nil {
				f.programa = saneada
			}
		}
		if err == nil {
			f.cara = cara
			f.cmapUnicode = tieneCmapUnicode(f.programa)
			f.cmapMacRoman = tieneCmapMacRoman(f.programa)
			return
		}
	}
	// Sin tipografía utilizable —no incrustada, Type1 antiguo, CFF suelto—
	// se dibuja con la de reserva y CADA GLIFO EN SU SITIO: el avance lo
	// manda el PDF, así que la línea no se descuadra aunque la letra sea
	// otra. Es la misma degradación que el SVG hace con `familiaSustituta`.
	// Antes, la fuente del sistema que el PDF nombra, si la hay.
	if f.usarCaraSistema() {
		return
	}
	f.cara, f.reserva = f.caraDeReserva(), true
}

func (f *fuentePDF) repararProgramaParaSfnt(programa []byte) []byte {
	saneada := f.completarMetadatosTTF(programa)
	if !f.dosBytes {
		if p, ok := f.cmapSimpleParaTexto(saneada); ok {
			return p
		}
		return saneada
	}
	if p, ok := f.reescribirCmapCompuesta(saneada, 0); ok {
		return p
	}
	return saneada
}

// indiceDeGlifo resuelve qué contorno dibujar para un código del PDF.
func (f *fuentePDF) indiceDeGlifo(cara *sfnt.Font, buf *sfnt.Buffer, g glifo) (sfnt.GlyphIndex, bool) {
	if f.delSistema {
		return f.indiceDeGlifoSistema(cara, buf, g)
	}
	if !f.reserva {
		if f.dosBytes {
			return f.indiceGlifoCompuesto(cara, g.codigo)
		}
		if gid, ok := f.indiceGlifoSimpleDirecto(cara, g); ok {
			return gid, true
		}
	}
	// Fuente simple (§9.6.6.4) o de reserva.
	uni, codigo := primeraRuna(g.texto), rune(g.codigo&0xFF)
	orden := [3]rune{uni, 0xF000 + codigo, codigo}
	if !f.cmapUnicode && !f.cmapMacRoman {
		orden = [3]rune{0xF000 + codigo, codigo, uni}
	}
	if f.simbolica {
		orden = [3]rune{0xF000 + codigo, codigo}
	}
	if f.reserva {
		// Lo que se dibuja lo dice la codificación, no /ToUnicode, que solo
		// sirve para sacar el texto: issue4934.pdf lleva «AaBbCc» en WinAnsi y
		// una /ToUnicode que lo da todo en minúsculas.
		orden = [3]rune{uni}
		if f.sinGlifoDeReserva(g.codigo) {
			return 0, false
		}
		if r := f.runaDeCodificacion(byte(codigo)); r != 0 && !f.dosBytes {
			orden = [3]rune{r, uni}
		}
	}
	for _, r := range orden {
		if r == 0 {
			continue
		}
		if x, err := cara.GlyphIndex(buf, r); err == nil && x != 0 {
			return x, true
		}
	}
	return 0, false
}

// glifoResuelto es lo que indiceDeGlifo dio para un código de una fuente
// simple, con la cara y el texto con que se preguntó.
type glifoResuelto struct {
	cara  *sfnt.Font
	texto string
	gid   sfnt.GlyphIndex
	ok    bool
}

// indiceDeGlifoRecordado es indiceDeGlifo, que en una fuente simple depende
// solo del código, de su texto y de la cara: la respuesta se guarda por código
// y se da mientras se pregunte con la misma cara y el mismo texto. Un párrafo
// repite pocas letras muchas veces, y con una fuente sin incrustar cada una
// era buscar su carácter en la codificación y en la tabla `cmap` de la cara.
func (f *fuentePDF) indiceDeGlifoRecordado(cara *sfnt.Font, buf *sfnt.Buffer, g glifo) (sfnt.GlyphIndex, bool) {
	if f.dosBytes || g.codigo > 0xFF {
		return f.indiceDeGlifo(cara, buf, g)
	}
	if f.resueltos == nil {
		f.resueltos = new([256]glifoResuelto)
	}
	r := &f.resueltos[g.codigo]
	if r.cara != cara || r.texto != g.texto {
		gid, ok := f.indiceDeGlifo(cara, buf, g)
		*r = glifoResuelto{cara: cara, texto: g.texto, gid: gid, ok: ok}
	}
	return r.gid, r.ok
}

func (f *fuentePDF) indiceGlifoCompuesto(cara *sfnt.Font, codigo uint32) (sfnt.GlyphIndex, bool) {
	// Identity-H: el código ES el índice de glifo, salvo que /CIDToGIDMap traiga
	// una tabla que diga otra cosa.
	gid, ok := f.gidDeCID(codigo)
	if !ok || int(gid) >= cara.NumGlyphs() {
		return 0, false
	}
	return sfnt.GlyphIndex(gid), true
}

func (f *fuentePDF) indiceGlifoSimpleDirecto(cara *sfnt.Font, g glifo) (sfnt.GlyphIndex, bool) {
	c := byte(g.codigo & 0xFF)
	if gid := f.simpleGid[c]; gid != 0 && int(gid) < cara.NumGlyphs() {
		return sfnt.GlyphIndex(gid), true
	}
	if f.crudo != nil {
		if gid, ok := f.resolverGlifoSimple(f.crudo, g); ok && gid != 0 && int(gid) < cara.NumGlyphs() {
			return sfnt.GlyphIndex(gid), true
		}
	}
	return 0, false
}

// tieneCmapUnicode dice si la tipografía trae una subtabla `cmap` indexada por
// Unicode —(0,*), (3,1) o (3,10)— o solo las que se indexan por código.
func tieneCmapUnicode(b []byte) bool {
	return hayCmap(b, func(pid, psid int) bool {
		return pid == 0 || (pid == 3 && (psid == 1 || psid == 10))
	})
}

// tieneCmapMacRoman reconoce la CMap Macintosh Roman (1,0). Aunque no sea
// Unicode, sfnt la consulta por carácter y no por el código interno del PDF.
// Un subconjunto de Word puede asignar el código 0x50 a «e»: buscar primero
// 0x50 como 'P' dibujaría una letra válida, pero equivocada.
func tieneCmapMacRoman(b []byte) bool {
	return hayCmap(b, func(pid, psid int) bool { return pid == 1 && psid == 0 })
}

func hayCmap(b []byte, coincide func(pid, psid int) bool) bool {
	be := func(i int) int {
		if i+2 > len(b) {
			return 0
		}
		return int(b[i])<<8 | int(b[i+1])
	}
	for i := 0; i < be(4) && 12+16*i+12 <= len(b); i++ {
		e := 12 + 16*i
		if string(b[e:e+4]) != "cmap" {
			continue
		}
		off := be(e+8)<<16 | be(e+10)
		for j := 0; j < be(off+2); j++ {
			pid, psid := be(off+4+8*j), be(off+6+8*j)
			if coincide(pid, psid) {
				return true
			}
		}
	}
	return false
}

func primeraRuna(s string) rune {
	for _, r := range s {
		return r
	}
	return 0
}

// caraDeReserva es la letra con la que se pinta una fuente que no se puede usar
// (no incrustada, o con un programa ilegible). Son TeX Gyre Heros, Liberation
// Serif y TeX Gyre Cursor (`pdffuente`), con las métricas de Helvetica, de Times y
// de Courier: lo que ponen Poppler con fontconfig y Foxit con las suyas. Antes eran
// las Go Fonts, de otro dibujo y otra anchura: un PDF en Times-Roman sin
// incrustar salía entero en palo seco, y uno en Courier con la Go Mono, de remate
// grueso, donde PDFium, Foxit y Acrobat ponen una Courier de trazo fino. El palo
// seco fue la Liberation Sans hasta 2026-12-21, que es una Arial: la «1» de 535
// puntos de zineTest.pdf (pdfcpu) salía con pie, y PDFium pinta Helvetica, Arial y
// las demás sin incrustar con su Helvetica, sin pie y de mayúsculas más altas. La
// que se llama Liberation Sans sigue saliendo con ella, que es la que se pide: la
// nombran los formularios de LibreOffice y lo que el lector redibuja con letras
// que WinAnsi no tiene (letraParaRedibujar).
func (f *fuentePDF) caraDeReserva() *sfnt.Font {
	switch {
	case f.familia == familiaCSSMono:
		return pdffuente.Mono(f.negrita, f.italica)
	case f.familia == familiaCSSSerif:
		return pdffuente.Serif(f.negrita, f.italica).SFNT()
	case esLiberationSans(f.nombreBase):
		return pdffuente.Pila(f.negrita, f.italica)[1].SFNT()
	}
	return pdffuente.Sans(f.negrita, f.italica)
}

// esLiberationSans dice si el nombre es el de la Liberation Sans, en cualquier
// estilo y con o sin etiqueta de subconjunto.
func esLiberationSans(nombreBase string) bool {
	if esSubconjunto(nombreBase) {
		nombreBase = nombreBase[7:]
	}
	return strings.HasPrefix(claveNombreFuente(nombreBase), "liberationsans")
}

// Topes del estrechamiento de una cara de reserva (escalaReserva). Por encima
// de umbralEstrechar la diferencia no se ve; por debajo de minimoEstrechar las
// anchuras del PDF no son las de ninguna letra y estrechar más ya no ayuda.
const (
	umbralEstrechar = 0.95
	minimoEstrechar = 0.5
)

// estrecharGlifos da la matriz con la que dibujar cada glifo y la escala
// horizontal que aplica: el desplazamiento del glifo se divide por ella para
// que el estrechamiento no mueva su origen, solo su dibujo.
func (f *fuentePDF) estrecharGlifos(cara *sfnt.Font, upem float64, buf *sfnt.Buffer, trm matriz) (matriz, float64) {
	s := f.escalaReserva(cara, upem, buf)
	if s == 1 {
		return trm, 1
	}
	return matriz{s, 0, 0, 1, 0, 0}.por(trm), s
}

// escalaReserva es cuánto se estrecha la letra de reserva para que quepa en las
// anchuras del PDF. Una Arial Narrow sin incrustar se pintaba con la Liberation
// Sans, que es la Arial ancha: cada glifo en su sitio, pero montado sobre el
// siguiente (bug1671312_ArialNarrow.pdf de pdf.js). PDFium y Acrobat pintan
// letras estrechas. Se compara, letra a letra, la anchura del PDF con el avance
// de la cara, y la mediana dice cuánto: una sola anchura rara no la mueve.
// Solo se estrecha, nunca se ensancha: una letra más estrecha que su hueco no
// tapa a nadie.
func (f *fuentePDF) escalaReserva(cara *sfnt.Font, upem float64, buf *sfnt.Buffer) float64 {
	if f.estrecharLista {
		return f.estrechar
	}
	f.estrecharLista, f.estrechar = true, 1
	if !f.estrechable() {
		return 1
	}
	f.ajustarGlifos = !f.delSistema && !esEstandarOAlias(f.nombreBase)
	var razones []float64
	for c, w := range f.anchos {
		if c > 0xFF || w <= 0 {
			continue
		}
		r := f.runaDeCodificacion(byte(c))
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			continue
		}
		gid, err := cara.GlyphIndex(buf, r)
		if err != nil || gid == 0 {
			continue
		}
		avance, err := cara.GlyphAdvance(buf, gid, fixed.Int26_6(int32(upem)<<6), font.HintingNone)
		if err != nil || avance <= 0 {
			continue
		}
		razones = append(razones, w/1000/(float64(avance)/64/upem))
	}
	if len(razones) < 5 {
		return 1
	}
	slices.Sort(razones)
	if m := razones[len(razones)/2]; m < umbralEstrechar {
		f.estrechar = max(m, minimoEstrechar)
	}
	return f.estrechar
}

// estrechable dice si la cara de reserva se puede estrechar a las anchuras del
// PDF: no en CID, ni en vertical, ni en una simbólica o la ZapfDingbats, cuyos
// dibujos no son los de las letras que la reserva pone en su lugar.
func (f *fuentePDF) estrechable() bool {
	return f.reserva && !f.dosBytes && !f.vertical && !f.simbolica && !esZapfDingbatsNombre(f.nombreBase) && !esSymbolNombre(f.nombreBase)
}

// minimoEstrecharGlifo es lo más que se estrecha una letra suelta: lo que
// PDFium, con su sustituta multiple master, deja a una «W» de Helvetica. Y
// maximoEnsancharGlifo, lo más que se ensancha una que no llena su hueco: en
// PDFium la «n», la «e», la «A» y el guion paran entre 1,4 y 1,6 veces su
// anchura, la «t» sigue hasta 2,3 y la «i», la «l» y la «j» no crecen, porque
// el multiple master no estira el asta, solo las panzas y los travesaños. Por
// eso no se ensancha una letra de menos de anchoMinimoEnsanchar.
const (
	minimoEstrecharGlifo = 0.4
	maximoEnsancharGlifo = 1.6
	anchoMinimoEnsanchar = 250
)

// estrecharGlifo es cuánto más se estrecha una letra de la cara de reserva que,
// ya estrechada la fuente entera con s (escalaReserva), sigue sin caber en su
// anchura del PDF. La mediana no ve una fuente de pocas letras, ni la letra que
// en el original es más estrecha que el resto: en pattern_text_non_embedded_font.pdf
// de pdf.js la «W» mide 400 y la de reserva 944, y cada una se montaba sobre la
// siguiente. Es lo que hacen Acrobat, Foxit y PDFium con su sustituta multiple
// master y pdf.js con la que pone: la letra se ajusta a su hueco. Y en el otro
// sentido, la que no lo llena se ensancha, con su tope: con una LucidaSans-Demi
// sin incrustar (issue9291.pdf), cuyo guion mide 639, el de la Liberation Sans
// se quedaba pegado a la letra de delante. Solo cuando la fuente no es una de las estándar ni la
// del sistema con su nombre, que es cuando PDFium usa esa sustituta: con
// «Helvetica,Bold» pinta su Helvetica tal cual, y en bug1671312_reduced.pdf,
// cuyos /Widths retocados en Acrobat dan 326 a la «s», la «s» es la de siempre.
func (f *fuentePDF) estrecharGlifo(cara *sfnt.Font, upem float64, buf *sfnt.Buffer, gid sfnt.GlyphIndex, ancho, s float64) float64 {
	if !f.ajustarGlifos || ancho <= 0 || s <= 0 {
		return 1
	}
	avance, err := cara.GlyphAdvance(buf, gid, fixed.Int26_6(int32(upem)<<6), font.HintingNone)
	if err != nil || avance <= 0 {
		return 1
	}
	natural := float64(avance) / 64 / upem * 1000 * s
	switch {
	case ancho < natural*umbralEstrechar:
		return min(1, max(ancho/natural, minimoEstrecharGlifo/s))
	case ancho > natural/umbralEstrechar && natural >= anchoMinimoEnsanchar:
		return min(ancho/natural, maximoEnsancharGlifo)
	}
	return 1
}

// desplazamientoGlifo es lo que se mueve en horizontal el contorno del glifo
// gid, en unidades de la tipografía, para que quede donde lo pone `hmtx` de la
// TrueType incrustada (desplazamientosLSB); 0 si se pinta con la de reserva,
// que no es la de esa tabla.
func (f *fuentePDF) desplazamientoGlifo(gid sfnt.GlyphIndex) float64 {
	if f.reserva || f.desplLSB == nil {
		return 0
	}
	return float64(f.desplLSB[uint16(gid)])
}

// conEstrechoDeGlifo devuelve la matriz y el desplazamiento con los que dibujar
// un glifo que estrecharGlifo estrecha sg: como en estrecharGlifos, el
// desplazamiento se divide para que el origen no se mueva.
func conEstrechoDeGlifo(trm matriz, dx, sg float64) (matriz, float64) {
	if sg == 1 {
		return trm, dx
	}
	return matriz{sg, 0, 0, 1, 0, 0}.por(trm), dx / sg
}

// sinGlifoDeReserva dice si la sustituta de una fuente sin incrustar no debe
// pintar nada en el código: su codificación no le da carácter (sinLetra). El
// 0x95 de una Helvetica sin /Encoding es la estándar, que no lo define, y ni
// PDFium ni Poppler pintan ahí la viñeta de WinAnsi ni lo que diga /ToUnicode.
// Las simbólicas y las del sistema se quedan como estaban: una Wingdings sin
// /Encoding se lee por código, no por la estándar.
func (f *fuentePDF) sinGlifoDeReserva(codigo uint32) bool {
	return f.reserva && !f.delSistema && !f.dosBytes && !f.simbolica && f.sinLetra(byte(codigo&0xFF))
}

// pintarGlifoReservaExtendida cubre en la salida PNG los caracteres que la letra
// de reserva no trae (griego de Symbol, cirílico, operadores matemáticos y ZapfDingbats),
// apoyándose primero en Liberation Sans (`pdffuente.Pila`), después en las letras
// CJK del sistema (pdffuentescjk.go) y por último en trazos geométricos para los
// símbolos de Dingbats.
func (e *ejecucion) pintarGlifoReservaExtendida(
	f *fuentePDF, g glifo, trm matriz, dx, dy float64, relleno color.NRGBA,
) {
	uni := primeraRuna(g.texto)
	if uni <= ' ' {
		return
	}
	r := e.l.r
	if codigo, ok := f.codigoDeSymbol(g); ok && esSymbolNombre(f.nombreBase) {
		if subs := r.contornoSymbol(codigo, trm, dx, dy, e.estado.tamano); len(subs) > 0 {
			e.pintarGlifo(subs, relleno)
			return
		}
	}
	if esZapfDingbatsNombre(f.nombreBase) {
		if subs := r.contornoDingbat(uni, trm, dx, dy, e.estado.tamano); len(subs) > 0 {
			e.pintarGlifo(subs, relleno)
			return
		}
	}
	if f.cjkSinIncrustar() && e.pintarGlifoCJK(f, f.coleccion, uni, g.ancho, trm, dx, dy, relleno) {
		return
	}
	if e.pintarGlifoEnPila(f, uni, trm, dx, dy, relleno) {
		return
	}
	if esRunaCJK(uni) && e.pintarGlifoCJK(f, coleccionParaCJK(f, uni), uni, 0, trm, dx, dy, relleno) {
		return
	}
	if subs := r.contornoDingbatReserva(uni, trm, dx, dy, e.estado.tamano); len(subs) > 0 {
		e.pintarGlifo(subs, relleno)
		return
	}
	if cara, gid := caraSistemaConRuna(uni); cara != nil {
		r.deSistema = true
		if subs := r.contorno(cara, gid, float64(cara.UnitsPerEm()), trm, dx, dy, e.estado.tamano); len(subs) > 0 {
			e.pintarGlifo(subs, relleno)
			return
		}
	}
	if e.l.soloRaster {
		if subs := r.contornoSignoReserva(uni, trm, dx, dy, e.estado.tamano); len(subs) > 0 {
			e.pintarGlifo(subs, relleno)
		}
	}
}

func (e *ejecucion) pintarGlifoEnPila(
	f *fuentePDF, uni rune, trm matriz, dx, dy float64, relleno color.NRGBA,
) bool {
	r := e.l.r
	for _, p := range slices.Backward(pdffuente.Pila(f.negrita, f.italica)) {
		caraExt := p.SFNT()
		if caraExt == nil {
			continue
		}
		if gid, err := caraExt.GlyphIndex(&r.buf, uni); err == nil && gid != 0 {
			if subs := r.contorno(caraExt, gid, float64(caraExt.UnitsPerEm()), trm, dx, dy, e.estado.tamano); len(subs) > 0 {
				e.pintarGlifo(subs, relleno)
				return true
			}
		}
	}
	return false
}

// cjkSinIncrustar dice si es una compuesta de una colección de Adobe
// (japonesa, china o coreana) sin programa ni letra del sistema de su nombre.
// PDFium la pinta entera con la letra CJK del sistema, también el ASCII y
// los signos de ancho completo: «（一）» y «……» de XiaoBiaoSong.pdf salían
// con la Liberation, estrechos, y «11Ab» encogido a medio cuadratín.
func (f *fuentePDF) cjkSinIncrustar() bool {
	return f.reserva && !f.delSistema && f.dosBytes && f.coleccion != ""
}

// pintarGlifoCJK pinta el carácter con la primera letra CJK del sistema de la
// colección que lo tenga, con su forma vertical si la fuente escribe en
// vertical, y dice si lo ha pintado. Con `ancho` (la anchura del PDF), el
// carácter horizontal que es más estrecho que ella va en medio de su hueco,
// como en PDFium: la «U» de medio cuadratín que STSong-Light pone en un CID
// de uno entero (perf_text_cjk_nonembedded.pdf) o el «Hello Tika» de
// PDFBOX-6249-cns1-nonembedded-latin.pdf, con /DW 1000, salían pegados a la
// izquierda de su hueco.
func (e *ejecucion) pintarGlifoCJK(
	f *fuentePDF, coleccion string, uni rune, ancho float64, trm matriz, dx, dy float64, relleno color.NRGBA,
) bool {
	r := e.l.r
	for _, letra := range carasCJK(coleccion) {
		caraExt := letra.cara
		gid, err := caraExt.GlyphIndex(&r.buf, uni)
		if err != nil || gid == 0 {
			continue
		}
		if v, ok := letra.verticales[gid]; ok && f.vertical && int(v) < caraExt.NumGlyphs() {
			gid = v
		}
		r.deSistema = true
		upem := float64(caraExt.UnitsPerEm())
		if subs := r.contorno(caraExt, gid, upem, trm, dx+e.centradoCJK(caraExt, gid, upem, ancho, f.vertical), dy, e.estado.tamano); len(subs) > 0 {
			e.pintarGlifo(subs, relleno)
			return true
		}
	}
	return false
}

// centradoCJK es cuánto se corre un glifo horizontal más estrecho que su
// anchura del PDF para quedar en medio de su hueco.
func (e *ejecucion) centradoCJK(cara *sfnt.Font, gid sfnt.GlyphIndex, upem, ancho float64, vertical bool) float64 {
	if vertical || ancho <= 0 {
		return 0
	}
	avance, err := cara.GlyphAdvance(&e.l.r.buf, gid, fixed.Int26_6(int32(upem)<<6), font.HintingNone)
	if err != nil || avance <= 0 {
		return 0
	}
	if natural := float64(avance) / 64 / upem * 1000; natural < ancho {
		return (ancho - natural) / 2 / 1000 * e.estado.tamano
	}
	return 0
}

func esZapfDingbatsNombre(nombre string) bool {
	n := strings.ToLower(nombre)
	return strings.Contains(n, "zapf") || strings.Contains(n, "dingbat")
}

// contornoDingbat es un símbolo de ZapfDingbats sin incrustar: dibujado a mano
// si se parece más a PDFium, si no el de DejaVu en su caja, y si no lo tiene
// ninguno, una forma genérica.
func (r *rasterizador) contornoDingbat(uni rune, trm matriz, dx, dy, tamano float64) [][]punto {
	if subs := r.contornoDingbatAjustado(uni, trm, dx, dy, tamano); len(subs) > 0 {
		return subs
	}
	if subs := r.contornoDingbatDejaVu(uni, trm, dx, dy, tamano); len(subs) > 0 {
		return subs
	}
	return r.contornoDingbatReserva(uni, trm, dx, dy, tamano)
}

// contornoDingbatAjustado son los símbolos dibujados a mano sobre el pintado de
// PDFium, que se le parecen más que los de DejaVu: los palos de la baraja y el
// ✔ de las casillas de Acrobat. Medido con los 201 códigos a 500 pt, los palos
// coinciden con PDFium en 0,93 a 0,96 de los píxeles y con DejaVu en 0,58 a
// 0,86; ✔, en 0,72 y 0,63. El resto de lo dibujado a mano (✓, ✗, ✘, ■, ▲, las
// flechas, las estrellas y los discos genéricos) pierde frente a DejaVu, a
// veces por mucho (◗ de 0 a 0,99, ✘ de 0,42 a 0,94), o gana por dibujar otro
// símbolo: una estrella de cinco puntas donde va el asterisco de ocho brazos ✳.
func (r *rasterizador) contornoDingbatAjustado(uni rune, trm matriz, dx, dy, tamano float64) [][]punto {
	switch uni {
	case '✔', '♠', '♥', '♦', '♣':
		forma, _ := dingbatFijo(uni, func(u, v float64) punto {
			return r.punto(trm, dx+u*tamano, dy+v*tamano)
		})
		return forma
	}
	return nil
}

func (r *rasterizador) contornoDingbatReserva(uni rune, trm matriz, dx, dy, tamano float64) [][]punto {
	pt := func(u, v float64) punto {
		return r.punto(trm, dx+u*tamano, dy+v*tamano)
	}
	if forma, ok := dingbatFijo(uni, pt); ok {
		return forma
	}
	if esDiscoDingbat(uni) {
		return [][]punto{discoDingbat(pt)}
	}
	if esEstrellaDingbat(uni) {
		return [][]punto{estrellaDingbat(pt)}
	}
	if uni >= 0x2701 && uni <= 0x27BF {
		return [][]punto{{pt(0.14, 0.16), pt(0.66, 0.16), pt(0.66, 0.62), pt(0.14, 0.62)}}
	}
	return nil
}

func dingbatFijo(uni rune, pt func(u, v float64) punto) ([][]punto, bool) {
	switch uni {
	case '✓':
		return [][]punto{{pt(0.08, 0.35), pt(0.28, 0.12), pt(0.76, 0.68), pt(0.68, 0.75), pt(0.28, 0.28), pt(0.15, 0.43)}}, true
	case '✔':
		// El de las casillas de Acrobat, `/ZaDb (4) Tj`, que nadie incrusta: el
		// gancho de la izquierda grueso y redondeado, y el trazo largo más ancho
		// abajo que en la punta, dentro de la caja de a20 en el AFM de
		// ZapfDingbats (35 −14 811 705).
		return [][]punto{{
			pt(0.27, -0.014), pt(0.33, 0), pt(0.40, 0.06), pt(0.80, 0.585), pt(0.811, 0.62),
			pt(0.811, 0.685), pt(0.795, 0.705), pt(0.765, 0.70), pt(0.735, 0.68), pt(0.31, 0.215),
			pt(0.28, 0.21), pt(0.265, 0.24), pt(0.24, 0.37), pt(0.22, 0.40), pt(0.185, 0.415),
			pt(0.14, 0.41), pt(0.09, 0.385), pt(0.045, 0.33), pt(0.035, 0.28), pt(0.045, 0.10),
			pt(0.08, 0.045), pt(0.14, 0.01), pt(0.20, -0.01),
		}}, true
	case '✗', 0x2715:
		return [][]punto{
			{pt(0.12, 0.16), pt(0.20, 0.10), pt(0.72, 0.66), pt(0.64, 0.72)},
			{pt(0.64, 0.10), pt(0.72, 0.16), pt(0.20, 0.72), pt(0.12, 0.66)},
		}, true
	case '✘', 0x2716:
		// El aspa gruesa de las casillas «Cross» (`(8) Tj`), con trazos del doble.
		return [][]punto{
			{pt(0.08, 0.10), pt(0.20, 0.0), pt(0.74, 0.62), pt(0.62, 0.72)},
			{pt(0.62, 0.0), pt(0.74, 0.10), pt(0.20, 0.72), pt(0.08, 0.62)},
		}, true
	case '■', 0x274F, 0x2750, 0x2751, 0x2752:
		return [][]punto{{pt(0.10, 0.08), pt(0.70, 0.08), pt(0.70, 0.68), pt(0.10, 0.68)}}, true
	case '▲':
		return [][]punto{{pt(0.08, 0.08), pt(0.72, 0.08), pt(0.40, 0.70)}}, true
	case '▼':
		return [][]punto{{pt(0.08, 0.70), pt(0.72, 0.70), pt(0.40, 0.08)}}, true
	case '◆', '❖':
		return [][]punto{{pt(0.40, 0.06), pt(0.72, 0.38), pt(0.40, 0.70), pt(0.08, 0.38)}}, true
	case '♠', '♥', '♦', '♣':
		return paloDingbat(uni, pt), true
	case 0x2764, 0x2765:
		return paloDingbat('♥', pt), true
	case '→', '➔', 0x2799, 0x279C, 0x279D, 0x279E, 0x279F, 0x27A0, 0x27A1:
		return [][]punto{{
			pt(0.06, 0.32), pt(0.48, 0.32), pt(0.48, 0.16), pt(0.76, 0.38),
			pt(0.48, 0.60), pt(0.48, 0.44), pt(0.06, 0.44),
		}}, true
	case '↔':
		return [][]punto{{
			pt(0.06, 0.38), pt(0.26, 0.20), pt(0.26, 0.32), pt(0.54, 0.32),
			pt(0.54, 0.20), pt(0.74, 0.38), pt(0.54, 0.56), pt(0.54, 0.44),
			pt(0.26, 0.44), pt(0.26, 0.56),
		}}, true
	case '↕':
		return [][]punto{{
			pt(0.40, 0.74), pt(0.22, 0.54), pt(0.34, 0.54), pt(0.34, 0.24),
			pt(0.22, 0.24), pt(0.40, 0.04), pt(0.58, 0.24), pt(0.46, 0.24),
			pt(0.46, 0.54), pt(0.58, 0.54),
		}}, true
	case '☎', '☛', '☞':
		return [][]punto{{pt(0.10, 0.18), pt(0.70, 0.18), pt(0.70, 0.58), pt(0.10, 0.58)}}, true
	case '◗':
		return [][]punto{{pt(0.40, 0.08), pt(0.68, 0.20), pt(0.68, 0.56), pt(0.40, 0.68)}}, true
	default:
		return nil, false
	}
}

// Los palos de la baraja de ZapfDingbats (a109 a a112), con curvas y en la caja
// (u0, v0, u1, v1, en em) que ocupan en la de PDFium, medida sobre su pintado de
// issue15716.pdf de pdf.js: el diamante es alto y estrecho, no un rombo ancho, y
// el corazón y la pica tienen lóbulos redondos.
var cajasPalos = map[rune][4]float64{
	'♠': {0.055, 0.004, 0.565, 0.743},
	'♥': {0.036, 0, 0.661, 0.708},
	'♦': {0.060, -0.010, 0.529, 0.740},
	'♣': {0.087, 0.004, 0.692, 0.701},
}

// Contornos de los palos en la caja unidad: el primer par es el punto de partida
// y cada trío siguiente, una cúbica; los tramos con los controles en sus extremos
// son rectas. Están ajustados píxel a píxel a la referencia de PDFium. Las piezas
// del trébol se solapan y giran todas en el mismo sentido, que con la regla del
// número de vueltas no deja huecos donde se cruzan.
var contornosPalos = map[rune][][2]float64{
	'♥': {
		{0.5, 0},
		{0.49, 0.17},
		{0.087, 0.504},
		{0, 0.735},
		{-0.001, 0.888},
		{0.092, 0.979},
		{0.269, 1},
		{0.386, 0.944},
		{0.453, 0.918},
		{0.5, 0.774},
		{0.547, 0.918},
		{0.614, 0.944},
		{0.731, 1},
		{0.908, 0.979},
		{1.001, 0.888},
		{1, 0.735},
		{0.913, 0.504},
		{0.51, 0.17},
		{0.5, 0},
	},
	'♠': {
		{0.5, 1},
		{0.44, 0.9},
		{0.341, 0.604},
		{0, 0.52},
		{-0.009, 0.256},
		{0.174, 0.263},
		{0.27, 0.268},
		{0.331, 0.258},
		{0.5, 0.417},
		{0.454, 0.444},
		{0.473, 0.173},
		{0.359, 0.099},
		{0.321, 0},
		{0.321, 0},
		{0.679, 0},
		{0.679, 0},
		{0.641, 0.099},
		{0.527, 0.173},
		{0.546, 0.444},
		{0.5, 0.417},
		{0.669, 0.258},
		{0.73, 0.268},
		{0.826, 0.263},
		{1.009, 0.256},
		{1, 0.52},
		{0.659, 0.604},
		{0.56, 0.9},
		{0.5, 1},
	},
	'♦': {
		{0.5, 1},
		{0.408, 0.765},
		{0.217, 0.588},
		{0, 0.5},
		{0.214, 0.414},
		{0.409, 0.233},
		{0.5, 0},
		{0.591, 0.233},
		{0.786, 0.414},
		{1, 0.5},
		{0.783, 0.588},
		{0.592, 0.765},
		{0.5, 1},
	},
	// El tallo del trébol; las tres hojas son discos unidos por una barra.
	'♣': {
		{0.5, 0.866},
		{0.5, 0.866},
		{0.481, 0.866},
		{0.481, 0.866},
		{0.482, 0.276},
		{0.44, 0.131},
		{0.335, 0},
		{0.335, 0},
		{0.5, 0},
		{0.5, 0},
		{0.5, 0},
		{0.665, 0},
		{0.665, 0},
		{0.56, 0.131},
		{0.518, 0.276},
		{0.519, 0.866},
		{0.519, 0.866},
		{0.5, 0.866},
		{0.5, 0.866},
	},
}

// Las hojas del trébol: centro (u, v) y radio, en anchos de la caja; la barra
// que las une va de la hoja izquierda a la derecha entre dos alturas.
var (
	hojasTrebol = [3][3]float64{{0.5, 0.8, 0.216}, {0.228, 0.473, 0.218}, {0.772, 0.473, 0.218}}
	barraTrebol = [2]float64{0.451, 0.495}
)

func paloDingbat(uni rune, pt func(u, v float64) punto) [][]punto {
	c := cajasPalos[uni]
	ancho, alto := c[2]-c[0], c[3]-c[1]
	en := func(p [2]float64) punto { return pt(c[0]+p[0]*ancho, c[1]+p[1]*alto) }
	ctl := contornosPalos[uni]
	contorno := []punto{en(ctl[0])}
	for i := 1; i+2 < len(ctl); i += 3 {
		contorno = append(contorno, aplanarCubica(contorno[len(contorno)-1], en(ctl[i]), en(ctl[i+1]), en(ctl[i+2]))...)
	}
	subs := [][]punto{contorno}
	if uni == '♣' {
		for _, h := range hojasTrebol {
			subs = append(subs, discoCentroDingbat(pt, c[0]+h[0]*ancho, c[1]+h[1]*alto, h[2]*ancho))
		}
		izq, der := hojasTrebol[1][0], hojasTrebol[2][0]
		b0, b1 := barraTrebol[0], barraTrebol[1]
		subs = append(subs, []punto{en([2]float64{izq, b0}), en([2]float64{der, b0}), en([2]float64{der, b1}), en([2]float64{izq, b1})})
	}
	return subs
}

func discoCentroDingbat(pt func(u, v float64) punto, cx, cy, rad float64) []punto {
	const lados = 32
	poly := make([]punto, 0, lados)
	for i := range lados {
		a := float64(i) * 2 * math.Pi / lados
		poly = append(poly, pt(cx+rad*math.Cos(a), cy+rad*math.Sin(a)))
	}
	return poly
}

func esDiscoDingbat(uni rune) bool {
	return uni == '●' || uni == '❍' || (uni >= 0x2460 && uni <= 0x2469) || (uni >= 0x2776 && uni <= 0x2793)
}

func esEstrellaDingbat(uni rune) bool {
	return uni == '★' || (uni >= 0x2729 && uni <= 0x274B)
}

func discoDingbat(pt func(u, v float64) punto) []punto {
	poly := make([]punto, 0, 16)
	for i := range 16 {
		a := float64(i) * math.Pi / 8
		poly = append(poly, pt(0.40+0.30*math.Cos(a), 0.38+0.30*math.Sin(a)))
	}
	return poly
}

func estrellaDingbat(pt func(u, v float64) punto) []punto {
	poly := make([]punto, 0, 10)
	for i := range 10 {
		rad := 0.34
		if i%2 == 1 {
			rad = 0.14
		}
		a := math.Pi/2 + float64(i)*math.Pi/5
		poly = append(poly, pt(0.40+rad*math.Cos(a), 0.38+rad*math.Sin(a)))
	}
	return poly
}

// --- Imágenes -------------------------------------------------------------------

// imagen coloca un mapa de bits en el cuadrado unidad transformado por `m`, que
// es donde la especificación pone las imágenes de PDF.
// ampliacionNitida es a partir de cuánto se deja de suavizar una imagen que se
// amplía: más de ×3 en cualquiera de los dos ejes, como Poppler (medido con su
// binario: a ×3 suaviza, a ×3,5 ya no). Un código QR o de barras guardado a un
// píxel por módulo tiene que verse con sus bordes, no como un degradado, y lo
// mismo un logotipo diminuto. Con /Interpolate true se suaviza siempre.
const ampliacionNitida = 3

func (r *rasterizador) imagen(img image.Image, m matriz, rc *recorteRaster, alfa float64, suavizar bool) {
	b := img.Bounds()
	if b.Empty() {
		return
	}
	esc := r.escala
	if r.enGlifoType3 == 0 {
		m = alPixelEntero(m, esc)
	}
	m = alMenosUnPixel(m, esc)
	a0 := m[0] / float64(b.Dx()) * esc
	a1 := m[2] / float64(b.Dy()) * esc
	a3 := m[1] / float64(b.Dx()) * esc
	a4 := m[3] / float64(b.Dy()) * esc
	if red := r.reducidaParaPintar(img, math.Hypot(a0, a3), math.Hypot(a1, a4)); red != img {
		img = red
		b = img.Bounds()
		a0, a1 = m[0]/float64(b.Dx())*esc, m[2]/float64(b.Dy())*esc
		a3, a4 = m[1]/float64(b.Dx())*esc, m[3]/float64(b.Dy())*esc
	}
	aff := f64.Aff3{
		a0, a1, m[4]*esc - a0*float64(b.Min.X) - a1*float64(b.Min.Y),
		a3, a4, m[5]*esc - a3*float64(b.Min.X) - a4*float64(b.Min.Y),
	}
	destino := draw.Image(r.dst)
	if rc != nil {
		area := rc.area(r.pagina)
		if area.Empty() {
			return
		}
		sub, ok := r.dst.SubImage(area).(*image.RGBA)
		if !ok {
			return
		}
		destino = sub
	}
	r.ensuciar(destino.Bounds())
	opciones := &draw.Options{}
	if rc != nil && rc.mask != nil {
		opciones.DstMask = rc.mask
	}
	if alfa < 1 {
		opciones.SrcMask = image.NewUniform(color.Alpha{A: uint8(acotar01(alfa) * 255)})
	}
	if !suavizar && max(math.Hypot(a0, a3), math.Hypot(a1, a4)) > ampliacionNitida {
		img, b = paraXImage(img, aff, destino.Bounds())
		draw.NearestNeighbor.Transform(destino, aff, img, b, draw.Over, opciones)
		return
	}
	// Al ampliar en los dos ejes no hay muaré que evitar, y CatmullRom se pasa de
	// los colores de la imagen junto a cada cambio y en los bordes: los 2 × 2
	// píxeles con /Interpolate de xnview-colorspace.pdf (de las pruebas de
	// LibreOffice), estirados a toda la página, salían con 220 donde la imagen
	// dice 195. PDFium amplía en bilineal, plano hasta el centro de los píxeles del
	// borde, y BiLinear hace lo mismo.
	if min(math.Hypot(a0, a3), math.Hypot(a1, a4)) > 1 {
		img, b = paraXImage(img, aff, destino.Bounds())
		draw.BiLinear.Transform(destino, aff, img, b, draw.Over, opciones)
		return
	}
	// Al reducir, CatmullRom y no BiLinear: un escaneo de 300 ppp reducido a
	// pantalla con interpolación lineal muestrea de menos y saca muaré en las
	// tramas del papel, que es exactamente lo que un visor de documentos no puede
	// hacer. Recta, en dos pasadas: los mismos bytes, cuatro veces más deprisa.
	if d, ok := destino.(*image.RGBA); ok && (catmullRomAlineado(d, aff, img, b, opciones) ||
		catmullRomGirado(d, aff, img, b, opciones, &r.giradas)) {
		return
	}
	img, b = paraXImage(img, aff, destino.Bounds())
	draw.CatmullRom.Transform(destino, aff, img, b, draw.Over, opciones)
}

// alMenosUnPixel ensancha una imagen que en la página queda más fina que un
// píxel, sin moverla de su centro. Muestreada en el centro de cada píxel, una
// imagen de medio píxel de alto no toca ninguno y desaparece; Acrobat y Poppler
// la pintan con uno, que es como se ve una raya hecha con una máscara de 1 × 1
// estirada (issue4436r.pdf de pdf.js) o un filete exportado como imagen.
func alMenosUnPixel(m matriz, esc float64) matriz {
	for range 2 {
		det := math.Abs(m[0]*m[3]-m[1]*m[2]) * esc * esc
		ancho, alto := math.Hypot(m[0], m[1])*esc, math.Hypot(m[2], m[3])*esc
		if det == 0 || ancho == 0 || alto == 0 || math.IsNaN(det) {
			return m
		}
		// El grosor a lo alto es el área entre el ancho, y al revés.
		switch {
		case det/ancho < 1:
			f := ancho / det
			m[4] -= m[2] * (f - 1) / 2
			m[5] -= m[3] * (f - 1) / 2
			m[2], m[3] = m[2]*f, m[3]*f
		case det/alto < 1:
			f := alto / det
			m[4] -= m[0] * (f - 1) / 2
			m[5] -= m[1] * (f - 1) / 2
			m[0], m[1] = m[0]*f, m[1]*f
		default:
			return m
		}
	}
	return m
}

// alPixelEntero estira una imagen derecha (o girada un cuarto de vuelta) hasta
// los píxeles que toca: el borde que cae a media columna la pinta entera. Es lo
// que hacen PDFium y Poppler (medido con sus binarios: la imagen de 10,2 a 20,5
// pinta de la columna 10 a la 20, once), y muestreando en el centro de cada
// píxel salían diez, con un hueco de un píxel al lado de lo que la rodea. Una
// imagen torcida se deja como está, y también la que dibuja un glifo Type 3:
// PDFium coloca esas como glifos, y estiradas las letras de mapa de bits de
// perf_text_type3_bitmap.pdf se pegaban unas a otras.
//
// Los bordes pasan por float32 antes del techo, como los puntos de un camino
// (r.punto) y como en PDFium: una imagen a toda página con `206.6600037 0 0
// 172.0200043 0 0 cm` en una página de 206,66 pt llega a 310,0000056 px, y sin
// eso tenía 311 columnas en un mapa de 310 (JBIG2Image.pdf de PDFBox).
func alPixelEntero(m matriz, esc float64) matriz {
	const casi = 1e-9
	const holgura = 1e-6
	// exterior estira el tramo [o, o+l) a los píxeles que toca y devuelve el
	// nuevo origen y largo, en puntos y con el signo de l.
	exterior := func(o, l float64) (float64, float64) {
		a, z := float64(float32(o*esc)), float64(float32((o+l)*esc))
		if a > z {
			a, z = z, a
		}
		a, z = math.Floor(a+holgura), math.Ceil(z-holgura)
		if z <= a {
			z = a + 1
		}
		if l < 0 {
			return z / esc, (a - z) / esc
		}
		return a / esc, (z - a) / esc
	}
	n := m
	switch {
	case math.Abs(m[1]) < casi && math.Abs(m[2]) < casi && m[0] != 0 && m[3] != 0:
		n[4], n[0] = exterior(m[4], m[0])
		n[5], n[3] = exterior(m[5], m[3])
	case math.Abs(m[0]) < casi && math.Abs(m[3]) < casi && m[1] != 0 && m[2] != 0:
		n[4], n[2] = exterior(m[4], m[2])
		n[5], n[1] = exterior(m[5], m[1])
	}
	for _, v := range n {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return m
		}
	}
	return n
}

// --- Color ----------------------------------------------------------------------

// colorRaster pasa el color ya calculado para el SVG («#rrggbb») al del mapa de
// bits. Se reutiliza la conversión de espacios de color entera: aquí solo cambia
// el envase.
func colorRaster(css string, alfa float64) color.NRGBA {
	if css == "" || css == "none" {
		return color.NRGBA{}
	}
	r, g, b := desdeCSS(css)
	return nrgbaConAlfa(r, g, b, alfa)
}

// nrgbaConAlfa es el color de esos bytes con la opacidad alfa.
func nrgbaConAlfa(r, g, b byte, alfa float64) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: uint8(acotar01(alfa) * 255)}
}
