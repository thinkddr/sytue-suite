// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/mail"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// CorreoExterno is a person's remote mailbox, distinct from the one-off importer.
// Implemented by the shared API client on desktop, iOS and Android.
type CorreoExterno interface {
	MailAccounts(context.Context) (api.ExternalMailAccounts, error)
	MailSummary(context.Context) ([]api.ExternalMailAccountSummary, error)
	MailConfigure(context.Context, api.ExternalMailConfiguration) (string, error)
	MailFolders(context.Context, string, string) ([]api.ExternalMailFolder, error)
	MailMessages(context.Context, string, string, string, string) (api.ExternalMailPage, error)
	MailMessage(context.Context, string, string, string, string) (api.ExternalMailMessage, error)
	MailSend(context.Context, string, api.ExternalMailOutgoing) (api.ExternalMailSent, error)
	MailAction(context.Context, string, string, string, string, string, string) error
	MailDisconnect(context.Context, string) error
}

func (b *Buzon) ConCorreoExterno(g CorreoExterno, autorizar func(context.Context, string, string, ...string) (string, error)) {
	b.CorreoExterno, b.AutorizarCorreo = g, autorizar
}

// correoExterno es el diálogo de las cuentas externas: la lista y el asistente de
// alta. Ya no lleva buzón dentro: «Abrir buzón» y la cuenta recién conectada se abren
// en el panel principal (vista_externa.go), con la Bandeja y el Lector de siempre.
type correoExterno struct {
	b                                  *Buzon
	ctx                                context.Context
	cancelar                           context.CancelFunc
	d                                  *ui.Dialogo
	cuerpo, pie                        *fyne.Container
	cuentas                            api.ExternalMailAccounts
	proveedor, instancia, smtpSecurity string
	errorClave, aviso                  string
	paso                               int
	asistente, ocupado, cerrado        bool
	campos                             map[string]*ui.Entrada
	servicios                          []string
	// avanzado y avanzadoSMTP son los «Opciones avanzadas» abiertos: el de entrada y el de
	// salida.
	avanzado, avanzadoSMTP bool
	// cargando es la lista en camino: solo se ve la rueda.
	cargando bool
	// abrirAl y reconectarAl son lo que esa lista iba a abrir, para «Reintentar».
	abrirAl, reconectarAl string
	// asis es el asistente mientras está abierto; contenido, lo que hay a la vista, para
	// devolver el foco tras repintar.
	asis      *ui.Asistente
	contenido []fyne.CanvasObject
	// pantalla es la que se pintó la última vez: la rueda, la lista o el asistente.
	pantalla string
	// mas es «Añadir cuenta de correo».
	mas *ui.Boton
	// confirma es la pregunta de desconectar.
	confirma *ui.Dialogo
	// icloud es el preajuste de iCloud sobre «imap»: servidores fijos y solo la
	// dirección y la contraseña de app a la vista.
	icloud bool
	// foco es la cuenta cuyo botón recibe el foco al pintar la lista: la que ya
	// estaba tras un «ya conectada», para que el teclado no quede en el botón
	// «Conectar» que desaparece (en la web, focusAfterList). Se olvida al usar la lista.
	foco string
	// autorizando corta el inicio de sesión en el proveedor que está en curso: con
	// diez minutos de plazo, «Cancelar» y el aspa no pueden quedarse inertes.
	autorizando context.CancelFunc
}

var (
	// plazoCorreo es lo que espera cada llamada al buzón remoto.
	plazoCorreo = 45 * time.Second
	// plazoAutorizar es el del inicio de sesión en el proveedor: la persona está en
	// el navegador con su contraseña o su segundo factor, y los 45 s de una llamada
	// cortaban el OAuth a medias y descartaban la vuelta (B1). Es el mismo de
	// vinculados y de sesion.autorizarCuenta, que cuelga de este contexto.
	plazoAutorizar = 10 * time.Minute
)

// eleccionesCorreo son las tarjetas del asistente: los proveedores, con iCloud
// como preajuste de IMAP (lo mismo que CHOICES en la web).
var eleccionesCorreo = []string{"gmail", "microsoft", "yahoo", "icloud", "imap", "pop3"}

func nombreEleccion(e string) string {
	if e == "icloud" {
		return api.ICloudMail.Name
	}
	return api.MailProviderNames[e]
}

// ponerICloud rellena los servidores fijos de iCloud, con la dirección como
// usuario de los dos.
func (c *correoExterno) ponerICloud() {
	c.campos["host"].PonerTexto(api.ICloudMail.Incoming.Host)
	c.campos["port"].PonerTexto(strconv.Itoa(api.ICloudMail.Incoming.Port))
	c.campos["smtpHost"].PonerTexto(api.ICloudMail.Outgoing.Host)
	c.campos["smtpPort"].PonerTexto(strconv.Itoa(api.ICloudMail.Outgoing.Port))
	c.campos["username"].PonerTexto("")
	c.campos["smtpUser"].PonerTexto("")
	c.smtpSecurity = api.ICloudMail.Outgoing.Security
}

// cargarExternas pide el resumen de las cuentas externas (`GET /external-mail/summary`):
// cada cuenta con su estado y sus carpetas, que es lo que pinta el lateral al estilo de
// Apple Mail. Si no carga, la sección lo dice y deja reintentar: antes el fallo se
// tragaba y la sección se quedaba vacía sin decir por qué (B4).
func (b *Buzon) cargarExternas() {
	b.consultarExternas(false)
}

// La vigilia conserva la lista visible durante un fallo temporal del proveedor.
func (b *Buzon) consultarExternas(vigilia bool) {
	if b.CorreoExterno == nil {
		return
	}
	if !vigilia && b.P.Menu.EstadoExternas == Error {
		b.P.Menu.EstadoExternas = Cargando
		b.P.Refrescar()
	}
	b.cargandoExternas = true
	pedir(b, b.CorreoExterno.MailSummary, func(v []api.ExternalMailAccountSummary, err error) {
		b.cargandoExternas = false
		pendiente := b.externasPendientes
		b.externasPendientes = nil
		if err != nil {
			if vigilia && pendiente == nil {
				b.programarVigiliaExterna()
				return
			}
			b.P.Menu.EstadoExternas = Error
			b.P.Refrescar()
			b.alLlegarElResumen() // la recordada no se puede abrir: Recibidos
			b.programarVigiliaExterna()
			return
		}
		if pendiente != nil {
			// Una cuenta que el diálogo quitó mientras este resumen iba de camino no vuelve.
			v = slices.DeleteFunc(slices.Clone(v), func(c api.ExternalMailAccountSummary) bool { return !listada(pendiente.Items, c.InstanceID) })
		}
		b.resumenExternas = v
		b.P.Menu.EstadoExternas = Listo
		if vigilia && b.segundoPlano {
			b.ponerArbol()
		} else {
			b.pintarExternas()
		}
		b.observarResumenExterno(v)
		b.programarVigiliaExterna()
		b.alLlegarElResumen()
		if pendiente != nil && resumenCaducado(v, pendiente.Items) {
			b.cargarExternas()
		}
	})
}

