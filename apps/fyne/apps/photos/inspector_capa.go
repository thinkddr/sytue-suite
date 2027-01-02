// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"cmp"
	"fmt"
	"image/color"
	"maps"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/deformar"
	caja "git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
)

// # Los mandos de la capa elegida
//
// Los suyos, su fusión, su máscara y sus efectos (`InspectorDeCapa.tsx`). Qué mandos tiene cada
// cosa lo dice el catálogo (catalogo.go); aquí solo se dibujan.

// mandosDeAlgo es de qué son unos mandos: los parámetros de una capa, un efecto o una máscara.
type mandosDeAlgo struct {
	// id distingue los de cada cosa: varias tienen un «radio».
	id     string
	params map[string]float64
	// siFalta es lo que vale el que no se lleva; de los demás, cero.
	siFalta map[string]float64
	paradas []float64
	al      func(params map[string]float64, clave string)
	// alDegradado cambia los colores, y otros hace los que no son de un parámetro.
	alDegradado func(paradas []parada, m mandoDeCapa, clave string)
	otros       func(m mandoDeCapa) fyne.CanvasObject

	// Lo de una forma (mandos_figura.go): los colores de su línea, a qué vuelve un parámetro con dos toques,
	// cómo se escribe una parte del lado largo del marco, y si está puesta una acción y lo que hace.
	paradasLinea []float64
	neutro       func(p string) float64
	enLargo      func(x float64) string
	puesta       func(a accionDeMando) bool
	alAccion     func(a accionDeMando)
}

func (de mandosDeAlgo) valor(p string) float64 {
	if x, hay := de.params[p]; hay {
		return x
	}
	return de.siFalta[p]
}

// dichoDeMando es su rótulo, con de qué es si él solo no lo dice.
func dichoDeMando(v Vista, m mandoDeCapa) string {
	dicho := v.Traduce(m.Rotulo)
	if m.De != "" {
		dicho = v.Traduce(m.De) + ": " + dicho
	}
	if m.N > 0 {
		dicho += " " + strconv.Itoa(m.N)
	}
	return dicho
}

// mandos son los de una lista del catálogo.
func (t *taller) mandos(v Vista, d Editor, lista []mandoDeCapa, de mandosDeAlgo) []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, len(lista))
	for i, m := range lista {
		objs[i] = t.mandoDe(v, d, m, de)
	}
	return objs
}

func (t *taller) mandoDe(v Vista, d Editor, m mandoDeCapa, de mandosDeAlgo) fyne.CanvasObject {
	id, rotulo := deCapa+de.id, dichoDeMando(v, m)
	switch m.Que {
	case mandoDeslizador:
		return t.deslizador(v, d, id+m.P+m.Medida, rotulo, de.escala(m), func(x float64) { de.al(trazado.Medido(de.params, m.P, m.Medida, x), m.P) })
	case mandoLista:
		valor, hay := de.params[m.P]
		if !hay {
			valor = max(float64(m.Desde), de.siFalta[m.P])
		}
		return lista(v, d, rotulo, rotulosDe(v, m.Opciones), int(valor)-m.Desde, func(i int) {
			de.al(map[string]float64{m.P: float64(i + m.Desde)}, m.P)
		})
	case mandoInterruptor:
		puesto := de.valor(m.P) != 0
		return enFlujo(0, opcionDelEditor(rotulo, puesto, d.apagado(), func() {
			nuevo := 1.0
			if puesto {
				nuevo = 0
			}
			de.al(map[string]float64{m.P: nuevo}, m.P)
		}))
	case mandoColor:
		q := m.Tres
		return t.colores(v, d, id+q[0], rotulo, [3]float64{de.valor(q[0]), de.valor(q[1]), de.valor(q[2])}, func(c [3]float64) {
			de.al(map[string]float64{q[0]: c[0], q[1]: c[1], q[2]: c[2]}, q[0])
		})
	case mandoDegradado:
		suyas := de.paradas
		if m.Cual == trazado.ParadasDeLinea {
			suyas = de.paradasLinea
		}
		return t.degradado(v, d, id+"degradado"+m.Cual, paradasDe(de.params, suyas, m.Colores), m.Colores, func(paradas []parada, clave string) {
			de.alDegradado(paradas, m, clave)
		})
	case mandoAcciones:
		return accionesDe(v, d, m, de)
	}
	return de.otros(m)
}

// escala es el recorrido de uno, y a qué vuelve.
func (de mandosDeAlgo) escala(m mandoDeCapa) escalaDe {
	r := escalaDe{limites: m.Limites, neutro: max(0, m.Limites[0]), valor: de.valor(m.P), formato: m.Formato}
	switch {
	case m.Medida != "":
		r.valor = trazado.Medir(de.params, m.P, m.Medida)
	case m.P == "gamma":
		r.neutro = 1
	case de.neutro != nil:
		r.neutro = acotado(de.neutro(m.P), m.Limites[0], m.Limites[1])
	case de.siFalta[m.P] != 0:
		r.neutro = de.siFalta[m.P]
	}
	if m.Formato == "entero" || m.Formato == "grados" {
		r.paso = 1
	}
	if m.Formato == "largo" && de.enLargo != nil {
		r.texto = de.enLargo(r.valor)
	}
	return r
}

