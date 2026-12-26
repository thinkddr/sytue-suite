// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/base64"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

/*
La LETRA DE LA PÁGINA en SVG: una tipografía hecha con los contornos que esa página pinta.

El SVG reemitía las del PDF y dejaba lo demás al navegador, y lo que se veía dependía de él:
una sin incrustar salía con la que hubiera en cada equipo; una que su saneador rechaza, con
otra; y si un glifo tenía dos códigos y el segundo no estaba en /Widths, su avance era 0 y
las letras de alrededor se deformaban para cuadrar la línea —el guion y «fi» de casi
cualquier documento de LaTeX—. El PNG no tiene ese problema: elige el contorno de cada
código, lo estrecha si toca y lo pone donde dice el PDF. Aquí se juntan ESOS contornos, con
las anchuras del PDF, en una tipografía OpenType por página, y cada glifo se pide por un
carácter de uso privado. El texto que se selecciona, se busca y se lee va aparte, encima y
transparente.

Los de una fuente del sistema no van en ella: con esa se pinta, no se reparte. Cada uno es un
dibujo en <defs> que se repite con <use>.
*/

// glifoSVG es un glifo de la página: su contorno en em, con la y hacia arriba, vacío si no
// pinta nada, y cómo se pide: el carácter privado en la letra de la página o, si no está en
// ella, el identificador de su dibujo.
type glifoSVG struct {
	runa   rune
	dibujo string
	forma  []segmentoT1
}

type claveGlifoSVG struct {
	f      *fuentePDF
	codigo uint32
	texto  string
}

// letraDeSVG es la tipografía de una página según se va llenando.
type letraDeSVG struct {
	familia string
	// r no pinta: con él se piden los contornos por el mismo camino que el PNG.
	r       *rasterizador
	glifos  map[claveGlifoSVG]glifoSVG
	cs      [][]byte
	orden   []string
	avances []float64
	runas   map[uint16]uint16
	// clases son las reglas de CSS de la página, por regla.
	clases        map[string]string
	reglasDeClase strings.Builder
}

// Los caracteres de uso privado del plano básico, menos el último, que es la manzana de
// Apple.
const (
	primeraRunaSVG = 0xE000
	ultimaRunaSVG  = 0xF8FE
	// unidadesLetraSVG son las de la letra de la página: con 4096 por em, redondear un
	// punto a entero no se ve ni a la mayor ampliación.
	unidadesLetraSVG = 4096
	// milesimas son las unidades por em de un glifo suelto en <defs>.
	milesimas = 1000
)

func nuevaLetraDeSVG(familia string) *letraDeSVG {
	return &letraDeSVG{
		familia: familia,
		r:       &rasterizador{escala: 1, estiroX: 1, estiroY: 1},
		glifos:  map[claveGlifoSVG]glifoSVG{},
		cs:      [][]byte{{139, 14}},
		orden:   []string{".notdef"},
		avances: []float64{0},
		runas:   map[uint16]uint16{},
		clases:  map[string]string{},
	}
}

// glifo es el de ese código, que se añade la primera vez que se pide.
func (l *letraDeSVG) glifo(e *ejecucion, f *fuentePDF, g glifo) glifoSVG {
	clave := claveGlifoSVG{f: f, codigo: g.codigo, texto: g.texto}
	if v, ok := l.glifos[clave]; ok {
		return v
	}
	l.r.deSistema = false
	v := glifoSVG{forma: l.contorno(e, f, g)}
	if runa := primeraRunaSVG + len(l.cs) - 1; l.r.deSistema || f.delSistema || runa > ultimaRunaSVG {
		if len(v.forma) > 0 {
			v.dibujo = e.l.id("g")
			e.l.defsEscribir(`<path id="` + v.dibujo + `" d="` + trazadoDeGlifo(v.forma, matriz{milesimas, 0, 0, milesimas, 0, 0}, 1) + `"/>`)
		}
	} else {
		in := interpreteType1{segs: v.forma, ancho: g.ancho / 1000}
		for i := range in.segs {
			for k := range in.segs[i].p {
				p := &in.segs[i].p[k]
				*p = puntoT1{math.Round(p.x*unidadesLetraSVG) / unidadesLetraSVG, math.Round(p.y*unidadesLetraSVG) / unidadesLetraSVG}
			}
		}
		n := len(l.cs)
		l.cs = append(l.cs, in.charstringT2([6]float64{unidadesLetraSVG, 0, 0, unidadesLetraSVG, 0, 0}))
		l.orden = append(l.orden, strconv.FormatInt(int64(n), 36))
		l.avances = append(l.avances, max(g.ancho, 0))
		l.runas[uint16(runa)] = uint16(n) //nolint:gosec // G115: los dos por debajo de 0xF8FF
		v.runa = rune(runa)
	}
	l.glifos[clave] = v
	return v
}

