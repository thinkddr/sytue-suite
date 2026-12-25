// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// EstadoOCR es la respuesta de `op: estado` del reconocimiento.
type EstadoOCR struct {
	PaginasSinTexto []int `json:"paginas_sin_texto"`
	// PaginasReconocidas llevan una capa puesta aquí: reconocerlas otra vez la sustituye.
	PaginasReconocidas []int    `json:"paginas_reconocidas"`
	Total              int      `json:"total"`
	Disponible         bool     `json:"disponible"`
	Idiomas            []string `json:"idiomas"`
}

// InformeArchivo es la respuesta de `op: comprobar-archivo`.
type InformeArchivo struct {
	CumplePDFA bool `json:"cumple_pdfa"`
	// SePuede hacer una copia PDF/A, aunque el documento todavía no cumpla.
	SePuede   bool                    `json:"se_puede"`
	Problemas []IncumplimientoArchivo `json:"problemas"`
}

// IncumplimientoArchivo es algo que le falta para ser PDF/A.
type IncumplimientoArchivo struct {
	Codigo  string `json:"codigo"`
	Detalle string `json:"detalle,omitempty"`
	// Arreglable: lo resuelve la copia PDF/A al hacerla.
	Arreglable bool `json:"arreglable,omitempty"`
}

// maxPorTanda es `maxPaginasPorOCR` del motor, repetido a propósito: sin él la interfaz
// calla y el corte se descubre cuando faltan páginas.
const maxPorTanda = 25

// dialogoHerramientas es `Herramientas`: comprimir, recortar, reconocer texto, exportar
// las páginas como imágenes y preparar para archivo.
type dialogoHerramientas struct {
	a        *dialogoAbierto
	nivel    string
	web      bool // comprimido para verse mientras se descarga
	margenes *ui.Entrada
	// ocr es el estado del reconocimiento; nil mientras no llega o si no hay servicio.
	ocr        *EstadoOCR
	idiomas    string // vacío: el primero que se ofrece
	paginasOCR *ui.Entrada
	informe    *InformeArchivo
	idioma     *ui.Entrada
	espacio    *motor.EspacioDelDocumento
	medida     ajustesAMedida
	escaneos   *mejoraDeEscaneos
	tamano     *tamanoDePaginas
	recorte    *recorteDePaginas
}

func nuevoDialogoHerramientas(a *dialogoAbierto) *dialogoHerramientas {
	d := &dialogoHerramientas{a: a, nivel: "equilibrada", escaneos: nuevaMejoraDeEscaneos(a.campoConCuales()), tamano: nuevoTamanoDePaginas(a.campoConCuales()), recorte: &a.p.recorte}
	if a.paso != nil {
		d.ponerPaso(a.paso.Op, a.paso.Campos)
		d.medida.OpcionesDeOptimizar = comoElNivel("")
		if x := a.paso.Optimizar; x != nil {
			d.medida.OpcionesDeOptimizar = *x
		}
		return d
	}
	d.preguntarOCR()
	d.preguntarEspacio()
	return d
}

// ponerPaso trae lo que ya tenía el paso de una acción; lo que no tenga, como siempre.
func (d *dialogoHerramientas) ponerPaso(op string, c map[string]string) {
	d.nivel, d.web = cmp.Or(c["nivel"], d.nivel), c["web"] == "1"
	d.recorte = &recorteDePaginas{paginas: d.a.campoConCuales(), caja: c["caja"]}
	if m := c["margenes"]; m != "auto" && m != "quitar" {
		d.recorte.margenes = c["margenes"]
	}
	d.recorte.paginas.poner(c["paginas"])
	d.escaneos.poner(c)
	d.idiomas = c["idiomas"]
	d.paginasOCR = entradaDialogo(d.a.t("pdf.tools.ocr.pagesExample"), 0)
	d.paginasOCR.PonerTexto(c["paginas"])
	if op == "tamano" {
		d.tamano.poner(c)
	}
	if op == "archivo" {
		d.nuevoIdioma(cmp.Or(c["idioma"], idiomaDeArchivo))
	}
	if op == "reconocer-texto" {
		d.preguntarOCR()
	}
}

