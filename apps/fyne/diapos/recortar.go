// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"fmt"
	"image"
	"image/color"
	"log/slog"
	"math"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Un vídeo o un audio de la presentación sonando dentro de la app: al recortarlo, para cortar por
// donde va, y al presentar en un teléfono, donde no hay a quién pedirle que respete el recorte.

// quedaMin es `QUEDA_MIN`: lo menos que puede quedar de un medio recortado, en segundos.
const quedaMin = 0.1

// tramoDe es de dónde a dónde suena un medio que dura `dura` segundos. Con un recorte que no deja
// nada (se cambió el fichero por otro más corto) suena entero.
func tramoDe(ini, fin, dura float64) (de, a float64) {
	if a = dura - fin; a-ini >= quedaMin {
		return ini, a
	}
	return 0, dura
}

// conPunta son los segundos que se quitan de una punta sin comerse lo que deja la otra
// (`conPunta` de la web).
func conPunta(otra, segundos, dura float64) float64 {
	return model.SegundosDeRecorte(min(segundos, max(0, dura-otra-quedaMin)))
}

// relojDeMedio es «m:ss,d»: al recortar, las décimas cuentan.
func relojDeMedio(l i18n.Locale, s float64) string {
	d := int(math.Round(s * 10))
	coma := strings.Trim(i18n.FormatNumber(l, 1.5), "15")
	return fmt.Sprintf("%d:%02d%s%d", d/600, d%600/10, coma, d%10)
}

// AbreMedio abre un vídeo o un audio en pausa. Los avisos llegan desde otra rutina: `alCambiar`,
// de que ha cambiado (pausa, fin, error), y `alFotograma`, con cada imagen que toca enseñar.
type AbreMedio func(ruta string, alCambiar func(), alFotograma func(image.Image)) (Sonido, error)

// cadaMirada es cada cuánto se mira por dónde va el que suena.
const cadaMirada = 100 * time.Millisecond

// reproductorMedio es un medio con sus mandos: reproducir, la barra y el tiempo. Lo usa todo el
// hilo de la interfaz.
type reproductorMedio struct {
	widget.BaseWidget
	idioma   i18n.Locale
	t        func(string, i18nVars) string
	nombre   string
	lanzar   func(func())
	ini, fin float64 // lo que no se oye de cada punta
	bucle    bool
	// AlAbrir avisa de que ya se sabe cuánto dura; AlFallar, de que no se puede reproducir.
	AlAbrir, AlFallar func()

	suena   Sonido
	cerrado bool
	parar   func()
	// buscada es adónde lleva el arrastre de la barra: se va al soltarla. NaN, a ningún sitio.
	buscada float64

	imagen *canvas.Image // nil en un audio
	boton  *ui.BotonIcono
	barra  *ui.Deslizador
	tiempo *ui.Rotulo
	cuerpo *fyne.Container
}

func nuevoReproductorMedio(l i18n.Locale, t func(string, i18nVars) string, nombre string, video bool, lanzar func(func())) *reproductorMedio {
	r := &reproductorMedio{idioma: l, t: t, nombre: nombre, lanzar: lanzar, buscada: math.NaN()}
	r.ExtendBaseWidget(r)
	r.boton = ui.NuevoBotonIcono(0, "", r.Alternar)
	r.barra = ui.NuevoDeslizador(0, 1, 0, r.mover).Con(nombre)
	r.barra.Paso = 0.1
	r.barra.AlSoltar = r.soltar
	r.tiempo = ui.NuevoRotulo("", tema.TextoXS, ui.Normal, "text-muted")
	r.pintar() // el botón tiene ya su icono al colocarse
	r.cuerpo = container.New(ui.Columna{Hueco: tema.Espacio(2)})
	if video {
		r.imagen = canvas.NewImageFromImage(image.NewNRGBA(image.Rect(0, 0, 1, 1)))
		r.imagen.FillMode = canvas.ImageFillContain
		alto := canvas.NewRectangle(color.Transparent)
		alto.SetMinSize(fyne.NewSize(0, tema.Espacio(48)))
		r.cuerpo.Add(container.NewStack(canvas.NewRectangle(color.Black), alto, r.imagen))
	}
	r.cuerpo.Add(container.NewBorder(nil, nil, r.boton, nil, r.barra))
	r.cuerpo.Add(r.tiempo)
	return r
}

