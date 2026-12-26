// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"bytes"
	"context"
	"errors"
	"image/color"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	// El AVIF se descodifica con libavif y dav1d compilados a WASM, sin CGO: el repo no
	// tenía nada que leyera AV1 y un descodificador propio de AV1 no es razonable.
	_ "github.com/gen2brain/avif"
	// El WebP no lo abre SyPhotos (sin miniatura en el servicio) y sí la vista previa.
	_ "golang.org/x/image/webp"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/externo"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # La vista previa
//
// `PreviewDialog` de FileBrowser.tsx, pero solo para lo que NO tiene app en la suite:
// un PDF abre CertiPDF, una foto SyPhotos y un documento Docus/Calcus/Diapos
// (CONVENTIONS.md §13.6). Lo que queda es el texto —el `<pre>` de la web, para
// `TEXT_EXTS` y hasta 1 MB— y las imágenes que SyPhotos no sabe leer (WebP, AVIF). El
// SVG no tiene vista previa nativa desde FYS-07: se descarga. Un ZIP se ve por dentro
// (visores.go) sin extraerlo.
//
// «Compartido conmigo» es la excepción: lo de otra persona no lo abre ninguna app
// (abren ficheros de TU unidad por id), así que ahí la vista previa también enseña las
// fotos —JPEG, PNG, GIF— que en tu unidad irían a SyPhotos.
//
// Un AVIF, con `gen2brain/avif` (libavif + dav1d en WASM, sin CGO), que se registra en
// `image.Decode`: si el sistema tiene libavif la usa, y si no, la suya.

// extensionesTexto es el `TEXT_EXTS` de la web.
var extensionesTexto = map[string]bool{
	"txt": true, "md": true, "csv": true, "json": true, "log": true, "xml": true, "yaml": true,
	"yml": true, "ini": true, "toml": true, "js": true, "ts": true, "css": true, "html": true,
	"htm": true, "sh": true, "go": true, "py": true, "sql": true,
}

// TopeVistaImagen es lo que se lee de una imagen para enseñarla. La web no tiene tope
// (es un `<img>`); este solo evita llenar la memoria con un fichero que dice ser una foto.
const TopeVistaImagen = 64 << 20

// TopeVistaTexto es el MB a partir del cual un texto se descarga en vez de enseñarse: un
// `<pre>` enorme congela la pestaña, y aquí un lienzo con cien mil líneas también.
const TopeVistaTexto = 1_000_000

// extensionesFotoSinApp son las fotos que en tu unidad abre SyPhotos y que, sin app que
// pueda abrirlas (lo compartido contigo), se ven en la vista previa.
var extensionesFotoSinApp = map[string]bool{"jpg": true, "jpeg": true, "png": true, "gif": true}

// TipoVista es qué visor le toca a un fichero sin app: "texto", "imagen", "zip" o "".
// `sinApp` es para lo que ninguna app de la suite puede abrir (lo compartido contigo):
// entonces también las fotos que de otro modo irían a SyPhotos.
func TipoVista(el Elemento, sinApp bool) string {
	tipo := visorDe(el, sinApp)
	if tope := topeVista(tipo); tope > 0 && el.Tamano > tope {
		return ""
	}
	return tipo
}

// topeVista es hasta dónde se lee para cada visor. El ZIP va entero a memoria, y en un
// teléfono eso cierra la app mucho antes.
func topeVista(tipo string) int64 {
	switch tipo {
	case "texto":
		return TopeVistaTexto
	case "imagen":
		return TopeVistaImagen
	case "zip":
		if ui.EsTactil() {
			return TopeZipDentro / 4
		}
		return TopeZipDentro
	}
	return 0
}

