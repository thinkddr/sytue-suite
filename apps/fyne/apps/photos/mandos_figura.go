// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"maps"
	"math"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	caja "git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
)

// # Los mandos de una forma
//
// Cuál es, lo de su figura, su relleno y su línea, lo que lleva un código QR y lo que mide
// (`SelectorDeFigura.tsx`, `MandosDeFigura.tsx`, `CampoDeQR.tsx` y `MedidasDeFigura.tsx`). Qué mandos tiene
// cada una lo dice el catálogo (catalogo_formas.go).

// ladoDeFigura es el del botón de cada una (`2.25rem`), y glifoEnBoton, el de su dibujo (`size-5`).
const (
	ladoDeFigura = 9 * 0.25 * tema.Rem
	glifoEnBoton = 5 * 0.25 * tema.Rem
)

// selectorDeFigura son todas las que hay, dibujadas.
func (t *taller) selectorDeFigura(v Vista, d Editor, id, elegida string, al func(id string)) fyne.CanvasObject {
	cuales := catalogo().Formas.Cuales
	botones := make([]fyne.CanvasObject, len(cuales))
	for i := range cuales {
		f := &cuales[i]
		b := vivo(t, id+f.ID, func() *ui.BotonIcono {
			b := ui.NuevoBotonIcono(iconos.Ninguno, "", nil)
			// Las que no encierran nada: se ve su línea.
			solo := f.ID == formaLinea || f.Figura == model.FiguraEspiral
			b.Glifo = iconos.DeFigura(glifoDeForma(f), solo, glifoEnBoton, tema.Color("text-muted", v.Variante))
			b.Lado, b.TamIcono, b.Radio = ladoDeFigura, glifoEnBoton, tema.RadioSM
			b.Trazo, b.TrazoEncima, b.FondoEncima = "text-muted", "text", "surface"
			return b
		})
		b.Rotulo, b.Pulsado, b.Inerte = v.Traduce(f.Rotulo), f.ID == elegida, d.apagado()
		b.AlPulsar = func() { al(f.ID) }
		b.Refresh()
		botones[i] = b
	}
	return container.New(ui.Rejilla{Min: ui.SueloTactil(ladoDeFigura), Hueco: tema.Espacio(0.5), Cuadrada: true}, botones...)
}

// deDibujar es cuál se dibuja y cómo y, sin ninguna elegida, los mandos de la que se va a dibujar.
func (t *taller) deDibujar(v Vista, d Editor) []fyne.CanvasObject {
	f := &t.figuras
	mandos := []fyne.CanvasObject{t.selectorDeFigura(v, d, deCapa+"patron:", f.forma, t.ponerForma)}
	if !ui.EsTactil() {
		mandos = append(mandos, pistaMenuda(v, "editor.shapeKeysHint"))
	}
	mandos = append(mandos, enFlujo(tema.Espacio(1), t.opcion(v, d, "editor.shapeKeepSelected", &f.conservar), t.botonDeMedir(v, d)))
	if t.suFigura() != nil {
		return mandos
	}
	return append(mandos, t.mandosDeFigura(v, d, t.patron(), false, false, func(_ string, como func(*api.PasoReceta)) { t.conPatron(como) })...)
}

func (t *taller) botonDeMedir(v Vista, d Editor) fyne.CanvasObject {
	b := ui.NuevoBoton(v.Traduce("editor.shapeExact"), t.medirFigura).Con(ui.Secundario, ui.TallaSM)
	b.Inerte = d.apagado()
	return b
}

// deTenyir es de qué es el degradado que se arrastra. De una línea recta no hay más que su línea.
func (t *taller) deTenyir(v Vista) []fyne.CanvasObject {
	if p := t.suFigura(); p == nil || trazado.EsRecta(p) {
		return nil
	}
	return []fyne.CanvasObject{t.deDos(v, "editor.gradient", "editor.shapeFill", "editor.line", t.figuras.deLinea, func(si bool) {
		t.ajustar(func() { t.figuras.deLinea = si })
	})}
}

