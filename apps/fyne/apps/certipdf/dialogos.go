// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
Los seis DIÁLOGOS de la cinta (`Dialogos` de `Paneles.tsx`), sobre el `Modal` de la
suite (`ui.Dialogo`): el título `pdf.dialog.<nombre>.title`, `lg` para Herramientas y `md`
para el resto. Los botones van DENTRO del cuerpo, como en la web
(`BotonesDialogo`), no en el pie del Modal.
*/

// nombreDialogo es la parte de la clave de cada uno.
var nombreDialogo = map[Dialogo]string{
	DialogoOrganizar: "organizar", DialogoHerramientas: "herramientas", DialogoCapas: "capas",
	DialogoProteger: "proteger", DialogoFirmar: "firmar", DialogoPedirFirma: "pedirFirma",
	DialogoVersiones: "versiones", DialogoCartera: "cartera",
}

// dialogoAbierto es el diálogo que se ve: su Modal y cómo se pinta su cuerpo, que se
// vuelve a pintar entero cuando cambia su estado (una opción, «aplicando»).
type dialogoAbierto struct {
	p      *Pantalla
	dlg    *ui.Dialogo
	cuerpo *fyne.Container
	talla  ui.TallaDialogo
	pintar func(ancho float32) fyne.CanvasObject
	// enviar es el botón de aplicar del cuerpo pintado, si lo lleva: lo pone
	// botonesDialogo y lo usa Intro (ver conIntro).
	enviar func()
	// pie son los botones de la herramienta, si los lleva: van en el pie del diálogo; y
	// botonAplicar, el principal.
	pie          fyne.CanvasObject
	botonAplicar *ui.Boton
	// fallo es por qué no se ha podido aplicar lo último que se pidió: va en el pie.
	fallo string
	// alPegar es Ctrl+V con el cuerpo pintado, sin estar escribiendo.
	alPegar func()
	// paso es el de una acción: lo elegido no se aplica, se le contesta. Y debajo, el
	// diálogo desde el que se abrió.
	paso   *pasoEnCurso
	debajo *dialogoAbierto
	// espera es lo que se ha pedido por su nombre y aún no está (funciones.go).
	espera *sitioEsperado
}

// total son las páginas entre las que se elige: en una acción, de qué documentos serán no
// se sabe.
func (a *dialogoAbierto) total() int {
	if a.paso != nil {
		return topeDePaginas
	}
	return a.p.Contenido.Total
}

// abrirDialogo es lo que hace un botón de texto de la cinta.
func (p *Pantalla) abrirDialogo(d Dialogo) { p.abrirDialogoCon(d, nil) }

// firmarEnCampo abre «Firmar» con la firma dentro de un campo de firma vacío del
// documento, como pulsarlo en Foxit.
func (p *Pantalla) firmarEnCampo(c Campo) { p.abrirDialogoCon(DialogoFirmar, &c) }

// abrirDialogoCon es abrirDialogo, y `campo` el campo de firma en que se firma.
func (p *Pantalla) abrirDialogoCon(d Dialogo, campo *Campo) {
	if p.Contenido == nil || p.doc == nil || p.abrirDialogoDeVista(d) {
		return
	}
	// Lo que se firma o se protege es el documento con sus respuestas.
	p.conLasRespuestas(func() { p.mostrarDialogo(d, campo) })
}

func (p *Pantalla) mostrarDialogo(d Dialogo, campo *Campo) { p.mostrarDialogoDe(d, campo, nil) }

func (p *Pantalla) mostrarDialogoDe(d Dialogo, campo *Campo, paso *pasoEnCurso) {
	c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz)
	if c == nil {
		return
	}
	a := &dialogoAbierto{p: p, cuerpo: container.New(ui.Columna{}), talla: ui.DialogoMD, paso: paso}
	if d == DialogoHerramientas {
		a.talla = ui.DialogoLG
	}
	switch d {
	case DialogoOrganizar:
		a.pintar = nuevoDialogoOrganizar(a).vista
	case DialogoCartera:
		a.pintar = (&dialogoCartera{a: a}).vista
	case DialogoCapas:
		k := nuevoDialogoCapas(a, "marca-agua")
		a.pintar = k.vista
		if paso == nil {
			k.leerPuestas()
		} else {
			k.poner(paso.Campos["op"], paso.Campos, paso.Fichero)
			k.desplegadas = true
		}
	case DialogoProteger:
		a.pintar = dialogoProtegerDe(a, paso)
	case DialogoHerramientas:
		a.pintar = nuevoDialogoHerramientas(a).vista
	case DialogoFirmar:
		a.pintar = nuevoDialogoFirmar(a).enCampo(campo).vista
	case DialogoPedirFirma:
		a.pintar = nuevoDialogoPedirFirma(a).vista
	case DialogoVersiones:
		a.pintar = nuevoDialogoVersiones(a).vista
	case DialogoCopiaDeImprenta:
		a.pintar = nuevaCopiaParaImprenta(a, papelDeImprenta{}).vista
	case DialogoExportar: // solo como paso: suelto lo abre abrirDialogoDeVista
		a.pintar = dialogoExportarDe(a, paso)
	case SinDialogo, DialogoPaginas, DialogoDividir, DialogoRecomponer, DialogoRotulos, DialogoImagenes, DialogoResumen, DialogoRecuento, DialogoTransiciones, DialogoAcciones, DialogoComparar, DialogoEnImagenes:
		return // los de la vista ya los ha abierto abrirDialogoDeVista
	}
	titulo := p.t("pdf.dialog." + nombreDialogo[d] + ".title")
	if d == DialogoFirmar {
		titulo = p.t("pdf.menu.sign") // «Firmar», como el menú: la herramienta tiene cuatro modos
	}
	if paso != nil {
		titulo = paso.nombre(p.t)
	}
	a.dlg = ui.NuevoDialogo(titulo, a.cuerpo).Con(a.talla, nil)
	a.dlg.AlCerrar = a.cerrar
	if paso != nil {
		a.debajo = p.dialogo
	}
	p.dialogo = a
	a.rehacer()
	a.dlg.Mostrar(c)
}

