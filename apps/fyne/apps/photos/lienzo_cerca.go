// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"slices"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/math/f64"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/trazo"
)

// # La foto, ampliada o girada
//
// Entera y derecha se pinta a los píxeles de la pantalla, uno a uno (lienzo_editor.go). De cualquier otra
// manera se copia de una ya pintada, solo el trozo que se ve y del tamaño de la mesa: correrla o acercarse
// no vuelve a revelarla. La que se copia es esa misma y, en cuanto se necesitan más píxeles de los que
// tiene, otra más grande que se hace fuera del hilo de la interfaz (detalle_editor.go).

const (
	// estira es lo que se puede estirar una sin que se note, y encoge, cuánto se encoge antes de que
	// saltarse píxeles se note.
	estira, encoge = 1.15, 0.7
	// seVenPixeles es desde cuándo se enseñan como cuadros, y cabeLaRaya, como cuadros con su raya: lo que
	// ocupa cada uno, en puntos.
	seVenPixeles, cabeLaRaya = 2, 8
	// enNada es lo que se espera a la buena antes de enseñar mientras la otra.
	enNada = 250 * time.Millisecond
)

var tintaDePixeles = color.NRGBA{R: 128, G: 128, B: 128, A: 115}

// deCerca es la foto pintada a más píxeles de los que ocupa entera en la mesa.
type deCerca struct {
	limpia, pintada *image.NRGBA
	// de y con son la fuente y la receta de las que salió, hoja, lo que mide de verdad lo que se ve, y
	// lado, el de la copia de la foto.
	de   *image.NRGBA
	con  api.Receta
	hoja image.Point
	lado int
	// tardo es lo que costó.
	tardo time.Duration
}

// ---- Desde dónde se mira ----

// mirilla es desde dónde se mira en un sitio, y contra qué: suya y hueco. todo es lo que mide el sitio, y
// forma, la de la foto.
type mirilla struct {
	todo  fyne.Size
	suya  mirada
	hueco huecoDeFoto
	forma float64
}

// cambiada es la nueva. Con la foto derecha a la fuerza, el giro que tenía se queda para luego.
func (m *mirilla) cambiada(como func(mirada, huecoDeFoto) mirada, recta bool) (nueva mirada, cambia bool) {
	if m.hueco.ancho <= 0 {
		return m.suya, false
	}
	nueva = como(m.derecha(recta), m.hueco)
	if recta {
		nueva.Giro = m.suya.Giro
	}
	return nueva, nueva != m.suya
}

// derecha es la suya, sin girar si no se puede.
func (m *mirilla) derecha(recta bool) mirada {
	v := m.suya
	if recta {
		v.Giro = 0
	}
	return v
}

// desdeElCentro es un punto del sitio en puntos desde su centro, que es como los cuenta [mirada].
func (m *mirilla) desdeElCentro(p fyne.Position) punto {
	return punto{float64(p.X - m.todo.Width/2), float64(p.Y - m.todo.Height/2)}
}

// colocar dice dónde cae ahí una foto de w × h que encajada se ve a k. Con otra forma se empieza a mirar
// de nuevo.
func (m *mirilla) colocar(todo fyne.Size, w, h, k float32, recta bool) (pos fyne.Position, tam fyne.Size) {
	tam = fyne.NewSize(w*k, h*k)
	m.todo, m.hueco = todo, huecoDeFoto{}
	if tam.Width <= 0 || tam.Height <= 0 {
		return pos, fyne.Size{}
	}
	ancho, alto := float64(tam.Width), float64(tam.Height)
	m.hueco = huecoDeFoto{
		ancho: ancho, alto: alto, escala: float64(k),
		sitio: punto{max(ancho, float64(todo.Width)), max(alto, float64(todo.Height))}, // en la que la llena, sin un pelo de menos
	}
	if forma := ancho / alto; math.Abs(m.forma-forma) > 0.001*forma {
		m.forma, m.suya = forma, m.hueco.entera(m.suya.Giro)
	}
	v := m.derecha(recta)
	centro := v.centro(m.hueco)
	if v.Z != 1 {
		tam = fyne.NewSize(float32(ancho*v.Z), float32(alto*v.Z))
	}
	return fyne.NewPos((todo.Width-tam.Width)/2+float32(centro[0]), (todo.Height-tam.Height)/2+float32(centro[1])), tam
}

// mirada es la de ahora: mientras se recorta, se endereza o se compara, sin girar.
func (l *LienzoEditor) mirada() mirada { return l.derecha(l.recta()) }

