// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Poner un vídeo o un sonido en una página, moverlo, estirarlo, cambiarle la portada y
// quitarlo.
//
// Se escribe una `/Screen` con una acción `/Rendition` (§13.2), que está en la norma desde
// PDF 1.5; una `/RichMedia` solo entró en la 2.0. Sin `/AA` ni acción al abrir la página:
// nada suena hasta que se pulsa.
package pdf

import (
	"fmt"
	"slices"
	"time"
)

// MedioNuevo es un vídeo o un sonido que se pone en un recuadro de una página (desde 0).
type MedioNuevo struct {
	Pagina int
	Rect   [4]float64
	Nombre string
	Datos  []byte
}

// ErrNoEsMultimedia: por sus bytes, el fichero no es un vídeo ni un sonido.
var ErrNoEsMultimedia = &OperationFailure{Status: 422, Code: "pdf_media_unknown", Message: "That file is not a video or a sound."}

// PonerMultimediaPDF pone el fichero en la página, con un recuadro que dice cómo se llama.
func PonerMultimediaPDF(doc *PDFDoc, n MedioNuevo) ([]byte, error) {
	nombre, err := comprobarAdjuntar(doc, n.Nombre, n.Datos)
	if err != nil {
		return nil, err
	}
	f := formatoDe(n.Datos)
	switch {
	case f.clase != MedioVideo && f.clase != MedioAudio:
		return nil, ErrNoEsMultimedia
	case n.Pagina < 0 || n.Pagina >= doc.NumPaginas():
		return nil, inputError(fmt.Sprintf("Page %d does not exist.", n.Pagina+1))
	case !sePuedePulsar(n.Rect):
		return nil, inputError("A video or a sound needs an area on the page.")
	case len(doc.MultimediaDelDocumento()) >= maxAdjuntos:
		return nil, inputError(fmt.Sprintf("This document already has %d videos and sounds; no more can be added.", maxAdjuntos))
	}
	if doc, err = doc.paraAnexar(); err != nil {
		return nil, err
	}
	return doc.anexarOReescribir(func(d *PDFDoc) ([]byte, error) {
		e, err := nuevoAnexo(d)
		if err != nil {
			return nil, err
		}
		num := e.reservar()
		dict := e.pantallaDe(num, f.conExtension(nombre), f.tipo, n)
		dict["P"] = pdfRef{Num: d.paginas[n.Pagina].num}
		if err := e.vestirMedio(d, dict, n.Rect, d.paginas[n.Pagina].Rotacion); err != nil {
			return nil, err
		}
		e.cuerpos[num-1] = objetoSalida{valor: dict}
		listas := listasDeAnotaciones{doc: d, cambian: map[int]pdfArray{}}
		listas.poner(n.Pagina, append(slices.Clone(listas.de(n.Pagina)), pdfRef{Num: num}))
		cambiados := map[int]objetoSalida{}
		if err := listas.escribirEn(cambiados); err != nil {
			return nil, err
		}
		return anexar(d, e, cambiados)
	})
}

// pantallaDe es la anotación número `num`, con la acción que pone el fichero.
func (e *PDFEnsamblador) pantallaDe(num int, nombre, tipo string, n MedioNuevo) pdfDict {
	titulo := cadenaUTF16(nombre)
	rendicion := pdfDict{
		"Type": pdfName("Rendition"), "S": pdfName("MR"), "N": titulo,
		"C": pdfDict{
			"Type": pdfName("MediaClip"), "S": pdfName("MCD"), "N": titulo,
			"CT": pdfString(tipo), "D": escribirAdjunto(e, nombre, n.Datos, ""),
			// PDF/UA (7.18.6.2) pide el `/CT` y el `/Alt`. Para ponerlo, casi todo lector tiene
			// que dejarlo un momento en el disco.
			"Alt": pdfArray{pdfString(""), titulo},
			"P":   pdfDict{"Type": pdfName("MediaPermissions"), "TF": pdfString("TEMPACCESS")},
		},
		"P": pdfDict{"Type": pdfName("MediaPlayParams"), "BE": pdfDict{"C": true}}, // con sus mandos
	}
	dict := pdfDict{
		"Type": pdfName("Annot"), "Subtype": pdfName("Screen"), "F": int64(4),
		"T": titulo, "Contents": titulo, "M": pdfString(fechaPDF(time.Now())),
		"MK": pdfDict{"CA": titulo},
		"A": pdfDict{
			"Type": pdfName("Action"), "S": pdfName("Rendition"), "OP": int64(0),
			"AN": pdfRef{Num: num}, "R": rendicion,
		},
	}
	dict["NM"] = nombreNuevo(num, dict)
	return dict
}