// vistaDePaso es solo la operación del paso.
func (d *dialogoHerramientas) vistaDePaso(ancho float32) fyne.CanvasObject {
	switch d.a.paso.Op {
	case "recortar":
		return d.recortar(ancho)
	case "tamano":
		return d.tamanoDeLasPaginas(ancho)
	case "escaneos":
		return d.mejorar(ancho)
	case "reconocer-texto":
		return d.reconocerEnUnPaso(ancho)
	case "archivo":
		return seccion(d.a.t("pdf.tools.archive"), true, notaTenue(d.a.t("pdf.tools.archive.help"), "text-muted", ancho), d.archivar(ancho))
	default:
		return d.comprimir(ancho)
	}
}

var nivelesCompresion = []struct{ nivel, rotulo, ayuda string }{
	{"sin-perdida", "pdf.tools.lossless", "pdf.tools.level.lossless"},
	{"equilibrada", "pdf.tools.balanced", "pdf.tools.level.balanced"},
	{"fuerte", "pdf.tools.strong", "pdf.tools.level.strong"},
	{string(motor.CompresionAMedida), "pdf.tools.size.custom", "pdf.tools.level.custom"},
}

func (d *dialogoHerramientas) vista(ancho float32) fyne.CanvasObject {
	if d.a.paso != nil {
		return d.vistaDePaso(ancho)
	}
	secciones := []fyne.CanvasObject{d.comprimir(ancho), d.recortar(ancho), d.grises(ancho), d.mejorar(ancho), d.tamanoDeLasPaginas(ancho)}
	if s := d.reconocer(ancho); s != nil {
		secciones = append(secciones, s)
	}
	secciones = append(secciones, d.archivo(ancho), d.imprenta(ancho), d.acciones(ancho), d.enlazarDirecciones(ancho))
	return container.New(ui.Columna{Hueco: tema.Espacio(5)}, secciones...)
}

// seccion es `<section class="flex flex-col gap-2">` con su `<h3 class="text-sm
// font-medium">`; las que no son la primera llevan `border-t pt-4`.
func seccion(titulo string, conBorde bool, partes ...fyne.CanvasObject) fyne.CanvasObject {
	col := container.New(ui.Columna{Hueco: tema.Espacio(2)},
		append([]fyne.CanvasObject{ui.NuevoRotulo(titulo, tema.TextoSM, ui.Medio, "text")}, partes...)...)
	if !conBorde {
		return col
	}
	return container.New(conLineaArriba{sep: tema.Espacio(4)}, filetePanel(), col)
}

func (d *dialogoHerramientas) primario(clave string, f func()) *Accion {
	b := botonPrimario(d.a.t(clave), tema.TextoXS, tema.Espacio(3), tema.Espacio(1.5), f)
	b.Inerte = d.a.p.Trabajando
	return b
}

func (d *dialogoHerramientas) secundario(clave string, f func()) *Accion {
	b := botonPanel(d.a.t(clave), tema.TextoXS, tema.Espacio(1.5), f)
	b.PX, b.Inerte = tema.Espacio(3), d.a.p.Trabajando
	return b
}