// soloBuzones deja las cuentas que Mail abre: el endpoint es compartido y lista
// también las conectadas solo para Calendario, Contactos o Notas (B12).
func soloBuzones(v api.ExternalMailAccounts) api.ExternalMailAccounts {
	v.Items = slices.DeleteFunc(slices.Clone(v.Items), func(a api.ExternalMailAccount) bool { return !a.ServesMail() })
	return v
}

func listada(items []api.ExternalMailAccount, id string) bool {
	return slices.ContainsFunc(items, func(a api.ExternalMailAccount) bool { return a.InstanceID == id })
}

// resumenCaducado dice si la lista del diálogo trae una cuenta con buzón que el
// resumen no tiene, o que se reconectó o se reconfiguró (otra conexión u otra
// dirección): entonces hay que volver a pedirlo (`staleIn` en la web).
func resumenCaducado(resumen []api.ExternalMailAccountSummary, items []api.ExternalMailAccount) bool {
	for _, a := range items {
		if !a.ServesMail() {
			continue
		}
		if !slices.ContainsFunc(resumen, func(c api.ExternalMailAccountSummary) bool {
			return c.InstanceID == a.InstanceID && c.Connected == a.Connected && c.Address == a.Address
		}) {
			return true
		}
	}
	return false
}

// fijarExternas recibe la lista que acaba de cargar el diálogo: al volver del
// proveedor y al conectar o desconectar, el lateral cambia sin esperar a que se
// cierre. Lo que se fue sale ya; lo nuevo o cambiado vuelve a pedir el resumen, salvo
// que el que está en camino ya lo traiga (la vuelta del proveedor).
func (b *Buzon) fijarExternas(v api.ExternalMailAccounts) {
	b.cuentasDialogo = slices.Clone(v.Items)
	b.resumenExternas = slices.DeleteFunc(slices.Clone(b.resumenExternas), func(c api.ExternalMailAccountSummary) bool { return !listada(v.Items, c.InstanceID) })
	// La cuenta a la vista se desconectó: se vuelve a la Entrada de Sytue.
	if e := b.externa; e != nil && !e.Mezclada() && !listada(v.Items, e.Cuenta) {
		if c, hay := b.carpetaDeRol("inbox"); hay {
			b.verCarpeta(c)
		}
	}
	b.pintarExternas()
	switch {
	case b.cargandoExternas:
		b.externasPendientes = &v
	case resumenCaducado(b.resumenExternas, v.Items):
		b.cargarExternas()
	}
}

// pintarExternas pone en el lateral el árbol de buzones y lo repinta.
func (b *Buzon) pintarExternas() {
	b.ponerArbol()
	b.P.Refrescar()
}

// ponerArbol arma el árbol de buzones del lateral (`arbolDeBuzones`) con las carpetas
// de Sytue y el resumen de las cuentas externas, también las que piden volver a iniciar
// sesión. No repinta: lo llaman también las carpetas de Sytue, que repintan ellas.
func (b *Buzon) ponerArbol() {
	arbol := arbolDeBuzones(b.P.Locale, b.carpetas, b.resumenExternas)
	b.P.Menu.Unificados, b.P.Menu.Cuentas, b.P.Menu.TituloSytue = arbol.Unificados, arbol.Cuentas, b.principal
	if b.AlCambiarNoLeidos != nil {
		b.AlCambiarNoLeidos(noLeidosDeEntrada(arbol))
	}
}

// noLeidosDeEntrada son los no leídos del buzón unificado de entrada; cero sin él.
func noLeidosDeEntrada(arbol ArbolDeBuzones) int {
	for _, u := range arbol.Unificados {
		if u.Rol == "inbox" {
			return int(u.NoLeidos)
		}
	}
	return 0
}

// plegarRama pliega o despliega una rama del árbol del lateral.
func (b *Buzon) plegarRama(clave string) {
	if b.P.Menu.Ramas == nil {
		b.P.Menu.Ramas = map[string]bool{}
	}
	b.P.Menu.Ramas[clave] = !b.P.Menu.Ramas[clave]
	b.P.Refrescar()
}

// prefCuentasAbiertas es cómo dejó la persona cada cuenta externa en el lateral, en
// este dispositivo (`CUENTAS_KEY` de ExternalAccountsSection.tsx): un objeto JSON de
// instancia a abierta.
const prefCuentasAbiertas = "mail_cuentas_abiertas"

// cuentasRecordadas lee prefCuentasAbiertas; lo que no se entienda, como si no hubiera.
func cuentasRecordadas() map[string]bool {
	out := map[string]bool{}
	if a := fyne.CurrentApp(); a != nil {
		_ = json.Unmarshal([]byte(a.Preferences().String(prefCuentasAbiertas)), &out)
	}
	return out
}

// ponerCuenta deja la cuenta `id` abierta o plegada y lo recuerda.
func (b *Buzon) ponerCuenta(id string, abierta bool) {
	if b.P.Menu.CuentasAbiertas == nil {
		b.P.Menu.CuentasAbiertas = map[string]bool{}
	}
	b.P.Menu.CuentasAbiertas[id] = abierta
	if a := fyne.CurrentApp(); a != nil {
		if datos, err := json.Marshal(b.P.Menu.CuentasAbiertas); err == nil {
			a.Preferences().SetString(prefCuentasAbiertas, string(datos))
		}
	}
}

// plegarCuenta pliega o despliega una cuenta externa del lateral.
func (b *Buzon) plegarCuenta(id string) {
	b.ponerCuenta(id, !b.P.Menu.cuentaAbierta(id))
	b.P.Refrescar()
}

func (b *Buzon) abrirCorreoExterno() { b.abrirCorreoExternoEn("") }

