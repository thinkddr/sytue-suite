// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
Las propiedades de los campos elegidos (`PropiedadesDeCampos.tsx` de la web): las de uno, o
lo que varios tienen en común. Solo se manda lo que se toca.
*/

// propiedadesDeCampo es lo que se puede cambiar de un campo, con las claves con que lo
// espera el motor. Falta lo que varios no tienen igual. tamano 0 es el que quepa y
// max_longitud 0, sin tope; fondo y borde vacíos, sin ellos.
type propiedadesDeCampo map[string]any

func propiedadesDe(x Campo, s SitioDeCampo) propiedadesDeCampo {
	out := propiedadesDeCampo{
		"nuevo_nombre": x.Nombre, "etiqueta": x.Etiqueta, "opcion": cmp.Or(s.Opcion, s.Valor),
		"opciones": append([]string{}, x.Opciones...), "obligatorio": x.Obligatorio, "solo_lectura": x.SoloLectura,
		"varias_lineas": x.VariasLineas, "contrasena": x.Contrasena, "peine": x.Peine, "editable": x.Editable,
		"multiple": x.Multiple, "max_longitud": x.MaxLongitud, "alineacion": x.Alineacion, "tamano": s.Tamano,
		"color": cmp.Or(s.Color, "#000000"), "fondo": s.Fondo, "borde": s.Borde,
		"formato": motor.FormatoPuesto{}, "cuenta": motor.CuentaDeCampo{},
		"por_defecto": x.PorDefecto, "rotulo": "", "accion": motor.AccionDeBoton{},
	}
	if s.Rotulo != nil {
		out["rotulo"] = *s.Rotulo
	}
	if s.Accion != nil {
		out["accion"] = *s.Accion
	}
	if x.FormatoPuesto != nil {
		out["formato"] = *x.FormatoPuesto
	}
	if x.Cuenta != nil {
		out["cuenta"] = *x.Cuenta
	}
	if x.Codigo != nil {
		out["codigo"] = *x.Codigo
	}
	return out
}

// enComun es lo que todos tienen igual.
func enComun(todas []propiedadesDeCampo) propiedadesDeCampo {
	out := maps.Clone(todas[0])
	for _, x := range todas[1:] {
		maps.DeleteFunc(out, func(clave string, v any) bool { return !reflect.DeepEqual(x[clave], v) })
	}
	return out
}

// loCambiado es solo lo que se ha tocado: lo demás se queda como lo dejó quien hizo el
// impreso.
func (antes propiedadesDeCampo) loCambiado(ahora propiedadesDeCampo) map[string]any {
	out := map[string]any{}
	for clave, v := range ahora {
		if !reflect.DeepEqual(antes[clave], v) {
			out[clave] = v
		}
	}
	return out
}

func (x propiedadesDeCampo) texto(clave string) string { s, _ := x[clave].(string); return s }
func (x propiedadesDeCampo) si(clave string) bool      { v, _ := x[clave].(bool); return v }

// Lo que se ofrece en los patrones de un formato, como en la web.
var (
	horasDeCampo = []string{"HH:MM", "h:MM tt", "HH:MM:ss", "h:MM:ss tt"}
	separadores  = []string{"1,234.56", "1234.56", "1.234,56", "1234,56", "1'234.56"}
)

// formatoNuevo es el de esa clase a la manera del idioma.
func formatoNuevo(clase string, l i18n.Locale) motor.FormatoPuesto {
	f := motor.FormatoPuesto{Clase: clase}
	switch clase {
	case "numero", "porcentaje":
		f.Decimales, f.Separadores = 2, separadoresDe(l)
	case "fecha":
		f.Patron = fechaDe(l)
	case "hora":
		f.Patron = horasDeCampo[0]
	case "especial":
		f.Patron = "99999"
	}
	return f
}

func separadoresDe(l i18n.Locale) int {
	switch grupo, decimal := i18n.Separadores(l); {
	case decimal == "." && grupo == ",":
		return 0
	case decimal == ".":
		return 1
	case grupo == ".":
		return 2
	}
	return 3 // los millares con un espacio no están entre los separadores: sin ellos
}

// fechaDe es la fecha con cifras de cada idioma, la que da `Intl.DateTimeFormat`.
func fechaDe(l i18n.Locale) string {
	partes, entre := []string{"dd", "mm", "yyyy"}, "/"
	switch l { //nolint:exhaustive // `i18n.Default` es «en», que está; los demás llevan día, mes y año con barras
	case "bg", "da", "de", "et", "fi", "is", "lv", "nb", "pl", "ro":
		entre = "."
	case "cs", "hr", "sk", "sl":
		entre = ". "
	case "en":
		partes = []string{"mm", "dd", "yyyy"}
	case "hu":
		partes, entre = []string{"yyyy", "mm", "dd"}, ". "
	case "lt", "sv":
		partes, entre = []string{"yyyy", "mm", "dd"}, "-"
	case "nl":
		entre = "-"
	}
	return strings.Join(partes, entre)
}