// CreateRenderer enseña sus mandos.
func (r *reproductorMedio) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(r.cuerpo)
}

// Abrir trae el medio de la caja y lo deja en pausa donde empieza.
func (r *reproductorMedio) Abrir(c Caja, abrir AbreMedio) {
	r.lanzar(func() {
		s, err := abrirCaja(c, abrir, func() { fyne.Do(r.mirar) }, func(img image.Image) {
			fyne.Do(func() { r.fotograma(img) })
		})
		fyne.Do(func() { r.listo(s, err) })
	})
}

// abrirCaja deja el medio incrustado de la caja en su fichero y lo abre. Uno enlazado no se baja.
func abrirCaja(c Caja, abrir AbreMedio, alCambiar func(), alFotograma func(image.Image)) (Sonido, error) {
	dir, err := carpetaMedios()
	if err != nil {
		return nil, err
	}
	ruta, _, ok := destinoMedio(c, dir)
	if !ok || ruta == "" {
		return nil, model.ErrNotFound
	}
	return abrir(ruta, alCambiar, alFotograma)
}

func (r *reproductorMedio) listo(s Sonido, err error) {
	switch {
	case err != nil:
		slog.Info("diapos: este medio no se reproduce aquí", "error", err)
		if r.AlFallar != nil && !r.cerrado {
			r.AlFallar()
		}
	case r.cerrado:
		r.lanzar(s.Cerrar)
	default:
		r.suena = s
		if de, _ := r.tramo(); de > 0 {
			s.Buscar(enTiempo(de))
		}
		if r.AlAbrir != nil {
			r.AlAbrir()
		}
		r.mirar()
	}
}

func enTiempo(s float64) time.Duration { return time.Duration(float64(s * float64(time.Second))) }

// Dura son los segundos del medio entero; infinito mientras no se sepan.
func (r *reproductorMedio) Dura() float64 {
	if r.suena == nil || r.suena.Duracion() <= 0 {
		return math.Inf(1)
	}
	return r.suena.Duracion().Seconds()
}

// Va es por dónde va, en segundos.
func (r *reproductorMedio) Va() float64 {
	if r.suena == nil {
		return 0
	}
	return r.suena.Posicion().Seconds()
}

func (r *reproductorMedio) tramo() (de, a float64) { return tramoDe(r.ini, r.fin, r.Dura()) }

// Alternar es su botón. Parado al final, reproducir es volver a empezar.
func (r *reproductorMedio) Alternar() {
	if r.suena == nil {
		return
	}
	if !r.suena.Pausado() {
		r.suena.Pausar()
	} else {
		if de, a := r.tramo(); r.suena.Terminado() || r.Va() >= a-0.05 {
			r.suena.Buscar(enTiempo(de))
		}
		r.suena.Reproducir()
	}
	r.mirar()
}

// mirar pone los mandos como va el medio y hace que respete el recorte: empieza donde toca, para (o
// vuelve a empezar, en bucle) donde toca y no deja irse a lo quitado.
func (r *reproductorMedio) mirar() {
	if r.parar != nil {
		r.parar()
		r.parar = nil
	}
	if r.cerrado || r.suena == nil {
		return
	}
	de, a := r.tramo()
	va := r.Va()
	acaba := r.suena.Terminado() || !r.suena.Pausado() && va >= a
	switch {
	case acaba && r.bucle && r.suena.Err() == nil:
		r.suena.Buscar(enTiempo(de))
		r.suena.Reproducir()
	case acaba:
		r.suena.Pausar()
	case va < de-0.05:
		r.suena.Buscar(enTiempo(de))
	}
	if !r.suena.Pausado() {
		r.parar = programarDeVerdad(min(cadaMirada, max(enTiempo(min(a, va+1)-va), time.Millisecond)), r.mirar)
	}
	r.pintar()
}

