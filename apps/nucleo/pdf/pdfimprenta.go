// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"
)

// COMPROBACIÓN PREVIA PARA IMPRENTA.
//
// Lo que una imprenta devuelve sin imprimir, o imprime mal sin avisar: fotos con pocos puntos,
// colores de pantalla, demasiada tinta para el papel, un fondo que no llega más allá del corte,
// una letra que no va dentro. Se mira cómo se pinta cada cosa en la hoja, no solo qué lleva el
// fichero: la misma foto vale a tres centímetros y no a treinta.
//
// No es una validación certificada de PDF/X: dice lo que se ha encontrado y dónde.

// OpcionesDeImprenta son los límites. Cero es el de por defecto.
type OpcionesDeImprenta struct {
	// PPP son los puntos por pulgada que se piden a una foto, y PPPLinea a lo que va en un bit.
	PPP      float64 `json:"ppp"`
	PPPLinea float64 `json:"ppplinea"`
	// Sangre y Margen van en milímetros: lo que un fondo ha de pasar del corte, y lo que el
	// texto ha de quedarse dentro.
	Sangre float64 `json:"sangre"`
	Margen float64 `json:"margen"`
	// Tinta es la suma de tintas que aguanta el papel, en tanto por ciento. Sin decirla, la de
	// la impresión para la que está preparado.
	Tinta float64 `json:"tinta"`
}

const (
	pppDeFoto       = 225
	pppDeLinea      = 550
	sangreNormal    = 3
	margenSeguro    = 3
	tintaQueAguanta = 300

	// partePeor es por debajo de qué parte de lo pedido una imagen se verá mal seguro.
	partePeor = 2.0 / 3
	// rayaMasFina es la línea más delgada que se imprime sin cortarse, en puntos.
	rayaMasFina = 0.25
	// letraPequena es hasta qué tamaño una letra en varias tintas se ve borrosa, en puntos.
	letraPequena = 9.5
	// holguraDelCorte son los puntos que algo puede quedarse corto sin que se note.
	holguraDelCorte = 1.0
	// pocosPixeles: con menos, una imagen es un color o un degradado estirado.
	pocosPixeles = 9

	puntosPorMilimetro = 72 / 25.4

	maxSitiosPorPagina = 20
	maxSitiosPorCodigo = 300
	maxFormasDeHoja    = 50000
)

// Los códigos de lo que se encuentra. El texto lo pone la interfaz.
const (
	imprentaCifrado       = "cifrado"
	imprentaIlegible      = "paginaIlegible"
	imprentaSinFuente     = "fuenteSinIncrustar"
	imprentaLetraParecida = "letraParecida"       // no va dentro: la copia lleva una como la que se ve
	imprentaBorrosa       = "imagenBorrosa"       // valor: ppp
	imprentaJusta         = "imagenJusta"         // valor: ppp
	imprentaEnPantalla    = "colorDePantalla"     // detalle: texto, imagen, forma o degradado
	imprentaTinta         = "tintaExcesiva"       // valor: tanto por ciento
	imprentaRayaFina      = "rayaFina"            // valor: puntos
	imprentaLetraEnVarias = "letraEnVariasTintas" // valor: el tamaño de la letra
	imprentaBlanco        = "blancoSobreimpreso"
	imprentaSinCorte      = "sinCorte"
	imprentaSinSangre     = "sinSangre"
	imprentaCercaDelCorte = "cercaDelCorte"
	imprentaOtroTamano    = "otroTamano"
	imprentaTransparencia = "transparencia"
	imprentaComentarios   = "comentarios"
	imprentaCampos        = "campos"
	imprentaSinIntencion  = "sinIntencion"
	imprentaCurvas        = "curvas"

	imprentaError = "error" // saldrá mal
	imprentaAviso = "aviso" // puede salir mal
	imprentaNota  = "nota"  // conviene saberlo
)

// InformeDeImprenta es lo que dice la comprobación.
type InformeDeImprenta struct {
	// Declara es la norma que el documento dice cumplir («PDF/X-4»), y Condicion para qué
	// impresión está preparado («FOGRA39»).
	Declara   string `json:"declara,omitempty"`
	Condicion string `json:"condicion,omitempty"`
	Paginas   int    `json:"paginas"`
	// Limites son con los que se ha mirado.
	Limites OpcionesDeImprenta `json:"limites"`
	// Ancho y Alto son los de la hoja ya cortada, en milímetros, de la mayoría de las páginas.
	Ancho     float64              `json:"ancho"`
	Alto      float64              `json:"alto"`
	Tintas    []TintaDeImprenta    `json:"tintas"`
	Problemas []ProblemaDeImprenta `json:"problemas"`
}

