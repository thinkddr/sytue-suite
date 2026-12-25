// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// El resumen de comentarios: un PDF nuevo con lo que se ha dicho de un documento, para leerlo
// en una reunión o archivarlo. O solo la lista, o cada página con sus comentarios al lado y el
// número de cada uno en su sitio. El documento no se toca.

// OpcionesResumen dice cómo se hace el resumen.
type OpcionesResumen struct {
	// Agrupar es «pagina» (o vacío), «autor», «fecha» o «tipo».
	Agrupar string
	// ConPaginas pone cada página con sus comentarios al lado.
	ConPaginas bool
	// Paginas son las que entran (0-based); vacía, todas.
	Paginas []int
	// Rotulos son las palabras del resumen en el idioma de quien lo pide: «titulo», «pagina»
	// (con {n}), «anonimo», «sinfecha», «faltan», y cada tipo de anotación y cada estado por su
	// nombre en el PDF (Highlight, Accepted…). Las listas llevan además «sintexto», «respuesta»,
	// las columnas («columna-pagina»…) y los colores por su valor («#f9b923»). Lo que no esté
	// sale en inglés.
	Rotulos map[string]string
}

var rotulosDelResumen = map[string]string{
	"titulo": "Comments", "pagina": "Page {n}", "anonimo": "Anonymous", "sinfecha": "No date",
	"faltan": "Characters shown as “?” could not be written here: they are in the original comment.",
	// Los de las listas (pdfmarcado.go).
	"sintexto": "No text", "respuesta": "Reply",
	"columna-numero": "No.", "columna-pagina": "Page", "columna-texto": "Marked text", "columna-tipo": "Type",
	"columna-color": "Colour", "columna-autor": "Author", "columna-fecha": "Date", "columna-estado": "Status",
	"columna-comentario": "Comment",
	// Los de comparar.
	"texto": "Text", "imagen": "Image", "campo": "Field", "comentario": "Comment", "dibujo": "Drawings and format",
	"quitado": "Removed", "anadido": "Added", "cambiado": "Changed", "movido": "Moved",
}

func (o OpcionesResumen) rotulo(clave string) string {
	return cmp.Or(recortarMetadato(o.Rotulos[clave]), rotulosDelResumen[clave], clave)
}

// entra dice si se ha pedido esa página.
func (o OpcionesResumen) entra(pagina int) bool {
	return len(o.Paginas) == 0 || slices.Contains(o.Paginas, pagina)
}

// comentarios son los de las páginas pedidas, con el número que tienen en el documento.
func (o OpcionesResumen) comentarios(doc *PDFDoc) []comentarioResumido {
	return slices.DeleteFunc(doc.comentariosParaResumir(), func(c comentarioResumido) bool { return !o.entra(c.Pagina) })
}

// comentarioResumido es un comentario con lo que cuelga de él.
type comentarioResumido struct {
	AnotacionLeida
	// numero es el suyo en el documento, de arriba abajo: el mismo se agrupe como se agrupe.
	numero int
	// vista es su caja en la página como se ve, con la Y hacia abajo.
	vista      [4]float64
	fecha      time.Time
	marcado    string // el texto que resalta, subraya o tacha
	respuestas []respuestaResumida
}

type respuestaResumida struct {
	AnotacionLeida
	hondo int
}

// ResumirComentariosPDF escribe el resumen de los comentarios del documento.
func ResumirComentariosPDF(doc *PDFDoc, o OpcionesResumen) ([]byte, error) {
	switch o.Agrupar {
	case "", "pagina", "autor", "fecha", "tipo":
	default:
		return nil, inputError(fmt.Sprintf("%q is not a way of grouping: use pagina, autor, fecha or tipo.", o.Agrupar))
	}
	comentarios := o.comentarios(doc)
	if len(comentarios) == 0 {
		return nil, &InputError{Code: "pdf_no_comments", Message: "There are no comments on those pages."}
	}
	r := &resumen{
		OpcionesResumen: o, doc: doc, e: NuevoEnsambladorPDF(), letras: nuevoLetrero(), rotulos: doc.Rotulos(),
	}
	r.fuentes = r.e.reservar()
	r.e.base, r.e.sinCatalogo = doc, true // protegido como él, y sin nada más suyo
	if o.ConPaginas {
		if err := r.paginasConComentarios(comentarios); err != nil {
			return nil, err
		}
	} else {
		r.lista(comentarios)
	}
	return r.acabar()
}

