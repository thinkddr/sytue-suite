// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # La página de ajustes (`MailSettings.tsx`, design.md §8.4)
//
// Antes eran ocho filas sueltas en una sección plegada del lateral, cada una abriendo
// su diálogo sin decir qué cambiaba: se leían como carpetas y «Certificado de firma del
// correo» no explicaba para qué servía hasta pulsarlo. Ahora el lateral tiene UNA
// entrada, «Ajustes», que pone en lugar de la lista y el lector una página por temas
// (`SettingsShell` + `SettingsSection`): cada fila con su frase llana, su estado cuando
// se sabe sin abrir nada (la firma está puesta; la autorespuesta responde ahora) y su
// botón, que abre el editor de siempre.

// Medidas de la página: `SettingsShell` con el rem de 16.
const (
	// BaseTextoFilaAjuste es el `basis-64` del texto de una fila: por debajo, el
	// botón baja a su propia línea (`flex-wrap`).
	BaseTextoFilaAjuste float32 = 64 * 0.25 * tema.Rem
)

// entradaAjuste es una fila de la página: la clave del editor (la misma que en la web,
// `AjusteMail`), su nombre, para qué sirve y el verbo del botón. Sin verbo, la fila no
// abre ningún editor: se elige en ella misma con un selector (`PaginaAjustes.selector`),
// como en la web, que es un valor de pocos y no un formulario.
type entradaAjuste struct {
	clave, titulo, descripcion, accion string
}

// grupoAjustes es una sección de la página, en el orden de `MailSettings.tsx`.
type grupoAjustes struct {
	titulo, descripcion string
	filas               []entradaAjuste
}

var gruposAjustes = []grupoAjustes{
	{titulo: "settings.writingTitle", filas: []entradaAjuste{
		{"signature", "nav.signature", "settings.signatureDescription", "settings.edit"},
		{"templates", "settings.templatesTitle", "settings.templatesDescription", "settings.manage"},
		{"vacation", "nav.vacation", "settings.vacationDescription", "settings.edit"},
		{"undo-send", "settings.undoSendTitle", "settings.undoSendDescription", ""},
		{"reply", "settings.replyTitle", "settings.replyDescription", ""},
		{"self-copy", "settings.selfCopyTitle", "settings.selfCopyDescription", ""},
	}},
	{titulo: "settings.readingTitle", filas: []entradaAjuste{
		{"density", "settings.densityTitle", "settings.densityDescription", ""},
		{"text-size", "settings.textSizeTitle", "settings.textSizeDescription", ""},
		{"mark-read", "settings.markReadTitle", "settings.markReadDescription", ""},
		{"auto-advance", "settings.autoAdvanceTitle", "settings.autoAdvanceDescription", ""},
		{"swipe-right", "settings.swipeRightTitle", "settings.swipeDescription", ""},
		{"swipe-left", "settings.swipeLeftTitle", "settings.swipeDescription", ""},
		{"trusted-senders", "settings.trustedSendersTitle", "settings.trustedSendersDescription", ""},
		{"important-senders", "vip.title", "vip.description", ""},
	}},
	{titulo: "settings.addressesTitle", filas: []entradaAjuste{
		{"aliases", "nav.aliases", "settings.aliasesDescription", "settings.manage"},
		{"shared", "nav.sharedAndDelegation", "settings.sharedDescription", "settings.manage"},
	}},
	{titulo: "settings.sortingTitle", filas: []entradaAjuste{
		{"rules", "nav.rules", "settings.rulesDescription", "settings.manage"},
		{"largest", "largest.title", "largest.body", "scheduled.skippedView"},
	}},
	{titulo: "settings.securityTitle", descripcion: "settings.securityDescription", filas: []entradaAjuste{
		{"smime-anchor", "nav.smimeAnchor", "settings.anchorDescription", "settings.download"},
		{"smime-identity", "nav.smimeIdentity", "settings.identityDescription", "settings.install"},
	}},
	{titulo: "settings.clientsTitle", filas: []entradaAjuste{
		{"mail-clients", "nav.mailClients", "settings.mailClientsDescription", "settings.openId"},
		{"mail-links", "shell.os.mailLinks", "", ""},
	}},
}

// EstadoAjuste es la insignia de una fila y la frase que la explica, si se sabe.
type EstadoAjuste struct {
	Tono    ui.Tono
	Rotulo  string
	Detalle string
}

