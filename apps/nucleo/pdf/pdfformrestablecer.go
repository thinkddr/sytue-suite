// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"strconv"
	"strings"
)

// «Restablecer formulario»: cada campo vuelve a su valor por defecto (/DV), y
// el que no trae, a vacío (§12.7.6.3). Es el menú de Acrobat y de Foxit y la
// acción ResetForm de los botones «Borrar» de tantos impresos.
//
// No es otro escritor: es un relleno con los valores por defecto, así que los
// totales se recalculan, las apariencias se redibujan con la misma letra y, en
// un documento firmado, va en una revisión anexa como cualquier relleno.

// Restablecimiento es la acción ResetForm: los campos que nombra (todos si no
// nombra ninguno) o, con Excepto, todos menos esos. Un nombre abarca también a
// sus descendientes: «cliente» restablece «cliente.nombre».
type Restablecimiento struct {
	Campos  []string `json:"campos,omitempty"`
	Excepto bool     `json:"excepto,omitempty"`
}

// incluye dice si la acción alcanza a ese campo.
func (r Restablecimiento) incluye(nombre string) bool {
	if len(r.Campos) == 0 {
		return true // sin /Fields son todos, con la bandera que sea
	}
	nombrado := false
	for _, n := range r.Campos {
		if nombre == n || strings.HasPrefix(nombre, n+".") {
			nombrado = true
			break
		}
	}
	return nombrado != r.Excepto
}

// RestablecerFormularioPDF devuelve los campos que alcanza la acción a su valor
// por defecto (en un XFA dinámico, el de su plantilla). Los botones no tienen
// valor y las firmas no se tocan: vaciar un /V de firma es quitar la firma, y eso
// no lo hace ningún lector al restablecer. Si nada cambia, devuelve el documento
// tal cual.
func RestablecerFormularioPDF(doc *PDFDoc, r Restablecimiento) ([]byte, error) {
	// En un XFA dinámico los campos son los de la plantilla y su valor por defecto,
	// el <value> de cada uno (pdfxfa.go): el relleno lo escribe en sus datos.
	campos := doc.CamposDelFormulario()
	if len(campos) == 0 {
		return nil, fmt.Errorf("pdf: el documento no tiene formulario")
	}
	valores := map[string]string{}
	for _, c := range campos {
		if c.Tipo == CampoBoton || c.Tipo == CampoFirma || !r.incluye(c.Nombre) {
			continue
		}
		if c.Valor != c.PorDefecto {
			valores[c.Nombre] = c.PorDefecto
		}
	}
	if len(valores) == 0 {
		return append([]byte(nil), doc.buf...), nil
	}
	return RellenarFormularioPDF(doc, valores)
}

// valorPorDefecto lee /DV igual que se lee /V: en una lista, la opción visible;
// en un grupo de radio con /Opt, el valor que nombra su índice.
func (d *PDFDoc) valorPorDefecto(c CampoFormulario, dv pdfObj) string {
	switch c.Tipo {
	case CampoLista, CampoDesplegable:
		sep := ", "
		if c.Multiple {
			sep = "\n"
		}
		return d.valorVisibleDeListaCon(dv, c.exporta, sep)
	case CampoOpcion:
		v := d.valorDeCampo(dv)
		if i, err := strconv.Atoi(v); err == nil && i >= 0 && i < len(c.optCrudo) {
			return c.optCrudo[i]
		}
		return v
	case CampoTexto, CampoCasilla, CampoBoton, CampoFirma:
	}
	return d.valorDeCampo(dv)
}

// accionRestablecer busca un ResetForm en lo que hace el botón al pulsarlo: su
// /A o, si no, su /AA /U (al soltar), en el widget o en el campo. Sigue /Next,
// acotado, porque «Borrar» suele ir encadenado detrás de un aviso.
func (d *PDFDoc) accionRestablecer(widget, campo pdfDict) *Restablecimiento {
	for _, dict := range []pdfDict{widget, campo} {
		aa, _ := d.resolver(dict["AA"]).(pdfDict)
		for _, accion := range []pdfObj{dict["A"], aa["U"]} {
			if r := d.restablecimientoEn(accion); r != nil {
				return r
			}
		}
	}
	return nil
}

const maxAccionesEncadenadas = 16

func (d *PDFDoc) restablecimientoEn(accion pdfObj) *Restablecimiento {
	for n := 0; n < maxAccionesEncadenadas; n++ {
		ad, ok := d.resolver(accion).(pdfDict)
		if !ok {
			return nil
		}
		if s, _ := d.resolver(ad["S"]).(pdfName); s == "ResetForm" {
			r := &Restablecimiento{}
			banderas, _ := comoEntero(d.resolver(ad["Flags"]))
			r.Excepto = banderas&1 != 0
			lista, _ := d.resolver(ad["Fields"]).(pdfArray)
			for _, f := range lista {
				if nombre := d.nombreDeReferencia(f); nombre != "" {
					r.Campos = append(r.Campos, nombre)
				}
			}
			return r
		}
		// /Next es una acción o un array de ellas; del array basta la primera
		// rama para lo que se ve en los impresos, y acota el recorrido.
		siguiente := d.resolver(ad["Next"])
		if arr, ok := siguiente.(pdfArray); ok && len(arr) > 0 {
			siguiente = arr[0]
		}
		accion = siguiente
	}
	return nil
}

// nombreDeReferencia es el nombre completo de un campo en /Fields: o viene
// escrito, o es una referencia al campo y se compone subiendo por /Parent.
func (d *PDFDoc) nombreDeReferencia(o pdfObj) string {
	switch x := d.resolver(o).(type) {
	case pdfString:
		return decodificarTextoPDF(x)
	case pdfDict:
		var partes []string
		for i := 0; x != nil && i < maxProfundidadCampos; i++ {
			if t, ok := d.resolver(x["T"]).(pdfString); ok {
				partes = append([]string{decodificarTextoPDF(t)}, partes...)
			}
			x, _ = d.resolver(x["Parent"]).(pdfDict)
		}
		return strings.Join(partes, ".")
	}
	return ""
}
