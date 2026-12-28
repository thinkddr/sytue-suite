// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"context"
	"errors"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

/*
PEDIR FIRMA (`PedirFirma.tsx` y la franja de `PdfApp.tsx`, ADR 0051 §7): a otra persona,
por su correo o su @usuario, sobre el PDF abierto. Quien la recibe ve una franja al
abrirlo —«X te pide firmar este documento», con Rechazar y Firmar— y al firmar, la copia
firmada se entrega sola; el servicio la baja y comprueba que lleva una firma nueva.

Si es de OTRA organización (ADR 0057), el servicio no crea nada hasta que quien pide lo
confirma: el diálogo explica que el PDF sale por un enlace de Drive de solo lectura y, al
confirmar, se comparte y se pide en el mismo paso. Quien la recibe se trae el PDF a su
unidad desde la portada, y quien la pidió, la copia firmada.

Con el PDF en el Drive PRIVADO del dispositivo (la bóveda de la ADR 0086, o Matrix) no se
pide nada: el servicio tendría que leer el PDF para mandarlo y comprobar la firma que
vuelve, que es justo lo que el cifrado impide. El diálogo lo dice
(`pdf.device.requests`, la misma frase que la portada web) sin tocar la red; la firma
PROPIA sí se hace aquí, en local (`api.PDF.localSign`), como en la web «Firmar en el
dispositivo».
*/

// sinServidor dice si el PDF abierto vive en el Drive privado del dispositivo: entonces
// las peticiones de firma, que necesitan que el servicio lea el PDF, no se ofrecen. Lo
// sabe el propio cliente, sin preguntar a nadie.
func sinServidor(doc *Documento) bool {
	return doc != nil && doc.pdf != nil &&
		errors.Is(doc.pdf.CheckRemoteProcessing(context.Background()), api.ErrPrivatePDFOperation)
}

// buscarPeticion mira si alguien me ha pedido firmar este PDF. Un fallo no estorba a
// abrirlo: sin la lista no hay franja, y ya.
func (p *Pantalla) buscarPeticion(doc *Documento) {
	if doc == nil || doc.pdf == nil || sinServidor(doc) {
		return
	}
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		ps, err := doc.pdf.PeticionesFirma(ctx)
		fyne.Do(func() {
			if err != nil || p.doc != doc {
				return
			}
			if pend, ok := ps.PendienteDe(doc.Ruta()); ok {
				p.peticion = &pend
				p.Recomponer()
			}
		})
	}()
}

// entregarFirma da por firmada la petición con el PDF firmado de `ruta`, que ya está en
// Drive.
func (p *Pantalla) entregarFirma(pet api.PDFPeticionFirma, ruta string) {
	doc := p.doc
	if doc == nil {
		return
	}
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		_, err := doc.pdf.EntregarFirma(ctx, pet.ID, ruta)
		fyne.Do(func() {
			if p.doc != doc {
				return
			}
			nombre := i18n.Vars{"name": pet.NombrePide}
			if err != nil {
				p.sinEntregar = ruta
				p.Error = p.tv("pdf.signatureRequest.notDelivered", nombre) + " " + p.mensajeDeError(err, "pdf.error.apply")
			} else {
				p.peticion, p.sinEntregar = nil, ""
				p.Aviso = p.tv("pdf.signatureRequest.delivered", nombre)
			}
			p.Recomponer()
		})
	}()
}

// rechazarFirma es «Rechazar» de la franja.
func (p *Pantalla) rechazarFirma(pet api.PDFPeticionFirma) {
	doc := p.doc
	if doc == nil {
		return
	}
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		_, err := doc.pdf.RechazarFirma(ctx, pet.ID)
		fyne.Do(func() {
			if p.doc != doc {
				return
			}
			if err != nil {
				p.Error = p.mensajeDeError(err, "pdf.error.apply")
			} else {
				p.peticion, p.Aviso = nil, p.t("pdf.signatureRequest.declined")
			}
			p.Recomponer()
		})
	}()
}

// bloquearFirma es «Bloquear» de la franja, ya confirmado: a quien pidió no se le dice.
func (p *Pantalla) bloquearFirma(pet api.PDFPeticionFirma) {
	doc := p.doc
	if doc == nil {
		return
	}
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		err := doc.pdf.BloquearFirma(ctx, pet.ID)
		fyne.Do(func() {
			if p.doc != doc {
				return
			}
			p.bloqueando = false
			if err != nil {
				p.Error = p.mensajeDeError(err, "pdf.error.apply")
			} else {
				p.peticion, p.Aviso = nil, p.tv("pdf.signatureRequest.blocked", i18n.Vars{"name": pet.NombrePide})
			}
			p.Recomponer()
		})
	}()
}

