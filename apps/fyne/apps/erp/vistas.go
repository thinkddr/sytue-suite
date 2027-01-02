// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// # Las otras dos formas de la lista: tarjetas y, en móvil, filas de resumen
//
// Medido en el arnés del frontal (2026-09-23):
//
//	grupo de vista  135,8 × 29,5: borde, `p-0.5` y dos botones de 24 (`min-h-[24px]`)
//	tarjeta         277,67 × 175,75 a tres columnas (`p-4 rounded-lg border`)
//	fila de móvil   348 × 70 (dos líneas de campos) o 56 (una), `px-2 py-3`

// Medidas del grupo de vista (`role="group" aria-label={list.viewOptions}`).
const (
	// GrupoVistaP es el `p-0.5` del grupo.
	GrupoVistaP float32 = 0.5 * 0.25 * tema.Rem
	// OpcionVistaPX es el `px-2.5` de cada botón y HuecoOpcionVista su `gap-1`.
	OpcionVistaPX    float32 = 2.5 * 0.25 * tema.Rem
	HuecoOpcionVista float32 = 1 * 0.25 * tema.Rem
	// IconoOpcionVista es el `size={13}` de su icono.
	IconoOpcionVista float32 = 13
	// RadioOpcionVista es el `rounded` (0,25 rem).
	RadioOpcionVista float32 = 0.25 * tema.Rem
)

// AltoGrupoVista es el grupo entero: dos bordes, dos `p-0.5` y el botón de 24. Medido:
// 29,5.
var AltoGrupoVista = ui.LadoIconoSM + 2*GrupoVistaP + 2*tema.Borde

// OpcionDeVista es una de las formas de la lista: su rótulo, ya traducido, y su icono.
type OpcionDeVista struct {
	Rotulo string
	Icono  iconos.Icono
}

// GrupoVista es el selector de la forma de la lista: Tabla, Tarjetas y, en los modelos que
// los tienen, Tablero y Calendario. Botones con `aria-pressed` dentro de una caja
// perfilada: el elegido lleva `bg-selected` y peso 600, los otros van apagados. Con el
// teclado, las flechas pasan de uno a otro.
type GrupoVista struct {
	ui.Pulsable
	Opciones []OpcionDeVista
	Elegida  int
	// SoloIconos esconde los rótulos (`max-lg:sr-only` con más de dos formas): los dice el
	// nombre accesible.
	SoloIconos bool
	AlElegir   func(int)
}

// NuevoGrupoVista crea el grupo. `nombre` es su `aria-label`.
func NuevoGrupoVista(nombre string, opciones []OpcionDeVista, elegida int, soloIconos bool, alElegir func(int)) *GrupoVista {
	g := &GrupoVista{Opciones: opciones, Elegida: elegida, SoloIconos: soloIconos, AlElegir: alElegir}
	g.Nombre = nombre
	if elegida >= 0 && elegida < len(opciones) {
		g.Nombre += ": " + opciones[elegida].Rotulo
	}
	g.ExtendBaseWidget(g)
	return g
}

func pesoOpcion(activa bool) ui.Peso {
	if activa {
		return ui.SemiNegrita
	}
	return ui.Medio
}

// anchoOpcion es un botón: `px-2.5`, icono de 13 y, si se escribe, `gap-1` y su rótulo.
func (g *GrupoVista) anchoOpcion(i int) float32 {
	ancho := 2*OpcionVistaPX + IconoOpcionVista
	if !g.SoloIconos {
		ancho += HuecoOpcionVista + ui.Medir(g.Opciones[i].Rotulo, tema.TextoXS, pesoOpcion(i == g.Elegida)).Width
	}
	return max(ancho, ui.SueloTactil(0))
}

// altoOpcion es el botón: 24, o los 44 del dedo.
func altoOpcion() float32 { return ui.SueloTactil(ui.LadoIconoSM) }

// MinSize es el grupo con sus botones. Medido: 59,03 + 71,27 dentro de 135,8.
func (g *GrupoVista) MinSize() fyne.Size {
	g.ExtendBaseWidget(g)
	ancho := 2*GrupoVistaP + 2*tema.Borde
	for i := range g.Opciones {
		ancho += g.anchoOpcion(i)
	}
	return fyne.NewSize(ancho, altoOpcion()+2*GrupoVistaP+2*tema.Borde)
}

