// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/lectura"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

/*
La VISTA: cómo se mira un documento, sin tocarlo. Es `vista.tsx` y `MandosDeVista.tsx` de
la web —por dónde se ha pasado, dónde se dejó cada documento, de qué color es el papel, el
giro y la bajada sola—, y lo que guardan las dos es lo mismo, con las mismas claves. Los
botones están en `cintavista.go`.
*/

// Almacen guarda preferencias pequeñas de quien ha entrado; lo cumple `sesion.PorPersona`,
// y en la edición local `local.Personal`. Nil: valen para esta ventana.
type Almacen interface {
	Leer(clave string) string
	Poner(clave, valor string)
}

// Lo que se recuerda por persona, con las claves de la web.
const (
	claveModo    = "pdfModo"
	claveVoz     = "pdfVoz"
	claveSellos  = "pdfSellos"
	claveSitios  = "pdfSitios"
	claveCensura = "pdfCensura"
)

// estadoVisor es lo que la pantalla lleva de la vista. Va empotrado en [Pantalla].
type estadoVisor struct {
	// Almacen es dónde se recuerda el papel, la voz, los sellos y el sitio de cada
	// documento.
	Almacen Almacen
	// SitioPorRuta dice que los documentos se recuerdan por su ruta: es la edición local,
	// donde son ficheros del disco de la persona. Sin él va solo el identificador del
	// fichero en Drive, que es aleatorio: el nombre y la carpeta de lo que hay en la
	// unidad privada no se escriben fuera de ella.
	SitioPorRuta bool

	rastro rastro
	papel  papel
	giro   int
	// sitioPuesto es lo último apuntado de este documento, y relojSitio el que lo apunta
	// cuando se deja de mover.
	sitioPuesto sitio
	relojSitio  *time.Timer

	bajada bajada
	// marcas es lo que mide la última de cada una, si se ha arrastrado.
	marcas map[Herramienta][2]float64
	lee    lectura.Lectura
	halla  hallazgos
	// sinComentarios: están ocultos, y puestoOculto, que lo último que se ha hecho es poner uno.
	sinComentarios, puestoOculto bool
	vuelta                       vuelta
	soloLaHoja                   bool // modolectura.go
	// cortando: la zona que se dibuje es para recortar la página, y no para llevársela
	// como imagen; con qué páginas y cómo, en recorte.
	cortando bool
	recorte  recorteDePaginas
	presenta *presentacion
	// medidas son las reglas, la cuadrícula y si se ajusta a ellas; guias, las de este documento,
	// que no se guardan (guias.go).
	medidas vistaDeReglas
	guias   []*guia
	// lupa es la del visor, si está puesta, y aumento, cuánto amplía (lupa.go).
	lupa    *lupaDelVisor
	aumento int
	// columna es «Leer en una columna», y letraDeColumna, el tamaño de la suya: 0 es el 100 %.
	columna        *columna
	letraDeColumna float64
	// guardado es lo recordado cuando no hay Almacen.
	guardado map[string]string
}

func (e *estadoVisor) leerGuardado(clave string) string {
	if e.Almacen != nil {
		return e.Almacen.Leer(clave)
	}
	return e.guardado[clave]
}

func (e *estadoVisor) guardar(clave, valor string) {
	if e.Almacen != nil {
		e.Almacen.Poner(clave, valor)
		return
	}
	if e.guardado == nil {
		e.guardado = map[string]string{}
	}
	e.guardado[clave] = valor
}

// guardarJSON guarda una lista o un objeto; vacío no deja nada escrito.
func (e *estadoVisor) guardarJSON(clave string, valor any, vacio bool) {
	if vacio {
		e.guardar(clave, "")
		return
	}
	if b, err := json.Marshal(valor); err == nil {
		e.guardar(clave, string(b))
	}
}

// montarVista cablea lo de la vista al montar la pantalla.
func (p *Pantalla) montarVista() {
	p.barra.pant = p
	p.medidas, p.aumento = leerVistaDeReglas(""), aumentos[0]
}

