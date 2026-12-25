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
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

// Lo que se lee de un PDF para llevarlo a Word, Excel o PowerPoint (apps/nucleo/pdfoficina): lo
// mismo que lee la vista refluida —párrafos, títulos, listas, tablas y figuras en su orden—, con la
// letra, el color y el sitio de cada cosa. Aquí manda lo que se ve, no las etiquetas del autor, que
// no dicen dónde acaba una celda.

// ErrNadaQueConvertir: no hay texto, ni tablas ni imágenes en esas páginas, como en un escaneo por
// reconocer.
var ErrNadaQueConvertir = &OperationFailure{Status: 422, Code: "pdf_export_empty", Message: "There is nothing to convert in those pages."}

// ErrNoSeCopia: su autor no deja sacar el contenido, y se ha abierto sin la contraseña de permisos.
var ErrNoSeCopia = &OperationFailure{Status: 422, Code: "pdf_copy_not_allowed", Message: "This document does not allow its content to be copied."}

const (
	// maxFormasDeFondo es cuántas se llevan una a una: con más, el fondo de la hoja va en una imagen.
	maxFormasDeFondo = 200
	// maxFormasDeMargen: con más, lo del margen es un logotipo dibujado.
	maxFormasDeMargen = 40
)

// maxCajasConHueco es en cuántos rectángulos de un mismo trazado se buscan los que van uno dentro de otro.
const maxCajasConHueco = 64

// ParaOficina lee esas páginas, contadas desde cero, o todas con nil.
//
// Lo que hay escrito en los campos de un formulario cuenta como texto de la hoja: se aplana antes.
func (d *PDFDoc) ParaOficina(paginas []int, op pdfoficina.Opciones) (pdfoficina.Documento, error) {
	if paginas == nil {
		paginas = d.todas()
	}
	campos := map[int][][4]float64{}
	if len(arrayResuelto(d, d.formulario()["Fields"])) > 0 {
		if datos, err := AplanarFormularioPDF(d); err == nil {
			if plano, err := LeerPDF(datos); err == nil && plano.NumPaginas() == d.NumPaginas() {
				for _, i := range paginas {
					campos[i] = d.sitiosDeCampos(i)
				}
				d = plano
			}
		}
	}
	info, _ := d.resolver(d.trailer["Info"]).(pdfDict)
	doc := pdfoficina.Documento{
		Titulo: textoDeObjeto(d, info["Title"]), Autor: textoDeObjeto(d, info["Author"]), Idioma: textoDeObjeto(d, d.catalogo()["Lang"]),
	}
	leidas := d.paginasLeidas(d.conSusVecinas(paginas), paginasDeUnaVez)
	enlaces := d.EnlacesDelDocumento()
	esta := map[int]bool{}
	for _, i := range paginas {
		esta[i] = true
	}
	fuentes, familias := map[string]*fuentePDF{}, map[*fuentePDF]string{}
	for n, i := range paginas {
		l := leidas.pagina(i)
		if l == nil {
			continue
		}
		o := &lectorDeOficina{
			refluidor: refluidor{d: d, l: l, corriente: leidas.corriente, enlaces: d.enlacesDeLaPagina(i, enlaces)},
			op:        op, esta: esta, campos: campos[i], fuentes: fuentes, familias: familias,
		}
		h, err := o.hoja()
		if err != nil {
			return doc, err
		}
		doc.Hojas = append(doc.Hojas, h)
		if !slices.Contains(paginas[n+1:], i) {
			delete(leidas.enteras, i) // ya no hace falta, y entre todas ocupan mucho
		}
	}
	soloTablas := op.Formato == pdfoficina.XLSX && op.SoloTablas
	if !slices.ContainsFunc(doc.Hojas, func(h pdfoficina.Hoja) bool {
		if soloTablas {
			return slices.ContainsFunc(h.Piezas, func(p pdfoficina.Pieza) bool { return p.Clase == pdfoficina.Tabla })
		}
		return len(h.Piezas)+len(h.Fondo) > 0
	}) {
		return doc, ErrNadaQueConvertir
	}
	return doc, nil
}