// contorno pide el del glifo por el camino del PNG, a un em de tamaño y en el origen.
func (l *letraDeSVG) contorno(e *ejecucion, f *fuentePDF, g glifo) []segmentoT1 {
	cara, upem := f.caraSfnt()
	if cara == nil || upem <= 0 {
		return nil
	}
	var forma []segmentoT1
	l.r.capta = &forma
	previo, tamano := e.l.r, e.estado.tamano
	e.l.r, e.estado.tamano = l.r, 1
	defer func() { e.l.r, e.estado.tamano, l.r.capta = previo, tamano, nil }()
	trm, s := f.estrecharGlifos(cara, upem, &l.r.buf, identidad)
	e.dibujarGlifo(f, g, glifoEnSuSitio{cara: cara, upem: upem, trm: trm, estrecho: s, extendida: f.reservaExtendida()})
	return forma
}

// captarSegmentos apunta un contorno en vez de pintarlo.
func (r *rasterizador) captarSegmentos(segs []sfnt.Segment, trm matriz, local func(x, y fixed.Int26_6) (float64, float64)) {
	var act puntoT1
	pt := func(a fixed.Point26_6) puntoT1 {
		x, y := local(a.X, a.Y)
		return puntoT1{trm[0]*x + trm[2]*y + trm[4], trm[1]*x + trm[3]*y + trm[5]}
	}
	for _, s := range segs {
		switch s.Op {
		case sfnt.SegmentOpMoveTo:
			act = pt(s.Args[0])
			*r.capta = append(*r.capta, segmentoT1{op: 'm', p: [3]puntoT1{act}})
		case sfnt.SegmentOpLineTo:
			act = pt(s.Args[0])
			*r.capta = append(*r.capta, segmentoT1{op: 'l', p: [3]puntoT1{act}})
		case sfnt.SegmentOpQuadTo:
			c, fin := pt(s.Args[0]), pt(s.Args[1])
			*r.capta = append(*r.capta, segmentoT1{op: 'c', p: [3]puntoT1{
				{act.x + 2.0/3.0*(c.x-act.x), act.y + 2.0/3.0*(c.y-act.y)},
				{fin.x + 2.0/3.0*(c.x-fin.x), fin.y + 2.0/3.0*(c.y-fin.y)},
				fin,
			}})
			act = fin
		case sfnt.SegmentOpCubeTo:
			act = pt(s.Args[2])
			*r.capta = append(*r.capta, segmentoT1{op: 'c', p: [3]puntoT1{pt(s.Args[0]), pt(s.Args[1]), act}})
		}
	}
}

// captarPoligonos apunta los símbolos dibujados a mano, que ya vienen aplanados.
func (r *rasterizador) captarPoligonos(subs [][]punto) {
	for _, sub := range subs {
		for i, p := range sub {
			op := byte('l')
			if i == 0 {
				op = 'm'
			}
			*r.capta = append(*r.capta, segmentoT1{op: op, p: [3]puntoT1{{float64(p.x), float64(p.y)}}})
		}
	}
}

// reglas es el CSS de la página: su letra y las dos capas de texto, la que se ve y la que se
// selecciona. Una página que va pintada solo lleva la segunda.
func (l *letraDeSVG) reglas(pintada bool) string {
	if pintada {
		return "<style>" + l.reglaSeleccion() + "</style>"
	}
	fuente := ""
	if len(l.cs) > 1 {
		if datos, ok := l.otf(); ok {
			fuente = `@font-face{font-family:"` + l.familia + `";src:url("data:font/otf;base64,` + base64.StdEncoding.EncodeToString(datos) + `")}`
		}
	}
	return "<style>" + fuente + "." + l.familia + `v{font-family:"` + l.familia + `";text-rendering:geometricPrecision;` +
		`-webkit-user-select:none;user-select:none;pointer-events:none}` + l.reglaSeleccion() + l.reglasDeClase.String() + "</style>"
}

func (l *letraDeSVG) reglaSeleccion() string {
	// El navegador le pone su white-space a cada <text>: dicho más arriba, juntaba los espacios
	// seguidos y corría las letras que van detrás.
	return "." + l.familia + "t{font-family:Arial,Helvetica,sans-serif;fill:#000;fill-opacity:0}." + l.familia + "t text{white-space:pre}"
}