// --- Qué se ha dicho ---------------------------------------------------------------

// comentariosParaResumir son los comentarios en el orden en que se leen las páginas, cada uno
// con sus respuestas.
func (d *PDFDoc) comentariosParaResumir() []comentarioResumido {
	leidas := d.AnotacionesDelDocumento()
	hijas := map[int][]int{}
	for i, a := range leidas {
		if a.RespuestaA != nil {
			hijas[*a.RespuestaA] = append(hijas[*a.RespuestaA], i)
		}
	}
	marcados := d.textosMarcados(leidas)
	var principal string // lo que dice el primero, que los de su grupo pueden repetir
	var colgar func(c *comentarioResumido, de, hondo int)
	colgar = func(c *comentarioResumido, de, hondo int) {
		for _, i := range hijas[de] {
			if a := leidas[i]; a.Grupo { // van juntos, como el tachado de lo que se reemplaza
				c.marcado = cmp.Or(c.marcado, resumirMarcado(marcados[i]))
				if a.Texto != "" && a.Texto != principal {
					c.Texto = strings.TrimSpace(c.Texto + "\n" + a.Texto)
				}
				colgar(c, i, hondo)
			} else {
				c.respuestas = append(c.respuestas, respuestaResumida{a, hondo})
				colgar(c, i, hondo+1)
			}
		}
	}
	var out []comentarioResumido
	for i, a := range leidas {
		if a.RespuestaA != nil {
			continue
		}
		c := comentarioResumido{AnotacionLeida: a, marcado: resumirMarcado(marcados[i])}
		c.fecha, _ = leerFechaPDF(c.Fecha)
		if p, err := d.Pagina(c.Pagina); err == nil {
			c.vista = rectEn(matrizBase(p), c.Rect)
		}
		principal = a.Texto
		colgar(&c, i, 1)
		out = append(out, c)
	}
	slices.SortStableFunc(out, func(a, b comentarioResumido) int {
		return cmp.Or(a.Pagina-b.Pagina, cmp.Compare(a.vista[1], b.vista[1]), cmp.Compare(a.vista[0], b.vista[0]))
	})
	for i := range out {
		out[i].numero = i + 1
	}
	return out
}

// textosMarcados es lo que dice el texto que marca cada comentario de `leidas`, vacío en los
// que no marcan ninguno.
func (d *PDFDoc) textosMarcados(leidas []AnotacionLeida) []string {
	out := make([]string, len(leidas))
	n := 0
	for i := range d.NumPaginas() {
		p, err := d.Pagina(i)
		if err != nil {
			continue
		}
		var letras []letraColocada
		anots, _ := d.resolver(p.dict["Annots"]).(pdfArray)
		for _, a := range anots {
			ad, ok := d.resolver(a).(pdfDict)
			if !ok || !esAnotacionDeComentario(d, ad) {
				continue
			}
			if esMarcaDeTexto(leidas[n].Tipo) {
				if letras == nil {
					letras, _ = d.letrasDe(i, false)
				}
				out[n] = textoEnCuadros(letras, (&lienzo{d: d}).reales(ad["QuadPoints"]))
			}
			n++
		}
	}
	return out
}

func esMarcaDeTexto(tipo string) bool {
	return tipo == "Highlight" || tipo == "Underline" || tipo == "StrikeOut" || tipo == "Squiggly"
}

