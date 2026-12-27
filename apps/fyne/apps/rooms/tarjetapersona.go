// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"log/slog"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// En la web: apps/frontend/apps/rooms/src/components/PersonCard.tsx
//
// La tarjeta que se abre al pulsar el avatar o el nombre de quien escribe: su estado, su
// correo del directorio de la organización y su hora local, con «Mensaje» y «Llamar» a mano.
//
// La hora sale de la zona que su dispositivo manda en cada latido de presencia
// ([api.Presencia.Zona]), no de una ficha: es la de donde está ahora. Y a alguien de fuera de
// la organización no se le pone correo, porque el directorio no lo conoce; no es un fallo.

// CadaHoraPersona es el `setInterval(…, 60_000)`: la hora se mueve con la tarjeta abierta.
const CadaHoraPersona = time.Minute

// HoraLocalDe es `horaLocal`: «14:05» en esa zona y en el formato del idioma, o "" si no se
// sabe la zona o no vale.
func HoraLocalDe(l i18n.Locale, zona string, ahora time.Time) string {
	if zona == "" || zona == "Local" {
		return ""
	}
	z, err := time.LoadLocation(zona)
	if err != nil {
		return ""
	}
	return i18n.FormatTimeDigits(l, ahora.In(z))
}

// TarjetaPersona es lo de dentro del panel y su estado.
type TarjetaPersona struct {
	T       *i18n.Translator
	Locale  i18n.Locale
	Persona Autor
	// Propia es la de quien mira: sin «Mensaje» ni «Llamar».
	Propia bool
	// ConEstado es que hay quien reparta presencia; sin eso no se dice «Sin conexión», que
	// sería mentira. Presencia es lo último que se sabe.
	ConEstado bool
	Presencia api.Presencia
	// Correo y Puesto son los del directorio, cuando llega.
	Correo, Puesto string
	Ahora          time.Time

	AlCorreo func(string)
	// AlMensaje y AlLlamar son los dos botones; nil, el suyo no está.
	AlMensaje, AlLlamar func()

	cuerpo *fyne.Container
}

// cajaPersona es la columna de `w-64`.
type cajaPersona struct{ ui.Columna }

func (c cajaPersona) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(tema.Espacio(64), c.AltoCon(objs, tema.Espacio(64)))
}

// Cuerpo es el contenido del panel, ya pintado.
func (p *TarjetaPersona) Cuerpo() fyne.CanvasObject {
	if p.cuerpo == nil {
		p.cuerpo = container.New(cajaPersona{ui.Columna{Hueco: tema.Espacio(3)}})
	}
	p.pintar()
	return p.cuerpo
}

func (p *TarjetaPersona) pintar() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	bloques := []fyne.CanvasObject{p.cabecera(v)}
	if d := p.datos(v); d != nil {
		bloques = append(bloques, d)
	}
	if b := p.botones(v); b != nil {
		bloques = append(bloques, b)
	}
	p.cuerpo.Objects = bloques
	p.cuerpo.Refresh()
}

// cabecera es el avatar con su punto y, al lado, nombre, puesto y estado.
func (p *TarjetaPersona) cabecera(v tema.Variante) fyne.CanvasObject {
	avatar := ui.NuevoAvatar(p.Persona.Nombre).Con(ui.AvatarLG)
	ancho := tema.Espacio(64) - ui.MedidaAvatar(ui.AvatarLG).Width - tema.Espacio(3)
	linea := func(texto string, e tema.Escalon, peso ui.Peso, token string) fyne.CanvasObject {
		return ui.NuevoParrafo(texto, e, peso, token, v).A(ancho).Recortado(1)
	}
	lineas := []fyne.CanvasObject{linea(p.Persona.Nombre, tema.TextoBase, ui.SemiNegrita, "text")}
	if p.Puesto != "" {
		lineas = append(lineas, linea(p.Puesto, tema.TextoSM, ui.Normal, "text-muted"))
	}
	if p.ConEstado {
		avatar.Presencia = PresenciaDe(p.Presencia.Estado)
		if avatar.Presencia == ui.SinPresencia {
			avatar.Presencia = ui.Desconectado // nadie sabe nada: `p?.state ?? 'offline'`
		}
		estado := p.T.T(clavePresencia(avatar.Presencia), nil)
		if p.Presencia.Mensaje != "" {
			estado += " · " + p.Presencia.Mensaje
		}
		lineas = append(lineas, linea(estado, tema.TextoSM, ui.Normal, "text-muted"))
	}
	return container.New(ui.Fila{Hueco: tema.Espacio(3)}, avatar, container.New(ui.Columna{}, lineas...))
}

