// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// La vista refluida: lo que dice cada página en una sola columna que se ajusta al ancho de la
// pantalla, para leer en un móvil o con la letra muy grande. No cambia el documento. Va por
// las etiquetas si las tiene, que es lo que su autor dice que se lee, y si no, por la lectura
// de pdflectura.go. Lo que no es texto —una imagen, un campo— se enseña recortado de la hoja.

// PaginaRefluida es lo que se lee de una página, en orden.
type PaginaRefluida struct {
	Pagina int `json:"pagina"`
	// RTL: se lee de derecha a izquierda.
	RTL     bool             `json:"rtl,omitempty"`
	Bloques []BloqueRefluido `json:"bloques"`
}

// BloqueRefluido es un párrafo, un título, una tabla o cualquier otra pieza de la página.
type BloqueRefluido struct {
	// Tipo es el de la etiqueta: P, H1 a H6, L, LI, TOC, TOCI, Table, TR, TH, TD, Figure…
	Tipo string `json:"tipo"`
	// Caja es dónde está en la página, y de un Figure o un Form, lo que hay que enseñar.
	Caja [4]float64 `json:"caja"`
	// Tam es cuánto mide su letra respecto a la del texto corriente, si no es la misma.
	Tam float64 `json:"tam,omitempty"`
	// Rotulo es el signo o el número de un LI.
	Rotulo  string           `json:"rotulo,omitempty"`
	Trozos  []TrozoRefluido  `json:"trozos,omitempty"`
	Bloques []BloqueRefluido `json:"bloques,omitempty"`
	// Alt es lo que se dice en vez de la imagen.
	Alt string `json:"alt,omitempty"`
	// Filas y Columnas son las que ocupa una celda, si es más de una.
	Filas    int `json:"filas,omitempty"`
	Columnas int `json:"columnas,omitempty"`
}

// TrozoRefluido es texto seguido con la misma letra y el mismo enlace.
type TrozoRefluido struct {
	Texto     string `json:"texto"`
	Negrita   bool   `json:"negrita,omitempty"`
	Cursiva   bool   `json:"cursiva,omitempty"`
	AnchoFijo bool   `json:"ancho_fijo,omitempty"`
	// Sube es 1 en un superíndice y -1 en un subíndice.
	Sube   int          `json:"sube,omitempty"`
	Enlace *AdondeLleva `json:"enlace,omitempty"`
}

const (
	// maxPaginasRefluidas: las que se leen de una vez; el visor las va pidiendo.
	maxPaginasRefluidas = 50
	// letrasIlegibles: con más de esa parte sin saber qué letra es, se enseña el dibujo.
	letrasIlegibles = 0.2
	// loQueMarcan: con menos de esa parte del texto en el árbol, las etiquetas no valen.
	loQueMarcan = 0.9
	// letrasDeUnFondo es la parte de unos trazos que ocupa el texto que tienen encima, si son su fondo.
	letrasDeUnFondo = 0.3
	// guiasDeIndice es lo que lleva de un título a su página.
	guiasDeIndice = " .·_"
	// puntosDeLista son los signos que no son otra cosa delante de una palabra.
	puntosDeLista = "•◦▪▫■□●○‣⁃∙\uf0b7\uf0a7"
)

// PaginasRefluidas lee esas páginas, contadas desde cero. La que no se puede leer no sale.
func (d *PDFDoc) PaginasRefluidas(paginas []int) []PaginaRefluida {
	paginas = paginas[:min(len(paginas), maxPaginasRefluidas)]
	leidas := d.leerPaginas(d.conSusVecinas(paginas))
	corriente, _ := letraCorriente(leidas)
	enlaces := d.EnlacesDelDocumento()
	pedidas := make(map[int]uint64, len(paginas))
	for _, i := range paginas {
		if k := slices.IndexFunc(leidas, func(l *lecturaDePagina) bool { return l.indice == i }); k >= 0 {
			num := leidas[k].pagina.num
			if _, ya := pedidas[num]; !ya {
				pedidas[num] = uint64(1) << uint(len(pedidas))
			}
		}
	}
	arbol := d.leerArbol(pedidas)
	out := make([]PaginaRefluida, 0, len(paginas))
	for _, i := range paginas {
		k := slices.IndexFunc(leidas, func(l *lecturaDePagina) bool { return l.indice == i })
		if k < 0 {
			continue
		}
		l := leidas[k]
		if zs, ok := arbol.piezas(l); ok {
			l.piezas = zs
		}
		r := &refluidor{d: d, l: l, corriente: corriente, enlaces: d.enlacesDeLaPagina(i, enlaces)}
		p := PaginaRefluida{Pagina: i, RTL: l.rtl, Bloques: enSusIndices(r.bloques(l.piezas), "")}
		if len(p.Bloques) == 0 && d.hayDibujos(l) {
			p.Bloques = []BloqueRefluido{{Tipo: etFigura, Caja: enCentesimas(l.pagina.Caja)}}
		}
		out = append(out, p)
	}
	return out
}