func (g *GrupoVista) elegir(i int) {
	if g.AlElegir != nil && i >= 0 && i < len(g.Opciones) && i != g.Elegida {
		g.AlElegir(i)
	}
}

// Tapped elige el botón que cae bajo el puntero.
func (g *GrupoVista) Tapped(e *fyne.PointEvent) {
	x := tema.Borde + GrupoVistaP
	for i := range g.Opciones {
		if x += g.anchoOpcion(i); e.Position.X < x || i == len(g.Opciones)-1 {
			g.elegir(i)
			return
		}
	}
}

// TypedKey pasa a la forma de al lado con las flechas.
func (g *GrupoVista) TypedKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeyLeft:
		g.elegir(g.Elegida - 1)
	case fyne.KeyRight:
		g.elegir(g.Elegida + 1)
	default:
		g.Pulsable.TypedKey(e)
	}
}

// CreateRenderer construye la caja y los botones.
func (g *GrupoVista) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &grupoVistaRenderer{
		g:    g,
		aro:  ui.NuevoAro(tema.RadioMD, ui.SinHueco, v),
		caja: ui.NuevaCaja(tema.Color("surface-raised", v), tema.Color("border", v), tema.RadioMD),
	}
	r.objetos = append(r.aro.Objetos(), r.caja.Objetos()...)
	for i, o := range g.Opciones {
		activa := i == g.Elegida
		op := &opcionVista{
			sombra: ui.NuevaSombra(tema.SombraXS, RadioOpcionVista),
			fondo:  ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, RadioOpcionVista),
			icono:  iconos.Trazo(o.Icono, IconoOpcionVista, tintaOpcion(activa, v), v),
			texto:  ui.Texto(o.Rotulo, tema.TextoXS, pesoOpcion(activa), tema.Color(tintaOpcion(activa, v), v)),
			activa: activa,
		}
		if activa {
			r.objetos = append(r.objetos, op.sombra.Objeto())
		}
		r.objetos = append(r.objetos, op.fondo.Objetos()...)
		r.objetos = append(r.objetos, op.icono.Objeto())
		if !g.SoloIconos {
			r.objetos = append(r.objetos, op.texto)
		}
		r.ops = append(r.ops, op)
	}
	r.Refresh()
	return r
}

func tintaOpcion(activa bool, _ tema.Variante) string {
	if activa {
		return "text"
	}
	return "text-muted"
}

type opcionVista struct {
	sombra *ui.Sombra
	fondo  *ui.Caja
	icono  *iconos.Dibujo
	texto  *canvas.Text
	activa bool
}

type grupoVistaRenderer struct {
	g       *GrupoVista
	aro     *ui.Aro
	caja    *ui.Caja
	ops     []*opcionVista
	objetos []fyne.CanvasObject
}

func (r *grupoVistaRenderer) MinSize() fyne.Size           { return r.g.MinSize() }
func (r *grupoVistaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *grupoVistaRenderer) Destroy()                     {}

func (r *grupoVistaRenderer) Layout(t fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	x, y, alto := tema.Borde+GrupoVistaP, tema.Borde+GrupoVistaP, altoOpcion()
	for i, op := range r.ops {
		ancho := r.g.anchoOpcion(i)
		tam := fyne.NewSize(ancho, alto)
		op.sombra.Ajustar(fyne.NewPos(x, y), tam, v)
		ui.MoverCaja(op.fondo, fyne.NewPos(x, y), tam)
		icono := x + OpcionVistaPX
		if r.g.SoloIconos {
			icono = x + (ancho-IconoOpcionVista)/2
		}
		op.icono.Colocar(icono, y+(alto-IconoOpcionVista)/2, IconoOpcionVista)
		ui.ColocarTexto(op.texto, tema.TextoXS, icono+IconoOpcionVista+HuecoOpcionVista, y+(alto-tema.TextoXS.Linea)/2)
		x += ancho
	}
}