// TintaDeImprenta es una plancha. Las de la cuatricromía se llaman Cyan, Magenta, Yellow y Black.
type TintaDeImprenta struct {
	Nombre string `json:"nombre"`
	// Plana es una tinta aparte, con la muestra de cómo se ve.
	Plana   bool   `json:"plana,omitempty"`
	Color   string `json:"color,omitempty"`
	Paginas int    `json:"paginas"`

	ultima int
}

// ProblemaDeImprenta es una cosa encontrada, todas las veces que sale.
type ProblemaDeImprenta struct {
	Codigo string `json:"codigo"`
	Nivel  string `json:"nivel"`
	Veces  int    `json:"veces"`
	// Sitios son los primeros; Veces los cuenta todos.
	Sitios []SitioDeImprenta `json:"sitios,omitempty"`
}

// SitioDeImprenta es dónde está: la página desde cero y la caja en ella.
type SitioDeImprenta struct {
	Pagina  int         `json:"pagina"`
	Rect    *[4]float64 `json:"rect,omitempty"`
	Detalle string      `json:"detalle,omitempty"`
	Valor   float64     `json:"valor,omitempty"`
}

type revisorDeImprenta struct {
	d        *PDFDoc
	o        OpcionesDeImprenta
	inf      InformeDeImprenta
	donde    map[string]int
	tintas   map[string]*TintaDeImprenta
	muestras map[string]string
	fuentes  map[string]bool
	letras   *letrasQueFaltan
	imagenes map[*pdfStream]imagenMedida

	// La página en la que se está.
	pagina int
	p      PDFPagina
	corte  [4]float64
	unidad float64 // los puntos que mide su unidad
	formas int
	enHoja map[string]int
}

// RevisarImprentaPDF dice qué daría problemas al imprimir el documento.
func RevisarImprentaPDF(d *PDFDoc, o OpcionesDeImprenta) InformeDeImprenta {
	o.PPP, o.PPPLinea = cmp.Or(o.PPP, pppDeFoto), cmp.Or(o.PPPLinea, pppDeLinea)
	o.Sangre, o.Margen = cmp.Or(o.Sangre, sangreNormal), cmp.Or(o.Margen, margenSeguro)
	r := &revisorDeImprenta{
		d: d, o: o, donde: map[string]int{}, tintas: map[string]*TintaDeImprenta{}, muestras: map[string]string{},
		fuentes: map[string]bool{}, letras: nuevasLetrasQueFaltan(), imagenes: map[*pdfStream]imagenMedida{},
	}
	r.inf.Paginas = len(d.paginas)
	r.documento()
	r.o.Tinta = cmp.Or(r.o.Tinta, tintaDeLaDeclarada(r.inf.Condicion))
	r.inf.Limites = r.o
	for i, p := range d.paginas {
		r.mirarPagina(i, p)
	}
	r.tamanos()
	r.inf.Tintas = r.lasTintas()
	orden := map[string]int{imprentaError: 0, imprentaAviso: 1, imprentaNota: 2}
	slices.SortStableFunc(r.inf.Problemas, func(a, b ProblemaDeImprenta) int { return orden[a.Nivel] - orden[b.Nivel] })
	if r.inf.Problemas == nil {
		r.inf.Problemas = []ProblemaDeImprenta{}
	}
	return r.inf
}

// tintaDeLaDeclarada es la que aguanta el papel de la condición que declara un documento. Si no
// declara ninguna, la copia sale para la primera (OpcionesDePDFX.Condicion).
func tintaDeLaDeclarada(condicion string) float64 {
	for i, c := range condicionesDeImprenta {
		if c.registrada == condicion || i == 0 && condicion == "" {
			return c.tinta
		}
	}
	return tintaQueAguanta
}

// condicionDeclarada es para qué impresión dice estar preparado el documento, o nada.
func (d *PDFDoc) condicionDeclarada() string {
	it := d.intencionDeImprenta()
	for _, k := range []pdfName{"OutputConditionIdentifier", "OutputCondition", "Info"} {
		if s, _ := d.resolver(it[k]).(pdfString); len(s) > 0 {
			if t := decodificarTextoPDF(s); t != "" {
				return t
			}
		}
	}
	return ""
}

