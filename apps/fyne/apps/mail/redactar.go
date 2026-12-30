// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"cmp"
	"context"
	"errors"
	"mime"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Escribir, responder y reenviar (MailApp.tsx + ComposeModal.tsx), en el Buzón

// Remitente es lo que el redactor necesita del servidor: la firma, las direcciones
// «De», y enviar, guardar y deshacer. Lo cumple *api.Mail.
type Remitente interface {
	Signature(ctx context.Context) (string, error)
	SetSignature(ctx context.Context, firma string) error
	Aliases(ctx context.Context) (principal string, alias []api.MailAlias, err error)
	Send(ctx context.Context, de string, destinatarios []string, crudo []byte, undoSegundos int) (api.MailEnvio, error)
	SaveDraft(ctx context.Context, id, de string, crudo []byte) (api.MailMessage, error)
	CancelOutbound(ctx context.Context, id string) error
	// Programar: el envío con hora, la lista de pendientes y el cambio de hora.
	Schedule(ctx context.Context, de string, destinatarios []string, crudo []byte, cuando time.Time) (api.MailEnvio, error)
	Scheduled(ctx context.Context) ([]api.MailScheduled, error)
	Reschedule(ctx context.Context, id string, cuando time.Time) error
}

var _ Remitente = (*api.Mail)(nil)

// redaccion es el redactor abierto con su estado de trabajo.
type redaccion struct {
	privado         *privateDraftEditor
	r               *Redactor
	d               *ui.Dialogo
	guardar, enviar *ui.Boton
	descartar       *ui.Boton
	// enviarArchivar es «Enviar y archivar» (solo al contestar) y archivar, si el envío
	// en curso salió de él: tras salir se archiva la conversación contestada.
	enviarArchivar *ui.Boton
	archivar       bool
	// reloj es «Programar envío»: oculto mientras el «De» es una cuenta externa.
	reloj    *ui.BotonIcono
	formato  *ui.BotonIcono
	adjuntar *ui.Boton
	firmas   *ui.Boton
	// plantillas es nil en un correo que no las tiene (plantillas.go).
	plantillas *ui.Boton
	// minimizada: el diálogo está guardado a un lado y al pie queda su pestaña (minimizar.go).
	minimizada          bool
	minimizar           *ui.Boton
	enviando, guardando bool
	pararAuto           func()
	pararCopia          func()
	// auto es que el guardado en marcha es el automático: no apaga «Enviar», que lo espera.
	// alAcabar es lo que se pidió entretanto, y guardadoA, la hora del último.
	// cierraTras es que lo pedido es guardar y cerrar: gira ese botón y no «Enviar».
	auto       bool
	alAcabar   func()
	cierraTras bool
	guardadoA  time.Time
	pie        *pieRedactor
	cajaPie    *fyne.Container
	// preparando son las tandas de ficheros que se están leyendo o reduciendo.
	preparando int
	// cambios cuenta las ediciones: un guardado que acaba solo borra la copia local si
	// nada ha cambiado desde que salió.
	cambios int
	// La libreta se pide una vez por redacción (`libreta !== null || fallo`).
	libreta        []EntradaLibreta
	falloLibreta   bool
	libretaAbierta *dialogoLibreta
	// siguiente es el correo que se pidió con este abierto: se abre al cerrarse (`cerrar`).
	siguiente *Borrador
	// alEnviar y alSalir son los de una respuesta rápida, que se envía sin redactor a la
	// vista (respuesta_rapida.go): de `r` solo existe el borrador, y ni el diálogo ni los
	// botones. Nil, es un redactor.
	alEnviar func(enviando bool)
	alSalir  func()
}

// esRapida dice si se envía sin redactor.
func (rd *redaccion) esRapida() bool { return rd.alSalir != nil }

// puedeArchivar dice si «Enviar y archivar» sale: una cuenta externa no archiva al enviar, y
// lo que quedó sin confirmar solo se reintenta.
func (rd *redaccion) puedeArchivar() bool { return rd.r.B.Cuenta == "" && !rd.estaSinConfirmar() }

// nombresPropios lo cumple un correo en el que cada dirección es una cuenta con su nombre, como
// el de Sytue Office. En la suite, el nombre es el de la persona (`Buzon.Nombre`).
type nombresPropios interface {
	NombreDe(direccion string) string
}

// cargarIdentidad pide la firma, el nombre y las direcciones «De». Best-effort, como en la
// web: sin ellos la bandeja sigue.
func (b *Buzon) cargarIdentidad() {
	if b.Nombre != nil {
		pedir(b, b.Nombre, func(n string, err error) {
			if err == nil {
				b.nombre = strings.TrimSpace(n)
			}
		})
	}
	pedir(b, b.S.Signature, func(f string, err error) {
		if err == nil {
			b.firma = f
		}
	})
	pedir(b, func(ctx context.Context) ([]string, error) {
		p, a, err := b.S.Aliases(ctx)
		ds := make([]string, 0, 1+len(a))
		ds = append(ds, p)
		for _, x := range a {
			ds = append(ds, x.Address)
		}
		return ds, err
	}, func(ds []string, err error) {
		if err != nil || len(ds) == 0 {
			return
		}
		b.principal, b.alias = ds[0], ds[1:]
		// La dirección nombra el buzón de Sytue en «Buzones».
		b.P.Menu.TituloSytue = b.principal
		b.P.Refrescar()
	})
}

