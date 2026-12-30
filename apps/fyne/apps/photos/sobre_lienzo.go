// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"math"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	xdraw "golang.org/x/image/draw"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/trazo"
)

// # Lo que va encima de la foto mientras se edita
//
// El trazo que se está pintando, el tamaño del pincel, de dónde se clona, las asas de una
// máscara y el marco de una forma o un texto (`SobreLaMesa.tsx`). Lo dice el taller
// (herramientas.go); aquí se dibuja y se mira qué coge el puntero. Todo lo que se arrastra
// tiene su deslizador en el panel, que es lo que hay con el teclado.

// sobreLaFoto es lo que toca dibujar, en fracciones de la foto que se ve.
type sobreLaFoto struct {
	// Activa es que hay una herramienta puesta: el puntero es suyo.
	Activa bool
	// Lineas son contornos y guías, y Punteadas, los que van a trazos; Trazo, lo que se está
	// pintando.
	Lineas, Punteadas [][]punto
	Trazo             []punto
	// Contornos son por dónde va la forma elegida, y Nudos, lo que se toca de una curva (nudos_lienzo.go).
	Contornos [][]punto
	Nudos     *nudosPuestos
	// Anchos es, con un lápiz, la parte del radio que toca en cada punto de Trazo.
	Anchos []float64
	// Malla es la de licuar.
	Malla *mallaALaVista
	// Radio y Dureza son los del pincel —en anchos de la foto—, y Pincel, que se enseñan
	// bajo el puntero.
	Radio, Dureza float64
	Pincel        bool
	// Marca es de dónde se clona.
	Marca *punto
	Asas  []asaPuesta
	Marco *marcoDeCapa
	// Tiradores son por donde se coge una malla o una perspectiva, y Bordes, lo que se lleva entero;
	// Mirando es el nombre de la foto cuando arrastrarla es mirar a otro lado.
	Tiradores []tiradorPuesto
	Bordes    [][]punto
	Mirando   string
	// Mascara es la tinta roja de lo que coge la de la capa elegida.
	Mascara *image.NRGBA
	// Seleccion es lo que hay seleccionado, y Vista, cómo se enseña.
	Seleccion *image.Alpha
	Vista     string
	// Ayudas y Medidas van también recortando (ayudas_lienzo.go).
	Ayudas  *ayudasPuestas
	Medidas *medidasPuestas
	// Muestras son los puntos de los que se mira el color (muestras_editor.go).
	Muestras muestrasPuestas
}

// mallaALaVista es a dónde ha ido cada nudo, de fila en fila, y cuánto está congelado.
type mallaALaVista struct {
	nx, ny int
	nudos  []punto
	hielo  []float64
}

func enLaMalla(sitio render.Encuadre, m render.Malla) *mallaALaVista {
	nudos := make([]punto, len(m.Puntos))
	for i, p := range m.Puntos {
		nudos[i][0], nudos[i][1] = sitio.AMarco(p[0], p[1])
	}
	return &mallaALaVista{m.NX, m.NY, nudos, m.Hielo}
}

// asaPuesta es dónde se dibuja una, y si es del punto o la luz abierta en el panel. Fuera es
// hacia dónde se separa de su sitio, si no va justo en él: la de girar.
type asaPuesta struct {
	En    punto
	Suya  bool
	Fuera punto
}

// marcoDeCapa es el sitio de un texto, una forma u otra foto, sin girar, y los grados que se
// gira y se inclina.
type marcoDeCapa struct {
	X, Y, Ancho, Alto, Grados, Inclina float64
	Nombre                             string
	// Fijo es que no se arrastra entero: debajo hay otra cosa que hacer.
	Fijo bool
}

// Lo que coge el puntero que no es un asa de sobreLaFoto.Asas.
const (
	sinAsa      = -1
	asaDelMarco = -2
	asaDeDentro = -3 // de uno de sus Bordes
	asaDeMirar  = -4
	// primerTirador es el de sus Tiradores, contando desde cero a partir de ahí.
	primerTirador = 1000
	gestoObra     = "obra"
	pasoCapa      = 0.01 // lo que mueve cada flecha; con Mayúsculas, cinco veces más
	marcoMinimo   = 24   // de un texto pequeño también se tira
	asasMaximas   = 67   // las de treinta y dos anclas y una máscara
	lejosDeSuAsa  = 28   // lo que se separa la de girar
	guionDeMarco  = 4
	tonosDeHielo  = 4 // cuánto está congelado cada trozo de la malla: cada tono es una pasada
)

