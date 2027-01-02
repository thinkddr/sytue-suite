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

// Un PDF no dice qué es un título ni qué va detrás de qué: dice dónde pinta cada letra. Aquí
// se lee cada página como la leería una persona —párrafos, títulos, listas, tablas e
// imágenes, en su orden—, que es lo que necesitan un lector de pantalla
// (pdfetiquetar.go) y la vista refluida. Las agrupaciones de renglones son las del editor de
// texto (pdftextopuesto.go).

// Los tipos de estructura que se escriben (ISO 32000-1, §14.8.4). Sin tipo, porque un
// pdfName vale para mucho más que esto: donde se guardan como objeto va su conversión.
const (
	etDocumento  = "Document"
	etParrafo    = "P"
	etLista      = "L"
	etElemento   = "LI"
	etRotulo     = "Lbl"
	etCuerpo     = "LBody"
	etIndice     = "TOC"
	etEntrada    = "TOCI"
	etTabla      = "Table"
	etFila       = "TR"
	etCabecera   = "TH"
	etCelda      = "TD"
	etFigura     = "Figure"
	etPie        = "Caption"
	etEnlace     = "Link"
	etCampo      = "Form"
	etAnotacion  = "Annot"
	etArtefacto  = "Artifact"
	maxNivelDeEt = 6
)

// piezaDePagina es algo que se lee de una vez.
type piezaDePagina struct {
	tipo pdfName
	// caja va en los ejes de lectura de la página (lecturaDePagina.cx, sy).
	caja [4]float64
	// ops son los caminos de los operadores que la pintan, en su orden.
	ops   []string
	hijos []*piezaDePagina
	// orden es cuándo se pinta lo primero de ella.
	orden int
	// annots son las anotaciones que son suyas: la de un enlace, la de un campo.
	annots []pdfRef

	// De un texto.
	texto   string
	tam     float64
	negrita bool
	// renglones son también los que un dibujo lleva escritos dentro.
	renglones []*renglonDeTexto
	// punto: es el elemento de una lista, y su signo son los primeros `punto` operadores.
	conPunto bool
	punto    int
	// bloque distingue los párrafos que el editor junta: los de uno van seguidos. suyo es el de un
	// párrafo.
	bloque int
	suyo   *bloqueDeTexto
	// alPie distingue el pie de la cabecera, en lo que se repite en cada página.
	alPie bool
	// De una celda: cuántas filas y columnas ocupa. Existe aunque no tenga nada.
	filas, columnas int
	vacia           bool
	// lugar es, en el hijo de un texto, delante de cuál de los operadores de este va.
	lugar int
	// alt es lo que se dice en vez de una imagen, si lo dice su autor.
	alt string
	// conEjes: es un gráfico, con las cifras de sus ejes.
	conEjes bool
	// huella es, en una figura, la de cómo está hecha y dónde: la misma en otra página es un adorno.
	huella uint64
}

// lecturaDePagina es lo que hay que leer de una página, en su orden.
type lecturaDePagina struct {
	pagina PDFPagina
	indice int
	piezas []*piezaDePagina
	// cx y sy son el rumbo de sus renglones: en el papel, una hoja apaisada va de lado.
	cx, sy float64
	ancho  [4]float64 // la caja de la hoja en esos ejes
	rtl    bool
	// cajas es dónde pinta cada operador, en esos ejes.
	cajas map[string][4]float64
	// textos es lo que escribe cada uno.
	textos map[string]string
	// annots son sus enlaces, campos y comentarios, con su caja en esos ejes.
	annots []anotacionQueSeLee
	// adornos es el texto que su autor dice que no es contenido: una cabecera, el número de la página.
	adornos []*textoMostrado
}

