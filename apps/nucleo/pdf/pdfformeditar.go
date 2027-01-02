// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

/*
Cambiar los campos de un formulario que ya los tiene: moverlos, estirarlos, borrarlos y darles
otro nombre u otras propiedades. Hasta ahora solo se podían crear, y uno mal puesto obligaba a
empezar de nuevo con el impreso.

Se trabaja sobre una copia propia del documento y se cambian sus objetos ahí mismo: cada cambio
ve lo que dejó el anterior, y todo lo que ya sabe leer un campo lo lee ya cambiado. Al final se
anexan los objetos tocados. Mover no toca el dibujo del campo, que la norma coloca en /Rect; lo
demás lo redibuja a partir de su diccionario, como lo haría PDFium, salvo que se perdiera algo
que solo está en el dibujo (redibujar).
*/

// CampoCambiado es lo que cambia de un campo; lo que no se dice se queda como estaba.
type CampoCambiado struct {
	// Nombre es el completo, como en CamposDelFormulario.
	Nombre string `json:"nombre"`
	// Sitio es uno de los de CampoFormulario.Sitios, para Rect, Opcion y Borrar. Sin él, el
	// primero; y Borrar, el campo entero.
	Sitio  *int        `json:"sitio,omitempty"`
	Borrar bool        `json:"borrar,omitempty"`
	Rect   *[4]float64 `json:"rect,omitempty"`

	NuevoNombre *string `json:"nuevo_nombre,omitempty"`
	Etiqueta    *string `json:"etiqueta,omitempty"`
	// Opcion es lo que vale ese sitio de una casilla o de un grupo de opciones.
	Opcion *string `json:"opcion,omitempty"`
	// Opciones son las de una lista o un desplegable.
	Opciones *[]string `json:"opciones,omitempty"`

	Obligatorio  *bool `json:"obligatorio,omitempty"`
	SoloLectura  *bool `json:"solo_lectura,omitempty"`
	VariasLineas *bool `json:"varias_lineas,omitempty"`
	Contrasena   *bool `json:"contrasena,omitempty"`
	Peine        *bool `json:"peine,omitempty"`
	Editable     *bool `json:"editable,omitempty"`
	Multiple     *bool `json:"multiple,omitempty"`
	// MaxLongitud 0 es sin tope, y Tamano 0, el que quepa.
	MaxLongitud *int     `json:"max_longitud,omitempty"`
	Alineacion  *int     `json:"alineacion,omitempty"`
	Tamano      *float64 `json:"tamano,omitempty"`
	// Color, Fondo y Borde van como «#rrggbb»; los dos últimos vacíos son sin él.
	Color *string `json:"color,omitempty"`
	Fondo *string `json:"fondo,omitempty"`
	Borde *string `json:"borde,omitempty"`

	Formato *FormatoPuesto `json:"formato,omitempty"`
	Cuenta  *CuentaDeCampo `json:"cuenta,omitempty"`
	Codigo  *CodigoDeCampo `json:"codigo,omitempty"`

	PorDefecto *string `json:"por_defecto,omitempty"`
	// Rotulo y Accion son de un botón; sin Sitio, de todos los suyos.
	Rotulo *string        `json:"rotulo,omitempty"`
	Accion *AccionDeBoton `json:"accion,omitempty"`
}

var (
	// ErrNombreDeCampo: dos campos que se llaman igual son el mismo para un lector.
	ErrNombreDeCampo = &OperationFailure{Status: 422, Code: "pdf_field_name_taken", Message: "The form already has a field with that name."}
	// ErrLargoDeCampo: el tope de letras no puede ser menor que lo que ya hay escrito.
	ErrLargoDeCampo = &OperationFailure{Status: 422, Code: "pdf_field_too_long", Message: "What is written in that field is longer than its new limit."}
)

const (
	maxCambiosDeCampos = 5000
	maxLargoDeCampo    = 1 << 15
	maxNombreDeCampo   = 1 << 10
)

// CambiarCamposPDF devuelve el documento con esos campos cambiados.
func CambiarCamposPDF(doc *PDFDoc, cambios []CampoCambiado) ([]byte, error) {
	if len(cambios) == 0 || len(cambios) > maxCambiosDeCampos {
		return nil, inputError("Give between one and 5000 field changes.")
	}
	out, err := editarCampos(doc, func(c *editorDeCampos) error { return c.cambiarTodos(cambios) })
	if err != nil || !slices.ContainsFunc(cambios, func(x CampoCambiado) bool { return x.Borrar }) {
		return out, err
	}
	// Lo que ponía un campo borrado no puede seguir en el fichero.
	limpio, err := doc.releer(out)
	if err != nil {
		return nil, err
	}
	if limpio, err = limpio.reescrito(); err != nil {
		return nil, err
	}
	return limpio.buf, nil
}

