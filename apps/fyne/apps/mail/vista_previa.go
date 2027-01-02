// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"path"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/externo"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// # Ver un adjunto o el original sin bajarlos
//
// Lo manda cualquiera, así que se elige lo que NO puede hacer nada: imágenes de mapa de
// bits con tope de píxeles (`externo.Decodificar`), un PDF dibujado por nuestro motor
// (`apps/nucleo/pdf`) y texto. El HTML y el SVG se ven como texto: son documentos con
// código, no fotos. Lo que no está aquí, se descarga.
//
// Gemelo de `apps/frontend/apps/mail/src/lib/vistaPrevia.ts`; los casos de los dos están en
// `testdata/vista-previa.json`.

// Los topes, los de la web: más grande no se abre aquí, de un texto se enseña el principio
// y de un PDF, las primeras páginas.
const (
	topeVista      = 25 << 20
	topeTexto      = 200_000
	paginasMuestra = 10
	// lotePDF es lo que el motor dibuja de una vez en PNG (`MaxPNGViewPages`).
	lotePDF = pdf.MaxPNGViewPages
)

// Las tres clases de vista, y ninguna.
const (
	vistaNinguna = ""
	vistaImagen  = "imagen"
	vistaPDF     = "pdf"
	vistaTexto   = "texto"
)

var (
	mimeImagen     = expresion.Perezosa(`^image/(?:p?jpe?g|(?:x-)?png|gif|webp|bmp)$`)
	mimeTexto      = expresion.Perezosa(`^text/|^application/(?:json|xml|x-yaml|yaml|javascript|sql)$|\+(?:xml|json)$`)
	mimePorExt     = map[string]string{"jpg": "image/jpeg", "jpeg": "image/jpeg", "png": "image/png", "gif": "image/gif", "webp": "image/webp", "bmp": "image/bmp", "pdf": "application/pdf"}
	extensionTexto = strings.Fields("txt csv tsv md log json xml html htm svg css js ts yml yaml ini toml sql ics vcf eml")
	errVista       = errors.New("correo: el adjunto no se puede enseñar")
)

// tipoReal es el tipo MIME sin parámetros; el genérico se sustituye por el que dice la
// extensión.
func tipoReal(nombre, tipo string) string {
	mime := strings.ToLower(strings.TrimSpace(strings.SplitN(tipo, ";", 2)[0]))
	if mime != "" && mime != "application/octet-stream" {
		return mime
	}
	ext := strings.ToLower(strings.TrimPrefix(path.Ext(nombre), "."))
	if de, hay := mimePorExt[ext]; hay {
		return de
	}
	if slices.Contains(extensionTexto, ext) {
		return "text/plain"
	}
	return mime
}

// tipoDeVista dice cómo se enseña un adjunto; vacío, no se enseña.
func tipoDeVista(nombre, tipo string) string {
	switch mime := tipoReal(nombre, tipo); {
	case mimeImagen.MatchString(mime):
		return vistaImagen
	case mime == "application/pdf":
		return vistaPDF
	case mimeTexto.MatchString(mime):
		return vistaTexto
	}
	return vistaNinguna
}

// contenidoVista es lo que ya se puede poner en pantalla: texto o imágenes.
type contenidoVista struct {
	texto    string
	cortado  bool
	imagenes []image.Image
	// total son las páginas que tiene el PDF; papel, que se pintan sobre blanco.
	total int
	papel bool
}

// leerVista prepara el adjunto. Corre fuera del hilo de la interfaz.
func leerVista(ctx context.Context, clase string, datos []byte) (contenidoVista, error) {
	switch clase {
	case vistaImagen:
		im, err := externo.Decodificar(datos)
		return contenidoVista{imagenes: []image.Image{im}, total: 1}, err
	case vistaPDF:
		return paginasDePDF(ctx, datos)
	case vistaTexto:
		return contenidoVista{texto: textoSinControles(datos[:min(len(datos), topeTexto)]), cortado: len(datos) > topeTexto}, nil
	}
	return contenidoVista{}, errVista
}

