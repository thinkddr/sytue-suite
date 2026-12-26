// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// AccionDeBoton es lo que hace un botón al pulsarlo.
type AccionDeBoton struct {
	// Hace es "restablecer", "pagina", "web", "ocultar", que enseña u oculta campos, "imagen",
	// que deja elegir la suya (pdfformimagen.go), o una de accionesConNombre; vacío, nada. "otra"
	// solo se lee: no es una de esas, o hace algo más.
	Hace string `json:"hace"`
	// Muestra y Oculta son los campos que enseña y los que oculta, también si es "otra" y es solo
	// parte de lo que hace.
	Muestra []string `json:"muestra,omitempty"`
	Oculta  []string `json:"oculta,omitempty"`
	AdondeLleva
}

// accionesConNombre son las órdenes del lector (/Named) que se entienden (§12.6.4.11).
var accionesConNombre = map[string]pdfName{
	"siguiente": "NextPage", "anterior": "PrevPage", "primera": "FirstPage", "ultima": "LastPage", "imprimir": "Print",
}

// accionDeBoton lee lo que hace un botón al pulsarlo o al soltarlo.
func (d *lectorDeCampos) accionDeBoton(widget, campo pdfDict) *AccionDeBoton {
	var acciones []pdfDict
	for _, dict := range []pdfDict{widget, campo} {
		aa, _ := d.resolver(dict["AA"]).(pdfDict)
		for _, o := range []pdfObj{dict["A"], aa["U"], aa["D"]} {
			if accion, ok := d.resolver(o).(pdfDict); ok {
				acciones = append(acciones, accion)
			}
		}
		if len(acciones) > 0 {
			break // casi siempre son el mismo objeto
		}
	}
	if len(acciones) == 0 {
		return nil
	}
	if len(acciones) == 1 && d.resolver(acciones[0]["Next"]) == nil {
		switch s, _ := d.resolver(acciones[0]["S"]).(pdfName); s {
		case "ResetForm":
			return &AccionDeBoton{Hace: "restablecer"}
		case "JavaScript":
			if esGuionDeImagen(d.textoDeGuion(acciones[0]["JS"])) {
				return &AccionDeBoton{Hace: "imagen"}
			}
		case "Named":
			n, _ := d.resolver(acciones[0]["N"]).(pdfName)
			for hace, orden := range accionesConNombre {
				if n == orden {
					return &AccionDeBoton{Hace: hace}
				}
			}
		}
		if a, ok := d.adondeLlevaLaAccion(acciones[0], d.porObjeto); ok && a.URL != "" {
			return &AccionDeBoton{Hace: "web", AdondeLleva: a}
		} else if ok {
			return &AccionDeBoton{Hace: "pagina", AdondeLleva: a}
		}
	}
	otra := cadenaDeBoton{accion: &AccionDeBoton{Hace: "otra"}}
	for _, a := range acciones {
		otra.cadena = append(otra.cadena, d.cadenaDeAcciones(a)...)
	}
	d.cadenas = append(d.cadenas, otra)
	return otra.accion
}

// cadenaDeBoton es todo lo que hace un botón de los que hacen algo más que ir a un sitio.
type cadenaDeBoton struct {
	accion *AccionDeBoton
	cadena []pdfDict
}

// maxNombresEnBotones corta los que caben entre todos los botones: mil que ocultan los mismos
// cinco mil campos ocupan poco en el fichero y mucho aquí.
const maxNombresEnBotones = 1 << 20

// losQueOcultan dice qué campos enseña y cuáles oculta cada botón. Va al final, con los nombres
// de todos: el de un grupo es el de cada uno de los suyos.
func (d *lectorDeCampos) losQueOcultan(campos []CampoFormulario) {
	if len(d.cadenas) == 0 {
		return
	}
	deGrupo := map[string][]string{}
	for _, c := range campos {
		deGrupo[c.Nombre] = append(deGrupo[c.Nombre], c.Nombre)
		for i, r := range c.Nombre {
			if r == '.' {
				deGrupo[c.Nombre[:i]] = append(deGrupo[c.Nombre[:i]], c.Nombre)
			}
		}
	}
	quedan := maxNombresEnBotones
	for _, b := range d.cadenas {
		ocultos, hace := map[string]bool{}, "ocultar"
		for _, a := range b.cadena {
			nombres, ok := d.losDeHide(a, deGrupo, &quedan)
			if !ok {
				hace = "otra"
			}
			h, si := d.resolver(a["H"]).(bool)
			for _, n := range nombres {
				ocultos[n] = h || !si // manda la última
			}
		}
		if len(ocultos) > 0 {
			b.accion.Hace = hace
		}
		for _, n := range slices.Sorted(maps.Keys(ocultos)) {
			if ocultos[n] {
				b.accion.Oculta = append(b.accion.Oculta, n)
			} else {
				b.accion.Muestra = append(b.accion.Muestra, n)
			}
		}
	}
}

