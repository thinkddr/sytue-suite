// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package camino pasa los datos de un trazado de SVG («M10 20L30 40a5 5 0 0 1 8 8z») a los
// operadores de un flujo de PDF. Va suelto porque lo usan quien no lleva fuentes (la escena de
// los diagramas) y quien sí (pdfdoc).
package camino

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/numfmt"
)

// Num escribe un número con tres decimales como mucho, que es lo que la web escribe en su PDF.
func Num(v float64) string {
	n := numfmt.RedondearJS(float64(v*1000)) / 1000
	if n == 0 {
		return "0" // sin el −0
	}
	return strconv.FormatFloat(n, 'f', -1, 64)
}

// Nums son varios, separados por espacios.
func Nums(vs ...float64) string {
	p := make([]string, len(vs))
	for i, v := range vs {
		p[i] = Num(v)
	}
	return strings.Join(p, " ")
}

type punto struct{ x, y float64 }

// lector trocea los datos: una letra es una orden y lo demás, números, con o sin espacios.
type lector struct {
	d string
	i int
}

func (l *lector) saltar() {
	for l.i < len(l.d) && strings.IndexByte(" ,\t\r\n", l.d[l.i]) >= 0 {
		l.i++
	}
}

// orden es la letra que toca, o 0 si lo que sigue es un número (la orden se repite) o nada.
func (l *lector) orden() byte {
	l.saltar()
	if l.i < len(l.d) && l.d[l.i]|0x20 >= 'a' && l.d[l.i]|0x20 <= 'z' {
		l.i++
		return l.d[l.i-1]
	}
	return 0
}

func (l *lector) hayNumero() bool {
	l.saltar()
	return l.i < len(l.d) && strings.IndexByte("+-.0123456789", l.d[l.i]) >= 0
}

func (l *lector) num() float64 {
	l.saltar()
	ini := l.i
	for conPunto := false; l.i < len(l.d); l.i++ {
		c := l.d[l.i]
		signo := (c == '-' || c == '+') && (l.i == ini || l.d[l.i-1]|0x20 == 'e')
		exponente := c|0x20 == 'e' && l.i > ini
		if c == '.' && !conPunto {
			conPunto = true
			continue
		}
		if !signo && !exponente && (c < '0' || c > '9') {
			break
		}
	}
	v, _ := strconv.ParseFloat(l.d[ini:l.i], 64)
	return v
}

// PDF son los operadores del trazado: M L H V C Q A Z, absolutos o relativos. Lo que no se
// entiende acaba el trazado, en vez de pintar cualquier cosa.
func PDF(d string) []string {
	l := &lector{d: d}
	var ops []string
	var c, ini punto
	var orden byte
	for {
		if o := l.orden(); o != 0 {
			orden = o
		} else if l.i >= len(l.d) || orden|0x20 == 'z' {
			return ops
		} else if orden|0x20 == 'm' { // los puntos que siguen a un M son líneas
			orden = 'L' | orden&0x20
		}
		if orden|0x20 != 'z' && !l.hayNumero() {
			return ops
		}
		de := c
		base := punto{}
		if orden&0x20 != 0 {
			base = c
		}
		pt := func() punto { x := base.x + l.num(); return punto{x, base.y + l.num()} }
		switch orden | 0x20 {
		case 'm':
			c = pt()
			ini = c
			ops = append(ops, Nums(c.x, c.y)+" m")
		case 'l':
			c = pt()
			ops = append(ops, Nums(c.x, c.y)+" l")
		case 'h':
			c.x = base.x + l.num()
			ops = append(ops, Nums(c.x, c.y)+" l")
		case 'v':
			c.y = base.y + l.num()
			ops = append(ops, Nums(c.x, c.y)+" l")
		case 'c':
			a, b := pt(), pt()
			c = pt()
			ops = append(ops, Nums(a.x, a.y, b.x, b.y, c.x, c.y)+" c")
		case 'q': // PDF no tiene cuadráticas
			q := pt()
			c = pt()
			ops = append(ops, Nums(de.x+2.0/3*(q.x-de.x), de.y+2.0/3*(q.y-de.y), c.x+2.0/3*(q.x-c.x), c.y+2.0/3*(q.y-c.y), c.x, c.y)+" c")
		case 'a':
			rx, ry := math.Abs(l.num()), math.Abs(l.num())
			l.num() // la rotación: aquí siempre 0
			grande, barrido := l.num() == 1, l.num() == 1
			c = pt()
			ops = append(ops, arco(de, rx, ry, grande, barrido, c)...)
		case 'z':
			ops = append(ops, "h")
			c = ini
			continue
		default:
			return ops
		}
	}
}

