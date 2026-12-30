// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fmt"
	"image/color"
	"maps"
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
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// # Los mandos de las herramientas y de la capa elegida
//
// Qué mandos tiene cada capa lo dice el catálogo (catalogo.go). El panel se rehace con cada
// cambio, y lo que se está usando —el deslizador que se arrastra, el campo en que se escribe—
// tiene que seguir siendo el mismo: los guarda el taller por su nombre.

// deCapa es el principio del nombre de los que son de la capa elegida, que se olvidan al elegir
// otra: el campo de texto no se queda con lo de la anterior.
const deCapa = "capa:"

func vivo[W fyne.CanvasObject](t *taller, id string, crear func() W) W {
	if w, hay := t.vivos[id].(W); hay {
		return w
	}
	w := crear()
	t.vivos[id] = w
	return w
}

// renovar olvida los de la capa de antes, si ya no es esa.
func (t *taller) renovar(d Editor, capa *api.PasoReceta) {
	cual := ""
	if capa != nil {
		cual = fmt.Sprintf("%d:%s", d.capaElegida, capa.Tipo)
	}
	if t.suya == cual {
		return
	}
	t.suya, t.paleta, t.efectoAbierto, t.canal, t.deLaCapa, t.ficha = cual, "", -1, 0, false, 0
	maps.DeleteFunc(t.pliegue, func(r string, _ bool) bool { return !strings.HasPrefix(r, deHerramienta) })
	maps.DeleteFunc(t.vivos, func(id string, _ fyne.CanvasObject) bool { return strings.HasPrefix(id, deCapa) })
}

// deprisa dice si se está arrastrando un mando de la capa elegida. Los del retoque rehacen la
// foto entera, salvo si van en una capa: mientras, en pequeño.
func (t *taller) deprisa(si bool) {
	if t.a == nil || t.a.ed == nil {
		return
	}
	e := t.a.ed
	e.lienzo.PonerDeprisa(si)
	capa := e.elegida()
	antes := e.aprisa
	if e.aprisa = si && capa != nil && !capa.EsCapa() && !arbol.EnRetoque(model.Receta(e.receta), e.capaElegida); antes && !si {
		t.a.pintarEditor()
	}
}

// ---- Las piezas ----

// escalaDe es el recorrido de un deslizador.
type escalaDe struct {
	limites             [2]float64
	paso, neutro, valor float64
	formato             string
	// texto es lo que se lee, si no es el valor.
	texto string
}

// deslizador es uno con su rótulo y su valor.
func (t *taller) deslizador(v Vista, d Editor, id, rotulo string, r escalaDe, al func(float64)) fyne.CanvasObject {
	s := vivo(t, id, func() *ui.Deslizador { return ui.NuevoDeslizador(r.limites[0], r.limites[1], r.valor, nil).Con(rotulo) })
	s.Min, s.Max, s.Paso = r.limites[0], r.limites[1], r.paso
	if s.Paso == 0 {
		s.Paso = (r.limites[1] - r.limites[0]) / 200
	}
	poner := func(x float64) {
		if t.editor() == nil && t.a != nil && t.a.ed != nil {
			t.a.pintarEditor() // el pulgar vuelve a su sitio
			return
		}
		al(x)
	}
	s.AlCambiar = func(x float64) {
		t.deprisa(s.Arrastrando())
		poner(x)
	}
	s.AlDobleClic = func() { poner(r.neutro) }
	s.AlSoltar = func() { t.deprisa(false) }
	if r.texto == "" {
		r.texto = escribir(v.T.Locale(), r.valor, r.formato)
		if r.limites[0] < 0 && r.valor > 0 {
			r.texto = "+" + r.texto
		}
	}
	return filaDeslizador(v, d, rotulo, r.texto, r.valor, s)
}

// filaDeslizador es el deslizador en `flex-col gap-1 text-sm`, con su rótulo y su valor.
func filaDeslizador(v Vista, d Editor, rotulo, escrito string, valor float64, s *ui.Deslizador) fyne.CanvasObject {
	// La fila del rótulo mide su caja de línea (`text-sm`, 15,75) y no la de la fuente.
	fila := container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 1, AlturaFila: tema.TextoSM.Linea},
		ParrafoEn(rotulo, tema.TextoSM, ui.Normal, "text", v.Variante),
		ParrafoEn(escrito, tema.TextoSM, ui.Normal, "text-muted", v.Variante),
	)
	s.Bipolar, s.TextoValor = s.Min < 0, escrito
	if s.Valor != valor || s.Inerte != d.apagado() {
		// Deshacer, restablecer o Sytue AI lo han movido: se coloca sin avisar.
		s.Valor, s.Inerte = valor, d.apagado()
		s.Refresh()
	}
	// El `<input type="range">` del editor mide 16 de alto en escritorio y 44 en táctil
	// (`pointer-coarse:min-h-[max(44px,2.75rem)]`): el deslizador se centra en ese hueco.
	return ui.PilaBloques(ui.Bloque{Obj: fila, Margen: tema.Espacio(1)}, ui.Bloque{Obj: container.New(fijo{alto: ui.SueloTactil(altoRango)}, s)})
}