func (d *dialogoHerramientas) comprimir(ancho float32) fyne.CanvasObject {
	a := d.a
	opciones := make([]string, len(nivelesCompresion))
	elegido, ayuda := 1, "pdf.tools.level.balanced"
	for i, n := range nivelesCompresion {
		opciones[i] = a.t(n.rotulo)
		if n.nivel == d.nivel {
			elegido, ayuda = i, n.ayuda
		}
	}
	partes := []fyne.CanvasObject{
		selectorDialogo(opciones, elegido, ancho, func(i int) { d.elegirNivel(nivelesCompresion[i].nivel) }),
		notaDialogo(a.t(ayuda), ancho),
	}
	aMedida := d.nivel == string(motor.CompresionAMedida)
	paraLaWeb := casillaDeDialogo(a.t("pdf.tools.compress.web"), d.web, ancho, func(v bool) { d.web = v })
	if aMedida {
		partes = append(partes, d.medidaVista(ancho)...)
		paraLaWeb = container.New(conLineaArriba{sep: tema.Espacio(2)}, filetePanel(), paraLaWeb) // no es de lo que se quita
	}
	partes = append(partes, paraLaWeb,
		container.New(alPrincipio{}, d.primario("pdf.tools.compress.run", func() {
			campos := map[string]string{"nivel": d.nivel}
			if d.web {
				campos["web"] = "1"
			}
			c := api.PDFCambio{Op: "comprimir", Campos: campos, Sufijo: a.t("pdf.suffix.compressed")}
			if aMedida {
				c.Datos = d.medida.OpcionesDeOptimizar
			}
			a.aplicar(c)
		})),
	)
	if d.espacio != nil {
		partes = append(partes, d.espacioVista(ancho))
	}
	return seccion(a.t("pdf.tools.compress"), false, partes...)
}

func (d *dialogoHerramientas) grises(ancho float32) fyne.CanvasObject {
	a := d.a
	pasar := d.secundario("pdf.tools.gray.run", func() {
		a.aplicar(api.PDFCambio{Op: "grises", Sufijo: a.t("pdf.suffix.gray")})
	})
	pasar.Alto = ui.SueloTactil(MedidaAccion(pasar).Height)
	return seccion(a.t("pdf.tools.gray"), true, notaDialogo(a.t("pdf.tools.gray.help"), ancho), container.New(alPrincipio{}, pasar))
}

func (d *dialogoHerramientas) imprenta(ancho float32) fyne.CanvasObject {
	a := d.a
	abrir := d.secundario("pdf.press.open", func() { a.cerrar(); a.p.abrirImprenta() })
	abrir.Alto = ui.SueloTactil(MedidaAccion(abrir).Height)
	return seccion(a.t("pdf.press"), true, notaDialogo(a.t("pdf.press.help"), ancho), container.New(alPrincipio{}, abrir))
}

func (d *dialogoHerramientas) acciones(ancho float32) fyne.CanvasObject {
	a := d.a
	abrir := paraElDedo(d.secundario("pdf.actions.doc.open", func() { a.cerrar(); a.p.abrirAcciones() }))
	return seccion(a.t("pdf.actions.doc.title"), true, notaDialogo(a.t("pdf.actions.doc.help"), ancho), container.New(alPrincipio{}, abrir))
}

// enlazarDirecciones pone un enlace en cada dirección escrita en el documento.
func (d *dialogoHerramientas) enlazarDirecciones(ancho float32) fyne.CanvasObject {
	a := d.a
	return seccion(a.t("pdf.links.fromText"), true, notaDialogo(a.t("pdf.links.fromText.help"), ancho),
		container.New(alPrincipio{}, d.secundario("pdf.links.fromText", func() {
			a.aplicarCon(api.PDFCambio{Op: "enlaces", Datos: map[string]any{"direcciones": true}}, a.t("pdf.links.saved"))
		})))
}

func (d *dialogoHerramientas) recortar(ancho float32) fyne.CanvasObject {
	a := d.a
	if d.margenes == nil {
		d.margenes = entradaDialogo("20,20,20,20", ancho)
		d.margenes.Rotulo = a.t("pdf.tools.crop.margins")
		d.margenes.PonerTexto(d.recorte.margenesPuestos())
		d.margenes.AlCambiar(func(s string) { d.recorte.margenes = s })
	}
	// El label real reparte este rótulo a32px de alto a278px. El Rotulo natural
	// pide290px y ensancha todas las secciones y sus selectores en el móvil.
	campo := conRotulo(a.t("pdf.tools.crop.margins"), d.margenes, notaDialogo(a.t("pdf.tools.crop.help"), ancho))
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	campo.Objects[0] = ui.NuevoParrafo(a.t("pdf.tools.crop.margins"), tema.TextoXS, ui.Normal, "text-muted", v).A(ancho)
	return seccion(a.t("pdf.tools.crop"), true,
		append([]fyne.CanvasObject{d.queCaja(ancho), campo}, d.recorteAyudado(ancho)...)...)
}

