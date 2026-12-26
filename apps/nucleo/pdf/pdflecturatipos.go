// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Qué es cada pieza de una página: lo que solo se sabe mirando el documento entero. Un título
// es lo que va más grande que el texto corriente; la cabecera de página, lo que se repite en
// el mismo sitio de todas.

// leerDocumento lee sus páginas y dice qué es cada cosa de ellas. Las que no se pueden leer
// no salen.
func (d *PDFDoc) leerDocumento() []*lecturaDePagina { return d.leerPaginas(d.todas()) }

func (d *PDFDoc) todas() []int {
	out := make([]int, d.NumPaginas())
	for i := range out {
		out[i] = i
	}
	return out
}

// leerPaginas lee solo esas, contadas desde cero.
func (d *PDFDoc) leerPaginas(paginas []int) []*lecturaDePagina {
	out := make([]*lecturaDePagina, 0, len(paginas))
	fuentes := map[string]*fuentePDF{}
	for _, i := range paginas {
		if l, err := d.leerPagina(i, fuentes); err == nil {
			out = append(out, l)
		}
	}
	apartarLoQueSeRepite(out)
	ponerTitulos(out)
	for _, l := range out {
		l.juntarListas()
		l.anotaciones()
	}
	return out
}

// paginasDeUnaVez son las que se tienen leídas a la vez. Las de un documento más largo no caben: se
// leen todas para ver lo que sale de mirarlas juntas, y luego otra vez, de una en una.
const paginasDeUnaVez = 200

// paginasLeidas da las de leerPaginas de una en una.
type paginasLeidas struct {
	d          *PDFDoc
	corriente  float64 // la de letraCorriente
	fuentes    map[string]*fuentePDF
	enteras    map[int]*lecturaDePagina
	decididas  map[int]decididoDePagina
	conTitulos float64 // la de ponerTitulos
}

// decididoDePagina es qué son las piezas de una página: lo que se repite en otras y, ya juntos los
// de varios renglones, los títulos.
type decididoDePagina struct {
	repetidas []repetidaDePagina
	titulos   []pdfName
}

type repetidaDePagina struct {
	tipo  pdfName
	alPie bool
}

func (d *PDFDoc) paginasLeidas(paginas []int, deUnaVez int) *paginasLeidas {
	x := &paginasLeidas{d: d, fuentes: map[string]*fuentePDF{}, enteras: map[int]*lecturaDePagina{}}
	if len(paginas) <= deUnaVez {
		leidas := d.leerPaginas(paginas)
		x.corriente, _ = letraCorriente(leidas)
		for _, l := range leidas {
			x.enteras[l.indice] = l
		}
		return x
	}
	x.decididas = map[int]decididoDePagina{}
	todas := make([]*lecturaDePagina, 0, len(paginas))
	for _, i := range paginas {
		if l, err := d.leerPagina(i, x.fuentes); err == nil {
			todas = append(todas, l.resumida())
		}
	}
	apartarLoQueSeRepite(todas)
	for _, l := range todas {
		var de decididoDePagina
		for _, z := range l.piezas {
			de.repetidas = append(de.repetidas, repetidaDePagina{z.tipo, z.alPie})
		}
		x.decididas[l.indice] = de
	}
	x.conTitulos, _ = letraCorriente(todas)
	ponerTitulos(todas)
	for _, l := range todas {
		de := x.decididas[l.indice]
		for _, z := range l.piezas {
			de.titulos = append(de.titulos, z.tipo)
		}
		x.decididas[l.indice] = de
	}
	x.corriente, _ = letraCorriente(todas)
	return x
}

// pagina es esa, o nil si no se puede leer.
func (x *paginasLeidas) pagina(i int) *lecturaDePagina {
	de, ok := x.decididas[i]
	if !ok {
		return x.enteras[i]
	}
	l, err := x.d.leerPagina(i, x.fuentes)
	if err != nil {
		return nil
	}
	for k, z := range l.piezas[:min(len(l.piezas), len(de.repetidas))] {
		z.tipo, z.alPie = de.repetidas[k].tipo, de.repetidas[k].alPie
	}
	l.juntarTitulos(x.conTitulos)
	for k, z := range l.piezas[:min(len(l.piezas), len(de.titulos))] {
		z.tipo = de.titulos[k]
	}
	l.juntarListas()
	l.anotaciones()
	return l
}

