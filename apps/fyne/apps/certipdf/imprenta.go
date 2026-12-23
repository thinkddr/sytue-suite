// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"encoding/base64"
	"maps"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
El panel «Imprenta»: qué saldría mal en una imprenta y dónde, y la copia PDF/X-4 que se le
entrega. No valida la norma: eso lo hace la imprenta. Aquí está lo que se sabe y cómo se
pregunta; lo que se ve, en imprentavista.go, y la copia, en imprentacopia.go.
*/

// Para qué papel se prepara: «» es el que declara el documento, y perfilAjeno, el ICC elegido.
const (
	perfilAjeno = "perfil"
	otroPerfil  = "otro"
)

var papelesDeImprenta = []struct{ condicion, clave string }{
	{"fogra39", "pdf.press.paper.coated"},
	{"fogra47", "pdf.press.paper.uncoated"},
	{"ifra26", "pdf.press.paper.news"},
}

// limiteDeImprenta es uno de los números con los que se mira.
type limiteDeImprenta struct {
	campo, clave string
	tope         int
	de           func(motor.OpcionesDeImprenta) float64
}

const limiteDeTinta = "tinta"

var limitesDeImprenta = []limiteDeImprenta{
	{"ppp", "pdf.press.limit.photo", 2400, func(o motor.OpcionesDeImprenta) float64 { return o.PPP }},
	{"ppplinea", "pdf.press.limit.line", 2400, func(o motor.OpcionesDeImprenta) float64 { return o.PPPLinea }},
	{"sangre", "pdf.press.bleed", 50, func(o motor.OpcionesDeImprenta) float64 { return o.Sangre }},
	{"margen", "pdf.press.limit.margin", 50, func(o motor.OpcionesDeImprenta) float64 { return o.Margen }},
	{limiteDeTinta, "pdf.press.limit.ink", 400, func(o motor.OpcionesDeImprenta) float64 { return o.Tinta }},
}

// papelDeImprenta es para cuál se prepara, y dónde se elige.
type papelDeImprenta struct {
	papel  string
	perfil ficheroElegido
	// papeles son los del selector, en su orden.
	papeles []string
}

// rotulosDelPapel son los del selector, y cuál va elegido. suyo es el del documento, si lo dice.
func (x *papelDeImprenta) rotulosDelPapel(t func(string) string, suyo string) ([]string, int) {
	x.papeles = x.papeles[:0]
	var rotulos []string
	poner := func(papel, rotulo string) {
		x.papeles, rotulos = append(x.papeles, papel), append(rotulos, rotulo)
	}
	if suyo != "" {
		poner("", suyo)
	}
	for _, y := range papelesDeImprenta {
		poner(y.condicion, t(y.clave))
	}
	if x.perfil.nombre != "" {
		poner(perfilAjeno, x.perfil.nombre)
	}
	poner(otroPerfil, t("pdf.press.paper.profile"))
	return rotulos, slices.Index(x.papeles, x.papel)
}

// enCampos lo dice como lo entiende el motor; el del documento no se dice.
func (x *papelDeImprenta) enCampos(c map[string]string) {
	switch x.papel {
	case "":
	case perfilAjeno:
		c["perfil"] = base64.StdEncoding.EncodeToString(x.perfil.datos)
	default:
		c["condicion"] = x.papel
	}
}

type panelImprenta struct {
	l *PanelLateral
	// de es el documento por el que se ha preguntado.
	de      *Contenido
	informe *motor.InformeDeImprenta
	fallo   string
	leyendo bool
	// parar deja la pregunta en vuelo, y turno dice cuál es la última.
	parar context.CancelFunc
	turno int
	// enTintas es la vista de las páginas como en la imprenta, si está puesta.
	enTintas *tintasPuestas

	papelDeImprenta
	// elegido es si el papel lo ha dicho quien está delante.
	elegido bool
	// limites son los que se han cambiado, por su campo.
	limites map[string]string

	abiertos map[string]bool
	// sitio es el que se enmarca en su página.
	sitio  *motor.SitioDeImprenta
	mandos mandos
	marco  *fyne.Container
}

func (l *PanelLateral) imprenta() fyne.CanvasObject {
	a := l.imprentaP
	if a.de != l.c {
		a.leer()
	}
	return a.vista()
}

// abrirImprenta enseña el panel, que hasta que se pide no está: casi nadie manda a imprenta.
func (p *Pantalla) abrirImprenta() {
	if p.panel == nil || p.Contenido == nil {
		return
	}
	if p.panel.imprentaP == nil {
		p.panel.imprentaP = &panelImprenta{
			l: p.panel, papelDeImprenta: papelDeImprenta{papel: papelesDeImprenta[0].condicion}, limites: map[string]string{}, abiertos: map[string]bool{},
		}
	}
	p.abrirPanel(PanelImprenta)
}