// accionesDe son unos botones que cambian varias cosas de una vez.
func accionesDe(v Vista, d Editor, m mandoDeCapa, de mandosDeAlgo) fyne.CanvasObject {
	var objs []fyne.CanvasObject
	if m.Rotulo != "" {
		objs = append(objs, ParrafoEn(v.Traduce(m.Rotulo), tema.TextoSM, ui.Normal, "text", v.Variante))
	}
	for _, a := range m.Acciones {
		al := func() { de.alAccion(a) }
		if m.Elegible {
			objs = append(objs, opcionDelEditor(v.Traduce(a.Rotulo), de.puesta(a), d.apagado(), al))
			continue
		}
		b := ui.NuevoBoton(v.Traduce(a.Rotulo), al).Con(ui.Secundario, ui.TallaSM)
		b.Inerte = d.apagado()
		objs = append(objs, b)
	}
	return enFlujo(tema.Espacio(1), objs...)
}

// degradado es la barra de colores y, debajo, el que se retoca.
func (t *taller) degradado(v Vista, d Editor, id string, paradas []parada, colores int, al func([]parada, string)) fyne.CanvasObject {
	g := vivo(t, id, func() *Degradado { return NuevoDegradado(paradas) })
	g.Inerte = d.apagado()
	g.Rotulo = func(i int, en float64) string {
		return v.Traduce("editor.gradientStop", i18n.Vars{"index": i + 1}) + ": " + escribir(v.T.Locale(), en, "porciento")
	}
	g.AlCambiar = func(paradas []parada, clave string) {
		t.deprisa(g.Arrastrando())
		al(paradas, clave)
	}
	g.AlElegir = func(int) {
		if t.gesto == nil && !g.Arrastrando() {
			t.ajustar(func() {})
		}
	}
	g.AlSoltar = func() {
		t.deprisa(false)
		t.ajustar(func() {})
	}
	g.Poner(paradas)
	i, p := g.Elegida, paradas[g.Elegida]
	con := func(p parada, clave string) {
		nuevas := slices.Clone(paradas)
		nuevas[i] = p
		al(nuevas, fmt.Sprint(clave, i))
	}
	bloques := []ui.Bloque{
		{Obj: g, Margen: tema.Espacio(1)},
		bloqueLargo(ui.NuevoParrafo(v.Traduce("editor.gradientHint"), tema.TextoXS, ui.Normal, "text-muted", v.Variante), tema.Espacio(2)),
		{Obj: t.colores(v, d, id+"color", v.Traduce("editor.color"), [3]float64{p[1], p[2], p[3]}, func(c [3]float64) {
			con(parada{p[0], c[0], c[1], c[2], p[4]}, "color")
		})},
	}
	if colores < 3 { // un mapa de degradado tiñe la foto: sus colores no son transparentes
		bloques[2].Margen = tema.Espacio(2)
		bloques = append(bloques, ui.Bloque{Obj: t.deslizador(v, d, id+"opacidad", v.Traduce("editor.opacity"),
			escalaDe{limites: [2]float64{0, 1}, neutro: 1, valor: p[4], formato: "porciento"},
			func(x float64) { con(parada{p[0], p[1], p[2], p[3], redondeado(x)}, "opacidad") })})
	}
	return ui.PilaBloques(bloques...)
}

// curvaDe es una curva suya, con su título si no es la única de lo que se retoca.
type curvaDe struct {
	id, titulo string
	// plana es la que no hace nada, y la que se enseña si no hay ninguna.
	puntos, plana []float64
	recta         bool
}

var (
	curvaPlana = []float64{0, 0, 1, 1}
	curvaLlena = []float64{0, 1, 1, 1}
)

// curva deja los puntos en `al`, o nil si es la que no hace nada.
func (t *taller) curva(v Vista, d Editor, de curvaDe, al func(puntos []float64, clave string)) fyne.CanvasObject {
	puntos := de.puntos
	if len(puntos) == 0 {
		puntos = de.plana
	}
	c := vivo(t, deCapa+de.id, func() *CurvaEditable { return NuevaCurvaEditable(puntos) })
	c.Inerte, c.Recta = d.apagado(), de.recta
	c.Rotulo = func(i int, x, y float64) string {
		return fmt.Sprintf("%s: %.0f, %.0f", v.Traduce("editor.curvePoint", i18n.Vars{"index": i + 1}), 100*x, 100*y)
	}
	c.AlCambiar = func(puntos []float64, clave string) {
		t.deprisa(c.Arrastrando())
		if slices.Equal(puntos, de.plana) {
			puntos = nil
		}
		al(puntos, cmp.Or(clave, de.id))
	}
	c.AlSoltar = func() { t.deprisa(false) }
	c.Poner(puntos)
	var bloques []ui.Bloque
	if de.titulo != "" {
		bloques = append(bloques, ui.Bloque{Obj: ParrafoEn(v.Traduce(de.titulo), tema.TextoSM, ui.Normal, "text", v.Variante), Margen: tema.Espacio(1)})
	}
	return ui.PilaBloques(append(bloques, ui.Bloque{Obj: c, Margen: tema.Espacio(1)},
		bloqueLargo(ui.NuevoParrafo(v.Traduce("editor.curveHint"), tema.TextoXS, ui.Normal, "text-muted", v.Variante), 0))...)
}

