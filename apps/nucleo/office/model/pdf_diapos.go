// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/base64"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/office/figuras"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
)

// El PDF de una presentación: cada diapositiva como se ve al presentarla —su fondo, su patrón, sus
// formas, sus imágenes recortadas y giradas, su texto con su letra, sus tablas y sus gráficos—, con
// el texto seleccionable y la estructura de un PDF accesible. Un px del escenario del editor es un
// punto: la página mide 960 × 540 en 16:9, las 13,333 pulgadas del .pptx.
//
// Las formas, los conectores, los gráficos y los diagramas son el SVG que pintan la web y la app
// nativa (office/figuras), pasado a operadores de PDF: no hay otra geometría.
//
// ponytail: la letra sale con las tres familias que se incrustan (pdffuente): Figtree, y Liberation
// Serif y Liberation Sans por las que se les parecen; una monoespaciada sale en Liberation Sans.
// Tampoco se acercan las letras (kerning).

// RepartoPDF es qué se pone en cada página del PDF de una presentación: vacío, una diapositiva por
// página; «notas», la diapositiva con las notas de quien presenta debajo; una cifra, un documento
// con esas diapositivas por página.
type RepartoPDF string

// RepartoNotas es la diapositiva con sus notas.
const RepartoNotas RepartoPDF = "notas"

// repartos son las columnas y las filas de cada documento.
var repartos = map[RepartoPDF][2]int{"2": {1, 2}, "3": {2, 3}, "4": {2, 2}, "6": {2, 3}, "9": {3, 3}}

// Valido dice si se sabe hacer ese reparto.
func (r RepartoPDF) Valido() bool { return r == "" || r == RepartoNotas || repartos[r] != [2]int{} }

// ImpresionDiapos es lo que se elige del PDF de una presentación. A cero es el de serie: una
// diapositiva por página y sin las ocultas, como al presentar.
type ImpresionDiapos struct {
	Reparto RepartoPDF
	Ocultas bool // salen también las ocultas, en su sitio
}

// ExportReparto es [ExportPDFDiapos] con lo que pide alguien de fuera, sin fiarse: solo de una
// presentación y con un reparto que se sepa hacer.
func ExportReparto(kind Kind, title, idioma string, que ImpresionDiapos, s *State) ([]byte, error) {
	if kind != KindPresentation || !que.Reparto.Valido() {
		return nil, ErrInvalidFormat
	}
	out, _, err := ExportPDFDiapos(title, idioma, que, s)
	return out, err
}

// ExportPDFDiapos genera el PDF de una presentación con lo elegido; un reparto que no se conoce es
// el de serie.
func ExportPDFDiapos(title, idioma string, que ImpresionDiapos, s *State) ([]byte, InformePDF, error) {
	d := pdfdoc.Nuevo(pdfdoc.Opciones{Titulo: title, Idioma: idioma, Fecha: time.Now()})
	var inf InformePDF
	p := nuevoPintorDiapos(d, slidesModelOf(title, s), &inf)
	visibles := p.visibles(que.Ocultas)
	switch rejilla, hay := repartos[que.Reparto]; {
	case hay:
		p.documento(visibles, rejilla, que.Reparto == "3")
	case que.Reparto == RepartoNotas:
		p.conNotas(visibles)
	default:
		for _, i := range visibles {
			d.Pagina(pdfdoc.Folio{Ancho: figuras.AnchoEscenario, Alto: p.alto}, false)
			p.diapo(i)
		}
	}
	out, err := d.Bytes()
	inf.ImagenesSinAlt, inf.Sustituidos = d.SinAlt(), d.Avisos()
	return out, inf, err
}

// pintorDiapos pinta diapositivas en un PDF, cada una desde la esquina de abajo a la izquierda y a su
// tamaño: quien la quiera en otro sitio o más pequeña, la mete en un Grupo.
type pintorDiapos struct {
	d    *pdfdoc.Doc
	m    slidesModel
	th   slideTheme
	alto float64 // del escenario, en px; el ancho es siempre el mismo
	inf  *InformePDF
}

func nuevoPintorDiapos(d *pdfdoc.Doc, m slidesModel, inf *InformePDF) *pintorDiapos {
	return &pintorDiapos{d: d, m: m, th: m.theme(), alto: math.Round(figuras.AnchoEscenario/m.slideAspect()*100) / 100, inf: inf}
}