func dialogoProtegerDe(a *dialogoAbierto, paso *pasoEnCurso) pintaDialogo {
	if paso != nil && paso.Op == opProtegerCertificado {
		return nuevoDialogoProtegerCertificado(a).vista
	}
	return nuevoDialogoProteger(a).vista
}

func dialogoExportarDe(a *dialogoAbierto, paso *pasoEnCurso) pintaDialogo {
	if paso != nil && paso.Op == opExportarFormulario {
		return nuevoDialogoExportarFormulario(a).vista
	}
	return nuevoDialogoExportar(a).vista
}

// ancho es el del cuerpo: el del Modal menos sus filetes y su `px-6`.
func (a *dialogoAbierto) ancho() float32 {
	lienzo := fyne.Size{}
	if c := fyne.CurrentApp().Driver().CanvasForObject(a.p.raiz); c != nil {
		lienzo = c.Size()
	}
	return ui.AnchoCuerpoDialogo(&ui.Dialogo{Talla: a.talla}, lienzo)
}

// estrecha es el `max-sm:` de la web: la ventana por debajo de 640.
func (a *dialogoAbierto) estrecha() bool {
	c := fyne.CurrentApp().Driver().CanvasForObject(a.p.raiz)
	return c != nil && c.Size().Width > 0 && c.Size().Width < ui.CorteSM
}

func (a *dialogoAbierto) rehacer() {
	if a.pintar == nil {
		return // aún se está montando: un campo que ya trae algo avisa al ponérselo
	}
	a.seguirEsperando()
	foco := ui.RecordarFoco(a.cuerpo, a.cuerpo.Objects)
	a.enviar, a.pie, a.botonAplicar, a.alPegar = nil, nil, nil, nil
	cuerpo := a.pintar(a.ancho())
	if a.paso != nil && a.paso.guardar {
		cuerpo = container.New(ui.Columna{Hueco: tema.Espacio(3)}, textoDeDialogo(a.t("pdf.actions.step.note"), a.ancho()), cuerpo)
	}
	sobreElDialogo(cuerpo)
	if a.enviar != nil {
		conIntro(cuerpo, a.enviar)
	}
	a.cuerpo.Objects = []fyne.CanvasObject{cuerpo}
	a.cuerpo.Refresh()
	foco.Devolver(a.cuerpo.Objects)
	if a.dlg != nil {
		a.dlg.CambiarPie(a.pieConFallo())
	}
	a.verLoEsperado()
}

// pieConFallo son los botones y, encima, por qué no se ha podido aplicar.
func (a *dialogoAbierto) pieConFallo() fyne.CanvasObject {
	if a.fallo == "" {
		return a.pie
	}
	return ui.PieConAviso(ui.NuevaAyudaEnLinea(a.fallo).ConTono(ui.AyudaPeligro), a.pie)
}

// sobreElDialogo dice a cada botón del cuerpo que va sobre el panel del Modal
// (`bg-surface-raised`), que en oscuro no es la superficie de los paneles: un botón con
// borde y sin fondo se pintaba con la de los paneles y salía más oscuro que en la web.
func sobreElDialogo(o fyne.CanvasObject) {
	switch x := o.(type) {
	case *Accion:
		x.Sobre = "surface-raised"
	case *container.Scroll:
		sobreElDialogo(x.Content)
	case *fyne.Container:
		if l, ok := x.Layout.(*leyenda); ok {
			l.sobre = "surface-raised"
			l.pintar()
		}
		for _, h := range x.Objects {
			sobreElDialogo(h)
		}
	}
}

// conIntro es el `onSubmit` del `<form>` de la web: Intro en un campo de una línea envía
// el formulario, que es pulsar su botón de aplicar. Un campo que ya atiende Intro por su
// cuenta se queda como está; un área de texto no es una `ui.Entrada` y sigue partiendo
// líneas.
func conIntro(o fyne.CanvasObject, enviar func()) {
	switch x := o.(type) {
	case *ui.Entrada:
		if x.AlTeclear == nil {
			x.AlTeclear = func(k *fyne.KeyEvent) bool {
				if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
					return false
				}
				enviar()
				return true
			}
		}
	case *fyne.Container:
		for _, h := range x.Objects {
			conIntro(h, enviar)
		}
	}
}