// opcionesEscritas son las de un texto, una por línea o separadas por `;`.
func opcionesEscritas(texto, separador string) []string {
	out := []string{}
	for o := range strings.SplitSeq(texto, separador) {
		if o = strings.TrimSpace(o); o != "" {
			out = append(out, o)
		}
	}
	return out
}

// dialogoCampo son las propiedades de los campos elegidos. No se cierra si no se ha podido
// guardar: lo escrito sigue ahí, con el motivo.
type dialogoCampo struct {
	dialogoDePaginas
	cuales       []campoElegido
	tipos        []string
	antes, ahora propiedadesDeCampo

	nombre, etiqueta, opcion, maximo, tamano, patron, moneda *ui.Entrada
	defecto, rotulo, pagina, web                             *ui.Entrada
	// defectoLargo es defecto en un campo de varias líneas.
	opciones, defectoLargo *ui.AreaTexto
	// textoCodigo es el fijo de un código de barras.
	textoCodigo *ui.AreaTexto
}

func (p *Pantalla) abrirPropiedadesDeCampos(cuales ...campoElegido) {
	p.montarDialogo(p.t("pdf.field.options"), ui.DialogoSM, func(a *dialogoAbierto) pintaDialogo {
		return nuevoDialogoCampo(a, cuales...).vista
	})
}

func nuevoDialogoCampo(a *dialogoAbierto, cuales ...campoElegido) *dialogoCampo {
	d := &dialogoCampo{dialogoDePaginas: dialogoDePaginas{a: a}}
	todas := make([]propiedadesDeCampo, 0, len(cuales))
	for _, c := range cuales {
		if x, ok := a.p.campoPuestoDe(c); ok {
			d.cuales, d.tipos, todas = append(d.cuales, c), append(d.tipos, x.x.Tipo), append(todas, propiedadesDe(x.x, x.s))
		}
	}
	if len(todas) == 0 {
		todas = []propiedadesDeCampo{{}} // ya no están: no hay nada que enseñar
	}
	d.antes = enComun(todas)
	d.ahora = maps.Clone(d.antes)
	texto := func(clave, valor, marca string) *ui.Entrada {
		e := entradaDialogo(marca, 0)
		e.Rotulo = a.t(clave)
		e.PonerTexto(valor)
		e.AlCambiar(func(string) { e.Invalida = false; e.Refresh() })
		return e
	}
	numero := func(clave, prop, marca string) *ui.Entrada {
		switch n := d.antes[prop].(type) {
		case int:
			return texto(clave, numeroONada(float64(n)), a.t(marca))
		case float64:
			return texto(clave, numeroONada(n), a.t(marca))
		}
		return texto(clave, "", "—")
	}
	d.nombre = texto("common.name", d.antes.texto("nuevo_nombre"), "")
	d.etiqueta = texto("pdf.field.help", d.antes.texto("etiqueta"), "")
	d.opcion = texto("pdf.field.value", d.antes.texto("opcion"), "")
	d.maximo = numero("pdf.field.maxLength", "max_longitud", "sheet.border.none")
	d.tamano = numero("font.size", "tamano", "chart.series.auto")
	f := d.formato()
	d.patron, d.moneda = texto("pdf.field.pattern", f.Patron, ""), texto("chars.group.moneda", f.Moneda, "€")
	d.maximo.AlCambiar(func(s string) {
		d.maximo.Invalida = false
		// Sin tope no hay casillas que contar.
		if hay := numeroEscrito(s) > 0; hay != d.conTope() {
			d.ahora["max_longitud"] = 0
			if hay {
				d.ahora["max_longitud"] = 1 // lo que diga el campo se lee al guardar
			} else {
				d.ahora["peine"] = false
			}
			a.rehacer()
		}
	})
	area := func(clave, valor string, f func(string)) *ui.AreaTexto {
		e := ui.NuevaAreaTexto("")
		e.ConPropia(campoDialogo())
		e.Radio, e.Rotulo = tema.RadioMD, a.t(clave)
		e.PonerTexto(valor)
		e.AlCambiar(f)
		return e
	}
	opciones, _ := d.antes["opciones"].([]string)
	// Las del valor por defecto son estas.
	d.opciones = area("pdf.field.choices", strings.Join(opciones, "\n"), func(string) { a.rehacer() })
	porDefecto := func(s string) { d.ahora["por_defecto"] = s }
	d.defecto = texto("pdf.field.default", d.antes.texto("por_defecto"), "")
	d.defecto.AlCambiar(porDefecto)
	d.defectoLargo = area("pdf.field.default", d.antes.texto("por_defecto"), porDefecto)
	d.textoCodigo = area("pdf.field.kind.text", d.codigo().Texto, func(s string) {
		c := d.codigo()
		c.Texto = s
		d.ahora["codigo"] = c
	})
	accion := d.accion()
	d.rotulo = texto("pdf.field.caption", d.antes.texto("rotulo"), "")
	d.pagina = texto("pdf.outline.pageLabel", strconv.Itoa(accion.Destino+1), "")
	d.web = texto("insert.media.url", accion.URL, a.t("insert.link.urlExample"))
	return d
}

