// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Los campos de imagen: un botón que deja elegir una imagen al pulsarlo —la foto, el sello—
// y la enseña. En el fichero es un pulsador cuya acción es una llamada de Acrobat,
// buttonImportIcon; como las AF* de un formato, aquí se reconoce y no se ejecuta. La imagen
// elegida va dos veces: en el /I del /MK del widget, que es el dato, y dibujada en su /AP.
package pdf

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// guionDeImagen es el que se escribe, y el único que se reconoce: con o sin su punto y coma, y
// con los comentarios que lleve, que Acrobat pone uno.
const guionDeImagen = "event.target.buttonImportIcon();"

func esGuionDeImagen(codigo string) bool {
	if len(codigo) > maxLlamadaAF {
		return false
	}
	fichas, err := fichasDeGuion(codigo)
	return err == nil && slices.ContainsFunc([]string{guionDeImagen, strings.TrimSuffix(guionDeImagen, ";")}, func(s string) bool {
		esas, _ := fichasDeGuion(s) //nolint:errcheck // es el de arriba
		return slices.Equal(fichas, esas)
	})
}

// deImagen dice si pulsar el botón, en alguno de sus sitios, deja elegir una imagen.
func (c CampoFormulario) deImagen() bool {
	return slices.ContainsFunc(slices.Concat(c.Sitios, c.Ocultos), func(s SitioDeCampo) bool {
		return s.Accion != nil && s.Accion.Hace == "imagen"
	})
}