func (r *grupoVistaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.aro.Ver(r.g.Enfocado())
	r.aro.Pintar(v)
	for _, op := range r.ops {
		fondo := color.NRGBA{}
		if op.activa {
			fondo = tema.Color("selected", v)
		}
		op.fondo.Pintar(fondo, color.NRGBA{})
	}
}

// --- Las filas de resumen del móvil -------------------------------------------

// Medidas de una fila de móvil: `px-2 py-3`, la primera línea de 17,5 (la insignia) y
// cada línea de campos de 14 con su `mt-1`.
const (
	FilaMovilPX   float32 = 2 * 0.25 * tema.Rem
	FilaMovilPY   float32 = 3 * 0.25 * tema.Rem
	FilaMovilMT   float32 = 1 * 0.25 * tema.Rem
	HuecoCamposMv float32 = 3 * 0.25 * tema.Rem // el `gap-x-3` entre campos
)

// par es «Cliente: Ferretería Lobo»: el rótulo apagado y el valor en `font-medium`.
type par struct{ rotulo, valor string }

// pares son los campos de la lista de una fila (ni `ref` ni `estado`), sin los vacíos.
func (l *Lista) pares(r Registro, tope int) []par { return l.paresCon(r, tope, l.Pagina.Etiquetas) }

func (l *Lista) paresCon(r Registro, tope int, etiquetas map[string]string) []par {
	var out []par
	for _, clave := range l.columnas() {
		if clave == "ref" || clave == "estado" {
			continue
		}
		for _, c := range l.Modelo.Campos {
			if c.Clave != clave {
				continue
			}
			if v := Celda(c, r.Data[clave], l.loc, etiquetas); v != SinValor {
				out = append(out, par{c.Etiqueta + ":", v})
			}
		}
		if tope > 0 && len(out) == tope {
			break
		}
	}
	return out
}

// filasMovil es la lista en `md:hidden`: una fila pulsable por registro con su nombre,
// su estado (y «Vencida · N d» si la factura está vencida) y sus campos, separadas por el
// filete de `divide-y`. Al seleccionar filas aparece a la izquierda la casilla de 44×44.
func (l *Lista) filasMovil(v tema.Variante, ancho float32) (fyne.CanvasObject, float32) {
	seleccionando := false
	for _, r := range l.registros() {
		if l.Marcadas[r.ID] {
			seleccionando = true
			break
		}
	}
	izq := FilaMovilPX
	if seleccionando {
		izq = ui.SueloTactilBarra + FilaMovilPX
	}
	lay := &columnaFilas{}
	var hijos []fyne.CanvasObject
	for i, r := range l.registros() {
		reg := r
		f := NuevaFilaERP(NombreDe(r), func() {
			if l.AlAbrir != nil {
				l.AlAbrir(reg)
			}
		})
		f.Marcada = l.Marcadas[reg.ID]
		if l.AlMarcar != nil {
			f.AlMarcar = func() { l.AlMarcar(reg.ID) }
		}
		fila := &filaMovil{fondo: f, izq: izq}
		objs := []fyne.CanvasObject{f}
		if seleccionando {
			fila.casilla = NuevaCasillaNativa(NombreDe(r), l.Marcadas[reg.ID], f.AlMarcar)
			objs = append(objs, fila.casilla)
		}
		fila.nombre = ui.Texto(NombreDe(r), tema.TextoSM, ui.SemiNegrita, tema.Color("text", v))
		fila.completo = NombreDe(r)
		objs = append(objs, fila.nombre)
		if r.Estado != "" {
			t := RotuloEstado(l.Modelo, r.Estado)
			fila.insignia = ui.NuevaInsignia(t, tonosEstado[Tono(r.Estado)])
			objs = append(objs, fila.insignia)
		}
		if dias := diasVencida(r, ahora()); dias > 0 && l.tr != nil {
			fila.vencida = ui.NuevaInsignia(l.tr.T("due.overdue", i18n.Vars{"n": dias}), ui.InsigniaPeligro)
			objs = append(objs, fila.vencida)
		}
		var ps []pieza
		disponible := max(ancho-izq-FilaMovilPX, 0)
		for _, p := range l.pares(r, 0) {
			ps = append(ps, parPieza(p, v, disponible))
		}
		for _, p := range ps {
			objs = append(objs, p.obj)
		}
		fila.campos = ps
		anchos, altos := medidasDe(ps)
		fila.pos, fila.tam = Envolver(anchos, altos, HuecoCamposMv, 0, disponible)
		alto := 2*FilaMovilPY + ui.MedidaInsignia("·").Height
		if len(ps) > 0 {
			alto += FilaMovilMT + fila.tam.Height
		}
		if seleccionando {
			alto = max(alto, ui.SueloTactilBarra)
		}
		c := container.New(fila, objs...)
		lay.filas = append(lay.filas, bloque{c, alto, 0})
		hijos = append(hijos, c)
		if i > 0 {
			d := canvas.NewRectangle(tema.Color("border-subtle", v))
			lay.filetes = append(lay.filetes, d)
			hijos = append(hijos, d)
		}
	}
	return container.New(lay, hijos...), lay.alto()
}

