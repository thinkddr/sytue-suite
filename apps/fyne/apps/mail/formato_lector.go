// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"cmp"
	"context"
	"fmt"
	"image"
	_ "image/gif"  // las imágenes de los correos
	_ "image/jpeg" // las imágenes de los correos
	_ "image/png"  // las imágenes de los correos
	"net/url"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	_ "github.com/gen2brain/avif" // imágenes AVIF, como la vista previa de Drive
	_ "golang.org/x/image/bmp"    // imágenes BMP incrustadas o remotas
	_ "golang.org/x/image/webp"   // imágenes WebP de boletines modernos
	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/fyne/apps/notes"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/miniatura"
)

// # El lector con formato (M-16) y las invitaciones (M-17)
//
// Son ADICIONES que solo enciende quien las pide (Sytue Office, `ConFormato` y
// `ConInvitaciones`); sin ellas la tarjeta es la de siempre, en texto.
//
// Con formato, el HTML del correo pasa por el saneador de la web (`SanearHTML`: lista
// blanca de etiquetas y estilos, enlaces solo http(s)/mailto, imágenes solo `https:` y
// `cid:`) y se pinta con la prosa de Notepads (`notes.LeerCorreo` y `notes.Prosa`), con las
// cajas, las tablas y los colores del correo. Las imágenes `cid:` salen de las partes del
// propio mensaje; las REMOTAS están bloqueadas por defecto (`reader.remoteContentBlocked`)
// y se cargan por mensaje («Mostrar imágenes») o para siempre por remitente. Si el
// correo trae además su propia parte de texto, «Ver como texto sin formato» cambia la
// maqueta por ese texto y «Ver con formato» la devuelve (`conmutaPlano`, en tarjeta.go).
//
// Con invitaciones, un correo con su `text/calendar` lleva encima del cuerpo la tarjeta
// de `InvitacionCalendario.tsx`: qué, cuándo, dónde, quién convoca, y Sí/Quizá/No.

// ImagenesRemotas es lo que el servicio sabe hacer con las imágenes remotas de un
// correo. Va aparte de Servicio: sin él, las remotas no se cargan nunca.
type ImagenesRemotas interface {
	ImagenRemota(ctx context.Context, direccion string) ([]byte, error)
	RemitenteConfiado(ctx context.Context, direccion string) bool
	ConfiarRemitente(ctx context.Context, direccion string) error
}

// RemitentesDeConfianza son los remitentes cuyas imágenes se enseñan siempre, para verlos y
// quitarlos desde Ajustes. Va aparte de ImagenesRemotas: quien solo sabe confiar, la fila
// no sale.
type RemitentesDeConfianza interface {
	Confiados() []string
	DejarDeConfiar(direccion string) error
}

// ResumenInvitacion es lo que la tarjeta enseña de una invitación.
type ResumenInvitacion struct {
	Resumen, Lugar, Organizador, NombreOrganizador string
	Inicio, Fin                                    time.Time
	TodoElDia, Contestable                         bool
}

// Invitaciones lee y contesta la invitación de un mensaje. Respuesta es el PARTSTAT
// (`ACCEPTED`, `TENTATIVE`, `DECLINED`); enviada, que el REPLY salió a quien organiza.
type Invitaciones interface {
	LeerInvitacion(ctx context.Context, id string) (ResumenInvitacion, bool, error)
	ContestarInvitacion(ctx context.Context, id, respuesta string) (enviada bool, err error)
}

// Las respuestas de la tarjeta, en su orden, con sus textos.
var respuestasInvitacion = []struct{ partstat, rotulo, hecho string }{
	{"ACCEPTED", "reader.invite.yes", "reader.invite.accepted"},
	{"TENTATIVE", "reader.invite.maybe", "reader.invite.tentative"},
	{"DECLINED", "reader.invite.no", "reader.invite.declined"},
}

