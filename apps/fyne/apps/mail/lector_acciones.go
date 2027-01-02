// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"archive/zip"
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// # Lo que se hace con UN mensaje del hilo
//
// `AccionesDelMensaje.tsx` y `DialogosDelLector.tsx` de la web: el aviso de los enlaces
// que mienten, copiar el código de verificación, bajar todos los adjuntos, el menú «⋯» de
// su pie (reenviarlo como adjunto, usarlo como nuevo, ver el original) y darse de baja de
// la lista con el buzón en la bóveda.

// Hallazgos es lo que se ha visto en un correo al leerlo: se mira una vez, fuera del hilo
// de la interfaz, y no en cada repintado.
type Hallazgos struct {
	Revision
	// Codigo es el código de verificación que trae, o vacío.
	Codigo string
}

func hallazgosDe(asunto, texto, original string) Hallazgos {
	return Hallazgos{Revision: Revisar(original), Codigo: CodigoVerificacion(asunto, texto)}
}

// ---- Encima del cuerpo ----

// avisosTarjeta son los bloques de encima del cuerpo, ya montados y en orden.
type avisosTarjeta struct {
	clave   string
	bloques []bloqueAviso
}

// bloqueAviso es uno de ellos: su alto a un ancho dado y, si no se estira, el suyo.
type bloqueAviso struct {
	objeto fyne.CanvasObject
	alto   func(ancho float32) float32
	suelto bool
}

// topeMaquina es cuánto se enseña de una máquina. De una larga se quita el PRINCIPIO: el
// final es el que dice de quién es, y con «banco.example.lo-que-sea…» se juega a taparlo.
const topeMaquina = 40

func finalDeMaquina(m string) string {
	r := []rune(m)
	if len(r) <= topeMaquina {
		return m
	}
	return "…" + string(r[len(r)-topeMaquina:])
}

