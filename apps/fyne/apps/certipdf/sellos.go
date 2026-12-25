// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"image"
	"image/color"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/miniatura"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// Qué sello se pone: uno de los de siempre, uno propio o el que se escriba, con la fecha, la
// hora y el nombre si se quiere. Lo que va entre corchetes se pregunta cada vez que se pone. O
// una imagen: el cuño de la oficina, una rúbrica. El texto va dentro del PDF, así que sale en el
// idioma de quien sella; los propios se quedan en este dispositivo. Es `DialogoDeSello.tsx`.

// sellosListos son los de cualquier oficina, con palabras del catálogo.
var sellosListos = []string{"pdf.stamp.default", "pdf.stamp.draft", "pdf.stamp.confidential", "pdf.stamp.paid"}

type dialogoSello struct {
	dialogoDePaginas
	listo    func(selloPropio)
	texto    *ui.AreaTexto
	nombre   *ui.Entrada            // el de la imagen
	foto     image.Image            // la de `con`, para enseñarla
	fallo    bool                   // la última elegida no se dejó leer
	minis    map[string]image.Image // de cada propio que es una imagen, su miniatura
	datos    map[string]*ui.Entrada // de cada cosa que se pregunta, su campo
	con      selloPropio            // su texto está en el área; el de una imagen, en `nombre`
	recordar bool
	ahora    time.Time
}

// pedirSello pregunta cuál y lo da ya compuesto; cerrar no llama a nada.
func (p *Pantalla) pedirSello(listo func(selloPropio)) {
	p.montarDialogo(p.t("pdf.tool.stamp"), ui.DialogoSM, func(a *dialogoAbierto) pintaDialogo {
		d := &dialogoSello{dialogoDePaginas: dialogoDePaginas{a: a}, listo: listo, ahora: time.Now()}
		d.preparar()
		return d.vista
	})
}

func (d *dialogoSello) preparar() {
	d.datos, d.minis = map[string]*ui.Entrada{}, map[string]image.Image{}
	d.texto = ui.NuevaAreaTexto("")
	d.texto.Filas = 2
	d.texto.ConPropia(campoDialogo())
	d.texto.Radio, d.texto.Rotulo = tema.RadioMD, d.a.t("pdf.dialog.capas.text")
	d.texto.PonerTextoAlFinal(d.a.t("pdf.stamp.default"))
	d.texto.AlCambiar(func(s string) {
		if letras := []rune(s); len(letras) > largoDeSello {
			d.texto.PonerTextoAlFinal(string(letras[:largoDeSello])) // que vuelve a pasar por aquí
			return
		}
		d.a.rehacer()
	})
	d.nombre = entradaDialogo("", 0)
	d.nombre.Rotulo = d.a.t("common.name")
	d.nombre.AlCambiar(func(string) { d.a.rehacer() })
}

// sellosPropios son los guardados, si se dejan leer.
func (p *Pantalla) sellosPropios() []selloPropio { return sellosGuardados(p.leerGuardado(claveSellos)) }

func (p *Pantalla) ponerSellosPropios(lista []selloPropio) {
	p.guardarJSON(claveSellos, lista, len(lista) == 0)
}

// dato es el campo de lo que pregunta un hueco.
func (d *dialogoSello) dato(hueco string) *ui.Entrada {
	e := d.datos[hueco]
	if e == nil {
		e = entradaDialogo("", 0)
		e.Rotulo = hueco
		e.AlCambiar(func(string) { d.a.rehacer() })
		d.datos[hueco] = e
	}
	return e
}

func (d *dialogoSello) completo() string {
	datos := map[string]string{}
	for _, h := range huecosDeSello(d.texto.Texto()) {
		datos[h] = d.dato(h).Texto()
	}
	nombre, fecha, hora := "", "", ""
	if d.con.Nombre {
		nombre = d.a.p.Autor
	}
	if d.con.Fecha {
		fecha = i18n.FormatDate(i18n.Locale(d.a.p.Idioma), d.ahora)
	}
	if d.con.Hora {
		hora = i18n.FormatTime(i18n.Locale(d.a.p.Idioma), d.ahora)
	}
	return textoDeSello(d.texto.Texto(), datos, nombre, fecha, hora)
}

// falta: no hay texto, o algo por contestar.
func (d *dialogoSello) falta() bool {
	if d.con.Imagen != "" {
		return strings.TrimSpace(d.nombre.Texto()) == ""
	}
	return strings.TrimSpace(d.texto.Texto()) == "" || slices.ContainsFunc(huecosDeSello(d.texto.Texto()), func(h string) bool {
		return strings.TrimSpace(d.dato(h).Texto()) == ""
	})
}

func (d *dialogoSello) poner() {
	if d.falta() {
		return
	}
	puesto := selloPropio{Imagen: d.con.Imagen}
	if puesto.Imagen != "" {
		d.con.Texto = d.nombre.Texto()
		puesto.Texto = strings.TrimSpace(d.con.Texto)
	} else {
		d.con.Texto = d.texto.Texto()
		puesto.Texto = d.completo()
	}
	if d.recordar {
		d.a.p.ponerSellosPropios(guardarSello(d.a.p.sellosPropios(), d.con))
	}
	d.a.cerrar()
	d.listo(puesto)
}

