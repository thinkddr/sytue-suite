// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package codigos

// tamanoDM es un tamaño cuadrado de ECC 200 (tabla 7): módulos por lado, regiones por lado,
// palabras de datos y de corrección, y en cuántos bloques se intercalan.
type tamanoDM struct{ lado, regiones, datos, ecc, bloques int }

var tamanosDM = []tamanoDM{
	{10, 1, 3, 5, 1},
	{12, 1, 5, 7, 1},
	{14, 1, 8, 10, 1},
	{16, 1, 12, 12, 1},
	{18, 1, 18, 14, 1},
	{20, 1, 22, 18, 1},
	{22, 1, 30, 20, 1},
	{24, 1, 36, 24, 1},
	{26, 1, 44, 28, 1},
	{32, 2, 62, 36, 1},
	{36, 2, 86, 42, 1},
	{40, 2, 114, 48, 1},
	{44, 2, 144, 56, 1},
	{48, 2, 174, 68, 1},
	{52, 2, 204, 84, 2},
	{64, 4, 280, 112, 2},
	{72, 4, 368, 144, 4},
	{80, 4, 456, 192, 4},
	{88, 4, 576, 224, 4},
	{96, 4, 696, 272, 4},
	{104, 4, 816, 336, 6},
	{120, 6, 1050, 408, 6},
	{132, 6, 1304, 496, 8},
	{144, 6, 1558, 620, 10},
}

// DataMatrix es el código del texto, del tamaño más pequeño en el que cabe.
func DataMatrix(texto string) (*Codigo, error) {
	datos := palabrasDM(texto)
	for _, t := range tamanosDM {
		if len(datos) <= t.datos {
			return dibujarDM(t, conCorreccionDM(rellenarDM(datos, t.datos), t)), nil
		}
	}
	return nil, ErrNoCabe
}

// palabrasDM es el texto en ASCII, con las cifras de dos en dos, o en bytes si ocupa menos.
func palabrasDM(texto string) []byte {
	var out []byte
	if !esASCII(texto) {
		out = append(out, 241, eciUTF8+1)
	}
	esCifra := func(i int) bool { return i < len(texto) && texto[i] >= '0' && texto[i] <= '9' }
	enASCII := append([]byte{}, out...)
	for i := 0; i < len(texto); i++ {
		switch b := texto[i]; {
		case esCifra(i) && esCifra(i+1):
			enASCII = append(enASCII, 130+(b-'0')*10+texto[i+1]-'0')
			i++
		case b >= 128:
			enASCII = append(enASCII, 235, b-127)
		default:
			enASCII = append(enASCII, b+1)
		}
	}
	n := len(texto)
	if n+3 >= len(enASCII) {
		return enASCII
	}
	// En bytes, la longitud y ellos van revueltos con su posición, para que no salgan manchas.
	out = append(out, 231)
	revuelto := func(b byte) { out = append(out, b+byte(149*(len(out)+1)%255+1)) }
	if n < 250 {
		revuelto(byte(n))
	} else {
		revuelto(byte(n/250 + 249)) //nolint:gosec // n no pasa de 1556: lo que no cabe no se dibuja
		revuelto(byte(n % 250))
	}
	for i := range n {
		revuelto(texto[i])
	}
	return out
}

// rellenarDM completa las palabras de datos: un 129 y, desde ahí, revuelto.
func rellenarDM(datos []byte, hasta int) []byte {
	for primero := true; len(datos) < hasta; primero = false {
		if primero {
			datos = append(datos, 129)
			continue
		}
		v := 129 + 149*(len(datos)+1)%253 + 1
		if v > 254 {
			v -= 254
		}
		datos = append(datos, byte(v)) //nolint:gosec // de 1 a 254
	}
	return datos
}

func conCorreccionDM(datos []byte, t tamanoDM) []byte {
	out := append(append([]byte{}, datos...), make([]byte, t.ecc)...)
	for b := range t.bloques {
		var bloque []byte
		for i := b; i < len(datos); i += t.bloques {
			bloque = append(bloque, datos[i])
		}
		for i, e := range campoDataMatrix.resto(bloque, t.ecc/t.bloques, 1) {
			out[len(datos)+b+i*t.bloques] = e
		}
	}
	return out
}