// visibles son las diapositivas que se presentan; con ocultas, o si lo están todas, todas.
func (p *pintorDiapos) visibles(ocultas bool) []int {
	ocultas = ocultas || !slices.ContainsFunc(p.m.Slides, func(s slideT) bool { return !s.Hidden })
	out := make([]int, 0, len(p.m.Slides))
	for i, sl := range p.m.Slides {
		if !sl.Hidden || ocultas {
			out = append(out, i)
		}
	}
	return out
}

// Las páginas de un documento y las de notas: un A4 de pie con los márgenes justos.
const (
	margenReparto = 36.0
	pieReparto    = 48.0
	huecoReparto  = 18.0
	altoNotas     = 330.0 // lo más que mide la diapositiva sobre sus notas
	lineasReparto = 7     // las de tomar notas, junto a cada diapositiva
)

// documento reparte las diapositivas por páginas, en su orden y por filas. Con lineas, a la derecha
// de cada una van unas rayas para tomar notas.
func (p *pintorDiapos) documento(visibles []int, rejilla [2]int, lineas bool) {
	cols, filas := rejilla[0], rejilla[1]
	folio := pdfdoc.Folio{Ancho: pdfdoc.PageW, Alto: pdfdoc.PageH, Arriba: margenReparto, Derecha: margenReparto, Abajo: pieReparto, Izquierda: margenReparto}
	util, altura := folio.Util()
	w := (util - huecoReparto*float64(cols-1)) / float64(cols)
	h := (altura - huecoReparto*float64(filas-1)) / float64(filas)
	porPagina := cols * filas
	if lineas {
		porPagina = filas
	}
	k := min(w/figuras.AnchoEscenario, h/p.alto)
	for n, i := range visibles {
		if n%porPagina == 0 {
			p.d.Pagina(folio, true)
		}
		col, fila := n%porPagina%cols, n%porPagina/cols
		if lineas {
			col, fila = 0, n%porPagina
		}
		x := folio.Izquierda + float64(col)*(w+huecoReparto) + (w-k*figuras.AnchoEscenario)/2
		arriba := folio.Alto - folio.Arriba - float64(fila)*(h+huecoReparto) - (h-k*p.alto)/2
		p.reducida(i, x, arriba, k)
		if lineas {
			p.rayas(folio.Izquierda+w+huecoReparto, arriba, w, k*p.alto)
		}
	}
}

// reducida pinta la diapositiva a esa escala, con un filo que la separa del papel.
func (p *pintorDiapos) reducida(i int, x, arriba, k float64) {
	w, h := k*figuras.AnchoEscenario, k*p.alto
	p.d.Grupo(pdfdoc.Grupo{
		Matriz:   pdfdoc.Matriz{k, 0, 0, k, x, arriba - h},
		Recorte:  pdfdoc.RectPDF(0, p.alto, figuras.AnchoEscenario, p.alto),
		Opacidad: 1,
	}, func() { p.diapo(i) })
	p.d.Dibujo("0.6 G 0.5 w 0 0 "+figuras.N2(w)+" "+figuras.N2(h)+" re S\n", x, arriba, "")
}

func (p *pintorDiapos) rayas(x, arriba, w, h float64) {
	var b strings.Builder
	b.WriteString("0.7 G 0.5 w\n")
	for n := range lineasReparto {
		y := figuras.N2(h * float64(n+1) / lineasReparto)
		b.WriteString("0 " + y + " m " + figuras.N2(w) + " " + y + " l S\n")
	}
	p.d.Dibujo(b.String(), x, arriba, "")
}

// conNotas pone cada diapositiva en lo alto de una página y sus notas debajo, que siguen en otras si
// no caben.
func (p *pintorDiapos) conNotas(visibles []int) {
	folio := pdfdoc.Folio{Ancho: pdfdoc.PageW, Alto: pdfdoc.PageH, Arriba: pdfdoc.Margin, Derecha: pdfdoc.Margin, Abajo: pdfdoc.Margin, Izquierda: pdfdoc.Margin}
	util, _ := folio.Util()
	k := min(util/figuras.AnchoEscenario, altoNotas/p.alto)
	for _, i := range visibles {
		p.d.Pagina(folio, true)
		p.reducida(i, (folio.Ancho-k*figuras.AnchoEscenario)/2, folio.Alto-folio.Arriba, k)
		p.d.Hueco(k*p.alto + 24)
		for _, linea := range splitParagraphs(strings.TrimSpace(p.m.Slides[i].Notes)) {
			p.d.Parrafo(pdfdoc.Parrafo{Fragmentos: []pdfdoc.Fragmento{{Texto: linea}}, Tam: 12, Despues: 6})
		}
	}
}