// opcionesDe es `fromOptions`: la principal, los alias y los buzones compartidos o
// delegados con permiso de envío, sin repetir ni vacíos.
func (b *Buzon) opcionesDe() []string {
	var out []string
	todas := append([]string{b.principal}, b.alias...)
	for _, x := range b.compartidos {
		if x.Permission != "read" {
			todas = append(todas, x.Address)
		}
	}
	for _, d := range todas {
		if d != "" && !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	return out
}

// remitentesDe son las opciones del «De» con las cuentas externas que envían detrás
// (`remitentes`): el resumen primero, que manda, y la recién conectada que aún no trae.
func (b *Buzon) remitentesDe() []OpcionDe {
	cuentas := make([]api.ExternalMailAccount, 0, len(b.resumenExternas)+len(b.cuentasDialogo))
	for _, c := range b.resumenExternas {
		cuentas = append(cuentas, c.ExternalMailAccount)
	}
	cuentas = append(cuentas, b.cuentasDialogo...)
	return remitentes(b.opcionesDe(), cuentas)
}

// Redactar es «Redactar»: un mensaje nuevo con la firma debajo.
//
// En un buzón compartido con permiso de envío, sale desde su dirección (`openCompose`).
func (b *Buzon) Redactar() {
	// Lo que quedó en el equipo sin subir va primero: es lo que se estaba escribiendo.
	if b.redaccion == nil && b.restaurarCopia() {
		return
	}
	// Con la carpeta de una cuenta a la vista, se escribe desde esa cuenta.
	if b.redactarExterno() {
		return
	}
	b.empezar(Borrador{De: b.deCompartido(), Cuerpo: ConFirma("", b.firmaDe(b.deCompartido()), false)})
}

// empezar abre el redactor con un mensaje nuevo, una respuesta o un reenvío. Aquí entra
// «Copia para mí», y solo aquí: un borrador, un envío deshecho o «usar como nuevo» ya traen
// sus destinatarios.
func (b *Buzon) empezar(br Borrador) {
	propia := cmp.Or(br.De, b.principal)
	cc, cco := ConCopiaParaMi(br.Para, br.Cc, br.Cco, propia, b.copiaParaMi())
	if cc != br.Cc || cco != br.Cco {
		br.Cc, br.Cco, br.CopiaPropia = cc, cco, propia
	}
	b.abrirRedactor(br)
}

// responder es `handleReply`: con el cuerpo COMPLETO si ya se leyó —si no, la cita
// saldría cortada en el extracto—.
func (b *Buzon) responder(m Mensaje, modo Respuesta) {
	b.responderCitando(m, modo, b.cuerpos[m.ID].Texto)
}

// responderCitando es responder con ese texto como cita: el cuerpo entero, o solo lo elegido.
func (b *Buzon) responderCitando(m Mensaje, modo Respuesta, completo string) {
	br, firma := b.respuestaA(m, modo, completo)
	br.Cuerpo = ConFirma(br.Cuerpo, firma, false)
	b.empezar(br)
}

// respuestaA es la respuesta a un mensaje, aún sin firmar, y la firma que lleva.
func (b *Buzon) respuestaA(m Mensaje, modo Respuesta, completo string) (br Borrador, firma string) {
	// Lo de una cuenta externa se contesta desde ella, que es a quien escribieron.
	if a, ok := b.cuentaQueContesta(m); ok {
		br = BorradorDeRespuesta(b.P.T, b.P.Locale, m, modo, a.Address, completo)
		br.De, br.Cuenta = a.Address, a.InstanceID
		return br, b.firmaDe("")
	}
	br = BorradorDeRespuesta(b.P.T, b.P.Locale, m, modo, b.principal, completo)
	if de := b.deCompartido(); de != "" {
		br.De = de
	}
	// El original de un buzón compartido es de otra cuenta: la marca en lote solo
	// toca las propias y la flecha saldría aquí sin llegar al servidor.
	if b.compartido != nil {
		br.Responde = ""
	}
	return br, b.firmaDe(br.De)
}

// abrirBorrador es `openDraft`: en Borradores, abrir una fila reabre el redactor con
// su contenido completo (del .eml: el sobre no lleva la copia oculta). Si el .eml no
// baja, no se abre: con el extracto, el autoguardado escribiría encima del bueno.
func (b *Buzon) abrirBorrador(m Mensaje) {
	// El que está minimizado puede ser este mismo: abrirlo del servidor perdería lo último.
	if rd := b.redaccion; rd != nil && rd.minimizada && rd.r.B.ID == m.ID {
		b.restaurarRedactor(rd)
		return
	}
	pedir(b, func(ctx context.Context) (eml.Mensaje, error) { return b.leerMensaje(ctx, m.ID) }, func(x eml.Mensaje, err error) {
		if err != nil && x.Asunto == "" && x.Texto == "" {
			t := b.P.T
			b.avisarConAccion(ui.AvisoPeligro, t.T("compose.draftOpenFailed", nil), t.T("compose.draftOpenFailedBody", nil),
				"common.retry", func() { b.abrirBorrador(m) })
			return
		}
		br := borradorDe(x)
		br.ID = m.ID
		b.abrirRedactor(br)
	})
}

// borradorDe es lo escrito en un .eml, para seguir con ello en el redactor.
func borradorDe(x eml.Mensaje) Borrador {
	campo := func(ds []string) string {
		fichas := make([]string, len(ds))
		for i, d := range ds {
			fichas[i] = conNombre(x.Nombres[strings.ToLower(d)], d)
		}
		return strings.Join(fichas, ", ")
	}
	br := Borrador{
		De: x.De, Para: campo(x.Para), Cc: campo(x.Cc), Cco: campo(x.Cco),
		Asunto: x.Asunto, Cuerpo: strings.ReplaceAll(x.Texto, "\r\n", "\n"), HTML: x.HTML,
		Adjuntos: adjuntosDe(x.Adjuntos), EnRespuestaA: x.EnRespuestaA, Referencias: x.Referencias,
	}
	if strings.TrimSpace(br.Cuerpo) == "" && x.HTML != "" {
		br.Cuerpo = htmltext.Text(x.HTML)
	}
	return br
}

// abrirRedactor monta el diálogo. Solo uno a la vez: el segundo sustituye al primero,
// que se guarda antes si tenía algo.
func (b *Buzon) abrirRedactor(br Borrador) {
	b.P.CerrarCajon()
	lienzo := b.P.Lienzo()
	if lienzo == nil {
		return
	}
	if rd := b.redaccion; rd != nil {
		// Lo abre `cerrar` cuando este se cierre: ahora mismo o, si aún se está enviando o
		// guardando, cuando lo escrito esté a salvo. Vale el último que se pide.
		rd.siguiente = &br
		b.cerrarGuardando(rd)
		return
	}
	rutas := br.Rutas
	br.Rutas = nil // una vez: reabierto, el borrador ya los trae adjuntos
	t := b.P.T
	ancho := AnchoCuerpoDialogo(ui.DialogoLG, lienzo.Size().Width)
	rd := &redaccion{r: NuevoRedactorDe(t, b.P.Locale, br, b.remitentesDe(), ancho, lienzo.Size().Width), privado: privateDraftFor(b.S)}
	// Las herramientas y «Guardar borrador» son `Button variant="ghost" iconOnly`
	// de talla por defecto (31,5), y su glifo, el de la web: 20 el de «Aa», adjuntar,
	// plantillas y firmas (`<Icon>` a secas) y 16 el del reloj, descartar y guardar; «Enviar» conserva el rótulo y la jerarquía principal.
	rd.descartar = ui.NuevoBoton(t.T("compose.discard", nil), func() { b.descartar(rd) }).Con(ui.Fantasma, ui.TallaMD)
	rd.descartar.Rotulo, rd.descartar.SoloIcono = rd.descartar.Texto, true
	// Del catálogo y no un `Glifo` a mano: ese no se apaga con el botón.
	rd.descartar.ConIcono(iconos.Papelera, TallaGlifoLector)
	rd.guardar = ui.NuevoBoton(t.T("compose.saveDraft", nil), func() { b.guardarBorrador(rd, false, true) }).
		Con(ui.Fantasma, ui.TallaMD)
	rd.guardar.Rotulo, rd.guardar.SoloIcono, rd.guardar.Icono, rd.guardar.TamIcono =
		rd.guardar.Texto, true, iconos.Guardar, TallaGlifoLector
	rd.enviar = ui.NuevoBoton(t.T("compose.send", nil), func() { rd.archivar = false; b.enviar(rd, avisosVistos{}) }).Con(ui.Primario, ui.TallaMD)
	// «Enviar y archivar» al contestar, como en la web: secundario, junto a «Enviar». Se
	// ve o no según el «De» de ahora (pintarBotonesRedactor).
	if br.Responde != "" && b.P.Acciones.Archivar != nil {
		rd.enviarArchivar = ui.NuevoBoton(t.T("compose.sendAndArchive", nil), func() {
			rd.archivar = true
			b.enviar(rd, avisosVistos{})
		}).Con(ui.Secundario, ui.TallaMD)
	}
	// El reloj es un conmutador (`aria-expanded`, y `bg-selected` mientras el panel está
	// abierto): por eso es el botón de icono del cromo, que sí sabe estar pulsado, con
	// el lado de un `iconOnly` de talla por defecto.
	reloj := ui.NuevoBotonIcono(iconos.Ninguno, t.T("compose.schedule", nil), nil)
	reloj.Glifo = Glifo(RelojD, TallaGlifoLector, "primary-text", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	reloj.Lado, reloj.TamIcono, reloj.Radio = ui.AltoCampo(ui.CampoMD), TallaGlifoLector, tema.Forma("radius-control")
	reloj.Trazo, reloj.TrazoEncima, reloj.FondoEncima, reloj.FondoActivo = "primary-text", "", "bg-subtle", "border"
	// Abierto, `bg-selected text-text`: sin `FondoPulsado` no se veía nada.
	reloj.FondoPulsado = "selected"
	reloj.AlPulsar = func() {
		rd.r.AlternarProgramar()
		reloj.Pulsado = rd.r.verProgramar
		reloj.Refresh()
		if rd.r.verProgramar {
			// El panel es lo último del redactor: en un correo con texto salía por debajo de
			// lo que se ve, y parecía que el reloj no hacía nada.
			rd.d.Desplazador().ScrollToBottom()
			if c := b.P.Lienzo(); c != nil {
				c.Focus(rd.r.cuando.fecha)
			}
		}
	}
	rd.r.AlProgramar = func(cuando time.Time, ok bool) { b.programar(rd, cuando, ok) }
	// «Adjuntar» es un menú que se abre HACIA ARRIBA (`side="top"`): vive en el pie.
	adjuntar := ui.NuevoBoton(t.T("compose.attach", nil), nil).Con(ui.Fantasma, ui.TallaMD)
	adjuntar.Rotulo, adjuntar.SoloIcono, adjuntar.Icono, adjuntar.TamIcono = adjuntar.Texto, true, iconos.Mas, iconos.TallaLG
	adjuntar.AlPulsar = func() { b.menuAdjuntar(rd).Mostrar(adjuntar) }
	// «Aa» es «Formato del texto»: pliega o despliega la barra, desplegada de serie y
	// recordada (en la web, por navegador; aquí, en las preferencias de la app).
	formato := ui.NuevoBotonIcono(iconos.Texto, t.T("compose.formatting", nil), nil)
	formato.Lado, formato.TamIcono, formato.Radio = ui.AltoCampo(ui.CampoMD), iconos.TallaLG, tema.Forma("radius-control")
	formato.Trazo, formato.TrazoEncima, formato.FondoEncima, formato.FondoActivo = "primary-text", "", "bg-subtle", "border"
	formato.FondoPulsado = "" // en la web solo lleva `aria-pressed`, que `Button` no pinta
	rd.r.VerFormato = b.formatoVisible()
	formato.Pulsado = rd.r.VerFormato
	formato.AlPulsar = func() {
		rd.r.AlternarFormato()
		formato.Pulsado = rd.r.VerFormato
		formato.Refresh()
		b.recordarFormato(rd.r.VerFormato)
	}
	rd.adjuntar, rd.formato = adjuntar, formato
	derecha := []fyne.CanvasObject{rd.guardar, rd.enviar}
	estirar := []fyne.CanvasObject{rd.enviar}
	if rd.enviarArchivar != nil {
		derecha = []fyne.CanvasObject{rd.guardar, rd.enviarArchivar, rd.enviar}
		estirar = []fyne.CanvasObject{rd.enviarArchivar, rd.enviar}
	}
	izquierda := []fyne.CanvasObject{formato, adjuntar, reloj, rd.descartar}
	if len(b.firmasExtra()) > 0 {
		firmas := ui.NuevoBoton(t.T("signature.title", nil), nil).Con(ui.Fantasma, ui.TallaMD)
		firmas.Rotulo, firmas.SoloIcono, firmas.Icono, firmas.TamIcono = firmas.Texto, true, iconos.Lapiz, iconos.TallaLG
		firmas.AlPulsar = func() { b.menuFirmas(rd).Mostrar(firmas) }
		rd.firmas = firmas
		izquierda = slices.Insert(izquierda, 2, fyne.CanvasObject(firmas))
	}
	// «Plantillas» va entre «Adjuntar» y las firmas, y se leen cada vez que se redacta.
	if rd.plantillas = b.botonPlantillas(rd); rd.plantillas != nil {
		izquierda = slices.Insert(izquierda, 2, fyne.CanvasObject(rd.plantillas))
		b.leerPlantillas()
	}
	pie := &pieRedactor{
		ancho: ancho, izquierda: izquierda, derecha: derecha, estirar: estirar,
		estado: ui.NuevoRotulo("", tema.TextoXS, ui.Normal, "text-subtle"),
	}
	cajaPie := container.New(pie, append(slices.Concat(izquierda, derecha), pie.estado)...)
	rd.pie, rd.cajaPie = pie, cajaPie
	// Programar es de la cola de Sytue: desde una cuenta externa no se ofrece.
	rd.reloj = reloj
	ponerReloj := func() {
		if rd.r.B.Cuenta != "" {
			reloj.Hide()
		} else {
			reloj.Show()
		}
		reloj.Pulsado = rd.r.verProgramar
		if rd.enviarArchivar != nil {
			verlo(rd.enviarArchivar, rd.puedeArchivar())
		}
		cajaPie.Refresh()
	}
	ponerReloj()
	rd.r.firma = b.firmaAlAbrir(rd.r.B)
	rd.r.AlCambiarDe = func() {
		ponerReloj()
		if len(b.firmasExtra()) > 0 {
			rd.r.PonerFirma(b.firmaDe(rd.r.B.De), false)
		}
	}
	rd.d = ui.NuevoDialogo(TituloRedactor(t, br.Asunto, br.ID != ""), rd.r.Objeto()).
		Con(ui.DialogoLG, cajaPie)
	rd.d.RotuloCerrar = t.T("ui.close", nil)
	// Clic fuera y Escape GUARDAN y cierran; el aspa pregunta.
	// Con un adjunto a medio leer no se cierra: se perdería sin decirlo, y es un momento.
	rd.d.AlCerrar = func() { b.cerrarGuardando(rd) }
	rd.d.AlPulsarAspa = func() {
		if rd.preparando == 0 {
			b.aspaRedactor(rd)
		}
	}
	rd.minimizar = ui.NuevoBoton(t.T("compose.minimize", nil), func() { b.minimizar(rd) }).Con(ui.Fantasma, ui.TallaSM)
	rd.minimizar.Rotulo, rd.minimizar.SoloIcono, rd.minimizar.Icono, rd.minimizar.TamIcono =
		rd.minimizar.Texto, true, iconos.Menos, iconos.TallaMD
	rd.d.AccionCabecera = rd.minimizar
	rd.d.Foco = rd.r.Foco()
	rd.r.AlCambiar = func() {
		if rd.privado != nil {
			rd.privado.generation++
		}
		rd.cambios++
		b.programarCopia(rd)
		b.programarAutoguardado(rd)
	}
	// ⌘/Ctrl+Intro es «Enviar» a secas, aunque antes se probara «Enviar y archivar».
	rd.r.AlEnviar = func() { rd.archivar = false; b.enviar(rd, avisosVistos{}) }
	rd.r.AlPegar = func(texto string) { b.pegar(rd, texto) }
	rd.r.Esperar = b.Esperar
	if b.ElegirImagenes != nil {
		rd.r.AlImagenDelEquipo = func() { b.imagenDelEquipo(rd) }
	}
	if b.Asistir != nil {
		rd.r.ConAsistente(b.Asistir, string(b.P.Locale))
	}
	if b.Libreta != nil {
		rd.r.AlLibreta = func(c *CampoDirecciones) { b.verLibreta(rd, c) }
		rd.r.ConLibreta(true)
	}
	buscadores := map[*CampoDirecciones]func(string){}
	rd.r.AlBuscar = func(c *CampoDirecciones, q string) {
		if buscadores[c] == nil {
			buscadores[c] = b.sugeridor(c)
		}
		buscadores[c](q)
	}
	// El diálogo se mide al abrirse: si la columna crece, hay que volver a medirlo, o el
	// cuerpo se sale por debajo del pie.
	rd.r.AlCrecer = rd.d.Recolocar
	// En el teléfono se abre a toda la altura: es una pantalla en la que se escribe.
	rd.d.AltoEnTelefono, rd.d.AlTeclado, rd.r.Pagina = true, rd.r.PonerTeclado, rd.d.Desplazador
	b.redaccion = rd
	rd.d.Mostrar(lienzo)
	if rd.r.original != "" {
		b.avisar(ui.AvisoInfo, "reader.plainTextOnly", nil)
	}
	b.adjuntarRutas(rd, rutas)
}

// menuAdjuntar son las dos vías de adjuntar: del equipo y de Drive.
//
// ponytail: «Adjuntar de Drive» se ofrece solo si la app tiene Drive (`ConDrive`, o
// `ConDriveCifrado` en el buzón privado).
func (b *Buzon) menuAdjuntar(rd *redaccion) *ui.Menu {
	t := b.P.T
	elementos := []fyne.CanvasObject{
		ui.NuevoElementoMenu(t.T("compose.attachFromDevice", nil), iconos.Mas, func() { b.adjuntarDelEquipo(rd) }),
	}
	if b.Explorador != nil {
		elementos = append(elementos,
			ui.NuevoElementoMenu(t.T("compose.attachFromDrive", nil), iconos.Rejilla, func() { b.elegirDeDrive(rd) }))
	}
	m := ui.NuevoMenu(elementos...)
	m.Rotulo, m.AlInicio, m.Arriba = t.T("compose.attach", nil), true, true
	return m
}

// adjuntarDelEquipo es `handleFilesChosen`: el panel de abrir del sistema, y cada
// fichero leído entero al borrador. Cancelar no dice nada. El mensaje que no cabe en
// el JSON de 1 MiB del servicio sale subido aparte (`api.Mail` lo decide al enviar).
//
// ponytail: sin el tope por fichero de la web (2 GB, `MAX_ATTACHMENT_MB`), que es el
// mismo `MAX_MESSAGE_MB` del servicio: lo dice el envío si se pasa.
func (b *Buzon) adjuntarDelEquipo(rd *redaccion) {
	if b.ElegirFicheros == nil {
		return
	}
	pedir(b, func(context.Context) ([]string, error) { return b.ElegirFicheros() }, func(rutas []string, err error) {
		if err != nil {
			b.avisar(ui.AvisoPeligro, "compose.attachFailed", nil)
			return
		}
		b.adjuntarRutas(rd, rutas)
	})
}

// imagenDelEquipo es «Desde este dispositivo» del panel de imagen: el selector del
// sistema filtrado a imágenes (`accept="image/*"`) y cada una elegida, dentro del texto
// donde está el cursor. Cancelar no dice nada.
//
// ponytail: sin el tope de `MAX_IMAGEN_EMBEBIDA`, que es el mismo de un adjunto (el
// de `adjuntarDelEquipo`): lo dice el envío si se pasa.
func (b *Buzon) imagenDelEquipo(rd *redaccion) {
	var fuera []string
	pedir(b, func(context.Context) ([]eml.Adjunto, error) {
		rutas, err := b.ElegirImagenes()
		if err != nil {
			return nil, err
		}
		var as []eml.Adjunto
		as, fuera, _ = leerAdjuntos(rutas, false)
		return as, nil
	}, func(as []eml.Adjunto, err error) {
		if err != nil {
			b.avisar(ui.AvisoPeligro, "compose.attachFailed", nil)
			return
		}
		b.avisarFuera(fuera)
		if b.redaccion != rd {
			return // el redactor se cerró mientras
		}
		for _, a := range as {
			if strings.HasPrefix(a.Tipo, "image/") {
				rd.r.InsertarImagen(a)
			}
		}
	})
}

// tipoPorExtension es el tipo de un fichero por su extensión; si no se sabe,
// `application/octet-stream`.
func tipoPorExtension(nombre string) string {
	if tipo := mime.TypeByExtension(filepath.Ext(nombre)); tipo != "" {
		return tipo
	}
	return "application/octet-stream"
}

// cerrar retira el redactor sin más.
func (b *Buzon) cerrar(rd *redaccion) {
	if rd.esRapida() {
		rd.alSalir()
		return
	}
	if rd.pararAuto != nil {
		rd.pararAuto()
	}
	if rd.pararCopia != nil {
		rd.pararCopia()
	}
	rd.d.Cerrar()
	if b.redaccion == rd {
		b.redaccion = nil
		b.P.Minimizado(nil)
		if br := rd.siguiente; br != nil {
			rd.siguiente = nil
			b.abrirRedactor(*br)
		}
	}
}

// cerrarGuardando es `handleClose`: lo escrito se guarda como borrador y se cierra.
//
// Con la copia hecha en el equipo no espera al servicio, a diferencia de la web: el diálogo
// se va ya y el borrador se escribe detrás. Sin ella, se cierra cuando el servicio lo tiene;
// si no lo coge, el redactor sigue abierto y se dice.
func (b *Buzon) cerrarGuardando(rd *redaccion) {
	if rd != nil && rd.preparando > 0 {
		return
	}
	if rd != nil && rd.privado != nil {
		b.cerrarBorradorPrivado(rd, false)
		return
	}
	// En pleno envío decide lo que pase con él: si sale, el redactor se cierra solo; si no,
	// lo escrito tiene que seguir delante.
	if !b.redaccionVigente(rd) || rd.enviando {
		return
	}
	if rd.r.B.ConContenido() {
		// La copia va antes que nada: si el servidor no contesta, es lo único que queda.
		if ok, fuera := b.guardarCopia(rd); !ok || fuera > 0 {
			b.guardarBorrador(rd, true, true)
			return
		}
		if rd.guardando {
			// El guardado en marcha aún no ha contestado: «Redactar» no la recupera hasta
			// entonces, o el borrador saldría dos veces.
			b.copiaEnVuelo(rd.r.B.Copia)
		} else {
			b.guardarBorrador(rd, false, false)
		}
	}
	b.cerrar(rd)
}

// aspaRedactor es `handleCloseButtonClick`: lo único que ofrece NO guardar, así que
// pregunta. Descartar borra también el borrador que el autoguardado ya había dejado.
func (b *Buzon) aspaRedactor(rd *redaccion) {
	if rd != nil && rd.privado != nil && rd.privado.outgoing != nil {
		if !rd.enviando {
			b.confirmarDescarte(rd)
		}
		return
	}
	if rd != nil && rd.privado != nil && (rd.guardando || rd.privado.pending != nil) {
		b.cerrarBorradorPrivado(rd, false)
		return
	}
	if !b.redaccionVigente(rd) {
		return
	}
	switch {
	case rd.enviando: // lo decide el envío, como en cerrarGuardando
	case rd.r.B.ConContenido():
		b.confirmarDescarte(rd)
	default:
		b.cerrar(rd)
	}
}

// confirmarDescarte pregunta y quita lo escrito, el borrador que dejó el autoguardado y el
// que ya hubiera. Es el mismo camino para el aspa y para la papelera del pie.
func (b *Buzon) confirmarDescarte(rd *redaccion) {
	t := b.P.T
	lienzo := b.P.Lienzo()
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	cuerpo := ui.NuevoParrafo(t.T("compose.discardBody", nil), tema.TextoSM, ui.Normal, "text", v).
		A(AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width))
	var d *ui.Dialogo
	d = ui.Confirmacion(t.T("compose.discardTitle", nil), t.T("common.cancel", nil), t.T("compose.discardConfirm", nil), true,
		cuerpo, func() { d.Cerrar() }, func() {
			d.Cerrar()
			b.tirarRedaccion(rd)
		})
	d.RotuloCerrar = t.T("ui.close", nil)
	d.Mostrar(lienzo)
}

// tirarRedaccion borra lo escrito, su copia local y su borrador, y cierra.
func (b *Buzon) tirarRedaccion(rd *redaccion) {
	if !b.redaccionVigente(rd) {
		return
	}
	if rd.privado != nil && rd.privado.outgoing != nil {
		b.descartarEnvioPrivado(rd)
		return
	}
	// Autosave may have admitted this revision after the confirmation
	// opened. Its original must finish ACK before this editor can close.
	if rd.privado != nil && rd.privado.pending != nil {
		b.cerrarBorradorPrivado(rd, true)
		return
	}
	if rd.guardando {
		// Lo que se está guardando aún no tiene id: se espera para poder borrarlo.
		b.trasGuardar(rd, func() { b.tirarRedaccion(rd) })
		return
	}
	b.borrarCopia(rd.r.B.Copia)
	b.borrarBorrador(rd.r.B.ID)
	b.cerrar(rd)
}

// borrarBorrador quita de Borradores el que ya no hace falta.
func (b *Buzon) borrarBorrador(id string) {
	if id == "" {
		return
	}
	pedir(b, func(ctx context.Context) (struct{}, error) { return struct{}{}, b.S.Delete(ctx, id) },
		func(_ struct{}, err error) {
			if err == nil {
				b.alGuardarBorrador()
			}
		})
}

// trasGuardar deja algo para cuando acabe el guardado en marcha. Lo último que se pide es lo
// que vale.
func (b *Buzon) trasGuardar(rd *redaccion, f func()) {
	rd.alAcabar, rd.cierraTras = f, false
	b.pintarBotonesRedactor(rd)
}

// guardadoAcabado hace lo que esperaba a que se guardara, una sola vez.
func (b *Buzon) guardadoAcabado(rd *redaccion) {
	if f := rd.alAcabar; f != nil && !rd.guardando {
		rd.alAcabar, rd.cierraTras = nil, false
		b.pintarBotonesRedactor(rd)
		f()
	}
}

// descartar es la papelera del pie: la misma pregunta que el aspa. Vacío, cierra.
func (b *Buzon) descartar(rd *redaccion) {
	switch {
	case rd != nil && rd.privado != nil && rd.privado.outgoing != nil:
		if !rd.enviando {
			b.confirmarDescarte(rd)
		}
	case !b.redaccionVigente(rd) || rd.enviando || rd.preparando > 0:
	case rd.r.B.ConContenido() || rd.r.B.ID != "" || rd.guardando:
		b.confirmarDescarte(rd)
	default:
		b.borrarCopia(rd.r.B.Copia)
		b.cerrar(rd)
	}
}

// programarCopia deja lo escrito en el equipo a medio segundo de la última tecla, también
// con un guardado en marcha: es lo único que queda tras un cierre forzado.
//
// ponytail: con adjuntos grandes espera al autoguardado; cifrarlos enteros en cada pausa se
// notaría al escribir. Guardarlos una vez, aparte del texto, si llega a hacer falta.
func (b *Buzon) programarCopia(rd *redaccion) {
	if rd.pararCopia != nil {
		rd.pararCopia()
		rd.pararCopia = nil
	}
	if !b.redaccionVigente(rd) || rd.enviando || !b.conCopia() || pesoDe(rd.r.B.Adjuntos) > pesoCopiaRapida {
		return
	}
	ctx, ciclo := b.ctx, b.ciclo
	rd.pararCopia = b.Esperar(EsperaCopia, func() {
		if ctx.Err() == nil && ciclo == b.ciclo && b.redaccionVigente(rd) && !rd.enviando {
			b.guardarCopia(rd)
		}
	})
}

// programarAutoguardado es el autoguardado en vivo: dos segundos sin tocar nada y el
// borrador ya está en el servidor.
func (b *Buzon) programarAutoguardado(rd *redaccion) {
	if rd.pararAuto != nil {
		rd.pararAuto()
		rd.pararAuto = nil
	}
	if !b.redaccionVigente(rd) || rd.enviando || rd.guardando || !rd.r.B.ConContenido() {
		return
	}
	ctx, ciclo := b.ctx, b.ciclo
	rd.pararAuto = b.Esperar(EsperaAutoguardado, func() {
		// Stop no retira un callback que el reloj ya entregó al hilo de la interfaz.
		if ctx.Err() == nil && ciclo == b.ciclo && b.redaccionVigente(rd) && !rd.enviando {
			// Primero en el equipo, que no depende de la red: un cierre forzado después de
			// esto ya no se lleva lo escrito.
			b.guardarCopia(rd)
			//nolint:contextcheck // La vida capturada ya está validada; guardarBorrador adopta ese mismo b.ctx mediante pedir.
			b.guardarBorrador(rd, true, false)
		}
	})
}

// redaccionVigente descarta eventos ya encolados de un diálogo retirado, incluso
// cuando otro redactor se abrió en la misma cuenta.
func (b *Buzon) redaccionVigente(rd *redaccion) bool {
	return rd != nil && (b.redaccion == rd || rd.esRapida()) && b.ctx != nil && b.ctx.Err() == nil
}

// direccionesLaxas lee lo escrito sin exigir que sea válido: un borrador puede estar a
// medias (`parseAddresses` de la web).
func direccionesLaxas(s string) []string {
	fichas, actual := PartirDirecciones(s + ",")
	_ = actual
	out := make([]string, 0, len(fichas))
	for _, f := range fichas {
		if _, correo := leerFicha(f); correo != "" {
			out = append(out, correo)
		}
	}
	return out
}

// componer escribe el .eml. Un borrador admite direcciones a medias; un envío no.
func (b *Buzon) componer(br Borrador, borrador bool) (de string, s eml.Salida, crudo []byte, err error) {
	de = br.De
	// El de una cuenta externa no es de Sytue: su borrador se guarda en Sytue con la
	// principal (el envío por la cuenta no pasa por aquí).
	if de == "" || br.Cuenta != "" {
		de = b.principal
	}
	s = eml.Salida{
		De: de, Asunto: br.Asunto, Texto: TextoConDrive(b.P.T, br.Cuerpo, br.Drive), Adjuntos: br.Adjuntos,
		EnRespuestaA: br.EnRespuestaA, Referencias: br.Referencias, Borrador: borrador,
		Nombres: nombresDe(br.Para, br.Cc, br.Cco),
	}
	// Solo con la dirección propia, como la web (`isCustomFrom`): en un alias o un buzón
	// compartido, el nombre sería el de quien escribe y no el del buzón.
	if x, ok := b.S.(nombresPropios); ok {
		s.DeNombre = x.NombreDe(de)
	} else if strings.EqualFold(de, b.principal) {
		s.DeNombre = b.nombre
	}
	if br.HTML != "" {
		s.HTML = HTMLConDrive(b.P.T, br.HTML, br.Drive)
	}
	if borrador {
		s.Para, s.Cc, s.Cco = direccionesLaxas(br.Para), direccionesLaxas(br.Cc), direccionesLaxas(br.Cco)
	} else {
		for _, par := range []struct {
			de string
			a  *[]string
		}{{br.Para, &s.Para}, {br.Cc, &s.Cc}, {br.Cco, &s.Cco}} {
			ds, err := destinatariosDe(par.de)
			if err != nil {
				return de, s, nil, err
			}
			for _, d := range ds {
				*par.a = append(*par.a, d.Address)
			}
		}
	}
	crudo, err = eml.Componer(s, time.Now())
	return de, s, crudo, err
}

var (
	errDireccion       = errors.New("redactor: dirección no válida")
	errDemasiadoGrande = errors.New("redactor: los adjuntos no caben por la cuenta externa")
)

// guardarBorrador es `doSave`. Silencioso es el autoguardado: no interrumpe con un
// aviso por cada tecla, ya lo intentará el siguiente. Con `yCerrar`, es el botón
// «Guardar borrador»: avisa y cierra, y si falla lo dice y se queda abierto. Con los dos,
// es cerrar sin copia en el equipo (cerrarGuardando): solo habla si falla.
func (b *Buzon) guardarBorrador(rd *redaccion, silencioso, yCerrar bool) {
	if rd != nil && rd.privado != nil {
		b.guardarBorradorPrivado(rd, silencioso, yCerrar)
		return
	}
	if !b.redaccionVigente(rd) || rd.enviando {
		return
	}
	if rd.guardando {
		if yCerrar && rd.auto {
			// Detrás del automático, que no lleva lo último y cuyo id hay que sustituir.
			b.trasGuardar(rd, func() { b.guardarBorrador(rd, silencioso, true) })
			rd.cierraTras = true
			b.pintarBotonesRedactor(rd)
		}
		return
	}
	rd.r.soltarOriginal()
	br := rd.r.B
	de, _, crudo, err := b.componer(br, true)
	if err != nil {
		if !silencioso || yCerrar {
			b.borradorNoGuardado(rd)
		}
		return
	}
	rd.guardando, rd.auto = true, silencioso && !yCerrar
	b.pintarBotonesRedactor(rd)
	version := rd.cambios
	b.copiaEnVuelo(br.Copia)
	pedir(b, func(ctx context.Context) (api.MailMessage, error) {
		return b.S.SaveDraft(ctx, br.ID, de, crudo)
	}, func(m api.MailMessage, err error) {
		// La copia pudo nacer con el guardado ya en marcha (al cerrar el redactor).
		delete(b.copiasEnVuelo, br.Copia)
		delete(b.copiasEnVuelo, rd.r.B.Copia)
		rd.guardando = false
		if err == nil && silencioso {
			rd.guardadoA = time.Now()
		}
		b.pintarBotonesRedactor(rd)
		// Lo que se pidió mientras tanto (enviar, tirar) va detrás, con el id ya puesto.
		defer b.guardadoAcabado(rd)
		if err != nil {
			if b.guardadoSinRed(rd, err, silencioso && !yCerrar, yCerrar) {
				return
			}
			if !silencioso || yCerrar {
				b.borradorNoGuardado(rd)
			}
			return
		}
		b.borradorGuardado(rd, m.ID, version, silencioso, yCerrar)
	})
}

// borradorGuardado es lo que sigue a un guardado que ha ido bien: `version` es lo que llevaba
// (rd.cambios al pedirlo), por si se ha escrito entretanto.
func (b *Buzon) borradorGuardado(rd *redaccion, id string, version int, silencioso, yCerrar bool) {
	rd.r.B.ID = id // el servicio SUSTITUYE el borrador y le da otro id
	if rd.cambios == version {
		b.borrarCopia(rd.r.B.Copia)
	} else if rd.r.B.Copia != "" {
		// Lo escrito mientras tanto sigue solo en la copia, que aún apunta al borrador
		// que el servicio acaba de sustituir: recuperada tras un cierre forzado,
		// guardarla iría contra un id que ya no existe y dejaría otro en Borradores.
		b.guardarCopia(rd)
	}
	if rd.cambios != version && !yCerrar && rd.alAcabar == nil {
		b.programarAutoguardado(rd) // si no, «Guardado a las…» no diría la verdad
	}
	b.alGuardarBorrador()
	if !yCerrar || rd.alAcabar != nil { // se descarta: guardadoAcabado lo quita
		return
	}
	if rd.cambios != version {
		b.guardarBorrador(rd, silencioso, true) // lo escrito entretanto también
		return
	}
	if !silencioso {
		b.avisar(ui.AvisoExito, "compose.draftSaved", nil)
	}
	b.cerrar(rd)
}

// alGuardarBorrador es `onSaved`: Borradores ha cambiado. Se recarga la lista solo si
// es la que se está mirando —la web la recarga siempre, y con ello cierra el hilo que
// se estaba contestando—, y siempre los números del lateral.
func (b *Buzon) alGuardarBorrador() {
	// En «Todos los borradores» también: ahí está el borrador de Sytue que se guardó.
	if b.rolVista() == "drafts" || b.externa != nil && b.externa.Unificado == "drafts" {
		b.cargarLista()
	}
	b.refrescarContadores()
}

func (b *Buzon) pintarBotonesRedactor(rd *redaccion) {
	if rd.esRapida() {
		rd.alEnviar(rd.enviando)
		return
	}
	sinConfirmar := rd.estaSinConfirmar()
	parado := (rd.guardando && !rd.auto) || rd.preparando > 0
	rd.guardar.Cargando, rd.guardar.Inerte = rd.guardando && !rd.auto || rd.cierraTras, rd.enviando
	if sinConfirmar {
		rd.enviar.Texto = b.P.T.T("common.retry", nil)
	} else {
		rd.enviar.Texto = b.P.T.T("compose.send", nil)
	}
	rd.enviar.Cargando, rd.enviar.Inerte = rd.enviando || rd.alAcabar != nil && !rd.cierraTras, parado
	rd.descartar.Inerte = rd.enviando || parado
	b.pintarEstadoRedactor(rd)
	rd.minimizar.Inerte = !rd.sePuedeMinimizar()
	for _, x := range []*ui.Boton{rd.guardar, rd.enviar, rd.descartar, rd.minimizar} {
		x.Refresh()
	}
	rd.apagarHerramientas(rd.enviando || sinConfirmar || parado)
	if x := rd.enviarArchivar; x != nil {
		verlo(x, rd.puedeArchivar())
		x.Inerte = rd.enviando || rd.alAcabar != nil || parado
		x.Refresh()
	}
	if x := rd.r.BotonProgramar; x != nil {
		x.Inerte = parado || sinConfirmar
		x.Refresh()
	}
	if rd.cajaPie != nil {
		rd.cajaPie.Refresh()
	}
}

// apagarHerramientas apaga lo que se le hace al mensaje: durante el envío, un guardado o con
// un envío sin confirmar, la web lo desactiva todo.
func (rd *redaccion) apagarHerramientas(si bool) {
	for _, x := range []*ui.Boton{rd.adjuntar, rd.plantillas, rd.firmas} {
		if x != nil {
			x.Inerte = si
			x.Refresh()
		}
	}
	for _, x := range []*ui.BotonIcono{rd.formato, rd.reloj} {
		if x != nil {
			x.Inerte = si
			x.Refresh()
		}
	}
}

// pintarEstadoRedactor dice «Guardando…» y «Guardado a las…» en el pie. En el teléfono solo
// lo segundo, que es lo que cabe y lo que importa.
func (b *Buzon) pintarEstadoRedactor(rd *redaccion) {
	if rd.pie == nil {
		return
	}
	t, texto := b.P.T, ""
	if !rd.guardadoA.IsZero() {
		texto = t.T("compose.autosaved", i18n.Vars{"time": i18n.FormatTime(b.P.Locale, rd.guardadoA)})
	}
	if rd.guardando && rd.auto && !enTelefono(b) {
		texto = t.T("compose.saving", nil)
	}
	if e := rd.pie.estado; e.Texto != texto {
		e.Texto = texto
		e.Refresh()
		rd.cajaPie.Refresh()
	}
}

// avisosVistos son las preguntas de antes de enviar que ya tienen respuesta («Enviar
// igual»): primero el asunto vacío, después el adjunto anunciado que no va. Cada una se
// hace una vez por intento, y en ese orden, como en la web. La última, la de los dominios de
// fuera, no necesita marca: al decir que sí quedan apuntados.
type avisosVistos struct{ asunto, adjunto, muchas bool }

// enviar es `handleSend`: valida «Para» en línea, pregunta si falta el asunto o si se
// menciona un adjunto que no va, y envía con la ventana de deshacer.
//
//nolint:gocyclo // es `handleSend`: una validación por campo antes de enviar, como en la web.
func (b *Buzon) enviar(rd *redaccion, vistos avisosVistos) {
	if !b.redaccionVigente(rd) || rd.enviando || rd.preparando > 0 {
		return
	}
	if rd.privado != nil && rd.privado.outgoing != nil {
		huella := huellaEnvio(rd.r.B, false, time.Time{}, b.ventanaDeshacer())
		if b.enviarPrivadoDesde(rd, huella, func() { b.enviar(rd, vistos) }) {
			return
		}
	}
	if rd.guardando && rd.auto {
		// Espera a que acabe el autoguardado: a la vez, dejaría en Borradores lo que ya sale.
		b.trasGuardar(rd, func() { b.enviar(rd, vistos) })
		return
	}
	if rd.privado != nil && rd.privado.pending != nil {
		b.guardarBorradorPrivado(rd, false, false)
		return
	}
	if rd.guardando {
		return
	}
	t := b.P.T
	rd.r.soltarOriginal()
	br := rd.r.B
	if len(direccionesLaxas(br.Para)) == 0 {
		// Validación EN LÍNEA, con icono y texto en la fila, no un aviso suelto.
		rd.r.PonerError(t.T("compose.toRequired", nil))
		if c := fyne.CurrentApp().Driver().CanvasForObject(rd.r.para); c != nil {
			c.Focus(rd.r.para.Foco())
		}
		return
	}
	if b.preguntoAntesDeEnviar(rd, br, vistos) {
		return
	}
	if br.Cuenta != "" {
		b.enviarPorCuenta(rd, br)
		return
	}
	de, s, crudo, err := b.componer(br, false)
	if err != nil {
		b.avisarEnvio(err)
		return
	}
	// La ventana que se eligió en Ajustes (preferencias.go), leída al pulsar Enviar.
	ventana := b.ventanaDeshacer()
	if rd.privado != nil {
		// Con la bóveda, «Deshacer el envío» PROGRAMA la salida a ahora + la ventana y
		// «Deshacer» la cancela (cancelarEnvioPrivado), como la web
		// (`privateMailApi.sendEmail`). La hora se fija al dar el consentimiento y no
		// aquí: leer el diálogo se comía la ventana, y con una corta podía salir sin
		// dar tiempo a deshacer. Si se cierra la app durante la espera no se pierde ni
		// sale dos veces: ya está cifrado en «Programados» y registrado en el relé, y
		// sale cuando la cola de algún dispositivo con la bóveda abierta pase tras esa
		// hora.
		b.confirmarEnvioPrivado(rd, de, s.Destinatarios(), crudo, func() time.Time {
			return time.Now().Add(time.Duration(ventana) * time.Second)
		}, false, huellaEnvio(br, false, time.Time{}, ventana))
		return
	}
	b.enviarPorServidor(rd, br, de, s.Destinatarios(), crudo, ventana)
}

// fijarEnviando pone el redactor en envío o, si no ha salido, lo devuelve. Mientras tanto no
// se puede tocar (`inert` en la web): lo que se escribiera no iría en el correo y se
// perdería al cerrarse. Al volver, el autoguardado que el envío paró sigue.
func (b *Buzon) fijarEnviando(rd *redaccion, si bool) {
	rd.enviando = si
	if !rd.esRapida() {
		rd.r.Bloquear(si, "")
	}
	b.pintarBotonesRedactor(rd)
	if !si && !rd.esRapida() {
		b.programarAutoguardado(rd)
	}
}

func (b *Buzon) enviarPorServidor(rd *redaccion, br Borrador, de string, destinos []string, crudo []byte, ventana int) {
	if rd.pararAuto != nil {
		rd.pararAuto()
	}
	b.fijarEnviando(rd, true)
	pedir(b, func(ctx context.Context) (api.MailEnvio, error) {
		return b.S.Send(ctx, de, destinos, crudo, ventana)
	}, func(env api.MailEnvio, err error) {
		rd.enviando = false
		if err != nil {
			b.fijarEnviando(rd, false)
			if esFusionEnCurso(err) {
				b.avisarFusion()
				return
			}
			// Lo de una respuesta rápida sigue en su caja, no en una copia aparte.
			if rd.esRapida() || !b.quedaSinRed(rd, err) {
				b.avisarEnvio(err)
			}
			return
		}
		b.borrarCopia(br.Copia)
		b.borrarBorrador(br.ID) // el borrador reabierto ya no hace falta
		b.cerrar(rd)
		b.alGuardarBorrador()
		b.retenerRespuesta(env.ID, br.Responde, ventana)
		if rd.archivar {
			b.archivarContestada(br.Responde)
		}
		t := b.P.T
		a := ui.NuevoAviso(ui.AvisoExito, t.T("compose.sent", nil), "")
		a.RotuloCerrar = t.T("ui.dismissNotification", nil)
		if env.ID != "" {
			a.Descripcion = t.T("compose.sendIn", i18n.Vars{"count": ventana})
			a.Duracion = time.Duration(ventana) * time.Second
			a.RotuloAccion = t.T("compose.undo", nil)
			reabrir := clonarBorrador(br)
			reabrir.ID = ""
			a.AlPulsarAccion = func() { b.deshacerEnvio(env.ID, reabrir) }
		}
		b.P.Notificar(a)
	})
}

// archivarContestada es el final de «Enviar y archivar»: la conversación del mensaje
// contestado, a Archivo, con el «Deshacer» del triaje. Después del envío y no antes: si
// no sale, la conversación se queda donde estaba.
func (b *Buzon) archivarContestada(id string) {
	archivar := b.P.Acciones.Archivar
	if id == "" || archivar == nil {
		return
	}
	for _, c := range b.P.Bandeja.Conversaciones {
		if slices.ContainsFunc(c.Mensajes, func(m Mensaje) bool { return m.ID == id }) {
			archivar(c)
			return
		}
	}
}

// enviarPorCuenta es enviar desde una cuenta externa: una sola vez por su proveedor
// (`MailSend`, con `ExpectedAddress`), sin ventana de deshacer, que no hay cola que
// retenga nada. Lo que pudo salir sin decirlo (5xx, sin respuesta) no se repite: el
// redactor se queda abierto y el aviso pide mirar en Enviados. El borrador que el
// autoguardado dejó en Sytue se borra al salir, como el de un envío de Sytue.
func (b *Buzon) enviarPorCuenta(rd *redaccion, br Borrador) {
	t := b.P.T
	a, ok := b.cuentaExterna(br.Cuenta)
	if !ok || !a.Capabilities.Send || b.CorreoExterno == nil {
		// La cuenta se desconectó con el redactor abierto.
		b.P.Avisar(ui.AvisoPeligro, t.T("compose.sendFailed", nil), t.T("compose.sendForbidden", nil))
		return
	}
	html := ""
	if br.HTML != "" {
		html = HTMLConDrive(t, br.HTML, br.Drive)
	}
	out, err := salidaExterna(a.Address, br, TextoConDrive(t, br.Cuerpo, br.Drive), html)
	switch {
	case errors.Is(err, errDemasiadoGrande):
		b.P.Avisar(ui.AvisoPeligro, t.T("compose.sendFailed", nil), t.T("externalMail.tooLarge", nil))
		return
	case err != nil:
		b.avisarEnvio(err)
		return
	}
	if rd.pararAuto != nil {
		rd.pararAuto()
	}
	b.fijarEnviando(rd, true)
	id, icloud, cliente := a.InstanceID, a.IsICloud(), b.CorreoExterno
	pedir(b, func(ctx context.Context) (api.ExternalMailSent, error) {
		ctx, cancelar := context.WithTimeout(ctx, plazoCorreo)
		defer cancelar()
		return cliente.MailSend(ctx, id, out)
	}, func(v api.ExternalMailSent, err error) {
		rd.enviando = false
		if err != nil {
			b.fijarEnviando(rd, false)
			var e *api.Error
			if !errors.As(err, &e) || e.Status == 0 || e.Status >= 500 {
				b.avisar(ui.AvisoAdvertencia, "externalMail.sendUnknown", nil)
				return
			}
			b.P.Avisar(ui.AvisoPeligro, t.T("compose.sendFailed", nil), t.T(errorCorreo(err, icloud), nil))
			return
		}
		b.borrarCopia(br.Copia)
		b.borrarBorrador(br.ID) // el borrador del autoguardado ya no hace falta
		b.cerrar(rd)
		b.alGuardarBorrador()
		if v.SentCopySaved != nil && !*v.SentCopySaved {
			b.avisar(ui.AvisoAdvertencia, "externalMail.sentNoCopy", nil)
			return
		}
		b.avisar(ui.AvisoExito, "externalMail.sent", nil)
	})
}

// avisarEnvio dice por qué no salió, cuando el servicio lo dice: no poder enviar desde
// esa dirección y el mensaje inválido los arregla quien está delante en diez segundos.
func (b *Buzon) avisarEnvio(err error) {
	b.avisarEnvioCon(err, false)
}

func (b *Buzon) avisarEnvioCon(err error, programado bool) {
	if esFusionEnCurso(err) {
		b.avisarFusion()
		return
	}
	t := b.P.T
	var e *api.Error
	desc := ""
	switch {
	case errors.Is(err, errDireccion) || errors.Is(err, api.ErrMailTooLarge):
		desc = t.T("compose.sendInvalid", nil)
	case errors.As(err, &e) && e.Status == http.StatusForbidden:
		desc = t.T("compose.sendForbidden", nil)
	case errors.As(err, &e) && (e.Status == http.StatusBadRequest || e.Status == http.StatusUnprocessableEntity || e.Status == http.StatusRequestEntityTooLarge):
		desc = t.T("compose.sendInvalid", nil)
	}
	titulo := "compose.sendFailed"
	if programado {
		titulo = "compose.scheduleFailed"
	}
	b.P.Avisar(ui.AvisoPeligro, t.T(titulo, nil), desc)
}

// preguntoAntesDeEnviar hace la primera pregunta de antes de enviar que siga sin
// respuesta, y dice si la ha hecho.
func (b *Buzon) preguntoAntesDeEnviar(rd *redaccion, br Borrador, vistos avisosVistos) bool {
	t := b.P.T
	switch {
	// Un correo sin asunto casi siempre es un olvido, y llega como «(Sin asunto)».
	case !vistos.asunto && strings.TrimSpace(br.Asunto) == "":
		b.preguntarAntesDeEnviar("compose.noSubjectTitle", t.T("compose.noSubjectBody", nil), "compose.noSubjectSend",
			func() { b.enviar(rd, avisosVistos{asunto: true}) })
	// Los de Drive también cuentan (`attachments.length + files.length` en la web).
	case !vistos.adjunto && len(br.Adjuntos)+len(br.Drive) == 0 && MencionaAdjunto(br.Cuerpo):
		b.preguntarAntesDeEnviar("compose.noAttachmentTitle", t.T("compose.noAttachmentBody", nil), "compose.noAttachmentSend",
			func() { b.enviar(rd, avisosVistos{asunto: true, adjunto: true}) })
	default:
		todas := avisosVistos{asunto: true, adjunto: true, muchas: true}
		return !vistos.muchas && b.preguntoPorMuchas(rd, func() { b.enviar(rd, todas) }) ||
			b.preguntoPorFuera(rd, func() { b.enviar(rd, todas) })
	}
	return true
}

// preguntoPorMuchas avisa de que muchas personas se van a ver las direcciones unas a otras, y
// dice si ha preguntado. «Pasar a CCO» no envía: vuelve al redactor para que se vea el cambio.
func (b *Buzon) preguntoPorMuchas(rd *redaccion, sigue func()) bool {
	n, lienzo := aLaVista(rd.r.B.Para, rd.r.B.Cc), b.P.Lienzo()
	if n <= TopeALaVista || lienzo == nil {
		return false
	}
	t := b.P.T
	cuerpo := ui.NuevoParrafo(t.T("compose.manyBody", i18n.Vars{"count": n}), tema.TextoSM, ui.Normal, "text",
		tema.De(fyne.CurrentApp().Settings().ThemeVariant())).A(AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width))
	var d *ui.Dialogo
	pie := container.New(ui.PieAcciones{},
		ui.NuevoBoton(t.T("common.cancel", nil), func() { d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD),
		ui.NuevoBoton(t.T("compose.noSubjectSend", nil), func() { d.Cerrar(); sigue() }).Con(ui.Secundario, ui.TallaMD),
		ui.NuevoBoton(t.T("compose.manyMove", nil), func() {
			d.Cerrar()
			if b.redaccionVigente(rd) {
				rd.r.PasarACco(cmp.Or(rd.r.B.De, b.principal))
			}
		}).Con(ui.Primario, ui.TallaMD))
	d = ui.NuevoDialogo(t.T("compose.manyTitle", nil), cuerpo).Con(ui.DialogoSM, pie)
	d.RotuloCerrar = t.T("ui.close", nil)
	d.Mostrar(lienzo)
	return true
}

// dominiosNuevos son los dominios de fuera de la organización a los que ese borrador escribe
// por primera vez desde este dispositivo.
//
// No desde una cuenta externa: su organización no es esta, y todo sería «de fuera».
func (b *Buzon) dominiosNuevos(br Borrador) []string {
	if br.Cuenta != "" {
		return nil
	}
	para := slices.Concat(direccionesLaxas(br.Para), direccionesLaxas(br.Cc), direccionesLaxas(br.Cco))
	return dominiosDeFuera(para, b.opcionesDe(), b.dominiosVistos())
}

func (b *Buzon) textoFuera(dominios []string) string {
	return b.P.T.T("compose.externalBody", i18n.Vars{"domains": i18n.FormatList(b.P.Locale, dominios)})
}

func (b *Buzon) recordarDominios(dominios []string) {
	if len(dominios) > 0 {
		b.guardarAqui(ClaveDominios, append(dominios, b.dominiosVistos()...))
	}
}

// preguntoPorFuera avisa de los dominios nuevos y dice si ha preguntado. Al decir que sí se
// recuerdan y se llama a `sigue`. Con la bóveda no pregunta aparte: lo dice el permiso que
// ya se pide en cada envío (`confirmarEnvioPrivado`), y dos diálogos seguidos no se leen.
func (b *Buzon) preguntoPorFuera(rd *redaccion, sigue func()) bool {
	dominios := b.dominiosNuevos(rd.r.B)
	if rd.privado != nil || len(dominios) == 0 {
		return false
	}
	b.preguntarAntesDeEnviar("compose.externalTitle", b.textoFuera(dominios), "compose.noSubjectSend", func() {
		b.recordarDominios(dominios)
		sigue()
	})
	return true
}

// preguntarAntesDeEnviar es una confirmación de antes de enviar: el asunto vacío, «Te
// adjunto…» sin adjunto o un dominio de fuera. `sigue` es «Enviar igual»: vuelve a `enviar`
// con esa pregunta (y las de antes) ya contestada.
func (b *Buzon) preguntarAntesDeEnviar(titulo, texto, boton string, sigue func()) {
	t := b.P.T
	lienzo := b.P.Lienzo()
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	cuerpo := ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "text", v).
		A(AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width))
	var d *ui.Dialogo
	d = ui.Confirmacion(t.T(titulo, nil), t.T("common.cancel", nil), t.T(boton, nil), false,
		cuerpo, func() { d.Cerrar() }, func() { d.Cerrar(); sigue() })
	d.RotuloCerrar = t.T("ui.close", nil)
	d.Mostrar(lienzo)
}

