// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fmt"
	"image"
	"image/color"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/puntas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// # Hacerse un pincel a medida
//
// Cómo se posa, qué cambia a lo largo del trazo y con qué formas pinta (`EditorDePincel.tsx`). Lo que
// se cambia vale desde ya con la herramienta, se guarde o no. Qué mandos hay lo dice el catálogo, y lo
// que hace cada uno, el núcleo, en `puntas`.

// dePunta es el principio del nombre de sus mandos y de sus grupos, que se olvidan al cerrarlo.
const dePunta = "punta:"

const (
	// La muestra viva, en puntos: del ancho del diálogo, y baja.
	anchoDeTrazo = 320
	altoDeTrazo  = 52
	// ladoDeVista es a lo que se enseña una forma, en píxeles.
	ladoDeVista = 96
)

// Lo que lleva la muestra alrededor (`px-3 py-2`) y debajo (`pb-3`).
var (
	margenDeTrazo = ui.MargenXY(tema.Espacio(3), tema.Espacio(2))
	bajoElTrazo   = tema.Espacio(3)
)

// editorDePincel es el diálogo, mientras está abierto.
type editorDePincel struct {
	t      *taller
	d      *ui.Dialogo
	cuerpo *fyne.Container
	// cual es la punta que se toca —0, la principal— y pestana, cuáles de sus mandos.
	cual, pestana int
	// trazo es la muestra viva, y de, de qué pincel y con qué tinta es.
	trazo   *canvas.Image
	de      puntas.Pincel
	deTinta color.NRGBA
	// vistas son las formas ya dibujadas.
	vistas map[string]*image.NRGBA
	// pie es para qué clase de pincel es el que hay puesto.
	pie string
}

// editarPincel lo abre con el que está puesto.
func (t *taller) editarPincel() {
	a := t.a
	if t.editor() == nil || t.pintura.editando != nil {
		return
	}
	x := &editorDePincel{t: t, trazo: canvas.NewImageFromImage(nil), vistas: map[string]*image.NRGBA{}}
	x.trazo.FillMode, x.trazo.ScaleMode = canvas.ImageFillContain, canvas.ImageScaleSmooth
	x.cuerpo = container.New(x, canvas.NewRectangle(color.Transparent), canvas.NewRectangle(color.Transparent))
	x.d = ui.NuevoDialogo("", x.cuerpo).Con(ui.DialogoLG, nil)
	x.d.RotuloCerrar, x.d.AlCerrar = a.v.Traduce("ui.close"), x.cerrar
	x.d.Desplazador().OnScrolled = func(fyne.Position) { x.pegar() }
	t.pintura.editando = x
	x.pintar()
	if a.w != nil {
		x.d.Mostrar(a.w.Canvas())
	}
}

func (x *editorDePincel) cerrar() {
	if x == nil {
		return
	}
	t := x.t
	t.pintura.editando = nil
	maps.DeleteFunc(t.vivos, func(id string, _ fyne.CanvasObject) bool { return strings.HasPrefix(id, deCapa+dePunta) })
	maps.DeleteFunc(t.pliegue, func(id string, _ bool) bool { return strings.HasPrefix(id, dePunta) })
	x.d.Cerrar()
}

// ---- La muestra se queda arriba ----

// Lo que se ve de los mandos se desplaza por debajo de la muestra (`sticky top-0`): las dos piezas del
// cuerpo son lo demás y ella, que va encima.

func (x *editorDePincel) altos(objs []fyne.CanvasObject, ancho float32) (muestra, resto float32) {
	m := margenDeTrazo
	return (ancho-m.Izq-m.Der)*altoDeTrazo/anchoDeTrazo + m.Arr + m.Abj + bajoElTrazo, ui.AltoA(objs[0], ancho)
}

// AltoCon es el del cuerpo a ese ancho.
func (x *editorDePincel) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	muestra, resto := x.altos(objs, ancho)
	return muestra + resto
}

