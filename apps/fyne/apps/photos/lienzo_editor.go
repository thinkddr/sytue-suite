// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	xdraw "golang.org/x/image/draw"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/encuadrar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/reescalar"
)

// LienzoEditor es el `<canvas>` del editor con la capa de recorte encima: enseña la
// fuente (la previa del ORIGINAL con la geometría de la receta ya aplicada) con el color
// de la receta, encajada sin deformarse y sin crecer más que su tamaño natural
// (`max-h-full max-w-full object-contain`), y recibe el arrastre del recorte y el de la
// cortina (lienzo_gestos.go).
//
// El color se calcula EN CADA PINTADO sobre la fuente ya reducida a los píxeles de
// pantalla del hueco: en la web lo hace WebGL sobre la previa entera; aquí la CPU, pero
// sobre los píxeles que se ven, que es lo que deja arrastrar un deslizador sin tirones.
// La reducción se guarda por tamaño y solo se rehace al cambiar la geometría o el hueco. Ampliada
// o girada se copia de ahí, o de otra con más píxeles (lienzo_cerca.go).
type LienzoEditor struct {
	widget.BaseWidget

	mu      sync.Mutex
	fuente  *image.NRGBA
	origen  image.Point // lo que mide la foto de partida: las máscaras van en sus fracciones
	talla   image.Point // lo que mide la buena, si la fuente es una copia más pequeña (PonerTalla)
	receta  api.Receta
	fondo   FondoLienzo
	cacheW  int
	cacheH  int
	cacheDe *image.NRGBA
	cache   *image.NRGBA
	// menor es la de menorDe más pequeña, y los avances, lo ya pintado de una y de otra.
	menor, menorDe        *image.NRGBA
	avance, avanceDeprisa render.Avance
	// pintada es la última foto que salió coloreada, de qué reducción y con qué receta: mover
	// el marco o la cortina repinta sin volver a calcular el color.
	pintada    *image.NRGBA
	pintadaDe  *image.NRGBA
	pintadaCon api.Receta
	// deprisa es que se está arrastrando un mando, y aMedias, que lo último que se pintó fue
	// la copia reducida; tardo es lo que costó la última entera (`pintar(r, deprisa)`).
	deprisa, aMedias bool
	tardo            time.Duration
	cortina          bool
	division         float64
	// cerca es la que se ve de cerca, y esperando, que se está haciendo otra (lienzo_cerca.go).
	cerca     deCerca
	esperando bool
	// otras cuenta las veces que se han vuelto a pedir las otras fotos.
	otras int

	// Recortando enciende la capa de recorte: el cursor en cruz y el arrastre.
	Recortando bool
	// Marco es el recorte en curso, en fracciones de la foto; nil, ninguno.
	Marco *Marco
	// Proporcion fija la del marco (0, libre), y Fuera lo deja salirse de la foto.
	Proporcion float64
	Fuera      bool
	// Guia es la que ayuda a componer dentro de él ([encuadrar.Guias]).
	Guia string
	// Cuadricula pone encima la de enderezar, mientras se mueve su deslizador.
	Cuadricula bool
	// Recta no deja verla girada, Lupa es que arrastrar y tocar la amplían, y Pixeles, que muy de cerca
	// se ve la raya que hay entre uno y otro.
	Recta, Lupa, Pixeles bool
	// AlMirar avisa de que se mira desde otro sitio, y Cerca, de que puede hacer falta otra con más
	// píxeles.
	AlMirar, Cerca func()
	// AlMarco avisa de que el marco ha cambiado, para encender «Aplicar»; AlAplicar es
	// Intro con el foco en él.
	AlMarco, AlAplicar func()
	// Rotulo es el nombre accesible de lo que recibe el foco: el marco o la cortina.
	Rotulo func(cortina bool, division float64) string
	// Obra es quien trabaja con el puntero cuando no se recorta ni se compara (las
	// herramientas); nil, nadie. Lo que dibuja encima de la foto entra por PonerEncima.
	Obra obra

	// caja y tamPx son dónde está la foto; colocada, desde dónde se miraba al ponerla ahí, y porPunto, los
	// píxeles de la pantalla en cada punto.
	mirilla
	caja     fyne.Position
	tamPx    fyne.Size
	colocada mirada
	porPunto atomic.Uint64
	andando  paseo             // lienzo_paseo.go
	copias   []*copiaDelLienzo // copia_lienzo.go
	mando    *mandoLienzo
	raton    fyne.Position
	// encima es que el puntero está sobre el lienzo; alSobre y alPuntero repintan lo de
	// encima de la foto y el círculo del pincel.
	encima             bool
	sobre              sobreLaFoto
	alSobre, alPuntero func()
	// base es el marco que dejó la persona (AjustarProporcion), y encaje, a cuánto se ve la foto
	// para que quepa: se mira al soltar, y no tirando.
	base   Marco
	encaje float32
	// El arrastre: qué se ha cogido, dónde se empezó y cómo estaba.
	gesto             string
	desde             fyne.Position
	activo, cancelado bool
	marcoAnterior     *Marco
	dibujando         [2]float64 // desde dónde se dibuja uno nuevo
	divisionAnterior  float64
	lapiz             *lapizApoyado // lapiz.go
	// El último toque, y si lo que se arrastra ha pasado de ser uno: dónde se apoyó y si se ha ido de ahí.
	toque         toqueDado
	apoyo         fyne.Position
	apoyado, seVa bool
	puntos        []*puntoConFoco  // los de los tiradores (tiradores.go)
	bajoElPuntero int              // el tirador
	guias         *guiasConFoco    // ayudas_lienzo.go
	muestras      *muestrasConFoco // muestras_editor.go
	// rastro es por dónde va el puntero; alRastro avisa de que ha cambiado, y alRepintar, de que la foto
	// se pinta otra vez.
	rastro               rastro
	alRastro, alRepintar func()
	// alColocar avisa de que la foto ha cambiado de sitio o de tamaño.
	alColocar func()
}

