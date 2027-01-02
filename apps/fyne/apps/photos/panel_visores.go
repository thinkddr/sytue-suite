// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/visores"
)

// # Cuánta luz y qué colores hay en lo que se ve
//
// El histograma de cada canal, con sus medidas, y los visores, que son una imagen (`Histograma.tsx`).
// Las gráficas son para la vista; lo que se lee son las frases de debajo.

const (
	// ladoMuestra es a cuánto se reduce la foto para contar su luz, y ladoDeVisor, para dibujar un
	// visor: un punto por columna.
	ladoMuestra = 256
	ladoDeVisor = 512
	// altoHistograma es lo que mide la gráfica.
	altoHistograma = 20 * 0.25 * tema.Rem
	visorDeBarras  = "histograma"
)

// visoresDelCatalogo es `catalogo-visores.ts`, y las maneras de decir un color.
type visoresDelCatalogo struct {
	Cuales  []conRotulo
	Canales []struct {
		ID, Rotulo string
		Son        []int
	}
	Modelos []string
}

// mirandoLaLuz es lo que se mira, que sigue igual al volver de otra pestaña: `EstadoDeVisores`.
type mirandoLaLuz struct {
	abierto bool
	// cual y canal son del catálogo.
	cual, canal int
	// capa y seleccion son solo eso; detalle, con todos los píxeles y no con una muestra.
	capa, seleccion, detalle bool
	ganancia                 float64
	medidas                  bool
	tono                     int

	contando bool
	hecho    luzContada
	mirada   loQueMira
}

func (y *mirandoLaLuz) visor() string { return catalogo().Visores.Cuales[y.cual].ID }

// queSeCuenta es de qué foto, y cómo.
type queSeCuenta struct {
	foto     *image.NRGBA
	coge     *image.Alpha
	receta   api.Receta
	origen   image.Point
	otras    int // [loSeleccionado.llegadas]
	visor    string
	ganancia float64
	detalle  bool
}

func (q queSeCuenta) igual(o queSeCuenta) bool {
	return q.foto == o.foto && q.coge == o.coge && q.origen == o.origen && q.otras == o.otras && q.visor == o.visor &&
		q.ganancia == o.ganancia && q.detalle == o.detalle && q.receta.Igual(o.receta)
}

// luzContada es lo que ha salido: cuenta es nil mientras no hay nada, y dibujo, si no es un visor.
type luzContada struct {
	de     queSeCuenta
	cuenta *visores.Cuenta
	dibujo *image.NRGBA
}

// loQueMira es de quien cuenta, y cuenta uno cada vez: la foto reducida, de cuál y a cuánto, y lo ya
// pintado sobre ella, con cuántas de las otras.
type loQueMira struct {
	menor, de *image.NRGBA
	lado      int
	avance    render.Avance
	otras     int
}

func (m *loQueMira) contar(q queSeCuenta, otras render.Buscar) luzContada {
	lado := ladoMuestra
	switch {
	case q.detalle || q.visor == visores.Densidad: // al reducirla se pierden las frecuencias más finas
		lado = max(q.foto.Rect.Dx(), q.foto.Rect.Dy())
	case q.visor != visorDeBarras:
		lado = ladoDeVisor
	}
	if m.de != q.foto || m.lado != lado {
		m.menor, m.de, m.lado = enPequenyo(q.foto, lado), q.foto, lado
	}
	if m.avance.Otras == nil || m.otras != q.otras {
		m.avance, m.otras = render.Avance{Otras: render.OtrasDeEditar(otras)}, q.otras
	}
	foto := render.NRGBA(m.avance.Capas(m.menor, model.Receta(q.receta), q.origen))
	sale := luzContada{de: q, cuenta: visores.Contar(foto, q.coge)}
	if q.visor != visorDeBarras {
		sale.dibujo = visores.Dibujar(foto, q.coge, q.visor, q.ganancia)
	}
	return sale
}