// conSusVecinas son esas y las de los lados, que cuentan para saber qué se repite en todas.
func (d *PDFDoc) conSusVecinas(paginas []int) []int {
	leer := map[int]bool{}
	for _, i := range paginas {
		for j := max(0, i-paginasQueRepiten); j <= i+paginasQueRepiten && j < d.NumPaginas(); j++ {
			leer[j] = true
		}
	}
	return ordenadasDe(leer)
}

// hayDibujos dice si en la página hay algún dibujo: un plano sin una letra se enseña entero.
func (d *PDFDoc) hayDibujos(l *lecturaDePagina) bool {
	contenido, err := d.contenidoDePagina(l.pagina)
	return err == nil && len(d.objetosColocados(l.pagina, contenido, l.indice, true)) > 0
}

func ordenadasDe(m map[int]bool) []int {
	out := make([]int, 0, len(m))
	for i := range m {
		out = append(out, i)
	}
	slices.Sort(out)
	return out
}

// enlacesDeLaPagina son los suyos y las direcciones escritas que no llevan ninguno.
func (d *PDFDoc) enlacesDeLaPagina(i int, todos []Enlace) []Enlace {
	var out []Enlace
	for _, e := range todos {
		if e.Pagina == i {
			out = append(out, e)
		}
	}
	return append(out, d.direccionesEscritas([]int{i}, out, plazo{})...)
}

// refluidor pasa a bloques lo que se ha leído de una página.
type refluidor struct {
	d         *PDFDoc
	l         *lecturaDePagina
	corriente float64
	enlaces   []Enlace
}

func (r *refluidor) bloques(zs []*piezaDePagina) []BloqueRefluido {
	out := make([]BloqueRefluido, 0, len(zs))
	for _, z := range zs {
		if z.tipo == etArtefacto || z.tipo == etEnlace {
			continue
		}
		b := BloqueRefluido{Tipo: string(z.tipo), Caja: enCentesimas(r.l.enPagina(z.caja)), Alt: z.alt}
		switch z.tipo {
		case etFigura, etCampo:
		case etAnotacion: // un texto o un sello puesto encima; las notas van en su panel
			if !r.d.puestaEncima(z.annots) {
				continue
			}
			b.Tipo = etFigura
		case etElemento:
			cuerpo := z.hijos[len(z.hijos)-1]
			b.Rotulo = signoQueSeLee(z.texto)
			r.escribir(&b, cuerpo.renglones)
			b.Bloques = r.bloques(cuerpo.hijos)
		case etTabla, etLista, etIndice, etFila:
			b.Bloques = r.bloques(z.hijos)
		default:
			r.escribir(&b, z.renglones)
			b.Bloques = r.bloques(z.hijos)
			if z.filas > 1 {
				b.Filas = z.filas
			}
			if z.columnas > 1 {
				b.Columnas = z.columnas
			}
		}
		if b.Tipo == etParrafo && len(b.Trozos) == 0 && len(b.Bloques) == 0 {
			continue
		}
		out = append(out, b)
	}
	return out
}

// escribir pone en el bloque lo que dicen esos renglones: su signo, si es de una lista, y el
// texto. Si no se sabe qué letras son, lo que se enseña es el dibujo.
func (r *refluidor) escribir(b *BloqueRefluido, rs []*renglonDeTexto) {
	if len(rs) == 0 {
		return
	}
	if b.Tipo == etEntrada { // el título y su página son dos trozos del mismo renglón
		rs = seguidos(rs)
	}
	us, _ := (&bloqueDeTexto{renglones: rs}).unidades()
	conPagina := reEntradaDeIndice.MatchString(textoDeUnidades(us))
	if b.Tipo == etParrafo && conPagina {
		b.Tipo = etEntrada
	}
	ilegibles := 0
	for _, u := range us {
		if string(u.r) == letraIlegible {
			ilegibles++
		}
	}
	if float64(ilegibles) > letrasIlegibles*float64(len(us)) {
		b.Tipo, b.Caja = etFigura, enCentesimas(r.l.enPagina(cajaDeRenglones(r.l, rs)))
		return
	}
	if b.Tipo == etElemento && b.Rotulo == "" {
		n := delSigno(rs[0], us)
		b.Rotulo = signoQueSeLee(textoDeUnidades(us[:n]))
		us = us[n:]
	}
	b.Trozos = r.trozos(rs, enSuOrden(rs, us))
	if (b.Tipo == etEntrada || conPagina) && len(b.Trozos) > 0 {
		apartarLaPagina(b.Trozos)
	}
	if e := estiloDominante(rs[0].letras); e != nil && r.corriente > 0 {
		if t := math.Round(e.em()/r.corriente*100) / 100; math.Abs(t-1) > 0.05 {
			b.Tam = t
		}
	}
}

// deWingdings son los signos de esa letra que dicen algo: una casilla, con su marca o sin ella.
var deWingdings = map[string]string{"\uf0fc": "✓", "\uf0fb": "✗", "\uf0fe": "☑", "\uf0fd": "☒", "\uf0a8": "□", "\uf06f": "□", "\uf071": "□", "\uf072": "□"}