// lectorDeOficina pasa una página a una hoja.
type lectorDeOficina struct {
	refluidor
	op     pdfoficina.Opciones
	esta   map[int]bool // las páginas que van
	campos [][4]float64 // dónde estaban los del formulario, en la página
	// objetos son las imágenes y las formas, y pintado, los rectángulos y las rayas sueltos.
	objetos  []ObjetoDePagina
	rayas    []rayaPintada
	rellenos []rellenoPintado
	columnas [][2]float64
	todo     [2]float64 // de dónde a dónde va el texto de la hoja
	// lineas son las rayas de cada renglón: su subrayado, su tachado y su resaltado.
	lineas map[*renglonDeTexto]*loDelRenglon
	// usados son los objetos que ya van en una pieza.
	usados map[string]bool
	vistas [2]vistaDeOficina // sin el texto y con él
	// fuentes son las de las páginas ya pintadas, y familias, cómo se llaman en Word las leídas: de
	// una página a otra suelen ser las mismas.
	fuentes  map[string]*fuentePDF
	familias map[*fuentePDF]string
}

// rayaPintada es un trazo recto que se ve, en los ejes de lectura.
type rayaPintada struct {
	raya
	vertical bool
	grosor   float64
	color    string
	id       string
}

// rellenoPintado es un rectángulo de color.
type rellenoPintado struct {
	caja  [4]float64
	color string
	id    string
}

func (o *lectorDeOficina) hoja() (pdfoficina.Hoja, error) {
	l := o.l
	h := pdfoficina.Hoja{Numero: l.indice + 1, Ancho: aDosCifras(l.ancho[2] - l.ancho[0]), Alto: aDosCifras(l.ancho[3] - l.ancho[1]), RTL: l.rtl}
	contenido, err := o.d.contenidoParaPintar(l.pagina)
	if err != nil {
		return h, err
	}
	o.lineas, o.usados = map[*renglonDeTexto]*loDelRenglon{}, map[string]bool{}
	o.objetos = o.d.leerObjetos(l.pagina, contenido, l.indice, true, &objetosJuntos{alPintar: o.pintura})
	o.medirColumnas()
	o.repartirEnCeldas()
	o.juntarListados()
	for _, z := range l.piezas {
		if z.tipo == etArtefacto {
			h.Piezas = append(h.Piezas, o.adorno(z)...)
			continue
		}
		h.Piezas = append(h.Piezas, o.piezas(z, 0)...)
	}
	for n, b := range enBloques(enRenglones(l.adornos)) {
		for _, z := range l.parrafos(b, n) {
			h.Piezas = append(h.Piezas, o.adorno(z)...)
		}
	}
	h.Fondo = o.fondo()
	if len(h.Fondo) == 0 && !slices.ContainsFunc(h.Piezas, func(p pdfoficina.Pieza) bool { return p.Papel == "" }) {
		h.Piezas = append(h.Piezas, o.soloDibujo()...)
	}
	return h, nil
}

func aDosCifras(v float64) float64 { return math.Round(v*100) / 100 }

// enHoja pasa una caja de los ejes de lectura a la hoja, que se cuenta desde arriba.
func (o *lectorDeOficina) enHoja(c [4]float64) pdfoficina.Caja {
	a := o.l.ancho
	return pdfoficina.Caja{aDosCifras(c[0] - a[0]), aDosCifras(a[3] - c[3]), aDosCifras(c[2] - a[0]), aDosCifras(a[3] - c[1])}
}

// --- Lo pintado ---------------------------------------------------------------------

