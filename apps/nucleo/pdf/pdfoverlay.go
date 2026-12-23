// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Superponer texto sobre las páginas de un PDF existente: marcas de agua,
// encabezados y pies, y numeración —incluida la numeración Bates que piden los
// despachos—. Tres funciones de producto sobre UNA primitiva, porque las tres
// son lo mismo: pintar una cadena en un sitio de cada página.
//
// La técnica es la que permite hacerlo sin tocar el contenido original: el
// `/Contents` de una página puede ser un ARRAY de flujos que el visor concatena,
// así que basta añadir uno al final. Lo que ya había se dibuja primero y la capa
// encima; el contenido original no se reescribe ni se reinterpreta.
//
// El flujo que se añade solo llama a un XObject de formulario, que es donde está
// dibujada la capa, con su letra y su opacidad dentro: así dos capas de una página
// no se pisan los recursos, y como va marcado (pdfcapasmarca.go) se puede volver a
// encontrar para quitarla o cambiarla (pdfcapaspuestas.go).
//
// La capa se coloca sobre la hoja COMO SE VE: en una página girada (/Rotate), el
// pie va abajo y derecho, no por el canto. Se escribe con la Liberation Sans
// incrustada, que trae el griego, el cirílico y el hebreo, y va marcada como
// artefacto (/Artifact): un lector de pantalla no debe leer «BORRADOR» en mitad
// de cada página.
//
// Sobre la opacidad: un PDF no tiene «alfa» en el color, se consigue con un
// estado gráfico extendido (`/ExtGState` con `/ca`). Sin él, una marca de agua
// taparía el texto de debajo en vez de velarlo.
package pdf

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// PosicionCapa dice dónde va el texto en la página.
type PosicionCapa string

const (
	// CapaDiagonal cruza la página en diagonal, de esquina inferior izquierda a
	// superior derecha: la marca de agua clásica.
	CapaDiagonal PosicionCapa = "diagonal"
	CapaCentro   PosicionCapa = "centro"

	CapaSuperiorIzq PosicionCapa = "superior-izquierda"
	CapaSuperiorCen PosicionCapa = "superior-centro"
	CapaSuperiorDer PosicionCapa = "superior-derecha"
	CapaInferiorIzq PosicionCapa = "inferior-izquierda"
	CapaInferiorCen PosicionCapa = "inferior-centro"
	CapaInferiorDer PosicionCapa = "inferior-derecha"
)

// CapaTexto describe qué escribir y dónde.
type CapaTexto struct {
	// Texto admite dos marcadores que se sustituyen por página:
	// «{pagina}» (empezando en Desde) y «{total}». Con eso se cubren tanto la
	// numeración corriente como la Bates, que es un contador correlativo con
	// prefijo y relleno de ceros: «ACME-{pagina}» con Desde=1 y Digitos=6.
	Texto string
	// Digitos rellena «{pagina}» con ceros a la izquierda hasta esa anchura.
	// 0 = sin relleno. La numeración Bates se identifica por esto.
	Digitos int
	// Desde es el número de la primera página numerada (por defecto 1).
	Desde int

	Posicion PosicionCapa
	// Tamano en puntos. 0 usa 48 en el centro y 10 en las esquinas, y en diagonal
	// el que cruza el 60 % de la hoja. Si el texto no cabe a lo ancho, se achica.
	Tamano float64
	// Opacidad de 0 (invisible) a 1 (opaca). 0 se trata como 1.
	Opacidad float64
	// Gris de 0 (negro) a 1 (blanco). El valor cero es negro, que es lo que se
	// quiere en un pie; una marca de agua suele querer 0.5.
	Gris float64
	// Margen desde el borde para las posiciones de esquina. 0 usa 36 pt (media
	// pulgada), que es el margen habitual de un documento de oficina, y menos en
	// una hoja más pequeña que un A6.
	Margen float64
	// SoloPaginas limita la capa a esas páginas (0-based). Vacío = todas.
	SoloPaginas []int
	// Correlativo cuenta solo las páginas en que se pone: la primera lleva Desde, y {total}
	// es el número de la última. Sin él, cada una lleva el que le toca por su sitio, y
	// {total} son las páginas del documento.
	Correlativo bool
	// Debajo pinta la capa ANTES del contenido, no encima. Es la diferencia
	// entre un fondo y una marca de agua: el fondo no tapa el texto ni las
	// tablas —queda detrás, como el membrete de un papel—, y por eso puede ir
	// opaco sin estorbar a la lectura.
	Debajo bool

	// fichero es lo que se dibuja en vez de Texto (pdfcapasfichero.go).
	fichero *ficheroDeCapa
	// grupo es el nombre de la capa del documento a la que va; vacío, a ninguna (pdfcapasgrupo.go).
	grupo string
	// campos son los de `/pdf/pages` con que se pidió, para poder cambiarla después.
	campos map[string]string
	// numeros fija el de cada página (0-based), en vez de contarlos.
	numeros map[int]int
}