// apuntar suma una vez más de algo. Con juntar, todas las de una página con el mismo detalle
// son un solo sitio, que las abarca.
func (r *revisorDeImprenta) apuntar(codigo, nivel string, s SitioDeImprenta, juntar bool) {
	i, ya := r.donde[codigo]
	if !ya {
		i = len(r.inf.Problemas)
		r.donde[codigo] = i
		r.inf.Problemas = append(r.inf.Problemas, ProblemaDeImprenta{Codigo: codigo, Nivel: nivel})
	}
	x := &r.inf.Problemas[i]
	x.Veces++
	s.Pagina = r.pagina
	s.Valor = math.Round(s.Valor*100) / 100
	clave := codigo
	if juntar {
		clave += " " + s.Detalle
		if k, hay := r.enHoja[clave]; hay {
			if k >= 0 {
				x.Sitios[k].sumar(s)
			}
			return
		}
		r.enHoja[clave] = -1
	} else {
		r.enHoja[clave]++
		if r.enHoja[clave] > maxSitiosPorPagina {
			return
		}
	}
	if len(x.Sitios) >= maxSitiosPorCodigo {
		return
	}
	if juntar {
		r.enHoja[clave] = len(x.Sitios)
	}
	x.Sitios = append(x.Sitios, s)
}

func (s *SitioDeImprenta) sumar(o SitioDeImprenta) {
	s.Valor = max(s.Valor, o.Valor)
	if s.Rect != nil && o.Rect != nil {
		suma := cajaQueJunta(*s.Rect, *o.Rect)
		s.Rect = &suma
	}
}

// documento mira lo que es del fichero entero.
func (r *revisorDeImprenta) documento() {
	r.enHoja = map[string]int{}
	if r.d.EstaCifrado() {
		r.apuntar(imprentaCifrado, imprentaError, SitioDeImprenta{}, true)
	}
	r.inf.Declara = r.d.DeclaraPDFX()
	if r.d.intencionDeImprenta() == nil {
		r.apuntar(imprentaSinIntencion, imprentaNota, SitioDeImprenta{}, true)
		return
	}
	r.inf.Condicion = r.d.condicionDeclarada()
}

func (r *revisorDeImprenta) mirarPagina(i int, p PDFPagina) {
	r.pagina, r.p, r.formas, r.enHoja = i, p, 0, map[string]int{}
	r.unidad = 1
	if u := comoReal(r.d.resolver(p.dict["UserUnit"])); u > 0 {
		r.unidad = u
	}
	var hay bool
	if r.corte, hay = r.d.cajaDeCorte(p); !hay {
		r.apuntar(imprentaSinCorte, imprentaNota, SitioDeImprenta{}, true)
	}
	contenido, err := r.d.contenidoParaPintar(p)
	// El visor se salta el trozo que no se puede leer; la máquina de la imprenta, no.
	if err != nil || slices.ContainsFunc(r.d.flujosDeContenido(p), func(st *pdfStream) bool {
		_, mal := r.d.datosParaPintar(st)
		return mal != nil
	}) {
		r.apuntar(imprentaIlegible, imprentaError, SitioDeImprenta{}, true)
	}
	if err != nil {
		return
	}
	l := &lienzo{d: r.d, ocgApagados: r.d.ocgApagados(), texto: &recolectorTexto{}}
	textos := map[string][]*textoMostrado{}
	for _, x := range r.d.textosColocados(p, contenido, nil) {
		c := textoDeCamino(x.camino) // de las celdas de una fila puesta de una vez, el mismo
		textos[c] = append(textos[c], x)
	}
	t := &lectorDeImprenta{r: r, textos: textos}
	t.juntos = &objetosJuntos{}
	t.leer(l.nivelDePagina(p, contenido), estadoInicial(identidad), estadoDeTinta{relleno: enNegro.inicial(), trazo: enNegro.inicial()})
	r.anotaciones()
}

// cajaDeCorte es por dónde se corta la hoja; falso si el documento no lo dice, y entonces es lo
// que se ve de ella.
func (d *PDFDoc) cajaDeCorte(p PDFPagina) ([4]float64, bool) {
	for _, k := range []pdfName{"TrimBox", "ArtBox"} {
		if c, ok := d.cajaDe(p.dict[k]); ok {
			if c = cajaComun(c, p.media); !cajaVacia(c) {
				return c, true
			}
		}
	}
	return p.Caja, false
}