// numeroONada escribe un número; el cero, que es «no lo dice», en blanco.
func numeroONada(n float64) string {
	if n == 0 {
		return ""
	}
	return strconv.FormatFloat(n, 'f', -1, 64)
}

// numeroEscrito lo lee, con coma o con punto; 0 en blanco y -1 si no es un número.
func numeroEscrito(s string) float64 {
	if s = strings.TrimSpace(s); s == "" {
		return 0
	}
	n, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
	if err != nil || n < 0 {
		return -1
	}
	return n
}

// son dice si todos los elegidos son de una de esas clases.
func (d *dialogoCampo) son(tipos ...string) bool {
	return !slices.ContainsFunc(d.tipos, func(t string) bool { return !slices.Contains(tipos, t) })
}

func (d *dialogoCampo) conTope() bool { n, _ := d.ahora["max_longitud"].(int); return n > 0 }

func (d *dialogoCampo) formato() motor.FormatoPuesto {
	f, _ := d.ahora["formato"].(motor.FormatoPuesto)
	return f
}

func (d *dialogoCampo) cuenta() motor.CuentaDeCampo {
	c, _ := d.ahora["cuenta"].(motor.CuentaDeCampo)
	return c
}

func (d *dialogoCampo) accion() motor.AccionDeBoton {
	x, _ := d.ahora["accion"].(motor.AccionDeBoton)
	return x
}

func (d *dialogoCampo) escrito(e *ui.Entrada, ancho float32) fyne.CanvasObject {
	e.Ancho = ancho
	return etiquetado(e.Rotulo, ancho, e)
}

// casilla es una propiedad de sí o no; al marcarla quita las que no van con ella.
func (d *dialogoCampo) casilla(clave, prop string, ancho float32, quita ...string) fyne.CanvasObject {
	c := casillaDeFirma(d.a.t(clave), d.ahora.si(prop), func(m bool) {
		d.ahora[prop] = m
		for _, q := range quita {
			if m {
				d.ahora[q] = false
			}
		}
		d.a.rehacer()
	})
	_, hay := d.ahora[prop]
	c.parcial = !hay
	return enDialogo(c, ancho)
}

// elegible es un desplegable. Con elegida -1 los campos no coinciden.
func (d *dialogoCampo) elegible(clave string, opciones []string, elegida int, ancho float32, f func(int)) fyne.CanvasObject {
	falta := 0
	if elegida < 0 {
		opciones, elegida, falta = append([]string{"—"}, opciones...), 0, 1
	}
	s := selectorDialogo(opciones, elegida, ancho, func(i int) {
		if i >= falta {
			f(i - falta)
			d.a.rehacer()
		}
	})
	s.Rotulo = d.a.t(clave)
	return etiquetado(s.Rotulo, ancho, s)
}

func (d *dialogoCampo) nota(clave string, ancho float32) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	return ui.NuevoParrafo(d.a.t(clave), tema.Texto2XS, ui.Normal, "text-muted", v).A(ancho)
}