// estadoFormato es lo que el Buzón guarda para el lector con formato.
type estadoFormato struct {
	remotas     ImagenesRemotas        // proveedor explícito (opcional); si es nil se consulta `b.S.(ImagenesRemotas)`
	verMensaje  map[string]bool        // mensajes cuyas imágenes remotas se ven
	confiados   map[string]bool        // remitente → se ven siempre (lo sabido hasta ahora)
	preguntados map[string]bool        // remitentes por los que ya se preguntó
	imagenes    map[string]image.Image // src (o id+cid) → imagen
	pedidas     map[string]bool
	fallidas    map[string]bool // URLs remotas que fallaron: no se reintentan en cada Layout
	// invitaciones son las leídas, por mensaje (nil: no trae); contestadas, lo elegido.
	invitaciones map[string]*ResumenInvitacion
	contestadas  map[string]string
	sinAviso     map[string]bool
	contestando  string
}

func (b *Buzon) proveedorImagenesRemotas() ImagenesRemotas {
	if b.fmto != nil && b.fmto.remotas != nil {
		return b.fmto.remotas
	}
	if ri, ok := b.S.(ImagenesRemotas); ok {
		return ri
	}
	return nil
}

// confianza es quien sabe leer y quitar los remitentes de confianza; nil, nadie.
func (b *Buzon) confianza() RemitentesDeConfianza {
	c, _ := b.proveedorImagenesRemotas().(RemitentesDeConfianza)
	return c
}

// olvidarConfiado quita de lo sabido en esta ventana a quien ha dejado de ser de confianza:
// sin ello, sus imágenes seguían saliendo hasta cerrar la app.
func (b *Buzon) olvidarConfiado(direccion string) {
	f, d := b.formato(), strings.ToLower(strings.TrimSpace(direccion))
	delete(f.confiados, d)
	delete(f.preguntados, d)
	b.P.Lector.VersionImagenes++
	b.P.Lector.Refresh()
}

// ConFormato enciende el lector con formato. Sin él, la tarjeta es de texto.
//
// «Mostrar imágenes» solo se ofrece si el servicio (o `ConImagenesRemotas`) sabe
// traerlas: sin ello, el botón quitaba el aviso y no llegaba ninguna. El aviso de que
// están bloqueadas sale igual.
func (b *Buzon) ConFormato() *Buzon {
	b.formato()
	l := b.P.Lector
	l.Imagen = b.imagenDe
	if b.proveedorImagenesRemotas() != nil {
		b.engancharImagenes()
	}
	return b
}

func (b *Buzon) engancharImagenes() {
	l := b.P.Lector
	l.ImagenesVisibles, l.AlVerImagenes, l.Confiable = b.imagenesVisibles, b.verImagenes, b.remitenteConfiable
}

// ConImagenesRemotas engancha el proveedor de imágenes remotas del lector con formato
// sin envolver `b.S` (así el servicio conserva todas sus interfaces opcionales).
func (b *Buzon) ConImagenesRemotas(r ImagenesRemotas) *Buzon {
	b.formato().remotas = r
	if r != nil && b.P.Lector.Imagen != nil {
		b.engancharImagenes()
	}
	return b
}

// ConInvitaciones engancha las invitaciones del lector.
func (b *Buzon) ConInvitaciones(i Invitaciones) *Buzon {
	b.formato()
	b.Invitaciones = i
	l := b.P.Lector
	l.Invitacion, l.AlContestar = b.invitacionDe, b.contestar
	return b
}

func (b *Buzon) formato() *estadoFormato {
	if b.fmto == nil {
		b.fmto = &estadoFormato{
			verMensaje: map[string]bool{}, confiados: map[string]bool{}, preguntados: map[string]bool{},
			imagenes: map[string]image.Image{}, pedidas: map[string]bool{}, fallidas: map[string]bool{},
			invitaciones: map[string]*ResumenInvitacion{}, contestadas: map[string]string{}, sinAviso: map[string]bool{},
		}
	}
	return b.fmto
}

// conFormatoCuerpo completa el cuerpo recién leído con su HTML saneado, si el lector
// pinta formato, y pide su invitación si la trae.
func (b *Buzon) conFormatoCuerpo(id string, c Cuerpo, htmlOriginal string) Cuerpo {
	if b.P.Lector.Imagen != nil && strings.TrimSpace(htmlOriginal) != "" {
		if saneado := SanearHTMLLectura(htmlOriginal); tieneContenidoVisibleHTML(saneado) {
			c.HTML, c.original, c.medios = saneado, htmlOriginal, mediosDe(htmlOriginal)
		}
	}
	if b.Invitaciones != nil && !esExterno(id) { // lo de una cuenta externa no es de este buzón
		for _, a := range c.Adjuntos {
			if t := strings.ToLower(a.Tipo); t == "text/calendar" || t == "application/ics" {
				b.pedirInvitacion(id)
				break
			}
		}
	}
	return c
}