// PaginaAjustes es el ESTADO de la página: lo que la app sabe y la acción de cada fila.
type PaginaAjustes struct {
	T *i18n.Translator
	// Ventana es el ancho de la ventana: decide el canalón (`px-4 sm:px-6`).
	Ventana float32
	// Firma dice si hay firma guardada; Vacaciones, el estado de la autorespuesta o nil
	// si no se ha podido leer (la fila se queda sin insignia: no se inventa «apagada»).
	Firma      bool
	Vacaciones *EstadoAjuste
	// AlAbrir abre el editor de una fila, por su clave.
	AlAbrir func(clave string)
	// Ocultas son las filas que no se ofrecen, por su clave (la edición local no tiene
	// alias, compartidos, S/MIME ni «Clientes de correo»). Un grupo sin filas no sale.
	// Nil: todas, como siempre.
	Ocultas map[string]bool
	// Deshacer es la ventana de deshacer el envío, en segundos, y Avance el modo del
	// auto-avance (preferencias.go); AlCambiarDeshacer y AlCambiarAvance guardan lo
	// elegido en sus selectores.
	Deshacer          int
	Avance            string
	AlCambiarDeshacer func(segundos int)
	AlCambiarAvance   func(modo string)
	// Densidad es la de la lista. Es siempre de este dispositivo: depende de su pantalla.
	Densidad          string
	AlCambiarDensidad func(densidad string)
	// Elegidas son los valores de las demás filas que se eligen de una lista (elecciones),
	// por su clave, y AlElegir guarda el nuevo.
	Elegidas map[string]string
	AlElegir func(clave, valor string)
	// Direcciones son las de las filas que las enumeran (listasDeDirecciones), por su
	// clave, y AlQuitarDireccion quita una.
	Direcciones       map[string][]string
	AlQuitarDireccion func(clave, direccion string)
	// EnEsteDispositivo pone «En este dispositivo» en las filas de «Deshacer el envío» y de
	// lectura que en la web son de la cuenta: con el correo en la bóveda se guardan aquí, y
	// en otro equipo se eligen otra vez.
	EnEsteDispositivo bool
	// EnlacesDeCorreo dice si los enlaces de correo del equipo los abre ya esta app, y
	// AlPedirEnlaces los pide. Nil: aquí no se puede cambiar, y la fila no sale.
	EnlacesDeCorreo *bool
	AlPedirEnlaces  func()

	// desplaza dura lo que la página: rehacerla con cada dato no la devuelve arriba.
	desplaza *container.Scroll
	// Botones y selectores por clave, para las pruebas y para el foco.
	botones    map[string]*ui.Boton
	selectores map[string]*ui.Selector
	enlaces    *ui.Eleccion
}

// estado es la insignia de una fila, o nil si esa fila no tiene.
func (p *PaginaAjustes) estado(clave string) *EstadoAjuste {
	switch clave {
	case "signature":
		if p.Firma {
			return &EstadoAjuste{Tono: ui.InsigniaExito, Rotulo: p.T.T("settings.signatureOn", nil)}
		}
		return &EstadoAjuste{Tono: ui.InsigniaNeutra, Rotulo: p.T.T("settings.signatureOff", nil)}
	case "vacation":
		return p.Vacaciones
	case "undo-send", "auto-advance", "swipe-right", "swipe-left", "trusted-senders":
		if p.EnEsteDispositivo {
			return &EstadoAjuste{Tono: ui.InsigniaNeutra, Rotulo: p.T.T("settings.onThisDevice", nil)}
		}
	case "density", "text-size", "mark-read", "reply", "self-copy", "important-senders":
		return &EstadoAjuste{Tono: ui.InsigniaNeutra, Rotulo: p.T.T("settings.onThisDevice", nil)}
	}
	return nil
}

// Anchos de los selectores de las filas: el `w-28` y el `min-w-56` de `MailSettings.tsx`.
const (
	anchoSelectorDeshacer float32 = 28 * 0.25 * tema.Rem
	anchoSelectorAvance   float32 = 56 * 0.25 * tema.Rem
)

// eleccionAjuste es una fila que se elige de una lista de pocos: sus valores y la clave del
// texto de cada uno. Sin claves, el rótulo se escribe con el idioma (los porcentajes).
type eleccionAjuste struct {
	titulo  string
	valores []string
	claves  []string
}