// dejarDocumento es lo que hay que cerrar ANTES de pasar a otro documento o de irse: se
// apunta dónde se quedó este y nada suyo sigue en marcha sobre el siguiente.
func (p *Pantalla) dejarDocumento() {
	p.apuntarSitio()
	p.propiedades.dejar()
	p.sugeridas.Cerrar()
	p.pararBajada()
	p.pararDibujos()
	p.quitarHallazgos()
	p.dejarTintas()
	if p.presenta != nil {
		p.presenta.salir()
	}
	p.juntar()
	if v := p.comparada; v != nil {
		p.comparada = nil
		v.cerrar()
	}
	p.rastro, p.giro, p.ajustada, p.sitioPuesto, p.vuelta = rastro{}, 0, 0, sitio{}, vuelta{}
	p.cortando, p.recorte = false, recorteDePaginas{}
	p.columna, p.letraDeColumna = nil, 0
	p.imagenes, p.viejas, p.chicas = nil, nil, nil // hasta cien megas, que en la portada no hacen falta
	p.puestas, p.objetos, p.bloques, p.escribe = objetosDelVisor{}, objetosDelVisor{}, puestosDelVisor[TextoPuesto]{}, nil
	p.guias, p.marcas, p.sinComentarios, p.soloLaHoja = nil, nil, false, false
	p.leerPapel()
	p.medidas = leerVistaDeReglas(p.leerGuardado(claveReglas))
	p.lupa, p.aumento = nil, leerAumento(p.leerGuardado(claveLupa))
}

// ---- Por dónde se ha pasado ----

// seguirRastro es «Volver a donde estaba» y «Otra vez adelante».
func (p *Pantalla) seguirRastro(haciaAtras bool) {
	if p.Contenido == nil {
		return
	}
	n, r, ok := p.rastro.seguir(p.PaginaActual, haciaAtras)
	if !ok {
		return
	}
	p.rastro = r
	p.pararBajada()
	p.irSinApuntar(n)
	p.Recomponer()
}

// ---- Dónde se dejó cada documento ----

// reposoDelSitio es cuánto se espera sin moverse antes de apuntarlo.
var reposoDelSitio = 600 * time.Millisecond

// documentoDelSitio es con qué se reconoce el documento la próxima vez; "" es que no se
// puede.
func (p *Pantalla) documentoDelSitio() string {
	if p.doc == nil {
		return ""
	}
	if p.SitioPorRuta {
		return p.doc.Ruta()
	}
	return p.doc.ID()
}

func (p *Pantalla) sitioDeAhora() sitio {
	s := sitio{Documento: p.documentoDelSitio(), Pagina: p.PaginaActual, Ajuste: nombresDeAjuste[p.Ajuste], Zoom: p.Zoom}
	if p.enColumna() != nil {
		s.Columna, s.Letra = true, p.letra()
	}
	return s
}

// vigilarSitio lo llama cada recomposición: si se ha cambiado de página o de zoom, lo
// apunta cuando se deje de mover.
func (p *Pantalla) vigilarSitio() {
	if p.Almacen == nil || p.Contenido == nil || p.documentoDelSitio() == "" || mismoSitio(p.sitioDeAhora(), p.sitioPuesto) {
		return
	}
	if p.relojSitio != nil {
		p.relojSitio.Stop()
	}
	doc := p.doc
	p.relojSitio = time.AfterFunc(reposoDelSitio, func() {
		fyne.Do(func() {
			if p.doc == doc {
				p.apuntarSitio()
			}
		})
	})
}

// mismoSitio: con el zoom ajustado, el número cambia con la ventana y no dice nada.
func mismoSitio(a, b sitio) bool {
	return a.Documento == b.Documento && a.Pagina == b.Pagina && a.Ajuste == b.Ajuste &&
		a.Columna == b.Columna && a.Letra == b.Letra &&
		(a.Zoom == b.Zoom || a.Ajuste != nombresDeAjuste[AjusteLibre])
}

