// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/encuadrar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Los mandos de las ayudas (`MenuDeAyudas.tsx`, `PanelDeAyudas.tsx`, `PanelDeIman.tsx` y
// `PanelDeMedir.tsx`).

// ---- El imán y su menú, sobre el lienzo ----

func (t *taller) botonesDeAyudas(v Vista) []fyne.CanvasObject {
	iman := botonChico(iconos.Iman, v.Traduce("editor.snapping"), t.alternarIman)
	iman.Pulsado = t.ayuda.Iman.Si
	rotulo := v.Traduce("editor.aids")
	var menu *ui.BotonIcono
	menu = botonChico(iconos.Guias, rotulo, func() { mostrarMenu(rotulo, menu, t.menuDeAyudas(v)) })
	return []fyne.CanvasObject{iman, menu}
}

func (t *taller) menuDeAyudas(v Vista) []fyne.CanvasObject {
	abrir := func(clave, cual string) fyne.CanvasObject {
		return ui.NuevoElementoMenu(v.Traduce(clave), iconos.Ninguno, func() { t.abrirPanel(cual) })
	}
	elIman := abrir("editor.snapOptions", panelDelIman)
	if t.deFrente() {
		return []fyne.CanvasObject{elIman}
	}
	vistas := make([]fyne.CanvasObject, 0, len(catalogo().Ayudas.Vista))
	for _, x := range catalogo().Ayudas.Vista {
		vistas = append(vistas, marcable(opcionDeMenu{v.Traduce(x.Rotulo), t.ayuda.Ver[x.ID], func() { t.alternarAyuda(x.ID) }}))
	}
	return gruposConFilete(vistas, []fyne.CanvasObject{abrir("editor.aidsOptions", panelDeAyudas), elIman})
}

// ---- En el panel ----

// cabeceraDelPanel va donde las pestañas, con el nombre de lo abierto y cerrarlo.
func (t *taller) cabeceraDelPanel(v Vista) fyne.CanvasObject {
	rotulo := map[string]string{panelDeAyudas: "editor.aids", panelDelIman: "editor.snapping", panelDeHistorial: "editor.history"}[t.ayuda.panel]
	cerrar := botonChico(iconos.Cerrar, v.Traduce("viewer.close"), func() { t.abrirPanel("") })
	filete := canvas.NewRectangle(tema.Color("border", v.Variante))
	filete.SetMinSize(fyne.NewSize(0, tema.Borde))
	return container.New(layout.NewCustomPaddedVBoxLayout(0),
		container.New(ui.Margen{Izq: RellenoPanel, Der: tema.Espacio(2), Arr: tema.Espacio(1), Abj: tema.Espacio(1)},
			container.New(filaRotulada{}, ParrafoEn(v.Traduce(rotulo), tema.TextoSM, ui.SemiNegrita, "text", v.Variante), cerrar)),
		filete)
}

// hayPanel es que se enseña algo del menú en lugar de la pestaña.
func (t *taller) hayPanel() bool { return t.ayuda.panel != "" && t.a != nil && t.a.ed != nil }

// panelAbierto es lo que se enseña.
func (t *taller) panelAbierto(v Vista, d Editor) []ui.Bloque {
	mandos := map[string]func(Vista, Editor) []fyne.CanvasObject{
		panelDelIman: t.panelDelIman, panelDeAyudas: t.panelDeAyudas, panelDeHistorial: t.panelDeHistorial,
	}[t.ayuda.panel](v, d)
	cuerpo := make([]ui.Bloque, len(mandos))
	for i, o := range mandos {
		cuerpo[i].Obj = o
	}
	return cuerpo
}

// mandosDeAyudas es lo que necesitan los suyos para hacerse.
type mandosDeAyudas struct {
	t *taller
	v Vista
	d Editor
	m enQueMide
}

func (x mandosDeAyudas) valor(p string, si float64) float64 {
	if n, hay := x.m.q[p]; hay {
		return n
	}
	return si
}