// losDeHide son los campos que nombra una acción /Hide (§12.6.4.10). Falso si no lo es, o si
// nombra algo que no es un campo entero: un comentario, o uno solo de los sitios de un campo.
func (d *lectorDeCampos) losDeHide(accion pdfDict, deGrupo map[string][]string, quedan *int) (nombres []string, ok bool) {
	if s, _ := d.resolver(accion["S"]).(pdfName); s != "Hide" {
		return nil, false
	}
	lista, esLista := d.resolver(accion["T"]).(pdfArray)
	if !esLista {
		lista = pdfArray{accion["T"]}
	}
	ok = true
	for _, o := range lista {
		suyos := deGrupo[d.nombreDeReferencia(o)] // ninguno, si ya se quitó
		if !d.esCampoEntero(o) {
			suyos, ok = nil, false
		}
		if *quedan -= len(suyos) + 1; *quedan < 0 {
			return nil, false
		}
		nombres = append(nombres, suyos...)
	}
	return nombres, ok
}

func (d *lectorDeCampos) esCampoEntero(o pdfObj) bool {
	w, ok := d.resolver(o).(pdfDict)
	if !ok {
		return true // su nombre
	}
	sub, _ := d.resolver(w["Subtype"]).(pdfName)
	padre, _ := d.resolver(w["Parent"]).(pdfDict)
	return (sub == "" || sub == "Widget") && (w["T"] != nil || len(d.widgetsDeCampo(padre)) == 1)
}

// rotuloDeBoton es el texto de un botón. Nil si enseña una imagen, o es solo para eso: cambiarlo
// no se vería.
func (l *lienzo) rotuloDeBoton(w pdfDict) *string {
	campo, rotulo, ok := l.campoParaDibujar(w, l.atributosDeCampo(w), [4]float64{})
	if !ok || campo.Tipo != CampoBoton || l.d.conImagen(w) || l.d.soloIcono(w) {
		return nil
	}
	return &rotulo
}

// boton cambia el texto y lo que hace un sitio de un botón o, sin decir cuál, todos.
func (c *editorDeCampos) boton(campo CampoFormulario, x CampoCambiado) error {
	if x.Rotulo == nil && x.Accion == nil {
		return nil
	}
	if campo.Tipo != CampoBoton {
		return inputError("Only a button has a caption and an action.")
	}
	var accion pdfDict
	if x.Accion != nil {
		campos := c.losCampos()
		for _, n := range slices.Concat(x.Accion.Muestra, x.Accion.Oculta) {
			if !slices.ContainsFunc(campos, func(f CampoFormulario) bool { return cuelgaDe(f.Nombre, n) }) {
				return inputError(fmt.Sprintf("The form has no field called %q.", n))
			}
		}
		var err error
		if accion, err = x.Accion.diccionario(c.d); err != nil {
			return err
		}
	}
	widgets := c.widgetsDe(campo)
	if x.Sitio != nil {
		widgets = []int{campo.Sitios[*x.Sitio].widget}
	}
	for _, num := range widgets {
		w := c.dict(num)
		if x.Rotulo != nil {
			if c.l.rotuloDeBoton(w) == nil {
				return inputError("This button shows an image: it has no caption to change.")
			}
			c.dentro(w, "MK")["CA"] = cadenaDeTexto(strings.TrimSpace(*x.Rotulo))
			c.dibujar[num] = otroAspecto
		}
		if x.Accion == nil {
			continue
		}
		for _, n := range append([]int{num}, campo.objetos...) {
			c.sinAccion(c.dict(n))
		}
		if accion != nil {
			w["A"] = accion
		}
		c.paraImagen(num, w, x.Accion.Hace == "imagen")
	}
	return nil
}

// sinAccion quita lo que hace al pulsarlo. Lo de entrar, salir o pasar por encima se queda.
func (c *editorDeCampos) sinAccion(dict pdfDict) {
	delete(dict, "A")
	if c.d.resolver(dict["AA"]) == nil {
		return
	}
	aa := c.dentro(dict, "AA")
	delete(aa, "U")
	delete(aa, "D")
	if len(aa) == 0 {
		delete(dict, "AA")
	}
}