// maxTextoMarcado, en caracteres: en el resumen sirve para saber de qué se habla.
const maxTextoMarcado = 300

func resumirMarcado(s string) string {
	if rs := []rune(s); len(rs) > maxTextoMarcado {
		return string(rs[:maxTextoMarcado]) + "…"
	}
	return s
}

// textoEnCuadros es el texto cuyas letras caen en los cuadros de un /QuadPoints.
func textoEnCuadros(letras []letraColocada, q []float64) string {
	var suyas []letraColocada
	for _, l := range letras {
		x, y := (l.caja[0]+l.caja[2])/2, (l.caja[1]+l.caja[3])/2
		for k := 0; k+7 < len(q); k += 8 {
			if x >= min(q[k], q[k+2], q[k+4], q[k+6]) && x <= max(q[k], q[k+2], q[k+4], q[k+6]) &&
				y >= min(q[k+1], q[k+3], q[k+5], q[k+7]) && y <= max(q[k+1], q[k+3], q[k+5], q[k+7]) {
				suyas = append(suyas, l)
				break
			}
		}
	}
	renglones := renglonesDe(suyas)
	dicho := string(pajarDe(suyas, renglones, true).runas)
	if strings.ContainsFunc(dicho, esRTL) {
		// Puede estar escrito al derecho o como se ve: se toma como se ve y se le da la vuelta.
		dicho = ""
		for _, r := range comoSeVen(suyas, renglones) {
			dicho += ordenLogico(string(pajarDe(suyas, [][]int{r}, false).runas)) + " "
		}
	}
	return strings.TrimSpace(strings.ReplaceAll(dicho, letraDesconocida, ""))
}

// --- Los renglones -----------------------------------------------------------------

type resumen struct {
	OpcionesResumen
	doc     *PDFDoc
	e       *PDFEnsamblador
	letras  *letrero
	fuentes int // el /Font de todas las hojas, que se escribe al final
	rotulos *RotulosDelDocumento
	ancho   float64 // el de la columna de texto
}

// renglonDelResumen es una línea ya medida.
type renglonDelResumen struct {
	rotulado
	x, gris float64
	// salto es lo que baja desde el pie del renglón de antes.
	salto float64
	// numero, si no es 0, es el del comentario que empieza aquí, y va en su redondel.
	numero int
	// raya, si no es 0, es dónde va la de una respuesta, a su izquierda.
	raya float64
	// sigue: no se queda solo al final de la hoja, va con el siguiente.
	sigue bool
}

const (
	sangriaDelNumero    = 20.0
	sangriaDeRespuesta  = 12.0
	maxHondoDeRespuesta = 3
)

// parrafo parte un texto en renglones. `salto` es lo que se separa del anterior.
func (r *resumen) parrafo(texto string, modelo renglonDelResumen, salto float64) []renglonDelResumen {
	modelo.cjk = cjkDe(texto)
	mide := func(s string) float64 { return r.letras.ancho(s, modelo.rotulado) }
	lineas := partirMidiendo(texto, r.ancho-modelo.x, math.MaxInt, mide)
	out := make([]renglonDelResumen, 0, len(lineas))
	for _, linea := range lineas {
		x := modelo
		x.texto, x.salto = linea, 1.35*x.tam+salto
		if rtl, ltr := direcciones([]rune(linea)); rtl > ltr {
			x.x = r.ancho - mide(linea)
		}
		out, salto = append(out, x), 0
	}
	return out
}

