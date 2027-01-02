// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"io"
	"log/slog"
	"math"
	"os"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/seleccion"
)

// # Los mandos de lo seleccionado
//
// La herramienta que se está usando, qué coger de una vez, qué hacer con ello, retocarlo, llevarlo
// a otro sitio y guardarlo (`PanelDeSeleccion.tsx`).

// iconosDeModo son los de cómo se junta lo que se selecciona, en el orden del catálogo.
var iconosDeModo = []iconos.Icono{iconos.SelNueva, iconos.SelSumar, iconos.SelRestar, iconos.SelCortar}

// deSeleccion es el principio del nombre de sus mandos.
const deSeleccion = "seleccion:"

func pestanaSeleccion(v Vista, d Editor) (bloques []ui.Bloque) {
	t, k := d.taller(), d.Receta.Seleccion
	poner := func(objs ...fyne.CanvasObject) {
		for _, o := range objs {
			bloques = append(bloques, ui.Bloque{Obj: o})
		}
	}
	if h := t.herramienta(); h.selecciona {
		pista := h.pista
		if h.id == herramientaLazo && t.sel.op.lazo != lazoLibre {
			pista = "editor.lassoClickHint"
		}
		poner(cajaDeHerramienta(v, h.rotulo, pista, t.mandosDeSeleccionar(v, d, h.id)))
	}
	conAlgo := func(clave string, al func()) fyne.CanvasObject {
		b := ui.NuevoBoton(v.Traduce(clave), al).Con(ui.Fantasma, ui.TallaSM)
		b.Inerte = d.apagado() || k == nil
		return b
	}
	poner(enFlujo(tema.Espacio(1), t.botonDeSeleccionar(v, d),
		conAlgo("editor.selNone", func() { t.seleccionar(nil, "") }), conAlgo("editor.invert", t.invertirSeleccion)),
		listaDe(v, d, "editor.selView", catalogo().Seleccion.Vistas, t.sel.vista, func(id string) { t.ajustar(func() { t.sel.vista = id }) }))
	if k == nil {
		bloques = append(bloques, bloqueLargo(ui.NuevoParrafo(v.Traduce("editor.selEmpty"), tema.TextoSM, ui.Normal, "text-muted", v.Variante), 0))
	} else {
		poner(t.conLoSeleccionado(v, d, k)...)
	}
	if !d.DeFrente { // se guardan con la foto, y no con una capa suya
		poner(t.guardadas(v, d))
	}
	return bloques
}

// conLoSeleccionado es lo que se puede hacer con ello.
func (t *taller) conLoSeleccionado(v Vista, d Editor, k *model.Mascara) []fyne.CanvasObject {
	corregir := ui.NuevoBoton(v.Traduce("editor.heal"), t.corregirSeleccion).Con(ui.Secundario, ui.TallaSM)
	corregir.Inerte = d.apagado()
	rellenar := ui.NuevoBoton(v.Traduce("editor.contentFill"), t.rellenarSeleccion).Con(ui.Secundario, ui.TallaSM)
	rellenar.Inerte = d.apagado() || seleccion.EsToda(k)
	hacer := []fyne.CanvasObject{botonDeAnyadir(v, d, t), corregir, rellenar, t.botonDeCopiar(v, d, k)}
	if b := t.botonDeMascara(v, d, k); b != nil {
		hacer = append(hacer, b)
	}
	return []fyne.CanvasObject{
		enFlujo(tema.Espacio(2), hacer...),
		t.grupo(v, "editor.selEdit", true, func() []fyne.CanvasObject {
			// Lo de mirar la foto sin capas se pone solo, al pasar a una.
			afinar := slices.DeleteFunc(mandosDeAfinar(*k), func(m mandoDeCapa) bool { return m.P == "original" })
			return t.mandos(v, d, afinar, mandosDeAlgo{
				id: deSeleccion, params: k.Params, siFalta: catalogo().DeOficio,
				al: func(params map[string]float64, clave string) {
					t.dejar(seleccion.ConMandos(t.a.ed.seleccionada(), params), deSeleccion+clave)
				},
			})
		}),
		t.grupo(v, "editor.selMove", false, func() []fyne.CanvasObject {
			sitio := k.Sitio
			if sitio == nil {
				m := t.a.ed.origen()
				sitio = seleccion.SinMover(seleccion.Punto{float64(m.X), float64(m.Y)})
			}
			asas := opcionDelEditor(v.Traduce("editor.selHandles"), t.sel.moviendo, d.apagado(), func() {
				t.usar(herramientaMover)
				t.ajustar(func() { t.sel.moviendo = !t.sel.moviendo })
			})
			return append([]fyne.CanvasObject{enFlujo(0, asas)},
				t.mandos(v, d, catalogo().Seleccion.Sitio, mandosDeAlgo{id: deSeleccion + "sitio:", params: sitio, siFalta: catalogo().DeOficio, al: t.aOtroSitio})...)
		}),
	}
}

