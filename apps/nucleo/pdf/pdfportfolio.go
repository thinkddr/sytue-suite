// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Portfolios PDF (§7.11.6, `/Root /Collection`).
//
// Un Portfolio es un PDF cuyo contenido son los ficheros que lleva dentro: un
// expediente con sus documentos, un paquete de facturas. Su página es una
// portada («este documento es una cartera PDF, ábralo con…») y lo que importa
// va en los adjuntos, junto con lo que su autor dice de cómo enseñarlos:
//
//   - el esquema (/Schema): las columnas de la lista. Unas son del documento
//     (texto, fecha o número, guardados en el /CI de cada fichero) y otras del
//     fichero (nombre, descripción, tamaño, fechas);
//   - el orden (/Sort), por una o varias de esas columnas;
//   - las carpetas (/Folders, de PDF 2.0): un árbol, y cada fichero dice la
//     suya con un prefijo «<ID>» en su nombre del árbol /EmbeddedFiles;
//   - el documento inicial (/D), el que se abre al empezar.
//
// Sin leerlo se veían la portada y los adjuntos en el orden del árbol de
// nombres, sin carpetas ni columnas: los documentos estaban, pero no como su
// autor los había organizado.

// Portfolio es lo que el documento dice de cómo enseñar sus adjuntos.
type Portfolio struct {
	// Vista es como pide su autor enseñarlo: «detalles» (una tabla), «iconos» u
	// «oculta» (se abre el documento inicial y la lista no se ve). El navegador a
	// medida (/View /C) era Flash y se enseña como «detalles».
	Vista string `json:"vista"`
	// Inicial e InicialCual son el Nombre y el Cual del adjunto que se abre al
	// empezar; vacío si no dice.
	Inicial     string `json:"inicial,omitempty"`
	InicialCual int    `json:"inicial_cual,omitempty"`
	// Columnas son las visibles del esquema, en su orden.
	Columnas []ColumnaDePortfolio `json:"columnas,omitempty"`
	// Carpetas son todas las rutas: la raíz («») la primera y las demás en el
	// orden del árbol, también las vacías, que también se enseñan.
	Carpetas []string `json:"carpetas"`
}

// ColumnaDePortfolio es un campo del esquema.
type ColumnaDePortfolio struct {
	Clave  string `json:"clave"`
	Nombre string `json:"nombre"`
	// Tipo dice qué es y cómo va su valor en Adjunto.Valores. «texto», «fecha» y
	// «numero» son del documento; «nombre», «descripcion», «modificado»,
	// «creado», «tamano» y «comprimido» salen del fichero. Las fechas van como
	// «2025-03-01T12:00:00», la hora que dice el documento y sin zona, y los
	// números con punto decimal: cada pantalla los escribe en su idioma.
	Tipo string `json:"tipo"`
}

// tiposDeCampo traduce el /Subtype de un campo del esquema (§7.11.6, tabla 157).
var tiposDeCampo = map[pdfName]string{
	"S": "texto", "D": "fecha", "N": "numero",
	"F": "nombre", "Desc": "descripcion", "ModDate": "modificado", "CreationDate": "creado",
	"Size": "tamano", "CompressedSize": "comprimido",
}

const (
	// maxCarpetas acota el árbol: las hermanas van en una lista enlazada por
	// /Next, y una que vuelva sobre sí misma no acabaría nunca.
	maxCarpetas = 500
	// maxProfundidadCarpetas es lo mismo por /Child.
	maxProfundidadCarpetas = 32
)

// PortfolioDelDocumento dice cómo enseñar los adjuntos de un Portfolio; nil si
// el documento no lo es.
func (d *PDFDoc) PortfolioDelDocumento() *Portfolio {
	col := d.coleccion()
	if col == nil {
		return nil
	}
	p := &Portfolio{Vista: col.vista, Carpetas: col.rutas}
	for _, c := range col.campos {
		if c.visible {
			p.Columnas = append(p.Columnas, ColumnaDePortfolio{Clave: c.clave, Nombre: c.nombre, Tipo: c.tipo})
		}
	}
	if col.inicial != "" {
		d.recorrerAdjuntos(func(e filespec, a Adjunto, _ *pdfStream) bool {
			// Solo los del árbol de nombres llevan clave: los de una anotación no.
			if e.clave != col.inicial {
				return true
			}
			p.Inicial, p.InicialCual = a.Nombre, a.Cual
			return false
		})
	}
	return p
}

// coleccion es el /Collection ya leído.
type coleccion struct {
	vista string
	// inicial es la clave del documento inicial en /EmbeddedFiles.
	inicial  string
	campos   []campoDeColeccion // en el orden de sus /O
	orden    []criterioDeOrden
	carpetas map[int64]string // /ID → ruta
	rutas    []string
	// vistas cuenta las carpetas recorridas, repetidas incluidas: es lo que para
	// un árbol que vuelve sobre sí mismo.
	vistas int
}

