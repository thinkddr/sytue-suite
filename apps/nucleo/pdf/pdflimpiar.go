// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Limpiar la imagen de una hoja escaneada: el papel, blanco, y fuera las motas.
//
// El papel no es de un solo tono —se amarillea, hace sombra en el lomo—, así que se mide por
// trozos y cada píxel se compara con el papel que tiene alrededor. Una mota es un punto más
// pequeño que cualquier signo y sin nada cerca: el punto de una i, un punto y seguido o los
// de un índice («.....») no lo son.
package pdf

import (
	"bytes"
	"cmp"
	"image"
	"image/draw"
	"image/jpeg"
	"math"
	"math/bits"
	"slices"
)

// limpiarImagen rehace una imagen que se dibuja a `ppp` píxeles por pulgada. false si no hay
// nada que limpiar o no se sabe leer.
func (l *lienzo) limpiarImagen(st *pdfStream, m MejoraDeEscaneos, ppp float64) ([]byte, pdfDict, bool) {
	if w, h, pix, ok := l.imagenDeUnBit(st); ok {
		if m.Motas <= 0 || quitarMotas(pix, w, h, m.Motas, ppp) == 0 {
			return nil, nil, false
		}
		return comprimirCCITT(pix, w, h), pdfDict{
			"Filter":      pdfName("CCITTFaxDecode"),
			"DecodeParms": pdfDict{"K": int64(-1), "Columns": int64(w), "Rows": int64(h)},
			"Width":       int64(w), "Height": int64(h), "BitsPerComponent": int64(1),
		}, true
	}
	img, espacio, ok := l.muestrasParaJPEG(st)
	if !ok {
		if img, espacio = l.imagenDePocosTonos(st); img == nil {
			return nil, nil, false
		}
	}
	f := fotoDe(img)
	papel := f.medirPapel(m.Papel)
	if papel == nil {
		return nil, nil, false
	}
	cambia := m.Motas > 0 && f.quitarMotas(papel, m.Motas, ppp)
	if m.Papel > 0 {
		f.blanquear(papel, m.Papel)
		cambia = true
	}
	if !cambia {
		return nil, nil, false
	}
	datos, _, err := l.d.datosDeFlujoHasta(st)
	if err != nil {
		return nil, nil, false
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, f.img, &jpeg.Options{Quality: max(calidadDeJPEG(datos), 75)}); err != nil {
		return nil, nil, false
	}
	b := f.img.Bounds()
	cambios := pdfDict{
		"Filter": pdfName("DCTDecode"), "BitsPerComponent": int64(8), "Width": int64(b.Dx()), "Height": int64(b.Dy()),
	}
	if espacio != "" {
		cambios["ColorSpace"] = espacio
	}
	return buf.Bytes(), cambios, true
}

// imagenDePocosTonos es la de una paleta o de menos de ocho bits, que es como quedan muchos
// escaneos pasados por un programa que ahorra, ya en gris o en RGB.
func (l *lienzo) imagenDePocosTonos(st *pdfStream) (image.Image, pdfName) {
	ec := l.espacioDeImagen(st.Dict, nil)
	bpc, _ := comoEntero(l.d.resolver(st.Dict["BitsPerComponent"]))
	if ec == nil || st.Dict["Mask"] != nil || ec.clase != "Indexed" && (bpc >= 8 || !ec.esGris()) {
		return nil, ""
	}
	img := l.imagenSinMascaras(st, nil)
	if img == nil {
		return nil, ""
	}
	f := fotoDe(img)
	if f.nc == 1 {
		return f.img, "DeviceGray"
	}
	for i := 0; i < len(f.pix); i += 4 {
		if f.pix[i] != f.pix[i+1] || f.pix[i] != f.pix[i+2] {
			return f.img, "DeviceRGB"
		}
	}
	gris := image.NewGray(f.img.Bounds())
	for i := range gris.Pix {
		gris.Pix[i] = f.pix[4*i]
	}
	return gris, "DeviceGray"
}

