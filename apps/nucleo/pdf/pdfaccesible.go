// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// Lo que un lector de pantalla va a encontrar en un documento, y lo que le falta: las
// comprobaciones de «Accesibilidad» de Acrobat y Foxit que se pueden hacer sin una persona
// delante. Si un texto alternativo dice de verdad lo que hay en la imagen, o si los colores
// se distinguen, no lo sabe el programa, y la pantalla lo tiene que decir.

// ElementoAccesible es un elemento del árbol de etiquetas.
type ElementoAccesible struct {
	// ID es su camino en el árbol: «0.2.1» es el segundo hijo del tercero del primero.
	ID string `json:"id"`
	// Tipo es el estándar: «P», «H1», «Figure»…
	Tipo string `json:"tipo"`
	Prof int    `json:"prof"`
	// Pagina es la primera en la que está, o -1 si no está en ninguna; Caja, lo que ocupa en
	// ella.
	Pagina int        `json:"pagina"`
	Caja   [4]float64 `json:"caja"`
	// Texto es lo que dice, sin lo de los elementos que lleva dentro, y recortado.
	Texto string `json:"texto,omitempty"`
	// Alt es lo que se dice en vez de enseñarlo.
	Alt    string `json:"alt,omitempty"`
	Idioma string `json:"idioma,omitempty"`
	// Fijo: no se le puede cambiar el tipo, porque es parte de una tabla, de una lista o de un
	// formulario.
	Fijo bool `json:"fijo,omitempty"`
	// Interactivo: lleva un enlace o un campo, así que no puede quedarse en un adorno.
	Interactivo bool `json:"interactivo,omitempty"`
}

// ProblemaAccesible es algo que impide o estorba leerlo.
type ProblemaAccesible struct {
	// Codigo es estable; el texto lo pone la interfaz.
	Codigo string `json:"codigo"`
	// Pagina es dónde, o -1 si es de todo el documento.
	Pagina int `json:"pagina"`
	// Elemento es el ID del que falla, si es uno.
	Elemento string `json:"elemento,omitempty"`
	Detalle  string `json:"detalle,omitempty"`
}

// InformeDeAccesibilidad es lo que hay y lo que falta.
type InformeDeAccesibilidad struct {
	Etiquetado bool                `json:"etiquetado"`
	Idioma     string              `json:"idioma"`
	Titulo     string              `json:"titulo"`
	Problemas  []ProblemaAccesible `json:"problemas"`
	Elementos  []ElementoAccesible `json:"elementos"`
	// Recortado: hay más elementos, o más páginas, de los que se dicen.
	Recortado bool `json:"recortado,omitempty"`
}

// Los códigos de lo que puede faltar.
const (
	accSinEtiquetas        = "sinEstructura"
	accSinIdioma           = "sinIdioma"
	accSinTitulo           = "sinTitulo"
	accSinMarcadores       = "sinMarcadores"
	accNoDejaLeer          = "lecturaProhibida"
	accSoloImagen          = "paginaSinTexto"
	accSinMarcar           = "contenidoSinEtiquetar"
	accAnotacionSinMarcar  = "anotacionSinEtiquetar"
	accSinOrdenDeTabulador = "sinOrdenDeTabulador"
	accTextoSinLetras      = "textoIlegible"
	accSinAlternativo      = "imagenSinAlternativo"
	accCampoSinNombre      = "campoSinNombre"
	accTablaMalHecha       = "tablaMalFormada"
	accTablaSinCabecera    = "tablaSinCabecera"
	accTablaIrregular      = "tablaIrregular"
	accListaMalHecha       = "listaMalFormada"
	accTituloSaltado       = "tituloSaltado"
)

const (
	maxElementosQueSeDicen = 20000
	maxPaginasAccesibles   = 1000
	letrasDeElemento       = 160
	// paginasConMarcadores: a partir de ahí hacen falta para moverse (es la cifra de Acrobat).
	paginasConMarcadores = 21
)