// descartar es «Cancelar», que hace lo mismo que el aspa.
func (a *dialogoAbierto) descartar() {
	if a.dlg != nil && a.dlg.AlCerrar != nil {
		a.dlg.AlCerrar()
	} else {
		a.cerrar()
	}
}

func (a *dialogoAbierto) cerrar() {
	if a.dlg != nil {
		a.dlg.Cerrar()
	}
	if a.p.dialogo == a {
		a.p.dialogo = a.debajo
	}
	if a.paso != nil {
		a.paso.responder()
	}
}

// aplicar es `useAplicarYCerrar` de la web: aplica y cierra si ha ido bien. Si no, el
// diálogo se queda con lo escrito y dice por qué.
func (a *dialogoAbierto) aplicar(c api.PDFCambio) { a.aplicarCon(c, "") }

// aplicarCon es aplicar con el aviso de lo que se guarda en el mismo fichero.
func (a *dialogoAbierto) aplicarCon(c api.PDFCambio, mensaje string) {
	if a.paso != nil {
		x := pasoDe(c, a.paso.guardar)
		a.paso.elegido = &x
		a.cerrar()
		return
	}
	a.fallo = ""
	a.p.Aplicar(c, mensaje, a.alAplicar)
	a.rehacer()
}

// alAplicar atiende el resultado. Decir que no a la pregunta de las firmas no es un fallo:
// el diálogo se queda abierto y no hay nada que decir. Si el diálogo sigue abierto, el fallo
// se enseña solo en su pie y se limpia de la pantalla para no mostrarlo dos veces.
func (a *dialogoAbierto) alAplicar(bien bool) {
	if bien {
		a.cerrar()
		return
	}
	if !a.abierto() {
		return
	}
	a.fallo = a.p.Error
	if a.fallo != "" {
		a.p.Error = ""
		a.p.Recomponer()
	}
	a.rehacer()
}

func (a *dialogoAbierto) t(clave string) string { return a.p.t(clave) }

// ---- piezas de los diálogos ----

// conRotulo es `<label class="text-text-muted flex flex-col gap-1 text-xs">`: el
// rótulo encima y el control debajo.
func conRotulo(rotulo string, controles ...fyne.CanvasObject) *fyne.Container {
	return container.New(ui.Columna{Hueco: tema.Espacio(1)},
		append([]fyne.CanvasObject{ui.NuevoRotulo(rotulo, tema.TextoXS, ui.Normal, "text-muted")}, controles...)...)
}

// campoDialogo es `border-border bg-surface text-text rounded-md border px-2 py-1.5
// text-sm`: 32 px de alto (18 de línea, 12 de relleno y 2 de borde).
func campoDialogo() ui.CampoPropio {
	return ui.CampoPropio{MargenX: tema.Espacio(2), MargenY: tema.Espacio(1.5), Texto: tema.TextoSM, Borde: "border", MarcaDelTexto: true, Tactil: true}
}

// entradaDialogo es un `<input>` de los diálogos, a todo el ancho.
func entradaDialogo(marca string, ancho float32) *ui.Entrada {
	e := ui.NuevaEntrada(marca).ConPropia(campoDialogo())
	e.Radio, e.Ancho = tema.RadioMD, ancho
	return e
}

// altoSelectNativoSM es el `<select>` nativo con `py-1.5 text-sm`, medido en Chromium con
// IBM Plex Sans cargada y raíz de 16 px (2026-12-06): 33 px. Es el `line-height: normal`
// del UA, que sale de la caja de la fuente: 1,3 em en Plex; con Figtree (1,2 em) eran 31.
const altoSelectNativoSM float32 = 33

// selectorDialogo es un `<select>` de los diálogos, con la flecha del navegador.
func selectorDialogo(opciones []string, elegida int, ancho float32, alElegir func(int)) *ui.Selector {
	s := ui.NuevoSelector(opciones, alElegir)
	s.Elegida = elegida
	c := campoDialogo()
	c.Radio = tema.RadioMD
	s.Propio = &ui.SelectorPropio{Campo: c, Alto: ui.SueloTactil(altoSelectNativoSM)}
	s.Ancho = ancho
	return s
}

// modoDeDialogo es una pestaña de un diálogo con modos (Firmar, Proteger).
type modoDeDialogo struct{ id, clave string }