// datos son el correo y la hora local, cada uno con su glifo; nil si no se sabe ninguno.
func (p *TarjetaPersona) datos(v tema.Variante) fyne.CanvasObject {
	fila := func(i iconos.Icono, o fyne.CanvasObject) fyne.CanvasObject {
		return container.New(ui.Fila{Hueco: tema.Espacio(2)},
			iconos.Trazo(i, iconos.TallaXS, "text-muted", v).Objeto(), o)
	}
	ancho := tema.Espacio(64) - iconos.TallaXS - tema.Espacio(2)
	var filas []fyne.CanvasObject
	if p.Correo != "" {
		e := ui.NuevoEnlace(p.Correo, tema.TextoSM, ui.Normal, "primary-text", func() {
			if p.AlCorreo != nil {
				p.AlCorreo(p.Correo)
			}
		}).ConDiana()
		e.Nombre = p.T.T("person.email", nil) + ": " + p.Correo
		filas = append(filas, fila(iconos.Correo, container.New(comoMucho(ancho), e)))
	}
	if h := HoraLocalDe(p.Locale, p.Presencia.Zona, p.Ahora); p.ConEstado && h != "" {
		filas = append(filas, fila(iconos.Reloj,
			ui.NuevoParrafo(p.T.T("person.localTime", i18n.Vars{"time": h}), tema.TextoSM, ui.Normal, "text", v).A(ancho).Recortado(1)))
	}
	if len(filas) == 0 {
		return nil
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(1)}, filas...)
}

// comoMucho es el `min-w-0 truncate` de un hijo en una fila: su ancho, sin pasar de este.
type comoMucho float32

func (c comoMucho) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[0].MinSize()
	return fyne.NewSize(min(m.Width, float32(c)), m.Height)
}

func (comoMucho) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
}

// botones son «Mensaje» y «Llamar», a partes iguales (`flex-1`); nil si no hay ninguno.
func (p *TarjetaPersona) botones(v tema.Variante) fyne.CanvasObject {
	if p.Propia {
		return nil
	}
	var bs []fyne.CanvasObject
	if p.AlMensaje != nil {
		bs = append(bs, ui.NuevoBoton(p.T.T("person.message", nil), p.AlMensaje).
			Con(ui.Primario, ui.TallaSM).ConIcono(iconos.Comentario, iconos.TallaXS))
	}
	if p.AlLlamar != nil {
		b := ui.NuevoBoton(p.T.T("person.call", nil), p.AlLlamar).Con(ui.Secundario, ui.TallaSM)
		b.Glifo, b.TamIcono = dibujo(glifoVideo, iconos.TallaXS, "text", v), iconos.TallaXS
		bs = append(bs, b)
	}
	if len(bs) == 0 {
		return nil
	}
	return container.New(ui.Rejilla{Fijas: len(bs), Hueco: tema.Espacio(2)}, bs...)
}

// ---- En la fila del mensaje ----

// botonPersona es el `<button>` que envuelve el avatar y el nombre del autor. No los pinta:
// va encima, con el anillo del foco, y avisa de cuándo está debajo del puntero.
type botonPersona struct {
	ui.Pulsable
	radio float32
}