// elegir trae uno de los listos o de los propios; con algo que contestar, va derecho a ello.
func (d *dialogoSello) elegir(s selloPropio) {
	d.con, d.fallo, d.foto = s, false, nil
	if s.Imagen != "" {
		d.foto = s.vista()
		d.nombre.PonerTexto(s.Texto)
		d.a.rehacer()
		return
	}
	d.texto.PonerTextoAlFinal(s.Texto)
	d.a.rehacer()
	if huecos := huecosDeSello(s.Texto); len(huecos) > 0 {
		if c := fyne.CurrentApp().Driver().CanvasForObject(d.texto); c != nil {
			c.Focus(d.dato(huecos[0]))
		}
	}
}

// elegirImagenDeSello la pide con el selector del sistema; las pruebas lo cambian.
var elegirImagenDeSello = func(titulo string, listo func(nombre string, datos []byte, err error)) {
	leerElegido(func() ([]string, error) { return ficheros.ElegirConTipos(titulo, extensionesDeImagen...) }, listo)
}

// usarImagen pide una, con el nombre de su fichero: es lo que se lee en la lista de comentarios.
func (d *dialogoSello) usarImagen() {
	elegirImagenDeSello(d.a.t("pdf.stamp.useImage"), func(nombre string, datos []byte, _ error) { // sin leerse, no hay nada que encoger
		go func() { // una foto de doce megapíxeles tarda en encogerse
			url, err := render.DataURL(datos, ladoDeSello, caracteresDeSello)
			fyne.Do(func() {
				if err != nil {
					d.fallo = true
					d.a.rehacer()
					return
				}
				nombre = renglonesDeSello(strings.TrimSuffix(nombre, filepath.Ext(nombre)))
				d.elegir(selloPropio{Texto: cmp.Or(nombre, d.a.t("pdf.tool.stamp")), Imagen: url})
			})
		}()
	})
}

// vista es su imagen para enseñarla; nil si no se deja leer.
func (s selloPropio) vista() image.Image {
	img, err := miniatura.Decodificar(s.ficheroDe())
	if err != nil {
		return nil
	}
	return img
}

// preguntar pone un hueco nuevo donde está el cursor, con su nombre elegido para escribir otro.
func (d *dialogoSello) preguntar() {
	nombre := cmp.Or(strings.TrimSpace(d.texto.SelectedText()), d.a.t("pdf.stamp.fieldName"))
	d.texto.Pegar("[" + nombre + "]")
	d.texto.ElegirAntes(1, utf8.RuneCountInString(nombre))
	if c := fyne.CurrentApp().Driver().CanvasForObject(d.texto); c != nil {
		c.Focus(d.texto)
	}
}

func (d *dialogoSello) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	d.texto.Ancho = ancho
	listos := make([]string, len(sellosListos))
	for i, k := range sellosListos {
		listos[i] = a.t(k)
	}
	propios := a.p.sellosPropios()
	var fichas []fyne.CanvasObject
	for _, s := range listos {
		con := d.con
		con.Texto, con.Imagen = s, ""
		fichas = append(fichas, d.ficha(con, ancho, nil))
	}
	for _, s := range propios {
		if s.Imagen == "" && slices.Contains(listos, s.Texto) {
			continue
		}
		fichas = append(fichas, d.ficha(s, ancho, func() {
			a.p.ponerSellosPropios(slices.DeleteFunc(slices.Clone(propios), s.mismo))
			a.rehacer()
		}))
	}
	casilla := func(clave string, v *bool) fyne.CanvasObject {
		return casillaDeDialogo(a.t(clave), *v, ancho, func(x bool) { *v = x; a.rehacer() })
	}
	d.pie(a.t("pdf.stamp.place"), d.falta(), d.poner)
	partes := []fyne.CanvasObject{
		container.New(&filaQueEnvuelve{hueco: tema.Espacio(1.5), huecoY: tema.Espacio(1.5), ancho: ancho}, fichas...),
		container.New(alPrincipio{}, ui.NuevoBoton(a.t("pdf.stamp.useImage"), d.usarImagen).Con(ui.Secundario, ui.TallaSM)),
	}
	if d.fallo {
		partes = append(partes, ui.NuevoParrafo(a.t("watermark.image.readError"), tema.TextoXS, ui.Normal, "danger-text", tema.De(fyne.CurrentApp().Settings().ThemeVariant())).A(ancho))
	}
	if d.con.Imagen != "" {
		d.nombre.Ancho = ancho
		return d.montar(append(partes,
			etiquetado(a.t("common.name"), ancho, d.nombre),
			casilla("pdf.stamp.remember", &d.recordar),
			muestraDeImagen(d.foto, ancho),
		)...)
	}
	partes = append(partes,
		etiquetado(a.t("pdf.dialog.capas.text"), ancho, d.texto),
		container.New(ui.Columna{Hueco: tema.Espacio(1)},
			container.New(alPrincipio{}, ui.NuevoBoton(a.t("pdf.stamp.addField"), d.preguntar).Con(ui.Secundario, ui.TallaSM)),
			textoDeDialogo(a.t("pdf.stamp.fieldHint"), ancho)),
	)
	for _, h := range huecosDeSello(d.texto.Texto()) {
		e := d.dato(h)
		e.Ancho = ancho
		partes = append(partes, etiquetado(h, ancho, e))
	}
	return d.montar(append(partes,
		casilla("pdf.stamp.withDate", &d.con.Fecha),
		casilla("pdf.stamp.withTime", &d.con.Hora),
		casilla("pdf.stamp.withName", &d.con.Nombre),
		casilla("pdf.stamp.remember", &d.recordar),
		muestraDeSello(d.completo(), ancho),
	)...)
}