// editarCampos anexa al documento lo que `hacer` cambia en sus campos.
func editarCampos(doc *PDFDoc, hacer func(*editorDeCampos) error) ([]byte, error) {
	if doc.FormularioXFA() == XFADinamico {
		return nil, inputError("The fields of a dynamic XFA form come from its template: they cannot be changed.")
	}
	if doc.conservaFirmas() {
		return nil, fmt.Errorf("%w: cambiar los campos cambia lo firmado", ErrInvalidaFirmas)
	}
	doc, err := doc.paraAnexar()
	if err != nil {
		return nil, err
	}
	out, err := anexarCamposCambiados(doc, hacer)
	if errors.Is(err, ErrInvalidaFirmas) {
		// Un objeto de otra generación no se deja anexar: se escribe el documento entero.
		if doc, err = doc.reescrito(); err != nil {
			return nil, err
		}
		out, err = anexarCamposCambiados(doc, hacer)
	}
	return out, err
}

// editorDeCampos es el documento mientras se le cambian los campos.
type editorDeCampos struct {
	d *PDFDoc
	l *lienzo
	e *PDFEnsamblador
	// tocados son los objetos cambiados; fuera, los que se quitan.
	tocados, fuera map[int]bool
	// leidos son los campos como estaban antes de lo de recientes (losCampos), y lector, con
	// lo que se leyeron; nil si hay que leerlos todos.
	leidos    []CampoFormulario
	recientes map[int]bool
	lector    *lectorDeCampos
	// dibujar son los widgets que hay que redibujar, y cuánto ha cambiado.
	dibujar map[int]cambioDeDibujo
	// padre lleva cada nodo del formulario al que lo tiene en sus /Kids; 0, el propio
	// formulario.
	padre map[int]int
	// listas son las /Annots de cada página.
	listas listasDeAnotaciones
	// puestos son los widgets que antes no estaban.
	puestos map[int]widgetSinEtiqueta
	// recalcular es que ha cambiado una cuenta, y valores, lo que hay que rellenar al acabar
	// en cada campo, por su objeto: puede cambiar de nombre.
	recalcular bool
	valores    map[int]string
}

type cambioDeDibujo int

const (
	otraEscala cambioDeDibujo = iota + 1 // más grande o más pequeño, con las mismas proporciones
	otraForma
	otroAspecto
)

func anexarCamposCambiados(doc *PDFDoc, hacer func(*editorDeCampos) error) ([]byte, error) {
	d, err := doc.releer(doc.buf)
	if err != nil {
		return nil, err
	}
	e, err := nuevoAnexo(d)
	if err != nil {
		return nil, err
	}
	c := &editorDeCampos{
		d: d, l: &lienzo{d: d, fuentes: map[string]*fuentePDF{}}, e: e,
		tocados: map[int]bool{}, recientes: map[int]bool{}, fuera: map[int]bool{}, dibujar: map[int]cambioDeDibujo{}, padre: map[int]int{},
		valores: map[int]string{}, puestos: map[int]widgetSinEtiqueta{}, listas: listasDeAnotaciones{doc: d, cambian: map[int]pdfArray{}},
	}
	for _, r := range d.raicesDeCampos() {
		c.anotarPadres(r, 0, 0)
	}
	if err := hacer(c); err != nil {
		return nil, err
	}
	if c.recalcular {
		c.ponerTotales()
	}
	for _, num := range slices.Sorted(maps.Keys(c.dibujar)) {
		if !c.fuera[num] {
			c.redibujar(num, c.dibujar[num])
		}
	}
	out, err := c.escribir()
	if err != nil || len(c.valores) == 0 {
		return out, err
	}
	if d, err = doc.releer(out); err != nil {
		return nil, err
	}
	valores := map[string]string{}
	for _, campo := range d.CamposDelFormulario() {
		if v, ok := c.valores[campo.objeto]; ok {
			valores[campo.Nombre] = v
		}
	}
	if len(valores) == 0 { // se han borrado después
		return out, nil
	}
	return RellenarFormularioPDF(d, valores)
}

func (c *editorDeCampos) cambiarTodos(cambios []CampoCambiado) error {
	for _, x := range cambios {
		campos := c.losCampos()
		k := slices.IndexFunc(campos, func(f CampoFormulario) bool { return f.Nombre == x.Nombre })
		if k < 0 {
			return inputError(fmt.Sprintf("The form has no field called %q.", x.Nombre))
		}
		if err := c.cambiar(campos, k, x); err != nil {
			return err
		}
	}
	return nil
}

// losCampos son los del formulario como están ahora. Leerlos cuesta lo que mide el formulario
// entero: tras un cambio solo se vuelven a leer los que ha tocado.
func (c *editorDeCampos) losCampos() []CampoFormulario {
	reciente := func(num int) bool { return c.recientes[num] }
	switch {
	case c.lector == nil:
		c.lector = c.d.lectorDeCampos()
		// Lo borrado sigue en su página hasta que se escribe.
		c.leidos = slices.DeleteFunc(c.d.CamposDelFormulario(), func(f CampoFormulario) bool {
			return !slices.ContainsFunc(f.objetos, func(num int) bool { return !c.fuera[num] })
		})
	case len(c.recientes) > 0:
		antes := c.leidos
		c.leidos = make([]CampoFormulario, 0, len(antes))
		for _, campo := range antes {
			if slices.ContainsFunc(campo.objetos, reciente) || slices.ContainsFunc(campo.Sitios, func(s SitioDeCampo) bool { return c.recientes[s.widget] }) {
				c.leidos = append(c.leidos, c.releido(campo)...)
			} else {
				c.leidos = append(c.leidos, campo)
			}
		}
	}
	clear(c.recientes)
	return c.leidos
}