// leer pide `op: comprobar-imprenta`. Lo que se hubiera preguntado antes ya no vale.
func (a *panelImprenta) leer() {
	p := a.l.pant
	a.de, a.sitio = a.l.c, nil
	if p == nil || p.doc == nil {
		return
	}
	if a.parar != nil {
		a.parar()
	}
	ctx, parar := context.WithTimeout(p.ctx, plazo)
	a.parar, a.leyendo, a.fallo = parar, true, ""
	a.turno++
	doc, turno := p.doc, a.turno
	campos := maps.Clone(a.limites)
	campos["op"] = "comprobar-imprenta"
	if a.papel != perfilAjeno && a.papel != "" {
		campos["condicion"] = a.papel
	}
	go func() {
		defer parar()
		var inf motor.InformeDeImprenta
		err := doc.Leer(ctx, "/pdf/tools", campos, &inf)
		//nolint:contextcheck // volver a preguntar es otra pregunta: no va con el plazo de esta.
		fyne.Do(func() {
			defer p.avisarRed()
			if p.doc != doc || a.turno != turno {
				return
			}
			a.leyendo = false
			if err != nil {
				a.fallo = p.mensajeDeError(err, "pdf.error.open")
			} else {
				a.informe = &inf
			}
			if !a.elegido && a.papel != "" && inf.Condicion != "" {
				a.papel = "" // el documento ya dice para cuál es, y su tope de tinta es otro
				a.leer()
				a.otroPapel()
			}
			a.rehacer()
		})
	}()
}

// elegirPapel es el del selector.
func (a *panelImprenta) elegirPapel(i int) {
	if a.papeles[i] == otroPerfil {
		a.rehacer() // hasta que haya fichero, sigue el de antes
		a.elegirPerfil()
		return
	}
	a.papel, a.elegido = a.papeles[i], true
	a.leer()
	a.otroPapel()
	a.rehacer()
}

var elegirPerfilICC = func(titulo string) ([]string, error) { return ficheros.ElegirConTipos(titulo, "icc", "icm") }

func (a *panelImprenta) elegirPerfil() {
	pedirPerfil(a.l.t, func(f ficheroElegido, fallo string) {
		if fallo != "" {
			a.fallo = fallo
			a.rehacer()
			return
		}
		a.papel, a.elegido, a.perfil = perfilAjeno, true, f
		a.leer()
		a.otroPapel()
		a.rehacer()
	})
}

// pedirPerfil lo elige en el equipo; hecho recibe el fichero o por qué no se ha podido leer.
func pedirPerfil(t func(string, i18n.Vars) string, hecho func(f ficheroElegido, fallo string)) {
	titulo, elegir := t("pdf.press.paper.profile", nil), elegirPerfilICC
	leerElegido(func() ([]string, error) { return elegir(titulo) }, func(nombre string, datos []byte, err error) {
		fallo := ""
		if err != nil {
			fallo = mensajeDeAdjunto(t, nombre, err)
		}
		hecho(ficheroElegido{nombre: nombre, datos: datos}, fallo)
	})
}

// valorDe es el límite con el que se ha mirado.
func (a *panelImprenta) valorDe(x limiteDeImprenta) string {
	return strconv.FormatFloat(x.de(a.informe.Limites), 'f', -1, 64)
}

// ponerLimite mira otra vez con ese. Vacío es el de siempre, y lo que no es un número no cambia
// nada.
func (a *panelImprenta) ponerLimite(x limiteDeImprenta, e *ui.Entrada) {
	if a.informe == nil {
		return
	}
	escrito := strings.TrimSpace(e.Texto())
	n, err := strconv.Atoi(escrito)
	switch {
	case escrito == "":
		if a.limites[x.campo] == "" {
			e.PonerTexto(a.valorDe(x))
			return
		}
		delete(a.limites, x.campo)
	case err != nil:
		e.PonerTexto(a.valorDe(x))
		return
	default:
		escrito = strconv.Itoa(min(max(n, 1), x.tope))
		e.PonerTexto(escrito)
		if escrito == a.valorDe(x) {
			return
		}
		a.limites[x.campo] = escrito
	}
	a.leer()
	if v := a.enTintas; v != nil {
		v.repintar()
	}
	a.rehacer()
}

// mirar lleva a un sitio y lo enmarca.
func (a *panelImprenta) mirar(s motor.SitioDeImprenta) {
	p := a.l.pant
	a.sitio = &s
	var caja Rect
	if s.Rect != nil {
		caja = *s.Rect
	}
	p.verZona(s.Pagina, caja, true)
	if p.PanelAbierto { // en el teléfono tapa la página
		p.PanelAbierto = false
		p.Recomponer()
	}
}