// apuntarSitio guarda dónde se está. Sin documento a la vista no hay nada que apuntar.
func (p *Pantalla) apuntarSitio() {
	if p.relojSitio != nil {
		p.relojSitio.Stop()
		p.relojSitio = nil
	}
	s := p.sitioDeAhora()
	if p.Almacen == nil || p.Contenido == nil || s.Documento == "" || mismoSitio(s, p.sitioPuesto) {
		return
	}
	p.sitioPuesto = s
	lista := recordarSitio(leerSitios(p.Almacen.Leer(claveSitios)), s)
	p.guardarJSON(claveSitios, lista, len(lista) == 0)
}

// sitioGuardado es dónde se dejó este documento, si se apuntó.
func (p *Pantalla) sitioGuardado() (sitio, bool) {
	id := p.documentoDelSitio()
	if p.Almacen == nil || id == "" {
		return sitio{}, false
	}
	lista := leerSitios(p.Almacen.Leer(claveSitios))
	i := slices.IndexFunc(lista, func(s sitio) bool { return s.Documento == id })
	if i < 0 {
		return sitio{}, false
	}
	return lista[i], true
}

// volverAlSitio deja un documento recién abierto donde se dejó, o donde él diga
// (apertura.go), sin animarlo.
func (p *Pantalla) volverAlSitio() {
	if p.Contenido == nil || p.desplazar == nil {
		return
	}
	pide := p.Contenido.Apertura
	if pide != nil {
		p.DosPaginas = strings.HasPrefix(pide.Disposicion, "dos")
	}
	s, hay := p.sitioGuardado()
	switch {
	case hay:
	case pide != nil:
		s = p.sitioQuePide()
	default:
		p.sitioPuesto = p.sitioDeAhora()
		return
	}
	p.Ajuste = Ajuste(max(0, slices.Index(nombresDeAjuste, s.Ajuste))) //nolint:gosec // G115: es una posición de nombresDeAjuste
	if p.Ajuste == AjusteLibre {
		p.ponerZoom(s.Zoom)
	}
	p.PaginaActual = min(s.Pagina, p.Contenido.Total)
	p.encuadrar()
	if y := p.arriba(p.PaginaActual); y >= 0 {
		pagina := p.PaginaActual
		p.desplazar.ScrollToOffset(fyne.NewPos(p.enMedio(), max(y-margenIrA, 0)))
		p.PaginaActual = pagina
	}
	if s.Columna {
		p.letraDeColumna = s.Letra
		p.leerEnColumna()
		p.Recomponer()
	}
	p.sitioPuesto = p.sitioDeAhora()
	p.refrescarPagina()
}

// ---- El color del papel ----

// papel es de qué color se pinta la hoja en pantalla. No toca el documento: lo que se
// descarga, se imprime o se presenta sale siempre como es.
type papel uint8

const (
	papelBlanco papel = iota
	papelSepia
	papelNoche
)

// nombresDePapel son los [papel] como se guardan y clavesDePapel, sus rótulos.
var (
	nombresDePapel = []string{papelBlanco: "", papelSepia: "sepia", papelNoche: "noche"}
	clavesDePapel  = []string{
		papelBlanco: "pdf.view.paper.normal", papelSepia: "pdf.view.paper.sepia", papelNoche: "pdf.view.paper.night",
	}
)

func (m papel) color() color.NRGBA {
	switch m {
	case papelSepia:
		return color.NRGBA{R: 0xf4, G: 0xec, B: 0xd8, A: 255}
	case papelNoche:
		return color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 255}
	case papelBlanco:
	}
	return ColorPapel
}

func (p *Pantalla) leerPapel() {
	p.papel = papel(max(0, slices.Index(nombresDePapel, p.leerGuardado(claveModo)))) //nolint:gosec // G115: es una de las tres posiciones de nombresDePapel
}

func (p *Pantalla) ponerPapel(m papel) {
	p.papel = m
	p.guardar(claveModo, nombresDePapel[m])
	for h := range p.todasLasHojas() {
		h.ponerPapel(m)
	}
	p.ponerPuestos()
	p.refrescarEtiquetas()
	p.Recomponer()
}