// releido vuelve a leer un campo; si se ha borrado, no queda ninguno.
func (c *editorDeCampos) releido(campo CampoFormulario) []CampoFormulario {
	c.lector.campos, c.lector.vistos = nil, map[int]bool{}
	for _, num := range campo.objetos {
		if !c.fuera[num] {
			prefijo, heredado := c.deArriba(num)
			c.lector.recorrer(pdfRef{Num: num}, prefijo, heredado, 0)
		}
	}
	return juntarPorNombre(c.lector.campos)
}

// deArriba es lo que un nodo del formulario saca de los que tiene encima: el principio de su
// nombre y lo que hereda.
func (c *editorDeCampos) deArriba(num int) (string, pdfDict) {
	padre := c.padre[num]
	if padre == 0 {
		return "", pdfDict{}
	}
	prefijo, heredado := c.deArriba(padre)
	dict, _ := c.d.resolver(pdfRef{Num: padre}).(pdfDict)
	return c.d.nombreCompleto(prefijo, dict), conLoHeredado(heredado, dict)
}

func (c *editorDeCampos) anotarPadres(o pdfObj, padre, prof int) {
	num := numDeRef(o)
	if _, ya := c.padre[num]; ya || num <= 0 || prof > maxProfundidadCampos {
		return
	}
	c.padre[num] = padre
	dict, _ := c.d.resolver(o).(pdfDict)
	for _, h := range arrayResuelto(c.d, dict["Kids"]) {
		c.anotarPadres(h, num, prof+1)
	}
}

// dict es el diccionario de un objeto, ya para cambiarlo.
func (c *editorDeCampos) dict(num int) pdfDict {
	dict, _ := c.d.resolver(pdfRef{Num: num}).(pdfDict)
	c.recientes[num] = true
	if !c.tocados[num] {
		dict = copiaLlana(dict)
		c.d.objs[num] = dict
		c.tocados[num] = true
	}
	return dict
}

// dentro es un diccionario que cuelga de otro, copiado en él para cambiarlo.
func (c *editorDeCampos) dentro(dict pdfDict, clave pdfName) pdfDict {
	hijo, _ := c.d.resolver(dict[clave]).(pdfDict)
	hijo = copiaLlana(hijo)
	dict[clave] = hijo
	return hijo
}

// forma es el /AcroForm, ya para cambiarlo.
func (c *editorDeCampos) forma() pdfDict {
	raiz, _ := c.d.trailer["Root"].(pdfRef)
	catalogo, _ := c.d.resolver(raiz).(pdfDict)
	if r, ok := catalogo["AcroForm"].(pdfRef); ok {
		return c.dict(r.Num)
	}
	return c.dentro(c.dict(raiz.Num), "AcroForm")
}

// widgetsDe son los objetos que se ven de un campo: sus hijos o él mismo.
func (c *editorDeCampos) widgetsDe(campo CampoFormulario) []int { return c.d.widgetsDe(campo) }

func (d *PDFDoc) widgetsDe(campo CampoFormulario) []int {
	var out []int
	for _, nodo := range campo.objetos {
		dict, _ := d.resolver(pdfRef{Num: nodo}).(pdfDict)
		if d.resolver(dict["Rect"]) != nil {
			out = append(out, nodo)
		}
		for _, h := range d.widgetsDeCampo(dict) {
			if num := numDeRef(h); num > 0 && !d.esCampoHijo(h) {
				out = append(out, num)
			}
		}
	}
	return out
}

func (c *editorDeCampos) cambiar(campos []CampoFormulario, k int, x CampoCambiado) error {
	campo := campos[k]
	if slices.ContainsFunc(campo.objetos, func(n int) bool { return n <= 0 }) {
		return inputError(fmt.Sprintf("The field %q is not an object of its own: it cannot be changed.", campo.Nombre))
	}
	sitio := 0
	if x.Sitio != nil {
		sitio = *x.Sitio
	}
	if (x.Sitio != nil || x.Rect != nil || x.Opcion != nil) && (sitio < 0 || sitio >= len(campo.Sitios)) {
		return inputError(fmt.Sprintf("The field %q has no place number %d.", campo.Nombre, sitio+1))
	}
	if x.Borrar {
		if c.borrar(campo, x.Sitio) {
			return c.sinElSumando(campos, campo.Nombre)
		}
		return nil
	}
	if x.Rect != nil {
		if err := c.mover(campo.Sitios[sitio].widget, *x.Rect); err != nil {
			return err
		}
	}
	if x.Opcion != nil {
		if err := c.cambiarOpcion(campo, sitio, &x); err != nil {
			return err
		}
	}
	if err := c.propiedades(campo, x); err != nil {
		return err
	}
	if err := c.boton(campo, x); err != nil {
		return err
	}
	if err := c.porDefecto(campo.Nombre, x); err != nil {
		return err
	}
	if err := c.deOtros(campos, campo, x); err != nil {
		return err
	}
	if x.NuevoNombre != nil {
		return c.renombrar(campos, campo, strings.TrimSpace(*x.NuevoNombre))
	}
	return nil
}

