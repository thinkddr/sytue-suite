// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Contrapartida de CreateChannelModal.tsx dentro de la pantalla principal declarada
// en pantalla.go.
//
// «Crear canal»: diálogo `md` con el nombre (y el slug con el que se creará), la
// visibilidad en dos radios con su explicación, el tema y el pie de cancelar y crear.
// Los errores del nombre —ya existe, no vale, sin permiso— van JUNTO al campo y no en
// un aviso flotante.
//
// Debajo, el campo «Personas» (el selector de «Nuevo mensaje»): quien se elija se
// añade al canal ya creado, una a una, por el mismo camino que el panel de Miembros,
// que comprueba que sea del equipo e invita a quien es de fuera. No se usa la lista
// de miembros de la creación: el servicio la siembra sin validar ni avisar.

// MaxNombreCanal es `MAX_NAME`.
const MaxNombreCanal = 100

// MaxPersonasCanal es `MAX_INITIAL_MEMBERS`: cada persona es una petición tras crear.
const MaxPersonasCanal = 50

// SlugCanal es `channelSlug`: minúsculas, letras y cifras ASCII, y un guion por cada
// tramo de espacios, guiones bajos, guiones o puntos; sin guiones en las puntas y a lo
// sumo 64. Es lo que el servicio hará con el nombre, y por eso la ayuda lo enseña.
func SlugCanal(nombre string) string {
	var b strings.Builder
	guion := false
	for _, c := range strings.ToLower(strings.TrimSpace(nombre)) {
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
			b.WriteRune(c)
			guion = false
		case c == ' ' || c == '_' || c == '-' || c == '.':
			if !guion && b.Len() > 0 {
				b.WriteByte('-')
				guion = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 64 {
		out = strings.Trim(out[:64], "-")
	}
	return out
}

// HuecoFormulario es el `gap-4` del cuerpo, y AireLeyenda el `mb-1.5` de la leyenda
// de la visibilidad. HOJA.
var (
	HuecoFormulario = tema.Espacio(4)
	AireLeyenda     = tema.Espacio(1.5)
	SangriaRadio    = tema.Espacio(6)
)

// CrearCanal es el cuerpo del diálogo y su estado.
type CrearCanal struct {
	widget.BaseWidget

	T *i18n.Translator
	// Privado es la visibilidad elegida; Ocupado, el envío en camino.
	Privado, Ocupado bool
	// ErrorNombre va junto al campo; Fallo es el error genérico de debajo.
	ErrorNombre string
	Fallo       bool
	// Personas es el selector de quién entra al nacer.
	Personas *NuevoDirecto
	// AlCrear recibe el nombre, el tema, si es privado y las personas elegidas.
	AlCrear func(nombre, asunto string, privado bool, personas []Persona)
	// Cuentas son dónde se puede crear cuando el servicio junta varias cuentas (Sytue
	// Office, `CuentasCreables`): con más de una sale arriba un selector con el rótulo
	// RotuloCuentas, y la elegida es Cuenta. Sin ellas, el formulario de siempre.
	Cuentas       []api.RoomsTeam
	RotuloCuentas string
	Cuenta        string

	nombre, temaCanal *ui.Entrada
	publico, privado  *ui.Eleccion
	crear             *ui.Boton
	selCuenta         *ui.Selector
	caja              *fyne.Container
}

var _ fyne.Widget = (*CrearCanal)(nil)

// NuevoCrearCanal crea el formulario vacío.
func NuevoCrearCanal(t *i18n.Translator) *CrearCanal {
	c := &CrearCanal{T: t}
	c.ExtendBaseWidget(c)
	c.nombre = ui.NuevaEntrada(t.T("createChannel.namePlaceholder", nil))
	c.nombre.AlCambiar(func(s string) {
		if len([]rune(s)) > MaxNombreCanal {
			c.nombre.PonerTexto(string([]rune(s)[:MaxNombreCanal])) // `maxLength`
			return
		}
		c.ErrorNombre = ""
		c.Refresh()
	})
	c.nombre.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name == fyne.KeyReturn || k.Name == fyne.KeyEnter {
			c.Enviar()
			return true
		}
		return false
	}
	c.temaCanal = ui.NuevaEntrada(t.T("createChannel.topicPlaceholder", nil))
	c.publico = ui.NuevoRadio(t.T("createChannel.public", nil), func(bool) { c.Privado = false; c.Refresh() })
	c.privado = ui.NuevoRadio(t.T("createChannel.private", nil), func(bool) { c.Privado = true; c.Refresh() })
	c.crear = ui.NuevoBoton(t.T("createChannel.title", nil), c.Enviar).Con(ui.Primario, ui.TallaMD)
	c.Personas = NuevoNuevoDirecto(t, nil)
	c.Personas.Max, c.Personas.VacioEnTexto = MaxPersonasCanal, true
	return c
}

// Nombre es la caja del nombre, que recibe el foco al abrir.
func (c *CrearCanal) Nombre() *ui.Entrada { return c.nombre }

// BotonCrear es el primario del pie.
func (c *CrearCanal) BotonCrear() *ui.Boton { return c.crear }

// Enviar es `submit`: sin slug, u ocupado, no hace nada.
func (c *CrearCanal) Enviar() {
	if SlugCanal(c.nombre.Texto()) == "" || c.Ocupado || c.AlCrear == nil {
		return
	}
	c.Ocupado, c.ErrorNombre, c.Fallo = true, "", false
	c.Refresh()
	c.AlCrear(strings.TrimSpace(c.nombre.Texto()), strings.TrimSpace(c.temaCanal.Texto()), c.Privado,
		append([]Persona(nil), c.Personas.Elegidas...))
}

// construir rehace la columna con la ayuda o el error de ahora.
func (c *CrearCanal) construir() {
	t := c.T
	ayuda := t.T("createChannel.nameHelp", nil)
	if slug := SlugCanal(c.nombre.Texto()); slug != "" {
		ayuda = t.T("createChannel.slugHelp", i18n.Vars{"slug": slug})
	}
	c.nombre.Invalida = c.ErrorNombre != ""
	c.publico.Marcada, c.privado.Marcada = !c.Privado, c.Privado
	// Son los mismos de antes: sin esto, al elegir «Privado» se quedaban marcados los dos.
	c.nombre.Refresh()
	c.publico.Refresh()
	c.privado.Refresh()
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	explicacion := func(clave string) fyne.CanvasObject {
		return container.New(ui.Margen{Izq: SangriaRadio},
			ui.NuevoParrafo(t.T(clave, nil), tema.TextoXS, ui.Normal, "text-muted", v))
	}
	visibilidad := container.New(ui.Columna{Hueco: tema.Espacio(2)},
		container.New(ui.Columna{Hueco: AireLeyenda},
			ui.NuevoRotulo(t.T("createChannel.visibility", nil), tema.TextoSM, ui.SemiNegrita, "text"),
			container.New(ui.Columna{}, c.publico, explicacion("createChannel.publicHelp"))),
		container.New(ui.Columna{}, c.privado, explicacion("createChannel.privateHelp")))
	var hijos []fyne.CanvasObject
	if campo := c.campoCuenta(); campo != nil {
		hijos = append(hijos, campo)
	}
	hijos = append(hijos,
		ui.GrupoCampo(t.T("createChannel.name", nil), true, c.nombre, ayuda, c.ErrorNombre),
		visibilidad,
		ui.GrupoCampo(t.T("channel.topic", nil), false, c.temaCanal, t.T("createChannel.topicHelp", nil), ""),
		ui.GrupoCampo(t.T("createChannel.people", nil), false, c.Personas, t.T("createChannel.peopleHelp", nil), ""),
	)
	if c.Fallo {
		hijos = append(hijos, ui.NuevoParrafo(t.T("createChannel.failed", nil), tema.TextoSM, ui.Normal, "danger-text", v))
	}
	c.caja = container.New(ui.Columna{Hueco: HuecoFormulario}, hijos...)
	c.crear.Inerte = SlugCanal(c.nombre.Texto()) == ""
	c.crear.Cargando = c.Ocupado
	c.crear.Refresh()
	if c.Personas.Ocupado != c.Ocupado {
		c.Personas.Ocupado = c.Ocupado // `disabled={busy}` del selector
		c.Personas.Refresh()
	}
}

// campoCuenta es el selector de cuenta, o nil con una o ninguna.
func (c *CrearCanal) campoCuenta() fyne.CanvasObject {
	if len(c.Cuentas) < 2 {
		return nil
	}
	if c.selCuenta == nil {
		nombres := make([]string, len(c.Cuentas))
		for i, k := range c.Cuentas {
			nombres[i] = k.Name
		}
		c.selCuenta = ui.NuevoSelector(nombres, func(i int) {
			if i >= 0 && i < len(c.Cuentas) {
				c.Cuenta = c.Cuentas[i].ID
			}
		})
		c.selCuenta.Rotulo = c.RotuloCuentas
	}
	c.selCuenta.Elegida = slices.IndexFunc(c.Cuentas, func(k api.RoomsTeam) bool { return k.ID == c.Cuenta })
	c.selCuenta.Inerte(c.Ocupado)
	return ui.GrupoCampo(c.RotuloCuentas, false, c.selCuenta, "", "")
}

// AltoPara es lo que ocupa a ese ancho, con las explicaciones partidas en líneas.
func (c *CrearCanal) AltoPara(ancho float32) float32 {
	if c.caja == nil {
		c.MinSize() // monta la columna
	}
	return ui.AltoA(c.caja, ancho)
}

// CreateRenderer monta la columna.
func (c *CrearCanal) CreateRenderer() fyne.WidgetRenderer {
	c.construir()
	return &crearCanalRenderer{c: c}
}

type crearCanalRenderer struct{ c *CrearCanal }

func (r *crearCanalRenderer) MinSize() fyne.Size           { return minimoA(r.c.caja, r.c.Size().Width) }
func (r *crearCanalRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.c.caja} }
func (r *crearCanalRenderer) Destroy()                     {}
func (r *crearCanalRenderer) Layout(t fyne.Size)           { r.c.caja.Resize(t) }

func (r *crearCanalRenderer) Refresh() {
	r.c.construir()
	r.Layout(r.c.Size())
}

// sangria es un espacio de ese ancho, para una `ui.Fila`: el `pl-6` de la explicación
// de un radio.
func sangria(ancho float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.NRGBA{})
	r.SetMinSize(fyne.NewSize(ancho, 0))
	return r
}
