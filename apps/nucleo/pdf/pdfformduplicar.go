// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// CampoDuplicado dice de qué campo se hace otro igual.
type CampoDuplicado struct {
	Nombre string `json:"nombre"`
	// Sitios son cuáles de los suyos; sin decirlo, todos.
	Sitios []int `json:"sitios,omitempty"`
	// Paginas son, desde 0, las hojas en las que se repite el mismo campo. Sin ellas se hace
	// otro, con otro nombre, al lado.
	Paginas []int `json:"paginas,omitempty"`
}

// maxCamposDuplicados son los sitios nuevos de una vez.
const maxCamposDuplicados = 5000

// DuplicarCamposPDF devuelve el documento con esos campos repetidos.
func DuplicarCamposPDF(doc *PDFDoc, pedidos []CampoDuplicado) ([]byte, error) {
	if len(pedidos) == 0 {
		return nil, inputError("Say which field to duplicate.")
	}
	return editarCampos(doc, func(c *editorDeCampos) error {
		nuevos := 0
		var campos []CampoFormulario
		var nombres, otros map[string]bool // otros son los que ya no son como se leyeron
		for _, x := range pedidos {
			if campos == nil || otros[x.Nombre] {
				campos = c.d.CamposDelFormulario()
				nombres, otros = nombresDe(campos), map[string]bool{}
			}
			otros[x.Nombre] = true
			campo, err := x.de(campos)
			if err != nil {
				return err
			}
			if nuevos += len(x.Sitios) * max(len(x.Paginas), 1); nuevos == 0 || nuevos > maxCamposDuplicados {
				return inputError("Those are too many copies, or none.")
			}
			switch {
			case len(x.Paginas) > 0:
				if err := c.repetir(campo, x.Sitios, x.Paginas); err != nil {
					return err
				}
			case campo.Tipo == CampoOpcion && len(x.Sitios) < len(campo.Sitios):
				c.otrasOpciones(campo, x.Sitios)
			default:
				nombre := otroNombre(campo.Nombre, nombres)
				nombres[nombre], otros[nombre] = true, true
				c.duplicar(campo, x.Sitios, nombre)
			}
		}
		return nil
	})
}

// de es el campo que se pide, con los sitios dichos.
func (x *CampoDuplicado) de(campos []CampoFormulario) (campo CampoFormulario, err error) {
	k := slices.IndexFunc(campos, func(f CampoFormulario) bool { return f.Nombre == x.Nombre })
	if k < 0 {
		return campo, inputError(fmt.Sprintf("The form has no field called %q.", x.Nombre))
	}
	campo = campos[k]
	if slices.ContainsFunc(campo.objetos, func(n int) bool { return n <= 0 }) {
		return campo, inputError(fmt.Sprintf("The field %q is not an object of its own: it cannot be changed.", campo.Nombre))
	}
	if x.Sitios == nil {
		for i := range campo.Sitios {
			x.Sitios = append(x.Sitios, i)
		}
	}
	for _, i := range x.Sitios {
		if i < 0 || i >= len(campo.Sitios) {
			return campo, inputError(fmt.Sprintf("The field %q has no place number %d.", campo.Nombre, i+1))
		}
	}
	return campo, nil
}

var reNumeroDeCopia = expresion.Perezosa(`_\d+$`)

// otroNombre es el de una copia: «nif» y «nif_2» dan «nif_3».
func otroNombre(nombre string, usados map[string]bool) string {
	return nombreLibre(reNumeroDeCopia.ReplaceAllString(nombre, ""), 0, usados)
}

// objetoNuevo es ese diccionario, en un objeto propio.
func (c *editorDeCampos) objetoNuevo(dict pdfDict) int {
	num := c.e.reservar()
	c.e.cuerpos[num-1] = objetoSalida{valor: dict}
	c.d.objs[num], c.tocados[num] = dict, true
	return num
}

// copiaDe copia un campo o un widget sin lo que solo puede ser de uno: su nombre de
// anotación y su sitio en la estructura de un PDF etiquetado.
func (c *editorDeCampos) copiaDe(num int) (int, pdfDict) {
	orig, _ := c.d.resolver(pdfRef{Num: num}).(pdfDict)
	dict := copiaLlana(orig)
	for _, k := range []pdfName{"NM", "StructParent", "Kids"} {
		delete(dict, k)
	}
	return c.objetoNuevo(dict), dict
}

// widgetEn copia el widget de un sitio en ese recuadro de esa página.
func (c *editorDeCampos) widgetEn(s SitioDeCampo, pagina int, rect [4]float64) (int, pdfDict) {
	num, w := c.copiaDe(s.widget)
	de, en := c.d.paginas[s.Pagina], c.d.paginas[pagina]
	w["Rect"], w["P"] = rectPDF(rect), pdfRef{Num: en.num}
	if giro := en.Rotacion - de.Rotacion; giro != 0 {
		mk := c.dentro(w, "MK")
		era, _ := comoInt(c.d.resolver(mk["R"]))
		mk["R"] = int64(((era+giro)%360 + 360) % 360) // que se lea derecho también ahí
		c.dibujar[num] = otroAspecto
	}
	c.enLaPagina(pagina, num)
	return num, w
}