// renglonesDeComentario son los suyos y los de sus respuestas.
func (r *resumen) renglonesDeComentario(c comentarioResumido, conPagina bool) []renglonDelResumen {
	en := func(tam, gris float64) renglonDelResumen {
		return renglonDelResumen{rotulado: rotulado{tam: tam}, x: sangriaDelNumero, gris: gris}
	}
	quien := en(9.5, 0.1)
	quien.negrita, quien.sigue = true, true
	out := r.parrafo(cmp.Or(recortarMetadato(c.Autor), r.rotulo("anonimo")), quien, 10)
	out[0].numero = c.numero

	de := []string{r.rotulo(c.Tipo)}
	if conPagina {
		de = append(de, r.nombreDePagina(c.Pagina))
	}
	if f := fechaEscrita(c.fecha); f != "" {
		de = append(de, f)
	}
	if c.Estado != "" && c.Estado != "None" {
		de = append(de, r.rotulo(c.Estado))
	}
	datos := en(8, 0.4)
	datos.sigue = c.marcado != "" || c.Texto != ""
	out = append(out, r.parrafo(strings.Join(de, " · "), datos, 0)...)
	if c.marcado != "" {
		out = append(out, r.parrafo("«"+c.marcado+"»", en(8.5, 0.4), 1)...)
	}
	if c.Texto != "" {
		out = append(out, r.parrafo(c.Texto, en(9.5, 0.1), 2)...)
	}
	for _, x := range c.respuestas {
		linea := cmp.Or(recortarMetadato(x.Autor), r.rotulo("anonimo"))
		if f, ok := leerFechaPDF(x.Fecha); ok {
			linea += " · " + fechaEscrita(f)
		}
		cabeza, dice := en(8, 0.4), en(9, 0.1)
		cabeza.x += sangriaDeRespuesta * float64(min(x.hondo, maxHondoDeRespuesta))
		cabeza.raya, cabeza.sigue = cabeza.x-6, x.Texto != ""
		dice.x, dice.raya = cabeza.x, cabeza.raya
		out = append(out, r.parrafo(linea, cabeza, 4)...)
		if x.Texto != "" {
			out = append(out, r.parrafo(x.Texto, dice, 0)...)
		}
	}
	return out
}

// fechaEscrita es la fecha y la hora de quien lo escribió, en el orden que se entiende en
// cualquier idioma; vacía, si no la hay.
func fechaEscrita(f time.Time) string {
	if f.IsZero() {
		return ""
	}
	return f.Format("2006-01-02 15:04")
}

func (r *resumen) nombreDePagina(i int) string {
	return strings.ReplaceAll(r.rotulo("pagina"), "{n}", r.rotulos.conNumero(i))
}

// conNumero es cómo se llama la página i (0-based): «iv (4)», o «4» si no se llama de otra
// manera. Es `rotuloConNumero` de la web.
func (r *RotulosDelDocumento) conNumero(i int) string {
	n := strconv.Itoa(i + 1)
	if r != nil && i < len(r.Paginas) {
		if suyo := strings.TrimSpace(r.Paginas[i]); suyo != "" && suyo != n {
			return suyo + " (" + n + ")"
		}
	}
	return n
}

// grupoDe es el grupo de un comentario y por qué se ordena.
func (r *resumen) grupoDe(c comentarioResumido) (titulo, orden string) {
	const alFinal = "\U0010FFFF"
	switch r.Agrupar {
	case "autor":
		if autor := recortarMetadato(c.Autor); autor != "" {
			return autor, strings.ToLower(autor) + "\x00" + autor
		}
		return r.rotulo("anonimo"), alFinal
	case "fecha":
		if c.fecha.IsZero() {
			return r.rotulo("sinfecha"), alFinal
		}
		dia := c.fecha.Format("2006-01-02")
		return dia, dia + c.fecha.UTC().Format(time.RFC3339)
	case "tipo":
		return r.rotulo(c.Tipo), strings.ToLower(r.rotulo(c.Tipo))
	}
	return r.nombreDePagina(c.Pagina), ""
}