func (h *Hoja) ponerPapel(m papel) {
	h.mu.Lock()
	cambia := h.papel != m
	if cambia {
		h.papel, h.pintada = m, false
	}
	h.mu.Unlock()
	if cambia {
		h.Refresh()
		h.repintarCampos()
	}
}

// tenir es un color del documento como se ve sobre ese papel. El sepia es multiplicar por el
// color de la hoja. La noche es el `invert(.9) hue-rotate(180deg)` de la web: lo claro
// pasa a oscuro y los colores siguen siendo los suyos.
func (m papel) tenir(c color.NRGBA) color.NRGBA {
	switch m {
	case papelSepia:
		tinte := m.color()
		return color.NRGBA{R: por(c.R, tinte.R), G: por(c.G, tinte.G), B: por(c.B, tinte.B), A: c.A}
	case papelNoche:
		// invert(.9): c → c·(1−2·0,9) + 0,9. Con enteros: el blanco cae justo en 25,5 y en
		// coma flotante saldría 25 o 26 según la máquina.
		inverso := func(v uint8) float32 { return float32((2300 - 8*int(v)) / 10) }
		r, g, b := inverso(c.R), inverso(c.G), inverso(c.B)
		return color.NRGBA{
			R: acotado(-0.574*r + 1.430*g + 0.144*b),
			G: acotado(0.426*r + 0.430*g + 0.144*b),
			B: acotado(0.426*r + 1.430*g - 0.856*b),
			A: c.A,
		}
	case papelBlanco:
	}
	return c
}

// pintarPapel tiñe en su sitio lo que se ve de una página.
func pintarPapel(img draw.Image, m papel) {
	if m == papelBlanco {
		return
	}
	caja := img.Bounds()
	if q, ok := img.(*image.RGBA); ok {
		// Casi todos los píxeles de una página son del mismo color que el de al lado.
		var antes, hecho [4]byte
		listo := false
		for y := caja.Min.Y; y < caja.Max.Y; y++ {
			fila := q.Pix[q.PixOffset(caja.Min.X, y) : q.PixOffset(caja.Max.X-1, y)+4]
			for i := 0; i+3 < len(fila); i += 4 {
				if ahora := [4]byte(fila[i : i+4]); !listo || ahora != antes {
					antes, listo = ahora, true
					c, _ := color.NRGBAModel.Convert(color.RGBA{R: ahora[0], G: ahora[1], B: ahora[2], A: ahora[3]}).(color.NRGBA)
					x, _ := color.RGBAModel.Convert(m.tenir(c)).(color.RGBA)
					hecho = [4]byte{x.R, x.G, x.B, x.A}
				}
				copy(fila[i:i+4], hecho[:])
			}
		}
		return
	}
	for y := caja.Min.Y; y < caja.Max.Y; y++ {
		for x := caja.Min.X; x < caja.Max.X; x++ {
			c, _ := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			img.Set(x, y, m.tenir(c))
		}
	}
}

func por(a, b uint8) uint8 { return uint8((uint16(a)*uint16(b) + 127) / 255) } //nolint:gosec // G115: el producto de dos bytes entre 255 cabe en uno

func acotado(x float32) uint8 { return uint8(min(max(x+0.5, 0), 255)) }

// sobreElPapel es la variante del tema cuya tinta se lee sobre ese papel.
func sobreElPapel(m papel, v tema.Variante) tema.Variante {
	if m == papelNoche {
		return tema.Oscuro
	}
	return v
}