// pintura apunta las rayas y los rectángulos de una forma con su color.
func (o *lectorDeOficina) pintura(n *nivelDeContenido, desde, k int, st *estadoG, f ObjetoDePagina) {
	if f.dibuja || st.enmascarado || len(o.rayas)+len(o.rellenos) > maxRayas {
		return
	}
	var cajas [][4]float64
	r := &lectorDeRayas{l: o.l, alRecuadro: func(a, b [2]float64) { cajas = append(cajas, [4]float64{a[0], a[1], b[0], b[1]}) }}
	r.trazado(n, desde, k, st.ctm)
	suya := o.l.cajaEnSusEjes(f.Rect)
	if color := colorDeOficina(f.Relleno); color != "" {
		if len(cajas) == 0 && ocupaSuCaja(n, desde, k) {
			cajas = append(cajas, suya)
		}
		for _, c := range sinSuHueco(cajas) {
			c = cajaComun(c, suya)
			o.relleno(c, sobreEl(color, st.alfaRelleno, o.colorEn(c)), f.ID)
		}
	}
	color := sobreEl(colorDeOficina(f.Trazo), st.alfaTrazo, "")
	if color == "" {
		return
	}
	for _, c := range cajas {
		r.alRecuadro = nil
		r.recuadro([2]float64{c[0], c[1]}, [2]float64{c[2], c[3]})
	}
	poner := func(rs []raya, vertical bool) {
		for _, x := range rs {
			o.rayas = append(o.rayas, rayaPintada{raya: x, vertical: vertical, grosor: f.Grosor, color: color, id: f.ID})
		}
	}
	poner(r.hs, false)
	poner(r.vs, true)
}

// ocupaSuCaja dice si un trazado sin rectángulos ocupa casi toda su caja: si es uno dibujado a
// lados, con las esquinas redondas o no.
func ocupaSuCaja(n *nivelDeContenido, desde, k int) bool {
	var ps [][2]float64
	area := 0.0
	for i, de := desde, 0; i < k; i++ {
		v := n.numeros(n.ops[i])
		if len(v) < 2 {
			continue
		}
		p := [2]float64{v[len(v)-2], v[len(v)-1]}
		if n.ops[i].op == "m" {
			de = len(ps)
		}
		if ps = append(ps, p); len(ps) > de+2 { // en abanico desde el primero
			a, b := ps[de], ps[len(ps)-2]
			area += ((b[0]-a[0])*(p[1]-a[1]) - (p[0]-a[0])*(b[1]-a[1])) / 2
		}
	}
	return math.Abs(area) >= 0.8*superficie(cajaDePuntos(ps))
}

// sinSuHueco parte en sus cuatro bandas el rectángulo que lleva otro dentro: así dibujan un marco
// quienes no lo trazan.
func sinSuHueco(cajas [][4]float64) [][4]float64 {
	if len(cajas) < 2 || len(cajas) > maxCajasConHueco {
		return cajas
	}
	var out [][4]float64
	hueco := make([]bool, len(cajas))
	for i, c := range cajas {
		dentro := -1
		for k, x := range cajas {
			if k != i && x != c && cajaComun(x, c) == x && superficie(x) > 0 && (dentro < 0 || superficie(x) > superficie(cajas[dentro])) {
				dentro = k
			}
		}
		if dentro < 0 || hueco[i] {
			if !hueco[i] {
				out = append(out, c)
			}
			continue
		}
		x := cajas[dentro]
		hueco[dentro] = true
		out = slices.DeleteFunc(out, func(y [4]float64) bool { return y == x })
		out = append(out, [4]float64{c[0], x[3], c[2], c[3]}, [4]float64{c[0], c[1], c[2], x[1]}, [4]float64{c[0], x[1], x[0], x[3]}, [4]float64{x[2], x[1], c[2], x[3]})
	}
	return out
}

// relleno apunta uno; el que es una raya, como tal.
func (o *lectorDeOficina) relleno(c [4]float64, color, id string) {
	if cajaVacia(c) {
		return
	}
	switch ancho, alto := c[2]-c[0], c[3]-c[1]; {
	case alto <= grosorDeRaya && ancho > alto:
		o.rayas = append(o.rayas, rayaPintada{raya: raya{(c[1] + c[3]) / 2, c[0], c[2]}, grosor: alto, color: color, id: id})
	case ancho <= grosorDeRaya:
		o.rayas = append(o.rayas, rayaPintada{raya: raya{(c[0] + c[2]) / 2, c[1], c[3]}, vertical: true, grosor: ancho, color: color, id: id})
	default:
		o.rellenos = append(o.rellenos, rellenoPintado{caja: c, color: color, id: id})
	}
}

// colorDeOficina es «rrggbb», o vacío si no es un color liso.
func colorDeOficina(c string) string {
	if len(c) != 7 || c[0] != '#' {
		return ""
	}
	return strings.ToLower(c[1:])
}

