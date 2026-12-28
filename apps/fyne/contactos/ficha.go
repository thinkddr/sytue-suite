// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"cmp"
	"slices"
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

// La ficha de un contacto (`ContactDetail.tsx`): cabecera de identidad y, debajo, la
// tarjeta con sus datos.
//
//	envoltorio  `mx-auto w-full max-w-3xl p-4 sm:p-6 lg:p-8`             hoja
//	cabecera    `flex flex-col gap-4 sm:flex-row sm:items-center`        hoja
//	avatar      `xl` (64)                                                hoja
//	nombre      `.sytue-h2`: `text-2xl` (24,5/31,5) en NEGRITA            hoja
//	cargo·org.  `mt-0.5 text-base text-text-muted`: «Cargo · Empresa»    hoja
//	acciones    `flex gap-2`: ★ (31,5), Enviar correo, Editar, «⋯»        hoja
//	tarjeta     `mt-6`, `Card` con `CardTitle` y el `<dl>` SIN CardBody   hoja
//	fila de dl  `grid-cols-[6.5rem_1fr] gap-4 px-4 py-3`, y desde `sm:`  hoja
//	            `[8rem_1fr]` y `px-6`; separadas por `divide-y`
const (
	// AnchoFicha es el `max-w-3xl`: 768 con el rem de 16.
	AnchoFicha = 48 * tema.Rem
	// HuecoIdentidad es el `gap-4` entre avatar, nombre y acciones.
	HuecoIdentidad = 4 * 0.25 * tema.Rem
	// MargenOrganizacion es el `mt-0.5` de la organización.
	MargenOrganizacion = 0.5 * 0.25 * tema.Rem
	// MargenTarjetaFicha es el `mt-6`.
	MargenTarjetaFicha = 6 * 0.25 * tema.Rem
	// LadoEstrellaFicha es el `h-9 w-9` del botón de destacar.
	LadoEstrellaFicha = 9 * 0.25 * tema.Rem
	// HuecoCampo es el `gap-4` entre el rótulo y el valor de una fila del `<dl>`, y
	// RellenoVCampo su `py-3`.
	HuecoCampo    = 4 * 0.25 * tema.Rem
	RellenoVCampo = 3 * 0.25 * tema.Rem
	// HuecoValores es el `gap-1` entre dos correos o dos teléfonos, HuecoTipo el
	// `gap-x-2` entre un valor y su etiqueta («Móvil») y HuecoDirecciones el `gap-2`
	// entre dos direcciones.
	HuecoValores     = 0.25 * tema.Rem
	HuecoTipo        = 2 * 0.25 * tema.Rem
	HuecoDirecciones = 2 * 0.25 * tema.Rem
	// HuecoChips es el `gap-1.5` de las etiquetas.
	HuecoChips = 1.5 * 0.25 * tema.Rem
)

// RellenoFicha es el `p-4 sm:p-6 lg:p-8`. Los cortes son de VENTANA y con rem 16
// (`ui.CorteSM`); con Ventana a 0 se asume el escritorio ancho.
func RellenoFicha(ventana float32) float32 {
	switch {
	case ventana == 0 || ventana >= ui.CorteLG:
		return 8 * 0.25 * tema.Rem
	case ventana >= ui.CorteSM:
		return 6 * 0.25 * tema.Rem
	}
	return 4 * 0.25 * tema.Rem
}

// ColumnaRotulo y RellenoHCampo son el `grid-cols-[6.5rem_1fr]` y el `px-4` de una fila
// del `<dl>`, que desde `sm:` pasan a 8rem y `px-6`.
func ColumnaRotulo(ventana float32) float32 {
	if ventana == 0 || ventana >= ui.CorteSM {
		return 8 * tema.Rem
	}
	return 6.5 * tema.Rem
}

// RellenoHCampo es el `px-4 sm:px-6` de una fila del `<dl>`.
func RellenoHCampo(ventana float32) float32 {
	if ventana == 0 || ventana >= ui.CorteSM {
		return 6 * 0.25 * tema.Rem
	}
	return 4 * 0.25 * tema.Rem
}

// HuecoCampoEn es el `gap-3 sm:gap-4` entre el rótulo y el valor de una fila del `<dl>`:
// 12 px por debajo de `sm:` (640) y 16 px desde ahí.
func HuecoCampoEn(ventana float32) float32 {
	if ventana > 0 && ventana < ui.CorteSM {
		return 3 * 0.25 * tema.Rem
	}
	return HuecoCampo
}

// ficha es la columna de la derecha: el contacto elegido, o el estado vacío.
func (p *Pantalla) ficha() fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p.alAnchoFicha = nil
	if p.Seleccionado == nil {
		// «Selecciona un contacto», con la ilustración de la web y su acción de crear.
		x := ui.NuevoVacio(p.t("detail.emptyTitle", nil), p.t("detail.emptyDescription", nil))
		x.Ilustracion = iconos.Pintar(iconos.VacioContactos, v).Objeto()
		if p.escribe() && p.Activa != nil {
			x.Accion = ui.NuevoBoton(p.t("nav.newContact", nil), p.AlCrearContacto).
				Con(ui.Primario, ui.TallaSM).ConIcono(iconos.Mas, 0)
		}
		// El bloque ilustrado puede medir más que el área útil en horizontal.
		// Conservar su alto y desplazarlo mantiene alcanzable «Nuevo contacto».
		return container.NewVScroll(x)
	}
	c := *p.Seleccionado
	piezas := []fyne.CanvasObject{p.identidad(c, v)}
	if franja := p.barraAccionesRapidas(c, v); franja != nil {
		piezas = append(piezas, ui.Espaciador(tema.Espacio(4)), franja)
	}
	piezas = append(piezas, ui.Espaciador(MargenTarjetaFicha), p.tarjetaDatos(c, v))
	if t := p.mismaOrganizacion(c); t != nil {
		piezas = append(piezas, ui.Espaciador(MargenTarjetaFicha), t)
	}
	if t := p.tarjetaInteracciones(v); t != nil {
		piezas = append(piezas, ui.Espaciador(MargenTarjetaFicha), t)
	}
	cuerpo := ui.EnColumna(0, piezas...)
	// `mx-auto w-full max-w-3xl p-*`: la ficha se centra y se acota. Con el hueco del «+»
	// al final (`sytue-reserva-flotante` en ContactDetail.tsx): en escritorio flota sobre
	// la ficha, y sin él el final de la ficha se quedaba debajo.
	ficha := container.New(&acotado{Max: AnchoFicha, Relleno: RellenoFicha(p.Ventana)}, cuerpo)
	return container.NewVScroll(ui.ConReservaFlotante(ficha))
}

// huellaAncho son las medidas que la pantalla toma del ancho de la ventana AL ARMARSE,
// por columna: la lista (`anchoLista`, el alto de su cabecera) y la ficha (sus rellenos
// por corte y, con un contacto abierto, el ancho de su tarjeta, que reparte la nota y
// las etiquetas). Si la de una columna no cambia, rehacerla daría lo mismo.
type huellaAncho struct {
	lista huellaLista
	ficha huellaFicha
}

type huellaLista struct {
	ancho  float32
	enHoja bool
}

type huellaFicha struct {
	relleno, rotulo, campo, hueco float32
	estrecha                      bool
	tarjeta                       float32
}

func (p *Pantalla) huellaAncho() huellaAncho {
	h := huellaAncho{
		lista: huellaLista{ancho: p.anchoLista(), enHoja: p.enHoja()},
		ficha: huellaFicha{
			relleno: RellenoFicha(p.Ventana), rotulo: ColumnaRotulo(p.Ventana),
			campo: RellenoHCampo(p.Ventana), hueco: HuecoCampoEn(p.Ventana),
			estrecha: p.Ventana > 0 && p.Ventana < ui.CorteSM,
		},
	}
	if p.Seleccionado != nil {
		h.ficha.tarjeta = p.anchoTarjeta()
	}
	return h
}