// signoQueSeLee es el de un elemento de una lista. El de una letra de símbolos no tiene fuera
// de ella letra que le corresponda, y se vería un cuadro vacío.
func signoQueSeLee(s string) string {
	s = strings.Trim(s, anchoCero+" \t")
	if s != "" && strings.TrimFunc(s, func(r rune) bool { return unicode.Is(unicode.Co, r) }) == "" {
		return cmp.Or(deWingdings[s], "•")
	}
	return s
}

// enSusIndices reúne las entradas de un índice que no van en uno, porque su autor las etiquetó
// como párrafos.
func enSusIndices(bs []BloqueRefluido, de string) []BloqueRefluido {
	out := bs[:0]
	for _, b := range bs {
		b.Bloques = enSusIndices(b.Bloques, b.Tipo)
		if b.Tipo != etEntrada || de == etIndice {
			out = append(out, b)
			continue
		}
		if n := len(out); n > 0 && out[n-1].Tipo == etIndice {
			out[n-1].Bloques = append(out[n-1].Bloques, b)
			out[n-1].Caja = cajaQueJunta(out[n-1].Caja, b.Caja)
			continue
		}
		out = append(out, BloqueRefluido{Tipo: etIndice, Caja: b.Caja, Bloques: []BloqueRefluido{b}})
	}
	return out
}

// delSigno es cuántos caracteres ocupa el signo o el número de un elemento de una lista.
func delSigno(r *renglonDeTexto, us []unidad) int {
	if trasElPunto(r) > 0 {
		return max(0, slices.IndexFunc(us, func(u unidad) bool { return u.r == ' ' || u.r == '\t' }))
	}
	if len(us) > 1 && strings.ContainsRune(puntosDeLista, us[0].r) { // va pegado al texto
		return 1
	}
	return 0
}

// apartarLaPagina cambia los puntos que llevan a la página de una entrada del índice por un
// tabulador, que cada pantalla deja del ancho que tenga.
func apartarLaPagina(ts []TrozoRefluido) {
	n := len(ts) - 1
	i := strings.LastIndexAny(ts[n].Texto, guiasDeIndice)
	pagina := ts[n].Texto[i+1:]
	if i < 0 && n == 0 || !reNumeroDePagina.MatchString(pagina) {
		return
	}
	ts[n].Texto = strings.TrimRight(ts[n].Texto[:i+1], guiasDeIndice)
	if ts[n].Texto == "" && n > 0 {
		ts[n-1].Texto = strings.TrimRight(ts[n-1].Texto, guiasDeIndice)
	}
	ts[n].Texto += "\t" + pagina
}

// seguidos son esos renglones sin que acabe ninguna línea entre uno y otro.
func seguidos(rs []*renglonDeTexto) []*renglonDeTexto {
	out := slices.Clone(rs)
	for i, r := range rs[:len(rs)-1] {
		if r.sigue == saltoDuro {
			otro := *r
			otro.sigue = comoSeUnen(r, rs[i+1])
			out[i] = &otro
		}
	}
	return out
}

func comoSeUnen(r, s *renglonDeTexto) salto {
	if acabaEnGuion(textoDeLetras(r.letras), textoDeLetras(s.letras)) {
		return saltoGuion
	}
	return saltoSuave
}

// puestaEncima dice si es una anotación con algo que leer en la propia hoja.
func (d *PDFDoc) puestaEncima(refs []pdfRef) bool {
	return slices.ContainsFunc(refs, func(r pdfRef) bool {
		ad, _ := d.resolver(r).(pdfDict)
		clase, _ := d.resolver(ad["Subtype"]).(pdfName)
		return clase == "FreeText" || clase == "Stamp" || clase == "Ink"
	})
}

func cajaDeRenglones(l *lecturaDePagina, rs []*renglonDeTexto) [4]float64 {
	c := cajaDePuntos(nil)
	for _, r := range rs {
		c = cajaQueJunta(c, l.enSusEjes(r.esquinas()))
	}
	return c
}

// letraLeida es una del párrafo, en el orden en que se lee: su sitio en el renglón, o -1 si es
// el espacio que lo une con el siguiente.
type letraLeida struct {
	texto          string
	renglon, letra int
}

// enSuOrden junta los caracteres de cada letra y pone los de un renglón de derecha a izquierda
// en el orden en que se leen: en la página están como se ven.
func enSuOrden(rs []*renglonDeTexto, us []unidad) []letraLeida {
	out := make([]letraLeida, 0, len(us))
	for i := 0; i < len(us); {
		renglon, ini := us[i].renglon, len(out)
		for ; i < len(us) && us[i].renglon == renglon && us[i].letra >= 0; i++ {
			if us[i].parte > 0 && len(out) > ini {
				out[len(out)-1].texto += string(us[i].r)
				continue
			}
			out = append(out, letraLeida{string(us[i].r), renglon, us[i].letra})
		}
		deDerechaAIzquierda(rs[renglon], out[ini:])
		for ; i < len(us) && us[i].renglon == renglon && us[i].letra < 0; i++ {
			out = append(out, letraLeida{string(us[i].r), renglon, -1})
		}
	}
	return out
}

