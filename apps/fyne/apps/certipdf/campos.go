// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Propuesta es un campo que el motor cree ver en la página (`op: detectar`): se PROPONE,
// y crearlo es otro paso.
type Propuesta struct {
	Tipo     string `json:"tipo"`
	Pagina   int    `json:"pagina"`
	Rect     Rect   `json:"rect"`
	Etiqueta string `json:"etiqueta,omitempty"`
}

// panelCampos es `Campos` de `Paneles.tsx`: el formulario del documento para rellenarlo,
// o, si no tiene ni un campo, `DetectarCampos`.
type panelCampos struct {
	l *PanelLateral

	// DetectarCampos: nil es que no se ha buscado todavía.
	propuestas []Propuesta
	buscando   bool
	errorDet   string
	detectar   *Accion

	// verRecordadas: está abierta la lista de lo recordado (entradasrecordadas.go).
	verRecordadas bool

	vista *fyne.Container
}

func (l *PanelLateral) campos() fyne.CanvasObject {
	if l.camposP == nil {
		l.camposP = &panelCampos{l: l, vista: container.New(ui.Columna{})}
	}
	l.camposP.rehacer()
	return l.camposP.vista
}

func (c *panelCampos) t(clave string) string { return c.l.t(clave, nil) }

func (c *panelCampos) rehacer() {
	r := c.l.respuestas()
	r.enPanel = map[string][]func(){}
	campos := slices.DeleteFunc(slices.Clone(c.l.c.Campos), func(x Campo) bool { return x.Tipo == "boton" && !deImagen(x) })
	if len(campos) == 0 {
		// Un impreso SIN campos es justo donde la detección vale: la solicitud en papel
		// escaneada, con rayas y cuadraditos y ni un campo.
		c.vista.Objects = []fyne.CanvasObject{c.detectarCampos()}
	} else {
		c.vista.Objects = []fyne.CanvasObject{c.formulario(campos)}
	}
	c.vista.Refresh()
}

// formulario es el `<form class="flex flex-col gap-2">`.
func (c *panelCampos) formulario(campos []Campo) fyne.CanvasObject {
	l, ancho := c.l, anchoUtil()
	var filas []fyne.CanvasObject
	if !l.c.Permisos.RellenarCampos && l.c.Permisos.SoloConClaveDeDueno {
		filas = append(filas, avisoAmbar(c.t("pdf.blocked.fill"), ancho))
	}
	if l.c.XFA == "dinamico" {
		filas = append(filas, avisoAmbar(c.t("pdf.fields.xfaDynamic"), ancho))
	}
	if p := l.pant; p != nil {
		resaltar := nuevaCasillaNativa(c.t("pdf.fields.highlight"), !p.sinResaltar, func(si bool) {
			p.sinResaltar = !si
			p.repintarCampos()
		})
		resaltar.esc, resaltar.hueco, resaltar.tinta = tema.TextoXS, tema.Espacio(2), "text"
		filas = append(filas, container.New(alPrincipio{}, resaltar))
		if p.recuerdaEntradas() {
			filas = append(filas, c.recordadas(p, ancho))
		}
	}
	for _, x := range campos {
		filas = append(filas, c.campoEditable(x, ancho))
	}
	guardar := botonPrimario(c.t("pdf.fields.save"), tema.TextoXS, tema.Espacio(2), tema.Espacio(1.5), func() {
		c.guardar()
	})
	exportar := botonPanel(c.t("pdf.fields.export"), tema.TextoXS, tema.Espacio(1.5), c.exportar)
	importar := botonPanel(c.t("pdf.fields.import"), tema.TextoXS, tema.Espacio(1.5), c.importar)
	aplanar := botonPanel(c.t("pdf.fields.flatten"), tema.TextoXS, tema.Espacio(1.5), c.aplanar)
	botones := []*Accion{guardar, exportar, importar, aplanar}
	for _, b := range botones {
		b.Inerte = l.trabajando()
	}
	filas = append(filas,
		container.New(ui.Margen{Arr: tema.Espacio(1)}, repartirFila(botones, 0, ancho, tema.Espacio(2))),
		c.filaRestablecer(ancho), c.filaDeHojas(ancho))
	forma := container.New(ui.Columna{Hueco: tema.Espacio(2)}, filas...)
	// El `<form onSubmit>`: Intro en un campo guarda, como «Guardar».
	conIntro(forma, func() {
		if !l.trabajando() {
			c.guardar()
		}
	})
	return forma
}