// visorDe es el visor que le toca por su nombre, quepa o no.
func visorDe(el Elemento, sinApp bool) string {
	if el.Carpeta {
		return ""
	}
	ext := Extension(el.Nombre)
	switch {
	case extensionesTexto[ext]:
		return "texto"
	case ext == "zip" && !sinApp:
		return "zip"
	case sinApp && extensionesFotoSinApp[ext]:
		return "imagen"
	// El SVG ya no tiene vista previa nativa (FYS-07, decidido por el dueño): un SVG de
	// 90 bytes desbordaba la pila de oksvg y cerraba Drive. Se descarga, como lo que no
	// tiene visor.
	case ext == "webp" || ext == "avif":
		return "imagen"
	}
	return ""
}

// pedirVista abre la vista previa de un fichero de «Mi unidad», con los demás ficheros
// que se ven en la carpeta para pasar de uno a otro: los del filtro puesto y en el orden
// de la lista. Desde Recientes o Destacados el fichero no está en la carpeta y va solo.
func (p *Pantalla) pedirVista(el Elemento) *vistaPrevia {
	if p.svc == nil {
		return nil
	}
	lista, i := vecinosVista(p.explor.Visibles(), el)
	return p.enseñarVista(&vistaPrevia{
		p: p, lista: lista, i: i, propio: true, abrir: p.leerPropio,
		bajar: func(x Elemento) { go p.descargar(x) },
	})
}

// leerPropio es cómo se lee un fichero de «Mi unidad».
func (p *Pantalla) leerPropio(x Elemento) func(context.Context) (io.ReadCloser, error) {
	return func(ctx context.Context) (io.ReadCloser, error) { return p.svc.Download(ctx, x.ID) }
}

// vecinosVista son los ficheros de `els` (sin las carpetas) y dónde está `el` entre
// ellos. Si no está, `el` solo: no hay de dónde pasar.
func vecinosVista(els []Elemento, el Elemento) ([]Elemento, int) {
	lista := make([]Elemento, 0, len(els))
	i := -1
	for _, x := range els {
		if x.Carpeta {
			continue
		}
		if x.ID == el.ID {
			i = len(lista)
		}
		lista = append(lista, x)
	}
	if i < 0 || el.ID == "" {
		return []Elemento{el}, 0
	}
	return lista, i
}

// abrirVista abre la vista previa de UN fichero y trae el contenido con `abrir`; `bajar`
// es el botón «Descargar» del pie. Es la de una unidad de equipo, que descarga por otra
// ruta, y la de lo compartido contigo, con `sinApp`.
func (p *Pantalla) abrirVista(el Elemento, sinApp bool, abrir func(context.Context) (io.ReadCloser, error), bajar func()) {
	p.abrirVistaEn([]Elemento{el}, 0, sinApp,
		func(Elemento) func(context.Context) (io.ReadCloser, error) { return abrir },
		func(Elemento) { bajar() })
}

// # Pasar de un fichero a otro
//
// vistaPrevia es la vista previa abierta. Con más de un fichero en `lista` lleva
// «Anterior / Siguiente» en el pie, ← y → en el teclado y el «3 de 12» encima, como el
// `PrivatePreview` de la web: mirar diez ficheros eran diez «abrir y cerrar».
//
// En memoria solo está lo del fichero que se ve: al pasar se cancela la lectura del
// anterior y lo que llegue tarde se tira. Lo que no tiene visor NO se lee: su ficha sale
// de lo que ya dice la lista. En la bóveda leer es descifrar, y descifrar ficheros
// enteros cerraba Drive en iOS; pasar por un vídeo de 2 GB no puede costar eso.
type vistaPrevia struct {
	p      *Pantalla
	d      *ui.Dialogo
	lista  []Elemento
	i      int
	sinApp bool
	// propio: es de «Mi unidad», así que un texto se puede editar y un ZIP, extraer.
	propio bool
	abrir  func(Elemento) func(context.Context) (io.ReadCloser, error)
	bajar  func(Elemento)

	// cuerpo es lo que cambia al pasar: la rueda, el visor o la ficha.
	cuerpo   *fyne.Container
	contador *canvas.Text
	teclas   *teclasVista
	// foto es el visor de la imagen que se ve; nil si es otra cosa. pase es si van pasando
	// solas y reloj, cuándo toca la siguiente.
	foto                *visorFoto
	pase                bool
	reloj               *time.Timer
	anterior, siguiente *ui.Boton
	cancelar            context.CancelFunc
	// turno cuenta los pasos: la lectura que vuelve con un turno viejo es de un fichero
	// que ya no se ve.
	turno  int
	alto   float32
	v      tema.Variante
	cerrar func()
}