func deDerechaAIzquierda(r *renglonDeTexto, ls []letraLeida) {
	if !slices.ContainsFunc(ls, func(l letraLeida) bool { return strings.ContainsFunc(l.texto, esRTL) }) {
		return
	}
	medios := r.medios()
	// Una marca combinante suelta (p. ej. niqqud/harakat de otro color) hereda el
	// sitio de su letra base para que ordenar por el medio no la salte delante.
	sitios := make([]float64, len(ls))
	for i, l := range ls {
		sitios[i] = medios[l.letra]
		if first, _ := utf8.DecodeRuneInString(l.texto); esMarca(first) && i > 0 {
			sitios[i] = sitios[i-1]
		}
	}
	ordenVis := make([]int, len(ls))
	for i := range ordenVis {
		ordenVis[i] = i
	}
	slices.SortStableFunc(ordenVis, func(a, b int) int { return cmp.Compare(sitios[a], sitios[b]) })
	ordenadas := make([]letraLeida, len(ls))
	clases := make([]rune, len(ls))
	for i, k := range ordenVis {
		ordenadas[i] = ls[k]
		ordenadas[i].texto = textoDeGlifo(ordenadas[i].texto, true) // una ligadura, como «لا»
		clases[i], _ = utf8.DecodeRuneInString(ordenadas[i].texto)
	}
	orden, espejada := ordenBidi(clases)
	comoSeLeen := parentesisComoSeLeen(clases)
	for k, i := range orden {
		ls[k] = ordenadas[i]
		if par, ok := espejo[clases[i]]; ok && espejada[i] && !comoSeLeen {
			ls[k].texto = string(par)
		}
	}
}

// parentesisComoSeLeen dice si los de un renglón de derecha a izquierda ya vienen por lo que
// son y no por cómo se ven, como los escribe LibreOffice: en la página, el que cierra va antes.
func parentesisComoSeLeen(vistas []rune) bool {
	for _, abre := range "([{<«" {
		if i := slices.Index(vistas, espejo[abre]); i >= 0 && slices.Contains(vistas[i:], abre) && !slices.Contains(vistas[:i], abre) {
			return true
		}
	}
	return false
}

// trozos junta las letras seguidas que van igual.
func (r *refluidor) trozos(rs []*renglonDeTexto, ls []letraLeida) []TrozoRefluido {
	medios := make([][]float64, len(rs))
	out := juntarLetras(ls, func(l letraLeida) TrozoRefluido {
		renglon := rs[l.renglon]
		t := renglon.comoVa(l.letra)
		if len(r.enlaces) > 0 {
			if medios[l.renglon] == nil {
				medios[l.renglon] = renglon.medios()
			}
			t.Enlace = r.enlaceEn(renglon, medios[l.renglon][l.letra])
		}
		return t
	}, TrozoRefluido.vaComo, func(t *TrozoRefluido) (*string, bool) { return &t.Texto, t.Enlace != nil })
	if n := len(out); n > 0 {
		out[n-1].Texto = strings.TrimRight(out[n-1].Texto, " \n")
	}
	return out
}

// comoSeVeEscrita: un guion opcional que está pintado es un guion, y fuera del PDF no se vería.
var comoSeVeEscrita = strings.NewReplacer(letraIlegible, string(unicode.ReplacementChar), "\u00AD", "-")

// juntarLetras hace trozos de las letras seguidas que van igual. Los espacios van con lo de
// delante, salvo que sea un enlace o vaya subrayado: suyo da el texto de un trozo y si lo es.
func juntarLetras[T any](ls []letraLeida, como func(letraLeida) T, igual func(a, b T) bool, suyo func(*T) (texto *string, aparte bool)) []T {
	var out []T
	var b strings.Builder
	cerrar := func() {
		if n := len(out); n > 0 {
			texto, _ := suyo(&out[n-1])
			*texto = sinFormasDePresentacion(b.String())
		}
		b.Reset()
	}
	for _, l := range ls {
		if l.texto == "\n" || l.texto == " " || l.texto == "\t" {
			switch s := b.String(); {
			case l.texto == "\n":
				b.Reset()
				b.WriteString(strings.TrimRight(s, " ") + "\n")
			case s != "" && !strings.HasSuffix(s, " ") && !strings.HasSuffix(s, "\n"):
				b.WriteByte(' ')
			}
			continue
		}
		t := como(l)
		if n := len(out); n == 0 || !igual(out[n-1], t) {
			cerrar()
			if n > 0 {
				if texto, aparte := suyo(&out[n-1]); aparte && strings.HasSuffix(*texto, " ") {
					*texto = strings.TrimSuffix(*texto, " ")
					b.WriteByte(' ')
				}
			}
			out = append(out, t)
		}
		b.WriteString(comoSeVeEscrita.Replace(l.texto))
	}
	cerrar()
	return out
}

// comoVa es la letra de ese sitio del renglón, sin su texto.
func (r *renglonDeTexto) comoVa(letra int) TrozoRefluido {
	l := r.letras[letra]
	e := l.estilo
	t := TrozoRefluido{Negrita: e.fuente.negrita, Cursiva: e.fuente.italica, AnchoFijo: e.fuente.deAnchoFijo}
	if sube := l.base + e.ts*e.lin[3]; math.Abs(sube) > 0.1*r.em && e.em() < 0.9*r.em {
		t.Sube = 1
		if sube < 0 {
			t.Sube = -1
		}
	}
	return t
}

