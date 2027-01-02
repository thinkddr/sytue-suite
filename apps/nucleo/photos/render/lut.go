// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"image"
	"math"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/formula"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Los LUT: a qué color lleva cada color
//
// Es como se pasa un ajuste de un programa a otro. Se leen y se escriben en cuatro formatos:
// .cube (Adobe, DaVinci), .3dl (Flame, Lustre), .csp (Cinespace) y .look (IRIDAS, SpeedGrade).

// MaxLUT es el fichero mayor que se lee: uno de 65³, que son los grandes, ocupa la mitad.
const MaxLUT = 16 << 20

// FormatosDeLUT son los que se saben leer y escribir, por su extensión.
var FormatosDeLUT = []string{"cube", "3dl", "csp", "look"}

// lut es lo que dice un fichero: un cubo de colores, con el rojo primero, o una curva por
// canal si es deUna. Antes, a cada canal se le puede haber dado otra curva.
type lut struct {
	lado   [3]int
	deUna  bool
	previa [3]previa
	v      []float64
}

// previa es una curva de puntos seguidos; vacía, de 0 a 1 tal cual.
type previa struct{ entra, sale []float64 }

func (p previa) en(x float64) float64 {
	if len(p.entra) == 0 {
		return x
	}
	i, _ := slices.BinarySearch(p.entra, x)
	i = min(len(p.entra)-2, max(0, i-1))
	return p.sale[i] + (p.sale[i+1]-p.sale[i])*clamp01((x-p.entra[i])/(p.entra[i+1]-p.entra[i]))
}

func (p previa) vale() bool {
	for i := 1; i < len(p.entra); i++ {
		if p.entra[i] <= p.entra[i-1] {
			return false
		}
	}
	return len(p.entra) == len(p.sale) && len(p.entra) != 1
}

func deCubo(n int) [3]int { return [3]int{n, n, n} }

// maxNudos es lo que pueden medir los lados de un cubo.
const maxNudos = 129

func (l *lut) entero() bool {
	n := l.lado[0]
	for _, x := range l.lado {
		if x < 2 || (!l.deUna && x > maxNudos) || x > 65536 {
			return false
		}
	}
	if !l.deUna {
		n *= l.lado[1] * l.lado[2]
	}
	return len(l.v) == 3*n && !slices.ContainsFunc(l.previa[:], func(p previa) bool { return !p.vale() })
}

// en es a qué color lleva ese otro, entre sus nudos.
func (l *lut) en(color [3]float64) (sale [3]float64) {
	var i0 [3]int
	var f [3]float64
	for i, x := range color {
		z := clamp01(l.previa[i].en(x)) * float64(l.lado[i]-1)
		i0[i] = min(int(z), l.lado[i]-2)
		f[i] = z - float64(i0[i])
	}
	for i := range sale {
		if l.deUna {
			o := 3*i0[i] + i
			sale[i] = l.v[o] + (l.v[o+3]-l.v[o])*f[i]
			continue
		}
		for e := range 8 {
			peso, o := 1.0, 0
			for eje := 2; eje >= 0; eje-- {
				lejos := e >> eje & 1
				if lejos == 1 {
					peso *= f[eje]
				} else {
					peso *= 1 - f[eje]
				}
				o = o*l.lado[eje] + i0[eje] + lejos
			}
			sale[i] += peso * l.v[3*o+i]
		}
	}
	return sale
}

// LeerLUT lee un fichero, por la extensión de su nombre, y lo deja en la tabla que lleva una
// receta; false si no se entiende.
func LeerLUT(nombre string, datos []byte) (string, bool) {
	if len(datos) > MaxLUT {
		return "", false
	}
	leer := leerCube
	switch strings.ToLower(path.Ext(nombre)) {
	case ".3dl":
		leer = leer3DL
	case ".csp":
		leer = leerCSP
	case ".look":
		leer = leerLook
	}
	l, vale := leer(datos)
	if !vale || !l.entero() {
		return "", false
	}
	tabla := make([]byte, 0, 3*domain.LadoTabla*domain.LadoTabla*domain.LadoTabla)
	for color := range nudos(domain.LadoTabla) {
		for _, x := range l.en(color) {
			tabla = append(tabla, a8(x))
		}
	}
	return base64.StdEncoding.EncodeToString(tabla), true
}

// nudos son los de un cubo de n³, con el rojo primero.
func nudos(n int) func(func([3]float64) bool) {
	return func(dar func([3]float64) bool) {
		k := float64(n - 1)
		for i := range n * n * n {
			if !dar([3]float64{float64(i%n) / k, float64(i/n%n) / k, float64(i/(n*n)) / k}) {
				return
			}
		}
	}
}

