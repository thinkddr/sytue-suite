// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

// Acciones: varias operaciones seguidas, con un nombre, para pasarlas de una vez por muchos
// documentos. Es `listaDeAcciones.ts` y `Acciones.tsx` de la web; ejecutarlas está en
// ejecutaraccion.go.

// pasoDeAccion es lo que manda el diálogo de una operación.
type pasoDeAccion struct {
	Op     string            `json:"op"`
	Campos map[string]string `json:"campos,omitempty"`
	// Datos son las propiedades que se le ponen al documento.
	Datos   *motor.Metadatos `json:"datos,omitempty"`
	Fichero []byte           `json:"fichero,omitempty"`
	// Optimizar es lo elegido al comprimir a medida.
	Optimizar *motor.OpcionesDeOptimizar `json:"optimizar,omitempty"`
	// Exportar es lo elegido al exportarlo.
	Exportar *pdfoficina.Opciones `json:"exportar,omitempty"`
	// Preguntar: su diálogo se abre cada vez que se ejecuta, con lo guardado ya puesto.
	Preguntar bool `json:"preguntar,omitempty"`
}

type accion struct {
	Nombre string         `json:"nombre"`
	Pasos  []pasoDeAccion `json:"pasos"`
}

type tipoDePaso struct {
	rotulo string
	// dialogo es el de la operación suelta; sin él, no tiene nada que elegir.
	dialogo Dialogo
	paso    pasoDeAccion
}

func pasoDePaginas(op string) pasoDeAccion {
	return pasoDeAccion{Op: "paginas", Campos: map[string]string{"op": op}}
}

// tiposDePaso son las operaciones que tienen sentido sobre documentos que no se están viendo.
var tiposDePaso = []tipoDePaso{
	{"pdf.tools.compress", DialogoHerramientas, pasoDeAccion{Op: "comprimir"}},
	{"pdf.op.rotar", DialogoOrganizar, pasoDePaginas("rotar")},
	{"pdf.op.invertir", DialogoOrganizar, pasoDePaginas("invertir")},
	{"pdf.tools.crop", DialogoHerramientas, pasoDeAccion{Op: "recortar"}},
	{"pdf.tools.size", DialogoHerramientas, pasoDeAccion{Op: "tamano"}},
	{"pdf.op.watermark", DialogoCapas, pasoDePaginas("marca-agua")},
	{"pdf.op.background", DialogoCapas, pasoDePaginas("fondo")},
	{"pdf.op.header", DialogoCapas, pasoDePaginas("encabezado")},
	{"pdf.op.footer", DialogoCapas, pasoDePaginas("pie")},
	{"pdf.op.number", DialogoCapas, pasoDePaginas("numerar")},
	{"pdf.op.bates", DialogoCapas, pasoDePaginas("bates")},
	{"pdf.actions.step.unstamp", SinDialogo, pasoDeAccion{Op: "paginas", Campos: map[string]string{"op": "quitar-capas", "capas": "todas"}}},
	{"pdf.tools.gray.run", SinDialogo, pasoDeAccion{Op: "grises"}},
	{"pdf.tools.scans", DialogoHerramientas, pasoDeAccion{Op: "escaneos"}},
	{"pdf.tools.ocr.run", DialogoHerramientas, pasoDeAccion{Op: "reconocer-texto"}},
	{"pdf.fields.flatten.title", SinDialogo, pasoDeAccion{Op: "aplanar-formulario"}},
	{"pdf.comments.flatten", SinDialogo, pasoDeAccion{Op: "aplanar-anotaciones"}},
	{"pdf.dialog.proteger.clean", SinDialogo, pasoDeAccion{Op: "sanear"}},
	{"pdf.actions.doc.removeJs", SinDialogo, pasoDeAccion{Op: opQuitarAcciones}},
	{"pdf.meta.editTitle", DialogoProteger, pasoDeAccion{Op: "metadatos"}},
	{"pdf.tools.archive.run", DialogoHerramientas, pasoDeAccion{Op: "archivo"}},
	{"pdf.press.copy.title", DialogoCopiaDeImprenta, pasoDeAccion{Op: "imprenta"}},
	{"pdf.dialog.proteger.title", DialogoProteger, pasoDeAccion{Op: "proteger"}},
	{"pdf.batch.protectCert", DialogoProteger, pasoDeAccion{Op: opProtegerCertificado}},
	{"pdf.dialog.proteger.remove", SinDialogo, pasoDeAccion{Op: "desproteger"}},
	{"pdf.batch.exportForm", DialogoExportar, pasoDeAccion{Op: opExportarFormulario}},
	{"pdf.export.title", DialogoExportar, pasoDeAccion{Op: opExportar}},
}