// abrirCorreoExternoEn abre el diálogo y, si id no está vacío, el inicio de sesión de
// esa cuenta («Requiere volver a iniciar sesión» del lateral, o la franja de una
// carpeta que el proveedor ya no deja leer). Pide las cuentas una sola vez (B9).
func (b *Buzon) abrirCorreoExternoEn(id string) {
	if b.CorreoExterno == nil || b.P.Lienzo() == nil {
		return
	}
	if b.cerrarCorreoExterno != nil {
		b.cerrarCorreoExterno()
	}
	ctx := b.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancelar := context.WithCancel(ctx)
	c := &correoExterno{b: b, ctx: ctx, cancelar: cancelar, proveedor: "gmail", smtpSecurity: "tls", campos: map[string]*ui.Entrada{}}
	c.crearCampos()
	c.limpiarConfiguracion()
	c.cuerpo = container.New(ui.Columna{Hueco: tema.Espacio(4)})
	c.pie = container.New(ui.Fila{})
	c.d = ui.NuevoDialogo(c.t("externalMail.title"), c.cuerpo).Con(ui.DialogoLG, c.pie)
	c.d.RotuloCerrar = c.t("common.close")
	c.d.AlCerrar = c.pedirCerrar
	b.cerrarCorreoExterno = c.cerrar
	b.correoAbierto = c
	c.d.Mostrar(b.P.Lienzo())
	c.cargarCuentas("", id)
}

func (c *correoExterno) t(key string) string { return c.b.P.T.T(key, nil) }

func (c *correoExterno) parrafo(s string, letra tema.Escalon, token string) *ui.Parrafo {
	return ui.NuevoParrafo(s, letra, ui.Normal, token, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
}

func (c *correoExterno) boton(key string, f func()) *ui.Boton {
	b := ui.NuevoBoton(c.t(key), f).Con(ui.Secundario, ui.TallaMD)
	b.Inerte = c.enMarcha()
	return b
}

// enMarcha es el `busy`: algo que la persona ha pedido, no la lista que se carga sola.
func (c *correoExterno) enMarcha() bool { return c.ocupado && !c.cargando }

// crearCampos crea los del formulario, los mismos mientras dure el diálogo. Escribir en uno
// quita su marca y el aviso, e Intro pasa a la revisión, como en un formulario del navegador.
func (c *correoExterno) crearCampos() {
	for _, key := range []string{"name", "address", "host", "port", "username", "password", "smtpHost", "smtpPort", "smtpUser", "smtpPassword"} {
		e := ui.NuevaEntrada("")
		alEscribir := func(string) {
			if e.Invalida {
				e.Invalida = false
				e.Refresh()
			}
			if c.errorClave != "" {
				c.errorClave = ""
				c.pintar()
			}
		}
		e.AlCambiar(alEscribir)
		e.AlTeclear = func(k *fyne.KeyEvent) bool {
			if c.asis == nil || k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
				return false
			}
			c.asis.Avanzar()
			return true
		}
		switch key {
		case "name":
			conTope(e, 200, alEscribir)
		case "address":
			// En iCloud, sin otro usuario se entra con la dirección: se ve en su campo.
			e.AlCambiar(func(s string) {
				c.campos["username"].PonerMarcaDeAgua(s)
				alEscribir(s)
			})
		case "password", "smtpPassword":
			e.Contrasena(true)
		}
		c.campos[key] = e
	}
}

func (c *correoExterno) campo(key, label string) fyne.CanvasObject {
	e := c.campos[key]
	switch e.Rotulo = c.t(label); key { // los dos «Nombre del servidor», distintos al oído
	case "host":
		e.Rotulo = c.t("externalMail.incomingHost")
	case "smtpHost":
		e.Rotulo = c.t("externalMail.outgoingHost")
	}
	e.Inerte(c.enMarcha())
	return ui.GrupoCampo(c.t(label), false, e, "", "")
}

func (c *correoExterno) limpiarClaves() {
	c.campos["password"].PonerTexto("")
	c.campos["smtpPassword"].PonerTexto("")
}

func (c *correoExterno) limpiarConfiguracion() {
	for _, key := range []string{"name", "address", "host", "username", "password", "smtpHost", "smtpUser", "smtpPassword"} {
		c.campos[key].PonerTexto("")
	}
	port := "993"
	if c.proveedor == "pop3" {
		port = "995"
	}
	c.campos["port"].PonerTexto(port)
	c.campos["smtpPort"].PonerTexto("465")
	c.smtpSecurity = "tls"
	c.avanzado, c.avanzadoSMTP = false, false
}

// pedirCerrar es el aspa, Escape o «Cerrar»; mientras se espera al navegador también
// vale, y corta esa espera. No vuelve a pedir el resumen: el diálogo ya no lee correo,
// y lo que conecta o desconecta ya se lo cuenta al lateral (fijarExternas).
func (c *correoExterno) pedirCerrar() {
	if c.enMarcha() && c.autorizando == nil {
		return
	}
	c.cerrar()
}

func (c *correoExterno) cerrar() {
	if c.cerrado {
		return
	}
	c.cerrado = true
	c.cancelar()
	c.autorizando = nil
	c.limpiarClaves()
	c.b.cerrarCorreoExterno = nil
	if c.b.correoAbierto == c {
		c.b.correoAbierto = nil
	}
	c.cuerpo.RemoveAll()
	if c.confirma != nil {
		c.confirma.Cerrar()
	}
	c.d.Cerrar()
}

// reanudar vuelve a enseñar el diálogo guardado al cambiar de cuenta. La lista que venía de
// camino se fue con la vida anterior: se vuelve a pedir.
func (c *correoExterno) reanudar() {
	if c.cargando {
		c.cargarCuentas(c.abrirAl, c.reconectarAl)
		return
	}
	c.pintar()
}

func pedirCorreo[T any](c *correoExterno, llamada func(context.Context) (T, error), luego func(T, error)) {
	pedirCorreoConPlazo(c, plazoCorreo, llamada, luego)
}

func pedirCorreoConPlazo[T any](c *correoExterno, plazo time.Duration, llamada func(context.Context) (T, error), luego func(T, error)) {
	c.ocupado = true
	c.errorClave = ""
	c.pintar()
	pedir(c.b, func(parent context.Context) (T, error) {
		ctx, cancelar := context.WithTimeout(parent, plazo)
		defer cancelar()
		//nolint:contextcheck // c.ctx derives from b.ctx and also cancels when this dialog closes.
		stop := context.AfterFunc(c.ctx, cancelar)
		defer stop()
		return llamada(ctx)
	}, func(v T, err error) {
		if c.cerrado {
			return
		}
		c.ocupado = false
		if err != nil {
			c.errorClave = errorCorreo(err, c.enICloud())
		}
		luego(v, err)
		c.pintar()
	})
}