// maquetaPropia y reQueNoche son MAQUETA_PROPIA y SOPORTA_TEMA_OSCURO de MessageReader.tsx: si
// el correo trae sus colores, que están pensados para un papel blanco, y si trae los suyos de
// noche.
var maquetaPropia = expresion.Perezosa(`(?i)<(?:table|body)\b|bgcolor\s*=|(?:background|color)\s*:`)

// tal es el HTML como vino: el que se pinta, y en el que se mira si una parte ya se ve dentro.
func (c Cuerpo) tal() string { return cmp.Or(c.original, c.HTML) }

// documento es el cuerpo con formato, con sus cajas, para leerlo en ese medio; y las imágenes
// remotas que lleva ahí, que no siempre son las de papel: una `@media` esconde y enseña.
func (c Cuerpo) documento(medio medioLectura) (d *notes.Documento, remotas []string) {
	h := c.tal()
	saneado := sanearParaPantalla(h, medio)
	return notes.LeerCorreo(saneado, notes.OpcionesCorreo{
		ColoresPropios: maquetaPropia.MatchString(h), TemaOscuro: reQueNoche.MatchString(h),
	}), RemotasDe(saneado)
}

func remitente(m Mensaje) string {
	if len(m.De) == 0 {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(m.De[0].Correo))
}

// remitenteConfiable es el de confianzaImagenes.ts: en spam o con la autenticación en contra,
// el `From` es justo lo que no se cree. Ahí la confianza ni se ofrece ni se aplica: confiar en
// «boletin@tienda.eu» no le abre las imágenes a quien lo suplanta.
func (b *Buzon) remitenteConfiable(m Mensaje) bool {
	return strings.Contains(remitente(m), "@") && !b.enSpam() && m.Autenticacion.Resumen() != RemitenteDudoso
}

func (b *Buzon) imagenesVisibles(m Mensaje) bool {
	f := b.formato()
	if f.verMensaje[m.ID] {
		return true
	}
	if !b.remitenteConfiable(m) {
		return false
	}
	d := remitente(m)
	if ri := b.proveedorImagenesRemotas(); ri != nil && !f.preguntados[d] {
		f.preguntados[d] = true
		pedir(b, func(ctx context.Context) (bool, error) { return ri.RemitenteConfiado(ctx, d), nil }, func(si bool, _ error) {
			if si {
				f.confiados[d] = true
				b.P.Lector.VersionImagenes++
				b.P.Lector.Refresh()
			}
		})
	}
	return f.confiados[d]
}

// verImagenes enseña las de este mensaje o, con siempre, las de su remitente: se apunta al
// momento y, si no se puede guardar, se quita y se dice.
func (b *Buzon) verImagenes(m Mensaje, siempre bool) {
	f := b.formato()
	clear(f.fallidas)
	repintar := func() {
		b.P.Lector.VersionImagenes++
		b.P.Lector.Refresh()
	}
	ri := b.proveedorImagenesRemotas()
	if !siempre || ri == nil || !b.remitenteConfiable(m) {
		f.verMensaje[m.ID] = true
		repintar()
		return
	}
	d := remitente(m)
	f.confiados[d] = true
	repintar()
	pedir(b, func(ctx context.Context) (struct{}, error) { return struct{}{}, ri.ConfiarRemitente(ctx, d) }, func(_ struct{}, err error) {
		if err != nil {
			delete(f.confiados, d)
			repintar()
			b.avisarFallo(err, "error.trustedSender", nil)
			return
		}
		b.avisar(ui.AvisoExito, "reader.trustedSenderAdded", i18n.Vars{"address": d})
	})
}

// cidDe es el `Content-ID` que cita un `src` «cid:…».
func cidDe(src string) string {
	cid := strings.Trim(src[len("cid:"):], "<>")
	if dec, err := url.PathUnescape(cid); err == nil {
		cid = dec
	}
	return cid
}