// botonDeCopiar es a dónde se puede llevar lo seleccionado.
func (t *taller) botonDeCopiar(v Vista, d Editor, k *model.Mascara) fyne.CanvasObject {
	return t.conMenu(d, v.Traduce("editor.selCopyTo"), func() []fyne.CanvasObject {
		copiar := ui.NuevoElementoMenu(v.Traduce("editor.selCopy"), iconos.Copias, func() { t.copiarSeleccion(quedaIgual) })
		cortar := ui.NuevoElementoMenu(v.Traduce("editor.selCut"), iconos.Ninguno, func() { t.copiarSeleccion(quedaRelleno) })
		copiar.Inerte, cortar.Inerte = seleccion.EsToda(k), seleccion.EsToda(k)
		opciones := []fyne.CanvasObject{copiar, cortar}
		if portapapeles.CopiaImagenes {
			opciones = append(opciones, ui.NuevoElementoMenu(v.Traduce("editor.selClipboard"), iconos.Ninguno, t.alPortapapeles))
		}
		return opciones
	})
}

// mascaraRapida enseña lo seleccionado tapando lo demás de rojo, o vuelve a la línea.
func (t *taller) mascaraRapida() {
	if t.editor() == nil {
		return
	}
	t.ajustar(func() {
		if t.sel.vista == vistaHormigas {
			t.sel.vista = vistaRoja
		} else {
			t.sel.vista = vistaHormigas
		}
	})
}

func (t *taller) invertirSeleccion() {
	if e := t.editor(); e != nil {
		t.dejar(seleccion.Invertida(e.seleccionada()), "")
	}
}

// mandosDeAfinar son los que tienen sentido en esa máscara.
func mandosDeAfinar(k model.Mascara) []mandoDeCapa {
	return slices.DeleteFunc(slices.Clone(catalogo().Afinar), func(m mandoDeCapa) bool {
		switch m.P {
		case "suavizado": // cada trazo tiene ya su dureza
			return k.Tipo == model.MascaraPincel
		case "redondo":
			return k.Params["crecer"] == 0 && k.Params["contorno"] == 0
		case "alineacion":
			return k.Params["contorno"] == 0
		}
		return false
	})
}

// ---- Las herramientas ----