// errorCorreo es el aviso de una llamada al buzón remoto, por el `code` de la API.
// iCloud no acepta la contraseña del Apple ID: su LOGIN rechazado pide la
// contraseña específica de app, como errorKey(err, icloud) en la web.
func errorCorreo(err error, icloud bool) string {
	if e, ok := errors.AsType[*api.Error](err); ok {
		switch e.Code() {
		case "mail_tls":
			return "externalMail.tlsError"
		case "mail_auth":
			if icloud {
				return "externalMail.icloudAuthError"
			}
			return "externalMail.authError"
		case "external_reconnect_required":
			return "externalMail.authError"
		case "mail_blocked":
			return "externalMail.blockedError"
		case "mail_send_unknown":
			return "externalMail.sendUnknown"
		case "mail_too_large":
			return "externalMail.tooLarge"
		case "mail_account_exists":
			return "externalMail.exists"
		}
	}
	return "externalMail.error"
}

// errorAutorizacion distingue lo que la persona puede arreglar al volver del
// proveedor: cancelar, desmarcar el permiso de correo o dejar caducar el inicio
// de sesión. Antes todo salía como el genérico «no se pudo acceder al buzón».
func errorAutorizacion(err error) string {
	switch {
	case errors.Is(err, api.ErrOAuthDenied), errors.Is(err, context.Canceled):
		return "externalMail.cancelled"
	case errors.Is(err, api.ErrOAuthScope):
		return "externalMail.scopeMissing"
	case errors.Is(err, api.ErrOAuthState), errors.Is(err, context.DeadlineExceeded):
		return "externalMail.timeout"
	}
	return errorCorreo(err, false)
}

// enICloud dice si lo que está a la vista es el formulario de iCloud del asistente.
func (c *correoExterno) enICloud() bool { return c.asistente && c.icloud }

// yaConectada lleva a la lista, con su aviso, cuando la cuenta ya estaba: no es un
// fallo que reintentar sino una cuenta que ya se puede abrir.
func (c *correoExterno) yaConectada(instancia string) {
	c.instancia, c.errorClave, c.aviso, c.asistente = "", "", "externalMail.exists", false
	c.foco = instancia
	c.limpiarClaves()
	c.cargarCuentas("", "")
}

func (c *correoExterno) disponible() bool { return c.disponibleEn(c.proveedor) }

func (c *correoExterno) disponibleEn(proveedor string) bool {
	return slices.ContainsFunc(c.cuentas.Providers, func(p api.ExternalMailProvider) bool {
		return p.Provider == proveedor && p.Available
	})
}

// cargarCuentas pide la lista. Con `abrir`, la cuenta que acaba de conectarse se
// abre en el panel principal si ya está conectada, y se avisa (fase B, punto 7: el
// diálogo se ha ido y la persona tiene que saber qué pasó); con `reconectar`, el
// asistente arranca en el inicio de sesión de esa cuenta.
func (c *correoExterno) cargarCuentas(abrir, reconectar string) {
	c.abrirAl, c.reconectarAl = abrir, reconectar
	c.cargando = abrir == "" // tras conectar se espera en el asistente
	pedirCorreo(c, c.b.CorreoExterno.MailAccounts, func(v api.ExternalMailAccounts, err error) {
		c.cargando = false
		if err != nil {
			return
		}
		c.abrirAl, c.reconectarAl = "", ""
		if abrir != "" {
			c.asistente = false // si no ha quedado conectada, se ve en la lista
		}
		c.cuentas = soloBuzones(v)
		c.b.fijarExternas(c.cuentas)
		for _, a := range c.cuentas.Items {
			switch a.InstanceID {
			case abrir:
				if a.Connected {
					p := c.b.P
					c.abrirCuenta(a)
					cuenta := a.Address
					if cuenta == "" {
						cuenta = a.Name
					}
					p.Avisar(ui.AvisoExito, p.T.T("externalMail.connected", i18n.Vars{"account": cuenta}), "")
					return
				}
			case reconectar:
				c.reconectar(a)
				return
			}
		}
	})
}

// abrirCuenta es «Abrir buzón»: su Entrada en el panel principal, y el diálogo se
// cierra. Una cuenta conectada solo para Calendario o Contactos no tiene buzón.
func (c *correoExterno) abrirCuenta(a api.ExternalMailAccount) {
	if !a.ServesMail() {
		return
	}
	// El aviso («ya conectada») era de la lista: abrir el buzón lo responde.
	c.aviso = ""
	b := c.b
	c.cerrar()
	// Su rama se despliega, aunque se hubiera plegado: la Entrada que se va a elegir
	// tiene que verse elegida (`reveal` de ExternalAccountsSection).
	b.ponerCuenta(a.InstanceID, true)
	b.ElegirExterna(a.InstanceID, "")
}

func (c *correoExterno) reconectar(a api.ExternalMailAccount) {
	c.proveedor, c.instancia, c.asistente, c.paso = a.Provider, a.InstanceID, true, 1
	c.icloud = a.IsICloud()
	c.errorClave, c.aviso = "", ""
	c.limpiarConfiguracion()
	c.servicios = append([]string(nil), a.Services...)
	if !slices.Contains(c.servicios, "mail") {
		c.servicios = append([]string{"mail"}, c.servicios...)
	}
	c.campos["name"].PonerTexto(a.Name)
	c.campos["address"].PonerTexto(a.Address)
	if cfg := a.Configuration; cfg != nil {
		c.campos["host"].PonerTexto(cfg.Incoming.Host)
		c.campos["port"].PonerTexto(strconv.Itoa(cfg.Incoming.Port))
		c.campos["username"].PonerTexto(cfg.Incoming.Username)
		c.campos["smtpHost"].PonerTexto(cfg.Outgoing.Host)
		c.campos["smtpPort"].PonerTexto(strconv.Itoa(cfg.Outgoing.Port))
		c.campos["smtpUser"].PonerTexto(cfg.Outgoing.Username)
		c.smtpSecurity = cfg.Outgoing.Security
		if c.icloud {
			// En iCloud el usuario solo se guarda si no es la dirección: si no, sigue a
			// la dirección, también si se edita ahora.
			if strings.EqualFold(cfg.Incoming.Username, a.Address) {
				c.campos["username"].PonerTexto("")
			}
			c.campos["smtpUser"].PonerTexto("")
			c.avanzado = c.campos["username"].Texto() != ""
		}
	}
	c.pintar()
}