// obra es quien trabaja con lo que pasa en la foto: el taller.
type obra interface {
	// empezar dice si hay algo que arrastrar; asa es la cogida, asaDelMarco o sinAsa, y
	// otra, que va con Alt.
	empezar(p punto, asa int, otra bool) bool
	seguir(p punto)
	soltar()
	anular()
	// pasar es mover el puntero sin pulsar.
	pasar(p punto)
	// tecla dice si esa es suya: con un lazo a medias, Intro lo cierra y Retroceso quita un golpe.
	tecla(fyne.KeyName) bool
	empujar(dx, dy float64)
	borrarCapa()
	// dosToques son dos seguidos en el mismo sitio, después de haber dado cada uno por su cuenta.
	dosToques(p punto, asa int)
	// teclaEnTirador es del que tiene el foco: lo mueve, lo elige o lo quita.
	teclaEnTirador(i int, tecla fyne.KeyName, paso float64)
	// teclaEnGuia es de la que tiene el foco; deLargo, con Mayúsculas.
	teclaEnGuia(i int, tecla fyne.KeyName, deLargo bool)
	teclaEnMuestra(i int, tecla fyne.KeyName, deLargo bool)
	// pegarElMarco es cuánto se mueve el del recorte, si con ese gesto ya va por `va`; pegarEsquina, por
	// dónde va la de uno que se dibuja, y soltarElMarco, que se ha dejado.
	pegarElMarco(antes, va Marco, gesto string, proporcion float64) (dx, dy float64)
	pegarEsquina(x, y float64) (px, py float64)
	soltarElMarco()
	// salir es que el puntero ya no está encima, y sinAlt, que se ha soltado esa tecla.
	salir()
	sinAlt()
	// conLapiz dice, antes de cada empezar y de cada seguir, cómo se está usando el lápiz, y
	// cambiarDeLado, que se le han dado dos golpes.
	conLapiz(pulso)
	cambiarDeLado()
}

// PonerEncima cambia lo que se dibuja sobre la foto y repinta solo eso.
func (l *LienzoEditor) PonerEncima(s sobreLaFoto) {
	l.mu.Lock()
	l.sobre = s
	l.mu.Unlock()
	if l.alSobre != nil {
		l.alSobre()
	}
}

// enMarco es un punto del lienzo en fracciones de la foto, también fuera de ella.
func (l *LienzoEditor) enMarco(p fyne.Position) punto {
	if l.tamPx.Width <= 0 || l.tamPx.Height <= 0 {
		return punto{-1, -1}
	}
	if giro := l.mirada().Giro; giro != 0 {
		w, h := l.medida()
		d := girado(punto{float64(p.X-l.caja.X) - w/2, float64(p.Y-l.caja.Y) - h/2}, -giro)
		return punto{0.5 + d[0]/w, 0.5 + d[1]/h}
	}
	return punto{float64((p.X - l.caja.X) / l.tamPx.Width), float64((p.Y - l.caja.Y) / l.tamPx.Height)}
}

func (l *LienzoEditor) desdeMarco(p punto) fyne.Position {
	en := l.recuadro(1).en(p)
	return fyne.NewPos(en[0], en[1])
}

// dondeAsa es su sitio en el lienzo: separada de su marco hacia fuera o, si ahí se sale, hacia
// dentro, que con la foto entera la de girar no se vería nunca.
func (l *LienzoEditor) dondeAsa(a asaPuesta) fyne.Position {
	fuera := girado(a.Fuera, l.mirada().Giro)
	en, lejos := l.desdeMarco(a.En), fyne.NewDelta(lejosDeSuAsa*float32(fuera[0]), lejosDeSuAsa*float32(fuera[1]))
	if q := en.Add(lejos); l.dentro(q) {
		return q
	}
	return en.Subtract(lejos)
}

// dentro dice si ese punto cae en el lienzo. En su borde, sí, y con uno de más: una foto que lo
// llena cae en él por un redondeo.
func (l *LienzoEditor) dentro(p fyne.Position) bool {
	return p.X >= -1 && p.Y >= -1 && p.X <= l.todo.Width+1 && p.Y <= l.todo.Height+1
}