func (t TrozoRefluido) vaComo(o TrozoRefluido) bool {
	mismo := t.Enlace == o.Enlace || t.Enlace != nil && o.Enlace != nil && *t.Enlace == *o.Enlace
	t.Texto, t.Enlace, o.Enlace = "", nil, nil
	return mismo && t == o
}

// medios es dónde está el medio de cada letra, a lo largo del renglón.
func (r *renglonDeTexto) medios() []float64 {
	out := make([]float64, len(r.letras))
	en := r.a
	for i, l := range r.letras {
		out[i] = en + l.ancho/2
		en += l.ancho + l.tras
	}
	return out
}

// enlaceEn es el que se pulsa en ese sitio del renglón, o nil.
func (r *refluidor) enlaceEn(renglon *renglonDeTexto, a float64) *AdondeLleva {
	x0 := renglon.ops[0]
	x, y := aLaPagina(x0.cx, x0.sy, a, renglon.b+0.3*renglon.em)
	for i := len(r.enlaces) - 1; i >= 0; i-- {
		e := r.enlaces[i]
		if x >= e.Rect[0] && x <= e.Rect[2] && y >= e.Rect[1] && y <= e.Rect[3] {
			return &AdondeLleva{URL: e.URL, Destino: e.Destino}
		}
	}
	return nil
}

func enCentesimas(c [4]float64) [4]float64 {
	if math.IsNaN(c[0] + c[1] + c[2] + c[3]) {
		return [4]float64{} // la de una celda sin nada
	}
	for i, v := range c {
		c[i] = math.Round(v*100) / 100
	}
	return c
}

// --- Por las etiquetas --------------------------------------------------------------

// paginaOtra marca en la máscara de bits que un elemento tiene contenido en otra
// página distinta de las pedidas (para distinguir una celda vacía de verdad).
const paginaOtra uint64 = 1 << 63

// arbolRefluido es el árbol de etiquetas visto desde las páginas.
type arbolRefluido struct {
	d       *PDFDoc
	raiz    *elementoLeido
	marcas  map[marcaDeContenido]bool
	figuras map[marcaDeContenido]bool // las que su autor dice que son de una
	adornos map[marcaDeContenido]bool // y las de lo que no se lee
	// pedidas da el bit de cada objeto de página solicitado; paginas, la máscara
	// de en cuáles (o paginaOtra) hay algo de cada elemento.
	pedidas map[int]uint64
	paginas map[*elementoLeido]uint64
}

// leerArbol lo lee, o da nil si el documento no lo tiene.
func (d *PDFDoc) leerArbol(pedidas map[int]uint64) *arbolRefluido {
	raiz := d.estructura()
	if raiz == nil {
		return nil
	}
	a := &arbolRefluido{
		d: d, raiz: raiz, pedidas: pedidas,
		marcas: map[marcaDeContenido]bool{}, figuras: map[marcaDeContenido]bool{}, adornos: map[marcaDeContenido]bool{},
		paginas: map[*elementoLeido]uint64{},
	}
	a.apuntar(raiz, false)
	return a
}

func (a *arbolRefluido) apuntar(e *elementoLeido, enFigura bool) uint64 {
	var en uint64
	enFigura = enFigura || e.tipo == etFigura || e.tipo == "Formula"
	for _, h := range e.hijos {
		switch {
		case h.elemento != nil:
			en |= a.apuntar(h.elemento, enFigura)
		default:
			if bit := a.pedidas[h.pagina]; bit != 0 {
				en |= bit
			} else {
				en |= paginaOtra
			}
			switch {
			case h.objeto != 0:
			case e.tipo == etArtefacto:
				a.adornos[h.marca()] = true
			default:
				a.marcas[h.marca()] = true
				a.figuras[h.marca()] = a.figuras[h.marca()] || enFigura
			}
		}
	}
	a.paginas[e] = en
	return en
}