func (c *correoExterno) autorizar() {
	if c.b.AutorizarCorreo == nil || !c.disponible() {
		return
	}
	provider, instance := c.proveedor, c.instancia
	services := append([]string(nil), c.servicios...)
	if len(services) == 0 {
		services = []string{"mail"}
	}
	espera, cortar := context.WithCancel(c.ctx)
	c.autorizando = cortar
	pedirCorreoConPlazo(c, plazoAutorizar, func(ctx context.Context) (string, error) {
		ctx, cancelar := context.WithCancel(ctx)
		defer cancelar()
		stop := context.AfterFunc(espera, cancelar)
		defer stop()
		return c.b.AutorizarCorreo(ctx, provider, instance, services...)
	}, func(id string, err error) {
		cortar()
		c.autorizando = nil
		var exists *api.OAuthExistsError
		switch {
		case errors.As(err, &exists):
			// El borrador se descartó en el servidor: no se reintenta con él.
			c.yaConectada(exists.Instance)
			return
		case err != nil:
			c.errorClave = errorAutorizacion(err)
		}
		if id != "" {
			c.instancia = id
		}
		if err == nil {
			c.cargarCuentas(id, "")
		}
	})
}

// esDireccion dice si es una dirección suelta, sin nombre delante.
func esDireccion(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s
}

func leerPuerto(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	return n, err == nil && n >= 1 && n <= 65535
}

func (c *correoExterno) configuracion() (api.ExternalMailConfiguration, error) {
	value := func(k string) string { return strings.TrimSpace(c.campos[k].Texto()) }
	address := value("address")
	if !esDireccion(address) {
		return api.ExternalMailConfiguration{}, errors.New("address")
	}
	port, ok := leerPuerto(value("port"))
	if !ok {
		return api.ExternalMailConfiguration{}, errors.New("port")
	}
	smtpPort, ok := leerPuerto(value("smtpPort"))
	if !ok || value("host") == "" || value("smtpHost") == "" || c.campos["password"].Texto() == "" {
		return api.ExternalMailConfiguration{}, errors.New("server")
	}
	username := value("username")
	if username == "" {
		username = address
	}
	smtpUser := value("smtpUser")
	if smtpUser == "" || c.icloud {
		// iCloud entra en los dos servidores con la misma cuenta.
		smtpUser = username
	}
	security := c.smtpSecurity
	return api.ExternalMailConfiguration{Provider: c.proveedor, Name: value("name"), Address: address, Incoming: api.ExternalMailServer{Host: value("host"), Port: port, Username: username, Security: "tls"}, Outgoing: api.ExternalMailServer{Host: value("smtpHost"), Port: smtpPort, Username: smtpUser, Security: security}, Password: c.campos["password"].Texto(), SMTPPassword: c.campos["smtpPassword"].Texto(), InstanceID: c.instancia}, nil
}

func (c *correoExterno) conectar() {
	config, err := c.configuracion()
	if err != nil {
		// Las claves se borran al conectar y al cambiar de cuenta: se vuelve a pedirlas.
		c.paso = 1
		c.valido()
		return
	}
	pedirCorreo(c, func(ctx context.Context) (string, error) { return c.b.CorreoExterno.MailConfigure(ctx, config) }, func(id string, err error) {
		if c.errorClave == "externalMail.exists" {
			instancia := ""
			if e, ok := errors.AsType[*api.Error](err); ok {
				instancia = e.Param("instance_id")
			}
			c.yaConectada(instancia)
			return
		}
		if err == nil {
			c.limpiarClaves()
			c.cargarCuentas(id, "")
		}
	})
}

// desconectar pregunta antes. La pregunta espera al servidor, y si falla sigue abierta con
// el motivo detrás.
func (c *correoExterno) desconectar(a api.ExternalMailAccount) {
	c.confirma = ui.Confirmacion(c.t("externalMail.disconnect"), c.t("common.cancel"), c.t("externalMail.disconnect"), true,
		c.parrafo(c.t("externalMail.disconnectBody"), tema.TextoSM, "text"), func() {
			if !c.ocupado {
				c.confirma.Cerrar()
			}
		}, func() {
			c.confirma.Ocupado(true)
			pedirCorreo(c, func(ctx context.Context) (struct{}, error) {
				return struct{}{}, c.b.CorreoExterno.MailDisconnect(ctx, a.InstanceID)
			}, func(_ struct{}, err error) {
				c.confirma.Ocupado(false)
				if err == nil {
					c.confirma.Cerrar()
					c.cargarCuentas("", "")
				}
			})
		})
	c.confirma.RotuloCerrar = c.t("ui.close")
	c.confirma.Mostrar(c.b.P.Lienzo())
}

// ancho es el del cuerpo del diálogo, y ventana, el de la app.
func (c *correoExterno) ancho() (cuerpo, ventana float32) {
	ventana = 1280
	if l := c.b.P.Lienzo(); l != nil && l.Size().Width > 0 {
		ventana = l.Size().Width
	}
	return AnchoCuerpoDialogo(ui.DialogoLG, ventana), ventana
}