// pestanasDeModo es la tira de los modos de un diálogo, con el `activo` resaltado:
// `PestanasDeModo` de Paneles.tsx. SE DESLIZA (`overflow-x-auto`, con la máscara del
// borde) y cada pestaña conserva su rótulo en una línea (`shrink-0 whitespace-nowrap`),
// como la tira del panel lateral. Hasta el 2026-12-20 encogían como en CSS y en el
// teléfono partían el rótulo en dos o tres renglones («A / mano»).
func (a *dialogoAbierto) pestanasDeModo(modos []modoDeDialogo, activo string, elegir func(id string)) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	botones := make([]fyne.CanvasObject, len(modos))
	for i, m := range modos {
		id := m.id
		b := NuevaAccion(a.t(m.clave), func() { elegir(id); a.rehacer() })
		b.PX, b.PY = tema.Espacio(2.5), tema.Espacio(1)
		if m.id == activo {
			b.Fondo, b.Tinta, b.FondoEncima = "selected", "primary-text", ""
		} else {
			b.Tinta, b.TintaEncima = "text-muted", "text"
		}
		botones[i] = b
	}
	fila, s := deslizableCon(container.New(ui.Fila{Hueco: tema.Espacio(1)}, botones...))
	tira := container.New(conLineaAbajo{}, canvas.NewRectangle(tema.Color("border", v)),
		container.New(ui.Margen{Abj: tema.Espacio(2)}, fila))
	return conMascara(tira, s, "panel-surface")
}

// notaDialogo es `<p class="text-text-subtle text-2xs">`.
func notaDialogo(texto string, ancho float32) *ui.Parrafo {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	return ui.NuevoParrafo(texto, tema.Texto2XS, ui.Normal, "text-subtle", v).A(ancho)
}

// botonesDialogo es `BotonesDialogo`: «Cancelar» fantasma y «Aplicar» primario,
// apagado mientras se trabaja.
//
// Van en el PIE del diálogo, con los botones de la suite (a todo el ancho en el
// teléfono). Eran dos botones propios de 30 al final del cuerpo, fuera de la vista en el
// teléfono.
func (a *dialogoAbierto) botonesDialogo(aplicar func()) {
	cancelar := ui.NuevoBoton(a.t("pdf.cancel"), a.cerrar).Con(ui.Fantasma, ui.TallaMD)
	si := ui.NuevoBoton(a.t("pdf.apply"), aplicar).Con(ui.Primario, ui.TallaMD)
	si.Inerte = a.p.Trabajando
	// Los campos que se conservan entre repintados guardan esta función: mira el estado
	// al pulsar, no el del botón de entonces.
	a.enviar = func() {
		if !a.p.Trabajando {
			aplicar()
		}
	}
	a.pie, a.botonAplicar = container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cancelar, si), si
}

// opcionesDeRadio es la rejilla de `<label>` con un radio escondido dentro: una opción
// por casilla, la elegida con `border-border-strong bg-selected text-text`.
func opcionesDeRadio(rotulos []string, elegida, columnas int, ancho float32, alElegir func(int)) fyne.CanvasObject {
	hueco := tema.Espacio(2)
	cada := (ancho - hueco*float32(columnas-1)) / float32(columnas)
	casillas := make([]fyne.CanvasObject, len(rotulos))
	for i, r := range rotulos {
		k := i
		o := NuevaAccion(r, func() { alElegir(k) }).ConBorde()
		o.Peso, o.Ancho, o.FondoEncima, o.Tinta, o.Elige, o.Envuelto = ui.Normal, cada, "", "text-muted", true, true
		if i == elegida {
			o.Borde, o.Fondo, o.Tinta = "border-strong", "selected", "text"
		}
		casillas[i] = o
	}
	return container.New(ui.Rejilla{Fijas: columnas, Hueco: hueco}, casillas...)
}

// columnasDeRejilla es `grid-cols-2 sm:grid-cols-4`: el `sm` se mide sobre la ventana.
func (a *dialogoAbierto) columnasDeRejilla() int {
	if c := fyne.CurrentApp().Driver().CanvasForObject(a.p.raiz); c != nil && c.Size().Width < corteSM {
		return 2
	}
	return 4
}

// corteSM es el `sm:` de Tailwind: 40rem de 16, medido sobre la ventana.
const corteSM = 640

// ---- Organizar ----

// dialogoOrganizar es `Organizar`: extraer, borrar, girar, combinar, insertar o
// reemplazar, siempre en copia.
type dialogoOrganizar struct {
	a       *dialogoAbierto
	op      string
	grados  int
	paginas *campoDePaginas
	otros   *otrosFicheros
	// Insertar: de dónde salen las páginas, detrás de cuál van y cuántas en blanco.
	origen        string
	tras, cuantas *ui.Entrada
	// de son las páginas que entran de cada fichero (vacío, todas) y conservar deja lo
	// que llevan puesto las que se reemplazan.
	de        *ui.Entrada
	conservar bool
}

func nuevoDialogoOrganizar(a *dialogoAbierto) *dialogoOrganizar {
	o := &dialogoOrganizar{a: a, op: "extraer", grados: 90, origen: origenesInsertar[0], paginas: a.campoConCuales(), otros: nuevosOtrosFicheros(a)}
	// En una acción, lo que se hace con cualquier documento: girarlo o invertirlo.
	if x := a.paso; x != nil {
		o.op = "rotar"
		if x.Campos["op"] == "invertir" {
			o.op = "invertir"
		}
		o.paginas.poner(x.Campos["paginas"])
		if g, err := strconv.Atoi(x.Campos["grados"]); err == nil {
			o.grados = g
		}
	}
	return o
}