// deOtros cambia lo que el campo saca de otros: su cuenta o su código de barras.
func (c *editorDeCampos) deOtros(campos []CampoFormulario, campo CampoFormulario, x CampoCambiado) error {
	if x.Cuenta != nil {
		if err := c.cuenta(campos, campo, *x.Cuenta); err != nil {
			return err
		}
	}
	if x.Codigo != nil {
		return c.codigo(campos, campo, *x.Codigo)
	}
	return nil
}

func (c *editorDeCampos) mover(num int, a [4]float64) error {
	if !finitos(a[:]...) || a[2]-a[0] < 1 || a[3]-a[1] < 1 {
		return inputError("A field needs a place on the page.")
	}
	w := c.dict(num)
	de, _ := c.l.rectangulo(w["Rect"])
	w["Rect"] = rectPDF(a)
	ancho, alto, eraAncho, eraAlto := a[2]-a[0], a[3]-a[1], de[2]-de[0], de[3]-de[1]
	if math.Hypot(ancho-eraAncho, alto-eraAlto) < 0.01 {
		return nil
	}
	cambio := otraEscala
	if math.Abs(ancho*eraAlto-alto*eraAncho) > 0.05*ancho*eraAlto {
		cambio = otraForma
	}
	c.dibujar[num] = max(c.dibujar[num], cambio)
	return nil
}

// borrar quita un sitio del campo o, sin él, el campo entero; dice si no queda nada de él.
func (c *editorDeCampos) borrar(campo CampoFormulario, sitio *int) bool {
	widgets := c.widgetsDe(campo)
	if sitio == nil || len(widgets) < 2 {
		for _, num := range append(widgets, campo.objetos...) {
			c.quitar(num)
		}
		if campo.Tipo == CampoFirma {
			c.lector = nil // sin firma se leen también los que no están en el formulario
		}
		return true
	}
	num := campo.Sitios[*sitio].widget
	nodo := c.padre[num]
	if i := slices.Index(widgets, num); len(campo.optCrudo) == len(widgets) && slices.Contains(campo.objetos, nodo) {
		dict := c.dict(nodo)
		dict["Opt"] = slices.Delete(arrayResuelto(c.d, dict["Opt"]), i, i+1)
	}
	elegido := campo.Sitios[*sitio].Marcado
	c.quitar(num)
	if elegido && campo.Tipo == CampoOpcion && !c.fuera[nodo] && nodo != 0 {
		delete(c.dict(nodo), "V")
	}
	return false
}

// quitar saca un nodo del formulario, y con él los que se queden sin nada dentro.
func (c *editorDeCampos) quitar(num int) {
	if c.fuera[num] {
		return
	}
	c.fuera[num], c.recientes[num] = true, true
	padre := c.padre[num]
	if padre == 0 {
		forma := c.forma()
		forma["Fields"] = sinElObjeto(arrayResuelto(c.d, forma["Fields"]), num)
		return
	}
	dict := c.dict(padre)
	hijos := arrayResuelto(c.d, dict["Kids"])
	tenia := c.d.hijosSonCampos(hijos)
	if quedan := sinElObjeto(hijos, num); len(quedan) > 0 {
		dict["Kids"] = quedan
		if tenia && !c.d.hijosSonCampos(quedan) {
			c.lector = nil // el campo es ahora él, y no sus hijos
		}
		return
	}
	delete(dict, "Kids")
	if dict["Rect"] == nil {
		c.quitar(padre)
	}
}

func sinElObjeto(lista pdfArray, num int) pdfArray {
	return slices.DeleteFunc(lista, func(o pdfObj) bool { return numDeRef(o) == num })
}

// cambiarOpcion cambia lo que vale un sitio de una casilla o de un grupo de opciones.
func (c *editorDeCampos) cambiarOpcion(campo CampoFormulario, sitio int, x *CampoCambiado) error {
	valor := strings.TrimSpace(*x.Opcion)
	if campo.Tipo != CampoCasilla && campo.Tipo != CampoOpcion || valor == "" || valor == "Off" || len(valor) > 127 {
		return inputError("That is not a valid name for an option.")
	}
	if x.PorDefecto != nil && *x.PorDefecto == campo.Sitios[sitio].Valor {
		x.PorDefecto = &valor // se dijo con el nombre de antes
	}
	num := campo.Sitios[sitio].widget
	if lista := campo.optCrudo; len(lista) > 0 {
		if i := slices.Index(c.widgetsDe(campo), num); i >= 0 && i < len(lista) {
			nodo := c.dict(campo.objetos[0])
			opt := arrayResuelto(c.d, nodo["Opt"])
			opt[i] = cadenaDeTexto(valor)
			nodo["Opt"] = opt
		}
		return nil
	}
	w := c.dict(num)
	antes, nuevo := pdfName(c.d.estadoActivado(w)), pdfName(valor)
	c.renombrarEstado(w, antes, nuevo)
	for _, n := range append([]int{num}, campo.objetos...) {
		dict := c.dict(n)
		for _, k := range []pdfName{"AS", "V", "DV"} {
			if v, _ := c.d.resolver(dict[k]).(pdfName); v == antes {
				dict[k] = nuevo
			}
		}
	}
	return nil
}