func (r *reproductorMedio) pintar() {
	icono, clave := iconos.EdReproducir, "pdf.media.play"
	if r.suena != nil && !r.suena.Pausado() {
		icono, clave = iconos.EdPausa, "slides.presenter.pause"
	}
	if rotulo := r.t(clave, i18nVars{"name": r.nombre}); r.boton.Rotulo != rotulo {
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		r.boton.Rotulo, r.boton.Glifo = rotulo, iconos.TrazoEd(icono, tema.Espacio(5), "primary-text", v)
	}
	r.boton.Inerte = r.suena == nil
	r.boton.Refresh()
	de, a := r.tramo()
	r.barra.Inerte = r.suena == nil || math.IsInf(a, 1)
	if r.suena == nil {
		return
	}
	va := min(max(r.Va(), de), a)
	if !math.IsNaN(r.buscada) {
		va = r.buscada
	}
	texto := relojDeMedio(r.idioma, va-de)
	if !math.IsInf(a, 1) {
		r.barra.Min, r.barra.Max, r.barra.Valor = de, a, va
		texto += " / " + relojDeMedio(r.idioma, a-de)
	}
	r.barra.TextoValor = texto
	r.barra.Refresh()
	r.tiempo.Texto = texto
	r.tiempo.Refresh()
}

// mover es la barra: con las flechas o un toque va ya; arrastrando, al soltarla.
func (r *reproductorMedio) mover(v float64) {
	r.buscada = v
	if !r.barra.Arrastrando() {
		r.soltar()
		return
	}
	r.pintar()
}

func (r *reproductorMedio) soltar() {
	if v := r.buscada; r.suena != nil && !math.IsNaN(v) {
		r.buscada = math.NaN()
		r.suena.Buscar(enTiempo(v))
		r.mirar()
	}
}

func (r *reproductorMedio) fotograma(img image.Image) {
	if r.imagen == nil || r.cerrado {
		return
	}
	r.imagen.Image = img
	r.imagen.Refresh()
}

// Cerrar lo para y suelta el fichero.
func (r *reproductorMedio) Cerrar() {
	r.cerrado = true
	if r.parar != nil {
		r.parar()
		r.parar = nil
	}
	if s := r.suena; s != nil {
		r.suena = nil
		r.lanzar(s.Cerrar)
	}
}

// ---- recortar por donde va ----

// dialogoRecorte es `RecortarMedio` con el medio a la vista: suena entero, y «Empezar aquí» y
// «Terminar aquí» quitan lo de antes o lo de después de por donde va.
type dialogoRecorte struct {
	e           *Editor
	obj         int
	id          string
	dlg         *ui.Dialogo
	medio       *reproductorMedio
	aqui, hasta *ui.Boton
	tramo       *ui.Rotulo
}