// piezas son las piezas de una página según el árbol, y si vale: si está en él casi
// todo lo que se lee en ella.
func (a *arbolRefluido) piezas(l *lecturaDePagina) ([]*piezaDePagina, bool) {
	if a == nil || a.paginas[a.raiz]&a.pedidas[l.pagina.num] == 0 {
		return nil, false
	}
	contenido, err := a.d.contenidoDePagina(l.pagina)
	if err != nil {
		return nil, false
	}
	de, _ := a.d.marcasDePagina(l.pagina, contenido)
	h := &hojaEtiquetada{a: a, l: l, textos: map[marcaDeContenido][]*textoMostrado{}, cajas: map[marcaDeContenido][4]float64{}, imagenes: map[marcaDeContenido]bool{}}
	h.lasNuestras(de)
	if !h.repartir(de, contenido) {
		return nil, false
	}
	for _, o := range a.d.objetosColocados(l.pagina, contenido, l.indice, true) {
		if m, ok := de[o.ID]; ok {
			h.imagenes[m] = h.imagenes[m] || o.Tipo == ""
			c, hay := h.cajas[m]
			if !hay {
				c = cajaDePuntos(nil)
			}
			h.cajas[m] = cajaQueJunta(c, l.cajaEnSusEjes(o.Rect))
		}
	}
	h.annots = slices.Clone(l.annots)
	hoja := &lecturaDePagina{cx: l.cx, sy: l.sy, rtl: l.rtl, ancho: l.ancho, piezas: h.hijos(a.raiz)}
	for _, x := range h.annots { // las que se pusieron después de etiquetarlo
		if x.tipo != etEnlace {
			hoja.colocar(x.pieza())
		}
	}
	for _, z := range h.sueltas {
		hoja.colocar(z)
	}
	// El fondo de una hoja en la que hay algo más que leer no se enseña.
	if slices.ContainsFunc(hoja.piezas, func(z *piezaDePagina) bool { return z.tipo != etFigura }) {
		hoja.piezas = slices.DeleteFunc(hoja.piezas, func(z *piezaDePagina) bool { return z.tipo == etFigura && l.casiTodaLaHoja(z.caja) })
	}
	return hoja.piezas, len(hoja.piezas) > 0
}

// hojaEtiquetada junta lo que hay en cada marca de una página.
type hojaEtiquetada struct {
	a      *arbolRefluido
	l      *lecturaDePagina
	textos map[marcaDeContenido][]*textoMostrado
	// cajas es lo que ocupa lo que no es texto, e imagenes, si hay alguna.
	cajas    map[marcaDeContenido][4]float64
	imagenes map[marcaDeContenido]bool
	annots   []anotacionQueSeLee // las que aún no han salido
	// sueltas son las figuras que vemos nosotros y no han salido, y graficos, las que tienen
	// algo en esa marca.
	sueltas  []*piezaDePagina
	graficos map[marcaDeContenido]*piezaDePagina
	// vistas son las marcas con algo que también a nosotros nos parece una figura, y repetidas,
	// las que tienen lo que está igual en cada página.
	vistas, repetidas map[marcaDeContenido]bool
}

// repartir deja cada texto en su marca. Falso si el autor dejó sin marcar bastante de lo que se
// lee.
func (h *hojaEtiquetada) repartir(de map[string]marcaDeContenido, contenido []byte) bool {
	fuera := h.a.d.artefactosDe(h.l.pagina, contenido)
	todas, suyas := 0, 0
	for _, x := range h.a.d.textosQueSeLeen(h.l.pagina, contenido, nil) {
		m, marcado := de[x.id()]
		if enAlguno(fuera, x.id()) || marcado && h.a.adornos[m] && !h.a.marcas[m] {
			continue
		}
		x.grupo = ""
		todas += len(x.letras)
		if !marcado || !h.a.marcas[m] {
			continue
		}
		suyas += len(x.letras)
		if h.graficos[m] == nil || !slices.Contains(h.graficos[m].ops, x.id()) {
			h.textos[m] = append(h.textos[m], x)
		}
	}
	return float64(suyas) >= loQueMarcan*float64(todas)
}

// lasNuestras aparta las figuras que hay en la página y su autor no etiquetó: los gráficos en
// los que solo marcó sus cifras, que salen en el sitio de la primera, y lo que dejó sin marcar.
func (h *hojaEtiquetada) lasNuestras(de map[string]marcaDeContenido) {
	h.graficos = map[marcaDeContenido]*piezaDePagina{}
	h.vistas, h.repetidas = map[marcaDeContenido]bool{}, map[marcaDeContenido]bool{}
	for _, z := range h.l.piezas {
		if z.huella != 0 {
			en := h.repetidas
			if z.tipo == etFigura {
				en = h.vistas
			}
			for _, op := range z.ops {
				if m, ok := de[op]; ok {
					en[m] = true
				}
			}
		}
		if z.tipo != etFigura {
			continue
		}
		var suyas []marcaDeContenido
		for _, op := range z.ops {
			if m, ok := de[op]; ok && h.a.marcas[m] {
				suyas = append(suyas, m)
			}
		}
		if len(suyas) > 0 && !z.conEjes || slices.ContainsFunc(suyas, func(m marcaDeContenido) bool { return h.a.figuras[m] }) {
			continue
		}
		h.sueltas = append(h.sueltas, z)
		for _, m := range suyas {
			h.graficos[m] = z
		}
	}
}

// salir da el gráfico, la primera vez que se llega a algo suyo.
func (h *hojaEtiquetada) salir(z *piezaDePagina) []*piezaDePagina {
	i := slices.Index(h.sueltas, z)
	if i < 0 {
		return nil
	}
	h.sueltas = slices.Delete(h.sueltas, i, i+1)
	return []*piezaDePagina{z}
}

// anotacion saca la de ese objeto.
func (h *hojaEtiquetada) anotacion(objeto int) (x anotacionQueSeLee, ok bool) {
	i := slices.IndexFunc(h.annots, func(a anotacionQueSeLee) bool { return a.ref.Num == objeto })
	if i < 0 {
		return x, false
	}
	x = h.annots[i]
	h.annots = slices.Delete(h.annots, i, i+1)
	return x, true
}