// contarLaLuz la cuenta aparte si lo que se mira no es lo contado, y repinta al acabar: lo que haya
// cambiado mientras se mira entonces. `vista` es la receta que enseña el lienzo.
func (t *taller) contarLaLuz(vista api.Receta) {
	y := &t.luz
	if !y.abierto || y.contando || t.a == nil || t.a.ed == nil || t.a.ed.fuente == nil {
		return
	}
	e := t.a.ed
	if y.capa && e.capaElegida >= 0 {
		vista = api.Receta(arbol.Aislar(model.Receta(e.receta), e.capaElegida))
	}
	vista.Ayudas, vista.Seleccion = nil, nil // no cambian la foto
	q := queSeCuenta{
		foto: e.fuente, receta: vista, origen: e.origenDe(vista), otras: t.sel.llegadas,
		visor: y.visor(), ganancia: y.ganancia, detalle: y.detalle,
	}
	if y.seleccion && e.seleccionada() != nil {
		q.coge = t.sel.coge.coge
	}
	if y.hecho.cuenta != nil && y.hecho.de.igual(q) {
		return
	}
	y.contando = true
	t.a.enSesion(func(context.Context) {
		hecho := y.mirada.contar(q, e.otras.buscar)
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		t.a.deVueltaA(e, func() {
			y.contando, y.hecho = false, hecho
			if t.gesto == nil { // el panel, al soltar
				t.a.pintarEditor()
			}
		})
	})
}

func (a *App) alternarHistograma() {
	if e := a.ed; e != nil {
		e.taller.luz.abierto = !e.taller.luz.abierto
		a.pintarEditor()
	}
}

// ---- En el panel ----

// panelDeVisores es lo de debajo de los filtros.
func (t *taller) panelDeVisores(v Vista, d Editor) []ui.Bloque {
	y, cat, l := &t.luz, catalogo().Visores, v.T.Locale()
	canal, esBarras := cat.Canales[y.canal], y.visor() == visorDeBarras
	hueco := tema.Espacio(2)
	poner := func(a *int) func(int) { return func(i int) { t.ajustar(func() { *a = i }) } }
	rotulos := make([]string, len(cat.Cuales))
	for i, x := range cat.Cuales {
		rotulos[i] = v.Traduce(x.Rotulo)
	}
	bloques := []ui.Bloque{{Obj: listaDeAncho(v, d, tema.Espacio(50), v.Traduce("editor.scope"), rotulos, y.cual, poner(&y.cual)), Margen: hueco}}
	if esBarras {
		canales := make([]string, len(cat.Canales))
		for i, x := range cat.Canales {
			canales[i] = v.Traduce(x.Rotulo)
		}
		tono := -1
		if y.medidas {
			tono = y.tono
		}
		bloques = append(bloques, ui.Bloque{Obj: lista(v, d, v.Traduce("editor.channel"), canales, y.canal, poner(&y.canal)), Margen: hueco},
			ui.Bloque{Obj: graficaDeCanales(v, y.hecho.cuenta, canal.Son, tono), Alto: func(float32) float32 { return altoHistograma }, Margen: hueco})
	} else {
		forma := formaDeVisor{cuadrado: y.visor() == visores.Vector}
		var dibujo *image.NRGBA
		if y.hecho.de.visor == y.visor() {
			dibujo = y.hecho.dibujo
		}
		bloques = append(bloques, ui.Bloque{Obj: container.New(forma, visorPintado(dibujo)...), Alto: forma.alto, Margen: hueco})
	}
	frase := ""
	if n := y.hecho.cuenta; n != nil {
		h := histograma(n)
		frase = v.Traduce("editor.histogramClipped", i18n.Vars{"low": h.Sombras, "high": h.Luces})
	}
	bloques = append(bloques, bloqueLargo(ui.NuevoParrafo(frase, tema.TextoXS, ui.Normal, "text-muted", v.Variante), hueco))
	if !esBarras {
		bloques = append(bloques, ui.Bloque{Margen: hueco, Obj: t.deslizador(v, d, "luz:ganancia", v.Traduce("editor.scopeGain"), escalaDe{
			limites: [2]float64{0, visores.MaxGanancia}, paso: 0.1, neutro: 1, valor: y.ganancia, texto: "× " + i18n.FormatNumber(l, math.Round(10*y.ganancia)/10),
		}, func(x float64) { t.ajustar(func() { y.ganancia = x }) })})
	}
	var opciones []fyne.CanvasObject
	opcion := func(clave string, a *bool) {
		opciones = append(opciones, opcionDelEditor(v.Traduce(clave), *a, d.apagado(), func() { t.ajustar(func() { *a = !*a }) }))
	}
	if t.a != nil && t.a.ed.capaElegida >= 0 {
		opcion("editor.scopeLayer", &y.capa)
	}
	if t.a != nil && t.a.ed.seleccionada() != nil {
		opcion("editor.scopeSelection", &y.seleccion)
	}
	opcion("editor.scopeDetail", &y.detalle)
	if esBarras {
		opcion("editor.stats", &y.medidas)
	}
	bloques = append(bloques, ui.Bloque{Obj: container.New(ui.Flujo{Hueco: tema.Espacio(1), Ancho: anchoPanel(v) - 2*RellenoPanel}, opciones...), Margen: hueco})
	if esBarras && y.medidas && y.hecho.cuenta != nil {
		medido := canal.Son[0]
		if len(canal.Son) > 1 { // de los tres a la vez, lo que se mide es la luz
			medido = visores.Luz
		}
		bloques = append(bloques, t.medidasDelCanal(v, d, y.hecho.cuenta, medido)...)
	}
	bloques[len(bloques)-1].Margen = 0
	return bloques
}

