// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Crear una cartera (Portfolio) con varios ficheros: «Crear → Portfolio PDF» de
// Foxit y Acrobat.
//
// Lo que sale es lo que pdfportfolio.go lee, y lo que leen Acrobat, Foxit y los
// visores que no saben de carteras:
//
//   - una portada, la única página, con el título, el aviso de que es una cartera
//     y la lista de lo que lleva: en un visor sin carteras es lo que se ve, y ahí
//     sirve de índice;
//   - los ficheros tal cual, en /EmbeddedFiles, con /PageMode /UseAttachments
//     para que esos visores abran el panel de adjuntos;
//   - el /Collection con las columnas de siempre (nombre, descripción,
//     modificado y tamaño), ordenado por nombre, y el documento inicial si se
//     pide;
//   - las carpetas, si alguno va en una: /Folders, que en un PDF 1.7 se declara
//     con la extensión de Adobe de nivel 3 (es de PDF 2.0).
//
// Los ficheros no se convierten ni se tocan: una cartera guarda el original, y
// un PDF firmado sigue firmado dentro de ella.

// FicheroDeCartera es un fichero que entra en una cartera nueva.
type FicheroDeCartera struct {
	Nombre string
	// Carpeta es la ruta de la carpeta donde va, con «/» entre carpetas; «» es la
	// raíz.
	Carpeta     string
	Descripcion string
	Datos       []byte
}

// OpcionesCartera son los textos de la cartera, en el idioma de quien la crea:
// el motor no traduce. Los que falten van en inglés.
type OpcionesCartera struct {
	// Titulo y Aviso son lo que dice la portada.
	Titulo, Aviso string
	// Columnas son los nombres de las columnas en este orden: nombre,
	// descripción, modificado y tamaño.
	Columnas []string
	// Inicial es el fichero que se abre al empezar, contado desde 1; 0, ninguno.
	Inicial int
}

var (
	tituloDeCartera = "PDF Portfolio"
	avisoDeCartera  = "This document is a PDF portfolio: the files it holds are attached to it. " +
		"Open it in a reader that supports portfolios to browse them, or open the attachments panel."
	// columnasDeCartera son las del esquema: su clave, su tipo (§7.11.6, tabla
	// 157) y su nombre si no se da otro.
	columnasDeCartera = [...]struct{ clave, subtipo, nombre string }{
		{"FileName", "F", "Name"},
		{"Description", "Desc", "Description"},
		{"ModDate", "ModDate", "Modified"},
		{"Size", "Size", "Size"},
	}
)