func (t *taller) mandosDeSeleccionar(v Vista, d Editor, que string) (mandos []fyne.CanvasObject) {
	c, op := catalogo().Seleccion, &t.sel.op
	poner := func(o ...fyne.CanvasObject) { mandos = append(mandos, o...) }
	conBorde := que != herramientaBrocha || op.brocha == brochaSeleccionar
	if conBorde {
		rotulos, elegido := make([]string, len(c.Modos)), 0
		for i, m := range c.Modos {
			rotulos[i] = v.Traduce(m.Rotulo)
			if seleccion.Modo(m.ID) == op.modo {
				elegido = i
			}
		}
		s := ui.NuevoSegmentado(v.Traduce("editor.maskOperation"), rotulos, func(i int) { t.ajustar(func() { op.modo = seleccion.Modo(c.Modos[i].ID) }) })
		s.Iconos, s.SoloIcono, s.Elegida = iconosDeModo, true, elegido
		poner(enFlujo(0, s))
	}
	una := func(rotulo string, de []conRotulo, donde *string) {
		poner(listaDe(v, d, rotulo, de, *donde, func(id string) {
			t.ajustar(func() {
				t.soltarLazo() // uno a medias no sigue de otra manera
				*donde = id
			})
		}))
	}
	siONo := func(rotulo string, donde *bool) fyne.CanvasObject {
		b := opcionDelEditor(rotulo, *donde, d.apagado(), func() { t.ajustar(func() { *donde = !*donde }) })
		b.Debajo = "bg-subtle"
		return b
	}
	parte := func(id, rotulo string, limites [2]float64, neutro float64, donde *float64) {
		poner(t.deslizador(v, d, deSeleccion+id, v.Traduce(rotulo),
			escalaDe{limites: limites, paso: 0.01, neutro: neutro, valor: *donde, formato: "porciento"},
			func(x float64) { t.ajustar(func() { *donde = redondeado(x) }) }))
	}
	switch que {
	case herramientaMarco:
		una("editor.shape", c.Marcos, &op.forma)
		if op.forma == marcoRectangulo || op.forma == marcoElipse {
			poner(enFlujo(tema.Espacio(1), siONo("1:1", &op.cuadrada), siONo(v.Traduce("editor.fromCenter"), &op.centrada)))
		}
	case herramientaLazo:
		una("editor.mode", c.Lazos, &op.lazo)
	case herramientaVarita:
		parte("tolerancia", "editor.tolerance", [2]float64{toleranciaMinima, toleranciaMaxima}, 0.12, &op.tolerancia)
		poner(enFlujo(0, siONo(v.Traduce("editor.contiguous"), &op.unida)))
		if !op.unida {
			poner(lista(v, d, v.Traduce("editor.colorModel"), rotulosDe(v, c.Modelos), op.modelo, func(i int) { t.ajustar(func() { op.modelo = i }) }))
		}
	case herramientaBrocha:
		una("editor.mode", c.Brochas, &op.brocha)
		if op.brocha == brochaSeleccionar {
			poner(enFlujo(0, siONo(v.Traduce("editor.snapEdges"), &op.bordes)))
		}
		poner(t.mandoDeTamanyo(v, d))
	case herramientaObjeto:
		b := ui.NuevoBoton(v.Traduce("editor.selSubject"), t.alSujeto).Con(ui.Secundario, ui.TallaSM)
		b.Inerte = d.apagado()
		poner(enFlujo(0, b))
	}
	if conBorde {
		parte("difuminado", "editor.softness", [2]float64{0, 1}, 0, &op.difuminado)
	}
	return mandos
}

// botonDeSeleccionar abre lo que se puede coger de una vez.
func (t *taller) botonDeSeleccionar(v Vista, d Editor) *ui.Boton {
	poner := func(k model.Mascara) func() { return func() { t.ponerEnLaSeleccion(k, t.sel.op.modo) } }
	uno := func(clave string, vale bool, al func()) *ui.ElementoMenu {
		m := ui.NuevoElementoMenu(v.Traduce(clave), iconos.Ninguno, al)
		m.Inerte = !vale
		return m
	}
	return t.conMenu(d, v.Traduce("editor.select"), func() []fyne.CanvasObject {
		grupos := [][]fyne.CanvasObject{{
			uno("editor.selAll", true, func() { t.seleccionar(seleccion.Toda(), "") }),
			uno("editor.selAgain", t.sePuedeVolver(), t.volverASeleccionar),
			uno("editor.selSubject", true, t.alSujeto),
		}}
		if capa := d.laCapa(capasDe(d.Receta)); capa != nil && capa.EsCapa() {
			grupo := []fyne.CanvasObject{rotuloDeMenu(v, "editor.selLayer")}
			if capa.EsContenido() {
				// Sin su máscara: una silueta dentro de otra gasta hondura para nada.
				grupo = append(grupo,
					uno("editor.selLayerShape", true, poner(siluetaDe(*capa, 0))),
					uno("editor.selLayerLight", true, poner(siluetaDe(*capa, 1))))
			}
			grupos = append(grupos, append(grupo, uno("editor.mask", capa.Mascara != nil, func() { poner(*capa.Mascara)() })))
		}
		for _, g := range catalogo().Seleccion.DeUnaVez {
			grupo := []fyne.CanvasObject{rotuloDeMenu(v, g.Rotulo)}
			for _, o := range g.Opciones {
				grupo = append(grupo, uno(o.Rotulo, true, poner(o.Mascara)))
			}
			grupos = append(grupos, grupo)
		}
		return gruposConFilete(grupos...)
	})
}