func (d *dialogoCampo) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	var partes []fyne.CanvasObject
	if len(d.cuales) == 1 {
		partes = append(partes, d.escrito(d.nombre, ancho), d.escrito(d.etiqueta, ancho))
		if d.son("casilla", "opcion") {
			partes = append(partes, d.escrito(d.opcion, ancho))
		}
		if d.son("lista", "desplegable") {
			d.opciones.Ancho = ancho
			partes = append(partes, etiquetado(d.opciones.Rotulo, ancho, d.opciones))
		}
	}
	// Un código es un campo de texto en el que no se escribe: se dibuja.
	conCodigo := d.conCodigo()
	if !conCodigo {
		partes = append(partes, d.casilla("pdf.field.required", "obligatorio", ancho), d.casilla("public.readOnly", "solo_lectura", ancho))
	}
	switch {
	case conCodigo:
		if _, hay := d.ahora["codigo"]; hay && len(d.cuales) == 1 {
			partes = append(partes, d.partesDelCodigo(ancho)...)
		}
	case d.son("desplegable"):
		partes = append(partes, d.casilla("pdf.field.editable", "editable", ancho))
	case d.son("lista"):
		partes = append(partes, d.casilla("pdf.field.multiple", "multiple", ancho))
	case d.son("texto"):
		partes = append(partes, d.casilla("pdf.field.multiline", "varias_lineas", ancho, "contrasena", "peine"),
			d.casilla("pdf.field.password", "contrasena", ancho, "varias_lineas", "peine"), d.escrito(d.maximo, ancho))
		if d.conTope() {
			partes = append(partes, d.casilla("pdf.field.comb", "peine", ancho, "varias_lineas", "contrasena"))
		}
		partes = append(partes, d.partesDelFormato(ancho)...)
		if _, hay := d.ahora["cuenta"]; hay && len(d.cuales) == 1 {
			partes = append(partes, d.partesDeLaCuenta(ancho)...)
		}
	case d.son("boton") && len(d.cuales) == 1:
		partes = append(partes, d.partesDelBoton(ancho)...)
	}
	if len(d.cuales) == 1 && !conCodigo && !d.son("boton", "firma") {
		partes = append(partes, d.valorPorDefecto(ancho))
	}
	partes = append(partes, d.partesDelAspecto(ancho)...)
	d.pie(a.t("pdf.apply"), d.sinCampos(), d.guardar)
	return d.montar(partes...)
}

// sinCampos: una cuenta, un código o un botón que van con otros campos, y no se ha elegido
// ninguno.
func (d *dialogoCampo) sinCampos() bool {
	c, q, a := d.cuenta(), d.codigo(), d.accion()
	return a.Hace == "ocultar" && len(a.Muestra)+len(a.Oculta) == 0 ||
		c.Operacion != "" && c.Operacion != "propio" && len(c.Campos) == 0 || q.Campos != nil && len(q.Campos) == 0
}

// partesDelAspecto son la alineación, el tamaño y los colores.
func (d *dialogoCampo) partesDelAspecto(ancho float32) []fyne.CanvasObject {
	a := d.a
	medio := (ancho - tema.Espacio(2)) / 2
	conCodigo := d.conCodigo()
	var pares []fyne.CanvasObject
	if d.son("texto", "lista", "desplegable") && !conCodigo {
		elegida, hay := d.ahora["alineacion"].(int)
		if !hay {
			elegida = -1
		}
		pares = append(pares, d.elegible("group.alignment", []string{a.t("align.left"), a.t("align.center"), a.t("align.right")}, elegida, medio,
			func(i int) { d.ahora["alineacion"] = i }))
	}
	if d.son("texto", "lista", "desplegable", "boton") && !conCodigo {
		pares = append(pares, d.escrito(d.tamano, medio))
	}
	if !slices.Contains(d.tipos, "firma") {
		// Una firma se ve como lo que se firme en ella.
		if !conCodigo {
			pares = append(pares, d.colorDe("format.textColor", "color", false, medio))
		}
		pares = append(pares, d.colorDe("format.fillColor", "fondo", true, medio),
			d.colorDe("border.color.label", "borde", true, medio))
	}
	if len(pares) == 0 {
		return nil
	}
	return []fyne.CanvasObject{container.New(ui.Rejilla{Fijas: 2, Hueco: tema.Espacio(2)}, pares...)}
}

// clave es un valor y la clave con que se dice.
type claveDe struct{ valor, clave string }

var clasesDeFormato = []claveDe{
	{"", "sheet.border.none"},
	{"numero", "valid.kind.number"},
	{"porcentaje", "filtro.percent"},
	{"fecha", "valid.kind.date"},
	{"hora", "sheet.mask.time"},
	{"especial", "sheet.formatMask"},
	{"propio", "pdf.field.custom"},
}

var operacionesDeCuenta = []claveDe{
	{"", "sheet.border.none"},
	{"suma", "query.agg.sum"},
	{"producto", "pivot.agg.product"},
	{"media", "query.agg.avg"},
	{"minimo", "query.agg.min"},
	{"maximo", "query.agg.max"},
	{"propio", "pdf.field.custom"},
}

var accionesDeBoton = []claveDe{
	{"", "chart.trend.none"},
	{"restablecer", "pdf.fields.reset"},
	{"pagina", "pdf.field.action.page"},
	{"web", "pdf.field.action.web"},
	{"ocultar", "pdf.field.action.hide"},
	{"imagen", "pdf.fields.pickImage"},
	{"siguiente", "pdf.page.next"},
	{"anterior", "pdf.page.prev"},
	{"primera", "pdf.page.first"},
	{"ultima", "pdf.page.last"},
	{"imprimir", "pdf.menu.print"},
	{"otra", "pdf.field.action.other"},
}

