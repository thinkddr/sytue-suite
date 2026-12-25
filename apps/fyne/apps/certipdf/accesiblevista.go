// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Lo que se ve del panel «Accesibilidad»: arriba, lo que se desplaza —el estado, lo que falta y
// el orden de lectura—; al pie, siempre a la vista, lo del elemento elegido.

const (
	// sitiosDeProblema son los que se enseñan de cada uno: un documento puede tener miles.
	sitiosDeProblema = 200
	// letrasDeAlternativo es lo más largo que se escribe de una imagen.
	letrasDeAlternativo = 4000
)

func varianteDeAhora() tema.Variante {
	return tema.De(fyne.CurrentApp().Settings().ThemeVariant())
}

func (a *panelAccesible) vista() fyne.CanvasObject {
	a.deArriba.empezar()
	var partes []fyne.CanvasObject
	if a.fallo != "" {
		partes = append(partes, a.noLeido())
	}
	switch {
	case a.informe != nil:
		partes = append(partes, a.estado(), a.loQueFalta())
		if len(a.informe.Elementos) > 0 {
			partes = append(partes, a.ordenDeLectura())
		}
	case a.fallo == "":
		partes = append(partes, textoDeDialogo(a.t("pdf.ai.working"), anchoUtil()))
	}
	a.cuerpo = apilar(tema.Espacio(4), partes...)
	return a.cuerpo
}

func (a *panelAccesible) noLeido() fyne.CanvasObject {
	otra := mandoDe(&a.deArriba, "reintentar", func() *Accion {
		return a.boton(a.t("pdf.retry"), func() { a.leer(); a.rehacer() })
	})
	return apilar(tema.Espacio(2),
		ui.NuevoParrafo(a.fallo, tema.TextoXS, ui.Normal, "danger-text", varianteDeAhora()).A(anchoUtil()), container.New(alPrincipio{}, otra))
}

// boton es uno del panel, con el alto que pide el dedo.
func (a *panelAccesible) boton(texto string, f func()) *Accion {
	b := botonPanel(texto, tema.TextoXS, tema.Espacio(1.5), f)
	b.Peso, b.FondoEncima = ui.Medio, "bg-subtle"
	return paraElDedo(b)
}

func paraElDedo(b *Accion) *Accion {
	if ui.EsTactil() {
		b.Alto = ui.SueloTactil(MedidaAccion(b).Height)
	}
	return b
}

// iconoParaElDedo es un botón de solo un icono que se acierta con el dedo.
func iconoParaElDedo(i iconos.Icono, rotulo string, alPulsar func()) *ui.BotonIcono {
	b := ui.NuevoBotonIcono(i, rotulo, alPulsar)
	b.Lado = ui.SueloTactil(b.Lado)
	return b
}

func (a *panelAccesible) selector(rotulo string, f func(i int)) *ui.Selector {
	s := ui.NuevoSelector(nil, f)
	s.Rotulo, s.Ancho = rotulo, anchoUtil()
	s.Propio = &ui.SelectorPropio{Campo: campoPanel(tema.Espacio(1)), Alto: ui.SueloTactil(ui.AltoSelectNativoXS)}
	return s
}

// ---- El estado ----

// estado es si está etiquetado, y el título y el idioma que declara.
func (a *panelAccesible) estado() fyne.CanvasObject {
	fijo, ancho := a.soloLectura(), anchoUtil()
	var partes []fyne.CanvasObject
	if !a.informe.Etiquetado {
		partes = append(partes, ui.NuevoParrafo(a.t("pdf.archive.noStructure"), tema.TextoXS, ui.Normal, "text", varianteDeAhora()).A(ancho))
	} else {
		partes = append(partes, etiquetado(a.t("pdf.meta.field.title"), ancho, a.campoDelTitulo(fijo)))
	}
	if a.informe.Etiquetado || !fijo {
		partes = append(partes, etiquetado(a.t("pdf.tools.ocr.languages"), ancho, a.selectorDeIdioma(fijo)))
	}
	if !fijo {
		partes = append(partes, a.botonDeEtiquetar(ancho))
	}
	return apilar(tema.Espacio(2), partes...)
}

