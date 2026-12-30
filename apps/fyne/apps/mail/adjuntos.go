// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"cmp"
	"context"
	"image/color"
	"io"
	"path"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Los adjuntos y el pie de un mensaje (`ThreadMessage` de MessageReader.tsx)
//
// Los adjuntos salen del mismo .eml que el cuerpo: el servicio guarda el mensaje crudo
// y nada más, así que no hay otra lista que pedir.
//
// «Descargar» deja el fichero en la carpeta de descargas del sistema, sin pisar nada
// (`ficheros.Guardar`), y lo enseña en el gestor de ficheros, que es lo que hace el
// navegador con su barra de descargas.
//
// «Guardar en Drive» es un acto EXPLÍCITO y AVISADO, a propósito: en Drive «Mi unidad»
// es hoy de toda la organización, así que un adjunto que solo veía el buzón pasa a
// verlo el tenant entero (`api.Drive.GuardarAdjunto`, que lo explica medido). No pasa
// nunca solo, y al terminar se dice DÓNDE ha quedado y con qué nombre. En el buzón
// privado va al Drive de la bóveda de la persona, cifrado (drivecifrado.go).

// Guardador es lo que Sytue Mail le pide a Drive. Lo cumple *api.Drive.
type Guardador interface {
	GuardarAdjunto(ctx context.Context, nombre, tipo string, contenido []byte) (api.Referencia, error)
}

var _ Guardador = (*api.Drive)(nil)

var (
	tipoFirma   = expresion.Perezosa(`^application/(pgp-signature|(x-)?pkcs7-signature)$`)
	nombreFirma = expresion.Perezosa(`(?i)^(signature\.asc|smime\.p7s)$`)
)

// EsFirmaDeSobre es `esFirmaDeSobre`: la firma criptográfica del mensaje (PGP o
// S/MIME) viaja como una parte más, pero no es un fichero que nadie decidiera mandar
// ni que se pueda abrir con nada. Se mira el TIPO y, como red, el nombre canónico.
func EsFirmaDeSobre(a eml.Adjunto) bool {
	tipo := strings.ToLower(strings.TrimSpace(strings.SplitN(a.Tipo, ";", 2)[0]))
	return tipoFirma.MatchString(tipo) || nombreFirma.MatchString(a.Nombre)
}

// EsAvisoDeEntrega reconoce la cabecera Content-Type de un informe de entrega
// (RFC 3464: `multipart/report; report-type=delivery-status`), sin mirar el texto
// del mensaje, que llega en cualquiera de los 26 idiomas de la cuenta.
func EsAvisoDeEntrega(contentType string) bool {
	tipo, params := eml.ParseContentType(contentType)
	return tipo == "multipart/report" && strings.EqualFold(params["report-type"], "delivery-status")
}

// EsInformeDeEntrega reconoce la parte técnica de un aviso de entrega que leen los
// programas (RFC 3464 y RFC 6533): lleva el «failed» o «delayed» de cada destinatario
// —en un aviso de retraso agrupado, un bloque por dirección—, no un fichero que abrir.
// El texto para la persona va en la parte anterior, en cualquiera de los 26 idiomas.
func EsInformeDeEntrega(a eml.Adjunto) bool {
	tipo, params := eml.ParseContentType(a.Tipo)
	switch tipo {
	case "message/delivery-status", "message/global-delivery-status":
		return true
	case "multipart/report":
		return strings.EqualFold(params["report-type"], "delivery-status")
	default:
		return false
	}
}

// AdjuntoVisible es un adjunto que se ENSEÑA, con su posición en el mensaje: la
// descarga va por posición, y renumerar tras quitar las firmas o informes bajaría otro.
type AdjuntoVisible struct {
	Indice int
	eml.Adjunto
}

// Visibles son los adjuntos menos las firmas de sobre y los informes de entrega.
func Visibles(as []eml.Adjunto) []AdjuntoVisible {
	return VisiblesEnHTML(as, "")
}