// esElUltimo: lo exportado ya no es un PDF y lo cifrado con certificado no se puede volver a
// abrir con clave previa, así que tras esos pasos no va ninguno, y no hay dos.
func (x pasoDeAccion) esElUltimo() bool {
	return x.Op == opExportar || x.Op == opExportarFormulario || x.Op == opProtegerCertificado
}

func (x pasoDeAccion) tipo() (tipoDePaso, bool) {
	i := slices.IndexFunc(tiposDePaso, func(t tipoDePaso) bool {
		return t.paso.Op == x.Op && (x.Op != "paginas" || t.paso.Campos["op"] == x.Campos["op"])
	})
	if i < 0 {
		return tipoDePaso{}, false
	}
	return tiposDePaso[i], true
}

// nombre es cómo se llama en la lista y en el informe.
func (x pasoDeAccion) nombre(t func(string) string) string {
	if x.Exportar != nil {
		return t("pdf.export.run") + ": " + nombreDeFormato(x.Exportar.Formato, t)
	}
	if x.Op == opExportarFormulario {
		if f := strings.TrimSpace(x.Campos["formato"]); f != "" {
			return t("pdf.batch.exportForm") + ": " + strings.ToUpper(f)
		}
		return t("pdf.batch.exportForm")
	}
	tipo, _ := x.tipo()
	if texto := x.Campos["texto"]; texto != "" {
		return t(tipo.rotulo) + ": " + texto
	}
	return t(tipo.rotulo)
}

// sePregunta: una contraseña no se guarda, y proteger la pide siempre; el de certificado la pide si
// aún no lleva ninguno guardado.
func (x pasoDeAccion) sePregunta() bool {
	return x.Op == "proteger" ||
		x.Op == opProtegerCertificado && strings.TrimSpace(x.Campos["certificados"]) == "" ||
		x.Preguntar
}

func (x pasoDeAccion) cambio() api.PDFCambio {
	c := api.PDFCambio{Op: x.Op, Campos: x.Campos}
	switch x.Op {
	case "metadatos":
		c.Datos = motor.Metadatos{}
		if x.Datos != nil {
			c.Datos = *x.Datos
		}
	case opQuitarAcciones:
		c.Datos = todoElJavaScript
	case "comprimir":
		if x.Optimizar != nil {
			c.Datos = *x.Optimizar
		}
	case opExportar:
		if x.Exportar != nil {
			c.Datos = *x.Exportar
		}
	}
	if x.Fichero != nil {
		c.Partes = []api.PDFParte{{Campo: "fichero", Nombre: x.Campos["nombre"], Datos: x.Fichero}}
	}
	return c
}

// pasoDe es lo que pide un diálogo, como paso; al guardarlo, sin sus contraseñas.
func pasoDe(c api.PDFCambio, paraGuardar bool) pasoDeAccion {
	x := pasoDeAccion{Op: c.Op, Campos: maps.Clone(c.Campos)}
	if paraGuardar {
		delete(x.Campos, "usuario")
		delete(x.Campos, "dueno")
	}
	switch datos := c.Datos.(type) {
	case motor.Metadatos:
		x.Datos = &datos
	case motor.OpcionesDeOptimizar:
		x.Optimizar = &datos
	case pdfoficina.Opciones:
		x.Exportar = &datos
	}
	for _, p := range c.Partes {
		x.Fichero = p.Datos
	}
	return x
}