// leerPagina la lee. No dice aún qué párrafos son títulos ni cabeceras de página: eso sale de
// verlas todas (clasificar).
//
// En fuentes se quedan las que prepara, para quien lee varias; con nil, no se guardan.
func (d *PDFDoc) leerPagina(i int, fuentes map[string]*fuentePDF) (*lecturaDePagina, error) {
	p, err := d.Pagina(i)
	if err != nil {
		return nil, err
	}
	contenido, err := d.contenidoParaPintar(p) // solo lee: un flujo roto no se lleva los demás
	if err != nil {
		return nil, err
	}
	fuera := d.artefactosDe(p, contenido)
	esDeFuera := func(camino string) bool { return enAlguno(fuera, camino) }
	l := &lecturaDePagina{pagina: p, indice: i, cx: 1, cajas: map[string][4]float64{}, textos: map[string]string{}}
	textos := slices.DeleteFunc(d.textosQueSeLeen(p, contenido, fuentes), func(x *textoMostrado) bool {
		if !esDeFuera(x.id()) {
			return false
		}
		l.adornos = append(l.adornos, x)
		return true
	})
	l.orientar(textos)
	for _, x := range textos {
		x.grupo = "" // al leer da igual que cada palabra vaya en su marca
		id, c := x.id(), x.puntas()
		l.textos[id] += textoDeLetras(x.letras)
		if ya, hay := l.cajas[id]; hay {
			l.cajas[id] = cajaQueJunta(ya, l.enSusEjes(c))
		} else {
			l.cajas[id] = l.enSusEjes(c)
		}
	}
	l.annots = d.anotacionesQueSeLeen(p)
	for k := range l.annots {
		l.annots[k].caja = l.cajaEnSusEjes(l.annots[k].caja)
	}
	rayas := l.rayas(d, contenido)
	objetos := slices.DeleteFunc(d.objetosColocados(p, contenido, i, true), func(o ObjetoDePagina) bool { return esDeFuera(o.ID) })
	renglones := enRenglones(sinIrHaciaAtras(textos))
	tablas, sueltos := l.conRayas(renglones, rejillas(rayas.hs, rayas.vs), l.graficos(objetos, renglones), rayas.rellenos, rayas.trazos)
	dibujos, sueltos := l.dibujos(objetos, tablas, sueltos)
	indices, sueltos := l.indices(sueltos)
	otras, sueltos := l.sinRayas(sueltos)
	l.piezas = slices.Concat(tablas, indices, otras)
	for n, b := range enBloques(sueltos) {
		l.piezas = append(l.piezas, l.parrafos(b, n)...)
	}
	l.imagenes(objetos, dibujos)
	l.ordenar()
	l.soltar(textos)
	return l, nil
}

// soltar deja, de lo que escribe cada operador, lo que hace falta con la página ya leída: dónde está,
// con qué y lo apuntado en su marca. Las letras las tiene su renglón. Con cientos de páginas no cabe
// todo lo demás.
func (l *lecturaDePagina) soltar(textos []*textoMostrado) {
	ligeros := map[*nivelDeContenido]*nivelDeContenido{}
	aligerar := func(x *textoMostrado) {
		n, ya := ligeros[x.nivel]
		if !ya {
			n = x.nivel
			if !slices.ContainsFunc(n.ops, func(o opDeContenido) bool { return o.op == "BDC" && o.nombre(0) == marcaDeRenglon }) {
				n = &nivelDeContenido{d: n.d, recursos: n.recursos}
			}
			ligeros[x.nivel] = n
		}
		if n != x.nivel {
			x.nivel, x.marcas = n, nil
		}
		x.entero, x.partes = nil, nil
	}
	for _, x := range textos {
		aligerar(x)
		x.letras = slices.Clone(x.letras[:1])
	}
	for _, x := range l.adornos {
		aligerar(x)
	}
}

// sinIrHaciaAtras pone de izquierda a derecha los trozos seguidos de un renglón que se pintan al
// revés, si alguno va pegado al siguiente: el «-» de «-309», detrás de su cifra.
func sinIrHaciaAtras(ts []*textoMostrado) []*textoMostrado {
	out := slices.Clone(ts)
	for i := 0; i < len(out); {
		n, pegado := i+1, false
		for ; n < len(out) && mismoRumbo(out[n-1], out[n]); n++ {
			x, y := out[n-1], out[n]
			em := x.letras[0].estilo.em()
			if math.Abs(y.b-x.b) > 0.01*em || y.hasta > x.a+0.1*em || y.deDerechaAIzquierda() {
				break
			}
			pegado = pegado || y.hasta > x.a-0.1*em
		}
		if pegado && !out[i].deDerechaAIzquierda() {
			slices.Reverse(out[i:n])
		}
		i = n
	}
	return out
}

