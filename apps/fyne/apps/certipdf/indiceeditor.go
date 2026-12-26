// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

/*
El ÍNDICE en edición, que es `EditorDeIndice.tsx`. Cada marcador es una fila con su título y su
página, que se mueve por su asa (indicearrastre.go); lo demás —moverlo por pasos, sangrarlo, el
estilo, el color y la dirección— se abre en la suya.

Se edita una COPIA: cancelar lo deja como estaba. Y guardar deja copia del documento —perder el
índice que traía uno ajeno no se recupera de otra forma—, dicho antes de pulsar.
*/
type panelIndice struct {
	l        *PanelLateral
	borrador []Marcador
	// notas es lo que hay que saber de un índice propuesto (indicetitulos.go).
	notas []string
	// ultima es la última clave dada, y conMas, la del que tiene abierto lo suyo.
	ultima, conMas int
	mandos         mandos
	aqui           *Accion
	arrastre       arrastreDeIndice
}

// tituloMinimo es el `basis-16` del título: si no le queda eso, lo demás pasa a la línea de abajo.
var tituloMinimo = tema.Espacio(16)

func (l *PanelLateral) editarIndice(de []Marcador, notas []string) {
	x := &panelIndice{l: l, notas: notas}
	for _, m := range de {
		x.ultima++
		m.clave = x.ultima
		// El propuesto se repasa entero antes de guardarlo.
		m.Abierto = m.Abierto || len(notas) > 0
		x.borrador = append(x.borrador, m)
	}
	l.indiceP = x
	l.Recomponer()
}

// loQueSeGuarda es lo que se ve: los que se han quedado sin título no van.
func loQueSeGuarda(ms, tenian []Marcador) []Marcador {
	quedan := ms
	for i := len(ms) - 1; i >= 0; i-- {
		m := ms[i]
		if strings.TrimSpace(m.Titulo) != "" || m.Era > 0 && m.Era <= len(tenian) && m.Titulo == tenian[m.Era-1].Titulo {
			continue
		}
		abierto := append([]Marcador(nil), quedan...)
		abierto[i].Abierto = true
		quedan = quitarMarcador(abierto, i)
	}
	out := make([]Marcador, len(quedan))
	for i, m := range quedan {
		if m.Web != "" {
			m.Pagina, m.Altura, m.Nombrado = -1, nil, ""
		}
		out[i] = m
	}
	return out
}

func (x *panelIndice) t(clave string) string { return x.l.t(clave, nil) }

func (x *panelIndice) donde(clave int) int {
	for i, m := range x.borrador {
		if m.clave == clave {
			return i
		}
	}
	return -1
}

// cambiar cambia ese marcador, y rehacer, además, lo que se ve.
func (x *panelIndice) cambiar(clave int, f func(m *Marcador)) {
	if i := x.donde(clave); i >= 0 {
		f(&x.borrador[i])
	}
}

func (x *panelIndice) rehacer(clave int, f func(m *Marcador)) {
	x.cambiar(clave, f)
	x.l.Recomponer()
}

// poner es el índice con algo cambiado de sitio, y el teclado, donde estaba: en ese mando de ese
// marcador o, si ya no se puede pulsar, en su título.
func (x *panelIndice) poner(ms []Marcador, clave int, que string) {
	x.borrador = ms
	x.l.Recomponer()
	n := strconv.Itoa(clave)
	var a interface {
		fyne.CanvasObject
		fyne.Focusable
	}
	if b, es := x.mandos.puestos[que+" "+n].(*Accion); es && !b.Inerte {
		a = b
	} else if b, es := x.mandos.puestos[que+" "+n].(*ui.AsaArrastre); es {
		a = b
	} else if e, es := x.mandos.puestos["titulo "+n].(*ui.Entrada); es {
		a = e
	} else {
		return
	}
	x.l.llevarALaVista(a)
	ui.Enfocar(fyne.CurrentApp().Driver().CanvasForObject(a), a)
}

func (x *panelIndice) mover(clave, hacia int, que string) {
	if ms, _, puede := moverMarcador(x.borrador, x.donde(clave), hacia); puede {
		x.poner(ms, clave, que)
	}
}

func (x *panelIndice) sangrar(clave, cuanto int, que string) {
	if ms, puede := sangrarMarcador(x.borrador, x.donde(clave), cuanto); puede {
		x.poner(ms, clave, que)
	}
}