// mandosDeFigura son los de una, esté ya puesta en la foto o sea la que se va a dibujar. dentro es que es una de las
// de una forma compuesta.
func (t *taller) mandosDeFigura(v Vista, d Editor, p api.PasoReceta, puesta, dentro bool, cambiar func(clave string, como func(*api.PasoReceta))) (objs []fyne.CanvasObject) {
	id, pliegue := "figura:", "figura:"
	if !puesta {
		id, pliegue = "patron:", deHerramienta+"figura:"
	}
	m, suyos := t.enQue(), deSuForma(&p)
	lado := float64(max(m.hoja.X, m.hoja.Y))
	de := mandosDeAlgo{
		id: id, params: p.Params, siFalta: catalogo().Formas.DeOficio, paradas: p.Paradas, paradasLinea: p.ParadasLinea,
		neutro: func(n string) float64 {
			if x, hay := map[string]float64{"x": 0.5, "y": 0.5, "ancho": 0.4}[n]; hay {
				return x
			}
			if x, hay := suyos[n]; hay {
				return x
			}
			return deOficioDeForma(n)
		},
		enLargo: func(x float64) string { return m.largo(v.T.Locale(), x*lado, enDiagonal) },
		al: func(nuevos map[string]float64, clave string) {
			cambiar(clave, func(q *api.PasoReceta) { *q = trazado.Con(*q, nuevos) })
		},
		puesta:   func(a accionDeMando) bool { return a.Puesta(p) },
		alAccion: func(a accionDeMando) { cambiar("", func(q *api.PasoReceta) { *q = a.En(*q) }) },
		alDegradado: func(paradas []parada, m mandoDeCapa, clave string) {
			if clave != "" {
				clave = m.Cual + ":" + clave
			}
			cambiar(clave, func(q *api.PasoReceta) {
				if lista := aLaLista(paradas); m.Cual == trazado.ParadasDeLinea {
					q.ParadasLinea = lista
				} else {
					q.Paradas = lista
				}
			})
		},
		otros: func(m mandoDeCapa) fyne.CanvasObject {
			if m.Que == mandoQR {
				return t.campoDeQR(v, d, p, cambiar)
			}
			return t.curva(v, d, curvaDe{id: id + "presion", puntos: p.Puntos, plana: m.Plana}, func(puntos []float64, clave string) {
				cambiar("linea:"+clave, func(q *api.PasoReceta) { q.Puntos = puntos })
			})
		},
	}
	for _, g := range gruposDeForma(&p, dentro) {
		if !puesta {
			if g.DeSitio {
				continue
			}
			g.Mandos = slices.DeleteFunc(g.Mandos, func(m mandoDeCapa) bool { return m.Que == mandoQR })
		}
		if g.Rotulo == "" {
			objs = append(objs, t.mandos(v, d, g.Mandos, de)...)
			continue
		}
		objs = append(objs, t.grupoDicho(v, pliegue+g.Rotulo, v.Traduce(g.Rotulo), false, func() []fyne.CanvasObject {
			suyos := t.mandos(v, d, g.Mandos, de)
			if g.DeSitio {
				suyos = append(suyos, enFlujo(0, t.botonDeMedir(v, d)))
			}
			return suyos
		}))
	}
	if !puesta {
		return objs
	}
	return append(objs, t.grupoDicho(v, pliegue+"editor.convertTo", v.Traduce("editor.convertTo"), false, func() []fyne.CanvasObject {
		return []fyne.CanvasObject{t.selectorDeFigura(v, d, deCapa+"convertir:", cualForma(&p), func(otra string) {
			cambiar("", func(q *api.PasoReceta) { *q = trazado.ConFigura(*q, formaLlamada(otra).paso()) })
		})}
	}))
}

// ---- Lo que lleva un código QR ----

// escribiendoQR son los campos del código elegido. A medio escribir se queda el de antes: la foto no pasa por un
// código que no dice nada.
type escribiendoQR struct {
	// texto es de cuál son; si es otro, se leen de él.
	texto string
	datos trazado.DatosQR
	// malos son los que no valen, y noCabe, que todo junto es demasiado.
	malos  []string
	noCabe bool
}

func (t *taller) campoDeQR(v Vista, d Editor, p api.PasoReceta, cambiar func(string, func(*api.PasoReceta))) fyne.CanvasObject {
	y := &t.figuras.qr
	if y.texto != p.Texto || y.datos.Campos == nil {
		*y = escribiendoQR{texto: p.Texto, datos: trazado.LeerQR(p.Texto)}
	}
	con := func(tipo, campo, valor string) {
		if tipo != "" { // los campos que tenga el otro se quedan: el teléfono de un mensaje es el de una llamada
			y.datos.Tipo = tipo
		}
		if campo != "" {
			y.datos.Campos[campo] = valor
		}
		texto, malos := y.datos.Escrito()
		cabe := trazado.CabeEnQR(texto, int(p.Params["nivel"]))
		if y.malos, y.noCabe = malos, !cabe && len(malos) == 0; !cabe || len(malos) > 0 {
			t.a.pintarEditor()
			return
		}
		y.texto = texto
		cambiar("qr", func(q *api.PasoReceta) { q.Texto = texto })
	}
	tipos := catalogo().Formas.QR
	nombres := make([]string, len(tipos))
	for i := range tipos {
		nombres[i] = tipos[i].nombreDe(v)
	}
	cual := max(0, slices.IndexFunc(tipos, func(x tipoDeQR) bool { return x.ID == y.datos.Tipo }))
	objs := []fyne.CanvasObject{lista(v, d, v.Traduce("editor.qrContent"), nombres, cual, func(i int) { con(tipos[i].ID, "", "") })}
	for i := range tipos[cual].Campos {
		c := &tipos[cual].Campos[i]
		objs = append(objs, t.unCampoDeQR(v, d, c, func(valor string) { con("", c.ID, valor) }))
	}
	if y.noCabe {
		objs = append(objs, ui.NuevoParrafo(v.Traduce("editor.qrTooLong"), tema.TextoXS, ui.Normal, "danger-text", v.Variante))
	}
	if bajo := strings.ToLower(p.Texto); strings.HasPrefix(bajo, "http://") || strings.HasPrefix(bajo, "https://") {
		objs = append(objs, enFlujo(0, fantasma(Editor{}, v.Traduce("editor.qrVisit"), func() { _ = api.AbrirFuera(fyne.CurrentApp(), p.Texto) })))
	}
	return enColumna(objs...)
}