// id es el camino del operador entero, aunque el texto sea solo una de sus celdas.
func (x *textoMostrado) id() string { return textoDeCamino(x.camino) }

// textosQueSeLeen son los que se ven y, donde no hay ninguno que se vea, los invisibles: la
// capa de texto de una página escaneada.
func (d *PDFDoc) textosQueSeLeen(p PDFPagina, contenido []byte, fuentes map[string]*fuentePDF) []*textoMostrado {
	todos := d.leerTextos(p, contenido, &lectorDeTexto{fuentes: fuentes})
	var vistos, ocultos []*textoMostrado
	for _, x := range todos {
		if x.seVe(p) {
			vistos = append(vistos, x)
		} else if x.st.modoRender == 3 {
			ocultos = append(ocultos, x)
		}
	}
	if len(vistos) == 0 {
		return ocultos
	}
	cajas := make([][4]float64, 0, len(vistos))
	for _, x := range vistos {
		cajas = append(cajas, x.caja())
	}
	for _, x := range ocultos {
		c := x.caja()
		if !slices.ContainsFunc(cajas, func(v [4]float64) bool { return !cajaVacia(cajaComun(c, v)) }) {
			vistos = append(vistos, x)
		}
	}
	return vistos
}

func (x *textoMostrado) caja() [4]float64 { return cajaDePuntos(x.puntas()) }

func (x *textoMostrado) puntas() [][2]float64 {
	abajo, arriba := x.letras[0].estilo.alto()
	a, hasta := x.extremos()
	return esquinasDelRenglon(x.cx, x.sy, a, x.b+abajo, hasta, x.b+arriba)
}

// enAlguno dice si el camino es uno de esos o cuelga de uno.
func enAlguno(caminos map[string]bool, camino string) bool {
	if len(caminos) == 0 {
		return false
	}
	for {
		if caminos[camino] {
			return true
		}
		i := strings.LastIndexByte(camino, '.')
		if i < 0 {
			return false
		}
		camino = camino[:i]
	}
}

// artefactosDe son los operadores que el autor ya dijo que no son contenido: una marca de
// agua, el número de la página.
func (d *PDFDoc) artefactosDe(p PDFPagina, contenido []byte) map[string]bool {
	out := map[string]bool{}
	l := &lienzo{d: d, ocgApagados: d.ocgApagados()}
	var leer func(n *nivelDeContenido, camino []int, abiertos []*pdfStream)
	leer = func(n *nivelDeContenido, camino []int, abiertos []*pdfStream) {
		mirar := func(k int, r *lecturaDeNivel) {
			suyo := append(slices.Clip(camino), k)
			op := n.ops[k].op
			if pinta[op] && slices.ContainsFunc(r.marcas, func(m int) bool { return n.ops[m].nombre(0) == etArtefacto }) {
				out[textoDeCamino(suyo)] = true
				return
			}
			if op != "Do" || len(abiertos) >= maxFormulariosDentro || !l.contarFormulario() {
				return
			}
			if f := n.nivelDeFormulario(k, r.estado()); f != nil && !slices.Contains(abiertos, f.st) {
				leer(f, suyo, append(slices.Clip(abiertos), f.st))
			}
		}
		n.recorrerTodo(mirar, func(int, *lecturaDeNivel) {})
	}
	leer(l.nivelDePagina(p, contenido), nil, nil)
	return out
}

// sesgoDeHoja es lo más que se tuerce una hoja, en tanto por uno: un escaneo mal puesto. Unas letras
// más en diagonal son una marca de agua o un sello.
const sesgoDeHoja = 0.35