// marcaDeImprenta es el marco del sitio que se mira, si está en esa página.
func (p *Pantalla) marcaDeImprenta(pag Pagina) []Marca {
	if p.panel == nil || p.panel.on != PanelImprenta {
		return nil
	}
	s := p.panel.imprentaP.sitio
	if s == nil || s.Rect == nil || s.Pagina != pag.Numero-1 {
		return nil
	}
	const aire = 2 // una raya fina no tiene ni alto
	r, c := *s.Rect, pag.Caja
	marco := Rect{max(r[0]-aire, c[0]), max(r[1]-aire, c[1]), min(r[2]+aire, c[2]), min(r[3]+aire, c[3])}
	if marco[0] >= marco[2] || marco[1] >= marco[3] {
		return nil
	}
	x := &cajaDeEtiqueta{dibujoDeCaja: dibujoDeCaja{papel: p.papel}}
	x.ExtendBaseWidget(x)
	return []Marca{{Rect: marco, objeto: x}}
}

// ---- Los textos ----

// textosDeImprenta son los de cada código del motor.
var textosDeImprenta = map[string]string{
	"cifrado": "pdf.archive.encrypted", "paginaIlegible": "pdf.press.unreadable",
	"fuenteSinIncrustar": "pdf.archive.fontNotEmbedded", "letraParecida": "pdf.archive.fontLookalike",
	"imagenBorrosa": "pdf.press.blurry", "imagenJusta": "pdf.press.soft",
	"colorDePantalla": "pdf.press.screenColor", "tintaExcesiva": "pdf.press.tooMuchInk",
	"rayaFina": "pdf.press.thinLine", "letraEnVariasTintas": "pdf.press.smallText",
	"blancoSobreimpreso": "pdf.press.whiteOverprint", "sinCorte": "pdf.press.noTrim",
	"sinSangre": "pdf.press.noBleed", "cercaDelCorte": "pdf.press.nearTrim",
	"otroTamano": "pdf.press.otherSize", "curvas": "pdf.press.curves",
	"transparencia": "pdf.press.transparency", "comentarios": "pdf.press.hasComments",
	"campos": "pdf.press.hasFields", "sinIntencion": "pdf.press.noIntent",
}

// delFichero son los que no están en ningún sitio.
var delFichero = []string{"cifrado", "sinIntencion"}

var detallesDeImprenta = map[string]string{
	"texto": "drawing.prop.text", "imagen": "group.image", "forma": "shape.generic", "degradado": "pdf.objects.shading",
}

// detalleDe es lo que se dice de un sitio además de su página.
func (a *panelImprenta) detalleDe(codigo string, s motor.SitioDeImprenta) string {
	var partes []string
	if k, hay := detallesDeImprenta[s.Detalle]; hay {
		partes = append(partes, a.t(k))
	} else if s.Detalle != "" {
		partes = append(partes, s.Detalle)
	}
	if s.Valor > 0 {
		n := i18n.FormatNumber(i18n.Locale(a.l.pant.Idioma), s.Valor)
		switch codigo {
		case "imagenBorrosa", "imagenJusta":
			partes = append(partes, a.l.t("pdf.press.dpi", i18n.Vars{"n": n}))
		case "tintaExcesiva":
			partes = append(partes, n+" %")
		default:
			partes = append(partes, n+" pt")
		}
	}
	return strings.Join(partes, " · ")
}

func (a *panelImprenta) t(clave string) string { return a.l.t(clave, nil) }

func (a *panelImprenta) rehacer() {
	if a.l.on == PanelImprenta {
		a.l.Recomponer()
	}
	a.l.pant.refrescarEtiquetas()
}

// trasComponer: lo que se pulsó puede haber dejado de estar, y el teclado no se pierde.
func (a *panelImprenta) trasComponer() {
	if a == nil || a.l.on != PanelImprenta || a.marco == nil {
		return
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(a.marco)
	if c == nil || c.Focused() == nil || !a.mandos.perdido(c.Focused()) {
		return
	}
	if f, es := a.mandos.puestos["papel"].(fyne.Focusable); es {
		ui.Enfocar(c, f)
	}
}

// nombreDelPapel es el elegido, como se lee en el selector.
func (a *panelImprenta) nombreDelPapel() string {
	rotulos, i := a.opcionesDePapel()
	if i < 0 {
		return ""
	}
	return rotulos[i]
}

// opcionesDePapel son los rótulos del selector, y cuál va elegido.
func (a *panelImprenta) opcionesDePapel() ([]string, int) {
	suyo := ""
	if a.informe != nil && a.informe.Condicion != "" {
		suyo = a.l.t("pdf.press.paper.own", i18n.Vars{"name": a.informe.Condicion})
	}
	return a.rotulosDelPapel(a.t, suyo)
}