func (a *panelAccesible) campoDelTitulo(fijo bool) fyne.CanvasObject {
	e := mandoDe(&a.deArriba, "titulo", func() *ui.Entrada {
		e := nuevoCampoPanel("", tema.Espacio(1), tema.RadioMD, anchoUtil())
		e.Rotulo = a.t("pdf.meta.field.title")
		e.AlCambiar(func(t string) { a.titulo = &t })
		a.l.pant.revisar(e)
		e.AlEnfocar = func(dentro bool) {
			if !dentro {
				a.guardarPronto()
			}
		}
		e.AlTeclear = func(k *fyne.KeyEvent) bool {
			if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
				return false
			}
			a.guardar(nil)
			return true
		}
		return e
	})
	e.SoloLectura(fijo)
	if a.titulo == nil && e.Texto() != a.informe.Titulo {
		e.PonerTexto(a.informe.Titulo)
		a.titulo = nil
	}
	return e
}

func (a *panelAccesible) selectorDeIdioma(fijo bool) fyne.CanvasObject {
	s := mandoDe(&a.deArriba, "idioma", func() *ui.Selector {
		return a.selector(a.t("pdf.tools.ocr.languages"), func(i int) {
			codigo := a.idiomas[i].codigo
			if !a.informe.Etiquetado {
				a.idiomaNuevo = codigo
				return
			}
			a.idioma = &codigo
			a.guardarPronto()
		})
	})
	valor := valorDe(a.idioma, a.informe.Idioma)
	if !a.informe.Etiquetado {
		valor = a.idiomaParaEtiquetar()
	}
	a.idiomas = idiomasDeDocumento(a.informe.Idioma)
	if valor == "" {
		a.idiomas = append([]idiomaDeDocumento{{"", "—"}}, a.idiomas...)
	}
	s.Opciones = make([]string, len(a.idiomas))
	for i, x := range a.idiomas {
		s.Opciones[i] = x.nombre
	}
	s.Elegida = slices.IndexFunc(a.idiomas, func(x idiomaDeDocumento) bool { return x.codigo == valor })
	s.Inerte(fijo)
	return s
}

func (a *panelAccesible) botonDeEtiquetar(ancho float32) fyne.CanvasObject {
	if a.informe.Etiquetado {
		otra := mandoDe(&a.deArriba, "reetiquetar", func() *Accion { return a.boton(a.t("pdf.access.retag"), a.etiquetar) })
		otra.Ancho, otra.Inerte = ancho, a.etiquetando
		return otra
	}
	poner := mandoDe(&a.deArriba, "etiquetar", func() *Accion {
		return paraElDedo(botonPrimario(a.t("pdf.access.tag"), tema.TextoXS, tema.Espacio(2), tema.Espacio(1.5), a.etiquetar))
	})
	poner.Ancho, poner.Inerte = ancho, a.etiquetando
	return apilar(tema.Espacio(1), poner, textoDeDialogo(a.t("pdf.access.tagHelp"), ancho))
}

// ---- Lo que falta ----

// loQueFalta son los problemas, juntos los que son iguales.
func (a *panelAccesible) loQueFalta() fyne.CanvasObject {
	ancho := anchoUtil()
	de := map[string][]motor.ProblemaAccesible{}
	for _, x := range a.informe.Problemas {
		de[x.Codigo] = append(de[x.Codigo], x)
	}
	var grupos []fyne.CanvasObject
	for _, x := range problemasAccesibles {
		if suyos := de[x.codigo]; len(suyos) > 0 {
			clave := x.clave
			if x.codigo == "sinTitulo" && a.informe.Titulo != "" {
				clave = "pdf.access.titleHidden"
			}
			grupos = append(grupos, a.grupo(x.codigo, clave, suyos)...)
		}
	}
	if len(grupos) == 0 && a.informe.Etiquetado {
		grupos = append(grupos, conGlifo(iconos.Tic, "success-text", a.t("accessibility.ok"), "success-text", ancho))
	}
	return apilar(tema.Espacio(2), append(grupos, textoDeDialogo(a.t("pdf.access.byHand"), ancho))...)
}