// campoEditable es `CampoEditable`: la etiqueta con su «Página N» a la derecha, y el
// control que pida el tipo.
func (c *panelCampos) campoEditable(x Campo, ancho float32) fyne.CanvasObject {
	r := c.l.respuestas()
	poner := func(v string) { r.poner(x, v) }
	valor := r.valor(x)
	// alDia pone en el control lo que se haya escrito en la página.
	alDia := func(string) {}
	var control fyne.CanvasObject
	switch {
	case x.Tipo == "firma":
		control = c.campoDeFirma(x, ancho)
	case x.Tipo == "boton":
		control, alDia = c.campoDeImagen(x, ancho)
	case x.Tipo == "lista" && x.Multiple:
		control, alDia = c.listaMultiple(x)
	case x.Tipo == "casilla" || (x.Tipo == "opcion" && len(x.Opciones) == 0):
		marcada := func(v string) bool { return v != "" && v != "Off" }
		casilla := nuevaCasillaNativa(c.t("pdf.fields.checked"), marcada(valor), func(si bool) {
			if si {
				poner("si")
			} else {
				poner("")
			}
		})
		casilla.esc, casilla.hueco, casilla.tinta = tema.TextoXS, tema.Espacio(2), "text"
		casilla.Inerte = x.SoloLectura
		alDia = func(v string) { casilla.marcada = marcada(v); casilla.Refresh() }
		control = container.New(ui.Margen{Arr: tema.Espacio(0.5)}, container.New(alPrincipio{}, casilla))
	case x.Tipo == "lista" || (x.Tipo == "desplegable" && !x.Editable) || x.Tipo == "opcion":
		// Un grupo de radio con opciones es elegir una entre varias, igual que una
		// lista: como casilla solo se podía marcar la primera.
		opciones := append([]string{c.t("pdf.fields.choose")}, x.Opciones...)
		s := ui.NuevoSelector(opciones, func(k int) {
			if k == 0 {
				poner("")
			} else {
				poner(x.Opciones[k-1])
			}
		})
		alDia = func(v string) { s.Elegida = slices.Index(x.Opciones, v) + 1; s.Refresh() }
		s.Elegida = slices.Index(x.Opciones, valor) + 1
		s.Propio = &ui.SelectorPropio{Campo: campoPanel(tema.Espacio(1)), Alto: ui.SueloTactil(ui.AltoSelectNativoXS)}
		s.Ancho = ancho
		s.Inerte(x.SoloLectura)
		control = s
	case x.VariasLineas:
		a := ui.NuevaAreaTexto("")
		a.Filas = 3
		a.ConPropia(campoPanel(tema.Espacio(1)))
		a.Radio, a.Ancho = tema.RadioMD, ancho
		a.PonerTexto(valor)
		ayuda, avisar := c.ayuda(x, ancho, func(mal bool) { a.Invalida = mal; a.Refresh() })
		alEscribirEn(&a.Entrada, x, r)
		c.l.pant.revisarCampo(&a.Entrada, x)
		alDia = func(v string) { ponerTexto(&a.Entrada, v); avisar() }
		a.Inerte(x.SoloLectura)
		// Un `<textarea>` es `inline-block` y va en una línea: el navegador le deja
		// debajo el trozo de caja de línea que queda bajo la base. Medido a rem16: 6.
		control = container.New(ui.Columna{}, container.New(ui.Margen{Abj: 6}, a), ayuda)
	default:
		e := nuevoCampoPanel("", tema.Espacio(1), tema.RadioMD, ancho)
		e.Contrasena(x.Contrasena)
		e.PonerTexto(valor)
		ayuda, avisar := c.ayuda(x, ancho, func(mal bool) { e.Invalida = mal; e.Refresh() })
		alEscribirEn(e, x, r)
		c.l.pant.revisarCampo(e, x)
		alDia = func(v string) { ponerTexto(e, v); avisar() }
		// Un campo calculado lo pone el motor al rellenar: escribir en él no sirve.
		e.Inerte(x.SoloLectura || x.Calculado)
		var campo fyne.CanvasObject = e
		if x.Editable && !x.SoloLectura {
			campo = conOpciones(e, x.Opciones)
		}
		if eligeDia(x) {
			campo = c.conCalendario(e, x)
		}
		control = container.New(ui.Columna{}, campo, ayuda)
	}
	r.enPanel[x.Nombre] = append(r.enPanel[x.Nombre], func() { alDia(r.valor(x)) })
	return container.New(ui.Columna{}, c.etiqueta(x, ancho), control)
}