// AccesibilidadPDF mira cómo se lee el documento.
func AccesibilidadPDF(d *PDFDoc) InformeDeAccesibilidad {
	v := &revisorAccesible{
		d: d, paginas: map[int]int{}, trozos: map[marcaDeContenido]*trozoMarcado{}, ids: map[*elementoLeido]string{},
		informe: InformeDeAccesibilidad{Problemas: []ProblemaAccesible{}, Elementos: []ElementoAccesible{}},
	}
	raiz := d.estructura()
	v.documento(raiz)
	v.delArbol(raiz)
	n := min(d.NumPaginas(), maxPaginasAccesibles)
	v.informe.Recortado = n < d.NumPaginas()
	for i := range n {
		v.pagina(i)
	}
	if raiz != nil {
		v.resumen = map[*elementoLeido]resumenAccesible{}
		v.resumir(raiz)
		v.elementos(raiz, "", 0)
	}
	return v.informe
}

type resumenAccesible struct {
	pagina      int
	caja        [4]float64
	unaPagina   bool
	interactivo bool
}

type revisorAccesible struct {
	d       *PDFDoc
	informe InformeDeAccesibilidad
	// paginas es el número de cada objeto de página.
	paginas map[int]int
	trozos  map[marcaDeContenido]*trozoMarcado
	// conDueno son las anotaciones que están en el árbol.
	conDueno map[int]bool
	marcas   map[marcaDeContenido]bool
	ids      map[*elementoLeido]string
	resumen  map[*elementoLeido]resumenAccesible
	nivel    int // el del último título
}

func (v *revisorAccesible) falta(codigo string, pagina int, elemento, detalle string) {
	v.informe.Problemas = append(v.informe.Problemas, ProblemaAccesible{Codigo: codigo, Pagina: pagina, Elemento: elemento, Detalle: detalle})
}

// documento mira lo que es de todo él.
func (v *revisorAccesible) documento(raiz *elementoLeido) {
	catalogo := v.d.catalogo()
	v.informe.Etiquetado = raiz != nil
	v.informe.Idioma = textoDeObjeto(v.d, catalogo["Lang"])
	info, _ := v.d.resolver(v.d.trailer["Info"]).(pdfDict)
	v.informe.Titulo = textoDeObjeto(v.d, info["Title"])
	if raiz == nil {
		v.falta(accSinEtiquetas, -1, "", "")
	}
	if v.informe.Idioma == "" {
		v.falta(accSinIdioma, -1, "", "")
	}
	vista, _ := v.d.resolver(catalogo["ViewerPreferences"]).(pdfDict)
	if v.informe.Titulo == "" || v.d.resolver(vista["DisplayDocTitle"]) != true {
		v.falta(accSinTitulo, -1, "", "")
	}
	if v.d.NumPaginas() >= paginasConMarcadores && len(v.d.IndiceDelDocumento()) == 0 {
		v.falta(accSinMarcadores, -1, "", "")
	}
	if !v.d.PermisosDelDocumento().Accesibilidad {
		v.falta(accNoDejaLeer, -1, "", "")
	}
}

// trozoMarcado es lo que se ve de una marca del contenido.
type trozoMarcado struct {
	pagina int
	caja   [4]float64
	texto  strings.Builder
	ultimo *textoMostrado
}

func (z *trozoMarcado) anadir(x *textoMostrado) {
	z.caja = cajaQueJunta(z.caja, x.caja())
	if u := z.ultimo; u != nil && (math.Abs(x.b-u.b) > 0.3*x.letras[0].estilo.em() || x.a-u.hasta > 0.15*x.letras[0].estilo.em() || x.a < u.a) {
		z.texto.WriteByte(' ')
	}
	z.texto.WriteString(textoDeLetras(x.letras))
	z.ultimo = x
}