// --- una diapositiva ---

// diapo pinta la diapositiva i como se ve al presentarla: el fondo, el patrón con las formas y las
// líneas de su diseño, sus cajas y encima sus conectores.
func (p *pintorDiapos) diapo(i int) {
	sl := p.m.Slides[i]
	tinta := "#" + p.th.Ink
	if p.m.tintaInvertida(sl) {
		tinta = "#" + p.th.Bg
	}
	p.d.Abrir("Sect")
	defer p.d.Cerrar()
	p.fondo(sl)
	cajas, lineas := p.patron(i)
	if len(cajas)+len(lineas) > 0 { // se repite en todas: no es contenido de esta
		p.d.Adorno(func() {
			for _, b := range cajas {
				p.caja(b, tinta)
			}
			p.conectores(lineas, nil, tinta)
		})
	}
	for _, b := range sl.Boxes {
		p.caja(b, tinta)
	}
	p.conectores(sl.Connectors, sl.Boxes, tinta)
}

func (p *pintorDiapos) fondo(sl slideT) {
	p.d.Fondo(0, p.alto, figuras.AnchoEscenario, p.alto, cmp.Or(normalizeColor(sl.Bg), p.th.Bg))
	datos, ok := mapaDeBits(fondoImagen(sl))
	if !ok {
		return
	}
	c, _ := recorteParaCubrir(datos, figuras.AnchoEscenario/p.alto)
	p.d.Adorno(func() {
		_ = p.imagen(pdfdoc.Imagen{Datos: datos}, c, 0, p.alto, figuras.AnchoEscenario, p.alto) // la que no se lee deja ver el color
	})
}

// patron son las cajas del patrón y las de su diseño para una diapositiva, con el número y el total
// puestos, y las líneas del diseño (`masterBoxesFor` y `layoutConnectorsFor`).
func (p *pintorDiapos) patron(i int) ([]slideBox, []slideConnector) {
	sl := p.m.Slides[i]
	if p.m.Master == nil || sl.HideMaster {
		return nil, nil
	}
	var cajas []slideBox
	var lineas []slideConnector
	k := slices.IndexFunc(p.m.Master.Layouts, func(l slideLayout) bool { return l.ID == sl.Layout })
	if sl.Layout == "" || k < 0 {
		cajas = slices.Clone(p.m.Master.Boxes)
	} else {
		l := p.m.Master.Layouts[k]
		if !l.HideMaster {
			cajas = slices.Clone(p.m.Master.Boxes)
		}
		cajas, lineas = append(cajas, l.Decor...), l.Connectors
	}
	campos := strings.NewReplacer("{n}", strconv.Itoa(i+1), "{total}", strconv.Itoa(len(p.m.Slides)))
	for j := range cajas {
		cajas[j].HTML = campos.Replace(cajas[j].HTML)
	}
	return cajas, lineas
}

// marcoCaja es el sitio de una caja en el PDF, sin girar.
type marcoCaja struct{ x, arriba, w, h float64 }

// caja pinta un objeto con su giro, su volteo, su opacidad y su sombra, y lo enlaza.
func (p *pintorDiapos) caja(b slideBox, tinta string) {
	r := figuras.RectDe(b.X, b.Y, b.W, b.H, p.alto)
	if r.W <= 0 || r.H <= 0 {
		return
	}
	mc := marcoCaja{x: r.X, arriba: p.alto - r.Y, w: r.W, h: r.H}
	cx, cy := mc.x+mc.w/2, mc.arriba-mc.h/2
	sen, cos := math.Sincos(b.Rot * math.Pi / 180)
	p.d.Grupo(pdfdoc.Grupo{Matriz: pdfdoc.Matriz{cos, -sen, sen, cos, 0, 0}.Sobre(cx, cy), Opacidad: opacidadCaja(b)}, func() {
		p.cuerpo(b, mc, tinta)
		p.reflejo(b, mc, tinta)
		if uri := htmltext.EnlaceWeb(b.Link); uri != "" {
			p.d.Enlazar(uri, cmp.Or(altDiapo(b.Alt), uri), mc.x, mc.arriba, mc.w, mc.h)
		}
	})
}