// MinSize cumple fyne.Layout.
func (x *editorDePincel) MinSize(objs []fyne.CanvasObject) fyne.Size {
	ancho := objs[0].MinSize().Width
	muestra, _ := x.altos(objs, ancho)
	return fyne.NewSize(ancho, objs[0].MinSize().Height+muestra)
}

// Layout pone debajo de la muestra lo demás.
func (x *editorDePincel) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	muestra, resto := x.altos(objs, t.Width)
	objs[0].Move(fyne.NewPos(0, muestra))
	objs[0].Resize(fyne.NewSize(t.Width, resto))
	objs[1].Resize(fyne.NewSize(t.Width, muestra))
	x.pegar()
}

// pegar lleva la muestra a lo más alto de lo que se ve.
func (x *editorDePincel) pegar() {
	objs := x.cuerpo.Objects
	baja := max(0, x.d.Desplazador().Offset.Y-tema.Espacio(3)) // el `py-3` del cuerpo
	objs[1].Move(fyne.NewPos(0, min(baja, max(0, x.cuerpo.Size().Height-objs[1].Size().Height))))
}

// ---- Lo que se cambia ----

// cambiar le hace algo al pincel que está puesto. Lo que hacía con la presión del lápiz ya va en su
// punta: aquí se le puede quitar.
func (x *editorDePincel) cambiar(como func(p *puntas.Pincel)) {
	t := x.t
	p := t.pincelDeAhora()
	como(&p)
	t.ponerPincel(t.pintura.cogidos[t.puesta].id, p, 0)
}

// conLaPunta le hace algo a su punta; `cual` es la que se toca.
func (x *editorDePincel) conLaPunta(como func(p model.Punta, cual int) model.Punta) {
	x.cambiar(func(p *puntas.Pincel) { p.Punta = como(p.Punta, x.cual) })
}

// ---- El diálogo ----

// pintar lo rehace con el pincel de ahora. Sin diálogo, nada.
func (x *editorDePincel) pintar() {
	if x == nil {
		return
	}
	t, v := x.t, x.t.a.v
	p := t.pincelDeAhora()
	x.cual = min(x.cual, len(p.Punta.Otras))
	puesto, suya := t.enLaBiblioteca(t.clasesDePinceles(v))
	x.d.Titulo = v.Traduce("editor.brushEdit")
	if puesto != nil {
		x.d.Titulo += ": " + puesto.Nombre
	}
	x.ponerPie(v, puesto, suya)
	x.pedirTrazo(v, p)

	pestanas := vivo(t, deCapa+dePunta+"pestanas", func() *ui.Pestanas {
		y := ui.NuevasPestanas([]string{v.Traduce("editor.tipGeneral"), v.Traduce("editor.tipDynamics"), v.Traduce("editor.texture")}, nil)
		y.Fondo = "surface"
		y.AlCambiar = func(i int) {
			x.pestana = i
			x.pintar()
		}
		return y
	})
	var mandos fyne.CanvasObject
	switch x.pestana {
	case 0:
		mandos = x.general(v, p)
	case 1:
		mandos = x.dinamica(v, p)
	default:
		mandos = x.formas(v, p)
	}
	x.cuerpo.Objects = []fyne.CanvasObject{
		ui.PilaBloques(ui.Bloque{Obj: x.cualPunta(v, p), Margen: tema.Espacio(3)}, ui.Bloque{Obj: pestanas, Margen: tema.Espacio(3)}, ui.Bloque{Obj: mandos}),
		container.NewStack(canvas.NewRectangle(tema.Color("panel-surface", v.Variante)),
			container.New(ui.Margen{Abj: bajoElTrazo}, recuadro(v, "bg-subtle", "", tema.RadioMD, margenDeTrazo, x.trazo))),
	}
	x.cuerpo.Refresh()
	x.d.Desplazador().Refresh()
	x.d.Refresh()
}