func (c *correoExterno) pintar() {
	if c.cerrado {
		return
	}
	marca := ui.RecordarFoco(c.cuerpo, c.contenido)
	c.d.NoDescartable = c.enMarcha()
	if !c.asistente {
		c.asis = nil
	}
	antes := c.pantalla
	var objetivo fyne.Focusable
	var arriba fyne.CanvasObject
	c.pie = container.New(ui.Fila{})
	switch {
	case c.cargando:
		c.pantalla = "rueda"
		rueda := ui.NuevaRueda(18, "text", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
		arriba = container.New(ui.Flujo{}, rueda)
		c.contenido = nil
	case c.asistente:
		c.pantalla, c.foco = "asistente", ""
		arriba, c.pie = c.pintarAsistente()
	default:
		c.pantalla = "lista"
		var lista *fyne.Container
		lista, objetivo = c.pintarCuentas()
		arriba, c.contenido = lista, []fyne.CanvasObject{lista}
	}
	if !c.asistente {
		if c.mas == nil { // siempre el mismo: la lista puede llegar con el foco en él
			c.mas = c.boton("externalMail.add", c.anadir).Con(ui.Primario, ui.TallaMD)
		}
		c.mas.Inerte = c.enMarcha()
		c.pie.Add(c.mas)
	}
	c.cuerpo.Objects = []fyne.CanvasObject{arriba}
	if c.aviso != "" && !c.asistente {
		c.cuerpo.Add(ui.NuevaAyudaEnLinea(c.t(c.aviso)).ConTono(ui.AyudaInfo))
	}
	if c.errorClave != "" {
		fallo := container.New(ui.Columna{}, ui.NuevaAyudaEnLinea(c.t(c.errorClave)).ConTono(ui.AyudaAviso))
		if c.errorClave != "externalMail.invalidConfiguration" { // esa se arregla escribiendo
			fallo.Add(container.New(ui.Flujo{}, c.boton("common.retry", func() { c.cargarCuentas(c.abrirAl, c.reconectarAl) }).Con(ui.Fantasma, ui.TallaMD)))
		}
		c.cuerpo.Add(fallo)
		c.contenido = append(c.contenido, fallo)
	}
	c.cuerpo.Refresh()
	c.d.CambiarPie(c.pie)
	switch {
	case antes == c.pantalla:
		marca.Devolver(c.contenido)
	case antes != "" && c.d.Abierto() && (antes != "rueda" || c.asistente):
		// Lo pulsado se ha ido con su pantalla: con el foco en ello, otro Intro lo repetiría.
		c.b.soltarFoco()
	}
	// Cada repintado crea botones nuevos: mientras haya foco pendiente se le vuelve a dar.
	if objetivo != nil && !c.ocupado {
		c.b.enfocar(objetivo)
	}
}

// anadir abre el asistente vacío.
func (c *correoExterno) anadir() {
	c.foco, c.errorClave, c.aviso = "", "", ""
	c.proveedor, c.icloud, c.instancia = "gmail", false, ""
	c.limpiarConfiguracion()
	c.servicios = []string{"mail"}
	c.asistente, c.paso = true, 0
	c.pintar()
}

// pintarCuentas pinta la lista de cuentas y devuelve el botón que debe llevarse el
// foco pendiente (c.foco), o nil.
func (c *correoExterno) pintarCuentas() (lista *fyne.Container, objetivo fyne.Focusable) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	margen := tema.Borde + tema.Espacio(3)
	lista = container.New(ui.Columna{Hueco: tema.Espacio(3)}, c.parrafo(c.t("externalMail.body"), tema.TextoSM, "text-muted"))
	if len(c.cuentas.Items) == 0 && c.errorClave == "" { // si no se han podido leer, no se sabe
		vacio := ui.NuevoVacio(c.t("externalMail.empty"), "")
		vacio.Compacto = true
		lista.Add(vacio)
	}
	for _, a := range c.cuentas.Items {
		// El lector de pantalla debe distinguir los botones de dos buzones,
		// incluso cuando comparten nombre.
		accion := func(clave string, hacer func()) *ui.Boton {
			b := c.boton(clave, func() { c.foco = ""; hacer() })
			b.Rotulo = b.Texto + " · " + cmp.Or(a.Address, a.Name, a.ProviderName())
			return b
		}
		nombre := ui.NuevoParrafo(a.Name, tema.TextoBase, ui.Medio, "text", v)
		nombre.PartirPalabras = true
		direccion := c.parrafo(strings.Join(slices.DeleteFunc([]string{a.Address, a.ProviderName()}, func(s string) bool { return s == "" }), " · "), tema.TextoSM, "text-muted")
		direccion.PartirPalabras = true
		textos := container.New(ui.Columna{}, nombre, direccion)
		conectar := accion("externalMail.connect", func() { c.reconectar(a) }).Con(ui.Fantasma, ui.TallaMD)
		conectar.Inerte = conectar.Inerte || !c.disponibleEn(a.Provider)
		botones := make([]fyne.CanvasObject, 0, 3)
		primero := conectar
		if a.Connected {
			servicios := a.Services
			if len(servicios) == 0 {
				servicios = []string{"mail"}
			}
			nombres := make([]string, 0, len(servicios))
			for _, servicio := range servicios {
				nombres = append(nombres, c.t(api.ClaveServicioVinculado(servicio)))
			}
			textos.Add(container.New(ui.Margen{Arr: tema.Espacio(1)},
				c.parrafo(c.t("linkedServices.connected")+": "+strings.Join(nombres, " · "), tema.TextoXS, "text-muted")))
			primero = accion("externalMail.open", func() { c.abrirCuenta(a) })
			botones = append(botones, primero)
		}
		if a.InstanceID == c.foco {
			objetivo = primero
		}
		botones = append(botones, conectar, accion("externalMail.disconnect", func() { c.desconectar(a) }).Con(ui.Fantasma, ui.TallaMD))
		acciones := container.New(ui.Flujo{Hueco: tema.Espacio(2)}, botones...)
		dentro := container.New(filaCuentaExterna{}, textos, acciones)
		caja := ui.NuevaCaja(tema.Color("surface-raised", v), tema.Color("border", v), tema.RadioLG)
		lista.Add(ui.DentroDeCaja(caja, ui.MargenXY(margen, margen), dentro))
	}
	return lista, objetivo
}

// filaCuentaExterna baja las acciones cuando dejan poco espacio para
// identificar el buzón. Se decide al colocar, también al girar el móvil.
type filaCuentaExterna struct{}

func (filaCuentaExterna) reparto(objs []fyne.CanvasObject, ancho float32) interface {
	fyne.Layout
	AltoCon([]fyne.CanvasObject, float32) float32
} {
	hueco := tema.Espacio(2)
	if ancho-objs[1].MinSize().Width-hueco < BaseTextoFilaAjuste {
		return ui.Columna{Hueco: hueco}
	}
	return ui.FilaAuto{Hueco: hueco, Partir: true, Elastico: 1, Derecha: 1}
}

func (f filaCuentaExterna) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, f.AltoCon(objs, BaseTextoFilaAjuste))
}

func (f filaCuentaExterna) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return f.reparto(objs, ancho).AltoCon(objs, ancho)
}

func (f filaCuentaExterna) Layout(objs []fyne.CanvasObject, tam fyne.Size) {
	f.reparto(objs, tam.Width).Layout(objs, tam)
}