// texto es donde se escribe, y con qué letra.
func (t *taller) texto(v Vista, d Editor, capa api.PasoReceta) fyne.CanvasObject {
	campo := t.escrito(capa, func() *AreaFicha {
		a := NuevaAreaFicha("", tema.TextoSM, 2, tema.Espacio(3), tema.Espacio(2), tema.RadioMD, "surface")
		a.Rotulo = v.Traduce("editor.text")
		t.porEnfocar = a // lo siguiente que se teclee ya es el texto, y no el atajo de otra herramienta
		return a
	})
	return ui.PilaBloques(ui.Bloque{Obj: campo, Margen: tema.Espacio(3)},
		ui.Bloque{Obj: lista(v, d, v.Traduce("editor.font"), catalogo().Letras, int(capa.Params["fuente"]), func(i int) {
			t.conCapa("fuente", func(p *api.PasoReceta) { *p = conParams(*p, map[string]float64{"fuente": float64(i)}) })
		})})
}

// escrito es el campo del texto o de la fórmula de la capa.
func (t *taller) escrito(capa api.PasoReceta, crear func() *AreaFicha) *AreaFicha {
	campo := vivo(t, deCapa+"texto", crear)
	campo.AlCambiar = nil
	if textoLimpio(campo.Texto()) != capa.Texto {
		campo.PonerTexto(capa.Texto)
	}
	campo.AlCambiar = func(s string) {
		t.conCapa("texto", func(p *api.PasoReceta) {
			p.Texto = textoLimpio(s)
			if p.Tipo == model.PasoAplicar && strings.TrimSpace(s) == "" {
				p.Texto = "" // sin fórmula, la foto se pone tal cual
			}
		})
	}
	return campo
}

// enfocarTexto lleva el foco al campo del texto que se acaba de elegir, con lo que diga
// seleccionado.
func (t *taller) enfocarTexto() {
	a := t.porEnfocar
	if t.porEnfocar = nil; a == nil || t.a.w == nil {
		return
	}
	t.a.w.Canvas().Focus(a.Editor)
	a.Editor.TypedShortcut(&fyne.ShortcutSelectAll{})
}

// mandosDe son los de la capa elegida, de arriba abajo.
func (t *taller) mandosDe(v Vista, d Editor, capa api.PasoReceta) (bloques []ui.Bloque) {
	poner := func(objs ...fyne.CanvasObject) {
		for _, o := range objs {
			bloques = append(bloques, ui.Bloque{Obj: o, Margen: tema.Espacio(3)})
		}
	}
	if t.enCompuesta(d) {
		poner(t.deUnaCompuesta(v, d, capa)...)
		return bloques
	}
	c := catalogo()
	suyos := mandosDeAlgo{
		params: capa.Params, siFalta: c.DeOficio, paradas: capa.Paradas,
		al: func(nuevos map[string]float64, clave string) {
			t.conCapa(clave, func(p *api.PasoReceta) {
				if modo, otra := nuevos["modo"]; otra && p.Tipo == model.PasoProyeccion {
					*p = deformar.ConModo(*p, modo)
				} else {
					*p = conParams(*p, nuevos)
				}
			})
		},
		alDegradado: func(paradas []parada, m mandoDeCapa, clave string) {
			t.conCapa(clave, func(p *api.PasoReceta) { p.Params, p.Paradas = conParadas(p.Params, paradas, m.Colores) })
		},
		otros: func(m mandoDeCapa) fyne.CanvasObject { return t.mandoDeFiltro(v, d, capa, m) },
	}
	if capa.Tipo == model.PasoTrazado {
		poner(t.mandosDeFigura(v, d, capa, true, false, t.conCapa)...)
	} else {
		poner(t.mandos(v, d, mandosDeUnaCapa(capa), t.losDeLaPieza(capa, suyos))...)
	}
	_, borde := capa.Params["borde"]
	if _, sombra := capa.Params["sombra"]; borde || sombra {
		poner(t.losDeAntes(v, d, suyos)...)
	}
	if capa.Tipo == model.PasoCorregir || capa.Tipo == model.PasoRellenar {
		b := ui.NuevoBoton(v.Traduce("editor.healAgain"), t.otroOrigen).Con(ui.Secundario, ui.TallaSM)
		b.Inerte = d.apagado()
		poner(enFlujo(0, b))
	}
	if capa.Tipo != model.PasoLicuar { // licuar a medias es lo mismo que licuar con menos fuerza
		poner(t.mandoDe(v, d, opacidadDeCapa, suyos))
	}
	if !capa.EsCapa() {
		if copiaDeSitio(capa.Tipo) {
			poner(t.mezcla(v, d, capa))
		}
		return bloques
	}
	if capa.EsContenido() {
		poner(t.mandoDe(v, d, c.Interior, suyos))
	}
	poner(t.mezcla(v, d, capa), t.canales(v, d, capa))
	poner(t.mandosDeMascara(v, d, capa)...)
	if capa.EsContenido() {
		poner(t.efectos(v, d, capa))
	}
	poner(t.fusion(v, d, capa))
	return bloques
}