func (l *letraDeSVG) otf() ([]byte, bool) {
	// /FontMatrix: 1/4096, en vez de la milésima de serie.
	matrizTop := []byte{}
	for _, v := range []string{"0.000244140625", "0", "0", "0.000244140625", "0", "0"} {
		matrizTop = realDictCFF(matrizTop, v)
	}
	cff := armarCFFSimple("SytuePDF", l.orden, l.cs, nil, append(matrizTop, 12, 7))
	otf := sfntNuevo(0x4F54544F, "CFF ", cff)
	tablas := tablasMetricasCFF(&infoCFF{upem: unidadesLetraSVG, numGlifos: len(l.cs)}, l.avances)
	for _, tag := range []string{"head", "hhea", "hmtx", "maxp", "name"} {
		var ok bool
		if otf, ok = reemplazarTablaSfnt(otf, tag, tablas[tag]); !ok {
			return nil, false
		}
	}
	return reescribirCmapUnicodeTTF((&fuentePDF{nombreBase: "SytuePDF"}).completarMetadatosTTF(otf), l.runas)
}

// realDictCFF escribe un número real en un DICT de CFF (TN 5176, §4): medio byte por cifra.
func realDictCFF(b []byte, v string) []byte {
	cifras := make([]byte, 0, len(v)+2)
	for _, c := range []byte(v) {
		if c == '.' {
			cifras = append(cifras, 0xA)
		} else {
			cifras = append(cifras, c-'0')
		}
	}
	cifras = append(cifras, 0xF)
	if len(cifras)%2 == 1 {
		cifras = append(cifras, 0xF)
	}
	b = append(b, 30)
	for i := 0; i < len(cifras); i += 2 {
		b = append(b, cifras[i]<<4|cifras[i+1])
	}
	return b
}

// emitirGlifos escribe lo que se VE de una cadena. trm lleva del espacio de texto a la
// página.
func (e *ejecucion) emitirGlifos(f *fuentePDF, glifos []glifo, trm matriz) {
	if e.estado.modoRender == 3 || e.estado.modoRender == 7 {
		return
	}
	e.emitirLetraDelNavegador(f, glifos, trm)
	gs := make([]glifoSVG, len(glifos))
	pinta, enLetra := false, true
	for i, g := range glifos {
		gs[i] = e.l.letra.glifo(e, f, g)
		pinta = pinta || len(gs[i].forma) > 0
		enLetra = enLetra && gs[i].runa != 0
	}
	if !pinta {
		return
	}
	sitios := e.sitiosDeGlifos(f, glifos)
	if soloRelleno := e.estado.modoRender == 0 || e.estado.modoRender == 4; !soloRelleno || e.estado.patRelleno != nil {
		e.emitirTrazados(gs, sitios)
		return
	}
	if !enLetra {
		e.emitirDibujos(gs, sitios, trm)
		return
	}
	tamano, k, trm := e.tamanoSVG(trm)
	var texto, xs, ys strings.Builder
	natural, seguidos := 0.0, true
	for i, g := range gs {
		x, y := k*sitios[i].x, k*sitios[i].y
		seguidos = seguidos && math.Abs(x-natural) < 0.002*tamano && math.Abs(y) < 0.002*tamano
		natural = x + math.Round(max(glifos[i].ancho, 0)/1000*unidadesLetraSVG)/unidadesLetraSVG*tamano
		texto.WriteRune(g.runa)
		xs.WriteString(numDecimales(x, 4) + " ")
		ys.WriteString(numDecimales(-y, 4) + " ")
	}
	var b strings.Builder
	b.WriteString(`<text aria-hidden="true" class="` + e.l.letra.familia + `v" transform="` + matriz{1, 0, 0, -1, 0, 0}.por(trm).svg() +
		`" font-size="` + numDecimales(tamano, 4) + `" fill="` + e.estado.relleno + `"`)
	if !seguidos {
		b.WriteString(` x="` + strings.TrimSpace(xs.String()) + `" y="` + strings.TrimSpace(ys.String()) + `"`)
	}
	if e.estado.alfaRelleno < 1 {
		b.WriteString(` fill-opacity="` + num(e.estado.alfaRelleno) + `"`)
	}
	b.WriteString(">" + texto.String() + "</text>\n")
	e.l.conModo(e.estado.mezcla, func() { e.l.escribir(b.String()) })
}