func (x mandosDeAyudas) lado(eje int) float64 {
	return [2]float64{float64(x.m.hoja.X), float64(x.m.hoja.Y)}[eje]
}

// corto deja dos decimales: se guardan más, y con más aquí se vería lo que se pierde.
func corto(v float64) float64 { return math.Floor(v*100+0.5) / 100 }

// sitio es uno en la unidad de las reglas, contando desde `cero`, en partes del marco.
func (x mandosDeAyudas) sitio(id, rotulo string, eje int, en, cero float64, al func(float64)) *ui.Entrada {
	u := x.m.unidadEn(eje)
	return x.t.numeroEntre("ayudas:"+id, rotulo, corto((en-cero)*x.lado(eje)/u), [2]float64{math.Inf(-1), math.Inf(1)}, x.d.apagado(), func(v float64) {
		nuevo, tope := preciso(cero+v*u/x.lado(eje)), model.LimiteDeAyuda("origenx")
		if nuevo >= tope[0] && nuevo <= tope[1] {
			al(nuevo)
		}
	})
}

// distancia es una, que se guarda en partes del lado largo.
func (x mandosDeAyudas) distancia(rotulo, p string, eje int, si float64) *ui.Entrada {
	u, largo, tope := x.m.unidadEn(eje), x.m.enHoja().Largo(), model.LimiteDeAyuda(p)
	return x.t.numeroEntre("ayudas:"+p, x.v.Traduce(rotulo), corto(x.valor(p, si)*largo/u), [2]float64{tope[0] * largo / u, tope[1] * largo / u}, x.d.apagado(),
		func(v float64) { x.t.conParamsDeAyudas(p, map[string]float64{p: preciso(v * u / largo)}) })
}

func (x mandosDeAyudas) mando(rotulo, p string, si float64, formato string, limites [2]float64) fyne.CanvasObject {
	paso := 1.0
	if formato == "porciento" {
		paso = 0.05
	}
	return x.t.deslizador(x.v, x.d, "ayudas:"+p, x.v.Traduce(rotulo), escalaDe{limites: limites, paso: paso, neutro: si, valor: x.valor(p, si), formato: formato},
		func(v float64) { x.t.conParamsDeAyudas(p, map[string]float64{p: preciso(v)}) })
}

func (x mandosDeAyudas) color(rotulo, cual string) fyne.CanvasObject {
	c := aCanales(deTinta(x.m.q, cual))
	return x.t.colores(x.v, x.d, "ayudas:"+cual, x.v.Traduce(rotulo), c, func(c [3]float64) {
		n := deCanales(c)
		x.t.conParamsDeAyudas(cual, map[string]float64{cual: float64(uint32(n.R)<<16 | uint32(n.G)<<8 | uint32(n.B))})
	})
}

func (x mandosDeAyudas) siONo(rotulo, p string) *BotonEditor {
	puesta := x.valor(p, 0) > 0
	return opcionDelEditor(x.v.Traduce(rotulo), puesta, x.d.apagado(), func() {
		nuevo := 1.0
		if puesta {
			nuevo = 0
		}
		x.t.sinCeros("", map[string]float64{p: nuevo})
	})
}

func (t *taller) panelDeAyudas(v Vista, d Editor) []fyne.CanvasObject {
	x := mandosDeAyudas{t, v, d, t.enQue()}
	return []fyne.CanvasObject{
		t.grupo(v, "editor.rulers", true, x.deLasReglas),
		x.deLasGuias(),
		t.grupo(v, "editor.columnGuides", true, func() []fyne.CanvasObject {
			return []fyne.CanvasObject{
				x.mando("editor.gridColumns", "columnas", 1, "entero", [2]float64{1, 24}),
				x.mando("editor.gridRows", "filas", 1, "entero", [2]float64{1, 24}),
				conNombreEncima(v, x.distancia("editor.gridGutter", "medianil", 0, 0)),
				enFlujo(0, x.siONo("editor.columnsFill", "relleno")),
				x.color("editor.color", "tintacolumnas"),
			}
		}),
		t.grupo(v, "editor.margins", true, func() []fyne.CanvasObject {
			return []fyne.CanvasObject{
				enDosColumnas(v, x.distancia("editor.marginLeft", "izquierda", 0, 0), x.distancia("editor.marginRight", "derecha", 0, 0)),
				enDosColumnas(v, x.distancia("editor.marginTop", "arriba", 1, 0), x.distancia("editor.marginBottom", "abajo", 1, 0)),
				x.color("editor.color", "tintamargenes"),
			}
		}),
		t.grupo(v, "editor.gridAid", true, x.deLaCuadricula),
	}
}