func nuevoBotonPersona(nombre string, radio float32, alPulsar func()) *botonPersona {
	b := &botonPersona{radio: radio}
	b.Nombre, b.AlPulsar = nombre, alPulsar
	b.ExtendBaseWidget(b)
	return b
}

// CreateRenderer solo tiene el anillo. Termina en Refresh (regla 7 de `ui`).
func (b *botonPersona) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// Abierto: detrás está lo que se pulsa, y un aro con relleno lo taparía.
	r := &botonPersonaRenderer{b: b, aro: ui.NuevoAro(b.radio, ui.SinHueco, v).Abierto()}
	r.Refresh()
	return r
}

type botonPersonaRenderer struct {
	b   *botonPersona
	aro *ui.Aro
}

func (r *botonPersonaRenderer) MinSize() fyne.Size           { return fyne.Size{} }
func (r *botonPersonaRenderer) Objects() []fyne.CanvasObject { return r.aro.Objetos() }
func (r *botonPersonaRenderer) Destroy()                     {}
func (r *botonPersonaRenderer) Layout(t fyne.Size)           { r.aro.Colocar(t) }

func (r *botonPersonaRenderer) Refresh() {
	r.aro.Pintar(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.aro.Ver(r.b.Enfocado())
}

// radioAvatarSM es el del anillo sobre un avatar de 32: redondo, o la forma que tiene en Marco
// (`marco:rounded-[26%]`).
func radioAvatarSM() float32 {
	lado := ui.MedidaAvatar(ui.AvatarSM).Width
	if tema.EsMarco() {
		return lado * 0.26
	}
	return lado / 2
}

// montarPersona pone los dos botones sobre el avatar y el nombre. Un bot no tiene ficha, y
// sin quien la abra —una vista sin Sala— tampoco hay botones.
func (f *FilaMensaje) montarPersona() {
	a := f.Mensaje.Autor
	if f.Extras == nil || f.Extras.AlPersona == nil || a.Bot || a.ID == "" {
		return
	}
	rotulo := f.T.T("person.openProfile", i18n.Vars{"name": a.Nombre})
	nuevo := func(radio float32, alPasar func(bool)) *botonPersona {
		var b *botonPersona
		b = nuevoBotonPersona(rotulo, radio, func() { f.Extras.AlPersona(a, b) })
		encima := false
		b.AlCambiarEstado(func() {
			if si := b.Encima(); si != encima {
				encima = si
				f.hijoEncima(si)
				alPasar(si)
			}
		})
		f.objetos = append(f.objetos, b)
		return b
	}
	f.sobreAvatar = nuevo(radioAvatarSM(), func(bool) {})
	f.sobreNombre = nuevo(tema.RadioSM, func(si bool) {
		f.nombre.TextStyle = fyne.TextStyle{Underline: si} // `hover:underline`
		f.nombre.Refresh()
	})
}

// colocarPersona los pone encima de lo suyo; eligiendo mensajes, la fila entera es la diana
// de su casilla y no están.
func (f *FilaMensaje) colocarPersona(nombre fyne.Position, ancho float32) {
	if f.sobreAvatar == nil {
		return
	}
	f.sobreAvatar.Move(f.avatar.Position())
	f.sobreAvatar.Resize(f.avatar.Size())
	f.sobreNombre.Move(nombre)
	f.sobreNombre.Resize(fyne.NewSize(ancho, tema.TextoSM.Linea))
	f.sobreAvatar.Hidden, f.sobreNombre.Hidden = f.casilla != nil, f.casilla != nil
}

// ---- En la Sala ----

// AbrirPersona abre la tarjeta de esa persona bajo lo que se ha pulsado. Sale ya con lo que
// se sabe: la presencia solo se sondea para los directos y el panel de miembros, así que la
// de quien escribe en un canal se pide aquí, y el directorio, una vez para todas.
func (sa *Sala) AbrirPersona(a Autor, disparador fyne.CanvasObject) {
	p := &TarjetaPersona{
		T: sa.P.T, Locale: sa.P.Locale, Persona: a, Propia: a.ID == sa.Yo,
		ConEstado: sa.Presencias != nil, Presencia: sa.presencias[a.ID], Ahora: sa.ahora(),
	}
	var em *ui.Emergente
	con := func(llamar bool) func() {
		return func() {
			em.Cerrar()
			sa.directoCon(a, llamar)
		}
	}
	p.AlMensaje, p.AlCorreo = con(false), sa.escribirA
	if sa.puedeLlamarA() {
		p.AlLlamar = con(true)
	}
	p.ponerFicha(sa.directorioOrg)
	em = ui.MostrarEmergente(disparador, p.Cuerpo(), tema.Espacio(4))
	sa.persona = p
	repintar := func() {
		if em.Abierto() {
			p.pintar()
			em.Recolocar()
		}
	}
	if sa.Presencias != nil {
		pedir(sa, func(ctx context.Context) ([]api.Presencia, error) { return sa.Presencias(ctx, a.ID) },
			func(ps []api.Presencia, err error) {
				if err != nil || len(ps) == 0 {
					return // se queda lo que ya se sabía
				}
				p.Presencia = ps[0]
				repintar()
			})
	}
	if sa.Directorio != nil && sa.directorioOrg == nil {
		pedir(sa, sa.Directorio, func(ms []api.Miembro, err error) {
			if err != nil {
				return // la tarjeta vale sin correo, y la siguiente lo vuelve a pedir
			}
			sa.directorioOrg = make(map[string]api.Miembro, len(ms))
			for _, m := range ms {
				sa.directorioOrg[m.ID] = m
			}
			p.ponerFicha(sa.directorioOrg)
			repintar()
		})
	}
	var otroMinuto func()
	otroMinuto = func() {
		if em.Abierto() {
			p.Ahora = sa.ahora()
			repintar()
			sa.Esperar(CadaHoraPersona, otroMinuto)
		}
	}
	sa.Esperar(CadaHoraPersona, otroMinuto)
}

func (p *TarjetaPersona) ponerFicha(dir map[string]api.Miembro) {
	m := dir[p.Persona.ID]
	p.Correo, p.Puesto = m.Email, m.Puesto
}

// escribirA abre un correo nuevo para esa dirección (el `mailto:` de la web).
func (sa *Sala) escribirA(correo string) {
	if sa.Abridor == nil {
		return
	}
	if err := api.AbrirCorreo(sa.Abridor, correo, "", ""); err != nil {
		slog.Warn("rooms: no se pudo abrir el correo", "error", err)
	}
}

// puedeLlamarA es si hay llamada propia que empezar en un directo. Con reuniones de otro
// proveedor depende del canal, y «Llamar» queda en su cabecera.
func (sa *Sala) puedeLlamarA() bool {
	_, llama := sa.S.(Llamador)
	_, ajena := sa.S.(CreadorReuniones)
	return llama && !ajena && sa.Conectar != nil
}

// directoCon abre (o crea) el directo con esa persona, como «/msg», y con `llamar` empieza la
// llamada en él.
func (sa *Sala) directoCon(a Autor, llamar bool) {
	equipo := sa.equipo
	pedir(sa, func(ctx context.Context) (api.RoomsChannel, error) {
		return sa.S.OpenDirect(ctx, equipo, []string{a.ID})
	}, func(canal api.RoomsChannel, err error) {
		if err != nil {
			sa.P.Avisar(ui.AvisoPeligro, sa.P.T.T("command.dmFailed", nil))
			return
		}
		canal.Name, canal.Peers = a.Nombre, []string{a.Nombre}
		sa.entrarEn(canal)
		if llamar {
			sa.LlamarEnCanal()
		}
	})
}
