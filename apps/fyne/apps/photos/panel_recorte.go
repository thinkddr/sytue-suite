// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"math"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/encuadrar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Los mandos del marco de la foto
//
// Los de la geometría y los del recorte en curso (`PanelDeAjustes.tsx`), y las medidas que comparten
// con los diálogos de tamaño (tamanyos.go).

// herramientasEditor son girar, los dos espejos, enderezar por una línea y restablecer. El recorte
// está en la barra.
func herramientasEditor(v Vista, d Editor) fyne.CanvasObject {
	t := d.taller()
	al := t.conApp
	nivel := ui.NuevoBotonIcono(iconos.Nivel, v.Traduce("editor.straightenLine"), t.alternarNivel)
	if nivel.Pulsado = t.nivel; t.nivel {
		nivel.Trazo = "text"
	}
	objs := make([]fyne.CanvasObject, 0, 6)
	for _, b := range [...]*ui.BotonIcono{
		ui.NuevoBotonIcono(iconos.RotarIzquierda, v.Traduce("editor.rotateLeft"), al(func(a *App) { a.girarMarco(-90) })),
		ui.NuevoBotonIcono(iconos.Rotar, v.Traduce("editor.rotate"), al(func(a *App) { a.girarMarco(90) })),
		ui.NuevoBotonIcono(iconos.VoltearH, v.Traduce("editor.flipH"), al(func(a *App) { a.espejarMarco("h") })),
		ui.NuevoBotonIcono(iconos.VoltearV, v.Traduce("editor.flipV"), al(func(a *App) { a.espejarMarco("v") })),
		nivel,
	} {
		b.Lado, b.TamIcono, b.Inerte = ui.LadoIconoMD, IconoMando, d.apagado()
		objs = append(objs, b)
	}
	fila := enFlujo(tema.Espacio(2), objs...)
	if !t.nivel {
		return fila
	}
	return ui.PilaBloques(ui.Bloque{Obj: fila, Margen: tema.Espacio(2)}, bloqueLargo(pistaMenuda(v, "editor.straightenHint"), 0))
}

// conApp es lo que hace un botón que es de la app; sin ella, como en los guardianes, nada.
func (t *taller) conApp(como func(*App)) func() {
	return func() {
		if t.a != nil {
			como(t.a)
		}
	}
}

// medidasDeLaFoto son los dos diálogos de tamaño, enseñar lo recortado y quitar lo transparente.
func (t *taller) medidasDeLaFoto(v Vista, d Editor) fyne.CanvasObject {
	revelar := fantasma(d, v.Traduce("editor.revealAll"), t.conApp(func(a *App) { a.conMarco(encuadrar.Revelar) }))
	revelar.Inerte = revelar.Inerte || !encuadrar.TieneRecortado(model.Receta(d.Receta))
	objs := [...]*ui.Boton{
		fantasma(d, v.Traduce("editor.imageSize"), func() { t.abrirTamanyo(false) }),
		fantasma(d, v.Traduce("editor.canvasSize"), func() { t.abrirTamanyo(true) }),
		revelar,
		fantasma(d, v.Traduce("editor.trimCanvas"), t.cenyir),
	}
	bloques := make([]ui.Bloque, len(objs))
	for i, b := range objs {
		bloques[i] = ui.Bloque{Obj: enFlujo(0, b), Margen: tema.Espacio(1)}
	}
	bloques[len(bloques)-1].Margen = 0
	return ui.PilaBloques(bloques...)
}

func pistaMenuda(v Vista, clave string) *ui.Parrafo {
	return ui.NuevoParrafo(v.Traduce(clave), tema.TextoXS, ui.Normal, "text-muted", v.Variante)
}

// ---- Escribir una medida ----

// campoDeNumero es uno en el que se escribe una medida: la que tenía la última vez que se pintó, y si
// se está pintando porque se ha escrito en él.
type campoDeNumero struct {
	*ui.Entrada
	valor     float64
	tecleando bool
}

// numero es un campo que se entera de lo escrito en cuanto vale: más de cero y hasta `tope`. Lo que
// se está escribiendo no se toca hasta que se sale de él, si no es que la medida cambia por otra cosa.
func (t *taller) numero(id, rotulo string, valor, tope float64, inerte bool, al func(float64)) *ui.Entrada {
	return t.numeroEntre(id, rotulo, valor, [2]float64{math.SmallestNonzeroFloat64, tope}, inerte, al)
}