func (t *taller) unCampoDeQR(v Vista, d Editor, c *campoDeQR, al func(string)) fyne.CanvasObject {
	y := &t.figuras.qr
	id, rotulo, valor := deCapa+"qr:"+c.ID, v.Traduce(c.Rotulo), y.datos.Campos[c.ID]
	var campo fyne.CanvasObject
	switch c.Que {
	case "lista":
		nombres := make([]string, len(c.Opciones))
		for i, o := range c.Opciones {
			nombres[i] = o.nombreDe(v)
		}
		puesta := max(0, slices.IndexFunc(c.Opciones, func(o nombreDeQR) bool { return o.ID == valor }))
		return lista(v, d, rotulo, nombres, puesta, func(i int) { al(c.Opciones[i].ID) })
	case "siono":
		return enFlujo(0, opcionDelEditor(rotulo, valor == trazado.Si, d.apagado(), func() {
			if valor == trazado.Si {
				al("")
			} else {
				al(trazado.Si)
			}
		}))
	case "largo":
		a := vivo(t, id, func() *AreaFicha {
			return NuevaAreaFicha("", tema.TextoSM, 2, tema.Espacio(3), tema.Espacio(2), tema.RadioMD, "surface")
		})
		a.Rotulo, a.AlCambiar = rotulo, nil
		if a.Texto() != valor {
			a.PonerTexto(valor)
		}
		a.AlCambiar, campo = al, a
	default:
		e := vivo(t, id, func() *ui.Entrada { return ui.NuevaEntrada("").Con(ui.CampoSM) })
		e.Rotulo = rotulo
		e.AlCambiar(nil)
		if e.Texto() != valor {
			e.PonerTexto(valor)
		}
		e.AlCambiar(al)
		e.Inerte(d.apagado())
		campo = e
	}
	bloques := []ui.Bloque{
		{Obj: ParrafoEn(rotulo, tema.TextoSM, ui.Normal, "text", v.Variante), Margen: tema.Espacio(1)},
		{Obj: campo},
	}
	if slices.Contains(y.malos, c.ID) && strings.TrimSpace(valor) != "" { // uno vacío no está mal: está por escribir
		bloques[1].Margen = tema.Espacio(1)
		bloques = append(bloques, ui.Bloque{Obj: ui.NuevoParrafo(v.Traduce("editor.qrFieldBad"), tema.TextoXS, ui.Normal, "danger-text", v.Variante)})
	}
	return ui.PilaBloques(bloques...)
}

// ---- Lo que mide, escrito ----

// dialogoDeMedidas es dónde está una forma y lo que mide, en la unidad de las reglas.
type dialogoDeMedidas struct {
	t      *taller
	d      *ui.Dialogo
	cuerpo *fyne.Container
	params trazado.Params
	// n es la capa, o −1 si es de una nueva; codigo, que lo que se escribe es su lado, y recta, que no tiene alto.
	n             int
	codigo, recta bool
	ancla         [2]int
}

// medirFigura es el de la forma elegida o, sin ninguna, el de una nueva en medio.
func (t *taller) medirFigura() {
	if p := t.suFigura(); p != nil {
		t.abrirMedidas(p, t.a.ed.capaElegida, p.Params)
		return
	}
	t.medirNueva(nil)
}