// losDeLaPieza son los mismos, contados en una copia por lo que se ve de ella: se gira y se estira a
// su alrededor.
func (t *taller) losDeLaPieza(capa api.PasoReceta, suyos mandosDeAlgo) mandosDeAlgo {
	if capa.Tipo != model.PasoCopia || t.a == nil || t.a.ed == nil || t.a.ed.original == nil {
		return suyos
	}
	z, hay := t.piezaDe(capa)
	if !hay {
		return suyos
	}
	w, h := t.a.ed.medidas()
	suyos.params = caja.APieza(capa.Params, w, h, z)
	suyos.al = func(nuevos map[string]float64, clave string) {
		t.conCapa(clave, func(p *api.PasoReceta) {
			conPieza(p, w, h, z, func(q map[string]float64) map[string]float64 {
				maps.Copy(q, nuevos)
				return q
			})
		})
	}
	return suyos
}

// losDeAntes son el contorno y la sombra de cuando no había efectos: solo donde ya están.
func (t *taller) losDeAntes(v Vista, d Editor, suyos mandosDeAlgo) (grupos []fyne.CanvasObject) {
	al := suyos.al
	for _, g := range catalogo().Efectos {
		suyos.id = g.Rotulo + ":"
		suyos.al = func(nuevos map[string]float64, clave string) {
			if _, sombra := nuevos["sombra"]; sombra {
				if _, tiene := suyos.params["sombra"]; !tiene {
					maps.Copy(nuevos, catalogo().Sombra)
				}
			}
			al(nuevos, clave)
		}
		grupos = append(grupos, t.grupo(v, g.Rotulo, false, func() []fyne.CanvasObject { return t.mandos(v, d, g.Mandos, suyos) }))
	}
	return grupos
}

// grupo es uno que se pliega. `abierto` es como está hasta que se toca.
func (t *taller) grupo(v Vista, rotulo string, abierto bool, dentro func() []fyne.CanvasObject) fyne.CanvasObject {
	return t.grupoDicho(v, rotulo, v.Traduce(rotulo), abierto, dentro)
}

// grupoDicho es uno cuya cabecera dice algo más que su nombre.
func (t *taller) grupoDicho(v Vista, clave, dicho string, abierto bool, dentro func() []fyne.CanvasObject) fyne.CanvasObject {
	if x, hay := t.pliegue[clave]; hay {
		abierto = x
	}
	var cuerpo []ui.Bloque
	if abierto {
		for _, o := range dentro() {
			cuerpo = append(cuerpo, ui.Bloque{Margen: tema.Espacio(3), Obj: o})
		}
	}
	return grupoPlegable(v, dicho, !abierto, func() { t.ajustar(func() { t.pliegue[clave] = !abierto }) }, cuerpo)
}

// listaDe es una lista del catálogo por su id; vacío o desconocido es el primero.
func listaDe(v Vista, d Editor, rotulo string, de []conRotulo, puesto string, al func(id string)) fyne.CanvasObject {
	rotulos, elegida := make([]string, len(de)), 0
	for i, x := range de {
		rotulos[i] = v.Traduce(x.Rotulo)
		if x.ID == puesto {
			elegida = i
		}
	}
	return lista(v, d, v.Traduce(rotulo), rotulos, elegida, func(i int) { al(de[i].ID) })
}

// mezcla es cómo se funde la capa. Sin decirlo, un grupo deja pasar; con «Normal», se compone
// aparte.
func (t *taller) mezcla(v Vista, d Editor, capa api.PasoReceta) fyne.CanvasObject {
	modos, grupo := catalogo().Mezclas, capa.Tipo == model.PasoGrupo
	if !capa.EsCapa() { // el retoque no puede hacer agujeros en la foto
		modos = slices.DeleteFunc(slices.Clone(modos), func(m conRotulo) bool { return m.ID == mezclaBorrar })
	}
	if grupo {
		modos = append([]conRotulo{{Rotulo: "editor.blendPassThrough"}}, modos...)
	}
	return listaDe(v, d, "editor.blend", modos, capa.Mezcla, func(id string) {
		t.conCapa("mezcla", func(p *api.PasoReceta) {
			if p.Mezcla = id; id == model.MezclaNormal && !grupo {
				p.Mezcla = ""
			}
		})
	})
}

// losTres son los canales, y todosLosCanales, sus bits, que es lo mismo que no decir ninguno.
var losTres = [...]string{"editor.red", "editor.green", "editor.blue"}

const todosLosCanales = 7

// canales es en cuáles de los tres se nota la capa. Sin ninguno no se vería: uno se queda.
func (t *taller) canales(v Vista, d Editor, capa api.PasoReceta) fyne.CanvasObject {
	puestos := todosLosCanales
	if n, hay := capa.Params["canales"]; hay {
		puestos = int(n)
	}
	opciones := make([]fyne.CanvasObject, len(losTres))
	for i, rotulo := range losTres {
		nuevos := puestos ^ 1<<i
		opciones[i] = opcionDelEditor(v.Traduce(rotulo), puestos&(1<<i) != 0, d.apagado(), func() {
			if nuevos == 0 {
				return
			}
			t.conCapa("canales", func(p *api.PasoReceta) {
				*p = conParams(*p, map[string]float64{"canales": float64(nuevos)})
				if nuevos == todosLosCanales {
					delete(p.Params, "canales")
				}
			})
		})
	}
	return ui.PilaBloques(
		ui.Bloque{Obj: ParrafoEn(v.Traduce("editor.channels"), tema.TextoSM, ui.Normal, "text", v.Variante), Margen: tema.Espacio(1.5)},
		ui.Bloque{Obj: enFlujo(tema.Espacio(1), opciones...)})
}