func (x mandosDeAyudas) deLasReglas() []fyne.CanvasObject {
	t, v := x.t, x.v
	cuales := slices.Clone(encuadrar.Unidades)
	rotulos := slices.Clone(cuales)
	if x.m.q["metros"] > 0 || x.m.unidad == encuadrar.UnidadReal {
		cuales, rotulos = append(cuales, encuadrar.UnidadReal), append(rotulos, v.Traduce("editor.unitReal"))
	}
	cero := func(p string) func(float64) {
		return func(en float64) { t.sinCeros("origen", map[string]float64{p: en}) }
	}
	return []fyne.CanvasObject{
		lista(v, x.d, v.Traduce("editor.unit"), rotulos, slices.Index(cuales, x.m.unidad), func(i int) { t.conPrefs(func(p *vistaDeAyudas) { p.Unidad = cuales[i] }) }),
		ParrafoEn(v.Traduce("editor.rulerOrigin"), tema.TextoSM, ui.Normal, "text", v.Variante),
		enDosColumnas(v, x.sitio("origenx", v.Traduce("editor.posX"), 0, x.m.q["origenx"], 0, cero("origenx")),
			x.sitio("origeny", v.Traduce("editor.posY"), 1, x.m.q["origeny"], 0, cero("origeny"))),
	}
}

func (x mandosDeAyudas) deLasGuias() fyne.CanvasObject {
	t, v, a := x.t, x.v, x.t.lasAyudas()
	cuantas, dicho := len(a.Verticales)+len(a.Horizontales), v.Traduce("editor.guides")
	if cuantas > 0 {
		dicho += " · " + strconv.Itoa(cuantas)
	}
	return t.grupoDicho(v, "editor.guides", dicho, true, func() (mandos []fyne.CanvasObject) {
		for eje := range 2 {
			nombre, suyas := v.Traduce(rotuloDeGuia(eje)), *deCualEje(&a, eje)
			otra := botonDePanel(iconos.Mas, v.Traduce("editor.guideAdd")+": "+nombre, x.d.apagado() || len(suyas) >= model.MaxGuias, func() { t.situarGuia(eje, guiaNueva, 0.5, "") })
			filas := []ui.Bloque{{Obj: container.New(filaRotulada{}, ui.NuevoParrafo(nombre, tema.TextoSM, ui.Normal, "text", v.Variante), otra)}}
			for i, en := range suyas {
				id := "guia" + strconv.Itoa(eje) + "-" + strconv.Itoa(i)
				campo := x.sitio(id, nombre+" "+strconv.Itoa(i+1), eje, en, x.m.q[[...]string{"origenx", "origeny"}[eje]], func(en float64) { t.situarGuia(eje, i, en, id) })
				filas = append(filas, ui.Bloque{Obj: container.NewBorder(nil, nil, nil,
					botonDePanel(iconos.Papelera, v.Traduce("editor.guideRemove"), x.d.apagado(), func() { t.quitarGuia(eje, i) }), campo)})
			}
			for i := range filas[:len(filas)-1] {
				filas[i].Margen = tema.Espacio(1)
			}
			mandos = append(mandos, ui.PilaBloques(filas...))
		}
		todas := fantasma(x.d, v.Traduce("editor.guidesClear"), t.quitarGuias)
		todas.Inerte = todas.Inerte || cuantas == 0
		return append(mandos, enFlujo(tema.Espacio(1), x.siONo("editor.guidesLock", "fijas"), todas), x.color("editor.color", "tintaguias"))
	})
}