// resumida es la página con lo que se mira de todas a la vez: de los renglones, cuántos son.
func (l *lecturaDePagina) resumida() *lecturaDePagina {
	var resumir func(zs []*piezaDePagina) []*piezaDePagina
	resumir = func(zs []*piezaDePagina) []*piezaDePagina {
		out := make([]*piezaDePagina, 0, len(zs))
		for _, z := range zs {
			out = append(out, &piezaDePagina{
				tipo: z.tipo, caja: z.caja, texto: z.texto, tam: z.tam, negrita: z.negrita, bloque: z.bloque, conPunto: z.conPunto, huella: z.huella,
				ops: slices.Clone(z.ops[:min(1, len(z.ops))]), renglones: make([]*renglonDeTexto, len(z.renglones)), hijos: resumir(z.hijos),
			})
		}
		return out
	}
	return &lecturaDePagina{indice: l.indice, ancho: l.ancho, piezas: resumir(l.piezas)}
}

// --- Cabeceras y pies ---------------------------------------------------------------

const (
	// margenDePagina es la parte de la hoja, arriba y abajo, donde van las cabeceras.
	margenDePagina = 0.15
	// paginasQueRepiten: a partir de cuántas algo que se repite es de la página.
	paginasQueRepiten = 3
	// Lo más que ocupa una cabecera.
	renglonesDeCabecera = 3
	letrasDeCabecera    = 200
)

// sitioDePagina es lo que se compara de una página a otra: qué dice y a qué altura.
type sitioDePagina struct {
	texto string
	y     int
}

const altoDeSitio = 6.0

// apartarLoQueSeRepite marca como adornos las cabeceras, los pies y los números de página: lo
// que está en el mismo sitio del margen en tres páginas o más, solo cambia de cifras —si va en
// letra de título, solo de página— y no tiene texto entre medias y el borde de la hoja.
func apartarLoQueSeRepite(paginas []*lecturaDePagina) {
	corriente, _ := letraCorriente(paginas)
	de := map[sitioDePagina]map[*lecturaDePagina]bool{}
	for _, l := range paginas {
		for _, z := range l.piezas {
			if s, _, ok := l.enElMargen(z, corriente); ok {
				if de[s] == nil {
					de[s] = map[*lecturaDePagina]bool{}
				}
				de[s][l] = true
			}
		}
	}
	for _, l := range paginas {
		l.apartarLasDe(de, corriente)
	}
	apartarLosAdornos(paginas)
}

// apartarLosAdornos hace lo mismo con las figuras: el fondo de una diapositiva o un logotipo,
// que están iguales y en el mismo sitio en tres páginas o más. Si en una no hay otra cosa, se queda.
func apartarLosAdornos(paginas []*lecturaDePagina) {
	en := map[uint64]map[*lecturaDePagina]bool{}
	for _, l := range paginas {
		for _, z := range l.piezas {
			if z.tipo == etFigura {
				if en[z.huella] == nil {
					en[z.huella] = map[*lecturaDePagina]bool{}
				}
				en[z.huella][l] = true
			}
		}
	}
	for _, l := range paginas {
		adorno := func(z *piezaDePagina) bool { return z.tipo == etFigura && len(en[z.huella]) >= paginasQueRepiten }
		if !slices.ContainsFunc(l.piezas, func(z *piezaDePagina) bool { return z.tipo != etArtefacto && !adorno(z) }) {
			continue
		}
		for _, z := range l.piezas {
			if adorno(z) {
				z.tipo = etArtefacto
			}
		}
	}
}