var (
	_ fyne.Widget        = (*LienzoEditor)(nil)
	_ fyne.Draggable     = (*LienzoEditor)(nil)
	_ fyne.Tappable      = (*LienzoEditor)(nil)
	_ desktop.Cursorable = (*LienzoEditor)(nil)
	_ desktop.Hoverable  = (*LienzoEditor)(nil)
)

// NuevoLienzoEditor crea el lienzo vacío: la fuente llega con Poner.
func NuevoLienzoEditor() *LienzoEditor {
	l := &LienzoEditor{fondo: FondoCrema, Guia: encuadrar.Guias[0], mirilla: mirilla{suya: deEntrada}}
	l.dejar(marcoEntero)
	l.mando = nuevoMandoLienzo(l)
	l.guias, l.muestras = &guiasConFoco{l: l}, &muestrasConFoco{l: l}
	l.ExtendBaseWidget(l)
	return l
}

// ConOtras dice de dónde salen las otras fotos que lleven las capas.
func (l *LienzoEditor) ConOtras(buscar render.Buscar) {
	otras := render.OtrasDeEditar(buscar)
	l.avance.Otras, l.avanceDeprisa.Otras = otras, otras
}

// OlvidarOtras vuelve a pedirlas: ha llegado una, o ya no está. Se pinta con el siguiente Poner.
func (l *LienzoEditor) OlvidarOtras() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.avance.Otras != nil {
		l.avance.Otras.Olvidar()
		l.pintadaDe, l.cerca = nil, deCerca{}
		l.otras++
	}
}

// Poner cambia la fuente, la receta y el fondo, y repinta. `origen` es el tamaño de la foto
// de partida, la de antes de recortarla.
func (l *LienzoEditor) Poner(fuente *image.NRGBA, origen image.Point, r api.Receta, fondo FondoLienzo) {
	l.mu.Lock()
	l.fuente, l.origen, l.receta, l.fondo = fuente, origen, r, fondo
	l.mu.Unlock()
	l.Refresh()
}

// PonerTalla dice lo que mide la foto cuando la fuente es una copia más pequeña, que en la
// pantalla ocupa lo mismo; ceros, lo que mida la fuente. Se pinta con el siguiente Poner.
func (l *LienzoEditor) PonerTalla(t image.Point) {
	l.mu.Lock()
	l.talla = t
	l.mu.Unlock()
}

// Proporcionada es lo que mide la foto (ancho, alto), o ceros sin fuente.
func (l *LienzoEditor) Proporcionada() (int, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	mide := l.medidas()
	return mide.X, mide.Y
}

// medidas es lo mismo, para quien ya tiene el cerrojo.
func (l *LienzoEditor) medidas() image.Point {
	switch {
	case l.fuente == nil:
		return image.Point{}
	case l.talla.X > 0:
		return l.talla
	}
	return l.fuente.Rect.Size()
}