// conGlifo es un renglón con su glifo delante, y partido en los que haga falta.
func conGlifo(i iconos.Icono, tinta, texto, tintaTexto string, ancho float32) fyne.CanvasObject {
	v := varianteDeAhora()
	lado, hueco := tema.Espacio(3.5), tema.Espacio(1.5)
	glifo := iconos.Trazo(i, lado, tinta, v)
	glifo.Colocar(0, (tema.TextoXS.Linea-lado)/2, lado)
	caja := container.New(fijo{fyne.NewSize(lado, tema.TextoXS.Linea)}, glifo.Objeto())
	return container.New(ui.Fila{Hueco: hueco}, ui.RehacerConElTema(caja, func() { glifo.Tenir(tinta, varianteDeAhora()) }),
		ui.NuevoParrafo(texto, tema.TextoXS, ui.Normal, tintaTexto, v).A(ancho-lado-hueco))
}

func (a *panelAccesible) grupo(codigo, clave string, suyos []motor.ProblemaAccesible) []fyne.CanvasObject {
	var sitios []motor.ProblemaAccesible
	for _, x := range suyos {
		if x.Pagina >= 0 || x.Elemento != "" {
			sitios = append(sitios, x)
		}
	}
	var out []fyne.CanvasObject
	if len(sitios) == 0 {
		out = append(out, conGlifo(iconos.Aviso, "warning-text", a.t(clave), "text", anchoUtil()))
	} else {
		f := mandoDe(&a.deArriba, "grupo "+codigo, func() *filaDeProblema {
			return nuevaFilaDeProblema(a.t(clave), func() {
				a.abiertos[codigo] = !a.abiertos[codigo]
				a.rehacer()
			})
		})
		f.poner(len(sitios), a.abiertos[codigo])
		out = append(out, f)
	}
	if rotulo, hacer := a.arreglo(codigo); hacer != nil {
		b := mandoDe(&a.deArriba, "arreglo "+codigo, func() *Accion { return enlaceBoton(rotulo, "accent-text", nil) })
		b.AlPulsar = hacer
		out = append(out, container.New(ui.Margen{Izq: tema.Espacio(5)}, container.New(alPrincipio{}, b)))
	}
	if a.abiertos[codigo] && len(sitios) > 0 {
		out = append(out, a.sitios(codigo, clave, sitios))
	}
	return out
}

// arreglo es adónde lleva un problema que se corrige con un mando de este panel.
func (a *panelAccesible) arreglo(codigo string) (string, func()) {
	if a.soloLectura() {
		return "", nil
	}
	if codigo == "paginaSinTexto" && !sinServidor(a.l.pant.doc) {
		return a.t("pdf.tools.ocr"), func() { a.l.pant.abrirDialogo(DialogoHerramientas) }
	}
	if !a.informe.Etiquetado {
		return "", nil
	}
	ir := func(mando string) func() {
		return func() {
			a.l.desplazador.ScrollToTop()
			a.lista.montar()
			a.enfocar(a.deArriba.puestos[mando])
		}
	}
	switch {
	case codigo == "sinIdioma":
		return a.t("pdf.tools.ocr.languages"), ir("idioma")
	case codigo == "sinTitulo" && a.informe.Titulo != "":
		// Con título, lo que falta es decir que se anuncie.
		return a.t("pdf.apply"), a.anunciarTitulo
	case codigo == "sinTitulo":
		return a.t("pdf.meta.field.title"), ir("titulo")
	}
	return "", nil
}