var opsOrganizar = []string{"extraer", "borrar", "rotar", "invertir", "combinar", "insertar", "reemplazar"}

// conTodas: sin decir cuáles, son todas.
func (o *dialogoOrganizar) conTodas() bool { return o.op == "rotar" || o.op == "invertir" }

// origenesInsertar son `ORIGENES_INSERTAR` de la web (`insertar.ts`): el sufijo de su
// rótulo.
var origenesInsertar = []string{"blank", "copy", "files"}

// conFicheros y conPaginas dicen qué pregunta la operación elegida.
func (o *dialogoOrganizar) conFicheros() bool { return o.op == "combinar" || o.conAlgunas() }

// conAlgunas: de los ficheros se puede elegir qué páginas entran.
func (o *dialogoOrganizar) conAlgunas() bool {
	return o.op == "reemplazar" || (o.op == "insertar" && o.origen == "files")
}

func (o *dialogoOrganizar) conPaginas() bool {
	if o.op == "insertar" {
		return o.origen == "copy"
	}
	return o.op != "combinar"
}

func (o *dialogoOrganizar) vista(ancho float32) fyne.CanvasObject {
	a := o.a
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	c := a.p.Contenido
	rotulos := make([]string, len(opsOrganizar))
	elegida := 0
	for i, op := range opsOrganizar {
		rotulos[i] = a.t("pdf.op." + op)
		if op == o.op {
			elegida = i
		}
	}
	var partes []fyne.CanvasObject
	if a.paso == nil {
		partes = append(partes,
			ui.NuevoParrafo(a.p.tv("pdf.dialog.organizar.help", i18n.Vars{"total": c.Total}), tema.TextoXS, ui.Normal, "text-muted", v).A(ancho),
			opcionesDeRadio(rotulos, elegida, a.columnasDeRejilla(), ancho, func(i int) { o.op = opsOrganizar[i]; a.rehacer() }))
	}
	if o.op == "insertar" {
		partes = append(partes, o.queInsertar(ancho)...)
	}
	if o.conPaginas() {
		partes = append(partes, o.quePaginas(ancho))
	}
	if o.conFicheros() {
		partes = append(partes, o.queFicheros(ancho))
	}
	if o.conAlgunas() {
		if o.de == nil {
			o.de = entradaDialogo("1,3,5-8", ancho)
		}
		partes = append(partes, conRotulo(a.t("pdf.insert.from"), o.de, notaDialogo(a.t("pdf.insert.fromHint"), ancho)))
	}
	if o.op == "reemplazar" {
		casilla := casillaDeFirma(a.t("pdf.insert.keep"), o.conservar, func(v bool) { o.conservar = v })
		casilla.tinta, casilla.hueco, casilla.ancho = "text-muted", tema.Espacio(2), ancho
		partes = append(partes, casilla)
	}
	if o.op == "rotar" {
		grados := []int{90, 180, 270}
		opciones := []string{"90°", "180°", "270°"}
		elegido := 0
		for i, g := range grados {
			if g == o.grados {
				elegido = i
			}
		}
		partes = append(partes, conRotulo(a.t("pdf.dialog.organizar.degrees"),
			selectorDialogo(opciones, elegido, ancho, func(i int) { o.grados = grados[i] })))
	}
	partes = append(partes, notaDialogo(a.t("pdf.dialog.copyNote"), ancho))
	a.botonesDialogo(o.aplicar)
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, partes...)
}

// quePaginas es el campo de las páginas del documento: las que se sacan, giran, repiten o
// quitan, con los capítulos del índice para no contarlas.
func (o *dialogoOrganizar) quePaginas(ancho float32) fyne.CanvasObject {
	a, c := o.a, o.a.p.Contenido
	// Reemplazar y duplicar ponen otras donde estaban esas: van por su número.
	o.paginas.conCuales = o.op != "reemplazar" && o.op != "insertar"
	vacio := ""
	if o.conTodas() {
		vacio = a.t("pdf.insert.fromHint")
	}
	o.paginas.rotulo = ""
	if o.op == "reemplazar" {
		o.paginas.rotulo = "pdf.insert.replaced"
	}
	campo := o.paginas.vistaCon(a.p.tv, vacio, ancho)
	if tramos := tramosDelIndice(c.Indice, c.Total); a.paso == nil && len(tramos) > 1 {
		campo = container.New(ui.Columna{Hueco: tema.Espacio(4)}, campo, container.New(ui.Columna{Hueco: tema.Espacio(1)},
			ui.NuevoRotulo(a.t("pdf.split.byOutline"), tema.Texto2XS, ui.Normal, "text-subtle"),
			o.botonesDeTramos(tramos, ancho)))
	}
	return campo
}

// queFicheros son los que se combinan o de los que salen las páginas nuevas.
func (o *dialogoOrganizar) queFicheros(ancho float32) fyne.CanvasObject {
	rotulo := "pdf.dialog.organizar.others"
	switch o.op {
	case "insertar":
		rotulo = "pdf.insert.filesList"
	case "reemplazar":
		rotulo = "pdf.insert.newList"
	}
	return o.otros.vista(rotulo, o.op == motor.PageCombination, ancho)
}