// pintarAsistente pone el paso en curso y devuelve el asistente y su barra, que va en el
// pie del diálogo.
func (c *correoExterno) pintarAsistente() (fyne.CanvasObject, *fyne.Container) {
	oauth := c.proveedor != "imap" && c.proveedor != "pop3"
	proveedor := ui.PasoAsistente{Titulo: c.t("externalMail.provider"), Descripcion: c.t("externalMail.body")}
	configurar := ui.PasoAsistente{
		Titulo: c.t("externalMail.account"), Descripcion: c.t("externalMail.tlsBody"),
		PuedeSeguir: c.disponible, RotuloSiguiente: c.t("externalMail.review"), AlSiguiente: func() {
			if c.valido() {
				c.asis.IrA(2)
			}
		},
	}
	if c.icloud {
		configurar.Descripcion = c.t("externalMail.icloudBody")
	}
	if oauth {
		configurar.Titulo, configurar.Descripcion = c.t("linkedServices.services"), c.t("linkedServices.choose")
		configurar.RotuloSiguiente, configurar.AlSiguiente = c.t("externalMail.authorize"), c.autorizar
	}
	pasos := []ui.PasoAsistente{proveedor, configurar}
	if !oauth {
		pasos = append(pasos, ui.PasoAsistente{
			Titulo: c.t("externalMail.review"), Descripcion: c.t("externalMail.testBody"),
			PuedeSeguir: c.disponible, RotuloSiguiente: c.t("externalMail.connect"), AlSiguiente: c.conectar,
		})
	}
	c.paso = min(c.paso, len(pasos)-1)
	ancho, ventana := c.ancho()
	var cuerpo fyne.CanvasObject
	switch c.paso {
	case 0:
		cuerpo = c.pasoProveedor(ancho, ventana)
	case 1:
		cuerpo = c.pasoConfigurar(oauth)
	default:
		cuerpo = c.pasoRevisar()
	}
	pasos[c.paso].Cuerpo = cuerpo
	c.contenido = []fyne.CanvasObject{cuerpo}
	if c.asis == nil {
		c.asis = ui.NuevoAsistente(c.b.P.T)
		c.asis.EnPie = true
		c.asis.AlCambiar = func(n int) { c.paso = n; c.pintar() }
		c.asis.AlCancelar = c.dejarAsistente
	}
	c.asis.Pasos, c.asis.Actual, c.asis.Ventana = pasos, c.paso, ventana
	c.asis.Ocupado, c.asis.SeCorta = c.ocupado, c.autorizando != nil
	c.asis.Refresh()
	return c.asis, c.asis.Pie()
}

// dejarAsistente es su «Cancelar». Esperando al navegador, deja de esperar y se queda en el
// paso: «Continuar al proveedor» lo reintenta con el mismo borrador.
func (c *correoExterno) dejarAsistente() {
	if c.autorizando != nil {
		c.autorizando()
		return
	}
	c.asistente, c.errorClave = false, ""
	c.limpiarClaves()
	c.pintar()
}

func (c *correoExterno) pasoProveedor(ancho, ventana float32) fyne.CanvasObject {
	actual := c.proveedor
	if c.icloud {
		actual = "icloud"
	}
	rejilla := ui.Rejilla{Fijas: 1, Hueco: tema.Espacio(3)}
	if ventana >= 640 {
		rejilla.Fijas = 2
	}
	tarjetas := container.New(rejilla)
	for _, e := range eleccionesCorreo {
		tarjeta := ui.NuevaTarjetaEleccion(nombreEleccion(e), "", func() { c.elegirProveedor(e); c.pintar() }).
			A(rejilla.AnchoColumna(ancho))
		tarjeta.Elegida = e == actual
		tarjetas.Add(tarjeta)
	}
	return tarjetas
}

// elegirProveedor cambia de tarjeta en el asistente. Salir de iCloud no deja sus
// servidores en el formulario genérico.
func (c *correoExterno) elegirProveedor(e string) {
	antes := c.icloud
	c.icloud = e == "icloud"
	c.proveedor = e
	if c.icloud {
		c.proveedor = "imap"
	}
	c.avanzado, c.avanzadoSMTP = false, false
	c.instancia, c.errorClave = "", ""
	c.servicios = []string{"mail"}
	c.limpiarClaves()
	switch {
	case c.icloud:
		c.ponerICloud()
		return
	case antes:
		for _, key := range []string{"host", "username", "smtpHost", "smtpUser"} {
			c.campos[key].PonerTexto("")
		}
		c.campos["smtpPort"].PonerTexto("465")
		c.smtpSecurity = "tls"
	}
	port := "993"
	if c.proveedor == "pop3" {
		port = "995"
	}
	c.campos["port"].PonerTexto(port)
}

func (c *correoExterno) pasoConfigurar(oauth bool) fyne.CanvasObject {
	forma := container.New(ui.Columna{Hueco: tema.Espacio(4)})
	if !c.disponible() {
		forma.Add(ui.NuevaAyudaEnLinea(c.t("externalMail.unavailable")).ConTono(ui.AyudaAviso))
	}
	if oauth {
		forma.Add(c.casillasDeServicios())
		return forma
	}
	forma.Add(c.campo("name", "common.name"))
	forma.Add(c.campo("address", "common.address"))
	usuario := c.campos["username"]
	if c.icloud {
		usuario.PonerMarcaDeAgua(c.campos["address"].Texto())
		forma.Add(c.campo("password", "externalMail.password"))
		// Donde se crea la contraseña de app: el mismo enlace que la web.
		forma.Add(container.New(ui.Flujo{}, ui.NuevoEnlace(c.t("externalMail.icloudLink"), tema.TextoSM, ui.Medio, "primary-text", func() {
			if c.b.Abridor != nil {
				_ = api.AbrirFuera(c.b.Abridor, api.ICloudMail.AccountPage)
			}
		})))
		// Un dominio propio de iCloud+ o un alias entra con la dirección principal de
		// iCloud: vacío, el usuario es la dirección de arriba.
		forma.Add(c.plegable(&c.avanzado, c.campo("username", "externalMail.username")))
		return forma
	}
	usuario.PonerMarcaDeAgua("")
	seguridad := ui.NuevoSelector([]string{"TLS", "STARTTLS"}, func(index int) {
		c.smtpSecurity = "tls"
		port := "465"
		if index == 1 {
			c.smtpSecurity = "starttls"
			port = "587"
		}
		c.campos["smtpPort"].PonerTexto(port)
	})
	if c.smtpSecurity == "starttls" {
		seguridad.Elegida = 1
	}
	seguridad.Rotulo = c.t("externalMail.security")
	seguridad.Inerte(c.enMarcha())
	servidor := func(titulo string, partes ...fyne.CanvasObject) {
		forma.Add(container.New(ui.Columna{Hueco: tema.Espacio(3)},
			append([]fyne.CanvasObject{ui.NuevoRotulo(c.t(titulo), tema.TextoSM, ui.SemiNegrita, "text")}, partes...)...))
	}
	servidor("externalMail.incoming", c.campo("host", "externalMail.host"),
		c.plegable(&c.avanzado, c.campo("port", "externalMail.port"), c.campo("username", "externalMail.username")),
		c.campo("password", "externalMail.password"))
	servidor("externalMail.outgoing", c.campo("smtpHost", "externalMail.host"),
		c.plegable(&c.avanzadoSMTP, c.campo("smtpPort", "externalMail.port"),
			ui.GrupoCampo(c.t("externalMail.security"), false, seguridad, "", ""),
			c.campo("smtpUser", "externalMail.username"), c.campo("smtpPassword", "externalMail.smtpPassword")))
	return forma
}