func (x *panelIndice) quitar(clave int) {
	i := x.donde(clave)
	ms, otro := quitarMarcador(x.borrador, i), 0
	if len(ms) > 0 {
		otro = ms[min(i, len(ms)-1)].clave
	}
	x.poner(ms, otro, "quitar")
}

func (x *panelIndice) anadir() {
	x.ultima++
	ms, _ := anadirMarcador(x.borrador, Marcador{Pagina: max(x.l.PaginaActual, 1) - 1, clave: x.ultima})
	x.poner(ms, x.ultima, "")
}

func (x *panelIndice) anadirAqui() string {
	return x.l.t("pdf.outline.addHere", i18n.Vars{"n": strconv.Itoa(max(x.l.PaginaActual, 1))})
}

func (x *panelIndice) alCambiarPagina() {
	if x.aqui != nil {
		x.aqui.Texto = x.anadirAqui()
		x.aqui.Refresh()
	}
}

func (x *panelIndice) edicion(ancho float32) []fyne.CanvasObject {
	l := x.l
	x.mandos.empezar()
	var partes []fyne.CanvasObject
	for _, n := range x.notas {
		partes = append(partes, notaDialogo(n, ancho))
	}
	conHijos := hayHijos(x.borrador)
	if conHijos {
		partes = append(partes, plegarTodo(l, ancho, func(si bool) {
			for i := range x.borrador {
				x.borrador[i].Abierto = si
			}
			l.Recomponer()
		}))
	}
	seVen := losQueSeVen(x.borrador, func(i int) bool { return x.borrador[i].Abierto })
	x.arrastre.filas = nil
	filas := make([]fyne.CanvasObject, len(seVen))
	for k, i := range seVen {
		filas[k] = x.fila(i, conHijos, ancho)
	}
	partes = append(partes, container.New(ui.Columna{Hueco: tema.Espacio(1)}, filas...))

	x.aqui = paraElDedo(botonPanel(x.anadirAqui(), tema.TextoXS, tema.Espacio(1.5), x.anadir))
	x.aqui.Peso, x.aqui.FondoEncima, x.aqui.Ancho = ui.Medio, "bg-subtle", ancho

	cancelar := paraElDedo(botonPanel(x.t("pdf.outline.cancel"), tema.TextoXS, tema.Espacio(1.5), func() {
		l.indiceP = nil
		l.Recomponer()
	}))
	cancelar.FondoEncima = "bg-subtle"
	guardar := paraElDedo(botonPrimario(x.t("pdf.outline.save"), tema.TextoXS, tema.Espacio(2), tema.Espacio(1.5), x.guardar))
	guardar.Inerte = l.trabajando()
	// `flex gap-1` con Guardar en `flex-1`.
	guardar.Ancho = ancho - tema.Espacio(1) - cancelar.MinSize().Width

	nota := container.New(ui.Margen{Izq: tema.Espacio(1), Der: tema.Espacio(1)},
		ui.NuevoParrafo(x.t("pdf.outline.savesCopy"), tema.Texto2XS, ui.Normal, "text-subtle", varianteDeAhora()).A(ancho-2*tema.Espacio(1)))
	return append(partes, x.aqui, container.New(ui.Fila{Hueco: tema.Espacio(1)}, guardar, cancelar), nota)
}