// fraccion es el punto del puntero en fracciones de la FOTO, acotado a donde llega el marco: es
// el `fraccion(e)` de la web, que mide contra el rectángulo del `<canvas>`.
func (l *LienzoEditor) fraccion(p fyne.Position) (float64, float64) {
	if l.tamPx.Width <= 0 || l.tamPx.Height <= 0 {
		return 0, 0
	}
	en, alcance := l.enMarco(p), l.limites()
	return acotado(en[0], alcance[0], alcance[1]), acotado(en[1], alcance[0], alcance[1])
}

// CreateRenderer arma el fondo del lienzo, la foto, la sombra y la capa de recorte.
func (l *LienzoEditor) CreateRenderer() fyne.WidgetRenderer {
	// La foto lleva `shadow-sm`, la UTILIDAD: en oscuro, la tinta del claro.
	r := &lienzoEditorRenderer{l: l, sombra: ui.NuevaSombraUtilidad(tema.SombraSM, 0)}
	r.fondo = canvas.NewRectangle(color.NRGBA{})
	r.damero = canvas.NewRaster(func(w, h int) image.Image {
		css := math.Float32frombits(r.anchoCSS.Load())
		if css <= 0 {
			return image.NewNRGBA(image.Rect(0, 0, w, h))
		}
		return pintarDameroCon(w, h, 8*float32(w)/css)
	})
	r.foto = canvas.NewRaster(r.generar)
	negro := color.NRGBA{A: 140} // el negro al 55 % de la web
	for i := range r.velo {
		r.velo[i] = canvas.NewRectangle(negro)
	}
	r.borde = canvas.NewRectangle(color.NRGBA{})
	r.borde.StrokeColor, r.borde.StrokeWidth = color.NRGBA{R: 255, G: 255, B: 255, A: 255}, 2
	// Blanca con sombra negra: se ve sobre una foto clara y sobre una oscura.
	for i := range r.lineas {
		tinta := color.NRGBA{A: 89}
		if i%2 == 1 {
			tinta = color.NRGBA{R: 255, G: 255, B: 255, A: 153}
		}
		r.lineas[i] = canvas.NewRectangle(tinta)
	}
	for i := range r.asas {
		r.asas[i] = nuevaAsaPintada()
	}
	r.guias = canvas.NewRaster(r.dibujarGuias)
	r.recorte = container.NewClip(container.NewWithoutLayout(r.delRecorte()...))
	r.encima, r.ayudas = nuevoEncima(l), nuevasAyudasPintadas(l)
	l.alSobre = r.refrescarEncima
	l.alPuntero = func() { r.encima.seguirPuntero(l); l.seguirTiradores() }
	r.sombraLinea = canvas.NewRectangle(color.NRGBA{A: 102})
	r.linea = canvas.NewRectangle(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	r.disco = nuevaAsaPintada()
	r.marca = canvas.NewRectangle(color.Transparent)
	r.marca.StrokeWidth = tema.Borde
	r.iconoCortina = iconos.DeSVG([]byte(svgCortina), fyne.NewSize(ladoIconoCortina, ladoIconoCortina))
	r.Refresh()
	return r
}

// divisiones es el `grid-cols-6 grid-rows-6` de la cuadrícula de enderezar.
const divisiones = 6

type lienzoEditorRenderer struct {
	l      *LienzoEditor
	sombra *ui.Sombra
	fondo  *canvas.Rectangle
	damero *canvas.Raster
	foto   *canvas.Raster
	// recorte es el velo, el borde del marco, sus guías y sus asas, que no pasan del lienzo por
	// mucho que se tire de él.
	recorte *container.Clip
	velo    [4]*canvas.Rectangle
	borde   *canvas.Rectangle
	guias   *canvas.Raster
	conGuia guiaPintada
	// enSuMarco es dónde cae el marco en ellas, en puntos.
	enSuMarco recuadroDeFoto
	// lineas son las cinco verticales y las cinco horizontales de la cuadrícula, cada una
	// detrás de su sombra.
	lineas [4 * (divisiones - 1)]*canvas.Rectangle
	asas   [len(asasMarco)]*canvas.Circle
	encima *encimaPintado
	ayudas *ayudasPintadas
	// La cortina: su línea con sombra y el disco con las dos flechas.
	sombraLinea, linea *canvas.Rectangle
	disco              *canvas.Circle
	iconoCortina       *iconos.Dibujo
	marca              *canvas.Rectangle // lo que se marca con la lupa
	anchoCSS           atomic.Uint32     // lo escribe quien coloca y lo lee quien pinta
}

func (r *lienzoEditorRenderer) MinSize() fyne.Size { return fyne.NewSize(0, 0) }
func (r *lienzoEditorRenderer) Destroy()           { r.encima.seleccion.andar.Parar() }

func (r *lienzoEditorRenderer) Objects() []fyne.CanvasObject {
	r.encima.seleccion.andar.Pintado()
	debajo, encima, medidas := r.ayudas.debajo(), r.encima.objetos(), r.ayudas.encima()
	objs := make([]fyne.CanvasObject, 0, 10+len(debajo)+len(encima)+len(medidas)+len(r.lineas))
	objs = append(append(append(objs, r.sombra.Objeto(), r.fondo, r.damero, r.foto), debajo...), encima...)
	for _, l := range r.lineas {
		objs = append(objs, l)
	}
	for _, p := range r.l.puntos {
		objs = append(objs, p)
	}
	for _, p := range r.l.guias.puntos {
		objs = append(objs, p)
	}
	objs = append(objs, r.l.muestras.objetos()...)
	return append(append(append(objs, r.recorte), medidas...), r.sombraLinea, r.linea, r.disco, r.iconoCortina.Objeto(), r.marca, r.l.mando)
}

// ladoDeprisa es a cuánto se reduce la foto mientras se arrastra un mando (`LADO_DEPRISA`), y
// seNota, desde cuánto tarda una pasada para hacerlo.
const (
	ladoDeprisa = 720
	seNota      = 40 * time.Millisecond
)

// pintar pone los ajustes y las capas sobre la foto ya reducida a la pantalla. Si la última
// pasada entera se notó y se está arrastrando un mando, sobre una copia más pequeña: el
// ruido o la claridad miran alrededor de cada píxel, y así el pulgar no va a tirones. Entera
// se pinta al soltar.
func (l *LienzoEditor) pintar(w, h int) *image.NRGBA {
	l.aMedias = l.deprisa && l.tardo > seNota && max(w, h) > ladoDeprisa
	if !l.aMedias {
		empieza := time.Now()
		entera := render.NRGBA(l.avance.Capas(l.cache, model.Receta(l.receta), l.origen))
		l.tardo = time.Since(empieza)
		return entera
	}
	k := float64(ladoDeprisa) / float64(max(w, h))
	if l.menorDe != l.cache {
		l.menor, l.menorDe = image.NewNRGBA(image.Rect(0, 0, max(1, int(k*float64(w))), max(1, int(k*float64(h))))), l.cache
		xdraw.ApproxBiLinear.Scale(l.menor, l.menor.Rect, l.cache, l.cache.Rect, xdraw.Src, nil)
	}
	hecha := render.NRGBA(l.avanceDeprisa.Capas(l.menor, model.Receta(l.receta), l.origen))
	entera := image.NewNRGBA(l.cache.Rect)
	xdraw.ApproxBiLinear.Scale(entera, entera.Rect, hecha, hecha.Rect, xdraw.Src, nil)
	return entera
}

// PonerDeprisa dice si se está arrastrando un mando. Al soltarlo repinta entera la foto, si
// quedó a medias, o la de cerca, que mientras no se hace.
func (l *LienzoEditor) PonerDeprisa(deprisa bool) {
	l.mu.Lock()
	falta := !deprisa && (l.aMedias || l.deprisa && !l.encajada() && !l.cerca.vale(l))
	l.deprisa = deprisa
	l.mu.Unlock()
	if falta {
		l.Refresh()
	}
}

// generar es la foto a los píxeles de pantalla que se le piden, con su color.
func (r *lienzoEditorRenderer) generar(w, h int) image.Image {
	l := r.l
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.fuente == nil || w <= 0 || h <= 0 {
		return image.NewNRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
	}
	cerca := l.deCerca()
	ancho := l.tamPx.Width
	if cerca {
		ancho = l.todo.Width
	}
	if ancho > 0 {
		l.porPunto.Store(math.Float64bits(float64(w) / float64(ancho)))
	}
	if cerca {
		return l.desdeAqui(float32(w)/ancho).en(w, h)
	}
	l.revelar(w, h)
	if !l.cortina || l.Recortando {
		return l.pintada
	}
	// A la izquierda de la cortina, la misma foto sin el color.
	junta := image.NewNRGBA(l.pintada.Rect)
	corte := 4 * int(math.Round(l.division*float64(w)))
	for y := range h {
		i := y * junta.Stride
		copy(junta.Pix[i:i+corte], l.cache.Pix[y*l.cache.Stride:])
		copy(junta.Pix[i+corte:i+4*w], l.pintada.Pix[y*l.pintada.Stride+corte:])
	}
	return junta
}

// revelar deja la foto entera pintada con su receta a esos píxeles.
func (l *LienzoEditor) revelar(w, h int) {
	if l.cache == nil || l.cacheW != w || l.cacheH != h || l.cacheDe != l.fuente {
		red := image.NewNRGBA(image.Rect(0, 0, w, h))
		if l.fuente.Rect.Dx() == w && l.fuente.Rect.Dy() == h {
			draw.Draw(red, red.Rect, l.fuente, image.Point{}, draw.Src)
		} else {
			reescalar.Escalar(red, l.fuente, l.fuente.Rect)
		}
		l.cache, l.cacheW, l.cacheH, l.cacheDe = red, w, h, l.fuente
	}
	if l.pintadaDe != l.cache || !l.pintadaCon.Igual(l.receta) || l.aMedias && !l.deprisa {
		l.pintada, l.pintadaDe, l.pintadaCon = l.pintar(w, h), l.cache, l.receta
	}
}

// Layout encaja la foto: `object-contain` y nunca más grande que su tamaño natural, en
// píxeles de CSS, que es lo que mide un `<canvas>` de N píxeles sin estilo de tamaño.
func (r *lienzoEditorRenderer) Layout(t fyne.Size) {
	l := r.l
	fw, fh := l.Proporcionada()
	k := float32(0)
	if fw > 0 && fh > 0 {
		// Con el marco suelto, la foto se encoge para que quepa lo de alrededor.
		parte := float32(1)
		if l.Recortando && l.Fuera && l.Marco != nil {
			parte = l.encaje
		}
		k = min(1, parte*t.Width/float32(fw), parte*t.Height/float32(fh))
	}
	l.mu.Lock()
	antes := l.todo
	pos, tam := l.colocar(t, float32(fw), float32(fh), k, l.recta())
	va := l.mirada()
	otroSitio := l.caja != pos || l.tamPx != tam || antes != t || l.colocada != va
	l.caja, l.tamPx, l.colocada = pos, tam, va
	l.mu.Unlock()
	r.anchoCSS.Store(math.Float32bits(tam.Width))
	r.colocarFoto(pos, tam)
	r.colocarCortina(pos, tam)
	r.encima.colocar(l, pos, tam)
	r.ayudas.colocar(l, pos, tam)
	l.guias.colocar()
	l.muestras.colocar()
	if otroSitio && l.alColocar != nil {
		l.alColocar()
	}
	r.colocarMarca()

	n := 0
	if l.Cuadricula && !l.Recortando {
		n = divisiones
	}
	r.colocarCuadricula(pos, tam, n)
	ver := l.Recortando && l.Marco != nil
	r.recorte.Hidden = !ver
	r.colocarMando(ver)
	if ver {
		r.colocarRecorte(pos, tam)
	}
	if l.Cerca != nil {
		l.Cerca()
	}
}

// colocarFoto la pone en su sitio, con su fondo y su sombra. Ampliada o girada va por toda la mesa y trae
// su fondo.
func (r *lienzoEditorRenderer) colocarFoto(pos fyne.Position, tam fyne.Size) {
	l := r.l
	cerca := l.deCerca()
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if r.fondo.Hidden = cerca; cerca {
		r.damero.Hidden = true
		r.sombra.Ajustar(pos, fyne.Size{}, v)
		r.foto.Move(fyne.Position{})
		r.foto.Resize(l.todo)
		return
	}
	l.mu.Lock()
	r.damero.Hidden = l.fondo != FondoDamero
	l.mu.Unlock()
	for _, o := range []fyne.CanvasObject{r.fondo, r.damero, r.foto} {
		o.Move(pos)
		o.Resize(tam)
	}
	r.sombra.Ajustar(pos, tam, v)
}

// aLaVista es lo que se ve en el lienzo de esa caja.
func (l *LienzoEditor) aLaVista(pos fyne.Position, tam fyne.Size) (fyne.Position, fyne.Size) {
	x0, y0 := max(pos.X, 0), max(pos.Y, 0)
	x1, y1 := min(pos.X+tam.Width, l.todo.Width), min(pos.Y+tam.Height, l.todo.Height)
	return fyne.NewPos(x0, y0), fyne.NewSize(max(x1-x0, 0), max(y1-y0, 0))
}

// delRecorte son las piezas de la capa de recorte, en el orden en que se pintan.
func (r *lienzoEditorRenderer) delRecorte() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, len(r.velo)+2+len(r.asas))
	for _, v := range r.velo {
		objs = append(objs, v)
	}
	objs = append(objs, r.borde, r.guias)
	for _, a := range r.asas {
		objs = append(objs, a)
	}
	return objs
}

