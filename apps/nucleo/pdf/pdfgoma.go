// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"slices"
)

/*
La goma del lápiz: por donde pasa se borra lo dibujado a mano alzada (/Ink). Un trazo que
se corta por en medio queda en dos, y el comentario del que no queda ninguno se borra. Lo
demás —formas, flechas, sellos, el texto— no lo toca.
*/

// PasadaDeGoma es por dónde pasa en una página, en sus coordenadas.
type PasadaDeGoma struct {
	Pagina int          `json:"pagina"` // desde 0
	Puntos [][2]float64 `json:"puntos"`
	Radio  float64      `json:"radio"`
}

const (
	// maxPuntosDeGoma acota una petición: cada uno se compara con todos los del lápiz.
	maxPuntosDeGoma = 2000
	maxRadioDeGoma  = 100
	// restoDeTrazo es, en puntos, el trozo que ya no se guarda: quedaría una mota.
	restoDeTrazo = 0.5
)

// ErrNadaQueBorrar: la goma no toca ningún trazo del lápiz.
var ErrNadaQueBorrar = &OperationFailure{Status: 422, Code: "pdf_nothing_to_erase", Message: "There is no pen stroke there."}

// BorrarTrazosPDF devuelve el documento sin lo que toca la goma. Se guarda como cualquier
// otro cambio de un comentario (CambiarComentariosPDF): anexado, y cambiar uno que ya
// estaba firmado se pregunta.
func BorrarTrazosPDF(doc *PDFDoc, pasadas []PasadaDeGoma) ([]byte, error) {
	if err := comprobarPasadas(doc, pasadas); err != nil {
		return nil, err
	}
	l := &lienzo{d: doc}
	var cambios []ComentarioCambiado
	var vacios []int
	bloqueados := false
	for i, c := range doc.comentariosEnumerados() {
		if sub, _ := doc.resolver(c.dict["Subtype"]).(pdfName); sub != "Ink" {
			continue
		}
		dict := copiaLlana(c.dict)
		l.geometriaEnSuCaja(dict)
		quedan, toca := l.trazosQueQuedan(dict, c.pagina, pasadas)
		f, _ := comoEntero(doc.resolver(dict["F"]))
		cambio := ComentarioCambiado{Indice: i, trazos: quedan}
		switch {
		case !toca:
		case cambio.bloqueado(f):
			bloqueados = true
		case len(quedan) == 0:
			vacios = append(vacios, i)
		default:
			cambios = append(cambios, cambio)
		}
	}
	if len(cambios) == 0 && len(vacios) == 0 {
		if bloqueados {
			return nil, ErrComentarioBloqueado
		}
		return nil, ErrNadaQueBorrar
	}
	if len(cambios) == 0 {
		return BorrarAnotacionesPDF(doc, vacios)
	}
	out, err := CambiarComentariosPDF(doc, cambios)
	if err != nil || len(vacios) == 0 {
		return out, err
	}
	cambiado, err := doc.releer(out)
	if err != nil {
		return nil, err
	}
	cambiado.invalidarFirmas = doc.invalidarFirmas
	return BorrarAnotacionesPDF(cambiado, vacios)
}

func comprobarPasadas(doc *PDFDoc, pasadas []PasadaDeGoma) error {
	puntos := 0
	for _, g := range pasadas {
		if g.Pagina < 0 || g.Pagina >= doc.NumPaginas() {
			return inputError(fmt.Sprintf("There is no page %d.", g.Pagina+1))
		}
		if !(g.Radio > 0 && g.Radio <= maxRadioDeGoma) {
			return inputError("That is not an eraser size.")
		}
		for _, p := range g.Puntos {
			if !finitos(p[:]...) {
				return inputError("Those points are not on the page.")
			}
		}
		puntos += len(g.Puntos)
	}
	if puntos == 0 || puntos > maxPuntosDeGoma {
		return inputError(fmt.Sprintf("The eraser needs between 1 and %d points.", maxPuntosDeGoma))
	}
	return nil
}

// trazosQueQuedan son los de un comentario del lápiz tras pasar la goma por su página.
func (l *lienzo) trazosQueQuedan(dict pdfDict, pagina int, pasadas []PasadaDeGoma) (quedan [][][2]float64, toca bool) {
	grosor, _, _ := l.bordeDeAnotacion(dict)
	lista, _ := l.d.resolver(dict["InkList"]).(pdfArray)
	for _, t := range lista {
		v := l.reales(t)
		if len(v) < 2 {
			continue
		}
		trazo := make([][2]float64, len(v)/2)
		for i := range trazo {
			trazo[i] = [2]float64{v[2*i], v[2*i+1]}
		}
		trozos := [][][2]float64{trazo}
		for _, g := range pasadas {
			if g.Pagina != pagina {
				continue
			}
			// El borde del trazo sobresale medio grosor: así el corte cae donde la goma acaba.
			var resto [][][2]float64
			for _, x := range trozos {
				partes, tocado := g.partir(x, g.Radio+grosor/2)
				resto, toca = append(resto, partes...), toca || tocado
			}
			trozos = resto
		}
		quedan = append(quedan, trozos...)
	}
	return quedan, toca
}