// parPieza arma «Rótulo: valor» como un contenedor de dos textos. Un valor que no cabe
// en `cabe` —una razón social de noventa letras— se recorta con «…»: la línea no parte,
// y sin recortar salía de la fila cortado a media letra (auditoría del 2026-12-20).
func parPieza(p par, v tema.Variante, cabe float32) pieza {
	rot := ui.Texto(p.rotulo+" ", tema.TextoXS, ui.Normal, tema.Color("text-subtle", v))
	val := ui.Texto(p.valor, tema.TextoXS, ui.Medio, tema.Color("text", v))
	ar := ui.Medir(p.rotulo+" ", tema.TextoXS, ui.Normal).Width
	av := ui.Medir(p.valor, tema.TextoXS, ui.Medio).Width
	if cabe > 0 && ar+av > cabe {
		av = ui.Truncar(val, p.valor, tema.TextoXS, ui.Medio, max(cabe-ar, 0))
	}
	c := container.New(&dosTextos{a: rot, b: val, xb: ar}, rot, val)
	return pieza{c, ar + av, tema.TextoXS.Linea, false}
}

// dosTextos pone dos textos de la misma línea uno detrás de otro.
type dosTextos struct {
	a, b *canvas.Text
	xb   float32
}

func (d *dosTextos) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, tema.TextoXS.Linea)
}

func (d *dosTextos) Layout(_ []fyne.CanvasObject, _ fyne.Size) {
	ui.ColocarTexto(d.a, tema.TextoXS, 0, 0)
	ui.ColocarTexto(d.b, tema.TextoXS, d.xb, 0)
}

// filaMovil coloca una fila de móvil.
type filaMovil struct {
	fondo    *FilaERP
	casilla  *CasillaNativa
	izq      float32
	nombre   *canvas.Text
	completo string
	insignia *ui.Insignia
	vencida  *ui.Insignia
	campos   []pieza
	pos      []fyne.Position
	tam      fyne.Size
}

func (f *filaMovil) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }

func (f *filaMovil) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	f.fondo.Move(fyne.NewPos(0, 0))
	f.fondo.Resize(t)
	if f.casilla != nil {
		f.casilla.Move(fyne.NewPos(0, 0))
		f.casilla.Resize(fyne.NewSize(ui.SueloTactilBarra, max(t.Height, ui.SueloTactilBarra)))
	}
	izq := f.izq
	if izq == 0 {
		izq = FilaMovilPX
	}
	linea := ui.MedidaInsignia("·").Height
	der := t.Width - FilaMovilPX
	if f.vencida != nil {
		m := ui.MedidaInsignia(f.vencida.Texto)
		f.vencida.Resize(m)
		f.vencida.Move(fyne.NewPos(der-m.Width, FilaMovilPY))
		if f.insignia != nil {
			der -= m.Width + HuecoUno
		} else {
			der -= m.Width + HuecoCabecera
		}
	}
	if f.insignia != nil {
		m := ui.MedidaInsignia(f.insignia.Texto)
		f.insignia.Resize(m)
		f.insignia.Move(fyne.NewPos(der-m.Width, FilaMovilPY))
		der -= m.Width + HuecoCabecera
	}
	ui.Truncar(f.nombre, f.completo, tema.TextoSM, ui.SemiNegrita, max(der-izq, 0))
	ui.ColocarTexto(f.nombre, tema.TextoSM, izq, FilaMovilPY+(linea-tema.TextoSM.Linea)/2)
	colocarPiezas(f.campos, f.pos, izq, FilaMovilPY+linea+FilaMovilMT)
}