// pagina reparte lo que se ve en ella entre las marcas, y mira qué se ha quedado sin ninguna.
func (v *revisorAccesible) pagina(i int) {
	p, err := v.d.Pagina(i)
	if err != nil {
		return
	}
	v.paginas[p.num] = i
	contenido, err := v.d.contenidoDePagina(p)
	if err != nil {
		return
	}
	de, sueltos := v.d.marcasDePagina(p, contenido)
	trozo := func(camino string) *trozoMarcado {
		m, ok := de[camino]
		if !ok {
			return nil
		}
		z := v.trozos[m]
		if z == nil {
			z = &trozoMarcado{pagina: i, caja: cajaDePuntos(nil)}
			v.trozos[m] = z
		}
		return z
	}
	letras, ilegibles := 0, 0
	for _, x := range v.d.textosColocados(p, contenido, nil) {
		for _, l := range x.letras {
			letras++
			if l.texto == letraIlegible {
				ilegibles++
			}
		}
		if z := trozo(x.id()); z != nil {
			z.anadir(x)
		}
	}
	imagenes := v.d.objetosColocados(p, contenido, i, false)
	for _, im := range imagenes {
		if z := trozo(im.ID); z != nil {
			z.caja = cajaQueJunta(z.caja, im.Rect)
		}
	}
	if letras == 0 && slices.ContainsFunc(imagenes, func(o ObjetoDePagina) bool { return !tapaPoco(o.Rect, p.Caja) }) {
		v.falta(accSoloImagen, i, "", "")
	}
	if ilegibles > 0 {
		v.falta(accTextoSinLetras, i, "", strconv.Itoa(ilegibles))
	}
	if v.informe.Etiquetado {
		if n := sueltos + v.sinDueno(de); n > 0 {
			v.falta(accSinMarcar, i, "", strconv.Itoa(n))
		}
		v.anotaciones(p, i)
	}
}

// tapaPoco dice si la imagen no es la página entera.
func tapaPoco(imagen, hoja [4]float64) bool {
	c := cajaComun(imagen, hoja)
	return cajaVacia(c) || (c[2]-c[0])*(c[3]-c[1]) < 0.5*(hoja[2]-hoja[0])*(hoja[3]-hoja[1])
}

// sinDueno cuenta lo que lleva un número de marca que ningún elemento reclama.
func (v *revisorAccesible) sinDueno(de map[string]marcaDeContenido) int {
	vistas := map[marcaDeContenido]bool{}
	for _, m := range de {
		if !v.marcas[m] {
			vistas[m] = true
		}
	}
	return len(vistas)
}

// anotaciones mira que cada una esté en el árbol y que los campos digan qué se pide.
func (v *revisorAccesible) anotaciones(p PDFPagina, i int) {
	annots := v.d.anotacionesQueSeLeen(p)
	fuera := 0
	for _, a := range annots {
		if !v.conDueno[a.ref.Num] {
			fuera++
		}
	}
	if fuera > 0 {
		v.falta(accAnotacionSinMarcar, i, "", strconv.Itoa(fuera))
	}
	if tab, _ := v.d.resolver(p.dict["Tabs"]).(pdfName); len(annots) > 0 && tab != "S" {
		v.falta(accSinOrdenDeTabulador, i, "", "")
	}
	for _, a := range annots {
		if a.tipo != etCampo {
			continue
		}
		campo, _ := v.d.resolver(a.ref).(pdfDict)
		if nombre, dice := v.d.queDiceElCampo(campo); !dice {
			v.falta(accCampoSinNombre, i, "", nombre)
		}
	}
}

// queDiceElCampo da el nombre de un campo y si tiene el texto que se oye al llegar a él (/TU).
func (d *PDFDoc) queDiceElCampo(campo pdfDict) (nombre string, dice bool) {
	for range maxProfundidadDeEt {
		if textoDeObjeto(d, campo["TU"]) != "" {
			return "", true
		}
		if t := textoDeObjeto(d, campo["T"]); t != "" {
			nombre = strings.TrimSuffix(t+"."+nombre, ".")
		}
		padre, ok := d.resolver(campo["Parent"]).(pdfDict)
		if !ok {
			break
		}
		campo = padre
	}
	return nombre, false
}