// listaMultiple son varias opciones a la vez: una casilla por cada una. El valor las lleva
// una por línea, en el orden de la lista, que es como las lee y las escribe el motor.
func (c *panelCampos) listaMultiple(x Campo) (fyne.CanvasObject, func(string)) {
	r := c.l.respuestas()
	elegida := func(v, o string) bool { return slices.Contains(strings.Split(v, "\n"), o) }
	casillas := make([]*casillaNativa, 0, len(x.Opciones))
	filas := make([]fyne.CanvasObject, 0, len(x.Opciones))
	for _, o := range x.Opciones {
		casilla := nuevaCasillaNativa(o, elegida(r.valor(x), o), func(si bool) {
			r.poner(x, conOpcionDeLista(x.Opciones, r.valor(x), o, si))
		})
		casilla.esc, casilla.hueco, casilla.tinta = tema.TextoXS, tema.Espacio(2), "text"
		casilla.Inerte = x.SoloLectura
		casillas = append(casillas, casilla)
		filas = append(filas, container.New(alPrincipio{}, casilla))
	}
	return container.New(ui.Margen{Arr: tema.Espacio(0.5)}, container.NewVBox(filas...)), func(v string) {
		for i, casilla := range casillas {
			casilla.marcada = elegida(v, x.Opciones[i])
			casilla.Refresh()
		}
	}
}

// campoDeFirma: un campo de firma no se escribe, se firma, como en Foxit al pulsarlo. Ya
// firmado, se dice; vacío, se ofrece firmar en él.
func (c *panelCampos) campoDeFirma(x Campo, ancho float32) fyne.CanvasObject {
	if x.Firma != nil && x.Firma.Firmado {
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		return ui.NuevoParrafo(c.t("pdf.fields.signed"), tema.TextoXS, ui.Normal, "success-text", v).A(ancho)
	}
	b := botonPanel(c.t("pdf.fields.signHere"), tema.TextoXS, tema.Espacio(1), func() {
		if p := c.l.pant; p != nil && !c.l.trabajando() {
			p.firmarEnCampo(x)
		}
	})
	b.PX, b.Inerte = tema.Espacio(2), x.SoloLectura || c.l.trabajando() || c.l.pant == nil
	// En el sitio de la entrada de texto que era: mismo ancho, mismo alto.
	return container.New(anchoFijo{ancho: ancho}, b)
}

// ayuda es el `<p class="text-2xs mt-0.5">` de debajo del campo: por qué no vale lo escrito
// o, si no hay nada que decir, un ejemplo. Sin nada de eso no ocupa sitio. Devuelve también
// con qué ponerlo al día al teclear: rehacer el panel quitaría el foco del campo.
func (c *panelCampos) ayuda(x Campo, ancho float32, marcar func(bool)) (fyne.CanvasObject, func()) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p := ui.NuevoParrafo("", tema.Texto2XS, ui.Normal, "text-muted", v).A(ancho)
	caja := container.New(ui.Margen{Arr: tema.Espacio(0.5)}, p)
	pista := ""
	if x.Formato != nil && x.Formato.Ejemplo != "" {
		pista = c.l.t("pdf.fields.hint", i18n.Vars{"example": x.Formato.Ejemplo})
	}
	poner := func(primera bool) {
		problema := c.l.problemaDeCampo(x)
		texto, tinta := pista, "text-muted"
		if problema != "" {
			texto, tinta = problema, "danger-text"
		}
		if !primera && texto == p.Texto {
			return
		}
		p.Texto, p.Tinta = texto, tema.Color(tinta, v)
		caja.Hidden = texto == ""
		marcar(problema != "")
		if !primera {
			p.Refresh()
			c.vista.Refresh()
		}
	}
	poner(true)
	return caja, func() { poner(false) }
}

// textoDeReparo es el aviso al vuelo, con el rango en los números del idioma.
func (l *PanelLateral) textoDeReparo(reparo string, f *FormatoCampo) string {
	numero := func(n *float64) string {
		if n == nil {
			return ""
		}
		return i18n.FormatNumber(l.idioma(), *n)
	}
	clave := map[string]string{
		"formato": "pdf.fields.invalid.format",
		"rango":   "pdf.fields.invalid.range",
		"minimo":  "pdf.fields.invalid.min",
		"maximo":  "pdf.fields.invalid.max",
	}[reparo]
	if clave == "" {
		return ""
	}
	return l.t(clave, i18n.Vars{"min": numero(f.Minimo), "max": numero(f.Maximo)})
}