// anchoTarjeta es lo que mide la tarjeta de la ficha: el hueco de la columna menos su
// relleno, sin pasar del `max-w-3xl`. Hace falta ANTES de colocar porque la nota se
// reparte en líneas y un párrafo necesita saber su ancho para decir su alto.
func (p *Pantalla) anchoTarjeta() float32 {
	ventana := p.Ventana
	if ventana == 0 {
		ventana = ui.CorteXL
	}
	hueco := ui.AnchoHoja(ventana, ui.AnchoMenu(false), 0)
	if ventana >= ui.Estrecho {
		hueco -= ui.AcotarAnchoPanel(ui.AnchoPanel(ventana), hueco)
	}
	hueco -= 2 * RellenoFicha(p.Ventana)
	return max(min(hueco, AnchoFicha), 0)
}

// anchoValor es la columna `1fr` de una fila del `<dl>`.
func (p *Pantalla) anchoValor() float32 {
	return max(p.anchoTarjeta()-2*tema.Borde-2*RellenoHCampo(p.Ventana)-ColumnaRotulo(p.Ventana)-HuecoCampoEn(p.Ventana), 0)
}

// lineaCargo es `roleLine` de la web: «Cargo · Empresa» bajo el nombre, o el que haya
// de los dos. Como Apple y Google, el cargo delante: dice quién es esa persona.
func lineaCargo(cargo, org string) string {
	var partes []string
	for _, s := range []string{cargo, org} {
		if s = strings.TrimSpace(s); s != "" {
			partes = append(partes, s)
		}
	}
	return strings.Join(partes, " · ")
}

// identidad es la cabecera: avatar, nombre, «Cargo · Empresa» y las acciones.
func (p *Pantalla) identidad(c api.Contact, v tema.Variante) fyne.CanvasObject {
	av := p.avatarDeFicha(c)
	nombre := ui.Texto(c.DisplayName(), ui.EscalonTitulo(2), ui.PesoTitulo(2), tema.Color("text", v))
	linea := lineaCargo(c.Title, c.Organization)
	var org *canvas.Text
	if linea != "" {
		org = ui.Texto(linea, tema.TextoBase, ui.Normal, tema.Color("text-muted", v))
	}
	objs := []fyne.CanvasObject{av, nombre, p.accionesFicha(c)}
	if org != nil {
		objs = append(objs, org)
	}
	estrecha := p.Ventana > 0 && p.Ventana < ui.CorteSM
	l := &identidad{nombre: nombre, org: org, completo: c.DisplayName(), orgCompleta: linea, estrecha: estrecha}
	if estrecha {
		// `max-sm:line-clamp-2`: en el teléfono la cabecera va apilada y el nombre tiene
		// la fila entera, así que un nombre largo ocupa dos renglones en vez de cortarse
		// en el primero. El `canvas.Text` de un renglón deja su sitio al párrafo.
		l.partido = ui.NuevoParrafo(c.DisplayName(), ui.EscalonTitulo(2), ui.PesoTitulo(2), "text", v).
			Recortado(2).A(p.anchoTarjeta())
		l.partido.PartirPalabras = true
		objs[1] = l.partido
		p.alAnchoFicha = append(p.alAnchoFicha, func(float32) { l.partido.A(p.anchoTarjeta()).Refresh() })
	}
	return container.New(l, objs...)
}

// accionesFicha son las de la cabecera: dos frecuentes con nombre y el resto en «⋯».
// Cuatro botones de texto seguidos envolvían a dos líneas en cuanto la etiqueta
// crecía («Zusammenführen mit…»), que es por lo que la web las agrupa.
func (p *Pantalla) accionesFicha(c api.Contact) fyne.CanvasObject {
	var acciones []fyne.CanvasObject
	destacado := p.Destacados[api.CleanUID(c.UID)]
	if !p.SinConexion {
		rotulo := p.t("detail.star", nil)
		if destacado {
			rotulo = p.t("detail.unstar", nil)
		}
		acciones = append(acciones, nuevoBotonEstrella(destacado, rotulo, func() {
			if p.AlDestacar != nil {
				p.AlDestacar(c)
			}
		}))
	}
	correo := correoPrincipal(c)
	if p.escribe() {
		acciones = append(acciones, ui.NuevoBoton(p.t("common.edit", nil), func() {
			if p.AlEditar != nil {
				p.AlEditar(c)
			}
		}).Con(ui.Primario, ui.TallaSM))
	}
	mas := ui.NuevoBoton(p.t("detail.moreActions", nil), nil).Con(ui.Fantasma, ui.TallaSM)
	mas.SoloIcono, mas.Icono, mas.TamIcono = true, iconos.Puntos, 16
	mas.AlPulsar = func() {
		m := ui.NuevoMenu(p.elementosMas(c, correo)...)
		m.Rotulo = p.t("detail.moreActions", nil)
		m.Mostrar(mas)
	}
	acciones = append(acciones, ui.NuevaPista(p.t("detail.moreActions", nil), mas))
	flujo := container.New(ui.Flujo{Hueco: tema.Espacio(2)}, acciones...)
	if p.Ventana > 0 && p.Ventana < ui.CorteSM {
		flujo.Layout = ui.Flujo{Hueco: tema.Espacio(2), Ancho: p.anchoTarjeta()}
		p.alAnchoFicha = append(p.alAnchoFicha, func(float32) {
			flujo.Layout = ui.Flujo{Hueco: tema.Espacio(2), Ancho: p.anchoTarjeta()}
			flujo.Refresh()
		})
	}
	return flujo
}

// barraAccionesRapidas es la franja de 1 clic bajo la identidad (`ContactDetail.tsx`):
// Enviar correo, Llamar, Enviar un SMS y Copiar el dato principal. Envuelve en flujo acotado al ancho
// de la tarjeta para no sacar la ficha de la pantalla en el teléfono.
func (p *Pantalla) barraAccionesRapidas(c api.Contact, v tema.Variante) fyne.CanvasObject {
	correo := correoPrincipal(c)
	tel := telefonoPrincipal(c)
	if correo == "" && tel == "" {
		return nil
	}
	var botones []fyne.CanvasObject
	if correo != "" {
		botones = append(botones, ui.NuevoBoton(p.t("detail.sendEmail", nil), func() {
			if p.AlEnviarCorreo != nil {
				p.AlEnviarCorreo(correo)
			}
		}).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Correo, 16))
	}
	if tel != "" {
		llamar := ui.NuevoBoton(p.t("detail.call", nil), func() {
			if p.AlAbrirEnlace != nil {
				p.AlAbrirEnlace("tel:" + tel)
			}
		}).Con(ui.Secundario, ui.TallaSM)
		llamar.Glifo, llamar.TamIcono = Glifo(TelefonoD, 16, "text", v), 16
		botones = append(botones, llamar)
	}
	if movil := movilDe(c); movil != "" {
		botones = append(botones, ui.NuevoBoton(p.t("detail.text", nil), func() {
			if p.AlAbrirEnlace != nil {
				p.AlAbrirEnlace("sms:" + movil)
			}
		}).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Comentario, 16))
	}
	// «Copiar» a secas no dice cuál de los dos: lo dice al pasar.
	queCopia := p.t("detail.copyEmail", nil)
	if correo == "" {
		queCopia = p.t("detail.copyValue", i18n.Vars{"value": tel})
	}
	botones = append(botones, ui.NuevaPista(queCopia, ui.NuevoBoton(p.t("detail.copy", nil), func() {
		if p.AlCopiar == nil {
			return
		}
		if correo != "" {
			p.AlCopiar(correo, "detail.emailCopied")
		} else {
			p.AlCopiar(tel, "detail.phoneCopied")
		}
	}).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Copias, 16)))

	relleno := tema.Espacio(2)
	anchoFlujo := func() float32 { return max(p.anchoTarjeta()-2*relleno, 0) }
	flujo := container.New(ui.Flujo{Hueco: tema.Espacio(2), Ancho: anchoFlujo()}, botones...)
	p.alAnchoFicha = append(p.alAnchoFicha, func(float32) {
		flujo.Layout = ui.Flujo{Hueco: tema.Espacio(2), Ancho: anchoFlujo()}
		flujo.Refresh()
	})
	radio := tema.Forma("radius-card")
	sombra := ui.NuevaSombra(tema.SombraXS, radio)
	caja := ui.NuevaCaja(tema.Color("surface", v), tema.Color("border-subtle", v), radio)
	objs := append([]fyne.CanvasObject{sombra.Objeto()}, caja.Objetos()...)
	return container.New(&cajaFranja{sombra: sombra, caja: caja, relleno: relleno}, append(objs, flujo)...)
}