// imagenDeUnBit da las muestras de una imagen en blanco y negro, por filas de bytes enteros.
func (l *lienzo) imagenDeUnBit(st *pdfStream) (w, h int, pix []byte, ok bool) {
	w, h = l.tamanoImagen(st.Dict)
	if bpc, _ := comoEntero(l.d.resolver(st.Dict["BitsPerComponent"])); bpc != 1 && !esMascara(l, st.Dict) && !esBitonal(l.d, st) {
		return 0, 0, nil, false
	}
	if ec := l.espacioDeImagen(st.Dict, nil); ec != nil && ec.clase != "Indexed" && ec.componentes() != 1 && !esBitonal(l.d, st) {
		return 0, 0, nil, false
	}
	pix, ok = l.muestrasDe(st)
	hace := (w + 7) / 8 * h
	if !ok || w <= 0 || h <= 0 || len(pix) < hace {
		return 0, 0, nil, false
	}
	return w, h, slices.Clone(pix[:hace]), true
}

// --- Motas ------------------------------------------------------------------------

// ladoDeMota es, en milímetros, lo más que mide una con cada nivel, y margenDeMota lo que
// tiene que haber alrededor sin nada. El punto de una letra de 8 puntos mide unos 0,35 mm.
var ladoDeMota = [4]float64{0, 0.17, 0.3, 0.5}

const (
	margenDeMota = 1.0
	// pasoDePuntos es lo más que se separan los puntos de una línea de puntos.
	pasoDePuntos = 4.0
)

// racha es un trozo seguido de tinta en una fila.
type racha struct{ y, x0, x1 int }

// mancha es lo que hay de tinta pegada: sus rachas y la caja que ocupa.
type mancha struct {
	rachas         []int
	x0, y0, x1, y1 int
}

func (m *mancha) lado() int { return max(m.x1-m.x0, m.y1-m.y0) }

// quitarMotas borra las de una imagen de un bit, y dice cuántas. La tinta es el color que
// menos hay.
func quitarMotas(pix []byte, w, h, nivel int, ppp float64) int {
	unos, fila := 0, (w+7)/8
	for _, b := range pix {
		unos += bits.OnesCount8(b)
	}
	tinta := byte(0xff) // lo que hay que cambiar para que la tinta sea el 1
	if unos*2 < w*h {
		tinta = 0
	}
	rachas := rachasDe(pix, w, h, tinta)
	motas := motasDe(rachas, h, nivel, ppp)
	for _, m := range motas {
		for _, i := range m.rachas {
			for x := rachas[i].x0; x < rachas[i].x1; x++ {
				pix[rachas[i].y*fila+x/8] ^= 0x80 >> (x % 8)
			}
		}
	}
	return len(motas)
}

func rachasDe(pix []byte, w, h int, tinta byte) []racha {
	var rachas []racha
	fila := (w + 7) / 8
	for y := range h {
		trozo := pix[y*fila : (y+1)*fila]
		es := func(x int) bool { return (trozo[x/8]^tinta)&(0x80>>(x%8)) != 0 }
		for x := 0; x < w; {
			switch {
			case x%8 == 0 && trozo[x/8] == tinta:
				x += 8
			case !es(x):
				x++
			default:
				x0 := x
				for x < w && es(x) {
					x++
				}
				rachas = append(rachas, racha{y: y, x0: x0, x1: x})
			}
		}
	}
	return rachas
}

// motasDe son las manchas pequeñas que no tienen nada cerca ni forman una línea de puntos.
func motasDe(rachas []racha, h, nivel int, ppp float64) []mancha {
	lado := max(int(math.Round(ladoDeMota[min(nivel, 3)]*ppp/25.4)), 1)
	var chicas []mancha
	grande := make([]bool, len(rachas))
	for _, m := range manchasDe(rachas) {
		if m.lado() <= lado {
			chicas = append(chicas, m)
			continue
		}
		for _, i := range m.rachas {
			grande[i] = true
		}
	}
	// empieza[y] es la primera racha de cada fila: van por filas y, en cada una, por x.
	empieza := make([]int, h+1)
	for y, i := 0, 0; y <= h; y++ {
		for i < len(rachas) && rachas[i].y < y {
			i++
		}
		empieza[y] = i
	}
	margen := max(int(math.Round(margenDeMota*ppp/25.4)), 1)
	conAlgoCerca := func(m mancha) bool {
		for y := max(m.y0-margen, 0); y < min(m.y1+margen, h); y++ {
			fila := rachas[empieza[y]:empieza[y+1]]
			i, _ := slices.BinarySearchFunc(fila, m.x0-margen, func(r racha, x int) int { return r.x1 - 1 - x })
			for ; i < len(fila) && fila[i].x0 < m.x1+margen; i++ {
				if grande[empieza[y]+i] {
					return true
				}
			}
		}
		return false
	}
	slices.SortFunc(chicas, func(a, b mancha) int { return cmp.Or(a.y0-b.y0, a.x0-b.x0) })
	paso := pasoDePuntos * ppp / 25.4
	var motas []mancha
	for i, m := range chicas {
		if !conAlgoCerca(m) && !enLineaDePuntos(chicas, i, paso) {
			motas = append(motas, m)
		}
	}
	return motas
}