func (l *lecturaDePagina) apartarLasDe(de map[sitioDePagina]map[*lecturaDePagina]bool, corriente float64) {
	var repetidas, otras []*piezaDePagina
	figuras := false
	for _, z := range l.piezas {
		s, alPie, ok := l.enElMargen(z, corriente)
		n := 0
		// Si en otras es el número de la página, también lo es en una que lleva el de antes de
		// quitar o mover hojas.
		for _, texto := range []string{s.texto, sinSuPagina(z.texto, 0)} {
			for d := -1; ok && d <= 1; d++ {
				n = max(n, len(de[sitioDePagina{texto, s.y + d}]))
			}
		}
		if n >= paginasQueRepiten {
			z.alPie = alPie
			repetidas = append(repetidas, z)
		} else if z.tipo != etFigura {
			otras = append(otras, z)
		}
		figuras = figuras || z.tipo == etFigura
	}
	if len(otras) == 0 && !figuras { // no hay nada más que leer
		return
	}
	for _, z := range repetidas {
		if !slices.ContainsFunc(otras, func(o *piezaDePagina) bool {
			return z.alPie && o.caja[1] < z.caja[1]-1 || !z.alPie && o.caja[3] > z.caja[3]+1
		}) {
			z.tipo = etArtefacto
		}
	}
}

// enElMargen dice si la pieza puede ser una cabecera o un pie, y dónde está.
func (l *lecturaDePagina) enElMargen(z *piezaDePagina, corriente float64) (s sitioDePagina, alPie, ok bool) {
	alto := l.ancho[3] - l.ancho[1]
	arriba, abajo := z.caja[1] >= l.ancho[3]-margenDePagina*alto, z.caja[3] <= l.ancho[1]+margenDePagina*alto
	if z.texto == "" || len(z.renglones) > renglonesDeCabecera || utf8.RuneCountInString(z.texto) > letrasDeCabecera || !arriba && !abajo {
		return s, false, false
	}
	texto := sinCifras(z.texto)
	if z.pareceTitulo(corriente, false) { // «Capítulo 2» no es la cabecera de «Capítulo 1»
		texto = sinSuPagina(z.texto, l.indice+1)
	}
	return sitioDePagina{texto, int(math.Round((z.caja[1] - l.ancho[1]) / altoDeSitio))}, abajo, true
}

var rePaginaDeTantas = regexp.MustCompile(`^(\D*)(\d+)(\D+\d+\D*)$`)

// sinSuPagina quita el número de la página del que dice también cuántas hay: «Página 2 de 9».
// Con 0, sea la que sea.
func sinSuPagina(s string, pagina int) string {
	if m := rePaginaDeTantas.FindStringSubmatch(s); len(m) == 4 && (pagina == 0 || m[2] == strconv.Itoa(pagina)) {
		return m[1] + "#" + m[3]
	}
	return s
}

// sinCifras es el texto con cada número cambiado por uno solo.
func sinCifras(s string) string {
	var b strings.Builder
	antes := false
	for _, r := range s {
		cifra := unicode.IsDigit(r)
		switch {
		case !cifra:
			b.WriteRune(r)
		case !antes:
			b.WriteByte('#')
		}
		antes = cifra
	}
	return b.String()
}

// --- Títulos ------------------------------------------------------------------------

const (
	// masQueElTexto es cuánto más grande que el texto corriente va un título.
	masQueElTexto = 1.12
	// letrasDeTitulo y renglonesDeTitulo son lo más que ocupa.
	letrasDeTitulo    = 200
	renglonesDeTitulo = 4
)

