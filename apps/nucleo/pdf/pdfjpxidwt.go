// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Wavelet inversa y transformada de color (ISO 15444-1 §F y §G).
//
// Lo que sale de EBCOT son coeficientes de subbanda, no píxeles. Esto los
// devuelve a la imagen: primero deshaciendo la descomposición nivel a nivel, y
// después la mezcla de componentes, si la hubo.
//
// Hay dos wavelets y no son intercambiables:
//
//   - 5/3, reversible y con aritmética entera. Es la del modo SIN PÉRDIDA, que
//     es como se digitaliza un expediente o un plano.
//   - 9/7, irreversible y en coma flotante. Es la del modo con pérdida.
//
// Aplicar una donde toca la otra no da error: da una imagen borrosa o con un
// cuadriculado fino, que es de las cosas que más cuesta atribuir mirando.
package pdf

// Coeficientes del lifting 9/7 (tabla F.4).
const (
	jpxAlfa  = -1.586134342059924
	jpxBeta  = -0.052980118572961
	jpxGama  = 0.882911075530934
	jpxDelta = 0.443506852043971
	jpxK     = 1.230174104914001
)

/*
idwt53Linea deshace una línea con la wavelet 5/3 entera, en el sitio.

`y` llega ENTRELAZADO: en las posiciones de paridad par (contando desde `i0`,
el índice de la primera muestra en la rejilla) los coeficientes de baja
frecuencia y en las impares los de alta. `i0` no siempre es par: una subbanda
puede empezar en impar, y ahí se invierten los papeles. Darlo por hecho
descoloca la línea medio píxel.
*/
func idwt53Linea(y []int32, i0 int) {
	n := len(y)
	if n == 0 {
		return
	}
	if n == 1 {
		// Una sola muestra: si es de alta frecuencia se divide, si es de baja se
		// queda igual (§F.3.7).
		if i0&1 != 0 {
			y[0] /= 2
		}
		return
	}
	par := i0 & 1 // índice de la primera muestra de baja frecuencia
	// Paso 1: las bajas se corrigen con sus altas vecinas.
	for i := par; i < n; i += 2 {
		y[i] -= pisoDiv(vecinoIzq(y, i)+vecinoDer(y, i)+2, 4)
	}
	// Paso 2: las altas se corrigen con las bajas YA corregidas.
	for i := 1 - par; i < n; i += 2 {
		y[i] += pisoDiv(vecinoIzq(y, i)+vecinoDer(y, i), 2)
	}
}

// vecinoIzq y vecinoDer leen con extensión SIMÉTRICA: el borde se refleja, que
// es continuar la señal como si estuviera espejada. Extenderlo con ceros deja
// una línea oscura en cada borde de cada tile, o sea una cuadrícula.
func vecinoIzq[T int32 | float32](y []T, i int) T {
	if i == 0 {
		return y[1]
	}
	return y[i-1]
}

func vecinoDer[T int32 | float32](y []T, i int) T {
	if i == len(y)-1 {
		return y[i-1]
	}
	return y[i+1]
}

/*
pisoDiv divide redondeando SIEMPRE hacia abajo.

Go trunca hacia cero: `-5/4` da -1 y la norma pide -2. Los coeficientes de una
wavelet son negativos la mitad de las veces, así que usar la división de Go
rompe la reversibilidad de la 5/3 —el modo SIN PÉRDIDA deja de serlo— y siembra
la imagen de píxeles desviados en uno.
*/
func pisoDiv(a, b int32) int32 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// idwt97Linea deshace una línea con la wavelet 9/7, en el sitio.
func idwt97Linea(y []float32, i0 int) {
	n := len(y)
	if n == 0 {
		return
	}
	if n == 1 {
		if i0&1 != 0 {
			y[0] /= 2
		}
		return
	}
	par := i0 & 1
	// Escalado (§F.3.8.2): las bajas por K y las altas por 1/K. Al revés es la
	// transformada DIRECTA, y la imagen sale con el contraste desbocado.
	for i := par; i < n; i += 2 {
		y[i] *= jpxK
	}
	for i := 1 - par; i < n; i += 2 {
		y[i] *= 1 / jpxK
	}
	// Cuatro pasos de lifting, en el orden inverso al de la descomposición y con
	// el signo cambiado. Invertir el orden es lo que lo hace exacto.
	liftingInverso(y, par, jpxDelta)
	liftingInverso(y, 1-par, jpxGama)
	liftingInverso(y, par, jpxBeta)
	liftingInverso(y, 1-par, jpxAlfa)
}