// franjaPeticion es la de `bg-info-bg text-info-text`: quién pide firmar, su mensaje,
// «Volver a entregar» si el firmado no llegó, «Rechazar» y «Firmar».
func (p *Pantalla) franjaPeticion() fyne.CanvasObject {
	if p.peticion == nil {
		return nil
	}
	pet := *p.peticion
	texto := p.tv("pdf.signatureRequest.banner", i18n.Vars{"name": pet.NombrePide})
	if m := strings.TrimSpace(pet.Mensaje); m != "" {
		texto += " · " + m
	}
	if pet.Externo {
		texto += " · " + p.tv("pdf.signatureRequest.externalNote", i18n.Vars{"name": pet.NombrePide})
	}
	var acciones []fyne.CanvasObject
	if pet.Externo && p.bloqueando {
		// La confirmación va en la propia franja, como en la web.
		texto = p.tv("pdf.signatureRequest.blockConfirm", i18n.Vars{"name": pet.NombrePide})
		bloquear := accionDeFranja(p.t("pdf.signatureRequest.block"), "info-text", true, func() { p.bloquearFirma(pet) })
		volver := accionDeFranja(p.t("pdf.cancel"), "info-text", false, func() { p.bloqueando = false; p.Recomponer() })
		return nuevaFranja("info-bg", "info-text", texto, p.anchoVentana, bloquear, volver)
	}
	if pet.Externo {
		acciones = append(acciones, accionDeFranja(p.t("pdf.signatureRequest.block"), "info-text", false,
			func() { p.bloqueando = true; p.Recomponer() }))
	}
	if p.sinEntregar != "" {
		ruta := p.sinEntregar
		acciones = append(acciones, accionDeFranja(p.t("pdf.signatureRequest.retry"), "info-text", false,
			func() { p.entregarFirma(pet, ruta) }))
	}
	acciones = append(acciones, accionDeFranja(p.t("pdf.signatureRequest.decline"), "info-text", false,
		func() { p.rechazarFirma(pet) }))
	firmar := NuevaAccion(p.t("pdf.signatureRequest.sign"), func() { p.abrirDialogo(DialogoFirmar) })
	firmar.PX, firmar.PY = tema.Espacio(3), tema.Espacio(1)
	firmar.Fondo, firmar.FondoEncima, firmar.Tinta = "primary", "primary-hover", "on-primary"
	firmar.Inerte = p.Trabajando
	f := nuevaFranja("info-bg", "info-text", texto, p.anchoVentana, append(acciones, firmar)...)
	f.entreAcciones = tema.Espacio(2)
	return f
}

// dialogoPedirFirma es `PedirFirma`: el correo, el mensaje, y cómo van las pedidas de
// este documento.
type dialogoPedirFirma struct {
	a *dialogoAbierto
	// firmantes son los campos de quienes firman, en su orden; siempre hay uno.
	firmantes []*ui.Entrada
	mensaje   *ui.AreaTexto
	// caduca y recordar son los elegidos de `caducidades` y `recordatorios`.
	caduca, recordar int
	error, hecho     string
	enviando         bool
	pedidas          [][]api.PDFPeticionFirma
	cargadas         bool
	// privado: el PDF está en el Drive privado del dispositivo y no se puede pedir
	// firma a nadie (ver arriba).
	privado bool
	// fuera es el nombre de la persona cuando es de otra organización, mientras se
	// pregunta si compartir el PDF por Drive, y confirmar lo que se manda si dice que sí.
	fuera, confirmar string
}

func nuevoDialogoPedirFirma(a *dialogoAbierto) *dialogoPedirFirma {
	// Los campos son los de la suite tal cual (`<Input>` y `<Textarea>` en un
	// `FieldGroup`), no los compactos del resto de diálogos: así está la web.
	d := &dialogoPedirFirma{a: a, privado: sinServidor(a.p.doc)}
	d.firmantes = []*ui.Entrada{d.nuevoFirmante()}
	d.mensaje = ui.NuevaAreaTexto("")
	d.mensaje.Filas = 3
	d.recargar()
	return d
}

// recargar trae las pedidas de ESTE documento.
func (d *dialogoPedirFirma) recargar() {
	doc := d.a.p.doc
	if doc == nil || doc.pdf == nil || d.privado {
		return
	}
	go func() {
		ctx, parar := context.WithTimeout(d.a.p.ctx, plazo)
		defer parar()
		ps, err := doc.pdf.PeticionesFirma(ctx)
		fyne.Do(func() {
			d.cargadas, d.pedidas = true, nil
			if err == nil {
				d.pedidas = ps.PedidasDe(doc.Ruta())
			}
			d.a.rehacer()
		})
	}()
}