type cajaFranja struct {
	sombra  *ui.Sombra
	caja    *ui.Caja
	relleno float32
}

func (c *cajaFranja) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[len(objs)-1].MinSize()
	return fyne.NewSize(m.Width+2*c.relleno, m.Height+2*c.relleno)
}

func (c *cajaFranja) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if c.sombra != nil {
		c.sombra.Ajustar(fyne.Position{}, t, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	}
	c.caja.Redimensionar(t)
	h := objs[len(objs)-1]
	h.Move(fyne.NewPos(c.relleno, c.relleno))
	h.Resize(fyne.NewSize(max(t.Width-2*c.relleno, 0), max(t.Height-2*c.relleno, 0)))
}

// elementosMas es el menú «⋯»: reunión y copiar correo si hay correo; copiar la ficha y su
// enlace, duplicar y exportar; y combinar si la libreta tiene con quién.
func (p *Pantalla) elementosMas(c api.Contact, correo string) []fyne.CanvasObject {
	var e []fyne.CanvasObject
	accion := func(clave string, f func()) {
		e = append(e, ui.NuevoElementoMenu(p.t(clave, nil), iconos.Ninguno, f))
	}
	if correo != "" {
		accion("detail.meeting", func() {
			if p.AlReunion != nil {
				p.AlReunion(c, correo)
			}
		})
		accion("detail.copyEmail", func() {
			if p.AlCopiar != nil {
				p.AlCopiar(correo, "detail.emailCopied")
			}
		})
	}
	accion("detail.copyCard", func() {
		if p.AlCopiar != nil {
			p.AlCopiar(TextoDeFicha(c), "detail.cardCopied")
		}
	})
	if p.AlCopiarEnlace != nil {
		accion("detail.copyLink", func() { p.AlCopiarEnlace(c) })
	}
	if p.AlDuplicar != nil && p.escribe() {
		accion("detail.duplicate", func() { p.AlDuplicar(c) })
	}
	accion("detail.export", func() {
		if p.AlExportar != nil {
			p.AlExportar(c)
		}
	})
	if p.AlCompartir != nil {
		accion("detail.shareByEmail", func() { p.AlCompartir(c) })
	}
	if p.AlCombinar != nil && p.escribe() && p.Total > 1 {
		accion("detail.merge", func() { p.AlCombinar(c) })
	}
	return e
}

// tarjetaDatos es la `<Card>` con el `<dl>`: correo, teléfono, organización y, solo si
// los hay, apodo, dirección, sitio web, cumpleaños, aniversario, relaciones y nota; y siempre las etiquetas. Una ficha con tres
// guiones de más no informa de nada, que es por lo que la web tampoco los pinta.
func (p *Pantalla) tarjetaDatos(c api.Contact, v tema.Variante) fyne.CanvasObject {
	// parrafo es un valor que se reparte al ancho de su columna.
	parrafo := func(s string, e tema.Escalon, token string) fyne.CanvasObject { return p.partido(s, e, token, v) }
	campos := []fyne.CanvasObject{
		p.campo(p.t("field.email", nil),
			p.valoresTipados(correosTipados(c), "primary-text", "mailto:", "detail.emailCopied"), v, true),
		p.campo(p.t("field.phone", nil),
			p.valoresTipados(telefonosTipados(c), "text", "tel:", "detail.phoneCopied"), v, false),
		p.campo(p.t("field.organization", nil), p.textoPartidoORaya(c.Organization, v), v, false),
	}
	if apodo := strings.TrimSpace(c.Nickname); apodo != "" {
		campos = append(campos, p.campo(p.t("field.nickname", nil), p.textoPartidoORaya(apodo, v), v, false))
	}
	if len(c.Addresses) > 0 {
		// El primer renglón de una dirección es su etiqueta (`text-xs`), centrada con el
		// botón de copiar.
		base := (ui.SueloTactil(ui.LadoIconoSM)-tema.TextoXS.Linea)/2 + lineaBase(tema.TextoXS)
		campos = append(campos, p.campoCon(p.t("field.address", nil), p.direcciones(c.Addresses, v), v, false, base))
	}
	if webs := sitiosTipados(c); len(webs) > 0 {
		campos = append(campos, p.campo(p.t("field.website", nil),
			p.valoresTipados(webs, "primary-text", "", "detail.websiteCopied"), v, false))
	}
	if cumple := p.cumpleDeLaFicha(c); cumple != "" {
		campos = append(campos, p.campo(p.t("field.birthday", nil), ui.EnColumna(0,
			parrafo(cumple, tema.TextoBase, "text"),
			parrafo(p.textoDelProximo(c), tema.TextoXS, "text-subtle")), v, false))
	}
	if c.Anniversary != nil {
		campos = append(campos, p.campo(p.t("field.anniversary", nil),
			parrafo(i18n.FormatDateLong(p.locale(), *c.Anniversary), tema.TextoBase, "text"), v, false))
	}
	if len(c.Related) > 0 {
		campos = append(campos, p.campo(p.t("field.related", nil), p.relacionados(c.Related, v), v, false))
	}
	if strings.TrimSpace(c.Note) != "" || (p.AlNota != nil && p.escribe()) {
		base := lineaBase(tema.TextoBase)
		if strings.TrimSpace(c.Note) == "" && !p.escribiendoNota(c) {
			// Sin nota, su primer renglón es el del botón «Añadir una nota».
			base = (ui.MedidaBoton("", ui.TallaSM, 0).Height-tema.TextoSM.Linea)/2 + lineaBase(tema.TextoSM)
		}
		campos = append(campos, p.campoCon(p.t("field.note", nil), p.campoNota(c, v), v, false, base))
	}
	etiquetas := p.etiquetasDe(c)
	campos = append(campos, p.campoCon(p.t("field.labels", nil), etiquetas, v, false, baseDeEtiquetas(etiquetas, p.anchoValor())))
	t := ui.NuevaTarjeta(p.t("detail.infoTitle", nil), ui.EnColumna(0, campos...))
	t.SinRelleno = true
	return t
}

