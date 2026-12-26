// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"image"
	"math"
	"slices"
)

// Con qué tintas se pinta cada cosa, tal como lo pide el documento y sin pasarlo a pantalla.

// Las cuatro tintas de siempre, con los nombres que les da un /Separation (§8.6.6.4).
const (
	tintaCian     = "Cyan"
	tintaMagenta  = "Magenta"
	tintaAmarilla = "Yellow"
	tintaNegra    = "Black"

	// todasLasTintas es la del color de registro: va en todas las planchas.
	todasLasTintas = "All"
	ningunaTinta   = "None"
)

var tintasDeCuatricromia = []string{tintaCian, tintaMagenta, tintaAmarilla, tintaNegra}

// espacioDeTintas es un espacio de color visto desde la imprenta.
type espacioDeTintas struct {
	// nombres son sus tintas; ninguna si es RGB, Lab o calibrado, que habrá que convertir.
	nombres []string
	gris    bool // el valor es de luz: el 1 es no poner nada
	directa bool // DeviceCMYK a las claras: con /OPM 1, un cero deja ver lo de debajo
	motivo  bool // un dibujo o un degradado; lo demás es de su color de base
	base    *espacioDeTintas
	paleta  []byte
}

var (
	enNegro       = &espacioDeTintas{nombres: []string{tintaNegra}, gris: true}
	enCuatricomia = &espacioDeTintas{nombres: tintasDeCuatricromia, directa: true}
	enCuatroICC   = &espacioDeTintas{nombres: tintasDeCuatricromia}
	enPantalla    = &espacioDeTintas{}
	enMotivo      = &espacioDeTintas{motivo: true}
)

func (r *revisorDeImprenta) espacio(o pdfObj, recursos pdfDict, prof int) *espacioDeTintas {
	if prof > 6 {
		return enPantalla
	}
	switch v := r.d.resolver(o).(type) {
	case pdfName:
		switch v {
		case "DeviceGray", "G", "CalGray":
			return enNegro
		case "DeviceCMYK", "CMYK":
			return enCuatricomia
		case "DeviceRGB", "RGB", "CalRGB":
			return enPantalla
		case "Pattern":
			return enMotivo
		}
		cat, _ := r.d.resolver(recursos["ColorSpace"]).(pdfDict)
		if suyo, hay := cat[v]; hay {
			return r.espacio(suyo, nil, prof+1)
		}
	case pdfArray:
		return r.espacioCompuesto(v, recursos, prof)
	}
	return enPantalla
}

func (r *revisorDeImprenta) espacioCompuesto(v pdfArray, recursos pdfDict, prof int) *espacioDeTintas {
	if len(v) == 0 {
		return enPantalla
	}
	clase, _ := r.d.resolver(v[0]).(pdfName)
	switch {
	case len(v) == 1:
		return r.espacio(clase, recursos, prof+1)
	case clase == "CalGray":
		return enNegro
	case clase == "ICCBased":
		if st, ok := r.d.resolver(v[1]).(*pdfStream); ok {
			switch comoEnteroDe(r.d, st.Dict["N"]) {
			case 1:
				return enNegro
			case 4:
				return enCuatroICC
			}
		}
	case clase == "Separation":
		if n, ok := r.d.resolver(v[1]).(pdfName); ok {
			r.apuntarMuestra(string(n), v)
			return &espacioDeTintas{nombres: []string{string(n)}}
		}
	case clase == "DeviceN":
		var nombres []string
		for _, n := range r.d.listaDeNombres(v[1]) {
			nombres = append(nombres, string(n))
		}
		if len(nombres) > 0 {
			return &espacioDeTintas{nombres: nombres}
		}
	case clase == "Pattern":
		return &espacioDeTintas{motivo: true, base: r.espacio(v[1], recursos, prof+1)}
	case (clase == "Indexed" || clase == "I") && len(v) >= 4:
		return &espacioDeTintas{base: r.espacio(v[1], recursos, prof+1), paleta: r.paleta(v[3])}
	}
	return enPantalla
}

func comoEnteroDe(d *PDFDoc, o pdfObj) int64 {
	n, _ := comoEntero(d.resolver(o))
	return n
}

func (r *revisorDeImprenta) paleta(o pdfObj) []byte {
	switch t := r.d.resolver(o).(type) {
	case pdfString:
		return []byte(t)
	case *pdfStream:
		b, _ := r.d.datosDeFlujo(t)
		return b
	}
	return nil
}

// tintaPuesta es un color: cuánto lleva de cada tinta, de 0 a 1.
type tintaPuesta struct {
	espacio *espacioDeTintas
	valores []float64
	// motivo es el dibujo o el degradado con que se rellena, si no es un color liso.
	motivo pdfObj
}

