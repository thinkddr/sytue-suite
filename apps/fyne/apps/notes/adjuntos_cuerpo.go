// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"context"
	"image"
	_ "image/gif"  // las imágenes de una nota: GIF,
	_ "image/jpeg" // JPEG,
	_ "image/png"  // PNG
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	_ "golang.org/x/image/webp" // y WebP, las cuatro que deja el saneador
	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/miniatura"
)

// IMÁGENES Y FICHEROS DENTRO DEL TEXTO de una nota. Se guardan como los demás adjuntos
// —en `data.attachments`, como URL de datos (adjuntos.go)— y el cuerpo los nombra por su
// `id` con el esquema `adjunto:`, que es lo único que el saneador del servicio deja en un
// `src` o en un `href` además de las direcciones web:
//
//	imagen   <img src="adjunto:1732540000000-ab12cd" alt="plano.png">
//	fichero  <a href="adjunto:1732540000000-ab12cd" …>informe.pdf</a>
//
// Así la imagen no viaja dos veces (en el cuerpo y en `data`), un cuaderno cifrado la
// sella con el resto de `data`, y una nota pública no puede hacer que otro navegador pida
// nada a ningún sitio: `adjunto:` no es una dirección (ver `apps/nucleo/notes/model/html.go`).
//
// Pulsar un fichero lo descarga; una imagen se pinta con la imagen del adjunto, y si el
// adjunto ya no está, con el hueco de una imagen rota.

// EsquemaAdjunto es el prefijo de un `src` o un `href` que nombra un adjunto de la nota.
const EsquemaAdjunto = "adjunto:"

// reIDAdjunto es la forma de un id de adjunto: la de `leerAdjunto` y la de la web
// (`Date.now()-aleatorio`), y nada que pueda salirse de una URL.
var reIDAdjunto = expresion.Perezosa(`^[A-Za-z0-9_-]{1,64}$`)

// IDDeAdjunto es el id del adjunto que nombra un `src` o un `href` (`adjunto:ID`).
func IDDeAdjunto(ref string) (string, bool) {
	id, ok := strings.CutPrefix(ref, EsquemaAdjunto)
	return id, ok && reIDAdjunto.MatchString(id)
}

// TiposImagenEnLinea son los tipos de imagen que se pintan dentro del texto: los que el
// navegador y Fyne leen sin más (un HEIC o un TIFF van como fichero).
var TiposImagenEnLinea = []string{"image/png", "image/jpeg", "image/gif", "image/webp"}

// esImagenEnLinea dice si un adjunto se pone como imagen y no como fichero.
func esImagenEnLinea(a Adjunto) bool { return slices.Contains(TiposImagenEnLinea, a.Type) }

// InsertarAdjunto pone en el cursor un adjunto ya guardado en la nota: la imagen dentro
// del texto, o el enlace al fichero con su nombre y un espacio para seguir escribiendo
// fuera de él (como `escribirEnlace`). Un paso de deshacer.
func (e *EditorNota) InsertarAdjunto(a Adjunto) {
	if !reIDAdjunto.MatchString(a.ID) {
		return
	}
	a0, b0 := e.seleccion()
	if !esImagenEnLinea(a) {
		e.hacer(func() {
			if a0 != b0 {
				e.cur = e.doc.Borrar(a0, b0)
			}
			e.escribirEnlace(EsquemaAdjunto+a.ID, a.Name)
		})
		return
	}
	e.hacer(func() {
		if a0 != b0 {
			e.cur = e.doc.Borrar(a0, b0)
		}
		im := Tramo{Imagen: []html.Attribute{{Key: "src", Val: EsquemaAdjunto + a.ID}, {Key: "alt", Val: a.Name}}}
		e.cur = e.doc.InsertarDocumento(e.cur, &Documento{Bloques: []Bloque{{Tipo: Parrafo, Tramos: []Tramo{im}}}})
		e.ancla = e.cur
	})
}

// imagenesDeAdjuntos da la imagen de un `src="adjunto:ID"` sacada de los adjuntos que
// diga `lista` (los de la nota AHORA: uno recién puesto se ve en seguida). Se pide una vez
// (fotos.go); lo que no es un adjunto, o no se puede leer, no tiene imagen.
func imagenesDeAdjuntos(lista func() []Adjunto) func(src string) image.Image {
	var mu sync.Mutex
	// Por lo que lleva dentro y no solo por su id: un dibujo se puede cambiar (dibujo.go).
	type hecha struct {
		datos string
		im    image.Image
	}
	hechas := map[string]hecha{}
	return func(src string) image.Image {
		id, ok := IDDeAdjunto(src)
		if !ok {
			return nil
		}
		mu.Lock()
		defer mu.Unlock()
		as := lista()
		i := slices.IndexFunc(as, func(a Adjunto) bool { return a.ID == id })
		if i < 0 {
			// Todavía no está (se acaba de poner y la nota aún no ha vuelto con él): no se
			// apunta, para que se vea en cuanto llegue. Uno que se ha ido se sigue viendo.
			return hechas[id].im
		}
		if h, ok := hechas[id]; ok && h.datos == as[i].DataURL {
			return h.im
		}
		var im image.Image
		if esImagenEnLinea(as[i]) {
			if f := fotoDe(as[i]); f != nil {
				im = f
			}
		}
		hechas[id] = hecha{as[i].DataURL, im}
		return im
	}
}