// orientar elige los ejes en que se lee la hoja: los de la mayoría de sus letras.
func (l *lecturaDePagina) orientar(textos []*textoMostrado) {
	type rumbo struct{ cx, sy float64 }
	cuantas := map[rumbo]int{}
	// Sin letras, como se ve la hoja.
	mejor := rumbo{1, 0}
	switch l.pagina.Rotacion {
	case 90:
		mejor = rumbo{0, 1}
	case 180:
		mejor = rumbo{-1, 0}
	case 270:
		mejor = rumbo{0, -1}
	}
	rtl, ltr := 0, 0
	for _, x := range textos {
		r := rumbo{math.Round(x.cx*100) / 100, math.Round(x.sy*100) / 100}
		if cuantas[r] += len(x.letras); cuantas[r] > cuantas[mejor] && min(math.Abs(r.cx), math.Abs(r.sy)) < sesgoDeHoja {
			mejor = r
		}
		for _, letra := range x.letras {
			c, _ := utf8.DecodeRuneInString(letra.texto)
			if esRTL(c) {
				rtl++
			} else if unicode.IsLetter(c) {
				ltr++
			}
		}
	}
	h := math.Hypot(mejor.cx, mejor.sy)
	l.cx, l.sy, l.rtl = mejor.cx/h, mejor.sy/h, rtl > ltr
	l.ancho = l.cajaEnSusEjes(l.pagina.Caja)
}

// enPagina es la vuelta: dónde está en la página lo que ocupa esa caja en los ejes de lectura.
func (l *lecturaDePagina) enPagina(c [4]float64) [4]float64 {
	return cajaDePuntos(esquinasDelRenglon(l.cx, l.sy, c[0], c[1], c[2], c[3]))
}

func (l *lecturaDePagina) cajaEnSusEjes(c [4]float64) [4]float64 {
	puntas := puntasDeCaja(c)
	return l.enSusEjes(puntas[:])
}

// enSusEjes es la caja de esos puntos en los ejes de lectura.
func (l *lecturaDePagina) enSusEjes(puntos [][2]float64) [4]float64 {
	c := cajaDePuntos(nil)
	for _, p := range puntos {
		a, b := alRenglon(l.cx, l.sy, p[0], p[1])
		c = cajaQueJunta(c, [4]float64{a, b, a, b})
	}
	return c
}

// parrafos parte un bloque en sus párrafos.
func (l *lecturaDePagina) parrafos(b *bloqueDeTexto, n int) []*piezaDePagina {
	var out []*piezaDePagina
	desde := 0
	for i, r := range b.renglones {
		if r.sigue != saltoDuro && i+1 < len(b.renglones) {
			continue
		}
		z := l.parrafo(b.renglones[desde:i+1], n)
		z.suyo = b
		out = append(out, z)
		desde = i + 1
	}
	return out
}

func (l *lecturaDePagina) parrafo(rs []*renglonDeTexto, bloque int) *piezaDePagina {
	z := &piezaDePagina{tipo: etParrafo, caja: cajaDePuntos(nil), renglones: rs, bloque: bloque, orden: math.MaxInt}
	var texto strings.Builder
	var letras []letraPuesta
	for i, r := range rs {
		z.caja = cajaQueJunta(z.caja, l.enSusEjes(r.esquinas()))
		for _, x := range r.ops {
			if id := x.id(); len(z.ops) == 0 || z.ops[len(z.ops)-1] != id {
				z.ops = append(z.ops, id)
			}
			z.orden = min(z.orden, x.orden)
		}
		for _, x := range r.repintados {
			z.ops = append(z.ops, x.id())
		}
		suyo := textoDeLetras(r.letras)
		if r.sigue == saltoGuion {
			rs := []rune(suyo)
			suyo = string(rs[:sinGuionFinal(rs)])
		} else if i+1 < len(rs) {
			suyo += " "
		}
		texto.WriteString(suyo)
		letras = append(letras, r.letras...)
	}
	if e := estiloDominante(letras); e != nil {
		z.tam = math.Round(e.em()*10) / 10
		z.negrita = e.fuente.negrita
	}
	z.texto = strings.TrimSpace(texto.String())
	if trasElPunto(rs[0]) > 0 {
		z.conPunto = true
		z.punto = operadoresDelPunto(rs[0])
	}
	return z
}