// AbrirRecorte lo abre sobre la caja principal, si es un medio que va en el documento.
func (e *Editor) AbrirRecorte() {
	c, p := fyne.CurrentApp().Driver().CanvasForObject(e.raiz), e.Primaria()
	if c == nil || p == nil || !seOyeAqui(*p) {
		return
	}
	abrir := e.AbrirMedio
	if abrir == nil {
		abrir = abrirMedio
	}
	d := &dialogoRecorte{e: e, obj: e.objetivo(), id: p.ID}
	d.medio = nuevoReproductorMedio(e.Idioma, e.ctx.T, e.rotuloCaja(*p), p.TipoMedio != "audio", e.lanzar())
	d.aqui = ui.NuevoBoton(e.t("slides.trim.startHere"), func() {
		d.cortar(func(c *Caja, fin float64) {
			c.QuitaInicio = tiempoOpcional(conPunta(fin, d.medio.Va(), d.medio.Dura()))
		})
	}).Con(ui.Secundario, ui.TallaSM)
	d.hasta = ui.NuevoBoton(e.t("slides.trim.endHere"), func() {
		dura := d.medio.Dura()
		ini, _ := RecorteDeMedio(*d.caja())
		d.cortar(func(c *Caja, _ float64) { c.QuitaFin = tiempoOpcional(conPunta(ini, dura-d.medio.Va(), dura)) })
	}).Con(ui.Secundario, ui.TallaSM)
	d.tramo = ui.NuevoRotulo("", tema.TextoXS, ui.Normal, "text")
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(3)}, d.medio,
		container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 2, Partir: true, SaltoFila: tema.Espacio(2)}, d.aqui, d.hasta),
		d.tramo)
	d.dlg = ui.NuevoDialogo(e.t("slides.trim"), cuerpo).Con(ui.DialogoSM, nil)
	d.dlg.RotuloCerrar = e.t("ui.close")
	d.dlg.AlCerrado = d.medio.Cerrar
	d.medio.AlAbrir = d.pintar
	d.medio.AlFallar = func() {
		d.dlg.CambiarCuerpo(ui.NuevoParrafo(e.t("slides.trim.noPlay"), tema.TextoSM, ui.Normal, "text-muted", e.variante()))
	}
	d.pintar()
	d.dlg.Mostrar(c)
	e.recorte = d
	d.medio.Abrir(*p, abrir)
}

func (d *dialogoRecorte) caja() *Caja {
	if c := d.e.m.caja(d.obj, d.id); c != nil {
		return c
	}
	return &Caja{}
}

func (d *dialogoRecorte) cortar(poner func(c *Caja, fin float64)) {
	_, fin := RecorteDeMedio(*d.caja())
	d.e.aplicarAspectoEn(d.obj, []string{d.id}, "", func(c *Caja) { poner(c, fin) })
	d.pintar()
}

func (d *dialogoRecorte) pintar() {
	dura := d.medio.Dura()
	d.aqui.Inerte = d.medio.suena == nil || d.e.ctx.SoloLectura
	d.hasta.Inerte = d.aqui.Inerte || math.IsInf(dura, 1)
	d.aqui.Refresh()
	d.hasta.Refresh()
	d.tramo.Texto = ""
	if !math.IsInf(dura, 1) {
		ini, fin := RecorteDeMedio(*d.caja())
		de, a := tramoDe(ini, fin, dura)
		d.tramo.Texto = d.e.ctx.Traducir("slides.trim.range", i18nVars{
			"from": relojDeMedio(d.e.Idioma, de), "to": relojDeMedio(d.e.Idioma, a),
		})
	}
	d.tramo.Refresh()
}

// seOyeAqui dice si el medio va en el documento: uno enlazado habría que bajarlo.
func seOyeAqui(c Caja) bool { return c.Tipo == "media" && strings.HasPrefix(c.Src, "data:") }

// ---- presentar en un teléfono ----

// verMedio reproduce el medio encima de la diapositiva, recortado; si no se puede, lo abre el
// sistema, entero. Mientras, la narración calla.
func (p *Presentacion) verMedio(c Caja, idioma i18n.Locale, abrir AbreMedio, lanzar func(func())) {
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(p)
	if lienzo == nil {
		return
	}
	nombre := AltDe(c)
	if nombre == "" {
		nombre = p.t(claveDe(c), nil)
	}
	r := nuevoReproductorMedio(idioma, p.t, nombre, c.TipoMedio != "audio", lanzar)
	r.ini, r.fin = RecorteDeMedio(c)
	r.bucle = cierto(c.Bucle)
	p.medio = ui.NuevoDialogo(nombre, r).Con(ui.DialogoLG, nil)
	p.medio.RotuloCerrar = p.t("ui.close", nil)
	p.medio.AlCerrado = func() { r.Cerrar(); p.voz.tapar() }
	r.AlAbrir = r.Alternar
	r.AlFallar = func() { p.medio.Cerrar(); AbrirMedioDelSistema(c) }
	p.medio.Mostrar(lienzo)
	p.voz.tapar()
	r.Abrir(c, abrir)
}