// SuperponerTextoPDF devuelve el documento con la capa añadida en cada página.
func SuperponerTextoPDF(doc *PDFDoc, capa CapaTexto) ([]byte, error) {
	return superponerTexto(doc, capa, nil)
}

// superponerTexto pone la capa y, a la vez, quita las de `fuera`.
func superponerTexto(doc *PDFDoc, capa CapaTexto, fuera *capasFuera) ([]byte, error) {
	if strings.TrimSpace(capa.Texto) == "" && capa.fichero == nil {
		return nil, fmt.Errorf("pdf: la capa no tiene texto")
	}
	if doc.NumPaginas() == 0 {
		return nil, fmt.Errorf("pdf: el documento no tiene páginas")
	}

	letra := nuevaLetraAnot()
	textos, numeros, err := textosDeCapa(capa, doc.NumPaginas(), letra)
	if err != nil {
		return nil, err
	}

	e := NuevoEnsambladorPDF()
	dibujo := dibujoDeCapa{e: e, capa: capa, letra: letra, grupo: e.grupoDeCapa(doc, capa, fuera), formas: map[hojaDeCapa]int{}}
	fuera.excluirDe(e, doc)
	if capa.fichero != nil {
		if err := capa.fichero.escribir(e, doc, capa.velada()); err != nil {
			return nil, err
		}
	} else if dibujo.fuente, err = letra.sub.Escribir(escritorDeFuente{e}); err != nil {
		return nil, fmt.Errorf("pdf: la letra de la capa: %w", err)
	}
	if dibujo.grupo != nil {
		e.anotarGrupo(doc, dibujo.grupo)
	}
	for i, texto := range textos {
		if err := e.anadirPaginaSinCapas(doc, i, fuera); err != nil {
			return nil, err
		}
		if !capa.vaEn(i) {
			continue
		}
		p, err := doc.Pagina(i)
		if err != nil {
			return nil, err
		}
		if err := dibujo.superponerEnUltima(p, texto, numeros[i]); err != nil {
			return nil, err
		}
	}
	return e.Bytes()
}

// textosDeCapa son el texto de cada página, vacío en las que no lo llevan, y su número. Las
// letras quedan apuntadas en el subconjunto.
func textosDeCapa(capa CapaTexto, total int, letra *letraAnot) ([]string, []int, error) {
	solo := map[int]bool{}
	for _, i := range capa.SoloPaginas {
		solo[i] = true
	}
	desde := capa.Desde
	if desde == 0 {
		desde = 1
	}
	textos, numeros := make([]string, total), make([]int, total)
	ultimo, puestas := total, 0
	if capa.Correlativo {
		numeradas := len(solo)
		if numeradas == 0 {
			numeradas = total
		}
		ultimo = desde + numeradas - 1
	}
	for i := range textos {
		if len(solo) > 0 && !solo[i] {
			continue
		}
		numeros[i] = desde + i
		if capa.Correlativo {
			numeros[i] = desde + puestas
			puestas++
		}
		if n, fijo := capa.numeros[i]; fijo {
			numeros[i] = n
		}
		textos[i] = resolverMarcadores(capa, numeros[i], ultimo)
		if faltan := letra.faltan(textos[i]); faltan != "" {
			return nil, nil, inputError(fmt.Sprintf("The text has characters that cannot be written: %s", faltan))
		}
		letra.tj(textos[i]) // apunta sus letras en el subconjunto
	}
	return textos, numeros, nil
}

// dibujoDeCapa escribe la capa en las páginas de un documento. Un mismo texto en hojas del
// mismo tamaño es el mismo XObject: el «BORRADOR» de quinientas páginas va una vez.
type dibujoDeCapa struct {
	e      *PDFEnsamblador
	capa   CapaTexto
	letra  *letraAnot
	grupo  pdfObj // la capa del documento; nil, ninguna
	fuente int
	estado int
	marca  *marcaDeCapa
	formas map[hojaDeCapa]int
}

type hojaDeCapa struct {
	texto       string
	ancho, alto float64
}

