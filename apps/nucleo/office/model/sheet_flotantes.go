// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/json"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc/camino"
)

// Lo que flota sobre las celdas, en el papel: las imágenes, las formas y los cuadros de texto y,
// encima, los gráficos y las segmentaciones, con las mismas piezas y la misma escena que pintan la web y la app.

// flotante es un objeto de la hoja en px desde la esquina de A1, sin escalar.
type flotante struct {
	x, y, w, h float64
	objeto     pdfdoc.Objeto
}

// aEscala es como va al papel, a escala k.
func (f flotante) aEscala(k float64) pdfdoc.Objeto {
	k *= puntosPorPx
	o := f.objeto
	o.X, o.Y, o.W, o.H, o.Escala = f.x*k, f.y*k, f.w*k, f.h*k, k
	return o
}

// flotantes son los de una hoja, del que va debajo al que va encima.
func (l *libroImpreso) flotantes(nombre string, sd *sheetData) []flotante {
	graficos := sanearLista(sd.Charts, aspecto.GraficoCrudo.Sanear)
	out := make([]flotante, 0, len(sd.Figures)+len(graficos))
	// La posición se guarda desde la esquina del lienzo, con los encabezados dentro.
	geo := geometriaDe(*sd)
	x0, y0 := geo.cols.bordes[0], geo.filas.bordes[0]
	for _, f := range sd.Figures {
		if o, ok := l.figura(f); ok {
			o.x, o.y = o.x+max(f.X-x0, 0), o.y+max(f.Y-y0, 0)
			out = append(out, o)
		}
	}
	for _, g := range graficos {
		f := l.grafico(nombre, sd, g)
		x, y := g.Posicion()
		f.x, f.y = f.x+max(x-x0, 0), f.y+max(y-y0, 0)
		out = append(out, f)
	}
	for _, f := range l.segmentaciones(nombre, sd) {
		f.x, f.y = max(f.x-x0, 0), max(f.y-y0, 0)
		out = append(out, f)
	}
	return out
}

// bordePapel es el borde de lo que flota: la tinta de la suite, muy clara, sobre blanco.
const bordePapel = "E3E6E8"

