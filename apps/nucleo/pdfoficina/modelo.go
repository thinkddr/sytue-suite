// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package pdfoficina escribe en un formato de ofimática lo que se ha leído de un PDF: DOCX,
// XLSX, PPTX, RTF, HTML o texto. No sabe nada de PDF: recibe las hojas ya leídas
// (apps/nucleo/pdf · ParaOficina), con cada párrafo, tabla e imagen, su letra y su sitio.
//
// La suite ya exporta sus documentos (office/model), pero esos parten del modelo del editor, que
// no guarda dónde está cada cosa en la hoja, y ese paquete no puede viajar en el motor de PDF del
// navegador.
package pdfoficina

import "math"

// Las medidas van en puntos, y el origen es la esquina de arriba a la izquierda de la hoja como
// se lee: una apaisada en el papel ya viene derecha.

// Documento es lo que se convierte.
type Documento struct {
	Titulo, Autor string
	// Idioma es el de sus textos (BCP 47), o vacío.
	Idioma string
	Hojas  []Hoja
}

// Hoja es una página.
type Hoja struct {
	// Numero es cuál es en el PDF, contada desde uno.
	Numero      int
	Ancho, Alto float64
	// RTL: se lee de derecha a izquierda.
	RTL bool
	// Piezas es lo que hay que leer, en su orden. Las que se repiten en todas las páginas van con
	// Papel, y no dentro del texto.
	Piezas []Pieza
	// Fondo son los recuadros de color, las rayas y los dibujos que no se leen, de abajo arriba. En
	// el texto seguido de Word, solo los de los márgenes, con su Papel.
	Fondo []Pieza
}

// Clase es qué es una pieza.
type Clase string

const (
	Parrafo  Clase = "parrafo"
	Titulo   Clase = "titulo"   // con su Nivel
	Elemento Clase = "elemento" // de una lista: con su Signo y su Nivel, desde cero
	Entrada  Clase = "entrada"  // de un índice: el título, un tabulador y la página
	Tabla    Clase = "tabla"
	Figura   Clase = "figura"
	// Recuadro es un rectángulo liso del fondo: con su Relleno, su Borde o los dos.
	Recuadro Clase = "recuadro"
)

// Papel es qué hace una pieza en la hoja, si no es parte del texto.
type Papel string

const (
	Cabecera Papel = "cabecera"
	Pie      Papel = "pie"
)

// Caja es [izquierda, arriba, derecha, abajo].
type Caja [4]float64

func (c Caja) Ancho() float64 { return c[2] - c[0] }
func (c Caja) Alto() float64  { return c[3] - c[1] }

// contiene dice si el medio de la otra cae dentro.
func (c Caja) contiene(x Caja) bool {
	h, v := (x[0]+x[2])/2, (x[1]+x[3])/2
	return h >= c[0] && h <= c[2] && v >= c[1] && v <= c[3]
}

// Pieza es un párrafo, una tabla o una imagen.
type Pieza struct {
	Clase Clase
	Papel Papel
	Nivel int
	// Caja es lo que ocupa en la hoja, y Giro, si va girada, cuántos grados en el sentido de las
	// agujas del reloj.
	Caja Caja
	Giro float64

	// De un texto. Tramos es lo que dice, seguido: los renglones que la hoja parte por falta de
	// sitio ya vienen unidos, y un «\n» es una línea que acaba ahí.
	Tramos []Tramo
	// Signo es el de un elemento de una lista: «•», «1.», «a)».
	Signo string
	// Renglones es cuántos ocupa en la hoja, e Interlineado, la distancia entre ellos (0, si es
	// uno solo).
	Renglones    int
	Interlineado float64
	// Base es a qué altura está el renglón base del primero.
	Base    float64
	Alinear Alineacion
	// Primera es lo que entra el primer renglón respecto a los demás; negativo, si sale.
	Primera float64
	// Columna es de dónde a dónde va la columna de texto en la que está: contra ella se miden
	// las sangrías y el centrado.
	Columna [2]float64

	// De una tabla: los anchos de sus columnas y sus filas.
	Anchos []float64
	Filas  []Fila

	// De una figura.
	Imagen *Imagen
	Alt    string

	// De un recuadro. Relleno es «rrggbb», o vacío.
	Relleno string
	Borde   Borde
}

// Alineacion de un párrafo. En uno que se lee de derecha a izquierda, Izquierda sigue siendo la
// izquierda.
type Alineacion string

const (
	Izquierda   Alineacion = ""
	Centro      Alineacion = "centro"
	Derecha     Alineacion = "derecha"
	Justificado Alineacion = "justificado"
)

// Tramo es texto seguido con la misma letra y el mismo enlace.
type Tramo struct {
	Texto string
	Letra Letra
	// URL es a dónde lleva, o Pagina, si es a una página del PDF: la de la hoja con ese Numero, si
	// también se convierte.
	URL    string
	Pagina int
}

// Letra es cómo va escrito un tramo.
type Letra struct {
	// Familia es el nombre de la suya («Times New Roman»), y Genero, de qué tipo es, por si
	// quien lo abra no la tiene.
	Familia                              string
	Genero                               Genero
	Tam                                  float64
	Negrita, Cursiva, Subrayada, Tachada bool
	// Color es «rrggbb»; vacío, negro. Resaltado, el que lleva detrás, o vacío.
	Color, Resaltado string
	// Sube es 1 en un superíndice y -1 en un subíndice; Tam es entonces la de su renglón.
	Sube int
}