// colocarRecorte pone la capa de recorte, con la foto en ese sitio. El
// `shadow-[0_0_0_9999px_rgba(0,0,0,0.55)]` es un velo sobre lo que NO es el marco, y el marco lleva
// `border-2 border-white`. Como en la web, no pasa de la foto, o de lo que alcanza el marco si puede
// salirse: el panel lleva «Aplicar el recorte» y tiene que verse encendido.
func (r *lienzoEditorRenderer) colocarRecorte(pos fyne.Position, tam fyne.Size) {
	l := r.l
	// El lienzo no llega al borde de su hueco, y media asa puede asomar por ahí.
	r.recorte.Move(fyne.NewPos(-RellenoEditor, -RellenoEditor))
	r.recorte.Resize(l.todo.AddWidthHeight(2*RellenoEditor, 2*RellenoEditor))
	pMarco, tMarco := l.rectMarco()
	r.l.mando.Move(pMarco)
	r.l.mando.Resize(tMarco)
	pos, pMarco = pos.AddXY(RellenoEditor, RellenoEditor), pMarco.AddXY(RellenoEditor, RellenoEditor)
	if l.Fuera {
		pos, tam = fyne.Position{}, r.recorte.Size()
	}
	// En puntos enteros: con fracciones, entre un velo y el siguiente quedaba una raya de
	// lado a lado de la ventana.
	x0, y0 := redondo(pMarco.X), redondo(pMarco.Y)
	x1, y1 := redondo(pMarco.X+tMarco.Width), redondo(pMarco.Y+tMarco.Height)
	pMarco, tMarco = fyne.NewPos(x0, y0), fyne.NewSize(x1-x0, y1-y0)
	r.enSuMarco = recuadroDeFoto{ancho: tMarco.Width, alto: tMarco.Height}
	if l.encajada() {
		r.guias.Move(pMarco)
		r.guias.Resize(tMarco)
	} else { // por toda la mesa: el marco puede medir mucho más que ella
		r.enSuMarco.x, r.enSuMarco.y = pMarco.X, pMarco.Y
		r.guias.Move(fyne.Position{})
		r.guias.Resize(r.recorte.Size())
	}
	r.colocarAsas(pMarco, tMarco)
	colocar := func(o fyne.CanvasObject, x, y, w, h float32) {
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(max(w, 0), max(h, 0)))
	}
	fx0, fy0 := redondo(pos.X), redondo(pos.Y)
	fx1, fy1 := redondo(pos.X+tam.Width), redondo(pos.Y+tam.Height)
	vy0, vy1 := max(fy0, y0), min(fy1, y1)
	colocar(r.velo[0], fx0, fy0, fx1-fx0, vy0-fy0)
	colocar(r.velo[1], fx0, vy1, fx1-fx0, fy1-vy1)
	colocar(r.velo[2], fx0, vy0, x0-fx0, vy1-vy0)
	colocar(r.velo[3], x1, vy0, fx1-x1, vy1-vy0)
	// El trazo de Fyne va CENTRADO en el borde (regla 4 de ui.go); el `border-2` de CSS,
	// por dentro: se mete un píxel para que los dos caigan en la caja.
	colocar(r.borde, x0+1, y0+1, x1-x0-2, y1-y0-2)
}