// acento es el de los contornos de lo que se elige en una hoja de ese papel.
func (m papel) acento() color.NRGBA {
	if m == papelNoche {
		return tema.Color("accent-text", tema.Oscuro)
	}
	return tema.Color("accent", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
}

// ---- El giro de la vista ----

// girarVista gira cómo se ven todas las páginas, sin tocar el documento. Las herramientas
// miden sobre la hoja derecha: girar las suelta.
func (p *Pantalla) girarVista() {
	if p.Contenido == nil {
		return
	}
	if p.barra.Herramienta != Ampliar {
		p.barra.Herramienta = Mano
	}
	p.dejarDibujo()
	p.elegirComentario(-1)
	p.ponerGiro((p.giro + 90) % 360)
}

func (p *Pantalla) ponerGiro(grados int) {
	p.giro = grados
	for h := range p.todasLasHojas() {
		h.ponerGiro(grados)
	}
	p.refrescarGuias()
	p.enCada(func() {
		n := p.PaginaActual
		p.encuadrar()
		if y := p.arriba(n); p.desplazar != nil && y >= 0 {
			// La hoja mide otra cosa: se queda en la misma página.
			p.desplazar.Refresh()
			p.desplazar.ScrollToOffset(fyne.NewPos(p.desplazar.Offset.X, max(y-margenIrA, 0)))
			p.PaginaActual = n
			p.refrescarPagina()
		}
	})
}

// alRecomponer pone de acuerdo la vista con lo que acaba de cambiar, antes de pintarla.
func (p *Pantalla) alRecomponer() {
	if p.barra.Herramienta != Mano {
		p.trabajarEnLaPagina()
	}
	if p.ancho > 0 && p.ancho < md {
		p.juntar() // en un teléfono no caben dos
	}
	p.enderezar()
	if p.barra.Herramienta != Recorte {
		p.cortando = false
	}
	p.vigilarSitio()
}

// enderezar deja la vista derecha al coger una herramienta, y lo dice.
func (p *Pantalla) enderezar() {
	if p.giro == 0 || p.herramientaDeHojas() == Mano {
		return
	}
	p.giro = 0
	for h := range p.todasLasHojas() {
		h.ponerGiro(0)
	}
	p.enCada(func() {
		if p.desplazar != nil {
			p.alMedir(p.desplazar.Size())
			p.rejilla.Refresh()
		}
	})
	p.Aviso, p.Error = p.t("pdf.view.straight"), ""
}

func (h *Hoja) ponerGiro(grados int) {
	h.mu.Lock()
	cambia := h.giro != grados
	if cambia {
		h.giro, h.girada, h.pintada = grados, nil, false
		h.seleccion = nil
	}
	h.mu.Unlock()
	if cambia {
		for _, m := range h.marcas {
			if z, es := m.objeto.(*zonaCensurada); es {
				z.giro = grados
				z.Refresh()
			}
		}
		h.Refresh()
		h.repintarCampos()
		h.ponerAvisos()
	}
}

// vista es la página como se está viendo: con un cuarto de vuelta, el ancho es el alto.
func (h *Hoja) vista() Pagina { return girada(h.pagina, h.giro) }

func girada(pag Pagina, giro int) Pagina {
	if giro%180 != 0 {
		pag.Ancho, pag.Alto = pag.Alto, pag.Ancho
	}
	return pag
}

// dibujoGirado es el de la página en el sentido en que se ve. Se llama con el cerrojo.
func (h *Hoja) dibujoGirado() image.Image {
	img := h.imagen
	if h.entintada != nil {
		img = h.entintada
	}
	if h.giro == 0 || img == nil {
		return img
	}
	if h.girada == nil {
		h.girada = girarImagen(img, h.giro)
	}
	return h.girada
}

// girarImagen da un giro de 90, 180 o 270 grados a derechas.
func girarImagen(img image.Image, grados int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	fuente, ok := img.(*image.RGBA)
	if !ok {
		fuente = image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(fuente, fuente.Bounds(), img, b.Min, draw.Src)
		b = fuente.Bounds()
	}
	dw, dh := w, h
	if grados%180 != 0 {
		dw, dh = h, w
	}
	out := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := range h {
		for x := range w {
			var dx, dy int
			switch grados {
			case 90:
				dx, dy = h-1-y, x
			case 180:
				dx, dy = w-1-x, h-1-y
			case 270:
				dx, dy = y, w-1-x
			default:
				dx, dy = x, y
			}
			de, a := fuente.PixOffset(b.Min.X+x, b.Min.Y+y), out.PixOffset(dx, dy)
			copy(out.Pix[a:a+4], fuente.Pix[de:de+4])
		}
	}
	return out
}

// girarCaja lleva una caja de la página derecha (de ese ancho y alto) a la girada.
func girarCaja(c CajaSVG, giro int, ancho, alto float64) CajaSVG {
	switch giro {
	case 90:
		return CajaSVG{X: alto - c.Y - c.Alto, Y: c.X, Ancho: c.Alto, Alto: c.Ancho}
	case 180:
		return CajaSVG{X: ancho - c.X - c.Ancho, Y: alto - c.Y - c.Alto, Ancho: c.Ancho, Alto: c.Alto}
	case 270:
		return CajaSVG{X: c.Y, Y: ancho - c.X - c.Ancho, Ancho: c.Alto, Alto: c.Ancho}
	}
	return c
}

// cajaVista es una caja del PDF donde se ve, en puntos de la hoja.
func (h *Hoja) cajaVista(r Rect) CajaSVG {
	return girarCaja(RectEnSVG(h.pagina, r), h.giro, h.pagina.Ancho, h.pagina.Alto)
}

// ---- La bajada sola ----

// bajada es «Desplazamiento automático»: a qué velocidad va, dónde se la espera en el
// siguiente paso y con qué se para. Parada es el valor cero.
type bajada struct {
	activa bool
	cual   int
	y      float32
	parar  chan struct{}
}

// pasoDeBajada es cada cuánto se mueve.
const pasoDeBajada = 33 * time.Millisecond

func (p *Pantalla) alternarBajada() {
	if p.bajada.activa {
		p.pararBajada()
		p.Recomponer()
		return
	}
	d, _ := p.loQueSeDesplaza()
	if p.Contenido == nil || d == nil {
		return
	}
	p.pararSalto()
	p.bajada = bajada{activa: true, cual: 1, y: d.Offset.Y, parar: make(chan struct{})}
	p.Recomponer()
	go relojDeBajada(p.bajada.parar, func(dt float32) { p.bajarUnPoco(dt) })
}

// relojDeBajada llama a `paso` con los segundos que han pasado, hasta que se pare. Es una
// variable para que las pruebas den los pasos a mano.
var relojDeBajada = func(parar <-chan struct{}, paso func(dt float32)) {
	reloj := time.NewTicker(pasoDeBajada)
	defer reloj.Stop()
	antes := time.Now()
	for {
		select {
		case <-parar:
			return
		case <-reloj.C:
			ahora := time.Now()
			dt := float32(min(ahora.Sub(antes).Seconds(), 0.25)) // tras un parón no salta de golpe
			antes = ahora
			fyne.DoAndWait(func() { paso(dt) })
		}
	}
}

// bajarUnPoco es un paso. Se para al llegar al final, si algo se abre delante y si alguien
// ha movido la hoja con la rueda o el dedo: quien la mueve quiere mirar ahí.
func (p *Pantalla) bajarUnPoco(dt float32) {
	if !p.bajada.activa {
		return
	}
	d, alto := p.loQueSeDesplaza()
	if d == nil || p.hayAlgoDelante() || diferentes(d.Offset.Y, p.bajada.y) {
		p.pararBajada()
		p.Recomponer()
		return
	}
	baja := velocidadesDeBajada[p.bajada.cual] * dt
	tope := alto - d.Size().Height
	p.bajada.y = min(d.Offset.Y+baja, max(tope, 0))
	p.mover(baja)
	if d.Offset.Y >= tope {
		p.pararBajada()
		p.Recomponer()
	}
}

func diferentes(a, b float32) bool { return a-b > 0.5 || b-a > 0.5 }

func (p *Pantalla) pararBajada() {
	if p.bajada.activa {
		close(p.bajada.parar)
	}
	p.bajada = bajada{}
}

// hayAlgoDelante es si hay un diálogo, un menú o el cajón encima del documento.
func (p *Pantalla) hayAlgoDelante() bool {
	c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz)
	return c != nil && c.Overlays().Top() != nil
}