// emitirLetraDelNavegador escribe lo que no sabe dibujar ninguna letra a mano: el chino o el
// árabe de una fuente sin incrustar, en la web o en un servidor, que no tienen las del
// sistema. Lo pone el navegador con las del equipo, como cualquier otro visor; en blanco no
// se sabría ni que hay algo escrito. Cada palabra va de una pieza, para que el árabe se una,
// y estirada hasta lo que ocupa en el PDF.
func (e *ejecucion) emitirLetraDelNavegador(f *fuentePDF, glifos []glifo, trm matriz) {
	tinta := e.tintaDelNavegador(f)
	if tinta == "" {
		return
	}
	falta := func(g glifo) bool {
		return len(e.l.letra.glifo(e, f, g).forma) == 0 && f.faltaLetra(g)
	}
	if !slices.ContainsFunc(glifos, falta) {
		return
	}
	sitios := e.sitiosDeGlifos(f, glifos)
	tamano, k, trm := e.tamanoSVG(trm)
	clase := e.l.letra.clase("font-family:" + f.familia + ";white-space:pre;-webkit-user-select:none;user-select:none;pointer-events:none")
	for i := 0; i < len(glifos); i++ {
		if !falta(glifos[i]) {
			continue
		}
		desde, texto, ancho := i, glifos[i].texto, e.avanceDeGlifo(f, glifos[i])
		for ; !f.vertical && i+1 < len(glifos) && falta(glifos[i+1]); i++ {
			texto += glifos[i+1].texto
			ancho += e.avanceDeGlifo(f, glifos[i+1])
		}
		var b strings.Builder
		b.WriteString(`<text aria-hidden="true" class="` + clase + `" transform="` + matriz{1, 0, 0, -1, 0, 0}.por(trm).svg() +
			`" font-size="` + numDecimales(tamano, 4) + `"` + tinta +
			` x="` + numDecimales(k*sitios[desde].x, 4) + `" y="` + numDecimales(-k*sitios[desde].y, 4) + `"`)
		if ancho *= k; ancho > 0 && !f.vertical {
			b.WriteString(` textLength="` + numDecimales(ancho, 4) + `" lengthAdjust="spacingAndGlyphs"`)
		}
		b.WriteString(">" + escaparXML(deLaPresentacion(ordenLogico(texto))) + "</text>\n")
		e.l.conModo(e.estado.mezcla, func() { e.l.escribir(b.String()) })
	}
}

// tintaDelNavegador son los atributos con que se pinta: el estilo de la letra, el relleno y
// el contorno, que es como muchos programas hacen la negrita. Vacía si es un patrón, que está
// en otras coordenadas.
func (e *ejecucion) tintaDelNavegador(f *fuentePDF) string {
	modo := e.estado.modoRender
	contorno, relleno := modo == 1 || modo == 2 || modo == 5 || modo == 6, e.estado.relleno
	if e.estado.patRelleno != nil || contorno && e.estado.patTrazo != nil {
		return ""
	}
	if modo == 1 || modo == 5 {
		relleno = "none"
	}
	a := ` fill="` + relleno + `"`
	if e.estado.alfaRelleno < 1 {
		a += ` fill-opacity="` + num(e.estado.alfaRelleno) + `"`
	}
	if contorno {
		m := e.estado.ctm
		grosor := max(e.estado.grosor, 0) * math.Sqrt(math.Abs(m[0]*m[3]-m[1]*m[2]))
		a += ` stroke="` + e.estado.trazo + `" stroke-width="` + numDecimales(grosor, 4) + `" stroke-opacity="` + num(e.estado.alfaTrazo) + `"`
	}
	if f.negrita {
		a += ` font-weight="bold"`
	}
	if f.italica {
		a += ` font-style="italic"`
	}
	return a
}

// faltaLetra dice si el glifo es de una fuente sin incrustar y se sabe qué carácter visible
// es: si no hay contorno para él, es que ninguna letra a mano lo tiene. Si va sin incrustar
// se sabe después de pedir su contorno.
func (f *fuentePDF) faltaLetra(g glifo) bool {
	r := primeraRuna(g.texto)
	return f.reserva && f.type3 == nil && r > ' ' && r != utf8.RuneError && !noSeEscribe(r) &&
		!unicode.In(r, unicode.Co, unicode.Z) && !f.sinGlifoDeReserva(g.codigo)
}

// tamanoSVG es el tamaño de la letra en puntos de la página, por cuánto se multiplica una
// distancia del espacio de texto para ponerla en él y la matriz que le queda. Un tamaño
// negativo le da la vuelta (§9.3.1) y el de SVG no puede serlo; y uno de 56 000 con una matriz
// de 0,0003 (issue5291.pdf de pdf.js) no lo pinta Chromium, que no pasa de 10 000.
func (e *ejecucion) tamanoSVG(trm matriz) (tamano, k float64, m matriz) {
	k = math.Sqrt(math.Abs(trm[0]*trm[3] - trm[1]*trm[2]))
	if !(k > 0) || math.IsInf(k, 0) {
		k = 1
	}
	if e.estado.tamano < 0 {
		k = -k
	}
	return e.estado.tamano * k, k, matriz{1 / k, 0, 0, 1 / k, 0, 0}.por(trm)
}