const (
	topeDePasos = 30
	// topeDeAcciones es lo que ocupan guardadas, lo mismo que en un navegador: una marca de
	// agua lleva dentro su imagen.
	topeDeAcciones     = 5 << 20
	guardadoDeAcciones = "pdfAcciones"
)

// accionesDeSiempre son las que hay sin haber guardado ninguna.
func accionesDeSiempre(t func(string) string) []accion {
	bates := pasoDePaginas("bates")
	bates.Campos["digitos"], bates.Preguntar = "6", true
	return []accion{
		{t("pdf.actions.preset.publish"), []pasoDeAccion{
			{Op: "sanear"}, {Op: "metadatos", Preguntar: true}, {Op: "comprimir", Campos: map[string]string{"nivel": "equilibrada"}},
		}},
		{t("pdf.actions.preset.bates"), []pasoDeAccion{bates}},
		{t("pdf.actions.preset.protect"), []pasoDeAccion{{Op: "proteger"}}},
	}
}

func (p *Pantalla) leerAcciones() []accion {
	guardado := p.leerGuardado(guardadoDeAcciones)
	var lista []accion
	if guardado == "" || json.Unmarshal([]byte(guardado), &lista) != nil {
		return accionesDeSiempre(p.t)
	}
	return slices.DeleteFunc(lista, func(a accion) bool {
		return slices.ContainsFunc(a.Pasos, func(x pasoDeAccion) bool { _, se := x.tipo(); return !se })
	})
}

// guardarAcciones dice si caben.
func (p *Pantalla) guardarAcciones(lista []accion) bool {
	if b, err := json.Marshal(lista); err != nil || len(b) > topeDeAcciones {
		return false
	}
	p.guardarJSON(guardadoDeAcciones, lista, false)
	return true
}

// ---- El diálogo de un paso ----

// pasoEnCurso es el paso que se está eligiendo, con lo que ya tenía.
type pasoEnCurso struct {
	pasoDeAccion
	// guardar: se está haciendo la acción, y no ejecutándola.
	guardar bool
	elegido *pasoDeAccion
	hecho   func(*pasoDeAccion)
}

// responder dice lo elegido, una vez; nil si se ha cancelado.
func (x *pasoEnCurso) responder() {
	if hecho := x.hecho; hecho != nil {
		x.hecho = nil
		hecho(x.elegido)
	}
}

// elegirPaso abre el diálogo de siempre de su operación, que en vez de aplicarla contesta lo
// elegido.
func (p *Pantalla) elegirPaso(x pasoDeAccion, guardar bool, hecho func(*pasoDeAccion)) {
	tipo, _ := x.tipo()
	if tipo.dialogo == SinDialogo {
		hecho(&x)
		return
	}
	p.mostrarDialogoDe(tipo.dialogo, nil, &pasoEnCurso{pasoDeAccion: x, guardar: guardar, hecho: hecho})
}

// ---- Elegir una acción y cambiarla ----

type dialogoAcciones struct {
	dialogoDePaginas
	lista  []accion
	cual   int
	conOCR bool
	cambia *cambioDeAccion
	marcha *marchaDeAccion
	porDonde
	// clave y firmados valen para todos los documentos.
	clave    *ui.Entrada
	firmados bool
}

func nuevoDialogoAcciones(a *dialogoAbierto) *dialogoAcciones {
	d := &dialogoAcciones{dialogoDePaginas: dialogoDePaginas{a: a}, lista: a.p.leerAcciones(), clave: entradaDialogo("", 0)}
	d.porDonde = nuevoPorDonde(a, a.p.doc.Ruta(), 3, func() { a.apagar(d.sinNada()) })
	_, clave := a.p.doc.paraElMotor()
	d.clave.Rotulo = a.t("pdf.actions.password")
	d.clave.Contrasena(true)
	d.clave.PonerTexto(clave)
	a.p.estadoDelOCR(func(e EstadoOCR) {
		if d.conOCR = e.Disponible; d.cambia != nil && a.abierto() {
			a.rehacer()
		}
	})
	return d
}