// fila es `<li class="flex flex-wrap items-center gap-1">`: el título en `flex-1 basis-16`, y
// detrás, o debajo si no cabe, la página, quitarlo y lo demás.
func (x *panelIndice) fila(i int, conHijos bool, ancho float32) fyne.CanvasObject {
	l, m := x.l, x.borrador[i]
	clave, hueco := m.clave, tema.Espacio(1)
	n := strconv.Itoa(clave)
	ancho -= sangriaIndice(m.Nivel)
	separa := float32(0)
	if conHijos {
		separa = hueco
		ancho -= anchoDePlegar() + separa
	}

	var delante fyne.CanvasObject
	if finDeRama(x.borrador, i) > i+1 {
		b := mandoDe(&x.mandos, "plegar "+n, botonDePlegar)
		alDiaDePlegar(l, b, m, m.Abierto, func() {
			x.rehacer(clave, func(m *Marcador) { m.Abierto = !m.Abierto })
		})
		delante = b
	}

	quitar := x.botonFila("quitar "+n, "danger-text", x.t("pdf.outline.remove"), func() { x.quitar(clave) })
	quitar.IconoEd, quitar.TamIcono = iconos.EdCerrar, 12
	mas := x.botonFila("mas "+n, "text-muted", x.t("mobile.more"), func() {
		if x.conMas == clave {
			x.conMas = 0
		} else {
			x.conMas = clave
		}
		l.Recomponer()
	})
	mas.Icono, mas.TamIcono = iconos.Puntos, 14
	mas.Fondo = ""
	if x.conMas == clave {
		mas.Fondo = "selected"
	}
	resto := container.New(filaCentrada{hueco: hueco}, x.campoDePagina(m), l.conPista(quitar, quitar.Nombre), l.conPista(mas, mas.Nombre))

	titulo, asa := x.campoDelTitulo(m), x.asa(clave)
	primera := []fyne.CanvasObject{l.conPista(asa, asa.Rotulo)}
	cabe := ancho - asa.MinSize().Width - hueco
	if c, hay := tokens.TonoDeUsuario(m.Color); hay {
		punto := canvas.NewCircle(c.NRGBA())
		primera = append(primera, container.NewGridWrap(fyne.NewSquareSize(ladoDelPunto), punto))
		cabe -= ladoDelPunto + hueco
	}
	primera = append(primera, titulo)
	debajo := cabe-hueco-resto.MinSize().Width < tituloMinimo
	if !debajo {
		cabe -= hueco + resto.MinSize().Width
		primera = append(primera, resto)
	}
	titulo.Ancho = max(cabe, tituloMinimo)
	linea := enSuNivel(m.Nivel, delante, conHijos,
		container.New(ui.Margen{Izq: separa}, container.New(filaCentrada{hueco: hueco}, primera...)))
	partes := []fyne.CanvasObject{linea}
	entero := sangriaIndice(m.Nivel)
	if debajo {
		// `ml-auto`: pegado a la derecha.
		partes = append(partes, container.New(ui.Margen{Izq: x.anchoEntero() - resto.MinSize().Width}, resto))
	}
	if x.conMas == clave {
		partes = append(partes, container.New(ui.Margen{Izq: entero}, x.loDemas(i, x.anchoEntero()-entero)))
	}
	return x.nuevaFila(m, linea, container.New(ui.Columna{Hueco: hueco}, partes...))
}

func (x *panelIndice) anchoEntero() float32 { return anchoUtil() - 2*tema.Espacio(1) }

// campoDeFila es `rounded border border-border px-1.5 py-1 text-xs`.
func campoDeFila(peso ui.Peso) ui.CampoPropio {
	return ui.CampoPropio{MargenX: tema.Espacio(1.5), MargenY: tema.Espacio(1), Texto: tema.TextoXS, Peso: peso, Borde: "border", Radio: radioFila, Tactil: true}
}

func (x *panelIndice) campoDelTitulo(m Marcador) *ui.Entrada {
	clave := m.clave
	e := mandoDe(&x.mandos, "titulo "+strconv.Itoa(clave), func() *ui.Entrada {
		e := ui.NuevaEntrada(x.t("pdf.outline.titlePlaceholder"))
		e.PonerTexto(m.Titulo)
		e.AlCambiar(func(s string) { x.cambiar(clave, func(m *Marcador) { m.Titulo = s }) })
		e.AlAtajo = func(s fyne.Shortcut) bool {
			c, es := s.(*desktop.CustomShortcut)
			if !es || c.Modifier != fyne.KeyModifierAlt || c.KeyName != fyne.KeyUp && c.KeyName != fyne.KeyDown {
				return false
			}
			x.mover(clave, map[fyne.KeyName]int{fyne.KeyUp: -1, fyne.KeyDown: 1}[c.KeyName], "")
			return true
		}
		return e
	})
	e.ConPropia(campoDeFila(letraDelMarcador(m)))
	return e
}

// paginaDelMarcador es la suya, y nada si no va a ninguna.
func paginaDelMarcador(m Marcador) string {
	if m.Web != "" || m.Pagina < 0 {
		return ""
	}
	return strconv.Itoa(m.Pagina + 1)
}