func (d *dialogoPedirFirma) enviar() {
	doc := d.a.p.doc
	quienes := d.quienes()
	if doc == nil || len(quienes) == 0 || d.enviando || d.privado {
		return
	}
	d.enviando, d.error, d.hecho = true, "", ""
	d.a.rehacer()
	pide := api.PDFPedirFirma{
		Firmantes: quienes, Mensaje: strings.TrimSpace(d.mensaje.Texto()), Confirmar: d.confirmar,
		CaducaDias: caducidades[d.caduca].dias, RecordarDias: recordatorios[d.recordar].dias,
	}
	nombre := cmp.Or(d.fuera, quienes[0])
	go func() {
		ctx, parar := context.WithTimeout(d.a.p.ctx, plazo)
		defer parar()
		err := doc.pdf.PedirFirma(ctx, doc.Ruta(), pide)
		fyne.Do(func() {
			d.enviando = false
			if quien, conf, ok := api.PDFFirmaDeFuera(err); ok {
				d.fuera, d.confirmar = cmp.Or(quien, quienes[0]), conf
			} else if err != nil {
				d.error = d.a.p.mensajeDeError(err, "pdf.error.apply")
			} else {
				clave := "pdf.dialog.pedirFirma.sent"
				if len(quienes) > 1 {
					clave = "pdf.dialog.pedirFirma.sentChain"
				}
				d.hecho = d.a.p.tv(clave, i18n.Vars{"name": nombre})
				d.firmantes = []*ui.Entrada{d.nuevoFirmante()}
				d.mensaje.PonerTexto("")
				d.fuera, d.confirmar = "", ""
				d.recargar()
			}
			d.a.rehacer()
		})
	}()
}

// traer se trae la copia firmada por alguien de otra organización y la abre.
func (d *dialogoPedirFirma) traer(id string) {
	doc := d.a.p.doc
	if doc == nil {
		return
	}
	go func() {
		ctx, parar := context.WithTimeout(d.a.p.ctx, plazo)
		defer parar()
		x, err := doc.pdf.TraerFirmado(ctx, id)
		fyne.Do(func() {
			if err != nil {
				d.error = d.a.p.mensajeDeError(err, "pdf.error.apply")
				d.a.rehacer()
				return
			}
			d.a.cerrar()
			if d.a.p.AlAbrirRuta != nil {
				d.a.p.AlAbrirRuta(x.RutaFirmada)
			}
		})
	}()
}

func (d *dialogoPedirFirma) cancelar(id string) {
	doc := d.a.p.doc
	if doc == nil {
		return
	}
	go func() {
		ctx, parar := context.WithTimeout(d.a.p.ctx, plazo)
		defer parar()
		err := doc.pdf.CancelarFirma(ctx, id)
		fyne.Do(func() {
			if err != nil {
				d.error = d.a.p.mensajeDeError(err, "pdf.error.apply")
				d.a.rehacer()
				return
			}
			d.recargar()
		})
	}()
}

// tonoDeEstado es `tonoDeEstado` de la web: lo que espera respuesta en informativo, lo
// firmado en éxito, lo rechazado en peligro, lo caducado en aviso y lo que ya no corre
// —cancelada, o esperando su turno— en neutro.
func tonoDeEstado(estado string) ui.Tono {
	switch estado {
	case api.PDFFirmaPendiente:
		return ui.InsigniaInfo
	case api.PDFFirmaFirmada:
		return ui.InsigniaExito
	case api.PDFFirmaRechazada:
		return ui.InsigniaPeligro
	case api.PDFFirmaVencida:
		return ui.InsigniaAviso
	default:
		return ui.InsigniaNeutra
	}
}