// cuerpo pinta un objeto con su volteo y sus efectos, y el texto de una forma.
func (p *pintorDiapos) cuerpo(b slideBox, mc marcoCaja, tinta string) {
	volteo := pdfdoc.Identidad
	if seVoltea(b) && b.FlipH {
		volteo[0] = -1
	}
	if seVoltea(b) && b.FlipV {
		volteo[3] = -1
	}
	p.d.Grupo(pdfdoc.Grupo{Matriz: volteo.Sobre(mc.x+mc.w/2, mc.arriba-mc.h/2), Opacidad: 1}, func() {
		p.conEfectos(b, mc, tinta)
	})
	if b.Kind == "shape" && !b.esLinea() { // el de una forma gira con ella, y ni se voltea ni da sombra
		p.texto(b, mc, cmp.Or(tintaPropia(b, tinta), normalizeColor(tinta)))
	}
}

// objeto pinta lo que es la caja, sin el texto de una forma.
func (p *pintorDiapos) objeto(b slideBox, mc marcoCaja, tinta string) {
	switch b.Kind {
	case "", "text":
		p.texto(b, mc, normalizeColor(tinta))
	case "shape":
		f := figuras.Forma{Forma: b.Shape, Relleno: b.Fill, Trazo: b.Stroke, Raya: b.Dash, Grosor: puntero(b.StrokeWidth), PuntaInicio: b.StartArrow}
		p.svg(f.SVG(mc.w, mc.h), mc, altDiapo(b.Alt))
	case "image":
		p.foto(b, mc)
	case "chart":
		p.grafico(b, mc, tinta)
	case "smartart":
		p.diagrama(b, mc, tinta)
	case "media":
		p.medio(b, mc, tinta)
	}
}

func puntero(v float64) *float64 {
	if v <= 0 {
		return nil
	}
	return &v
}

func (p *pintorDiapos) svg(svg []byte, mc marcoCaja, alt string, rotulos ...pdfdoc.Rotulo) {
	p.d.Dibujo(figuras.PDF(svg, p.d), mc.x, mc.arriba, alt, rotulos...)
}

func (p *pintorDiapos) conectores(con []slideConnector, cajas []slideBox, tinta string) {
	rects := make(map[string]figuras.Rect, len(cajas))
	for _, b := range cajas {
		rects[b.ID] = figuras.RectDe(b.X, b.Y, b.W, b.H, p.alto)
	}
	lista := make([]figuras.Conector, len(con))
	for i, c := range con {
		lista[i] = figuras.Conector{
			ID: c.ID, Trazado: c.Kind, Desde: extremoFigura(c.From), Hasta: extremoFigura(c.To),
			PuntaInicio: &con[i].StartArrow, PuntaFin: &con[i].EndArrow, Trazo: c.Stroke, Grosor: puntero(c.StrokeWidth), Raya: c.Dash,
		}
	}
	if svg := figuras.SVGConectores(figuras.Trazar(lista, rects, p.alto), p.alto, tinta, "", ""); svg != nil {
		p.svg(svg, marcoCaja{x: 0, arriba: p.alto}, "")
	}
}

func extremoFigura(e connectorEnd) figuras.Extremo {
	return figuras.Extremo{Caja: e.BoxID, Anclaje: e.Anchor, X: e.X, Y: e.Y}
}

// --- imágenes ---

// mapaDeBits son los bytes de una imagen incrustada (PNG, JPEG, GIF o WebP); nada que descargar.
func mapaDeBits(src string) ([]byte, bool) {
	if !reImagenIncrustada.MatchString(src) {
		return nil, false
	}
	datos, err := base64.StdEncoding.DecodeString(src[strings.IndexByte(src, ',')+1:])
	return datos, err == nil
}

// foto pinta una imagen entera y centrada en su caja, recortada si lo está.
func (p *pintorDiapos) foto(b slideBox, mc marcoCaja) {
	datos, ok := mapaDeBits(b.Src)
	if !ok {
		p.inf.ImagenesPerdidas++
		return
	}
	c, _ := recorteCaja(b)
	pintar := func() {
		if p.contenida(pdfdoc.Imagen{Datos: hornear(datos, b.Tone, slideCrop{}), Alt: altDiapo(b.Alt)}, c, mc) != nil {
			p.inf.ImagenesPerdidas++
		}
	}
	if b.adorno() {
		p.d.Adorno(pintar)
		return
	}
	pintar()
}