// grafico es la tarjeta de un gráfico sin sus botones: el marco, el título si se le puso uno, la
// escena y la leyenda. La escena queda donde está en la hoja, haya o no título.
func (l *libroImpreso) grafico(nombre string, sd *sheetData, g aspecto.Grafico) flotante {
	v, origen := l.vistaDeGrafico(nombre, sd, g)
	medir := func(tam float64, negrita bool) func(string) float64 {
		return func(s string) float64 { return l.doc.Medir(pdfdoc.Fragmento{Texto: s, Negrita: negrita}, tam) }
	}
	r := aspecto.Repartir(g, v, medir(aspecto.LetraLeyenda, false))
	const b = aspecto.Borde
	cabecera := 0.0
	if g.Title != "" {
		cabecera = aspecto.AltoCabecera
	}
	w, h := r.Ancho+2*b, r.Alto+2*b+cabecera
	f := flotante{y: aspecto.AltoCabecera - cabecera, w: w, h: h}
	f.objeto.Alt = textoPapel(l.idioma, "chart.card.label", "title", cmp.Or(g.Title, origen))

	caja := pdfdoc.Rectangulo
	marco := []pdfdoc.Trazo{{D: caja(b/2, b/2, w-b, h-b), Relleno: "FFFFFF", Color: bordePapel, Grosor: b}}
	if cabecera > 0 {
		const tam = 12.0
		titulo := recortarTexto(g.Title, w-2*b-2*aspecto.MargenTarjeta, medir(tam, true))
		marco = append(marco,
			pdfdoc.Trazo{D: caja(b, cabecera, w-2*b, b), Relleno: bordePapel},
			pdfdoc.Trazo{Texto: titulo, X: b + aspecto.MargenTarjeta, Y: b + (cabecera-b)/2 + tam*0.35, Tam: tam, Negrita: true, Relleno: sinAlmohadilla(aspecto.Tinta)})
	}
	y := b + cabecera
	if len(r.Leyenda) > 0 {
		marco = append(marco, pdfdoc.Trazo{D: caja(b+r.Raya[0], y+r.Raya[1], r.Raya[2], r.Raya[3]), Relleno: bordePapel})
	}
	for i, p := range r.Leyenda {
		it := v.Leyenda[i]
		const lado = aspecto.LadoMuestra
		marco = append(marco,
			pdfdoc.Trazo{D: caja(b+p[0], y+p[1]+(aspecto.LineaLeyenda-lado)/2, lado, lado), Relleno: sinAlmohadilla(it.Color)},
			pdfdoc.Trazo{
				Texto: recortarTexto(it.Nombre, aspecto.MaxNombreLeyenda, medir(aspecto.LetraLeyenda, false)),
				X:     b + p[0] + lado + aspecto.HuecoMuestra, Y: y + p[1] + aspecto.LineaLeyenda/2 + aspecto.LetraLeyenda*0.35,
				Tam: aspecto.LetraLeyenda, Relleno: sinAlmohadilla(aspecto.Apagado),
			})
	}
	if v.Vacio {
		const tam = 12.0
		marco = append(marco, pdfdoc.Trazo{Texto: textoPapel(l.idioma, "chart.empty"), X: w / 2, Y: y + r.Alto/2 + tam*0.35, Tam: tam, Ancla: pdfdoc.Centro, Relleno: sinAlmohadilla(aspecto.Apagado)})
	}
	f.objeto.Dibujos = []pdfdoc.Dibujo{{Escala: 1, Trazos: marco}, {X: b, Y: y + r.EscenaY, Escala: aspecto.PxPorUnidad, Trazos: trazosDe(v.Escena.Marcas)}}
	return f
}

// recortarTexto acaba en «…» lo que no cabe.
func recortarTexto(s string, cabe float64, medir func(string) float64) string {
	if medir(s) <= cabe {
		return s
	}
	rs := []rune(s)
	for len(rs) > 0 && medir(string(rs)+"…") > cabe {
		rs = rs[:len(rs)-1]
	}
	return string(rs) + "…"
}

// vistaDeGrafico calcula la escena con los datos de su rango o de su tabla dinámica, que pueden
// estar en otra hoja, y dice de dónde salen.
func (l *libroImpreso) vistaDeGrafico(nombre string, sd *sheetData, g aspecto.Grafico) (v aspecto.Vista, origen string) {
	origen = formula.PrefijoHoja(g.Sheet) + g.Range
	datos, hoja := sd, nombre
	if g.Sheet != "" {
		i := slices.Index(l.nombres, g.Sheet)
		if i < 0 { // se borró la hoja de los datos: no hay qué pintar
			return aspecto.Vista{Vacio: true}, origen
		}
		datos, hoja = &l.modelo.Sheets[i], g.Sheet
	}
	get := func(c, f int) formula.Value { return l.motor.ValueAt(hoja, c, f) }
	ver := func(c, f int) string {
		x := get(c, f)
		if n, ok := x.(float64); ok {
			if fm, ok := datos.Formats[A1Ref(f+1, c+1)]; ok {
				return textoVisto(n, fm)
			}
		}
		return formula.Display(x)
	}
	var dinamicos *aspecto.Datos
	if i := slices.IndexFunc(datos.Pivots, func(p pivotSpec) bool { return g.Pivot != "" && p.Name == g.Pivot }); i >= 0 {
		// El formato de sus valores no hace falta: se leen ya escritos en la hoja.
		if p, ok := analisis.SanearDinamica(comoAny(datos.Pivots[i]), func(any) (any, bool) { return nil, false }, aspecto.RangoValido); ok {
			origen = p.Name
			if d, ok := aspecto.DatosDeDinamica(p, get, ver, datos.sangria); ok {
				dinamicos = &d
			}
		}
	}
	t := func(clave string) string { return textoPapel(l.idioma, clave) }
	return aspecto.Ver(g, get, aspecto.Textos{
		Otros:     t("chart.other"),
		Tendencia: func(serie string) string { return textoPapel(l.idioma, "chart.trend.of", "name", serie) },
		Sube:      t("chart.up"), Baja: t("chart.down"), Total: t("chart.total"), Acumulado: t("chart.cumulative"),
	}, ver, dinamicos), origen
}