// ponerTitulos busca los títulos del documento y su nivel.
func ponerTitulos(paginas []*lecturaDePagina) {
	corriente, cuentaNegrita := letraCorriente(paginas)
	cada := func(ver func(z *piezaDePagina)) {
		for _, l := range paginas {
			for _, z := range l.piezas {
				if z.tipo == etParrafo && z.texto != "" {
					ver(z)
				}
			}
		}
	}
	for _, l := range paginas {
		l.juntarTitulos(corriente)
	}
	var titulos []*piezaDePagina
	tamanos := map[float64]bool{}
	cada(func(z *piezaDePagina) {
		if !z.pareceTitulo(corriente, cuentaNegrita) {
			return
		}
		titulos = append(titulos, z)
		tamanos[z.tamDeTitulo(corriente)] = true
	})
	nivel := map[float64]int{}
	n, ultimo := 0, math.Inf(1)
	for _, tam := range ordenadosAlReves(tamanos) {
		if tam < 0.95*ultimo {
			n, ultimo = min(n+1, maxNivelDeEt), tam
		}
		nivel[tam] = n
	}
	antes := 0
	for _, z := range titulos {
		antes = min(nivel[z.tamDeTitulo(corriente)], antes+1)
		z.tipo = pdfName("H" + strconv.Itoa(antes))
	}
}

// juntarTitulos hace uno del que ocupa varios renglones: van en el mismo bloque, con la misma
// letra, y más grande que la del texto.
func (l *lecturaDePagina) juntarTitulos(corriente float64) {
	var out []*piezaDePagina
	for _, z := range l.piezas {
		if n := len(out); n > 0 && out[n-1].sigueElTitulo(z, corriente) {
			a := out[n-1]
			a.caja, a.orden = cajaQueJunta(a.caja, z.caja), min(a.orden, z.orden)
			a.ops, a.renglones, a.texto = append(a.ops, z.ops...), append(a.renglones, z.renglones...), a.texto+" "+z.texto
			continue
		}
		out = append(out, z)
	}
	l.piezas = out
}

func (z *piezaDePagina) sigueElTitulo(otro *piezaDePagina, corriente float64) bool {
	return z.tipo == etParrafo && otro.tipo == etParrafo && z.bloque == otro.bloque && z.bloque >= 0 && !z.conPunto && !otro.conPunto &&
		z.tam == otro.tam && z.negrita == otro.negrita && z.tam >= masQueElTexto*corriente &&
		len(z.renglones)+len(otro.renglones) <= renglonesDeTitulo &&
		utf8.RuneCountInString(z.texto)+utf8.RuneCountInString(otro.texto) < letrasDeTitulo
}

// letraCorriente es el tamaño en que va casi todo el texto, sin contar la negrita si no va
// todo en ella, y si una negrita distingue algo.
func letraCorriente(paginas []*lecturaDePagina) (tam float64, cuentaNegrita bool) {
	finas, negras := map[float64]int{}, map[float64]int{}
	nFinas, nNegras := 0, 0
	var contar func(zs []*piezaDePagina)
	contar = func(zs []*piezaDePagina) {
		for _, z := range zs {
			if z.tipo == etArtefacto {
				continue
			}
			contar(z.hijos)
			n := utf8.RuneCountInString(z.texto)
			if len(z.ops) == 0 || n == 0 || z.tam == 0 {
				continue
			}
			if z.negrita {
				negras[z.tam] += n
				nNegras += n
			} else {
				finas[z.tam] += n
				nFinas += n
			}
		}
	}
	for _, l := range paginas {
		contar(l.piezas)
	}
	cuentan := finas
	if nFinas*10 < nNegras {
		cuentan = negras
	}
	mas := 0
	for t, n := range cuentan {
		if n > mas || n == mas && t < tam {
			tam, mas = t, n
		}
	}
	return tam, nNegras < 2*nFinas
}

func ordenadosAlReves(m map[float64]bool) []float64 {
	out := make([]float64, 0, len(m))
	for v := range m {
		out = append(out, v)
	}
	slices.SortFunc(out, func(a, b float64) int { return cmp.Compare(b, a) })
	return out
}

// tamDeTitulo: los que solo se distinguen por la negrita van detrás de los más grandes.
func (z *piezaDePagina) tamDeTitulo(corriente float64) float64 {
	if z.tam < masQueElTexto*corriente {
		return corriente
	}
	return z.tam
}

