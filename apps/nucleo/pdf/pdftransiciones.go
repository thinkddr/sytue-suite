// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"slices"
)

// Transicion es cómo entra una página al presentar el documento a toda la pantalla (`/Trans`) y
// cuánto se queda antes de pasar sola (`/Dur`): ISO 32000-1 §12.4.4.
type Transicion struct {
	// Estilo es el de la norma: «Split», «Wipe»… Vacío, la página entra de golpe.
	Estilo string `json:"estilo,omitempty"`
	// Segundos es lo que dura el efecto.
	Segundos float64 `json:"segundos,omitempty"`
	// Vertical: las bandas son verticales. Solo Split y Blinds.
	Vertical bool `json:"vertical,omitempty"`
	// HaciaFuera: del centro a los bordes, y no al revés. Solo Split, Box y Fly.
	HaciaFuera bool `json:"hacia_fuera,omitempty"`
	// Grados es hacia dónde va, en contra del reloj desde «de izquierda a derecha». En Fly, -1
	// es que no se mueve: solo cambia de tamaño.
	Grados int `json:"grados,omitempty"`
	// Escala es la del principio, o la del final si va hacia fuera. Solo Fly.
	Escala float64 `json:"escala,omitempty"`
	// Espera son los segundos que se queda la página; 0, hasta que alguien pase.
	Espera float64 `json:"espera,omitempty"`
}

// gradosDeTransicion son los estilos de la norma con las direcciones que admite cada uno.
var gradosDeTransicion = map[string][]int{
	"Split": nil, "Blinds": nil, "Box": nil, "Dissolve": nil, "Fade": nil,
	"Wipe": {0, 90, 180, 270}, "Glitter": {0, 270, 315},
	"Fly": {0, 270, -1}, "Push": {0, 270}, "Cover": {0, 270}, "Uncover": {0, 270},
}

const (
	maxSegundosDeTransicion = 60
	maxEspera               = 24 * 60 * 60
)

// transicionDe es la de esa página; nil si entra de golpe y se queda. Lo que no es de la norma
// se lee como si no estuviera.
func (d *PDFDoc) transicionDe(pagina int) *Transicion {
	dict := d.paginas[pagina].dict
	var t Transicion
	if dur, ok := numeroPDF(d.resolver(dict["Dur"])); ok && dur > 0 {
		t.Espera = min(dur, maxEspera)
	}
	tr, _ := d.resolver(dict["Trans"]).(pdfDict)
	estilo, _ := d.resolver(tr["S"]).(pdfName)
	if grados, ok := gradosDeTransicion[string(estilo)]; ok {
		t.Estilo, t.Segundos = string(estilo), 1
		if s, ok := numeroPDF(d.resolver(tr["D"])); ok && s >= 0 {
			t.Segundos = min(s, maxSegundosDeTransicion)
		}
		t.Vertical = conBandas(t.Estilo) && d.resolver(tr["Dm"]) == pdfObj(pdfName("V"))
		t.HaciaFuera = conSentido(t.Estilo) && d.resolver(tr["M"]) == pdfObj(pdfName("O"))
		if g, ok := numeroPDF(d.resolver(tr["Di"])); ok && slices.Contains(grados, int(g)) {
			t.Grados = int(g)
		}
		if t.Estilo == "Fly" {
			if d.resolver(tr["Di"]) == pdfObj(pdfName("None")) {
				t.Grados = -1
			}
			if e, ok := numeroPDF(d.resolver(tr["SS"])); ok && e >= 0 && e <= 10 {
				t.Escala = e
			}
		}
	}
	if t == (Transicion{}) {
		return nil
	}
	return &t
}

func conBandas(estilo string) bool  { return estilo == "Split" || estilo == "Blinds" }
func conSentido(estilo string) bool { return estilo == "Split" || estilo == "Box" || estilo == "Fly" }

// CambiarTransicionesPDF pone esa transición y esa espera a unas páginas (desde 0), o se las
// quita con una Transicion vacía.
func CambiarTransicionesPDF(doc *PDFDoc, paginas []int, t Transicion) ([]byte, error) {
	if doc == nil || len(paginas) == 0 {
		return nil, inputError("Say which pages to change.")
	}
	if err := t.valida(); err != nil {
		return nil, err
	}
	doc, err := doc.paraAnexar()
	if err != nil {
		return nil, err
	}
	return doc.anexarOReescribir(func(d *PDFDoc) ([]byte, error) {
		e, err := nuevoAnexo(d)
		if err != nil {
			return nil, err
		}
		cambiados := map[int]objetoSalida{}
		for _, i := range paginas {
			if i < 0 || i >= len(d.paginas) {
				return nil, inputError(fmt.Sprintf("Page %d does not exist.", i+1))
			}
			num := d.paginas[i].num
			nodo, ok := d.resolver(pdfRef{Num: num}).(pdfDict)
			if num == 0 || !ok {
				return nil, fmt.Errorf("%w: una página no es un objeto propio", ErrInvalidaFirmas)
			}
			pagina := copiaLlana(nodo)
			delete(pagina, "Trans")
			delete(pagina, "Dur")
			if t.Estilo != "" {
				pagina["Trans"] = t.dict()
			}
			if t.Espera > 0 {
				pagina["Dur"] = t.Espera
			}
			cambiados[num] = objetoSalida{valor: pagina}
		}
		return anexar(d, e, cambiados)
	})
}

// valida dice qué no es de la norma.
func (t Transicion) valida() error {
	if !finitos(t.Segundos, t.Espera, t.Escala) || t.Segundos < 0 || t.Segundos > maxSegundosDeTransicion ||
		t.Espera < 0 || t.Espera > maxEspera || t.Escala < 0 || t.Escala > 10 {
		return inputError("The times of the transition are out of range.")
	}
	grados, ok := gradosDeTransicion[t.Estilo]
	switch {
	case t.Estilo == "":
		return nil
	case !ok:
		return inputError(fmt.Sprintf("%q is not a page transition.", t.Estilo))
	case t.Grados != 0 && !slices.Contains(grados, t.Grados):
		return inputError(fmt.Sprintf("%s can't go in that direction.", t.Estilo))
	}
	return nil
}

// dict es su `/Trans`.
func (t Transicion) dict() pdfDict {
	dict := pdfDict{"Type": pdfName("Trans"), "S": pdfName(t.Estilo), "D": t.Segundos}
	if t.Vertical && conBandas(t.Estilo) {
		dict["Dm"] = pdfName("V")
	}
	if t.HaciaFuera && conSentido(t.Estilo) {
		dict["M"] = pdfName("O")
	}
	switch {
	case t.Grados == -1:
		dict["Di"] = pdfName("None")
	case t.Grados != 0:
		dict["Di"] = int64(t.Grados)
	}
	if t.Estilo == "Fly" && t.Escala > 0 {
		dict["SS"] = t.Escala
	}
	return dict
}