// enLaPagina añade un widget a los de una página, y a lo que se lee de ella desde ahora.
func (c *editorDeCampos) enLaPagina(pagina, num int) {
	lista := append(c.listas.de(pagina), pdfRef{Num: num})
	c.listas.poner(pagina, lista)
	dict := copiaLlana(c.d.paginas[pagina].dict)
	dict["Annots"] = lista
	c.d.paginas[pagina].dict = dict
	c.puestos[num] = widgetSinEtiqueta{pagina: pagina, dict: c.dict(num)}
}

// nodoDe es el campo del que cuelga un widget, o él mismo si va todo en uno.
func (c *editorDeCampos) nodoDe(campo CampoFormulario, widget int) int {
	for n := widget; n != 0; n = c.padre[n] {
		if slices.Contains(campo.objetos, n) {
			return n
		}
	}
	return campo.objetos[0]
}

// colgar pone un nodo entre los hijos de otro, o en la raíz del formulario si es el 0.
func (c *editorDeCampos) colgar(num, padre int) {
	c.padre[num] = padre
	if padre == 0 {
		forma := c.forma()
		forma["Fields"] = append(arrayResuelto(c.d, forma["Fields"]), pdfRef{Num: num})
		return
	}
	c.dict(num)["Parent"] = pdfRef{Num: padre}
	dict := c.dict(padre)
	dict["Kids"] = append(arrayResuelto(c.d, dict["Kids"]), pdfRef{Num: num})
}

// alLado es dónde se pone la copia de un sitio: un poco más abajo y a la derecha, sin
// salirse de la hoja.
func (c *editorDeCampos) alLado(s SitioDeCampo) [4]float64 {
	const paso = 10
	caja, r := c.d.paginas[s.Pagina].Caja, s.Rect
	dx, dy := max(min(paso, caja[2]-r[2]), 0), min(max(-paso, caja[1]-r[1]), 0)
	return [4]float64{r[0] + dx, r[1] + dy, r[2] + dx, r[3] + dy}
}

// duplicar hace otro campo con esos sitios.
func (c *editorDeCampos) duplicar(campo CampoFormulario, sitios []int, nombre string) {
	todos := c.widgetsDe(campo)
	copias := map[int]int{} // de cada nodo del campo, el nuevo
	nodo := func(num int) int {
		n, dict := c.copiaDe(num)
		t, _ := c.d.resolver(dict["T"]).(pdfString)
		grupo := strings.TrimSuffix(campo.Nombre, decodificarTextoPDF(t))
		dict["T"] = cadenaDeTexto(strings.TrimPrefix(nombre, grupo))
		if campo.Tipo == CampoFirma {
			delete(dict, "V") // la firma es de aquel
		}
		c.colgar(n, c.padre[num])
		c.trasElOriginal(num, n)
		return n
	}
	for _, i := range sitios {
		s := campo.Sitios[i]
		de := c.nodoDe(campo, s.widget)
		if copias[de] == 0 {
			copias[de] = nodo(de)
			if len(campo.optCrudo) > 0 && (campo.Tipo == CampoCasilla || campo.Tipo == CampoOpcion) {
				c.dict(copias[de])["Opt"] = pdfArray{} // la de cada sitio, ahora
			}
		}
		en := copias[de]
		w := c.dict(en)
		if de == s.widget {
			w["Rect"] = rectPDF(c.alLado(s))
			c.enLaPagina(s.Pagina, en)
		} else {
			var num int
			num, w = c.widgetEn(s, s.Pagina, c.alLado(s))
			c.colgar(num, en)
		}
		c.otraEnOpt(campo, en, slices.Index(todos, s.widget))
		if campo.Tipo == CampoFirma {
			delete(w, "AP") // ni su dibujo
		}
	}
}

// trasElOriginal pone una copia de un campo calculado detrás de él en el orden de cálculo.
func (c *editorDeCampos) trasElOriginal(num, copia int) {
	co := arrayResuelto(c.d, c.d.formulario()["CO"])
	if i := slices.IndexFunc(co, func(o pdfObj) bool { return numDeRef(o) == num }); i >= 0 {
		c.forma()["CO"] = slices.Insert(co, i+1, pdfObj(pdfRef{Num: copia}))
	}
}

// otraEnOpt repite el nombre de una opción al final de las de un campo, que van en el orden
// de sus sitios.
func (c *editorDeCampos) otraEnOpt(campo CampoFormulario, nodo, i int) {
	if i >= 0 && i < len(campo.optCrudo) && (campo.Tipo == CampoCasilla || campo.Tipo == CampoOpcion) {
		dict := c.dict(nodo)
		dict["Opt"] = append(arrayResuelto(c.d, dict["Opt"]), cadenaDeTexto(campo.optCrudo[i]))
	}
}