// deshacerEnvio es `handleUndoSend`: saca el envío de la cola dentro de su ventana y
// reabre el redactor con lo que se acababa de enviar.
func (b *Buzon) deshacerEnvio(id string, br Borrador) {
	pedir(b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, b.S.CancelOutbound(ctx, id)
	}, func(_ struct{}, err error) {
		b.anularRespuesta(id, err == nil)
		switch {
		case err == nil:
			b.abrirRedactor(br)
			b.avisar(ui.AvisoExito, "undo.done", nil)
		case esFusionEnCurso(err):
			b.avisarFusion()
		case errors.Is(err, api.ErrDemasiadoTarde):
			b.avisar(ui.AvisoPeligro, "error.undoSend", nil)
		default:
			b.avisar(ui.AvisoPeligro, "error.undoSendGone", nil)
		}
	})
}

// ---- Respondido (`\Answered`) ----

// respuestaRetenida es un envío retenido que contesta a un correo: `parar` detiene el
// plazo y `puesta` dice si la marca ya se puso.
type respuestaRetenida struct {
	id     string
	puesta bool
	parar  func()
}

// retenerRespuesta es `handleAnswered`: el envío `envio` contesta al correo `id`, que
// se marca `\Answered` —lo que Thunderbird o el iPhone leen— cuando el envío SALE.
// Durante la ventana de deshacer sigue retenido en la cola y puede no salir nunca;
// sin ventana (sin id de envío), ya salió.
func (b *Buzon) retenerRespuesta(envio, id string, ventana int) {
	// Lo de una cuenta externa se contesta por su proveedor, que lleva sus marcas.
	if _, externo := origenExterno(id); id == "" || externo {
		return
	}
	// Ya estaba respondido: nada que poner, y deshacer este envío no puede quitar la
	// marca del anterior.
	for _, lista := range [][]api.MailMessage{b.mensajes, b.resultados, b.hilo} {
		for _, m := range lista {
			if m.ID == id && m.Has(api.MailFlagAnswered) {
				return
			}
		}
	}
	if envio == "" {
		b.ponerRespondido(id, true)
		return
	}
	r := &respuestaRetenida{id: id}
	ctx, ciclo := b.ctx, b.ciclo
	r.parar = b.Esperar(time.Duration(ventana)*time.Second, func() {
		// Stop no retira un callback que el reloj ya entregó al hilo de la interfaz.
		if ctx.Err() != nil || ciclo != b.ciclo || b.respuestas[envio] != r {
			return
		}
		r.puesta = true
		//nolint:contextcheck // La vida capturada ya está validada; ponerRespondido adopta ese mismo b.ctx mediante pedir.
		b.ponerRespondido(id, true)
	})
	if b.respuestas == nil {
		b.respuestas = map[string]*respuestaRetenida{}
	}
	b.respuestas[envio] = r
}

