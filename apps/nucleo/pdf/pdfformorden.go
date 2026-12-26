// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"slices"
)

// OrdenDePagina es el orden en que el tabulador recorre los campos de una página.
type OrdenDePagina struct {
	Pagina int `json:"pagina"` // desde 0
	// Modo es "filas", "columnas" o "mano".
	Modo string `json:"modo"`
	// Orden, a mano, son los SitioDeCampo.Orden de sus campos, en su nuevo orden. El que no
	// se nombre se queda en su puesto.
	Orden []int `json:"orden,omitempty"`
}

/*
OrdenarCamposPDF devuelve el documento con los campos de esas páginas en otro orden.

El orden se escribe siempre en la lista de la página, con /Tabs /W, que es el de la lista.
/Tabs /R y /C dicen «por filas» y «por columnas» y dejan las cuentas a quien lo abra, y
PDFium las hace mal: medido, en una fila de tres con el mismo alto empieza por el de la
derecha. Con /W y con la lista en orden, todos van igual.
*/
func OrdenarCamposPDF(doc *PDFDoc, ordenes []OrdenDePagina) ([]byte, error) {
	if len(ordenes) == 0 {
		return nil, inputError("Say how to order the fields of a page.")
	}
	return editarCampos(doc, func(c *editorDeCampos) error {
		widgets := map[int]int{} // el de cada SitioDeCampo.Orden
		for _, campo := range c.d.CamposDelFormulario() {
			for _, s := range campo.Sitios {
				widgets[s.Orden] = s.widget
			}
		}
		for _, o := range ordenes {
			if err := c.ordenar(o, widgets); err != nil {
				return err
			}
		}
		return nil
	})
}

func (c *editorDeCampos) ordenar(o OrdenDePagina, widgets map[int]int) error {
	if o.Pagina < 0 || o.Pagina >= len(c.d.paginas) {
		return inputError(fmt.Sprintf("Page %d does not exist.", o.Pagina+1))
	}
	turno := map[int]int{} // de los que se ordenan
	switch o.Modo {
	case "mano":
		for i, orden := range o.Orden {
			turno[widgets[orden]] = i
		}
	case "filas", "columnas":
		for _, num := range widgets {
			turno[num] = 0
		}
	default:
		return inputError("Order the fields by rows, by columns or by hand.")
	}
	// Los puestos que ocupan: lo demás de la lista no se mueve.
	pag := c.d.paginas[o.Pagina]
	var campos []widgetEnPagina
	var puestos []int
	refs := map[int]pdfObj{}
	anots := slices.Clone(c.listas.de(o.Pagina))
	for i, a := range anots {
		num := numDeRef(a)
		_, seOrdena := turno[num]
		if _, ya := refs[num]; ya || num <= 0 || !seOrdena {
			continue
		}
		dict, _ := c.d.resolver(a).(pdfDict)
		rect, _ := c.l.rectangulo(dict["Rect"])
		refs[num] = a
		campos, puestos = append(campos, widgetEnPagina{num: num, rect: rectGirado(rect, pag.Rotacion)}), append(puestos, i)
	}
	switch o.Modo {
	case "filas":
		campos = porBandas(campos, enFilas)
	case "columnas":
		campos = porBandas(campos, enColumnas)
	default:
		if len(campos) != len(o.Orden) {
			return inputError("Those are not the fields of that page.")
		}
		slices.SortFunc(campos, func(a, b widgetEnPagina) int { return turno[a.num] - turno[b.num] })
	}
	for i, w := range campos {
		anots[puestos[i]] = refs[w.num]
	}
	num := pag.num
	if num <= 0 {
		return fmt.Errorf("%w: una página no es un objeto propio", ErrInvalidaFirmas)
	}
	c.dict(num)["Tabs"] = pdfName("W")
	c.listas.poner(o.Pagina, anots)
	return nil
}

// rectGirado es un rectángulo de una página girada, girado con ella: solo vale para comparar
// unos con otros.
func rectGirado(r [4]float64, giro int) [4]float64 {
	for range giro / 90 {
		r = [4]float64{r[1], -r[2], r[3], -r[0]}
	}
	return r
}