// manchasDe junta las rachas que se tocan, también en diagonal.
func manchasDe(rachas []racha) []mancha {
	padre := make([]int, len(rachas))
	for i := range padre {
		padre[i] = i
	}
	raiz := func(i int) int {
		for padre[i] != i {
			padre[i] = padre[padre[i]]
			i = padre[i]
		}
		return i
	}
	encima := 0 // la primera racha de la fila de arriba que aún puede tocar
	for i, r := range rachas {
		for encima < i && (rachas[encima].y < r.y-1 || rachas[encima].y == r.y-1 && rachas[encima].x1 < r.x0) {
			encima++
		}
		for j := encima; j < i && rachas[j].y == r.y-1 && rachas[j].x0 <= r.x1; j++ {
			padre[raiz(j)] = raiz(i)
		}
	}
	cual := map[int]int{}
	var out []mancha
	for i, r := range rachas {
		k, ya := cual[raiz(i)]
		if !ya {
			k = len(out)
			cual[raiz(i)] = k
			out = append(out, mancha{x0: r.x0, y0: r.y, x1: r.x1, y1: r.y + 1})
		}
		m := &out[k]
		m.rachas = append(m.rachas, i)
		m.x0, m.x1, m.y1 = min(m.x0, r.x0), max(m.x1, r.x1), r.y+1
	}
	return out
}

// enLineaDePuntos dice si con otras dos de su altura y su tamaño forma una fila de puntos
// iguales, como los de un índice, un renglón punteado o la trama de una foto.
func enLineaDePuntos(chicas []mancha, i int, paso float64) bool {
	m := chicas[i]
	holgura := m.lado()/3 + 1
	var hasta []float64
	apuntar := func(o mancha) {
		d := float64(o.x0+o.x1-m.x0-m.x1) / 2
		if d != 0 && math.Abs(d) <= 2*paso && abs(o.lado()-m.lado()) <= holgura && abs(o.y1-m.y1) <= holgura {
			hasta = append(hasta, d)
		}
	}
	for j := i - 1; j >= 0 && m.y0-chicas[j].y0 <= holgura; j-- {
		apuntar(chicas[j])
	}
	for j := i + 1; j < len(chicas) && chicas[j].y0-m.y0 <= holgura; j++ {
		apuntar(chicas[j])
	}
	for _, a := range hasta {
		if math.Abs(a) > paso {
			continue
		}
		for _, b := range hasta {
			if cerca := 0.12*math.Abs(a) + 1; math.Abs(b-2*a) <= cerca || math.Abs(b+a) <= cerca {
				return true
			}
		}
	}
	return false
}

// --- El papel -----------------------------------------------------------------------

// foto es una imagen en gris o en color, con las muestras a mano.
type foto struct {
	img      image.Image
	pix      []uint8
	w, h     int
	paso, nc int // bytes por píxel y canales que cuentan
	salto    int
}

func fotoDe(img image.Image) *foto {
	b := img.Bounds()
	if g, ok := img.(*image.Gray); ok {
		return &foto{img: g, pix: g.Pix, w: b.Dx(), h: b.Dy(), paso: 1, nc: 1, salto: g.Stride}
	}
	c, ok := img.(*image.RGBA)
	if !ok {
		c = image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(c, c.Rect, img, b.Min, draw.Src)
	}
	return &foto{img: c, pix: c.Pix, w: b.Dx(), h: b.Dy(), paso: 4, nc: 3, salto: c.Stride}
}

func (f *foto) luz(i int) int {
	if f.nc == 1 {
		return int(f.pix[i])
	}
	return (299*int(f.pix[i]) + 587*int(f.pix[i+1]) + 114*int(f.pix[i+2])) / 1000
}

// papelMedido es el tono del papel en el centro de cada cuadro de la hoja.
type papelMedido struct {
	nx, ny int
	nc     int
	lado   float64
	tono   [][3]float64
}

// cuadrosDePapel son los de lado a lado de la hoja con cada nivel. Con el primero hay uno: el
// papel es de un tono y los fondos claros de una tabla se quedan.
var cuadrosDePapel = [4]int{1, 1, 12, 40}