// entre es un desplegable de esos valores. El último es un guion que no se conoce, y solo se
// ofrece a quien ya lo tenía: aquí no se escribe ninguno.
func (d *dialogoCampo) entre(clave string, de []claveDe, valor, antes string, hay bool, ancho float32, f func(string)) fyne.CanvasObject {
	if n := len(de) - 1; antes != de[n].valor {
		de = de[:n]
	}
	textos := make([]string, len(de))
	for i, x := range de {
		textos[i] = d.a.t(x.clave)
	}
	elegida := -1
	if hay {
		elegida = slices.IndexFunc(de, func(x claveDe) bool { return x.valor == valor })
	}
	return d.elegible(clave, textos, elegida, ancho, func(i int) { f(de[i].valor) })
}

// partesDelFormato es cómo se escribe lo que va en un campo de texto.
func (d *dialogoCampo) partesDelFormato(ancho float32) []fyne.CanvasObject {
	f := d.formato()
	antes, _ := d.antes["formato"].(motor.FormatoPuesto)
	_, hay := d.ahora["formato"]
	medio := (ancho - tema.Espacio(2)) / 2
	poner := func(x motor.FormatoPuesto) { d.ahora["formato"] = x }
	partes := []fyne.CanvasObject{d.entre("pivot.format", clasesDeFormato, f.Clase, antes.Clase, hay, ancho, func(clase string) {
		x := antes
		if clase != antes.Clase {
			x = formatoNuevo(clase, i18n.Locale(d.a.p.Idioma))
		}
		poner(x)
		d.patron.PonerTexto(x.Patron)
		d.moneda.PonerTexto(x.Moneda)
	})}
	switch f.Clase {
	case "numero", "porcentaje":
		decimales := make([]string, 11)
		for i := range decimales {
			decimales[i] = strconv.Itoa(i)
		}
		partes = append(partes, container.New(ui.Rejilla{Fijas: 2, Hueco: tema.Espacio(2)},
			d.elegible("pdf.field.decimals", decimales, min(f.Decimales, 10), medio, func(i int) { f.Decimales = i; poner(f) }),
			d.elegible("pdf.field.separators", separadores, min(f.Separadores, 4), medio, func(i int) { f.Separadores = i; poner(f) })))
		if f.Clase == "numero" {
			partes = append(partes, d.escrito(d.moneda, ancho),
				casillaDeDialogo(d.a.t("pdf.field.currencyFirst"), f.MonedaDelante, ancho, func(m bool) { f.MonedaDelante = m; poner(f) }),
				// El 1 es «en rojo»: se queda como estaba.
				casillaDeDialogo(d.a.t("pdf.field.negative"), f.Negativos&2 != 0, ancho, func(bool) { f.Negativos ^= 2; poner(f) }))
		}
	case "fecha":
		partes = append(partes, d.escrito(d.patron, ancho))
	case "especial":
		partes = append(partes, d.escrito(d.patron, ancho), d.nota("pdf.field.pattern.mask", ancho))
	case "hora":
		partes = append(partes, d.elegible("pdf.field.pattern", horasDeCampo, slices.Index(horasDeCampo, f.Patron), ancho, func(i int) { f.Patron = horasDeCampo[i]; poner(f) }))
	case "propio":
		partes = append(partes, d.nota("pdf.field.custom.note", ancho))
	}
	return partes
}

// partesDeLaCuenta es lo que calcula un campo de texto con otros.
func (d *dialogoCampo) partesDeLaCuenta(ancho float32) []fyne.CanvasObject {
	c := d.cuenta()
	antes, _ := d.antes["cuenta"].(motor.CuentaDeCampo)
	partes := []fyne.CanvasObject{d.entre("pdf.field.calc", operacionesDeCuenta, c.Operacion, antes.Operacion, true, ancho, func(op string) {
		switch op {
		case antes.Operacion:
			c = antes
		case "":
			c = motor.CuentaDeCampo{}
		default:
			c.Operacion = op
		}
		d.ahora["cuenta"] = c
	})}
	switch c.Operacion {
	case "":
	case "propio":
		partes = append(partes, d.nota("pdf.field.custom.note", ancho))
	default:
		partes = append(partes, d.varios("pdf.field.calc.with", d.conLosQueSeCalcula(antes.Campos), c.Campos, ancho, func(elegidos []string) {
			c.Campos = elegidos
			d.ahora["cuenta"] = c
		}))
	}
	return partes
}

func (d *dialogoCampo) codigo() motor.CodigoDeCampo {
	c, _ := d.ahora["codigo"].(motor.CodigoDeCampo)
	return c
}

// conCodigo dice si alguno de los elegidos es un código de barras.
func (d *dialogoCampo) conCodigo() bool {
	return slices.ContainsFunc(d.cuales, func(c campoElegido) bool {
		x, ok := d.a.p.campoPuestoDe(c)
		return ok && x.x.Codigo != nil
	})
}