// VisiblesEnHTML son los adjuntos menos las firmas de sobre, los informes de entrega
// (`message/delivery-status`) y las imágenes `cid:` incrustadas que ya se pintan
// dentro del cuerpo HTML, conservando el índice original.
func VisiblesEnHTML(as []eml.Adjunto, htmlCuerpo string) []AdjuntoVisible {
	htmlMin := strings.ToLower(htmlCuerpo)
	var out []AdjuntoVisible
	for i, a := range as {
		if EsFirmaDeSobre(a) || EsInformeDeEntrega(a) {
			continue
		}
		if htmlMin != "" && a.Inline && a.CID != "" {
			cid := strings.ToLower(strings.Trim(strings.TrimSpace(a.CID), "<>"))
			if cid != "" && strings.Contains(htmlMin, "cid:"+cid) {
				continue
			}
		}
		out = append(out, AdjuntoVisible{Indice: i, Adjunto: a})
	}
	return out
}

// nombreAdjunto es el nombre con el que se guarda: el suyo o, sin nombre, «adjunto».
func nombreAdjunto(a eml.Adjunto) string {
	if n := strings.TrimSpace(a.Nombre); n != "" {
		return n
	}
	return "adjunto"
}

// NombreOriginal es `nombreArchivo` del BFF: el asunto sin lo que un sistema de
// ficheros no admite, con el espacio aplanado, recortado a 80 y con `.eml`. Sin asunto,
// el id: que no acabe en Descargas un «.eml» sin nombre.
func NombreOriginal(asunto, id string) string { return nombreDeFichero(asunto, id) + ".eml" }

// nombreDeFichero es el asunto como nombre de fichero, sin extensión; vacío, el respaldo.
func nombreDeFichero(asunto, respaldo string) string {
	limpio := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`"\/:*?<>|`, r) {
			return ' '
		}
		return r
	}, asunto)
	limpio = strings.Join(strings.Fields(limpio), " ")
	if r := []rune(limpio); len(r) > 80 {
		limpio = strings.TrimSpace(string(r[:80]))
	}
	return cmp.Or(limpio, respaldo)
}

// ---- En el Buzón ----

// Guardar deja unos bytes en la carpeta de descargas y la abre. Es una variable para
// que los guardianes simulen el disco lleno sin llenar ninguno.
var Guardar = func(nombre string, r io.Reader) error {
	carpeta, err := ficheros.Carpeta()
	if err != nil {
		return err
	}
	ruta, err := ficheros.GuardarDeInternet(carpeta, nombre, r) // marcado como de Internet (FYS-02)
	if err != nil {
		return err
	}
	_ = ficheros.Revelar(ruta) // no poder enseñarla no es no haberla guardado
	return nil
}

// descargar guarda y, si el disco falla, lo dice. En la web la descarga la lleva el
// navegador y ese estado no existe; aquí un fallo callado es un fichero que la persona
// cree que tiene.
func (b *Buzon) descargar(nombre string, r io.Reader) {
	if err := Guardar(nombre, r); err != nil {
		fyne.Do(func() { b.descargaFallida(nombre) })
	}
}

func (b *Buzon) descargaFallida(nombre string) {
	t := b.P.T
	b.P.Avisar(ui.AvisoPeligro, t.T("reader.downloadFailed", nil),
		t.T("reader.downloadFailedDescription", i18n.Vars{"name": nombre}))
}

// descargarAdjunto es el enlace de un adjunto.
func (b *Buzon) descargarAdjunto(_ Mensaje, a AdjuntoVisible) {
	b.Lanzar(func() { b.descargar(nombreAdjunto(a.Adjunto), bytes.NewReader(a.Datos)) })
}

// descargarOriginal es «Original (.eml)»: el mensaje ENTERO tal como llegó.
func (b *Buzon) descargarOriginal(m Mensaje) {
	nombre := NombreOriginal(m.Asunto, m.ID)
	b.Lanzar(func() {
		r, err := b.S.Raw(b.ctx, m.ID)
		if err != nil {
			// Sin el «revisa el espacio»: aquí el que falla es el servidor, no el disco.
			fyne.Do(func() { b.avisar(ui.AvisoPeligro, "reader.downloadFailed", nil) })
			return
		}
		defer r.Close()
		b.descargar(nombre, r)
	})
}