// abrirVistaEn abre la vista previa en el fichero `i` de `lista`. `abrir` da cómo leer
// cada fichero y `bajar` lo que hace «Descargar» con él.
func (p *Pantalla) abrirVistaEn(lista []Elemento, i int, sinApp bool, abrir func(Elemento) func(context.Context) (io.ReadCloser, error), bajar func(Elemento)) *vistaPrevia {
	return p.enseñarVista(&vistaPrevia{p: p, lista: lista, i: i, sinApp: sinApp, abrir: abrir, bajar: bajar})
}

// enseñarVista monta el diálogo y enseña el fichero.
func (p *Pantalla) enseñarVista(vp *vistaPrevia) *vistaPrevia {
	if p.win == nil || vp.i < 0 || vp.i >= len(vp.lista) {
		return nil
	}
	if vp.directaAlSistema() {
		vp.enElSistema()
		return nil
	}
	vp.v = p.variante()
	vp.alto = p.win.Canvas().Size().Height * 0.65
	vp.cuerpo = container.New(ui.Columna{})
	var d *ui.Dialogo
	cerrarVista := func() {
		vp.parar()
		d.Cerrar()
	}
	vp.cerrar = cerrarVista
	var cuerpo fyne.CanvasObject = vp.cuerpo
	if vp.pasa() {
		// Los dos de pasar a la izquierda y fantasma, como en la web; los de siempre, a la
		// derecha. En el teléfono, de dos en dos.
		vp.anterior = ui.NuevoBoton(p.tr.T("preview.prev", nil), func() { vp.pasar(-1) }).Con(ui.Fantasma, ui.TallaMD)
		vp.siguiente = ui.NuevoBoton(p.tr.T("preview.next", nil), func() { vp.pasar(1) }).Con(ui.Fantasma, ui.TallaMD)
		vp.contador = ui.Texto("", tema.TextoSM, ui.Normal, tema.Color("text-muted", vp.v))
		cuerpo = container.New(ui.Columna{Hueco: tema.Espacio(3)}, lineaTexto(vp.contador, tema.TextoSM), vp.cuerpo)
	}
	vp.teclas = nuevasTeclasVista(cuerpo, vp.pasar, func() { d.Descartar() })
	vp.teclas.alEscribir = vp.tecla
	d = ui.NuevoDialogo(vp.actual().Nombre, vp.teclas).Con(ui.DialogoLG, vp.pie())
	d.RotuloCerrar = p.tr.T("ui.close", nil)
	d.AlCerrar = cerrarVista
	// Sin esto el foco va al aspa, que no sabe de flechas ni de zoom.
	d.Foco = vp.teclas
	vp.d = d
	d.Mostrar(p.win.Canvas())
	vp.mostrar()
	return vp
}