// plegable son unas «Opciones avanzadas» (`<details>`) con lo que despliegan.
func (c *correoExterno) plegable(abierto *bool, dentro ...fyne.CanvasObject) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	marca := iconos.ChevronDerecha
	if *abierto {
		marca = iconos.ChevronAbajo
	}
	aire := (ui.SueloTactil(tema.TextoSM.Linea) - tema.TextoSM.Linea) / 2
	resumen := container.New(ui.MargenXY(0, aire), container.New(ui.Fila{Hueco: tema.Espacio(1)},
		container.New(ui.Margen{Arr: (tema.TextoSM.Linea - 14) / 2}, iconos.Trazo(marca, 14, "text", v).Objeto()), ui.NuevoRotulo(c.t("externalMail.advanced"), tema.TextoSM, ui.Medio, "text")))
	opciones := nuevoTodoPulsable(resumen, c.t("externalMail.advanced"), func() {
		*abierto = !*abierto
		c.pintar()
	})
	opciones.encima = "" // un `<summary>` no se tiñe
	caja := container.New(ui.Columna{Hueco: tema.Espacio(3)}, container.New(ui.Flujo{}, opciones))
	if *abierto {
		caja.Objects = append(caja.Objects, dentro...)
		return caja
	}
	// Plegado, el `<summary>` conserva el margen que lo separa de lo que esconde.
	return container.New(ui.Margen{Abj: tema.Espacio(3)}, caja)
}

// valido es el `reportValidity` del formulario: marca el primer campo que falta o no vale,
// lo deja a la vista y le da el foco.
func (c *correoExterno) valido() bool {
	valor := func(k string) string { return strings.TrimSpace(c.campos[k].Texto()) }
	hay := func(k string) bool { return c.campos[k].Texto() != "" }
	conTexto := func(k string) bool { return valor(k) != "" }
	direccion := func(k string) bool { return esDireccion(valor(k)) }
	puerto := func(k string) bool { _, ok := leerPuerto(valor(k)); return ok }
	type revision struct {
		campo string
		vale  func(string) bool
	}
	revisar := []revision{
		{"address", direccion},
		{"host", conTexto},
		{"port", puerto},
		{"password", hay},
		{"smtpHost", conTexto},
		{"smtpPort", puerto},
	}
	if c.icloud { // sus servidores son fijos, y su usuario es otra dirección o ninguno
		revisar = []revision{
			{"address", direccion},
			{"password", hay},
			{"username", func(k string) bool { return !conTexto(k) || direccion(k) }},
		}
	}
	i := slices.IndexFunc(revisar, func(r revision) bool { return !r.vale(r.campo) })
	if i < 0 {
		c.errorClave = ""
		return true
	}
	malo := revisar[i].campo
	c.avanzado = c.avanzado || malo == "port" || malo == "username"
	c.avanzadoSMTP = c.avanzadoSMTP || malo == "smtpPort"
	c.campos[malo].Invalida = true
	c.errorClave = "externalMail.invalidConfiguration"
	c.pintar()
	c.b.enfocar(c.campos[malo])
	ui.MostrarFoco(c.d.Desplazador(), c.b.P.Lienzo(), 0)
	return false
}

// casillasDeServicios es el paso de un proveedor con su propio inicio de sesión: qué se
// conecta, además del correo.
func (c *correoExterno) casillasDeServicios() *fyne.Container {
	caja := container.New(ui.Columna{Hueco: tema.Espacio(3)}, c.parrafo(c.t("externalMail.oauthBody"), tema.TextoSM, "text-muted"))
	if len(c.servicios) == 0 {
		c.servicios = []string{"mail"}
	}
	capabilities := []api.LinkedServiceCapability{{Service: "mail", Available: true}}
	for _, provider := range c.cuentas.Providers {
		if provider.Provider == c.proveedor && len(provider.Services) > 0 {
			capabilities = provider.Services
			break
		}
	}
	for _, capability := range capabilities {
		choice := ui.NuevaCasilla(c.t(api.ClaveServicioVinculado(capability.Service)), func(checked bool) {
			if checked {
				if !slices.Contains(c.servicios, capability.Service) {
					c.servicios = append(c.servicios, capability.Service)
				}
			} else {
				c.servicios = slices.DeleteFunc(c.servicios, func(service string) bool { return service == capability.Service })
			}
		})
		choice.Marcada = slices.Contains(c.servicios, capability.Service)
		choice.AnchoEtiqueta = ui.Medir(choice.Etiqueta, tema.TextoBase, ui.Normal).Width
		if c.ocupado || !capability.Available || capability.Service == "mail" {
			choice.Disable()
		}
		grupo := container.New(ui.Columna{Hueco: tema.Espacio(1)}, choice)
		if !capability.Available {
			key := "linkedServices.notSupported"
			if capability.Reason == "workspace_admin_required" {
				key = "linkedServices.keepAdmin"
			}
			grupo.Add(c.parrafo(c.t(key), tema.TextoSM, "text-muted"))
		}
		caja.Add(grupo)
	}
	return caja
}

// pasoRevisar es el `<dl>`: la dirección y los dos servidores, con su seguridad.
func (c *correoExterno) pasoRevisar() fyne.CanvasObject {
	valor := func(k string) string { return strings.TrimSpace(c.campos[k].Texto()) }
	lista := container.New(ui.Columna{Hueco: tema.Espacio(3)})
	for _, x := range [][2]string{
		{"common.address", valor("address")},
		{"externalMail.incoming", valor("host") + ":" + valor("port") + " · TLS"},
		{"externalMail.outgoing", valor("smtpHost") + ":" + valor("smtpPort") + " · " + strings.ToUpper(c.smtpSecurity)},
	} {
		dato := c.parrafo(x[1], tema.TextoSM, "text")
		dato.PartirPalabras = true
		lista.Add(container.New(ui.Columna{}, c.parrafo(c.t(x[0]), tema.TextoSM, "text-muted"), dato))
	}
	return lista
}