// sitios son los de un problema; pulsar uno va a él.
func (a *panelAccesible) sitios(codigo, clave string, sitios []motor.ProblemaAccesible) fyne.CanvasObject {
	izq := tema.Espacio(3)
	filas := make([]fyne.CanvasObject, 0, min(len(sitios), sitiosDeProblema)+1)
	for k, x := range sitios[:min(len(sitios), sitiosDeProblema)] {
		i, hay := a.indice[x.Elemento]
		if !hay {
			i = -1
		}
		f := mandoDe(&a.deArriba, codigo+" "+strconv.Itoa(k), func() *filaAccesible { return nuevaFilaAccesible(anchoUtil() - izq) })
		f.texto = a.rotuloDelSitio(x, i, clave)
		f.detalle = x.Detalle
		if codigo == "tituloSaltado" {
			f.detalle = nombreDeEtiqueta(x.Detalle, a.l.t)
		}
		f.AlPulsar = func() {
			switch {
			case i >= 0:
				a.elegir(i, true)
				if seDescribe(a.como(i)) {
					a.aDescribir()
				}
			case a.l.AlIrA != nil:
				a.l.AlIrA(x.Pagina + 1)
			}
		}
		f.nombrar()
		filas = append(filas, f)
	}
	if len(sitios) > sitiosDeProblema {
		filas = append(filas, textoDeDialogo(a.l.t("pdf.access.many", i18n.Vars{"count": sitiosDeProblema}), anchoUtil()-izq))
	}
	return container.New(ui.Margen{Izq: izq}, apilar(0, filas...))
}

func (a *panelAccesible) rotuloDelSitio(x motor.ProblemaAccesible, i int, clave string) string {
	dice := queDice(a.informe.Elementos, i)
	if x.Pagina < 0 {
		if dice == "" {
			return a.t(clave)
		}
		return dice
	}
	pagina := a.l.t("pdf.page.n", i18n.Vars{"n": a.l.c.NombreDePagina(x.Pagina + 1)})
	if dice == "" {
		return pagina
	}
	return pagina + " · " + dice
}

// ---- El orden de lectura ----

func (a *panelAccesible) ordenDeLectura() fyne.CanvasObject {
	ancho := anchoUtil()
	ver := mandoDe(&a.deArriba, "cajas", func() *casillaNativa {
		return casillaDeFirma(a.t("pdf.access.show"), a.verTodas, func(si bool) {
			a.verTodas = si
			a.contarBloques()
			a.l.pant.refrescarEtiquetas()
		})
	})
	partes := []fyne.CanvasObject{
		ui.NuevoParrafo(a.t("pdf.access.order"), tema.TextoXS, ui.SemiNegrita, "text", varianteDeAhora()).A(ancho),
		enDialogo(ver, ancho),
	}
	if a.informe.Recortado {
		partes = append(partes, textoDeDialogo(a.l.t("pdf.access.many", i18n.Vars{"count": len(a.informe.Elementos)}), ancho))
	}
	a.orden = apilar(tema.Espacio(1), append(partes, a.lista.caja)...)
	return a.orden
}

// ---- Lo del elegido ----

// conPie pone lo del elegido debajo de lo que se desplaza.
func (a *panelAccesible) conPie(arriba *container.Scroll) fyne.CanvasObject {
	a.marco = container.New(pieDelPanel{})
	arriba.OnScrolled = func(fyne.Position) { a.lista.montar() }
	a.ponerPie(arriba)
	return a.marco
}

func (a *panelAccesible) ponerPie(arriba *container.Scroll) {
	a.marco.Objects = []fyne.CanvasObject{arriba}
	if pie := a.pie(); pie != nil {
		a.marco.Objects = append(a.marco.Objects, filetePanel(), container.NewVScroll(pie))
	}
}

// rehacerPie vuelve a pintar solo lo del elegido.
func (a *panelAccesible) rehacerPie() {
	if a.marco == nil || a.l.on != PanelAccesibilidad {
		return
	}
	a.ponerPie(a.l.desplazador)
	a.marco.Refresh()
	a.recogerFoco()
}