// pie son los botones del fichero que se ve: los de pasar a la izquierda y fantasma, como
// en la web, y los de siempre a la derecha. En el teléfono, de dos en dos.
func (vp *vistaPrevia) pie() fyne.CanvasObject {
	p, el := vp.p, vp.actual()
	rotulo := p.tr.T("action.download", nil)
	if p.enEquipo() { // en el equipo, el fichero ya está aquí: se abre con su app
		rotulo = p.textoEquipo("abrirCon")
	}
	var botones []fyne.CanvasObject
	izquierda := 0
	if vp.pasa() {
		botones, izquierda = append(botones, vp.anterior, vp.siguiente), 2
	}
	if vp.propio && p.EsEditable(el) && vp.tipo(el) == "texto" && !p.explor.SinRed() {
		editar := conGlifo(ui.NuevoBoton(p.tr.T("text.edit", nil), func() {
			vp.cerrar()
			p.pedirTexto(el, "")
		}).Con(ui.Secundario, ui.TallaMD), glifoLapiz, vp.v)
		if izquierda > 0 && p.explor.Ventana < ui.CorteSM {
			// De dos en dos, el que sobra es el primero: que sea este y no «Anterior».
			botones = append([]fyne.CanvasObject{editar}, botones...)
		} else {
			botones = append(botones, editar)
		}
	}
	// Secundario: el acento es para la acción principal, y cerrar no lo es.
	botones = append(botones,
		conGlifo(ui.NuevoBoton(rotulo, func() { vp.bajar(vp.actual()) }).Con(ui.Secundario, ui.TallaMD), glifoDescargar, vp.v),
		ui.NuevoBoton(p.tr.T("preview.close", nil), vp.cerrar).Con(ui.Secundario, ui.TallaMD))
	return container.New(ui.PieAcciones{Izquierda: izquierda}, botones...)
}

// tipo es el visor del fichero en esta vista: un ZIP propio se ve por dentro también en el
// equipo, donde las demás reglas son las de lo que no tiene app.
func (vp *vistaPrevia) tipo(el Elemento) string {
	if t := TipoVista(el, vp.sinApp); t != "" || !vp.propio {
		return t
	}
	return TipoVista(el, false)
}

// tecla es el zoom con el teclado: «+», «-» y «0» para ajustar.
func (vp *vistaPrevia) tecla(r rune) {
	switch {
	case vp.foto == nil:
	case r == '+' || r == '=':
		vp.foto.acercar(1)
	case r == '-':
		vp.foto.acercar(-1)
	case r == '0':
		vp.foto.restablecer()
	}
}

// pasa dice si hay más de un fichero entre los que pasar.
func (vp *vistaPrevia) pasa() bool { return len(vp.lista) > 1 }

// actual es el fichero que se ve.
func (vp *vistaPrevia) actual() Elemento { return vp.lista[vp.i] }

// pasar va al fichero de al lado; en los extremos no hace nada (no da la vuelta: la web
// tampoco, y llegar al primero desde el último despista).
func (vp *vistaPrevia) pasar(paso int) {
	j := vp.i + paso
	if !vp.d.Abierto() || j < 0 || j >= len(vp.lista) {
		return
	}
	vp.i = j
	vp.mostrar()
}

// parar cancela la lectura en curso, si la hay.
func (vp *vistaPrevia) parar() {
	vp.pararReloj()
	if vp.cancelar != nil {
		vp.cancelar()
		vp.cancelar = nil
	}
}

// mostrar enseña el fichero `i`: el título, el «3 de 12», los extremos sin su botón y lo
// de dentro, que se lee aparte si tiene visor.
func (vp *vistaPrevia) mostrar() {
	el := vp.actual()
	vp.parar()
	vp.turno++
	turno := vp.turno
	vp.d.Titulo, vp.foto = el.Nombre, nil
	vp.d.CambiarPie(vp.pie())
	if vp.pasa() {
		vp.contador.Text = vp.p.tr.T("preview.position", i18n.Vars{"current": vp.i + 1, "total": len(vp.lista)})
		vp.contador.Refresh()
		inerteSi(vp.anterior, vp.i == 0)
		inerteSi(vp.siguiente, vp.i == len(vp.lista)-1)
	}
	tipo := vp.tipo(el)
	if tipo == "" {
		vp.poner(vp.ficha(el))
		vp.programarPase()
		return
	}
	vp.poner(container.New(ui.AltoFijo(AltoCargaVersiones), container.NewCenter(ui.NuevaRueda(20, "text", vp.v))))
	ctx, cancelar := vp.p.ctx()
	vp.cancelar = cancelar
	abrir := vp.abrir(el)
	vp.p.enSegundoPlano(func() {
		defer cancelar()
		var datos []byte
		r, err := abrir(ctx)
		if err == nil {
			// Uno más: el tamaño que dice la lista no manda sobre lo que llega.
			tope := topeVista(tipo)
			datos, err = io.ReadAll(io.LimitReader(r, tope+1))
			if err == nil && int64(len(datos)) > tope {
				err = errVistaGrande
			}
			_ = r.Close()
		}
		var entradas []EntradaZip
		if err == nil && tipo == "zip" {
			entradas, err = AbrirZip(datos)
		}
		enHilo(func() { //nolint:contextcheck // extraer un ZIP sigue aunque se cierre la vista: es otra subida
			if turno != vp.turno || !vp.d.Abierto() {
				return // ya se ve otro, o se cerró: esto se tira
			}
			vp.poner(vp.contenido(el, tipo, datos, entradas, err))
			vp.programarPase()
		})
	})
}