// guardarEnDrive es `guardarEnDrive`: una vez por pulsación —el botón se apaga
// mientras trabaja, o se guardaría dos veces— y el aviso dice el nombre GUARDADO, que
// no siempre es el del adjunto («informe (2).pdf»).
func (b *Buzon) guardarEnDrive(m Mensaje, a AdjuntoVisible) {
	l := b.P.Lector
	clave := claveAdjunto(m.ID, a.Indice)
	if b.Drive == nil || l.Guardando[clave] {
		return
	}
	if l.Guardando == nil {
		l.Guardando = map[string]bool{}
	}
	l.Guardando[clave] = true
	l.Refresh()
	nombre := nombreAdjunto(a.Adjunto)
	pedir(b, func(ctx context.Context) (api.Referencia, error) {
		return b.Drive.GuardarAdjunto(ctx, nombre, a.Tipo, a.Datos)
	}, func(ref api.Referencia, err error) {
		delete(l.Guardando, clave)
		l.Refresh()
		t := b.P.T
		if err != nil {
			desc := t.T("reader.saveToDriveFailedDescription", i18n.Vars{"name": nombre})
			// Si el Drive de la bóveda no abrió por algo que reintentar no arregla (sin la
			// clave en el dispositivo, el Drive aún sin pasar a la bóveda), se dice eso.
			m := b.motivoDrive(err)
			if m != "" {
				desc = t.T(m, nil)
			}
			if m == claveDriveSinClave && b.Entrar != nil {
				b.pedirEntrar(t.T("reader.saveToDriveFailed", nil), desc)
				return
			}
			b.P.Avisar(ui.AvisoPeligro, t.T("reader.saveToDriveFailed", nil), desc)
			return
		}
		b.P.Avisar(ui.AvisoExito, t.T("reader.savedToDrive", nil),
			t.T("reader.savedToDriveIn", i18n.Vars{"name": path.Base(ref.Ruta)}))
	})
}

// claveDriveSinClave es el texto de cuando lo que falta es la clave de la bóveda: se arregla
// entrando otra vez en Sytue ID.
const claveDriveSinClave = "drive.vaultSignIn"

// pedirEntrar avisa de un fallo con el botón que va a por la clave. Si al final no se entra, el
// aviso vuelve: lo que faltaba sigue faltando.
func (b *Buzon) pedirEntrar(titulo, desc string) {
	b.avisarConAccion(ui.AvisoPeligro, titulo, desc, "drive.signInAgain", func() {
		pedir(b, func(ctx context.Context) (struct{}, error) { return struct{}{}, b.Entrar(ctx) },
			func(_ struct{}, err error) {
				if err != nil {
					b.pedirEntrar(titulo, desc)
				}
			})
	})
}

func claveAdjunto(id string, i int) string { return id + "#" + numero(i+1) }

// ---- Las piezas ----

// Medidas de la hoja del bloque de adjuntos y del pie:
//
//	bloque   `mt-6 border-t pt-4`, el rótulo en `sytue-overline mb-2.5` y la lista, `grid
//	         grid-cols-1 gap-2 sm:grid-cols-2`
//	adjunto  `rounded-lg border bg-surface-sunken/50 p-2.5`, `flex flex-wrap gap-2`: el enlace
//	         (`flex-1 basis-48 gap-2.5`: la insignia de 36, el nombre sobre el tamaño y la
//	         flecha de 16) y sus acciones, juntas a la derecha
//	pie      `mt-4 flex flex-wrap gap-2 border-t pt-3`: Responder y Reenviar fantasma
//	         `sm`, y el enlace del original `px-2.5 py-1 text-xs gap-1.5 text-subtle`
const (
	aireAdjuntos    float32 = 6 * 0.25 * tema.Rem
	rellenoAdjuntos float32 = 4 * 0.25 * tema.Rem
	bajoRotuloAdj   float32 = 2.5 * 0.25 * tema.Rem
	huecoAdjuntos   float32 = 2 * 0.25 * tema.Rem
	rellenoAdjunto  float32 = 2.5 * 0.25 * tema.Rem
	// baseEnlace es el `basis-48`: con menos, las acciones bajan de renglón.
	baseEnlace    float32 = 48 * 0.25 * tema.Rem
	huecoEnlace   float32 = 2.5 * 0.25 * tema.Rem
	entreAcciones float32 = 1 * 0.25 * tema.Rem
	// La caja de «trae adjuntos», `px-3 py-2`.
	margenXEnlace   float32 = 3 * 0.25 * tema.Rem
	margenYEnlace   float32 = 2 * 0.25 * tema.Rem
	aireAcciones    float32 = 4 * 0.25 * tema.Rem
	rellenoAcciones float32 = 3 * 0.25 * tema.Rem
	huecoAcciones   float32 = 2 * 0.25 * tema.Rem
	huecoOriginal   float32 = 2 * 0.25 * tema.Rem
	tallaFlecha     float32 = 16
)