func (r *revisorDeImprenta) anotaciones() {
	lista, _ := r.d.resolver(r.p.dict["Annots"]).(pdfArray)
	for _, o := range lista {
		a, _ := r.d.resolver(o).(pdfDict)
		f := comoEnteroDe(r.d, a["F"])
		sub, _ := r.d.resolver(a["Subtype"]).(pdfName)
		if a == nil || f&2 != 0 || f&4 == 0 || sub == "Link" || sub == "Popup" {
			continue // no sale en el papel
		}
		c, _ := r.d.cajaDe(a["Rect"])
		if cajaVacia(cajaComun(c, r.corte)) {
			continue
		}
		codigo := imprentaComentarios
		if sub == "Widget" {
			codigo = imprentaCampos
		}
		r.apuntar(codigo, imprentaNota, SitioDeImprenta{Rect: &c}, true)
	}
}

// tamanos dice qué páginas no miden lo que las demás.
func (r *revisorDeImprenta) tamanos() {
	medidas := make([][2]float64, len(r.d.paginas))
	cuenta := map[[2]float64]int{}
	for i, p := range r.d.paginas {
		c, _ := r.d.cajaDeCorte(p)
		u := cmp.Or(max(comoReal(r.d.resolver(p.dict["UserUnit"])), 0), 1)
		m := [2]float64{math.Round((c[2] - c[0]) * u / puntosPorMilimetro), math.Round((c[3] - c[1]) * u / puntosPorMilimetro)}
		if p.Rotacion%180 != 0 {
			m[0], m[1] = m[1], m[0]
		}
		medidas[i] = m
		cuenta[m]++
	}
	normal := [2]float64{}
	for _, m := range medidas {
		if cuenta[m] > cuenta[normal] {
			normal = m
		}
	}
	r.inf.Ancho, r.inf.Alto = normal[0], normal[1]
	for i, m := range medidas {
		if math.Abs(m[0]-normal[0]) > 1 || math.Abs(m[1]-normal[1]) > 1 {
			r.pagina, r.enHoja = i, map[string]int{}
			r.apuntar(imprentaOtroTamano, imprentaAviso, SitioDeImprenta{Detalle: fmt.Sprintf("%.0f × %.0f mm", m[0], m[1])}, true)
		}
	}
}

func (r *revisorDeImprenta) lasTintas() []TintaDeImprenta {
	out := make([]TintaDeImprenta, 0, len(r.tintas))
	for _, t := range tintasDeCuatricromia {
		if x := r.tintas[t]; x != nil {
			out = append(out, *x)
			delete(r.tintas, t)
		}
	}
	for _, k := range slices.Sorted(maps.Keys(r.tintas)) {
		x := *r.tintas[k]
		x.Plana, x.Color = true, r.muestras[k]
		out = append(out, x)
	}
	return out
}

// apuntarMuestra guarda cómo se ve una tinta plana.
func (r *revisorDeImprenta) apuntarMuestra(nombre string, espacio pdfArray) {
	if _, ya := r.muestras[nombre]; ya {
		return
	}
	r.muestras[nombre] = ""
	if ec := (&lienzo{d: r.d}).espacio(espacio, 0); ec != nil {
		r.muestras[nombre] = ec.css([]float64{1})
	}
}

// usar cuenta las tintas de un color en la página. Las de una imagen o un degradado, todas.
func (r *revisorDeImprenta) usar(t tintaPuesta, todas bool) {
	for i, n := range t.espacio.nombres {
		if n == ningunaTinta || n == todasLasTintas || !todas && t.cuanta(i) < 0.005 {
			continue
		}
		x := r.tintas[n]
		if x == nil {
			x = &TintaDeImprenta{Nombre: n, ultima: -1}
			r.tintas[n] = x
		}
		if x.ultima != r.pagina {
			x.ultima = r.pagina
			x.Paginas++
		}
	}
}

// --- Recorrer la hoja --------------------------------------------------------------

type estadoDeTinta struct {
	relleno, trazo tintaPuesta
	// op y opTrazo son la sobreimpresión, y opm su modo.
	op, opTrazo bool
	opm         int64
	// fuente es el recurso de la letra, y modo, cómo se pinta (Tr).
	fuente pdfName
	modo   int64
}

// lectorDeImprenta recorre un nivel, como lectorDeObjetos, con las tintas además.
type lectorDeImprenta struct {
	lectorDeObjetos
	r      *revisorDeImprenta
	textos map[string][]*textoMostrado
	tinta  estadoDeTinta
	pila   []estadoDeTinta
	// sitio es dónde se ve lo que se pinta dentro de un motivo.
	sitio *[4]float64
}