// parteCID son los bytes de la parte que cita un `src` «cid:…»; nil si el mensaje no la trae.
func parteCID(partes []eml.Adjunto, src string) []byte {
	cid := cidDe(src)
	for _, a := range partes {
		if strings.EqualFold(strings.Trim(a.CID, "<>"), cid) {
			return a.Datos
		}
	}
	return nil
}

// imagenDe da la imagen de un `src` del cuerpo de m: una de sus partes, por número
// (srcDeParte) o por `cid:`, una
// `data:` incrustada rasterizada o una remota ya bajada (remotas: si se ven). Lo que
// falta se pide y repinta al llegar.
func (b *Buzon) imagenDe(m Mensaje, src string, remotas bool) image.Image {
	f := b.formato()
	srcTrim := strings.TrimSpace(src)
	lower := strings.ToLower(srcTrim)
	switch adjuntos := b.cuerpos[m.ID].Adjuntos; {
	case strings.HasPrefix(srcTrim, prefijoParte):
		return f.incrustada(m.ID+"\x00"+srcTrim, func() []byte {
			i, err := strconv.Atoi(strings.TrimPrefix(srcTrim, prefijoParte))
			if err != nil || i < 0 || i >= len(adjuntos) {
				return nil
			}
			return adjuntos[i].Datos
		})
	case strings.HasPrefix(lower, "cid:"):
		return f.incrustada(m.ID+"\x00"+strings.ToLower(cidDe(srcTrim)), func() []byte { return parteCID(adjuntos, srcTrim) })
	case strings.HasPrefix(lower, "data:image/svg+xml"):
		return f.vectorial(srcTrim)
	case strings.HasPrefix(lower, "data:"):
		return f.incrustada(m.ID+"\x00"+srcTrim, func() []byte {
			datos, _ := imagenDeDatosLectura(srcTrim)
			return datos
		})
	}
	if !remotas || !strings.HasPrefix(lower, "https://") {
		return nil
	}
	if im, ya := f.imagenes[srcTrim]; ya {
		return im
	}
	ri := b.proveedorImagenesRemotas()
	if ri == nil || f.pedidas[srcTrim] || f.fallidas[srcTrim] {
		return nil
	}
	f.pedidas[srcTrim] = true
	pedir(b, func(ctx context.Context) (image.Image, error) {
		datos, err := ri.ImagenRemota(ctx, srcTrim)
		if err != nil {
			return nil, err
		}
		return miniatura.Decodificar(datos)
	}, func(im image.Image, err error) {
		delete(f.pedidas, srcTrim)
		if err == nil && im != nil {
			f.imagenes[srcTrim] = im
			b.P.Lector.VersionImagenes++
			b.P.Lector.Refresh()
		} else {
			f.fallidas[srcTrim] = true
		}
	})
	return nil
}

// incrustada da una imagen que viene en el propio mensaje, leyéndola solo la primera vez; nil si
// no está o no se entiende.
func (f *estadoFormato) incrustada(clave string, datos func() []byte) image.Image {
	im, ya := f.imagenes[clave]
	if !ya {
		if d := datos(); d != nil {
			im, _ = miniatura.Decodificar(d) // no descomprime la que no cabría en memoria
		}
		f.imagenes[clave] = im
	}
	return im
}

// vectorial da un SVG de una `data:`, leyéndolo solo la primera vez.
func (f *estadoFormato) vectorial(src string) image.Image {
	im, ya := f.imagenes[src]
	if !ya {
		if datos, enLinea, ok := svgDeDatos(src); ok {
			if svg, ok := notes.LeerSVG(datos, enLinea); ok {
				im = svg
			}
		}
		f.imagenes[src] = im
	}
	return im
}