// columnaFilas apila bloques de alto conocido con un filete de un píxel entre ellos.
type columnaFilas struct {
	filas   []bloque
	filetes []*canvas.Rectangle
}

func (c *columnaFilas) alto() float32 {
	var a float32
	for i, f := range c.filas {
		a += f.alto
		if i > 0 {
			a += tema.Borde
		}
	}
	return a
}

func (c *columnaFilas) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, c.alto()) }

func (c *columnaFilas) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	var y float32
	for i, f := range c.filas {
		if i > 0 {
			c.filetes[i-1].Move(fyne.NewPos(0, y))
			c.filetes[i-1].Resize(fyne.NewSize(t.Width, tema.Borde))
			y += tema.Borde
		}
		f.obj.Move(fyne.NewPos(0, y))
		f.obj.Resize(fyne.NewSize(t.Width, f.alto))
		y += f.alto
	}
}

// --- Las tarjetas -------------------------------------------------------------

// Medidas de una tarjeta de registro (`Card p-4`, ver el comentario del fichero).
const (
	TarjetaRegP       float32 = 4 * 0.25 * tema.Rem
	TarjetaRegMB      float32 = 2 * 0.25 * tema.Rem // el `mb-2` de la cabecera y del título
	TarjetaCamposMB   float32 = 4 * 0.25 * tema.Rem // el `mb-4` de los campos
	TarjetaCamposGap  float32 = 1 * 0.25 * tema.Rem // su `space-y-1`
	TarjetaPiePT      float32 = 3 * 0.25 * tema.Rem // el `pt-3` del pie, tras su filete
	HuecoTarjetaRefCs float32 = 2 * 0.25 * tema.Rem // el `gap-2` entre casilla y referencia
)

// altoTarjeta es lo que ocupa una tarjeta con `n` campos: `p-4`, la cabecera de 17,5
// con su `mb-2`, el título con el suyo, los campos con su `space-y-1` y `mb-4`, y el
// pie con su filete, su `pt-3` y el botón `xs`. Medido: 175,75 con tres, 158,25 con dos.
func altoTarjeta(n int) float32 {
	alto := 2*TarjetaRegP + 2*tema.Borde + ui.MedidaInsignia("·").Height + TarjetaRegMB +
		tema.TextoSM.Linea + TarjetaRegMB + TarjetaCamposMB + tema.Borde + TarjetaPiePT + ui.LadoIconoSM
	if n > 0 {
		alto += float32(n)*tema.TextoXS.Linea + float32(n-1)*TarjetaCamposGap
	}
	return alto
}

// CortesTarjetasReg es `grid gap-3 sm:grid-cols-2 lg:grid-cols-3`.
var CortesTarjetasReg = ui.Cortes{1, 1, 2, 2, 3, 3}

// tarjetas es la rejilla de la vista de tarjetas. Las filas de la rejilla miden lo que
// su tarjeta más alta (`align-items: stretch`).
func (l *Lista) tarjetas(v tema.Variante) (fyne.CanvasObject, float32) {
	cols := columnasTarjetas(l.Ventana)
	rs := l.registros()
	lay := &rejillaTarjetas{cols: cols}
	hijos := make([]fyne.CanvasObject, 0, len(rs))
	for i, r := range rs {
		t := l.tarjeta(v, r)
		hijos = append(hijos, t)
		lay.tarjetas = append(lay.tarjetas, t)
		lay.altos = append(lay.altos, altoTarjeta(len(l.pares(r, 3))))
		_ = i
	}
	return container.New(lay, hijos...), lay.alto()
}

// columnasTarjetas son las columnas que caben con esta ventana: los cortes `sm` y `lg`
// miden la VENTANA con el rem de 16 (640 y 1024).
func columnasTarjetas(ventana float32) int {
	switch {
	case ventana == 0 || ventana >= 1024:
		return 3
	case ventana >= ui.CorteSM:
		return 2
	}
	return 1
}