func (t *lectorDeImprenta) leer(n *nivelDeContenido, inicial estadoG, tinta estadoDeTinta) {
	inicial.ctm = n.base
	t.n, t.e, t.tinta, t.pila = n, n.l.nuevaEjecucion(n.recursos, inicial), tinta, nil
	n.recorrerTodo(t.operador, t.dibujo)
}

func (t *lectorDeImprenta) operador(k int, r *lecturaDeNivel) {
	o := t.n.ops[k]
	seVe := len(r.ocultas) == 0
	switch {
	case o.op == "q":
		t.pila = append(t.pila, t.tinta)
		t.e.aplicar(o.op, nil)
	case o.op == "Q":
		if n := len(t.pila); n > 0 {
			t.tinta, t.pila = t.pila[n-1], t.pila[:n-1]
			t.e.aplicar(o.op, nil)
		}
	case o.op == "cm", o.op == "w":
		t.e.aplicar(o.op, t.n.operandosDe(o))
	case o.op == "gs":
		t.estadoGrafico(t.n.operandosDe(o))
	case muestraTexto[o.op]:
		if !seVe {
			return
		}
		suyos := t.textos[textoDeCamino(append(slices.Clip(t.camino), k))]
		t.laFuente(suyos)
		for _, x := range suyos {
			t.texto(x)
		}
	case o.op == "Tf":
		t.tinta.fuente = o.nombre(0)
	case o.op == "Tr":
		if v := t.n.operandosDe(o); len(v) > 0 {
			t.tinta.modo = comoEnteroDe(t.n.d, v[len(v)-1])
		}
	case o.op == "sh" || acabaTrazado[o.op] && o.op != "n" && r.trazado >= 0:
		if seVe && t.r.formas < maxFormasDeHoja {
			t.r.formas++
			t.pintada(k, r)
		}
	default:
		t.color(o)
	}
}

// color sigue los operadores que ponen un color.
func (t *lectorDeImprenta) color(o opDeContenido) {
	destino := &t.tinta.relleno
	switch o.op {
	case "G", "RG", "K", "CS", "SC", "SCN":
		destino = &t.tinta.trazo
	case "g", "rg", "k", "cs", "sc", "scn":
	default:
		return
	}
	ops := t.n.operandosDe(o)
	switch o.op {
	case "g", "G":
		*destino = tintaPuesta{espacio: enNegro}
	case "rg", "RG":
		*destino = tintaPuesta{espacio: enPantalla}
	case "k", "K":
		*destino = tintaPuesta{espacio: enCuatricomia}
	case "cs", "CS":
		if len(ops) > 0 {
			*destino = t.r.espacio(ops[len(ops)-1], t.n.recursos, 0).inicial()
		}
		return
	}
	puesto := tintaPuesta{espacio: destino.espacio}
	for _, v := range ops {
		if x, ok := numeroPDF(v); ok {
			puesto.valores = append(puesto.valores, x)
		} else if nombre, ok := v.(pdfName); ok {
			cat, _ := t.n.d.resolver(t.n.recursos["Pattern"]).(pdfDict)
			puesto.motivo = t.n.d.resolver(cat[nombre])
		}
	}
	*destino = puesto
}

// estadoGrafico mira la sobreimpresión y la transparencia de un gs.
func (t *lectorDeImprenta) estadoGrafico(ops []pdfObj) {
	t.e.aplicar("gs", ops)
	if len(ops) == 0 {
		return
	}
	nombre, _ := t.n.d.resolver(ops[len(ops)-1]).(pdfName)
	cat, _ := t.n.d.resolver(t.n.recursos["ExtGState"]).(pdfDict)
	gs, _ := t.n.d.resolver(cat[nombre]).(pdfDict)
	if v, ok := t.n.d.resolver(gs["OP"]).(bool); ok {
		t.tinta.op, t.tinta.opTrazo = v, v
	}
	if v, ok := t.n.d.resolver(gs["op"]).(bool); ok {
		t.tinta.op = v
	}
	if v, ok := gs["OPM"]; ok {
		t.tinta.opm = comoEnteroDe(t.n.d, v)
	}
	if _, conMascara := t.n.d.resolver(gs["SMask"]).(pdfDict); conMascara || mezclaCSS(t.n.d.listaDeNombres(gs["BM"])) != "" ||
		t.e.estado.alfaRelleno < 1 || t.e.estado.alfaTrazo < 1 {
		t.r.apuntar(imprentaTransparencia, imprentaNota, SitioDeImprenta{}, true)
	}
	if t.e.estado.transferencia != nil {
		t.r.apuntar(imprentaCurvas, imprentaAviso, SitioDeImprenta{}, true)
	}
}