// filaRotulada es un rótulo, que se parte si no cabe, y su mando a la derecha.
type filaRotulada struct{}

func (filaRotulada) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(objs[1].MinSize().Width, objs[1].MinSize().Height)
}

func (filaRotulada) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	m := objs[1].MinSize()
	return max(m.Height, ui.AltoA(objs[0], ancho-m.Width-tema.Espacio(2)))
}

func (l filaRotulada) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	m := objs[1].MinSize()
	cabe := max(0, t.Width-m.Width-tema.Espacio(2))
	alto := ui.AltoA(objs[0], cabe)
	objs[0].Move(fyne.NewPos(0, (t.Height-alto)/2))
	objs[0].Resize(fyne.NewSize(cabe, alto))
	objs[1].Move(fyne.NewPos(t.Width-m.Width, (t.Height-m.Height)/2))
	objs[1].Resize(m)
}

func rotulado(v Vista, rotulo string, mando fyne.CanvasObject) fyne.CanvasObject {
	return container.New(filaRotulada{}, ui.NuevoParrafo(rotulo, tema.TextoSM, ui.Normal, "text", v.Variante), mando)
}

// lista es una de varias, con su rótulo al lado.
func lista(v Vista, d Editor, rotulo string, opciones []string, elegida int, al func(int)) fyne.CanvasObject {
	return listaDeAncho(v, d, tema.Espacio(36), rotulo, opciones, elegida, al)
}

func listaDeAncho(v Vista, d Editor, ancho float32, rotulo string, opciones []string, elegida int, al func(int)) fyne.CanvasObject {
	s := ui.NuevoSelector(opciones, al)
	s.Elegida, s.Rotulo, s.Talla, s.Ancho = elegida, rotulo, ui.CampoSM, ancho
	s.Inerte(d.apagado())
	return rotulado(v, rotulo, s)
}

// rotulosDe son los de una lista del catálogo, traducidos.
func rotulosDe(v Vista, claves []string) []string {
	r := make([]string, len(claves))
	for i, c := range claves {
		r[i] = v.Traduce(c)
	}
	return r
}

func enHex(c [3]float64) string {
	n := deCanales(c)
	return fmt.Sprintf("#%02X%02X%02X", n.R, n.G, n.B)
}

func deCanales(c [3]float64) color.NRGBA {
	canal := func(x float64) uint8 { return uint8(math.Round(acotado(x, 0, 1) * 255)) }
	return color.NRGBA{R: canal(c[0]), G: canal(c[1]), B: canal(c[2]), A: 255}
}

func aCanales(c color.NRGBA) [3]float64 {
	return [3]float64{redondeado(float64(c.R) / 255), redondeado(float64(c.G) / 255), redondeado(float64(c.B) / 255)}
}

// deHex lee «#A1B2C3», con o sin almohadilla; false si no lo es.
func deHex(s string) (c [3]float64, vale bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil || len(s) != 6 {
		return c, false
	}
	return aCanales(color.NRGBA{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n)}), true //nolint:gosec // G115: son los tres bytes de los seis dígitos
}