// medidasDelCanal es lo que mide uno, y lo que hay en un tono suyo.
func (t *taller) medidasDelCanal(v Vista, d Editor, n *visores.Cuenta, canal int) []ui.Bloque {
	y, m := &t.luz, n.Medir(canal)
	numero := func(x float64) string { return i18n.FormatNumber(v.T.Locale(), x) }
	unDecimal := func(x float64) string { return numero(math.Round(10*x) / 10) }
	hueco := tema.Espacio(2)
	return []ui.Bloque{
		{Margen: hueco, Obj: tablaDeCifras(v, [][2]string{
			{v.Traduce("editor.statMean"), unDecimal(m.Media)},
			{v.Traduce("editor.statDeviation"), unDecimal(m.Desviacion)},
			{v.Traduce("editor.statMedian"), numero(float64(m.Mediana))},
			{v.Traduce("editor.statRange"), numero(float64(m.Minimo)) + "–" + numero(float64(m.Maximo))},
			{v.Traduce("editor.statPixels"), numero(float64(n.Pixeles))},
		})},
		{Margen: hueco, Obj: t.deslizador(v, d, "luz:tono", v.Traduce("editor.statTone"), escalaDe{
			limites: [2]float64{0, 255}, paso: 1, neutro: 128, valor: float64(y.tono), texto: numero(float64(y.tono)),
		}, func(x float64) { t.ajustar(func() { y.tono = int(math.Round(x)) }) })},
		{Obj: tablaDeCifras(v, [][2]string{
			{v.Traduce("editor.statThatTone"), numero(float64(n.Canales[canal][y.tono]))},
			{v.Traduce("editor.statUpToTone"), unDecimal(n.Hasta(canal, y.tono)) + " %"},
		})},
	}
}

// tablaDeCifras son unas filas de lo que se mide y cuánto.
func tablaDeCifras(v Vista, filas [][2]string) fyne.CanvasObject {
	bloques := make([]ui.Bloque, len(filas))
	for i, f := range filas {
		cuanto := ParrafoEn(f[1], tema.TextoXS, ui.Normal, "text", v.Variante)
		bloques[i] = ui.Bloque{Margen: tema.Espacio(0.5), Obj: container.New(filaRotulada{},
			ui.NuevoParrafo(f[0], tema.TextoXS, ui.Normal, "text-muted", v.Variante), container.New(alMenosUnaLinea{tema.TextoXS}, cuanto))}
	}
	bloques[len(bloques)-1].Margen = 0
	return ui.PilaBloques(bloques...)
}