// codigosDeCampo son los que se dibujan, con sus correcciones de errores y la que se propone.
// Un Data Matrix lleva siempre la suya.
var codigosDeCampo = []struct {
	clase, nombre string
	niveles       []string
	nivel         int
}{
	{"qr", "QR", []string{"7 %", "15 %", "25 %", "30 %"}, 1},
	{"pdf417", "PDF417", []string{"0", "1", "2", "3", "4", "5", "6", "7", "8"}, 4},
	{"datamatrix", "Data Matrix", nil, 0},
}

// codigoNuevo lleva un texto fijo o, sin él, los datos de esos campos.
func codigoNuevo(texto string, campos []Campo) motor.CodigoDeCampo {
	c := motor.CodigoDeCampo{Clase: codigosDeCampo[0].clase, Nivel: codigosDeCampo[0].nivel, Texto: texto}
	if texto == "" {
		for _, x := range campos {
			if conDato(x) {
				c.Campos = append(c.Campos, x.Nombre)
			}
		}
	}
	return c
}

// conDato: los que tienen algo que calcular o que meter en un código.
func conDato(x Campo) bool {
	return x.Nombre != "" && x.Tipo != "boton" && x.Tipo != "firma" && x.Codigo == nil
}

// partesDelCodigo es qué código es y qué lleva.
func (d *dialogoCampo) partesDelCodigo(ancho float32) []fyne.CanvasObject {
	a, c := d.a, d.codigo()
	antes, _ := d.antes["codigo"].(motor.CodigoDeCampo)
	poner := func(x motor.CodigoDeCampo) { d.ahora["codigo"] = x }
	nombres := make([]string, len(codigosDeCampo))
	cual := 0
	for i, x := range codigosDeCampo {
		nombres[i] = x.nombre
		if x.clase == c.Clase {
			cual = i
		}
	}
	partes := []fyne.CanvasObject{d.elegible("pdf.field.type", nombres, cual, ancho, func(i int) {
		c.Clase, c.Nivel = codigosDeCampo[i].clase, codigosDeCampo[i].nivel
		poner(c)
	})}
	if niveles := codigosDeCampo[cual].niveles; len(niveles) > 0 {
		partes = append(partes, d.elegible("pdf.code.level", niveles, min(c.Nivel, len(niveles)-1), ancho, func(i int) { c.Nivel = i; poner(c) }))
	}

	campos := d.conLosQueSeCalcula(antes.Campos)
	var fuentes, rotulos []string
	ofrecer := func(fuente, clave string, si bool) {
		if si {
			fuentes, rotulos = append(fuentes, fuente), append(rotulos, a.t(clave))
		}
	}
	ofrecer("campos", "pdf.code.fields", len(campos) > 0)
	ofrecer("texto", "pdf.code.text", true)
	ofrecer("ajeno", "pdf.field.custom", antes.Ajeno)
	lleva := "texto"
	switch {
	case c.Ajeno:
		lleva = "ajeno"
	case c.Campos != nil:
		lleva = "campos"
	}
	partes = append(partes, d.elegible("pdf.dialog.capas.source", rotulos, slices.Index(fuentes, lleva), ancho, func(i int) {
		x := motor.CodigoDeCampo{Clase: c.Clase, Nivel: c.Nivel, Ajeno: fuentes[i] == "ajeno"}
		switch fuentes[i] {
		case "campos":
			if x.Campos = campos; antes.Campos != nil {
				x.Campos = antes.Campos
			}
		case "texto":
			if antes.Campos == nil {
				x.Texto = antes.Texto
			}
		}
		d.textoCodigo.PonerTexto(x.Texto)
		poner(x)
	}))
	switch lleva {
	case "ajeno":
		partes = append(partes, d.nota("pdf.field.custom.note", ancho))
	case "campos":
		partes = append(partes, d.varios("pdf.field.calc.with", campos, c.Campos, ancho, func(elegidos []string) { c.Campos = elegidos; poner(c) }),
			casillaDeDialogo(a.t("pdf.code.names"), !c.SinNombres, ancho, func(m bool) { c.SinNombres = !m; poner(c) }))
	default:
		d.textoCodigo.Ancho = ancho
		partes = append(partes, etiquetado(d.textoCodigo.Rotulo, ancho, d.textoCodigo))
	}
	if antes.Aviso != "" {
		aviso := "pdf.code.small"
		if antes.Aviso == "no-cabe" {
			aviso = "pdf.code.tooBig"
		}
		partes = append(partes, avisoDeColor(a.t(aviso), "warning-text", "warning-bg", ancho))
	}
	return partes
}