// rejillaTarjetas reparte las tarjetas en columnas iguales con `gap-3`.
type rejillaTarjetas struct {
	cols     int
	tarjetas []fyne.CanvasObject
	altos    []float32
}

func (g *rejillaTarjetas) filas() []float32 {
	var out []float32
	for i := 0; i < len(g.altos); i += g.cols {
		fila := float32(0)
		for j := i; j < min(i+g.cols, len(g.altos)); j++ {
			fila = max(fila, g.altos[j])
		}
		out = append(out, fila)
	}
	return out
}

func (g *rejillaTarjetas) alto() float32 {
	var a float32
	for i, f := range g.filas() {
		a += f
		if i > 0 {
			a += HuecoTarjetas
		}
	}
	return a
}

func (g *rejillaTarjetas) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, g.alto()) }

func (g *rejillaTarjetas) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	ancho := (t.Width - float32(g.cols-1)*HuecoTarjetas) / float32(g.cols)
	filas := g.filas()
	var y float32
	for i, tj := range g.tarjetas {
		f, c := i/g.cols, i%g.cols
		if c == 0 && f > 0 {
			y += filas[f-1] + HuecoTarjetas
		}
		tj.Move(fyne.NewPos(float32(c)*(ancho+HuecoTarjetas), y))
		tj.Resize(fyne.NewSize(ancho, filas[f]))
	}
}

// tarjeta es una tarjeta de registro: casilla y referencia con el estado, el nombre,
// hasta tres campos y, al pie, «Duplicar» y «Abrir». Se pulsa entera.
func (l *Lista) tarjeta(v tema.Variante, r Registro) fyne.CanvasObject {
	abrir := func() {
		if l.AlAbrir != nil {
			l.AlAbrir(r)
		}
	}
	fondo := NuevaTarjetaReg(NombreDe(r), abrir)
	// Elegida es `seleccionados.has(r.id)`. No hace falta seguirle el paso a mano: marcar
	// pasa por `AlMarcar`, que repinta la pantalla entera (`Pantalla.Repintar`), y la
	// tarjeta se vuelve a construir con la marca nueva, igual que su casilla.
	fondo.Elegida = l.Marcadas[r.ID]
	if l.AlMarcar != nil {
		fondo.AlMarcar = func() { l.AlMarcar(r.ID) }
	}
	tj := &tarjetaReg{fondo: fondo}
	objs := []fyne.CanvasObject{fondo}
	cs := NuevaCasillaNativa(NombreDe(r), l.Marcadas[r.ID], fondo.AlMarcar)
	tj.casilla = cs
	ref := r.Ref
	if ref == "" {
		ref = SinValor
	}
	tj.ref = textoCelda(ref, celdaERP{mono: true, escalon: tema.TextoXS, tinta: "text-muted"}, v)
	objs = append(objs, cs, tj.ref)
	if r.Estado != "" {
		tj.insignia = ui.NuevaInsignia(RotuloEstado(l.Modelo, r.Estado), tonosEstado[Tono(r.Estado)])
		objs = append(objs, tj.insignia)
	}
	tj.nombre = ui.Texto(NombreDe(r), tema.TextoSM, ui.SemiNegrita, tema.Color("text", v))
	tj.completo = NombreDe(r)
	objs = append(objs, tj.nombre)
	for _, p := range l.pares(r, 3) {
		rot := ui.Texto(p.rotulo, tema.TextoXS, ui.Normal, tema.Color("text-subtle", v))
		val := ui.Texto(p.valor, tema.TextoXS, ui.Normal, tema.Color("text", v))
		tj.campos = append(tj.campos, [2]*canvas.Text{rot, val})
		objs = append(objs, rot, val)
	}
	// El filete del pie (`border-border border-t`) se pinta sobre el fondo de la tarjeta,
	// que en la elegida es el `bg-selected`: compuesto sobre `surface`, ahí sería una raya
	// clara sobre el tinte.
	tj.filete = canvas.NewRectangle(sobre(tokens.Crudo("border", v), fondo.relleno(v)))
	objs = append(objs, tj.filete)
	if l.AlDuplicar != nil {
		tj.dup = ui.NuevoBoton(l.t("action.duplicate"), func() { l.AlDuplicar(r) }).Con(ui.Fantasma, ui.TallaXS)
		objs = append(objs, tj.dup)
	}
	tj.abrir = ui.NuevoBoton(l.t("action.open"), abrir).Con(ui.Secundario, ui.TallaXS)
	objs = append(objs, tj.abrir)
	return container.New(tj, objs...)
}