// renglones son los de unos comentarios, que ordena por grupos, y cada grupo con su título.
func (r *resumen) renglones(cs []comentarioResumido, conPagina bool) []renglonDelResumen {
	slices.SortStableFunc(cs, func(a, b comentarioResumido) int {
		_, x := r.grupoDe(a)
		_, y := r.grupoDe(b)
		return strings.Compare(x, y)
	})
	var out []renglonDelResumen
	antes := ""
	for _, c := range cs {
		if titulo, _ := r.grupoDe(c); titulo != antes {
			antes = titulo
			out = append(out, r.parrafo(titulo, renglonDelResumen{
				rotulado: rotulado{tam: 12, negrita: true}, gris: 0.1, sigue: true,
			}, 14)...)
		}
		out = append(out, r.renglonesDeComentario(c, conPagina && r.Agrupar != "" && r.Agrupar != "pagina")...)
	}
	return out
}

// repartirEnHojas parte los renglones en columnas de ese alto, sin dejar un título ni un
// autor solo al pie.
func repartirEnHojas(rs []renglonDelResumen, alto float64) [][]renglonDelResumen {
	var out [][]renglonDelResumen
	var hoja []renglonDelResumen
	ocupado := 0.0
	for i := 0; i < len(rs); {
		n, mide := 1, rs[i].salto
		for i+n < len(rs) && rs[i+n-1].sigue {
			mide += rs[i+n].salto
			n++
		}
		if ocupado+mide > alto {
			out, hoja, ocupado = append(out, hoja), nil, 0
		}
		hoja, ocupado = append(hoja, rs[i:i+n]...), ocupado+mide
		i += n
	}
	return append(out, hoja)
}

// --- Las hojas ---------------------------------------------------------------------

const (
	margenResumen = 34.0
	// columnaResumen es lo que mide de ancho la de los comentarios junto a su página.
	columnaResumen = 270.0
	altoDeNumero   = 11.0
)

// lista escribe solo los comentarios, en hojas de pie.
func (r *resumen) lista(cs []comentarioResumido) {
	r.ancho = anchoPortada - 2*margenPortada
	rs := r.parrafo(r.rotulo("titulo"), renglonDelResumen{rotulado: rotulado{tam: 18, negrita: true}, gris: 0.1, sigue: true}, 0)
	rs = append(rs, r.renglones(cs, true)...)
	hojas := repartirEnHojas(r.conAviso(rs), altoPortada-2*margenPortada)
	for i, hoja := range hojas {
		trazo := r.dibujar(hoja, margenPortada, altoPortada-margenPortada)
		r.anadirHoja(anchoPortada, altoPortada, trazo+r.pie(i+1, len(hojas), anchoPortada), nil)
	}
}

// conAviso dice al final, si hace falta, qué es un «?».
func (r *resumen) conAviso(rs []renglonDelResumen) []renglonDelResumen {
	if !r.letras.faltan {
		return rs
	}
	return append(rs, r.parrafo(r.rotulo("faltan"), renglonDelResumen{rotulado: rotulado{tam: 8}, gris: 0.4}, 18)...)
}