// botonDePanel es un `IconButton size="sm"` del panel.
func botonDePanel(ic iconos.Icono, rotulo string, inerte bool, al func()) *ui.BotonIcono {
	b := botonChico(ic, rotulo, al)
	b.Inerte = inerte
	return b
}

func (x mandosDeAyudas) deLaCuadricula() []fyne.CanvasObject {
	t, v, cat := x.t, x.v, catalogo().Ayudas
	clase := x.valor("rejilla", model.RejillaAutomatica)
	hechas := make([]fyne.CanvasObject, 0, len(cat.Hechas))
	for _, h := range cat.Hechas {
		puesta := true
		for k, n := range h.Params {
			suyo, hay := x.m.q[k]
			puesta = puesta && hay && suyo == n
		}
		hechas = append(hechas, opcionDelEditor(v.Traduce(h.Rotulo), puesta, x.d.apagado(), func() {
			t.conAyudas("", func(a *model.Ayudas) { *a = conRejillaHecha(*a, h, x.valor("cada1", ayudas.CadaDeOficio)) })
		}))
	}
	mandos := []fyne.CanvasObject{
		lista(v, x.d, v.Traduce("editor.mode"), rotulosDe(v, cat.Clases), int(clase), func(i int) {
			t.sinCeros("", map[string]float64{"rejilla": float64(i), "plano": 0})
		}),
		enFlujo(tema.Espacio(1), hechas...),
	}
	if clase != model.RejillaAutomatica {
		mandos = append(mandos, x.deSusEjes(clase)...)
	}
	return append(mandos,
		x.color("editor.gridLineColor", "tintalineas"), x.mando("editor.opacity", "velolineas", cat.Velos["velolineas"], "porciento", model.LimiteDeAyuda("velolineas")),
		x.color("editor.gridDivisionColor", "tintapartes"), x.mando("editor.opacity", "velopartes", cat.Velos["velopartes"], "porciento", model.LimiteDeAyuda("velopartes")))
}

// deSusEjes son los de una que no es la automática.
func (x mandosDeAyudas) deSusEjes(clase float64) (mandos []fyne.CanvasObject) {
	t, v := x.t, x.v
	poner := func(o ...fyne.CanvasObject) { mandos = append(mandos, o...) }
	inclinados, cuantos := clase == model.RejillaDosEjes || clase == model.RejillaTresEjes, 2
	switch clase {
	case model.RejillaCuadrada, model.RejillaCubo:
		cuantos = 1
	case model.RejillaTresEjes:
		cuantos = 3
	}
	if clase == model.RejillaTresEjes || clase == model.RejillaCubo {
		poner(lista(v, x.d, v.Traduce("editor.gridPlane"), rotulosDe(v, catalogo().Ayudas.Planos), int(x.valor("plano", 0)), func(i int) {
			t.sinCeros("", map[string]float64{"plano": float64(i)})
		}))
	}
	for n := range cuantos {
		suyo := func(p string) string { return p + strconv.Itoa(n+1) }
		if cuantos > 1 {
			poner(ParrafoEn(v.Traduce("editor.gridAxis", i18n.Vars{"n": n + 1}), tema.TextoSM, ui.Medio, "text", v.Variante))
		}
		eje := 0
		if n == 1 && !inclinados {
			eje = 1
		}
		poner(conNombreEncima(v, x.distancia("editor.gridSpacing", suyo("cada"), eje, x.valor("cada1", ayudas.CadaDeOficio))),
			x.mando("editor.gridDivisions", suyo("partes"), x.valor("partes1", ayudas.PartesDeOficio), "entero", [2]float64{1, 16}))
		if inclinados {
			poner(x.mando("editor.angle", suyo("angulo"), ayudas.EjesDeOficio[n], "grados", [2]float64{-180, 180}))
		}
	}
	if clase == model.RejillaCubo {
		poner(x.mando("editor.elevation", "elevacion", ayudas.IsometricaE, "grados", model.LimiteDeAyuda("elevacion")),
			x.mando("editor.gridOrientation", "orientacion", 45, "grados", model.LimiteDeAyuda("orientacion")),
			x.mando("editor.roll", "alabeo", 0, "grados", model.LimiteDeAyuda("alabeo")))
	}
	if clase >= model.RejillaDosEjes {
		poner(x.mando("editor.gridMidAngles", "medios", 1, "entero", model.LimiteDeAyuda("medios")))
	}
	centro := func(p string) func(float64) {
		return func(en float64) { t.sinCeros("centro", map[string]float64{p: en}) }
	}
	poner(ParrafoEn(v.Traduce("editor.gridOrigin"), tema.TextoSM, ui.Normal, "text", v.Variante),
		enDosColumnas(v, x.sitio("centrox", v.Traduce("editor.posX"), 0, x.valor("centrox", 0), x.valor("origenx", 0), centro("centrox")),
			x.sitio("centroy", v.Traduce("editor.posY"), 1, x.valor("centroy", 0), x.valor("origeny", 0), centro("centroy"))))
	return mandos
}