// colocarMando enseña lo que recibe el foco si hay algo que mover con las flechas: el marco del
// recorte, la cortina, el de un texto o una forma, o la foto entera si es una vista.
func (r *lienzoEditorRenderer) colocarMando(recortando bool) {
	l := r.l
	_, cortina := l.Cortina()
	deCapa := l.trabajando() && (l.sobre.Marco != nil || l.sobre.Mirando != "")
	if deCapa {
		pos, tam := l.caja, l.tamPx
		if l.sobre.Marco != nil {
			pos, tam = l.cabeElMarco()
		}
		pos, tam = l.aLaVista(pos, tam)
		l.mando.Move(pos)
		l.mando.Resize(tam)
	}
	if oculto := !recortando && !cortina && !deCapa; l.mando.Hidden != oculto {
		l.mando.Hidden = oculto
		l.mando.Refresh()
	}
}

// refrescarEncima repinta lo que va sobre la foto, sin rehacer la foto.
func (r *lienzoEditorRenderer) refrescarEncima() {
	r.encima.colocar(r.l, r.l.caja, r.l.tamPx)
	r.ayudas.colocar(r.l, r.l.caja, r.l.tamPx)
	r.l.guias.colocar()
	r.l.muestras.colocar()
	r.colocarMando(r.l.Recortando && r.l.Marco != nil)
	for _, o := range r.encima.objetos() {
		o.Refresh()
	}
}