// RemotasDe son las imágenes `https:` que cita un HTML (ya saneado): las suyas y las de sus fondos.
func RemotasDe(h string) []string {
	var out []string
	z := html.NewTokenizer(strings.NewReader(h))
	for {
		switch z.Next() {
		case html.ErrorToken:
			return out
		case html.StartTagToken, html.SelfClosingTagToken:
			t := z.Token()
			for _, a := range t.Attr {
				switch {
				case a.Key == "style":
					out = append(out, remotasDeEstilo(a.Val)...)
				case a.Key == "src" && t.Data == "img" && esRemota(a.Val):
					out = append(out, strings.TrimSpace(a.Val))
				}
			}
		default:
			// El texto, los cierres, los comentarios y el doctype no traen imágenes.
		}
	}
}

func (b *Buzon) pedirInvitacion(id string) {
	f := b.formato()
	if _, ya := f.invitaciones[id]; ya {
		return
	}
	f.invitaciones[id] = nil
	pedir(b, func(ctx context.Context) (*ResumenInvitacion, error) {
		r, ok, err := b.Invitaciones.LeerInvitacion(ctx, id)
		if err != nil || !ok {
			return nil, err
		}
		return &r, nil
	}, func(r *ResumenInvitacion, err error) {
		if err != nil {
			delete(f.invitaciones, id) // se vuelve a pedir al releer el mensaje
		}
		if r != nil {
			f.invitaciones[id] = r
			b.P.Lector.Refresh()
		}
	})
}

// invitacionDe es lo que la tarjeta de m enseña de su invitación: el resumen, la
// respuesta elegida, si falló el aviso y la que está en camino.
//
// En spam no hay: ahí no se ofrece actuar sobre lo que mande quien sea.
func (b *Buzon) invitacionDe(m Mensaje) (inv *ResumenInvitacion, elegida string, sinAviso bool, enCamino string) {
	if b.enSpam() {
		return nil, "", false, ""
	}
	f := b.formato()
	return f.invitaciones[m.ID], f.contestadas[m.ID], f.sinAviso[m.ID], f.contestando
}

func (b *Buzon) contestar(m Mensaje, respuesta string) {
	f := b.formato()
	if f.contestando != "" || f.contestadas[m.ID] == respuesta || b.Invitaciones == nil {
		return
	}
	f.contestando = respuesta
	b.P.Lector.Refresh()
	pedir(b, func(ctx context.Context) (bool, error) {
		return b.Invitaciones.ContestarInvitacion(ctx, m.ID, respuesta)
	}, func(enviada bool, err error) {
		f.contestando = ""
		if err != nil {
			b.avisar(ui.AvisoPeligro, "reader.invite.failed", nil)
		} else {
			f.contestadas[m.ID], f.sinAviso[m.ID] = respuesta, !enviada
		}
		b.P.Lector.Refresh()
	})
}

// ---- La tarjeta ----

// formatoTarjeta es el cuerpo con formato de una tarjeta, ya montado.
type formatoTarjeta struct {
	clave        string
	prosa        *notes.Prosa
	remotas      bool // hay imágenes remotas y están bloqueadas
	ancho, alto  float32
	ver, siempre *ui.Boton
	invitacion   fyne.CanvasObject
	respuestas   *fyne.Container // la pregunta con Sí/Quizá/No, dentro de la invitación
}

// conFormato es el cuerpo con formato de la tarjeta, o nil si se pinta en texto.
func (t *TarjetaMensaje) conFormato() *formatoTarjeta {
	l := t.L
	if !t.Expandida || l == nil {
		return nil
	}
	c, ya := l.cuerpoDe(t.Mensaje.ID)
	var inv *ResumenInvitacion
	var elegida, enCamino string
	var sinAviso bool
	if l.Invitacion != nil {
		inv, elegida, sinAviso, enCamino = l.Invitacion(t.Mensaje)
	}
	// Con «Ver como texto sin formato» la maqueta no se monta: se pinta el texto, como
	// en el lector de siempre (y la invitación, si la hay, sigue encima).
	conHTML := ya && c.HTML != "" && l.Imagen != nil && (!t.plano || !t.conmutaPlano())
	if !conHTML && inv == nil {
		return nil
	}
	visibles := l.ImagenesVisibles != nil && l.ImagenesVisibles(t.Mensaje)
	medio := medioLectura{ancho: t.anchoUtilCuerpo(t.anchoMedido), oscuro: tema.De(fyne.CurrentApp().Settings().ThemeVariant()) == tema.Oscuro}
	clave := fmt.Sprint(len(c.HTML), conHTML, visibles, l.VersionImagenes, inv != nil, elegida, sinAviso, enCamino, l.Tamano, medio.respuestas(c.medios))
	if t.fmtc != nil && t.fmtc.clave == clave {
		return t.fmtc
	}
	f := &formatoTarjeta{clave: clave}
	if conHTML {
		t.montarProsa(f, c, visibles, medio)
	}
	if inv != nil {
		f.invitacion, f.respuestas = t.tarjetaInvitacion(inv, elegida, sinAviso, enCamino)
	}
	t.fmtc = f
	return f
}