var elecciones = map[string]eleccionAjuste{
	"reply":       {"settings.replyTitle", []string{RespondeAUna, RespondeATodo}, []string{"reader.reply", "reader.replyAll"}},
	"self-copy":   {"settings.selfCopyTitle", []string{SinCopiaParaMi, CopiaEnCC, CopiaEnCCO}, []string{"settings.selfCopyOff", "compose.cc", "compose.bcc"}},
	"text-size":   {"settings.textSizeTitle", valoresDeTamano(), nil},
	"mark-read":   {"settings.markReadTitle", ModosMarcarLeido, []string{"settings.markReadNow", "settings.markReadDelay", "settings.markReadManual"}},
	"swipe-right": {"settings.swipeRightTitle", accionesDeslizar, clavesDeslizar},
	"swipe-left":  {"settings.swipeLeftTitle", accionesDeslizar, clavesDeslizar},
}

var clavesDeslizar = []string{"settings.swipeArchive", "settings.swipeTrash", "settings.swipeRead", "settings.swipeNone"}

func valoresDeTamano() []string {
	out := make([]string, 0, len(TamanosTexto))
	for _, n := range TamanosTexto {
		out = append(out, strconv.Itoa(n))
	}
	return out
}

// eleccion es el selector de una fila de `elecciones`.
func (p *PaginaAjustes) eleccion(clave string, e eleccionAjuste) *ui.Selector {
	rotulos := make([]string, len(e.valores))
	for i, v := range e.valores {
		if e.claves != nil {
			rotulos[i] = p.T.T(e.claves[i], nil)
			continue
		}
		n, _ := strconv.Atoi(v)
		rotulos[i] = i18n.FormatPercent(p.T.Locale(), float64(n)/100)
	}
	s := ui.NuevoSelector(rotulos, func(i int) {
		if p.Elegidas == nil {
			p.Elegidas = map[string]string{}
		}
		p.Elegidas[clave] = e.valores[i]
		if p.AlElegir != nil {
			p.AlElegir(clave, e.valores[i])
		}
	})
	s.Elegida = max(slices.Index(e.valores, p.Elegidas[clave]), 0)
	s.Ancho, s.Rotulo = max(anchoSelectorAvance, s.MinSize().Width), p.T.T(e.titulo, nil)
	return s
}

// listaDeDirecciones es una fila que enumera direcciones con su «Quitar».
type listaDeDirecciones struct{ vacia, quitarA string }

var listasDeDirecciones = map[string]listaDeDirecciones{
	"trusted-senders":   {"settings.trustedSendersEmpty", "settings.trustedSendersRemoveFor"},
	"important-senders": {"vip.empty", "vip.removeNamed"},
}

// textoAjuste deja leer también cadenas sin espacios, como una dirección cuyo
// dominio distingue dos cuentas con el mismo nombre.
func textoAjuste(texto string, peso ui.Peso, v tema.Variante) *ui.Parrafo {
	p := ui.NuevoParrafo(texto, tema.TextoSM, peso, "text", v)
	p.PartirPalabras = true
	return p
}

// lista muestra una fila por dirección, debajo del texto y a todo el ancho.
func (p *PaginaAjustes) lista(clave string, l listaDeDirecciones, v tema.Variante) fyne.CanvasObject {
	t := p.T
	if len(p.Direcciones[clave]) == 0 {
		return ui.NuevoParrafo(t.T(l.vacia, nil), tema.TextoSM, ui.Normal, "text-subtle", v)
	}
	filas := make([]fyne.CanvasObject, 0, len(p.Direcciones[clave]))
	for _, d := range p.Direcciones[clave] {
		quitar := ui.NuevoBoton(t.T("settings.trustedSendersRemove", nil), func() {
			if p.AlQuitarDireccion != nil {
				p.AlQuitarDireccion(clave, d)
			}
		}).Con(ui.Fantasma, ui.TallaSM)
		quitar.Rotulo = t.T(l.quitarA, i18n.Vars{"address": d})
		p.botones[clave+" "+d] = quitar
		filas = append(filas, container.New(
			ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(1), Arr: tema.Espacio(1), Abj: tema.Espacio(1)},
			container.New(ui.FilaAuto{Hueco: tema.Espacio(1), Partir: true, Elastico: 1, Derecha: 1}, textoAjuste(d, ui.Normal, v), quitar)))
	}
	return enCajaConFiletes(filas)
}

