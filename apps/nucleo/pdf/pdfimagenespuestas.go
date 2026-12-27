// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"crypto/sha256"
	"math"
	"strconv"
	"strings"
)

// Las imágenes como se ven en la página: cada vez que se dibuja una es una imagen, aunque
// el objeto sea el mismo que en otra página, y también cuentan las de dentro de un
// formulario y las escritas en el propio contenido. Cambiarlas es cosa de
// pdfimagenescambiar.go. Las formas están en pdfformaspuestas.go.

// ObjetoDePagina es una imagen, una forma o un degradado dibujados en una página.
type ObjetoDePagina struct {
	// ID es el camino hasta su operador: «12», o «7.3» si es el tercero del formulario que
	// dibuja el séptimo. Solo vale para el documento que se ha leído.
	ID     string `json:"id"`
	Pagina int    `json:"pagina"`
	// Tipo es «forma» o «degradado»; una imagen no lo lleva.
	Tipo string `json:"tipo,omitempty"`
	// Rect es la caja, en la página, de lo que se ve de ella: sin lo que tapa su recorte.
	Rect [4]float64 `json:"rect"`
	// Torcida: ni derecha ni a escuadra, así que estirarla solo de un lado la deforma.
	Torcida   bool `json:"torcida,omitempty"`
	Ancho     int  `json:"ancho,omitempty"`
	Alto      int  `json:"alto,omitempty"`
	EsMascara bool `json:"es_mascara,omitempty"`
	// Repetida: el mismo objeto está también en los recursos de otra página.
	Repetida bool `json:"repetida,omitempty"`
	// Fija: no se puede sacar de donde está, solo cambiar por otra o quitar.
	Fija bool `json:"fija,omitempty"`
	// RecortadaConTexto: fija por estar recortada con letras (Tr 4..7); admite estrechar
	// Recorte y cambiar Opacidad sin sacar el objeto de su sitio.
	RecortadaConTexto bool `json:"recortada_con_texto,omitempty"`
	// Relleno y Trazo son los colores de una forma, «#rrggbb»; o «motivo», si es un dibujo o un
	// degradado. Vacíos si no los lleva. Grosor es el de su línea, en puntos.
	Relleno string  `json:"relleno,omitempty"`
	Trazo   string  `json:"trazo,omitempty"`
	Grosor  float64 `json:"grosor,omitempty"`
	// Opacidad va de 0 a 1; sin ella, no deja ver nada de lo de debajo.
	Opacidad *float64 `json:"opacidad,omitempty"`
	// Entera es la caja que tendría sin los recortes que le tapan una parte. Sin ella, se ve toda.
	Entera *[4]float64 `json:"entera,omitempty"`
	// Trazado son los pasos del trazado de una forma editable (hasta 200), en puntos de la página.
	Trazado []SegmentoDeTrazado `json:"trazado,omitempty"`

	esquinas [4][2]float64
	// dibuja: es un trazado con curvas o sesgado, y no un recuadro.
	dibuja bool
	objeto int
	st     *pdfStream
	// huella es la de lo que está escrito en el propio contenido, que no es un objeto.
	huella [sha256.Size]byte
}

const (
	// maxImagenesPorPagina acota cuántas se ofrecen de una página.
	maxImagenesPorPagina = 2000
	// maxFormulariosDentro acota cuántos formularios hay entre la página y la imagen.
	maxFormulariosDentro = 16
)

// recorteDePagina es lo que deja ver un recorte: una caja de la página.
type recorteDePagina struct {
	caja [4]float64
	// justo: es esa caja. Si no, es otra figura y esta, la caja en la que cabe.
	justo bool
}

// trozoRepetible es un operador de estado que hay que repetir para volver a donde se
// estaba: el texto dado o, sin él, contenido[ini:fin]. Un recorte se repite sin lo que
// pintaba, y guarda la CTM vigente al aplicarlo.
type trozoRepetible struct {
	ini, fin int
	texto    string
	recorta  bool
	ctm      matriz
}

func (t trozoRepetible) tamano() int { return t.fin - t.ini + len(t.texto) }

func (r recorteDePagina) y(otro recorteDePagina) recorteDePagina {
	return recorteDePagina{caja: cajaComun(r.caja, otro.caja), justo: r.justo && otro.justo}
}