// colorEn es el que se ve en casi toda esa caja, o vacío si es el papel. Lo pueden poner varios
// rectángulos seguidos: el de cada palabra y el de su margen.
func (o *lectorDeOficina) colorEn(caja [4]float64) string {
	const a, b = 10, 5
	var puntos [a * b]string
	for _, r := range o.rellenos {
		if superficie(cajaComun(r.caja, caja)) <= 0 {
			continue
		}
		for i := range puntos {
			x := caja[0] + (caja[2]-caja[0])*(float64(i%a)+0.5)/a
			y := caja[1] + (caja[3]-caja[1])*(float64(i/a)+0.5)/b
			if r.caja[0] <= x && x <= r.caja[2] && r.caja[1] <= y && y <= r.caja[3] {
				puntos[i] = r.color
			}
		}
	}
	cuantos := map[string]int{}
	for _, c := range &puntos {
		cuantos[c]++
		if cuantos[c] >= 0.7*a*b && c != "ffffff" {
			return c
		}
	}
	return ""
}

// sobreEl es cómo se ve un color que deja pasar el de debajo.
func sobreEl(color string, alfa float64, debajo string) string {
	if alfa >= 0.995 || color == "" {
		return color
	}
	a, _ := strconv.ParseUint(color, 16, 32)
	b, err := strconv.ParseUint(debajo, 16, 32)
	if err != nil {
		b = 0xffffff
	}
	mezcla := uint64(0)
	for _, corre := range [3]uint{16, 8, 0} {
		x, y := float64(a>>corre&0xff), float64(b>>corre&0xff)
		mezcla |= uint64(math.Round(y+(x-y)*max(0, alfa))) << corre
	}
	return fmt.Sprintf("%06x", mezcla)
}

// --- Columnas -----------------------------------------------------------------------

// renglonesDeColumna son los de un párrafo que ya dice hasta dónde llega su columna.
const renglonesDeColumna = 3

// medirColumnas busca de dónde a dónde van las columnas de texto de la hoja: contra ellas se mide
// si un renglón suelto va centrado.
func (o *lectorDeOficina) medirColumnas() {
	o.todo = [2]float64{math.Inf(1), math.Inf(-1)}
	var prosa [][2]float64
	for _, z := range o.l.piezas {
		if z.tipo == etArtefacto || z.tipo == etFigura || cajaVacia(z.caja) {
			continue
		}
		o.todo = [2]float64{min(o.todo[0], z.caja[0]), max(o.todo[1], z.caja[2])}
		if len(z.renglones) >= renglonesDeColumna {
			prosa = append(prosa, [2]float64{z.caja[0], z.caja[2]})
		}
	}
	slices.SortStableFunc(prosa, func(a, b [2]float64) int { return cmp.Compare(a[1]-a[0], b[1]-b[0]) })
	for _, p := range prosa {
		var pisa []int
		for i, c := range o.columnas {
			if min(p[1], c[1])-max(p[0], c[0]) > 0.1*min(p[1]-p[0], c[1]-c[0]) {
				pisa = append(pisa, i)
			}
		}
		switch len(pisa) {
		case 0:
			o.columnas = append(o.columnas, p)
		case 1:
			c := &o.columnas[pisa[0]]
			*c = [2]float64{min(c[0], p[0]), max(c[1], p[1])}
		}
	}
}

// columnaDe es la que ocupa la caja: las que pisa, o la hoja entera.
func (o *lectorDeOficina) columnaDe(c [4]float64) [2]float64 {
	out := [2]float64{math.Inf(1), math.Inf(-1)}
	for _, k := range o.columnas {
		if c[0] < k[1] && c[2] > k[0] {
			out = [2]float64{min(out[0], k[0]), max(out[1], k[1])}
		}
	}
	if out[0] > out[1] {
		out = o.todo
	}
	return [2]float64{min(out[0], c[0]), max(out[1], c[2])}
}

// --- Piezas -------------------------------------------------------------------------

