// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Marcas de agua y fondos hechos con un fichero: un logotipo, un membrete, una textura o
// una página de otro PDF.
//
// Lo elegido se escribe UNA vez, en un formulario derecho como se ve y con su medida por
// /BBox. El de cada tamaño de hoja (dibujoDeCapa.formaPara) solo lo nombra y dice dónde va,
// cuánto se gira y con qué opacidad: el documento no crece con cada página, y para cambiar
// una de esas tres cosas se aprovecha el que ya está, sin volver a pedir el fichero.
package pdf

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	// LayerFile es la parte de `/pdf/pages` con la imagen o el PDF de la capa.
	LayerFile = "fichero"
	// MaxLayerFileBytes acota ese fichero, como el que se adjunta.
	MaxLayerFileBytes = MaxAttachmentBytes
	// EscalaDePagina es la escala que lo ajusta a la página.
	EscalaDePagina = "pagina"
	// contenidoDeCapa es el nombre de lo elegido dentro del XObject de la capa.
	contenidoDeCapa = "SytueCapaX"
)

var (
	errCapaIlegible = &OperationFailure{
		Status: 422, Code: "pdf_layer_file_unreadable",
		Message: "The chosen file is neither an image nor a PDF that can be read.",
	}
	errCapaGrande = &OperationFailure{
		Status: 413, Code: "pdf_layer_file_too_large",
		Message: "The chosen file is too large.",
	}
	errCapaProtegida = &OperationFailure{
		Status: 422, Code: "pdf_layer_file_protected",
		Message: "The chosen PDF is protected: it needs a password or a certificate to be opened.",
	}
	errCapaSinPagina = &OperationFailure{
		Status: 422, Code: "pdf_layer_file_page",
		Message: "The chosen PDF does not have that page.",
	}
)

// capasConFichero son las dos que admiten un fichero, sin tocar nada. Encima del texto va
// velado; detrás, tal cual, que es como se quiere un membrete.
var capasConFichero = map[string]CapaTexto{
	"marca-agua": {Posicion: CapaCentro, Opacidad: 0.3, fichero: &ficheroDeCapa{escala: 0.5}},
	"fondo":      {Posicion: CapaCentro, Opacidad: 1, Debajo: true, fichero: &ficheroDeCapa{escala: 1}},
}

// ficheroDeCapa es lo que dibuja una capa que no es un texto.
type ficheroDeCapa struct {
	datos  []byte
	pagina int    // la que se dibuja si es un PDF, desde 0
	puesto pdfObj // sin datos: lo que ya dibuja la capa que se cambia
	// escala es la parte de la hoja que ocupa, de 0 a 1, sin deformarse. Con 1 se ajusta a ella.
	escala float64
	giro   float64 // grados en el sentido del reloj
	// Ya escrito, su formulario y lo que mide.
	num         int
	ancho, alto float64
}

// fileLayerFromFields es layerFromFields para la capa que pone un fichero.
func fileLayerFromFields(op string, file []byte, puesto pdfObj, doc *PDFDoc, fields map[string]string) (CapaTexto, error) {
	capa, admite := capasConFichero[op]
	if !admite {
		return capa, inputError("Only a watermark or a background can be made from a file.")
	}
	if len(file) > MaxLayerFileBytes {
		return capa, errCapaGrande
	}
	f := *capa.fichero
	capa.fichero = &f
	f.datos, f.puesto = file, puesto
	pagina, err := ParseOptionalInteger(fields["hoja"], 1, 1_000_000)
	if err != nil {
		return capa, err
	}
	f.pagina = pagina - 1
	if pos := strings.TrimSpace(fields["posicion"]); pos != "" && pos != string(CapaCentro) {
		capa.Posicion = LayerPosition(pos)
	}
	if f.escala *= 100; fields["escala"] == EscalaDePagina {
		f.escala = 100
	} else if f.escala, err = porcentaje(fields["escala"], f.escala, 1, 100); err != nil {
		return capa, err
	}
	f.escala /= 100
	if f.giro, err = porcentaje(fields["giro"], 0, -360, 360); err != nil {
		return capa, err
	}
	err = capa.opacidadYPaginas(doc, fields)
	return capa, err
}

// escribir deja lo elegido en el documento que se está haciendo a partir de doc.
func (f *ficheroDeCapa) escribir(e *PDFEnsamblador, doc *PDFDoc, velado bool) error {
	var err error
	if f.datos == nil {
		err = f.yaPuesto(e, doc)
	} else if cfg, _, errImagen := decodificarCabeceraImagen(f.datos); errImagen != nil {
		err = f.escribirPagina(e, doc)
	} else if areaExcede(cfg.Width, cfg.Height, maxPixelesImagen) {
		err = errCapaGrande
	} else {
		err = f.escribirImagen(e)
	}
	if err != nil {
		return err
	}
	// Con opacidad, lo que se solapa dentro de una página se transparentaría entre sí si no
	// se pinta antes como un grupo. Y PDF/A-1 no admite grupos: sin opacidad, no lo lleva.
	dict, _ := e.cuerpos[f.num-1].valor.(pdfDict)
	delete(dict, "Group")
	if velado {
		dict["Group"] = pdfDict{"S": pdfName("Transparency")}
	}
	return nil
}