type campoDeColeccion struct {
	clave, nombre, tipo string
	orden               int64
	visible             bool
}

type criterioDeOrden struct {
	clave       string
	ascendiente bool
}

// coleccion lee el /Collection del catálogo; nil si no lo hay.
func (d *PDFDoc) coleccion() *coleccion {
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	cd, _ := d.resolver(raiz["Collection"]).(pdfDict)
	if cd == nil {
		return nil
	}
	c := &coleccion{vista: "detalles", carpetas: map[int64]string{}, rutas: []string{""}}
	switch v, _ := d.resolver(cd["View"]).(pdfName); v {
	case "T":
		c.vista = "iconos"
	case "H":
		c.vista = "oculta"
	}
	c.inicial = textoDelTitulo(d.resolver(cd["D"]))
	c.leerEsquema(d, cd)
	c.leerOrden(d, cd)
	if raizCarpetas, ok := d.resolver(cd["Folders"]).(pdfDict); ok {
		if id, ok := comoEntero(d.resolver(raizCarpetas["ID"])); ok {
			c.carpetas[id] = ""
		}
		c.leerCarpetas(d, raizCarpetas, "", 0)
	}
	return c
}

func (c *coleccion) leerEsquema(d *PDFDoc, cd pdfDict) {
	esquema, _ := d.resolver(cd["Schema"]).(pdfDict)
	for k, v := range esquema {
		f, ok := d.resolver(v).(pdfDict)
		if !ok {
			continue // /Type /CollectionSchema
		}
		sub, _ := d.resolver(f["Subtype"]).(pdfName)
		tipo, ok := tiposDeCampo[sub]
		if !ok {
			continue
		}
		campo := campoDeColeccion{clave: string(k), nombre: textoDelTitulo(d.resolver(f["N"])), tipo: tipo, visible: true}
		if campo.nombre == "" {
			campo.nombre = campo.clave
		}
		// Sin /O va detrás de los que lo dicen.
		campo.orden = 1 << 31
		if o, ok := comoEntero(d.resolver(f["O"])); ok {
			campo.orden = o
		}
		if v, ok := d.resolver(f["V"]).(bool); ok {
			campo.visible = v
		}
		c.campos = append(c.campos, campo)
	}
	// Un diccionario no tiene orden: a igual /O, por la clave, para que la misma
	// lista salga siempre igual.
	slices.SortFunc(c.campos, func(a, b campoDeColeccion) int {
		return cmp.Or(cmp.Compare(a.orden, b.orden), cmp.Compare(a.clave, b.clave))
	})
}

// leerOrden lee /Sort: /S es una clave o varias, y /A dice si cada una va de
// menor a mayor (un booleano solo vale para todas).
func (c *coleccion) leerOrden(d *PDFDoc, cd pdfDict) {
	o, _ := d.resolver(cd["Sort"]).(pdfDict)
	var claves []pdfName
	switch s := d.resolver(o["S"]).(type) {
	case pdfName:
		claves = []pdfName{s}
	case pdfArray:
		for _, e := range s {
			if n, ok := d.resolver(e).(pdfName); ok {
				claves = append(claves, n)
			}
		}
	}
	a := d.resolver(o["A"])
	for i, k := range claves {
		cr := criterioDeOrden{clave: string(k), ascendiente: true}
		switch a := a.(type) {
		case bool:
			cr.ascendiente = a
		case pdfArray:
			if i < len(a) {
				if b, ok := d.resolver(a[i]).(bool); ok {
					cr.ascendiente = b
				}
			}
		}
		// Una clave que no está en el esquema no tiene valor en ningún fichero: no
		// cambia el orden.
		c.orden = append(c.orden, cr)
	}
}

// leerCarpetas recorre las hijas de una carpeta: la primera es su /Child, y
// cada una apunta a la siguiente con /Next.
func (c *coleccion) leerCarpetas(d *PDFDoc, padre pdfDict, ruta string, prof int) {
	if prof >= maxProfundidadCarpetas {
		return
	}
	for o := padre["Child"]; o != nil && c.vistas < maxCarpetas; {
		h, ok := d.resolver(o).(pdfDict)
		if !ok {
			return
		}
		c.vistas++
		id, conID := comoEntero(d.resolver(h["ID"]))
		nombre := nombreDeCarpeta(textoDelTitulo(d.resolver(h["Name"])))
		if nombre == "" {
			nombre = strconv.FormatInt(id, 10)
		}
		r := nombre
		if ruta != "" {
			r = ruta + "/" + nombre
		}
		if !slices.Contains(c.rutas, r) {
			c.rutas = append(c.rutas, r)
		}
		if _, ya := c.carpetas[id]; conID && !ya {
			c.carpetas[id] = r
		}
		c.leerCarpetas(d, h, r, prof+1)
		o = h["Next"]
	}
}