// CampoRechazado es el campo que el motor no admitió al guardar (`pdf_field_invalid`),
// con el aviso del propio impreso si lo trae.
type CampoRechazado struct{ Campo, Aviso string }

// campoRechazado es `campoRechazado` de campos.ts: el campo sale de los params del
// error, no de la frase. Nil si el fallo es de otra cosa.
func campoRechazado(err error) *CampoRechazado {
	var e *api.Error
	if !errors.As(err, &e) || e.Code() != "pdf_field_invalid" || e.Param("field") == "" {
		return nil
	}
	return &CampoRechazado{Campo: e.Param("field"), Aviso: e.Param("alert")}
}

// reparoDeValor es `reparoDeValor` de campos.ts: «formato», «rango», «minimo»,
// «maximo» o nada. Es un aviso, no un veto: Admite es necesaria y no suficiente, y al
// guardar decide el motor. Una expresión que no compila no avisa de todo.
func reparoDeValor(f *FormatoCampo, valor string) string {
	if f == nil || valor == "" {
		return ""
	}
	if f.Admite != "" {
		if re, err := regexp.Compile(f.Admite); err == nil && !re.MatchString(valor) {
			return "formato"
		}
	}
	n, ok := numeroDeCampo(valor)
	if !ok || ((f.Minimo == nil || n >= *f.Minimo) && (f.Maximo == nil || n <= *f.Maximo)) {
		return ""
	}
	switch {
	case f.Minimo != nil && f.Maximo != nil:
		return "rango"
	case f.Minimo != nil:
		return "minimo"
	}
	return "maximo"
}

// reNumeroDeCampo es lo que el motor lee como número: una coma decimal vale, y con
// punto y coma a la vez no es número.
var reNumeroDeCampo = regexp.MustCompile(`^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?$`)

func numeroDeCampo(valor string) (float64, bool) {
	s := strings.Replace(strings.TrimSpace(valor), ",", ".", 1)
	if !reNumeroDeCampo.MatchString(s) {
		return 0, false
	}
	n, err := strconv.ParseFloat(s, 64)
	return n, err == nil && !math.IsInf(n, 0)
}

// etiqueta es el `<label class="text-text-muted text-2xs flex items-baseline
// justify-between gap-2">`: el nombre recortado con su asterisco si es obligatorio, y el
// enlace a la página pegado a la derecha.
func (c *panelCampos) etiqueta(x Campo, ancho float32) fyne.CanvasObject {
	n := x.Pagina + 1
	ir := enlaceBoton(c.l.t("pdf.page.n", i18n.Vars{"n": c.l.c.NombreDePagina(n)}), "primary-text", func() {
		if p := c.l.pant; p != nil {
			if vistos := p.panel.respuestas().sitiosVistos(x); len(vistos) > 0 {
				p.enfocarCampo(vistos[0])
			}
		}
		if c.l.AlIrA != nil {
			c.l.AlIrA(n)
		}
	})
	texto := x.Etiqueta
	if texto == "" {
		texto = x.Nombre
	}
	cabe := ancho - MedidaAccion(ir).Width - tema.Espacio(2)
	asterisco := ui.Medir("*", tema.Texto2XS, ui.Normal).Width + tema.Espacio(0.5)
	var izq fyne.CanvasObject
	if x.Obligatorio && ui.Medir(texto, tema.Texto2XS, ui.Normal).Width+asterisco <= cabe {
		izq = container.New(ui.Fila{Hueco: tema.Espacio(0.5)},
			ui.NuevoRotulo(texto, tema.Texto2XS, ui.Normal, "text-muted"),
			ui.NuevoRotulo("*", tema.Texto2XS, ui.Normal, "danger-text"))
	} else {
		// Recortado, el asterisco va detrás de los puntos suspensivos: no se ve, como
		// en la web, donde es parte del mismo `truncate`.
		izq = rotuloRecortado(texto, tema.Texto2XS, ui.Normal, "text-muted", cabe)
	}
	return container.New(aLosLados{}, izq, ir)
}

func (c *panelCampos) guardar() {
	if p := c.l.pant; p != nil {
		p.guardarRespuestas()
	}
}