// renombrarEstado cambia el nombre de un estado en los dibujos de un widget.
func (c *editorDeCampos) renombrarEstado(w pdfDict, antes, nuevo pdfName) {
	ap := c.dentro(w, "AP")
	for _, k := range []pdfName{"N", "D", "R"} {
		if estados, ok := c.d.resolver(ap[k]).(pdfDict); ok && estados[antes] != nil && antes != nuevo {
			estados = c.dentro(ap, k)
			estados[nuevo] = estados[antes]
			delete(estados, antes)
		}
	}
}

// propiedades cambia lo que dice el diccionario del campo.
func (c *editorDeCampos) propiedades(campo CampoFormulario, x CampoCambiado) error {
	redibujar := false
	if x.Etiqueta != nil {
		var tu pdfObj
		if s := strings.TrimSpace(*x.Etiqueta); s != "" {
			tu = cadenaDeTexto(s)
		}
		c.poner(campo, "TU", tu)
	}
	if err := c.banderas(campo, x, &redibujar); err != nil {
		return err
	}
	if x.Opciones != nil {
		if err := c.opciones(campo, *x.Opciones); err != nil {
			return err
		}
		redibujar = true
	}
	if x.Formato != nil {
		if err := c.formato(campo, *x.Formato); err != nil {
			return err
		}
		redibujar = true
	}
	if x.Alineacion != nil || x.Tamano != nil || x.Color != nil || x.Fondo != nil || x.Borde != nil {
		if err := c.aspecto(campo, x); err != nil {
			return err
		}
		redibujar = true
	}
	if redibujar {
		for _, num := range c.widgetsDe(campo) {
			c.dibujar[num] = otroAspecto
		}
	}
	return nil
}

// aspecto cambia cómo se ve un campo: su alineación, su letra y su recuadro.
func (c *editorDeCampos) aspecto(campo CampoFormulario, x CampoCambiado) error {
	if campo.Tipo == CampoFirma {
		return inputError("A signature field looks like the signature that goes in it.")
	}
	if x.Alineacion != nil {
		if *x.Alineacion < 0 || *x.Alineacion > 2 {
			return inputError("The alignment is 0, 1 or 2.")
		}
		c.poner(campo, "Q", int64(*x.Alineacion))
	}
	if x.Tamano != nil || x.Color != nil {
		if err := c.letra(campo, x); err != nil {
			return err
		}
	}
	for clave, valor := range map[pdfName]*string{"BG": x.Fondo, "BC": x.Borde} {
		if valor == nil {
			continue
		}
		if err := c.colorDelMarco(campo, clave, *valor); err != nil {
			return err
		}
	}
	return nil
}

// colorDelMarco pone el fondo o el borde de un campo; vacío es sin color.
func (c *editorDeCampos) colorDelMarco(campo CampoFormulario, clave pdfName, hex string) error {
	color := pdfArray{}
	if hex != "" {
		rgb, ok := colorDeHex(hex)
		if !ok {
			return inputError("That is not a color.")
		}
		color = colorPDF(rgb)
	}
	for _, num := range c.widgetsDe(campo) {
		c.dentro(c.dict(num), "MK")[clave] = color
	}
	return nil
}

// poner deja un atributo en el campo, y lo quita de sus sitios, que mandarían sobre él. Nil
// lo quita.
func (c *editorDeCampos) poner(campo CampoFormulario, clave pdfName, valor pdfObj) {
	for _, num := range c.widgetsDe(campo) {
		delete(c.dict(num), clave)
	}
	for _, num := range campo.objetos {
		dict := c.dict(num)
		dict[clave] = valor
		if valor == nil {
			delete(dict, clave)
		}
	}
}