// paginasConComentarios escribe, en hojas tumbadas, cada página que tiene comentarios con los
// suyos al lado. Los que no caben siguen en otra, con la misma página.
func (r *resumen) paginasConComentarios(cs []comentarioResumido) error {
	aplanador := NuevoEnsambladorPDF()
	aplanador.aplanarLoQueSePueda = true
	plano, err := aplanador.aplanarAnotaciones(r.doc)
	if err != nil {
		return err
	}
	doc, err := r.doc.releer(plano)
	if err != nil {
		return err
	}
	r.e.base, r.e.union = doc, map[*PDFDoc]ajusteDeUnion{doc: {claves: -1}}
	const anchoHoja, altoHoja = altoPortada, anchoPortada
	const alto = altoHoja - 2*margenResumen - 16 // con el título encima
	r.ancho = columnaResumen
	type hoja struct {
		p       PDFPagina
		suyos   []comentarioResumido
		escrito []renglonDelResumen
	}
	var hojas []hoja
	for len(cs) > 0 {
		n := 1
		for n < len(cs) && cs[n].Pagina == cs[0].Pagina {
			n++
		}
		p, err := doc.Pagina(cs[0].Pagina)
		if err != nil {
			return err
		}
		rs := r.renglones(cs[:n], false)
		if r.Agrupar != "" && r.Agrupar != "pagina" {
			rs = append(r.parrafo(r.nombreDePagina(cs[0].Pagina), renglonDelResumen{
				rotulado: rotulado{tam: 12, negrita: true}, gris: 0.1, sigue: true,
			}, 0), rs...)
		}
		for _, escrito := range repartirEnHojas(rs, alto) {
			hojas = append(hojas, hoja{p, cs[:n], escrito})
		}
		cs = cs[n:]
	}
	if r.letras.faltan {
		ultima := &hojas[len(hojas)-1]
		aviso := repartirEnHojas(r.conAviso(ultima.escrito), alto)
		ultima.escrito = aviso[0]
		if len(aviso) > 1 {
			hojas = append(hojas, hoja{ultima.p, ultima.suyos, aviso[1]})
		}
	}
	formas := map[int]int{}
	for i, h := range hojas {
		if formas[h.p.num] == 0 {
			if formas[h.p.num], err = r.e.paginaComoFormulario(doc, h.p); err != nil {
				return err
			}
		}
		m := encajarPagina(h.p, margenResumen, margenResumen, anchoHoja-3*margenResumen-columnaResumen, alto)
		papel := rectEn(m, h.p.Caja)
		trazo := r.letras.escribir(rotulado{texto: r.recortado(r.rotulo("titulo"), anchoHoja-2*margenResumen), tam: 9}, margenResumen, altoHoja-margenResumen, 0.4)
		trazo += "q " + matrizCM(m) + " /P Do Q\n0.7 G 0.5 w " + rectanguloPDF(papel) + " S\n"
		trazo += r.numerosEnLaPagina(h.suyos, papel, m)
		trazo += r.dibujar(h.escrito, anchoHoja-margenResumen-columnaResumen, altoHoja-margenResumen-16)
		r.anadirHoja(anchoHoja, altoHoja, trazo+r.pie(i+1, len(hojas), anchoHoja), pdfDict{"P": pdfRef{Num: formas[h.p.num]}})
	}
	return nil
}

func rectanguloPDF(r [4]float64) string {
	return numPDF(r[0]) + " " + numPDF(r[1]) + " " + numPDF(r[2]-r[0]) + " " + numPDF(r[3]-r[1]) + " re"
}

func (r *resumen) recortado(texto string, ancho float64) string {
	t := rotulado{texto: texto, tam: 9}
	if r.letras.ancho(texto, t) <= ancho {
		return texto
	}
	return partirMidiendo(texto, ancho-t.tam, 1, func(s string) float64 { return r.letras.ancho(s, t) })[0] + "…"
}

// numerosEnLaPagina pone en la esquina de cada comentario su número, sin que uno tape a otro.
func (r *resumen) numerosEnLaPagina(cs []comentarioResumido, papel [4]float64, m matriz) string {
	var b strings.Builder
	puestos := make([][4]float64, 0, len(cs))
	for _, c := range cs {
		caja := rectEn(m, c.Rect)
		ancho := r.anchoDeNumero(c.numero)
		x0 := max(papel[0], min(caja[0]-ancho/2, papel[2]-ancho))
		x, y := x0, max(papel[1], min(caja[3]-altoDeNumero/4, papel[3]-altoDeNumero))
		for range 200 {
			i := slices.IndexFunc(puestos, func(o [4]float64) bool {
				return x < o[2] && x+ancho > o[0] && y < o[3] && y+altoDeNumero > o[1]
			})
			if i < 0 {
				break
			}
			if x = puestos[i][2] + 1; x+ancho > papel[2] {
				if x, y = x0, y-altoDeNumero-1; y < papel[1] {
					y = papel[3] - altoDeNumero
					x0 = max(papel[0], x0-ancho-1)
				}
			}
		}
		puestos = append(puestos, [4]float64{x, y, x + ancho, y + altoDeNumero})
		b.WriteString(r.redondel(c.numero, x, y))
	}
	return b.String()
}