// textoDelProximo es «Cumple 36 · En 12 días» bajo el cumpleaños; sin año de nacimiento,
// solo cuánto falta. Es la misma cuenta que «Próximos cumpleaños».
func (p *Pantalla) textoDelProximo(c api.Contact) string {
	for _, cu := range ProximosCumpleanos([]api.Contact{c}, time.Now(), 366) {
		switch {
		case cu.Aniversario:
		case cu.Edad > 0:
			return p.t("birthdays.turns", i18n.Vars{"age": cu.Edad}) + " · " + p.cuando(cu.Dias)
		default:
			return p.cuando(cu.Dias)
		}
	}
	return ""
}

// mismaOrganizacion es `MismaOrganizacion`: quién más hay en la libreta de su empresa, y
// con más de los que caben, «Ver los N», que los enseña en la lista. nil: nadie.
func (p *Pantalla) mismaOrganizacion(c api.Contact) fyne.CanvasObject {
	personas := companeros(c, p.Libreta)
	if len(personas) == 0 {
		return nil
	}
	filas := make([]fyne.CanvasObject, 0, TopeCompaneros)
	for _, x := range personas[:min(len(personas), TopeCompaneros)] {
		fila := ui.NuevaFilaLista(x.DisplayName(), "")
		fila.Delantero = ui.NuevoAvatar(x.DisplayName()).Con(ui.AvatarSM)
		fila.AlPulsar = func() {
			if p.AlElegirContacto != nil {
				p.AlElegirContacto(x)
			}
		}
		filas = append(filas, fila)
	}
	dentro := []fyne.CanvasObject{conRelleno(ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(2), Arr: tema.Espacio(2), Abj: tema.Espacio(2)},
		ui.EnColumna(0, filas...))}
	if len(personas) > TopeCompaneros && p.AlVerOrganizacion != nil {
		todos := ui.NuevoBoton(p.t("detail.colleaguesAll", i18n.Vars{"count": len(personas)}), func() { p.AlVerOrganizacion(c.Organization) }).
			Con(ui.Fantasma, ui.TallaSM)
		dentro = append(dentro, conRelleno(ui.Margen{Izq: tema.Espacio(4), Der: tema.Espacio(4), Abj: tema.Espacio(3)},
			container.New(ui.Fila{}, todos)))
	}
	t := ui.NuevaTarjeta(p.t("detail.colleagues", i18n.Vars{"organization": strings.TrimSpace(c.Organization)}), ui.EnColumna(0, dentro...))
	t.SinRelleno = true
	return t
}

// valorTipado es un correo o un teléfono con su etiqueta de vCard («cell», «work»).
type valorTipado struct {
	valor, tipo string
	principal   bool
}

// principalPrimero es `primaryFirst` de la web: el principal delante, y el resto en su
// orden. Es el que abre «Enviar correo».
func principalPrimero(vs []valorTipado) []valorTipado {
	fuera := make([]valorTipado, 0, len(vs))
	for _, x := range vs {
		if x.principal {
			fuera = append(fuera, x)
		}
	}
	for _, x := range vs {
		if !x.principal {
			fuera = append(fuera, x)
		}
	}
	return fuera
}

func correosTipados(c api.Contact) []valorTipado {
	vs := make([]valorTipado, 0, len(c.Emails))
	for _, e := range c.Emails {
		if e.Email != "" {
			vs = append(vs, valorTipado{e.Email, e.Type, e.IsPrimary})
		}
	}
	return principalPrimero(vs)
}

func telefonosTipados(c api.Contact) []valorTipado {
	vs := make([]valorTipado, 0, len(c.Phones))
	for _, t := range c.Phones {
		if t.Phone != "" {
			vs = append(vs, valorTipado{t.Phone, t.Type, t.IsPrimary})
		}
	}
	return principalPrimero(vs)
}

// sitiosTipados son los sitios web, en su orden: no tienen principal.
func sitiosTipados(c api.Contact) []valorTipado {
	vs := make([]valorTipado, 0, len(c.URLs))
	for _, u := range c.URLs {
		if u.URL != "" {
			vs = append(vs, valorTipado{valor: u.URL, tipo: cmp.Or(u.Type, "other")})
		}
	}
	return vs
}

// correoPrincipal es el que abre «Enviar correo»: el marcado como principal, o el
// primero.
func correoPrincipal(c api.Contact) string {
	if vs := correosTipados(c); len(vs) > 0 {
		return vs[0].valor
	}
	return ""
}

// telefonoPrincipal es el que marca «Llamar» en la franja rápida: el principal o el primero.
func telefonoPrincipal(c api.Contact) string {
	if vs := telefonosTipados(c); len(vs) > 0 {
		return vs[0].valor
	}
	return ""
}

// claveDeTipo es `TYPE_KEY` de la web: la etiqueta de vCard a su clave de catálogo.
var claveDeTipo = map[string]string{
	"home": "type.home", "work": "type.work", "cell": "type.mobile", "mobile": "type.mobile",
	"fax": "type.fax", "other": "type.other",
}

// rotuloDeTipo es `typeLabel`: un TYPE que no está en el conjunto del editor —otros
// clientes CardDAV escriben «iPhone», «school»— se enseña TAL CUAL, porque inventarle
// una traducción sería mentir sobre el dato. En una dirección, «otra» concuerda con
// «dirección».
func (p *Pantalla) rotuloDeTipo(tipo string, direccion bool) string {
	clave, ok := claveDeTipo[strings.ToLower(tipo)]
	if !ok {
		return tipo
	}
	if direccion && clave == "type.other" {
		clave = "type.otherAddress"
	}
	return p.t(clave, nil)
}

// valoresTipados es la columna de correos o de teléfonos: cada uno como enlace
// (`mailto:`/`tel:`, que abre el sistema, como el navegador) con su etiqueta y su botón
// de copiar al lado. Sin valores, la raya.
//
// El valor que no cabe en la columna se PARTE en líneas dentro de ella (`enlacePartido`)
// y el botón de copiar se queda arriba, a la derecha: antes cada fila pedía el ancho
// entero de su valor y un correo largo sacaba la tarjeta de la ventana.
func (p *Pantalla) valoresTipados(vs []valorTipado, token, esquema, copiado string) fyne.CanvasObject {
	if len(vs) == 0 {
		return textoORaya("")
	}
	ancho := p.anchoValor()
	filas := make([]fyne.CanvasObject, 0, len(vs))
	tipadas := make([]*fyne.Container, 0, len(vs))
	for _, x := range vs {
		destino := esquema + x.valor
		abrir := func() {
			if p.AlAbrirEnlace != nil {
				p.AlAbrirEnlace(destino)
			}
		}
		etiqueta := ui.NuevoRotulo(p.rotuloDeTipo(x.tipo, false), tema.TextoXS, ui.Normal, "text-subtle")
		copiar := p.botonCopiar(x.valor, x.valor, copiado)
		var enl fyne.CanvasObject = ui.NuevoEnlace(x.valor, tema.TextoBase, ui.Normal, token, abrir)
		// Solo el que no cabe en un renglón es `enlacePartido`; el teléfono, nunca
		// (`whitespace-nowrap`: un número partido no se marca).
		if cabe := ancho - HuecoTipo - min(copiar.MinSize().Width, ui.LadoIconoSM); esquema != "tel:" && enl.MinSize().Width > cabe {
			enl = nuevoEnlacePartido(x.valor, token, abrir)
		}
		fila := container.New(&filaTipada{Ancho: ancho}, enl, etiqueta, copiar)
		filas, tipadas = append(filas, fila), append(tipadas, fila)
	}
	p.alAnchoFicha = append(p.alAnchoFicha, func(ancho float32) {
		for _, f := range tipadas {
			f.Layout = &filaTipada{Ancho: ancho}
			f.Refresh()
		}
	})
	return ui.EnColumna(huecoValores(), filas...)
}