// altoInfoAdjuntos es la caja de «trae adjuntos» mientras no hay lista.
const altoInfoAdjuntos = 2*tema.Borde + 2*margenYEnlace + 1.25*tema.Rem

// ladoInsigniaAdjunto es la caja con la extensión del fichero (PDF, XLSX…): `h-9 w-9`.
const ladoInsigniaAdjunto float32 = 9 * 0.25 * tema.Rem

// letraInsignia es `text-[11px]`.
var letraInsignia = tema.Escalon{Tam: 11, Linea: 16.5}

// altoEnlaceAdjunto es el de la insignia o el del nombre con el tamaño debajo.
func altoEnlaceAdjunto() float32 {
	return ui.SueloTactil(max(ladoInsigniaAdjunto, tema.TextoSM.Linea+tema.TextoXS.Linea))
}

// extensionAdjunto devuelve el código corto (máx. 4 letras) y los tokens AA de fondo/tinta.
func extensionAdjunto(nombre string) (ext, fondo, texto string) {
	ext = strings.ToUpper(strings.TrimPrefix(path.Ext(strings.TrimSpace(nombre)), "."))
	if len(ext) > 4 {
		ext = ext[:4]
	}
	switch ext {
	case "PDF":
		return ext, "danger-bg", "danger-text"
	case "XLS", "XLSX", "ODS", "CSV":
		return ext, "success-bg", "success-text"
	case "DOC", "DOCX", "ODT", "RTF", "TXT", "MD":
		return ext, "info-bg", "info-text"
	case "PPT", "PPTX", "ODP", "ZIP", "TAR", "GZ", "7Z", "RAR":
		return ext, "warning-bg", "warning-text"
	case "PNG", "JPG", "JPEG", "WEBP", "GIF", "SVG", "AVIF":
		return ext, "info-bg", "info-text"
	case "":
		return "FILE", "surface-sunken", "text-muted"
	default:
		return ext, "surface-sunken", "text-muted"
	}
}

// enlaceAdjunto es el `<a download>` de un adjunto: la insignia, el nombre sobre el tamaño y la
// flecha. La caja es de la celda, que también lleva sus acciones.
type enlaceAdjunto struct {
	ui.Pulsable
	nombre, tamano string
}

func nuevoEnlaceAdjunto(nombre, tamano, rotulo string, alPulsar func()) *enlaceAdjunto {
	e := &enlaceAdjunto{nombre: nombre, tamano: tamano}
	e.Nombre, e.AlPulsar = rotulo, alPulsar
	e.ExtendBaseWidget(e)
	return e
}

// repartoAdjunto es el `flex-wrap` de un adjunto: con qué ancho se queda el enlace y si sus
// acciones («Ver», «Guardar en Drive») bajan de renglón, que es cuando a su lado el nombre se
// quedaría en unas pocas letras.
func repartoAdjunto(acciones, util float32) (enlace float32, baja bool) {
	switch {
	case acciones == 0:
		return util, false
	case baseEnlace+huecoAdjuntos+acciones <= util:
		return util - huecoAdjuntos - acciones, false
	}
	return util, true
}

func (e *enlaceAdjunto) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ext, fondoExt, textoExt := extensionAdjunto(e.nombre)
	r := &enlaceAdjuntoRenderer{
		e:        e,
		aro:      ui.NuevoAroCon("focus-ring", tema.RadioMD, ui.SinHueco, v).Abierto(),
		extCaja:  ui.NuevaCaja(tema.Color(fondoExt, v), tema.Color("border", v), tema.Forma("radius-control")),
		extTexto: ui.Texto(ext, letraInsignia, ui.SemiNegrita, tema.Color(textoExt, v)),
		nombre:   ui.Texto("", tema.TextoSM, ui.Medio, tema.Color("text", v)),
		tamano:   ui.Texto(e.tamano, tema.TextoXS, ui.Normal, tema.Color("text-subtle", v)),
		flecha:   Glifo(DescargaD, tallaFlecha, "text-subtle", v),
	}
	r.objetos = append(r.aro.Objetos(), r.extCaja.Objetos()...)
	r.objetos = append(r.objetos, r.extTexto, r.nombre, r.tamano, r.flecha.Objeto())
	r.Refresh()
	return r
}