// pedirTrazo pinta aparte la muestra; mientras, sigue la de antes.
func (x *editorDePincel) pedirTrazo(v Vista, p puntas.Pincel) {
	tinta := tema.Color("text", v.Variante)
	if tinta == x.deTinta && reflect.DeepEqual(p, x.de) {
		return
	}
	x.de, x.deTinta = p, tinta
	x.t.loUltimo(func() func() {
		img := render.Muestra(p.Punta, min(p.Radio, radioDeMuestra), p.Dureza, aCanales(tinta), 2*anchoDeTrazo, 2*altoDeTrazo)
		return func() {
			x.trazo.Image = img
			x.trazo.Refresh()
		}
	})
}

// ponerPie son restablecer, guardar como nuevo y, si es propio, guardar.
func (x *editorDePincel) ponerPie(v Vista, puesto *puntas.Propio, suya *claseALaVista) {
	propio := puesto != nil && suya.propia
	cual := fmt.Sprint(puesto != nil, propio)
	if cual == x.pie {
		return
	}
	x.pie = cual
	var botones []fyne.CanvasObject
	if puesto != nil {
		botones = append(botones, ui.NuevoBoton(v.Traduce("editor.brushRestore"), x.restablecer).Con(ui.Fantasma, ui.TallaMD))
	}
	como := ui.Primario
	if propio {
		como = ui.Secundario
	}
	botones = append(botones, ui.NuevoBoton(v.Traduce("editor.brushSaveAs"), x.guardarComo).Con(como, ui.TallaMD))
	if propio {
		botones = append(botones, ui.NuevoBoton(v.Traduce("editor.save"), x.guardar).Con(ui.Primario, ui.TallaMD))
	}
	x.d.CambiarPie(container.New(ui.PieAcciones{}, botones...))
}

func (x *editorDePincel) puesto() (*puntas.Propio, *claseALaVista) {
	return x.t.enLaBiblioteca(x.t.clasesDePinceles(x.t.a.v))
}

// restablecer lo deja como está en la biblioteca.
func (x *editorDePincel) restablecer() {
	if p, _ := x.puesto(); p != nil {
		x.t.ponerPincel(p.ID, p.Pincel, 0)
	}
}

func (x *editorDePincel) guardar() {
	t, a := x.t, x.t.a
	id, ahora := t.pintura.cogidos[t.puesta].id, t.pincelDeAhora()
	t.cambiarPinceles(func(b puntas.Biblioteca) puntas.Biblioteca {
		return b.Cambiado(id, func(p *puntas.Pincel) {
			nombre := p.Nombre
			*p = ahora
			p.Nombre = nombre
		})
	}, func(puntas.Biblioteca) {
		t.olvidarMuestra(id)
		a.avisar(ui.AvisoExito, a.v.Traduce("editor.brushSaved"), "")
	})
}

func (x *editorDePincel) guardarComo() {
	nombre, tras := "", ""
	if p, suya := x.puesto(); p != nil {
		if nombre = p.Nombre; suya.propia {
			tras = p.ID
		}
	}
	x.t.pedirNombreDe("editor.brushSaveAs", "editor.brushName", nombre, func(nombre string) {
		p := x.t.pincelDeAhora()
		p.Nombre = nombre
		x.t.guardarPincel(p, tras, nil)
	})
}

// ---- Los mandos ----

// deDosEnDos son unos mandos en dos columnas donde caben. Cada uno, arriba de su fila.
func deDosEnDos(mandos ...fyne.CanvasObject) fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, len(mandos))
	for i, m := range mandos {
		objs[i] = ui.PilaBloques(ui.Bloque{Obj: m})
	}
	return container.New(ui.Rejilla{Min: tema.Espacio(65), Hueco: tema.Espacio(4)}, objs...)
}

func enColumna(objs ...fyne.CanvasObject) fyne.CanvasObject {
	bloques := make([]ui.Bloque, len(objs))
	for i, o := range objs {
		if bloques[i] = (ui.Bloque{Obj: o, Margen: tema.Espacio(3)}); i == len(objs)-1 {
			bloques[i].Margen = 0
		}
	}
	return ui.PilaBloques(bloques...)
}