// cajaDelMarco es el de una capa en puntos del lienzo, sin girar ni él ni la foto.
func (l *LienzoEditor) cajaDelMarco() (fyne.Position, fyne.Size) {
	m := l.sobre.Marco
	tam := fyne.NewSize(max(marcoMinimo, float32(m.Ancho)*l.tamPx.Width), max(marcoMinimo, float32(m.Alto)*l.tamPx.Height))
	centro := l.desdeMarco(punto{m.X + m.Ancho/2, m.Y + m.Alto/2})
	return centro.SubtractXY(tam.Width/2, tam.Height/2), tam
}

// cabeElMarco es la caja derecha en la que cabe, girado como se ve: la del aro de quien tiene el foco.
func (l *LienzoEditor) cabeElMarco() (fyne.Position, fyne.Size) {
	pos, tam := l.cajaDelMarco()
	sen, cos := math.Sincos((l.sobre.Marco.Grados + l.mirada().Giro) * math.Pi / 180)
	w, h := float64(tam.Width), float64(tam.Height)
	w += h * math.Abs(math.Tan(l.sobre.Marco.Inclina*math.Pi/180))
	suya := fyne.NewSize(float32(math.Abs(w*cos)+math.Abs(h*sen)), float32(math.Abs(w*sen)+math.Abs(h*cos)))
	return pos.AddXY((tam.Width-suya.Width)/2, (tam.Height-suya.Height)/2), suya
}

// asaEn es la que se coge en ese punto: la más cercana a tiro, el marco o ninguna.
func (l *LienzoEditor) asaEn(p fyne.Position) int {
	if i := l.muestraEn(p); i != sinAsa {
		return i
	}
	medio, cual, cerca := ui.SueloTactil(ladoToqueAsa)/2, sinAsa, float32(math.MaxFloat32)
	for i, a := range l.sobre.Asas {
		q := l.dondeAsa(a)
		dx, dy := p.X-q.X, p.Y-q.Y
		if d := dx*dx + dy*dy; max(dx, -dx, dy, -dy) <= medio && d <= cerca { // y, a la misma distancia, el que se ve encima
			cual, cerca = i, d
		}
	}
	for i, a := range l.sobre.Tiradores {
		q := l.desdeMarco(a.En)
		dx, dy := p.X-q.X, p.Y-q.Y
		// Encima del todo va el último: las asas de un nudo tapan al nudo.
		if d := dx*dx + dy*dy; max(dx, -dx, dy, -dy) <= medio && d <= cerca {
			cual, cerca = primerTirador+i, d
		}
	}
	if cual != sinAsa {
		return cual
	}
	if l.sobre.Marco == nil || l.sobre.Marco.Fijo {
		if dentro := l.sobre.porDentro(l.enMarco(p)); dentro != sinAsa {
			return dentro
		}
		return l.guiaEn(p)
	}
	pos, tam := l.cajaDelMarco()
	// Se gira el puntero al revés que el marco, y se mira en su caja derecha.
	sen, cos := math.Sincos(-(l.sobre.Marco.Grados + l.mirada().Giro) * math.Pi / 180)
	dx, dy := float64(p.X-pos.X-tam.Width/2), float64(p.Y-pos.Y-tam.Height/2)
	u, v := dx*cos-dy*sen, dx*sen+dy*cos
	u -= v * math.Tan(l.sobre.Marco.Inclina*math.Pi/180)
	if math.Abs(u) <= float64(tam.Width)/2 && math.Abs(v) <= float64(tam.Height)/2 {
		return asaDelMarco
	}
	return l.guiaEn(p)
}

// porDentro es lo que se coge en un punto del marco lejos de toda asa.
func (s sobreLaFoto) porDentro(p punto) int {
	switch {
	case slices.ContainsFunc(s.Bordes, func(b []punto) bool { return rodea(b, p) }):
		return asaDeDentro
	case s.Mirando != "" && p[0] >= 0 && p[1] >= 0 && p[0] <= 1 && p[1] <= 1:
		return asaDeMirar
	}
	return sinAsa
}

// rodea dice si ese contorno encierra el punto.
func rodea(borde []punto, p punto) (si bool) {
	for i, a := range borde {
		b := borde[(i+1)%len(borde)]
		if (a[1] > p[1]) != (b[1] > p[1]) && p[0] < a[0]+(p[1]-a[1])/(b[1]-a[1])*(b[0]-a[0]) {
			si = !si
		}
	}
	return si
}

