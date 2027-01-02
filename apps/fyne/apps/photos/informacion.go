// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image/color"
	"math"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/visores"
)

// # La tarjeta de información de la mesa
//
// Qué color hay bajo el puntero y en las muestras puestas en la foto, por dónde va, cuánto se ha andado
// desde donde se pulsó, y qué es lo que se edita (`Informacion.tsx`). Los colores son los de lo que se ve,
// ya pintado.

// ---- El puntero en el lienzo ----

// rastro es dónde está el puntero y, si se arrastra, desde dónde. Con el dedo se queda en el último sitio.
type rastro struct {
	en, desde   fyne.Position
	hay         bool
	arrastrando bool
}

// seguir es que va por ahí; pulsado, que se está arrastrando.
func (l *LienzoEditor) seguir(p fyne.Position, pulsado bool) {
	r := &l.rastro
	if pulsado && !r.arrastrando {
		r.arrastrando = true
		r.desde = p
		if l.apoyado {
			r.desde = l.apoyo
		}
	}
	r.en, r.hay = p, true
	l.avisarDelRastro()
}

// dejarDeSeguir es que se ha soltado, o que se ha ido de encima. Llevando algo por encima de una tarjeta,
// se sigue llevando.
func (l *LienzoEditor) dejarDeSeguir() {
	if l.apoyado || l.lapiz != nil {
		return
	}
	l.rastro.arrastrando = false
	l.rastro.hay = l.rastro.hay && (l.encima || ui.EsTactil())
	l.avisarDelRastro()
}

func (l *LienzoEditor) avisarDelRastro() {
	if l.alRastro != nil {
		l.alRastro()
	}
}

// colorEn es el de la foto ya pintada en ese punto del marco; falso, donde no hay foto.
func (l *LienzoEditor) colorEn(p punto) (c color.NRGBA, hay bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.fuente == nil || l.hueco.ancho <= 0 || p[0] < 0 || p[1] < 0 { // más allá de los otros lados no hay píxeles
		return c, false
	}
	limpia, m := l.cerca.limpia, l.cerca.pintada
	if !l.cerca.vale(l) {
		l.revelarla()
		limpia, m = l.cache, l.pintada
	}
	if l.cortina && !l.Recortando && p[0] < l.division {
		m = limpia
	}
	c = m.NRGBAAt(m.Rect.Min.X+int(p[0]*float64(m.Rect.Dx())), m.Rect.Min.Y+int(p[1]*float64(m.Rect.Dy())))
	return c, c.A > 0
}

// ---- La tarjeta ----

type tarjetaDeInformacion struct {
	t    *taller
	v    Vista
	caja fyne.CanvasObject

	puntero  colorDicho
	muestras []colorDicho
	andado   [2]*ui.Parrafo // de lado y a lo alto, y en línea recta

	cuerpo   *fyne.Container
	cabecera float32
	todo     fyne.Size // la mesa
	alto     float32   // el de lo de dentro, colocado
}

// colorDicho es uno, con su muestra, sus cifras y dónde está.
type colorDicho struct {
	modelo       int
	tinta        *canvas.Rectangle
	cifras, sito *ui.Parrafo
}

const ninguno = "—"

func (t *taller) alternarInformacion() {
	mesa := t.laMesa()
	t.conPrefs(func(p *vistaDeAyudas) { p.tarjetasDeAbajo = p.conInformacion(mesa) })
}

func anchoDeInformacion() float32 {
	if ui.EsTactil() {
		return tema.Espacio(66)
	}
	return tema.Espacio(60)
}