// ---- Reconocer ----

// preguntarOCR pregunta ANTES de enseñar la sección: puede que el servidor no tenga
// reconocimiento, o que el documento ya tenga texto en todas sus páginas; en los dos
// casos no se ofrece el botón.
func (d *dialogoHerramientas) preguntarOCR() {
	d.a.p.estadoDelOCR(func(e EstadoOCR) {
		d.ocr = &e
		if d.a.p.dialogo == d.a {
			d.a.rehacer()
		}
	})
}

// estadoDelOCR pregunta qué se puede reconocer del documento. Si no contesta, no hay nada que
// ofrecer.
func (p *Pantalla) estadoDelOCR(luego func(EstadoOCR)) {
	if p.doc == nil || p.doc.pdf == nil {
		return
	}
	doc := p.doc
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var e EstadoOCR
		err := doc.Leer(ctx, "/pdf/ocr", map[string]string{"op": "estado"}, &e)
		fyne.Do(func() {
			defer p.avisarRed()
			if err == nil {
				luego(e)
			}
		})
	}()
}

// idiomaOCR es el idioma del reconocedor (ISO 639-2, los de Tesseract) de cada uno de
// la suite: el `IDIOMA_OCR` de la web.
var idiomaOCR = map[i18n.Locale]string{
	"en": "eng", "bg": "bul", "cs": "ces", "da": "dan", "de": "deu", "el": "ell", "es": "spa",
	"et": "est", "fi": "fin", "fr": "fra", "ga": "gle", "hr": "hrv", "hu": "hun", "is": "isl",
	"it": "ita", "lt": "lit", "lv": "lav", "mt": "mlt", "nb": "nor", "nl": "nld", "pl": "pol",
	"pt": "por", "ro": "ron", "sk": "slk", "sl": "slv", "sv": "swe",
}

// opcionesDeIdioma son las combinaciones que se ofrecen, primero la del idioma de quien
// lo usa: cada idioma con el inglés (la mezcla real de un documento de empresa) y luego
// los sueltos, sin `osd`.
func opcionesDeIdioma(instalados []string, locale i18n.Locale) []string {
	suyo := idiomaOCR[locale]
	utiles := make([]string, 0, len(instalados))
	for _, l := range instalados {
		switch l {
		case "osd":
		case suyo:
			utiles = slices.Insert(utiles, 0, l)
		default:
			utiles = append(utiles, l)
		}
	}
	var pares []string
	if slices.Contains(instalados, "eng") {
		for _, l := range utiles {
			if l != "eng" {
				pares = append(pares, l+"+eng")
			}
		}
	}
	if suyo == "eng" {
		return append(utiles, pares...)
	}
	return append(pares, utiles...)
}

// nombresOCR son los de los idiomas, cada uno en su lengua, que es como se reconoce.
var nombresOCR = func() map[string]string {
	out := map[string]string{"cat": "Català", "eus": "Euskara", "glg": "Galego"}
	for l, c := range idiomaOCR {
		out[c] = i18n.Names[l]
	}
	return out
}()

// nombreDeIdioma es «Español + English» para «spa+eng».
func nombreDeIdioma(codigo string) string {
	partes := strings.Split(codigo, "+")
	for i, c := range partes {
		if n, ok := nombresOCR[c]; ok {
			partes[i] = n
		}
	}
	return strings.Join(partes, " + ")
}