func (d *dialogoAcciones) elegida() *accion {
	if d.cual < len(d.lista) {
		return &d.lista[d.cual]
	}
	return nil
}

func (d *dialogoAcciones) vista(ancho float32) fyne.CanvasObject {
	switch {
	case d.marcha != nil:
		return d.marchaVista(ancho)
	case d.cambia != nil:
		return d.cambiarVista(ancho)
	}
	return d.ejecutarVista(ancho)
}

// titular pone el título y qué hace cerrar en cada una de las tres vistas.
func (d *dialogoAcciones) titular(titulo string, alCerrar func()) {
	if d.a.dlg != nil {
		d.a.dlg.Titulo, d.a.dlg.AlCerrar = titulo, alCerrar
	}
}

// poner guarda la lista y deja elegida esa.
func (d *dialogoAcciones) poner(lista []accion, cual int) {
	d.lista, d.cual, d.a.fallo = lista, cual, ""
	if !d.a.p.guardarAcciones(lista) {
		d.a.fallo = d.a.t("pdf.actions.tooBig")
	}
	d.a.rehacer()
}

func (d *dialogoAcciones) mando(icono iconos.Icono, rotulo string, f func()) *ui.BotonIcono {
	return botonBarra(icono, rotulo, ui.LadoIconoSM, iconos.TallaXS, f)
}

// cualVista es el desplegable de las acciones y lo que se hace con ellas.
func (d *dialogoAcciones) cualVista(ancho float32) fyne.CanvasObject {
	a := d.a
	nueva := d.mando(iconos.Mas, a.t("pdf.actions.new"), func() { d.cambiar(accion{}, len(d.lista)) })
	x := d.elegida()
	if x == nil {
		return container.New(alPrincipio{}, nueva)
	}
	mandos := container.New(ui.Fila{Hueco: tema.Espacio(1)},
		d.mando(iconos.Lapiz, a.t("action.edit"), func() { d.cambiar(*x, d.cual) }),
		d.mando(iconos.Copias, a.t("slides.layout.duplicate"), func() {
			d.cambiar(accion{Nombre: x.Nombre + " 2", Pasos: x.Pasos}, len(d.lista))
		}),
		d.mando(iconos.Papelera, a.t("tile.delete"), func() {
			a.p.confirmar(a.p.tv("pdf.actions.delete.confirm", i18n.Vars{"name": x.Nombre}), a.t("tile.delete"), func() {
				d.poner(slices.Delete(slices.Clone(d.lista), d.cual, d.cual+1), max(0, d.cual-1))
			})
		}),
		nueva)
	nombres := make([]string, len(d.lista))
	for i, x := range d.lista {
		nombres[i] = x.Nombre
	}
	cabe := ancho - mandos.MinSize().Width - tema.Espacio(2)
	s := selectorDialogo(nombres, d.cual, cabe, func(i int) { d.cual = i; a.rehacer() })
	s.Rotulo = a.t("pdf.actions.which")
	campo := etiquetado(s.Rotulo, cabe, s)
	return container.New(ui.Fila{Hueco: tema.Espacio(2)}, campo,
		container.New(ui.Margen{Arr: max(0, campo.MinSize().Height-mandos.MinSize().Height)}, mandos))
}

// pasosVista son los pasos, para leerlos.
func (d *dialogoAcciones) pasosVista(pasos []pasoDeAccion, ancho float32) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	filas := make([]fyne.CanvasObject, len(pasos))
	for i, x := range pasos {
		filas[i] = ui.NuevoParrafo(strconv.Itoa(i+1)+". "+x.nombre(d.a.t), tema.TextoXS, ui.Normal, "text", v).A(ancho)
	}
	return container.New(ui.Columna{}, filas...)
}