// HuecoDeImagen es el sitio de la imagen en un campo de imagen: el /IF de su /MK (ISO 32000-1,
// tabla 247) y lo que ocupa.
type HuecoDeImagen struct {
	// Hay dice si ya enseña una.
	Hay bool `json:"hay,omitempty"`
	// En es su parte del botón, en puntos desde su esquina de abajo a la izquierda y ya girado:
	// sin el borde ni el rótulo.
	En [4]float64 `json:"en"`
	// Cuando se cambia de tamaño: "A" siempre, "B" si es más grande que el sitio, "S" si es más
	// pequeña y "N" nunca.
	Cuando string `json:"cuando"`
	// Deforma: ocupa todo el sitio aunque pierda las proporciones.
	Deforma bool `json:"deforma,omitempty"`
	// X e Y son qué parte de lo que sobra queda a la izquierda y debajo.
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// huecoDeIF lee el /IF. `entero` es que la imagen va también por encima del borde.
func (d *PDFDoc) huecoDeIF(mk pdfDict) (h HuecoDeImagen, entero bool) {
	h = HuecoDeImagen{Cuando: "A", X: 0.5, Y: 0.5}
	f, _ := d.resolver(mk["IF"]).(pdfDict)
	if sw, _ := d.resolver(f["SW"]).(pdfName); sw == "B" || sw == "S" || sw == "N" {
		h.Cuando = string(sw)
	}
	s, _ := d.resolver(f["S"]).(pdfName)
	h.Deforma = s == "A"
	if a, _ := d.resolver(f["A"]).(pdfArray); len(a) == 2 {
		h.X, h.Y = acotar01(comoReal(d.resolver(a[0]))), acotar01(comoReal(d.resolver(a[1])))
	}
	entero, _ = d.resolver(f["FB"]).(bool)
	return h, entero
}

// Caja es dónde queda en el botón una imagen de ese ancho y ese alto.
func (h HuecoDeImagen) Caja(ancho, alto float64) [4]float64 {
	w, a := h.En[2]-h.En[0], h.En[3]-h.En[1]
	grande, pequena := ancho > w || alto > a, ancho < w && alto < a
	if h.Cuando == "A" || h.Cuando == "B" && grande || h.Cuando == "S" && pequena {
		if h.Deforma {
			ancho, alto = w, a
		} else {
			esc := min(w/ancho, a/alto)
			ancho, alto = ancho*esc, alto*esc
		}
	}
	x, y := h.En[0]+(w-ancho)*h.X, h.En[1]+(a-alto)*h.Y
	return [4]float64{x, y, x + ancho, y + alto}
}

// iconoDeBoton es el /I de un botón, un formulario, y la caja que ocupa ya con su /Matrix.
type iconoDeBoton struct {
	ref  pdfObj
	caja [4]float64
}

// iconoDe es el que tiene puesto; nil si no tiene, o si su /TP dice que solo enseña el rótulo.
func (d *PDFDoc) iconoDe(mk pdfDict) *iconoDeBoton {
	st, _ := d.resolver(mk["I"]).(*pdfStream)
	if tp, _ := comoEntero(d.resolver(mk["TP"])); st == nil || tp == 0 {
		return nil
	}
	caja, ok := d.cajaDe(st.Dict["BBox"])
	if !ok {
		return nil
	}
	caja = recorteDeRect(d.matrizDe(st.Dict), caja).caja
	if caja[2]-caja[0] <= 0 || caja[3]-caja[1] <= 0 {
		return nil
	}
	return &iconoDeBoton{ref: mk["I"], caja: caja}
}

// escribirIcono añade un fichero de imagen como /I de un botón. Lo escribe como Acrobat:
// centrado en el origen y a punto por píxel.
func (e *PDFEnsamblador) escribirIcono(fichero []byte) (*iconoDeBoton, error) {
	img, ancho, alto, err := e.escribirImagen(fichero, "imagen")
	if err != nil {
		return nil, err
	}
	m, ancho, alto := matrizDeOrientacion(fichero, ancho, alto)
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{
		valor: pdfDict{
			"Type": pdfName("XObject"), "Subtype": pdfName("Form"), "FormType": int64(1), "Name": pdfName("FRM"),
			"BBox":   pdfArray{0.0, 0.0, ancho, alto},
			"Matrix": pdfArray{1.0, 0.0, 0.0, 1.0, -ancho / 2, -alto / 2},
			"Resources": pdfDict{
				"ColorSpace": pdfDict{"DefaultRGB": calRGBDefecto(), "DefaultGray": calGrayDefecto()},
				"XObject":    pdfDict{"Im0": pdfRef{Num: img}},
			},
		},
		flujo: []byte("q " + matrizCM(m) + " /Im0 Do Q\n"), esFlujo: true,
	}
	return &iconoDeBoton{ref: pdfRef{Num: num}, caja: [4]float64{-ancho / 2, -alto / 2, ancho / 2, alto / 2}}, nil
}

func (d *PDFDoc) soloIcono(w pdfDict) bool {
	mk, _ := d.resolver(w["MK"]).(pdfDict)
	tp, _ := comoEntero(d.resolver(mk["TP"]))
	return tp == 1
}

// ensenarIcono deja el /MK de un botón listo para una imagen, si solo enseñaba su texto.
func (d *PDFDoc) ensenarIcono(mk pdfDict) {
	if tp, _ := comoEntero(d.resolver(mk["TP"])); tp == 0 {
		mk["TP"] = int64(1)
	}
	if mk["IF"] == nil {
		// Es lo que vale por defecto, pero PDFium la arrima a una esquina si no lo pone.
		mk["IF"] = pdfDict{"SW": pdfName("A"), "S": pdfName("P"), "A": pdfArray{0.5, 0.5}}
	}
}

// paraImagen prepara el botón para enseñar una imagen o, si deja de ser de imagen y no tiene
// ninguna, para volver a enseñar su texto.
func (c *editorDeCampos) paraImagen(num int, w pdfDict, si bool) {
	switch {
	case si:
		c.d.ensenarIcono(c.dentro(w, "MK"))
	case c.d.soloIcono(w) && !c.d.conImagen(w):
		delete(c.dentro(w, "MK"), "TP")
	default:
		return
	}
	c.dibujar[num] = otroAspecto
}

// dejaPonerImagenes comprueba que se puede: el campo es de imagen y no hay firma que perder.
// Quien compruebe una da por bueno que cambie el /AP de un campo, pero no su /MK.
func (d *PDFDoc) dejaPonerImagenes(imagenes map[string][]byte, porNombre map[string]CampoFormulario) error {
	for nombre, fichero := range imagenes {
		switch {
		case !porNombre[nombre].deImagen():
			return inputError(fmt.Sprintf("The field %q does not take an image.", nombre))
		case len(fichero) > MaxOperationFileBytes:
			return &OperationFailure{Status: 413, Code: "payload_too_large", Message: "The image is too large."}
		case d.conservaFirmas():
			return fmt.Errorf("%w: no deja cambiar la imagen del campo %q", ErrInvalidaFirmas, nombre)
		}
	}
	return nil
}

// ponerImagenes pone cada imagen en todos los sitios de su campo, o se la quita.
func (r *rellenador) ponerImagenes() error {
	d := r.d
	for _, nombre := range slices.Sorted(maps.Keys(r.imagenes)) {
		var icono *iconoDeBoton
		if fichero := r.imagenes[nombre]; len(fichero) > 0 {
			var err error
			if icono, err = r.e.escribirIcono(fichero); err != nil {
				return err
			}
		}
		for _, num := range d.widgetsDe(r.porNombre[nombre]) {
			w, _ := d.resolver(pdfRef{Num: num}).(pdfDict)
			mk, _ := d.resolver(w["MK"]).(pdfDict)
			mk = copiaLlana(mk)
			delete(mk, "I")
			if icono != nil {
				d.ensenarIcono(mk)
			}
			vista := copiaLlana(w)
			vista["MK"] = mk
			if r.e.origenAnexo == nil {
				// La de antes no se queda en el fichero.
				viaja := copiaLlana(vista)
				delete(viaja, "AP")
				if r.e.otros == nil {
					r.e.otros = map[uintptr]pdfDict{}
				}
				r.e.otros[identidadDe(w)] = viaja
			}
			r.ademas(num, func(e *PDFEnsamblador, dst pdfDict) {
				if e.origenAnexo != nil {
					dst["MK"] = copiaLlana(mk)
				}
				r.l.ponerIcono(e, dst, vista, icono)
			})
		}
	}
	return nil
}

// ponerIcono dibuja el widget `w` con esa imagen, o sin ninguna, y lo pone en `dst`.
func (l *lienzo) ponerIcono(e *PDFEnsamblador, dst, w pdfDict, icono *iconoDeBoton) {
	if icono != nil {
		if mk, ok := dst["MK"].(pdfDict); ok {
			mk["I"] = icono.ref
		}
		l.dibujarIcono(e, dst, w, icono)
		return
	}
	rect, _ := l.rectangulo(w["Rect"])
	at := l.atributosDeCampo(w)
	if campo, rotulo, ok := l.campoParaDibujar(w, at, rect); ok {
		l.aplicarApariencia(e, dst, w, campo, rotulo, l.daDeCampo(at))
	}
}

// maxRotulo es lo más que le quita el rótulo a la imagen, por muy largo que sea.
const maxRotulo = 0.8

// repartoDeBoton da a la imagen y al rótulo su sitio en el botón, según el /TP: 1 solo la
// imagen, 2 el rótulo debajo, 3 encima, 4 a la derecha, 5 a la izquierda y 6 uno sobre otro.
func repartoDeBoton(tp int64, dib dibujoDeCampo, aire float64, rotulo string) (icono, letra [4]float64) {
	todo := [4]float64{aire, aire, dib.ancho - aire, dib.alto - aire}
	if cajaVacia(todo) {
		todo = [4]float64{0, 0, dib.ancho, dib.alto}
	}
	icono, letra = todo, todo
	if rotulo == "" {
		return icono, letra
	}
	switch tp {
	case 2, 3:
		if dib.auto {
			dib.alto /= 3 // la imagen es lo importante
		}
		alto := min(dib.altoDeLinea(dib.tamanoDeLinea(rotulo))+dib.margen, (todo[3]-todo[1])*maxRotulo)
		if tp == 2 {
			icono[1], letra[3] = todo[1]+alto, todo[1]+alto
		} else {
			icono[3], letra[1] = todo[3]-alto, todo[3]-alto
		}
	case 4, 5:
		if dib.auto {
			dib.ancho /= 2
		}
		ancho := min(dib.anchoDe(rotulo, dib.tamanoDeLinea(rotulo))+dib.margen, (todo[2]-todo[0])*maxRotulo)
		if tp == 4 {
			icono[2], letra[0] = todo[2]-ancho, todo[2]-ancho
		} else {
			icono[0], letra[2] = todo[0]+ancho, todo[0]+ancho
		}
	}
	return icono, letra
}

// botonConIcono es lo que hace falta para dibujar uno.
type botonConIcono struct {
	vista      pdfDict
	dib        dibujoDeCampo
	giro       pdfArray
	letra      *letraAnot
	da, rotulo string
	hueco      HuecoDeImagen
	deLetra    [4]float64 // el sitio del rótulo
}

func (l *lienzo) botonConIcono(w pdfDict) (b botonConIcono, ok bool) {
	rect, ok := l.rectangulo(w["Rect"])
	if !ok || rect[2]-rect[0] <= 1 || rect[3]-rect[1] <= 1 {
		return b, false
	}
	b.vista, b.da = l.widgetResuelto(w), l.daDeCampo(l.atributosDeCampo(w))
	mk, _ := b.vista["MK"].(pdfDict)
	tp, _ := comoEntero(l.d.resolver(mk["TP"]))
	if ca, _ := mk["CA"].(pdfString); tp > 1 {
		b.rotulo = decodificarTextoPDF(ca)
	}
	campo := CampoFormulario{Tipo: CampoBoton, Rect: rect}
	b.letra = l.letraParaRellenar(b.da, campo, b.rotulo)
	b.dib, b.giro = nuevoDibujoDeCampo(b.vista, campo, b.da, b.letra)
	hueco, entero := l.d.huecoDeIF(mk)
	b.hueco = hueco
	b.hueco.Hay = l.d.conImagen(w) || l.d.iconoDe(mk) != nil
	grosor, _ := bordeDeWidget(b.vista)
	// Dos veces el borde, como Acrobat.
	b.hueco.En, b.deLetra = repartoDeBoton(tp, b.dib, b.dib.margen+grosor, b.rotulo)
	if entero && b.rotulo == "" {
		b.hueco.En = [4]float64{0, 0, b.dib.ancho, b.dib.alto}
	}
	return b, true
}

// dibujarIcono pone en `dst` la apariencia del widget `w` con esa imagen: su recuadro, la
// imagen encajada como diga su /IF y, si el /TP lo pide, el rótulo.
func (l *lienzo) dibujarIcono(e *PDFEnsamblador, dst, w pdfDict, icono *iconoDeBoton) {
	b, ok := l.botonConIcono(w)
	if !ok {
		return
	}
	recursos := pdfDict{
		"ColorSpace": pdfDict{"DefaultRGB": calRGBDefecto(), "DefaultGray": calGrayDefecto()},
		"XObject":    pdfDict{"FRM": icono.ref},
	}
	if b.rotulo != "" && (b.letra == nil || !e.letraDeCampo(b.letra, recursos)) {
		b.rotulo, e.sinLetra = "", true
	}
	caja := b.hueco.Caja(icono.caja[2]-icono.caja[0], icono.caja[3]-icono.caja[1])
	sx, sy := (caja[2]-caja[0])/(icono.caja[2]-icono.caja[0]), (caja[3]-caja[1])/(icono.caja[3]-icono.caja[1])

	var out strings.Builder
	en := func(sitio [4]float64, m matriz) {
		fmt.Fprintf(&out, "q %s %s %s %s re W n %s\n", numPDF(sitio[0]), numPDF(sitio[1]),
			numPDF(sitio[2]-sitio[0]), numPDF(sitio[3]-sitio[1]), matrizCM(m))
	}
	dibujarMarcoCampo(&out, marcoDeMK(b.vista), b.dib.ancho, b.dib.alto)
	en(b.hueco.En, matriz{sx, 0, 0, sy, caja[0] - icono.caja[0]*sx, caja[1] - icono.caja[1]*sy})
	out.WriteString("/FRM Do\nQ\n")
	if b.rotulo != "" {
		en(b.deLetra, matriz{1, 0, 0, 1, b.deLetra[0], b.deLetra[1]})
		dib := b.dib
		dib.ancho, dib.alto = b.deLetra[2]-b.deLetra[0], b.deLetra[3]-b.deLetra[1]
		_, tinta := interpretarDA(b.da)
		dib.escribir(&out, b.rotulo, tinta)
		out.WriteString("Q\n")
	}
	forma := pdfDict{
		"Type": pdfName("XObject"), "Subtype": pdfName("Form"), "FormType": int64(1),
		"BBox": pdfArray{0.0, 0.0, b.dib.ancho, b.dib.alto}, "Resources": recursos,
	}
	if b.giro != nil {
		forma["Matrix"] = b.giro
	}
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{valor: forma, flujo: []byte(out.String()), esFlujo: true}
	dst["AP"] = pdfDict{"N": pdfRef{Num: num}}
}