// CrearCarteraPDF arma una cartera con los ficheros, en el orden en que llegan.
func CrearCarteraPDF(ficheros []FicheroDeCartera, opts OpcionesCartera) ([]byte, error) {
	if len(ficheros) == 0 {
		return nil, inputError("Add at least one file to the portfolio.")
	}
	if len(ficheros) > maxAdjuntos {
		return nil, inputError(fmt.Sprintf("A portfolio holds at most %d files.", maxAdjuntos))
	}
	if opts.Inicial < 0 || opts.Inicial > len(ficheros) {
		return nil, inputError("The initial document is not one of the files.")
	}
	// Los nombres se sanean en una copia: lo que llega es de quien llama.
	ficheros = slices.Clone(ficheros)
	raiz := &carpetaNueva{}
	enCarpeta := make([]*carpetaNueva, len(ficheros))
	total := 0
	for i := range ficheros {
		f := &ficheros[i]
		f.Nombre = nombreDeAdjuntoSeguro(f.Nombre)
		if f.Nombre == "" {
			return nil, inputError("Every file in the portfolio needs a name.")
		}
		if total += len(f.Datos); len(f.Datos) > MaxAttachmentBytes || total > MaxPDFBytes {
			return nil, &OperationFailure{Status: 413, Code: "payload_too_large", Message: "The files are too large for one portfolio."}
		}
		c, err := raiz.ruta(f.Carpeta)
		if err != nil {
			return nil, err
		}
		enCarpeta[i] = c
	}

	e := NuevoEnsambladorPDF()
	if err := portadaDeCartera(e, ficheros, enCarpeta, opts); err != nil {
		return nil, err
	}
	hojas := make([]hojaDeNombres, 0, len(ficheros))
	col := pdfDict{
		"Type":   pdfName("Collection"),
		"Schema": esquemaDeCartera(opts.Columnas),
		"View":   pdfName("D"),
		"Sort":   pdfDict{"Type": pdfName("CollectionSort"), "S": pdfName(columnasDeCartera[0].clave), "A": true},
	}
	for i, f := range ficheros {
		ficha := escribirAdjunto(e, f.Nombre, f.Datos, f.Descripcion)
		// La carpeta de un fichero es el prefijo «<ID>» de su clave (§7.11.6.2).
		clave := f.Nombre
		if c := enCarpeta[i]; c != raiz {
			clave = fmt.Sprintf("<%d>%s", c.id, f.Nombre)
		}
		clave = claveLibre(hojas, clave)
		hojas = append(hojas, hojaDeNombres{clave: clave, cruda: cadenaDeNombre(clave), valor: ficha})
		if i+1 == opts.Inicial {
			col["D"] = cadenaDeNombre(clave)
		}
	}
	e.extrasCatalogo = pdfDict{
		"Names":      pdfDict{"EmbeddedFiles": arbolPlano(e, hojas)},
		"Collection": col,
		"PageMode":   pdfName("UseAttachments"),
	}
	if len(raiz.hijas) > 0 {
		raiz.nombre = tituloDe(opts)
		col["Folders"] = raiz.escribir(e, pdfRef{})
		e.extrasCatalogo["Extensions"] = pdfDict{"ADBE": pdfDict{"BaseVersion": pdfName("1.7"), "ExtensionLevel": int64(3)}}
	}
	return e.Bytes()
}

// CarteraDesdeCampos es CrearCarteraPDF con las opciones como llegan de un
// formulario, que es como la piden el servicio y la API local (op=cartera):
//
//	carpetas  JSON: la carpeta de cada fichero, en su orden («A/B»; «» la raíz)
//	columnas  JSON: los nombres de las columnas (nombre, descripción, modificado, tamaño)
//	inicial   el que se abre al empezar, contado desde 1; vacío o 0, ninguno
//	titulo, aviso  lo que dice la portada
func CarteraDesdeCampos(ficheros []FicheroDeCartera, campos map[string]string) ([]byte, error) {
	var carpetas, columnas []string
	if s := strings.TrimSpace(campos["carpetas"]); s != "" {
		if err := json.Unmarshal([]byte(s), &carpetas); err != nil || len(carpetas) > len(ficheros) {
			return nil, inputError(`"carpetas" must be a JSON list with the folder of each file.`)
		}
	}
	if s := strings.TrimSpace(campos["columnas"]); s != "" {
		if err := json.Unmarshal([]byte(s), &columnas); err != nil {
			return nil, inputError(`"columnas" must be a JSON list of column names.`)
		}
	}
	opts := OpcionesCartera{Titulo: campos["titulo"], Aviso: campos["aviso"], Columnas: columnas}
	if s := strings.TrimSpace(campos["inicial"]); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil, inputError(fmt.Sprintf("%q is not valid: a number from 0 up is expected.", s))
		}
		opts.Inicial = n
	}
	ficheros = slices.Clone(ficheros)
	for i, c := range carpetas {
		ficheros[i].Carpeta = c
	}
	return CrearCarteraPDF(ficheros, opts)
}

func tituloDe(opts OpcionesCartera) string {
	if t := strings.TrimSpace(opts.Titulo); t != "" {
		return recortarMetadato(t)
	}
	return tituloDeCartera
}