// ficheroXFDF es el nombre con el que se descargan las respuestas, el de la web
// (`descargarBlob(b, 'datos.xfdf')`), y el de la parte que se le manda al motor al
// importar. Va en dos trozos porque es un nombre de fichero y no un texto: escrito
// entero tiene forma de clave del catálogo, y el guardián de `catalogos` lo buscaría
// en los mensajes.
const ficheroXFDF = "datos" + ".xfdf"

// conOpcionDeLista es el valor de una lista de selección múltiple tras marcar o
// desmarcar una opción: las elegidas, una por línea y en el orden de la lista.
func conOpcionDeLista(opciones []string, valor, opcion string, marcada bool) string {
	antes := strings.Split(valor, "\n")
	var elegidas []string
	for _, o := range opciones {
		if (o == opcion && marcada) || (o != opcion && slices.Contains(antes, o)) {
			elegidas = append(elegidas, o)
		}
	}
	return strings.Join(elegidas, "\n")
}

// filaRestablecer va debajo de las acciones, como en la web: «Restablecer» y, detrás,
// los botones «Borrar» del propio impreso, cuyo ResetForm hace lo que en Acrobat.
func (c *panelCampos) filaRestablecer(ancho float32) fyne.CanvasObject {
	bs := []*Accion{botonPanel(c.t("pdf.fields.reset"), tema.TextoXS, tema.Espacio(1.5), func() {
		c.l.respuestas().restablecer(Restablecimiento{})
	})}
	for _, x := range c.l.c.Campos {
		if x.Tipo != "boton" || x.Restablece == nil {
			continue
		}
		rotulo := x.Etiqueta
		if rotulo == "" && len(x.Sitios) > 0 && x.Sitios[0].Rotulo != nil {
			rotulo = *x.Sitios[0].Rotulo
		}
		if rotulo == "" {
			rotulo = x.Nombre[strings.LastIndex(x.Nombre, ".")+1:]
		}
		accion := *x.Restablece
		bs = append(bs, botonPanel(rotulo, tema.TextoXS, tema.Espacio(1.5), func() {
			c.l.respuestas().restablecer(accion)
		}))
	}
	for _, b := range bs {
		b.Inerte = c.l.trabajando()
	}
	return repartirFila(bs, -1, ancho, tema.Espacio(2))
}

// restablecerCampos vuelve a su valor por defecto cada campo que alcanza la acción. Los
// botones no tienen valor y las firmas no se tocan.
func restablecerCampos(campos []Campo, valores map[string]string, r Restablecimiento) map[string]string {
	alcanza := func(nombre string) bool {
		if len(r.Campos) == 0 {
			return true
		}
		nombrado := slices.ContainsFunc(r.Campos, func(n string) bool {
			return nombre == n || strings.HasPrefix(nombre, n+".")
		})
		return nombrado != r.Excepto
	}
	out := make(map[string]string, len(valores))
	maps.Copy(out, valores)
	for _, x := range campos {
		if x.Tipo == "boton" || x.Tipo == "firma" || !alcanza(x.Nombre) {
			continue
		}
		out[x.Nombre] = x.PorDefecto
	}
	return out
}

// cambiosDe es lo que hay que guardar: solo lo que es distinto de lo que trae el documento, o de lo que
// ya se ha guardado en él.
func cambiosDe(campos []Campo, escrito, guardado map[string]string) map[string]string {
	r := map[string]string{}
	for _, x := range campos {
		sin := x
		sin.Valor = escrito[x.Nombre]
		if v, ok := guardado[x.Nombre]; ok {
			x.Valor = v
		}
		if _, ok := escrito[x.Nombre]; ok && !x.Calculado && valorDelDocumento(sin) != valorDelDocumento(x) {
			r[x.Nombre] = escrito[x.Nombre]
		}
	}
	return r
}

// exportar saca las respuestas en XFDF y las deja en descargas como `datos.xfdf`, que es
// lo que hace `descargarBlob`. Un fallo no dice nada, como en la web.
func (c *panelCampos) exportar() {
	p := c.l.pant
	if p == nil || p.doc == nil {
		return
	}
	p.conLasRespuestas(func() {
		doc := p.doc
		go func() {
			ctx, parar := context.WithTimeout(p.ctx, plazo)
			defer parar()
			datos, err := doc.Binario(ctx, "/pdf/form", map[string]string{"op": "exportar-datos"})
			if err != nil {
				return
			}
			if carpeta, err := ficheros.Carpeta(); err == nil {
				_, _ = ficheros.Guardar(carpeta, ficheroXFDF, bytes.NewReader(datos))
			}
		}()
	})
}

