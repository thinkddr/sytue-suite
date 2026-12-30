// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"image"
	"image/draw"
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Resplandor es el de una forma o una imagen: su radio, de 1 a 60 px, y su color «#RRGGBB». Se guarda
// «8 #2563EB». Son las reglas de `efectos.ts`.
type Resplandor struct {
	Radio int
	Color string
}

var resplandorRe = expresion.Perezosa(`^(\d{1,2}) (#[0-9a-fA-F]{6})$`)

// LeerResplandor lo lee; false si no lo es.
func LeerResplandor(s string) (Resplandor, bool) {
	m := resplandorRe.FindStringSubmatch(s)
	if m == nil {
		return Resplandor{}, false
	}
	n, err := strconv.Atoi(m[1])
	return Resplandor{Radio: n, Color: "#" + strings.ToUpper(m[2][1:])}, err == nil && n >= 1 && n <= 60
}

func (r Resplandor) String() string { return strconv.Itoa(r.Radio) + " " + r.Color }

// SanearResplandor es su texto tal como se guarda; "" si no lo es.
func SanearResplandor(s string) string {
	if r, ok := LeerResplandor(s); ok {
		return r.String()
	}
	return ""
}

// BordesSuaves es el radio de unos bordes suaves, de 1 a 50 px; 0 si no los lleva.
func BordesSuaves(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0.5 {
		return 0
	}
	return min(50, math.Floor(v+0.5))
}

// Reflejo es el de un objeto, debajo de él: qué parte se ve, en %, y a cuántos px empieza.
type Reflejo struct {
	Parte, Distancia int
}

// AlfaReflejo es su opacidad donde empieza (`ALFA_REFLEJO`).
const AlfaReflejo = 0.5

var reflejoRe = expresion.Perezosa(`^(\d{1,3}) (\d{1,2})$`)

// LeerReflejo lee uno guardado, `55 4`.
func LeerReflejo(s string) (Reflejo, bool) {
	m := reflejoRe.FindStringSubmatch(s)
	if m == nil {
		return Reflejo{}, false
	}
	parte, _ := strconv.Atoi(m[1]) // son cifras: lo acaba de mirar la expresión
	distancia, _ := strconv.Atoi(m[2])
	return Reflejo{Parte: parte, Distancia: distancia}, parte >= 1 && parte <= 100
}

func (r Reflejo) String() string { return strconv.Itoa(r.Parte) + " " + strconv.Itoa(r.Distancia) }

// SanearReflejo es el guardado como lo escribe la web, o "" si no es uno.
func SanearReflejo(s string) string {
	if r, ok := LeerReflejo(s); ok {
		return r.String()
	}
	return ""
}

// De es el reflejo de una imagen: su parte de abajo, del revés y apagándose.
func (r Reflejo) De(img image.Image) *image.NRGBA {
	b := img.Bounds()
	visto := float64(b.Dy()) * float64(r.Parte) / 100
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), min(b.Dy(), int(math.Ceil(visto)))))
	for y := range out.Rect.Dy() {
		draw.Draw(out, image.Rect(0, y, b.Dx(), y+1), img, image.Pt(b.Min.X, b.Max.Y-1-y), draw.Src)
		alfa := AlfaReflejo * max(0, 1-(float64(y)+0.5)/visto)
		for i := out.PixOffset(0, y) + 3; i < (y+1)*out.Stride; i += 4 {
			out.Pix[i] = uint8(float64(float64(out.Pix[i])*alfa) + 0.5)
		}
	}
	return out
}

// Interior es la sombra interior de una forma o de una imagen: cuánto se difumina y a qué distancia va, en
// px, y hacia dónde, en grados desde la derecha y como las agujas del reloj. Se guarda «5 4 45», que
// oscurece por dentro la esquina de arriba a la izquierda.
type Interior struct {
	Difuminado, Distancia, Grados int
}