// Genero de una letra.
type Genero string

const (
	SinRemate Genero = "sans"
	ConRemate Genero = "serif"
	Fija      Genero = "mono"
)

// Fila de una tabla.
type Fila struct {
	Alto   float64
	Titulo bool // es la cabecera de la tabla
	Celdas []Celda
}

// Celda de una tabla. Solo están las que empiezan en esa fila: las que tapa una combinada no.
type Celda struct {
	Columna         int // en la que empieza, desde cero
	Filas, Columnas int // las que ocupa: uno o más
	Caja            Caja
	Piezas          []Pieza
	// Fondo es su color, «rrggbb», o vacío.
	Fondo string
	// Bordes son los de arriba, la derecha, abajo y la izquierda. Grosor cero, sin borde.
	Bordes [4]Borde
	// Vertical es dónde va el texto: Izquierda es arriba, Centro, y Derecha, abajo.
	Vertical Alineacion
}

// Borde de una celda.
type Borde struct {
	Grosor float64
	Color  string
}

// Imagen lista para guardarse.
type Imagen struct {
	Datos []byte
	// Tipo es «png» o «jpg».
	Tipo string
	// Ancho y Alto, en píxeles.
	Ancho, Alto int
}

// Cruzada dice si va girada, y no a un cuarto de vuelta: una marca de agua, un sello.
func (p Pieza) Cruzada() bool {
	resto := math.Mod(math.Abs(p.Giro), 90)
	return resto > 1 && resto < 89
}

// Texto es lo que dice la pieza, sin formato.
func (p Pieza) Texto() string {
	if len(p.Tramos) == 1 {
		return p.Tramos[0].Texto
	}
	var out []byte
	for _, t := range p.Tramos {
		out = append(out, t.Texto...)
	}
	return string(out)
}

// Formato de salida.
type Formato string

const (
	DOCX  Formato = "docx"
	XLSX  Formato = "xlsx"
	PPTX  Formato = "pptx"
	HTML  Formato = "html"
	Plano Formato = "txt"
	RTF   Formato = "rtf"

	// Las imágenes no las escribe este paquete, que no pinta.
	PNG  Formato = "png"
	JPEG Formato = "jpg"
	TIFF Formato = "tiff"
)

// EsImagen dice si es el de una imagen de la página.
func (f Formato) EsImagen() bool { return f == PNG || f == JPEG || f == TIFF }

// DeWord dice si es el de un documento de texto con su letra, sus tablas y sus secciones.
func (f Formato) DeWord() bool { return f == DOCX || f == RTF }

// Opciones es lo que se elige al convertir.
type Opciones struct {
	Formato Formato `json:"formato"`
	// ComoLaHoja, en un DOCX o un RTF: cada cosa en el mismo sitio de la hoja que en el PDF, en su marco.
	// Si no, texto seguido que se vuelve a repartir al editarlo.
	ComoLaHoja bool `json:"como_la_hoja,omitempty"`
	// Hojas, en un XLSX: «tabla», una por cada tabla; «pagina», una por página; «una», todo en
	// la misma. Vacío es «tabla».
	Hojas string `json:"hojas,omitempty"`
	// SoloTablas, en un XLSX: sin lo que no va en ninguna.
	SoloTablas bool `json:"solo_tablas,omitempty"`
	// SinImagenes las deja fuera.
	SinImagenes bool `json:"sin_imagenes,omitempty"`
	// PPP es la resolución de una imagen, en píxeles por pulgada; cero son [PPPDeSiempre].
	PPP int `json:"ppp,omitempty"`
	// Color, en una imagen: «gris» o «bn», blanco y negro; vacío, a todo color.
	Color string `json:"color,omitempty"`
	// Calidad es la de un JPEG, de 1 a 100; cero es [CalidadDeSiempre].
	Calidad int `json:"calidad,omitempty"`
	// Una pone todas las páginas en la misma imagen, una debajo de otra. Un TIFF ya las lleva
	// todas, cada una en la suya.
	Una bool `json:"una,omitempty"`
	// Entrelazado escribe el PNG entrelazado (Adam7) para mostrar una vista progresiva.
	Entrelazado bool `json:"entrelazado,omitempty"`
	// Desde y Sigue son para pedir un TIFF por partes, que puestas en fila son el fichero: cuántos
	// bytes hay ya, y si detrás viene otra.
	Desde int64 `json:"desde,omitempty"`
	Sigue bool  `json:"sigue,omitempty"`
	// Nombres son las palabras que el fichero necesita y el PDF no dice, en el idioma de quien lo
	// pide.
	Nombres Nombres `json:"nombres,omitzero"`
}

const (
	PPPDeSiempre     = 150
	CalidadDeSiempre = 82
)

// Los de [Opciones.Color].
const (
	EnGrises       = "gris"
	EnBlancoYNegro = "bn"
)

// Nombres son, sin un título mejor, los de las hojas de un XLSX —«Tabla 1», «Página 3», la de lo que
// no va en ninguna tabla— y el del documento, que también es el título de un HTML. En los que llevan
// número, {n} dice dónde va; sin él, detrás.
type Nombres struct {
	Tabla     string `json:"tabla,omitempty"`
	Pagina    string `json:"pagina,omitempty"`
	Texto     string `json:"texto,omitempty"`
	Documento string `json:"documento,omitempty"`
}