// cambioDeAccion es la que se está haciendo o cambiando.
type cambioDeAccion struct {
	// en es su sitio en la lista, y titulo, cómo se llamaba.
	en     int
	titulo string
	nombre *ui.Entrada
	pasos  []*pasoEnLista
	// tipo es el rótulo del paso que se añadiría, y nuevo, donde se elige.
	tipo  string
	nuevo *ui.Selector
}

type pasoEnLista struct {
	pasoDeAccion
	*mandosDeOrden
}

func (d *dialogoAcciones) cambiar(x accion, en int) {
	c := &cambioDeAccion{en: en, titulo: x.Nombre, nombre: entradaDialogo("", 0)}
	c.nombre.Rotulo = d.a.t("common.name")
	c.nombre.PonerTexto(x.Nombre)
	c.nombre.AlCambiar(func(string) { d.sePuedeGuardar() })
	for _, paso := range x.Pasos {
		c.pasos = append(c.pasos, d.enLista(paso))
	}
	d.cambia, d.a.fallo = c, ""
	d.a.rehacer()
}

func (d *dialogoAcciones) enLista(x pasoDeAccion) *pasoEnLista {
	l := &pasoEnLista{pasoDeAccion: x}
	l.mandosDeOrden = d.a.mandosDeOrden(x.nombre(d.a.t), func(paso int) {
		pasos := d.cambia.pasos
		i := slices.Index(pasos, l)
		pasos[i], pasos[i+paso] = pasos[i+paso], pasos[i]
	})
	return l
}

// exporta dice si acaba exportándolo.
func (c *cambioDeAccion) exporta() bool {
	return len(c.pasos) > 0 && c.pasos[len(c.pasos)-1].esElUltimo()
}

func (c *cambioDeAccion) hecha() bool { return c.nombre.Texto() != "" && len(c.pasos) > 0 }

func (d *dialogoAcciones) sePuedeGuardar() {
	if b := d.a.botonAplicar; b != nil && d.cambia != nil {
		b.Inerte = !d.cambia.hecha()
		b.Refresh()
	}
}

func (d *dialogoAcciones) cambiarVista(ancho float32) fyne.CanvasObject {
	a, c := d.a, d.cambia
	titulo := c.titulo
	if titulo == "" {
		titulo = a.t("pdf.actions.new")
	}
	d.titular(titulo, d.dejarDeCambiar)
	c.nombre.Ancho = ancho
	partes := append(make([]fyne.CanvasObject, 0, len(c.pasos)+2), etiquetado(c.nombre.Rotulo, ancho, c.nombre))
	for i, x := range c.pasos {
		partes = append(partes, d.pasoVista(i, x, ancho))
	}
	partes = append(partes, d.anadirVista(ancho))
	d.pie(a.t("action.save"), !c.hecha(), d.guardarCambio)
	return d.montar(partes...)
}

func (d *dialogoAcciones) dejarDeCambiar() {
	d.cambia = nil
	d.a.rehacer()
}

func (d *dialogoAcciones) guardarCambio() {
	c := d.cambia
	x := accion{Nombre: c.nombre.Texto()}
	for _, paso := range c.pasos {
		x.Pasos = append(x.Pasos, paso.pasoDeAccion)
	}
	lista := slices.Clone(d.lista)
	if c.en < len(lista) {
		lista[c.en] = x
	} else {
		lista = append(lista, x)
	}
	d.cambia = nil
	d.poner(lista, c.en)
}