// anularRespuesta es `anularRespondido`: al deshacer, si la cola canceló el envío, el
// plazo deja de correr y, si ya se había cumplido, el original pierde la marca. Si no
// lo canceló (ya salió), la marca es cierta.
func (b *Buzon) anularRespuesta(envio string, cancelado bool) {
	r, hay := b.respuestas[envio]
	if !hay {
		return
	}
	if !cancelado {
		return // el plazo sigue: el envío salió y la marca será cierta
	}
	delete(b.respuestas, envio)
	r.parar()
	// El plazo pudo cumplirse un instante antes de que la cola soltara el envío.
	if r.puesta {
		b.ponerRespondido(r.id, false)
	}
}

// ponerRespondido pone o quita `\Answered` en la lista y en el servidor. Si el
// servidor dice que no, la fila vuelve a como estaba y no se avisa: es una marca de
// cortesía con otros clientes, no algo que la persona haya pedido.
func (b *Buzon) ponerRespondido(id string, poner bool) {
	b.marcar([]string{id}, api.MailFlagAnswered, poner)
	pedir(b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, b.S.SetFlagMany(ctx, []string{id}, api.MailFlagAnswered, poner)
	}, func(_ struct{}, err error) {
		if err != nil {
			b.marcar([]string{id}, api.MailFlagAnswered, !poner)
		}
	})
}