// selector es el control de una fila que se elige en ella misma (ver entradaAjuste), o
// nil si esa fila abre un editor. Lo elegido se guarda al momento, sin diálogo.
func (p *PaginaAjustes) selector(clave string) *ui.Selector {
	t := p.T
	var s *ui.Selector
	switch clave {
	case "undo-send":
		opciones := make([]string, len(OpcionesDeshacer))
		for i, n := range OpcionesDeshacer {
			opciones[i] = t.T("settings.undoSendOption", i18n.Vars{"count": n})
		}
		s = ui.NuevoSelector(opciones, func(i int) {
			p.Deshacer = OpcionesDeshacer[i]
			if p.AlCambiarDeshacer != nil {
				p.AlCambiarDeshacer(p.Deshacer)
			}
		})
		s.Elegida, s.Ancho = slices.Index(OpcionesDeshacer, p.Deshacer), max(anchoSelectorDeshacer, s.MinSize().Width)
		s.Rotulo = t.T("settings.undoSendTitle", nil)
	case "auto-advance":
		rotulos := map[string]string{
			AvanceMasAntigua:  "settings.autoAdvanceOlder",
			AvanceMasReciente: "settings.autoAdvanceNewer",
			AvanceALista:      "settings.autoAdvanceList",
		}
		opciones := make([]string, len(ModosAvance))
		for i, m := range ModosAvance {
			opciones[i] = t.T(rotulos[m], nil)
		}
		s = ui.NuevoSelector(opciones, func(i int) {
			p.Avance = ModosAvance[i]
			if p.AlCambiarAvance != nil {
				p.AlCambiarAvance(p.Avance)
			}
		})
		// `w-auto min-w-56`: con Ancho a 0 mide su opción más larga, y no baja de 14rem.
		// Con el `w-56` fijo, «Abrir la siguiente (más antigua)» se cortaba en «…».
		s.Elegida = slices.Index(ModosAvance, p.Avance)
		s.Ancho = max(anchoSelectorAvance, s.MinSize().Width)
		s.Rotulo = t.T("settings.autoAdvanceTitle", nil)
	case "density":
		densidades := []string{DensidadComoda, DensidadCompacta}
		s = ui.NuevoSelector([]string{t.T("settings.densityComfortable", nil), t.T("settings.densityCompact", nil)}, func(i int) {
			p.Densidad = densidades[i]
			if p.AlCambiarDensidad != nil {
				p.AlCambiarDensidad(p.Densidad)
			}
		})
		s.Elegida, s.Ancho = max(slices.Index(densidades, p.Densidad), 0), max(anchoSelectorAvance, s.MinSize().Width)
		s.Rotulo = t.T("settings.densityTitle", nil)
	default:
		if e, hay := elecciones[clave]; hay {
			return p.eleccion(clave, e)
		}
		return nil
	}
	return s
}

// filasDe son las filas de un grupo que se ofrecen: sin las ocultas ni las listas de
// direcciones que nadie sabe leer aquí.
func (p *PaginaAjustes) filasDe(g grupoAjustes) []entradaAjuste {
	return slices.DeleteFunc(slices.Clone(g.filas), func(e entradaAjuste) bool {
		_, esLista := listasDeDirecciones[e.clave]
		return p.Ocultas[e.clave] || esLista && p.Direcciones[e.clave] == nil ||
			e.clave == "mail-links" && p.EnlacesDeCorreo == nil
	})
}