func (ec *espacioDeTintas) inicial() tintaPuesta {
	switch {
	case ec.gris, len(ec.nombres) == 0:
		return tintaPuesta{espacio: ec, valores: []float64{0, 0, 0}}
	case len(ec.nombres) == 4 && ec.nombres[3] == tintaNegra:
		return tintaPuesta{espacio: ec, valores: []float64{0, 0, 0, 1}}
	}
	return tintaPuesta{espacio: ec, valores: slices.Repeat([]float64{1}, len(ec.nombres))}
}

// lisa quita la paleta: el color que hay en ese sitio.
func (t tintaPuesta) lisa() tintaPuesta {
	ec := t.espacio
	if ec.paleta == nil && ec.base == nil || ec.motivo {
		return t
	}
	n := max(len(ec.base.nombres), 1)
	if len(ec.base.nombres) == 0 {
		n = 3
	}
	i := int(acotarA(valorEn(t.valores, 0), 0, 255)) * n
	if i+n > len(ec.paleta) {
		return tintaPuesta{espacio: ec.base, valores: make([]float64, n)}
	}
	out := tintaPuesta{espacio: ec.base}
	for _, b := range ec.paleta[i : i+n] {
		out.valores = append(out.valores, float64(b)/255)
	}
	return out
}

func acotarA(v, a, b float64) float64 { return math.Min(math.Max(v, a), b) }

// dePantalla dice si está en RGB o parecido.
func (t tintaPuesta) dePantalla() bool { return len(t.espacio.nombres) == 0 && !t.espacio.motivo }

// cuanta es lo que lleva de su tinta i.
func (t tintaPuesta) cuanta(i int) float64 {
	v := acotar01(valorEn(t.valores, i))
	if t.espacio.gris {
		return 1 - v
	}
	return v
}

// total es la suma de tintas, en tanto por ciento.
func (t tintaPuesta) total() float64 {
	suma := 0.0
	for i, n := range t.espacio.nombres {
		switch n {
		case ningunaTinta:
		case todasLasTintas:
			suma += 400 * t.cuanta(i)
		default:
			suma += 100 * t.cuanta(i)
		}
	}
	return suma
}

// blanca dice si no pone nada en el papel.
func (t tintaPuesta) blanca() bool {
	if t.dePantalla() {
		return !slices.ContainsFunc(t.valores, func(v float64) bool { return v < 0.995 })
	}
	return !t.espacio.motivo && t.total() < 0.5
}

// dejaVer dice si, al sobreimprimir, donde un color no lleva una tinta queda la de debajo: es
// así en una tinta plana, que no toca las demás planchas, y en DeviceCMYK con /OPM 1.
func (ec *espacioDeTintas) dejaVer(opm int64) bool {
	if ec.directa {
		return opm == 1
	}
	return !ec.gris && ec != enCuatroICC
}

// variasTintas dice si una letra de ese color sale de encajar tres o cuatro planchas.
func (t tintaPuesta) variasTintas() bool {
	n := 0
	for i := range t.espacio.nombres {
		if t.cuanta(i) > 0.05 {
			n++
		}
	}
	return n >= 3
}

// imagenMedida es en qué tintas está una imagen y, si es en cuatro, cuánta lleva la parte más
// cargada, en tanto por ciento: la que pasa uno de cada mil puntos. Cero si no se puede leer.
type imagenMedida struct {
	espacio *espacioDeTintas
	tinta   float64
}

func (r *revisorDeImprenta) medirImagen(l *lienzo, st *pdfStream, recursos pdfDict) imagenMedida {
	cs := primeroDe(st.Dict, "ColorSpace", "CS")
	var m muestrasDeImagen
	hay := false
	if cs == nil { // un JPEG 2000 lo lleva dentro
		if m, hay = l.muestrasEnCrudo(st, recursos); hay {
			cs = m.espacio
		}
	}
	ec := r.espacio(cs, recursos, 0)
	x := imagenMedida{espacio: ec}
	if ec.base != nil {
		x.espacio = ec.base
	}
	if len(x.espacio.nombres) != 4 || r.o.Tinta >= 400 {
		return x
	}
	if !hay {
		if m, hay = l.muestrasEnCrudo(st, recursos); !hay {
			return x
		}
	}
	decode := l.reales(primeroDe(st.Dict, "Decode", "D"))
	switch {
	case ec.base != nil:
		x.tinta = m.tintaDePaleta(ec, decode)
	case m.bpc == 8 || m.bpc == 16:
		x.tinta = tintaDeMuestras(m.datos, m.bpc/8, m.ancho*m.alto, deDecode(decode, m.delReves))
	}
	return x
}

// muestrasDeImagen son los valores de cada punto, sin convertir a color.
type muestrasDeImagen struct {
	datos            []byte
	bpc, ancho, alto int
	// delReves dice que el 0 es toda la tinta, y espacio, en qué color dice estar.
	delReves bool
	espacio  pdfObj
}