// parteDePapel es lo que tiene que ser papel, a la vista, para que sea una hoja. Medido: las
// fotos se quedan en 0,66 y las hojas escritas pasan de 0,72.
const parteDePapel = 0.68

// medirPapel busca el tono del papel. nil si no lo hay: es una foto o un fondo oscuro.
func (f *foto) medirPapel(nivel int) *papelMedido {
	if p, cuentas := f.cuadros(40); !p.esUnaHoja(cuentas) {
		return nil
	}
	p, _ := f.cuadros(cuadrosDePapel[min(nivel, 3)])
	general := p.luzGeneral()
	p.rellenar(func(k int) bool { return p.luz(k) >= 0.7*general })
	return p
}

// cuadros parte la imagen en esos por el lado largo y mide cada uno. También da cuántas
// muestras hay de cada luz en cada uno.
func (f *foto) cuadros(cuantos int) (*papelMedido, [][256]int) {
	lado := float64(max(f.w, f.h)) / float64(cuantos)
	p := &papelMedido{lado: lado, nx: int(math.Ceil(float64(f.w) / lado)), ny: int(math.Ceil(float64(f.h) / lado)), nc: f.nc}
	p.tono = make([][3]float64, p.nx*p.ny)
	luces := make([][256]int, len(p.tono))
	cuentas := make([][256]int, f.nc)
	salta := max(int(lado/64), 1) // basta con una muestra de cada tantas
	for k := range p.tono {
		clear(cuentas)
		x0, y0 := int(float64(k%p.nx)*lado), int(float64(k/p.nx)*lado)
		x1, y1 := min(int(float64(k%p.nx+1)*lado), f.w), min(int(float64(k/p.nx+1)*lado), f.h)
		for y := y0; y < y1; y += salta {
			for x := x0; x < x1; x += salta {
				i := y*f.salto + x*f.paso
				luces[k][f.luz(i)]++
				for c := range cuentas {
					cuentas[c][f.pix[i+c]]++
				}
			}
		}
		for c := range cuentas {
			p.tono[k][c] = tonoMasClaro(&cuentas[c])
		}
	}
	return p, luces
}

// esUnaHoja dice si casi todo es papel con algo escrito, y no una foto.
func (p *papelMedido) esUnaHoja(luces [][256]int) bool {
	general := p.luzGeneral()
	if general < 110 {
		return false
	}
	papel, todo := 0, 0
	for k := range p.tono {
		suya := p.luz(k)
		for v, n := range &luces[k] {
			todo += n
			if suya >= 0.75*general && float64(v) >= 0.85*suya {
				papel += n
			}
		}
	}
	return float64(papel) >= parteDePapel*float64(todo)
}

// luzGeneral es la de la hoja: la que superan la cuarta parte de los cuadros.
func (p *papelMedido) luzGeneral() float64 {
	luces := make([]float64, len(p.tono))
	for k := range luces {
		luces[k] = p.luz(k)
	}
	slices.Sort(luces)
	return luces[len(luces)*3/4]
}

// tonoMasClaro es el que deja por encima la décima parte de las muestras: el del papel aunque
// haya mucha letra.
func tonoMasClaro(cuenta *[256]int) float64 {
	quedan := 0
	for _, n := range cuenta {
		quedan += n
	}
	quedan /= 10
	for v := 255; v > 0; v-- {
		if quedan -= cuenta[v]; quedan < 0 {
			return float64(v)
		}
	}
	return 1
}

func (p *papelMedido) luz(k int) float64 {
	if p.nc == 1 {
		return p.tono[k][0]
	}
	return 0.299*p.tono[k][0] + 0.587*p.tono[k][1] + 0.114*p.tono[k][2]
}

// rellenar da a los cuadros sin papel, los de una foto, el de los de al lado, y suaviza.
func (p *papelMedido) rellenar(vale func(int) bool) {
	bueno := make([]bool, len(p.tono))
	for k := range bueno {
		bueno[k] = vale(k)
	}
	for {
		listo := true
		nuevo, nuevoBueno := slices.Clone(p.tono), slices.Clone(bueno)
		for k := range p.tono {
			if bueno[k] {
				continue
			}
			if t, ok := p.media(k, bueno); ok {
				nuevo[k], nuevoBueno[k] = t, true
			} else {
				listo = false
			}
		}
		p.tono, bueno = nuevo, nuevoBueno
		if listo {
			break
		}
	}
	suave := make([][3]float64, len(p.tono))
	for k := range suave {
		suave[k], _ = p.media(k, bueno)
	}
	p.tono = suave
}