// montarProsa pone en f el cuerpo HTML, y el aviso de las imágenes si están bloqueadas.
func (t *TarjetaMensaje) montarProsa(f *formatoTarjeta, c Cuerpo, visibles bool, medio medioLectura) {
	l := t.L
	m := t.Mensaje
	d, remotas := c.documento(medio)
	d.Imagenes = func(src string) image.Image { return l.Imagen(m, src, visibles) }
	f.prosa = notes.NuevaProsa(d)
	if e := t.escala(); e != 1 {
		f.prosa.Letra = &notes.Letra{Escalon: tema.TextoBase, Tinta: "text", Factor: e}
	}
	// La rueda vertical sobre un `<pre>` que se desplaza de lado es del hilo.
	f.prosa.Pagina = l.pagina
	f.prosa.AlEnlace = func(h string) {
		if l.AlAbrirEnlace != nil {
			l.AlAbrirEnlace(h)
		}
	}
	f.prosa.AlPasarEnlace = l.verDestino
	t.prepararElector(f.prosa.Elegible())
	f.prosa.Enlaces = t.enlacesConTeclado(func() float32 { return f.prosa.Position().Y })
	// El saneado ya ha quitado los píxeles de seguimiento: si no hay más que eso, se
	// avisa igual, pero sin un «Mostrar imágenes» que no enseñaría ninguna.
	hay := len(remotas) > 0
	f.remotas = !visibles && (hay || c.Rastreadores > 0)
	if f.remotas && hay && l.AlVerImagenes != nil {
		f.ver = ui.NuevoBoton(l.T.T("reader.remoteContentShow", nil), func() { l.AlVerImagenes(m, false) }).Con(ui.Secundario, ui.TallaSM)
		if !l.SoloLectura && l.Confiable != nil && l.Confiable(m) {
			f.siempre = ui.NuevoBoton(l.T.T("reader.remoteContentAlways", nil), func() { l.AlVerImagenes(m, true) }).Con(ui.Fantasma, ui.TallaSM)
			// El rótulo no repite la dirección, que está en la cabecera; al oírlo, sí.
			f.siempre.Rotulo = l.T.T("reader.remoteContentAlwaysFor", i18n.Vars{"address": remitente(m)})
		}
	}
}

// altoProsa es el alto del cuerpo con formato a ese ancho (se recuerda el último).
func (f *formatoTarjeta) altoProsa(ancho float32) float32 {
	if f.prosa == nil {
		return 0
	}
	if f.ancho != ancho {
		f.ancho, f.alto = ancho, f.prosa.AltoPara(ancho)
	}
	return f.alto
}

// altoBotonesImagenes es la fila de «Mostrar imágenes» bajo el aviso, o las dos si no
// caben juntos (`flex-wrap gap-2`).
func (f *formatoTarjeta) altoBotonesImagenes(util float32) float32 {
	if f.ver == nil {
		return 0
	}
	alto := altoBotonCita() + bajoAviso
	if f.imagenesEnDos(util) {
		alto += altoBotonCita() + tema.Espacio(2)
	}
	return alto
}

func (f *formatoTarjeta) imagenesEnDos(util float32) bool {
	return f.siempre != nil && f.ver.MinSize().Width+tema.Espacio(2)+f.siempre.MinSize().Width > util
}

// altoTarjetaInvitacion es el alto de la invitación a ese ancho: la fecha larga se
// reparte y las respuestas parten de línea.
func (f *formatoTarjeta) altoTarjetaInvitacion(util float32) float32 {
	if f.respuestas != nil {
		f.respuestas.Layout = ui.Flujo{Hueco: tema.Espacio(2), Ancho: util - 2*margenInvitacion}
	}
	return ui.AltoA(f.invitacion, util)
}