// huecoValores es el `gap-1` entre dos valores. Con el dedo es lo que separa sus dianas
// de 44: juntas se pisaban, y tocar el primer correo por abajo abría o copiaba el segundo.
func huecoValores() float32 {
	return max(HuecoValores, ui.SueloTactil(tema.TextoBase.Linea)-tema.TextoBase.Linea)
}

// claveDeRelacion es la clave de catálogo de cada tipo de relación que ofrece el editor.
var claveDeRelacion = map[string]string{
	"spouse": "relation.spouse", "child": "relation.child", "parent": "relation.parent",
	"sibling": "relation.sibling", "friend": "relation.friend", "co-worker": "relation.coworker",
	"emergency": "relation.emergency",
}

// rotuloDeRelacion es como rotuloDeTipo: un tipo que el editor no ofrece («muse»,
// «colleague») se enseña tal cual; sin tipo, sin rótulo.
func (p *Pantalla) rotuloDeRelacion(tipo string) string {
	if clave, ok := claveDeRelacion[strings.ToLower(tipo)]; ok {
		return p.t(clave, nil)
	}
	return tipo
}

// relacionados son las personas relacionadas: el nombre y, a su lado, qué es del
// contacto («Cónyuge»), en la misma línea base que los correos. Si tiene ficha en la
// libreta, su nombre la abre.
func (p *Pantalla) relacionados(rs []api.ContactRelated, v tema.Variante) fyne.CanvasObject {
	ancho := p.anchoValor()
	filas := make([]fyne.CanvasObject, 0, len(rs))
	tipadas := make([]*fyne.Container, 0, len(rs))
	for _, r := range rs {
		cabe := ui.Medir(r.Name, tema.TextoBase, ui.Normal).Width <= ancho
		var nombre fyne.CanvasObject
		x := contactoPorNombre(r.Name, p.Libreta)
		abrir := func() { p.AlElegirContacto(*x) }
		switch enlaza := x != nil && p.AlElegirContacto != nil; {
		case enlaza && cabe:
			nombre = ui.NuevoEnlace(r.Name, tema.TextoBase, ui.Normal, "primary-text", abrir)
		case enlaza:
			nombre = nuevoEnlacePartido(r.Name, "primary-text", abrir)
		case cabe:
			nombre = ui.NuevoRotulo(r.Name, tema.TextoBase, ui.Normal, "text")
		default:
			nombre = p.partido(r.Name, tema.TextoBase, "text", v)
		}
		fila := container.New(&filaTipada{Ancho: ancho},
			nombre, ui.NuevoRotulo(p.rotuloDeRelacion(r.Type), tema.TextoXS, ui.Normal, "text-subtle"))
		filas, tipadas = append(filas, fila), append(tipadas, fila)
	}
	p.alAnchoFicha = append(p.alAnchoFicha, func(ancho float32) {
		for _, f := range tipadas {
			f.Layout = &filaTipada{Ancho: ancho}
			f.Refresh()
		}
	})
	return ui.EnColumna(huecoValores(), filas...)
}

// direcciones son las postales, cada una con su etiqueta encima y en líneas al estilo
// postal: calle / CP y ciudad / región / país (`addressLines` de la web).
func (p *Pantalla) direcciones(ds []api.ContactAddress, v tema.Variante) fyne.CanvasObject {
	bloques := make([]fyne.CanvasObject, 0, len(ds))
	for _, d := range ds {
		postales := lineasPostales(d)
		lineas := make([]fyne.CanvasObject, 0, len(postales)+1)
		var primera string
		if len(postales) > 0 {
			primera = postales[0]
		}
		lineas = append(lineas, container.New(filaCentrada{Hueco: HuecoTipo},
			ui.NuevoRotulo(p.rotuloDeTipo(d.Type, true), tema.TextoXS, ui.Normal, "text-subtle"),
			p.botonCopiar(primera, strings.Join(postales, "\n"), "detail.addressCopied")))
		for _, l := range postales {
			// `block` en la web: una calle larga se parte en su columna.
			lineas = append(lineas, p.partido(l, tema.TextoBase, "text", v))
		}
		bloques = append(bloques, ui.EnColumna(0, lineas...))
	}
	return ui.EnColumna(HuecoDirecciones, bloques...)
}

// botonCopiar es `CopyValue`: el glifo de copiar, `sm` y apagado (`text-muted`),
// siempre visible —uno que solo sale al pasar el puntero no existe para el teclado ni
// para el dedo—. `rotulo` va en el nombre accesible, porque una ficha tiene varios
// iguales; `valor` es lo que copia (la dirección, entera y en líneas).
func (p *Pantalla) botonCopiar(rotulo, valor, copiado string) fyne.CanvasObject {
	nombre := p.t("detail.copyValue", i18n.Vars{"value": rotulo})
	b := ui.NuevoBotonIcono(iconos.Copias, nombre, func() {
		if p.AlCopiar != nil {
			p.AlCopiar(valor, copiado)
		}
	})
	b.Lado, b.TamIcono = ui.LadoIconoSM, 14
	b.Trazo, b.TrazoEncima = "text-muted", "text"
	return ui.NuevaPista(nombre, b)
}

// lineasPostales es `addressLines`: calle, «CP ciudad», región y país, sin las vacías.
func lineasPostales(d api.ContactAddress) []string {
	var fuera []string
	for _, l := range []string{
		d.Street,
		strings.TrimSpace(strings.Join(noVacias(d.PostalCode, d.Locality), " ")),
		d.Region, d.Country,
	} {
		if l = strings.TrimSpace(l); l != "" {
			fuera = append(fuera, l)
		}
	}
	return fuera
}

func noVacias(s ...string) []string {
	var fuera []string
	for _, x := range s {
		if x != "" {
			fuera = append(fuera, x)
		}
	}
	return fuera
}

// nota es la nota con sus saltos de línea (`whitespace-pre-line`): cada línea es un
// párrafo que se reparte al ancho de la columna, y una línea en blanco sigue ocupando
// su renglón.
func (p *Pantalla) nota(n string, v tema.Variante) fyne.CanvasObject {
	ancho := p.anchoValor()
	var lineas []fyne.CanvasObject
	var parrafos []*ui.Parrafo
	for l := range strings.SplitSeq(strings.TrimSpace(n), "\n") {
		if strings.TrimSpace(l) == "" {
			lineas = append(lineas, ui.Espaciador(tema.TextoBase.Linea))
			continue
		}
		par := ui.NuevoParrafo(l, tema.TextoBase, ui.Normal, "text", v).A(ancho)
		parrafos = append(parrafos, par)
		lineas = append(lineas, par)
	}
	p.alAnchoFicha = append(p.alAnchoFicha, func(ancho float32) {
		for _, par := range parrafos {
			par.A(ancho).Refresh()
		}
	})
	return ui.EnColumna(0, lineas...)
}