// paginasDePDF dibuja las primeras páginas. Se usa el motor de la casa y no el visor del
// sistema porque el PDF de un correo puede traer JavaScript, formularios que envían y
// acciones al abrirse; de aquí solo salen dibujos.
func paginasDePDF(ctx context.Context, datos []byte) (c contenidoVista, err error) {
	// En la web el motor vive en un worker: si un PDF lo tumba, se cae el worker. Aquí se
	// llevaría la ventana, y con ella lo que se estuviera escribiendo.
	defer func() {
		if x := recover(); x != nil {
			c, err = contenidoVista{}, fmt.Errorf("%w: %v", errVista, x)
		}
	}()
	sesion := pdf.NewDeviceSession()
	id, resumen, err := sesion.Open(datos, "")
	if err != nil {
		return c, err
	}
	defer sesion.Close(id)
	c.total, _ = resumen["total"].(int)
	c.papel = true
	hasta := min(c.total, paginasMuestra)
	for desde := 1; desde <= hasta; desde += lotePDF {
		r, err := sesion.Render(ctx, id, map[string]string{
			"paginas": fmt.Sprintf("%d-%d", desde, min(desde+lotePDF-1, hasta)), "escala": "1.5", "formato": "png",
		})
		if err != nil {
			return c, err
		}
		var lote struct {
			Paginas map[int][]byte `json:"paginas"`
		}
		if err := json.Unmarshal(r.Data, &lote); err != nil {
			return c, err
		}
		for n := desde; n < desde+len(lote.Paginas); n++ {
			im, _, err := image.Decode(bytes.NewReader(lote.Paginas[n]))
			if err != nil {
				return c, err
			}
			c.imagenes = append(c.imagenes, im)
		}
	}
	if len(c.imagenes) == 0 {
		return c, errVista
	}
	return c, nil
}

// ---- El diálogo ----

// verAdjunto es «Ver»: el adjunto en grande, sin dejarlo en el disco.
func (b *Buzon) verAdjunto(m Mensaje, a AdjuntoVisible) {
	vistos := adjuntosVistos(b.cuerpos[m.ID], b.fmto != nil)
	lista := make([]adjuntoDelHilo, 0, len(vistos))
	en := -1
	for _, x := range vistos {
		if x.Indice == a.Indice {
			en = len(lista)
		}
		lista = append(lista, adjuntoDelHilo{mensaje: m, adjunto: x})
	}
	if en < 0 {
		lista, en = []adjuntoDelHilo{{mensaje: m, adjunto: a}}, 0
	}
	b.verAdjuntoEnLista(lista, en)
}

// verAdjuntoEnLista abre la vista previa en `todos[en]` y deja pasar al anterior y al
// siguiente de toda la lista (de un mensaje, o de toda la conversación en AdjuntosDelHilo).
func (b *Buzon) verAdjuntoEnLista(todos []adjuntoDelHilo, en int) {
	if en < 0 || en >= len(todos) {
		return
	}
	t := b.P.T
	elegido := todos[en]
	nombre := nombreAdjunto(elegido.adjunto.Adjunto)
	if tipoDeVista(nombre, elegido.adjunto.Tipo) == vistaNinguna {
		if hayVistaRapida() {
			b.verEnElSistema(elegido.adjunto)
		}
		return
	}
	p := &pasoDeAdjuntos{b: b}
	for i, x := range todos {
		if tipoDeVista(nombreAdjunto(x.adjunto.Adjunto), x.adjunto.Tipo) == vistaNinguna {
			continue
		}
		if i == en {
			p.en = len(p.lista)
		}
		p.lista = append(p.lista, x)
	}
	if len(p.lista) == 0 {
		p.lista = []adjuntoDelHilo{elegido}
	}
	bajar := ui.NuevoBoton(t.T("settings.download", nil), func() {
		x := p.lista[p.en]
		b.descargarAdjunto(x.mensaje, x.adjunto)
	}).Con(ui.Primario, ui.TallaMD)
	bajar.Glifo, bajar.TamIcono = Glifo(DescargaD, TallaGlifoLector, "on-primary", tema.De(fyne.CurrentApp().Settings().ThemeVariant())), TallaGlifoLector
	p.d = b.dialogoQueLee(nombre, bajar)
	if p.d == nil {
		return
	}
	p.ponerFlechas()
	p.leer()
}

// pasoDeAdjuntos es la vista previa de una lista de adjuntos, uno detrás de otro.
type pasoDeAdjuntos struct {
	b     *Buzon
	d     *ui.Dialogo
	lista []adjuntoDelHilo
	en    int
	// dejar corta la lectura del que se estaba viendo.
	dejar       func()
	antes, tras *ui.Boton
	cuenta      *ui.Rotulo
}