// Objeto monta la página sobre el fondo de la hoja: el `SettingsShell` de la suite con
// una `SettingsSection` por grupo (§2.8: no se reimplementan por app).
//
//nolint:gocognit // Una sección por grupo de ajustes, montada de una vez como el SettingsShell de la web.
func (p *PaginaAjustes) Objeto(v tema.Variante) fyne.CanvasObject {
	t := p.T
	p.botones = map[string]*ui.Boton{}
	p.selectores = map[string]*ui.Selector{}

	snug := tema.Escalon{Tam: tema.TextoSM.Tam, Linea: 1.375 * tema.TextoSM.Tam}
	secciones := make([]fyne.CanvasObject, 0, len(gruposAjustes))
	for _, g := range gruposAjustes {
		lista := &listaAjustes{}
		var objetos []fyne.CanvasObject
		filas := p.filasDe(g)
		if len(filas) == 0 {
			continue
		}
		for i, e := range filas {
			f := &filaAjuste{clave: e.clave}
			if i > 0 {
				// `divide-y divide-border`: el filete va ENTRE filas, no encima de la primera.
				f.linea = canvas.NewRectangle(tema.Color("border", v))
				objetos = append(objetos, f.linea)
			}
			f.titulo = textoAjuste(t.T(e.titulo, nil), ui.SemiNegrita, v)
			objetos = append(objetos, f.titulo)
			if e.descripcion != "" {
				f.desc = ui.NuevoParrafo(t.T(e.descripcion, nil), snug, ui.Normal, "text-muted", v)
				objetos = append(objetos, f.desc)
			}
			if st := p.estado(e.clave); st != nil {
				f.insignia = ui.NuevaInsignia(st.Rotulo, st.Tono)
				objetos = append(objetos, f.insignia)
				// El detalle solo cuando dice algo que la descripción no («responde hasta
				// el 14 de marzo»). Apagada, la insignia ya lo dice todo.
				if st.Detalle != "" && st.Tono != ui.InsigniaNeutra {
					f.detalle = ui.NuevoParrafo(st.Detalle, snug, ui.Normal, "text", v)
					objetos = append(objetos, f.detalle)
				}
			}
			clave := e.clave
			if l, hay := listasDeDirecciones[clave]; hay {
				f.control, f.debajo = p.lista(clave, l, v), true
				objetos = append(objetos, f.control)
				lista.filas = append(lista.filas, f)
				continue
			}
			if clave == "mail-links" {
				p.enlaces = p.casillaDeEnlaces(t.T(e.titulo, nil))
				f.control = p.enlaces
				objetos = append(objetos, f.control)
				lista.filas = append(lista.filas, f)
				continue
			}
			if sel := p.selector(clave); sel != nil {
				p.selectores[clave] = sel
				f.control = sel
				objetos = append(objetos, sel)
				lista.filas = append(lista.filas, f)
				continue
			}
			f.boton = ui.NuevoBoton(t.T(e.accion, nil), func() {
				if p.AlAbrir != nil {
					p.AlAbrir(clave)
				}
			}).Con(ui.Secundario, ui.TallaSM)
			// El rótulo solo («Gestionar») se repite en varias filas: el nombre accesible
			// dice QUÉ se gestiona, como lo diría quien lo ve al lado.
			f.boton.Rotulo = t.T(e.accion, nil) + ": " + t.T(e.titulo, nil)
			if clave == "mail-clients" {
				f.boton.IconoDetras = iconos.FlechaArribaDerecha
			}
			p.botones[clave] = f.boton
			f.control = f.boton
			objetos = append(objetos, f.boton)
			lista.filas = append(lista.filas, f)
		}
		descripcion := ""
		if g.descripcion != "" {
			descripcion = t.T(g.descripcion, nil)
		}
		secciones = append(secciones, ui.NuevaSeccionAjustes(t.T(g.titulo, nil), descripcion, container.New(lista, objetos...)))
	}
	marco := ui.NuevoMarcoAjustes(t.T("settings.title", nil), t.T("settings.description", nil), secciones...)
	// La hoja va junto al menú: el `sm:px-6` lo decide la ventana. Y hasta su primer
	// Layout, el desplazamiento la mide a lo que mide la hoja.
	marco.Ventana = p.Ventana
	marco.Resize(fyne.NewSize(max(ui.AnchoHoja(p.Ventana, ui.AnchoMenu(false), 0), 1), 0))

	if p.desplaza == nil {
		p.desplaza = container.NewVScroll(marco)
	} else {
		ui.Reponer(p.desplaza, marco)
	}
	return container.NewStack(canvas.NewRectangle(tema.Color(ui.FondoHoja, v)), p.desplaza)
}

// Boton es el botón de una fila, por su clave (nil si no está montada).
func (p *PaginaAjustes) Boton(clave string) *ui.Boton { return p.botones[clave] }

// Selector es el selector de una fila que se elige en ella misma, por su clave (nil si
// no está montada o si la fila abre un editor).
func (p *PaginaAjustes) Selector(clave string) *ui.Selector { return p.selectores[clave] }