// guiaPintada es la de un marco de ese tamaño, que no se vuelve a dibujar al moverlo.
type guiaPintada struct {
	cual  string
	mide  image.Point
	sitio recuadroDeFoto
	img   *image.RGBA
}

// dibujarGuias son las líneas que ayudan a componer, en el marco entero.
func (r *lienzoEditorRenderer) dibujarGuias(w, h int) image.Image {
	l := r.l
	cual, mide, sitio := l.Guia, image.Pt(w, h), recuadroDeFoto{0, 0, float32(w), float32(h), 0}
	escala := float32(1)
	if ancho := r.guias.Size().Width; ancho > 0 {
		escala = float32(w) / ancho
	}
	if m := r.enSuMarco; m.x != 0 || m.y != 0 {
		sitio = recuadroDeFoto{m.x * escala, m.y * escala, m.ancho * escala, m.alto * escala, 0}
	}
	if g := &r.conGuia; g.img == nil || g.cual != cual || g.mide != mide || g.sitio != sitio {
		s := sobreLaFoto{}
		for _, linea := range encuadrar.LineasDeGuia(cual, image.Pt(entero(sitio.ancho), entero(sitio.alto))) {
			puntos := make([]punto, len(linea))
			for i, p := range linea {
				puntos[i] = p
			}
			s.Lineas = append(s.Lineas, puntos)
		}
		*g = guiaPintada{cual, mide, sitio, s.dibujar(w, h, escala, sitio)}
	}
	return r.conGuia.img
}