// piezas pasa una a las suyas: una lista son sus elementos.
func (o *lectorDeOficina) piezas(z *piezaDePagina, nivel int) []pdfoficina.Pieza {
	switch z.tipo {
	case etEnlace, etArtefacto, etCampo:
		return nil
	case etFigura:
		return o.figura(z)
	case etAnotacion:
		if o.d.puestaEncima(z.annots) {
			return o.figura(z)
		}
		return nil
	case etTabla:
		return o.tabla(z)
	case etLista:
		return o.lista(z, nivel)
	case etIndice:
		var out []pdfoficina.Pieza
		for _, h := range z.hijos {
			if len(h.renglones) == 0 {
				continue
			}
			p := o.texto(h, pdfoficina.Entrada, seguidos(h.renglones), o.columnaDe(z.caja))
			ts := make([]TrozoRefluido, len(p.Tramos))
			for i, t := range p.Tramos {
				ts[i].Texto = t.Texto
			}
			if len(ts) > 0 {
				apartarLaPagina(ts)
			}
			for i, t := range ts {
				p.Tramos[i].Texto = t.Texto
			}
			out = append(out, p)
		}
		return out
	}
	var out []pdfoficina.Pieza
	if len(z.renglones) > 0 {
		clase := pdfoficina.Parrafo
		nivelDeTitulo := 0
		if n := nivelDeH(z.tipo); n > 0 && !o.esDeUnCampo(z) {
			clase, nivelDeTitulo = pdfoficina.Titulo, n
		}
		p := o.texto(z, clase, z.renglones, o.columnaDe(z.caja))
		p.Nivel = nivelDeTitulo
		if len(p.Tramos) > 0 {
			out = append(out, p)
		}
	}
	for _, h := range z.hijos {
		out = append(out, o.piezas(h, nivel)...)
	}
	return out
}

// esDeUnCampo dice si es lo que alguien escribió en uno: por grande que vaya, no es un título.
func (o *lectorDeOficina) esDeUnCampo(z *piezaDePagina) bool {
	return slices.ContainsFunc(o.campos, func(c [4]float64) bool { return centradaEn(o.l.cajaEnSusEjes(c), z.caja) })
}

// sitiosDeCampos son los rectángulos de los del formulario que hay en una página.
func (d *PDFDoc) sitiosDeCampos(i int) [][4]float64 {
	p, err := d.Pagina(i)
	if err != nil {
		return nil
	}
	var out [][4]float64
	for _, x := range arrayResuelto(d, p.dict["Annots"]) {
		if a, ok := d.resolver(x).(pdfDict); ok && d.resolver(a["Subtype"]) == pdfName("Widget") {
			if r, ok := d.rectConArea(a["Rect"]); ok {
				out = append(out, r)
			}
		}
	}
	return out
}

// nivelDeH es el de un título, H1 a H6, o cero.
func nivelDeH(t pdfName) int {
	if len(t) == 2 && t[0] == 'H' && t[1] >= '1' && t[1] <= '6' {
		return int(t[1] - '0')
	}
	return 0
}

// lista son sus elementos, cada uno en su nivel: el de los que entran lo mismo.
func (o *lectorDeOficina) lista(z *piezaDePagina, nivel int) []pdfoficina.Pieza {
	var out []pdfoficina.Pieza
	var entran []float64
	for _, h := range z.hijos {
		if len(h.hijos) == 0 {
			continue
		}
		cuerpo := h.hijos[len(h.hijos)-1]
		if len(cuerpo.renglones) == 0 {
			continue
		}
		r := cuerpo.renglones[0]
		for len(entran) > 0 && entran[len(entran)-1] > r.a+0.5*r.em {
			entran = entran[:len(entran)-1]
		}
		if len(entran) == 0 || r.a > entran[len(entran)-1]+0.5*r.em {
			entran = append(entran, r.a)
		}
		p := o.elemento(cuerpo)
		p.Nivel = nivel + len(entran) - 1
		out = append(out, p)
		for _, x := range cuerpo.hijos {
			out = append(out, o.piezas(x, p.Nivel+1)...)
		}
	}
	return out
}

func (o *lectorDeOficina) elemento(z *piezaDePagina) pdfoficina.Pieza {
	r := z.renglones[0]
	us, _ := (&bloqueDeTexto{renglones: z.renglones}).unidades()
	n := delSigno(r, us)
	p := o.texto(z, pdfoficina.Elemento, z.renglones, o.columnaDe(z.caja))
	p.Signo = signoQueSeLee(textoDeUnidades(us[:n]))
	p.Tramos = o.tramos(z.renglones, us[n:])
	p.Alinear, p.Primera = alineacionDe(z.suyo), -aDosCifras(trasElPunto(r))
	if p.Alinear != pdfoficina.Justificado {
		p.Alinear = pdfoficina.Izquierda
	}
	return p
}

