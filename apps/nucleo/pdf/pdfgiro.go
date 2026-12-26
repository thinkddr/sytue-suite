// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Escribir derecho en una página girada.
//
// El visor gira la página (/Rotate) con todo lo que lleva encima, y una
// apariencia dibujada «hacia arriba» en el espacio de la página sale tumbada: la
// firma visible, el sello o el texto libre de un escaneo apaisado se leían de
// lado. Se dibujan en una caja con los lados cambiados y la /Matrix del flujo la
// gira; el lector la encaja después en el /Rect (§12.5.5).
package pdf

import "git.sytue.eu/sytue/one/apps/nucleo/pdffuente"

// cajaDerecha es la caja, desde (0, 0), en la que se dibuja derecho lo que va en
// `rect` en una página o un campo girados, y la /Matrix que la lleva a su sitio:
// nil sin giro (matrizDeGiro).
func cajaDerecha(rect [4]float64, giro int) ([4]float64, pdfArray) {
	m, w, h := matrizDeGiro(giro, rect[2]-rect[0], rect[3]-rect[1])
	return [4]float64{0, 0, w, h}, m
}

// enRecuadroDerecho lleva lo dibujado en `rect` como si la página no estuviera
// girada al sitio que le toca para verse derecho.
func enRecuadroDerecho(rect [4]float64, giro int) matriz {
	caja, m := cajaDerecha(rect, giro)
	a := matriz{1, 0, 0, 1, rect[0], rect[1]}
	if m != nil {
		for i := range a {
			v, _ := m[i].(float64)
			a[i] = v
		}
		a[4], a[5] = a[4]+rect[0], a[5]+rect[1]
	}
	w, h := rect[2]-rect[0], rect[3]-rect[1]
	if w <= 0 || h <= 0 {
		return a
	}
	return (matriz{caja[2] / w, 0, 0, caja[3] / h, 0, 0}).por(a)
}

// rectEn es el rectángulo, derecho, de lo que ocupa `r` pasado por `m`.
func rectEn(m matriz, r [4]float64) [4]float64 {
	x0, y0 := puntoEn(m, r[0], r[1])
	x1, y1 := puntoEn(m, r[2], r[3])
	return [4]float64{min(x0, x1), min(y0, y1), max(x0, x1), max(y0, y1)}
}

func puntoEn(m matriz, x, y float64) (float64, float64) {
	return m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]
}

// aSuVista lleva de la página a la hoja como se ve, con el origen abajo a la
// izquierda.
func aSuVista(p PDFPagina) matriz {
	return matrizBase(p).por(matriz{1, 0, 0, -1, 0, p.Alto})
}

// mismoSitio es dónde cae en la página `en` un recuadro puesto en `de`. Con el
// mismo giro es el mismo; con otro, el que se ve en el mismo sitio de la hoja y de
// la misma forma, sin salirse.
func mismoSitio(de, en PDFPagina, r [4]float64) [4]float64 {
	inv, ok := aSuVista(en).inversa()
	if de.Rotacion == en.Rotacion || !ok {
		return r
	}
	v := rectEn(aSuVista(de), r)
	w, h := v[2]-v[0], v[3]-v[1]
	x, y := max(min(v[0], en.Ancho-w), 0), max(min(v[1], en.Alto-h), 0)
	return rectEn(inv, [4]float64{x, y, x + w, y + h})
}

// escritorEnAnexo deja que pdffuente escriba su subconjunto entre los objetos
// nuevos de una actualización incremental.
type escritorEnAnexo struct {
	nuevos   map[int]objetoSalida
	reservar func() int
}

func (w escritorEnAnexo) Objeto(cuerpo string) int {
	n := w.reservar()
	w.nuevos[n] = objetoSalida{valor: objetoDeTexto(cuerpo)}
	return n
}

func (w escritorEnAnexo) Flujo(dict string, datos []byte) int {
	n := w.reservar()
	w.nuevos[n] = objetoSalida{valor: objetoDeTexto("<<" + dict + ">>"), flujo: datos, esFlujo: true}
	return n
}

// fuentePara escribe la letra con lo que se haya usado de ella y devuelve la
// referencia. Si no se puede, la Helvetica del visor.
func (l *letraAnot) fuentePara(w pdffuente.Escritor) pdfObj {
	if num, err := l.sub.Escribir(w); err == nil {
		return pdfRef{Num: num}
	}
	return fuenteDeCampo()
}