// franjaBajada son los mandos mientras baja sola: más despacio, más deprisa y parar.
func (p *Pantalla) franjaBajada() fyne.CanvasObject {
	if !p.bajada.activa {
		return nil
	}
	mover := func(icono iconos.Icono, clave string, paso int) fyne.CanvasObject {
		b := p.mandoDeFranja(icono, clave, func() {
			p.bajada.cual = min(max(p.bajada.cual+paso, 0), len(velocidadesDeBajada)-1)
			p.Recomponer()
		})
		sig := p.bajada.cual + paso
		b.Inerte = sig < 0 || sig >= len(velocidadesDeBajada)
		return p.barra.conPista(b)
	}
	return p.franjaDeMandos(p.t("pdf.autoscroll"),
		mover(iconos.Menos, "pdf.autoscroll.slower", -1), mover(iconos.Mas, "pdf.autoscroll.faster", 1),
		p.barra.conPista(p.mandoDeFranja(iconos.Cerrar, "pdf.autoscroll.stop", func() { p.pararBajada(); p.Recomponer() })))
}

// ---- Las franjas de los mandos ----

// franjasDeVista son las de lo que está en marcha: la lectura, la bajada, el recorte que
// se dibuja y, en una ventana estrecha, los hallazgos.
func (p *Pantalla) franjasDeVista() []fyne.CanvasObject {
	return []fyne.CanvasObject{p.franjaLectura(), p.franjaBajada(), p.franjaCorte(), p.franjaHallazgos(), p.franjaTintas(), p.franjaArticulos()}
}