type enlaceAdjuntoRenderer struct {
	e              *enlaceAdjunto
	aro            *ui.Aro
	extCaja        *ui.Caja
	extTexto       *canvas.Text
	nombre, tamano *canvas.Text
	flecha         *iconos.Dibujo
	objetos        []fyne.CanvasObject
}

func (r *enlaceAdjuntoRenderer) MinSize() fyne.Size {
	return fyne.NewSize(ladoInsigniaAdjunto+2*huecoEnlace+tallaFlecha, altoEnlaceAdjunto())
}
func (r *enlaceAdjuntoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *enlaceAdjuntoRenderer) Destroy()                     {}

func (r *enlaceAdjuntoRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.flecha.Colocar(t.Width-tallaFlecha, (t.Height-tallaFlecha)/2, tallaFlecha)
	ey := (t.Height - ladoInsigniaAdjunto) / 2
	ui.MoverCaja(r.extCaja, fyne.NewPos(0, ey), fyne.NewSize(ladoInsigniaAdjunto, ladoInsigniaAdjunto))
	ew := ui.Medir(r.extTexto.Text, letraInsignia, ui.SemiNegrita).Width
	ui.ColocarTexto(r.extTexto, letraInsignia, (ladoInsigniaAdjunto-ew)/2, ey+(ladoInsigniaAdjunto-letraInsignia.Linea)/2)
	x := ladoInsigniaAdjunto + huecoEnlace
	y := (t.Height - tema.TextoSM.Linea - tema.TextoXS.Linea) / 2
	ui.Truncar(r.nombre, r.e.nombre, tema.TextoSM, ui.Medio, max(t.Width-tallaFlecha-huecoEnlace-x, 0))
	ui.ColocarTexto(r.nombre, tema.TextoSM, x, y)
	ui.ColocarTexto(r.tamano, tema.TextoXS, x, y+tema.TextoSM.Linea)
}

func (r *enlaceAdjuntoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ext, fondoExt, textoExt := extensionAdjunto(r.e.nombre)
	fondo, borde := tema.Color(fondoExt, v), tema.Color("border", v)
	if textoExt != "text-muted" {
		borde = ui.BordeConOpacidad(textoExt, 0.2, fondo, v) // `border-danger-text/20`
	}
	r.extCaja.Pintar(fondo, borde)
	r.extTexto.Text, r.extTexto.Color = ext, tema.Color(textoExt, v)
	r.aro.Pintar(v)
	r.aro.Ver(r.e.Enfocado())
	r.nombre.Color = tema.Color("text", v)
	r.tamano.Text, r.tamano.Color = r.e.tamano, tema.Color("text-subtle", v)
	r.flecha.Tenir("text-subtle", v)
	for _, o := range r.objetos {
		o.Refresh()
	}
	if t := r.e.Size(); t.Width > 0 {
		r.Layout(t)
	}
}

// enlaceSuave es lo que en la tarjeta se pulsa sin parecer un botón —«Original (.eml)», el
// detalle de «Verificado»—: un glifo, el rótulo en `text-xs` y `text-subtle` y, si despliega
// algo, su galón, a `gap-1.5`.
type enlaceSuave struct {
	ui.Pulsable
	texto string
	glifo *iconos.Dibujo
	// tinta es la del glifo; vacía, la del rótulo.
	tinta          string
	tamano, margen float32
	alto           float32
	galon          iconos.Icono
}

// huecoSuave es el `gap-1.5` de sus piezas.
const huecoSuave float32 = 1.5 * 0.25 * tema.Rem

func nuevoEnlaceSuave(e *enlaceSuave, nombre string, alPulsar func()) *enlaceSuave {
	e.Nombre, e.AlPulsar = nombre, alPulsar
	e.ExtendBaseWidget(e)
	return e
}