// lineas son las que dicen algo, partidas por los espacios.
func lineas(datos []byte) func(func([]string) bool) {
	return func(dar func([]string) bool) {
		for linea := range bytes.Lines(datos) {
			campos := strings.Fields(string(linea))
			if len(campos) > 0 && !strings.HasPrefix(campos[0], "#") && !dar(campos) {
				return
			}
		}
	}
}

func numerosDe(campos []string) ([]float64, bool) {
	v := make([]float64, len(campos))
	for i, s := range campos {
		x, err := strconv.ParseFloat(s, 64)
		if err != nil || math.IsInf(x, 0) || math.IsNaN(x) {
			return nil, false
		}
		v[i] = x
	}
	return v, true
}

// leerCube: TITLE y lo que cada programa añade de lo suyo se saltan.
func leerCube(datos []byte) (l lut, vale bool) {
	minimo, maximo := []float64{0, 0, 0}, []float64{1, 1, 1}
	for campos := range lineas(datos) {
		numeros, son := numerosDe(campos[1:])
		switch clave := campos[0]; {
		case clave == "LUT_3D_SIZE" || clave == "LUT_1D_SIZE":
			if !son || len(numeros) == 0 || numeros[0] != math.Trunc(numeros[0]) {
				return l, false
			}
			l.lado, l.deUna = deCubo(int(max(0, min(1<<20, numeros[0])))), clave == "LUT_1D_SIZE"
		case clave == "DOMAIN_MIN" || clave == "DOMAIN_MAX":
			if !son || len(numeros) != 3 {
				return l, false
			}
			if clave == "DOMAIN_MIN" {
				minimo = numeros
			} else {
				maximo = numeros
			}
		case strings.ContainsRune("-+.0123456789", rune(clave[0])):
			if !l.colores([][]string{campos}) {
				return l, false
			}
		}
	}
	for i := range l.previa {
		l.previa[i] = previa{entra: []float64{minimo[i], maximo[i]}, sale: []float64{0, 1}}
	}
	return l, true
}

// leer3DL: una línea de más de tres números es lo que se le hace antes a cada canal; las de
// tres, los colores, con el azul primero. Los enteros no dicen de cuántos bits son: se sabe por
// el mayor, contando con que alguno se pase.
func leer3DL(datos []byte) (l lut, vale bool) {
	var antes []float64
	for campos := range lineas(datos) {
		v, son := numerosDe(campos)
		switch {
		case !son || len(v) < 3: // 3DMESH, Mesh, LUT8, gamma
		case len(v) == 3:
			l.v = append(l.v, v...)
		case len(v) > 3 && antes == nil:
			antes = v
		default:
			return l, false
		}
	}
	lado := int(math.Round(math.Cbrt(float64(len(l.v) / 3))))
	l.lado = deCubo(lado)
	if !l.entero() {
		return l, false
	}
	if antes != nil {
		aUno(antes)
		p := previa{sale: antes}
		recta := true
		for i, v := range antes {
			x := float64(i) / float64(len(antes)-1)
			p.entra = append(p.entra, x)
			recta = recta && math.Abs(v-x) < 0.01 // lo que se desvía al redondearla
		}
		if !recta {
			l.previa = [3]previa{p, p, p}
		}
	}
	aUno(l.v)
	azul := l.v
	l.v = make([]float64, len(azul))
	for i := range len(azul) / 3 {
		copy(l.v[3*i:3*i+3], azul[3*delReves(i, lado):])
	}
	return l, true
}

// delReves es el sitio del nudo i de un cubo de n³ contado con el azul primero.
func delReves(i, n int) int { return (i%n*n+i/n%n)*n + i/(n*n) }

// aUno deja de 0 a 1 unos números de 8, 10, 12 o 16 bits.
func aUno(v []float64) {
	mayor, bits := slices.Max(v), 8
	for bits < 16 && mayor >= math.Exp2(float64(bits+1)) {
		bits += 2
	}
	if bits == 14 {
		bits = 16 // de 14 no hay
	}
	for i := range v {
		v[i] /= math.Exp2(float64(bits)) - 1
	}
}