func (c *editorDeCampos) banderas(campo CampoFormulario, x CampoCambiado, redibujar *bool) error {
	nodo, _ := c.d.resolver(pdfRef{Num: campo.objetos[0]}).(pdfDict)
	antes := c.d.banderasHeredadas(nodo)
	ff := antes
	tope := campo.MaxLongitud
	if x.MaxLongitud != nil {
		tope = *x.MaxLongitud
		if campo.Tipo != CampoTexto || tope < 0 || tope > maxLargoDeCampo {
			return inputError("That is not a valid length limit.")
		}
		if tope > 0 && len([]rune(campo.Valor)) > tope {
			return ErrLargoDeCampo
		}
		c.poner(campo, "MaxLen", int64(tope))
		if tope == 0 {
			c.poner(campo, "MaxLen", nil)
		}
	}
	texto, desplegable, lista := campo.Tipo == CampoTexto, campo.Tipo == CampoDesplegable, campo.Tipo == CampoLista
	for _, b := range []struct {
		pide  *bool
		bit   int64
		suyo  bool
		quita int64
	}{
		{x.SoloLectura, ffSoloLectura, true, 0},
		{x.Obligatorio, ffObligatorio, true, 0},
		{x.VariasLineas, ffVariasLineas, texto, ffPeine | ffContrasena},
		{x.Contrasena, ffContrasena, texto, ffPeine | ffVariasLineas},
		{x.Peine, ffPeine, texto, ffVariasLineas | ffContrasena},
		{x.Editable, ffEditable, desplegable, 0},
		{x.Multiple, ffSeleccionN, lista, 0},
	} {
		if b.pide == nil {
			continue
		}
		if !b.suyo {
			return inputError("That property does not belong to this kind of field.")
		}
		ff &^= b.bit
		if *b.pide {
			ff = ff&^b.quita | b.bit
		}
	}
	if ff&ffPeine != 0 && texto && tope == 0 {
		if x.Peine != nil && *x.Peine {
			return inputError("A comb field needs a length limit: its number of cells.")
		}
		ff &^= ffPeine
	}
	if ff != antes {
		c.poner(campo, "Ff", ff)
	}
	*redibujar = (ff^antes)&(ffVariasLineas|ffContrasena|ffPeine) != 0 || ff&ffPeine != 0 && tope != campo.MaxLongitud
	return nil
}

// opciones pone las de una lista. Las que ya estaban siguen valiendo lo mismo en el fichero, y
// lo elegido que ya no está se quita.
func (c *editorDeCampos) opciones(campo CampoFormulario, nuevas []string) error {
	if campo.Tipo != CampoLista && campo.Tipo != CampoDesplegable || len(nuevas) > maxLargoDeCampo {
		return inputError("This field has no list of options.")
	}
	opt, lista := pdfArray{}, []string{}
	for _, o := range nuevas {
		if o = strings.TrimSpace(o); o == "" || slices.Contains(lista, o) {
			continue
		}
		lista = append(lista, o)
		if exp, hay := campo.exporta[o]; hay && exp != o {
			opt = append(opt, pdfArray{cadenaDeTexto(exp), cadenaDeTexto(o)})
		} else {
			opt = append(opt, cadenaDeTexto(o))
		}
	}
	c.poner(campo, "Opt", opt)
	c.poner(campo, "TI", nil)
	campo.Opciones = lista
	var quedan []string
	for _, v := range campo.elegidas(campo.Valor) {
		if campo.Editable || slices.Contains(lista, v) {
			quedan = append(quedan, v)
		}
	}
	for _, num := range campo.objetos {
		dict := c.dict(num)
		ponerValor(dict, campo, strings.Join(quedan, "\n"))
		if !campo.Editable && !slices.Contains(lista, campo.PorDefecto) {
			delete(dict, "DV")
		}
	}
	return nil
}

// letra cambia el tamaño o el color con los que se escribe.
func (c *editorDeCampos) letra(campo CampoFormulario, x CampoCambiado) error {
	for _, num := range c.widgetsDe(campo) {
		w := c.dict(num)
		da := c.l.daDeCampo(c.l.atributosDeCampo(w))
		tam, color := interpretarDA(da)
		if x.Tamano != nil {
			if tam = *x.Tamano; !(tam >= 0 && tam <= 300) {
				return inputError("That is not a letter size.")
			}
		}
		if x.Color != nil {
			rgb, ok := colorDeHex(*x.Color)
			if !ok {
				return inputError("That is not a color.")
			}
			color = rgb
		}
		nombre := nombreLetraDA(da)
		if nombre == "" {
			nombre = "Helv"
		}
		w["DA"] = pdfString(fmt.Sprintf("/%s %s Tf %s %s %s rg", nombre, numPDF(tam), numPDF(color[0]), numPDF(color[1]), numPDF(color[2])))
	}
	return nil
}

// colorDeHex lee «#rrggbb».
func colorDeHex(s string) ([3]float64, bool) {
	v, err := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	if err != nil || len(s) != 7 || s[0] != '#' {
		return [3]float64{}, false
	}
	en := func(b uint64) float64 { return float64(b&0xFF) / 255 }
	return [3]float64{en(v >> 16), en(v >> 8), en(v)}, true
}

// renombrar le da otro nombre completo. Los guiones y los botones que lo nombran lo siguen.
func (c *editorDeCampos) renombrar(campos []CampoFormulario, campo CampoFormulario, nuevo string) error {
	if nuevo == campo.Nombre {
		return nil
	}
	if nuevo == "" || len(nuevo) > maxNombreDeCampo {
		return inputError("A field needs a name.")
	}
	for _, otro := range campos {
		if otro.Nombre == nuevo || strings.HasPrefix(otro.Nombre, nuevo+".") || strings.HasPrefix(nuevo, otro.Nombre+".") && otro.Nombre != campo.Nombre {
			return ErrNombreDeCampo
		}
	}
	for _, num := range campo.objetos {
		dict := c.dict(num)
		t, _ := c.d.resolver(dict["T"]).(pdfString)
		grupo := strings.TrimSuffix(campo.Nombre, decodificarTextoPDF(t))
		parte, mismo := strings.CutPrefix(nuevo, grupo)
		if !mismo || parte == "" {
			c.sacarDelGrupo(num)
			parte = nuevo
		}
		dict["T"] = cadenaDeTexto(parte)
	}
	for _, otro := range campos {
		// Un código lleva también los nombres.
		c.recalcular = c.recalcular || otro.Codigo != nil && slices.Contains(otro.Codigo.Campos, campo.Nombre)
		for _, num := range append(c.widgetsDe(otro), otro.objetos...) {
			c.nombrarEnAcciones(num, campo.Nombre, nuevo)
		}
	}
	return nil
}