// ---- El imán ----

func (t *taller) panelDelIman(v Vista, d Editor) (mandos []fyne.CanvasObject) {
	poner := func(o ...fyne.CanvasObject) { mandos = append(mandos, o...) }
	y, cat := &t.ayuda, catalogo().Ayudas
	con := func(nuevas map[string]any) {
		t.conPrefs(func(p *vistaDeAyudas) { p.Iman = conIman(p.Iman, nuevas) })
	}
	apagado := d.apagado() || !y.Iman.Si
	conRotuloEncima := func(rotulo string, bloques ...fyne.CanvasObject) fyne.CanvasObject {
		pila := make([]ui.Bloque, 0, 1+len(bloques))
		pila = append(pila, ui.Bloque{Obj: ParrafoEn(v.Traduce(rotulo), tema.TextoSM, ui.Normal, "text", v.Variante), Margen: tema.Espacio(1.5)})
		for _, b := range bloques {
			pila = append(pila, ui.Bloque{Obj: b, Margen: tema.Espacio(1.5)})
		}
		return ui.PilaBloques(pila...)
	}
	puestas := enMapa(y.Iman)
	opciones := func(cuales []opcionDeIman) fyne.CanvasObject {
		botones := make([]fyne.CanvasObject, 0, len(cuales))
		for _, o := range cuales {
			if puesta, _ := puestas[o.Con].(bool); o.Con != "" && !puesta {
				continue
			}
			puesta, _ := puestas[o.ID].(bool)
			botones = append(botones, opcionDelEditor(v.Traduce(o.Rotulo), puesta, apagado, func() { con(map[string]any{o.ID: !puesta}) }))
		}
		return enFlujo(tema.Espacio(1), botones...)
	}
	poner(enFlujo(0, opcionDelEditor(v.Traduce("editor.snapping"), y.Iman.Si, d.apagado(), t.alternarIman)),
		conRotuloEncima("editor.snapPresets", t.imanesHechos(v, apagado, con)...),
		t.deslizadorDeIman(v, d, apagado, "editor.snapTolerance", escalaDe{
			limites: [2]float64{alcanceMinimo, alcanceMaximo}, paso: 1, neutro: float64(cat.Iman.Alcance), valor: float64(y.Iman.Alcance),
			texto: i18n.FormatNumber(v.T.Locale(), y.Iman.Alcance) + " px",
		}, func(n float64) { con(map[string]any{"alcance": n}) }),
		conRotuloEncima("editor.snapTo", opciones(cat.Opciones)))
	cuales := make([]string, len(cat.Candidatas))
	for i, c := range cat.Candidatas {
		cuales[i] = v.Traduce(c.Rotulo)
	}
	suyas := d
	suyas.Guardando = suyas.Guardando || apagado
	poner(lista(v, suyas, v.Traduce("editor.snapFrom"), cuales, slices.IndexFunc(cat.Candidatas, func(c conRotulo) bool { return c.ID == y.Iman.Candidatas }),
		func(i int) { con(map[string]any{"candidatas": cat.Candidatas[i].ID}) }))
	if y.Iman.Candidatas == ayudas.CandidatasRecientes {
		poner(t.deslizadorDeIman(v, d, apagado, "editor.snapCount", escalaDe{
			limites: [2]float64{candidatasMinimas, candidatasMaximas}, paso: 1, neutro: float64(cat.Iman.Cuantas), valor: float64(y.Iman.Cuantas), formato: "entero",
		}, func(n float64) { con(map[string]any{"cuantas": n}) }))
	}
	poner(opciones(cat.OpcionesCandidatas), opciones(cat.Pixel))
	return mandos
}