// leerCSP: la cabecera, tres curvas, los lados y los colores.
func leerCSP(datos []byte) (l lut, vale bool) {
	var resto [][]string
	dentro := false
	for campos := range lineas(datos) {
		switch {
		case campos[0] == "BEGIN" && len(campos) > 1 && campos[1] == "METADATA":
			dentro = true
		case campos[0] == "END":
			dentro = false
		case !dentro:
			resto = append(resto, campos)
		}
	}
	const cabecera, porCurva = 2, 3
	if len(resto) <= cabecera+3*porCurva || !strings.EqualFold(resto[0][0], "CSPLUTV100") {
		return l, false
	}
	l.deUna = strings.EqualFold(resto[1][0], "1D")
	for i := range l.previa {
		curva := resto[cabecera+i*porCurva:]
		if l.previa[i], vale = previaDe(curva[0][0], curva[1], curva[2]); !vale {
			return l, false
		}
	}
	resto = resto[cabecera+3*porCurva:]
	lados, son := numerosDe(resto[0])
	if !son || (len(lados) != 3 && (!l.deUna || len(lados) != 1)) {
		return l, false
	}
	for i := range l.lado {
		l.lado[i] = int(min(1<<20, lados[i%len(lados)]))
	}
	vale = l.colores(resto[1:])
	return l, vale
}

func previaDe(cuantos string, entra, sale []string) (p previa, vale bool) {
	var a, b bool
	p.entra, a = numerosDe(entra)
	p.sale, b = numerosDe(sale)
	return p, a && b && cuantos == strconv.Itoa(len(entra))
}

// colores apunta unos, uno por línea.
func (l *lut) colores(filas [][]string) bool {
	for _, campos := range filas {
		color, son := numerosDe(campos)
		if !son || len(color) != 3 {
			return false
		}
		l.v = append(l.v, color...)
	}
	return true
}

var adorno = regexp.MustCompile(`[\s"]+`)

// leerLook: un XML con el cubo escrito en hexadecimal, cada número en sus cuatro bytes, y las
// comillas dentro del texto.
func leerLook(datos []byte) (l lut, vale bool) {
	var look struct {
		LUT struct {
			Size string `xml:"size"`
			Data string `xml:"data"`
		} `xml:"LUT"`
	}
	if xml.Unmarshal(datos, &look) != nil {
		return l, false
	}
	lado, err := strconv.Atoi(adorno.ReplaceAllString(look.LUT.Size, ""))
	crudo, mal := hex.DecodeString(adorno.ReplaceAllString(look.LUT.Data, ""))
	if err != nil || mal != nil {
		return l, false
	}
	l.lado = deCubo(lado)
	for ; len(crudo) >= 4; crudo = crudo[4:] {
		x := float64(math.Float32frombits(binary.LittleEndian.Uint32(crudo)))
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return l, false
		}
		l.v = append(l.v, x)
	}
	return l, true
}

// ladoDeLUT es el del que se exporta, que es el que todos los programas leen.
const ladoDeLUT = 33

// EscribirLUT deja en un fichero de ese formato lo que las capas de la receta le hacen a cada
// color. Las que no miran solo el color —un desenfoque, una viñeta, una máscara a pincel— no
// caben en un LUT: se devuelven, y el fichero sale sin ellas.
func EscribirLUT(formato, titulo string, r domain.Receta) (fichero []byte, fuera []domain.Paso) {
	pasos, fuera := soloDeColor(r.Pasos)
	const n = ladoDeLUT
	m := image.NewNRGBA(image.Rect(0, 0, n*n, n))
	o := 0
	for color := range nudos(n) {
		m.Pix[o], m.Pix[o+1], m.Pix[o+2], m.Pix[o+3] = a8(color[0]), a8(color[1]), a8(color[2]), 255
		o += 4
	}
	m = NRGBA(Capas(m, domain.Receta{Version: r.Version, Pasos: pasos}, m.Rect.Size()))
	v := make([]float64, 0, 3*n*n*n)
	for i, x := range m.Pix {
		if i%4 != 3 {
			v = append(v, float64(x)/255)
		}
	}
	return enFormato(formato, titulo, v), fuera
}