// numeroEntre es uno que vale de un número a otro.
func (t *taller) numeroEntre(id, rotulo string, valor float64, limites [2]float64, inerte bool, al func(float64)) *ui.Entrada {
	campo := vivo(t, id, func() *campoDeNumero { return &campoDeNumero{Entrada: ui.NuevaEntrada("").Con(ui.CampoSM)} })
	campo.Rotulo = rotulo
	var poner func()
	oir := func() {
		campo.AlCambiar(func(s string) {
			if escrito, vale := numeroDe(s); vale && escrito >= limites[0] && escrito <= limites[1] {
				campo.tecleando = true
				al(escrito)
				campo.tecleando = false
			}
		})
	}
	poner = func() {
		if escrito := strconv.FormatFloat(valor, 'f', -1, 64); campo.Texto() != escrito {
			campo.AlCambiar(nil)
			campo.PonerTexto(escrito)
			oir()
		}
	}
	if !campo.Enfocado() || !campo.tecleando && valor != campo.valor {
		poner()
	}
	campo.valor = valor
	campo.AlEnfocar = func(si bool) {
		if !si {
			poner()
		}
	}
	oir()
	campo.Inerte(inerte)
	return campo.Entrada
}

// conNombreEncima es un campo con su rótulo arriba, y no al lado.
func conNombreEncima(v Vista, campo *ui.Entrada) fyne.CanvasObject {
	return ui.PilaBloques(
		ui.Bloque{Obj: ParrafoEn(campo.Rotulo, tema.TextoSM, ui.Normal, "text", v.Variante), Margen: tema.Espacio(1)},
		ui.Bloque{Obj: campo},
	)
}

// medidas es lo que mide algo y en qué se escribe: `todo` es lo que es el cien por cien.
type medidas struct {
	mide, todo image.Point
	unidad     string
	ppp        float64
}

// lados son los campos del ancho y del alto; `al` recibe el que se ha escrito, en píxeles sin
// redondear.
func (t *taller) lados(v Vista, id string, m medidas, inertes bool, al func(alto bool, px float64)) (ancho, alto *ui.Entrada) {
	campo := func(esAlto bool, rotulo string, px, suyo int) *ui.Entrada {
		return t.numero(id+strconv.FormatBool(esAlto), v.Traduce(rotulo), encuadrar.EnUnidad(float64(px), m.unidad, suyo, m.ppp), sinTope, inertes,
			func(x float64) { al(esAlto, encuadrar.EnPixeles(x, m.unidad, suyo, m.ppp)) })
	}
	return campo(false, "editor.width", m.mide.X, m.todo.X), campo(true, "editor.height", m.mide.Y, m.todo.Y)
}

// sinTope es el de un campo que no lo tiene: ninguna medida llega.
const sinTope = 1e9

func enDosColumnas(v Vista, ancho, alto *ui.Entrada) fyne.CanvasObject {
	return container.New(ui.Rejilla{Fijas: 2, Hueco: tema.Espacio(2)}, conNombreEncima(v, ancho), conNombreEncima(v, alto))
}

// listaDeUnidades es en qué se escriben las medidas.
func listaDeUnidades(v Vista, d Editor, puesta string, cuales []string, al func(string)) fyne.CanvasObject {
	return lista(v, d, v.Traduce("editor.unit"), cuales, slices.Index(cuales, puesta), func(i int) { al(cuales[i]) })
}

// noCabe es lo más que puede medir una foto, cuando se ha pedido de más.
func noCabe(v Vista) *ui.Parrafo {
	return ui.NuevoParrafo(v.Traduce("editor.sizeTooBig", i18n.Vars{
		"side":     i18n.FormatNumber(v.T.Locale(), model.MaxLadoDelMarco),
		"millions": i18n.FormatNumber(v.T.Locale(), model.MaxPixelesDelMarco/1e6),
	}), tema.TextoXS, ui.Normal, "danger-text", v.Variante)
}

// ---- El recorte en curso ----

// medirRecorte pone en sus campos lo que hay ahora dentro del marco, y devuelve los dos.
func (t *taller) medirRecorte(v Vista) (ancho, alto *ui.Entrada) {
	m := medidas{todo: image.Pt(1, 1), mide: image.Pt(1, 1), ppp: encuadrar.PPPDeOficio}
	if e := t.recortando(); e != nil {
		m = medidas{mide: e.queda(), todo: e.mide(), unidad: e.recorte.unidad, ppp: e.ppp()}
	}
	return t.lados(v, "recorte:", m, false, t.ponerLado)
}

// rotulosDeGuia son los de [encuadrar.Guias], en su orden.
var rotulosDeGuia = []string{"editor.guideThirds", "editor.guideGolden", "editor.guideSpiral", "editor.guideDiagonals", "editor.guideGrid", "editor.guideNone"}