// queInsertar son los campos propios de insertar: qué, detrás de qué página —se propone
// la que se está mirando— y, si van en blanco, cuántas.
func (o *dialogoOrganizar) queInsertar(ancho float32) []fyne.CanvasObject {
	a := o.a
	if o.tras == nil {
		o.tras, o.cuantas = entradaDialogo("", ancho), entradaDialogo("", ancho)
		o.tras.PonerTexto(strconv.Itoa(a.p.PaginaActual))
		o.cuantas.PonerTexto("1")
	}
	rotulos := make([]string, len(origenesInsertar))
	for i, x := range origenesInsertar {
		rotulos[i] = a.t("pdf.insert." + x)
	}
	partes := []fyne.CanvasObject{
		conRotulo(a.t("pdf.insert.what"), selectorDialogo(rotulos, max(slices.Index(origenesInsertar, o.origen), 0), ancho,
			func(i int) { o.origen = origenesInsertar[i]; a.rehacer() })),
		conRotulo(a.t("pdf.insert.after"), o.tras, notaDialogo(a.t("pdf.insert.afterHint"), ancho)),
	}
	if o.origen == "blank" {
		partes = append(partes, conRotulo(a.t("pdf.insert.count"), o.cuantas))
	}
	return partes
}

// botonesDeTramos son los capítulos del índice, cada uno con su rango: un clic lo pone
// en el campo. `text-2xs rounded border px-1.5 py-1 max-w-[14rem] truncate`.
func (o *dialogoOrganizar) botonesDeTramos(tramos []tramo, ancho float32) fyne.CanvasObject {
	botones := make([]fyne.CanvasObject, len(tramos))
	for i, tr := range tramos {
		rango := tr.rango
		b := nuevoBotonTramo(tr.titulo, rango, o.paginas.texto() == rango, func() {
			o.paginas.poner(rango)
		})
		botones[i] = b
	}
	return container.New(&filaQueEnvuelve{hueco: tema.Espacio(1), ancho: ancho}, botones...)
}

func (o *dialogoOrganizar) aplicar() {
	// Vacías o sin entenderse, se va al campo en vez de no hacer nada.
	if o.conPaginas() && !o.paginas.vale(!o.conTodas()) {
		return
	}
	if o.op == "insertar" && (!o.tras.Requerida() || (o.origen == "blank" && !o.cuantas.Requerida())) {
		return
	}
	if c, ok := o.cambio(); ok {
		o.a.aplicar(c)
	}
}

// cambio es lo que manda el formulario; sin lo `required`, nada.
func (o *dialogoOrganizar) cambio() (api.PDFCambio, bool) {
	campos := map[string]string{"op": o.op}
	c := api.PDFCambio{Op: "paginas", Campos: campos, Sufijo: o.a.t("pdf.suffix." + o.op)}
	if o.op == "insertar" {
		campos["tras"] = strings.TrimSpace(o.tras.Texto())
		if o.origen == "blank" {
			campos["blancas"] = strings.TrimSpace(o.cuantas.Texto())
		}
	}
	// Combinar no pregunta páginas: van todas, y el orden es el escrito.
	if o.conFicheros() && !o.otros.enElCambio(&c, o.op == motor.PageCombination) {
		return api.PDFCambio{}, false
	}
	if o.conPaginas() {
		p := o.paginas.texto()
		if p == "" && !o.conTodas() {
			return api.PDFCambio{}, false
		}
		campos["paginas"] = p
	}
	if o.conAlgunas() && o.de != nil {
		if de := strings.TrimSpace(o.de.Texto()); de != "" {
			campos["de"] = de
		}
	}
	switch {
	case o.op == "rotar":
		campos["grados"] = strconv.Itoa(o.grados)
	case o.op == "reemplazar" && o.conservar:
		campos["conservar"] = "1"
	}
	return c, true
}

// ---- Crear cartera ----

// dialogoCartera es `CrearCartera`: el documento abierto y los ficheros de Drive que se
// escriben, de cualquier tipo y tal cual, en una cartera nueva; siempre en copia.
type dialogoCartera struct {
	a     *dialogoAbierto
	lista *ui.AreaTexto
}

func (d *dialogoCartera) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	if d.lista == nil {
		d.lista = ui.NuevaAreaTexto("/Documentos/anexo-1.pdf\nFacturas\n/Facturas/marzo.pdf\n/Fotos/recibo.jpg")
		d.lista.Filas = 5
		d.lista.ConPropia(campoDialogo())
		d.lista.Radio, d.lista.Ancho = tema.RadioMD, ancho
	}
	pista := func() string {
		rutas, _ := ficherosDeCartera(d.lista.Texto())
		return a.p.tv("pdf.dialog.cartera.hint", i18n.Vars{"n": len(rutas)})
	}
	nota := notaDialogo(pista(), ancho)
	d.lista.AlCambiar(func(string) {
		nota.Texto = pista()
		nota.Refresh()
	})
	a.botonesDialogo(d.aplicar)
	return container.New(ui.Columna{Hueco: tema.Espacio(3)},
		conRotulo(a.t("pdf.dialog.cartera.files"), d.lista, nota),
		notaDialogo(a.t("pdf.dialog.copyNote"), ancho))
}