func (z *piezaDePagina) pareceTitulo(corriente float64, cuentaNegrita bool) bool {
	if len(z.renglones) > renglonesDeTitulo || utf8.RuneCountInString(z.texto) > letrasDeTitulo || !strings.ContainsFunc(z.texto, unicode.IsLetter) || reEntradaDeIndice.MatchString(z.texto) {
		return false
	}
	if z.tam >= masQueElTexto*corriente {
		return true
	}
	ult, _ := utf8.DecodeLastRuneInString(z.texto)
	return cuentaNegrita && z.negrita && z.tam >= 0.95*corriente && len(z.renglones) <= 2 && !strings.ContainsRune(".,;:", ult)
}

// --- Listas -------------------------------------------------------------------------

// juntarListas reúne los elementos seguidos en su lista, con lo que cuelga de cada uno.
func (l *lecturaDePagina) juntarListas() {
	var out []*piezaDePagina
	var lista *piezaDePagina
	for i, z := range l.piezas {
		if z.tipo != etParrafo || !z.conPunto || lista == nil && z.signoDudoso() && !sigueLaLista(l.piezas[i+1:]) {
			if z.tipo != etArtefacto {
				lista = nil
			}
			out = append(out, z)
			continue
		}
		if lista == nil {
			lista = &piezaDePagina{tipo: etLista, caja: cajaDePuntos(nil)}
			out = append(out, lista)
		}
		lista.caja = cajaQueJunta(lista.caja, z.caja)
		lista.hijos = append(lista.hijos, z.elementoDeLista())
	}
	l.piezas = out
}

// signoDudoso: uno solo no hace una lista. Una letra que no se sabe cuál es puede ser un «©», y
// un número con puntos por dentro («3.1», «D.3.4»), el de un apartado o una clave.
func (z *piezaDePagina) signoDudoso() bool {
	signo, _, _ := strings.Cut(strings.Join(strings.Fields(z.texto), " "), " ")
	return signo == letraIlegible || strings.Contains(strings.TrimRight(signo, ".)"), ".")
}

// sigueLaLista dice si lo siguiente que se lee es otro elemento.
func sigueLaLista(zs []*piezaDePagina) bool {
	i := slices.IndexFunc(zs, func(z *piezaDePagina) bool { return z.tipo != etArtefacto })
	return i >= 0 && zs[i].tipo == etParrafo && zs[i].conPunto
}

// elementoDeLista parte el párrafo en su signo y lo que dice. Si van en el mismo operador no
// se pueden separar, y todo es lo que dice.
func (z *piezaDePagina) elementoDeLista() *piezaDePagina {
	cuerpo := *z
	cuerpo.tipo, cuerpo.ops = etCuerpo, z.ops[z.punto:]
	e := &piezaDePagina{tipo: etElemento, caja: z.caja}
	if z.punto > 0 {
		e.hijos = append(e.hijos, &piezaDePagina{tipo: etRotulo, caja: z.caja, ops: z.ops[:z.punto]})
	}
	e.hijos = append(e.hijos, &cuerpo)
	return e
}

// --- Enlaces, campos y comentarios --------------------------------------------------

// anotacionQueSeLee es una de la página.
type anotacionQueSeLee struct {
	ref  pdfRef
	tipo pdfName
	caja [4]float64
}

const (
	anotOculta      = 1 << 1
	maxAnotsQueLeer = 20000
)

func (a anotacionQueSeLee) pieza() *piezaDePagina {
	return &piezaDePagina{tipo: a.tipo, caja: a.caja, annots: []pdfRef{a.ref}, bloque: -1, orden: math.MaxInt}
}

// anotacionesQueSeLeen son las que alguien puede leer o usar.
func (d *PDFDoc) anotacionesQueSeLeen(p PDFPagina) []anotacionQueSeLee {
	lista, _ := d.resolver(p.dict["Annots"]).(pdfArray)
	var out []anotacionQueSeLee
	for _, x := range lista[:min(len(lista), maxAnotsQueLeer)] {
		ref, _ := x.(pdfRef)
		ad, ok := d.resolver(x).(pdfDict)
		if !ok || ref.Num == 0 {
			continue
		}
		marcas, _ := comoEntero(d.resolver(ad["F"]))
		clase, _ := d.resolver(ad["Subtype"]).(pdfName)
		caja, bien := d.rectDeAnotacion(ad)
		if marcas&anotOculta != 0 || !bien || cajaVacia(cajaComun(caja, p.Caja)) || clase == "Popup" || clase == "PrinterMark" || clase == "TrapNet" {
			continue
		}
		tipo := pdfName(etAnotacion)
		switch clase {
		case "Link":
			tipo = etEnlace
		case "Widget":
			tipo = etCampo
		}
		out = append(out, anotacionQueSeLee{ref: ref, tipo: tipo, caja: caja})
	}
	return out
}