// nombreDeCarpeta deja el nombre en algo que se pueda enseñar y que no parta la
// ruta: la barra separa carpetas.
func nombreDeCarpeta(n string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		switch {
		case r < 0x20 || r == 0x7f:
			return -1
		case r == '/' || r == '\\':
			return '_'
		}
		return r
	}, n))
}

// carpetaDe es la ruta de la carpeta de un fichero, por su clave en
// /EmbeddedFiles: «<3>informe.pdf» va en la carpeta de /ID 3. Sin prefijo, o con
// uno que no es de ninguna carpeta, va en la raíz.
func (c *coleccion) carpetaDe(clave string) string {
	fin := strings.IndexByte(clave, '>')
	if !strings.HasPrefix(clave, "<") || fin < 0 {
		return ""
	}
	id, err := strconv.ParseInt(clave[1:fin], 10, 64)
	if err != nil {
		return ""
	}
	return c.carpetas[id]
}

// valorDeCampo es lo que dice una columna de un fichero.
type valorDeCampo struct {
	texto string // lo que va en Adjunto.Valores
	// orden es el texto por el que se ordena: el de un /CI sin su prefijo /P.
	orden string
	// num es el número, o la fecha en segundos, si lo es.
	num   float64
	esNum bool
}

func valorDeTexto(s string) (valorDeCampo, bool) {
	return valorDeCampo{texto: s, orden: s}, s != ""
}

func valorDeNumero(n float64) valorDeCampo {
	s := strconv.FormatFloat(n, 'f', -1, 64)
	return valorDeCampo{texto: s, orden: s, num: n, esNum: true}
}

// valorDeFecha escribe la fecha y la hora como las escribió el documento, sin
// zona: una fecha sin hora es la medianoche de ese día, y con su zona una
// pantalla al oeste de Greenwich la enseñaría como el día anterior. Para
// ordenar cuenta el instante.
func valorDeFecha(t time.Time) valorDeCampo {
	s := t.Format("2006-01-02T15:04:05")
	return valorDeCampo{texto: s, orden: s, num: float64(t.Unix()), esNum: true}
}

// valoresDe son las columnas de un fichero, por su clave.
func (c *coleccion) valoresDe(d *PDFDoc, spec pdfDict, a Adjunto) map[string]valorDeCampo {
	ci, _ := d.resolver(spec["CI"]).(pdfDict)
	var st *pdfStream
	var params pdfDict
	if ef, _ := d.resolver(spec["EF"]).(pdfDict); ef != nil {
		if st, _ = d.flujoDelAdjunto(ef); st != nil {
			params, _ = d.resolver(st.Dict["Params"]).(pdfDict)
		}
	}
	fecha := func(o pdfObj) (valorDeCampo, bool) {
		s, ok := d.resolver(o).(pdfString)
		if !ok {
			return valorDeCampo{}, false
		}
		t, ok := leerFechaPDF(decodificarTextoPDF(s))
		return valorDeFecha(t), ok
	}
	out := map[string]valorDeCampo{}
	for _, campo := range c.campos {
		var v valorDeCampo
		ok := false
		switch campo.tipo {
		case "texto", "fecha", "numero":
			v, ok = valorPropio(d, ci[pdfName(campo.clave)], campo.tipo == "fecha")
		case "nombre":
			v, ok = valorDeTexto(a.Nombre)
		case "descripcion":
			v, ok = valorDeTexto(a.Descripcion)
		case "tamano":
			v, ok = valorDeNumero(float64(a.TamanoBytes)), a.TamanoBytes > 0
		case "comprimido":
			if st != nil {
				v, ok = valorDeNumero(float64(len(st.Raw))), true
			}
		case "modificado":
			v, ok = fecha(params["ModDate"])
		case "creado":
			v, ok = fecha(params["CreationDate"])
		}
		if ok {
			out[campo.clave] = v
		}
	}
	return out
}