// media es la del cuadro y los ocho de alrededor que valen.
func (p *papelMedido) media(k int, vale []bool) (t [3]float64, ok bool) {
	n := 0.0
	for y := max(k/p.nx-1, 0); y <= min(k/p.nx+1, p.ny-1); y++ {
		for x := max(k%p.nx-1, 0); x <= min(k%p.nx+1, p.nx-1); x++ {
			if j := y*p.nx + x; vale[j] {
				n++
				for c := range t {
					t[c] += p.tono[j][c]
				}
			}
		}
	}
	for c := range t {
		t[c] /= max(n, 1)
	}
	return t, n > 0
}

// enFila pone en `tono` el del papel en cada píxel de una fila, entre los cuadros más cercanos.
func (p *papelMedido) enFila(tono []float32, y, c int) {
	fy := min(max((float64(y)+0.5)/p.lado-0.5, 0), float64(p.ny-1))
	y0 := int(fy)
	arriba, abajo := y0*p.nx, min(y0+1, p.ny-1)*p.nx
	fy -= float64(y0)
	cuadro := func(x int) float64 { return p.tono[arriba+x][c]*(1-fy) + p.tono[abajo+x][c]*fy }
	for x := range tono {
		fx := min(max((float64(x)+0.5)/p.lado-0.5, 0), float64(p.nx-1))
		x0 := int(fx)
		a, b := cuadro(x0), cuadro(min(x0+1, p.nx-1))
		tono[x] = float32(a + (b-a)*(fx-float64(x0)))
	}
}

// blancoDesde es, con cada nivel, la parte del tono del papel desde la que un píxel es papel.
var blancoDesde = [4]float64{1, 0.94, 0.88, 0.8}

// blanquear deja en blanco lo que es papel y sube lo que casi lo es, para que el borde de las
// letras no quede a escalones. La letra fina, que en un escaneo es gris, no se aclara. Lo oscuro
// se queda como estaba, salvo que el papel de alrededor esté en sombra.
func (f *foto) blanquear(p *papelMedido, nivel int) {
	blanco := blancoDesde[min(nivel, 3)]
	codo := blanco - 0.3
	var curva [1024]uint8 // por la parte del papel que es cada píxel, hasta 1
	for i := range curva {
		v := float64(i) / float64(len(curva)-1)
		switch {
		case v >= blanco:
			v = 1
		case v > codo:
			v = codo + (1-codo)*math.Pow((v-codo)/(blanco-codo), 1.6)
		}
		curva[i] = uint8(v*255 + 0.5)
	}
	tono := make([]float32, f.w)
	for y := range f.h {
		for c := range f.nc {
			p.enFila(tono, y, c)
			for x, t := range tono {
				i := y*f.salto + x*f.paso + c
				parte := float32(f.pix[i]) / t * float32(len(curva)-1)
				f.pix[i] = curva[min(int(parte+0.5), len(curva)-1)]
			}
		}
	}
}

// quitarMotas pinta de papel las manchas oscuras sueltas.
func (f *foto) quitarMotas(p *papelMedido, nivel int, ppp float64) bool {
	fila := (f.w + 7) / 8
	tinta := make([]byte, fila*f.h)
	tonos := make([]float32, f.nc*f.w)
	enFila := func(y int) {
		for c := range f.nc {
			p.enFila(tonos[c*f.w:(c+1)*f.w], y, c)
		}
	}
	for y := range f.h {
		enFila(y)
		for x := range f.w {
			papel := tonos[x]
			if f.nc == 3 {
				papel = 0.299*papel + 0.587*tonos[f.w+x] + 0.114*tonos[2*f.w+x]
			}
			if float32(f.luz(y*f.salto+x*f.paso)) < 0.8*papel {
				tinta[y*fila+x/8] |= 0x80 >> (x % 8)
			}
		}
	}
	motas := motasDe(rachasDe(tinta, f.w, f.h, 0), f.h, nivel, ppp)
	for _, m := range motas {
		// Con el borde, que está a medio camino del papel.
		for y := max(m.y0-1, 0); y < min(m.y1+1, f.h); y++ {
			enFila(y)
			for x := max(m.x0-1, 0); x < min(m.x1+1, f.w); x++ {
				for c := range f.nc {
					i := y*f.salto + x*f.paso + c
					f.pix[i] = max(f.pix[i], uint8(tonos[c*f.w+x]))
				}
			}
		}
	}
	return len(motas) > 0
}