// varios es una lista de la que se marcan los que se quiera.
func (d *dialogoCampo) varios(clave string, de, elegidos []string, ancho float32, f func([]string)) fyne.CanvasObject {
	filas := make([]fyne.CanvasObject, 0, len(de))
	for _, n := range de {
		filas = append(filas, casillaDeDialogo(n, slices.Contains(elegidos, n), ancho-tema.Espacio(4), func(m bool) {
			f(slices.DeleteFunc(slices.Clone(de), func(o string) bool {
				if o == n {
					return !m
				}
				return !slices.Contains(elegidos, o)
			}))
			d.a.rehacer()
		}))
	}
	lista := container.NewVScroll(container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, filas...))
	return etiquetado(d.a.t(clave), ancho, container.New(topeAlto{alto: tema.Espacio(32)}, lista))
}

// valorPorDefecto es con qué vuelve a quedar el campo al restablecer el formulario.
func (d *dialogoCampo) valorPorDefecto(ancho float32) fyne.CanvasObject {
	uno, _ := d.a.p.campoPuestoDe(d.cuales[0])
	x, s := uno.x, uno.s
	valor := d.ahora.texto("por_defecto")
	poner := func(v string) { d.ahora["por_defecto"] = v }
	opciones := opcionesEscritas(d.opciones.Texto(), "\n")
	switch {
	case d.son("casilla", "opcion"):
		return casillaDeDialogo(d.a.t("pdf.field.default.on"), quedaMarcado(x, s, valor), ancho, func(m bool) {
			poner("")
			if m {
				poner(cmp.Or(s.Valor, "Yes"))
			}
			d.a.rehacer()
		})
	case x.VariasLineas:
		d.defectoLargo.Ancho = ancho
		return etiquetado(d.defectoLargo.Rotulo, ancho, d.defectoLargo)
	case d.son("texto") || d.ahora.si("editable"):
		return d.escrito(d.defecto, ancho)
	case d.ahora.si("multiple"):
		return d.varios("pdf.field.default", opciones, strings.Split(valor, "\n"), ancho, func(e []string) { poner(strings.Join(e, "\n")) })
	}
	return d.elegible("pdf.field.default", append([]string{"—"}, opciones...), slices.Index(opciones, valor)+1, ancho, func(i int) {
		poner("")
		if i > 0 {
			poner(opciones[i-1])
		}
	})
}

// partesDelBoton son el texto de un botón, si no enseña una imagen, y lo que hace.
func (d *dialogoCampo) partesDelBoton(ancho float32) []fyne.CanvasObject {
	var partes []fyne.CanvasObject
	if x, _ := d.a.p.campoPuestoDe(d.cuales[0]); x.s.Rotulo != nil {
		partes = append(partes, d.escrito(d.rotulo, ancho))
	}
	antes, _ := d.antes["accion"].(motor.AccionDeBoton)
	partes = append(partes, d.entre("pdf.field.action", accionesDeBoton, d.accion().Hace, antes.Hace, true, ancho, func(hace string) {
		x := antes
		if hace != antes.Hace {
			x = motor.AccionDeBoton{Hace: hace}
		}
		d.ahora["accion"] = x
		d.pagina.PonerTexto(strconv.Itoa(x.Destino + 1))
		d.web.PonerTexto(x.URL)
	}))
	switch d.accion().Hace {
	case "pagina":
		partes = append(partes, d.escrito(d.pagina, ancho))
	case "web":
		partes = append(partes, d.escrito(d.web, ancho))
	case "ocultar":
		partes = append(partes, d.losQueOculta(ancho)...)
	case "otra":
		partes = append(partes, d.nota("pdf.field.action.other.note", ancho))
	}
	return partes
}

// losQueOculta son los campos que enseña un botón y los que oculta: el que se marca en una
// lista se quita de la otra.
func (d *dialogoCampo) losQueOculta(ancho float32) []fyne.CanvasObject {
	var nombres []string
	for _, x := range d.a.p.Contenido.Campos {
		if x.Nombre != "" && !slices.Contains(nombres, x.Nombre) {
			nombres = append(nombres, x.Nombre)
		}
	}
	sin := func(lista, quita []string) []string {
		return slices.DeleteFunc(slices.Clone(lista), func(n string) bool { return slices.Contains(quita, n) })
	}
	a := d.accion()
	return []fyne.CanvasObject{
		d.varios("pdf.field.action.hide.shown", nombres, a.Muestra, ancho, func(e []string) {
			a.Muestra, a.Oculta = e, sin(a.Oculta, e)
			d.ahora["accion"] = a
		}),
		d.varios("pdf.field.action.hide.hidden", nombres, a.Oculta, ancho, func(e []string) {
			a.Oculta, a.Muestra = e, sin(a.Muestra, e)
			d.ahora["accion"] = a
		}),
	}
}