// caja es dónde se dice que está algo.
func (t *lectorDeImprenta) caja(c [4]float64) *[4]float64 {
	if t.sitio != nil {
		return t.sitio
	}
	c = cajaComun(c, t.r.p.media)
	return &c
}

// poner mira un color con el que se pinta algo en esa caja.
func (t *lectorDeImprenta) poner(que string, c tintaPuesta, caja [4]float64, sobre bool) {
	c = c.lisa()
	switch {
	case c.espacio.motivo:
		t.conMotivo(c, caja)
		return
	case c.dePantalla():
		if !c.blanca() {
			t.r.apuntar(imprentaEnPantalla, imprentaAviso, SitioDeImprenta{Rect: t.caja(caja), Detalle: que}, true)
		}
		return
	}
	t.r.usar(c, false)
	if total := c.total(); total > t.r.o.Tinta {
		t.r.apuntar(imprentaTinta, imprentaAviso, SitioDeImprenta{Rect: t.caja(caja), Detalle: que, Valor: math.Round(total)}, true)
	}
	// Un blanco es no poner tinta: sobreimpreso, no se ve.
	if sobre && c.blanca() && c.espacio.dejaVer(t.tinta.opm) {
		t.r.apuntar(imprentaBlanco, imprentaError, SitioDeImprenta{Rect: t.caja(caja), Detalle: que}, false)
	}
}

// conMotivo mira con qué se pinta un dibujo repetido o un degradado.
func (t *lectorDeImprenta) conMotivo(c tintaPuesta, caja [4]float64) {
	if st, ok := c.motivo.(*pdfStream); ok {
		if len(t.abiertos) >= maxFormulariosDentro || slices.Contains(t.abiertos, st) || !t.n.l.contarFormulario() {
			return
		}
		contenido, err := t.n.d.datosParaPintar(st)
		if err != nil {
			return
		}
		recursos, _ := t.n.d.resolver(st.Dict["Resources"]).(pdfDict)
		n := &nivelDeContenido{
			d: t.n.d, l: t.n.l, st: st, contenido: contenido, ops: t.n.d.opsDeContenido(contenido), recursos: recursos, propios: true,
			base:    t.n.d.matrizDe(st.Dict),
			recorte: recorteDePagina{caja: [4]float64{math.Inf(-1), math.Inf(-1), math.Inf(1), math.Inf(1)}, justo: true},
		}
		suya := estadoDeTinta{relleno: enNegro.inicial(), trazo: enNegro.inicial()}
		if comoEnteroDe(t.n.d, st.Dict["PaintType"]) == 2 && c.espacio.base != nil {
			suya.relleno = tintaPuesta{espacio: c.espacio.base, valores: c.valores}
			suya.trazo = suya.relleno
		}
		dentro := &lectorDeImprenta{r: t.r, sitio: t.caja(caja)}
		dentro.juntos, dentro.abiertos = t.juntos, append(slices.Clip(t.abiertos), st)
		dentro.leer(n, estadoInicial(identidad), suya)
		return
	}
	if dict, ok := c.motivo.(pdfDict); ok {
		t.degradado(dict["Shading"], caja)
	}
}

func (t *lectorDeImprenta) degradado(o pdfObj, caja [4]float64) {
	sh := t.n.d.resolver(o)
	dict, _ := sh.(pdfDict)
	if st, ok := sh.(*pdfStream); ok {
		dict = st.Dict
	}
	if dict == nil {
		return
	}
	ec := t.r.espacio(dict["ColorSpace"], t.n.recursos, 0)
	if len(ec.nombres) == 0 {
		t.r.apuntar(imprentaEnPantalla, imprentaAviso, SitioDeImprenta{Rect: t.caja(caja), Detalle: tipoDegradado}, true)
		return
	}
	t.r.usar(tintaPuesta{espacio: ec}, true)
}