// deja dice si el recorte no le quita nada a esos puntos.
func (r recorteDePagina) deja(puntos [4][2]float64) bool {
	const holgura = 0.01
	for _, p := range puntos {
		if p[0] < r.caja[0]-holgura || p[1] < r.caja[1]-holgura || p[0] > r.caja[2]+holgura || p[1] > r.caja[3]+holgura {
			return false
		}
	}
	return r.justo
}

func cajaComun(a, b [4]float64) [4]float64 {
	return [4]float64{max(a[0], b[0]), max(a[1], b[1]), min(a[2], b[2]), min(a[3], b[3])}
}

func cajaVacia(c [4]float64) bool { return c[2] <= c[0] || c[3] <= c[1] }

// nivelDeContenido es el contenido de la página o el de uno de sus formularios.
type nivelDeContenido struct {
	d         *PDFDoc
	l         *lienzo
	contenido []byte
	ops       []opDeContenido
	recursos  pdfDict
	propios   bool // los recursos son suyos, y no los de quien lo dibuja
	st        *pdfStream
	base      matriz // de su espacio al de la página
	recorte   recorteDePagina
	porLetras bool  // el nivel hereda un recorte con letras del padre
	cerrado   *bool // lo que dice cierra, una vez mirado
}

// estadoDeNivel es lo que un q guarda y su Q devuelve.
type estadoDeNivel struct {
	ctm     matriz // hasta la página
	recorte recorteDePagina
	// porLetras: recorta un texto (Tr 4 a 7), que no se puede repetir en otro sitio.
	porLetras bool
	repetir   []trozoRepetible
	tamano    int // lo que ocupa repetir
	vigentes  map[string]int
}

// lecturaDeNivel es por dónde va el recorrido de un nivel.
type lecturaDeNivel struct {
	n      *nivelDeContenido
	pila   []estadoDeNivel
	marcas []int // los BMC y BDC abiertos
	// ocultas es cuántas de ellas son de una capa apagada.
	ocultas map[int]bool
	enTexto bool
	letras  int // el Tr
	sobran  []int
	trazado int // dónde empieza el trazado abierto, o -1
	corta   bool
}

func (r *lecturaDeNivel) estado() *estadoDeNivel { return &r.pila[len(r.pila)-1] }

// nivelDePagina es el contenido de la página, tal cual se pinta.
func (l *lienzo) nivelDePagina(p PDFPagina, contenido []byte) *nivelDeContenido {
	recursos, _ := l.d.resolver(p.dict["Resources"]).(pdfDict)
	return &nivelDeContenido{
		d: l.d, l: l, contenido: contenido, ops: l.d.opsDeContenido(contenido), recursos: recursos, propios: true, base: identidad,
		recorte: recorteDePagina{caja: [4]float64{math.Inf(-1), math.Inf(-1), math.Inf(1), math.Inf(1)}, justo: true},
	}
}

// nivelDeFormulario es el del formulario que dibuja el operador k; nil si no es uno.
func (n *nivelDeContenido) nivelDeFormulario(k int, s *estadoDeNivel) *nivelDeContenido {
	st := n.dibuja(k)
	if st == nil {
		return nil
	}
	if sub, _ := n.d.resolver(st.Dict["Subtype"]).(pdfName); sub != "Form" {
		return nil
	}
	contenido, err := n.d.datosParaPintar(st)
	if err != nil {
		return nil
	}
	f := &nivelDeContenido{
		d: n.d, l: n.l, st: st, contenido: contenido, ops: n.d.opsDeContenido(contenido),
		recursos: n.recursos, base: n.d.matrizDe(st.Dict).por(s.ctm), recorte: s.recorte, porLetras: s.porLetras,
	}
	if propios, ok := n.d.resolver(st.Dict["Resources"]).(pdfDict); ok {
		f.recursos, f.propios = propios, true
	}
	if caja, ok := n.d.cajaDe(st.Dict["BBox"]); ok {
		f.recorte = f.recorte.y(recorteDeRect(f.base, caja))
	}
	return f
}

// matrizDe es la /Matrix de un formulario.
func (d *PDFDoc) matrizDe(dict pdfDict) matriz {
	m := identidad
	if arr, ok := d.resolver(dict["Matrix"]).(pdfArray); ok && len(arr) >= 6 {
		for i := range 6 {
			m[i] = comoReal(d.resolver(arr[i]))
		}
	}
	return m
}

