// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Una marca de agua o un fondo que es, además, una capa del documento: sale en el panel de
// capas con su nombre y se puede apagar. Es lo que en otros editores se llama importar como
// capa.
package pdf

import (
	"fmt"
	"slices"
	"strings"
)

// MaxLayerName acota el nombre de una capa del documento.
const MaxLayerName = 100

// elementoDePagina es lo que dice ser la capa (§8.11.4.4, /PageElement), y por lo que se sabe
// que se hizo para esto: al quitar lo que lleva, se va también del panel (gruposSinUso).
func elementoDePagina(capa CapaTexto) pdfName {
	switch clase := claseDeCapa(capa); {
	case capa.Debajo:
		return "BG"
	case clase == "Header" || clase == "Footer":
		return "HF"
	}
	return "FG"
}

// grupoDeCapa es la capa del documento a la que va lo que se pone: la que ya se llame así o una
// nueva. Al cambiar algo que ya era una capa, el nombre nuevo es para la suya, que conserva su
// sitio en la lista y si se veía.
func (e *PDFEnsamblador) grupoDeCapa(doc *PDFDoc, capa CapaTexto, fuera *capasFuera) pdfObj {
	if capa.grupo == "" {
		return nil
	}
	suyo := 0
	if fuera != nil && len(fuera.series) == 1 {
		suyo = fuera.series[0].grupo
	}
	num := 0
	for _, c := range doc.CapasDelDocumento() {
		if c.Nombre == capa.grupo && (num == 0 || c.ID == suyo) {
			num = c.ID
		}
	}
	if num == 0 && suyo > 0 && slices.Contains(fuera.grupos, suyo) {
		num = suyo
		e.Parchear(doc, num, func(_ *PDFEnsamblador, dict pdfDict) { dict["Name"] = cadenaUTF16(capa.grupo) })
	}
	if num > 0 {
		if fuera != nil {
			fuera.grupos = slices.DeleteFunc(fuera.grupos, func(g int) bool { return g == num })
		}
		return e.copiarValor(doc, pdfRef{Num: num})
	}
	nueva := pdfRef{Num: e.reservar()}
	e.cuerpos[nueva.Num-1] = objetoSalida{valor: pdfDict{
		"Type": pdfName("OCG"), "Name": cadenaUTF16(capa.grupo),
		"Usage": pdfDict{"PageElement": pdfDict{"Subtype": elementoDePagina(capa)}},
	}}
	return nueva
}

// anotarGrupo pone una capa nueva la última de la lista, encendida. Una que ya estaba no se toca.
func (e *PDFEnsamblador) anotarGrupo(doc *PDFDoc, grupo pdfObj) {
	if e.extrasCatalogo == nil {
		e.extrasCatalogo = pdfDict{}
	}
	todas, ya := e.extrasCatalogo["OCProperties"]
	if !ya {
		todas = e.capasCombinadas([]*PDFDoc{doc})
	}
	props := e.copiaDeSalida(todas)
	capas := e.arrayDeSalida(props["OCGs"])
	if grupo == nil || slices.Contains(capas, grupo) {
		return
	}
	def := e.copiaDeSalida(props["D"])
	if len(capas) == 0 {
		def["Name"] = cadenaUTF16("Predeterminada") // PDF/A-2 lo exige
	}
	if def["Order"] == nil {
		def["Order"] = slices.Clone(capas)
	}
	def["Order"] = append(e.arrayDeSalida(def["Order"]), grupo)
	if e.deSalida(def["BaseState"]) == pdfName("OFF") {
		def["ON"] = append(e.arrayDeSalida(def["ON"]), grupo)
	}
	props["OCGs"], props["D"] = append(capas, grupo), def
	e.extrasCatalogo["OCProperties"] = props
}

// nombreDeGrupo lee el campo `capa`.
func nombreDeGrupo(campo string) (string, error) {
	nombre := strings.TrimSpace(campo)
	if len([]rune(nombre)) > MaxLayerName {
		return "", inputError(fmt.Sprintf("The layer name is too long (maximum %d characters).", MaxLayerName))
	}
	return nombre, nil
}