// siluetaDe es lo que ocupa una capa; con luz, tanto como brille.
func siluetaDe(capa api.PasoReceta, luz float64) model.Mascara {
	return model.Mascara{Tipo: model.MascaraSilueta, Params: map[string]float64{"luz": luz}, Pasos: []api.PasoReceta{capa}}
}

// conMenu es un botón que abre un menú, con su galón.
func (t *taller) conMenu(d Editor, rotulo string, elems func() []fyne.CanvasObject) *ui.Boton {
	var b *ui.Boton
	b = ui.NuevoBoton(rotulo, func() { mostrarMenu(rotulo, b, elems()) }).Con(ui.Secundario, ui.TallaSM)
	b.IconoDetras, b.Inerte = iconos.ChevronAbajo, d.apagado()
	return b
}

// botonDeMascara pone lo seleccionado de máscara de la capa elegida, o junto con la que tenga; nil
// si no hay ninguna a la que ponérselo.
func (t *taller) botonDeMascara(v Vista, d Editor, k *model.Mascara) *ui.Boton {
	capa := d.laCapa(capasDe(d.Receta))
	if capa == nil || !capa.EsCapa() || capa.Bloqueo {
		return nil
	}
	return t.conMenu(d, v.Traduce("editor.selToMask"), func() []fyne.CanvasObject {
		return t.modosDeJuntar(v, capa.Mascara != nil, func(modo seleccion.Modo) {
			e := t.editor()
			if e == nil || e.elegida() == nil {
				return
			}
			nueva := e.elegida().Clonar()
			nueva.Mascara = seleccion.Junta(nueva.Mascara, seleccion.ComoMascara(*k), modo)
			r := model.Receta(e.receta).Clonar()
			if r.Pasos = append(r.Pasos, nueva); r.Valida() != nil {
				t.avisar("editor.tooManyPoints")
				return
			}
			t.conCapa("", func(p *api.PasoReceta) { p.Mascara = nueva.Mascara })
		})
	})
}

// modosDeJuntar son los cuatro; sin nada con que juntarlo, solo vale ponerlo en su lugar.
func (t *taller) modosDeJuntar(v Vista, hay bool, al func(seleccion.Modo)) []fyne.CanvasObject {
	elems := make([]fyne.CanvasObject, len(iconosDeModo))
	for i, m := range catalogo().Seleccion.Modos {
		una := ui.NuevoElementoMenu(v.Traduce(m.Rotulo), iconosDeModo[i], func() { al(seleccion.Modo(m.ID)) })
		una.Inerte = i > 0 && !hay
		elems[i] = una
	}
	return elems
}

// ---- Las guardadas ----

func (t *taller) guardadas(v Vista, d Editor) fyne.CanvasObject {
	hay := d.Receta.Selecciones
	return t.grupo(v, "editor.selSaved", len(hay) > 0, func() (objs []fyne.CanvasObject) {
		filas := make([]ui.Bloque, 0, len(hay))
		for _, s := range hay {
			filas = append(filas, ui.Bloque{Obj: t.guardada(v, d, s), Margen: tema.Espacio(1)})
		}
		if len(filas) > 0 {
			objs = append(objs, ui.PilaBloques(filas...))
		}
		guardar := ui.NuevoBoton(v.Traduce("editor.selSave"), t.guardarSeleccion).Con(ui.Secundario, ui.TallaSM)
		guardar.Inerte = d.apagado() || d.Receta.Seleccion == nil
		return append(objs, enFlujo(tema.Espacio(2), guardar, fantasma(d, v.Traduce("editor.selImport"), t.traerSeleccion)))
	})
}