// superponerEnUltima añade la capa a la página recién agregada, trabajando sobre
// su DICCIONARIO y no sobre los bytes ya serializados. La diferencia no es de
// estilo: parcheando texto, una página cuyo /Resources es una referencia
// indirecta acababa con la clave duplicada y el recurso de la capa se perdía sin
// error — el texto simplemente no se pintaba.
func (c *dibujoDeCapa) superponerEnUltima(p PDFPagina, texto string, numero int) error {
	pp := c.e.ultimaPendiente()
	if pp == nil {
		return fmt.Errorf("pdf: no hay página a la que superponer")
	}
	// La capa se dibuja en la hoja como se ve, con el origen abajo a la izquierda,
	// y esta matriz la lleva al espacio de la página: deshace el giro y pone el
	// origen en la esquina de la caja, que no tiene por qué ser (0, 0).
	aPagina, ok := matrizBase(p).inversa()
	if !ok {
		return fmt.Errorf("pdf: la caja de la página no se puede invertir")
	}
	nombre := c.e.recursoLibre(pp, "XObject", "SytueCapa")
	trazo := "/Artifact <</Type /Pagination /Subtype /" + claseDeCapa(c.capa) + ">> BDC\nq\n"
	if m := (matriz{1, 0, 0, -1, 0, p.Alto}).por(aPagina); !m.esIdentidad() {
		trazo += ftoa(m[0]) + " " + ftoa(m[1]) + " " + ftoa(m[2]) + " " + ftoa(m[3]) + " " +
			ftoa(m[4]) + " " + ftoa(m[5]) + " cm\n"
	}
	trazo += "/" + string(nombre) + " Do\nQ\nEMC\n"

	forma := pdfRef{Num: c.formaPara(p, texto, numero)}
	numFlujo := c.e.reservar()
	c.e.cuerpos[numFlujo-1] = objetoSalida{valor: pdfDict{}, flujo: []byte(trazo), esFlujo: true}

	// El /Contents pasa a ser un array con lo que ya había y la capa DETRÁS, que
	// es lo que hace que se dibuje encima sin tocar el contenido original. Un
	// fondo va justo al revés: primero él, y el documento encima.
	c.e.anadirAlContenido(pp, pdfRef{Num: numFlujo}, c.capa.Debajo)
	pp.dict["Resources"] = c.e.recursosCon(pp, map[pdfName]pdfDict{"XObject": {nombre: forma}})
	c.e.reserializarPendiente(pp)
	return nil
}

// formaPara es el XObject con la capa dibujada para una hoja como la de p.
func (c *dibujoDeCapa) formaPara(p PDFPagina, texto string, numero int) int {
	clave := hojaDeCapa{texto, p.Ancho, p.Alto}
	if num, hay := c.formas[clave]; hay {
		return num
	}
	var recursos pdfDict
	var trazo string
	if c.capa.fichero != nil {
		recursos = pdfDict{"XObject": pdfDict{contenidoDeCapa: pdfRef{Num: c.capa.fichero.num}}}
		trazo = colocarFichero(c.capa, p.Ancho, p.Alto)
	} else {
		recursos = pdfDict{"Font": pdfDict{letraDeCapa: pdfRef{Num: c.fuente}}}
		trazo = dibujarCapa(texto, c.capa, p.Ancho, p.Alto, c.letra)
	}
	if c.capa.velada() {
		if c.estado == 0 {
			c.estado = c.e.reservar()
			c.e.cuerpos[c.estado-1] = objetoSalida{valor: pdfDict{
				"Type": pdfName("ExtGState"),
				// ca = alfa de relleno, CA = de trazo. El texto se rellena.
				"ca": c.capa.Opacidad,
				"CA": c.capa.Opacidad,
			}}
		}
		recursos["ExtGState"] = pdfDict{estadoDeCapa: pdfRef{Num: c.estado}}
	}
	forma := pdfDict{
		"Type": pdfName("XObject"), "Subtype": pdfName("Form"),
		"BBox":      pdfArray{0.0, 0.0, p.Ancho, p.Alto},
		"Resources": recursos,
	}
	if c.marca == nil {
		m := c.e.nuevaMarcaDeCapa(c.capa, p, c.letra, texto)
		c.marca = &m
	}
	c.marca.poner(forma, numero)
	if c.grupo != nil {
		forma["OC"] = c.grupo
	}
	num := c.e.reservar()
	c.e.cuerpos[num-1] = objetoSalida{valor: forma, flujo: []byte(trazo), esFlujo: true}
	c.formas[clave] = num
	return num
}