// colores es uno cualquiera —el de la foto no sale de una paleta—: se escribe en hexadecimal
// o, al tocar la muestra, se elige entre los de la suite.
func (t *taller) colores(v Vista, d Editor, id, rotulo string, c [3]float64, al func([3]float64)) fyne.CanvasObject {
	campo := vivo(t, id, func() *ui.Entrada {
		e := ui.NuevaEntrada("#000000").Con(ui.CampoSM)
		e.Rotulo, e.Ancho = rotulo, tema.Espacio(20)
		return e
	})
	campo.AlCambiar(nil)
	if escrito, vale := deHex(campo.Texto()); !vale && !campo.Enfocado() || vale && escrito != c {
		campo.PonerTexto(enHex(c))
	}
	campo.AlCambiar(func(s string) {
		if escrito, vale := deHex(s); vale && t.editor() != nil {
			al(escrito)
		}
	})
	campo.Inerte(d.apagado())
	muestra := ui.NuevaMuestraColor(deCanales(c), rotulo+": "+enHex(c), func() {
		t.ajustar(func() {
			if t.paleta == id {
				t.paleta = ""
			} else {
				t.paleta = id
			}
		})
	})
	muestra.Inerte = d.apagado()
	fila := rotulado(v, rotulo, container.New(ui.Fila{Hueco: tema.Espacio(2)}, campo, muestra))
	if t.paleta != id {
		return fila
	}
	opciones := []fyne.CanvasObject{}
	opcion := func(n color.NRGBA, nombre string) {
		m := ui.NuevaMuestraColor(n, nombre, func() { al(aCanales(n)) })
		m.Elegida = n == deCanales(c)
		opciones = append(opciones, m)
	}
	for _, gris := range [...]uint8{0, 128, 255} {
		n := color.NRGBA{R: gris, G: gris, B: gris, A: 255}
		opcion(n, enHex(aCanales(n)))
	}
	for _, x := range tokens.PaletaDeUsuario {
		opcion(x.NRGBA(), v.Traduce("userColor."+x.ID))
	}
	return ui.PilaBloques(ui.Bloque{Obj: fila, Margen: tema.Espacio(2)}, ui.Bloque{Obj: enFlujo(tema.Espacio(1.5), opciones...)})
}

// fantasma es un botón de poca cosa, a su ancho.
func fantasma(d Editor, rotulo string, al func()) *ui.Boton {
	b := ui.NuevoBoton(rotulo, al).Con(ui.Fantasma, ui.TallaSM)
	b.Inerte = d.apagado()
	return b
}

// ---- La herramienta ----

// opcionesDeHerramienta es cómo se usa la que está puesta, y sus mandos; nil si no tiene, o son de
// los de seleccionar (panel_seleccion.go).
func (t *taller) opcionesDeHerramienta(v Vista, d Editor, capa *api.PasoReceta) fyne.CanvasObject {
	h := t.herramienta()
	if h.pista == "" && t.usoDePintar() == nil || h.selecciona {
		return nil
	}
	return cajaDeHerramienta(v, h.rotulo, t.pistaDe(h), t.mandosDeHerramienta(v, d, h, capa))
}

func (t *taller) mandosDeHerramienta(v Vista, d Editor, h herramienta, capa *api.PasoReceta) (mandos []fyne.CanvasObject) {
	poner := func(o ...fyne.CanvasObject) { mandos = append(mandos, o...) }
	if uso := t.usoDePintar(); uso != nil {
		if h.id == herramientaPincel {
			poner(t.dePincel(v, d, sePinta(capa) && t.seSigue())...)
		}
		return t.dePintar(v, d, uso, mandos)
	}
	switch h.id {
	case herramientaMedir:
		return t.mandosDeMedir(v, d)
	case herramientaClonar, herramientaCorregir, herramientaDedo, herramientaLicuar:
		poner(t.deRetocar(v, d)...)
	case herramientaForma:
		return t.deDibujar(v, d)
	case herramientaDegradado:
		return t.deTenyir(v)
	case herramientaPluma:
		return t.mandosDePluma(v, d)
	case herramientaNodos:
		return t.mandosDeNudos(v, d)
	}
	poner(t.medidasDelPincel(v, d)...)
	if h.id == herramientaLicuar {
		poner(t.deLaMalla(v, d)...)
	}
	if h.retoca && h.pinta {
		poner(enFlujo(0, t.opcion(v, d, "editor.ownLayer", &t.op.aparte)))
	}
	return mandos
}

// opcion es una de sí o no de la herramienta, sobre su recuadro.
func (t *taller) opcion(v Vista, d Editor, rotulo string, puesta *bool) *BotonEditor {
	b := opcionDelEditor(v.Traduce(rotulo), *puesta, d.apagado(), func() { t.ajustar(func() { *puesta = !*puesta }) })
	b.Debajo = "bg-subtle"
	return b
}

