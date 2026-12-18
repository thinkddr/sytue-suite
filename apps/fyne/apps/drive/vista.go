// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"bytes"
	"context"
	"image/color"
	"io"
	"strings"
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
// SVG no tiene vista previa nativa desde FYS-07: se descarga.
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

// TipoVista es qué visor le toca a un fichero sin app: "texto", "imagen" o "".
// `sinApp` es para lo que ninguna app de la suite puede abrir (lo compartido contigo):
// entonces también las fotos que de otro modo irían a SyPhotos.
func TipoVista(el Elemento, sinApp bool) string {
	if el.Carpeta {
		return ""
	}
	ext := Extension(el.Nombre)
	switch {
	case extensionesTexto[ext] && el.Tamano <= TopeVistaTexto:
		return "texto"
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
	return p.abrirVistaEn(lista, i, false,
		func(x Elemento) func(context.Context) (io.ReadCloser, error) {
			return func(ctx context.Context) (io.ReadCloser, error) { return p.svc.Download(ctx, x.ID) }
		},
		func(x Elemento) { go p.descargar(x) })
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
	abrir  func(Elemento) func(context.Context) (io.ReadCloser, error)
	bajar  func(Elemento)

	// cuerpo es lo que cambia al pasar: la rueda, el visor o la ficha.
	cuerpo              *fyne.Container
	contador            *canvas.Text
	teclas              *teclasVista
	anterior, siguiente *ui.Boton
	cancelar            context.CancelFunc
	// turno cuenta los pasos: la lectura que vuelve con un turno viejo es de un fichero
	// que ya no se ve.
	turno int
	alto  float32
	v     tema.Variante
}

// abrirVistaEn abre la vista previa en el fichero `i` de `lista`. `abrir` da cómo leer
// cada fichero y `bajar` lo que hace «Descargar» con él.
func (p *Pantalla) abrirVistaEn(lista []Elemento, i int, sinApp bool, abrir func(Elemento) func(context.Context) (io.ReadCloser, error), bajar func(Elemento)) *vistaPrevia {
	if p.win == nil || len(lista) == 0 || i < 0 || i >= len(lista) {
		return nil
	}
	vp := &vistaPrevia{p: p, lista: lista, i: i, sinApp: sinApp, abrir: abrir, bajar: bajar, v: p.variante()}
	vp.alto = p.win.Canvas().Size().Height * 0.65
	vp.cuerpo = container.New(ui.Columna{})
	var d *ui.Dialogo
	cerrarVista := func() {
		vp.parar()
		d.Cerrar()
	}
	rotulo := p.tr.T("action.download", nil)
	if p.enEquipo() { // en el equipo, el fichero ya está aquí: se abre con su app
		rotulo = p.textoEquipo("abrirCon")
	}
	descargar := conGlifo(ui.NuevoBoton(rotulo, func() { vp.bajar(vp.actual()) }).Con(ui.Secundario, ui.TallaMD), glifoDescargar, vp.v)
	// Secundario: el acento es para la acción principal, y cerrar no lo es.
	cerrar := ui.NuevoBoton(p.tr.T("preview.close", nil), cerrarVista).Con(ui.Secundario, ui.TallaMD)
	var cuerpo fyne.CanvasObject = vp.cuerpo
	var pie *fyne.Container
	if vp.pasa() {
		// Los dos de pasar a la izquierda y fantasma, como en la web; los de siempre, a la
		// derecha. En el teléfono, de dos en dos.
		vp.anterior = ui.NuevoBoton(p.tr.T("preview.prev", nil), func() { vp.pasar(-1) }).Con(ui.Fantasma, ui.TallaMD)
		vp.siguiente = ui.NuevoBoton(p.tr.T("preview.next", nil), func() { vp.pasar(1) }).Con(ui.Fantasma, ui.TallaMD)
		pie = container.New(ui.PieAcciones{Izquierda: 2}, vp.anterior, vp.siguiente, descargar, cerrar)
		vp.contador = ui.Texto("", tema.TextoSM, ui.Normal, tema.Color("text-muted", vp.v))
		cuerpo = container.New(ui.Columna{Hueco: tema.Espacio(3)}, lineaTexto(vp.contador, tema.TextoSM), vp.cuerpo)
		vp.teclas = nuevasTeclasVista(cuerpo, vp.pasar, func() { d.Descartar() })
		cuerpo = vp.teclas
	} else {
		pie = container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, descargar, cerrar)
	}
	d = ui.NuevoDialogo(lista[i].Nombre, cuerpo).Con(ui.DialogoLG, pie)
	d.RotuloCerrar = p.tr.T("ui.close", nil)
	d.AlCerrar = cerrarVista
	if vp.teclas != nil {
		// Sin esto el foco va al aspa, que no sabe de flechas.
		d.Foco = vp.teclas
	}
	vp.d = d
	d.Mostrar(p.win.Canvas())
	vp.mostrar()
	return vp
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
	vp.d.Titulo = el.Nombre
	if vp.pasa() {
		vp.contador.Text = vp.p.tr.T("preview.position", i18n.Vars{"current": vp.i + 1, "total": len(vp.lista)})
		vp.contador.Refresh()
		inerteSi(vp.anterior, vp.i == 0)
		inerteSi(vp.siguiente, vp.i == len(vp.lista)-1)
	}
	tipo := TipoVista(el, vp.sinApp)
	if tipo == "" {
		vp.poner(vp.ficha(el))
		return
	}
	vp.poner(container.New(&altoFijo{alto: AltoCargaVersiones}, container.NewCenter(ui.NuevaRueda(20, "text", vp.v))))
	ctx, cancelar := vp.p.ctx()
	vp.cancelar = cancelar
	abrir := vp.abrir(el)
	vp.p.enSegundoPlano(func() {
		defer cancelar()
		var datos []byte
		r, err := abrir(ctx)
		if err == nil {
			tope := int64(TopeVistaTexto + 1)
			if tipo == "imagen" {
				tope = TopeVistaImagen
			}
			datos, err = io.ReadAll(io.LimitReader(r, tope))
			_ = r.Close()
		}
		enHilo(func() {
			if turno != vp.turno || !vp.d.Abierto() {
				return // ya se ve otro, o se cerró: esto se tira
			}
			vp.poner(vp.p.contenidoVista(el, tipo, datos, err, vp.alto, vp.v))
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
	hijos := []fyne.CanvasObject{
		container.New(&enTesela{t: tesela}, tesela.Objetos()...),
		centrado(ui.NuevoParrafo(el.Nombre, tema.TextoBase, ui.Medio, "text", v)),
		centrado(ui.NuevoParrafo(meta, tema.TextoSM, ui.Normal, "text-muted", v)),
		centrado(ui.NuevoParrafo(tr.T("preview.unsupported", nil), tema.TextoSM, ui.Normal, "text-muted", v)),
	}
	if abrir := vp.abrirFuera(el); abrir != nil {
		b := ui.NuevoBoton(tr.T("action.openInApp", nil), abrir).Con(ui.Secundario, ui.TallaSM)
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

// TypedRune no escribe.
func (t *teclasVista) TypedRune(rune) {}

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

// contenidoVista es lo que va dentro: la imagen, el texto, o «no se pudo».
func (p *Pantalla) contenidoVista(el Elemento, tipo string, datos []byte, err error, alto float32, v tema.Variante) fyne.CanvasObject {
	fallo := func() fyne.CanvasObject {
		t := lineaTexto(ui.Texto(p.tr.T("preview.failed", nil), tema.TextoBase, ui.Normal, tema.Color("text-muted", v)), tema.TextoBase)
		return container.New(&altoFijo{alto: AltoCargaVersiones}, container.NewCenter(t))
	}
	if err != nil {
		return fallo()
	}
	if tipo == "imagen" {
		c, proporcion, ok := ImagenVista(el.Nombre, datos)
		if !ok {
			return fallo()
		}
		// `mx-auto max-h-[65dvh] max-w-full object-contain`.
		c.FillMode = canvas.ImageFillContain
		return container.New(&imagenVista{proporcion: proporcion, tope: alto}, c)
	}
	if !utf8.Valid(datos) {
		datos = bytes.ToValidUTF8(datos, []byte("�"))
	}
	return nuevoTextoVista(string(datos), alto, v)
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

// imagenVista coloca la imagen a todo el ancho y con su proporción, hasta el tope de alto.
type imagenVista struct{ proporcion, tope float32 }

func (i *imagenVista) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, min(i.tope, 40*tema.Rem*i.proporcion))
}

func (i *imagenVista) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
}

// nuevoTextoVista es el `<pre>`: `border rounded-md bg-surface-sunken p-4 font-mono
// text-sm whitespace-pre-wrap break-words`, con su propio desplazamiento hasta el 65 %
// del alto.
func nuevoTextoVista(texto string, tope float32, v tema.Variante) fyne.CanvasObject {
	t := &textoVista{lineas: strings.Split(strings.ReplaceAll(texto, "\r\n", "\n"), "\n"), tinta: tema.Color("text", v)}
	caja := ui.NuevaCaja(tema.Color("surface-sunken", v), tema.Color("border", v), tema.RadioMD)
	t.cont = container.New(t)
	desplazable := container.NewVScroll(t.cont)
	return container.New(&conTope{tope: tope, alto: t.alto}, append(caja.Objetos(), desplazable)...)
}

// textoVista pinta las líneas partidas al ancho, con la letra monoespaciada.
type textoVista struct {
	lineas []string
	tinta  color.NRGBA
	ancho  float32
	textos []*canvas.Text
	cont   *fyne.Container
}

func (t *textoVista) estilo() fyne.TextStyle { return fyne.TextStyle{Monospace: true} }

// partir reparte una línea en trozos que caben (`break-words`). La letra es de ancho
// fijo, así que basta con cuántas caben: una medida, no una por letra.
func (t *textoVista) partir(ancho float32) []string {
	avance := fyne.MeasureText("M", tema.TextoSM.Tam, t.estilo()).Width
	caben := max(int(ancho/max(avance, 1)), 1)
	var out []string
	for _, l := range t.lineas {
		r := []rune(l)
		if len(r) == 0 {
			out = append(out, "")
			continue
		}
		for len(r) > 0 {
			n := min(caben, len(r))
			out = append(out, string(r[:n]))
			r = r[n:]
		}
	}
	return out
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
		t.textos = nil
		objetos := make([]fyne.CanvasObject, 0, len(t.lineas))
		for _, l := range t.partir(s.Width) {
			c := canvas.NewText(l, t.tinta)
			c.TextSize, c.TextStyle = tema.TextoSM.Tam, t.estilo()
			t.textos = append(t.textos, c)
			objetos = append(objetos, c)
		}
		t.cont.Objects = objetos
	}
	for i, c := range t.textos {
		ui.ColocarTexto(c, tema.TextoSM, 0, float32(i)*tema.TextoSM.Linea)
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