// importar pide un XFDF con el selector del sistema —filtrado como el `accept=".xfdf,
// application/vnd.adobe.xfdf,text/xml"` de la web— y lo vuelca en una copia.
func (c *panelCampos) importar() {
	p := c.l.pant
	if p == nil || p.doc == nil {
		return
	}
	p.traerFichero(c.t("pdf.fields.import"), api.PDFCambio{Op: "importar-datos", Sufijo: c.t("pdf.suffix.form")}, c.t("pdf.fields.imported"))
}

// traerFichero pide un XFDF o un FDF con el selector del sistema y aplica con él el cambio.
func (p *Pantalla) traerFichero(titulo string, cambio api.PDFCambio, mensaje string) {
	go func() {
		rutas, err := ficheros.ElegirConTipos(titulo, "xfdf", "xml", "fdf")
		if err != nil || len(rutas) == 0 {
			return
		}
		datos, err := os.ReadFile(rutas[0])
		if err != nil {
			return
		}
		cambio.Partes = []api.PDFParte{{Campo: "datos", Nombre: ficheroXFDF, Datos: datos}}
		fyne.Do(func() { p.Aplicar(cambio, mensaje, nil) })
	}()
}

// aplanar destruye los campos editables: se pregunta antes, con el diálogo de la casa.
func (c *panelCampos) aplanar() {
	p := c.l.pant
	if p == nil {
		return
	}
	p.confirmarCon(c.t("pdf.fields.flatten.title"), c.t("pdf.fields.flatten.confirm"), c.t("pdf.fields.flatten"), func() {
		p.Aplicar(api.PDFCambio{Op: "aplanar-formulario", Sufijo: c.t("pdf.suffix.flattened")}, "", nil)
	})
}

// ---- DetectarCampos ----

// detectarCampos es `<div class="flex flex-col gap-2 p-1">`: qué pasa, qué se puede hacer
// y, tras buscar, lo encontrado con «Crear estos campos».
func (c *panelCampos) detectarCampos() fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	m := tema.Espacio(1)
	ancho := anchoUtil() - 2*m
	partes := []fyne.CanvasObject{
		ui.NuevoParrafo(c.t("pdf.fields.empty"), tema.TextoXS, ui.Normal, "text-subtle", v).A(ancho),
		ui.NuevoParrafo(c.t("pdf.detect.help"), tema.Texto2XS, ui.Normal, "text-subtle", v).A(ancho),
	}
	if c.errorDet != "" {
		partes = append(partes, ui.NuevoParrafo(c.errorDet, tema.Texto2XS, ui.Normal, "danger-text", v).A(ancho))
	}
	c.detectar = nil
	switch {
	case c.propuestas == nil:
		c.detectar = botonPanel(c.rotuloDetectar(), tema.TextoXS, tema.Espacio(1.5), c.buscar)
		c.detectar.Inerte = c.buscando
		partes = append(partes, container.New(alPrincipio{}, c.detectar))
	case len(c.propuestas) == 0:
		partes = append(partes, ui.NuevoParrafo(c.t("pdf.detect.none"), tema.Texto2XS, ui.Normal, "text-subtle", v).A(ancho))
	default:
		filas := make([]fyne.CanvasObject, 0, len(c.propuestas))
		for _, pr := range c.propuestas {
			filas = append(filas, c.filaPropuesta(pr, ancho))
		}
		crear := botonPrimario(c.t("pdf.detect.create"), tema.TextoXS, tema.Espacio(3), tema.Espacio(1.5), c.crear)
		cancelar := botonPanel(c.l.t("action.cancel", nil), tema.TextoXS, tema.Espacio(1.5), func() {
			c.propuestas = nil
			c.rehacer()
		})
		partes = append(partes,
			ui.NuevoParrafo(c.l.t("pdf.detect.found", i18n.Vars{"count": len(c.propuestas)}), tema.TextoXS, ui.Normal, "text", v).A(ancho),
			// `max-h-56 overflow-auto space-y-1`.
			container.New(topeAlto{alto: tema.Espacio(56)}, container.NewVScroll(container.New(ui.Columna{Hueco: tema.Espacio(1)}, filas...))),
			repartirFila([]*Accion{crear, cancelar}, -1, ancho, tema.Espacio(2)),
		)
	}
	return container.New(ui.Margen{Izq: m, Arr: m, Der: m, Abj: m}, container.New(ui.Columna{Hueco: tema.Espacio(2)}, partes...))
}