// poner cambia lo de dentro y vuelve a medir el diálogo, con el título nuevo.
func (vp *vistaPrevia) poner(o fyne.CanvasObject) {
	vp.cuerpo.Objects = []fyne.CanvasObject{o}
	vp.cuerpo.Refresh()
	if vp.d.Abierto() {
		vp.d.Refresh()
		vp.d.Recolocar()
	}
}

func inerteSi(b *ui.Boton, si bool) {
	if si {
		b.Disable()
	} else {
		b.Enable()
	}
}

// TeselaFicha es el lado de la tesela de tipo en la ficha: la del explorador (36) a lo
// grande, como el icono de la web en la rejilla (48) y un poco más.
const TeselaFicha float32 = 64

// ficha es lo que se ve de un fichero SIN visor: su tesela de tipo en grande, el
// nombre, el tamaño y la fecha, que no tiene vista previa y, si la suite (o el
// reproductor del sistema) sabe abrirlo, «Abrir en la aplicación». «Descargar» sigue en
// el pie. Antes no había ficha porque no se podía llegar aquí con uno de estos: la
// vista previa solo se abría con un texto o un WebP. No lee nada del fichero.
func (vp *vistaPrevia) ficha(el Elemento) fyne.CanvasObject {
	v, tr := vp.v, vp.p.tr
	tesela := ui.NuevaTeselaTipo(Extension(el.Nombre), false, TeselaFicha)
	meta := Tamano(tr.Locale(), el.Tamano)
	if f := Fecha(tr.Locale(), el.Modificado); f != "" {
		meta += " · " + f
	}
	centrado := func(t *ui.Parrafo) *ui.Parrafo {
		t.Alineacion = fyne.TextAlignCenter
		t.PartirPalabras = true
		return t
	}
	porque := "preview.unsupported"
	if visorDe(el, vp.sinApp) != "" { // tiene visor y no cabe en él
		porque = "preview.tooLarge"
	}
	hijos := []fyne.CanvasObject{
		container.New(&enTesela{t: tesela}, tesela.Objetos()...),
		centrado(ui.NuevoParrafo(el.Nombre, tema.TextoBase, ui.Medio, "text", v)),
		centrado(ui.NuevoParrafo(meta, tema.TextoSM, ui.Normal, "text-muted", v)),
		centrado(ui.NuevoParrafo(tr.T(porque, nil), tema.TextoSM, ui.Normal, "text-muted", v)),
	}
	if abrir := vp.abrirFuera(el); abrir != nil {
		b := ui.NuevoBoton(tr.T("action.openInApp", nil), abrir).Con(ui.Secundario, ui.TallaSM)
		hijos = append(hijos, container.New(ui.Margen{Arr: tema.Espacio(2)}, container.NewCenter(b)))
	}
	if hayVistaRapida() {
		b := ui.NuevoBoton(tr.T("shell.os.preview", nil), vp.enElSistema).Con(ui.Secundario, ui.TallaSM)
		hijos = append(hijos, container.New(ui.Margen{Arr: tema.Espacio(2)}, container.NewCenter(b)))
	}
	// `py-6`, y el hueco de dos entre las líneas.
	return container.New(ui.Margen{Arr: tema.Espacio(6), Abj: tema.Espacio(6)},
		container.New(ui.Columna{Hueco: tema.Espacio(2)}, hijos...))
}