// recta dice si no se puede mirar girada: lo que se traza de lado a lado de la mesa se traza con la foto
// derecha.
func (l *LienzoEditor) recta() bool {
	return l.Recortando || l.Cuadricula || l.Recta || l.cortina
}

// encajada dice si se ve entera y derecha.
func (l *LienzoEditor) encajada() bool { return l.mirada() == deEntrada }

// deCerca dice si se enseña una copia, y no la que se pinta para verla entera.
func (l *LienzoEditor) deCerca() bool { return !l.encajada() && l.tamPx.Width > 0 }

// mirar cambia desde dónde se mira.
func (l *LienzoEditor) mirar(como func(mirada, huecoDeFoto) mirada) {
	nueva, cambia := l.cambiada(como, l.recta())
	if !cambia {
		return
	}
	l.mu.Lock()
	l.suya = nueva
	l.mu.Unlock()
	l.Refresh()
	if l.AlMirar != nil {
		l.AlMirar()
	}
}

// seMira es donde se ve la foto: la mesa, o la segunda vista.
type seMira interface {
	mirar(como func(mirada, huecoDeFoto) mirada)
	mirada() mirada
	// recta dice si no se puede girar, y porCiento, a cuánto se ve la foto.
	recta() bool
	porCiento() float64
	densidad() float64
	// masCerca es a cuánto se ve lo más cerca que se puede.
	masCerca() float64
}

func verEntera(l seMira) {
	l.mirar(func(v mirada, h huecoDeFoto) mirada { return h.entera(v.Giro) })
}

// verA la pone a ese tanto por ciento.
func verA(l seMira, p float64) {
	k := l.densidad()
	l.mirar(func(v mirada, h huecoDeFoto) mirada { return v.ampliada(h, h.deCiento(p, k), punto{}) })
}

// ampliar lo hace esas veces desde un punto, contado desde el centro.
func ampliar(l seMira, veces float64, en punto) {
	l.mirar(func(v mirada, h huecoDeFoto) mirada { return v.ampliada(h, v.Z*veces, en) })
}

// girar la gira esos grados más desde un punto, y verGirada, hasta ahí.
func girar(l seMira, grados float64, en punto) {
	if !l.recta() {
		l.mirar(func(v mirada, h huecoDeFoto) mirada { return v.girada(h, v.Giro+grados, en) })
	}
}

func verGirada(l seMira, giro float64) { girar(l, giro-l.mirada().Giro, punto{}) }

func (l *LienzoEditor) porCiento() float64 { return l.hueco.porCiento(l.suya.Z, l.densidad()) }

func (l *LienzoEditor) masCerca() float64 { return l.masDeCerca(l.densidad()) }

func (m *mirilla) masDeCerca(densidad float64) float64 {
	if m.hueco.ancho <= 0 {
		return 100
	}
	_, cerca := m.hueco.topes()
	return m.hueco.porCiento(cerca, densidad)
}

// alPixel es lo que ocupa cada píxel de la foto, en puntos.
func (l *LienzoEditor) alPixel() float64 { return l.hueco.escala * l.suya.Z }