// texto es un párrafo con esos renglones.
func (o *lectorDeOficina) texto(z *piezaDePagina, clase pdfoficina.Clase, rs []*renglonDeTexto, columna [2]float64) pdfoficina.Pieza {
	l := o.l
	p := pdfoficina.Pieza{Clase: clase, Caja: o.enHoja(z.caja), Renglones: len(rs)}
	p.Columna = [2]float64{aDosCifras(columna[0] - l.ancho[0]), aDosCifras(columna[1] - l.ancho[0])}
	us, _ := (&bloqueDeTexto{renglones: rs}).unidades()
	p.Tramos = o.tramos(rs, us)
	r := rs[0]
	x := r.ops[0]
	if math.Abs(x.cx-l.cx) > 0.01 || math.Abs(x.sy-l.sy) > 0.01 {
		p.Giro = aDosCifras(math.Atan2(l.sy*x.cx-l.cx*x.sy, l.cx*x.cx+l.sy*x.sy) * 180 / math.Pi)
		return p
	}
	p.Base = aDosCifras(l.ancho[3] - r.b)
	if n := len(rs); n > 1 {
		p.Interlineado = aDosCifras((r.b - rs[n-1].b) / float64(n-1))
		resto := math.Inf(1)
		for _, s := range rs[1:] {
			resto = min(resto, s.a)
		}
		p.Primera = aDosCifras(r.a - resto)
	}
	if filas := enListado(rs); filas != nil {
		p.Primera, p.Renglones = 0, len(filas)
		if n := len(filas); n > 1 {
			p.Interlineado = aDosCifras((r.b - filas[n-1][0].b) / float64(n-1))
		}
		return o.conSuFondo(p, z)
	}
	p.Alinear = o.alinear(z, columna)
	if p.Alinear == pdfoficina.Centro || p.Alinear == pdfoficina.Derecha {
		p.Primera = 0
	}
	return o.conSuFondo(p, z)
}

// conSuFondo le pone el color que tiene detrás, si no es el de casi toda la hoja ni el que resalta
// sus letras.
func (o *lectorDeOficina) conSuFondo(p pdfoficina.Pieza, z *piezaDePagina) pdfoficina.Pieza {
	color := o.colorEn(z.caja)
	if color == "" || slices.ContainsFunc(p.Tramos, func(t pdfoficina.Tramo) bool { return t.Letra.Resaltado == color }) {
		return p
	}
	if hoja := o.colorEn(o.l.ancho); hoja == color && !pdfoficina.Oscuro(color) {
		return p
	}
	p.Relleno = color
	return p
}

func alineacionDe(b *bloqueDeTexto) pdfoficina.Alineacion {
	if b == nil {
		return pdfoficina.Izquierda
	}
	switch b.alinear {
	case alinearCentro:
		return pdfoficina.Centro
	case alinearDerecha:
		return pdfoficina.Derecha
	case justificado:
		return pdfoficina.Justificado
	}
	return pdfoficina.Izquierda
}

// alinear dice cómo va un párrafo. Uno de un solo renglón no lo dice él: se mira contra su columna.
func (o *lectorDeOficina) alinear(z *piezaDePagina, columna [2]float64) pdfoficina.Alineacion {
	if a := alineacionDe(z.suyo); z.suyo != nil && len(z.suyo.renglones) > 1 {
		return a
	}
	r := z.renglones[0]
	izq, der, ancho := z.caja[0]-columna[0], columna[1]-z.caja[2], columna[1]-columna[0]
	suyo, otro := pdfoficina.Izquierda, pdfoficina.Derecha
	if o.l.rtl {
		izq, der, suyo, otro = der, izq, otro, suyo
	}
	switch {
	case izq > 1.5*r.em && math.Abs(izq-der) <= 0.02*ancho+1:
		return pdfoficina.Centro
	case der <= 0.5*r.em && izq > max(3*r.em, 0.2*ancho):
		return otro
	}
	return suyo
}