// esquemaDeCartera es el /Schema: las columnas, con el nombre que se les da.
func esquemaDeCartera(nombres []string) pdfDict {
	esquema := pdfDict{"Type": pdfName("CollectionSchema")}
	for i, c := range columnasDeCartera {
		nombre := c.nombre
		if i < len(nombres) && strings.TrimSpace(nombres[i]) != "" {
			nombre = recortarMetadato(strings.TrimSpace(nombres[i]))
		}
		esquema[pdfName(c.clave)] = pdfDict{
			"Type": pdfName("CollectionField"), "Subtype": pdfName(c.subtipo),
			"N": cadenaUTF16(nombre), "O": int64(i),
		}
	}
	return esquema
}

// carpetaNueva es una carpeta del árbol que se escribe. La raíz es la de /ID 0.
type carpetaNueva struct {
	id     int64
	nombre string
	// camino es su ruta con la barra final, «A/B/», para la lista de la portada.
	camino string
	hijas  []*carpetaNueva
	// cuenta lleva el número de carpetas del árbol entero; solo en la raíz.
	cuenta *int64
}

// ruta es la carpeta de una ruta «A/B», creada si no estaba. Los nombres se
// sanean como al leer, y un tramo vacío no es una carpeta: «A//B» es «A/B».
func (r *carpetaNueva) ruta(ruta string) (*carpetaNueva, error) {
	if r.cuenta == nil {
		r.cuenta = new(int64)
	}
	c := r
	prof := 0
	for parte := range strings.SplitSeq(strings.ReplaceAll(ruta, `\`, "/"), "/") {
		nombre := nombreDeCarpeta(parte)
		if nombre == "" {
			continue
		}
		if len(nombre) > 200 {
			nombre = strings.ToValidUTF8(nombre[:200], "")
		}
		prof++
		if prof > maxProfundidadCarpetas {
			return nil, inputError(fmt.Sprintf("Folders in a portfolio go at most %d levels deep.", maxProfundidadCarpetas))
		}
		c = c.hija(nombre, r.cuenta)
		if *r.cuenta > maxCarpetas {
			return nil, inputError(fmt.Sprintf("A portfolio holds at most %d folders.", maxCarpetas))
		}
	}
	return c, nil
}

func (c *carpetaNueva) hija(nombre string, cuenta *int64) *carpetaNueva {
	for _, h := range c.hijas {
		if h.nombre == nombre {
			return h
		}
	}
	*cuenta++
	h := &carpetaNueva{id: *cuenta, nombre: nombre, camino: c.camino + nombre + "/"}
	c.hijas = append(c.hijas, h)
	return h
}

// escribir pone la carpeta y sus hijas en el documento y devuelve la suya. Las
// hermanas van enlazadas por /Next y cada una apunta a su madre con /Parent: por
// eso todas son objetos indirectos.
func (c *carpetaNueva) escribir(e *PDFEnsamblador, madre pdfRef) pdfRef {
	ref := pdfRef{Num: e.reservar()}
	d := pdfDict{"Type": pdfName("Folder"), "ID": c.id, "Name": cadenaUTF16(c.nombre)}
	if madre.Num > 0 {
		d["Parent"] = madre
	}
	refs := make([]pdfRef, len(c.hijas))
	for i, h := range c.hijas {
		refs[i] = h.escribir(e, ref)
	}
	if len(refs) > 0 {
		d["Child"] = refs[0]
	}
	for i := range len(refs) - 1 {
		if h, ok := e.cuerpos[refs[i].Num-1].valor.(pdfDict); ok {
			h["Next"] = refs[i+1]
		}
	}
	e.cuerpos[ref.Num-1] = objetoSalida{valor: d}
	return ref
}

// La portada es un A4 con márgenes de 2 cm.
const (
	anchoPortada, altoPortada = 595.28, 841.89
	margenPortada             = 56.0
)

// portadaDeCartera dibuja la única página: el título, el aviso y la lista de
// ficheros con su carpeta delante. Lo que no cabe en la página se corta con «…».
func portadaDeCartera(e *PDFEnsamblador, ficheros []FicheroDeCartera, enCarpeta []*carpetaNueva, opts OpcionesCartera) error {
	l := nuevaLetraAnot()
	titulo, aviso := tituloDe(opts), strings.TrimSpace(opts.Aviso)
	if aviso == "" {
		aviso = avisoDeCartera
	}
	// La Liberation cubre los idiomas de la UE; un texto en otra escritura
	// saldría en cajas vacías, y la portada se queda en inglés.
	if !l.cubre(titulo) || !l.cubre(aviso) {
		titulo, aviso = tituloDeCartera, avisoDeCartera
	}
	util := anchoPortada - 2*margenPortada
	var b strings.Builder
	y := altoPortada - margenPortada
	escribir := func(texto string, tam, gris, salto float64) {
		y -= salto
		fmt.Fprintf(&b, "BT /F1 %s Tf %s g 1 0 0 1 %s %s Tm %s Tj ET\n",
			numPDF(tam), numPDF(gris), numPDF(margenPortada), numPDF(y), l.tj(texto))
	}
	parrafo := func(texto string, tam, gris float64, tope int) {
		lineas := partirMidiendo(texto, util, tope, func(s string) float64 { return l.ancho(s, tam) })
		if len(lineas) > tope {
			lineas = append(lineas[:tope-1], l.recortar(lineas[tope-1]+"…", tam, util))
		}
		for _, s := range lineas {
			escribir(s, tam, gris, tam*1.3)
		}
	}
	parrafo(titulo, 20, 0.1, 3)
	y -= 6
	parrafo(aviso, 10.5, 0.35, 8)
	y -= 14
	fmt.Fprintf(&b, "0.8 G 0.5 w %s %s m %s %s l S\n",
		numPDF(margenPortada), numPDF(y), numPDF(anchoPortada-margenPortada), numPDF(y))
	y -= 6

	const tam, salto = 10.0, 14.0
	caben := int((y - margenPortada) / salto)
	for i, f := range ficheros {
		if i == caben-1 && len(ficheros) > caben {
			escribir("…", tam, 0.35, salto)
			break
		}
		escribir(l.recortar(l.cubierto(enCarpeta[i].camino+f.Nombre), tam, util), tam, 0.1, salto)
	}

	if l.sub.Vacio() {
		return fmt.Errorf("pdf: la portada de la cartera no tiene texto")
	}
	fuente, err := l.sub.Escribir(escritorDeFuente{e})
	if err != nil {
		return err
	}
	contenido := pdfRef{Num: e.reservar()}
	e.cuerpos[contenido.Num-1] = objetoSalida{valor: pdfDict{"Filter": pdfName("FlateDecode")}, flujo: comprimirFlate([]byte(b.String())), esFlujo: true}
	pagina := e.reservar()
	e.paginas = append(e.paginas, pagina)
	e.cuerpos[pagina-1] = objetoSalida{valor: pdfDict{
		"Type":      pdfName("Page"),
		"MediaBox":  pdfArray{0.0, 0.0, anchoPortada, altoPortada},
		"Contents":  contenido,
		"Resources": pdfDict{"Font": pdfDict{"F1": pdfRef{Num: fuente}}},
	}}
	return nil
}

// cubre dice si la letra trae todos los caracteres del texto.
func (l *letraAnot) cubre(s string) bool {
	for _, r := range s {
		if !unicode.IsSpace(r) && l.f.Glifo(r) == 0 {
			return false
		}
	}
	return true
}

// cubierto cambia por «?» lo que la letra no trae: el glifo 0 es .notdef y no se
// pinta (PDF/UA lo prohíbe).
func (l *letraAnot) cubierto(s string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsSpace(r) && l.f.Glifo(r) == 0 {
			return '?'
		}
		return r
	}, s)
}

// recortar deja el texto en `ancho`, con «…» al final si no cabía.
func (l *letraAnot) recortar(s string, tam, ancho float64) string {
	if l.ancho(s, tam) <= ancho {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && l.ancho(string(r)+"…", tam) > ancho {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}