// campoDePagina: la página es un número y se escribe; con cien entradas nadie quiere ir a cada una.
func (x *panelIndice) campoDePagina(m Marcador) fyne.CanvasObject {
	clave := m.clave
	e := mandoDe(&x.mandos, "pagina "+strconv.Itoa(clave), func() *ui.Entrada {
		propia := campoDeFila(ui.Normal)
		propia.MargenX = tema.Espacio(1)
		e := ui.NuevaEntrada("–").ConPropia(propia)
		e.Rotulo, e.Ancho = x.t("pdf.outline.pageLabel"), tema.Espacio(12)
		e.PonerTexto(paginaDelMarcador(m))
		e.AlCambiar(func(s string) {
			n, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil {
				return
			}
			x.cambiar(clave, func(m *Marcador) {
				pagina := min(max(n, 1), max(x.l.c.Total, 1)) - 1
				if pagina == m.Pagina && m.Web == "" {
					return
				}
				// La altura era de la página de antes, y ya no va a donde iba.
				m.Pagina, m.Altura, m.Web, m.Hace = pagina, nil, "", ""
				if web, es := x.mandos.puestos["web "+strconv.Itoa(clave)].(*ui.Entrada); es && web.Texto() != "" {
					web.PonerTexto("")
				}
			})
		})
		e.AlEnfocar = func(dentro bool) {
			if !dentro {
				x.paginaAlDia(clave)
			}
		}
		return e
	})
	if e.Texto() != paginaDelMarcador(m) {
		e.PonerTexto(paginaDelMarcador(m))
	}
	adonde := m.Web
	if adonde == "" && m.Pagina < 0 && m.Hace != "" {
		adonde = queHace(m.Hace, x.t)
	}
	return x.l.conPista(e, adonde)
}

// paginaAlDia escribe la que se guardaría: la última, si se pidió una de más.
func (x *panelIndice) paginaAlDia(clave int) {
	e, es := x.mandos.puestos["pagina "+strconv.Itoa(clave)].(*ui.Entrada)
	if i := x.donde(clave); es && i >= 0 && e.Texto() != paginaDelMarcador(x.borrador[i]) {
		e.PonerTexto(paginaDelMarcador(x.borrador[i]))
	}
}

// botonFila es `rounded px-1.5 py-1 text-xs hover:bg-bg-subtle disabled:opacity-30`, con un glifo.
func (x *panelIndice) botonFila(mando, tinta, rotulo string, alPulsar func()) *Accion {
	a := mandoDe(&x.mandos, mando, func() *Accion { return NuevaAccion("", alPulsar) })
	a.Nombre, a.AlPulsar, a.Inerte = rotulo, alPulsar, false
	a.PX, a.PY, a.Radio, a.Tinta, a.Opacidad, a.Sobre = tema.Espacio(1.5), tema.Espacio(1), radioFila, tinta, 0.3, fondoPanel
	lado := ui.SueloTactil(tema.TextoXS.Linea + 2*tema.Espacio(1))
	a.Ancho, a.Alto = lado, lado
	return a
}