// etiquetasDe es `GroupChips`: las etiquetas del contacto como píldoras y el «Añadir»
// con las que le faltan. Sin red no hay ni aspas ni «Añadir».
func (p *Pantalla) etiquetasDe(c api.Contact) fyne.CanvasObject {
	var miembro, libres []api.ContactGroup
	for _, g := range p.Etiquetas {
		if slices.Contains(g.Members, c.UID) {
			miembro = append(miembro, g)
		} else {
			libres = append(libres, g)
		}
	}
	escribe := p.AlEtiquetar != nil && p.escribe()
	ocupada := p.EtiquetaOcupada != ""
	var hijos []fyne.CanvasObject
	if len(miembro) == 0 {
		hijos = append(hijos, ui.NuevoRotulo(p.t("detail.noLabels", nil), tema.TextoBase, ui.Normal, "text-subtle"))
	}
	for _, g := range miembro {
		chip := ui.NuevaEtiqueta(g.Name)
		if escribe {
			grupo := g
			chip.ConAspa(p.t("detail.removeLabel", i18n.Vars{"label": g.Name}), func() { p.AlEtiquetar(grupo, c) })
			// `removeDisabled={busyId !== null}`: mientras se guarda, ninguna aspa quita nada.
			if ocupada {
				chip.Aspa().Disable()
			}
		}
		hijos = append(hijos, chip)
	}
	if escribe {
		anadir := ui.NuevoBoton(p.t("common.add", nil), nil).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Mas, 14)
		anadir.AlPulsar = func() {
			m := ui.NuevoMenu(p.menuAnadirEtiqueta(c, libres)...)
			m.Rotulo, m.AlInicio = p.t("detail.addLabel", nil), true
			m.Mostrar(anadir)
		}
		if ocupada {
			anadir.Disable()
		}
		hijos = append(hijos, anadir)
	}
	// `flex flex-wrap items-center`: con muchas etiquetas las píldoras bajan de fila en
	// vez de salirse de la columna. Con el ancho de la columna `1fr` el mínimo es el del
	// flujo YA partido, que es lo que hace crecer el alto de la fila del `<dl>`.
	flujo := container.New(ui.Flujo{Hueco: HuecoChips, Ancho: p.anchoValor()}, hijos...)
	p.alAnchoFicha = append(p.alAnchoFicha, func(ancho float32) {
		flujo.Layout = ui.Flujo{Hueco: HuecoChips, Ancho: ancho}
		flujo.Refresh()
	})
	return flujo
}

// baseDeEtiquetas es la línea base del primer renglón de las etiquetas: la de su primer
// hijo —«Sin etiquetas» (`text-base`) o una píldora (`text-sm` con su `py-0.5` y su
// borde)—, que va centrado en un renglón tan alto como lo más alto que lleve (el botón
// «Añadir»: 28 con ratón, 44 con el dedo).
func baseDeEtiquetas(o fyne.CanvasObject, ancho float32) float32 {
	caja, es := o.(*fyne.Container)
	flujo, esFlujo := ui.Flujo{}, false
	if es {
		flujo, esFlujo = caja.Layout.(ui.Flujo)
	}
	if !esFlujo || len(caja.Objects) == 0 {
		return lineaBase(tema.TextoBase)
	}
	cajas, tams, _ := flujo.Colocar(caja.Objects, ancho)
	var renglon float32
	for i := range caja.Objects {
		if cajas[i].Y == 0 {
			renglon = max(renglon, tams[i].Height)
		}
	}
	base := lineaBase(tema.TextoBase)
	if _, pildora := caja.Objects[0].(*ui.Etiqueta); pildora {
		// El rótulo de la píldora va centrado en ella, mida lo que mida su aspa.
		base = (tams[0].Height-tema.TextoSM.Linea)/2 + lineaBase(tema.TextoSM)
	}
	return (renglon-tams[0].Height)/2 + base
}

// ajustarAnchoFicha pone el ancho nuevo de la tarjeta en la ficha montada: la nota y las
// etiquetas, que son lo único que lo toma al armarse (`alAnchoFicha`). Arrastrar el
// borde de una ventana estrecha con un contacto abierto rehacía la ficha a cada píxel:
// por debajo de ~1350 px la tarjeta ya no llega a su `max-w-3xl` y cada píxel la cambia.
// Devuelve false si no hay ficha montada que ajustar.
func (p *Pantalla) ajustarAnchoFicha() bool {
	a := p.armazon
	if a == nil || a.Contenido == nil || p.Seleccionado == nil {
		return false
	}
	ancho := p.anchoValor()
	for _, f := range p.alAnchoFicha {
		f(ancho)
	}
	a.Contenido.Refresh()
	return true
}

// menuAnadirEtiqueta son las etiquetas que el contacto aún no tiene, o el aviso de que
// no queda ninguna (o de que la libreta no tiene), y «Crear etiqueta…» al final.
func (p *Pantalla) menuAnadirEtiqueta(c api.Contact, libres []api.ContactGroup) []fyne.CanvasObject {
	e := p.etiquetasLibres(c, libres)
	if p.AlCrearEtiquetaPara != nil {
		e = append(e, ui.NuevoElementoMenu(p.t("label.createAndAdd", nil), iconos.Ninguno,
			func() { p.AlCrearEtiquetaPara([]api.Contact{c}) }))
	}
	return e
}

func (p *Pantalla) etiquetasLibres(c api.Contact, libres []api.ContactGroup) []fyne.CanvasObject {
	if len(libres) == 0 {
		clave := "detail.allLabelsAssigned"
		if len(p.Etiquetas) == 0 {
			clave = "detail.noLabelsAvailable"
		}
		margen := ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(3), Arr: tema.Espacio(2), Abj: tema.Espacio(2)}
		return []fyne.CanvasObject{conRelleno(margen, ui.NuevoRotulo(p.t(clave, nil), tema.TextoSM, ui.Normal, "text-muted"))}
	}
	e := make([]fyne.CanvasObject, 0, len(libres))
	for _, g := range libres {
		grupo := g
		e = append(e, ui.NuevoElementoMenu(g.Name, iconos.Ninguno, func() { p.AlEtiquetar(grupo, c) }))
	}
	return e
}

// textoORaya es el valor en `text`, o la raya en `text-subtle` si no hay.
func textoORaya(s string) fyne.CanvasObject {
	if s == "" {
		return ui.NuevoRotulo("—", tema.TextoBase, ui.Normal, "text-subtle")
	}
	return ui.NuevoRotulo(s, tema.TextoBase, ui.Normal, "text")
}

// textoPartidoORaya es textoORaya para lo que escribe la persona (la empresa, el apodo):
// se reparte al ancho de la columna y parte la palabra que no cabe (`break-words`), en
// vez de seguir en un renglón hasta salirse de la tarjeta.
func (p *Pantalla) textoPartidoORaya(s string, v tema.Variante) fyne.CanvasObject {
	if s == "" {
		return textoORaya("")
	}
	return p.partido(s, tema.TextoBase, "text", v)
}

// partido es un texto que se reparte al ancho de la columna del valor y lo sigue al
// cambiar la ventana.
func (p *Pantalla) partido(s string, e tema.Escalon, token string, v tema.Variante) fyne.CanvasObject {
	par := ui.NuevoParrafo(s, e, ui.Normal, token, v).A(p.anchoValor())
	par.PartirPalabras = true
	p.alAnchoFicha = append(p.alAnchoFicha, func(ancho float32) { par.A(ancho).Refresh() })
	return par
}

// campo es una fila del `<dl>`: el rótulo en su columna fija y el valor en el resto,
// con el filete de `divide-y` encima de todas menos de la primera. El valor empieza por
// un renglón de `text-base`; el que no (la dirección, las etiquetas) usa campoCon.
func (p *Pantalla) campo(rotulo string, valor fyne.CanvasObject, v tema.Variante, primero bool) fyne.CanvasObject {
	return p.campoCon(rotulo, valor, v, primero, lineaBase(tema.TextoBase))
}

// campoCon es campo diciendo dónde cae la línea base del PRIMER renglón del valor,
// medida desde su borde de arriba: el rótulo baja hasta compartirla (`items-baseline`).
func (p *Pantalla) campoCon(rotulo string, valor fyne.CanvasObject, v tema.Variante, primero bool, base float32) fyne.CanvasObject {
	fila := container.New(&filaCampo{
		rotulo: ColumnaRotulo(p.Ventana), relleno: RellenoHCampo(p.Ventana),
		hueco: HuecoCampoEn(p.Ventana), bajada: base - lineaBase(tema.TextoSM),
	}, ui.NuevoRotulo(rotulo, tema.TextoSM, ui.Medio, "text-muted"), valor)
	if primero {
		return fila
	}
	return container.New(&filetArriba{}, fila, canvas.NewRectangle(tema.Color("border", v)))
}