// ---- Su máscara ----

// mascarasAMano son las que se pueden poner aquí. La forma de una capa se coge desde la selección:
// hay que decir de cuál.
func mascarasAMano(puesta string) []conRotulo {
	return slices.DeleteFunc(slices.Clone(catalogo().Mascaras), func(m conRotulo) bool {
		return m.ID == model.MascaraSilueta && puesta != model.MascaraSilueta
	})
}

func (t *taller) mandosDeMascara(v Vista, d Editor, capa api.PasoReceta) []fyne.CanvasObject {
	k, tipo := capa.Mascara, ""
	if k != nil {
		tipo = k.Tipo
	}
	mandos := []fyne.CanvasObject{listaDe(v, d, "editor.mask", mascarasAMano(tipo), tipo, t.ponerMascara)}
	if k == nil {
		return mandos
	}
	poner := func(clave string, como func(*model.Mascara)) {
		t.conCapa("mascara-"+clave, func(p *api.PasoReceta) {
			if p.Mascara != nil {
				como(p.Mascara)
			}
		})
	}
	if tipo == model.MascaraCompuesta {
		mandos = append(mandos, t.partes(v, d, k.Partes, poner))
	}
	suya := suParte(&capa, d.parte).Mascara
	opciones := []fyne.CanvasObject{
		opcionDelEditor(v.Traduce("editor.maskInvert"), k.Invertida, d.apagado(), func() {
			t.conCapa("", func(p *api.PasoReceta) { p.Mascara.Invertida = !p.Mascara.Invertida })
		}),
		opcionDelEditor(v.Traduce("editor.maskShow"), t.verMascara, d.apagado(), func() { t.ajustar(func() { t.verMascara = !t.verMascara }) }),
	}
	if suya.Tipo == model.MascaraPincel && t.puesta != herramientaPincel {
		opciones = append(opciones, opcionDelEditor(v.Traduce("editor.maskPaint"), false, d.apagado(), func() { t.usar(herramientaPincel, true) }))
	}
	mandos = append(mandos, enFlujo(tema.Espacio(1), opciones...))
	if i := slices.IndexFunc(catalogo().Mascaras, func(m conRotulo) bool { return m.ID == suya.Tipo }); i >= 0 {
		mandos = append(mandos, t.mandos(v, d, catalogo().Mascaras[i].Mandos, mandosDeAlgo{
			id: fmt.Sprintf("mascara%d:%s:", d.parte, suya.Tipo), params: suya.Params, siFalta: catalogo().DeOficio,
			al: func(nuevos map[string]float64, clave string) {
				t.conActiva("mascara-"+clave, func(p *api.PasoReceta) {
					if p.Mascara != nil {
						*p = conParamsDeMascara(*p, nuevos)
					}
				})
			},
		})...)
	}
	return append(mandos, t.grupo(v, "editor.maskFine", false, func() []fyne.CanvasObject {
		return append(t.mandos(v, d, mandosDeAfinar(*k), mandosDeAlgo{
			id: "afinar:", params: k.Params, siFalta: catalogo().DeOficio,
			al: func(nuevos map[string]float64, clave string) {
				t.conCapa("mascara-"+clave, func(p *api.PasoReceta) {
					if p.Mascara != nil {
						*p = conParamsDeMascara(*p, nuevos)
					}
				})
			},
		}), t.curva(v, d, curvaDe{id: "mascara-curva", puntos: k.Puntos, plana: curvaPlana}, func(puntos []float64, clave string) {
			poner(clave, func(k *model.Mascara) { k.Puntos = puntos })
		}))
	}))
}