// cualPunta es cuál se toca, meterle otra dentro y quitar esa.
func (x *editorDePincel) cualPunta(v Vista, p puntas.Pincel) fyne.CanvasObject {
	nombres := make([]string, 1, 1+len(p.Punta.Otras))
	nombres[0] = v.Traduce("editor.tipMain")
	for i := range p.Punta.Otras {
		nombres = append(nombres, v.Traduce("editor.tipInner", i18n.Vars{"n": i + 1}))
	}
	otra := botonChico(iconos.Mas, v.Traduce("editor.tipAdd"), func() {
		x.cual = len(p.Punta.Otras) + 1
		x.conLaPunta(func(q model.Punta, _ int) model.Punta { return puntas.ConOtra(q) })
	})
	otra.Inerte = len(p.Punta.Otras) >= model.MaxOtras
	quitar := botonChico(iconos.Papelera, v.Traduce("editor.tipRemove"), func() {
		cual := x.cual
		x.cual--
		x.conLaPunta(func(q model.Punta, _ int) model.Punta { return puntas.SinOtra(q, cual) })
	})
	quitar.Inerte = x.cual == 0
	return container.NewBorder(nil, nil, nil, enMedio(otra, quitar), lista(v, Editor{}, v.Traduce("editor.tipPart"), nombres, x.cual, func(i int) {
		x.cual = i
		x.pintar()
	}))
}

// deLaPunta son los mandos de una lista del catálogo, de la punta que se toca.
func (x *editorDePincel) deLaPunta(v Vista, p puntas.Pincel, cuales []mandoDeCapa) []fyne.CanvasObject {
	suya := puntas.LaPunta(p.Punta, x.cual)
	siFalta := map[string]float64{}
	for _, m := range cuales {
		siFalta[m.P] = (&model.Punta{}).Param(m.P)
	}
	siFalta["dureza"] = p.Dureza // una de dentro coge la del pincel
	if len(suya.Mojado) > 0 {    // basta con la curva
		siFalta["mojado"] = 1
	}
	return x.t.mandos(v, Editor{}, cuales, mandosDeAlgo{
		id: fmt.Sprint(dePunta, x.cual, ":"), params: suya.Params, siFalta: siFalta,
		al: func(params map[string]float64, _ string) {
			x.conLaPunta(func(q model.Punta, cual int) model.Punta { return puntas.ConParams(q, cual, params) })
		},
	})
}