// contenida pinta lo que deja ver el recorte lo más grande que quepa en la caja (`object-fit:
// contain`).
func (p *pintorDiapos) contenida(img pdfdoc.Imagen, c slideCrop, mc marcoCaja) error {
	nw, nh, err := pdfdoc.MedidasImagen(img.Datos)
	if err != nil {
		return err
	}
	vw, vh := nw*(1-c.L-c.R), nh*(1-c.T-c.B)
	k := min(mc.w/vw, mc.h/vh)
	return p.imagen(img, c, mc.x+(mc.w-vw*k)/2, mc.arriba-(mc.h-vh*k)/2, vw*k, vh*k)
}

// imagen pone una imagen de modo que lo que deja ver el recorte llene ese rectángulo.
func (p *pintorDiapos) imagen(img pdfdoc.Imagen, c slideCrop, x, arriba, w, h float64) (err error) {
	img.Ancho, img.Alto = w/(1-c.L-c.R), h/(1-c.T-c.B)
	if c == (slideCrop{}) {
		return p.d.ColocarImagen(img, x, arriba)
	}
	p.d.Grupo(pdfdoc.Grupo{Recorte: pdfdoc.RectPDF(x, arriba, w, h), Opacidad: 1}, func() {
		err = p.d.ColocarImagen(img, x-c.L*img.Ancho, arriba+c.T*img.Alto)
	})
	return err
}

// --- gráficos, diagramas y medios ---

func (p *pintorDiapos) grafico(b slideBox, mc marcoCaja, tinta string) {
	if b.Chart == nil {
		return
	}
	g := b.Chart.figura()
	escena := figuras.EscenaDeGrafico(g, mc.w, mc.h)
	if escena.Vacia {
		return
	}
	alineaciones := map[figuras.Ancla]pdfdoc.Alineacion{figuras.AnclaMedio: pdfdoc.Centro, figuras.AnclaFin: pdfdoc.Derecha}
	var rotulos []pdfdoc.Rotulo
	for _, r := range escena.Rotulos(tinta) {
		rotulos = append(rotulos, pdfdoc.Rotulo{
			Fragmento: pdfdoc.Fragmento{Texto: r.Texto, Color: normalizeColor(r.Color)},
			X:         r.X, Base: r.Y, Tam: r.Tam, Alinear: alineaciones[r.Ancla],
		})
	}
	alt := ""
	if !b.adorno() {
		alt = cmp.Or(altDiapo(b.Alt), altDeGrafico(g))
	}
	p.svg(escena.SVG(mc.w, mc.h), mc, alt, rotulos...)
}

// altDeGrafico es lo que se dice de un gráfico sin texto alternativo: su título y sus datos, que
// valen en cualquier idioma.
func altDeGrafico(g *figuras.Grafico) string {
	categorias, series := figuras.Datos(g.Rejilla)
	var partes []string
	if t := strings.TrimSpace(g.Titulo); t != "" {
		partes = append(partes, t)
	}
	for _, s := range series {
		datos := make([]string, len(s.Valores))
		for i, v := range s.Valores {
			datos[i] = figuras.Numero(v)
			if i < len(categorias) && categorias[i] != "" {
				datos[i] = categorias[i] + " " + datos[i]
			}
		}
		lista := strings.Join(datos, ", ")
		if s.Nombre != "" {
			lista = s.Nombre + ": " + lista
		}
		partes = append(partes, lista)
	}
	return altDiapo(strings.Join(partes, ". "))
}