// dePincel son los suyos: si añade o quita, pintando una capa que ya lo lleva, o qué va a pintar.
func (t *taller) dePincel(v Vista, d Editor, pintando bool) (mandos []fyne.CanvasObject) {
	if pintando {
		return []fyne.CanvasObject{
			t.sumarORestar(v),
			enFlujo(0, fantasma(d, v.Traduce("editor.brushNew"), func() { t.otroPincel(t.pincel) })),
		}
	}
	tipos := make([]fyne.CanvasObject, 0, len(catalogo().Pinceles))
	for _, p := range catalogo().Pinceles {
		b := opcionDelEditor(v.Traduce(p.Rotulo), t.pincel == p.ID, d.apagado(), func() { t.otroPincel(p.ID) })
		b.Debajo = "bg-subtle"
		tipos = append(tipos, b)
	}
	mandos = append(mandos, enFlujo(tema.Espacio(1), tipos...))
	if conTonos(t.pincel) {
		mandos = append(mandos, lista(v, d, v.Traduce("editor.toneRange"), rotulosDe(v, catalogo().Retoque.Tonos), t.op.tonos,
			func(i int) { t.ajustar(func() { t.op.tonos = i }) }))
		if t.op.tonos > 0 {
			conserva := opcionDelEditor(v.Traduce("editor.keepColor"), t.op.mandos["conserva"] != 0, d.apagado(), func() {
				t.ajustar(func() { t.op.mandos["conserva"] = 1 - t.op.mandos["conserva"] })
			})
			conserva.Debajo = "bg-subtle"
			mandos = append(mandos, enFlujo(0, conserva))
		}
	}
	return mandos
}

// sumarORestar es si el pincel se añade a la máscara o la quita.
func (t *taller) sumarORestar(v Vista) fyne.CanvasObject {
	s := ui.NuevoSegmentado(v.Traduce("editor.maskPaint"), rotulosDe(v, []string{"editor.paint", "editor.erase"}), func(i int) { t.ajustar(func() { t.borrar = i == 1 }) })
	s.Rejilla = 2
	if t.borrar {
		s.Elegida = 1
	}
	return s
}

// ---- La barra ----

// barraDeHerramientas va al lado de la foto, en una columna; en un teléfono, en una tira
// debajo de ella. El recorte va el segundo, como en la web.
func (t *taller) barraDeHerramientas(v Vista, d Editor, movil bool) fyne.CanvasObject {
	lado := ui.SueloTactil(ui.LadoIconoLG)
	botones := make([]fyne.CanvasObject, 0, 1+len(herramientas))
	var elegido fyne.CanvasObject
	poner := func(ic iconos.Icono, rotulo string, puesto bool, al func()) {
		b := ui.NuevoBotonIcono(ic, v.Traduce(rotulo), al)
		b.Lado, b.TamIcono, b.Pulsado, b.Inerte = ui.LadoIconoLG, IconoMando, puesto, d.apagado() || d.Pendiente
		if puesto {
			b.Trazo, elegido = "text", b
		}
		botones = append(botones, b)
	}
	for i, h := range &herramientas {
		poner(h.icono, h.rotulo, !d.Recortando && h.id == t.puesta, func() { t.usar(h.id) })
		if i == 0 && !d.DeFrente {
			poner(iconos.Recorte, "editor.crop", d.Recortando, d.AlRecortar)
		}
	}
	fondo := canvas.NewRectangle(tema.Color("bg", v.Variante))
	if movil {
		tira := ui.NuevaTiraDeslizable(lado, tema.Espacio(1), botones...)
		tira.Difuminar, tira.Elegido, tira.Relleno = "bg", elegido, fyne.NewSize(tema.Espacio(2), tema.Espacio(1))
		return container.NewStack(fondo, tira)
	}
	margen := tema.Espacio(1)
	columna := container.New(ui.Margen{Izq: margen, Der: margen, Arr: margen, Abj: margen}, container.New(layout.NewCustomPaddedVBoxLayout(tema.Espacio(1)), botones...))
	filete := canvas.NewRectangle(tema.Color("border", v.Variante))
	filete.SetMinSize(fyne.NewSize(tema.Borde, 0))
	baja := container.NewVScroll(columna)
	t.ponerBarra(baja, margen+float32(slices.Index(botones, elegido))*(lado+tema.Espacio(1)), lado)
	return container.NewStack(fondo, container.NewBorder(nil, nil, nil, filete, baja))
}

// ponerBarra la deja bajada hasta donde estaba. Si no caben todas y se acaba de poner otra, la suya se ve entera:
// la han podido poner sus teclas.
func (t *taller) ponerBarra(baja *container.Scroll, suya, lado float32) {
	if antes := t.barra; antes != nil {
		baja.Offset = antes.Offset
		if hueco := tema.Espacio(1); t.enBarra != t.puesta {
			baja.Offset.Y = max(0, min(suya-hueco, max(baja.Offset.Y, suya+lado+hueco-antes.Size().Height)))
		}
	}
	t.barra, t.enBarra = baja, t.puesta
}

// anchoBarra es lo que ocupa la barra al lado de la foto, sin su filete, y su alto debajo de ella.
func anchoBarra() float32 { return ui.SueloTactil(ui.LadoIconoLG) + 2*tema.Espacio(1) }