// general es cómo se posa.
func (x *editorDePincel) general(v Vista, p puntas.Pincel) fyne.CanvasObject {
	t, de, suya := x.t, catalogo().Pintar.Punta, puntas.LaPunta(p.Punta, x.cual)
	var mandos []fyne.CanvasObject
	if x.cual == 0 {
		mandos = append(mandos,
			t.deslizador(v, Editor{}, deCapa+dePunta+"radio", v.Traduce("editor.size"),
				escalaDe{limites: [2]float64{0.04, 0.45}, paso: 0.005, neutro: math.Sqrt(0.03), valor: math.Sqrt(p.Radio), texto: escribir(v.T.Locale(), p.Radio, "porciento")},
				func(y float64) { x.cambiar(func(q *puntas.Pincel) { q.Radio = redondeado(y * y) }) }),
			t.deslizador(v, Editor{}, deCapa+dePunta+"dureza", v.Traduce("editor.hardness"),
				escalaDe{limites: [2]float64{0, 1}, neutro: 0.4, valor: p.Dureza, formato: "porciento"},
				func(y float64) { x.cambiar(func(q *puntas.Pincel) { q.Dureza = redondeado(y) }) }))
	} else {
		mandos = x.deLaPunta(v, p, de.Dentro)
	}
	mandos = append(mandos, x.deLaPunta(v, p, de.General)...)
	mezcla := p.Mezcla
	if x.cual > 0 {
		mezcla = suya.Mezcla
	}
	mandos = append(mandos, listaDe(v, Editor{}, "editor.blend", catalogo().Mezclas, mezcla, func(id string) {
		if id == model.MezclaNormal {
			id = ""
		}
		x.cambiar(func(q *puntas.Pincel) {
			if x.cual == 0 {
				q.Mezcla = id
			} else {
				q.Punta = puntas.ConMezcla(q.Punta, x.cual, id)
			}
		})
	}))
	if x.cual == 0 {
		mandos = append(mandos, listaDe(v, Editor{}, "editor.tipTool", append([]conRotulo{{Rotulo: "editor.tipToolAny"}}, de.Con...), p.Con, func(id string) {
			x.cambiar(func(q *puntas.Pincel) { q.Con = id })
		}))
	}
	objs := []fyne.CanvasObject{deDosEnDos(mandos...)}
	if len(suya.Mojado) > 0 || suya.Param("mojado") != 0 {
		objs = append(objs, x.curva(v, "mojado", "editor.tipWetCurve", suya.Mojado, de.BordeMojado, func(curva []float64) {
			if curva == nil {
				curva = de.BordeMojado
			}
			x.conLaPunta(func(q model.Punta, cual int) model.Punta { return puntas.ConMojado(q, cual, curva) })
		}))
	}
	return enColumna(objs...)
}

// curva es una en su grupo; al recibir nil es la que no cambia nada.
func (x *editorDePincel) curva(v Vista, id, titulo string, puntos, plana []float64, al func([]float64)) fyne.CanvasObject {
	id = fmt.Sprint(dePunta, x.cual, ":curva:", id)
	return x.t.grupoDicho(v, id, v.Traduce(titulo), false, func() []fyne.CanvasObject {
		return []fyne.CanvasObject{x.t.curva(v, Editor{}, curvaDe{id: id, puntos: puntos, plana: plana}, func(nuevos []float64, _ string) { al(nuevos) })}
	})
}

// dinamica es qué cambia a lo largo del trazo.
func (x *editorDePincel) dinamica(v Vista, p puntas.Pincel) fyne.CanvasObject {
	cosas := catalogo().Pintar.Punta.Dinamica
	mandos := make([]fyne.CanvasObject, len(cosas))
	for i, q := range cosas {
		mandos[i] = x.depende(v, p, q)
	}
	return enColumna(ui.NuevoParrafo(v.Traduce("editor.tipDynamicsHint"), tema.TextoXS, ui.Normal, "text-muted", v.Variante), deDosEnDos(mandos...))
}

// depende es con qué cambia algo a lo largo del trazo, cuánto y cómo. `suyos` son otros mandos de eso.
func (x *editorDePincel) depende(v Vista, p puntas.Pincel, de queCambia, suyos ...fyne.CanvasObject) fyne.CanvasObject {
	varia := puntas.LaPunta(p.Punta, x.cual).Varia
	ahora := model.Variacion{Que: de.Que, Cuanto: 1}
	if i := slices.IndexFunc(varia, func(y model.Variacion) bool { return y.Que == de.Que }); i >= 0 {
		ahora = varia[i]
	}
	poner := func(nueva model.Variacion) {
		x.conLaPunta(func(q model.Punta, cual int) model.Punta { return puntas.ConVariacion(q, cual, nueva) })
	}
	mandan := append([]conRotulo{{Rotulo: "editor.stabNone"}}, catalogo().Pintar.Punta.Mandan...)
	objs := []fyne.CanvasObject{listaDe(v, Editor{}, de.Rotulo, mandan, ahora.Con, func(id string) {
		nueva := ahora
		nueva.Con = id
		poner(nueva)
	})}
	if ahora.Con == "" {
		return objs[0]
	}
	objs = append(objs, x.t.deslizador(v, Editor{}, fmt.Sprint(deCapa, dePunta, x.cual, ":varia:", de.Que), v.Traduce("editor.amount"),
		escalaDe{limites: [2]float64{0, 1}, neutro: 1, valor: ahora.Cuanto, formato: "porciento"}, func(y float64) {
			nueva := ahora
			nueva.Cuanto = redondeado(y)
			poner(nueva)
		}))
	objs = append(objs, suyos...)
	return enColumna(append(objs, x.curva(v, de.Que, "editor.curves", ahora.Curva, curvaPlana, func(curva []float64) {
		nueva := ahora
		nueva.Curva = curva
		poner(nueva)
	}))...)
}

