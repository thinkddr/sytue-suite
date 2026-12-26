// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"slices"
	"sync"
)

// prensa es una impresión: qué tintas da un color de pantalla y cómo se ven en ese papel.
type prensa struct {
	perfil  *perfilICC
	alReves *lutICC // B2A: de Lab a las cuatro tintas
	// cubo es deLab de los colores de pantalla, ladoDelCubo³ muestras de cuatro valores.
	cubo []float32
}

const ladoDelCubo = 33

// nuevaPrensa lee un ICC de impresora en cuatricromía, o da nil. Las tablas de vuelta de los
// perfiles de la versión 4 no se leen: los colores de pantalla van entonces con las de papel
// estucado.
func nuevaPrensa(b []byte) *prensa {
	p := &prensa{perfil: leerPerfilICC(b, 4), alReves: leerTablaB2A(b)}
	if p.perfil == nil {
		return nil
	}
	if p.alReves == nil {
		estucado, err := perfilDeCondicion(condicionesDeImprenta[0].clave)
		if err != nil {
			return nil
		}
		p.alReves = leerTablaB2A(estucado)
	}
	p.llenarCubo()
	return p
}

// leerTablaB2A lee la tabla colorimétrica, o la perceptual si no la hay.
func leerTablaB2A(b []byte) *lutICC {
	for _, sig := range []string{"B2A1", "B2A0"} {
		t := etiquetaICC(b, sig)
		if len(t) < 52 || t[8] != 3 || t[9] != 4 {
			continue
		}
		if l := leerLut8o16(t, 3, 4, true, string(t[:4]) == "mft2"); l != nil {
			return l
		}
	}
	return nil
}

func (p *prensa) llenarCubo() {
	p.cubo = make([]float32, 0, 4*ladoDelCubo*ladoDelCubo*ladoDelCubo)
	var lineal [ladoDelCubo]float64
	for i := range lineal {
		lineal[i] = linealDeSRGB(float64(i) / (ladoDelCubo - 1))
	}
	for _, r := range lineal {
		for _, g := range lineal {
			for _, b := range lineal {
				for _, v := range p.deXYZ([3]float64{
					0.4360747*r + 0.3850649*g + 0.1430804*b,
					0.2225045*r + 0.7168786*g + 0.0606169*b,
					0.0139322*r + 0.0971045*g + 0.7141733*b,
				}) {
					p.cubo = append(p.cubo, float32(v))
				}
			}
		}
	}
	// El blanco de pantalla es el papel: ni un punto de tinta.
	clear(p.cubo[len(p.cubo)-4:])
}