// sitiosDeGlifos es dónde empieza cada glifo en el espacio de texto, como en
// [ejecucion.dibujarTexto].
func (e *ejecucion) sitiosDeGlifos(f *fuentePDF, glifos []glifo) []puntoT1 {
	out := make([]puntoT1, len(glifos))
	d := 0.0
	for i, g := range glifos {
		out[i] = puntoT1{d, 0}
		if f.vertical {
			out[i] = puntoT1{-g.vx / 1000 * e.estado.tamano, d - g.vy/1000*e.estado.tamano}
		}
		d += e.avanceDeGlifo(f, g)
	}
	return out
}

// emitirTrazados escribe los glifos como trazados, en el espacio de usuario: con un patrón o
// con contorno tienen que ir por donde van las demás figuras, que el grosor de un contorno no
// lo escala la matriz de texto.
func (e *ejecucion) emitirTrazados(gs []glifoSVG, sitios []puntoT1) {
	m := matriz{e.estado.escalaH, 0, 0, 1, 0, e.estado.subida}.por(e.tm)
	modo := e.estado.modoRender
	for i, g := range gs {
		if len(g.forma) == 0 {
			continue
		}
		t := e.estado.tamano
		aqui := matriz{t, 0, 0, t, sitios[i].x, sitios[i].y}.por(m)
		var b strings.Builder
		b.WriteString(`<path aria-hidden="true" d="` + trazadoDeGlifo(g.forma, aqui, 4) + `"`)
		if !e.estado.ctm.esIdentidad() {
			b.WriteString(` transform="` + e.estado.ctm.svg() + `"`)
		}
		trazo := modo == 1 || modo == 2 || modo == 5 || modo == 6
		e.escribirRellenoYTrazo(&b, modo != 1 && modo != 5, trazo, false)
		b.WriteString("/>\n")
		e.l.conModo(e.estado.mezcla, func() { e.l.escribir(b.String()) })
	}
}

// trazadoDeGlifo es el `d` de un <path> con el contorno de un glifo llevado por la matriz.
func trazadoDeGlifo(forma []segmentoT1, m matriz, decimales int) string {
	var d strings.Builder
	pt := func(p puntoT1) string {
		return numDecimales(m[0]*p.x+m[2]*p.y+m[4], decimales) + " " + numDecimales(m[1]*p.x+m[3]*p.y+m[5], decimales)
	}
	for k, s := range forma {
		switch s.op {
		case 'm':
			if k > 0 {
				d.WriteByte('Z')
			}
			d.WriteString("M" + pt(s.p[0]))
		case 'l':
			d.WriteString("L" + pt(s.p[0]))
		case 'c':
			d.WriteString("C" + pt(s.p[0]) + " " + pt(s.p[1]) + " " + pt(s.p[2]))
		}
	}
	return d.String() + "Z"
}

// emitirDibujos escribe los glifos de una cadena uno a uno, con <use>: los que no van en la
// letra de la página.
func (e *ejecucion) emitirDibujos(gs []glifoSVG, sitios []puntoT1, trm matriz) {
	var b strings.Builder
	b.WriteString(`<g aria-hidden="true" fill="` + e.estado.relleno + `"`)
	if e.estado.alfaRelleno < 1 {
		b.WriteString(` fill-opacity="` + num(e.estado.alfaRelleno) + `"`)
	}
	b.WriteString(">")
	t := e.estado.tamano / milesimas
	for i, g := range gs {
		if len(g.forma) == 0 {
			continue
		}
		aqui := matriz{t, 0, 0, t, sitios[i].x, sitios[i].y}.por(trm)
		if g.dibujo == "" {
			// Uno de la letra de la página entre otros que no: suelto, como los demás.
			b.WriteString(`<path d="` + trazadoDeGlifo(g.forma, matriz{milesimas, 0, 0, milesimas, 0, 0}.por(aqui), 3) + `"/>`)
			continue
		}
		b.WriteString(`<use href="#` + g.dibujo + `" transform="` + aqui.svg() + `"/>`)
	}
	b.WriteString("</g>\n")
	e.l.conModo(e.estado.mezcla, func() { e.l.escribir(b.String()) })
}