// partes son las de una máscara compuesta: cada una se junta con las de arriba.
func (t *taller) partes(v Vista, d Editor, partes []model.Mascara, poner func(string, func(*model.Mascara))) fyne.CanvasObject {
	tipos := catalogo().Mascaras
	rotuloDe := func(tipo string) string {
		return v.Traduce(tipos[max(0, slices.IndexFunc(tipos, func(m conRotulo) bool { return m.ID == tipo }))].Rotulo)
	}
	bloques := make([]ui.Bloque, 0, len(partes)+1)
	for i, k := range partes {
		nombre := fmt.Sprintf("%d. %s", i+1, rotuloDe(k.Tipo))
		una := func(clave string, como func(*model.Mascara)) {
			poner(fmt.Sprint(clave, i), func(k *model.Mascara) {
				if i < len(k.Partes) {
					como(&k.Partes[i])
				}
			})
		}
		boton := NuevoBotonEditor(nombre, func() {
			t.ajustar(func() { t.a.ed.parte = i })
			t.paraLaMascara(k.Tipo)
		})
		boton.dePlano(v, iconos.Ninguno)
		boton.Elegido = i == min(d.parte, len(partes)-1)
		detras := []fyne.CanvasObject{}
		if i > 0 {
			detras = append(detras, t.operacion(v, d, k.Op, func(op string) { una("op", func(k *model.Mascara) { k.Op = op }) }))
		}
		quitar := botonChico(iconos.Papelera, v.Traduce("editor.maskPartDelete", i18n.Vars{"name": nombre}), func() {
			t.a.ed.parte = 0
			poner(fmt.Sprint("quitar", i), func(k *model.Mascara) { k.Partes = slices.Delete(slices.Clone(k.Partes), i, i+1) })
		})
		ver := botonDeVer(v, k.Oculta, nombre, func() { una("oculta", func(k *model.Mascara) { k.Oculta = !k.Oculta }) })
		ver.Inerte, quitar.Inerte = d.apagado(), d.apagado()
		bloques = append(bloques, ui.Bloque{Margen: tema.Espacio(1), Obj: t.renglon(v, boton.Elegido, ver, boton, append(detras, quitar)...)})
	}
	if len(partes) < model.MaxPartes {
		rotulo := v.Traduce("editor.maskPartAdd")
		bloques = append(bloques, ui.Bloque{Obj: enFlujo(0, t.anyadirCon(d, rotulo, func() (opciones []fyne.CanvasObject) {
			for _, m := range mascarasAMano("")[1:] {
				if m.ID == model.MascaraCompuesta {
					continue
				}
				opciones = append(opciones, ui.NuevoElementoMenu(v.Traduce(m.Rotulo), iconos.Ninguno, func() {
					if t.editor() == nil {
						return
					}
					nueva := t.mascaraNueva(m.ID)
					t.a.ed.parte = len(partes)
					poner(fmt.Sprint("parte", len(partes)), func(k *model.Mascara) { k.Partes = append(slices.Clone(k.Partes), *nueva) })
					t.paraLaMascara(m.ID)
				}))
			}
			return opciones
		}))})
	}
	return ui.PilaBloques(bloques...)
}

// renglon es una parte de una máscara, un efecto o una luz: el ojo, si se puede apagar, su
// nombre y lo que se le hace.
func (t *taller) renglon(v Vista, elegido bool, ver, nombre fyne.CanvasObject, detras ...fyne.CanvasObject) fyne.CanvasObject {
	fondo := canvas.NewRectangle(color.Transparent)
	fondo.CornerRadius, fondo.StrokeWidth, fondo.StrokeColor = tema.RadioSM, tema.Borde, tema.Color("border-subtle", v.Variante)
	if elegido {
		fondo.FillColor = tema.Color("selected", v.Variante)
	}
	margen := tema.Espacio(1)
	var antes fyne.CanvasObject
	if ver != nil {
		antes = enMedio(ver)
	}
	return container.NewStack(fondo, container.New(ui.Margen{Izq: margen, Der: margen},
		container.NewBorder(nil, nil, antes, enMedio(detras...), nombre)))
}

// operacion es cómo se junta una parte con las de antes: su signo, y todas al tocarlo.
func (t *taller) operacion(v Vista, d Editor, puesta string, al func(string)) fyne.CanvasObject {
	ops := catalogo().Operaciones
	esta := ops[max(0, slices.IndexFunc(ops, func(o conRotulo) bool { return o.ID == puesta }))]
	rotulo := v.Traduce("editor.maskOperation")
	var b *ui.Boton
	b = ui.NuevoBoton(esta.Signo, func() {
		opciones := make([]fyne.CanvasObject, 0, len(ops))
		for i, o := range ops {
			id := o.ID
			if id == model.OpAfinar || id == model.OpDifuminar {
				continue // son del pincel de seleccionar: no juntan nada
			}
			if i == 0 { // sumar es no decir ninguna
				id = ""
			}
			opciones = append(opciones, marcable(opcionDeMenu{o.Signo + "  " + v.Traduce(o.Rotulo), o.ID == esta.ID, func() { al(id) }}))
		}
		mostrarMenu(rotulo, b, opciones)
	}).Con(ui.Fantasma, ui.TallaSM)
	b.Rotulo, b.Inerte = rotulo+": "+v.Traduce(esta.Rotulo), d.apagado()
	return b
}

// anyadirCon es un botón que abre lo que se puede añadir.
func (t *taller) anyadirCon(d Editor, rotulo string, opciones func() []fyne.CanvasObject) fyne.CanvasObject {
	var b *ui.Boton
	b = ui.NuevoBoton(rotulo, func() { mostrarMenu(rotulo, b, opciones()) }).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Mas, 0)
	b.Inerte = d.apagado()
	return b
}

// ---- Sus efectos ----

func efectoDe(tipo string) *efectoDelCatalogo {
	lista := catalogo().EfectosDeCapa
	return &lista[max(0, slices.IndexFunc(lista, func(e efectoDelCatalogo) bool { return e.ID == tipo }))]
}

// lucesDe es cuántas tiene un relieve además de la primera.
func lucesDe(e model.Efecto) (n int) {
	for _, luz := range catalogo().Luces {
		for p := range luz {
			if _, tiene := e.Params[p]; tiene {
				n++
				break
			}
		}
	}
	return n
}