// trabajando dice si las herramientas mandan en la foto: recortando y comparando, no.
func (l *LienzoEditor) trabajando() bool {
	_, cortina := l.Cortina()
	return l.Obra != nil && !l.Recortando && !cortina && l.tamPx.Width > 0
}

// Tapped es un toque sin arrastrar: un punto de pincel, la varita, un texto.
func (l *LienzoEditor) Tapped(e *fyne.PointEvent) {
	if l.lapiz == nil && !l.andando.pellizcado {
		l.tocar(e.Position)
	}
}

func (l *LienzoEditor) tocar(p fyne.Position) {
	l.seguir(p, false)
	if l.paseando() {
		return
	}
	hecho := l.trabajando() && l.Obra.empezar(l.enMarco(p), l.asaEn(p), altPulsada() || l.conBoton())
	if hecho {
		l.Obra.soltar()
	}
	switch {
	case l.Lupa && !l.Recortando && !hecho:
		l.tocarConLupa(p)
	case l.trabajando():
		l.contarToque(p)
	}
}

// toqueDado es dónde y cuándo se dio el último.
type toqueDado struct {
	donde  fyne.Position
	cuando time.Time
}

// contarToque mira si son dos seguidos. Los cuenta el lienzo, y no el toolkit, que para saberlo
// tendría a cada uno esperando por si llega otro.
func (l *LienzoEditor) contarToque(p fyne.Position) {
	antes := l.toque
	l.toque = toqueDado{p, time.Now()}
	if l.toque.cuando.Sub(antes.cuando) <= fyne.CurrentApp().Driver().DoubleTapDelay() && lejos(p, antes.donde) <= ladoToqueAsa/2 {
		l.toque = toqueDado{}
		l.Obra.dosToques(l.enMarco(p), l.asaEn(p))
	}
}

func lejos(a, b fyne.Position) float32 {
	return float32(math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y)))
}

// ---- El dibujo ----

// encimaPintado son los objetos de encima de la foto.
type encimaPintado struct {
	mascara   *canvas.Image
	seleccion *seleccionPintada
	lineas    *canvas.Raster
	// pincel son los dos círculos del tamaño y los dos de la dureza, negro y blanco. No pasan del lienzo,
	// por grande que se vea la foto.
	pincel   [4]*canvas.Circle
	redondel *container.Clip
	// deCerca es la máscara y la tapa de la selección, si la foto no se ve entera y derecha.
	deCerca *canvas.Raster
	asas    [asasMaximas]*canvas.Circle
}

func nuevoEncima(l *LienzoEditor) *encimaPintado {
	r := &encimaPintado{mascara: canvas.NewImageFromImage(nil), seleccion: nuevaSeleccionPintada(l)}
	r.mascara.ScaleMode, r.mascara.FillMode = canvas.ImageScaleFastest, canvas.ImageFillStretch
	// Las líneas van por todo el lienzo: lo que se pone encima puede salirse de la foto.
	r.lineas = canvas.NewRaster(func(w, h int) image.Image {
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.tamPx.Width <= 0 || l.todo.Width <= 0 {
			return image.NewNRGBA(image.Rect(0, 0, 1, 1))
		}
		k := float32(w) / l.todo.Width
		return l.sobre.dibujar(w, h, k, l.recuadro(k))
	})
	r.deCerca = canvas.NewRaster(func(w, h int) image.Image {
		l.mu.Lock()
		defer l.mu.Unlock()
		m := image.NewRGBA(image.Rect(0, 0, w, h))
		if l.tamPx.Width > 0 && l.todo.Width > 0 {
			sitio := l.recuadro(float32(w) / l.todo.Width)
			for _, x := range [...]image.Image{r.mascara.Image, r.seleccion.tapa.Image} {
				if tapa, hay := x.(*image.NRGBA); hay && tapa != nil {
					copiar(m, tapa, sitio, false, xdraw.Over)
				}
			}
		}
		return m
	})
	r.deCerca.Hide()
	// Blanco sobre negro: se ve sobre una foto clara y sobre una oscura.
	for i, tinta := range [...]color.NRGBA{{A: 153}, {R: 255, G: 255, B: 255, A: 255}, {A: 64}, {R: 255, G: 255, B: 255, A: 128}} {
		r.pincel[i] = canvas.NewCircle(color.Transparent)
		r.pincel[i].StrokeColor, r.pincel[i].StrokeWidth = tinta, [...]float32{3, 1.25}[i%2]
		r.pincel[i].Hide()
	}
	r.redondel = container.NewClip(container.NewWithoutLayout(r.pincel[0], r.pincel[1], r.pincel[2], r.pincel[3]))
	for i := range r.asas {
		r.asas[i] = nuevaAsaPintada()
		r.asas[i].Hide()
	}
	return r
}