func (r *renglonDeTexto) esquinas() [][2]float64 {
	x := r.ops[0]
	abajo, arriba := r.dominante.alto()
	return esquinasDelRenglon(x.cx, x.sy, r.a, r.b+abajo, r.hasta, r.b+arriba)
}

// operadoresDelPunto son cuántos operadores escriben solo el signo de una lista: cero, si va
// en el mismo que el texto.
func operadoresDelPunto(r *renglonDeTexto) int {
	signo := 0.0
	for _, l := range r.letras {
		if l.esEspacio() || l.esTabulador() {
			break
		}
		signo += l.ancho + l.tras
	}
	n := 0
	for _, x := range r.ops {
		if x.a >= r.a+signo || x.entero != x {
			break
		}
		if x.hasta > r.a+signo+0.3*r.em && strings.TrimSpace(textoDeLetras(x.letras)) != strings.TrimSpace(textoDeLetras(r.letras[:1])) {
			return 0
		}
		n++
	}
	if n == len(r.ops) {
		return 0
	}
	return n
}

const (
	// ladoMinimoDeFigura: más pequeña, una imagen es un adorno.
	ladoMinimoDeFigura = 12.0
	// casiTodaLaHoja: la que ocupa esa parte es un fondo o un escaneo.
	casiTodaLaHoja = 0.85
)

// imagenes añade las de la página y los dibujos. La que va detrás del texto es un fondo o lo
// escaneado (salvo si el único texto está en el margen, como un escaneo con numeración), y los
// pedazos en que algunos programas cortan una foto son una sola.
func (l *lecturaDePagina) imagenes(objetos []ObjetoDePagina, dibujos []*piezaDePagina) {
	var figuras []*piezaDePagina
	hayCuerpo := slices.ContainsFunc(l.piezas, func(z *piezaDePagina) bool {
		return !l.enElMargenVertical(z.caja)
	})
	for i, im := range objetos {
		if im.Tipo != "" || slices.ContainsFunc(dibujos, func(z *piezaDePagina) bool { return slices.Contains(z.ops, im.ID) }) {
			continue
		}
		caja := cajaComun(l.cajaEnSusEjes(im.Rect), l.ancho)
		if hayCuerpo && l.casiTodaLaHoja(caja) {
			continue
		}
		figuras = append(figuras, &piezaDePagina{tipo: etFigura, caja: caja, ops: []string{im.ID}, orden: maxOperadoresDeTexto + i, bloque: -1, huella: huellaDeFigura(objetos, []int{i}, nil)})
	}
	for _, f := range juntarPedazos(figuras) {
		if min(f.caja[2]-f.caja[0], f.caja[3]-f.caja[1]) >= ladoMinimoDeFigura {
			l.absorberRotulosDeImagen(f)
			l.piezas = append(l.piezas, f)
		}
	}
	l.piezas = append(l.piezas, dibujos...)
}

// enElMargenVertical dice si la caja cae entera en el margen superior o inferior de la hoja.
func (l *lecturaDePagina) enElMargenVertical(c [4]float64) bool {
	alto := l.ancho[3] - l.ancho[1]
	return alto > 0 && (c[1] >= l.ancho[3]-margenDePagina*alto || c[3] <= l.ancho[1]+margenDePagina*alto)
}

// absorberRotulosDeImagen junta con una foto que no llena la hoja los rótulos cortos escritos
// encima de ella (diagramas con texto superpuesto), dejando fuera párrafos largos y pies.
func (l *lecturaDePagina) absorberRotulosDeImagen(f *piezaDePagina) {
	if l.casiTodaLaHoja(f.caja) {
		return
	}
	var encima []*piezaDePagina
	letras := 0
	for _, z := range l.piezas {
		if z.tipo != etParrafo || len(z.renglones) == 0 || !casiDentro(f.caja, z.caja) {
			continue
		}
		if len(z.renglones) > 2 || len(strings.Fields(z.texto)) > palabrasDeEtiqueta || rePieDeFigura.MatchString(z.texto) {
			return // encima hay prosa o un pie: no es un diagrama con rótulos
		}
		letras += utf8.RuneCountInString(z.texto)
		if letras >= letrasDeProsa {
			return
		}
		encima = append(encima, z)
	}
	if len(encima) == 0 {
		return
	}
	absorbido := make(map[*piezaDePagina]bool, len(encima))
	for _, z := range encima {
		absorbido[z] = true
		f.ops = append(f.ops, z.ops...)
		f.renglones = append(f.renglones, z.renglones...)
		f.caja = cajaQueJunta(f.caja, z.caja)
	}
	l.piezas = slices.DeleteFunc(l.piezas, func(z *piezaDePagina) bool { return absorbido[z] })
}