func (a *panelAccesible) pie() fyne.CanvasObject {
	a.deAbajo.empezar()
	if a.informe == nil {
		return nil
	}
	var partes []fyne.CanvasObject
	if a.elegido >= 0 {
		partes = a.delElegido()
	}
	if !a.soloLectura() && a.sinDescribir() >= 0 {
		partes = append(partes, container.New(alPrincipio{}, mandoDe(&a.deAbajo, "siguiente", func() *Accion {
			return a.boton(a.t("pdf.access.next"), a.siguiente)
		})))
	}
	if len(partes) == 0 {
		return nil
	}
	m := rellenoPanel
	return container.New(ui.Margen{Izq: m, Arr: m, Der: m, Abj: m}, apilar(tema.Espacio(2), partes...))
}

func (a *panelAccesible) delElegido() []fyne.CanvasObject {
	e, ancho := a.como(a.elegido), anchoUtil()
	fijo := a.soloLectura() || a.moviendo
	partes := []fyne.CanvasObject{etiquetado(a.t("pdf.field.type"), ancho, a.selectorDeTipo(e, fijo))}
	if seDescribe(e) {
		partes = append(partes, etiquetado(a.t("image.alt"), ancho, a.campoDeDescripcion(e, fijo)))
	} else if dice := queDice(a.informe.Elementos, a.elegido); dice != "" {
		partes = append(partes, ui.NuevoParrafo(dice, tema.TextoXS, ui.Normal, "text", varianteDeAhora()).Recortado(2).A(ancho))
	}
	if !a.soloLectura() {
		partes = append(partes, a.mandosDelElegido())
	}
	return partes
}

func (a *panelAccesible) selectorDeTipo(e elementoAccesible, fijo bool) fyne.CanvasObject {
	s := mandoDe(&a.deAbajo, "tipo", func() *ui.Selector { return a.selector(a.t("pdf.field.type"), nil) })
	tipos := etiquetasPara(a.informe.Elementos[a.elegido])
	s.Opciones = make([]string, len(tipos))
	for i, x := range tipos {
		s.Opciones[i] = nombreDeEtiqueta(x, a.l.t)
	}
	s.Elegida = slices.Index(tipos, e.Tipo)
	s.AlElegir = func(i int) { a.cambiarTipo(tipos[i]) }
	s.Inerte(fijo || len(tipos) == 1)
	return s
}

func (a *panelAccesible) campoDeDescripcion(e elementoAccesible, fijo bool) fyne.CanvasObject {
	x := mandoDe(&a.deAbajo, "alt", func() *ui.AreaTexto {
		x := ui.NuevaAreaTexto("")
		x.ConPropia(campoPanel(tema.Espacio(1)))
		x.Rotulo, x.Filas, x.Radio, x.Ancho = a.t("image.alt"), 3, tema.RadioMD, anchoUtil()
		x.AlCambiar(func(t string) { a.escribirDescripcion(x, t) })
		a.l.pant.revisar(&x.Entrada)
		x.AlEnfocar = func(dentro bool) {
			if !dentro {
				a.guardarPronto()
			}
		}
		x.AlAtajo = func(s fyne.Shortcut) bool {
			c, es := s.(*desktop.CustomShortcut)
			if !es || c.KeyName != fyne.KeyReturn && c.KeyName != fyne.KeyEnter {
				return false
			}
			a.guardar(nil)
			return true
		}
		return x
	})
	// Al mover algo cambian los ID: hasta saber cuál es ahora, no se escribe en otro.
	x.SoloLectura(fijo)
	if a.altDe != e.ID || x.Texto() != e.Alt {
		a.altDe = e.ID
		x.PonerTexto(e.Alt)
	}
	return x
}

func (a *panelAccesible) escribirDescripcion(x *ui.AreaTexto, t string) {
	if r := []rune(t); len(r) > letrasDeAlternativo {
		x.PonerTexto(string(r[:letrasDeAlternativo]))
		return
	}
	i, hay := a.indice[a.altDe]
	switch {
	case !hay:
		return
	case t == a.informe.Elementos[i].Alt:
		delete(a.alt, a.altDe)
	default:
		a.alt[a.altDe] = t
	}
	a.lista.refrescar(i)
}