func (t *taller) efectos(v Vista, d Editor, capa api.PasoReceta) fyne.CanvasObject {
	return t.grupo(v, "editor.layerEffects", len(capa.Efectos) > 0, func() (objs []fyne.CanvasObject) {
		for i, e := range capa.Efectos {
			objs = append(objs, t.efecto(v, d, i, e))
		}
		if len(capa.Efectos) >= model.MaxEfectos {
			return objs
		}
		return append(objs, enFlujo(0, t.anyadirCon(d, v.Traduce("editor.effectAdd"), func() (opciones []fyne.CanvasObject) {
			for _, x := range catalogo().EfectosDeCapa {
				opciones = append(opciones, ui.NuevoElementoMenu(v.Traduce(x.Rotulo), iconos.Ninguno, func() {
					t.efectoAbierto = len(capa.Efectos)
					t.pliegue["editor.layerEffects"] = true
					t.conCapa("", func(p *api.PasoReceta) {
						p.Efectos = append(slices.Clone(p.Efectos), x.Nuevo)
					})
				}))
			}
			return opciones
		})))
	})
}

// efecto es uno, con sus mandos si está abierto.
func (t *taller) efecto(v Vista, d Editor, i int, e model.Efecto) fyne.CanvasObject {
	nombre, abierto := v.Traduce(efectoDe(e.Tipo).Rotulo), t.efectoAbierto == i
	cambiar := func(clave string, como func(*model.Efecto)) {
		if clave != "" {
			clave = fmt.Sprintf("efecto%d:%s", i, clave)
		}
		t.conCapa(clave, func(p *api.PasoReceta) {
			if i < len(p.Efectos) {
				como(&p.Efectos[i])
			}
		})
	}
	galon := iconos.ChevronDerecha
	if abierto {
		galon = iconos.ChevronAbajo
	}
	boton := filaPlana(v, nombre, galon, func() {
		t.ajustar(func() {
			if t.efectoAbierto = i; abierto {
				t.efectoAbierto = -1
			}
		})
	})
	if e.Oculto {
		boton.TintaNormal = "text-muted"
	}
	ver := botonDeVer(v, e.Oculto, nombre, func() { cambiar("", func(x *model.Efecto) { x.Oculto = !x.Oculto }) })
	quitar := botonChico(iconos.Papelera, v.Traduce("editor.effectDelete", i18n.Vars{"name": nombre}), func() {
		t.efectoAbierto = -1
		t.conCapa("", func(p *api.PasoReceta) { p.Efectos = slices.Delete(slices.Clone(p.Efectos), i, i+1) })
	})
	ver.Inerte, quitar.Inerte = d.apagado(), d.apagado()
	fila := t.renglon(v, false, ver, boton, quitar)
	if !abierto {
		return fila
	}
	bloques := []ui.Bloque{{Obj: fila, Margen: tema.Espacio(3)}}
	for _, o := range t.mandosDeEfecto(v, d, i, e, cambiar) {
		bloques = append(bloques, ui.Bloque{Obj: o, Margen: tema.Espacio(3)})
	}
	return ui.PilaBloques(bloques...)
}

func (t *taller) mandosDeEfecto(v Vista, d Editor, i int, e model.Efecto, cambiar func(string, func(*model.Efecto))) []fyne.CanvasObject {
	c, n, luces := efectoDe(e.Tipo), 0, 0
	switch e.Tipo {
	case model.EfectoContorno:
		n = int(e.Params["relleno"])
	case model.EfectoRelieve:
		luces = lucesDe(e)
		n = luces
	}
	de := mandosDeAlgo{
		id: fmt.Sprintf("efecto%d:%s:", i, e.Tipo), params: e.Params, siFalta: catalogo().DeOficioDeEfecto, paradas: e.Paradas,
		al: func(nuevos map[string]float64, clave string) {
			cambiar(clave, func(x *model.Efecto) { x.Params = conParams(model.Paso{Params: x.Params}, nuevos).Params })
		},
		alDegradado: func(paradas []parada, m mandoDeCapa, clave string) {
			cambiar(cmp.Or(clave, "degradado"), func(x *model.Efecto) { x.Params, x.Paradas = conParadas(x.Params, paradas, m.Colores) })
		},
	}
	objs := t.mandos(v, d, c.Formas[min(n, len(c.Formas)-1)], de)
	if e.Tipo == model.EfectoRelieve {
		var botones []fyne.CanvasObject
		if todas := catalogo().Luces; luces < len(todas) {
			botones = append(botones, fantasma(d, v.Traduce("editor.lightAdd"), func() { de.al(todas[luces], "") }))
		}
		if luces > 0 {
			botones = append(botones, fantasma(d, v.Traduce("editor.lightRemove"), func() {
				cambiar("", func(x *model.Efecto) {
					x.Params = maps.Clone(x.Params)
					for p := range catalogo().Luces[luces-1] {
						delete(x.Params, p)
					}
				})
			}))
		}
		objs = append(objs, enFlujo(tema.Espacio(1), botones...))
	}
	if e.Tipo == model.EfectoBisel || e.Tipo == model.EfectoRelieve {
		objs = append(objs, t.curva(v, d, curvaDe{id: de.id + "perfil", titulo: "editor.fxProfile", puntos: e.Puntos, plana: curvaPlana}, func(puntos []float64, clave string) {
			cambiar(clave, func(x *model.Efecto) { x.Puntos = puntos })
		}))
	}
	if e.Tipo == model.EfectoDesenfoque {
		return objs
	}
	objs = append(objs, t.mandoDe(v, d, opacidadDeCapa, de))
	if e.Tipo == model.EfectoBisel { // su luz y su sombra llevan cada una la suya
		return objs
	}
	modos := slices.DeleteFunc(slices.Clone(catalogo().Mezclas), func(m conRotulo) bool { return m.ID == mezclaBorrar })
	return append(objs, listaDe(v, d, "editor.blend", modos, e.Mezcla, func(id string) {
		cambiar("mezcla", func(x *model.Efecto) {
			if x.Mezcla = id; id == model.MezclaNormal {
				x.Mezcla = ""
			}
		})
	}))
}