// filaCampo es el `grid grid-cols-[6.5rem_1fr] sm:grid-cols-[8rem_1fr] items-baseline gap-3 sm:gap-4 px-4 sm:px-6 py-3`:
// el rótulo (`text-sm`) comparte línea base con el primer renglón de su valor.
//
// Era `items-start`: el rótulo iba pegado arriba, y en «Etiquetas» —cuyo renglón mide lo
// que el botón «Añadir», 28 con ratón y 44 con el dedo— quedaba descolgado de lo que
// rotula.
type filaCampo struct {
	rotulo, relleno, hueco float32
	// bajada es cuánto baja el rótulo para compartir la línea base del valor.
	bajada float32
}

var _ fyne.Layout = (*filaCampo)(nil)

func (f *filaCampo) gap() float32 {
	if f.hueco > 0 {
		return f.hueco
	}
	return HuecoCampo
}

func (f *filaCampo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) < 2 {
		return fyne.Size{}
	}
	dt, dd := objs[0].MinSize(), objs[1].MinSize()
	// La columna del valor es `1fr` con `min-w-0`: no pide ancho. Sumando el del valor,
	// uno largo (un correo, una empresa) ensanchaba la fila, y con ella la tarjeta y la
	// cabecera, hasta sacarlas de la ventana; ahora cada valor se parte en su columna.
	return fyne.NewSize(2*f.relleno+f.rotulo+f.gap(), 2*RellenoVCampo+max(f.bajada+dt.Height, dd.Height))
}

func (f *filaCampo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) < 2 {
		return
	}
	objs[0].Move(fyne.NewPos(f.relleno, RellenoVCampo+f.bajada))
	objs[0].Resize(fyne.NewSize(f.rotulo, objs[0].MinSize().Height))
	x := f.relleno + f.rotulo + f.gap()
	objs[1].Move(fyne.NewPos(x, RellenoVCampo))
	objs[1].Resize(fyne.NewSize(max(t.Width-x-f.relleno, 0), objs[1].MinSize().Height))
}

// filaTipada es `TypedRow`: el valor y su etiqueta en la MISMA línea base
// (`flex flex-wrap items-baseline gap-x-2`) y, a su lado, el botón de copiar
// (`flex items-start gap-x-2`, con `-my-px` para que sus 24 no engorden el renglón de
// 22). La línea base cae en `L/2 + 0,35 × tamaño` de cada caja de línea —la cuenta es la
// de Figtree (ascendente 0,95 em, caja de 1,2); en IBM Plex Sans el factor es 0,375 y entre
// estos dos cuerpos la diferencia no llega a una décima de píxel—; la etiqueta, más
// pequeña, baja lo que difieren.
//
// Si el valor y la etiqueta no caben en un renglón, la etiqueta baja al siguiente y el
// botón se queda en el primero, pegado al borde de la columna: es lo que hace el
// `flex-wrap` de la web.
type filaTipada struct {
	// Ancho es el de la columna `1fr`. Con 0 no se parte nada.
	Ancho float32
}

var _ fyne.Layout = (*filaTipada)(nil)

// DesfaseTipo es cuánto baja la etiqueta (`text-xs`) para compartir línea base con el
// valor (`text-base`): 3,24 px.
var DesfaseTipo = lineaBase(tema.TextoBase) - lineaBase(tema.TextoXS)

func lineaBase(e tema.Escalon) float32 { return e.Linea/2 + 0.35*e.Tam }

// repartoTipado es dónde cae cada pieza de una fila tipada.
type repartoTipado struct {
	valor, etiqueta, copiar fyne.Size
	posEtiqueta, posCopiar  fyne.Position
	medida                  fyne.Size
}

// reparto es la única cuenta de la fila: la usan el mínimo y la colocación.
func (f *filaTipada) reparto(objs []fyne.CanvasObject) repartoTipado {
	var r repartoTipado
	r.etiqueta = objs[1].MinSize()
	grupo := f.Ancho // lo que les queda al valor y a su etiqueta
	// huella es lo que el botón de copiar ocupa EN LA FILA: sus 24, también con el dedo.
	// La diana de 44 crece hacia fuera (`pointer-coarse:-mx-[10px] -my-[11px]`) sin
	// quitarle sitio al valor, que en el teléfono va justo.
	var huella float32
	if len(objs) > 2 {
		r.copiar = objs[2].MinSize()
		huella = min(r.copiar.Width, ui.LadoIconoSM)
		grupo -= HuecoTipo + huella
	}
	partido, _ := objs[0].(*enlacePartido)
	switch {
	case f.Ancho <= 0:
		r.valor = objs[0].MinSize()
	case partido != nil:
		r.valor = medidaEnlacePartido(partido, max(grupo, 0))
	default:
		r.valor = objs[0].MinSize()
		r.valor.Width = min(r.valor.Width, max(grupo, 0))
	}
	enLinea := f.Ancho <= 0 || (r.valor.Height <= tema.TextoBase.Linea && r.valor.Width+HuecoTipo+r.etiqueta.Width <= grupo)
	ancho := grupo
	switch {
	case r.etiqueta.Width == 0:
		// Sin etiqueta (un TYPE vacío) no hay renglón que bajar: la fila es su valor. El
		// `<span>` vacío de la web sigue contando su `gap-x-2` en el renglón.
		r.medida = r.valor
		if enLinea {
			ancho = r.valor.Width + HuecoTipo
		}
	case enLinea:
		r.posEtiqueta = fyne.NewPos(r.valor.Width+HuecoTipo, DesfaseTipo)
		ancho = r.valor.Width + HuecoTipo + r.etiqueta.Width
		r.medida = fyne.NewSize(ancho, max(r.valor.Height, DesfaseTipo+r.etiqueta.Height))
	default:
		r.posEtiqueta = fyne.NewPos(0, r.valor.Height)
		r.medida = fyne.NewSize(ancho, r.valor.Height+r.etiqueta.Height)
	}
	if len(objs) > 2 {
		// `-my-px`: centrado en el PRIMER renglón del valor, del que sobresale un píxel.
		r.posCopiar = fyne.NewPos(ancho+HuecoTipo-(r.copiar.Width-huella)/2, (tema.TextoBase.Linea-r.copiar.Height)/2)
		r.medida.Width = ancho + HuecoTipo + huella
	}
	return r
}

func (f *filaTipada) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) < 2 {
		return fyne.Size{}
	}
	return f.reparto(objs).medida
}

func (f *filaTipada) Layout(objs []fyne.CanvasObject, _ fyne.Size) {
	if len(objs) < 2 {
		return
	}
	r := f.reparto(objs)
	if e, es := objs[0].(*enlacePartido); es && e.Ancho != r.valor.Width {
		e.Ancho = r.valor.Width
		e.Refresh()
	}
	alto := r.valor.Height
	if _, es := objs[0].(*ui.Enlace); es {
		// Con el dedo, la diana del enlace crece arriba y abajo hasta los 44 sin mover el
		// texto (`pointer-coarse:after:-inset-y-[11px]`), como la del botón de copiar.
		alto = ui.SueloTactil(alto)
	}
	objs[0].Move(fyne.NewPos(0, (r.valor.Height-alto)/2))
	objs[0].Resize(fyne.NewSize(r.valor.Width, alto))
	objs[1].Move(r.posEtiqueta)
	objs[1].Resize(r.etiqueta)
	if len(objs) > 2 {
		objs[2].Move(r.posCopiar)
		objs[2].Resize(r.copiar)
	}
}