func (t *taller) guardada(v Vista, d Editor, s model.Seleccion) fyne.CanvasObject {
	nombre := NuevoBotonEditor(s.Nombre, func() { t.ponerEnLaSeleccion(s.Mascara, t.sel.op.modo) })
	nombre.dePlano(v, iconos.Ninguno)
	nombre.Nombre, nombre.Inerte = v.Traduce("editor.selLoad", i18n.Vars{"name": s.Nombre}), d.apagado()
	var mas *ui.BotonIcono
	mas = botonChico(iconos.Puntos, v.Traduce("editor.selMore", i18n.Vars{"name": s.Nombre}), func() {
		quitar := ui.NuevoElementoMenu(v.Traduce("editor.selDelete"), iconos.Papelera, func() {
			t.conGuardadas(func(r model.Receta) model.Receta { return seleccion.SinGuardada(r, s.Nombre) })
		})
		quitar.Peligro = true
		mostrarMenu(s.Nombre, mas, append(
			t.modosDeJuntar(v, true, func(modo seleccion.Modo) { t.ponerEnLaSeleccion(s.Mascara, modo) }),
			ui.NuevoElementoMenu(v.Traduce("editor.layerRename"), iconos.Lapiz, func() { t.renombrarSeleccion(s.Nombre) }),
			ui.NuevoElementoMenu(v.Traduce("editor.selExport"), iconos.Descargar, func() { t.sacarSeleccion(s) }),
			quitar))
	})
	mas.Inerte = d.apagado()
	return t.renglon(v, false, nil, nombre, mas)
}

// pedirNombre pregunta cómo se llama una selección; vacío es que no.
func (t *taller) pedirNombre(titulo, valor string, al func(string)) {
	t.pedirNombreDe(titulo, "editor.selName", valor, al)
}

func (t *taller) pedirNombreDe(titulo, mensaje, valor string, al func(string)) {
	v, e := t.a.v, t.a.ed
	t.a.preguntar(v.Traduce(titulo), v.Traduce(mensaje), v.Traduce("ui.save"), valor, func(s string) {
		if s = letreroLimpio(s); s != "" && t.a.ed == e {
			al(s)
		}
	})
}

func (t *taller) guardarSeleccion() {
	if e := t.editor(); e == nil || e.seleccionada() == nil {
		return
	}
	t.pedirNombre("editor.selSave", "", func(nombre string) {
		if k := t.a.ed.seleccionada(); k != nil {
			t.pliegue["editor.selSaved"] = true
			t.conGuardadas(func(r model.Receta) model.Receta { return seleccion.Guardada(r, nombre, *k) })
		}
	})
}

func (t *taller) renombrarSeleccion(de string) {
	t.pedirNombre("editor.layerRename", de, func(a string) {
		t.conGuardadas(func(r model.Receta) model.Receta { return seleccion.Renombrada(r, de, a) })
	})
}

// escribirComo pregunta dónde dejar un fichero y lo deja, en variable para las pruebas.
var escribirComo = ficheros.EscribirComo

// sacarSeleccion la deja en un fichero, para otra foto.
func (t *taller) sacarSeleccion(s model.Seleccion) {
	datos, err := seleccion.EnFichero(s.Nombre, s.Mascara)
	if err != nil {
		slog.Error("photos: la selección no se puede escribir", "error", err)
		return
	}
	t.aUnFichero(t.a.v.Traduce("editor.selExport"), s.Nombre, datos)
}

// aUnFichero pregunta dónde dejar algo del editor, en JSON.
func (t *taller) aUnFichero(titulo, nombre string, datos []byte) {
	go func() {
		if _, err := escribirComo(titulo, nombre+".json", datos, "json"); err != nil {
			slog.Warn("photos: no se ha podido guardar en un fichero", "error", err)
			fyne.Do(func() {
				if t.a.ed != nil {
					t.avisar("editor.saveFailed")
				}
			})
		}
	}()
}

// maxFicheroDeSeleccion es de sobra: a la receta le caben dos mil puntos.
const maxFicheroDeSeleccion = 1 << 20

// traerSeleccion pone la de un fichero.
func (t *taller) traerSeleccion() {
	t.delFichero(func(ruta string) func() {
		var k *model.Mascara
		if datos, vale := leerHasta(ruta, maxFicheroDeSeleccion); vale {
			k = seleccion.DeFichero(datos)
		}
		return func() {
			if k == nil {
				t.avisar("editor.selBad")
				return
			}
			t.a.ed.aviso = ""
			t.ponerEnLaSeleccion(*k, t.sel.op.modo)
		}
	})
}