// recursoLibre es un nombre que la página no usa todavía en su /XObject, /Font…: el pedido,
// o con un número detrás. Ponerle a lo nuevo un nombre fijo borra lo que otra pasada
// nuestra dejó con él.
func (e *PDFEnsamblador) recursoLibre(pp *paginaPendiente, clase, nombre pdfName) pdfName {
	usados := e.copiaDeSalida(e.copiaDeSalida(pp.dict["Resources"])[clase])
	libre := nombre
	for n := 2; usados[libre] != nil; n++ {
		libre = nombre + pdfName(strconv.Itoa(n))
	}
	return libre
}

// resolverMarcadores sustituye {pagina} y {total}.
func resolverMarcadores(capa CapaTexto, numero, total int) string {
	n := strconv.Itoa(numero)
	if capa.Digitos > 0 && len(n) < capa.Digitos {
		n = strings.Repeat("0", capa.Digitos-len(n)) + n
	}
	t := strings.ReplaceAll(capa.Texto, "{pagina}", n)
	return strings.ReplaceAll(t, "{total}", strconv.Itoa(total))
}

// faltan son los caracteres del texto que la letra no trae —el árabe, el
// chino—, sin repetir. Antes salían como «?», y nadie lo decía.
func (l *letraAnot) faltan(texto string) string {
	var b strings.Builder
	for _, r := range texto {
		if l.f.Glifo(r) == 0 && !strings.ContainsRune(b.String(), r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// conInterrogantes cambia por «?» lo que la letra no trae, donde no se puede
// rechazar el texto: el nombre de un certificado es el que es.
func (l *letraAnot) conInterrogantes(texto string) string {
	return strings.Map(func(r rune) rune {
		if l.f.Glifo(r) == 0 {
			return '?'
		}
		return r
	}, texto)
}

// tamanoDeCapa es el tamaño de la letra: el pedido, o el de cada posición, sin
// que el texto se salga a lo ancho. em es lo que mide el texto a un punto.
func tamanoDeCapa(capa CapaTexto, em, ancho, alto, margen float64) float64 {
	tam := capa.Tamano
	if capa.Posicion == CapaDiagonal {
		if tam <= 0 {
			// Una palabra corta no puede ser más alta que un cuarto de la hoja.
			tam = min(0.6*math.Hypot(ancho, alto)/em, min(ancho, alto)/4)
		}
		return tam
	}
	switch {
	case tam > 0:
	case capa.Posicion == CapaCentro:
		tam = 48
	default:
		tam = 10
	}
	// Por debajo de 4 puntos ya no se lee: mejor que se salga.
	return min(tam, max((ancho-2*margen)/em, 4))
}

// margenDeCapa es lo que se separa del borde una capa de esquina.
func margenDeCapa(capa CapaTexto, ancho, alto float64) float64 {
	if capa.Margen > 0 {
		return capa.Margen
	}
	return min(36, min(ancho, alto)/8)
}

// claseDeCapa es el /Subtype con que se marca como artefacto.
func claseDeCapa(capa CapaTexto) string {
	switch {
	case capa.fichero != nil || capa.Posicion == CapaDiagonal || capa.Posicion == CapaCentro:
		return "Watermark"
	case strings.HasPrefix(string(capa.Posicion), "superior-"):
		return "Header"
	}
	return "Footer"
}

// dibujarCapa genera el flujo de contenido con el texto ya colocado en una hoja
// de ancho × alto con el origen abajo a la izquierda.
func dibujarCapa(texto string, capa CapaTexto, ancho, alto float64, letra *letraAnot) string {
	margen := margenDeCapa(capa, ancho, alto)
	gris := min(max(capa.Gris, 0), 1)
	em := max(letra.ancho(texto, 1), 0.1)
	tam := tamanoDeCapa(capa, em, ancho, alto, margen)
	anchoTexto := em * tam

	var b strings.Builder
	if capa.velada() {
		b.WriteString("/" + estadoDeCapa + " gs\n")
	}
	b.WriteString(ftoa(gris) + " g\n")
	b.WriteString("BT\n/" + letraDeCapa + " " + ftoa(tam) + " Tf\n")

	if capa.Posicion == CapaDiagonal {
		// Diagonal: se rota alrededor del centro con la matriz de texto. El
		// ángulo sale de la proporción REAL de la página para que cruce de
		// esquina a esquina; un 45° fijo se queda corto en A4. Y baja un tercio
		// de la letra, la mitad de una mayúscula, para que quede centrada.
		ang := math.Atan2(alto, ancho)
		cos, sin := math.Cos(ang), math.Sin(ang)
		baja := 0.36 * tam
		cx := ancho/2 - anchoTexto/2*cos + baja*sin
		cy := alto/2 - anchoTexto/2*sin - baja*cos
		fmt.Fprintf(&b, "%s %s %s %s %s %s Tm\n",
			ftoa(cos), ftoa(sin), ftoa(-sin), ftoa(cos), ftoa(cx), ftoa(cy))
	} else {
		x, y := posicionDe(capa.Posicion, ancho, alto, anchoTexto, tam, margen)
		b.WriteString(ftoa(x) + " " + ftoa(y) + " Td\n")
	}

	b.WriteString(letra.tj(texto) + " Tj\nET\n")
	return b.String()
}

// posicionDe calcula el punto de inserción según la esquina elegida.
func posicionDe(pos PosicionCapa, ancho, alto, anchoTexto, tam, margen float64) (float64, float64) {
	izq, cen, der := margen, (ancho-anchoTexto)/2, ancho-margen-anchoTexto
	if der < izq {
		der = izq // texto más ancho que la página: al menos que empiece dentro
	}
	if cen < izq {
		cen = izq
	}
	// La línea base va por encima del borde inferior; arriba se descuenta el alto
	// del texto para que no lo corte el canto.
	abajo, arriba := margen, alto-margen-tam

	switch pos {
	case CapaSuperiorIzq:
		return izq, arriba
	case CapaSuperiorCen:
		return cen, arriba
	case CapaSuperiorDer:
		return der, arriba
	case CapaInferiorIzq:
		return izq, abajo
	case CapaInferiorCen:
		return cen, abajo
	case CapaInferiorDer:
		return der, abajo
	case CapaCentro:
		return cen, alto / 2
	default:
		return cen, abajo
	}
}

// --- Funciones de producto ---------------------------------------------------

// MarcaDeAguaPDF cruza cada página con un texto velado en diagonal.
func MarcaDeAguaPDF(doc *PDFDoc, texto string) ([]byte, error) {
	capa := capaMarcaDeAgua
	capa.Texto = texto
	return SuperponerTextoPDF(doc, capa)
}

var capaMarcaDeAgua = CapaTexto{
	Posicion: CapaDiagonal,
	Opacidad: 0.18, // se lee sin estorbar al documento de debajo
	Gris:     0.45,
}

// FondoPDF estampa un texto DETRÁS del contenido.
//
// No es una marca de agua con otro nombre: el fondo queda debajo, así que no
// tapa el texto ni las tablas del documento y puede ir mucho más marcado —un
// «BORRADOR» en gris claro se lee sin que estorbe a la lectura—. La marca de
// agua va encima y por eso tiene que ser tenue.
func FondoPDF(doc *PDFDoc, texto string) ([]byte, error) {
	capa := capaFondo
	capa.Texto = texto
	return SuperponerTextoPDF(doc, capa)
}

var capaFondo = CapaTexto{
	Posicion: CapaDiagonal,
	Debajo:   true,
	// Más opaco que la marca de agua justo porque va detrás: lo que tape es
	// el papel, no lo que hay escrito.
	Opacidad: 0.5,
	Gris:     0.75,
}

// NumerarPaginasPDF escribe «3 / 10» —o el formato que se pida— al pie.
func NumerarPaginasPDF(doc *PDFDoc, formato string, pos PosicionCapa) ([]byte, error) {
	if strings.TrimSpace(formato) == "" {
		formato = "{pagina} / {total}"
	}
	if pos == "" {
		pos = CapaInferiorCen
	}
	return SuperponerTextoPDF(doc, CapaTexto{Texto: formato, Posicion: pos, Tamano: 9})
}

// NumeracionBatesPDF estampa un correlativo con prefijo y ceros a la izquierda,
// como exige la presentación de documentos en un procedimiento legal. Cada
// página lleva un identificador único e irrepetible del expediente.
func NumeracionBatesPDF(doc *PDFDoc, prefijo string, desde, digitos int) ([]byte, error) {
	if digitos <= 0 {
		digitos = 6
	}
	if desde <= 0 {
		desde = 1
	}
	return SuperponerTextoPDF(doc, CapaTexto{
		Texto:    prefijo + "{pagina}",
		Digitos:  digitos,
		Desde:    desde,
		Posicion: CapaInferiorDer,
		Tamano:   9,
	})
}

// EncabezadoPiePDF pone un texto fijo arriba o abajo. Admite los marcadores de
// página, así que también sirve para «Confidencial — pág. {pagina}».
func EncabezadoPiePDF(doc *PDFDoc, texto string, pos PosicionCapa) ([]byte, error) {
	if pos == "" {
		pos = CapaSuperiorCen
	}
	return SuperponerTextoPDF(doc, CapaTexto{Texto: texto, Posicion: pos, Tamano: 10})
}