// deTexto son los elementos que van dentro de un párrafo.
var deTexto = map[pdfName]bool{
	"Span": true, "Quote": true, "Reference": true, "BibEntry": true, "Code": true, "Em": true, "Strong": true, "Sub": true,
	etEnlace: true, etRotulo: true, "Ruby": true, "RB": true, "RT": true, "RP": true, "Warichu": true, "WT": true, "WP": true,
}

// hijos son las piezas de lo que cuelga de un elemento, en su orden. Lo que va dentro de un
// párrafo y está suelto se junta en uno.
func (h *hojaEtiquetada) hijos(e *elementoLeido) []*piezaDePagina {
	var out []*piezaDePagina
	var sueltos []hijoLeido
	cerrar := func() {
		out = append(out, h.parrafo(sueltos)...)
		sueltos = nil
	}
	for _, k := range e.hijos {
		if k.elemento == nil && k.objeto == 0 || k.elemento != nil && deTexto[k.elemento.tipo] {
			sueltos = append(sueltos, k)
			continue
		}
		if k.elemento == nil {
			if x, ok := h.anotacion(k.objeto); ok && x.tipo != etEnlace {
				cerrar()
				out = append(out, x.pieza())
			}
			continue
		}
		cerrar()
		out = append(out, h.elemento(k.elemento)...)
	}
	cerrar()
	return out
}

func (h *hojaEtiquetada) elemento(e *elementoLeido) []*piezaDePagina {
	// Una celda vacía no está en ninguna, y sin ella las demás se corren.
	vacia := (e.tipo == etCelda || e.tipo == etCabecera) && h.a.paginas[e] == 0
	if h.a.paginas[e]&h.a.pedidas[h.l.pagina.num] == 0 && !vacia || e.tipo == etArtefacto {
		return nil
	}
	hijos := func(tipo pdfName) []*piezaDePagina {
		z := &piezaDePagina{tipo: tipo, caja: cajaDePuntos(nil), hijos: h.hijos(e)}
		for _, x := range z.hijos {
			z.caja = cajaQueJunta(z.caja, x.caja)
		}
		if len(z.hijos) == 0 && tipo != etCelda && tipo != etCabecera {
			return nil
		}
		return []*piezaDePagina{z}
	}
	switch e.tipo {
	case etFigura, "Formula":
		return h.figura(e)
	case etTabla, etFila, etLista, etIndice:
		return hijos(e.tipo)
	case etCelda, etCabecera:
		z := hijos(e.tipo)[0]
		z.columnas, z.filas = h.a.d.loQueOcupa(e)
		z.subirElUnico()
		return []*piezaDePagina{z}
	case etElemento:
		return h.elementoDeLista(e)
	case etCampo:
		if zs := h.hijos(e); len(zs) > 0 {
			return zs
		}
		return h.figura(e)
	}
	tipo := tipoDeBloqueRefluido(e.tipo)
	zs := h.hijos(e)
	for _, z := range zs {
		if z.tipo == etParrafo {
			z.tipo = tipo
		}
	}
	return zs
}

func tipoDeBloqueRefluido(t pdfName) pdfName {
	if nivelDeTitulo(t) > 0 || t == etEntrada || t == etPie {
		return t
	}
	return etParrafo
}

// subirElUnico deja en la pieza el texto de su único párrafo.
func (z *piezaDePagina) subirElUnico() {
	if len(z.hijos) > 0 && z.hijos[0].tipo == etParrafo && (len(z.hijos) == 1 || z.tipo == etCuerpo) {
		z.renglones, z.hijos = z.hijos[0].renglones, append(z.hijos[0].hijos, z.hijos[1:]...)
	}
}

func (h *hojaEtiquetada) elementoDeLista(e *elementoLeido) []*piezaDePagina {
	z := &piezaDePagina{tipo: etElemento, caja: cajaDePuntos(nil)}
	cuerpo := &piezaDePagina{tipo: etCuerpo}
	resto := &elementoLeido{num: e.num, dict: e.dict, tipo: e.tipo}
	for _, k := range e.hijos {
		if k.elemento == nil || k.elemento.tipo != etRotulo {
			resto.hijos = append(resto.hijos, k)
			continue
		}
		for _, x := range h.parrafo([]hijoLeido{k}) {
			z.caja = cajaQueJunta(z.caja, x.caja)
			for _, r := range x.renglones {
				z.texto = strings.TrimSpace(z.texto + " " + strings.TrimSpace(textoDeLetras(r.letras)))
			}
		}
	}
	cuerpo.hijos = h.hijos(resto)
	if len(cuerpo.hijos) == 0 && z.texto == "" {
		return nil
	}
	for _, x := range cuerpo.hijos {
		z.caja = cajaQueJunta(z.caja, x.caja)
	}
	cuerpo.subirElUnico()
	z.hijos = []*piezaDePagina{cuerpo}
	return []*piezaDePagina{z}
}