// conMandos dice si hay alguna: su alto depende del ancho de la ventana.
func (p *Pantalla) conMandos() bool {
	return p.bajada.activa || p.lee.EnMarcha() || p.cortando || p.halla.hay() || p.tintas() != nil || p.articulos.activo()
}

// mandoDeFranja es un botón de icono de una franja: `h-8 w-8` con el glifo de 16.
func (p *Pantalla) mandoDeFranja(icono iconos.Icono, clave string, f func()) *ui.BotonIcono {
	b := botonBarra(icono, p.t(clave), ui.LadoIconoLG, iconos.TallaSM, f)
	b.FondoEncima = "selected"
	return b
}

// franjaDeMandos es una franja neutra con sus mandos. Si no caben junto al texto van
// debajo, en las filas que hagan falta.
func (p *Pantalla) franjaDeMandos(texto string, mandos ...fyne.CanvasObject) fyne.CanvasObject {
	return p.franjaQueEnvuelve("bg-subtle", "text", texto, "", mandos...)
}

func (p *Pantalla) franjaQueEnvuelve(fondo, tinta, texto, nota string, mandos ...fyne.CanvasObject) fyne.CanvasObject {
	f := nuevaFranja(fondo, tinta, texto, p.anchoVentana, mandos...)
	f.nota, f.entreAcciones = nota, tema.Espacio(1.5)
	if _, juntas, _ := f.reparto(p.anchoVentana()); !juntas {
		caben := max(p.anchoVentana()-2*franjaPX, 0)
		f.acciones = []fyne.CanvasObject{container.New(&filaQueEnvuelve{hueco: tema.Espacio(1.5), huecoY: tema.Espacio(1), ancho: caben}, mandos...)}
	}
	return f
}

// escapeDeVista es lo que Escape, y «atrás» en el móvil, cierra de la vista antes que nada.
func (p *Pantalla) escapeDeVista() bool {
	switch {
	case p.soloLaHoja:
		p.soloLaHoja = false
	case p.bajada.activa:
		p.pararBajada()
	case p.barra.Herramienta == Ampliar:
		p.barra.Herramienta = Mano
	case p.barra.Herramienta == Calibrar:
		p.salirDeCalibracion()
		return true
	case p.cortando:
		p.dejarDeCortar()
	case p.articulos.sigue != nil:
		p.dejarArticulo()
	default:
		return false
	}
	p.Recomponer()
	return true
}