func (t *taller) deslizadorDeIman(v Vista, d Editor, apagado bool, rotulo string, r escalaDe, al func(float64)) fyne.CanvasObject {
	d.Guardando = d.Guardando || apagado
	return t.deslizador(v, d, "iman:"+rotulo, v.Traduce(rotulo), r, func(x float64) { al(math.Round(x)) })
}

// imanesHechos son los que ya vienen, los propios, y guardar o quitar uno de estos.
func (t *taller) imanesHechos(v Vista, apagado bool, con func(map[string]any)) []fyne.CanvasObject {
	y, hechos := &t.ayuda, catalogo().Ayudas.Imanes
	botones := make([]fyne.CanvasObject, 0, len(hechos)+len(y.Propios))
	for _, x := range hechos {
		botones = append(botones, opcionDelEditor(v.Traduce(x.Rotulo), esElPuesto(y.Iman, x.Iman), apagado, func() { con(x.Iman) }))
	}
	suyo := ""
	for _, x := range y.Propios {
		este := enMapa(x.Iman)
		este["si"] = true
		puesto := suyo == "" && esElPuesto(y.Iman, este)
		if puesto {
			suyo = x.Nombre
		}
		botones = append(botones, opcionDelEditor(x.Nombre, puesto, apagado, func() { con(este) }))
	}
	guardar := ui.NuevoBoton(v.Traduce("editor.snapSave"), t.guardarIman).Con(ui.Fantasma, ui.TallaSM)
	guardar.Inerte = apagado
	acciones := []fyne.CanvasObject{guardar}
	if suyo != "" {
		acciones = append(acciones, botonDePanel(iconos.Papelera, v.Traduce("editor.snapRemove", i18n.Vars{"name": suyo}), apagado, func() {
			t.conPrefs(func(p *vistaDeAyudas) {
				p.Propios = slices.DeleteFunc(slices.Clone(p.Propios), func(x imanPropio) bool { return x.Nombre == suyo })
			})
		}))
	}
	return []fyne.CanvasObject{enFlujo(tema.Espacio(1), botones...), enFlujo(tema.Espacio(1), acciones...)}
}

// guardarIman pregunta con qué nombre se queda el de ahora. Con el de otro, lo cambia.
func (t *taller) guardarIman() {
	a := t.a
	corto := func(s string) string {
		letras := []rune(strings.TrimSpace(s))
		return strings.TrimSpace(string(letras[:min(len(letras), letrasDeIman)]))
	}
	esEse := func(nombre string) func(imanPropio) bool {
		return func(x imanPropio) bool { return x.Nombre == nombre }
	}
	cabe := func(s string) string {
		if p := t.ayuda.Propios; len(p) >= maxImanes && !slices.ContainsFunc(p, esEse(corto(s))) {
			return a.v.Traduce("editor.snapLimit", i18n.Vars{"count": maxImanes})
		}
		return ""
	}
	a.preguntarCon(a.v.Traduce("editor.snapSave"), a.v.Traduce("editor.snapSavePrompt"), a.v.Traduce("editor.save"), "", cabe, func(s string) {
		if nombre := corto(s); nombre != "" && cabe(nombre) == "" {
			t.conPrefs(func(p *vistaDeAyudas) {
				p.Propios = append(slices.DeleteFunc(slices.Clone(p.Propios), esEse(nombre)), imanPropio{nombre, p.Iman})
			})
		}
	})
}