// tarjetaReg coloca una tarjeta de registro.
type tarjetaReg struct {
	fondo      *TarjetaReg
	casilla    *CasillaNativa
	ref        *canvas.Text
	insignia   *ui.Insignia
	nombre     *canvas.Text
	completo   string
	campos     [][2]*canvas.Text
	filete     *canvas.Rectangle
	dup, abrir *ui.Boton
}

func (t *tarjetaReg) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }

func (t *tarjetaReg) Layout(_ []fyne.CanvasObject, tam fyne.Size) {
	t.fondo.Move(fyne.NewPos(0, 0))
	t.fondo.Resize(tam)
	x0 := tema.Borde + TarjetaRegP
	util := tam.Width - 2*x0
	y := tema.Borde + TarjetaRegP
	cab := ui.MedidaInsignia("·").Height
	t.casilla.Resize(fyne.NewSize(LadoCasillaNativa, LadoCasillaNativa))
	t.casilla.Move(fyne.NewPos(x0, y+(cab-LadoCasillaNativa)/2))
	ui.ColocarTexto(t.ref, tema.TextoXS, x0+LadoCasillaNativa+HuecoTarjetaRefCs, y+(cab-tema.TextoXS.Linea)/2)
	if t.insignia != nil {
		m := ui.MedidaInsignia(t.insignia.Texto)
		t.insignia.Resize(m)
		t.insignia.Move(fyne.NewPos(x0+util-m.Width, y))
	}
	y += cab + TarjetaRegMB
	ui.Truncar(t.nombre, t.completo, tema.TextoSM, ui.SemiNegrita, util)
	ui.ColocarTexto(t.nombre, tema.TextoSM, x0, y)
	y += tema.TextoSM.Linea + TarjetaRegMB
	for i, c := range t.campos {
		if i > 0 {
			y += TarjetaCamposGap
		}
		ui.ColocarTexto(c[0], tema.TextoXS, x0, y)
		ancho := ui.Medir(c[1].Text, tema.TextoXS, ui.Normal).Width
		ui.ColocarTexto(c[1], tema.TextoXS, x0+util-ancho, y)
		y += tema.TextoXS.Linea
	}
	// El pie va ABAJO (`mt-auto`): en una fila de la rejilla todas miden lo que la más
	// alta, y los botones quedan alineados.
	pieY := tam.Height - tema.Borde - TarjetaRegP - ui.LadoIconoSM
	t.filete.Move(fyne.NewPos(x0, pieY-TarjetaPiePT-tema.Borde))
	t.filete.Resize(fyne.NewSize(util, tema.Borde))
	if t.dup != nil {
		m := t.dup.MinSize()
		t.dup.Resize(m)
		t.dup.Move(fyne.NewPos(x0, pieY))
	}
	m := t.abrir.MinSize()
	t.abrir.Resize(m)
	t.abrir.Move(fyne.NewPos(x0+util-m.Width, pieY))
}

// TarjetaReg es el fondo pulsable de una tarjeta: el Card de la casa (`rounded-lg
// border`, y de `.sytue-card` el `surface` con el `border-subtle`) con su `shadow-xs`; el
// borde a `border-strong` con el puntero encima y, elegida, `border-primary bg-selected`.
//
// Hasta que Card.tsx pasó sus colores a `.sytue-card` (`@layer components`), el
// `bg-selected` de la elegida no se pintaba: la hoja emitía `.bg-surface` después. Ahora
// las utilidades de quien llama ganan, y la elegida va teñida y con el borde primario.
// Las variantes `hover:` van detrás de las utilidades sin variante, así que con el puntero
// encima el borde es `border-strong` también en la elegida. Medido en Chromium: ver
// TestLaTarjetaDeRegistroPintaSuEstado.
type TarjetaReg struct {
	ui.Pulsable
	AlMarcar func()
	// Elegida es la tarjeta marcada para las acciones en lote.
	Elegida bool
}