// liftingInverso resta k·(vecinos) a las muestras que empiezan en `desde`.
func liftingInverso(y []float32, desde int, k float32) {
	for i := desde; i < len(y); i += 2 {
		y[i] -= k * (vecinoIzq(y, i) + vecinoDer(y, i))
	}
}

// reflejar devuelve el índice dentro del array usando extensión simétrica. Lo
// usa la transformada directa de los checks.
func reflejar(i, n int) int {
	if n == 1 {
		return 0
	}
	periodo := 2 * (n - 1)
	i %= periodo
	if i < 0 {
		i += periodo
	}
	if i >= n {
		i = periodo - i
	}
	return i
}

/*
idwtNivel deshace UN nivel sobre el búfer del tile-componente.

El búfer va en la disposición de Mallat: en la esquina superior izquierda de
`ancho × alto` están la LL (`bajasX × bajasY`) y a su derecha la HL, debajo la
LH y en diagonal la HH. Cada fila se entrelaza —bajas en la paridad de x0,
altas en la otra— y se transforma; después, cada columna. La norma manda
primero las filas (2D_SR, §F.3.2): con la 5/3 el redondeo hace que el orden
importe.
*/
func idwtNivel[T int32 | float32](buf []T, paso, ancho, alto, bajasX, bajasY, x0, y0 int, linea func([]T, int)) {
	tmp := make([]T, max(ancho, alto))
	if ancho > 1 || x0&1 != 0 {
		for y := 0; y < alto; y++ {
			fila := buf[y*paso : y*paso+ancho]
			entrelazar(tmp[:ancho], fila, bajasX, x0)
			linea(tmp[:ancho], x0)
			copy(fila, tmp[:ancho])
		}
	}
	if alto > 1 || y0&1 != 0 {
		col := make([]T, alto)
		for x := 0; x < ancho; x++ {
			for y := 0; y < alto; y++ {
				col[y] = buf[y*paso+x]
			}
			entrelazar(tmp[:alto], col, bajasY, y0)
			linea(tmp[:alto], y0)
			for y := 0; y < alto; y++ {
				buf[y*paso+x] = tmp[y]
			}
		}
	}
}

// entrelazar pasa de «bajas | altas» a la intercalación según la paridad del
// primer índice.
func entrelazar[T int32 | float32](dst, src []T, bajas, i0 int) {
	par := i0 & 1
	b, a := 0, bajas
	for i := range dst {
		if i&1 == par {
			dst[i] = src[b]
			b++
		} else {
			dst[i] = src[a]
			a++
		}
	}
}

/*
rctInversa deshace la transformada reversible de componentes (§G.2).

Es la que acompaña a la wavelet 5/3, y es entera y exacta. Convierte el YUV
reversible del códec de vuelta a RGB.
*/
func rctInversa(y, u, v []int32) {
	for i := range y {
		// Piso, no truncado: las crominancias son negativas la mitad del tiempo y
		// con la división de Go la transformada deja de ser exacta.
		g := y[i] - pisoDiv(u[i]+v[i], 4)
		r := v[i] + g
		b := u[i] + g
		y[i], u[i], v[i] = r, g, b
	}
}

/*
ictInversa deshace la transformada irreversible (§G.3): el YCbCr de toda la
vida, el mismo que usa JPEG.
*/
func ictInversa(y, cb, cr []float32) {
	for i := range y {
		r := y[i] + 1.402*cr[i]
		g := y[i] - 0.34413*cb[i] - 0.71414*cr[i]
		b := y[i] + 1.772*cb[i]
		y[i], cb[i], cr[i] = r, g, b
	}
}
