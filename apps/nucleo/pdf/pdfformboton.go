// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"slices"
	"strings"
)

// AccionDeBoton es lo que hace un botón al pulsarlo.
type AccionDeBoton struct {
	// Hace es "restablecer", "pagina" o "web"; vacío, nada. "otra" solo se lee: no es una de
	// esas, o hace algo más.
	Hace string `json:"hace"`
	AdondeLleva
}

// accionDeBoton lee lo que hace un botón al pulsarlo o al soltarlo.
func (d *PDFDoc) accionDeBoton(widget, campo pdfDict, porObjeto map[int]int) *AccionDeBoton {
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
		if s, _ := d.resolver(acciones[0]["S"]).(pdfName); s == "ResetForm" {
			return &AccionDeBoton{Hace: "restablecer"}
		}
		if a, ok := d.adondeLlevaLaAccion(acciones[0], porObjeto); ok && a.URL != "" {
			return &AccionDeBoton{Hace: "web", AdondeLleva: a}
		} else if ok {
			return &AccionDeBoton{Hace: "pagina", AdondeLleva: a}
		}
	}
	return &AccionDeBoton{Hace: "otra"}
}

// rotuloDeBoton es el texto de un botón. Nil si enseña una imagen: cambiarlo no se vería.
func (l *lienzo) rotuloDeBoton(w pdfDict) *string {
	campo, rotulo, ok := l.campoParaDibujar(w, l.atributosDeCampo(w), [4]float64{})
	if !ok || campo.Tipo != CampoBoton || l.d.conImagen(w) {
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
	switch a.Hace {
	case "":
		return accion, nil
	case "restablecer":
		return pdfDict{"S": pdfName("ResetForm")}, nil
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

// porDefecto pone lo que «Restablecer» deja en un campo. Si enseñaba el de antes, pasa a
// enseñar el nuevo.
func (c *editorDeCampos) porDefecto(nombre string, x CampoCambiado) error {
	if x.PorDefecto == nil {
		return nil
	}
	valor := *x.PorDefecto
	// Con las opciones, el tope y el formato que acaban de cambiar.
	campos := c.d.CamposDelFormulario()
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