// delFichero abre el selector del sistema y lee lo que se elija fuera del hilo de la interfaz; lo
// que devuelve `leer` corre en él.
func (t *taller) delFichero(leer func(ruta string) (acabar func())) {
	elegir := t.a.ElegirDelEditor
	if elegir == nil {
		elegir = ficheros.Elegir
	}
	e := t.a.ed
	go func() {
		rutas, err := elegir()
		if err != nil {
			slog.Warn("photos: el selector de ficheros ha fallado", "error", err)
			return
		}
		if len(rutas) == 0 {
			return
		}
		acabar := leer(rutas[0])
		fyne.Do(func() {
			if t.a.ed == e && t.editor() != nil {
				acabar()
			}
		})
	}()
}

// leerHasta lee un fichero entero; false si no se puede o mide más que el tope.
func leerHasta(ruta string, tope int64) ([]byte, bool) {
	f, err := os.Open(ruta) //nolint:gosec // G304: la ruta la acaba de elegir la persona en el selector del sistema.
	if err != nil {
		return nil, false
	}
	defer func() { _ = f.Close() }()
	datos, err := io.ReadAll(io.LimitReader(f, tope+1))
	return datos, err == nil && int64(len(datos)) <= tope
}

// ---- Las piezas ----

// cajaDeHerramienta es el recuadro de la que está puesta: su nombre, cómo se usa y sus mandos.
func cajaDeHerramienta(v Vista, rotulo, pista string, mandos []fyne.CanvasObject) fyne.CanvasObject {
	bloques := make([]ui.Bloque, 0, 2+len(mandos))
	bloques = append(bloques,
		ui.Bloque{Obj: ParrafoEn(v.Traduce(rotulo), tema.TextoSM, ui.SemiNegrita, "text", v.Variante), Margen: tema.Espacio(1)},
		bloqueLargo(ui.NuevoParrafo(v.Traduce(pista), tema.TextoXS, ui.Normal, "text-muted", v.Variante), tema.Espacio(3)))
	for _, o := range mandos {
		bloques = append(bloques, ui.Bloque{Obj: o, Margen: tema.Espacio(3)})
	}
	bloques[len(bloques)-1].Margen = 0
	return enCaja(v, bloques...)
}

// enCaja son unos bloques en un recuadro del panel.
func enCaja(v Vista, bloques ...ui.Bloque) fyne.CanvasObject {
	margen := tema.Espacio(3)
	return recuadro(v, "bg-subtle", "", tema.RadioMD, ui.Margen{Izq: margen, Der: margen, Arr: margen, Abj: margen}, ui.PilaBloques(bloques...))
}

// mandoDeTamanyo es el del pincel.
func (t *taller) mandoDeTamanyo(v Vista, d Editor) fyne.CanvasObject {
	// En cuadrado: entre un punto y media foto hay tres órdenes de magnitud.
	id, tope := "radio", 0.45
	if t.puesta == herramientaDedo { // el recorrido no se puede cambiar: es otro deslizador
		id, tope = "radio:dedo", math.Sqrt(model.MaxRadioDedo)
	}
	return t.deslizador(v, d, id, v.Traduce("editor.size"),
		escalaDe{limites: [2]float64{0.04, tope}, paso: 0.005, neutro: math.Sqrt(0.03), valor: math.Sqrt(t.suRadio()), texto: escribir(v.T.Locale(), t.suRadio(), "porciento")},
		func(x float64) { t.ajustar(func() { t.radio = redondeado(x * x) }) })
}

// pistaDeSeleccion es, en los ajustes, que no se quedan en lo seleccionado: para eso están las
// capas.
func pistaDeSeleccion(v Vista, d Editor) fyne.CanvasObject {
	return enCaja(v,
		bloqueLargo(ui.NuevoParrafo(v.Traduce("editor.selAdjustHint"), tema.TextoXS, ui.Normal, "text-muted", v.Variante), tema.Espacio(1)),
		ui.Bloque{Obj: container.NewHBox(fantasma(d, v.Traduce("editor.tabSelection"), func() {
			if d.AlPestana != nil {
				d.AlPestana(pestanaDeSeleccion)
			}
		}))})
}