// abrirFuera es lo que hace «Abrir en la aplicación» de la ficha: la app de la suite
// que abre ese formato o, con un vídeo o un audio, el reproductor del sistema. Nil si no
// hay quien: lo compartido contigo no lo abre ninguna app, y en una unidad de equipo el
// pie ya dice «Abrir con».
func (vp *vistaPrevia) abrirFuera(el Elemento) func() {
	p := vp.p
	if vp.sinApp || p.enEquipo() || el.ID == "" {
		return nil
	}
	cerrarY := func(f func()) func() {
		return func() {
			vp.parar()
			vp.d.Cerrar()
			f()
		}
	}
	if _, ok := api.AppQueAbre(el.Nombre); ok {
		return cerrarY(func() { p.abrirEnSuApp(el) })
	}
	if EsMultimedia(el) {
		return cerrarY(func() { go p.reproducir(el) })
	}
	return nil
}

// enTesela centra la tesela de la ficha y mide lo que ella.
type enTesela struct{ t *ui.TeselaTipo }

func (e *enTesela) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(TeselaFicha, TeselaFicha)
}

func (e *enTesela) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	e.t.Colocar((t.Width-TeselaFicha)/2, (t.Height-TeselaFicha)/2)
}

// teclasVista es el cuerpo de la vista previa con el teclado de pasar: ← y → van al
// fichero de al lado y Escape cierra, como el `keydown` de la web. Es enfocable y el
// diálogo se lo da al abrir; un clic en el cuerpo se lo devuelve, porque un clic fuera de
// un control deja el lienzo sin foco y las flechas no llegarían a nadie.
type teclasVista struct {
	widget.BaseWidget
	hijo     fyne.CanvasObject
	alPasar  func(int)
	alCerrar func()
	// alEscribir recibe lo tecleado; nil, no se atiende.
	alEscribir func(rune)
}

var (
	_ fyne.Focusable = (*teclasVista)(nil)
	_ fyne.Tappable  = (*teclasVista)(nil)
)

func nuevasTeclasVista(hijo fyne.CanvasObject, alPasar func(int), alCerrar func()) *teclasVista {
	t := &teclasVista{hijo: hijo, alPasar: alPasar, alCerrar: alCerrar}
	t.ExtendBaseWidget(t)
	return t
}

// CreateRenderer pinta el cuerpo tal cual: esto solo pone el teclado.
func (t *teclasVista) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(t.hijo) }

// AltoPara deja que el diálogo mida el cuerpo al ancho, como sin la envoltura.
func (t *teclasVista) AltoPara(ancho float32) float32 { return ui.AltoA(t.hijo, ancho) }

// FocusGained no pinta nada: el foco es de la vista entera, no de un control.
func (t *teclasVista) FocusGained() {}

// FocusLost tampoco.
func (t *teclasVista) FocusLost() {}

// TypedRune no escribe: es el zoom de una imagen.
func (t *teclasVista) TypedRune(r rune) {
	if t.alEscribir != nil {
		t.alEscribir(r)
	}
}

// TypedKey pasa con las flechas y cierra con Escape (o el «atrás» del teléfono).
func (t *teclasVista) TypedKey(e *fyne.KeyEvent) {
	switch {
	case e == nil:
	case e.Name == fyne.KeyLeft:
		t.alPasar(-1)
	case e.Name == fyne.KeyRight:
		t.alPasar(1)
	case ui.EsCierre(e):
		t.alCerrar()
	}
}