// filaCentrada pone los hijos a su tamaño, en fila y centrados en vertical: el
// `flex items-center gap-*` de la web.
type filaCentrada struct{ Hueco float32 }

var _ fyne.Layout = filaCentrada{}

func (f filaCentrada) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var ancho, alto float32
	for i, o := range objs {
		m := o.MinSize()
		if i > 0 {
			ancho += f.Hueco
		}
		ancho += m.Width
		alto = max(alto, m.Height)
	}
	return fyne.NewSize(ancho, alto)
}

func (f filaCentrada) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	var x float32
	for _, o := range objs {
		m := o.MinSize()
		o.Move(fyne.NewPos(x, (t.Height-m.Height)/2))
		o.Resize(m)
		x += m.Width + f.Hueco
	}
}

// filetArriba pone el segundo hijo como filete de un píxel ARRIBA: el `divide-y`.
type filetArriba struct{}

var _ fyne.Layout = filetArriba{}

func (filetArriba) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 {
		return fyne.Size{}
	}
	m := objs[0].MinSize()
	return fyne.NewSize(m.Width, m.Height+tema.Borde)
}

func (filetArriba) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) == 0 {
		return
	}
	if len(objs) > 1 {
		objs[1].Move(fyne.NewPos(0, 0))
		objs[1].Resize(fyne.NewSize(t.Width, tema.Borde))
	}
	objs[0].Move(fyne.NewPos(0, tema.Borde))
	objs[0].Resize(fyne.NewSize(t.Width, max(t.Height-tema.Borde, 0)))
}

// identidad es el `flex flex-col gap-4 sm:flex-row sm:items-center` de la cabecera de
// la ficha: avatar, bloque de texto que se lleva lo que sobra (y TRUNCA), y acciones
// que no encogen. Por debajo de `sm:` se apilan.
//
// Objetos: avatar, nombre, acciones y, si la hay, la línea «Cargo · Empresa».
type identidad struct {
	nombre, org           *canvas.Text
	completo, orgCompleta string // lo que se trunca: el `Text` ya puede llevar la elipsis
	estrecha              bool
	// partido es el nombre en el teléfono: hasta dos renglones (`line-clamp-2`).
	partido *ui.Parrafo
}

var _ fyne.Layout = (*identidad)(nil)

func (l *identidad) altoTextos() float32 {
	alto := ui.EscalonTitulo(2).Linea
	if l.partido != nil {
		alto = ui.AltoParrafo(l.partido, l.partido.Ancho)
	}
	if l.org != nil {
		alto += MargenOrganizacion + tema.TextoBase.Linea
	}
	return alto
}

func (l *identidad) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) < 3 {
		return fyne.Size{}
	}
	av, ac := objs[0].MinSize(), objs[2].MinSize()
	if l.estrecha {
		return fyne.NewSize(max(av.Width, ac.Width), av.Height+l.altoTextos()+ac.Height+2*HuecoIdentidad)
	}
	return fyne.NewSize(av.Width+ac.Width+2*HuecoIdentidad, max(av.Height, ac.Height, l.altoTextos()))
}

func (l *identidad) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) < 3 {
		return
	}
	av, acciones := objs[0], objs[2]
	mAv, mAc := av.MinSize(), acciones.MinSize()
	colocarTextos := func(x, y, cabe float32) {
		altoNombre := ui.EscalonTitulo(2).Linea
		if l.partido != nil {
			altoNombre = ui.AltoParrafo(l.partido, l.partido.Ancho)
			l.partido.Move(fyne.NewPos(x, y))
			l.partido.Resize(fyne.NewSize(cabe, altoNombre))
		} else {
			ui.Truncar(l.nombre, l.completo, ui.EscalonTitulo(2), ui.PesoTitulo(2), cabe)
			ui.ColocarTexto(l.nombre, ui.EscalonTitulo(2), x, y)
		}
		if l.org != nil {
			ui.Truncar(l.org, l.orgCompleta, tema.TextoBase, ui.Normal, cabe)
			ui.ColocarTexto(l.org, tema.TextoBase, x, y+altoNombre+MargenOrganizacion)
		}
	}
	if l.estrecha {
		av.Move(fyne.NewPos(0, 0))
		av.Resize(mAv)
		y := mAv.Height + HuecoIdentidad
		colocarTextos(0, y, t.Width)
		acciones.Move(fyne.NewPos(0, y+l.altoTextos()+HuecoIdentidad))
		altoAc := mAc.Height
		if c, ok := acciones.(*fyne.Container); ok {
			altoAc = ui.AltoFlujo(c, t.Width)
		}
		acciones.Resize(fyne.NewSize(t.Width, altoAc))
		return
	}
	alto := max(mAv.Height, mAc.Height, l.altoTextos())
	av.Move(fyne.NewPos(0, (alto-mAv.Height)/2))
	av.Resize(mAv)
	acciones.Move(fyne.NewPos(t.Width-mAc.Width, (alto-mAc.Height)/2))
	acciones.Resize(mAc)
	x := mAv.Width + HuecoIdentidad
	colocarTextos(x, (alto-l.altoTextos())/2, max(t.Width-mAc.Width-HuecoIdentidad-x, 0))
}

// acotado es el `mx-auto w-full max-w-3xl p-*`: el contenido se centra y no pasa del
// ancho máximo.
type acotado struct {
	Max     float32
	Relleno float32
}

var _ fyne.Layout = (*acotado)(nil)

func (a *acotado) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var ancho, alto float32
	for _, o := range objs {
		m := o.MinSize()
		ancho, alto = max(ancho, m.Width), alto+m.Height
	}
	return fyne.NewSize(ancho+2*a.Relleno, alto+2*a.Relleno)
}

func (a *acotado) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	util := min(max(t.Width-2*a.Relleno, 0), a.Max)
	x := (t.Width - util) / 2
	y := a.Relleno
	for _, o := range objs {
		h := o.MinSize().Height
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(util, h))
		y += h
	}
}

// avatarDeFicha es `ContactPhoto`: con red, el AvatarPicker (colores predefinidos,
// subir una foto, quitarla); sin ella, el avatar a secas.
func (p *Pantalla) avatarDeFicha(c api.Contact) fyne.CanvasObject {
	av := ui.NuevoAvatar(c.DisplayName()).Con(ui.AvatarXL)
	av.Foto = p.Foto
	if !p.escribe() {
		return av
	}
	s := ui.NuevoSelectorAvatar(av)
	p.rotularSelector(s)
	s.TieneFoto = p.Foto != nil
	s.AlElegirColor = func(token string) {
		if p.AlFotoColor != nil {
			p.AlFotoColor(c, token)
		}
	}
	if p.AlSubirFoto != nil && p.PuedeImportar {
		s.AlSubir = func() { p.AlSubirFoto(c) }
	}
	s.AlQuitar = func() {
		if p.AlQuitarFoto != nil {
			p.AlQuitarFoto(c)
		}
	}
	return s
}

// rotularSelector pone los rótulos de `labels` de AvatarPicker.
func (p *Pantalla) rotularSelector(s *ui.SelectorAvatar) {
	s.RotuloCambiar, s.RotuloAnadir = p.t("photo.change", nil), p.t("photo.add", nil)
	s.RotuloColores, s.RotuloSubir, s.RotuloQuitar = p.t("photo.presets", nil), p.t("photo.upload", nil), p.t("photo.remove", nil)
}