// marcasDePagina dice en qué marca con número está cada operador que pinta, y cuántos no están
// en ninguna ni en un adorno.
func (d *PDFDoc) marcasDePagina(p PDFPagina, contenido []byte) (de map[string]marcaDeContenido, sueltos int) {
	de = map[string]marcaDeContenido{}
	l := &lienzo{d: d, ocgApagados: d.ocgApagados()}
	var leer func(n *nivelDeContenido, camino []int, abiertos []*pdfStream, flujo int, en *marcaDeContenido)
	leer = func(n *nivelDeContenido, camino []int, abiertos []*pdfStream, flujo int, en *marcaDeContenido) {
		n.recorrerTodo(func(k int, r *lecturaDeNivel) {
			if !pinta[n.ops[k].op] || slices.ContainsFunc(r.marcas, func(m int) bool { return n.ops[m].nombre(0) == etArtefacto }) {
				return
			}
			suyo := append(slices.Clip(camino), k)
			m := en
			if id, ok := n.marcaDe(r.marcas); ok {
				m = &marcaDeContenido{p.num, flujo, id}
			}
			if n.ops[k].op == "Do" && len(abiertos) < maxFormulariosDentro && l.contarFormulario() {
				if f := n.nivelDeFormulario(k, r.estado()); f != nil {
					if !slices.Contains(abiertos, f.st) {
						leer(f, suyo, append(slices.Clip(abiertos), f.st), n.objetoQueDibuja(k), m)
					}
					return
				}
			}
			if m == nil {
				sueltos++
				return
			}
			de[textoDeCamino(suyo)] = *m
		}, func(int, *lecturaDeNivel) {})
	}
	leer(l.nivelDePagina(p, contenido), nil, nil, 0, nil)
	return de, sueltos
}

// objetoQueDibuja es el número del que dibuja un Do, o 0.
func (n *nivelDeContenido) objetoQueDibuja(k int) int {
	cat, _ := n.d.resolver(n.recursos["XObject"]).(pdfDict)
	ref, _ := cat[n.ops[k].nombre(len(n.ops[k].operandos)-1)].(pdfRef)
	return ref.Num
}

// --- El árbol -----------------------------------------------------------------------

// delArbol apunta de quién es cada marca y cada anotación, antes de mirar las páginas.
func (v *revisorAccesible) delArbol(raiz *elementoLeido) {
	v.conDueno, v.marcas = map[int]bool{}, map[marcaDeContenido]bool{}
	if raiz == nil {
		return
	}
	raiz.recorrer(func(e *elementoLeido) {
		for _, h := range e.hijos {
			switch {
			case h.objeto != 0:
				v.conDueno[h.objeto] = true
			case h.elemento == nil:
				v.marcas[h.marca()] = true
			}
		}
	})
}

func (h hijoLeido) marca() marcaDeContenido { return marcaDeContenido{h.pagina, h.flujo, h.mcid} }

// elementos dice cada uno, en orden de lectura, y lo que le falta.
func (v *revisorAccesible) elementos(padre *elementoLeido, id string, prof int) {
	n := 0
	for _, h := range padre.hijos {
		e := h.elemento
		if e == nil {
			continue
		}
		suyo := id + strconv.Itoa(n)
		n++
		if len(v.informe.Elementos) >= maxElementosQueSeDicen {
			v.informe.Recortado = true
			return
		}
		x := v.elemento(e, suyo, prof)
		v.informe.Elementos = append(v.informe.Elementos, x)
		v.revisar(e, x)
		if e.tipo != etFigura || !esHojaDeFigura(e) {
			v.elementos(e, suyo+".", prof+1)
		}
	}
}

// esHojaDeFigura: una imagen que ya se dice con otras palabras, dentro no lleva nada que leer.
func esHojaDeFigura(e *elementoLeido) bool {
	return e.dict["Alt"] != nil || e.dict["ActualText"] != nil
}