// dibujarDM pone las palabras y, en cada región, su marco: una escuadra oscura a la izquierda
// y abajo, y un borde alterno arriba y a la derecha.
func dibujarDM(t tamanoDM, palabras []byte) *Codigo {
	c := nuevoCodigo(t.lado, t.lado)
	c.Margen = 1
	region := t.lado / t.regiones
	for y := range t.lado {
		for x := range t.lado {
			rx, ry := x%region, y%region
			if rx == 0 || ry == region-1 || ry == 0 && rx%2 == 0 || rx == region-1 && ry%2 == 1 {
				c.pintar(x, y)
			}
		}
	}
	util := region - 2
	n := util * t.regiones
	for i, bit := range colocarDM(n) {
		// bit es la palabra y su bit, desde 1; 0, los dos módulos oscuros que sobran en una esquina.
		if bit > 0 && palabras[(bit-1)/8]>>(7-(bit-1)%8)&1 == 0 || bit < 0 {
			continue
		}
		x, y := i%n, i/n
		c.pintar(x/util*region+x%util+1, y/util*region+y%util+1)
	}
	return c
}

// esquinaDM es la forma de la palabra que cae en una esquina al empezar una diagonal ahí.
func esquinaDM(n, f, c int) (sitios [8][2]int, ok bool) {
	u := n - 1
	switch {
	case f == n && c == 0:
		return [8][2]int{{u, 0}, {u, 1}, {u, 2}, {0, u - 1}, {0, u}, {1, u}, {2, u}, {3, u}}, true
	case f == n-2 && c == 0 && n%4 != 0:
		return [8][2]int{{u - 2, 0}, {u - 1, 0}, {u, 0}, {0, u - 3}, {0, u - 2}, {0, u - 1}, {0, u}, {1, u}}, true
	case f == n+4 && c == 2 && n%8 == 0:
		return [8][2]int{{u, 0}, {u, u}, {0, u - 2}, {0, u - 1}, {0, u}, {1, u - 2}, {1, u - 1}, {1, u}}, true
	}
	return sitios, false
}

// colocarDM reparte los bits por la rejilla de n × n que queda sin los marcos (anexo F): cada
// palabra, en diagonal y con forma de escuadra, y cuatro formas más para las esquinas.
// Devuelve, por módulo, 8 × palabra + bit + 1; -1, en claro.
func colocarDM(n int) []int {
	m := make([]int, n*n)
	palabra := 0
	poner := func(sitios [8][2]int) {
		for bit, s := range sitios {
			f, c := s[0], s[1]
			if f < 0 {
				f, c = f+n, c+4-(n+4)%8
			}
			if c < 0 {
				f, c = f+4-(n+4)%8, c+n
			}
			m[f*n+c] = palabra*8 + bit + 1
		}
		palabra++
	}
	escuadra := func(f, c int) {
		if f >= 0 && f < n && c >= 0 && c < n && m[f*n+c] == 0 {
			poner([8][2]int{{f - 2, c - 2}, {f - 2, c - 1}, {f - 1, c - 2}, {f - 1, c - 1}, {f - 1, c}, {f, c - 2}, {f, c - 1}, {f, c}})
		}
	}
	for f, c := 4, 0; f < n || c < n; {
		if sitios, ok := esquinaDM(n, f, c); ok {
			poner(sitios)
		}
		for ; f >= 0 && c < n; f, c = f-2, c+2 {
			escuadra(f, c)
		}
		for f, c = f+1, c+3; f < n && c >= 0; f, c = f+2, c-2 {
			escuadra(f, c)
		}
		f, c = f+3, c+1
	}
	for i, v := range m {
		if v == 0 {
			m[i] = -1
		}
	}
	if m[n*n-1] < 0 { // la esquina que no llena ninguna palabra
		m[n*n-1], m[n*n-n-2] = 0, 0
	}
	return m
}