// Tapped recupera el foco con un clic en el cuerpo.
func (t *teclasVista) Tapped(*fyne.PointEvent) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(t); c != nil {
		c.Focus(t)
	}
}

// errVistaGrande: llegó más de lo que decía la lista.
var errVistaGrande = errors.New("drive: el fichero no cabe en la vista previa")

// contenido es lo que va dentro: la imagen, el texto, el ZIP, o «no se pudo».
func (vp *vistaPrevia) contenido(el Elemento, tipo string, datos []byte, entradas []EntradaZip, err error) fyne.CanvasObject {
	fallo := func() fyne.CanvasObject {
		clave := "preview.failed"
		if tipo == "zip" {
			clave = "zip.failed"
		}
		t := lineaTexto(ui.Texto(vp.p.tr.T(clave, nil), tema.TextoBase, ui.Normal, tema.Color("text-muted", vp.v)), tema.TextoBase)
		return container.New(ui.AltoFijo(AltoCargaVersiones), container.NewCenter(t))
	}
	switch {
	case err != nil:
		return fallo()
	case tipo == "zip":
		return vp.vistaZip(el, entradas)
	case tipo == "imagen":
		c, _, ok := ImagenVista(el.Nombre, datos)
		if !ok {
			return fallo()
		}
		vp.foto = vp.nuevoVisorFoto(c)
		if b := vp.botonPase(); b != nil {
			return vp.foto.objeto(vp, b)
		}
		return vp.foto.objeto(vp)
	}
	if !utf8.Valid(datos) {
		datos = bytes.ToValidUTF8(datos, []byte("�"))
	}
	return vp.vistaTexto(el, string(datos))
}

// ImagenVista prepara la imagen de la vista previa y su proporción (alto/ancho), con el
// tope de píxeles común: un WebP o un AVIF de pocos KB podía declarar cientos de
// megapíxeles (FYS-07). Un SVG no tiene vista previa.
func ImagenVista(nombre string, datos []byte) (*canvas.Image, float32, bool) {
	if Extension(nombre) == "svg" {
		return nil, 0, false
	}
	img, err := externo.Decodificar(datos)
	if err != nil {
		return nil, 0, false
	}
	b := img.Bounds()
	return canvas.NewImageFromImage(img), float32(b.Dy()) / float32(max(b.Dx(), 1)), true
}

// nuevoTextoVista es el `<pre>`: `border rounded-md bg-surface-sunken p-4 font-mono
// text-sm whitespace-pre-wrap break-words`, con su propio desplazamiento hasta el 65 %
// del alto.
func nuevoTextoVista(texto string, tope float32, v tema.Variante) fyne.CanvasObject {
	return cajaDeTexto(&textoVista{lineas: strings.Split(strings.ReplaceAll(texto, "\r\n", "\n"), "\n"), tinta: tema.Color("text", v), v: v}, tope, v)
}

// cajaDeTexto mete el texto en su caja, que se desplaza a partir de `tope`.
func cajaDeTexto(t *textoVista, tope float32, v tema.Variante) fyne.CanvasObject {
	caja := ui.NuevaCaja(tema.Color("surface-sunken", v), tema.Color("border", v), tema.RadioMD)
	t.cont = container.New(t)
	desplazable := container.NewVScroll(t.cont)
	return container.New(&conTope{tope: tope, alto: t.alto}, append(caja.Objetos(), desplazable)...)
}

// textoVista pinta las líneas partidas al ancho, con la letra monoespaciada.
type textoVista struct {
	lineas []string
	// tonos es el color de cada línea («danger», «success»; vacío, el de siempre), al
	// comparar dos versiones; nil, no hay.
	tonos  []string
	v      tema.Variante
	tinta  color.NRGBA
	ancho  float32
	textos []*canvas.Text
	fondos []*canvas.Rectangle // el de cada texto; nil sin tono
	cont   *fyne.Container
}

func (t *textoVista) estilo() fyne.TextStyle { return fyne.TextStyle{Monospace: true} }