func linealDeSRGB(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

// deRGB pasa un color sRGB a tintas.
func (p *prensa) deRGB(r, g, b float64) (out [4]float64) {
	const paso = ladoDelCubo - 1
	out = tetraedro4(p.cubo, [3]float64{r * paso, g * paso, b * paso}, [3]int{ladoDelCubo, ladoDelCubo, ladoDelCubo})
	for k := range out {
		out[k] = acotar01(out[k])
	}
	return out
}

// deLab pasa un color Lab a tintas.
func (p *prensa) deLab(c [3]float64) [4]float64 {
	return p.deXYZ(xyzDesdeLab(c[0], c[1], c[2]))
}

// deXYZ lleva antes el negro de pantalla al más oscuro que da la imprenta, al revés que
// compensarNegro: si no, todas las sombras se irían a la tinta más cargada.
func (p *prensa) deXYZ(x [3]float64) [4]float64 {
	n := p.perfil.negro
	for k := range x {
		x[k] = x[k]*(1-n) + n*blancoD50[k]
	}
	lab := labDesdeXYZ(x)
	l := p.alReves
	v := [3]float64{lab[0] / 100, (lab[1] + 128) / 255, (lab[2] + 128) / 255}
	if l.codigo == pcsLabV2 {
		const lleno = 65280.0 / 65535
		v = [3]float64{lab[0] / 100 * lleno, (lab[1] + 128) * 256 / 65535, (lab[2] + 128) * 256 / 65535}
	}
	var q [3]float64
	for k := range v {
		q[k] = aplicarCurva(l.curvasA, k, acotar01(v[k])) * float64(l.puntos[k]-1)
	}
	out := tetraedro4(l.tabla, q, [3]int(l.puntos))
	for k := range out {
		out[k] = acotar01(aplicarCurva(l.curvasB, k, out[k]))
	}
	return out
}

// labDesdeXYZ es lo contrario de xyzDesdeLab.
func labDesdeXYZ(x [3]float64) [3]float64 {
	var f [3]float64
	for k := range f {
		if t := x[k] / blancoD50[k]; t > 216.0/24389 {
			f[k] = math.Cbrt(t)
		} else {
			f[k] = (24389.0/27*t + 16) / 116
		}
	}
	return [3]float64{116*f[1] - 16, 500 * (f[0] - f[1]), 200 * (f[1] - f[2])}
}

// tetraedro4 interpola en una tabla de tres entradas y cuatro salidas; x va en pasos de la tabla.
func tetraedro4(tabla []float32, x [3]float64, puntos [3]int) (out [4]float64) {
	pasos := [3]int{4 * puntos[1] * puntos[2], 4 * puntos[2], 4}
	var f [3]float64
	o := 0
	for k := range x {
		n := min(int(x[k]), puntos[k]-2)
		f[k] = x[k] - float64(n)
		o += n * pasos[k]
	}
	orden := [3]int{0, 1, 2}
	if f[orden[0]] < f[orden[1]] {
		orden[0], orden[1] = orden[1], orden[0]
	}
	if f[orden[1]] < f[orden[2]] {
		orden[1], orden[2] = orden[2], orden[1]
	}
	if f[orden[0]] < f[orden[1]] {
		orden[0], orden[1] = orden[1], orden[0]
	}
	previa := tabla[o : o+4]
	for k := range out {
		out[k] = float64(previa[k])
	}
	for _, d := range orden {
		o += pasos[d]
		sig := tabla[o : o+4]
		for k := range out {
			out[k] += f[d] * float64(sig[k]-previa[k])
		}
		previa = sig
	}
	return out
}

// papel es la tabla de PaginaEnTintas.Papel: una de cada dos muestras de la del perfil.
func (p *prensa) papel() []byte {
	const cada = (ladoRejillaICC - 1) / (LadoDePapel - 1)
	out := make([]byte, 0, 3*LadoDePapel*LadoDePapel*LadoDePapel*LadoDePapel)
	for i := range LadoDePapel * LadoDePapel * LadoDePapel * LadoDePapel {
		o, resto, salto := 0, i, 1
		for range 4 {
			o += resto % LadoDePapel * cada * salto
			resto /= LadoDePapel
			salto *= ladoRejillaICC
		}
		out = append(out, p.perfil.rejilla[3*o:3*o+3]...)
	}
	return out
}

// prensasHechas guarda las de los perfiles que van en el programa: hacer una cuesta lo que
// pintar una página.
var prensasHechas sync.Map

// prensaPara es la del perfil que se da o la de esa condición; sin ninguno, la que declara el
// documento, traiga su perfil o sea de las conocidas, o la de papel estucado. Da también la tinta que aguanta.
func (d *PDFDoc) prensaPara(perfil []byte, condicion string) (*prensa, float64, error) {
	c := condicionesDeImprenta[0]
	var tope float64
	if condicion != "" {
		var err error
		if c, err = condicionDe(condicion); err != nil {
			return nil, 0, err
		}
		tope = c.tinta
	} else {
		declara := d.condicionDeclarada()
		tope = tintaDeLaDeclarada(declara)
		if i := slices.IndexFunc(condicionesDeImprenta, func(c condicionDeImprenta) bool { return c.registrada == declara }); i > 0 {
			c = condicionesDeImprenta[i]
		}
		if len(perfil) == 0 {
			if p := nuevaPrensa(d.perfilDeSuImprenta()); p != nil {
				return p, tope, nil
			}
		}
	}
	if len(perfil) > 0 {
		if len(perfil) > maxPerfil || !esPerfilDePrensa(perfil) {
			return nil, 0, errPerfilDeImprenta
		}
		if p := nuevaPrensa(perfil); p != nil {
			return p, tope, nil
		}
		return nil, 0, errPerfilDeImprenta
	}
	if v, ok := prensasHechas.Load(c.clave); ok {
		if p, ok := v.(*prensa); ok {
			return p, tope, nil
		}
	}
	b, err := perfilDeCondicion(c.clave)
	if err != nil {
		return nil, 0, err
	}
	p := nuevaPrensa(b)
	prensasHechas.Store(c.clave, p)
	return p, tope, nil
}

// perfilDeSuImprenta es el ICC de la impresión para la que dice estar preparado, o nil.
func (d *PDFDoc) perfilDeSuImprenta() []byte {
	st, ok := d.resolver(d.intencionDeImprenta()["DestOutputProfile"]).(*pdfStream)
	if !ok {
		return nil
	}
	b, err := d.datosDeFlujo(st)
	if err != nil || len(b) > maxPerfil || !esPerfilDePrensa(b) {
		return nil
	}
	return b
}