// conLosQueSeCalcula son los que valen para la cuenta; los grupos, solo si ya los usaba.
func (d *dialogoCampo) conLosQueSeCalcula(ya []string) []string {
	nombres := slices.Clone(ya)
	for _, x := range d.a.p.Contenido.Campos {
		if conDato(x) && x.Nombre != d.cuales[0].nombre && !slices.Contains(nombres, x.Nombre) {
			nombres = append(nombres, x.Nombre)
		}
	}
	return nombres
}

// colorDe es un color, que se elige al pulsarlo, y si se puede ir sin él; volver a ponerlo
// trae el que había.
func (d *dialogoCampo) colorDe(clave, prop string, sinEl bool, ancho float32) fyne.CanvasObject {
	a := d.a
	_, hay := d.ahora[prop]
	hex := cmp.Or(d.ahora.texto(prop), "#ffffff")
	muestra := a.p.barra.muestraQueAbre(colorDePapel(hex, ColorPapel), d.ahora.texto(prop) != "", clave, hex, func(c string) {
		d.ahora[prop] = c
		a.rehacer()
	})
	fila := []fyne.CanvasObject{muestra}
	if sinEl {
		c := casillaDeFirma(a.t("sheet.border.none"), hay && d.ahora.texto(prop) == "", func(m bool) {
			d.ahora[prop] = cmp.Or(d.antes.texto(prop), "#ffffff")
			if m {
				d.ahora[prop] = ""
			}
			a.rehacer()
		})
		c.hueco, c.tinta, c.parcial = tema.Espacio(2), "text-muted", !hay
		fila = append(fila, c)
	}
	return etiquetado(a.t(clave), ancho, container.New(filaCentrada{hueco: tema.Espacio(2)}, fila...))
}

// leer pasa lo escrito a las propiedades. Dice si vale, y marca lo que no.
func (d *dialogoCampo) leer() bool {
	x := d.ahora
	d.nombre.Invalida, d.opcion.Invalida = false, false
	if len(d.cuales) == 1 {
		x["nuevo_nombre"], x["etiqueta"], x["opcion"] = strings.TrimSpace(d.nombre.Texto()), d.etiqueta.Texto(), strings.TrimSpace(d.opcion.Texto())
		x["opciones"] = opcionesEscritas(d.opciones.Texto(), "\n")
		d.nombre.Invalida = x.texto("nuevo_nombre") == ""
		d.opcion.Invalida = d.son("casilla", "opcion") && x.texto("opcion") == ""
	}
	// Lo que no coincide y no se ha escrito se queda como estaba en cada uno.
	numero := func(e *ui.Entrada, prop string) (float64, bool) {
		_, habia := d.antes[prop]
		return numeroEscrito(e.Texto()), habia || strings.TrimSpace(e.Texto()) != ""
	}
	delete(x, "max_longitud")
	if n, hay := numero(d.maximo, "max_longitud"); hay {
		x["max_longitud"] = int(n)
		d.maximo.Invalida = n < 0 || n > 32768 || n != float64(int(n))
	}
	if n, hay := numero(d.tamano, "tamano"); hay {
		x["tamano"] = n
		d.tamano.Invalida = n < 0 || n > 300
	}
	f := d.formato()
	d.patron.Invalida = false
	switch f.Clase {
	case "numero":
		f.Moneda = d.moneda.Texto()
		x["formato"] = f
	case "fecha", "especial":
		f.Patron = strings.TrimSpace(d.patron.Texto())
		d.patron.Invalida = f.Patron == ""
		x["formato"] = f
	}
	d.pagina.Invalida, d.web.Invalida = false, false
	x["rotulo"] = d.rotulo.Texto()
	switch accion := d.accion(); accion.Hace {
	case "pagina":
		n, err := strconv.Atoi(strings.TrimSpace(d.pagina.Texto()))
		d.pagina.Invalida = err != nil || n < 1 || n > d.a.p.Contenido.Total
		accion.Destino = n - 1
		x["accion"] = accion
	case "web":
		accion.URL = strings.TrimSpace(d.web.Texto())
		d.web.Invalida = accion.URL == ""
		x["accion"] = accion
	}
	return !slices.ContainsFunc([]*ui.Entrada{d.nombre, d.opcion, d.maximo, d.tamano, d.patron, d.pagina, d.web}, func(e *ui.Entrada) bool { return e.Invalida })
}

func (d *dialogoCampo) guardar() {
	a := d.a
	if !d.leer() {
		a.rehacer()
		return
	}
	cambio := d.antes.loCambiado(d.ahora)
	if len(cambio) == 0 {
		a.cerrar()
		return
	}
	a.fallo = ""
	a.p.cambiarCampos(d.cuales, cambio, a.alAplicar)
	a.rehacer()
}