type filaAjuste struct {
	clave    string
	linea    *canvas.Rectangle
	titulo   *ui.Parrafo
	insignia *ui.Insignia
	desc     *ui.Parrafo // nil si el título ya lo dice todo
	detalle  *ui.Parrafo
	boton    *ui.Boton
	// control es lo que va a la derecha de la fila: su botón o, en las que se eligen
	// ahí mismo, su selector.
	control   fyne.CanvasObject
	apilada   bool // el control bajó a su línea: no cabía al lado del texto
	debajo    bool // el control es una lista: siempre en su línea y a todo el ancho
	anchoText float32
}

// listaAjustes es lo de dentro de una sección: las filas con sus filetes, con el
// `-my-2` de la lista (sube 8 hacia el título y baja 8 en el borde de la tarjeta).
// Todo depende del ancho —el reparto de cada párrafo y si el botón cabe al lado del
// texto—, así que dice su alto a un ancho (`AltoCon`) y la sección lo pide así.
type listaAjustes struct{ filas []*filaAjuste }

// AltoCon es el alto de la lista a ese ancho.
func (l *listaAjustes) AltoCon(_ []fyne.CanvasObject, ancho float32) float32 {
	alto := -2 * tema.Espacio(2)
	for _, f := range l.filas {
		alto += f.filete() + f.medir(ancho)
	}
	return alto
}

func (l *listaAjustes) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, l.AltoCon(objs, BaseTextoFilaAjuste))
}

func (l *listaAjustes) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	y := -tema.Espacio(2)
	for _, f := range l.filas {
		h := f.medir(t.Width)
		if f.linea != nil {
			f.linea.Move(fyne.NewPos(0, y))
			f.linea.Resize(fyne.NewSize(t.Width, tema.Borde))
		}
		y += f.filete()
		f.colocar(0, y, t.Width, h)
		y += h
	}
}

// filete es lo que suma el `divide-y`: es un borde, no una raya sobre el relleno.
func (f *filaAjuste) filete() float32 {
	if f.linea == nil {
		return 0
	}
	return tema.Borde
}

// medir mide una fila a ese ancho interior, sin su filete, y decide si el botón va al lado.
func (f *filaAjuste) medir(ancho float32) float32 {
	b := f.medidaControl(ancho)
	f.apilada = f.debajo || ancho-b.Width-tema.Espacio(4) < BaseTextoFilaAjuste
	f.anchoText = ancho
	if !f.apilada {
		f.anchoText = ancho - b.Width - tema.Espacio(4)
	}
	texto := f.altoTexto()
	if f.apilada {
		return 2*tema.Espacio(3) + texto + tema.Espacio(2) + b.Height
	}
	return 2*tema.Espacio(3) + max(texto, b.Height)
}

// medidaControl es lo que pide el control; una lista, todo el ancho y el alto que le salga.
func (f *filaAjuste) medidaControl(ancho float32) fyne.Size {
	if f.debajo {
		return fyne.NewSize(ancho, ui.AltoA(f.control, ancho))
	}
	return f.control.MinSize()
}

func (f *filaAjuste) altoDesc() float32 {
	if f.desc == nil {
		return 0
	}
	return ui.AltoParrafo(f.desc, f.anchoText)
}

func (f *filaAjuste) altoInsignia() float32 {
	if f.insignia == nil {
		return 0
	}
	return f.insignia.MinSize().Height
}

// insigniaAbajo dice si la insignia baja de línea porque no cabe tras el título
// (`flex-wrap gap-2`): en el teléfono, «En este dispositivo» se salía de la tarjeta.
func (f *filaAjuste) insigniaAbajo() bool {
	return f.insignia != nil && f.anchoTitulo()+tema.Espacio(2)+f.insignia.MinSize().Width > f.anchoText
}

func (f *filaAjuste) anchoTitulo() float32 {
	return ui.Medir(f.titulo.Texto, f.titulo.Escalon, f.titulo.Peso).Width
}

// altoCabeza incluye todas las líneas del título y su insignia.
func (f *filaAjuste) altoCabeza() float32 {
	h := ui.AltoParrafo(f.titulo, f.anchoText)
	if f.insigniaAbajo() {
		return h + tema.Espacio(2) + f.altoInsignia()
	}
	return max(h, f.altoInsignia())
}

