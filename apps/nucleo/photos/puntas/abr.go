// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package puntas

import (
	"encoding/binary"
	"math"
	"strings"
	"unicode/utf16"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Los pinceles ABR
//
// Dos formatos con el mismo nombre. Los viejos (1 y 2) son una lista de pinceles, cada uno con sus
// números o con su imagen. Desde el 6 son bloques: en `samp`, las imágenes; en `desc`, un
// «descriptor», que es un árbol de claves de cuatro letras, con los ajustes de cada pincel y el
// nombre de la imagen que usa.
//
// El fichero lo ha hecho cualquiera: nada de lo que dice se cree sin mirar cuánto queda.

// lector va leyendo números en el orden de la red. Al pasarse del final se queda en `mal`.
type lector struct {
	b   []byte
	mal bool
}

func (l *lector) trozo(n int) []byte {
	if n < 0 || n > len(l.b) {
		l.mal, l.b = true, nil
		return nil
	}
	t := l.b[:n]
	l.b = l.b[n:]
	return t
}

func (l *lector) u8() int {
	if t := l.trozo(1); t != nil {
		return int(t[0])
	}
	return 0
}

func (l *lector) i16() int {
	if t := l.trozo(2); t != nil {
		return int(int16(binary.BigEndian.Uint16(t))) //nolint:gosec // con su signo
	}
	return 0
}

func (l *lector) i32() int {
	if t := l.trozo(4); t != nil {
		return int(int32(binary.BigEndian.Uint32(t))) //nolint:gosec // con su signo
	}
	return 0
}

func (l *lector) f64() float64 {
	t := l.trozo(8)
	if t == nil {
		return 0
	}
	if v := math.Float64frombits(binary.BigEndian.Uint64(t)); !math.IsNaN(v) && !math.IsInf(v, 0) {
		return v
	}
	return 0
}

// unicode es un texto de dos bytes por letra, con su largo delante.
func (l *lector) unicode() string {
	n := l.i32()
	if n < 0 || n > len(l.b)/2 {
		l.mal = true
		return ""
	}
	t := l.trozo(2 * n)
	u := make([]uint16, n)
	for i := range u {
		u[i] = binary.BigEndian.Uint16(t[2*i:])
	}
	return strings.TrimRight(string(utf16.Decode(u)), "\x00")
}

// clave es un nombre del descriptor: con el largo a cero son cuatro letras.
func (l *lector) clave() string {
	n := l.i32()
	if n == 0 {
		n = 4
	}
	return string(l.trozo(n))
}

func leerABR(b []byte) ([]Pincel, error) {
	l := &lector{b: b}
	version := l.i16()
	var pinceles []Pincel
	switch version {
	case 1, 2:
		pinceles = l.viejos(version)
	case 6, 7, 9, 10:
		pinceles = l.nuevos()
	}
	// Uno cortado a la mitad vale con los que traiga enteros.
	if len(pinceles) == 0 {
		return nil, errNoEs
	}
	return pinceles, nil
}

// radioDe es el de un pincel que se mide en píxeles, en partes de la foto: la de una pantalla.
func radioDe(diametro float64) float64 {
	return min(maxRadio, max(minRadio, math.Round(diametro/2/2048*1e4)/1e4))
}

func enCuartos(v float64) float64 { return math.Round(v*1e4) / 1e4 }

// deOficio son los números con los que se da cualquier pincel, a los de aquí.
func deOficio(separa, redondez, angulo float64) map[string]float64 {
	p := map[string]float64{}
	if separa > 0 {
		p["separa"] = enCuartos(min(10, max(0.01, separa)))
	}
	if redondez > 0 && redondez < 1 {
		p["redondez"] = enCuartos(max(0.01, redondez))
	}
	// Allí el giro va al revés que las agujas del reloj.
	if a := math.Remainder(-angulo, 360); a != 0 {
		p["angulo"] = enCuartos(a)
	}
	return p
}

func (l *lector) viejos(version int) (pinceles []Pincel) {
	for range min(MaxPinceles, max(0, l.i16())) {
		tipo := l.i16()
		uno := lector{b: l.trozo(l.i32())}
		if l.mal {
			break
		}
		uno.i32()
		separa := float64(uno.i16()) / 100
		if tipo == 1 {
			d, redondez, angulo, dureza := uno.i16(), uno.i16(), uno.i16(), uno.i16()
			if !uno.mal {
				pinceles = append(pinceles, Pincel{
					Radio: radioDe(float64(d)), Dureza: entre(float64(dureza) / 100),
					Punta: model.Punta{Params: deOficio(separa, float64(redondez)/100, float64(angulo))},
				})
			}
			continue
		}
		nombre := ""
		if version == 2 {
			nombre = uno.unicode()
		}
		uno.trozo(1 + 8) // si va suavizado, y su caja en corto
		if d, lado, hay := uno.muestra(); hay {
			pinceles = append(pinceles, Pincel{
				Nombre: recortado(nombre), Radio: radioDe(float64(lado)), Dureza: 1,
				Punta: model.Punta{Params: deOficio(separa, 1, 0), Dibujos: []model.Dibujo{d}},
			})
		}
	}
	return pinceles
}

// maxAreaDeMuestra son los píxeles de la imagen más grande que se abre.
const maxAreaDeMuestra = 64 << 20

// muestra es la imagen de un pincel: su caja, cuántos bits por píxel, si va comprimida y sus píxeles.
func (l *lector) muestra() (d model.Dibujo, lado int, hay bool) {
	arriba, izquierda, abajo, derecha := l.i32(), l.i32(), l.i32(), l.i32()
	bits, comprimida := l.i16(), l.u8()
	w, h := derecha-izquierda, abajo-arriba
	if l.mal || w < 1 || h < 1 || w > 1<<15 || h > 1<<15 || w*h > maxAreaDeMuestra || (bits != 8 && bits != 16) {
		return d, 0, false
	}
	paso := bits / 8
	var pix []byte
	if comprimida == 0 {
		pix = l.trozo(w * h * paso)
	} else {
		pix = l.filas(w*paso, h)
	}
	if len(pix) < w*h*paso {
		return d, 0, false
	}
	tapa := func(i int) float64 { return float64(pix[i]) / 255 }
	if paso == 2 {
		// De dos en dos van casi siempre de 0 a 32768, y no a 65535.
		en := func(i int) float64 { return float64(binary.BigEndian.Uint16(pix[2*i:])) }
		tope := 32768.0
		for i := range w * h {
			if en(i) > tope {
				tope = math.MaxUint16
				break
			}
		}
		tapa = func(i int) float64 { return en(i) / tope }
	}
	return reducida(w, h, model.MaxLadoPunta, false, func(x, y int) [4]float64 {
		return [4]float64{3: tapa(y*w + x)}
	}), max(w, h), true
}

// filas deshace la compresión de siempre de esos ficheros (PackBits): cada fila dice lo que ocupa.
func (l *lector) filas(ancho, alto int) []byte {
	largos := make([]int, alto)
	if len(l.b) < 2*alto {
		return nil
	}
	for i := range largos {
		largos[i] = l.i16() & 0xffff
	}
	// Dos bytes dan 128 iguales: más que eso no puede salir de lo que hay.
	if ancho*alto > 64*len(l.b)+ancho {
		return nil
	}
	sale := make([]byte, 0, ancho*alto)
	for i, n := range largos {
		fila := l.trozo(n)
		if l.mal {
			return nil
		}
		for len(fila) > 1 && len(sale) < (i+1)*ancho {
			k := int(int8(fila[0])) //nolint:gosec // con su signo
			fila = fila[1:]
			switch {
			case k >= 0:
				k = min(k+1, len(fila))
				sale = append(sale, fila[:k]...)
				fila = fila[k:]
			case k > -128:
				for range 1 - k {
					sale = append(sale, fila[0])
				}
				fila = fila[1:]
			}
		}
		// Una fila corta se completa, y una larga se corta: las demás no se corren.
		for len(sale) < (i+1)*ancho {
			sale = append(sale, 0)
		}
		sale = sale[:(i+1)*ancho]
	}
	return sale
}

// deMuestra es una imagen de un fichero nuevo, y lo que medía.
type deMuestra struct {
	d    model.Dibujo
	lado int
}

func (l *lector) nuevos() (pinceles []Pincel) {
	sub := l.i16()
	muestras, orden := map[string]deMuestra{}, []string{}
	var presets []arbol
	for len(l.b) >= 12 {
		if string(l.trozo(4)) != "8BIM" {
			break
		}
		que := string(l.trozo(4))
		n := l.i32()
		if n > len(l.b) {
			n = len(l.b) // cortado: lo que haya
		}
		bloque := lector{b: l.trozo(n)}
		switch que {
		case "samp":
			orden = bloque.muestras(sub, muestras)
		case "desc":
			bloque.i32()
			presets = bloque.descriptor(0).lista("Brsh")
		}
		if n%4 != 0 {
			l.trozo(min(4-n%4, len(l.b)))
		}
	}
	for _, p := range presets {
		if u, hay := p.pincel(muestras); hay && len(pinceles) < MaxPinceles {
			pinceles = append(pinceles, u)
		}
	}
	if len(pinceles) > 0 {
		return pinceles
	}
	// Sin descriptor quedan las imágenes.
	for _, id := range orden {
		m := muestras[id]
		pinceles = append(pinceles, Pincel{
			Radio: radioDe(float64(m.lado)), Dureza: 1,
			Punta: model.Punta{Params: map[string]float64{"separa": 0.25}, Dibujos: []model.Dibujo{m.d}},
		})
	}
	return pinceles
}

func (l *lector) muestras(sub int, todas map[string]deMuestra) (orden []string) {
	for len(l.b) > 4 && len(todas) < MaxPinceles {
		n := l.i32()
		una := lector{b: l.trozo(n)}
		if l.mal {
			break
		}
		l.trozo(min((4-n%4)%4, len(l.b)))
		id := string(una.trozo(min(una.u8(), len(una.b))))
		// Lo que hay entre el nombre y la imagen no lo cuenta nadie: es siempre lo mismo.
		salto := 47
		if sub == 2 {
			salto = 301
		}
		una.trozo(salto - 1 - len(id))
		if d, lado, hay := una.muestra(); hay {
			if _, repetida := todas[id]; !repetida {
				orden = append(orden, id)
			}
			todas[id] = deMuestra{d, lado}
		}
	}
	return orden
}

// arbol es un descriptor: sus valores son números, textos, listas u otros árboles.
type arbol map[string]any

func (a arbol) numero(k string) float64 { v, _ := a[k].(float64); return v }
func (a arbol) texto(k string) string   { v, _ := a[k].(string); return v }
func (a arbol) si(k string) bool        { v, _ := a[k].(bool); return v }
func (a arbol) dentro(k string) arbol   { v, _ := a[k].(arbol); return v }

func (a arbol) lista(k string) (l []arbol) {
	todo, _ := a[k].([]any)
	for _, v := range todo {
		if x, es := v.(arbol); es {
			l = append(l, x)
		}
	}
	return l
}

// maxHondo es cuánto se baja por un descriptor: los de verdad no pasan de seis.
const maxHondo = 16

func (l *lector) descriptor(hondo int) arbol {
	a := arbol{}
	if hondo > maxHondo {
		l.mal = true
		return a
	}
	l.unicode()
	l.clave()
	for n := l.i32(); n > 0 && !l.mal; n-- {
		k := l.clave()
		a[k] = l.valor(hondo)
	}
	return a
}

func (l *lector) valor(hondo int) any {
	switch tipo := string(l.trozo(4)); tipo {
	case "Objc", "GlbO":
		return l.descriptor(hondo + 1)
	case "VlLs":
		var v []any
		for n := l.i32(); n > 0 && !l.mal; n-- {
			v = append(v, l.valor(hondo+1))
		}
		return v
	case "doub":
		return l.f64()
	case "UntF":
		l.trozo(4)
		return l.f64()
	case "TEXT":
		return l.unicode()
	case "enum":
		l.clave()
		return l.clave()
	case "long":
		return float64(l.i32())
	case "comp":
		return float64(l.i32())*(1<<32) + float64(l.i32())
	case "bool":
		return l.u8() != 0
	case "tdta", "alis":
		l.trozo(l.i32())
	case "type", "GlbC":
		l.unicode()
		l.clave()
	default:
		l.mal = true // de lo que no se sabe cuánto ocupa no se puede seguir
	}
	return nil
}

// mandaEnABR es con qué cambia algo allí, en el orden de sus números.
var mandaEnABR = map[int]string{
	1: "distancia", 2: model.CanalPresion, 3: model.CanalInclinacion, 4: model.CanalRueda,
	5: "direccion", 6: "direccion", 7: model.CanalRotacion, 8: model.CanalRotacion,
}

// varia es cómo cambia algo: con lo que lo mande o, si no lo manda nada, al azar.
func (a arbol) varia(que, k string) []model.Variacion {
	v := a.dentro(k)
	if con := mandaEnABR[int(v.numero("bVTy"))]; con != "" {
		x := model.Variacion{Que: que, Con: con, Cuanto: 1}
		if minimo := v.numero("Mnm ") / 100; que != "angulo" && minimo > 0 {
			x.Cuanto = enCuartos(entre(1 - minimo))
		}
		if con == "distancia" {
			x.Curva = []float64{0, 1, 1, 0} // allí se va gastando
		}
		return []model.Variacion{x}
	}
	if jitter := entre(v.numero("jitter") / 100); jitter > 0 {
		return []model.Variacion{{Que: que, Con: "azar", Cuanto: enCuartos(jitter)}}
	}
	return nil
}

// volteado es un dibujo visto en un espejo, si se pide.
func volteado(d model.Dibujo, x, y bool) model.Dibujo {
	if !x && !y {
		return d
	}
	return model.NuevoDibujo(d.Ancho, d.Alto, d.Color, func(i, j int) [4]float64 {
		if x {
			i = d.Ancho - 1 - i
		}
		if y {
			j = d.Alto - 1 - j
		}
		return d.En(i, j)
	})
}

// pincel es uno de los ajustes, con la imagen que diga.
func (a arbol) pincel(muestras map[string]deMuestra) (p Pincel, hay bool) {
	b := a.dentro("Brsh")
	if b == nil {
		return p, false
	}
	p = Pincel{
		Nombre: recortado(a.texto("Nm  ")), Radio: radioDe(b.numero("Dmtr")), Dureza: 1,
		Punta: model.Punta{Params: deOficio(b.numero("Spcn")/100, b.numero("Rndn")/100, b.numero("Angl"))},
	}
	if v, es := b["Hrdn"].(float64); es {
		p.Dureza = entre(v / 100)
	}
	if id := b.texto("sampledData"); id != "" {
		m, esta := muestras[id]
		if !esta {
			return p, false
		}
		p.Punta.Dibujos = []model.Dibujo{volteado(m.d, b.si("flipX"), b.si("flipY"))}
	}
	var v []model.Variacion
	if a.si("useTipDynamics") {
		v = append(append(append(v, a.varia("tamanyo", "szVr")...), a.varia("angulo", "angleDynamics")...), a.varia("redondez", "roundnessDynamics")...)
	}
	if a.si("useScatter") {
		if s := entre(a.dentro("scatterDynamics").numero("jitter") / 200); s > 0 {
			v = append(v, model.Variacion{Que: "x", Con: "azar", Cuanto: enCuartos(s)}, model.Variacion{Que: "y", Con: "azar", Cuanto: enCuartos(s)})
		}
	}
	if a.si("usePaintDynamics") {
		v = append(append(v, a.varia("acumula", "opVr")...), a.varia("flujo", "prVr")...)
	}
	if a.si("useColorDynamics") {
		for _, c := range [][2]string{{"tono", "H   "}, {"saturacion", "Strt"}, {"luz", "Brgh"}} {
			if j := entre(a.numero(c[1]) / 100); j > 0 {
				v = append(v, model.Variacion{Que: c[0], Con: "azar", Cuanto: enCuartos(j)})
			}
		}
	}
	p.Punta.Varia = v
	if a.si("Wtdg") {
		p.Punta.Params["mojado"] = 1
	}
	return p, p.Punta.Valida() == nil
}