// juntarPedazos une las imágenes que se tocan y encajan: del mismo ancho una sobre otra, o
// del mismo alto una al lado de otra.
func juntarPedazos(fs []*piezaDePagina) []*piezaDePagina {
	const cerca = 1.0
	igual := func(a, b float64) bool { return math.Abs(a-b) <= cerca }
	encajan := func(a, b [4]float64) bool {
		return igual(a[0], b[0]) && igual(a[2], b[2]) && (igual(a[1], b[3]) || igual(a[3], b[1])) ||
			igual(a[1], b[1]) && igual(a[3], b[3]) && (igual(a[0], b[2]) || igual(a[2], b[0]))
	}
	for junta := true; junta; {
		junta = false
		for i := 0; i < len(fs); i++ {
			for j := i + 1; j < len(fs); j++ {
				if !encajan(fs[i].caja, fs[j].caja) {
					continue
				}
				fs[i].caja = cajaQueJunta(fs[i].caja, fs[j].caja)
				fs[i].ops = append(fs[i].ops, fs[j].ops...)
				fs[i].huella = 31*fs[i].huella + fs[j].huella
				fs = slices.Delete(fs, j, j+1)
				junta = true
				j--
			}
		}
	}
	return fs
}

// maxPiezasQueSeOrdenan: con más, el orden es el que traen.
const maxPiezasQueSeOrdenan = 1500

// ordenar pone las piezas en su orden de lectura. El orden en que se pintan suele ser bueno,
// y dice cosas que no se ven (qué recuadro va antes): se respeta mientras no contradiga a la
// página, y si la contradice se lee por columnas.
func (l *lecturaDePagina) ordenar() {
	slices.SortStableFunc(l.piezas, func(a, b *piezaDePagina) int { return cmp.Compare(a.orden, b.orden) })
	l.intercalarFiguras()
	if len(l.piezas) <= maxPiezasQueSeOrdenan && contradice(l.piezas, l.rtl) {
		l.piezas = l.porColumnas(l.piezas)
	}
}

// saltosQueContradicen es a partir de qué parte de las piezas que comparten ancho van en el
// orden contrario al de la página para no fiarse de cómo se pintan.
const saltosQueContradicen = 0.3

// contradice dice si el orden que traen lee a menudo lo de abajo antes que lo de arriba, o la
// segunda columna antes que la primera (p. ej. una página girada pintada en orden de PDF).
func contradice(zs []*piezaDePagina, rtl bool) bool {
	pares, mal := 0, 0
	paresCol, malCol := 0, 0
	for i, a := range zs {
		for _, b := range zs[i+1:] {
			if compartenAncho(a.caja, b.caja) {
				pares++
				if a.caja[1]+a.caja[3] < b.caja[1]+b.caja[3] {
					mal++
				}
				continue
			}
			// Misma franja vertical en columnas distintas (solo texto/tablas): comprobar orden de columnas.
			if a.tipo != etFigura && b.tipo != etFigura && min(a.caja[3], b.caja[3])-max(a.caja[1], b.caja[1]) > 0 {
				paresCol++
				if (a.caja[0] > b.caja[0]) != rtl {
					malCol++
				}
			}
		}
	}
	return float64(mal) > saltosQueContradicen*float64(pares) ||
		paresCol >= 2 && float64(malCol) > saltosQueContradicen*float64(paresCol)
}

// intercalarFiguras coloca cada imagen, que no dice su orden, por dónde está.
func (l *lecturaDePagina) intercalarFiguras() {
	i := slices.IndexFunc(l.piezas, func(z *piezaDePagina) bool { return z.tipo == etFigura })
	if i < 0 {
		return
	}
	figuras := slices.Clone(l.piezas[i:])
	l.piezas = l.piezas[:i]
	for _, f := range figuras {
		l.piezas = slices.Insert(l.piezas, l.sitioDeFigura(f.caja), f)
	}
}