func (d *PDFDoc) cajaDe(v pdfObj) ([4]float64, bool) {
	arr, ok := d.resolver(v).(pdfArray)
	if !ok || len(arr) < 4 {
		return [4]float64{}, false
	}
	var c [4]float64
	for i := range 4 {
		c[i] = comoReal(d.resolver(arr[i]))
	}
	return [4]float64{min(c[0], c[2]), min(c[1], c[3]), max(c[2], c[0]), max(c[3], c[1])}, true
}

// dibuja es el XObject del operador Do k.
func (n *nivelDeContenido) dibuja(k int) *pdfStream {
	o := n.ops[k]
	cat, _ := n.d.resolver(n.recursos["XObject"]).(pdfDict)
	st, _ := n.d.resolver(cat[o.nombre(len(o.operandos)-1)]).(*pdfStream)
	return st
}

// recorrerTodo lee el nivel y avisa, en `alPintar`, en cada Do y en cada imagen en línea que se ve y,
// en `antes`, de cada operador antes de aplicarlo.
func (n *nivelDeContenido) recorrerTodo(antes, alPintar func(k int, r *lecturaDeNivel)) *lecturaDeNivel {
	r := &lecturaDeNivel{
		n: n, trazado: -1, ocultas: map[int]bool{},
		pila: []estadoDeNivel{{ctm: n.base, recorte: n.recorte, porLetras: n.porLetras}},
	}
	for k, o := range n.ops {
		if antes != nil {
			antes(k, r)
		}
		switch {
		case o.op == "Do", o.op == "BI":
			if len(r.ocultas) == 0 {
				alPintar(k, r)
			}
		case o.op == "q":
			s := *r.estado()
			s.repetir, s.tamano, s.vigentes = nil, 0, nil
			r.pila = append(r.pila, s)
		case o.op == "Q":
			if len(r.pila) == 1 {
				r.sobran = append(r.sobran, k)
				continue
			}
			r.pila = r.pila[:len(r.pila)-1]
		case esDeTrazado[o.op]:
			if r.trazado < 0 {
				r.trazado = k
			}
			r.corta = r.corta || o.op[0] == 'W'
		case acabaTrazado[o.op]:
			r.recortar(k)
		default:
			r.otro(k, o)
		}
	}
	return r
}

var (
	esDeTrazado = map[string]bool{
		"m": true, "l": true, "c": true, "v": true, "y": true, "h": true, "re": true, "W": true, "W*": true,
	}
	acabaTrazado = map[string]bool{
		"n": true, "S": true, "s": true, "f": true, "F": true, "f*": true, "B": true, "B*": true, "b": true, "b*": true,
	}
)

// otro sigue los operadores que no son ni de trazado ni de pila.
func (r *lecturaDeNivel) otro(k int, o opDeContenido) {
	switch o.op {
	case "BT":
		r.enTexto = true
	case "ET":
		r.enTexto = false
	case "BMC", "BDC":
		r.marcas = append(r.marcas, k)
		if crudo, _ := r.n.d.propiedadesDeMarca(r.n.recursos, o.operandos); o.op == "BDC" && r.n.l.ocOculto(crudo) {
			r.ocultas[k] = true
		}
	case "EMC":
		if m := len(r.marcas); m > 0 {
			delete(r.ocultas, r.marcas[m-1])
			r.marcas = r.marcas[:m-1]
		}
	case "Tj", "TJ", "'", "\"":
		if r.letras >= 4 {
			r.estado().porLetras = true
		}
		if v := r.n.numeros(o); o.op == "\"" && len(v) >= 2 {
			r.guardarTexto("Tw", numPDF(v[0])+" Tw")
			r.guardarTexto("Tc", numPDF(v[1])+" Tc")
		}
	case "TD":
		// Deja puesto también el interlineado.
		if v := r.n.numeros(o); len(v) >= 2 {
			r.guardarTexto("TL", numPDF(-v[len(v)-1])+" TL")
		}
	case "cm":
		if v := r.n.numeros(o); len(v) >= 6 {
			s := r.estado()
			s.ctm = matriz(v[len(v)-6:]).por(s.ctm)
		}
		r.guardar(k, "")
	case "Tr":
		if v := r.n.numeros(o); len(v) > 0 {
			r.letras = int(v[len(v)-1])
		}
		r.guardar(k, o.op)
	default:
		if clase, ok := claseDeEstado[o.op]; ok {
			r.guardar(k, clase)
		}
	}
}