func (a *panelAccesible) mandosDelElegido() fyne.CanvasObject {
	mover := func(icono iconos.Icono, clave string, sentido int) fyne.CanvasObject {
		b := mandoDe(&a.deAbajo, clave, func() *ui.BotonIcono {
			b := botonBarra(icono, a.t(clave), ui.LadoIconoSM, iconos.TallaXS, nil)
			b.AlPulsar = func() { a.mover(sentido) } // sin soltar el foco: se pulsa varias veces
			return b
		})
		_, cabe := haciaDonde(a.informe, a.elegido, sentido)
		b.Inerte = a.moviendo || !cabe
		return b
	}
	fila := []fyne.CanvasObject{mover(iconos.ChevronArriba, "common.moveUp", -1), mover(iconos.ChevronAbajo, "common.moveDown", 1)}
	if puedeSerAdorno(a.informe.Elementos, a.elegido) {
		b := mandoDe(&a.deAbajo, "adorno", func() *Accion {
			return paraElDedo(NuevaAccion(a.t("pdf.access.decorative"), a.quitar))
		})
		b.Sobre, b.Inerte = fondoPanel, a.moviendo
		fila = append(fila, b)
	}
	return container.New(filaCentrada{tema.Espacio(1)}, fila...)
}

// pieDelPanel coloca [lo que se desplaza, la línea, el pie]: el pie a su alto, y como mucho a
// tres quintos del panel.
type pieDelPanel struct{}

func (pieDelPanel) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[0].MinSize() }

func (pieDelPanel) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	arriba := t
	if len(objs) == 3 {
		alto := 0.6 * t.Height
		if pie, es := objs[2].(*container.Scroll); es {
			alto = min(alto, pie.Content.MinSize().Height)
		}
		arriba.Height -= alto + tema.Borde
		objs[1].Move(fyne.NewPos(0, arriba.Height))
		objs[1].Resize(fyne.NewSize(t.Width, tema.Borde))
		objs[2].Move(fyne.NewPos(0, arriba.Height+tema.Borde))
		objs[2].Resize(fyne.NewSize(t.Width, alto))
	}
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(arriba)
}

// ---- Un problema ----

// filaDeProblema es un problema con cuántos sitios tiene, si se cuentan; al pulsarla se despliegan.
type filaDeProblema struct {
	ui.Pulsable
	parr    *ui.Parrafo
	texto   string
	icono   iconos.Icono
	tinta   string
	n       int
	abierto bool
	// ancho es el suyo; 0, el del panel.
	ancho float32
}

func nuevaFilaDeProblema(texto string, f func()) *filaDeProblema {
	x := &filaDeProblema{texto: texto, icono: iconos.Aviso, tinta: "warning-text", parr: ui.NuevoParrafo(texto, tema.TextoXS, ui.Normal, "text", varianteDeAhora())}
	x.AlPulsar = f
	x.ExtendBaseWidget(x)
	return x
}

func (f *filaDeProblema) poner(n int, abierto bool) {
	f.n, f.abierto, f.Nombre = n, abierto, f.texto
	if n > 0 {
		f.Nombre += " · " + f.cuantos()
	}
	f.parr.A(f.deAncho() - f.sangria() - tema.Espacio(3.5) - f.anchoDelNumero() - 2*tema.Espacio(1.5))
	f.Refresh()
}

func (f *filaDeProblema) deAncho() float32 {
	if f.ancho > 0 {
		return f.ancho
	}
	return anchoUtil()
}

// sangria es lo que ocupa el glifo de delante, si lo lleva.
func (f *filaDeProblema) sangria() float32 {
	if f.icono == iconos.Ninguno {
		return 0
	}
	return tema.Espacio(3.5) + tema.Espacio(1.5)
}