// ponerFlechas añade al pie «anterior», «2 / 5» y «siguiente», si hay más de uno que ver.
func (p *pasoDeAdjuntos) ponerFlechas() {
	pie, es := p.d.Pie.(*fyne.Container)
	if len(p.lista) < 2 || !es {
		return
	}
	t := p.b.P.T
	boton := func(clave string, i iconos.Icono, paso int) *ui.Boton {
		x := ui.NuevoBoton(t.T(clave, nil), func() { p.pasar(paso) }).Con(ui.Fantasma, ui.TallaMD)
		x.Rotulo, x.SoloIcono, x.Icono, x.TamIcono = x.Texto, true, i, TallaGlifoLector
		return x
	}
	p.antes = boton("reader.previewPrevious", iconos.ChevronIzquierda, -1)
	p.tras = boton("reader.previewNext", iconos.ChevronDerecha, 1)
	p.cuenta = ui.NuevoRotulo("", tema.TextoSM, ui.Normal, "text-muted")
	// Las flechas del teclado, desde cualquier botón del pie; desde un texto, `pasarConTeclas`.
	for _, o := range append([]fyne.CanvasObject{p.antes, p.tras}, pie.Objects...) {
		if x, es := o.(*ui.Boton); es {
			x.AlMover = func(delta int, extremo bool) {
				if !extremo {
					p.pasar(delta)
				}
			}
		}
	}
	p.contar()
	pie.Objects = append([]fyne.CanvasObject{p.antes, p.cuenta, p.tras}, pie.Objects...)
	p.d.CambiarPie(pie)
	if c := p.b.P.Lienzo(); c != nil && !ui.EsTactil() {
		if x := p.tras; x.Inerte {
			c.Focus(p.antes)
		} else {
			c.Focus(x)
		}
	}
}

// pasarConTeclas es pasar con el foco en el texto que se va: se queda en las flechas del pie,
// para poder seguir pasando.
func (p *pasoDeAdjuntos) pasarConTeclas(paso int) {
	p.pasar(paso)
	c := p.b.P.Lienzo()
	switch {
	case c == nil || p.antes == nil:
	case !p.tras.Inerte && (paso > 0 || p.antes.Inerte):
		c.Focus(p.tras)
	default:
		c.Focus(p.antes)
	}
}

func (p *pasoDeAdjuntos) contar() {
	p.cuenta.Texto = numero(p.en+1) + " / " + numero(len(p.lista))
	p.antes.Inerte, p.tras.Inerte = p.en == 0, p.en == len(p.lista)-1
	for _, o := range []fyne.CanvasObject{p.cuenta, p.antes, p.tras} {
		o.Refresh()
	}
}

func (p *pasoDeAdjuntos) pasar(paso int) {
	en := p.en + paso
	if p.antes == nil || en < 0 || en >= len(p.lista) {
		return
	}
	p.en = en
	p.contar()
	p.leer()
}

func (p *pasoDeAdjuntos) leer() {
	if p.dejar != nil {
		p.dejar()
	}
	b, d, a := p.b, p.d, p.lista[p.en].adjunto
	nombre := nombreAdjunto(a.Adjunto)
	clase := tipoDeVista(nombre, a.Tipo)
	d.Titulo = nombre
	if len(a.Datos) > topeVista {
		d.CambiarCuerpo(b.noSeVe(b.P.T.T("reader.previewTooBig", nil)))
		return
	}
	d.CambiarCuerpo(b.esperando())
	p.dejar = leerEn(b, d, func(ctx context.Context) (contenidoVista, error) {
		return leerVista(ctx, clase, a.Datos)
	}, func(c contenidoVista) fyne.CanvasObject {
		if clase == vistaTexto {
			return b.escritoConCorte("", nombre, c.texto, c.cortado, d, p.pasarConTeclas)
		}
		return b.laminas(c, nombre)
	})
}

// verOriginal es «Ver el original»: las cabeceras y el contenido del mensaje tal como
// llegó, como texto.
func (b *Buzon) verOriginal(m Mensaje) {
	t := b.P.T
	d := b.dialogoQueLee(t.T("reader.viewSource", nil), nil)
	if d == nil {
		return
	}
	leerEn(b, d, func(ctx context.Context) (Original, error) {
		datos, err := b.crudo(ctx, m.ID)
		return PartirOriginal(datos, topeOriginal), err
	}, func(o Original) fyne.CanvasObject {
		cabeceras := t.T("reader.sourceHeaders", nil)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		copiar := ui.NuevoBoton(t.T("reader.copyHeaders", nil), func() { b.copiar(o.Cabeceras) }).Con(ui.Fantasma, ui.TallaSM)
		copiar.Icono, copiar.TamIcono = iconos.Copias, TallaGlifoLector
		columna := container.New(ui.Columna{Hueco: tema.Espacio(4)}, container.New(ui.Columna{Hueco: tema.Espacio(1)},
			container.New(extremos{centro: true}, tituloDeEscrito(cabeceras, v), copiar),
			b.escritoConCorte("", cabeceras, o.Cabeceras, false, d, nil)))
		if o.Cuerpo != "" {
			cuerpo := t.T("reader.sourceBody", nil)
			columna.Add(b.escritoConCorte(cuerpo, cuerpo, o.Cuerpo, o.Cortado, d, nil))
		}
		return columna
	})
}