// loDemas es moverlo, sangrarlo, su letra, su color y adónde lleva.
func (x *panelIndice) loDemas(i int, ancho float32) fyne.CanvasObject {
	l, m := x.l, x.borrador[i]
	clave := m.clave
	n := strconv.Itoa(clave)
	dentro := ancho - 2*(tema.Borde+tema.Espacio(2))

	_, _, sube := moverMarcador(x.borrador, i, -1)
	_, _, baja := moverMarcador(x.borrador, i, 1)
	_, sale := sangrarMarcador(x.borrador, i, -1)
	_, entra := sangrarMarcador(x.borrador, i, 1)
	arriba, abajo := conOtra("Alt+↑")(x.t)[0], conOtra("Alt+↓")(x.t)[0]
	mandos := []fyne.CanvasObject{}
	for _, b := range []struct {
		que, clave, teclas string
		icono              iconos.Ed
		puede              bool
		hacer              func()
	}{
		{"subir", "common.moveUp", arriba, iconos.EdChevronArriba, sube, func() { x.mover(clave, -1, "subir") }},
		{"bajar", "common.moveDown", abajo, iconos.EdChevronAbajo, baja, func() { x.mover(clave, 1, "bajar") }},
		{"sacar", "pdf.outline.outdent", "", iconos.EdMenosSangria, sale, func() { x.sangrar(clave, -1, "sacar") }},
		{"sangrar", "pdf.outline.indent", "", iconos.EdMasSangria, entra, func() { x.sangrar(clave, 1, "sangrar") }},
	} {
		a := x.botonFila(b.que+" "+n, "text-muted", x.t(b.clave), b.hacer)
		a.IconoEd, a.TamIcono, a.Inerte = b.icono, 14, !b.puede
		pista := a.Nombre
		if b.teclas != "" {
			pista += " (" + b.teclas + ")"
		}
		a.Refresh()
		mandos = append(mandos, l.conPista(a, pista))
	}
	letra := func(mando string, i iconos.Ed, rotulo string, activa bool, f func(*Marcador)) fyne.CanvasObject {
		b := mandoDe(&x.mandos, mando+" "+n, func() *editor.BotonCinta {
			return editor.NuevoBotonCinta(i, x.t(rotulo), func() { x.rehacer(clave, f) })
		})
		b.Activo = activa
		b.Refresh()
		return b
	}
	mandos = append(mandos,
		letra("negrita", iconos.EdNegrita, "format.bold", m.Negrita, func(m *Marcador) { m.Negrita = !m.Negrita }),
		letra("cursiva", iconos.EdCursiva, "format.italic", m.Cursiva, func(m *Marcador) { m.Cursiva = !m.Cursiva }))

	web := mandoDe(&x.mandos, "web "+n, func() *ui.Entrada {
		e := ui.NuevaEntrada(x.t("pdf.outline.web")).ConPropia(campoDeFila(ui.Normal))
		e.PonerTexto(m.Web)
		e.AlCambiar(func(s string) {
			// Mientras lleva dirección, la página que tenía espera por si se borra.
			x.cambiar(clave, func(m *Marcador) { m.Web = strings.TrimSpace(s) })
			x.paginaAlDia(clave)
		})
		return e
	})
	web.Ancho = dentro
	if strings.TrimSpace(web.Texto()) != m.Web {
		web.PonerTexto(m.Web)
	}
	aqui := mandoDe(&x.mandos, "aqui "+n, func() *Accion {
		return paraElDedo(botonPanel(x.t("pdf.dest.move"), tema.TextoXS, tema.Espacio(1.5), func() {
			s := l.pant.sitioQueSeVe()
			x.rehacer(clave, func(m *Marcador) { m.Pagina, m.Altura, m.Web, m.Hace = s.Pagina, s.Altura, "", "" })
		}))
	})
	aqui.Peso, aqui.FondoEncima, aqui.Ancho = ui.Medio, "bg-subtle", dentro
	return nuevoRecuadroDe(container.New(ui.Columna{Hueco: tema.Espacio(2)},
		container.New(ui.Flujo{Hueco: tema.Espacio(0.5), Ancho: dentro}, mandos...),
		x.colores(m, dentro), web, aqui), ancho)
}

// colores son los tonos de la suite, y ninguno.
func (x *panelIndice) colores(m Marcador, ancho float32) fyne.CanvasObject {
	clave, n := m.clave, strconv.Itoa(m.clave)
	suyo, _ := tokens.TonoDeUsuario(m.Color)
	muestra := func(c tokens.ColorDeUsuario, rotulo string, sin sinMuestra) fyne.CanvasObject {
		d := mandoDe(&x.mandos, "color "+c.ID+" "+n, func() *dianaMuestra {
			tinta := tema.Color(fondoPanel, varianteDeAhora())
			if sin == conColor {
				tinta = c.NRGBA()
			}
			b := ui.NuevaMuestraColor(tinta, x.t(rotulo), func() { x.rehacer(clave, func(m *Marcador) { m.Color = c.Valor }) })
			b.Lado = ladoMuestraBarra
			d := nuevaDianaMuestra(b)
			d.sin, d.junta = sin, true
			return d
		})
		d.muestra.Elegida = suyo.ID == c.ID
		d.Refresh()
		return x.l.conPista(d, d.muestra.Nombre)
	}
	todas := make([]fyne.CanvasObject, 0, len(tokens.PaletaDeUsuario)+1)
	todas = append(todas, muestra(tokens.ColorDeUsuario{}, "pdf.outline.noColor", sinColor))
	for _, c := range tokens.PaletaDeUsuario {
		todas = append(todas, muestra(c, c.Clave(), conColor))
	}
	hueco := HuecoPaleta
	if ui.EsTactil() {
		hueco = 0 // el aire lo pone la diana
	}
	return container.New(ui.Flujo{Hueco: hueco, Ancho: ancho}, todas...)
}

// guardar escribe el índice (`op: indice`) en una copia.
func (x *panelIndice) guardar() {
	l := x.l
	if l.pant == nil {
		return
	}
	l.pant.Aplicar(api.PDFCambio{Op: "indice", Datos: loQueSeGuarda(x.borrador, l.c.Indice), Sufijo: x.t("pdf.suffix.outline")},
		x.t("pdf.saved.outline"), func(ok bool) {
			if ok {
				l.indiceP = nil
				l.Recomponer()
			}
		})
}