// resumir calcula en una sola pasada de abajo arriba la primera página, la caja
// en esa página y si lleva enlaces o campos cada elemento del árbol.
func (v *revisorAccesible) resumir(e *elementoLeido) resumenAccesible {
	res := resumenAccesible{pagina: -1, caja: cajaDePuntos(nil), unaPagina: true}
	for _, h := range e.hijos {
		if h.elemento != nil {
			sub := v.resumir(h.elemento)
			res.interactivo = res.interactivo || sub.interactivo
			if sub.pagina < 0 {
				continue
			}
			switch {
			case res.pagina < 0:
				res.pagina, res.caja, res.unaPagina = sub.pagina, sub.caja, sub.unaPagina
			case sub.pagina == res.pagina:
				res.caja = cajaQueJunta(res.caja, sub.caja)
				res.unaPagina = res.unaPagina && sub.unaPagina
			default:
				res.unaPagina = false
				if !sub.unaPagina {
					res.caja = v.cajaEnPagina(h.elemento, res.pagina, res.caja)
				}
			}
			continue
		}
		res.interactivo = res.interactivo || h.objeto != 0
		p, c, ok := v.sitioDe(h)
		if !ok {
			continue
		}
		switch {
		case res.pagina < 0:
			res.pagina, res.caja = p, c
		case res.pagina == p:
			res.caja = cajaQueJunta(res.caja, c)
		default:
			res.unaPagina = false
		}
	}
	v.resumen[e] = res
	return res
}

// cajaEnPagina junta las cajas de un subárbol multipágina que caen en `pagina`.
func (v *revisorAccesible) cajaEnPagina(e *elementoLeido, pagina int, caja [4]float64) [4]float64 {
	for _, h := range e.hijos {
		if h.elemento != nil {
			sub := v.resumen[h.elemento]
			switch {
			case sub.pagina < 0:
			case sub.unaPagina && sub.pagina == pagina:
				caja = cajaQueJunta(caja, sub.caja)
			case !sub.unaPagina:
				caja = v.cajaEnPagina(h.elemento, pagina, caja)
			}
			continue
		}
		if p, c, ok := v.sitioDe(h); ok && p == pagina {
			caja = cajaQueJunta(caja, c)
		}
	}
	return caja
}

func (v *revisorAccesible) elemento(e *elementoLeido, id string, prof int) ElementoAccesible {
	res := v.resumen[e]
	x := ElementoAccesible{
		ID: id, Tipo: string(e.tipo), Prof: prof, Pagina: res.pagina, Interactivo: res.interactivo,
		Alt: strings.TrimSpace(e.texto(v.d, "Alt")), Idioma: strings.TrimSpace(e.texto(v.d, "Lang")), Fijo: !seCambia(e.tipo),
	}
	if x.Pagina >= 0 && res.caja[0] <= res.caja[2] {
		x.Caja = res.caja
	}
	var texto strings.Builder
	if s := strings.TrimSpace(e.texto(v.d, "ActualText")); s != "" {
		texto.WriteString(s)
	} else {
		for _, h := range e.hijos {
			if h.elemento != nil || h.objeto != 0 {
				continue
			}
			if z := v.trozos[h.marca()]; z != nil {
				if texto.Len() < 4*letrasDeElemento {
					texto.WriteString(z.texto.String() + " ")
				}
			}
		}
	}
	x.Texto = recortarTexto(strings.Join(strings.Fields(strings.ReplaceAll(texto.String(), letraIlegible, "")), " "), letrasDeElemento)
	return x
}

// sitioDe es en qué página y dónde está un trozo de contenido o una anotación.
func (v *revisorAccesible) sitioDe(h hijoLeido) (pagina int, caja [4]float64, ok bool) {
	if h.objeto == 0 {
		z := v.trozos[h.marca()]
		if z == nil {
			return 0, caja, false
		}
		return z.pagina, z.caja, true
	}
	pagina, ok = v.paginas[h.pagina]
	ad, _ := v.d.resolver(pdfRef{Num: h.objeto}).(pdfDict)
	if !ok || ad == nil {
		return 0, caja, false
	}
	caja, ok = v.d.rectDeAnotacion(ad)
	return pagina, caja, ok
}