// anotaciones pone cada una donde se lee: un enlace, con el texto que lo lleva; un campo y un
// comentario, en su sitio de la página.
func (l *lecturaDePagina) anotaciones() {
	for _, a := range l.annots {
		z := a.pieza()
		if a.tipo == etEnlace && l.enlazarTexto(z) {
			continue
		}
		l.colocar(z)
	}
}

// enlazarTexto cuelga el enlace de la pieza con texto que tapa, y le da los operadores que
// caen enteros en él.
func (l *lecturaDePagina) enlazarTexto(z *piezaDePagina) bool {
	var dueno *piezaDePagina
	mejor := 0.0
	var mirar func(p *piezaDePagina)
	mirar = func(p *piezaDePagina) {
		for _, h := range p.hijos {
			mirar(h)
		}
		if p.tipo == etArtefacto || p.tipo == etEnlace || p.tipo == etFigura || len(p.ops) == 0 {
			return
		}
		area := 0.0
		for _, op := range p.ops {
			c := cajaComun(l.cajas[op], z.caja)
			if !cajaVacia(c) {
				area += (c[2] - c[0]) * (c[3] - c[1])
			}
		}
		if area > mejor {
			mejor, dueno = area, p
		}
	}
	for _, p := range l.piezas {
		mirar(p)
	}
	if dueno == nil {
		return false
	}
	z.lugar = len(dueno.ops)
	for i, op := range dueno.ops {
		c := l.cajas[op]
		medio := (c[1] + c[3]) / 2
		if medio < z.caja[1] || medio > z.caja[3] {
			continue
		}
		switch {
		case c[0] >= z.caja[0]-1 && c[2] <= z.caja[2]+1:
			z.ops = append(z.ops, op)
			z.lugar = min(z.lugar, i)
		case c[0] < z.caja[2] && c[2] > z.caja[0] && len(z.ops) == 0:
			z.lugar = min(z.lugar, i+1)
		}
	}
	dueno.hijos = append(dueno.hijos, z)
	return true
}

// colocar pone una pieza sin texto en su sitio: detrás de lo que tiene a su izquierda en el
// mismo renglón, y delante de lo que empieza debajo.
func (l *lecturaDePagina) colocar(z *piezaDePagina) {
	if c := l.celdaDe(z); c != nil {
		c.hijos = append(c.hijos, z)
		return
	}
	medio := (z.caja[1] + z.caja[3]) / 2
	tras, delante := -1, len(l.piezas)
	for i, p := range l.piezas {
		if p.tipo == etArtefacto {
			continue
		}
		alLado := p.caja[1] < medio && p.caja[3] > medio
		switch {
		case alLado && (p.caja[0] < z.caja[0]) != l.rtl:
			tras = i
		case !alLado && p.caja[3] <= z.caja[1]+1 && compartenAncho(p.caja, z.caja):
			delante = min(delante, i)
		}
	}
	en := delante
	if tras >= 0 {
		en = tras + 1
	}
	l.piezas = slices.Insert(l.piezas, en, z)
}

// celdaDe es la celda en la que está, si está en una tabla.
func (l *lecturaDePagina) celdaDe(z *piezaDePagina) *piezaDePagina {
	for _, t := range l.piezas {
		if t.tipo != etTabla || !centradaEn(t.caja, z.caja) {
			continue
		}
		for _, f := range t.hijos {
			for _, c := range f.hijos {
				if centradaEn(c.caja, z.caja) {
					return c
				}
			}
		}
	}
	return nil
}