// CambiarMultimediaPDF mueve o estira el recuadro de uno de los que da la lista, le pone una
// imagen de portada, o las dos cosas.
func CambiarMultimediaPDF(doc *PDFDoc, id string, rect *[4]float64, portada []byte) ([]byte, error) {
	if rect == nil && len(portada) == 0 {
		return nil, inputError("Say what to change.")
	}
	if rect != nil && !sePuedePulsar(*rect) {
		return nil, inputError("A video or a sound needs an area on the page.")
	}
	m, err := doc.medioQueSeCambia(id)
	if err != nil {
		return nil, err
	}
	if doc, err = doc.paraAnexar(); err != nil {
		return nil, err
	}
	return doc.anexarOReescribir(func(d *PDFDoc) ([]byte, error) {
		// Escrito entero, los objetos tienen otro número.
		m, err := d.medioQueSeCambia(m.ID)
		if err != nil {
			return nil, err
		}
		e, err := nuevoAnexo(d)
		if err != nil {
			return nil, err
		}
		original, _ := d.resolver(pdfRef{Num: m.recuadro}).(pdfDict)
		dict := copiaLlana(original)
		if len(portada) > 0 {
			icono, err := e.portadaDeMedio(portada)
			if err != nil {
				return nil, err
			}
			mk, _ := d.resolver(dict["MK"]).(pdfDict)
			mk = copiaLlana(mk)
			mk["I"] = icono
			dict["MK"] = mk
		}
		donde := m.Rect
		if rect != nil {
			donde = *rect
		}
		if err := e.vestirMedio(d, dict, donde, d.paginas[m.Pagina].Rotacion); err != nil {
			return nil, err
		}
		return anexar(d, e, map[int]objetoSalida{m.recuadro: {valor: dict}})
	})
}

// medioQueSeCambia es el de la lista con ese ID, si su recuadro se puede mover y quitar.
func (d *PDFDoc) medioQueSeCambia(id string) (medio, error) {
	var este medio
	d.recorrerMultimedia(func(m medio) bool {
		if m.ID == id {
			este = m
		}
		return este.ID == ""
	})
	switch {
	case este.ID == "":
		return este, &OperationFailure{Status: 404, Code: "not_found", Message: "This document has no such video or sound."}
	case este.Fijo:
		return este, inputError("That video or sound is part of something else on the page and can't be changed on its own.")
	}
	return este, nil
}

// portadaDeMedio escribe la imagen como el icono de un `/MK`, que tiene que ser un
// formulario.
func (e *PDFEnsamblador) portadaDeMedio(fichero []byte) (pdfRef, error) {
	num, ancho, alto, err := e.escribirImagen(fichero, "imagen")
	if err != nil {
		return pdfRef{}, err
	}
	girada, ancho, alto := matrizDeOrientacion(fichero, ancho, alto)
	ref := pdfRef{Num: e.reservar()}
	e.cuerpos[ref.Num-1] = objetoSalida{
		valor: pdfDict{
			"Type": pdfName("XObject"), "Subtype": pdfName("Form"), "FormType": int64(1),
			"BBox":      rectPDF([4]float64{0, 0, ancho, alto}),
			"Resources": pdfDict{"XObject": pdfDict{"SytueImg": pdfRef{Num: num}}},
		},
		flujo: []byte("q " + matrizCM(girada) + " /SytueImg Do Q\n"), esFlujo: true,
	}
	return ref, nil
}