// partir quita de un trazo lo que queda a menos de `radio` de por donde pasa la goma.
func (g PasadaDeGoma) partir(trazo [][2]float64, radio float64) (quedan [][][2]float64, toca bool) {
	entero := trazo
	if len(trazo) == 1 {
		trazo = [][2]float64{trazo[0], trazo[0]} // un toque
	}
	var abierto [][2]float64
	seguir := func(a, b [2]float64) {
		if abierto == nil {
			abierto = append(abierto, a)
		}
		abierto = append(abierto, b)
	}
	cerrar := func() {
		if largoDe(abierto) > restoDeTrazo {
			quedan = append(quedan, abierto)
		}
		abierto = nil
	}
	for i := 1; i < len(trazo); i++ {
		a, b := trazo[i-1], trazo[i]
		en := func(t float64) [2]float64 { return [2]float64{a[0] + t*(b[0]-a[0]), a[1] + t*(b[1]-a[1])} }
		desde := 0.0
		for _, q := range g.borrado(a, b, radio) {
			toca = true
			if q[0] > desde {
				seguir(en(desde), en(q[0]))
			}
			cerrar()
			desde = max(desde, q[1])
		}
		if desde < 1 {
			seguir(en(desde), b)
		}
	}
	if !toca {
		return [][][2]float64{entero}, false
	}
	cerrar()
	return quedan, true
}

// borrado son los tramos del segmento, de 0 a 1 y en orden, por los que pasa la goma.
func (g PasadaDeGoma) borrado(a, b [2]float64, radio float64) [][2]float64 {
	var out [][2]float64
	for i, p := range g.Puntos {
		q := p // el primero, él solo
		if i > 0 {
			q = g.Puntos[i-1]
		}
		if min(p[0], q[0])-radio > max(a[0], b[0]) || max(p[0], q[0])+radio < min(a[0], b[0]) ||
			min(p[1], q[1])-radio > max(a[1], b[1]) || max(p[1], q[1])+radio < min(a[1], b[1]) {
			continue
		}
		if t := tramoCerca(a, b, p, q, radio); t[0] <= t[1] {
			out = append(out, t)
		}
	}
	slices.SortFunc(out, func(x, y [2]float64) int { return -cmpDescendente(x[0], y[0]) })
	return out
}

// ningunTramo es uno vacío: empieza después de acabar.
var ningunTramo = [2]float64{math.Inf(1), math.Inf(-1)}

// tramoCerca es el tramo del segmento a–b, de 0 a 1, que queda a menos de `radio` del segmento
// p–q. Lo que cubre la goma entre dos puntos es convexo, así que el tramo es uno: el que
// abarca los de sus dos extremos redondos y el del rectángulo que hay entre ellos.
func tramoCerca(a, b, p, q [2]float64, radio float64) [2]float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	out := ningunTramo
	unir := func(t [2]float64) {
		if t[0] <= t[1] {
			out = [2]float64{min(out[0], t[0]), max(out[1], t[1])}
		}
	}
	for _, c := range [][2]float64{p, q} {
		// |a + t·d − c| ≤ radio
		x, y := a[0]-c[0], a[1]-c[1]
		m, n, k := dx*dx+dy*dy, x*dx+y*dy, x*x+y*y-radio*radio
		if m == 0 {
			if k <= 0 {
				unir([2]float64{0, 1})
			}
			continue
		}
		if raiz := n*n - m*k; raiz >= 0 {
			raiz = math.Sqrt(raiz)
			unir([2]float64{max((-n-raiz)/m, 0), min((-n+raiz)/m, 1)})
		}
	}
	largo := math.Hypot(q[0]-p[0], q[1]-p[1])
	if largo == 0 {
		return out
	}
	ux, uy := (q[0]-p[0])/largo, (q[1]-p[1])/largo
	x, y := a[0]-p[0], a[1]-p[1]
	t := entreDos([2]float64{0, 1}, x*ux+y*uy, dx*ux+dy*uy, 0, largo)
	unir(entreDos(t, x*uy-y*ux, dx*uy-dy*ux, -radio, radio))
	return out
}

// entreDos recorta el tramo a donde v + t·d va de `menor` a `mayor`.
func entreDos(tramo [2]float64, v, d, menor, mayor float64) [2]float64 {
	if d == 0 {
		if v < menor || v > mayor {
			return ningunTramo
		}
		return tramo
	}
	t0, t1 := (menor-v)/d, (mayor-v)/d
	return [2]float64{max(tramo[0], min(t0, t1)), min(tramo[1], max(t0, t1))}
}