// diccionario es la acción escrita; nil es ninguna.
func (a AccionDeBoton) diccionario(doc *PDFDoc) (accion pdfDict, err error) {
	if orden := accionesConNombre[a.Hace]; orden != "" {
		return pdfDict{"S": pdfName("Named"), "N": orden}, nil
	}
	switch a.Hace {
	case "":
		return accion, nil
	case "restablecer":
		return pdfDict{"S": pdfName("ResetForm")}, nil
	case "imagen":
		return pdfDict{"S": pdfName("JavaScript"), "JS": pdfString(guionDeImagen)}, nil
	case "ocultar":
		if len(a.Muestra) > 0 {
			accion = ocultarCampos(a.Muestra, false)
		}
		if len(a.Oculta) > 0 {
			antes := ocultarCampos(a.Oculta, true)
			if accion != nil {
				antes["Next"] = accion
			}
			accion = antes
		}
		if accion == nil {
			return nil, inputError("Choose the fields that the button shows or hides.")
		}
		return accion, nil
	case "web":
		if strings.TrimSpace(a.URL) == "" {
			return nil, ErrEnlaceImposible
		}
	case "pagina":
		a.URL = ""
	default:
		return nil, inputError("That is not something a button can do.")
	}
	enlace := pdfDict{}
	if err := a.escribirEn(doc, enlace); err != nil {
		return nil, err
	}
	if a.URL == "" {
		return pdfDict{"S": pdfName("GoTo"), "D": enlace["Dest"]}, nil
	}
	accion, _ = enlace["A"].(pdfDict)
	return accion, nil
}

func ocultarCampos(nombres []string, oculta bool) pdfDict {
	lista := make(pdfArray, len(nombres))
	for i, n := range nombres {
		lista[i] = cadenaDeTexto(n)
	}
	return pdfDict{"S": pdfName("Hide"), "T": lista, "H": oculta}
}

// porDefecto pone lo que «Restablecer» deja en un campo. Si enseñaba el de antes, pasa a
// enseñar el nuevo.
func (c *editorDeCampos) porDefecto(nombre string, x CampoCambiado) error {
	if x.PorDefecto == nil {
		return nil
	}
	valor := *x.PorDefecto
	// Con las opciones, el tope y el formato que acaban de cambiar.
	campos := c.losCampos()
	campo := campos[slices.IndexFunc(campos, func(f CampoFormulario) bool { return f.Nombre == nombre })]
	dv, err := c.valorPorDefecto(campo, valor)
	if err != nil {
		return err
	}
	c.poner(campo, "DV", dv)
	sinMarcar := campo.Tipo == CampoCasilla && !campo.marca(campo.Valor) && !campo.marca(campo.PorDefecto)
	if campo.Valor == campo.PorDefecto || sinMarcar {
		c.valores[campo.objeto] = valor
	}
	return nil
}

// valorPorDefecto es el /DV de ese valor; nil, ninguno.
func (c *editorDeCampos) valorPorDefecto(campo CampoFormulario, valor string) (pdfObj, error) {
	malo := false
	switch campo.Tipo {
	case CampoBoton, CampoFirma:
		return nil, inputError("This kind of field has no default value.")
	case CampoCasilla, CampoOpcion:
		malo = campo.Tipo == CampoOpcion && valor != "" &&
			!slices.ContainsFunc(campo.Sitios, func(s SitioDeCampo) bool { return s.Valor == valor || s.Opcion == valor })
		nodo := c.dict(campo.objetos[0])
		campo.EstadoActivado, _ = c.d.estadoElegido(campo, valor, nodo, c.d.widgetsDeCampo(nodo))
	case CampoLista, CampoDesplegable:
		malo = !campo.Editable &&
			slices.ContainsFunc(campo.elegidas(valor), func(v string) bool { return !slices.Contains(campo.Opciones, v) })
	default:
		if campo.MaxLongitud > 0 && len([]rune(valor)) > campo.MaxLongitud {
			return nil, ErrLargoDeCampo
		}
		if err := campo.rechazo(valor, func(string) (string, bool) { return "", false }); valor != "" && err != nil {
			return nil, err
		}
	}
	if malo {
		return nil, inputError("That is not one of the options of the field.")
	}
	dict := pdfDict{}
	if valor != "" {
		ponerValor(dict, campo, valor)
	}
	return dict["V"], nil
}