// densidad son los píxeles de la pantalla en cada punto.
func (l *LienzoEditor) densidad() float64 {
	if d := math.Float64frombits(l.porPunto.Load()); d > 0 {
		return d
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(l); c != nil && c.Scale() > 0 {
		return float64(c.Scale())
	}
	return 1
}

// ---- De cuál se copia ----

// largo es el de la foto entera como se ve, en píxeles de la pantalla: en la mesa o en la copia en la que
// se vea más grande. Y encajado, el de la que se pinta para verla entera.
func (l *LienzoEditor) largo() (largo, encajado float64) {
	largo = float64(max(l.tamPx.Width, l.tamPx.Height))
	for _, c := range l.copias {
		largo = max(largo, c.largo())
	}
	k := l.densidad()
	return k * largo, k * max(l.hueco.ancho, l.hueco.alto)
}

// vale dice si es la de ahora.
func (c *deCerca) vale(l *LienzoEditor) bool {
	return c.pintada != nil && c.de == l.fuente && c.con.Igual(l.receta)
}

// enseguida dice si la de cerca se rehace a la vez que se arrastra algo.
func (c *deCerca) enseguida() bool { return c.pintada != nil && c.tardo < enNada }

// revelarla deja la foto entera pintada a los píxeles que ocuparía encajada: es la que se enseña
// mientras no hay otra mejor.
func (l *LienzoEditor) revelarla() {
	k := l.densidad()
	w, h := max(1, int(math.Round(l.hueco.ancho*k))), max(1, int(math.Round(l.hueco.alto*k)))
	casi := func(a, b int) bool { return a-b <= 1 && b-a <= 1 }
	if l.cacheDe == l.fuente && casi(w, l.cacheW) && casi(h, l.cacheH) {
		w, h = l.cacheW, l.cacheH // encajada la pide el toolkit, que redondea por su cuenta
	}
	l.revelar(w, h)
}

// mirando es cómo se copia desde esa mirada, con esos píxeles por punto. Hay que tener el cerrojo.
func (l *LienzoEditor) mirando(sitio recuadroDeFoto, k float32) ampliada {
	c, hoja := &l.cerca, l.medidas()
	if _, encajado := l.largo(); float64(max(sitio.ancho, sitio.alto)) <= estira*encajado ||
		!c.vale(l) && (!l.esperando || !c.enseguida() || c.hoja != hoja) {
		l.revelarla()
		c = &deCerca{limpia: l.cache, pintada: l.pintada}
	}
	limpia, pintada := c.limpia, c.pintada
	a := ampliada{de: pintada, fondo: l.fondo, sitio: sitio, porPunto: k, opaca: pintada.Opaque()}
	a.pixeles = pintada.Rect.Dx() == hoja.X && float64(sitio.ancho/k) >= seVenPixeles*float64(hoja.X)
	if l.cortina && !l.Recortando {
		a.sin, a.corte = limpia, l.division
	}
	return a
}

// desdeAqui es como se ve ahora en la mesa.
func (l *LienzoEditor) desdeAqui(k float32) ampliada {
	a := l.mirando(l.recuadro(k), k)
	a.hoja = l.medidas()
	a.rayas = l.Pixeles && l.alPixel() >= cabeLaRaya
	return a
}

// esperar es que se está haciendo otra, y sinCerca, que ya no hace falta ninguna.
func (l *LienzoEditor) esperar() {
	l.mu.Lock()
	l.esperando = true
	l.mu.Unlock()
}

func (l *LienzoEditor) sinCerca() {
	l.mu.Lock()
	l.cerca, l.esperando = deCerca{}, false
	l.mu.Unlock()
}

// ponerCerca deja la que se estaba esperando, y la enseña.
func (l *LienzoEditor) ponerCerca(c deCerca) {
	l.mu.Lock()
	l.cerca, l.esperando = c, false
	l.mu.Unlock()
	l.Refresh()
}

// ---- Copiarla ----

// recuadroDeFoto es dónde cae la foto en una imagen, en píxeles, y lo que está girada alrededor de su
// centro.
type recuadroDeFoto struct {
	x, y, ancho, alto float32
	giro              float64
}

func (r recuadroDeFoto) en(q punto) [2]float32 {
	x, y := float32(q[0])*r.ancho, float32(q[1])*r.alto
	if r.giro == 0 {
		return [2]float32{r.x + x, r.y + y}
	}
	d := girado(punto{float64(x - r.ancho/2), float64(y - r.alto/2)}, r.giro)
	return [2]float32{r.x + r.ancho/2 + float32(d[0]), r.y + r.alto/2 + float32(d[1])}
}

// dondeCae es dónde está la foto en una de esos píxeles que se pone encima de ella: encajada va justo por
// donde la foto, y si no, por toda la mesa. k son los píxeles por punto.
func (l *LienzoEditor) dondeCae(w, h int) (foto recuadroDeFoto, k float32, hay bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	switch {
	case l.tamPx.Width <= 0 || l.todo.Width <= 0:
		return foto, 1, false
	case l.encajada():
		return recuadroDeFoto{0, 0, float32(w), float32(h), 0}, float32(w) / l.tamPx.Width, true
	}
	k = float32(w) / l.todo.Width
	return l.recuadro(k), k, true
}

// recuadro es el de la foto en una imagen del tamaño de la mesa, con esos píxeles por punto.
func (l *LienzoEditor) recuadro(k float32) recuadroDeFoto {
	return recuadroDeFoto{l.caja.X * k, l.caja.Y * k, l.tamPx.Width * k, l.tamPx.Height * k, l.mirada().Giro}
}

func (r recuadroDeFoto) esquinas() [4][2]float32 {
	return [...][2]float32{r.en(punto{0, 0}), r.en(punto{1, 0}), r.en(punto{1, 1}), r.en(punto{0, 1})}
}

// desde es cómo se va de los píxeles de una copia de la foto de ese tamaño a los de la imagen.
func (r recuadroDeFoto) desde(de image.Rectangle) f64.Aff3 {
	sen, cos := 0.0, 1.0
	if r.giro != 0 {
		sen, cos = math.Sincos(r.giro * math.Pi / 180)
	}
	kx, ky := float64(r.ancho)/float64(de.Dx()), float64(r.alto)/float64(de.Dy())
	cx, cy := float64(r.x)+float64(r.ancho)/2, float64(r.y)+float64(r.alto)/2
	w, h := float64(r.ancho)/2, float64(r.alto)/2
	return f64.Aff3{kx * cos, -ky * sen, cx - w*cos + h*sen, kx * sen, ky * cos, cy - w*sen - h*cos}
}

// enTiras reparte las filas de una imagen entre los procesadores.
func enTiras(m *image.RGBA, hacer func(tira *image.RGBA)) {
	n := min(runtime.GOMAXPROCS(0), 1+m.Rect.Dy()/64)
	var todas sync.WaitGroup
	for i := range n {
		tira := m.Rect
		tira.Min.Y, tira.Max.Y = m.Rect.Min.Y+i*m.Rect.Dy()/n, m.Rect.Min.Y+(i+1)*m.Rect.Dy()/n
		todas.Go(func() {
			if s, vale := m.SubImage(tira).(*image.RGBA); vale && !s.Rect.Empty() {
				hacer(s)
			}
		})
	}
	todas.Wait()
}

// copiar pone una copia de la foto encima de lo que haya en `m`.
func copiar(m *image.RGBA, de *image.NRGBA, sitio recuadroDeFoto, pixeles bool, op xdraw.Op) {
	var como xdraw.Transformer = xdraw.ApproxBiLinear
	switch {
	case pixeles:
		como = xdraw.NearestNeighbor
	case float64(sitio.ancho) < encoge*float64(de.Rect.Dx()):
		como = xdraw.BiLinear
	}
	va := sitio.desde(de.Rect)
	enTiras(m, func(tira *image.RGBA) { como.Transform(tira, va, de, de.Rect, op, nil) })
}

// cuadrosDeFondo es el damero de detrás de la foto, según dónde esté.
type cuadrosDeFondo struct {
	x, y, lado float32
	tinta      color.NRGBA
}

func (cuadrosDeFondo) ColorModel() color.Model { return color.NRGBAModel }
func (cuadrosDeFondo) Bounds() image.Rectangle { return image.Rect(-1e9, -1e9, 1e9, 1e9) }

func (c cuadrosDeFondo) At(x, y int) color.Color {
	enCuadros := func(v, desde float32) int { return int(math.Floor(float64((v - desde) / c.lado))) }
	if (enCuadros(float32(x), c.x)+enCuadros(float32(y), c.y))&1 == 1 {
		return c.tinta
	}
	return color.NRGBA{}
}

// ampliada es lo que hace falta para copiar la foto en una imagen.
type ampliada struct {
	de *image.NRGBA
	// sin es la de antes del color, que se ve a la izquierda de corte, de 0 a 1.
	sin   *image.NRGBA
	corte float64
	// pixeles es que se ven como cuadros, y rayas, separados: entonces hoja es lo que mide la foto.
	pixeles, rayas bool
	hoja           image.Point
	// opaca es que no deja ver el fondo.
	opaca    bool
	fondo    FondoLienzo
	sitio    recuadroDeFoto
	porPunto float32
}

func (a ampliada) en(w, h int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	destino := m
	if a.sitio.giro == 0 { // los píxeles cuyo centro cae en ella
		borde := image.Rect(entero(a.sitio.x), entero(a.sitio.y), entero(a.sitio.x+a.sitio.ancho), entero(a.sitio.y+a.sitio.alto))
		destino, _ = m.SubImage(borde).(*image.RGBA)
	}
	if destino == nil || destino.Rect.Empty() {
		return m
	}
	op := xdraw.Src
	if !a.opaca {
		op = xdraw.Over
		enTiras(destino, func(tira *image.RGBA) {
			xdraw.Draw(tira, tira.Rect, image.NewUniform(a.fondo.colorFondo()), image.Point{}, xdraw.Src)
			if a.fondo == FondoDamero {
				cuadros := cuadrosDeFondo{a.sitio.x, a.sitio.y, 8 * a.porPunto, tema.Color("neutral-200", tema.Claro)}
				xdraw.Draw(tira, tira.Rect, cuadros, tira.Rect.Min, xdraw.Over)
			}
		})
	}
	copiar(destino, a.de, a.sitio, a.pixeles, op)
	if a.sin != nil {
		izquierda := destino.Rect
		izquierda.Max.X = entero(a.sitio.x + float32(a.corte)*a.sitio.ancho)
		if s, vale := m.SubImage(izquierda.Intersect(destino.Rect)).(*image.RGBA); vale && !s.Rect.Empty() {
			copiar(s, a.sin, a.sitio, a.pixeles, op)
		}
	}
	if a.rayas {
		a.rayar(m)
	}
	if a.sitio.giro != 0 {
		a.recortar(m)
	}
	return m
}

func entero(v float32) int { return int(math.Round(float64(v))) }

// recortar deja solo lo que cae en la foto girada, con el borde suave.
func (a ampliada) recortar(m *image.RGBA) {
	p := trazo.Nueva(m.Rect.Dx(), m.Rect.Dy())
	p.Empezar()
	dentro := a.sitio // medio píxel hacia dentro: los del borde también están copiados
	dentro.x, dentro.y, dentro.ancho, dentro.alto = dentro.x+0.5, dentro.y+0.5, dentro.ancho-1, dentro.alto-1
	for i, e := range dentro.esquinas() {
		if i == 0 {
			p.Ras.MoveTo(e[0], e[1])
		} else {
			p.Ras.LineTo(e[0], e[1])
		}
	}
	p.Ras.ClosePath()
	coge := image.NewAlpha(m.Rect)
	p.Ras.Draw(coge, coge.Rect, image.Opaque, image.Point{})
	enTiras(m, func(tira *image.RGBA) {
		for y := tira.Rect.Min.Y; y < tira.Rect.Max.Y; y++ {
			fila := m.Pix[y*m.Stride:][:4*m.Rect.Dx()]
			for x, c := range coge.Pix[y*coge.Stride:][:m.Rect.Dx()] {
				if c == 255 {
					continue
				}
				q := fila[4*x : 4*x+4]
				for i, v := range q {
					q[i] = uint8(uint32(v) * uint32(c) / 255) //nolint:gosec // G115: no pasa de 255.
				}
			}
		}
	})
}

// rayar pone la que hay entre cada píxel de la foto y el siguiente, solo donde se ve.
func (a ampliada) rayar(m *image.RGBA) {
	p := &pluma{Pluma: trazo.Nueva(m.Rect.Dx(), m.Rect.Dy()), escala: 1}
	p.Img = m
	// Las esquinas de la imagen, en píxeles de la foto.
	vuelta := invertir(a.sitio.desde(image.Rectangle{Max: a.hoja}))
	w, h := float64(m.Rect.Dx()), float64(m.Rect.Dy())
	var suyas [2][4]float64
	for i, e := range [...]punto{{0, 0}, {w, 0}, {w, h}, {0, h}} {
		suyas[0][i] = vuelta[0]*e[0] + vuelta[1]*e[1] + vuelta[2]
		suyas[1][i] = vuelta[3]*e[0] + vuelta[4]*e[1] + vuelta[5]
	}
	hoja := punto{float64(a.hoja.X), float64(a.hoja.Y)}
	var desde, hasta punto
	for eje := range suyas {
		desde[eje] = max(0, math.Floor(slices.Min(suyas[eje][:])))
		hasta[eje] = min(hoja[eje], math.Ceil(slices.Max(suyas[eje][:])))
	}
	p.Empezar()
	for eje := range suyas {
		for v := desde[eje]; v <= hasta[eje]; v++ {
			de, al := desde, hasta
			de[eje], al[eje] = v, v
			p.fina(a.sitio.en(punto{de[0] / hoja[0], de[1] / hoja[1]}), a.sitio.en(punto{al[0] / hoja[0], al[1] / hoja[1]}), 0)
		}
	}
	p.Rellenar(tintaDePixeles)
}

func invertir(m f64.Aff3) f64.Aff3 {
	d := m[0]*m[4] - m[1]*m[3]
	return f64.Aff3{
		m[4] / d, -m[1] / d, (m[1]*m[5] - m[4]*m[2]) / d,
		-m[3] / d, m[0] / d, (m[3]*m[2] - m[0]*m[5]) / d,
	}
}