// relleno es el fondo de la tarjeta: `surface` o, elegida, `bg-selected`. El elegido es
// translúcido y SUSTITUYE al `surface` del Card (es otro `background-color`, no una capa
// encima), así que se compone sobre lo que hay DETRÁS de la tarjeta: el `bg` de
// `.erp-main` (styles/app.css del ERP), porque ni la rejilla ni el `mx-auto max-w-5xl
// px-6 py-6` que la envuelve llevan fondo propio.
func (t *TarjetaReg) relleno(v tema.Variante) color.NRGBA {
	if t.Elegida {
		return sobre(tema.Color("selected", v), tema.Color("bg", v))
	}
	return tema.Color("surface", v)
}

func (t *TarjetaReg) TappedSecondary(*fyne.PointEvent) {
	if t.AlMarcar != nil {
		t.AlMarcar()
	}
}

// MantenerDisponible dice al filtro móvil si mantener pulsada la tarjeta selecciona el registro.
func (t *TarjetaReg) MantenerDisponible() bool { return t.AlMarcar != nil }

// NuevaTarjetaReg crea el fondo de una tarjeta de registro.
func NuevaTarjetaReg(nombre string, alPulsar func()) *TarjetaReg {
	t := &TarjetaReg{}
	t.Nombre, t.AlPulsar = nombre, alPulsar
	t.ExtendBaseWidget(t)
	return t
}

// MinSize: la tarjeta la mide su rejilla.
func (t *TarjetaReg) MinSize() fyne.Size {
	t.ExtendBaseWidget(t)
	return fyne.NewSize(0, 0)
}

// CreateRenderer construye la sombra, la caja y el aro.
func (t *TarjetaReg) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &tarjetaRegRenderer{
		t: t,
		// `shadow-[var(--shadow-xs)]` del Card, de hermana y la primera, como en
		// `ui.Tarjeta`: dentro de la caja la taparía el propio relleno.
		sombra: ui.NuevaSombra(tema.SombraXS, tema.RadioLG),
		aro:    ui.NuevoAro(tema.RadioLG, ui.SinHueco, v),
		caja:   ui.NuevaCaja(t.relleno(v), tema.Color("border-subtle", v), tema.RadioLG),
	}
	r.objetos = append([]fyne.CanvasObject{r.sombra.Objeto()}, r.aro.Objetos()...)
	r.objetos = append(r.objetos, r.caja.Objetos()...)
	r.Refresh()
	return r
}

type tarjetaRegRenderer struct {
	t       *TarjetaReg
	sombra  *ui.Sombra
	aro     *ui.Aro
	caja    *ui.Caja
	objetos []fyne.CanvasObject
}

func (r *tarjetaRegRenderer) MinSize() fyne.Size           { return r.t.MinSize() }
func (r *tarjetaRegRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *tarjetaRegRenderer) Destroy()                     {}

func (r *tarjetaRegRenderer) Layout(t fyne.Size) {
	r.sombra.Ajustar(fyne.NewPos(0, 0), t, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
}

// Refresh pinta el estado. Los bordes `border-subtle` y `border-strong` van como el token
// aplanado y la caja los vuelve a componer sobre el relleno que se le da (`ui.Caja`): el
// `border-strong` de la elegida bajo el puntero cae sobre el tinte, no sobre `surface`. El
// primario es opaco y se pinta tal cual.
func (r *tarjetaRegRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	borde := tema.Color("border-subtle", v)
	if r.t.Elegida {
		borde = tema.Color("primary", v)
	}
	if r.t.Encima() {
		borde = tema.Color("border-strong", v)
	}
	r.sombra.Ajustar(fyne.NewPos(0, 0), r.t.Size(), v)
	r.caja.Pintar(r.t.relleno(v), borde)
	r.aro.Ver(r.t.Enfocado())
	r.aro.Pintar(v)
}