// losAvisos son los de esta tarjeta desplegada, o nil: sus destinatarios enteros, si se han
// pedido; que es la primera vez que escribe; si el remitente es quien dice ser; los enlaces que
// mienten; el código que trae, y lo encontrado con «Buscar en la conversación».
func (t *TarjetaMensaje) losAvisos() *avisosTarjeta {
	if !t.Expandida || t.L == nil {
		return nil
	}
	l, tr := t.L, t.L.T
	c, _ := l.cuerpoDe(t.Mensaje.ID)
	codigo := ""
	if l.AlCopiarCodigo != nil {
		codigo = c.Codigo
	}
	todas := t.todas && t.masDirecciones()
	primera := l.PrimeraVez != nil && l.esElUltimo(t.Mensaje.ID) && l.PrimeraVez(t.Mensaje)
	hallado := l.halladoEn(t.Mensaje.ID)
	remitente := t.Mensaje.Autenticacion.Resumen()
	if !todas && !primera && remitente == SinResumen && len(c.Enganosos) == 0 && codigo == "" && len(hallado) == 0 {
		t.avisos = nil
		return nil
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	clave := fmt.Sprint(todas, primera, remitente, t.verificacion, c.Enganosos, codigo, hallado, v)
	if t.avisos != nil && t.avisos.clave == clave {
		return t.avisos
	}
	a := &avisosTarjeta{clave: clave}
	if todas {
		d := nuevasDirecciones(t.direccionesEnteras())
		a.poner(d.campo, d.alto, false)
	}
	if primera {
		a.ayuda(ui.NuevaAyudaEnLinea(tr.T("firstTime.banner", i18n.Vars{"address": t.Mensaje.De[0].Correo})).ConTono(ui.AyudaInfo))
	}
	t.avisarRemitente(a, remitente)
	if len(c.Enganosos) > 0 {
		a.ayuda(t.avisoEnganosos(c.Enganosos))
	}
	if codigo != "" {
		copiar := ui.NuevoBoton(tr.T("reader.copyCode", i18n.Vars{"code": codigo}),
			func() { l.AlCopiarCodigo(codigo) }).Con(ui.Secundario, ui.TallaSM)
		copiar.Icono, copiar.TamIcono = iconos.Copias, TallaGlifoLector
		a.poner(copiar, func(float32) float32 { return altoBotonCita() }, true)
	}
	if len(hallado) > 0 {
		f := nuevosFragmentos(hallado, v)
		a.poner(f, func(float32) float32 { return f.MinSize().Height }, false)
	}
	t.avisos = a
	return a
}

// avisoEnganosos nombra los enlaces que dicen una máquina y llevan a otra.
func (t *TarjetaMensaje) avisoEnganosos(enlaces []EnlaceEnganoso) *ui.AyudaEnLinea {
	frases := make([]string, 0, len(enlaces))
	for _, e := range enlaces {
		frases = append(frases, t.L.T.T("reader.deceptiveItem",
			i18n.Vars{"shown": finalDeMaquina(e.Dice), "actual": finalDeMaquina(e.Lleva)}))
	}
	return ui.NuevaAyudaEnLinea(strings.Join(frases, " · ")).
		ConTono(ui.AyudaAviso).ConTitulo(t.L.T.T("reader.deceptiveTitle", nil))
}

func (a *avisosTarjeta) poner(o fyne.CanvasObject, alto func(float32) float32, suelto bool) {
	a.bloques = append(a.bloques, bloqueAviso{o, alto, suelto})
}

func (a *avisosTarjeta) ayuda(x *ui.AyudaEnLinea) {
	a.poner(x, func(ancho float32) float32 { return ui.AltoAyudaEnLinea(x, ancho) }, false)
}

func (a *avisosTarjeta) alto(util float32) float32 {
	var alto float32
	if a == nil {
		return 0
	}
	for _, x := range a.bloques {
		alto += x.alto(util) + bajoAviso
	}
	return alto
}

func (a *avisosTarjeta) colocar(x, y, util float32) float32 {
	if a == nil {
		return y
	}
	for _, b := range a.bloques {
		ancho, h := util, b.alto(util)
		if b.suelto {
			ancho = min(b.objeto.MinSize().Width, util)
		}
		b.objeto.Move(fyne.NewPos(x, y))
		b.objeto.Resize(fyne.NewSize(ancho, h))
		y += h + bajoAviso
	}
	return y
}

func (a *avisosTarjeta) objetos() (out []fyne.CanvasObject) {
	if a == nil {
		return nil
	}
	for _, b := range a.bloques {
		out = append(out, b.objeto)
	}
	return out
}

func (b *Buzon) copiarCodigo(codigo string) {
	fyne.CurrentApp().Clipboard().SetContent(codigo)
	b.avisar(ui.AvisoExito, "reader.codeCopied", nil)
}

// ---- El menú del pie ----

// conMenu dice si este mensaje tiene algo que ofrecer en su «⋯». A uno de una cuenta externa
// le quedan citar lo elegido y sus enlaces: su original no está en Sytue.
func (t *TarjetaMensaje) conMenu() bool {
	l := t.L
	return l.AlCitar != nil || (!l.SoloLectura && (l.AlReenviarAdjunto != nil || l.AlUsarComoNuevo != nil)) || l.AlVerOriginal != nil || l.AlEnlaces != nil
}

// botonMenu es el «⋯» del pie. Va en el pie y no en la barra del lector porque es de UN
// mensaje del hilo, y porque en el teléfono esa barra no está.
func (t *TarjetaMensaje) botonMenu() *ui.Boton {
	rotulo := t.L.T.T("reader.messageActions", nil)
	b := ui.NuevoBoton(rotulo, nil).Con(ui.Fantasma, ui.TallaSM)
	b.Rotulo, b.SoloIcono, b.Icono, b.TamIcono = rotulo, true, iconos.Puntos, TallaGlifoLector
	b.AlPulsar = func() { t.menuMensaje().Mostrar(b) }
	return b
}

func (t *TarjetaMensaje) menuMensaje() *ui.Menu {
	l, tr := t.L, t.L.T
	var els []fyne.CanvasObject
	poner := func(clave string, f func(Mensaje), e func(string) *ui.ElementoMenu) {
		if f != nil {
			x := e(tr.T(clave, nil))
			x.AlPulsar = func() { f(t.Mensaje) }
			els = append(els, x)
		}
	}
	deMail := func(d string) func(string) *ui.ElementoMenu {
		return func(texto string) *ui.ElementoMenu { return elementoGlifo(texto, d, false, nil) }
	}
	if c := t.elementoCitar(); c != nil {
		els = append(els, c)
	}
	if !l.SoloLectura {
		poner("reader.forwardAttachment", l.AlReenviarAdjunto, deMail(ClipD))
		poner("reader.useAsNew", l.AlUsarComoNuevo, deMail(RedactarD))
	}
	poner("links.action", l.AlEnlaces, func(texto string) *ui.ElementoMenu {
		return elementoIcono(texto, iconos.Enlace, nil)
	})
	poner("reader.viewSource", l.AlVerOriginal, func(texto string) *ui.ElementoMenu {
		e := ui.NuevoElementoMenu(texto, iconos.Codigo, nil)
		e.TamIcono = TallaGlifoLector
		return e
	})
	m := ui.NuevoMenu(els...)
	m.Rotulo, m.AlInicio = tr.T("reader.messageActions", nil), true
	return m
}

// crudo es el .eml entero de un mensaje.
func (b *Buzon) crudo(ctx context.Context, id string) ([]byte, error) {
	r, err := b.S.Raw(ctx, id)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

// reenviarComoAdjunto es «Reenviar como adjunto»: el mensaje entero, con sus cabeceras y
// sus adjuntos, en un correo nuevo. Como `octet-stream`: una parte `message/rfc822` no
// puede ir en base64 (RFC 2046 §5.2.1), que es como sale todo adjunto.
func (b *Buzon) reenviarComoAdjunto(m Mensaje) {
	pedir(b, func(ctx context.Context) ([]byte, error) { return b.crudo(ctx, m.ID) }, func(datos []byte, err error) {
		if err != nil {
			b.avisar(ui.AvisoPeligro, "reader.previewFailed", nil)
			return
		}
		asunto := cmp.Or(m.Asunto, b.P.T.T("common.noSubject", nil))
		br := Borrador{De: b.deCompartido(), Asunto: asunto, Adjuntos: []eml.Adjunto{
			{Nombre: NombreOriginal(asunto, m.ID), Tipo: "application/octet-stream", Datos: datos},
		}}
		if !prefijoFwd.MatchString(asunto) {
			br.Asunto = "Fwd: " + asunto
		}
		br.Cuerpo = ConFirma("", b.firmaDe(br.De), false)
		b.empezar(br)
	})
}

// usarComoNuevo es «Usar como correo nuevo»: lo mismo, en un correo aparte. Sin el id, que
// guardaría encima del original, y sin las cabeceras de respuesta, que lo meterían en el
// hilo de antes.
func (b *Buzon) usarComoNuevo(m Mensaje) {
	pedir(b, func(ctx context.Context) (eml.Mensaje, error) { return b.leerMensaje(ctx, m.ID) }, func(x eml.Mensaje, err error) {
		if err != nil {
			b.avisar(ui.AvisoPeligro, "reader.previewFailed", nil)
			return
		}
		br := borradorDe(x)
		br.EnRespuestaA, br.Referencias = "", nil
		// De uno recibido, el «De» es de otra persona.
		if !slices.Contains(b.opcionesDe(), br.De) {
			br.De = b.deCompartido()
		}
		b.abrirRedactor(br)
	})
}

// ---- Todos los adjuntos ----

// descargarTodo baja todos los adjuntos en un ZIP con el asunto por nombre. O van todos o
// no va ninguno: un ZIP al que le falta uno parece completo.
func (b *Buzon) descargarTodo(m Mensaje, adjuntos []AdjuntoVisible) {
	b.descargarTodoCon(m, adjuntos, nil)
}

func (b *Buzon) descargarTodoCon(m Mensaje, adjuntos []AdjuntoVisible, alOcupar func(bool)) {
	l := b.P.Lector
	if l.DescargandoTodo[m.ID] {
		return
	}
	if l.DescargandoTodo == nil {
		l.DescargandoTodo = map[string]bool{}
	}
	l.DescargandoTodo[m.ID] = true
	if alOcupar != nil {
		alOcupar(true)
	}
	l.Refresh()
	nombre := nombreDeFichero(m.Asunto, b.P.T.T("reader.attachments", nil)) + ".zip"
	pedir(b, func(context.Context) (struct{}, error) {
		datos, err := zipDeAdjuntos(adjuntos, m.Recibido)
		if err != nil {
			return struct{}{}, err
		}
		return struct{}{}, Guardar(nombre, bytes.NewReader(datos))
	}, func(_ struct{}, err error) {
		delete(l.DescargandoTodo, m.ID)
		if alOcupar != nil {
			alOcupar(false)
		}
		l.Refresh()
		if err != nil {
			b.descargaFallida(nombre)
		}
	})
}

func zipDeAdjuntos(adjuntos []AdjuntoVisible, fecha time.Time) ([]byte, error) {
	nombres := make([]string, 0, len(adjuntos))
	for _, a := range adjuntos {
		// Sin carpetas: un adjunto que se llame «../x» no sale de donde se abra el ZIP.
		nombres = append(nombres, cmp.Or(strings.ReplaceAll(storage.DriveZipPath(nombreAdjunto(a.Adjunto)), "/", "_"), "adjunto"))
	}
	if err := storage.UniqueDriveZipNames(nombres); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	// De una vez: crecer a trozos dejaría copias de los adjuntos por la memoria.
	total := 1024
	for i, a := range adjuntos {
		total += len(a.Datos) + 2*len(nombres[i]) + 256
	}
	out.Grow(total)
	z := zip.NewWriter(&out)
	for i, a := range adjuntos {
		// Sin comprimir, como en la web: casi todo lo que se adjunta ya lo está.
		w, err := z.CreateHeader(&zip.FileHeader{Name: nombres[i], Method: zip.Store, Modified: fecha})
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(a.Datos); err != nil {
			return nil, err
		}
	}
	err := z.Close()
	return out.Bytes(), err
}

// ---- Darse de baja con el buzón en la bóveda ----

// salidaPrivada es la cola de salida de la bóveda; nil con el correo en el servicio.
func (b *Buzon) salidaPrivada() api.PrivateMailOutbound {
	p, es := b.S.(privateOutgoingProvider)
	if !es {
		return nil
	}
	salida, activa := p.PrivateOutbound()
	if !activa {
		return nil
	}
	return salida
}

// maquinaDeBaja es la de la página de baja, o vacío si no hay una que se pueda abrir.
func maquinaDeBaja(baja eml.Unsubscribe) string {
	u, err := url.Parse(baja.HTTPS)
	if err != nil || u.Scheme != "https" {
		return ""
	}
	return u.Hostname()
}

// bajaPropia es la baja que anuncia el mensaje, leída aquí: con el correo en la bóveda el
// servicio no lo tiene y no puede decirlo. En Spam no se ofrece: contestar a quien lo manda
// le confirma que la dirección existe.
func (b *Buzon) bajaPropia(id string) (eml.Unsubscribe, bool) {
	baja := b.cuerpos[id].Baja
	hay := (maquinaDeBaja(baja) != "" || baja.Mailto != "") && !b.bajasHechas[id] &&
		!b.enSpam() && b.salidaPrivada() != nil
	return baja, hay
}

// confirmarBaja es `DialogoBaja`: se dice a quién se va a avisar y nada sale hasta que se
// confirma. Con una página se abre en el navegador, y no se pide desde aquí, tampoco la baja
// «en un clic»: es una petición a quien manda el correo, y solo la persona decide hacerla.
func (b *Buzon) confirmarBaja(m Mensaje, baja eml.Unsubscribe) {
	lienzo := b.P.Lienzo()
	if lienzo == nil {
		return
	}
	t := b.P.T
	maquina, desde := maquinaDeBaja(baja), b.miDireccionEn(m)
	texto, boton := t.T("reader.unsubscribeMailBody", i18n.Vars{"address": baja.Mailto, "from": desde}), "reader.unsubscribeSend"
	if maquina != "" {
		texto, boton = t.T("reader.unsubscribeWebBody", i18n.Vars{"domain": maquina}), "reader.unsubscribeOpen"
	}
	cuerpo := ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "text", tema.De(fyne.CurrentApp().Settings().ThemeVariant())).
		A(AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width))
	cuerpo.PartirPalabras = true // una dirección de baja puede medir más que el teléfono
	var d *ui.Dialogo
	envio := &envioDeBaja{operacion: uuid.NewString()}
	d = ui.Confirmacion(t.T("reader.unsubscribeTitle", nil), t.T("common.cancel", nil), t.T(boton, nil), false, cuerpo, nil, func() {
		if maquina != "" {
			d.Cerrar()
			if api.AbrirFuera(b.haciaFuera(), baja.HTTPS) != nil {
				b.avisar(ui.AvisoPeligro, "reader.unsubscribeFailed", nil)
			}
			return
		}
		b.escribirBaja(d, m, baja, desde, envio)
	})
	d.RotuloCerrar = t.T("ui.close", nil)
	d.Mostrar(lienzo)
}