// valorPropio es el valor de una columna del documento en el /CI de un fichero:
// un texto, una fecha (que es un texto «D:…») o un número, o un
// /CollectionSubitem con el dato en /D y un prefijo /P que se enseña delante y
// no cuenta para ordenar. Si no es del tipo de la columna se queda como texto,
// que es lo que el autor escribió.
func valorPropio(d *PDFDoc, o pdfObj, esFecha bool) (valorDeCampo, bool) {
	prefijo := ""
	if sub, ok := d.resolver(o).(pdfDict); ok {
		prefijo = textoDelTitulo(d.resolver(sub["P"]))
		o = sub["D"]
	}
	var v valorDeCampo
	switch x := d.resolver(o).(type) {
	case int64:
		v = valorDeNumero(float64(x))
	case float64:
		v = valorDeNumero(x)
	case pdfString:
		s := decodificarTextoPDF(x)
		if t, ok := leerFechaPDF(s); esFecha && ok {
			v = valorDeFecha(t)
			break
		}
		if s == "" {
			return valorDeCampo{}, false
		}
		v = valorDeCampo{texto: prefijo + s, orden: s}
	default:
		return valorDeCampo{}, false
	}
	return v, true
}

func textosDeValores(v map[string]valorDeCampo) map[string]string {
	if len(v) == 0 {
		return nil
	}
	out := make(map[string]string, len(v))
	for k, x := range v {
		out[k] = x.texto
	}
	return out
}

// ordenar pone los ficheros en el orden de /Sort. Lo que no tiene valor en una
// columna va detrás, ordene de menor a mayor o al revés, y a igualdad se queda
// el orden del documento.
func (c *coleccion) ordenar(adj []Adjunto, valores []map[string]valorDeCampo) {
	if len(c.orden) == 0 {
		return
	}
	idx := make([]int, len(adj))
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(i, j int) int {
		for _, cr := range c.orden {
			a, hayA := valores[i][cr.clave]
			b, hayB := valores[j][cr.clave]
			switch {
			case hayA != hayB:
				if hayA {
					return -1
				}
				return 1
			case !hayA:
				continue
			}
			r := a.comparar(b)
			if !cr.ascendiente {
				r = -r
			}
			if r != 0 {
				return r
			}
		}
		return 0
	})
	ordenados := make([]Adjunto, len(adj))
	for k, i := range idx {
		ordenados[k] = adj[i]
	}
	copy(adj, ordenados)
}

// comparar ordena números y fechas por su valor y lo demás como texto, sin
// distinguir mayúsculas: «b» no va detrás de «Z». En una columna de números, lo
// que el autor escribió como texto va detrás de los números.
func (v valorDeCampo) comparar(w valorDeCampo) int {
	if v.esNum || w.esNum {
		if v.esNum != w.esNum {
			if v.esNum {
				return -1
			}
			return 1
		}
		return cmp.Compare(v.num, w.num)
	}
	return cmp.Or(cmp.Compare(strings.ToLower(v.orden), strings.ToLower(w.orden)), cmp.Compare(v.orden, w.orden))
}

// leerFechaPDF lee una fecha de PDF (§7.9.4): «D:AAAAMMDDHHmmSSOHH'mm», donde
// todo lo que sigue al año es opcional, O es «+», «-» o «Z», y los apóstrofos
// unos los ponen y otros no. Sin zona se toma como UTC.
func leerFechaPDF(s string) (time.Time, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "D:")
	pos := 0
	// leer toma `n` cifras, o `def` si ahí ya no hay cifras.
	leer := func(n, def, minimo, maximo int) (int, bool) {
		if pos >= len(s) || s[pos] < '0' || s[pos] > '9' {
			return def, true
		}
		if pos+n > len(s) {
			return 0, false
		}
		v, err := strconv.Atoi(s[pos : pos+n])
		pos += n
		return v, err == nil && v >= minimo && v <= maximo
	}
	var partes [6]int
	for i, l := range [][4]int{{4, 0, 0, 9999}, {2, 1, 1, 12}, {2, 1, 1, 31}, {2, 0, 0, 23}, {2, 0, 0, 59}, {2, 0, 0, 59}} {
		v, ok := leer(l[0], l[1], l[2], l[3])
		if !ok || (i == 0 && pos != 4) {
			return time.Time{}, false
		}
		partes[i] = v
	}
	zona := time.UTC
	if pos < len(s) && (s[pos] == '+' || s[pos] == '-') {
		signo := 1
		if s[pos] == '-' {
			signo = -1
		}
		pos++
		hh, ok1 := leer(2, 0, 0, 23)
		if pos < len(s) && s[pos] == '\'' {
			pos++
		}
		mm, ok2 := leer(2, 0, 0, 59)
		if !ok1 || !ok2 {
			return time.Time{}, false
		}
		zona = time.FixedZone("", signo*(hh*3600+mm*60))
	}
	t := time.Date(partes[0], time.Month(partes[1]), partes[2], partes[3], partes[4], partes[5], 0, zona)
	// El 31 de febrero no existe: time.Date lo pasaría a marzo.
	return t, t.Day() == partes[2]
}