// abrirAjuste atiende las filas de la página de ajustes (y «Programados» del lateral).
func (b *Buzon) abrirAjuste(clave string) {
	b.P.CerrarCajon()
	switch clave {
	case "signature":
		b.editarFirma()
	case "templates":
		b.verPlantillas()
	case "scheduled":
		b.verProgramados()
	case "vacation":
		b.verVacaciones()
	case "largest":
		b.verLoQueOcupa()
	case "aliases":
		b.verAlias()
	case "rules":
		b.verReglas(nil)
	case "smime-anchor":
		b.bajarAncla()
	case "smime-identity":
		b.verSmime()
	case "shared":
		b.verCompartidos()
	case "mail-clients":
		if b.URLCuenta == "" || b.Abridor == nil {
			return
		}
		_ = api.AbrirURL(b.Abridor, "id", b.URLCuenta+"/account#app-passwords")
	}
}

// prefFormato es la preferencia de la barra de formato (`FORMATO_KEY` de la web).
const prefFormato = "mail_formato_visible"

// formatoVisible es si la barra sale desplegada: sí de serie, y lo último que se eligió.
func (b *Buzon) formatoVisible() bool {
	if a := fyne.CurrentApp(); a != nil {
		return a.Preferences().BoolWithFallback(prefFormato, true)
	}
	return true
}