func (d *dialogoCartera) aplicar() { d.a.aplicar(d.cambio()) }

// cambio es lo que manda el formulario: sin `required`, que el documento abierto solo
// ya es una cartera. La portada y las columnas van en el idioma de quien la crea —el
// motor no traduce— y se abre el documento actual.
func (d *dialogoCartera) cambio() api.PDFCambio {
	t := d.a.t
	texto := ""
	if d.lista != nil {
		texto = d.lista.Texto()
	}
	rutas, carpetas := ficherosDeCartera(texto)
	columnas, _ := json.Marshal([]string{
		t("pdf.portfolio.col.name"), t("pdf.portfolio.col.description"),
		t("pdf.portfolio.col.modified"), t("pdf.portfolio.col.size"),
	})
	return api.PDFCambio{
		Op: "cartera",
		Campos: map[string]string{
			"inicial": "1", "titulo": t("pdf.portfolio.new.title"), "aviso": t("pdf.portfolio.new.notice"),
			"columnas": string(columnas),
		},
		Rutas: rutas, Carpetas: carpetas, Sufijo: t("pdf.suffix.cartera"),
	}
}

// ficherosDeCartera es el de `portfolio.ts`: una ruta de Drive por línea —empieza por
// «/»—, y una línea sin «/» delante abre una carpeta de la cartera para las rutas que la
// siguen. Las de antes de la primera carpeta van en la raíz, con el documento abierto.
func ficherosDeCartera(texto string) (rutas, carpetas []string) {
	carpeta := ""
	for _, l := range strings.Split(texto, "\n") {
		switch l = strings.TrimSpace(l); {
		case l == "":
		case strings.HasPrefix(l, "/"):
			rutas, carpetas = append(rutas, l), append(carpetas, carpeta)
		default:
			carpeta = l
		}
	}
	return rutas, carpetas
}

// tramo es un capítulo del índice con sus páginas («1-4», o «5» si es una).
type tramo struct{ titulo, rango string }

// tramosDelIndice es `tramosDelIndice` de `api.ts`: cada capítulo de primer nivel con
// destino llega hasta el siguiente, y el último hasta el final.
func tramosDelIndice(indice []Marcador, total int) []tramo {
	var caps []Marcador
	for _, m := range indice {
		if m.Nivel == 0 && m.Pagina >= 0 {
			caps = append(caps, m)
		}
	}
	r := make([]tramo, len(caps))
	for i, m := range caps {
		desde, hasta := m.Pagina+1, total
		if i+1 < len(caps) {
			hasta = max(desde, caps[i+1].Pagina)
		}
		rango := strconv.Itoa(desde)
		if hasta != desde {
			rango += "-" + strconv.Itoa(hasta)
		}
		r[i] = tramo{titulo: m.Titulo, rango: rango}
	}
	return r
}

// ---- Capas ----

// dialogoCapas es `Capas`: marca de agua, fondo, numeración, Bates, encabezado o pie.
type dialogoCapas struct {
	dialogoDePaginas
	op    string
	texto *ui.Entrada
	ficheroDeCapa
	opcionesDeCapa
	capasPuestas
}

func nuevoDialogoCapas(a *dialogoAbierto, op string) *dialogoCapas {
	return &dialogoCapas{dialogoDePaginas: dialogoDePaginas{a: a}, op: op, texto: entradaDialogo("", 0)}
}

var opsCapas = []struct{ op, clave string }{
	{"marca-agua", "pdf.op.watermark"},
	{"fondo", "pdf.op.background"},
	{"numerar", "pdf.op.number"},
	{"bates", "pdf.op.bates"},
	{"encabezado", "pdf.op.header"},
	{"pie", "pdf.op.footer"},
}

func (k *dialogoCapas) vista(ancho float32) fyne.CanvasObject {
	a := k.a
	opciones := make([]string, len(opsCapas))
	elegida := 0
	for i, o := range opsCapas {
		opciones[i] = a.t(o.clave)
		if o.op == k.op {
			elegida = i
		}
	}
	partes := append(k.puestasVista(ancho),
		conRotulo(a.t("pdf.dialog.capas.what"), selectorDialogo(opciones, elegida, ancho, func(i int) {
			k.op = opsCapas[i].op
			a.rehacer()
		})))
	partes = append(partes, k.contenidoVista(ancho)...)
	// La diferencia entre marca de agua y fondo está en el resultado: se dice ANTES.
	switch k.op {
	case "marca-agua":
		partes = append(partes, notaDialogo(a.t("pdf.dialog.capas.watermarkNote"), ancho))
	case "fondo":
		partes = append(partes, notaDialogo(a.t("pdf.dialog.capas.backgroundNote"), ancho))
	}
	partes = append(partes, k.opciones(a, k.op, k.conFichero(), ancho), notaDialogo(a.t("pdf.dialog.copyNote"), ancho))
	k.pie(a.t("pdf.apply"), false, k.enviar)
	return k.montar(partes...)
}