func (t *taller) nuevaTarjetaDeInformacion(v Vista, d Editor) *tarjetaDeInformacion {
	x := &tarjetaDeInformacion{t: t, v: v}
	hueco := tema.Espacio(2)
	fila, puntero := x.dicho(d, v.Traduce("editor.samplePointer"), t.ayuda.Modelo, func(m int) { t.conPrefs(func(p *vistaDeAyudas) { p.Modelo = m }) }, nil)
	x.puntero = puntero
	bloques := []ui.Bloque{{Obj: fila, Margen: hueco}}
	for i := range x.andado {
		p := ui.NuevoParrafo("", tema.TextoXS, ui.Normal, "text-muted", v.Variante)
		x.andado[i] = p
		bloques = append(bloques, ui.Bloque{Obj: p, Alto: func(ancho float32) float32 {
			if p.Texto == "" {
				return 0
			}
			return ui.AltoParrafo(p, ancho) + hueco*float32(i)
		}})
	}
	for i, m := range t.lasMuestras() {
		fila, suya := x.dicho(d, t.nombreDeMuestra(i), m.modelo, func(m int) { t.conMuestra(i, "", map[string]float64{"modelo": float64(m)}) }, func() { t.quitarMuestra(i) })
		x.muestras = append(x.muestras, suya)
		bloques = append(bloques, ui.Bloque{Obj: fila, Margen: hueco})
	}
	filete := canvas.NewRectangle(tema.Color("border-subtle", v.Variante))
	bloques = append(bloques, ui.Bloque{Obj: filete, Alto: func(float32) float32 { return tema.Borde }, Margen: hueco}, ui.Bloque{Obj: x.deLaFoto()})
	x.cuerpo = container.New(ui.Margen{Izq: hueco, Der: hueco, Arr: hueco, Abj: hueco}, ui.PilaBloques(bloques...))
	otra := botonChico(iconos.Mas, v.Traduce("editor.addSample"), func() {
		l := t.a.ed.lienzo
		t.ponerMuestra(l.mirada().deMesa(l.hueco, punto{}), t.ayuda.Modelo)
	})
	otra.TamIcono, otra.Inerte = tema.Espacio(3.5), d.apagado() || !t.cabenMuestras()
	x.caja, x.cabecera = tarjeta(v, v.Traduce("viewer.info"), nuevoDeTarjeta(nil, desktop.DefaultCursor), t.alternarInformacion,
		container.NewVScroll(ui.AlAnchoFluido(x.dentro(), x.cuerpo)), otra)
	x.leer()
	x.alto = ui.AltoA(x.cuerpo, x.dentro())
	return x
}

func (*tarjetaDeInformacion) dentro() float32 { return anchoDeInformacion() - 2*tema.Borde }

func (x *tarjetaDeInformacion) sitio(todo fyne.Size) (fyne.Position, fyne.Size) {
	x.todo = todo
	y, alto := sobreLaBarra(todo, x.cabecera+x.alto)
	return fyne.NewPos(tema.Espacio(3), y), fyne.NewSize(anchoDeInformacion(), alto)
}

// dicho es la fila de un color: su nombre, cómo se dice y de dónde es.
func (x *tarjetaDeInformacion) dicho(d Editor, nombre string, modelo int, alDecir func(int), alQuitar func()) (fyne.CanvasObject, colorDicho) {
	v, modelos := x.v, catalogo().Visores.Modelos
	c := colorDicho{
		modelo: modelo, tinta: canvas.NewRectangle(color.Transparent),
		cifras: ui.NuevoParrafo("", tema.TextoXS, ui.Normal, "text", v.Variante), sito: ui.NuevoParrafo("", tema.TextoXS, ui.Normal, "text-muted", v.Variante),
	}
	c.tinta.StrokeColor, c.tinta.StrokeWidth, c.tinta.CornerRadius = tema.Color("border", v.Variante), tema.Borde, tema.RadioSM
	c.tinta.SetMinSize(fyne.NewSquareSize(tema.Espacio(4)))
	nombres := make([]string, len(modelos))
	for i, m := range modelos {
		if nombres[i] = m; strings.HasPrefix(m, "editor.") {
			nombres[i] = v.Traduce(m)
		}
	}
	como := ui.NuevoSelector(nombres, alDecir).Con(ui.CampoSM)
	como.Elegida, como.Ancho, como.Rotulo = modelo, tema.Espacio(24), v.Traduce("editor.sampleFormat", i18n.Vars{"name": nombre})
	como.Inerte(d.apagado())
	mandos := []fyne.CanvasObject{como}
	if alQuitar != nil {
		fuera := botonChico(iconos.Cerrar, v.Traduce("editor.removeNamed", i18n.Vars{"name": nombre}), alQuitar)
		fuera.TamIcono, fuera.Inerte = tema.Espacio(3.5), d.apagado()
		mandos = append(mandos, fuera)
	}
	cabeza := container.New(textoYBotones{}, append([]fyne.CanvasObject{textoTruncable(v, nombre, tema.TextoXS, ui.Medio, "text")}, mandos...)...)
	return ui.PilaBloques(
		ui.Bloque{Obj: container.NewBorder(nil, nil, container.New(ui.Margen{Der: tema.Espacio(1.5)}, enMedio(c.tinta)), nil, cabeza), Margen: tema.Espacio(0.5)},
		bloqueLargo(c.cifras, tema.Espacio(0.5)), bloqueLargo(c.sito, 0)), c
}