// ---- Las formas y el papel ----

func (x *editorDePincel) formas(v Vista, p puntas.Pincel) fyne.CanvasObject {
	t, de, suya := x.t, catalogo().Pintar.Punta, puntas.LaPunta(p.Punta, x.cual)
	titulo := func(clave string) fyne.CanvasObject {
		return ParrafoEn(v.Traduce(clave), tema.TextoSM, ui.SemiNegrita, "text", v.Variante)
	}
	objs := []fyne.CanvasObject{titulo("editor.tipShapes")}
	if len(suya.Dibujos) == 0 {
		objs = append(objs, ui.NuevoParrafo(v.Traduce("editor.tipShapesHint"), tema.TextoXS, ui.Normal, "text-muted", v.Variante))
	} else {
		tarjetas := make([]fyne.CanvasObject, len(suya.Dibujos))
		for i, dibujo := range suya.Dibujos {
			tarjetas[i] = x.tarjetaDeForma(v, dibujo, i)
		}
		objs = append(objs, container.New(ui.Rejilla{Min: 5 * tema.Rem, Hueco: tema.Espacio(2)}, tarjetas...))
	}
	objs = append(objs, x.anyadirForma(v, len(suya.Dibujos) >= model.MaxDibujos))
	if len(suya.Dibujos) > 1 {
		objs = append(objs, x.depende(v, p, de.CualForma, x.deLaPunta(v, p, de.Formas)...))
	}

	papeles, puesto := []conRotulo{{Rotulo: "editor.stabNone"}}, ""
	if suya.Textura != nil {
		if puesto = suya.Textura.Serie; puesto == "" {
			puesto = deUnaImagen
			papeles = append(papeles, conRotulo{ID: deUnaImagen, Rotulo: "editor.image"})
		}
	}
	otro := ui.NuevoBoton(v.Traduce("editor.tipOfImage"), func() {
		t.imagenParaForma(false, func(img *image.NRGBA, _ string) {
			x.conImagen(func(q model.Punta, cual int) (model.Punta, error) { return puntas.ConPapel(q, cual, img) })
		})
	}).Con(ui.Secundario, ui.TallaSM)
	objs = append(objs, titulo("editor.tipPaper"),
		listaDe(v, Editor{}, "editor.texture", append(papeles, de.Papeles...), puesto, func(id string) {
			if id != deUnaImagen {
				x.conLaPunta(func(q model.Punta, cual int) model.Punta { return puntas.SobrePapel(q, cual, id) })
			}
		}), enFlujo(0, otro))
	if suya.Textura != nil {
		objs = append(objs, deDosEnDos(x.deLaPunta(v, p, de.Papel)...))
	}
	return enColumna(objs...)
}

// deUnaImagen es el papel que no es de los que hay hechos.
const deUnaImagen = "imagen"

// conImagen le mete a la punta algo sacado de una imagen, si cabe.
func (x *editorDePincel) conImagen(como func(q model.Punta, cual int) (model.Punta, error)) {
	q, err := como(x.t.pincelDeAhora().Punta, x.cual)
	if err != nil {
		x.t.a.avisar(ui.AvisoAdvertencia, x.t.a.v.Traduce("editor.tipFull"), "")
		return
	}
	x.cambiar(func(p *puntas.Pincel) { p.Punta = q })
}