// pasoVista es un paso de la que se cambia: su nombre, sus mandos y si se pregunta.
func (d *dialogoAcciones) pasoVista(i int, x *pasoEnLista, ancho float32) fyne.CanvasObject {
	a, c := d.a, d.cambia
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	nombre := x.nombre(a.t)
	switch {
	case x.esElUltimo():
		x.enSitio(0, 1)
	case c.exporta():
		x.enSitio(i, len(c.pasos)-1)
	default:
		x.enSitio(i, len(c.pasos))
	}
	mandos := []fyne.CanvasObject{x.subir, x.bajar}
	tipo, _ := x.tipo()
	if tipo.dialogo != SinDialogo {
		mandos = append(mandos, d.mando(iconos.Lapiz, a.t("action.edit")+": "+nombre, func() {
			a.p.elegirPaso(x.pasoDeAccion, true, func(otro *pasoDeAccion) {
				if otro != nil {
					otro.Preguntar = x.Preguntar
					c.pasos[slices.Index(c.pasos, x)] = d.enLista(*otro)
					a.rehacer()
				}
			})
		}))
	}
	mandos = append(mandos, d.mando(iconos.Cerrar, a.t("action.removeItem")+": "+nombre, func() {
		c.pasos = slices.DeleteFunc(c.pasos, func(o *pasoEnLista) bool { return o == x })
		a.rehacer()
		if lienzo := fyne.CurrentApp().Driver().CanvasForObject(a.cuerpo); lienzo != nil {
			lienzo.Focus(c.nuevo)
		}
	}))
	m := tema.Espacio(2)
	dentro := ancho - 2*(m+tema.Borde)
	fila := container.New(ui.Fila{Hueco: tema.Espacio(1)}, mandos...)
	texto := ui.NuevoParrafo(strconv.Itoa(i+1)+". "+nombre, tema.TextoSM, ui.Normal, "text", v)
	filas := []fyne.CanvasObject{texto.A(dentro), fila}
	if cabe := dentro - m - fila.MinSize().Width; cabe >= tema.Espacio(32) {
		filas = []fyne.CanvasObject{container.New(filaCentrada{hueco: m}, texto.A(cabe), fila)}
	}
	switch {
	case x.Op == "proteger":
		filas = append(filas, notaDialogo(a.t("pdf.actions.password.later"), dentro))
	case x.Op == opProtegerCertificado:
		filas = append(filas,
			notaDialogo(a.t("pdf.batch.protectCertLast"), dentro),
			casillaDeDialogo(a.t("pdf.actions.ask"), x.Preguntar, dentro, func(si bool) { x.Preguntar = si }))
	case tipo.dialogo != SinDialogo:
		filas = append(filas, casillaDeDialogo(a.t("pdf.actions.ask"), x.Preguntar, dentro, func(si bool) { x.Preguntar = si }))
	}
	return nuevoRecuadroDe(container.New(ui.Columna{Hueco: tema.Espacio(1)}, filas...), ancho)
}

// anadirVista es elegir el paso que se añade.
func (d *dialogoAcciones) anadirVista(ancho float32) fyne.CanvasObject {
	a, c := d.a, d.cambia
	elegido := 0
	tipos := slices.DeleteFunc(slices.Clone(tiposDePaso), func(t tipoDePaso) bool {
		return t.paso.Op == "reconocer-texto" && !d.conOCR || t.paso.esElUltimo() && c.exporta()
	})
	rotulos := make([]string, len(tipos))
	for i, t := range tipos {
		rotulos[i] = a.t(t.rotulo)
		if t.rotulo == c.tipo {
			elegido = i
		}
	}
	anadir := ui.NuevoBoton(a.t("action.add"), func() {
		a.p.elegirPaso(tipos[c.nuevo.Elegida].paso, true, func(x *pasoDeAccion) {
			if x != nil {
				en := len(c.pasos)
				if c.exporta() {
					en--
				}
				c.pasos = slices.Insert(c.pasos, en, d.enLista(*x))
				a.rehacer()
			}
		})
	}).Con(ui.Secundario, ui.TallaMD)
	anadir.Inerte = len(c.pasos) >= topeDePasos
	cabe := ancho - anadir.MinSize().Width - tema.Espacio(2)
	c.nuevo = selectorDialogo(rotulos, elegido, cabe, func(i int) { c.tipo = tipos[i].rotulo })
	c.nuevo.Rotulo = a.t("pdf.actions.step.new")
	campo := etiquetado(c.nuevo.Rotulo, cabe, c.nuevo)
	return container.New(ui.Fila{Hueco: tema.Espacio(2)}, campo,
		container.New(ui.Margen{Arr: max(0, campo.MinSize().Height-anadir.MinSize().Height)}, anadir))
}