func (r *resumen) deNumero(n int) rotulado {
	return rotulado{texto: strconv.Itoa(n), tam: 7, negrita: true}
}

func (r *resumen) anchoDeNumero(n int) float64 {
	t := r.deNumero(n)
	return max(altoDeNumero, r.letras.ancho(t.texto, t)+6)
}

// redondel es el número de un comentario en blanco sobre oscuro, con la esquina de abajo a la
// izquierda en (x, y).
func (r *resumen) redondel(n int, x, y float64) string {
	ancho, t := r.anchoDeNumero(n), r.deNumero(n)
	medio := numPDF(y + altoDeNumero/2)
	return "0.15 G " + numPDF(altoDeNumero) + " w 1 J " + numPDF(x+altoDeNumero/2) + " " + medio + " m " +
		numPDF(x+ancho-altoDeNumero/2) + " " + medio + " l S 0 J\n" +
		r.letras.escribir(t, x+(ancho-r.letras.ancho(t.texto, t))/2, y+altoDeNumero/2-2.5, 1)
}

// dibujar escribe unos renglones hacia abajo, desde (x, y).
func (r *resumen) dibujar(rs []renglonDelResumen, x, y float64) string {
	var b strings.Builder
	for i, l := range rs {
		salto := l.salto
		if i == 0 {
			salto = l.tam // arriba del todo no se separa de nada
		}
		if y -= salto; l.numero > 0 {
			b.WriteString(r.redondel(l.numero, x, y-2))
		}
		if l.raya > 0 {
			// Hasta el pie del renglón de antes: las de una respuesta larga se unen.
			alta := min(salto, 1.35*l.tam)
			raya := numPDF(x + l.raya)
			b.WriteString("0.8 G 1 w " + raya + " " + numPDF(y-3) + " m " + raya + " " + numPDF(y-3+alta) + " l S\n")
		}
		b.WriteString(r.letras.escribir(l.rotulado, x+l.x, y, l.gris))
	}
	return b.String()
}

func (r *resumen) pie(n, de int, ancho float64) string {
	t := rotulado{texto: fmt.Sprintf("%d / %d", n, de), tam: 8}
	return r.letras.escribir(t, (ancho-r.letras.ancho(t.texto, t))/2, 20, 0.4)
}

func (r *resumen) anadirHoja(ancho, alto float64, trazo string, dibujos pdfDict) {
	recursos := pdfDict{"Font": pdfRef{Num: r.fuentes}}
	if dibujos != nil {
		recursos["XObject"] = dibujos
	}
	contenido := pdfRef{Num: r.e.reservar()}
	r.e.cuerpos[contenido.Num-1] = objetoSalida{
		valor: pdfDict{"Filter": pdfName("FlateDecode")}, flujo: comprimirFlate([]byte(trazo)), esFlujo: true,
	}
	hoja := r.e.reservar()
	r.e.cuerpos[hoja-1] = objetoSalida{valor: pdfDict{
		"Type": pdfName("Page"), "MediaBox": pdfArray{0.0, 0.0, ancho, alto}, "Contents": contenido, "Resources": recursos,
	}}
	r.e.paginas = append(r.e.paginas, hoja)
}

func (r *resumen) acabar() ([]byte, error) {
	fuentes, err := r.letras.fuentes(r.e)
	if err != nil {
		return nil, err
	}
	r.e.cuerpos[r.fuentes-1] = objetoSalida{valor: fuentes}
	if doc := r.e.base; r.ConPaginas {
		// Con lo que diga qué capas están apagadas: sin ello, se verían todas.
		if capas := doc.catalogo()["OCProperties"]; capas != nil {
			r.e.extrasCatalogo = pdfDict{"OCProperties": r.e.copiarValor(doc, capas)}
		}
	}
	return r.e.Bytes()
}