// otrasOpciones pone en el mismo grupo otra opción por cada una de esas.
func (c *editorDeCampos) otrasOpciones(campo CampoFormulario, sitios []int) {
	valores := map[string]bool{}
	for _, s := range campo.Sitios {
		valores[s.Valor], valores[s.Opcion] = true, true
	}
	for _, i := range sitios {
		s := campo.Sitios[i]
		valor := s.Opcion
		if valor == "" {
			valor = s.Valor
		}
		valor = otroNombre(valor, valores)
		valores[valor] = true
		nodo := c.nodoDe(campo, s.widget)
		if nodo == s.widget {
			nodo = c.partir(nodo)
		}
		num, w := c.widgetEn(s, s.Pagina, c.alLado(s))
		c.colgar(num, nodo)
		estado := valor
		if len(campo.optCrudo) > 0 {
			dict := c.dict(nodo)
			opt := arrayResuelto(c.d, dict["Opt"])
			estado = strconv.Itoa(len(opt))
			dict["Opt"] = append(opt, cadenaDeTexto(valor))
		}
		c.renombrarEstado(w, pdfName(c.d.estadoActivado(w)), pdfName(estado))
		w["AS"] = pdfName("Off")
	}
}

// repetir pone el mismo campo también en esas páginas, en el mismo sitio.
func (c *editorDeCampos) repetir(campo CampoFormulario, sitios, paginas []int) error {
	if campo.Tipo == CampoFirma {
		return inputError("A signature field can only be in one place.")
	}
	todos := c.widgetsDe(campo)
	partidos := map[int]int{}
	for _, p := range paginas {
		if p < 0 || p >= len(c.d.paginas) {
			return inputError(fmt.Sprintf("Page %d does not exist.", p+1))
		}
		for _, i := range sitios {
			s := campo.Sitios[i]
			rect := mismoSitio(c.d.paginas[s.Pagina], c.d.paginas[p], s.Rect)
			if slices.ContainsFunc(campo.Sitios, func(o SitioDeCampo) bool { return o.Pagina == p && mismoRecuadro(o.Rect, rect) }) {
				continue // ya está ahí
			}
			nodo := c.nodoDe(campo, s.widget)
			if nodo == s.widget {
				if partidos[nodo] == 0 {
					partidos[nodo] = c.partir(nodo)
				}
				nodo = partidos[nodo]
			}
			num, _ := c.widgetEn(s, p, rect)
			c.colgar(num, nodo)
			c.otraEnOpt(campo, nodo, slices.Index(todos, s.widget))
			if campo.Tipo == CampoOpcion {
				// Sin esto, dos con el mismo valor son dos opciones distintas.
				dict := c.dict(nodo)
				dict["Ff"] = c.d.banderasHeredadas(dict) | ffRadiosAUna
			}
		}
	}
	return nil
}

func mismoRecuadro(a, b [4]float64) bool {
	for i := range a {
		if math.Abs(a[i]-b[i]) > 0.5 {
			return false
		}
	}
	return true
}

// delWidget son las claves de un widget; lo demás es del campo.
var delWidget = map[pdfName]bool{
	"Type": true, "Subtype": true, "Rect": true, "Contents": true, "P": true, "NM": true, "M": true,
	"F": true, "AP": true, "AS": true, "Border": true, "C": true, "StructParent": true, "OC": true,
	"AF": true, "ca": true, "CA": true, "BM": true, "Lang": true, "H": true, "MK": true, "A": true,
	"BS": true, "DA": true,
}

// partir separa un campo que va en un solo objeto con su widget, para que pueda tener más de
// uno. El objeto de antes es el widget: es al que nombran su página y la estructura.
func (c *editorDeCampos) partir(num int) int {
	w, campo := c.dict(num), pdfDict{"Kids": pdfArray{pdfRef{Num: num}}}
	for k, v := range maps.Clone(w) {
		if !delWidget[k] {
			campo[k] = v
			delete(w, k)
		}
	}
	aa, _ := c.d.resolver(campo["AA"]).(pdfDict)
	delete(campo, "AA")
	for k, v := range aa {
		de := w
		if slices.Contains([]pdfName{"K", "F", "V", "C"}, k) {
			de = campo
		}
		c.dentro(de, "AA")[k] = v
	}
	nuevo := c.objetoNuevo(campo)
	w["Parent"] = pdfRef{Num: nuevo}
	c.padre[nuevo], c.padre[num] = c.padre[num], nuevo
	enSuLugar := func(dict pdfDict, clave pdfName) {
		lista := arrayResuelto(c.d, dict[clave])
		for i, o := range lista {
			if numDeRef(o) == num {
				lista[i] = pdfRef{Num: nuevo}
			}
		}
		dict[clave] = lista
	}
	forma := c.forma()
	if forma["CO"] != nil {
		enSuLugar(forma, "CO")
	}
	if padre := c.padre[nuevo]; padre != 0 {
		enSuLugar(c.dict(padre), "Kids")
	} else {
		enSuLugar(forma, "Fields")
	}
	return nuevo
}