func (r *encimaPintado) objetos() []fyne.CanvasObject {
	objs := append(make([]fyne.CanvasObject, 0, 6+len(r.asas)), r.mascara, r.seleccion.tapa, r.deCerca, r.seleccion.hormigas, r.lineas, r.redondel)
	for _, c := range &r.asas {
		objs = append(objs, c)
	}
	return objs
}

// colocar pone todo en su sitio sobre la foto, que ocupa esa caja.
func (r *encimaPintado) colocar(l *LienzoEditor, pos fyne.Position, tam fyne.Size) {
	trabajando := l.trabajando()
	r.mascara.Hidden = !trabajando || l.sobre.Mascara == nil
	if r.mascara.Image = l.sobre.Mascara; r.mascara.Hidden {
		r.mascara.Image = nil
	}
	cerca := l.deCerca()
	r.seleccion.colocar(l, pos, tam)
	r.lineas.Hidden = !trabajando || !l.sobre.conDibujo()
	if r.deCerca.Hidden = !cerca || r.mascara.Hidden && r.seleccion.tapa.Hidden; cerca {
		r.mascara.Hidden, r.seleccion.tapa.Hidden = true, true
	}
	r.deCerca.Resize(l.todo)
	r.mascara.Move(pos)
	r.mascara.Resize(tam)
	r.lineas.Resize(l.todo)
	r.redondel.Resize(l.todo)
	for i, c := range &r.asas {
		if c.Hidden = !trabajando || i >= len(l.sobre.Asas); c.Hidden {
			continue
		}
		en := l.dondeAsa(l.sobre.Asas[i])
		// Fuera del lienzo no se podría coger, y taparía el panel.
		if c.Hidden = !l.dentro(en); !c.Hidden {
			c.Resize(fyne.NewSize(ladoAsa, ladoAsa))
			c.Move(en.SubtractXY(ladoAsa/2, ladoAsa/2))
			pintarAsa(c, l.sobre.Asas[i].Suya)
		}
	}
	l.colocarTiradores()
	r.seguirPuntero(l)
}

// seguirPuntero lleva el círculo del pincel a donde está el ratón. Con el dedo no hay: lo
// taparía.
func (r *encimaPintado) seguirPuntero(l *LienzoEditor) {
	en := l.enMarco(l.raton)
	dentro := l.sobre.Pincel && l.trabajando() && l.encima && en[0] >= 0 && en[1] >= 0 && en[0] <= 1 && en[1] <= 1
	for i, c := range r.pincel {
		radio := float32(l.sobre.Radio) * l.tamPx.Width
		if i > 1 {
			radio = max(1, radio*float32(l.sobre.Dureza))
		}
		if ver := dentro && (i < 2 || l.sobre.Dureza > 0); ver == c.Hidden {
			c.Hidden = !ver
			c.Refresh()
		}
		if !c.Hidden {
			c.Resize(fyne.NewSize(2*radio, 2*radio))
			c.Move(l.raton.SubtractXY(radio, radio))
		}
	}
}

func (s sobreLaFoto) conDibujo() bool {
	return len(s.Lineas) > 0 || len(s.Punteadas) > 0 || len(s.Trazo) > 0 || len(s.Contornos) > 0 || s.Marca != nil || s.Marco != nil || s.Malla != nil ||
		s.Nudos != nil && !s.Nudos.vacio()
}