func enFormato(formato, titulo string, v []float64) []byte {
	const n = ladoDeLUT
	titulo = strings.Map(func(c rune) rune {
		if c < ' ' || c == '"' {
			return ' '
		}
		return c
	}, titulo)
	var b bytes.Buffer
	colores := func() {
		for i := 0; i < len(v); i += 3 {
			fmt.Fprintf(&b, "%.6f %.6f %.6f\n", v[i], v[i+1], v[i+2])
		}
	}
	switch formato {
	case "3dl":
		fmt.Fprintf(&b, "# %s\n", titulo)
		for i := range n {
			if i > 0 {
				b.WriteByte(' ')
			}
			fmt.Fprintf(&b, "%.0f", 1023*float64(i)/(n-1))
		}
		b.WriteString("\n\n")
		for i := range n * n * n {
			c := v[3*delReves(i, n):]
			fmt.Fprintf(&b, "%.0f %.0f %.0f\n", 4095*c[0], 4095*c[1], 4095*c[2])
		}
	case "csp":
		fmt.Fprintf(&b, "CSPLUTV100\n3D\n\nBEGIN METADATA\n%s\nEND METADATA\n\n", titulo)
		b.WriteString(strings.Repeat("2\n0.0 1.0\n0.0 1.0\n", 3))
		fmt.Fprintf(&b, "\n%d %d %d\n", n, n, n)
		colores()
	case "look":
		fmt.Fprintf(&b, "<?xml version=\"1.0\" ?>\n<look>\n  <LUT>\n    <size>\"%d\"</size>\n    <data>\"", n)
		var x [4]byte
		for i, c := range v {
			if i%24 == 0 {
				b.WriteString("\n      ")
			}
			binary.LittleEndian.PutUint32(x[:], math.Float32bits(float32(c)))
			fmt.Fprintf(&b, "%X", x)
		}
		b.WriteString("\"</data>\n  </LUT>\n</look>\n")
	default:
		fmt.Fprintf(&b, "TITLE \"%s\"\nLUT_3D_SIZE %d\n", titulo, n)
		colores()
	}
	return b.Bytes()
}

// soloDeColor son las capas que se ven y que a dos píxeles del mismo color les hacen lo mismo,
// y las que no. Una recortada a otra va con ella.
func soloDeColor(pasos []domain.Paso) (caben, fuera []domain.Paso) {
	for _, z := range tandasDe(pasos) {
		p, encima := z.p, z.encima
		if p.Tipo == domain.PasoGrupo && esDeColor(p) {
			var noCaben []domain.Paso
			p.Pasos, noCaben = soloDeColor(p.Pasos)
			fuera = append(fuera, noCaben...)
		} else if !esDeColor(p) {
			fuera = append(append(fuera, p), encima...)
			continue
		}
		caben = append(caben, p)
		for _, k := range encima {
			if !esDeColor(k) {
				fuera = append(fuera, k)
				continue
			}
			k.Recorta = true
			caben = append(caben, k)
		}
	}
	return caben, fuera
}

func esDeColor(p domain.Paso) bool {
	if len(p.Efectos) > 0 || p.Mezcla == "borrar" || !esDeColorSuMascara(p.Mascara) {
		return false
	}
	switch p.Tipo {
	case domain.PasoExposicion, domain.PasoContraste, domain.PasoLuces, domain.PasoSombras, domain.PasoBlancos, domain.PasoNegros,
		domain.PasoTemperatura, domain.PasoTinte, domain.PasoIntensidad, domain.PasoSaturacion, domain.PasoNiveles, domain.PasoCurvas,
		domain.PasoTSL, domain.PasoEquilibrio, domain.PasoByN, domain.PasoMezclador, domain.PasoDegradado, domain.PasoVirado,
		domain.PasoFiltro, domain.PasoInvertir, domain.PasoPosterizar, domain.PasoUmbral, domain.PasoSelectivo, domain.PasoLUT,
		domain.PasoBrillo, domain.PasoRecolorear, domain.PasoSolarizar, domain.PasoNormales, domain.PasoRelleno, domain.PasoGrupo,
		domain.PasoTonos:
		return true
	case domain.PasoProcedural:
		// Si se entiende sin decirle dónde está, no lo mira.
		_, err := formula.Leer(p.Texto, "r", "g", "b", "l", "p1", "p2", "p3")
		return err == nil
	case domain.PasoAplicar:
		// Consigo misma, y sin tocar lo que tapa: un LUT no puede dejar huecos.
		if p.Foto != "" || p.Texto == "" {
			return p.Foto == ""
		}
		f, err := LeerFormula(p)
		return err == nil && !f.Da("o")
	}
	return false
}

func esDeColorSuMascara(k *domain.Mascara) bool {
	if k == nil {
		return true
	}
	if seDibuja(k) || k.Params["original"] != 0 || k.Op == domain.OpAfinar || k.Op == domain.OpDifuminar {
		return false
	}
	switch k.Tipo {
	case domain.MascaraLuces, domain.MascaraColor, domain.MascaraCanal, domain.MascaraMuestra:
		return true
	case domain.MascaraCompuesta:
		return !slices.ContainsFunc(k.Partes, func(k domain.Mascara) bool { return !k.Oculta && !esDeColorSuMascara(&k) })
	}
	return false
}