func (f *filaDeProblema) cuantos() string {
	if f.n == 0 {
		return ""
	}
	return strconv.Itoa(f.n)
}

func (f *filaDeProblema) anchoDelNumero() float32 {
	return ui.Medir(f.cuantos(), tema.TextoXS, ui.Normal).Width
}

func (f *filaDeProblema) MinSize() fyne.Size {
	f.ExtendBaseWidget(f)
	return fyne.NewSize(f.deAncho(), ui.SueloTactil(f.parr.MinSize().Height+2*tema.Espacio(1)))
}

func (f *filaDeProblema) CreateRenderer() fyne.WidgetRenderer {
	v := varianteDeAhora()
	lado := tema.Espacio(3.5)
	r := &filaDeProblemaRenderer{
		f: f, aro: ui.NuevoAro(radioFila, ui.SinHueco, v).Abierto(), fondo: ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, radioFila),
		numero:  ui.Texto("", tema.TextoXS, ui.Normal, tema.Color("text-muted", v)),
		cerrado: iconos.Trazo(iconos.ChevronDerecha, lado, "text-muted", v), abierto: iconos.Trazo(iconos.ChevronAbajo, lado, "text-muted", v),
	}
	if f.icono != iconos.Ninguno {
		r.aviso = iconos.Trazo(f.icono, lado, f.tinta, v)
	}
	r.Refresh()
	return r
}

type filaDeProblemaRenderer struct {
	f     *filaDeProblema
	aro   *ui.Aro
	fondo *ui.Caja
	// aviso es nil si no lleva glifo delante.
	aviso, cerrado, abierto *iconos.Dibujo
	numero                  *canvas.Text
}

func (r *filaDeProblemaRenderer) MinSize() fyne.Size { return r.f.MinSize() }
func (r *filaDeProblemaRenderer) Destroy()           {}
func (r *filaDeProblemaRenderer) Objects() []fyne.CanvasObject {
	flecha := r.cerrado
	if r.f.abierto {
		flecha = r.abierto
	}
	objs := append(r.fondo.Objetos(), r.f.parr, r.numero, flecha.Objeto())
	if r.aviso != nil {
		objs = append(objs, r.aviso.Objeto())
	}
	return r.aro.Antes(objs...)
}

func (r *filaDeProblemaRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.fondo.Redimensionar(t)
	lado, hueco := tema.Espacio(3.5), tema.Espacio(1.5)
	alto := r.f.parr.MinSize().Height
	y := (t.Height - alto) / 2
	glifoY := y + (tema.TextoXS.Linea-lado)/2
	if r.aviso != nil {
		r.aviso.Colocar(0, glifoY, lado)
	}
	r.f.parr.Move(fyne.NewPos(r.f.sangria(), y))
	r.f.parr.Resize(fyne.NewSize(r.f.parr.MinSize().Width, alto))
	r.cerrado.Colocar(t.Width-lado, glifoY, lado)
	r.abierto.Colocar(t.Width-lado, glifoY, lado)
	ui.ColocarTexto(r.numero, tema.TextoXS, t.Width-lado-hueco-r.f.anchoDelNumero(), y)
}

func (r *filaDeProblemaRenderer) Refresh() {
	v := varianteDeAhora()
	fondo := color.NRGBA{}
	if r.f.Encima() {
		fondo = tema.Color("bg-subtle", v)
	}
	r.fondo.Pintar(fondo, color.NRGBA{})
	r.f.parr.Refresh()
	r.numero.Text, r.numero.Color = r.f.cuantos(), tema.Color("text-muted", v)
	r.numero.Refresh()
	if r.aviso != nil {
		r.aviso.Tenir(r.f.tinta, v)
	}
	r.cerrado.Tenir("text-muted", v)
	r.abierto.Tenir("text-muted", v)
	r.aro.Pintar(v)
	r.aro.Ver(r.f.Enfocado())
	r.Layout(r.f.Size())
	canvas.Refresh(r.f)
}