// ficha es un sello que elegir; los propios llevan el aspa que los olvida.
func (d *dialogoSello) ficha(s selloPropio, ancho float32, olvidar func()) fyne.CanvasObject {
	alto := ui.SueloTactil(tema.Espacio(8))
	b := NuevaAccion(strings.ReplaceAll(s.Texto, "\n", " "), func() { d.elegir(s) }).ConBorde()
	b.Peso, b.Radio, b.Alto = ui.Normal, tema.RadioMD, alto
	elegido := selloPropio{Texto: d.texto.Texto()}
	if d.con.Imagen != "" {
		elegido = selloPropio{Texto: d.nombre.Texto(), Imagen: d.con.Imagen}
	}
	if elegido.mismo(s) {
		b.Fondo, b.FondoEncima = "selected", ""
	}
	if olvidar == nil {
		cabeEn(b, ancho)
		return b
	}
	aspa := botonBarra(iconos.Cerrar, d.a.p.tv("pdf.stamp.forget", i18n.Vars{"name": s.Texto}), alto, 14, olvidar)
	mini := d.mini(s)
	if mini == nil {
		cabeEn(b, ancho-alto)
		return container.New(ui.Fila{}, b, aspa)
	}
	cabeEn(b, ancho-alto-mini.MinSize().Width-tema.Espacio(1.5))
	return container.New(ui.Fila{Hueco: tema.Espacio(1.5)}, mini, container.New(ui.Fila{}, b, aspa))
}

// mini es la de un propio que es una imagen.
func (d *dialogoSello) mini(s selloPropio) fyne.CanvasObject {
	if s.Imagen == "" {
		return nil
	}
	img, ya := d.minis[s.Imagen]
	if !ya {
		if entera := s.vista(); entera != nil {
			img = miniatura.Reducir(entera, 80)
		}
		d.minis[s.Imagen] = img
	}
	if img == nil {
		return nil
	}
	return imagenEn(img, tema.Espacio(10), tema.Espacio(5)) // `h-5 max-w-10`
}

// cabeEn reparte en renglones el rótulo que no cabe en una línea de ese ancho.
func cabeEn(b *Accion, ancho float32) {
	if b.MinSize().Width <= ancho {
		return
	}
	alto := b.Alto
	b.Envuelto, b.Ancho, b.Alto = true, ancho, 0
	if b.MinSize().Height < alto {
		b.Alto = alto
	}
}

// muestraDeImagen la enseña entera, sin ampliarla.
func muestraDeImagen(img image.Image, ancho float32) fyne.CanvasObject {
	if img == nil {
		return container.New(ui.Columna{})
	}
	return container.NewCenter(imagenEn(img, ancho, tema.Espacio(40))) // `max-h-40 max-w-full`
}

// imagenEn la mete entera en ese hueco, sin ampliarla.
func imagenEn(img image.Image, ancho, alto float32) *canvas.Image {
	foto := canvas.NewImageFromImage(img)
	foto.FillMode, foto.ScaleMode = canvas.ImageFillContain, canvas.ImageScaleSmooth
	an, al := float32(img.Bounds().Dx()), float32(img.Bounds().Dy())
	k := min(1, ancho/an, alto/al)
	foto.SetMinSize(fyne.NewSize(an*k, al*k))
	return foto
}

// muestraDeSello enseña cómo va a quedar escrito.
func muestraDeSello(texto string, ancho float32) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	m := tema.Espacio(2)
	tinta := tema.Color("danger-text", v)
	tinta.A = 102 // `border-danger-text/40`
	borde := canvas.NewRectangle(color.Transparent)
	borde.StrokeColor, borde.StrokeWidth, borde.CornerRadius = tinta, 2, tema.RadioMD
	renglones := container.New(ui.Columna{})
	for i, r := range strings.Split(texto, "\n") {
		tam := tema.TextoXS // `text-xs first-line:text-sm`
		if i == 0 {
			tam = tema.TextoSM
		}
		parrafo := ui.NuevoParrafo(r, tam, ui.SemiNegrita, "text", v).A(ancho - 2*m)
		parrafo.PartirPalabras, parrafo.Alineacion = true, fyne.TextAlignCenter
		renglones.Add(parrafo)
	}
	return container.NewStack(borde, container.New(ui.Margen{Izq: m, Arr: tema.Espacio(1.5), Der: m, Abj: tema.Espacio(1.5)}, renglones))
}