func (d *dialogoHerramientas) opcionesDeIdioma() []string {
	if d.ocr == nil {
		return nil
	}
	return opcionesDeIdioma(d.ocr.Idiomas, i18n.Locale(d.a.p.Idioma))
}

// idiomaElegido es el del selector: el que se marcó o, sin tocarlo, el primero.
func (d *dialogoHerramientas) idiomaElegido() string {
	if d.idiomas != "" {
		return d.idiomas
	}
	if o := d.opcionesDeIdioma(); len(o) > 0 {
		return o[0]
	}
	return ""
}

func (d *dialogoHerramientas) reconocer(ancho float32) fyne.CanvasObject {
	a := d.a
	if d.ocr == nil {
		return nil
	}
	repasar := d.repasar()
	if !d.ocr.Disponible {
		if len(repasar) == 0 {
			return nil
		}
		return seccion(a.t("pdf.tools.ocr"), true, repasar...)
	}
	ayuda, cuantas := "pdf.tools.ocr.help", len(d.ocr.PaginasSinTexto)
	if otraVez := d.reconocerOtraVez(); len(otraVez) > 0 {
		ayuda, cuantas = "pdf.tools.ocr.again", len(otraVez)
	}
	if cuantas == 0 {
		return seccion(a.t("pdf.tools.ocr"), true, append([]fyne.CanvasObject{notaTenue(a.t("pdf.tools.ocr.alreadyText"), "text-muted", ancho)}, repasar...)...)
	}
	partes := []fyne.CanvasObject{notaTenue(a.p.tv(ayuda, i18n.Vars{"n": strconv.Itoa(cuantas)}), "text-muted", ancho)}
	if cuantas > maxPorTanda {
		partes = append(partes, avisoAmbar(a.p.tv("pdf.tools.ocr.batch", i18n.Vars{"max": strconv.Itoa(maxPorTanda)}), ancho))
	}
	partes = append(partes, d.comoReconocer(ancho)...)
	partes = append(partes, notaDialogo(d.notaOCR(), ancho))
	return seccion(a.t("pdf.tools.ocr"), true, append(partes, repasar...)...)
}

// reconocerEnUnPaso es lo que se elige para documentos que no se están viendo.
func (d *dialogoHerramientas) reconocerEnUnPaso(ancho float32) fyne.CanvasObject {
	return seccion(d.a.t("pdf.tools.ocr"), true, append(d.comoReconocer(ancho), notaDialogo(d.notaOCR(), ancho))...)
}

// comoReconocer es en qué idioma y qué páginas, con el botón.
func (d *dialogoHerramientas) comoReconocer(ancho float32) (partes []fyne.CanvasObject) {
	a := d.a
	if opciones := d.opcionesDeIdioma(); len(opciones) > 0 {
		rotulos := make([]string, len(opciones))
		elegida := 0
		for i, o := range opciones {
			rotulos[i] = nombreDeIdioma(o)
			if o == d.idiomaElegido() {
				elegida = i
			}
		}
		partes = append(partes, conRotulo(a.t("pdf.tools.ocr.languages"),
			selectorDialogo(rotulos, elegida, ancho, func(i int) { d.idiomas = opciones[i] }),
			notaDialogo(a.t("pdf.tools.ocr.languagesHelp"), ancho)))
	}
	if d.paginasOCR == nil {
		d.paginasOCR = entradaDialogo(a.t("pdf.tools.ocr.pagesExample"), ancho)
	}
	d.paginasOCR.Ancho = ancho
	return append(partes,
		conRotulo(a.t("pdf.tools.ocr.pages"), d.paginasOCR, notaDialogo(a.t("pdf.tools.ocr.pagesHelp"), ancho)),
		container.New(alPrincipio{}, d.primario("pdf.tools.ocr.run", func() { a.aplicar(d.cambioOCR()) })))
}