// colocar pone la fila ya medida en su caja.
func (f *filaAjuste) colocar(x, y, ancho, alto float32) {
	b := f.medidaControl(ancho)
	// Debajo del texto, los selectores comparten el mismo borde derecho.
	b.Width = min(b.Width, ancho)
	if _, selector := f.control.(*ui.Selector); selector && f.apilada {
		b.Width = ancho
	}
	texto := alto - 2*tema.Espacio(3)
	if f.apilada {
		texto -= tema.Espacio(2) + b.Height
	}
	yt := y + tema.Espacio(3)
	if !f.apilada {
		// `items-center`: el bloque de texto y el botón, centrados entre sí.
		yt += (texto - f.altoTexto()) / 2
	}
	linea := f.altoCabeza()
	tt := ui.MedidaParrafo(f.titulo, f.anchoText)
	if f.insignia != nil && !f.insigniaAbajo() {
		tt.Width = f.anchoTitulo()
	}
	f.titulo.Resize(tt)
	switch {
	case f.insigniaAbajo():
		f.titulo.Move(fyne.NewPos(x, yt))
		is := f.insignia.MinSize()
		f.insignia.Move(fyne.NewPos(x, yt+linea-is.Height))
		f.insignia.Resize(fyne.NewSize(min(is.Width, f.anchoText), is.Height))
	default:
		f.titulo.Move(fyne.NewPos(x, yt+(linea-tt.Height)/2))
		if f.insignia != nil {
			is := f.insignia.MinSize()
			f.insignia.Move(fyne.NewPos(x+tt.Width+tema.Espacio(2), yt+(linea-is.Height)/2))
			f.insignia.Resize(is)
		}
	}
	yd := yt + linea + tema.Espacio(0.5)
	if f.desc != nil {
		ponerParrafo(f.desc, x, yd, f.anchoText)
	}
	if f.detalle != nil {
		ponerParrafo(f.detalle, x, yd+f.altoDesc()+tema.Espacio(0.5), f.anchoText)
	}
	if f.apilada {
		f.control.Move(fyne.NewPos(x, y+alto-tema.Espacio(3)-b.Height))
	} else {
		f.control.Move(fyne.NewPos(x+ancho-b.Width, y+(alto-b.Height)/2))
	}
	f.control.Resize(b)
}

func (f *filaAjuste) altoTexto() float32 {
	alto := f.altoCabeza() + tema.Espacio(0.5) + f.altoDesc()
	if f.detalle != nil {
		alto += tema.Espacio(0.5) + ui.AltoParrafo(f.detalle, f.anchoText)
	}
	return alto
}

func ponerParrafo(p *ui.Parrafo, x, y, ancho float32) {
	p.Move(fyne.NewPos(x, y))
	p.Resize(ui.MedidaParrafo(p, ancho))
}

// ---- El buzón ----

// verAjustes pone la página de ajustes en lugar de la lista y el lector.
func (b *Buzon) verAjustes() {
	b.P.CerrarCajon()
	if b.P.Ajustes == nil {
		b.P.Ajustes = &PaginaAjustes{
			T: b.P.T, AlAbrir: b.abrirAjuste,
			AlCambiarDeshacer: b.cambiarVentanaDeshacer, AlCambiarAvance: b.cambiarModoAvance,
			AlCambiarDensidad: b.cambiarDensidad,
			AlElegir:          b.elegirAjuste, AlQuitarDireccion: b.quitarDireccion,
			AlPedirEnlaces: b.pedirEnlaces,
		}
	}
	b.ponerAjustesDelDispositivo()
	b.P.Ajustes.Ocultas = b.ajustesOcultos()
	b.P.Ajustes.Deshacer, b.P.Ajustes.Avance = b.ventanaDeshacer(), b.modoAvance()
	b.P.Ajustes.Densidad = normalizarDensidad(b.guardado(ClaveDensidad))
	b.P.Ajustes.EnEsteDispositivo = b.AjustesDelDispositivo
	if c := b.P.Lienzo(); c != nil {
		b.P.Ajustes.Ventana = c.Size().Width
	}
	b.P.Ajustes.Firma = strings.TrimSpace(b.firma) != ""
	b.P.Refrescar()
	b.leerEstadoAjustes()
}

// cambiarVentanaDeshacer y cambiarModoAvance guardan lo elegido en su fila y lo dicen,
// como la web (`settings.undoSendSaved`, `settings.readingSaved`). Se guarda en el
// almacén de la sesión, que no falla: no hay vuelta atrás que hacer.
func (b *Buzon) cambiarVentanaDeshacer(segundos int) {
	b.ponerVentanaDeshacer(segundos)
	b.avisar(ui.AvisoExito, "settings.undoSendSaved", nil)
}