func comoAny(x any) (out any) {
	b, err := json.Marshal(x)
	if err == nil {
		_ = json.Unmarshal(b, &out)
	}
	return out
}

// La sombra de una figura: hacia abajo, difuminada, de la tinta al 35 %, la misma en toda la suite.
const (
	sombraTinta          = shapeStrokeDefault
	sombraDY, sombraDesv = 4.0, 4.0
	sombraAlfa           = float64(0x59) / 255
	interlineadoFigura   = 1.3
)

// figura es una imagen, una forma o un cuadro de texto, con su giro, su volteo, su opacidad y su
// sombra. La posición la pone quien la llama. Falso si no se ve.
func (l *libroImpreso) figura(f sheetFigure) (flotante, bool) {
	f, ok := f.saneada()
	opacidad := opacidadCaja(f.caja())
	if !ok || opacidad == 0 {
		return flotante{}, false
	}
	f.redondear()
	w, h := f.W, f.H
	sen, cos := math.Sincos(normalizarGiro(f.Rot) * math.Pi / 180)
	ancho, alto := math.Abs(w*cos)+math.Abs(h*sen), math.Abs(w*sen)+math.Abs(h*cos)
	out := flotante{x: (w - ancho) / 2, y: (h - alto) / 2, w: ancho, h: alto}

	// colocar lleva la caja, volteada o no, a su sitio en la envolvente.
	colocar := func(sx, sy float64) [6]float64 {
		return [6]float64{cos * sx, sen * sx, -sen * sy, cos * sy, ancho/2 - (cos*sx*w-sen*sy*h)/2, alto/2 - (sen*sx*w+cos*sy*h)/2}
	}
	sx, sy, baja := 1.0, 1.0, sombraDY
	if f.FlipH {
		sx = -1
	}
	if f.FlipV { // del revés, la sombra tiene que salir hacia arriba para que acabe cayendo
		sy, baja = -1, -baja
	}
	var trazos []pdfdoc.Trazo
	if f.Kind == "image" {
		trazos = l.imagen(f)
	} else {
		trazos = f.trazos()
	}
	if f.Shadow {
		if s, ok := pdfdoc.Sombra(trazos, w, h, sombraDesv, sombraTinta, sombraAlfa); ok {
			s.Y += baja
			trazos = append([]pdfdoc.Trazo{s}, trazos...)
		}
	}
	if r, ok := escena.LeerResplandor(f.Glow); ok {
		propios := trazos
		for _, d := range []float64{0.5, 0.7} { // como en la pantalla, dos veces (efectos_forma.go)
			if s, ok := pdfdoc.Sombra(propios, w, h, d*float64(r.Radio), r.Color[1:], 1); ok {
				trazos = append([]pdfdoc.Trazo{s}, trazos...)
			}
		}
	}
	out.objeto = pdfdoc.Objeto{
		Alt: altDiapo(f.Alt), Imagen: f.Kind == "image",
		Dibujos: []pdfdoc.Dibujo{{Escala: 1, Matriz: colocar(sx, sy), Opacidad: opacidad, Trazos: trazos}},
		Texto:   pdfdoc.Dibujo{Escala: 1, Matriz: colocar(1, 1), Opacidad: opacidad, Trazos: l.textoDeFigura(f)},
	}
	return out, true
}