// claseDeEstado son los operadores de estado que duran más que su texto, y a cuál
// sustituyen: del ancho de línea solo cuenta el último. De los de color, elegir el espacio
// (o un color de los que lo llevan puesto) anula también el tono de antes.
var claseDeEstado = map[string]string{
	"gs": "", "w": "w", "J": "J", "j": "j", "M": "M", "d": "d", "ri": "ri", "i": "i",
	"g": "relleno", "rg": "relleno", "k": "relleno", "cs": "relleno", "sc": "tono de relleno", "scn": "tono de relleno",
	"G": "trazo", "RG": "trazo", "K": "trazo", "CS": "trazo", "SC": "tono de trazo", "SCN": "tono de trazo",
	"Tc": "Tc", "Tw": "Tw", "Tz": "Tz", "TL": "TL", "Ts": "Ts", "Tf": "Tf",
}

// guardar apunta el operador k entre lo que habría que repetir.
func (r *lecturaDeNivel) guardar(k int, clase string) {
	r.guardarTrozo(clase, trozoRepetible{ini: r.n.ops[k].ini, fin: r.n.ops[k].fin})
}

func (r *lecturaDeNivel) guardarTexto(clase, texto string) {
	r.guardarTrozo(clase, trozoRepetible{texto: texto})
}

func (r *lecturaDeNivel) guardarTrozo(clase string, t trozoRepetible) {
	s := r.estado()
	if clase != "" {
		if s.vigentes == nil {
			s.vigentes = map[string]int{}
		}
		r.anular(s, clase)
		if clase == "relleno" || clase == "trazo" {
			r.anular(s, "tono de "+clase)
		}
		s.vigentes[clase] = len(s.repetir)
	}
	s.repetir = append(s.repetir, t)
	s.tamano += t.tamano()
}

func (r *lecturaDeNivel) anular(s *estadoDeNivel, clase string) {
	if j, ya := s.vigentes[clase]; ya {
		s.tamano -= s.repetir[j].tamano()
		s.repetir[j] = trozoRepetible{}
		delete(s.vigentes, clase)
	}
}

// recortar cierra el trazado en el operador k y, si recorta, aplica el recorte.
func (r *lecturaDeNivel) recortar(k int) {
	desde, corta := r.trazado, r.corta
	r.trazado, r.corta = -1, false
	if desde < 0 || !corta {
		return
	}
	s := r.estado()
	s.recorte = s.recorte.y(r.n.recorteDelTrazado(desde, k, s.ctm))
	t := trozoRepetible{ini: r.n.ops[desde].ini, fin: r.n.ops[k-1].fin, recorta: true, ctm: s.ctm}
	s.repetir = append(s.repetir, t)
	s.tamano += t.tamano()
}

// recorteDelTrazado es la caja del trazado de los operadores [desde, hasta).
func (n *nivelDeContenido) recorteDelTrazado(desde, hasta int, m matriz) recorteDePagina {
	var puntos [][2]float64
	curvo, trozos := false, 0
	for _, o := range n.ops[desde:hasta] {
		v := n.numeros(o)
		switch o.op {
		case "re":
			if len(v) >= 4 {
				v = v[len(v)-4:]
				x, y, w, h := v[0], v[1], v[2], v[3]
				puntos = append(puntos, [2]float64{x, y}, [2]float64{x + w, y}, [2]float64{x + w, y + h}, [2]float64{x, y + h})
				trozos++
			}
			continue
		case "m":
			trozos++
		case "c", "v", "y":
			curvo = true
		}
		for i := 0; i+1 < len(v); i += 2 {
			puntos = append(puntos, [2]float64{v[i], v[i+1]})
		}
	}
	if len(puntos) == 0 {
		return recorteDePagina{justo: true} // un recorte sin área no deja ver nada
	}
	for i, p := range puntos {
		puntos[i][0], puntos[i][1] = puntoEn(m, p[0], p[1])
	}
	caja := cajaDePuntos(puntos)
	return recorteDePagina{caja: caja, justo: !curvo && trozos == 1 && esSuCaja(puntos, caja)}
}