// repasar es el botón que lleva a repasar lo ya reconocido, si hay algo y se deja cambiar.
func (d *dialogoHerramientas) repasar() []fyne.CanvasObject {
	p := d.a.p
	if pm := p.Contenido.Permisos; len(d.ocr.PaginasReconocidas) == 0 || !pm.Modificar && pm.SoloConClaveDeDueno {
		return nil
	}
	return []fyne.CanvasObject{container.New(alPrincipio{}, d.secundario("pdf.ocr.review", func() {
		d.a.cerrar()
		p.abrirRepaso()
	}))}
}

// reconocerOtraVez son las páginas que se rehacen cuando ya no queda ninguna sin texto:
// con el idioma equivocado sale un texto plausible y mal, y la capa nueva sustituye a
// la anterior.
func (d *dialogoHerramientas) reconocerOtraVez() []int {
	if d.ocr == nil || len(d.ocr.PaginasSinTexto) > 0 {
		return nil
	}
	return d.ocr.PaginasReconocidas
}

// notaOCR es dónde se reconoce: la del servicio o, en la edición local, la del equipo.
func (d *dialogoHerramientas) notaOCR() string {
	if f := d.a.p.NotaOCR; f != nil {
		if n := f(); n != "" {
			return n
		}
	}
	return d.a.t("pdf.tools.ocr.note")
}

// cambioOCR es `reconocer-texto`: las páginas vacías NO se mandan, porque el motor
// distingue «no me dijeron nada» (y elige las que no tienen texto) de una lista vacía.
func (d *dialogoHerramientas) cambioOCR() api.PDFCambio {
	campos := map[string]string{}
	if i := d.idiomaElegido(); i != "" {
		campos["idiomas"] = i
	}
	var escritas string
	if d.paginasOCR != nil {
		escritas = strings.TrimSpace(d.paginasOCR.Texto())
	}
	if escritas == "" && d.a.paso == nil {
		otraVez := d.reconocerOtraVez()
		numeros := make([]string, len(otraVez))
		for i, p := range otraVez {
			numeros[i] = strconv.Itoa(p + 1)
		}
		escritas = strings.Join(numeros, ",")
	}
	if escritas != "" {
		campos["paginas"] = escritas
	}
	return api.PDFCambio{Op: "reconocer-texto", Campos: campos, Sufijo: d.a.t("pdf.suffix.recognised")}
}

// notaTenue es un `<p class="text-2xs">` con su tinta.
func notaTenue(texto, token string, ancho float32) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	return ui.NuevoParrafo(texto, tema.Texto2XS, ui.Normal, token, v).A(ancho)
}

// ---- Páginas sueltas ----

// nombreDePagina es `nombreDePagina`: la base, el número con tantos ceros como cifras
// tiene el total, y la extensión.
func nombreDePagina(base string, n, total int, ext string) string {
	return fmt.Sprintf("%s-%0*d.%s", base, len(strconv.Itoa(total)), n, ext)
}

// escalaDeImagen es la de una instantánea: 2, bajada si la página pasaría de 40 megapíxeles.
func escalaDeImagen(ancho, alto float64) float64 {
	e := 2.0
	if m := math.Sqrt(40e6 / (ancho * alto)); e > m {
		e = math.Max(1, m)
	}
	return e
}

// ---- Archivo ----

// claveDeProblema traduce los incumplimientos de PDF/A del motor.
func claveDeProblema(pr IncumplimientoArchivo) string {
	if pr.Codigo == "fuenteSinIncrustar" && pr.Arreglable {
		return "pdf.archive.fontLookalike"
	}
	conocidos := map[string]string{
		"cifrado": "pdf.archive.encrypted", "fuenteSinIncrustar": "pdf.archive.fontNotEmbedded",
		"conJavaScript": "pdf.archive.javascript", "conAdjuntos": "pdf.archive.attachments",
		"conAccionDeApertura": "pdf.archive.openAction", "sinMetadatosXMP": "pdf.archive.noXMP",
		"sinEstructura": "pdf.archive.noStructure", "sinIdioma": "pdf.archive.noLang",
		"imagenSinAlternativo": "pdf.archive.noAltText",
	}
	if k, ok := conocidos[pr.Codigo]; ok {
		return k
	}
	return "pdf.archive.other"
}