func (b *Buzon) recordarFormato(si bool) {
	if a := fyne.CurrentApp(); a != nil {
		a.Preferences().SetBool(prefFormato, si)
	}
}

// ficherosCopiados es [portapapeles.Ficheros]; las pruebas no leen el del sistema.
var ficherosCopiados = portapapeles.Ficheros

// pegar es `handlePaste`: el HTML del portapapeles del sistema, saneado, con su formato;
// si no lo hay (o no se puede leer aquí), el texto. Se lee fuera del hilo de la interfaz:
// en X11, si quien copió es esta misma ventana, su bucle tiene que poder contestar.
func (b *Buzon) pegar(rd *redaccion, texto string) {
	var rutas []string
	pedir(b, func(ctx context.Context) (string, error) {
		// Unos ficheros copiados se adjuntan: su texto son solo los nombres.
		if rutas = ficherosCopiados(ctx); len(rutas) > 0 {
			return "", nil
		}
		return b.LeerHTML()
	}, func(h string, err error) {
		if b.redaccion != rd {
			return // el redactor se cerró mientras
		}
		if len(rutas) > 0 {
			b.adjuntarRutas(rd, rutas)
			return
		}
		if err != nil {
			rd.r.rico.PegarTexto(texto)
			return
		}
		// Las `data:` pasan a ser partes del mensaje (`cid:`), como las del equipo.
		h, partes := SacarImagenesEnLinea(h, nuevoCID)
		if d := DocumentoPegado(h); d != nil {
			rd.r.Adjuntar(partes...)
			rd.r.rico.Pegar(d)
		} else {
			rd.r.rico.PegarTexto(texto)
		}
		// Las que el saneado tira (`http:`, `data:`) no entran, como en la web: se dice.
		if n := ImagenesDescartadas(h); n > 0 {
			t := b.P.T
			clave := "compose.pastedImagesDropped"
			if n == 1 {
				clave = "compose.pastedImageDropped"
			}
			b.P.Avisar(ui.AvisoAdvertencia, t.T(clave, nil), t.T("compose.pastedImagesDroppedDescription", nil))
		}
	})
}