// pintada mira un trazado o un degradado.
func (t *lectorDeImprenta) pintada(k int, r *lecturaDeNivel) {
	op := t.n.ops[k].op
	f, ok := t.forma(k, r)
	if !ok || cajaVacia(cajaComun(f.Rect, t.r.corte)) && t.sitio == nil {
		return // no se ve, o son marcas de fuera del corte
	}
	if op == "sh" {
		ops := t.n.operandosDe(t.n.ops[k])
		if len(ops) > 0 {
			nombre, _ := ops[len(ops)-1].(pdfName)
			cat, _ := t.n.d.resolver(t.n.recursos["Shading"]).(pdfDict)
			t.degradado(cat[nombre], f.Rect)
		}
		t.hastaElCorte(tipoDegradado, f.Rect)
		return
	}
	pide := comoSePinta(op)
	seNota := false
	if pide.relleno {
		t.poner(tipoForma, t.tinta.relleno, f.Rect, t.tinta.op)
		seNota = !t.tinta.relleno.lisa().blanca()
		if caja, hay := t.n.cajaPintada(r.trazado, k, r.estado().ctm); hay && seNota && !f.dibuja && !pide.trazo {
			t.raya(min(caja[2]-caja[0], caja[3]-caja[1]), f.Rect)
		}
	}
	if pide.trazo {
		t.poner(tipoForma, t.tinta.trazo, f.Rect, t.tinta.opTrazo)
		if !t.tinta.trazo.lisa().blanca() {
			seNota = true
			t.raya(f.Grosor, f.Rect)
		}
	}
	if seNota {
		t.hastaElCorte(tipoForma, f.Rect)
	}
}

func (t *lectorDeImprenta) raya(grosor float64, caja [4]float64) {
	if grosor *= t.r.unidad; grosor < rayaMasFina-0.005 {
		t.r.apuntar(imprentaRayaFina, imprentaAviso, SitioDeImprenta{Rect: t.caja(caja), Valor: grosor}, false)
	}
}

// hastaElCorte dice si algo que llega al borde de la hoja no lo pasa lo bastante: al cortar, un
// milímetro de más deja una raya blanca.
func (t *lectorDeImprenta) hastaElCorte(que string, caja [4]float64) {
	if t.sitio != nil {
		return
	}
	c, corte := cajaComun(caja, t.r.p.media), t.r.corte
	sangre := t.r.o.Sangre * puntosPorMilimetro / t.r.unidad
	if cajaVacia(cajaComun(c, corte)) {
		return
	}
	corta := func(borde, corte float64) bool { // los dos, hacia fuera
		return borde > corte-holguraDelCorte && borde < corte+sangre-holguraDelCorte
	}
	if corta(-c[0], -corte[0]) || corta(-c[1], -corte[1]) || corta(c[2], corte[2]) || corta(c[3], corte[3]) {
		t.r.apuntar(imprentaSinSangre, imprentaAviso, SitioDeImprenta{Rect: &c, Detalle: que}, false)
	}
}

func (t *lectorDeImprenta) texto(x *textoMostrado) {
	caja := cajaComun(x.caja(), x.recorte.caja)
	modo := x.st.modoRender
	if modo%4 == 3 || x.st.alfaRelleno == 0 && modo%4 != 1 || cajaVacia(cajaComun(caja, t.r.corte)) {
		return
	}
	modo %= 4
	em := x.letras[0].estilo.em() * t.r.unidad
	if modo != 1 {
		t.poner("texto", t.tinta.relleno, caja, t.tinta.op)
		if t.tinta.relleno.lisa().variasTintas() && em < letraPequena {
			t.r.apuntar(imprentaLetraEnVarias, imprentaAviso, SitioDeImprenta{Rect: t.caja(caja), Valor: em}, false)
		}
	}
	if modo == 1 || modo == 2 {
		t.poner("texto", t.tinta.trazo, caja, t.tinta.opTrazo)
	}
	margen := t.r.o.Margen*puntosPorMilimetro/t.r.unidad - holguraDelCorte
	if c := t.r.corte; caja[0] < c[0]+margen || caja[1] < c[1]+margen || caja[2] > c[2]-margen || caja[3] > c[3]-margen {
		t.r.apuntar(imprentaCercaDelCorte, imprentaAviso, SitioDeImprenta{Rect: t.caja(caja)}, false)
	}
}