// arco pasa un arco de SVG a curvas de 90° como mucho.
func arco(de punto, rx, ry float64, grande, barrido bool, a punto) []string {
	if rx == 0 || ry == 0 || de == a {
		return []string{Nums(a.x, a.y) + " l"}
	}
	x1, y1 := (de.x-a.x)/2, (de.y-a.y)/2
	if lam := x1*x1/(rx*rx) + y1*y1/(ry*ry); lam > 1 {
		rx *= math.Sqrt(lam)
		ry *= math.Sqrt(lam)
	}
	num := rx*rx*ry*ry - rx*rx*y1*y1 - ry*ry*x1*x1
	den := rx*rx*y1*y1 + ry*ry*x1*x1
	co := math.Sqrt(max(0, num/den))
	if grande == barrido {
		co = -co
	}
	cxp, cyp := co*rx*y1/ry, -co*ry*x1/rx
	cx, cy := cxp+(de.x+a.x)/2, cyp+(de.y+a.y)/2
	ang := func(ux, uy, vx, vy float64) float64 { return math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy) }
	ux, uy := (x1-cxp)/rx, (y1-cyp)/ry
	desde := ang(1, 0, ux, uy)
	giro := ang(ux, uy, (-x1-cxp)/rx, (-y1-cyp)/ry)
	if !barrido && giro > 0 {
		giro -= 2 * math.Pi
	} else if barrido && giro < 0 {
		giro += 2 * math.Pi
	}
	n := max(1, math.Ceil(math.Abs(giro)/(math.Pi/2)-1e-9))
	paso := giro / n
	t := 4.0 / 3 * math.Tan(paso/4)
	pt := func(ex, ey float64) string { return Nums(cx+rx*ex, cy+ry*ey) }
	var out []string
	for range int(n) {
		hasta := desde + paso
		sa, ca := math.Sincos(desde)
		sb, cb := math.Sincos(hasta)
		out = append(out, pt(ca-t*sa, sa+t*ca)+" "+pt(cb+t*sb, sb-t*cb)+" "+pt(cb, sb)+" c")
		desde = hasta
	}
	return out
}

const kappa = 0.5522847498

// Elipse es una elipse por su centro y sus radios.
func Elipse(cx, cy, rx, ry float64) []string {
	const k = kappa
	return []string{
		Nums(cx+rx, cy) + " m",
		Nums(cx+rx, cy+k*ry, cx+k*rx, cy+ry, cx, cy+ry) + " c",
		Nums(cx-k*rx, cy+ry, cx-rx, cy+k*ry, cx-rx, cy) + " c",
		Nums(cx-rx, cy-k*ry, cx-k*rx, cy-ry, cx, cy-ry) + " c",
		Nums(cx+k*rx, cy-ry, cx+rx, cy-k*ry, cx+rx, cy) + " c",
		"h",
	}
}

// Caja es la de un trazado ya en operadores, por sus puntos de control: dónde empieza y cuánto mide.
func Caja(ops []string) (x, y, w, h float64) {
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	punto := func(x, y float64) {
		x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
	}
	for _, op := range ops {
		f := strings.Fields(op)
		if len(f) == 0 {
			continue
		}
		n := make([]float64, len(f)-1)
		for i := range n {
			n[i], _ = strconv.ParseFloat(f[i], 64) // los ha escrito Num
		}
		switch orden := f[len(f)-1]; {
		case orden == "re" && len(n) == 4:
			punto(n[0], n[1])
			punto(n[0]+n[2], n[1]+n[3])
		case orden == "m" || orden == "l" || orden == "c":
			for i := 0; i+1 < len(n); i += 2 {
				punto(n[i], n[i+1])
			}
		}
	}
	if x1 < x0 {
		return 0, 0, 0, 0
	}
	return x0, y0, x1 - x0, y1 - y0
}

// Sombrear son los operadores que pintan un sombreado —un recurso /Shading hecho para una caja de
// 1×1— por el hueco de un trazado, con la caja de este.
func Sombrear(ops []string, nombre string) []string {
	x, y, w, h := Caja(ops)
	return append(slices.Clone(ops), "W n", Num(w)+" 0 0 "+Nums(h, x, y)+" cm", "/"+nombre+" sh")
}