func (f *formatoTarjeta) altoInvitacion(util float32) float32 {
	if f.invitacion == nil {
		return 0
	}
	return f.altoTarjetaInvitacion(util) + bajoAviso
}

// medidaFormato es medidaCuerpo para el cuerpo con formato: el aviso de las imágenes
// bloqueadas con sus botones, la invitación y la prosa.
func (t *TarjetaMensaje) medidaFormato(f *formatoTarjeta, util float32) (aviso []string, alto float32) {
	if f.remotas {
		texto := t.L.T.T("reader.remoteContentBlocked", nil)
		// Cuántas de las que no se han cargado solo sirven para saber cuándo se abrió.
		if c, _ := t.L.cuerpoDe(t.Mensaje.ID); c.Rastreadores > 0 {
			texto += " " + t.L.T.T("reader.trackers", i18n.Vars{"count": c.Rastreadores})
		}
		aviso = ui.Repartir(texto, tema.TextoSM, ui.Normal,
			util-2*tema.Borde-2*margenAvisoX-TallaGlifoLector-huecoAviso)
		alto += altoAviso(len(aviso)) + bajoAviso + f.altoBotonesImagenes(util)
	}
	alto += f.altoInvitacion(util)
	if f.prosa != nil {
		alto += f.altoProsa(util)
	} else {
		// Solo la invitación: el texto del correo va debajo, como siempre.
		texto, _, _, _, _ := t.cuerpo()
		alto += float32(len(repartirPre(texto, t.letra(), ui.Normal, util))) * t.letra().Linea
	}
	return aviso, alto
}

// colocarFormato pone, desde y, los botones de imágenes, la invitación y la prosa.
// Devuelve dónde empiezan las líneas de texto (si no hay prosa).
func (f *formatoTarjeta) colocar(x, y, util float32) float32 {
	if f.ver != nil {
		mv := f.ver.MinSize()
		f.ver.Move(fyne.NewPos(x, y))
		f.ver.Resize(fyne.NewSize(mv.Width, altoBotonCita()))
		if f.siempre != nil {
			p := fyne.NewPos(x+mv.Width+tema.Espacio(2), y)
			if f.imagenesEnDos(util) {
				p = fyne.NewPos(x, y+altoBotonCita()+tema.Espacio(2))
			}
			f.siempre.Move(p)
			f.siempre.Resize(fyne.NewSize(min(f.siempre.MinSize().Width, util), altoBotonCita()))
		}
		y += f.altoBotonesImagenes(util)
	}
	if f.invitacion != nil {
		h := f.altoTarjetaInvitacion(util)
		f.invitacion.Move(fyne.NewPos(x, y))
		f.invitacion.Resize(fyne.NewSize(util, h))
		y += h + bajoAviso
	}
	if f.prosa != nil {
		f.prosa.Move(fyne.NewPos(x, y))
		f.prosa.Resize(fyne.NewSize(util, f.altoProsa(util)))
	}
	return y
}

// objetos son los de la tarjeta con formato, en el orden en que se pintan.
func (f *formatoTarjeta) objetos() []fyne.CanvasObject {
	var out []fyne.CanvasObject
	if f.ver != nil {
		out = append(out, f.ver)
	}
	if f.siempre != nil {
		out = append(out, f.siempre)
	}
	if f.invitacion != nil {
		out = append(out, f.invitacion)
	}
	if f.prosa != nil {
		out = append(out, f.prosa)
	}
	return out
}

// margenInvitacion es el `p-4` de la invitación más su borde.
const margenInvitacion float32 = tema.Borde + 4*0.25*tema.Rem