// medirNueva es el de una que se pone ahí.
func (t *taller) medirNueva(en *trazado.Punto) {
	if t.editor() == nil {
		return
	}
	m, p := t.enQue(), t.patron()
	w, h := float64(m.hoja.X), float64(m.hoja.Y)
	lado, desde := min(w, h)/4, trazado.Punto{w / 2, h / 2}
	if en == nil {
		lado /= 2 // hacia los dos lados
	} else {
		desde = *en
	}
	va := trazado.Punto{lado, lado}
	if k, hay := p.Params["estirar"]; hay {
		va[1] *= k
	}
	t.abrirMedidas(&p, -1, trazado.Arrastrada(w, h, desde, va, 0, false, en == nil))
}

func (t *taller) abrirMedidas(p *api.PasoReceta, n int, params trazado.Params) {
	if t.editor() == nil || t.figuras.midiendo != nil {
		return
	}
	a, v := t.a, t.a.v
	x := &dialogoDeMedidas{t: t, params: params, n: n, codigo: p.Figura == model.FiguraQR, recta: trazado.EsRecta(p), cuerpo: container.NewStack()}
	x.d = ui.NuevoDialogo(v.Traduce("editor.positionAndSize"), x.cuerpo).Con(ui.DialogoSM, container.New(ui.PieAcciones{},
		ui.NuevoBoton(v.Traduce("editor.cropCancel"), x.cerrar).Con(ui.Secundario, ui.TallaMD),
		ui.NuevoBoton(v.Traduce("editor.apply"), x.alAplicar).Con(ui.Primario, ui.TallaMD)))
	x.d.RotuloCerrar, x.d.AlCerrar = v.Traduce("ui.close"), x.cerrar
	t.figuras.midiendo = x
	x.pintar()
	if a.w != nil {
		x.d.Mostrar(a.w.Canvas())
	}
}

func (x *dialogoDeMedidas) cerrar() {
	if x == nil {
		return
	}
	x.t.figuras.midiendo = nil
	maps.DeleteFunc(x.t.vivos, func(id string, _ fyne.CanvasObject) bool { return strings.HasPrefix(id, deTamanyo) })
	x.d.Cerrar()
}

func (x *dialogoDeMedidas) alAplicar() {
	x.cerrar()
	if x.n < 0 {
		x.t.ponerPaso(conParams(x.t.patron(), x.params))
		return
	}
	x.t.conCapa("", func(p *api.PasoReceta) { p.Params = x.params })
}

// pintar lo rehace. Sin diálogo, nada.
func (x *dialogoDeMedidas) pintar() {
	if x == nil {
		return
	}
	v, m := x.t.a.v, x.t.enQue()
	w, h := float64(m.hoja.X), float64(m.hoja.Y)
	ancla := caja.Asa{x.ancla[0] - 1, x.ancla[1] - 1}
	mide := trazado.MedidasDe(x.params, w, h, ancla)
	campo := func(clave string, eje int, vale float64, limites [2]float64, con func(mide *trazado.Medidas, px float64)) *ui.Entrada {
		unidad := m.unidadEn(eje)
		c := x.t.numeroEntre(deTamanyo+clave, v.Traduce(clave)+" ("+m.rotulo()+")", math.Floor(vale/unidad*1000+0.5)/1000, limites, false, func(escrito float64) {
			nuevas := mide
			con(&nuevas, escrito*unidad)
			x.params = trazado.ConMedidas(x.params, w, h, ancla, nuevas)
			x.pintar()
		})
		c.AlTeclear = func(k *fyne.KeyEvent) bool {
			if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
				return false
			}
			x.alAplicar()
			return true
		}
		return c
	}
	donde, tanto := [2]float64{math.Inf(-1), math.Inf(1)}, [2]float64{math.SmallestNonzeroFloat64, math.Inf(1)}
	sitio := enDosColumnas(v,
		campo("editor.posX", 0, mide.X, donde, func(m *trazado.Medidas, px float64) { m.X = px }),
		campo("editor.posY", 1, mide.Y, donde, func(m *trazado.Medidas, px float64) { m.Y = px }))
	ancho := campo("editor.width", 0, mide.W, tanto, func(m *trazado.Medidas, px float64) {
		if m.W = px; x.codigo {
			m.H = px
		}
	})
	talla := container.New(ui.Rejilla{Fijas: 2, Hueco: tema.Espacio(2)}, conNombreEncima(v, ancho))
	if !x.codigo && !x.recta {
		talla.Add(conNombreEncima(v, campo("editor.height", 1, mide.H, tanto, func(m *trazado.Medidas, px float64) { m.H = px })))
	}
	x.cuerpo.Objects = []fyne.CanvasObject{enColumna(sitio, talla, rotulado(v, v.Traduce("editor.anchor"), anclas(v, x.ancla, func(esta [2]int) {
		x.ancla = esta
		x.pintar()
	})))}
	x.cuerpo.Refresh()
	x.d.Recolocar()
}