func (k *dialogoCapas) enviar() {
	if k.conFichero() {
		if !k.hayFichero() {
			return
		}
	} else if !cuentaLaCapa(k.op) && !k.texto.Requerida() {
		return
	}
	if c, ok := k.cambio(); ok && k.revisar(k.a, k.op, k.conFichero()) {
		k.a.aplicar(c)
	}
}

// cambio es lo que manda: el fichero —si es otro que el que ya llevaba— o el texto, que es
// obligatorio salvo al numerar, donde es prefijo.
func (k *dialogoCapas) cambio() (api.PDFCambio, bool) {
	c := api.PDFCambio{Op: "paginas", Campos: map[string]string{"op": k.op}, Sufijo: k.a.t("pdf.suffix.stamped")}
	if texto := k.texto.Texto(); !k.conFichero() {
		if texto == "" && !cuentaLaCapa(k.op) {
			return api.PDFCambio{}, false
		}
		c.Campos["texto"] = texto
	} else {
		c.Campos["nombre"] = k.fichero.nombre
		if k.fichero.datos != nil {
			c.Partes = []api.PDFParte{{Campo: "fichero", Nombre: k.fichero.nombre, Datos: k.fichero.datos}}
		}
	}
	k.en(c.Campos, k.conFichero())
	if k.cambiando != "" {
		c.Campos["sustituye"] = k.cambiando
	}
	return c, true
}

// nuevoBotonTramo es un capítulo: `border-border text-text-muted hover:bg-bg-subtle
// text-2xs max-w-[14rem] truncate rounded border px-1.5 py-1`, con el rango detrás en
// `text-text-subtle ml-1`; el elegido, `bg-selected text-text`. Si no cabe, se recorta
// por el final como el `truncate`: primero el rango y luego el título.
func nuevoBotonTramo(titulo, rango string, elegido bool, alPulsar func()) fyne.CanvasObject {
	e, px, sep := tema.Texto2XS, tema.Espacio(1.5), tema.Espacio(1)
	// El rango va con `tabular-nums`.
	wt, wr := ui.Medir(titulo, e, ui.Normal).Width, medirTabular(rango, e, ui.Normal)
	ancho := min(wt+sep+wr+2*px+2*tema.Borde, tema.Espacio(56))
	fondo := NuevaAccion("", alPulsar).ConBorde()
	fondo.Nombre = titulo + " · " + rango
	fondo.Escalon, fondo.PX, fondo.PY, fondo.Radio, fondo.Ancho, fondo.FondoEncima = e, 0, tema.Espacio(1), 0.25*tema.Rem, ancho, "bg-subtle"
	tinta := "text-muted"
	if elegido {
		fondo.Fondo, tinta = "selected", "text"
	}
	cabe := ancho - 2*px - 2*tema.Borde
	var dentro []fyne.CanvasObject
	switch {
	case wt+sep+wr <= cabe:
		dentro = []fyne.CanvasObject{ui.NuevoRotulo(titulo, e, ui.Normal, tinta), nuevoRotuloTabular(rango, e, ui.Normal, "text-subtle")}
	case wt+sep < cabe:
		dentro = []fyne.CanvasObject{ui.NuevoRotulo(titulo, e, ui.Normal, tinta), rotuloRecortado(rango, e, ui.Normal, "text-subtle", cabe-wt-sep)}
	default:
		dentro = []fyne.CanvasObject{rotuloRecortado(titulo, e, ui.Normal, tinta, cabe)}
	}
	texto := container.New(ui.Margen{Izq: tema.Borde + px, Arr: tema.Borde + tema.Espacio(1)}, container.New(ui.Fila{Hueco: sep}, dentro...))
	return container.NewStack(fondo, texto)
}

// filaQueEnvuelve es `flex flex-wrap gap-*`: los hijos a su medida, de izquierda a
// derecha, y a la línea siguiente el que no cabe. huecoY es el `gap-y-*` si difiere.
type filaQueEnvuelve struct{ hueco, huecoY, ancho float32 }

func (f *filaQueEnvuelve) colocar(objs []fyne.CanvasObject, mover bool) fyne.Size {
	var x, y, alto float32
	for _, o := range objs {
		m := o.MinSize()
		if x > 0 && x+m.Width > f.ancho {
			hy := f.huecoY
			if hy == 0 {
				hy = f.hueco
			}
			x, y, alto = 0, y+alto+hy, 0
		}
		if mover {
			o.Move(fyne.NewPos(x, y))
			o.Resize(m)
		}
		x += m.Width + f.hueco
		alto = max(alto, m.Height)
	}
	return fyne.NewSize(f.ancho, y+alto)
}

func (f *filaQueEnvuelve) MinSize(objs []fyne.CanvasObject) fyne.Size { return f.colocar(objs, false) }

func (f *filaQueEnvuelve) Layout(objs []fyne.CanvasObject, _ fyne.Size) { f.colocar(objs, true) }