func (c *panelCampos) rotuloDetectar() string {
	if c.buscando {
		return c.t("pdf.detect.searching")
	}
	return c.l.t("pdf.detect.run", i18n.Vars{"n": strconv.Itoa(c.l.PaginaActual)})
}

// alCambiarPagina rehace el rótulo del botón, que dice en qué página va a buscar.
func (c *panelCampos) alCambiarPagina() {
	if c.detectar != nil {
		c.detectar.Texto = c.rotuloDetectar()
		c.detectar.Refresh()
	}
}

// filaPropuesta es el `<li class="bg-bg-subtle flex justify-between gap-2 rounded-sm
// px-2 py-1">`: la etiqueta recortada y el tipo.
func (c *panelCampos) filaPropuesta(pr Propuesta, ancho float32) fyne.CanvasObject {
	px, py := tema.Espacio(2), tema.Espacio(1)
	tipo := c.t(claveDeTipoCampo(pr.Tipo))
	nombre := pr.Etiqueta
	if nombre == "" {
		nombre = c.t("pdf.detect.unnamed")
	}
	cabe := ancho - 2*px - tema.Espacio(2) - ui.Medir(tipo, tema.Texto2XS, ui.Normal).Width
	fondo := ui.NuevoLiso("bg-subtle")
	fondo.Radio = tema.RadioSM
	fila := container.New(aLosLados{},
		rotuloRecortado(nombre, tema.Texto2XS, ui.Normal, "text", cabe),
		ui.NuevoRotulo(tipo, tema.Texto2XS, ui.Normal, "text-subtle"))
	return container.NewStack(fondo, container.New(ui.Margen{Izq: px, Arr: py, Der: px, Abj: py}, fila))
}

// claveDeTipoCampo es el nombre del tipo propuesto, con los rótulos del resto.
func claveDeTipoCampo(tipo string) string {
	switch tipo {
	case "casilla":
		return "pdf.field.kind.check"
	case "desplegable":
		return "pdf.field.kind.select"
	case "firma":
		return "pdf.field.kind.signature"
	}
	return "pdf.field.kind.text"
}

// buscar es `op: detectar-campos` sobre la página que se está mirando.
func (c *panelCampos) buscar() {
	p := c.l.pant
	if p == nil || p.doc == nil {
		return
	}
	c.buscando, c.errorDet = true, ""
	c.rehacer()
	doc, pagina := p.doc, c.l.PaginaActual
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var r struct {
			Propuestas []Propuesta `json:"propuestas"`
		}
		err := doc.Leer(ctx, "/pdf/form", map[string]string{"op": "detectar", "pagina": strconv.Itoa(pagina)}, &r)
		fyne.Do(func() {
			defer p.avisarRed()
			c.buscando = false
			if err != nil {
				c.errorDet = c.t("pdf.detect.failed")
			} else {
				c.propuestas = append([]Propuesta{}, r.Propuestas...)
			}
			c.rehacer()
		})
	}()
}

// crear escribe los propuestos (`op: crear-campos`, siempre en copia). La etiqueta de al
// lado es el mejor nombre que hay: «DNI» dice algo y «texto3» obliga a adivinar.
func (c *panelCampos) crear() {
	p := c.l.pant
	if p == nil || len(c.propuestas) == 0 {
		return
	}
	datos := make([]map[string]any, len(c.propuestas))
	for i, pr := range c.propuestas {
		nombre := pr.Etiqueta
		if nombre == "" {
			nombre = pr.Tipo + strconv.Itoa(i+1)
		}
		datos[i] = map[string]any{"tipo": pr.Tipo, "nombre": nombre, "pagina": pr.Pagina, "rect": pr.Rect}
	}
	p.Aplicar(api.PDFCambio{Op: "crear-campos", Datos: datos, Sufijo: c.t("pdf.suffix.form")}, c.t("pdf.saved.fieldsCreated"), nil)
}

// ---- piezas ----

// aLosLados es `flex items-center justify-between` con dos hijos: el primero a la
// izquierda y el segundo pegado a la derecha, cada uno a su medida y centrados en alto.
type aLosLados struct{}