// alMenosUnaLinea deja un texto en su caja de línea.
type alMenosUnaLinea struct{ de tema.Escalon }

func (a alMenosUnaLinea) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(objs[0].MinSize().Width, a.de.Linea)
}

func (a alMenosUnaLinea) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if x, vale := objs[0].(*canvas.Text); vale {
		ui.ColocarTexto(x, a.de, 0, (t.Height-a.de.Linea)/2)
		x.Resize(fyne.NewSize(t.Width, x.MinSize().Height))
	}
}

// ---- Las gráficas ----

// tintaDeCanal es la del propio dato, y no de la suite: el rojo es la cantidad de rojo.
func tintaDeCanal(v Vista, canal int) color.NRGBA {
	return [...]color.NRGBA{{R: 255, A: 128}, {G: 128, A: 128}, {B: 255, A: 128}, tema.Color("text-muted", v.Variante)}[canal]
}

// graficaDeCanales son las 64 barras de cada uno; tono, el que se señala, o −1.
func graficaDeCanales(v Vista, n *visores.Cuenta, canales []int, tono int) fyne.CanvasObject {
	fondo := canvas.NewRectangle(tema.Color("bg-subtle", v.Variante))
	fondo.CornerRadius = tema.RadioSM
	if n == nil {
		return fondo
	}
	// Las puntas no cuentan para la escala: un cielo quemado dejaría lo demás en una raya.
	tope, barras := 1, make([][barrasHistograma]int, len(canales))
	for i, c := range canales {
		barras[i] = enBarras(&n.Canales[c])
		tope = max(tope, slices.Max(barras[i][1:barrasHistograma-1]))
	}
	return container.NewStack(fondo, canvas.NewRaster(func(w, alto int) image.Image {
		img := image.NewNRGBA(image.Rect(0, 0, w, alto))
		pintar := func(r image.Rectangle, c color.NRGBA) {
			draw.Draw(img, r, image.NewUniform(c), image.Point{}, draw.Over)
		}
		for i, c := range canales {
			for x, hay := range &barras[i] {
				pintar(image.Rect(x*w/barrasHistograma, alto-min(tope, hay)*alto/tope, (x+1)*w/barrasHistograma, alto), tintaDeCanal(v, c))
			}
		}
		if tono >= 0 {
			grosor := max(1, int(math.Round(float64(w)/float64(max(1, fondo.Size().Width)))))
			en := int((float64(tono) + 0.5) / 256 * float64(w))
			pintar(image.Rect(en-grosor/2, 0, en-grosor/2+grosor, alto), tema.Color("primary", v.Variante))
		}
		return img
	}))
}

// formaDeVisor es el doble de ancho que de alto, por todo el panel, o cuadrado y en medio.
type formaDeVisor struct{ cuadrado bool }

func (f formaDeVisor) alto(ancho float32) float32 {
	if f.cuadrado {
		return ancho * 3 / 5
	}
	return ancho / 2
}

func (formaDeVisor) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (f formaDeVisor) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Resize(t)
	ancho := t.Width
	if f.cuadrado {
		ancho = t.Height
	}
	for _, o := range objs[1:] {
		o.Move(fyne.NewPos((t.Width-ancho)/2, 0))
		o.Resize(fyne.NewSize(ancho, t.Height))
	}
}

// visorPintado es su dibujo sobre el fondo de todos, que se ve también mientras viene.
func visorPintado(dibujo *image.NRGBA) []fyne.CanvasObject {
	fondo := canvas.NewRectangle(visores.Fondo)
	fondo.CornerRadius = tema.RadioSM
	if dibujo == nil {
		return []fyne.CanvasObject{fondo}
	}
	m := canvas.NewImageFromImage(dibujo)
	m.ScaleMode, m.FillMode, m.CornerRadius = canvas.ImageScaleSmooth, canvas.ImageFillStretch, tema.RadioSM
	return []fyne.CanvasObject{fondo, m}
}