// deLaFoto es qué es lo que se edita.
func (x *tarjetaDeInformacion) deLaFoto() fyne.CanvasObject {
	v, l, e := x.v, x.v.T.Locale(), x.t.a.ed
	hoja, unDecimal := e.mide(), func(n float64) string { return i18n.FormatNumber(l, math.Round(n*10)/10) }
	lados := i18n.FormatNumber(l, float64(hoja.X)) + " × " + i18n.FormatNumber(l, float64(hoja.Y)) + " px · "
	return ui.PilaBloques(
		ui.Bloque{Margen: tema.Espacio(0.5), Obj: tablaDeCifras(v, [][2]string{
			{v.Traduce("editor.infoPhoto"), lados + v.Traduce("viewer.infoMegapixels", i18n.Vars{"count": unDecimal(float64(hoja.X) * float64(hoja.Y) / 1e6)})},
			{v.Traduce("editor.resolution"), unDecimal(e.ppp())},
			{v.Traduce("editor.infoEdit"), i18n.FormatBytes(l, float64(len(e.receta.Canonica())))},
		})},
		bloqueLargo(ui.NuevoParrafo(v.Traduce("editor.infoFormat"), tema.TextoXS, ui.Normal, "text-muted", v.Variante), 0))
}

// enPalabras es «R 12 · G 200 · B 31», para leerlo.
func enPalabras(l i18n.Locale, valores []visores.Valor) string {
	dichos := make([]string, len(valores))
	for i, x := range valores {
		if dichos[i] = x.Letra; strings.HasPrefix(x.Letra, "#") {
			continue
		}
		dichos[i] += " " + i18n.FormatNumber(l, math.Round(x.Cuanto)+0)
		if x.Unidad == "%" {
			dichos[i] += " "
		}
		dichos[i] += x.Unidad
	}
	return strings.Join(dichos, " · ")
}

// poner dice el color de ese punto del marco, y dónde está; nil, ninguno.
func (x *tarjetaDeInformacion) poner(c *colorDicho, en *punto) {
	tinta, hay, dice, donde := color.NRGBA{}, false, ninguno, ninguno
	if en != nil {
		tinta, hay = x.t.a.ed.lienzo.colorEn(*en)
		m, cero, l := x.t.enQue(), x.t.elCeroDe(), x.v.T.Locale()
		donde = "X " + m.largo(l, (en[0]-cero[0])*float64(m.hoja.X), 0) + " · Y " + m.largo(l, (en[1]-cero[1])*float64(m.hoja.Y), 1)
	}
	if hay {
		tinta.A = 255
		dice = enPalabras(x.v.T.Locale(), visores.Valores(c.modelo, tinta))
	}
	if c.tinta.FillColor != tinta {
		c.tinta.FillColor = tinta
		c.tinta.Refresh()
	}
	decirEn(c.cifras, dice)
	decirEn(c.sito, donde)
}

func decirEn(p *ui.Parrafo, dice string) {
	if p.Texto != dice {
		p.Texto = dice
		p.Refresh()
	}
}

// leer pone los colores y los sitios de ahora.
func (x *tarjetaDeInformacion) leer() {
	l := x.t.a.ed.lienzo
	var en *punto
	var andado [2]string
	if r := l.rastro; r.hay {
		p := l.enMarco(r.en)
		if en = &p; r.arrastrando {
			m, loc := x.t.enQue(), x.v.T.Locale()
			de, a := m.enPx(l.enMarco(r.desde)), m.enPx(p)
			t := ayudas.Entre(de, a)
			andado = [2]string{
				"↔ " + m.largo(loc, math.Abs(a[0]-de[0]), 0) + " · ↕ " + m.largo(loc, math.Abs(a[1]-de[1]), 1),
				"⤢ " + m.largo(loc, t.Largo, enDiagonal) + " · " + decirGrados(loc, t.Grados),
			}
		}
	}
	x.poner(&x.puntero, en)
	for i, dice := range andado {
		decirEn(x.andado[i], dice)
	}
	for i, m := range x.t.lasMuestras() {
		if i < len(x.muestras) {
			x.poner(&x.muestras[i], &m.en)
		}
	}
}

// alDia lo vuelve a leer, y la coloca si ya no mide lo mismo.
func (x *tarjetaDeInformacion) alDia() {
	x.leer()
	if alto := ui.AltoA(x.cuerpo, x.dentro()); alto != x.alto {
		x.alto = alto
		en, mide := x.sitio(x.todo)
		x.caja.Move(en)
		x.caja.Resize(mide)
		x.caja.Refresh()
	}
}

// informar la pone al día, si está abierta.
func (t *taller) informar() {
	if t.mirando.info != nil && t.a.ed != nil {
		t.mirando.info.alDia()
	}
}

// informarLuego es lo mismo cuando acabe lo que se está haciendo: leer un color es pintar la foto, y así
// se pinta una vez por muchos cambios que lleguen juntos.
func (t *taller) informarLuego() {
	y := &t.mirando
	if y.info == nil || y.leyendo {
		return
	}
	y.leyendo = true
	t.luego(func() {
		y.leyendo = false
		t.informar()
	})
}