func (aLosLados) MinSize(objs []fyne.CanvasObject) fyne.Size {
	a, b := objs[0].MinSize(), objs[1].MinSize()
	return fyne.NewSize(a.Width+b.Width, max(a.Height, b.Height))
}

func (aLosLados) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	a, b := objs[0].MinSize(), objs[1].MinSize()
	objs[0].Move(fyne.NewPos(0, (t.Height-a.Height)/2))
	objs[0].Resize(a)
	objs[1].Move(fyne.NewPos(t.Width-b.Width, (t.Height-b.Height)/2))
	objs[1].Resize(b)
}

// repartirFila es una fila `flex gap-*` de botones en un ancho conocido, con el
// algoritmo de CSS: cada uno a su texto y el que crece (`flex-1`; -1 si ninguno) se
// queda el sobrante. Si no caben, encogen todos a la vez en proporción a su ancho y
// nunca por debajo de su palabra más larga, y su rótulo se parte en renglones. Si ni así
// caben, se salen por la derecha, como en la web (el panel los corta). Todos al alto
// del más alto: el `align-items: stretch`.
func repartirFila(bs []*Accion, crece int, ancho, hueco float32) fyne.CanvasObject {
	n := len(bs)
	maxc, minc, base := make([]float32, n), make([]float32, n), make([]float32, n)
	for i, a := range bs {
		e := 2*a.PX + 2*bordeAccion(a)
		base[i] = ui.Medir(a.Texto, a.Escalon, a.Peso).Width
		maxc[i] = base[i] + e
		minc[i] = palabraMasLarga(a.Texto, a.Escalon, a.Peso) + e
	}
	anchos := anchosFlex(maxc, minc, base, crece, ancho-hueco*float32(n-1))
	var alto float32
	objs := make([]fyne.CanvasObject, n)
	for i, a := range bs {
		a.Ancho, a.Envuelto = anchos[i], true
		alto = max(alto, MedidaAccion(a).Height)
		objs[i] = a
	}
	for _, a := range bs {
		a.Alto = alto
	}
	return container.New(desborda{ancho: ancho}, container.New(ui.Fila{Hueco: hueco}, objs...))
}

// palabraMasLarga es el `min-content` de un texto que se puede partir por los espacios.
func palabraMasLarga(s string, e tema.Escalon, p ui.Peso) float32 {
	var m float32
	for w := range strings.FieldsSeq(s) {
		m = max(m, ui.Medir(w, e, p).Width)
	}
	return m
}

// anchosFlex es el reparto de una fila `flex` de CSS entre elementos con su ancho de
// contenido (`maxc`) y su mínimo (`minc`, el `min-content`) en `libre` (el ancho menos
// los huecos): si sobra, se lo queda el que crece (`flex-1`; -1 si ninguno); si falta,
// encogen todos y ninguno por debajo de su mínimo. Encogen en proporción a su base
// INTERIOR (`base`, sin relleno ni borde): es el «scaled flex shrink factor» de la norma,
// y con el ancho exterior las pestañas de Firmar salían 1,5 px desplazadas.
func anchosFlex(maxc, minc, base []float32, crece int, libre float32) []float32 {
	n := len(maxc)
	var suma float32
	for _, m := range maxc {
		suma += m
	}
	anchos := append([]float32{}, maxc...)
	if libre >= suma {
		if crece >= 0 {
			anchos[crece] += libre - suma
		}
		return anchos
	}
	congelado := make([]bool, n)
	for {
		resto, total := libre, float32(0)
		for i := range n {
			if congelado[i] {
				resto -= anchos[i]
			} else {
				resto -= maxc[i]
				total += base[i]
			}
		}
		viola := false
		for i := range n {
			if congelado[i] {
				continue
			}
			anchos[i] = maxc[i] + resto*base[i]/total
			if anchos[i] < minc[i] {
				anchos[i], congelado[i], viola = minc[i], true, true
			}
		}
		if !viola {
			return anchos
		}
	}
}

// desborda declara el ancho de su caja y deja al hijo con el suyo, aunque se salga: es
// un `overflow: visible`, sin empujar a la columna que lo lleva.
type desborda struct{ ancho float32 }

func (d desborda) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(d.ancho, objs[0].MinSize().Height)
}

func (d desborda) Layout(objs []fyne.CanvasObject, _ fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(objs[0].MinSize())
}