// cajaRecorte es el `role="group"` del recorte: `bg-bg-subtle rounded-sm p-2 gap-3`, con cómo se
// maneja, qué forma y qué medida tiene, y aplicarlo o dejarlo.
func cajaRecorte(v Vista, d Editor) fyne.CanvasObject {
	t := d.taller()
	x, guia, fuera, cabe := nuevoRecorte(), encuadrar.Guias[0], false, true
	if e := t.recortando(); e != nil {
		x, guia, fuera, cabe = e.recorte, e.lienzo.Guia, e.lienzo.Fuera, encuadrar.Cabe(e.queda())
	}
	// `rounded-sm border px-2 py-0.5 text-xs`; la elegida en `border-primary bg-selected
	// text-primary-text`.
	opcion := func(rotulo string, puesta bool, al func()) fyne.CanvasObject {
		b := opcionDelEditor(rotulo, puesta, false, al)
		b.Debajo = "bg-subtle" // van dentro de la caja `bg-bg-subtle`
		return b
	}
	conMedida := x.medida != image.Point{}
	var proporciones []fyne.CanvasObject
	for i, p := range Proporciones {
		proporciones = append(proporciones, opcion(etiquetaProporcion(v, p), !conMedida && x.elegida == p, func() { t.elegirProporcion(p) }))
		if i == 0 {
			proporciones = append(proporciones, opcion(v.Traduce("editor.cropOriginal"), !conMedida && x.elegida == comoLaFoto, func() { t.elegirProporcion(comoLaFoto) }))
		}
	}
	proporciones = append(proporciones, opcion(v.Traduce("editor.cropSwap"), false, t.tumbar))

	ancho, alto := t.medirRecorte(v)
	tamanyo := []fyne.CanvasObject{
		enDosColumnas(v, ancho, alto),
		listaDeUnidades(v, d, x.unidad, encuadrar.Unidades, func(u string) { t.conForma(func(x *recorteVivo) { x.unidad = u }) }),
		enFlujo(0, opcion(v.Traduce("editor.cropResample"), conMedida, func() {
			if e := t.recortando(); e != nil && !conMedida {
				t.ponerMedida(e.queda())
			} else {
				t.ponerMedida(image.Point{})
			}
		})),
	}
	if !cabe {
		tamanyo = append(tamanyo, noCabe(v))
	}
	sueltas := []fyne.CanvasObject{opcion(v.Traduce("editor.cropOutside"), fuera, func() { t.dejarFuera(!fuera) })}
	if d.Receta.Seleccion != nil {
		sueltas = append(sueltas, opcion(v.Traduce("editor.cropToSelection"), false, t.aLoSeleccionado))
	}
	aplicar := ui.NuevoBoton(v.Traduce("editor.cropApply"), d.AlAplicarRecorte).Con(ui.Primario, ui.TallaSM)
	aplicar.Inerte = !d.HayMarco
	margen := tema.Espacio(2)
	return recuadro(v, "bg-subtle", "", tema.RadioSM, ui.Margen{Izq: margen, Der: margen, Arr: margen, Abj: margen}, enColumna(
		pistaMenuda(v, "editor.cropKeys"),
		enFlujo(tema.Espacio(1), proporciones...),
		t.propia(v, x),
		enColumna(tamanyo...),
		lista(v, d, v.Traduce("editor.cropGuides"), rotulosDe(v, rotulosDeGuia), slices.Index(encuadrar.Guias, guia), func(i int) { t.ponerGuia(encuadrar.Guias[i]) }),
		enFlujo(tema.Espacio(1), sueltas...),
		enFlujo(tema.Espacio(2), aplicar, ui.NuevoBoton(v.Traduce("editor.cropCancel"), d.AlCancelarRecorte).Con(ui.Fantasma, ui.TallaSM)),
	))
}

// maxLadoPropio es lo más que se escribe de cada lado de una proporción.
const maxLadoPropio = 1000

// propia es una proporción que no es de las de siempre.
func (t *taller) propia(v Vista, x recorteVivo) fyne.CanvasObject {
	campo := func(i int, rotulo string) fyne.CanvasObject {
		c := t.numero("recorte:propia"+strconv.Itoa(i), v.Traduce("editor.cropCustom")+": "+v.Traduce(rotulo), x.propia[i], maxLadoPropio, false, func(escrito float64) {
			t.conForma(func(x *recorteVivo) {
				x.propia[i] = escrito
				x.elegida, x.medida = x.propia[0]/x.propia[1], image.Point{}
			})
		})
		c.Ancho = tema.Espacio(16) // `w-16`
		return c
	}
	dos := container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 3},
		campo(0, "editor.width"), ParrafoEn(":", tema.TextoSM, ui.Normal, "text", v.Variante), campo(1, "editor.height"))
	return rotulado(v, v.Traduce("editor.cropCustom"), dos)
}

// etiquetaProporcion es `ETIQUETA_PROPORCION`: el mismo texto en todos los idiomas, salvo «Libre».
func etiquetaProporcion(v Vista, p float64) string {
	switch p {
	case 1:
		return "1:1"
	case 4.0 / 3:
		return "4:3"
	case 3.0 / 2:
		return "3:2"
	case 16.0 / 9:
		return "16:9"
	case 3.0 / 4:
		return "3:4"
	case 2.0 / 3:
		return "2:3"
	case 9.0 / 16:
		return "9:16"
	}
	return v.Traduce("editor.cropFree")
}