// sitioDeFigura es delante de lo primero que empieza por debajo de ella en su columna. Si en
// su columna no hay nada debajo, detrás de lo último que tiene encima; si tampoco, detrás de
// lo que tiene al lado, y si está sola en su altura, delante de lo que venga debajo.
func (l *lecturaDePagina) sitioDeFigura(f [4]float64) int {
	debajo := func(z *piezaDePagina) bool { return z.caja[3] <= f[1]+1 }
	suya := func(z *piezaDePagina) bool { return z.caja[0] < f[2] && z.caja[2] > f[0] }
	if i := slices.IndexFunc(l.piezas, func(z *piezaDePagina) bool { return debajo(z) && suya(z) }); i >= 0 {
		return i
	}
	encima, alLado := -1, -1
	for i, z := range l.piezas {
		switch {
		case suya(z) && z.caja[1] >= f[3]-1:
			encima = i
		case z.caja[1] < f[3] && z.caja[3] > f[1] && (z.caja[0] < f[0]) != l.rtl:
			alLado = i
		}
	}
	if en := max(encima, alLado); en >= 0 {
		return en + 1
	}
	if i := slices.IndexFunc(l.piezas, debajo); i >= 0 {
		return i
	}
	return len(l.piezas)
}

// antes dice si la pieza i se lee antes que la j por dónde están: si comparten ancho, la de
// arriba, y si no, la de la columna de antes, salvo que algo que cruza las dos vaya entre
// medias. `puentes` son las piezas lo bastante anchas para poder cruzar dos columnas.
func (l *lecturaDePagina) antes(zs []*piezaDePagina, puentes []int, i, j int) bool {
	a, b := zs[i].caja, zs[j].caja
	if compartenAncho(a, b) {
		return a[1]+a[3] > b[1]+b[3]
	}
	if (a[0] < b[0]) == l.rtl {
		return false
	}
	ay, by := a[1]+a[3], b[1]+b[3]
	if ay >= by {
		return true
	}
	for _, k := range puentes {
		if k == i || k == j {
			continue
		}
		c := zs[k].caja
		if cy := c[1] + c[3]; cy < by && cy > ay && compartenAncho(a, c) && compartenAncho(b, c) {
			return false
		}
	}
	return true
}

// compartenAncho dice si una cae sobre la otra al mirarlas de arriba abajo. Lo que apenas se
// monta no cuenta.
func compartenAncho(a, b [4]float64) bool {
	comun := min(a[2], b[2]) - max(a[0], b[0])
	return comun > 0.1*min(a[2]-a[0], b[2]-b[0])
}

// porColumnas las ordena de forma que cada una vaya detrás de las que se leen antes. Entre
// las que no se estorban manda el orden que traen.
func (l *lecturaDePagina) porColumnas(zs []*piezaDePagina) []*piezaDePagina {
	// Solo las piezas que tocan a dos que no comparten ancho pueden cruzar entre columnas.
	// Precalcularlas reduce porColumnas de O(N³) a O(N²) en páginas con cientos de bloques.
	var puentes []int
	for k, z := range zs {
		c := z.caja
		primero := -1
		for m, o := range zs {
			if m == k || !compartenAncho(c, o.caja) {
				continue
			}
			if primero < 0 {
				primero = m
				continue
			}
			if !compartenAncho(zs[primero].caja, o.caja) {
				puentes = append(puentes, k)
				break
			}
		}
	}
	puesta := make([]bool, len(zs))
	out := make([]*piezaDePagina, 0, len(zs))
	var poner func(j int)
	poner = func(j int) {
		puesta[j] = true
		for i := range zs {
			if !puesta[i] && l.antes(zs, puentes, i, j) {
				poner(i)
			}
		}
		out = append(out, zs[j])
	}
	for j := range zs {
		if !puesta[j] {
			poner(j)
		}
	}
	return out
}