// adorno es algo que se repite en cada página: va en su cabecera o en su pie.
func (o *lectorDeOficina) adorno(z *piezaDePagina) []pdfoficina.Pieza {
	z.tipo = etParrafo
	if len(z.renglones) == 0 {
		z.tipo = etFigura
	}
	alto := o.l.ancho[3] - o.l.ancho[1]
	medio := ((z.caja[1]+z.caja[3])/2 - o.l.ancho[1]) / alto
	papel := pdfoficina.Cabecera
	switch {
	case medio < margenDePagina:
		papel = pdfoficina.Pie
	case medio <= 1-margenDePagina: // una marca de agua, el fondo de una diapositiva
		return nil
	}
	out := o.piezas(z, 0)
	for i := range out {
		out[i].Papel = papel
	}
	return out
}

// --- La letra -----------------------------------------------------------------------

// tramos junta las letras que van igual. Una columna de cifras no es un párrafo, aunque se lea como
// tal: cada una acaba en su renglón.
func (o *lectorDeOficina) tramos(rs []*renglonDeTexto, us []unidad) []pdfoficina.Tramo {
	if filas := enListado(rs); filas != nil {
		return o.codigo(filas)
	}
	if len(rs) < 2 || slices.ContainsFunc(rs, func(r *renglonDeTexto) bool { return !soloCifras(r) }) {
		return o.trozosDeLetra(rs, us)
	}
	var out []pdfoficina.Tramo
	for i, r := range rs {
		us, _ := (&bloqueDeTexto{renglones: []*renglonDeTexto{r}}).unidades()
		ts := o.trozosDeLetra(rs[i:i+1], us)
		if n := len(out); n > 0 && len(ts) > 0 {
			out[n-1].Texto += "\n"
			if out[n-1].Letra == ts[0].Letra && out[n-1].URL == ts[0].URL && out[n-1].Pagina == ts[0].Pagina {
				out[n-1].Texto += ts[0].Texto
				ts = ts[1:]
			}
		}
		out = append(out, ts...)
	}
	return out
}

// soloCifras dice si un renglón no lleva más que números, con su signo y su moneda.
func soloCifras(r *renglonDeTexto) bool {
	cifras := 0
	for _, l := range r.letras {
		for _, c := range l.texto {
			switch {
			case unicode.IsDigit(c):
				cifras++
			case unicode.IsSpace(c) || unicode.Is(unicode.Sc, c) || strings.ContainsRune(".,-–−+()%*/'’", c):
			default:
				return false
			}
		}
	}
	return cifras > 0
}

func (o *lectorDeOficina) trozosDeLetra(rs []*renglonDeTexto, us []unidad) []pdfoficina.Tramo {
	medios := make([][]float64, len(rs))
	out := juntarLetras(enSuOrden(rs, us), func(l letraLeida) pdfoficina.Tramo {
		r := rs[l.renglon]
		if medios[l.renglon] == nil {
			medios[l.renglon] = r.medios()
		}
		return o.tramoEn(r, l.letra, medios[l.renglon][l.letra])
	}, func(a, b pdfoficina.Tramo) bool { a.Texto = b.Texto; return a == b }, func(t *pdfoficina.Tramo) (*string, bool) {
		return &t.Texto, t.URL != "" || t.Letra.Subrayada || t.Letra.Tachada || t.Letra.Resaltado != ""
	})
	if n := len(out); n > 0 {
		out[n-1].Texto = strings.TrimRight(out[n-1].Texto, " \n")
	}
	return out
}

// tramoEn es cómo va una letra, sin su texto.
func (o *lectorDeOficina) tramoEn(r *renglonDeTexto, letra int, en float64) pdfoficina.Tramo {
	t := pdfoficina.Tramo{Letra: o.letra(r, letra, en)}
	if e := o.enlaceEn(r, en); e != nil {
		switch {
		case e.URL != "":
			t.URL = e.URL
		case o.esta[e.Destino]:
			t.Pagina = e.Destino + 1
		}
	}
	return t
}