func (b *Buzon) cambiarModoAvance(modo string) {
	b.ponerModoAvance(modo)
	b.avisar(ui.AvisoExito, "settings.readingSaved", nil)
}

// ponerAjustesDelDispositivo lleva a la página lo guardado de las filas de `elecciones` y las
// listas de direcciones.
func (b *Buzon) ponerAjustesDelDispositivo() {
	p, l := b.P.Ajustes, b.lectura()
	p.Elegidas = map[string]string{
		"reply":       normalizarRespuesta(b.guardado(ClaveRespuesta)),
		"self-copy":   b.copiaParaMi(),
		"text-size":   strconv.Itoa(b.tamanoTexto()),
		"mark-read":   b.marcarLeido(),
		"swipe-right": l.SwipeRight,
		"swipe-left":  l.SwipeLeft,
	}
	p.Direcciones = map[string][]string{"important-senders": b.importantes()}
	if c := b.confianza(); c != nil {
		p.Direcciones["trusted-senders"] = c.Confiados()
	}
}

// elegirAjuste guarda el valor de una fila de `elecciones` y, si se ve ya, lo aplica.
func (b *Buzon) elegirAjuste(clave, valor string) {
	switch clave {
	case "reply":
		b.guardarAqui(ClaveRespuesta, valor)
		b.ponerRespuestaPorDefecto()
	case "self-copy":
		b.guardarAqui(ClaveCopiaParaMi, valor)
	case "text-size":
		n, _ := strconv.Atoi(valor)
		b.ponerTamanoTexto(n)
	case "mark-read":
		b.guardarAqui(ClaveMarcarLeido, valor)
	case "swipe-right", "swipe-left":
		b.ponerGesto(clave == "swipe-right", valor)
	}
	b.avisar(ui.AvisoExito, "settings.readingSaved", nil)
}

// quitarDireccion es el «Quitar» de una lista de direcciones.
func (b *Buzon) quitarDireccion(clave, direccion string) {
	if clave == "important-senders" {
		b.marcarImportante(direccion, false)
	} else if c := b.confianza(); c != nil {
		if c.DejarDeConfiar(direccion) != nil {
			b.avisar(ui.AvisoPeligro, "error.trustedSender", nil)
			return
		}
		b.olvidarConfiado(direccion)
	}
	if b.P.Ajustes != nil {
		b.ponerAjustesDelDispositivo()
		b.P.Refrescar()
	}
}

// dejarAjustes cierra la página: elegir una carpeta, una etiqueta o un buzón en el
// lateral es navegación, como cualquier otra entrada del menú. Repinta quien llama.
func (b *Buzon) dejarAjustes() { b.P.Ajustes = nil }

// leerEstadoAjustes vuelve a leer lo que la página enseña sin abrir nada. Se llama al
// abrirla y tras guardar en un editor: lo recién guardado es lo primero que se mira.
func (b *Buzon) leerEstadoAjustes() {
	if b.P.Ajustes == nil {
		return
	}
	b.P.Ajustes.Firma = strings.TrimSpace(b.firma) != ""
	if b.S == nil {
		b.P.Refrescar()
		return
	}
	b.leerEnlaces(false)
	// La respuesta automática por cuenta, en el servidor de cada una (la edición local,
	// M-10): se pregunta a cada servidor ahora, que la persona está mirando los Ajustes.
	if rs, ok := b.S.(api.MailRespuestas); ok {
		b.leerAutorespuestas(rs)
		return
	}
	pedir(b, b.S.Vacation, func(v api.MailVacation, err error) {
		p := b.P.Ajustes
		if p == nil {
			return
		}
		p.Vacaciones = nil
		if err == nil {
			tono, rotulo, detalle := EstadoVacaciones(b.P.T, b.P.Locale, v.Enabled, diaLocal(v.StartsAt), diaLocal(v.EndsAt), time.Now())
			p.Vacaciones = &EstadoAjuste{Tono: tono, Rotulo: rotulo, Detalle: detalle}
		}
		b.P.Refrescar()
	})
}

// diaLocal es el día (a las 00:00 locales) de una fecha del servidor, o cero.
func diaLocal(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	l := t.Local()
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, time.Local)
}