// trazos son los de una forma.
func (f sheetFigure) trazos() []pdfdoc.Trazo {
	relleno, color := f.colores()
	grosor, sombreado := f.grosor(), ""
	if d, ok := escena.LeerDegradado(f.Fill); ok {
		sombreado = d.SombreadoPDF()
	}
	piezas := escena.PiezasDeForma(f.Shape, f.W, f.H, grosor, f.Dash)
	out := make([]pdfdoc.Trazo, 0, len(piezas))
	for _, p := range piezas {
		t := pdfdoc.Trazo{D: p.D, Relleno: relleno, Sombreado: sombreado, Color: color, Grosor: grosor, Redondo: p.Romos, Picudo: p.Picuda}
		if p.Abierta {
			t.Relleno, t.Sombreado = "", ""
		}
		if !p.Continua {
			t.Guion = camino.Nums(escena.Rayas(f.Dash, grosor)...)
		}
		out = append(out, t)
	}
	return out
}

// imagen es la de una figura, entera y centrada en su caja o el trozo que deja su recorte. La que
// no se puede poner, un marco con lo que dice.
func (l *libroImpreso) imagen(f sheetFigure) []pdfdoc.Trazo {
	if _, datos, ok := imagenParaOffice(f.Src); ok {
		datos = hornear(datos, f.Tone, slideCrop{})
		if nw, nh, err := l.doc.MedirImagen(datos); err == nil {
			var r *aspecto.Recorte
			if c, ok := recorteCaja(f.caja()); ok {
				r = &aspecto.Recorte{T: c.T, R: c.R, B: c.B, L: c.L}
			}
			v, i := aspecto.Encuadre(nw, nh, f.W, f.H, r)
			t := pdfdoc.Trazo{Imagen: datos, X: v.X + i.X, Y: v.Y + i.Y, Ancho: i.W, Alto: i.H}
			if r != nil {
				t.D = pdfdoc.Rectangulo(v.X, v.Y, v.W, v.H)
			}
			return []pdfdoc.Trazo{t}
		}
	}
	const tam = 12.0
	gris := sinAlmohadilla(aspecto.Apagado)
	dice := recortarTexto(altDiapo(f.Alt), f.W-2*aireFigura, func(s string) float64 { return l.doc.Medir(pdfdoc.Fragmento{Texto: s}, tam) })
	return []pdfdoc.Trazo{
		{D: pdfdoc.Rectangulo(0.5, 0.5, f.W-1, f.H-1), Relleno: "FFFFFF", Color: gris, Grosor: 1, Guion: "4 3"},
		{Texto: dice, X: f.W / 2, Y: f.H/2 + tam*0.35, Tam: tam, Ancla: pdfdoc.Centro, Relleno: gris},
	}
}

// textoDeFigura son los renglones de una forma que caben en ella.
func (l *libroImpreso) textoDeFigura(f sheetFigure) []pdfdoc.Trazo {
	if f.Text == "" {
		return nil
	}
	tam, ancho := f.letra(), max(f.W-2*aireFigura, 1)
	linea := tam * interlineadoFigura
	todos := l.doc.Renglones(pdfdoc.Fragmento{Texto: f.Text, Negrita: f.Bold}, tam, ancho)
	renglones, y := aspecto.Caben(todos, f.H-2*aireFigura, linea, f.VAlign)
	x, ancla := aireFigura+ancho/2, pdfdoc.Centro
	switch f.Align {
	case "left":
		x, ancla = aireFigura, pdfdoc.Izquierda
	case "right":
		x, ancla = aireFigura+ancho, pdfdoc.Derecha
	}
	var out []pdfdoc.Trazo
	for i, r := range renglones {
		if r != "" {
			out = append(out, pdfdoc.Trazo{
				Texto: r, X: x, Y: aireFigura + y + float64(i)*linea + tam, Tam: tam, Ancla: ancla,
				Negrita: f.Bold, Relleno: f.tinta(), Sigue: i < len(renglones)-1,
			})
		}
	}
	return out
}