// vanDentroDe es dónde puede estar lo que no va suelto, y qué se dice si no.
var vanDentroDe = map[pdfName]struct {
	codigo string
	padres []pdfName
}{
	etFila:     {accTablaMalHecha, []pdfName{etTabla, "THead", "TBody", "TFoot"}},
	etCabecera: {accTablaMalHecha, []pdfName{etFila}},
	etCelda:    {accTablaMalHecha, []pdfName{etFila}},
	etElemento: {accListaMalHecha, []pdfName{etLista}},
	etCuerpo:   {accListaMalHecha, []pdfName{etElemento}},
}

// revisar mira lo que falla en un elemento.
func (v *revisorAccesible) revisar(e *elementoLeido, x ElementoAccesible) {
	if en, ok := vanDentroDe[e.tipo]; ok && (e.padre == nil || !slices.Contains(en.padres, e.padre.tipo)) {
		v.falta(en.codigo, x.Pagina, x.ID, "")
	}
	switch e.tipo {
	case etFigura, "Formula":
		if x.Alt == "" && x.Pagina >= 0 && strings.TrimSpace(e.texto(v.d, "ActualText")) == "" {
			v.falta(accSinAlternativo, x.Pagina, x.ID, "")
		}
	case etTabla:
		v.tabla(e, x)
	default:
		if n := nivelDeTitulo(e.tipo); n > 0 {
			if n > v.nivel+1 {
				v.falta(accTituloSaltado, x.Pagina, x.ID, string(e.tipo))
			}
			v.nivel = n
		}
	}
}

func nivelDeTitulo(t pdfName) int {
	if len(t) == 2 && t[0] == 'H' && t[1] >= '1' && t[1] <= '6' {
		return int(t[1] - '0')
	}
	return 0
}

// filasDe son las de una tabla, también las que van en su cabecera, su cuerpo o su pie.
func filasDe(e *elementoLeido) []*elementoLeido {
	var out []*elementoLeido
	for _, h := range e.hijos {
		if h.elemento == nil {
			continue
		}
		switch h.elemento.tipo {
		case etFila:
			out = append(out, h.elemento)
		case "THead", "TBody", "TFoot":
			out = append(out, filasDe(h.elemento)...)
		}
	}
	return out
}

func (v *revisorAccesible) tabla(e *elementoLeido, x ElementoAccesible) {
	filas := filasDe(e)
	conCabecera := false
	anchos := make([]int, len(filas)) // las columnas que llena cada fila
	for i, f := range filas {
		for _, h := range f.hijos {
			c := h.elemento
			if c == nil || c.tipo != etCabecera && c.tipo != etCelda {
				continue
			}
			conCabecera = conCabecera || c.tipo == etCabecera
			ancho, alto := v.d.loQueOcupa(c)
			for j := i; j < min(i+alto, len(filas)); j++ {
				anchos[j] += ancho
			}
		}
	}
	if len(filas) == 0 {
		return
	}
	if !conCabecera {
		v.falta(accTablaSinCabecera, x.Pagina, x.ID, "")
	}
	if slices.Min(anchos) != slices.Max(anchos) {
		v.falta(accTablaIrregular, x.Pagina, x.ID, "")
	}
}

// loQueOcupa son las columnas y las filas de una celda.
func (d *PDFDoc) loQueOcupa(c *elementoLeido) (columnas, filas int) {
	columnas, filas = 1, 1
	mirar := func(o pdfObj) {
		a, ok := d.resolver(o).(pdfDict)
		if !ok {
			return
		}
		if n, ok := comoEntero(d.resolver(a["ColSpan"])); ok && n > 0 && n < maxElementosQueSeDicen {
			columnas = int(n)
		}
		if n, ok := comoEntero(d.resolver(a["RowSpan"])); ok && n > 0 && n < maxElementosQueSeDicen {
			filas = int(n)
		}
	}
	if varios, ok := d.resolver(c.dict["A"]).(pdfArray); ok {
		for _, a := range varios {
			mirar(a)
		}
	} else {
		mirar(c.dict["A"])
	}
	return columnas, filas
}