// anyadirForma son de dónde se saca una: de una imagen o de las que hay hechas.
func (x *editorDePincel) anyadirForma(v Vista, llena bool) fyne.CanvasObject {
	t := x.t
	return t.grupoDicho(v, dePunta+"forma", v.Traduce("editor.tipShapeAdd"), false, func() []fyne.CanvasObject {
		de := t.conMenu(Editor{}, v.Traduce("editor.image"), func() []fyne.CanvasObject {
			return t.menuDeUnaImagen(v, func(deLoSeleccionado, color bool) {
				t.imagenParaForma(deLoSeleccionado, func(img *image.NRGBA, _ string) {
					x.conImagen(func(q model.Punta, cual int) (model.Punta, error) { return puntas.ConForma(q, cual, img, color) })
				})
			})
		})
		de.Inerte = llena
		series := catalogo().Pintar.Punta.Series
		botones := make([]fyne.CanvasObject, len(series))
		for i, s := range series {
			b := opcionDelEditor(v.Traduce(s.Rotulo), false, llena, func() {
				x.conLaPunta(func(q model.Punta, cual int) model.Punta { return puntas.ConSerie(q, cual, s.ID) })
			})
			b.Debajo, b.Hueco, b.MargenY = "surface", tema.Espacio(1), tema.Espacio(1)
			b.Dibujo, b.AltoDibujo = dibujoDeMuestra(x.vista(v, model.Dibujo{Serie: s.ID})), 3*tema.Rem
			botones[i] = b
		}
		return []fyne.CanvasObject{enFlujo(0, de), container.New(ui.Rejilla{Min: 5 * tema.Rem, Hueco: tema.Espacio(1)}, botones...)}
	})
}

// tarjetaDeForma es una de las que lleva, con cómo quitarla.
func (x *editorDePincel) tarjetaDeForma(v Vista, dibujo model.Dibujo, i int) fyne.CanvasObject {
	rotulo := "editor.image"
	if n := slices.IndexFunc(catalogo().Pintar.Punta.Series, func(s conRotulo) bool { return s.ID == dibujo.Serie }); n >= 0 {
		rotulo = catalogo().Pintar.Punta.Series[n].Rotulo
	}
	nombre := v.Traduce(rotulo)
	quitar := botonChico(iconos.Cerrar, v.Traduce("editor.removeNamed", i18n.Vars{"name": nombre}), func() {
		x.conLaPunta(func(q model.Punta, cual int) model.Punta { return puntas.SinDibujo(q, cual, i) })
	})
	letrero := ParrafoEn(nombre, tema.TextoXS, ui.Normal, "text", v.Variante)
	return container.NewStack(
		recuadro(v, "", "border", tema.RadioSM, ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(2), Arr: tema.Espacio(2), Abj: tema.Espacio(1)}, ui.PilaBloques(
			ui.Bloque{Obj: dibujoDeMuestra(x.vista(v, dibujo)), Alto: func(float32) float32 { return 4 * tema.Rem }, Margen: tema.Espacio(1)},
			ui.Bloque{Obj: container.New(centradoH{}, letrero)})),
		container.NewVBox(container.NewHBox(layout.NewSpacer(), quitar)))
}

// vista es una forma o un papel, del color del texto si no lleva los suyos.
func (x *editorDePincel) vista(v Vista, dibujo model.Dibujo) *image.NRGBA {
	tinta := tema.Color("text", v.Variante)
	clave := fmt.Sprint(dibujo.Serie, dibujo.Ancho, dibujo.Color, tinta, string(dibujo.Pix))
	if img := x.vistas[clave]; img != nil {
		return img
	}
	img := puntas.Vista(dibujo, ladoDeVista)
	if !dibujo.Color {
		for i := 0; i < len(img.Pix); i += 4 {
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = tinta.R, tinta.G, tinta.B
		}
	}
	x.vistas[clave] = img
	return img
}