func (l *lienzo) muestrasEnCrudo(st *pdfStream, recursos pdfDict) (muestrasDeImagen, bool) {
	datos, terminal, err := l.d.datosDeFlujoHasta(st)
	if err != nil {
		return muestrasDeImagen{}, false
	}
	m := muestrasDeImagen{datos: datos, bpc: int(comoEnteroDe(l.d, primeroDe(st.Dict, "BitsPerComponent", "BPC")))}
	m.ancho, m.alto = l.tamanoImagen(st.Dict)
	switch terminal {
	case "":
	case "DCTDecode", "DCT":
		cfg, err := configJPEG(datos)
		if err != nil || !imagenDentroDelLimite(cfg.Width, cfg.Height) {
			return m, false
		}
		img, _ := decodificarJPEG(datos)
		c, ok := img.(*image.CMYK)
		if !ok || c.Stride != 4*c.Rect.Dx() {
			return m, false
		}
		// La biblioteca de Go da lo que falta hasta 255 (jpegCMYK).
		m = muestrasDeImagen{datos: c.Pix, delReves: true, bpc: 8, ancho: c.Rect.Dx(), alto: c.Rect.Dy()}
	case "JPXDecode":
		crudo, muestras, ok := l.jpxComoCrudo(st, datos, recursos)
		if !ok {
			return m, false
		}
		m = muestrasDeImagen{datos: muestras, bpc: int(comoEnteroDe(l.d, crudo.Dict["BitsPerComponent"])), espacio: crudo.Dict["ColorSpace"]}
		m.ancho, m.alto = l.tamanoImagen(crudo.Dict)
	default:
		return m, false
	}
	return m, m.ancho > 0 && m.alto > 0
}

// tintaDePaleta es la de una imagen que en cada punto lleva el número de un color.
func (m muestrasDeImagen) tintaDePaleta(ec *espacioDeTintas, decode []float64) float64 {
	if !slices.Contains([]int{1, 2, 4, 8}, m.bpc) {
		return 0
	}
	tabla := make([]int, 1<<m.bpc)
	tope := len(tabla) - 1
	for v := range tabla {
		i := float64(v)
		if len(decode) >= 2 {
			i = decode[0] + i*(decode[1]-decode[0])/float64(tope)
		}
		tabla[v] = int(math.Round(2.55 * min(tintaPuesta{espacio: ec, valores: []float64{i}}.lisa().total(), 400)))
	}
	var c cuentaDeTintas
	fila := (m.ancho*m.bpc + 7) / 8
	for y := 0; y < m.alto && (y+1)*fila <= len(m.datos); y++ {
		for x := range m.ancho {
			bit := x * m.bpc
			c.sumar(tabla[int(m.datos[y*fila+bit/8])>>(8-m.bpc-bit%8)&tope])
		}
	}
	return c.masCargada()
}

// cuentaDeTintas es cuántos puntos llevan cada suma de tintas, de 0 a 255 por cada una.
type cuentaDeTintas struct {
	puntos [4*255 + 1]int
	total  int
}

func (c *cuentaDeTintas) sumar(tinta int) {
	c.puntos[tinta]++
	c.total++
}

// masCargada es la que pasa uno de cada mil puntos, en tanto por ciento.
func (c *cuentaDeTintas) masCargada() float64 {
	quedan := c.total / 1000
	for i := len(c.puntos) - 1; i > 0; i-- {
		if quedan -= c.puntos[i]; quedan < 0 {
			return float64(i) / 2.55
		}
	}
	return 0
}

// deDecode es la tinta, de 0 a 255, que hay en cada muestra de cada canal.
func deDecode(decode []float64, delReves bool) (tabla [4][256]int) {
	for canal := range tabla {
		for v := range tabla[canal] {
			x := float64(v) / 255
			if delReves {
				x = 1 - x
			}
			if 2*canal+1 < len(decode) {
				x = decode[2*canal] + x*(decode[2*canal+1]-decode[2*canal])
			}
			tabla[canal][v] = int(math.Round(255 * acotar01(x)))
		}
	}
	return tabla
}

// tintaDeMuestras mira cuatro canales seguidos por punto, de `ancho` bytes cada uno, y si son
// muchos, salteados.
func tintaDeMuestras(datos []byte, ancho, puntos int, tabla [4][256]int) float64 {
	puntos = min(puntos, len(datos)/(4*ancho))
	paso := puntos/puntosQueSeMiran | 1 // impar: no cae siempre en la misma columna
	var c cuentaDeTintas
	for i := 0; i < puntos; i += paso {
		p := datos[4*ancho*i:]
		c.sumar(tabla[0][p[0]] + tabla[1][p[ancho]] + tabla[2][p[2*ancho]] + tabla[3][p[3*ancho]])
	}
	return c.masCargada()
}

// puntosQueSeMiran es entre cuántos puntos de una imagen se mide su tinta.
const puntosQueSeMiran = 1 << 20