// diagrama pinta un SmartArt: sus nodos y sus flechas, y el texto de cada nodo como un párrafo.
func (p *pintorDiapos) diagrama(b slideBox, mc marcoCaja, tinta string) {
	if b.SmartArt == nil {
		return
	}
	niveles := make([]int, len(b.SmartArt.Items))
	for i, e := range b.SmartArt.Items {
		niveles[i] = int(acotar(math.Floor(e.Level), 0, 100))
	}
	disposicion := b.SmartArt.Layout
	if !figuras.DisposicionesSmart[disposicion] {
		disposicion = "list"
	}
	nodos, flechas := figuras.GeometriaSmart(disposicion, niveles, mc.w, mc.h)
	if len(nodos) == 0 {
		return
	}
	p.svg(figuras.SVGSmart(nodos, flechas, mc.w, mc.h, tinta), mc, altDiapo(b.Alt))
	for _, n := range nodos {
		letra := figuras.LetraNodo(n)
		_, margen := figuras.RellenoNodo(n)
		fr := pdfdoc.Fragmento{Texto: b.SmartArt.Items[n.I].Text, Color: normalizeColor(tinta), Familia: p.familia("", "")}
		c := pdfdoc.Cuadro{X: mc.x + n.X + margen, Arriba: mc.arriba - n.Y, Ancho: max(n.W-2*margen, 1), Alto: n.H, Vertical: pdfdoc.Centro}
		alinear := pdfdoc.Centro
		if disposicion == "list" { // con su viñeta delante
			punto := fr
			punto.Texto = "•"
			p.d.Grupo(pdfdoc.Grupo{Opacidad: 0.55}, func() {
				p.d.Dibujo("", c.X, c.Arriba, "", pdfdoc.Rotulo{Fragmento: punto, Base: n.H/2 + letra*0.35, Tam: letra})
			})
			alinear, c.X, c.Ancho = pdfdoc.Izquierda, c.X+letra*0.75, max(c.Ancho-letra*0.75, 1)
		}
		c.Bloques = []pdfdoc.BloqueCuadro{{
			Parrafo: pdfdoc.Parrafo{Fragmentos: []pdfdoc.Fragmento{fr}, Tam: letra, Alinear: alinear}, Familia: fr.Familia, Interlinea: 1.2,
		}}
		p.d.Cuadro(c, pdfdoc.RectPDF(mc.x+n.X, mc.arriba-n.Y, n.W, n.H))
	}
}

// Los dibujos de un vídeo y de un audio, los de la cinta (`editor/icons.tsx`), en su cuadro de 24.
const (
	trazoVideo = "M3.5 7.5 H13.5 A1.5 1.5 0 0 1 15 9 V15 A1.5 1.5 0 0 1 13.5 16.5 H3.5 A1.5 1.5 0 0 1 2 15 V9 A1.5 1.5 0 0 1 3.5 7.5 Z M15 11 L20 8 V16 L15 13 Z"
	trazoAudio = "M4.5 9.5 H8 L12 6.1 V17.9 L8 14.5 H4.5 Z M15.5 9.5 A4 4 0 0 1 15.5 14.5 M18 7.2 A7.5 7.5 0 0 1 18 16.8"
)

// medio pinta un vídeo o un audio como cuando no suena: su cartel, o un velo de la tinta, con el
// dibujo de lo que es.
func (p *pintorDiapos) medio(b slideBox, mc marcoCaja, tinta string) {
	lado := math.Round(acotar(min(mc.w, mc.h)*0.3, 12, 72))
	trazo, alfa, color := trazoVideo, 0.72, tinta
	if b.MediaType == "audio" {
		trazo = trazoAudio
	}
	cartel, ok := mapaDeBits(b.Poster)
	p.d.Adorno(func() {
		if ok && b.MediaType != "audio" && p.contenida(pdfdoc.Imagen{Datos: cartel}, slideCrop{}, mc) == nil {
			p.svg([]byte(`<svg><circle cx="`+figuras.N2(mc.w/2)+`" cy="`+figuras.N2(mc.h/2)+`" r="`+figuras.N2(lado/2+math.Round(lado*0.24))+
				`" fill="#000000" fill-opacity="0.45"/></svg>`), mc, "")
			alfa, color = 1, "#FFFFFF"
		} else {
			p.svg([]byte(`<svg><rect x="0" y="0" width="`+figuras.N2(mc.w)+`" height="`+figuras.N2(mc.h)+`" fill="`+tinta+`" fill-opacity="0.08"/></svg>`), mc, "")
		}
		k := lado / 24
		icono := figuras.PDF([]byte(`<svg><path d="`+trazo+`" fill="none" stroke="`+color+`" stroke-opacity="`+figuras.N2(alfa)+
			`" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>`), p.d)
		p.d.Dibujo(strconv.FormatFloat(k, 'f', 4, 64)+" 0 0 "+strconv.FormatFloat(k, 'f', 4, 64)+" "+
			figuras.N2((mc.w-lado)/2)+" "+figuras.N2((mc.h-lado)/2)+" cm\n"+icono, mc.x, mc.arriba, "")
	})
}