// dibujar pone las líneas en una imagen de w×h píxeles, con la foto en ese sitio; `escala`, los
// píxeles por punto.
func (s sobreLaFoto) dibujar(w, h int, escala float32, foto recuadroDeFoto) *image.RGBA {
	p := &pluma{Pluma: trazo.Nueva(w, h), escala: escala}
	en := foto.en
	linea := func(puntos []punto) [][2]float32 {
		l := make([][2]float32, len(puntos))
		for i, q := range puntos {
			l[i] = en(q)
		}
		return l
	}
	if s.Malla != nil {
		p.malla(*s.Malla, linea(s.Malla.nudos))
	}
	radio := float32(s.Radio) * foto.ancho
	if len(s.Trazo) > 0 {
		tinta := color.NRGBA{R: 255, G: 255, B: 255, A: 102}
		if l := linea(s.Trazo); len(s.Anchos) == len(l) {
			p.apretado(l, s.Anchos, radio, tinta)
		} else {
			p.trazar(l, 2*radio, tinta, true)
		}
	}
	todas := func(de [][]punto) [][][2]float32 {
		lineas := make([][][2]float32, len(de))
		for i, l := range de {
			lineas[i] = linea(l)
		}
		return lineas
	}
	if len(s.Contornos) > 0 {
		p.doblesDe(todas(s.Contornos), color.NRGBA{R: 255, G: 255, B: 255, A: 204}, tema.Color("primary", tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
	}
	p.dobles(todas(s.Lineas))
	for _, l := range s.Punteadas {
		p.aTrazos(linea(l))
	}
	if s.Marca != nil {
		c := en(*s.Marca)
		circulo := make([][2]float32, 49)
		for i := range circulo {
			sen, cos := math.Sincos(float64(i) / 48 * 2 * math.Pi)
			circulo[i] = [2]float32{c[0] + radio*float32(cos), c[1] + radio*float32(sen)}
		}
		p.doble(circulo)
		p.doble([][2]float32{{c[0] - radio, c[1]}, {c[0] + radio, c[1]}})
		p.doble([][2]float32{{c[0], c[1] - radio}, {c[0], c[1] + radio}})
	}
	if m := s.Marco; m != nil {
		ancho, alto := max(marcoMinimo*escala, float32(m.Ancho)*foto.ancho), max(marcoMinimo*escala, float32(m.Alto)*foto.alto)
		c := en(punto{m.X + m.Ancho/2, m.Y + m.Alto/2})
		sen, cos := math.Sincos((m.Grados + foto.giro) * math.Pi / 180)
		inclina := float32(math.Tan(m.Inclina * math.Pi / 180))
		var esquinas [5][2]float32
		for i, e := range [...][2]float32{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}, {-1, -1}} {
			x, y := (e[0]*ancho+inclina*e[1]*alto)/2, e[1]*alto/2
			esquinas[i] = [2]float32{c[0] + x*float32(cos) - y*float32(sen), c[1] + x*float32(sen) + y*float32(cos)}
		}
		p.trazar(esquinas[:], 3*escala, color.NRGBA{A: 128}, false)
		// Todos los guiones de una vez: cada pasada recorre el lienzo entero.
		p.Empezar()
		for i := range 4 {
			p.guiones(esquinas[i], esquinas[i+1])
		}
		p.Rellenar(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	}
	if s.Nudos != nil {
		p.nudos(s.Nudos, en)
	}
	return p.Img
}

// pluma dibuja líneas con grosor.
type pluma struct {
	trazo.Pluma
	escala float32
}

// doble es una línea que se ve sobre una foto clara y sobre una oscura.
func (p *pluma) doble(puntos [][2]float32) { p.dobles([][][2]float32{puntos}) }

// dobles son varias, todas de una vez: una malla lleva decenas.
func (p *pluma) dobles(lineas [][][2]float32) {
	p.doblesDe(lineas, color.NRGBA{A: 153}, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
}

// doblesDe son las mismas con otros colores: el de debajo, que es más ancho, y el de encima.
func (p *pluma) doblesDe(lineas [][][2]float32, debajo, encima color.NRGBA) {
	for _, l := range [...]struct {
		grosor float32
		tinta  color.NRGBA
	}{{3, debajo}, {1.25, encima}} {
		p.Empezar()
		for _, puntos := range lineas {
			for i, b := range puntos[1:] {
				p.Tramo(puntos[i], b, l.grosor*p.escala/2)
			}
		}
		p.Rellenar(l.tinta)
	}
}

// aTrazos es lo mismo a guiones, que siguen de un tramo al siguiente: los de un contorno pintado a
// mano son más cortos que un guion.
func (p *pluma) aTrazos(puntos [][2]float32) {
	guion := 2 * guionDeMarco * p.escala
	for _, l := range [...]struct {
		grosor float32
		tinta  color.NRGBA
	}{{3, color.NRGBA{A: 153}}, {1.25, color.NRGBA{R: 255, G: 255, B: 255, A: 255}}} {
		p.Empezar()
		queda, pinta := guion, true
		for i, b := range puntos[1:] {
			a := puntos[i]
			largo := float32(math.Hypot(float64(b[0]-a[0]), float64(b[1]-a[1])))
			for d := float32(0); d < largo; {
				va := min(queda, largo-d)
				if k, m := d/largo, (d+va)/largo; pinta {
					p.Tramo([2]float32{a[0] + k*(b[0]-a[0]), a[1] + k*(b[1]-a[1])}, [2]float32{a[0] + m*(b[0]-a[0]), a[1] + m*(b[1]-a[1])}, l.grosor*p.escala/2)
				}
				if d, queda = d+va, queda-va; queda <= 0 {
					queda, pinta = guion, !pinta
				}
			}
		}
		p.Rellenar(l.tinta)
	}
}

// malla son sus líneas, todas de una vez, sobre lo congelado en azul.
func (p *pluma) malla(m mallaALaVista, nudos [][2]float32) {
	frio := func(n int) int {
		return int(math.Round((m.hielo[n] + m.hielo[n+1] + m.hielo[n+m.nx] + m.hielo[n+m.nx+1]) / 4 * tonosDeHielo))
	}
	for tono := 1; tono <= tonosDeHielo; tono++ {
		p.Empezar()
		for n := range (m.ny - 1) * m.nx {
			if n%m.nx < m.nx-1 && frio(n) == tono {
				p.Ras.MoveTo(nudos[n][0], nudos[n][1])
				for _, k := range [...]int{n + 1, n + m.nx + 1, n + m.nx} {
					p.Ras.LineTo(nudos[k][0], nudos[k][1])
				}
				p.Ras.ClosePath()
			}
		}
		p.Rellenar(color.NRGBA{R: 60, G: 130, B: 246, A: uint8(115 * tono / tonosDeHielo)})
	}
	for _, l := range [...]struct {
		grosor float32
		tinta  color.NRGBA
	}{{2.5, color.NRGBA{A: 90}}, {1, color.NRGBA{R: 255, G: 255, B: 255, A: 190}}} {
		p.Empezar()
		for n, a := range nudos {
			if n%m.nx < m.nx-1 {
				p.Tramo(a, nudos[n+1], l.grosor*p.escala/2)
			}
			if n+m.nx < len(nudos) {
				p.Tramo(a, nudos[n+m.nx], l.grosor*p.escala/2)
			}
		}
		p.Rellenar(l.tinta)
	}
}

func (p *pluma) guiones(a, b [2]float32) {
	dx, dy := b[0]-a[0], b[1]-a[1]
	largo := float32(math.Hypot(float64(dx), float64(dy)))
	guion := guionDeMarco * p.escala
	for d := float32(0); d < largo; d += 2 * guion {
		k, m := d/largo, min(1, (d+guion)/largo)
		p.Tramo([2]float32{a[0] + k*dx, a[1] + k*dy}, [2]float32{a[0] + m*dx, a[1] + m*dy}, p.escala/2)
	}
}

// trazar pinta la línea de una vez, así que con una tinta translúcida no se marca donde se
// cruza consigo misma. `redondo` pone un círculo en cada punto, que es lo que deja un pincel.
func (p *pluma) trazar(puntos [][2]float32, grosor float32, tinta color.NRGBA, redondo bool) {
	p.Empezar()
	r := grosor / 2
	z := puntos[0]
	for _, a := range puntos {
		if redondo {
			p.Circulo(a, r)
		}
		p.Tramo(z, a, r)
		z = a
	}
	p.Rellenar(tinta)
}

// apretado es [pluma.trazar] con otro radio en cada punto: su parte de `radio`.
func (p *pluma) apretado(puntos [][2]float32, anchos []float64, radio float32, tinta color.NRGBA) {
	radios := make([]float32, len(anchos))
	for i, a := range anchos {
		radios[i] = radio * float32(a)
	}
	p.Empezar()
	p.Apretado(puntos, radios)
	p.Rellenar(tinta)
}