func (d *dialogoHerramientas) archivo(ancho float32) fyne.CanvasObject {
	a := d.a
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	partes := []fyne.CanvasObject{
		notaTenue(a.t("pdf.tools.archive.help"), "text-muted", ancho),
		container.New(alPrincipio{}, d.secundario("pdf.tools.archive.check", d.comprobar)),
	}
	if inf := d.informe; inf != nil {
		clave, tinta := "pdf.tools.archive.notYet", "warning-text"
		if inf.SePuede {
			clave, tinta = "pdf.tools.archive.fixable", "success-text"
		}
		if inf.CumplePDFA {
			clave = "pdf.tools.archive.ok"
		}
		lineas := []fyne.CanvasObject{ui.NuevoParrafo(a.t(clave), tema.TextoXS, ui.Normal, tinta, v).A(ancho)}
		for _, pr := range inf.Problemas {
			punto := "• "
			if pr.Arreglable && inf.SePuede {
				punto = "✓ "
			}
			texto := punto + a.t(claveDeProblema(pr))
			if pr.Detalle != "" {
				texto += " (" + pr.Detalle + ")"
			}
			lineas = append(lineas, notaTenue(texto, "text-subtle", ancho))
		}
		if inf.SePuede {
			lineas = append(lineas, d.archivar(ancho))
		}
		partes = append(partes, container.New(ui.Columna{Hueco: tema.Espacio(1)}, lineas...))
	}
	return seccion(a.t("pdf.tools.archive"), true, partes...)
}

// idiomaDeArchivo es el que se propone para declarar el documento.
const idiomaDeArchivo = "es-ES"

func (d *dialogoHerramientas) nuevoIdioma(texto string) {
	d.idioma = nuevoCampoPanel("", tema.Espacio(1), tema.RadioMD, 0)
	d.idioma.PonerTexto(texto)
}

// archivar es en qué idioma está y el botón de declararlo PDF/A.
func (d *dialogoHerramientas) archivar(ancho float32) fyne.CanvasObject {
	a := d.a
	declarar := d.primario("pdf.tools.archive.run", func() {
		a.aplicar(api.PDFCambio{Op: "archivo", Campos: map[string]string{"nivel": "2B", "idioma": d.idioma.Texto()}, Sufijo: a.t("pdf.suffix.archived")})
	})
	if d.idioma == nil {
		d.nuevoIdioma(idiomaDeArchivo)
	}
	d.idioma.Ancho = ancho - tema.Espacio(2) - declarar.MinSize().Width
	// `mt-1 flex items-end gap-2`: el campo con su rótulo y el botón abajo.
	campo := container.New(ui.Columna{Hueco: tema.Espacio(1)}, ui.NuevoRotulo(a.t("pdf.tools.archive.lang"), tema.Texto2XS, ui.Normal, "text-muted"), d.idioma)
	alto := campo.MinSize().Height
	return container.New(ui.Margen{Arr: tema.Espacio(1)}, container.New(ui.Fila{Hueco: tema.Espacio(2)},
		campo, container.New(ui.Margen{Arr: alto - declarar.MinSize().Height}, declarar)))
}

// comprobar pregunta si el documento se puede declarar PDF/A; un fallo no dice nada,
// como en la web.
func (d *dialogoHerramientas) comprobar() {
	p := d.a.p
	if p.doc == nil {
		return
	}
	doc := p.doc
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var inf InformeArchivo
		err := doc.Leer(ctx, "/pdf/tools", map[string]string{"op": "comprobar-archivo"}, &inf)
		fyne.Do(func() {
			defer p.avisarRed()
			d.informe = nil
			if err == nil {
				d.informe = &inf
			}
			d.a.rehacer()
		})
	}()
}