func redondo(v float32) float32 { return float32(math.Round(float64(v))) }

// colocarCuadricula parte esa caja en n×n con sus líneas; 0, ninguna.
func (r *lienzoEditorRenderer) colocarCuadricula(pos fyne.Position, tam fyne.Size, n int) {
	for i, l := range r.lineas {
		l.Hidden = i/4+1 >= n || tam.Width <= 0
		if l.Hidden {
			continue
		}
		sombra := float32(1 - i%2) // un píxel a la derecha y abajo de su línea
		k := float32(i/4+1) / float32(n)
		en, mide := pos.AddXY(0, tam.Height*k-tema.Borde+sombra), fyne.NewSize(tam.Width, tema.Borde)
		if i/2%2 == 0 {
			en, mide = pos.AddXY(tam.Width*k-tema.Borde+sombra, 0), fyne.NewSize(tema.Borde, tam.Height)
		}
		if !r.l.encajada() {
			en, mide = r.l.aLaVista(en, mide)
			l.Hidden = mide.Width <= 0 || mide.Height <= 0
		}
		l.Move(en)
		l.Resize(mide)
	}
}

// Refresh repinta con el fondo elegido y el color de la receta.
func (r *lienzoEditorRenderer) Refresh() {
	l := r.l
	l.mu.Lock()
	fondo := l.fondo
	l.mu.Unlock()
	r.fondo.FillColor = fondo.colorFondo()
	r.Layout(l.Size())
	for _, o := range r.Objects() {
		o.Refresh()
	}
	for _, c := range l.copias {
		c.Refresh()
	}
	if l.alRepintar != nil {
		l.alRepintar()
	}
}