// nuevoEnlaceOriginal es «Original (.eml)», el `<a download>` del pie: `px-2.5 py-1` y la
// flecha de 14.
func nuevoEnlaceOriginal(texto, pista string, alPulsar func()) *enlaceSuave {
	return nuevoEnlaceSuave(&enlaceSuave{
		texto: texto, glifo: Glifo(DescargaD, tamanoOriginal, "text-subtle", tema.De(fyne.CurrentApp().Settings().ThemeVariant())),
		tamano: tamanoOriginal, margen: margenOriginal, alto: ui.SueloTactil(altoOriginal),
	}, texto+" — "+pista, alPulsar)
}

const (
	tamanoOriginal float32 = 14
	margenOriginal float32 = 2.5 * 0.25 * tema.Rem
)

var altoOriginal = tema.TextoXS.Linea + tema.Espacio(2)

// MedidaEnlaceOriginal es la de «Original (.eml)»; con el dedo, 44 de alto, como los botones
// que lleva al lado.
func MedidaEnlaceOriginal(texto string) fyne.Size {
	return fyne.NewSize(2*margenOriginal+tamanoOriginal+huecoSuave+ui.Medir(texto, tema.TextoXS, ui.Normal).Width, ui.SueloTactil(altoOriginal))
}

func (e *enlaceSuave) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &enlaceSuaveRenderer{
		e:     e,
		aro:   ui.NuevoAroCon("focus-ring", tema.RadioMD, ui.SinHueco, v).Abierto(),
		caja:  ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, tema.RadioMD),
		texto: ui.Texto(e.texto, tema.TextoXS, ui.Normal, tema.Color("text-subtle", v)),
	}
	r.objetos = append(r.aro.Objetos(), r.caja.Objetos()...)
	r.objetos = append(r.objetos, e.glifo.Objeto(), r.texto)
	if e.galon != iconos.Ninguno {
		r.galon = iconos.Trazo(e.galon, e.tamano, "text-subtle", v)
		r.objetos = append(r.objetos, r.galon.Objeto())
	}
	r.Refresh()
	return r
}

type enlaceSuaveRenderer struct {
	e       *enlaceSuave
	aro     *ui.Aro
	caja    *ui.Caja
	texto   *canvas.Text
	galon   *iconos.Dibujo
	objetos []fyne.CanvasObject
}

func (r *enlaceSuaveRenderer) MinSize() fyne.Size {
	e := r.e
	w := 2*e.margen + e.tamano + huecoSuave + ui.Medir(e.texto, tema.TextoXS, ui.Normal).Width
	if r.galon != nil {
		w += huecoSuave + e.tamano
	}
	return fyne.NewSize(w, e.alto)
}

func (r *enlaceSuaveRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *enlaceSuaveRenderer) Destroy()                     {}

func (r *enlaceSuaveRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	x, y := r.e.margen, (t.Height-r.e.tamano)/2
	r.e.glifo.Colocar(x, y, r.e.tamano)
	x += r.e.tamano + huecoSuave
	ui.ColocarTexto(r.texto, tema.TextoXS, x, (t.Height-tema.TextoXS.Linea)/2)
	if r.galon != nil {
		r.galon.Colocar(x+ui.Medir(r.e.texto, tema.TextoXS, ui.Normal).Width+huecoSuave, y, r.e.tamano)
	}
}

func (r *enlaceSuaveRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	tinta := "text-subtle"
	r.caja.Pintar(color.NRGBA{}, color.NRGBA{})
	if r.e.Encima() {
		tinta = "text"
		if r.e.margen > 0 { // el que lleva relleno lo tiñe: `hover:bg-bg-subtle`
			r.caja.Pintar(tema.Color("bg-subtle", v), tema.Color("bg-subtle", v))
		}
	}
	r.aro.Pintar(v)
	r.aro.Ver(r.e.Enfocado())
	r.texto.Color = tema.Color(tinta, v)
	if r.galon != nil {
		r.galon.Tenir(tinta, v)
	}
	if r.e.tinta != "" {
		tinta = r.e.tinta
	}
	r.e.glifo.Tenir(tinta, v)
	for _, o := range r.objetos {
		o.Refresh()
	}
}

// lineasFlujo cuenta las líneas en que `flex-wrap` parte unos anchos con su hueco.
func lineasFlujo(anchos []float32, hueco, ancho float32) int {
	lineas, x := 1, float32(0)
	for i, w := range anchos {
		if i > 0 && x+w > ancho {
			lineas, x = lineas+1, 0
		}
		x += w + hueco
	}
	return lineas
}