var interiorRe = expresion.Perezosa(`^(\d{1,2}) (\d{1,2}) (\d{1,3})$`)

// LeerInterior lee una guardada.
func LeerInterior(s string) (Interior, bool) {
	m := interiorRe.FindStringSubmatch(s)
	if m == nil {
		return Interior{}, false
	}
	var n [3]int
	for i := range n {
		n[i], _ = strconv.Atoi(m[i+1]) // son cifras
	}
	return Interior{Difuminado: n[0], Distancia: n[1], Grados: n[2]}, n[0] <= 60 && n[1] <= 60 && n[0]+n[1] > 0 && n[2] < 360
}

func (i Interior) String() string {
	return strconv.Itoa(i.Difuminado) + " " + strconv.Itoa(i.Distancia) + " " + strconv.Itoa(i.Grados)
}

// SanearInterior es la guardada como la escribe la web, o "" si no es una.
func SanearInterior(s string) string {
	if i, ok := LeerInterior(s); ok {
		return i.String()
	}
	return ""
}

// Bisel es el del borde de una forma o de una imagen: redondo o recto, y cuánto mide en px. Se guarda
// «circle 6».
type Bisel struct {
	Recto bool
	Ancho int
}

var biselRe = expresion.Perezosa(`^(circle|angle) (\d{1,2})$`)

// LeerBisel lee uno guardado.
func LeerBisel(s string) (Bisel, bool) {
	m := biselRe.FindStringSubmatch(s)
	if m == nil {
		return Bisel{}, false
	}
	n, _ := strconv.Atoi(m[2]) // son cifras
	return Bisel{Recto: m[1] == "angle", Ancho: n}, n >= 1 && n <= 40
}

func (b Bisel) String() string {
	if b.Recto {
		return "angle " + strconv.Itoa(b.Ancho)
	}
	return "circle " + strconv.Itoa(b.Ancho)
}

// SanearBisel es el guardado como lo escribe la web, o "" si no es uno.
func SanearBisel(s string) string {
	if b, ok := LeerBisel(s); ok {
		return b.String()
	}
	return ""
}

// SombraDentro es lo que se pinta de los dos: la silueta corrida (DX, DY) y difuminada, y lo que queda fuera
// de ella, de ese color y con esa opacidad, sobre el objeto. En px. Con Canto, solo lo que además queda dentro
// de la corrida al revés: el canto que da la espalda a la luz ni se aclara ni se oscurece donde se juntan.
type SombraDentro struct {
	DX    float64 `json:"dx"`
	DY    float64 `json:"dy"`
	Sigma float64 `json:"sigma"`
	Color string  `json:"color"`
	Alfa  float64 `json:"alfa"`
	Canto bool    `json:"canto"`
}

// SombrasDentro son las de una sombra interior y un bisel, en el orden en que se pintan. La luz del bisel
// viene de arriba a la izquierda (`sombrasDentro`).
func SombrasDentro(interior, bisel string) []SombraDentro {
	var out []SombraDentro
	if i, ok := LeerInterior(interior); ok {
		s, c := math.Sincos(float64(i.Grados) * math.Pi / 180)
		d := float64(i.Distancia)
		out = append(out, SombraDentro{centesimas(d * c), centesimas(d * s), float64(i.Difuminado) / 2, "#000000", 0.5, false})
	}
	if b, ok := LeerBisel(bisel); ok {
		d, sigma := float64(b.Ancho)/2, float64(b.Ancho)/2
		if b.Recto { // una cara plana, con la arista marcada
			d, sigma = float64(b.Ancho), float64(b.Ancho)/12
		}
		out = append(out, SombraDentro{d, d, centesimas(sigma), "#FFFFFF", 0.6, true}, SombraDentro{-d, -d, centesimas(sigma), "#000000", 0.45, true})
	}
	return out
}

func centesimas(v float64) float64 { return math.Floor(v*100+0.5) / 100 }