func (d *dialogoPedirFirma) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	if d.privado {
		// `InlineHelp tone="info"` con el porqué, y solo «Cerrar»: no hay nada que enviar.
		aviso := ui.NuevaAyudaEnLinea(a.t("pdf.device.requests")).ConTono(ui.AyudaInfo)
		aviso.Resize(ui.MedidaAyudaEnLinea(aviso, ancho))
		cerrar := ui.NuevoBoton(a.t("pdf.cancel"), a.cerrar).Con(ui.Fantasma, ui.TallaSM)
		fila := container.New(ui.Fila{Hueco: tema.Espacio(2)}, cerrar)
		return container.New(ui.Columna{Hueco: tema.Espacio(3)}, aviso,
			container.New(ui.Margen{Izq: ancho - fila.MinSize().Width}, fila))
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	d.mensaje.Ancho = ancho
	partes := []fyne.CanvasObject{
		ui.NuevoParrafo(a.t("pdf.dialog.pedirFirma.help"), tema.TextoXS, ui.Normal, "text-muted", v).A(ancho),
		d.quienFirma(ancho),
		ui.GrupoCampo(a.t("pdf.dialog.pedirFirma.message"), false, d.mensaje, "", ""),
		d.plazos(ancho),
	}
	// El error y lo hecho son `FieldHint` de peligro y de éxito: con su icono, no solo
	// con el color.
	if d.error != "" {
		pista := ui.NuevaPistaCampo(d.error).ConTono(ui.AyudaPeligro)
		pista.Ancho = ancho
		partes = append(partes, pista)
	}
	if d.hecho != "" {
		pista := ui.NuevaPistaCampo(d.hecho).ConTono(ui.AyudaExito)
		pista.Ancho = ancho
		partes = append(partes, pista)
	}
	cancelar := a.cerrar
	rotulo := a.t("pdf.dialog.pedirFirma.send")
	if d.fuera != "" {
		// `InlineHelp tone="info"`: quién es y qué va a pasar.
		aviso := ui.NuevaAyudaEnLinea(a.t("pdf.dialog.pedirFirma.external.help")).
			ConTono(ui.AyudaInfo).
			ConTitulo(a.p.tv("pdf.dialog.pedirFirma.external.title", i18n.Vars{"name": d.fuera}))
		// Se mide ya a su ancho: su alto depende de en cuántas líneas se reparte.
		aviso.Resize(ui.MedidaAyudaEnLinea(aviso, ancho))
		partes = append(partes, aviso)
		cancelar = func() { d.fuera, d.confirmar = "", ""; a.rehacer() }
		rotulo = a.t("pdf.dialog.pedirFirma.external.confirm")
	}
	cerrar := ui.NuevoBoton(a.t("pdf.cancel"), cancelar).Con(ui.Fantasma, ui.TallaSM)
	if d.enviando {
		rotulo = a.t("pdf.working")
	}
	enviar := ui.NuevoBoton(rotulo, d.enviar).Con(ui.Primario, ui.TallaSM)
	enviar.Inerte = d.enviando
	a.enviar = d.enviar
	fila := container.New(ui.Fila{Hueco: tema.Espacio(2)}, cerrar, enviar)
	partes = append(partes, container.New(ui.Margen{Izq: ancho - fila.MinSize().Width}, fila))

	lista := []fyne.CanvasObject{ui.NuevoRotulo(a.t("pdf.dialog.pedirFirma.list"), tema.TextoXS, ui.SemiNegrita, "text")}
	if d.cargadas && len(d.pedidas) == 0 {
		lista = append(lista, notaDialogo(a.t("pdf.dialog.pedirFirma.none"), ancho))
	}
	for _, grupo := range d.pedidas {
		lista = append(lista, d.grupo(grupo, ancho))
	}
	partes = append(partes, container.New(ui.Margen{Arr: tema.Espacio(3)},
		container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, lista...)))
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, partes...)
}

// fila es una pedida: a quién, cómo va (su insignia) y lo que se puede hacer con ella,
// con los botones fantasma `xs` de la web.
func (d *dialogoPedirFirma) fila(x api.PDFPeticionFirma, enCadena bool, ancho float32) fyne.CanvasObject {
	a := d.a
	estado := ui.NuevaInsignia(a.t("pdf.signatureRequest.status."+x.Estado), tonoDeEstado(x.Estado))
	acciones := []fyne.CanvasObject{estado}
	boton := func(clave string, alPulsar func()) {
		acciones = append(acciones, ui.NuevoBoton(a.t(clave), alPulsar).Con(ui.Fantasma, ui.TallaXS))
	}
	switch x.Estado {
	case api.PDFFirmaFirmada:
		if x.Externo && x.RutaFirmada == "" {
			id := x.ID
			boton("pdf.dialog.pedirFirma.fetchSigned", func() { d.traer(id) })
		}
		if x.RutaFirmada != "" {
			ruta := x.RutaFirmada
			boton("pdf.dialog.pedirFirma.openSigned", func() {
				a.cerrar()
				if a.p.AlAbrirRuta != nil {
					a.p.AlAbrirRuta(ruta)
				}
			})
		}
	case api.PDFFirmaPendiente:
		id := x.ID
		boton("pdf.dialog.pedirFirma.cancel", func() { d.cancelar(id) })
	}
	derecha := container.New(filaCentrada{hueco: tema.Espacio(2)}, acciones...)
	texto := x.CorreoDestino
	if enCadena {
		texto = strconv.Itoa(x.Turno+1) + ". " + texto
	}
	quien := ui.NuevoRotulo(texto, tema.TextoXS, ui.Normal, "text")
	quien.Truncar = true
	cabe := min(ui.Medir(texto, tema.TextoXS, ui.Normal).Width, ancho-derecha.MinSize().Width-tema.Espacio(2))
	// `items-center`: el correo a media altura de la insignia y los botones.
	return container.NewBorder(nil, nil, container.NewCenter(container.New(anchoFijo{ancho: cabe}, quien)), derecha)
}