// ---- Medir ----

// mandosDeMedir son qué se mide, cuánto mide lo medido, y decir cuánto mide de verdad.
func (t *taller) mandosDeMedir(v Vista, d Editor) (mandos []fyne.CanvasObject) {
	x, m := &t.ayuda.medir, t.enQue()
	que := ui.NuevoSegmentado(v.Traduce("editor.toolMeasure"), rotulosDe(v, []string{"editor.distance", "editor.measureArea"}), t.ponerModoDeMedir)
	que.Rejilla, que.Elegida = 2, x.modo
	mandos, x.dichos = append(mandos, que), nil
	filas := make([]ui.Bloque, 0, 4)
	for _, y := range t.loMedido() {
		mide := ParrafoEn(y.mide, tema.TextoSM, ui.Normal, "text", v.Variante)
		mide.Alignment = fyne.TextAlignTrailing
		x.dichos = append(x.dichos, mide)
		filas = append(filas, ui.Bloque{Obj: container.NewBorder(nil, nil, ParrafoEn(y.rotulo, tema.TextoSM, ui.Normal, "text-muted", v.Variante), nil, mide), Margen: tema.Espacio(1)})
	}
	if len(filas) > 0 {
		mandos = append(mandos, ui.PilaBloques(filas...))
	}
	if x.modo == medirLinea && x.linea != nil && !t.deFrente() {
		if x.unidad < 0 {
			x.unidad = model.MedidaDeOficio
			if n, hay := m.q["medida"]; hay {
				x.unidad = int(n)
			}
		}
		aplicar := ui.NuevoBoton(v.Traduce("editor.measureApply"), t.aplicarMedida).Con(ui.Secundario, ui.TallaSM)
		aplicar.Inerte = d.apagado()
		mandos = append(mandos,
			conNombreEncima(v, t.numero("medir:cuanto", v.Traduce("editor.measureReal"), x.cuanto, sinTope, d.apagado(), func(n float64) { x.cuanto = n })),
			lista(v, d, v.Traduce("editor.unit"), catalogo().Ayudas.Medidas, x.unidad, func(i int) { t.ajustar(func() { x.unidad = i }) }),
			enFlujo(0, aplicar))
	}
	if m.q["metros"] > 0 {
		mandos = append(mandos, enFlujo(0, fantasma(d, v.Traduce("editor.measureClear"), t.quitarMedida)))
	}
	return mandos
}

// aplicarMedida guarda cuántos metros tiene la foto si la línea mide lo que se ha escrito.
func (t *taller) aplicarMedida() {
	x, m := &t.ayuda.medir, t.enQue()
	if x.linea == nil {
		return
	}
	largo := ayudas.Entre(m.enPx(x.linea[0]), m.enPx(x.linea[1])).Largo
	if largo == 0 {
		return
	}
	metros, tope := encuadrar.MetrosDelMarco(largo, x.cuanto, x.unidad, m.hoja), model.LimiteDeAyuda("metros")
	if metros < tope[0] || metros > tope[1] {
		return
	}
	t.conPrefs(func(p *vistaDeAyudas) { p.Unidad = encuadrar.UnidadReal })
	t.conParamsDeAyudas("", map[string]float64{"metros": metros, "medida": float64(x.unidad)})
}

func (t *taller) quitarMedida() {
	t.conPrefs(func(p *vistaDeAyudas) {
		if p.Unidad == encuadrar.UnidadReal {
			p.Unidad = unidadPixel
		}
	})
	t.sinCeros("", map[string]float64{"metros": 0, "medida": 0})
}