// sacarDelGrupo lleva un campo de un grupo a la raíz del formulario, con lo que heredaba.
func (c *editorDeCampos) sacarDelGrupo(num int) {
	dict := c.dict(num)
	for k, v := range c.l.atributosDeCampo(dict) {
		dict[k] = v
	}
	c.quitar(num)
	delete(c.fuera, num)
	c.lector = nil // ahora va el último
	delete(dict, "Parent")
	c.padre[num] = 0
	forma := c.forma()
	forma["Fields"] = append(arrayResuelto(c.d, forma["Fields"]), pdfRef{Num: num})
}

// nombrarEnAcciones pone el nombre nuevo donde las acciones de un objeto decían el viejo: el
// total que lo suma o el botón que lo borra dejarían de hacerlo sin avisar.
func (c *editorDeCampos) nombrarEnAcciones(num int, viejo, nuevo string) {
	dict, _ := c.d.resolver(pdfRef{Num: num}).(pdfDict)
	for _, k := range []pdfName{"A", "AA"} {
		if accion, cambia := c.conOtroNombre(dict[k], viejo, nuevo, 0); cambia {
			c.dict(num)[k] = accion
		}
	}
}

func (c *editorDeCampos) conOtroNombre(o pdfObj, viejo, nuevo string, prof int) (pdfObj, bool) {
	if prof > maxAccionesEncadenadas {
		return o, false
	}
	cambia := false
	switch v := c.d.resolver(o).(type) {
	case pdfDict:
		if v["Subtype"] != nil || v["Kids"] != nil || v["Parent"] != nil {
			return o, false // un campo o una página, no una acción
		}
		out := copiaLlana(v)
		for k, h := range v {
			if k == "JS" {
				guion := c.d.textoDeGuion(h)
				if otro := conNombreEnGuion(guion, viejo, nuevo); otro != guion {
					out[k], cambia = cadenaDeTexto(otro), true
				}
				continue
			}
			if otro, si := c.conOtroNombre(h, viejo, nuevo, prof+1); si {
				out[k], cambia = otro, true
			}
		}
		if cambia {
			return out, true
		}
	case pdfArray:
		out := slices.Clone(v)
		for i, h := range v {
			if otro, si := c.conOtroNombre(h, viejo, nuevo, prof+1); si {
				out[i], cambia = otro, true
			}
		}
		if cambia {
			return out, true
		}
	case pdfString:
		if decodificarTextoPDF(v) == viejo {
			return cadenaDeTexto(nuevo), true
		}
	}
	return o, false
}

// textoDeGuion es el código de un /JS, escrito en una cadena o en un flujo.
func (d *PDFDoc) textoDeGuion(o pdfObj) string {
	switch js := d.resolver(o).(type) {
	case pdfString:
		return decodificarTextoPDF(js)
	case *pdfStream:
		if b, err := d.datosDeFlujo(js); err == nil {
			if utf8.Valid(b) {
				return string(b)
			}
			return decodificarTextoPDF(pdfString(b))
		}
	}
	return ""
}