// yaPuesto trae el de la capa que se cambia.
func (f *ficheroDeCapa) yaPuesto(e *PDFEnsamblador, doc *PDFDoc) error {
	st, _ := doc.resolver(f.puesto).(*pdfStream)
	ref, _ := e.copiarValor(doc, f.puesto).(pdfRef)
	if st == nil {
		return errCapaIlegible
	}
	caja, ok := doc.cajaDe(st.Dict["BBox"])
	if !ok || caja[2] <= 0 || caja[3] <= 0 {
		return errCapaIlegible
	}
	f.num, f.ancho, f.alto = ref.Num, caja[2], caja[3]
	return nil
}

func (f *ficheroDeCapa) escribirImagen(e *PDFEnsamblador) error {
	num, ancho, alto, err := e.escribirImagen(f.datos, LayerFile)
	if err != nil {
		return errCapaIlegible
	}
	m, ancho, alto := matrizDeOrientacion(f.datos, ancho, alto)
	f.envolver(e, num, m, ancho, alto)
	return nil
}

// escribirPagina copia una página de otro PDF con sus comentarios y sus campos ya dibujados.
func (f *ficheroDeCapa) escribirPagina(e *PDFEnsamblador, doc *PDFDoc) error {
	otro, err := LeerPDF(f.datos)
	switch {
	case errors.Is(err, ErrPDFClaveIncorrecta), errors.Is(err, ErrPDFCertificadoNecesario), errors.Is(err, ErrPDFCifrado):
		return errCapaProtegida
	case err != nil:
		return errCapaIlegible
	case f.pagina >= otro.NumPaginas():
		return errCapaSinPagina
	}
	for _, paso := range []func() ([]byte, error){
		func() ([]byte, error) { return ExtraerPaginasPDF(otro, []int{f.pagina}) },
		func() ([]byte, error) { return AplanarAnotacionesPDF(otro) },
	} {
		datos, err := paso()
		if err != nil {
			return err
		}
		if otro, err = otro.releer(datos); err != nil {
			return err
		}
	}
	if otro.capas() != nil {
		// Las capas que su autor apagó siguen apagadas.
		e.extrasCatalogo = pdfDict{"OCProperties": e.capasCombinadas([]*PDFDoc{doc, otro})}
	}
	e.union = map[*PDFDoc]ajusteDeUnion{otro: {claves: -1}} // su etiquetado no viene
	p := otro.paginas[0]
	num, err := e.paginaComoFormulario(otro, p)
	if err != nil {
		return err
	}
	ancho, alto := medidaVista(p)
	f.envolver(e, num, encajarPagina(p, 0, 0, ancho, alto), ancho, alto)
	return nil
}

// envolver hace el formulario de ancho × alto donde el XObject `num` se ve derecho.
func (f *ficheroDeCapa) envolver(e *PDFEnsamblador, num int, m matriz, ancho, alto float64) {
	f.num, f.ancho, f.alto = e.reservar(), ancho, alto
	e.cuerpos[f.num-1] = objetoSalida{valor: pdfDict{
		"Type": pdfName("XObject"), "Subtype": pdfName("Form"),
		"BBox":      pdfArray{0.0, 0.0, ancho, alto},
		"Resources": pdfDict{"XObject": pdfDict{"X": pdfRef{Num: num}}},
	}, flujo: []byte(matrizCM(m) + "\n/X Do\n"), esFlujo: true}
}

// enLaHoja dice cuánto se escala para ocupar su parte de una hoja de ancho × alto, y la caja
// que llena ya girado, contada desde su esquina.
func (f *ficheroDeCapa) enLaHoja(ancho, alto float64) (escala float64, caja [4]float64) {
	caja = cajaDeLoGirado(giroDelReloj(f.giro), [4]float64{0, 0, f.ancho, f.alto})
	escala = f.escala * min(ancho/(caja[2]-caja[0]), alto/(caja[3]-caja[1]))
	for i := range caja {
		caja[i] *= escala
	}
	return escala, caja
}

// colocarFichero es el contenido de la capa en una hoja de ancho × alto.
func colocarFichero(capa CapaTexto, ancho, alto float64) string {
	s, caja := capa.fichero.enLaHoja(ancho, alto)
	ocupa, sube := caja[2]-caja[0], caja[3]-caja[1]
	// Lo que casi llena la hoja no tiene sitio para el margen de siempre.
	margen := min(margenDeCapa(capa, ancho, alto), (ancho-ocupa)/2, (alto-sube)/2)
	x, y := posicionDe(capa.Posicion, ancho, alto, ocupa, sube, margen)
	if capa.Posicion == CapaCentro {
		y -= sube / 2
	}
	estado := ""
	if capa.velada() {
		estado = "/" + estadoDeCapa + " gs\n"
	}
	m := giroDelReloj(capa.fichero.giro).por(matriz{s, 0, 0, s, x - caja[0], y - caja[1]})
	return fmt.Sprintf("%s%s\n/%s Do\n", estado, matrizCM(m), contenidoDeCapa)
}

// velada dice si la capa deja ver lo que tapa.
func (c CapaTexto) velada() bool { return c.Opacidad > 0 && c.Opacidad < 1 }

// vaEn dice si la página i (desde 0) lleva la capa.
func (c CapaTexto) vaEn(i int) bool {
	return len(c.SoloPaginas) == 0 || slices.Contains(c.SoloPaginas, i)
}