// haciaFuera es quien abre una dirección en el sistema.
func (b *Buzon) haciaFuera() api.Abridor {
	if b.Abridor != nil {
		return b.Abridor
	}
	return fyne.CurrentApp()
}

// miDireccionEn es la dirección propia a la que llegó el mensaje, o la principal: a una
// lista hay que escribirle desde la que está apuntada.
func (b *Buzon) miDireccionEn(m Mensaje) string {
	for _, propia := range b.opcionesDe() {
		for _, d := range append(slices.Clone(m.Para), m.CC...) {
			if strings.EqualFold(d.Correo, propia) {
				return propia
			}
		}
	}
	return b.principal
}

// envioDeBaja es un intento de escribir a la lista. Se conserva entre reintentos: repetir
// el mismo no manda dos correos.
type envioDeBaja struct {
	operacion string
	intento   *api.MailOutgoingAttempt
}

// escribirBaja manda el correo de baja. Solo se llega desde el botón del diálogo que enseña
// a quién se escribe y desde qué dirección.
func (b *Buzon) escribirBaja(d *ui.Dialogo, m Mensaje, baja eml.Unsubscribe, desde string, envio *envioDeBaja) {
	salida := b.salidaPrivada()
	if salida == nil {
		return
	}
	d.Ocupado(true)
	pedir(b, func(ctx context.Context) (api.MailOutgoingStatus, error) {
		if envio.intento == nil {
			texto := cmp.Or(baja.MailtoSubject, "unsubscribe")
			crudo, err := eml.Componer(eml.Salida{De: desde, Para: []string{baja.Mailto}, Asunto: texto, Texto: texto}, time.Now())
			if err != nil {
				return api.MailOutgoingStatus{}, err
			}
			intento, err := salida.PrepareOutbound(ctx, api.MailOutgoing{
				Operation: envio.operacion, From: desde, Recipients: []string{baja.Mailto}, MIME: crudo,
				Consent: model.SMTPConsent, ReleaseAt: time.Now(),
			})
			if err != nil {
				return api.MailOutgoingStatus{}, err
			}
			envio.intento = &intento
		}
		estado, err := salida.CommitOutbound(ctx, *envio.intento)
		if err == nil && estado.Receipt.Failed() {
			// Rechazado: se retira y el siguiente intento es otro envío.
			err = errors.Join(errBaja, salida.CancelPrivateOutbound(ctx, *envio.intento))
			envio.intento, envio.operacion = nil, uuid.NewString()
		}
		return estado, err
	}, func(estado api.MailOutgoingStatus, err error) {
		d.Ocupado(false)
		if err != nil {
			// El diálogo se queda: se puede volver a intentar.
			b.avisar(ui.AvisoPeligro, "reader.unsubscribeFailed", nil)
			return
		}
		d.Cerrar()
		if b.bajasHechas == nil {
			b.bajasHechas = map[string]bool{}
		}
		b.bajasHechas[m.ID] = true
		b.P.Lector.Baja = false
		b.P.Lector.Refresh()
		if !estado.Queued && !estado.Receipt.Accepted() {
			b.avisar(ui.AvisoPeligro, "privateMail.deliveryUncertain", nil)
			return
		}
		b.avisar(ui.AvisoExito, "reader.unsubscribeSent", nil)
		b.refrescarContadores()
	})
}

var errBaja = errors.New("correo: la baja no ha salido")