func recorteDeRect(m matriz, c [4]float64) recorteDePagina {
	puntos := [][2]float64{{c[0], c[1]}, {c[2], c[1]}, {c[2], c[3]}, {c[0], c[3]}}
	for i, p := range puntos {
		puntos[i][0], puntos[i][1] = puntoEn(m, p[0], p[1])
	}
	caja := cajaDePuntos(puntos)
	return recorteDePagina{caja: caja, justo: esSuCaja(puntos, caja)}
}

func cajaDePuntos(puntos [][2]float64) [4]float64 {
	c := [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, p := range puntos {
		c = [4]float64{min(c[0], p[0]), min(c[1], p[1]), max(c[2], p[0]), max(c[3], p[1])}
	}
	return c
}

// esSuCaja dice si el polígono es un rectángulo a escuadra: cuatro esquinas de su caja,
// recorridas de una en una. La quinta, si está, cierra en la primera.
func esSuCaja(puntos [][2]float64, caja [4]float64) bool {
	const holgura = 0.01
	igual := func(a, b float64) bool { return math.Abs(a-b) <= holgura }
	if len(puntos) == 5 && igual(puntos[4][0], puntos[0][0]) && igual(puntos[4][1], puntos[0][1]) {
		puntos = puntos[:4]
	}
	if len(puntos) != 4 {
		return false
	}
	for i, p := range puntos {
		enX := igual(p[0], caja[0]) || igual(p[0], caja[2])
		enY := igual(p[1], caja[1]) || igual(p[1], caja[3])
		sig := puntos[(i+1)%4]
		if !enX || !enY || igual(p[0], sig[0]) == igual(p[1], sig[1]) && !cajaVacia(caja) {
			return false
		}
	}
	return true
}

// numeros son los operandos numéricos de un operador.
func (n *nivelDeContenido) numeros(o opDeContenido) []float64 {
	var out []float64
	lx := &pdfLexer{buf: n.contenido[o.ini:o.fin]}
	for {
		lx.saltarEspacios()
		antes := lx.pos
		if lx.pos >= len(lx.buf) || !empiezaOperando(lx.buf[lx.pos]) {
			return out
		}
		v, err := n.d.parsearObjeto(lx)
		if err != nil || lx.pos == antes {
			return out
		}
		if x, ok := numeroPDF(v); ok {
			out = append(out, x)
		}
	}
}

// imagen es la que dibuja el operador k; falso si no es una o no se ve nada de ella.
func (n *nivelDeContenido) imagen(k int, s *estadoDeNivel) (ObjetoDePagina, bool) {
	var im ObjetoDePagina
	o := n.ops[k]
	if o.op == "BI" {
		st, err := imagenEnLineaComoFlujo(n.d, n.contenido[o.ini+len("BI"):o.fin])
		if err != nil {
			return im, false
		}
		im.st, im.huella = st, sha256.Sum256(n.contenido[o.ini:o.fin])
	} else {
		im.st = n.dibuja(k)
		if im.st == nil {
			return im, false
		}
		if sub, _ := n.d.resolver(im.st.Dict["Subtype"]).(pdfName); sub != "Image" {
			return im, false
		}
		cat, _ := n.d.resolver(n.recursos["XObject"]).(pdfDict)
		im.objeto = numDeRef(cat[o.nombre(len(o.operandos)-1)])
	}
	if n.l.ocOculto(im.st.Dict["OC"]) {
		return im, false
	}
	im.esquinas = esquinasDe(s.ctm)
	im.Rect = cajaComun(cajaDePuntos(im.esquinas[:]), s.recorte.caja)
	if _, ok := s.ctm.inversa(); !ok || cajaVacia(im.Rect) {
		return im, false
	}
	im.Torcida = !esSuCaja(im.esquinas[:], cajaDePuntos(im.esquinas[:]))
	im.Ancho, im.Alto = n.l.tamanoImagen(im.st.Dict)
	im.EsMascara = esMascara(n.l, im.st.Dict)
	im.destapada(s.recorte)
	return im, true
}

// destapada apunta la caja que tendría sin ese recorte, si le tapa algo.
func (o *ObjetoDePagina) destapada(r recorteDePagina) {
	if !r.deja(o.esquinas) {
		caja := cajaDePuntos(o.esquinas[:])
		o.Entera = &caja
	}
}

// esquinasDe es dónde deja la matriz el cuadrado unidad, que es una imagen.
func esquinasDe(m matriz) [4][2]float64 {
	var out [4][2]float64
	for i, p := range [4][2]float64{{0, 0}, {1, 0}, {1, 1}, {0, 1}} {
		out[i][0], out[i][1] = puntoEn(m, p[0], p[1])
	}
	return out
}

func textoDeCamino(camino []int) string {
	partes := make([]string, len(camino))
	for i, k := range camino {
		partes[i] = strconv.Itoa(k)
	}
	return strings.Join(partes, ".")
}

// ImagenesDeLaPagina son las imágenes que se ven en una página, contada desde cero, en el
// orden en que se pintan.
func (d *PDFDoc) ImagenesDeLaPagina(pagina int) ([]ObjetoDePagina, error) {
	ims, err := d.objetosQueSeVen(pagina, false)
	return d.conLasRepetidas(ims), err
}

// ImagenesDeLasPaginas son las de varias. Una página que no se puede leer no tiene ninguna.
func (d *PDFDoc) ImagenesDeLasPaginas(paginas []int) []ObjetoDePagina {
	return d.objetosDeLasPaginas(paginas, false)
}

// ObjetosDeLasPaginas son las imágenes, las formas y los degradados.
func (d *PDFDoc) ObjetosDeLasPaginas(paginas []int) []ObjetoDePagina {
	return d.objetosDeLasPaginas(paginas, true)
}

func (d *PDFDoc) objetosDeLasPaginas(paginas []int, formas bool) []ObjetoDePagina {
	out := []ObjetoDePagina{}
	for _, i := range paginas {
		if os, err := d.objetosQueSeVen(i, formas); err == nil {
			out = append(out, os...)
		}
	}
	return d.conLasRepetidas(out)
}

func (d *PDFDoc) objetosQueSeVen(pagina int, formas bool) ([]ObjetoDePagina, error) {
	p, err := d.Pagina(pagina)
	if err != nil {
		return nil, err
	}
	contenido, err := d.contenidoParaPintar(p)
	if err != nil {
		return nil, err
	}
	return d.objetosColocados(p, contenido, pagina, formas), nil
}

func (d *PDFDoc) conLasRepetidas(ims []ObjetoDePagina) []ObjetoDePagina {
	paginas := d.paginasDeCadaImagen(ims)
	for i := range ims {
		ims[i].Repetida = paginas[ims[i].objeto] > 1
	}
	return ims
}

// paginasDeCadaImagen cuenta en cuántas páginas está al alcance cada uno de esos objetos.
// Se mira en los recursos, que es rápido: qué se dibuja de verdad se mira al cambiarlas.
func (d *PDFDoc) paginasDeCadaImagen(ims []ObjetoDePagina) map[int]int {
	buscadas := map[int]int{}
	for _, im := range ims {
		if im.objeto > 0 {
			buscadas[im.objeto] = 0
		}
	}
	if len(buscadas) == 0 {
		return nil
	}
	for i := range d.NumPaginas() {
		p, err := d.Pagina(i)
		if err != nil {
			continue
		}
		recursos, _ := d.resolver(p.dict["Resources"]).(pdfDict)
		for num := range d.xobjetosAlAlcance(recursos) {
			if n, ok := buscadas[num]; ok {
				buscadas[num] = n + 1
			}
		}
	}
	return buscadas
}

// xobjetosAlAlcance son los objetos del /XObject de unos recursos y de los de sus
// formularios.
func (d *PDFDoc) xobjetosAlAlcance(recursos pdfDict) map[int]bool {
	vistos := map[int]bool{}
	pendientes := []pdfDict{recursos}
	for len(pendientes) > 0 {
		r := pendientes[len(pendientes)-1]
		pendientes = pendientes[:len(pendientes)-1]
		cat, _ := d.resolver(r["XObject"]).(pdfDict)
		for _, v := range cat {
			num := numDeRef(v)
			if num <= 0 || vistos[num] || len(vistos) >= maxXObjectsRecorridos {
				continue
			}
			vistos[num] = true
			if st, ok := d.resolver(v).(*pdfStream); ok {
				if dentro, ok := d.resolver(st.Dict["Resources"]).(pdfDict); ok {
					pendientes = append(pendientes, dentro)
				}
			}
		}
	}
	return vistos
}