// dialogoQueLee abre un diálogo ancho con la rueda puesta y «Cerrar» en el pie, más la
// acción que se le dé.
func (b *Buzon) dialogoQueLee(titulo string, accion *ui.Boton) *ui.Dialogo {
	lienzo := b.P.Lienzo()
	if lienzo == nil {
		return nil
	}
	t := b.P.T
	d := ui.NuevoDialogo(titulo, b.esperando())
	cerrar := ui.NuevoBoton(t.T("common.close", nil), func() { d.AlCerrar() }).Con(ui.Secundario, ui.TallaMD)
	pie := []fyne.CanvasObject{cerrar}
	if accion != nil {
		cerrar.Variante = ui.Fantasma
		pie = append(pie, accion)
	}
	d.Con(ui.DialogoXL, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, pie...))
	d.RotuloCerrar, d.AlCerrar = t.T("ui.close", nil), d.Cerrar
	d.Mostrar(lienzo)
	return d
}

// esperando es la rueda de un diálogo que lee.
func (b *Buzon) esperando() fyne.CanvasObject {
	rueda := ui.NuevaRueda(24, "text-subtle", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	rueda.Rotulo = b.P.T.T("common.loading", nil)
	return container.New(altoFijo(tema.Espacio(40)), container.NewCenter(rueda))
}

// leerEn lee lo que el diálogo va a enseñar y lo pone, o dice que no ha podido y deja
// repetirlo. Al cerrarlo, o con lo que devuelve, se deja de leer.
func leerEn[T any](b *Buzon, d *ui.Dialogo, leer func(context.Context) (T, error), poner func(T) fyne.CanvasObject) func() {
	return leerEnCon(b, d, "reader.previewFailed", leer, poner)
}

// leerEnCon es leerEn con la frase de cuando falla.
func leerEnCon[T any](b *Buzon, d *ui.Dialogo, fallo string, leer func(context.Context) (T, error), poner func(T) fyne.CanvasObject) func() {
	vida, soltar := context.WithCancel(b.ctx)
	d.AlCerrar = func() { soltar(); d.Cerrar() }
	//nolint:contextcheck // `vida` es la del buzón (b.ctx) recortada a lo que dure el diálogo.
	pedir(b, func(context.Context) (T, error) { return leer(vida) }, func(v T, err error) {
		if !d.Abierto() || vida.Err() != nil {
			return
		}
		if err != nil {
			otra := ui.NuevoBoton(b.P.T.T("common.retry", nil), func() {
				d.CambiarCuerpo(b.esperando())
				leerEnCon(b, d, fallo, leer, poner)
			}).Con(ui.Secundario, ui.TallaSM)
			d.CambiarCuerpo(container.New(ui.Columna{}, b.noSeVe(b.P.T.T(fallo, nil)),
				container.New(ui.Flujo{}, otra)))
			return
		}
		d.CambiarCuerpo(poner(v))
	})
	return soltar
}

// noSeVe es la frase de cuando no se puede enseñar.
func (b *Buzon) noSeVe(texto string) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	return container.New(ui.Margen{Arr: tema.Espacio(8), Abj: tema.Espacio(8)},
		ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "text-muted", v))
}

// laminas son la imagen o las páginas del PDF, una debajo de otra.
func (b *Buzon) laminas(c contenidoVista, nombre string) fyne.CanvasObject {
	t := b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	columna := container.New(ui.Columna{Hueco: tema.Espacio(3)})
	for i, im := range c.imagenes {
		rotulo := nombre
		if c.total > 1 {
			rotulo = t.T("reader.previewPage", i18n.Vars{"page": i + 1, "total": c.total})
		}
		columna.Add(nuevaLamina(im, rotulo, c.papel, v))
	}
	if c.total > len(c.imagenes) {
		columna.Add(ui.NuevoParrafo(t.T("reader.previewMore", i18n.Vars{"count": len(c.imagenes), "total": c.total}),
			tema.TextoSM, ui.Normal, "text-subtle", v))
	}
	return columna
}

// altoFijo deja un hueco de ese alto como mínimo.
type altoFijo float32

func (a altoFijo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, max(float32(a), objs[0].MinSize().Height))
}

func (a altoFijo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
}