// parrafo junta en uno el texto de esas marcas y elementos, con las imágenes que lleve.
func (h *hojaEtiquetada) parrafo(ks []hijoLeido) []*piezaDePagina {
	z := &piezaDePagina{tipo: etParrafo, caja: cajaDePuntos(nil)}
	var ts []*textoMostrado
	var juntar func(ks []hijoLeido)
	juntar = func(ks []hijoLeido) {
		for _, k := range ks {
			switch {
			case k.elemento != nil && deTexto[k.elemento.tipo]:
				juntar(k.elemento.hijos)
			case k.elemento != nil:
				z.hijos = append(z.hijos, h.elemento(k.elemento)...)
			case k.objeto != 0:
				if x, ok := h.anotacion(k.objeto); ok && x.tipo != etEnlace {
					z.hijos = append(z.hijos, x.pieza())
				}
			default:
				m := k.marca()
				ts = append(ts, h.textos[m]...)
				z.hijos = append(z.hijos, h.salir(h.graficos[m])...)
				if c, ok := h.cajas[m]; ok && h.imagenes[m] && min(c[2]-c[0], c[3]-c[1]) >= ladoMinimoDeFigura {
					z.hijos = append(z.hijos, &piezaDePagina{tipo: etFigura, caja: c})
				}
				delete(h.textos, m) // si dos elementos la reclaman, se lee una vez
				delete(h.imagenes, m)
			}
		}
	}
	juntar(ks)
	if len(ts) == 0 {
		return z.hijos
	}
	z.renglones = enUnParrafo(ts)
	z.caja = cajaDeRenglones(h.l, z.renglones)
	return []*piezaDePagina{z}
}

// enUnParrafo son los renglones de esos textos, que su autor dice que son uno. Dentro de un
// bloque se acaba la línea donde parece que la acabó.
func enUnParrafo(ts []*textoMostrado) []*renglonDeTexto {
	donde := make(map[*textoMostrado]int, len(ts))
	for i, x := range ts {
		donde[x] = i
	}
	primero := func(b *bloqueDeTexto) int {
		n := len(ts)
		for _, r := range b.renglones {
			for _, x := range r.ops {
				if i, ok := donde[x]; ok {
					n = min(n, i)
				}
			}
		}
		return n
	}
	bloques := enBloques(enRenglones(ts))
	slices.SortStableFunc(bloques, func(a, b *bloqueDeTexto) int { return cmp.Compare(primero(a), primero(b)) })
	var out []*renglonDeTexto
	for _, b := range bloques {
		if n := len(out); n > 0 {
			out[n-1].sigue = comoSeUnen(out[n-1], b.renglones[0])
		}
		out = append(out, b.renglones...)
	}
	return out
}

// esAdorno dice si una figura de la que su autor no dice nada no hay que leerla: está igual en
// cada página, o son unos trazos detrás de un texto que ya se lee.
func (h *hojaEtiquetada) esAdorno(suyas []marcaDeContenido, caja [4]float64) bool {
	en := func(m map[marcaDeContenido]bool) func(marcaDeContenido) bool {
		return func(k marcaDeContenido) bool { return m[k] }
	}
	switch {
	case len(suyas) == 0:
		return false
	case !slices.ContainsFunc(suyas, func(k marcaDeContenido) bool { return !h.repetidas[k] }):
		return true
	case slices.ContainsFunc(suyas, en(h.imagenes)), slices.ContainsFunc(suyas, en(h.vistas)):
		return false
	}
	escrito := 0.0
	for _, c := range h.l.cajas {
		if suya := cajaComun(caja, c); !cajaVacia(suya) {
			escrito += superficie(suya)
		}
	}
	return escrito >= letrasDeUnFondo*superficie(caja)
}

// figura es lo que hay que enseñar de una imagen, una fórmula o un campo.
func (h *hojaEtiquetada) figura(e *elementoLeido) []*piezaDePagina {
	z := &piezaDePagina{tipo: etFigura, caja: cajaDePuntos(nil)}
	var suyas []marcaDeContenido
	dice := false
	z.alt = strings.TrimSpace(cmp.Or(e.texto(h.a.d, "Alt"), e.texto(h.a.d, "ActualText")))
	e.recorrer(func(y *elementoLeido) {
		for _, k := range y.hijos {
			switch {
			case k.elemento != nil:
			case k.objeto != 0:
				dice = true
				if x, ok := h.anotacion(k.objeto); ok && x.tipo != etEnlace {
					z.caja, z.tipo = cajaQueJunta(z.caja, x.caja), cmp.Or(map[pdfName]pdfName{etCampo: etCampo}[x.tipo], z.tipo)
				}
			default:
				suyas = append(suyas, k.marca())
				dice = dice || len(h.textos[k.marca()]) > 0
				if c, ok := h.cajas[k.marca()]; ok {
					z.caja = cajaQueJunta(z.caja, c)
				}
				for _, x := range h.textos[k.marca()] {
					z.caja = cajaQueJunta(z.caja, h.l.enSusEjes(x.puntas()))
				}
				delete(h.textos, k.marca())
			}
		}
	})
	z.caja = cajaComun(z.caja, h.l.ancho)
	if cajaVacia(z.caja) || z.alt == "" && !dice && h.esAdorno(suyas, z.caja) {
		return nil
	}
	return []*piezaDePagina{z}
}