// adjuntarEnCuerpo es «Imagen…» y «Archivo…» del menú «+» y de «/»: el selector del
// sistema (solo imágenes, en el primero), los ficheros a los adjuntos de la nota y, ya
// guardados, cada uno en el cursor del editor.
func (p *Pantalla) adjuntarEnCuerpo(id string, ed *EditorNota, imagen bool) {
	p.iniciar(func() {
		elegir := ficheros.Elegir
		if imagen {
			elegir = func() ([]string, error) { return ficheros.ElegirImagenes(p.tr.T("editor.image", nil)) }
		}
		rutas, err := elegir()
		if err != nil || len(rutas) == 0 {
			return // cancelar el selector no es un error
		}
		if nuevos := p.leerLosQueCaben(id, rutas, imagen); len(nuevos) > 0 {
			p.ponerEnCuerpo(id, ed, nuevos)
		}
	})
}

// imagenParaElTexto prepara una foto elegida para verse en el texto, si le hace falta: la HEIC de
// un iPhone, que ni el navegador ni el saneador tienen por imagen, pasa a JPEG; y cuando las
// elegidas no caben todas como están (`apretado`), la que pesa se reduce a lo que `queda` en los
// datos de la nota: la de cualquier cámara pasa de los 5 MB. false: va como está, si cabe. Un GIF
// siempre: reducido se quedaría quieto. Fuera del hilo de la interfaz.
func imagenParaElTexto(ctx context.Context, ruta string, apretado bool, queda int64) (Adjunto, bool) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return Adjunto{}, false
	}
	cfg, formato, err := miniatura.Cabecera(datos)
	if err != nil || !miniatura.Cabe(cfg) || formato == "gif" {
		return Adjunto{}, false
	}
	if slices.Contains(formatosWeb, formato) && (!apretado || len(datos) <= imagenTalCual && ocupaAdjunto(int64(len(datos))) <= queda) {
		return Adjunto{}, false
	}
	a, err := adjuntoReducido(ctx, filepath.Base(ruta), datos, formato, cabenEn(queda), time.Now())
	return a, err == nil
}

// cabenEn son los bytes de un fichero que caben en `queda` letras de los datos de una nota: lo
// contrario de ocupaAdjunto.
func cabenEn(queda int64) int { return int(max(queda-ocupaAdjunto(0), 0) / 4 * 3) }

// ponerEnCuerpo guarda los adjuntos nuevos en la nota y, guardados, pone cada uno en el
// cursor del editor. Fuera del hilo de la interfaz.
func (p *Pantalla) ponerEnCuerpo(id string, ed *EditorNota, nuevos []Adjunto) {
	if p.cambiarAdjuntos(id, func(as []Adjunto) []Adjunto { return append(as, nuevos...) }) != nil {
		return
	}
	p.enHilo(func() {
		for _, a := range nuevos {
			ed.InsertarAdjunto(a)
		}
		ed.reenfocar()
	})
}

// pegarImagenEnCuerpo es pegar una captura en el texto (EditorNota.AlPegarImagen): la
// imagen del portapapeles, en PNG, va a los adjuntos de la nota como «Imagen…» y,
// guardada, al cursor. Sin imagen (o en el teléfono, donde no se lee) no pasa nada; una
// que no cabe en la nota va reducida, y si ni así, se dice, como un fichero demasiado grande.
func (p *Pantalla) pegarImagenEnCuerpo(id string, ed *EditorNota) {
	leer := p.imagenDelPortapapeles
	if leer == nil {
		leer = portapapeles.ImagenPNG
	}
	p.iniciar(func() {
		ctx, cancel := p.ctx()
		defer cancel()
		b, err := leer(ctx)
		if err != nil || len(b) == 0 {
			return
		}
		a := nuevoAdjunto(p.tr.T("editor.image", nil)+".png", "image/png", b, time.Now())
		if queda := MaxDatosNota - p.ocupaNota(id); ocupaAdjunto(a.Size) > queda {
			if a, err = adjuntoReducido(ctx, a.Name, b, "png", cabenEn(queda), time.Now()); err != nil {
				p.avisar(ui.AvisoPeligro, p.tr.T("editor.attachTooLarge", nil), "")
				return
			}
		}
		p.ponerEnCuerpo(id, ed, []Adjunto{a})
	})
}

// adjuntoDeEnlace es el adjunto que nombra un enlace `adjunto:ID`, buscado en las notas
// cargadas (un id es único: la hora en milisegundos y seis letras al azar).
func (p *Pantalla) adjuntoDeEnlace(href string) (Adjunto, bool) {
	id, ok := IDDeAdjunto(href)
	if !ok {
		return Adjunto{}, false
	}
	for _, n := range p.notas {
		if i := slices.IndexFunc(n.Adjuntos, func(a Adjunto) bool { return a.ID == id }); i >= 0 {
			return n.Adjuntos[i], true
		}
	}
	return Adjunto{}, false
}