// lamina es una imagen con su proporción: una página, a todo el ancho; una foto, sin pasar
// de su tamaño.
type lamina struct {
	widget.BaseWidget
	rotulo  string
	im      image.Image
	papel   bool
	filete  color.NRGBA
	natural fyne.Size
}

func nuevaLamina(im image.Image, rotulo string, papel bool, v tema.Variante) *lamina {
	b := im.Bounds()
	l := &lamina{
		rotulo: rotulo, im: im, papel: papel, filete: tema.Color("border-subtle", v),
		natural: fyne.NewSize(float32(max(b.Dx(), 1)), float32(max(b.Dy(), 1))),
	}
	l.ExtendBaseWidget(l)
	return l
}

// AccessibilityLabel es el nombre del fichero o el número de página.
func (l *lamina) AccessibilityLabel() string { return l.rotulo }

// AccessibilityRole implementa fyne.Accessible.
func (l *lamina) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

func (l *lamina) medida(ancho float32) fyne.Size {
	w := ancho
	if !l.papel {
		w = min(ancho, l.natural.Width)
	}
	return fyne.NewSize(w, w*l.natural.Height/l.natural.Width)
}

// AltoPara es el alto a ese ancho (`ui.AltoA`).
func (l *lamina) AltoPara(ancho float32) float32 { return l.medida(ancho).Height }

func (l *lamina) CreateRenderer() fyne.WidgetRenderer {
	fondo := canvas.NewRectangle(color.NRGBA{})
	if l.papel {
		fondo.FillColor = color.White // el papel es blanco también de noche
	}
	fondo.StrokeColor, fondo.StrokeWidth, fondo.CornerRadius = l.filete, tema.Borde, tema.RadioMD
	im := canvas.NewImageFromImage(l.im)
	im.FillMode, im.ScaleMode = canvas.ImageFillContain, canvas.ImageScaleSmooth
	return &laminaRenderer{l: l, fondo: fondo, im: im}
}

type laminaRenderer struct {
	l     *lamina
	fondo *canvas.Rectangle
	im    *canvas.Image
}

func (r *laminaRenderer) MinSize() fyne.Size {
	w := r.l.Size().Width
	return fyne.NewSize(0, r.l.medida(max(w, 1)).Height)
}
func (r *laminaRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.fondo, r.im} }
func (r *laminaRenderer) Destroy()                     {}
func (r *laminaRenderer) Refresh()                     { r.fondo.Refresh(); r.im.Refresh() }

func (r *laminaRenderer) Layout(t fyne.Size) {
	m := r.l.medida(t.Width)
	pos := fyne.NewPos((t.Width-m.Width)/2, 0)
	r.fondo.Move(pos)
	r.fondo.Resize(m)
	r.im.Move(pos.Add(fyne.NewPos(tema.Borde, tema.Borde)))
	r.im.Resize(fyne.NewSize(max(m.Width-2*tema.Borde, 0), max(m.Height-2*tema.Borde, 0)))
}

// ---- Texto tal cual ----

// escritoConCorte es el cuadro de texto con su título (si lo tiene) y, si no está entero,
// la frase que lo dice.
func tituloDeEscrito(titulo string, v tema.Variante) fyne.CanvasObject {
	return ui.NuevoParrafo(titulo, tema.TextoSM, ui.SemiNegrita, "text", v)
}

func (b *Buzon) escritoConCorte(titulo, rotulo, texto string, cortado bool, d *ui.Dialogo, alPasar func(paso int)) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	columna := container.New(ui.Columna{Hueco: tema.Espacio(1.5)})
	if titulo != "" {
		columna.Add(ui.NuevoRotulo(titulo, tema.TextoSM, ui.SemiNegrita, "text"))
	}
	tope := float32(24 * tema.Rem)
	if l := b.P.Lienzo(); l != nil {
		tope = 0.6 * l.Size().Height // `max-h-[60dvh]`
	}
	e := nuevoTextoLargo(texto, rotulo, tope)
	e.alPasar = alPasar
	e.alMenu = func() []fyne.CanvasObject { return b.menuDeEscrito(e) }
	e.elector.AlElegir = func(*ui.Elector) {
		// Lo elegido es uno en toda la pantalla: elegir aquí lo quita del otro cuadro.
		if x := b.escrito; x != nil && x != e {
			x.elector.Quitar()
		}
		b.escrito, b.escritoVivo = e, d.Abierto
		e.tomarFoco()
	}
	columna.Add(e)
	if cortado {
		columna.Add(ui.NuevoParrafo(b.P.T.T("reader.previewCut", nil), tema.TextoSM, ui.Normal, "text-subtle", v))
	}
	return columna
}