// laFuente dice si la letra con la que se escribe no va dentro del fichero: la imprenta pondrá
// otra, y la copia, una parecida si la hay (pdfincrustar.go). La de un texto invisible, como el
// que se reconoce en un escaneo, no hace falta.
func (t *lectorDeImprenta) laFuente(suyos []*textoMostrado) {
	if t.tinta.modo == 3 {
		return
	}
	cat, _ := t.n.d.resolver(t.n.recursos["Font"]).(pdfDict)
	f, _ := t.n.d.resolver(cat[t.tinta.fuente]).(pdfDict)
	nombre, falta := t.n.d.fuenteQueFalta(f)
	if !falta || t.r.fuentes[nombre] {
		return
	}
	t.r.fuentes[nombre] = true
	s := SitioDeImprenta{Detalle: nombre, Rect: t.sitio}
	if len(suyos) > 0 {
		s.Rect = t.caja(cajaComun(suyos[0].caja(), suyos[0].recorte.caja))
	}
	if t.r.letras.tieneRemedio(t.n.d, f) {
		t.r.apuntar(imprentaLetraParecida, imprentaAviso, s, true)
		return
	}
	t.r.apuntar(imprentaSinFuente, imprentaError, s, true)
}

// dibujo mira una imagen o entra en un formulario.
func (t *lectorDeImprenta) dibujo(k int, r *lecturaDeNivel) {
	if im, ok := t.n.imagen(k, r.estado()); ok {
		t.imagen(im)
		return
	}
	if t.n.ops[k].op != "Do" || len(t.abiertos) >= maxFormulariosDentro || !t.n.l.contarFormulario() {
		return
	}
	f := t.n.nivelDeFormulario(k, r.estado())
	if f == nil || slices.Contains(t.abiertos, f.st) || t.n.l.ocOculto(f.st.Dict["OC"]) {
		return
	}
	dentro := &lectorDeImprenta{r: t.r, textos: t.textos, sitio: t.sitio}
	dentro.camino, dentro.abiertos, dentro.juntos = append(slices.Clip(t.camino), k), append(slices.Clip(t.abiertos), f.st), t.juntos
	dentro.leer(f, t.e.estado, t.tinta)
}

func (t *lectorDeImprenta) imagen(im ObjetoDePagina) {
	if cajaVacia(cajaComun(im.Rect, t.r.corte)) && t.sitio == nil {
		return
	}
	dict := im.st.Dict
	if _, conMascara := t.n.d.resolver(dict["SMask"]).(*pdfStream); conMascara {
		t.r.apuntar(imprentaTransparencia, imprentaNota, SitioDeImprenta{}, true)
	}
	t.resolucion(im)
	if im.EsMascara {
		t.poner("imagen", t.tinta.relleno, im.Rect, t.tinta.op)
	} else {
		t.colorDeImagen(im)
	}
	t.hastaElCorte("imagen", im.Rect)
}

// resolucion dice cuántos puntos por pulgada le quedan al tamaño al que se pinta.
func (t *lectorDeImprenta) resolucion(im ObjetoDePagina) {
	if min(im.Ancho, im.Alto) < pocosPixeles {
		return
	}
	e := im.esquinas
	ancho, alto := math.Hypot(e[1][0]-e[0][0], e[1][1]-e[0][1]), math.Hypot(e[3][0]-e[0][0], e[3][1]-e[0][1])
	ppp := min(float64(im.Ancho)/ancho, float64(im.Alto)/alto) * 72 / t.r.unidad
	pide := t.r.o.PPP
	if im.EsMascara || comoEnteroDe(t.n.d, primeroDe(im.st.Dict, "BitsPerComponent", "BPC")) == 1 {
		pide = t.r.o.PPPLinea
	}
	s := SitioDeImprenta{Rect: t.caja(im.Rect), Valor: math.Round(ppp)}
	switch {
	case ppp < pide*partePeor:
		t.r.apuntar(imprentaBorrosa, imprentaError, s, false)
	case ppp < pide:
		t.r.apuntar(imprentaJusta, imprentaAviso, s, false)
	}
}

func (t *lectorDeImprenta) colorDeImagen(im ObjetoDePagina) {
	x, ya := t.r.imagenes[im.st]
	if !ya {
		x = t.r.medirImagen(t.n.l, im.st, t.n.recursos)
		t.r.imagenes[im.st] = x
	}
	if len(x.espacio.nombres) == 0 {
		t.r.apuntar(imprentaEnPantalla, imprentaAviso, SitioDeImprenta{Rect: t.caja(im.Rect), Detalle: "imagen"}, true)
		return
	}
	t.r.usar(tintaPuesta{espacio: x.espacio}, true)
	if x.tinta > t.r.o.Tinta+0.5 {
		t.r.apuntar(imprentaTinta, imprentaAviso, SitioDeImprenta{Rect: t.caja(im.Rect), Detalle: "imagen", Valor: math.Round(x.tinta)}, true)
	}
}