// ---- Su fusión, a fondo ----

// mezclaBorrar es la de una capa que quita lo de debajo: un efecto no puede.
const mezclaBorrar = "borrar"

// gammaDeSiempre es en la que se mezcla si no se dice otra.
const gammaDeSiempre = 2.2

// conFusion cambia la de la capa elegida. Una que no hace nada no se escribe.
func (t *taller) conFusion(clave string, como func(*model.Fusion)) {
	t.conCapa("fusion-"+clave, func(p *api.PasoReceta) {
		var f model.Fusion
		if p.Fusion != nil {
			f = *p.Fusion
		}
		como(&f)
		if p.Fusion = &f; f.Gamma == 0 && f.Cobertura == nil && len(f.Rangos) == 0 {
			p.Fusion = nil
		}
	})
}

// conRango cambia los tonos en que se nota, del canal que se retoca.
func (t *taller) conRango(clave string, como func(*model.Rango)) {
	t.conFusion(fmt.Sprint(t.canal, clave), func(f *model.Fusion) {
		r, _ := t.rango(*f)
		como(&r)
		f.Rangos = slices.DeleteFunc(slices.Clone(f.Rangos), func(r model.Rango) bool { return r.Canal == t.canal })
		if r.Capa != nil || r.Fondo != nil {
			f.Rangos = append(f.Rangos, r)
		}
	})
}

func (t *taller) rango(f model.Fusion) (model.Rango, bool) {
	for _, r := range f.Rangos {
		if r.Canal == t.canal {
			return r, true
		}
	}
	return model.Rango{Canal: t.canal}, false
}

// fusion es con qué gamma se mezcla, qué hace con los bordes y en qué tonos se nota.
func (t *taller) fusion(v Vista, d Editor, capa api.PasoReceta) fyne.CanvasObject {
	return t.grupo(v, "editor.blendOptions", capa.Fusion != nil, func() []fyne.CanvasObject {
		var f model.Fusion
		if capa.Fusion != nil {
			f = *capa.Fusion
		}
		return append(t.tonosDeFusion(v, d, f),
			t.deslizador(v, d, deCapa+"fusion-gamma", v.Traduce("editor.blendGamma"),
				escalaDe{limites: [2]float64{0.5, 3}, paso: 0.1, neutro: gammaDeSiempre, valor: cmp.Or(f.Gamma, gammaDeSiempre), formato: "suelto"},
				func(x float64) {
					t.conFusion("gamma", func(f *model.Fusion) {
						if f.Gamma = redondeado(x); f.Gamma == gammaDeSiempre {
							f.Gamma = 0
						}
					})
				}),
			t.curva(v, d, curvaDe{id: "cobertura", titulo: "editor.blendCoverage", puntos: f.Cobertura, plana: curvaPlana}, func(puntos []float64, clave string) {
				t.conFusion("cobertura-"+clave, func(f *model.Fusion) { f.Cobertura = puntos })
			}))
	})
}

func (t *taller) tonosDeFusion(v Vista, d Editor, f model.Fusion) []fyne.CanvasObject {
	rango, hay := t.rango(f)
	id, puntos, elegido := "fondo", rango.Fondo, 0
	if t.deLaCapa {
		id, puntos, elegido = "capa", rango.Capa, 1
	}
	de := ui.NuevoSegmentado(v.Traduce("editor.blendRange"), rotulosDe(v, []string{"editor.blendUnder", "editor.blendSource"}), func(i int) {
		t.ajustar(func() { t.deLaCapa = i == 1 })
	})
	de.Rejilla, de.Elegida = 2, elegido
	objs := []fyne.CanvasObject{
		lista(v, d, v.Traduce("editor.channel"), rotulosDe(v, []string{"editor.luminance", "editor.red", "editor.green", "editor.blue"}), t.canal,
			func(i int) { t.ajustar(func() { t.canal = i }) }),
		de,
		t.curva(v, d, curvaDe{id: fmt.Sprint("rango", t.canal, id), titulo: "editor.blendRange", puntos: puntos, plana: curvaLlena, recta: !rango.Suave},
			func(puntos []float64, clave string) {
				t.conRango(clave, func(r *model.Rango) {
					if id == "capa" {
						r.Capa = puntos
					} else {
						r.Fondo = puntos
					}
				})
			}),
	}
	if hay {
		objs = append(objs, enFlujo(0, opcionDelEditor(v.Traduce("editor.blendSmooth"), rango.Suave, d.apagado(), func() {
			t.conRango("suave", func(r *model.Rango) { r.Suave = !r.Suave })
		})))
	}
	return objs
}