func (o *lectorDeOficina) letra(r *renglonDeTexto, i int, en float64) pdfoficina.Letra {
	va := r.comoVa(i)
	e := r.letras[i].estilo
	x := pdfoficina.Letra{
		Familia: o.familia(e.fuente), Genero: pdfoficina.SinRemate, Tam: math.Round(e.em()*10) / 10,
		Negrita: va.Negrita || e.modo == 2, Cursiva: va.Cursiva || math.Abs(e.lin[2]) > 0.1*math.Abs(e.lin[3]), Sube: va.Sube,
	}
	switch {
	case e.fuente.deAnchoFijo:
		x.Genero = pdfoficina.Fija
	case e.fuente.conRemate:
		x.Genero = pdfoficina.ConRemate
	}
	if va.Sube != 0 {
		x.Tam = math.Round(r.em*10) / 10
	}
	if e.modo != 3 {
		if x.Color = sobreEl(colorDeOficina(e.colorHex), alfaDelRenglon(r), ""); x.Color == "000000" {
			x.Color = ""
		}
	}
	s := o.delRenglon(r)
	x.Subrayada, x.Tachada, x.Resaltado = s.en(en)
	return x
}

func (o *lectorDeOficina) familia(f *fuentePDF) string {
	s, ya := o.familias[f]
	if !ya {
		s = familiaDeOficina(o.d, f)
		o.familias[f] = s
	}
	return s
}

// alfaDelRenglon es la opacidad con la que se pinta, si es la misma en todo él.
func alfaDelRenglon(r *renglonDeTexto) float64 {
	alfa := r.ops[0].st.alfaRelleno
	if slices.ContainsFunc(r.ops, func(x *textoMostrado) bool { return x.st.alfaRelleno != alfa }) {
		return 1
	}
	return alfa
}

// loDelRenglon son las rayas y los colores que lleva un renglón debajo de sus letras.
type loDelRenglon struct {
	subraya, tacha []rayaPintada
	resalta        []rellenoPintado
}

func (s *loDelRenglon) en(a float64) (subrayada, tachada bool, resaltado string) {
	pasa := func(r rayaPintada) bool { return r.desde <= a && a <= r.hasta }
	for _, r := range s.resalta {
		if r.caja[0] <= a && a <= r.caja[2] {
			resaltado = r.color
		}
	}
	return slices.ContainsFunc(s.subraya, pasa), slices.ContainsFunc(s.tacha, pasa), resaltado
}

// delRenglon busca las suyas. Las que empiezan o acaban lejos de sus letras son de otra cosa: el
// borde de una tabla, la línea en la que se escribe.
func (o *lectorDeOficina) delRenglon(r *renglonDeTexto) *loDelRenglon {
	if s := o.lineas[r]; s != nil {
		return s
	}
	s := &loDelRenglon{}
	o.lineas[r] = s
	if x := r.ops[0]; math.Abs(x.cx-o.l.cx) > 0.01 || math.Abs(x.sy-o.l.sy) > 0.01 {
		return s
	}
	cabe := func(desde, hasta float64) bool {
		return desde >= r.a-0.3*r.em && hasta <= r.hasta+0.3*r.em && hasta-desde > 0.2*r.em
	}
	for _, x := range o.rayas {
		if x.vertical || x.grosor > 0.2*r.em || !cabe(x.desde, x.hasta) {
			continue
		}
		switch baja := (r.b - x.fijo) / r.em; {
		case baja >= 0.02 && baja <= 0.3:
			s.subraya = append(s.subraya, x)
		case baja <= -0.15 && baja >= -0.45:
			s.tacha = append(s.tacha, x)
		default:
			continue
		}
		o.usados[x.id] = true
	}
	for _, x := range o.rellenos {
		if x.color != "ffffff" && cabe(x.caja[0], x.caja[2]) && r.loTapa(x.caja) {
			s.resalta = append(s.resalta, x)
			o.usados[x.id] = true
		}
	}
	return s
}

// loTapa dice si un rectángulo es alto como el renglón y va detrás de él.
func (r *renglonDeTexto) loTapa(c [4]float64) bool {
	alto := (c[3] - c[1]) / r.em
	return alto >= 0.8 && alto <= 1.8 && c[1] <= r.b && c[3] >= r.b+0.6*r.em
}