// conNombreEnGuion cambia el nombre donde va entero: entre comillas, o suelto en la notación
// simplificada.
func conNombreEnGuion(guion, viejo, nuevo string) string {
	escapa := strings.NewReplacer(`\`, `\\`, `"`, `\"`, `'`, `\'`)
	for _, q := range []string{`"`, `'`} {
		guion = strings.ReplaceAll(guion, q+viejo+q, q+escapa.Replace(nuevo)+q)
	}
	m := reNotacion.FindStringSubmatchIndex(guion)
	if m == nil {
		return guion
	}
	return guion[:m[2]] + conNombreEnNotacion(guion[m[2]:m[3]], viejo, nuevo) + guion[m[3]:]
}

func conNombreEnNotacion(s, viejo, nuevo string) string {
	var escapado, out strings.Builder
	for i := range len(nuevo) {
		if !esLetraDeNombre(nuevo[i]) {
			escapado.WriteByte('\\')
		}
		escapado.WriteByte(nuevo[i])
	}
	p := &notacion{s: s}
	for p.i < len(s) {
		ini := p.i
		if c := s[ini]; c >= '0' && c <= '9' || c == '.' {
			_, _ = p.numero() // «2.5» no es un nombre
		} else if p.nombre() == viejo {
			out.WriteString(escapado.String())
			continue
		}
		if p.i == ini {
			p.i++
		}
		out.WriteString(s[ini:p.i])
	}
	return out.String()
}

// redibujar le pone a un widget la apariencia que sale de su diccionario. Si solo ha cambiado
// de tamaño, el dibujo que tenía sigue sirviendo —la norma lo estira— y se queda cuando dice
// algo que el diccionario no: la imagen de un botón, el símbolo de quien hizo la casilla.
func (c *editorDeCampos) redibujar(num int, cambio cambioDeDibujo) {
	w := c.dict(num)
	rect, ok := c.l.rectangulo(w["Rect"])
	if !ok {
		return
	}
	vista := c.l.widgetResuelto(w)
	at := c.l.atributosDeCampo(w)
	da := c.l.daDeCampo(at)
	if radio, casilla := c.l.casillaDeFormulario(w); casilla {
		if marcoDeMK(vista) == nil || cambio == otraEscala {
			return
		}
		estados := pdfDict{}
		for _, estado := range []pdfName{pdfName(c.d.estadoActivado(w)), "Off"} {
			dibujo, ok := dibujarCasilla(vista, rect, radio, estado != "Off", da)
			if !ok {
				return
			}
			numAP := c.e.reservar()
			c.e.cuerpos[numAP-1] = dibujo
			estados[estado] = pdfRef{Num: numAP}
		}
		w["AP"] = pdfDict{"N": estados}
		return
	}
	campo, valor, ok := c.l.campoParaDibujar(w, at, rect)
	if mk, _ := c.d.resolver(w["MK"]).(pdfDict); campo.Tipo == CampoBoton && cambio != otraEscala {
		if icono := c.d.iconoDe(mk); icono != nil {
			c.l.dibujarIcono(c.e, w, w, icono)
			return
		}
	}
	if !ok || campo.Tipo == CampoFirma || campo.Tipo == CampoBoton && c.d.conImagen(w) {
		return
	}
	// Sin nada escrito, solo hay que cuidar el recuadro; y un botón sin rótulo lo tiene en el
	// dibujo.
	sinRecuadro := marcoDeMK(vista) == nil && !campo.Peine
	if cambio != otroAspecto && valor == "" && (sinRecuadro || campo.Tipo == CampoBoton) {
		return
	}
	if q, ok := codigoDePMD(c.d.pmdDe(w)); ok {
		_, ancho, alto := matrizDeGiro(giroDeWidget(vista), rect[2]-rect[0], rect[3]-rect[1])
		w["PMD"] = q.pmd(valor, ancho, alto)
	}
	c.l.aplicarApariencia(c.e, w, w, campo, valor, da)
}

// conImagen dice si lo que se ve de un widget lleva algo más que trazos y letras.
func (d *PDFDoc) conImagen(w pdfDict) bool {
	ap, _ := d.resolver(w["AP"]).(pdfDict)
	n, _ := d.resolver(ap["N"]).(*pdfStream)
	if n == nil {
		return false
	}
	recursos, _ := d.resolver(n.Dict["Resources"]).(pdfDict)
	otros, _ := d.resolver(recursos["XObject"]).(pdfDict)
	return len(otros) > 0
}

// escribir anexa lo cambiado y saca de las páginas lo quitado.
func (c *editorDeCampos) escribir() ([]byte, error) {
	if len(c.tocados)+len(c.fuera)+len(c.listas.cambian) == 0 {
		return c.d.buf, nil // un anexo vacío no lo abren todos
	}
	if c.d.resolver(c.d.formulario()["XFA"]) != nil {
		delete(c.forma(), "XFA") // ver RellenarFormularioPDF: diría los campos de antes
	}
	if co := arrayResuelto(c.d, c.d.formulario()["CO"]); slices.ContainsFunc(co, c.quitado) {
		c.forma()["CO"] = slices.DeleteFunc(co, c.quitado)
	}
	if c.d.formulario()["SigFlags"] != nil && !slices.ContainsFunc(c.d.CamposDelFormulario(), func(f CampoFormulario) bool {
		return f.Tipo == CampoFirma && !c.fuera[f.objeto]
	}) {
		delete(c.forma(), "SigFlags") // el último campo de firma se ha borrado
	}
	if c.e.sinLetra {
		c.forma()["NeedAppearances"] = true
	}
	cambiados := map[int]objetoSalida{}
	for num := range c.tocados {
		cambiados[num] = objetoSalida{valor: c.d.objs[num]}
	}
	for num := range c.fuera {
		cambiados[num] = objetoSalida{valor: pdfNull{}}
	}
	for i := range c.d.paginas {
		if anots := c.listas.de(i); slices.ContainsFunc(anots, c.quitado) {
			c.listas.poner(i, slices.DeleteFunc(anots, c.quitado))
		}
	}
	if err := c.listas.escribirEn(cambiados); err != nil {
		return nil, err
	}
	if err := c.d.actualizarEtiquetasWidgets(c.e, cambiados, c.puestos, c.fuera); err != nil {
		return nil, err
	}
	return anexar(c.d, c.e, cambiados)
}

func (c *editorDeCampos) quitado(o pdfObj) bool { return c.fuera[numDeRef(o)] }