// tarjetaInvitacion es `InvitacionCalendario`: el resumen y Sí/Quizá/No, que devuelve
// aparte porque su alto depende del ancho.
func (t *TarjetaMensaje) tarjetaInvitacion(inv *ResumenInvitacion, elegida string, sinAviso bool, enCamino string) (fyne.CanvasObject, *fyne.Container) {
	l := t.L
	tr := l.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	titulo := inv.Resumen
	if titulo == "" {
		titulo = tr.T("reader.invite.untitled", nil)
	}
	filas := []fyne.CanvasObject{
		ui.Texto(strings.ToUpper(tr.T("reader.invite.label", nil)), tema.TextoXS, ui.SemiNegrita, tema.Color("text-subtle", v)),
		textoRecortado(titulo, tema.TextoBase, ui.SemiNegrita, "text", v),
	}
	if cuando := cuandoInvitacion(tr, l.Locale, inv); cuando != "" {
		filas = append(filas, ui.NuevoParrafo(cuando, tema.TextoSM, ui.Normal, "text-muted", v))
	}
	if inv.Lugar != "" {
		filas = append(filas, textoRecortado(inv.Lugar, tema.TextoSM, ui.Normal, "text-muted", v))
	}
	quien := inv.NombreOrganizador
	if quien == "" {
		quien = inv.Organizador
	}
	if quien != "" {
		filas = append(filas, textoRecortado(tr.T("reader.invite.organizer", i18n.Vars{"name": quien}), tema.TextoSM, ui.Normal, "text-subtle", v))
	}
	var respuestas *fyne.Container
	if inv.Contestable && l.AlContestar != nil {
		botones := make([]fyne.CanvasObject, 0, 1+len(respuestasInvitacion))
		botones = append(botones, ui.Texto(tr.T("reader.invite.question", nil), tema.TextoSM, ui.Medio, tema.Color("text", v)))
		for _, r := range respuestasInvitacion {
			variante := ui.Secundario
			if elegida == r.partstat {
				variante = ui.Primario
			}
			m, ps := t.Mensaje, r.partstat
			bt := ui.NuevoBoton(tr.T(r.rotulo, nil), func() { l.AlContestar(m, ps) }).Con(variante, ui.TallaSM)
			bt.Cargando, bt.Inerte = enCamino == r.partstat, enCamino != ""
			botones = append(botones, bt)
		}
		respuestas = container.New(ui.Flujo{Hueco: tema.Espacio(2)}, botones...)
		filas = append(filas, respuestas)
	}
	for _, r := range respuestasInvitacion {
		if elegida == r.partstat {
			estado := tr.T(r.hecho, nil)
			if sinAviso {
				estado += " " + tr.T("reader.invite.replyNotSent", nil)
			}
			filas = append(filas, ui.NuevoParrafo(estado, tema.TextoSM, ui.Normal, "text-muted", v))
		}
	}
	// `border-border bg-surface-raised rounded-lg border p-4`: la caja de la suite, que
	// compone el borde sobre su propio relleno. Con un `canvas.Rectangle` y su trazo, el
	// borde salía aplanado sobre `surface` (oscuro, (57,62,64) donde Chromium pinta
	// (62,68,69)) y centrado en el canto, a media fuerza en dos columnas.
	caja := ui.NuevaCaja(tema.Color("surface-raised", v), tema.Color("border", v), tema.RadioLG)
	return ui.DentroDeCaja(caja, ui.MargenXY(margenInvitacion, margenInvitacion), container.New(ui.Columna{Hueco: tema.Espacio(1)}, filas...)), respuestas
}

// cuandoInvitacion es `cuando` de la web: la fecha entera, con su día de la semana, y si es
// de día entero, «Todo el día» sin hora; si no, hasta cuándo: la hora, o la fecha y la hora
// si acaba otro día.
func cuandoInvitacion(tr *i18n.Translator, l i18n.Locale, inv *ResumenInvitacion) string {
	if inv.Inicio.IsZero() {
		return ""
	}
	if inv.TodoElDia {
		return i18n.FormatFullDate(l, inv.Inicio) + " · " + tr.T("reader.invite.allDay", nil)
	}
	inicio := inv.Inicio.In(time.Local)
	s := i18n.FormatFullDateTime(l, inicio)
	if inv.Fin.IsZero() {
		return s
	}
	fin := inv.Fin.In(time.Local)
	if fin.Year() == inicio.Year() && fin.YearDay() == inicio.YearDay() {
		return s + "–" + i18n.FormatTime(l, fin)
	}
	return s + "–" + i18n.FormatDateTime(l, fin)
}