// partir reparte una línea en trozos que caben (`break-words`). La letra es de ancho
// fijo, así que basta con cuántas caben: una medida, no una por letra.
func (t *textoVista) partir(ancho float32) []string {
	trozos, _ := t.repartir(ancho)
	return trozos
}

// repartir da los trozos y de qué línea es cada uno.
func (t *textoVista) repartir(ancho float32) (out []string, de []int) {
	avance := fyne.MeasureText("M", tema.TextoSM.Tam, t.estilo()).Width
	caben := max(int(ancho/max(avance, 1)), 1)
	for i, l := range t.lineas {
		r := []rune(l)
		if len(r) == 0 {
			out, de = append(out, ""), append(de, i)
			continue
		}
		for len(r) > 0 {
			n := min(caben, len(r))
			out, de = append(out, string(r[:n])), append(de, i)
			r = r[n:]
		}
	}
	return out, de
}

func (t *textoVista) alto(ancho float32) float32 {
	return float32(len(t.partir(max(ancho, 1)))) * tema.TextoSM.Linea
}

func (t *textoVista) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if t.ancho <= 0 {
		return fyne.NewSize(0, float32(len(t.lineas))*tema.TextoSM.Linea)
	}
	return fyne.NewSize(0, float32(len(t.textos))*tema.TextoSM.Linea)
}

// Layout rehace las líneas solo cuando cambia el ancho: partir mide letra a letra.
//
// ponytail: un `canvas.Text` por línea. Hasta el tope de 1 MB son decenas de miles; si
// se nota, se pinta solo lo que se ve con una lista virtual.
func (t *textoVista) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	if s.Width != t.ancho {
		t.ancho = s.Width
		t.textos, t.fondos = nil, nil
		objetos := make([]fyne.CanvasObject, 0, len(t.lineas))
		trozos, de := t.repartir(s.Width)
		for i, l := range trozos {
			c := canvas.NewText(l, t.tinta)
			c.TextSize, c.TextStyle = tema.TextoSM.Tam, t.estilo()
			var fondo *canvas.Rectangle
			if linea := de[i]; linea < len(t.tonos) && t.tonos[linea] != "" {
				c.Color = tema.Color(t.tonos[linea]+"-text", t.v)
				fondo = canvas.NewRectangle(tema.Color(t.tonos[linea]+"-bg", t.v))
				objetos = append(objetos, fondo)
			}
			t.fondos = append(t.fondos, fondo)
			t.textos = append(t.textos, c)
			objetos = append(objetos, c)
		}
		t.cont.Objects = objetos
	}
	for i, c := range t.textos {
		y := float32(i) * tema.TextoSM.Linea
		ui.ColocarTexto(c, tema.TextoSM, 0, y)
		if f := t.fondos[i]; f != nil {
			f.Move(fyne.NewPos(0, y))
			f.Resize(fyne.NewSize(s.Width, tema.TextoSM.Linea))
		}
	}
}

// conTope pone la caja a tamaño completo y el desplazable dentro con el `p-4`, y mide
// lo que mide el texto hasta el tope de alto (`max-h-[65dvh]`).
type conTope struct {
	tope  float32
	alto  func(float32) float32
	ancho float32
}

func (c *conTope) MinSize([]fyne.CanvasObject) fyne.Size {
	p := tema.Espacio(4)
	ancho := c.ancho
	if ancho <= 0 {
		ancho = 40 * tema.Rem
	}
	return fyne.NewSize(0, min(c.tope, c.alto(ancho-2*p)+2*p))
}

func (c *conTope) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	c.ancho = t.Width
	p := tema.Espacio(4)
	for i, o := range objs {
		if i == len(objs)-1 {
			o.Move(fyne.NewPos(p, p))
			o.Resize(fyne.NewSize(max(t.Width-2*p, 0), max(t.Height-2*p, 0)))
			continue
		}
		o.Move(fyne.NewPos(0, 0))
		o.Resize(t)
	}
}