// vestirMedio pone el recuadro en `rect` y su aspecto según el `/MK`: la portada (`/I`), entera
// y sin deformarla, o el nombre (`/CA`). Uno de otro programa sin nada de eso se queda con el
// suyo, que se estira.
func (e *PDFEnsamblador) vestirMedio(d *PDFDoc, dict pdfDict, rect [4]float64, giro int) error {
	dict["Rect"] = rectPDF(rect)
	var a Anotacion
	a.Rect, a.matriz = cajaDerecha(rect, giro)
	ancho, alto := a.Rect[2], a.Rect[3]
	mk, _ := d.resolver(dict["MK"]).(pdfDict)
	if caja, ok := e.cajaDelIcono(mk["I"]); ok {
		esc := min(ancho/caja[2], alto/caja[3])
		m := matriz{esc, 0, 0, esc, (ancho - caja[2]*esc) / 2, (alto - caja[3]*esc) / 2}
		e.escribirApariencia(a, dict, []byte("q "+matrizCM(m)+" /SytueImg Do Q\n"), pdfDict{"XObject": pdfDict{"SytueImg": mk["I"]}})
		return nil
	}
	nombre := textoDelTitulo(d.resolver(mk["CA"]))
	if nombre == "" {
		return nil
	}
	letras := nuevoLetrero()
	contenido := letreroDeMedio(letras, nombre, ancho, alto)
	fuentes, err := letras.fuentes(e)
	if err != nil {
		return err
	}
	e.escribirApariencia(a, dict, []byte(contenido), pdfDict{"Font": fuentes})
	return nil
}

// cajaDelIcono es el `/BBox` de una portada si va desde (0, 0), como las de portadaDeMedio.
func (e *PDFEnsamblador) cajaDelIcono(icono pdfObj) ([4]float64, bool) {
	dict, _ := e.valorSalida(icono).(pdfDict) // recién escrita
	if st, ok := e.valorSalida(icono).(*pdfStream); ok {
		dict = st.Dict
	}
	caja, ok := e.origenAnexo.rectDeAnotacion(pdfDict{"Rect": dict["BBox"]})
	return caja, ok && caja[0] == 0 && caja[1] == 0 && dict["Matrix"] == nil
}

// letreroDeMedio es el recuadro sin portada: gris, con el triángulo de reproducir y el nombre
// abajo, que en el centro van los mandos de quien lo reproduce.
func letreroDeMedio(letras *letrero, nombre string, ancho, alto float64) string {
	tam := max(4, min(10, alto*0.4, ancho*0.4))
	margen := tam * 0.6
	n := numPDF
	b := fmt.Sprintf("0.93 g 0.62 G 1 w 0.5 0.5 %s %s re B\n0.25 g %s %s m %s %s l %s %s l f\n", n(ancho-1), n(alto-1),
		n(margen), n(margen), n(margen), n(margen+tam), n(margen+tam*0.85), n(margen+tam/2))
	t := rotulado{texto: nombre, tam: tam, cjk: cjkDe(nombre)}
	x := 2*margen + tam
	cabe := ancho - margen - x
	if letras.ancho(t.texto, t) > cabe {
		r := []rune(nombre)
		for len(r) > 0 && letras.ancho(string(r)+"…", t) > cabe {
			r = r[:len(r)-1]
		}
		if t.texto = string(r) + "…"; len(r) == 0 {
			return b
		}
	}
	return b + letras.escribir(t, x, margen+tam*0.15, 0.25)
}

// QuitarMultimediaPDF quita el recuadro y su fichero. Lo escribe todo de nuevo, como al quitar
// un adjunto: anexado, el vídeo seguiría dentro. Si el fichero es también el de otro recuadro
// o está entre los adjuntos, sigue.
func QuitarMultimediaPDF(doc *PDFDoc, id string) ([]byte, error) {
	if doc == nil {
		return nil, inputError("The PDF is missing.")
	}
	m, err := doc.medioQueSeCambia(id)
	if err != nil {
		return nil, err
	}
	sobran := map[int]bool{} // los ficheros que solo son suyos
	usan := map[int]bool{}
	doc.recorrerMultimedia(func(o medio) bool {
		de := usan
		if o.recuadro == m.recuadro {
			de = sobran
		}
		de[o.ficha] = true
		if o.st != nil {
			de[o.st.Num] = true
		}
		return true
	})
	doc.recorrerAdjuntos(func(f filespec, _ Adjunto, _ *pdfStream) bool {
		usan[f.flujo], usan[f.ficha] = true, true
		return true
	})
	e := NuevoEnsambladorPDF()
	e.excluidos = map[origenObj]bool{{doc: doc, num: m.recuadro}: true}
	for num := range sobran {
		if num > 0 && !usan[num] {
			e.excluidos[origenObj{doc: doc, num: num}] = true
		}
	}
	for i := range doc.NumPaginas() {
		if err := e.AnadirPagina(doc, i, 0); err != nil {
			return nil, err
		}
	}
	e.ConservarFormulario(doc)
	return e.Bytes()
}
