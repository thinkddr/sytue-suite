// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # «Reglas de correo» (`FiltersModal.tsx`)
//
// La lista de reglas —activar y desactivar con su interruptor, borrar— y un ASISTENTE
// de tres pasos para crear una: qué correos, qué hacer con ellos y el resumen contado
// en una frase. Las aplica el servidor al correo que va llegando.
//
// «Crear regla» desde un correo abre el asistente con el remitente puesto, que es lo
// que dice el comentario de la web (`initial`: «abre el asistente ya relleno»). La web
// NO lo hace: su efecto de carga pone `step` a null después del que lo abría, así que
// enseña la lista y el remitente se pierde al pulsar «Crear regla» (dicho en el
// informe).

// GestorReglas es lo que el diálogo le pide al servidor. Lo cumple *api.Mail.
type GestorReglas interface {
	Filters(ctx context.Context) ([]api.MailFilter, error)
	CreateFilter(ctx context.Context, f api.MailFilter) (api.MailFilter, error)
	UpdateFilter(ctx context.Context, f api.MailFilter) error
	DeleteFilter(ctx context.Context, id string) error
}

// AplicadorReglas es «Aplicar a lo que ya tengo». Aparte de GestorReglas porque solo lo
// hace el dispositivo, con el buzón en la bóveda: el servicio aplica las reglas a lo que
// llega y no tiene esa puerta.
type AplicadorReglas interface {
	ApplyFilter(ctx context.Context, id string) (api.MailFilterApplied, error)
}

var (
	_ GestorReglas    = (*api.Mail)(nil)
	_ AplicadorReglas = (*api.Mail)(nil)
)

// BorradorRegla es el `Draft` del asistente.
type BorradorRegla struct {
	Nombre, De, Asunto string
	// MoverA es la carpeta de destino; vacía, no mueve.
	MoverA           string
	Leido, Destacado bool
}

func (d BorradorRegla) conCondicion() bool {
	return strings.TrimSpace(d.De) != "" || strings.TrimSpace(d.Asunto) != ""
}

func (d BorradorRegla) conAccion() bool { return d.MoverA != "" || d.Leido || d.Destacado }

// Las frases de la regla. `carpeta` pone nombre a un id de carpeta (`mailboxName`).

// CondicionRegla es `conditionText`.
func CondicionRegla(t *i18n.Translator, l i18n.Locale, de, asunto string) string {
	var partes []string
	if de != "" {
		partes = append(partes, t.T("rules.conditionFrom", i18n.Vars{"value": de}))
	}
	if asunto != "" {
		partes = append(partes, t.T("rules.conditionSubject", i18n.Vars{"value": asunto}))
	}
	if len(partes) == 0 {
		return t.T("rules.conditionAny", nil)
	}
	return i18n.FormatList(l, partes)
}

// AccionRegla es `actionText`.
func AccionRegla(t *i18n.Translator, l i18n.Locale, carpeta func(string) string, mover string, leido, destacado bool) string {
	var partes []string
	if mover != "" {
		partes = append(partes, t.T("rules.actionMove", i18n.Vars{"folder": carpeta(mover)}))
	}
	if leido {
		partes = append(partes, t.T("rules.actionRead", nil))
	}
	if destacado {
		partes = append(partes, t.T("rules.actionFlag", nil))
	}
	if len(partes) == 0 {
		return t.T("rules.actionNone", nil)
	}
	return i18n.FormatList(l, partes)
}

// FraseRegla es `ruleSentence`: la regla entera en una frase del catálogo, porque el
// orden de «quién» y «qué hago» cambia entre lenguas.
func FraseRegla(t *i18n.Translator, l i18n.Locale, carpeta func(string) string, d BorradorRegla) string {
	de, asunto := strings.TrimSpace(d.De), strings.TrimSpace(d.Asunto)
	var quien string
	switch {
	case de != "" && asunto != "":
		quien = t.T("rules.whoFromSubject", i18n.Vars{"from": de, "subject": asunto})
	case de != "":
		quien = t.T("rules.whoFrom", i18n.Vars{"from": de})
	default:
		quien = t.T("rules.whoSubject", i18n.Vars{"subject": asunto})
	}
	var hace []string
	if d.MoverA != "" {
		hace = append(hace, t.T("rules.doMove", i18n.Vars{"folder": carpeta(d.MoverA)}))
	}
	if d.Leido {
		hace = append(hace, t.T("rules.doRead", nil))
	}
	if d.Destacado {
		hace = append(hace, t.T("rules.doFlag", nil))
	}
	if len(hace) == 0 {
		return t.T("rules.sentenceNothing", i18n.Vars{"who": quien})
	}
	return t.T("rules.sentence", i18n.Vars{"who": quien, "actions": i18n.FormatList(l, hace)})
}

// eleccionRol es `ROLE_CHOICE`: las carpetas con consecuencia propia tienen su tarjeta.
var eleccionRol = map[string]struct {
	titulo, descripcion string
	icono               iconos.Icono
}{
	"archive": {"rules.archiveTitle", "rules.archiveDescription", iconos.Cubo},
	"junk":    {"rules.junkTitle", "rules.junkDescription", iconos.Aviso},
	"trash":   {"rules.trashTitle", "rules.trashDescription", iconos.Cerrar},
}

// rolesConTarjeta es el orden de las tarjetas: el de las carpetas en el lateral.
var rolesConTarjeta = []string{"archive", "junk", "trash"}

// Medidas de la web.
const (
	huecoAsistente   float32 = 6 * 0.25 * tema.Rem // `gap-6` del Wizard
	descAsistenteMax float32 = 42 * tema.Rem       // `max-w-2xl` de la descripción
	ladoBorrarRegla  float32 = 7 * 0.25 * tema.Rem // `h-7 w-7`
)

type gestorReglas struct {
	b       *Buzon
	d       *ui.Dialogo
	caja    *fyne.Container
	ancho   float32
	ventana float32
	estado  Estado
	lista   []api.MailFilter

	// El asistente: paso < 0 es la lista.
	paso      int
	borrador  BorradorRegla
	otra      bool // «Moverlo a otra carpeta»: el destino sale del desplegable
	guardando bool
	// borrando es la que espera el «Sí» de su fila; foco, su «No».
	borrando string
	foco     *ui.Boton
	// editando es la regla que se cambia; nil, se crea una.
	editando *api.MailFilter

	de, asunto, nombre *ui.Entrada
	leido, destacado   *ui.Eleccion
	selector           *ui.Selector
	pasos              *ui.Pasos
}

// verReglas abre «Reglas de correo». Con un borrador, directamente el asistente.
func (b *Buzon) verReglas(inicial *BorradorRegla) *gestorReglas {
	lienzo := b.P.Lienzo()
	if lienzo == nil {
		return nil
	}
	t := b.P.T
	g := &gestorReglas{b: b, ancho: AnchoCuerpoDialogo(ui.DialogoLG, lienzo.Size().Width), ventana: lienzo.Size().Width, paso: -1}
	g.de = ui.NuevaEntrada(t.T("rules.fromPlaceholder", nil))
	g.asunto = ui.NuevaEntrada(t.T("rules.subjectPlaceholder", nil))
	g.nombre = ui.NuevaEntrada(t.T("rules.namePlaceholder", nil))
	g.de.AlCambiar(func(s string) { g.borrador.De = s; g.pintar() })
	g.asunto.AlCambiar(func(s string) { g.borrador.Asunto = s; g.pintar() })
	g.nombre.AlCambiar(func(s string) { g.borrador.Nombre = s })
	g.leido = ui.NuevaCasilla(t.T("rules.alsoRead", nil), func(si bool) { g.borrador.Leido = si; g.pintar() })
	g.destacado = ui.NuevaCasilla(t.T("rules.alsoFlag", nil), func(si bool) { g.borrador.Destacado = si; g.pintar() })
	g.pasos = ui.NuevosPasos(t.T("rules.stepWhichTitle", nil), t.T("rules.stepActionTitle", nil), t.T("rules.stepSummaryTitle", nil))
	g.pasos.Ventana = g.ventana
	g.pasos.RotuloIr = func(n int) string { return t.T("ui.wizard.goToStep", i18n.Vars{"n": n}) }
	g.pasos.AlElegir = g.irA
	g.caja = container.New(ui.Columna{})
	g.cargar()
	if inicial != nil {
		g.empezar(*inicial)
	} else {
		g.abrirDialogo()
	}
	return g
}

// abrirDialogo pone el diálogo de la lista (con «Cerrar») o el del asistente (con su
// botonera en el pie, ver asistente). Son dos diálogos
// porque el pie de uno no se puede quitar en marcha; se ven como uno, sin animar.
func (g *gestorReglas) abrirDialogo() {
	lienzo := g.b.P.Lienzo()
	if lienzo == nil {
		return
	}
	if g.d != nil {
		g.d.Cerrar()
	}
	t := g.b.P.T
	if g.paso < 0 {
		cerrar := ui.NuevoBoton(t.T("common.close", nil), nil).Con(ui.Secundario, ui.TallaMD)
		g.d = ui.NuevoDialogo(t.T("rules.title", nil), g.caja).Con(ui.DialogoLG, cerrar)
		cerrar.AlPulsar = g.d.Cerrar
	} else {
		titulo := "rules.newTitle"
		if g.editando != nil {
			titulo = "rules.editTitle"
		}
		g.d = ui.NuevoDialogo(t.T(titulo, nil), g.caja).Con(ui.DialogoLG, nil)
		g.d.Foco = g.de
	}
	g.d.RotuloCerrar = t.T("ui.close", nil)
	g.pintar()
	g.d.Mostrar(lienzo)
}

func (g *gestorReglas) cargar() {
	g.estado = Cargando
	g.pintar()
	pedir(g.b, g.b.S.Filters, func(xs []api.MailFilter, err error) {
		if err != nil {
			g.estado = Error
		} else {
			g.lista, g.estado = xs, Listo
		}
		g.pintar()
	})
}

// empezar es `startWizard` (o el asistente ya relleno): una regla nueva.
func (g *gestorReglas) empezar(d BorradorRegla) { g.abrirAsistente(d, nil) }

// editar es `startEdit`: el asistente con lo que la regla ya dice.
func (g *gestorReglas) editar(f api.MailFilter) {
	g.abrirAsistente(BorradorRegla{
		Nombre: f.Name, De: f.MatchFrom, Asunto: f.MatchSubject,
		MoverA: f.MoveTo, Leido: f.MarkRead, Destacado: f.MarkFlagged,
	}, &f)
}

func (g *gestorReglas) abrirAsistente(d BorradorRegla, editando *api.MailFilter) {
	_, otras := g.destinos()
	g.editando, g.paso = editando, 0
	g.otra = slices.ContainsFunc(otras, func(m api.Mailbox) bool { return m.ID == d.MoverA })
	g.borrador = d
	g.de.PonerTexto(d.De)
	g.asunto.PonerTexto(d.Asunto)
	g.nombre.PonerTexto(d.Nombre)
	g.leido.Marcada, g.destacado.Marcada = d.Leido, d.Destacado
	g.borrador = d // PonerTexto dispara AlCambiar, pero el borrador ya es el bueno
	g.abrirDialogo()
}

// irA cambia de paso dentro del asistente.
func (g *gestorReglas) irA(n int) {
	g.paso = n
	g.d.Foco = nil
	g.pintar()
}

// volver es «Volver a las reglas»: el asistente se cierra y se ve la lista.
func (g *gestorReglas) volver() {
	g.paso = -1
	g.abrirDialogo()
}

// carpeta es `mailboxName`.
func (g *gestorReglas) carpeta(id string) string {
	for _, m := range g.b.carpetas {
		if m.ID == id {
			return RotuloCarpeta(g.b.P.T, m.Name, m.Role)
		}
	}
	return g.b.P.T.T("rules.someFolder", nil)
}

func (g *gestorReglas) pintar() {
	if g.paso >= 0 {
		g.caja.Objects = []fyne.CanvasObject{g.asistente()}
	} else {
		g.caja.Objects = []fyne.CanvasObject{g.vistaLista()}
	}
	g.caja.Refresh()
	if g.d != nil {
		g.d.Recolocar()
	}
	if c := g.b.P.Lienzo(); c != nil && g.foco != nil {
		c.Focus(g.foco) // en lo que no borra nada
		g.foco = nil
	}
}

// ---- La lista ----

func (g *gestorReglas) vistaLista() fyne.CanvasObject {
	t, l := g.b.P.T, g.b.P.Locale
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	crear := func() *ui.Boton {
		b := ui.NuevoBoton(t.T("rules.create", nil), func() { g.empezar(BorradorRegla{}) }).Con(ui.Primario, ui.TallaMD)
		b.Icono = iconos.Mas
		return b
	}
	var dentro fyne.CanvasObject
	switch {
	case g.estado == Cargando:
		rueda := ui.NuevaRueda(16, "text-subtle", v)
		rueda.Rotulo = t.T("rules.loading", nil)
		dentro = container.New(ui.Margen{Arr: tema.Espacio(4), Abj: tema.Espacio(4)},
			container.New(ui.Fila{Hueco: tema.Espacio(2)}, rueda,
				ui.NuevoRotulo(t.T("common.loading", nil), tema.TextoSM, ui.Normal, "text-subtle")))
	case g.estado == Error:
		icono := iconos.Trazo(iconos.Aviso, 16, "text", v)
		dentro = container.New(ui.Margen{Arr: tema.Espacio(2), Abj: tema.Espacio(2)},
			container.New(ui.Columna{Hueco: tema.Espacio(2)},
				container.New(ui.Fila{Hueco: tema.Espacio(2)}, container.New(ui.Margen{Arr: tema.Espacio(0.5)}, icono.Objeto()),
					ui.NuevoRotulo(t.T("rules.loadError", nil), tema.TextoSM, ui.Normal, "text")),
				container.New(ui.Fila{}, ui.NuevoBoton(t.T("common.retry", nil), g.cargar).Con(ui.Secundario, ui.TallaSM))))
	case len(g.lista) == 0:
		vacio := ui.NuevoVacio(t.T("rules.emptyTitle", nil), t.T("rules.emptyDescription", nil))
		vacio.Ilustracion = iconos.Trazo(iconos.Ajustes, 32, "text-subtle", v).Objeto()
		accion := crear()
		accion.Texto = t.T("rules.emptyAction", nil)
		vacio.Accion = accion
		dentro = vacio
	default:
		filas := make([]fyne.CanvasObject, 0, len(g.lista))
		for _, f := range g.lista {
			filas = append(filas, g.fila(f, t, l, v))
		}
		dentro = enCajaConFiletes(filas)
	}
	return seccionCon(t.T("rules.yoursTitle", nil), t.T("rules.yoursDescription", nil), g.ancho, crear(), dentro)
}

// fila es una regla: su nombre (o su condición) y «condición → acción», el interruptor
// y el aspa de borrar, que es de 24,5 y se tiñe de peligro al pasar.
func (g *gestorReglas) fila(f api.MailFilter, t *i18n.Translator, l i18n.Locale, v tema.Variante) fyne.CanvasObject {
	cond := CondicionRegla(t, l, f.MatchFrom, f.MatchSubject)
	nombre := f.Name
	if nombre == "" {
		nombre = cond
	}
	sw := ui.NuevoConmutador(t.T("rules.enabled", nil), func(bool) { g.alternar(f) })
	sw.Escalon, sw.Encendido = tema.TextoSM, f.Enabled
	borrar := ui.NuevoBotonIcono(iconos.Cerrar, t.T("rules.deleteRule", i18n.Vars{"rule": nombre}), func() { g.borrando = f.ID; g.pintar() })
	borrar.Lado, borrar.TamIcono, borrar.Radio = ladoBorrarRegla, 16, tema.RadioSM
	borrar.Trazo, borrar.TrazoEncima, borrar.FondoEncima = "text-subtle", "danger-text", "bg-subtle"
	if ui.EsTactil() {
		borrar.Lado = ui.SueloTactilBarra // `pointer-coarse:min-*-11`, como la web
	}
	editar := ui.NuevoBoton(t.T("settings.edit", nil), func() { g.editar(f) }).Con(ui.Fantasma, ui.TallaSM)
	editar.Rotulo = t.T("rules.editRule", i18n.Vars{"rule": nombre})
	acciones := container.New(extremos{hueco: tema.Espacio(1), centro: true}, editar, borrar)
	var aplicar *ui.Boton
	if g.sePuedeAplicar() {
		aplicar = ui.NuevoBoton(t.T("rules.apply", nil), func() { g.confirmarAplicar(f) }).Con(ui.Fantasma, ui.TallaSM)
		aplicar.Rotulo = t.T("rules.applyRule", i18n.Vars{"rule": nombre})
	}
	margen := ui.Margen{Izq: margenXFilaEtiqueta, Der: margenXFilaEtiqueta, Arr: margenYFilaEtiqueta, Abj: margenYFilaEtiqueta}
	regla := cond + " → " + AccionRegla(t, l, g.carpeta, f.MoveTo, f.MarkRead, f.MarkFlagged)
	// La regla entera arriba (la condición y la acción parten de línea) y lo que se hace con
	// ella debajo: al lado, la acción quedaba cortada y no se sabía qué hacía la regla.
	columna := container.New(ui.Columna{Hueco: tema.Espacio(1)},
		textoRecortado(nombre, tema.TextoSM, ui.Medio, "text", v),
		ui.NuevoParrafo(regla, tema.TextoXS, ui.Normal, "text-subtle", v),
		container.New(extremos{centro: true}, sw, acciones))
	switch {
	case g.borrando == f.ID:
		si := ui.NuevoBoton(t.T("common.yes", nil), func() { g.borrando = ""; g.borrar(f) }).Con(ui.Peligro, ui.TallaSM)
		no := ui.NuevoBoton(t.T("common.no", nil), func() { g.borrando = ""; g.pintar() }).Con(ui.Secundario, ui.TallaSM)
		g.foco = no
		acciones.Objects = []fyne.CanvasObject{container.New(ui.Fila{Hueco: tema.Espacio(1.5)},
			preguntaEnFila(t.T("rules.confirmDelete", nil), tema.TextoXS), si, no)}
	case aplicar == nil:
	case enTelefono(g.b):
		columna.Add(container.New(ui.Fila{}, aplicar)) // en su línea: al lado no cabe
	default:
		acciones.Objects = slices.Insert(acciones.Objects, 0, fyne.CanvasObject(aplicar))
	}
	return container.New(margen, columna)
}

// alternar es `handleToggle`: la regla ENTERA con el estado cambiado (el servidor
// sustituye), optimista y de vuelta si falla.
func (g *gestorReglas) alternar(f api.MailFilter) {
	f.Enabled = !f.Enabled
	g.ponerEnLista(f)
	pedir(g.b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, g.b.S.UpdateFilter(ctx, f)
	}, func(_ struct{}, err error) {
		if err != nil {
			f.Enabled = !f.Enabled
			g.ponerEnLista(f)
			g.b.avisar(ui.AvisoPeligro, "rules.toggleFailed", nil)
			return
		}
		g.releer()
	})
}

// releer trae las reglas sin tocar lo que se ve si falla: con la bóveda, la guardada
// estrena revisión, y sin volver a leerla el segundo cambio saldría con la vieja y el
// núcleo lo rechazaría.
func (g *gestorReglas) releer() {
	pedir(g.b, g.b.S.Filters, func(xs []api.MailFilter, err error) {
		if err == nil {
			g.lista = xs
			g.pintar()
		}
	})
}

// sePuedeAplicar: solo con la bóveda, que es donde lo hace el dispositivo.
func (g *gestorReglas) sePuedeAplicar() bool {
	_, sabe := g.b.S.(AplicadorReglas)
	return sabe && g.b.salidaPrivada() != nil
}

// confirmarAplicar pregunta antes de «Aplicar a lo que ya tengo»: mueve y marca correo que
// ya se tenía colocado. Lo que falle a medias se repite sin deshacer nada: aplicar otra vez
// deja lo ya cambiado como está.
func (g *gestorReglas) confirmarAplicar(f api.MailFilter) {
	lienzo := g.b.P.Lienzo()
	aplicador, sabe := g.b.S.(AplicadorReglas)
	if lienzo == nil || !sabe {
		return
	}
	t, l := g.b.P.T, g.b.P.Locale
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ancho := AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width)
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(2)},
		ui.NuevoParrafo(CondicionRegla(t, l, f.MatchFrom, f.MatchSubject)+" → "+
			AccionRegla(t, l, g.carpeta, f.MoveTo, f.MarkRead, f.MarkFlagged), tema.TextoSM, ui.Normal, "text", v).A(ancho),
		ui.NuevoParrafo(t.T("rules.applyBody", nil), tema.TextoSM, ui.Normal, "text-muted", v).A(ancho))
	aplicando := false
	var d *ui.Dialogo
	d = ui.Confirmacion(t.T("rules.applyTitle", nil), t.T("common.cancel", nil), t.T("rules.apply", nil), false, cuerpo,
		func() {
			if !aplicando { // cerrarla no lo pararía, y daría a entender que sí
				d.Cerrar()
			}
		},
		func() {
			if aplicando {
				return
			}
			aplicando = true
			d.Ocupado(true)
			pedir(g.b, func(ctx context.Context) (api.MailFilterApplied, error) {
				return aplicador.ApplyFilter(ctx, f.ID)
			}, func(r api.MailFilterApplied, err error) {
				aplicando = false
				d.Ocupado(false)
				if err != nil {
					g.b.avisar(ui.AvisoPeligro, "rules.applyFailed", nil)
				} else {
					d.Cerrar()
					g.decirAplicada(r)
				}
				if err != nil || r.Changed > 0 {
					g.b.cargarLista()
					g.b.refrescarContadores()
				}
			})
		})
	d.RotuloCerrar = t.T("ui.close", nil)
	d.Mostrar(lienzo)
}

// decirAplicada cuenta lo cambiado y lo que se ha respetado: si no, parece que se dejó algo.
func (g *gestorReglas) decirAplicada(r api.MailFilterApplied) {
	t := g.b.P.T
	titulo, detalle := t.T("rules.appliedNone", nil), ""
	if r.Changed > 0 {
		titulo = t.T("rules.applied", i18n.Vars{"count": r.Changed})
	}
	if r.Skipped > 0 {
		detalle = t.T("rules.appliedSkipped", i18n.Vars{"count": r.Skipped})
	}
	g.b.P.Avisar(ui.AvisoExito, titulo, detalle)
}

func (g *gestorReglas) ponerEnLista(f api.MailFilter) {
	for i := range g.lista {
		if g.lista[i].ID == f.ID {
			g.lista[i] = f
		}
	}
	g.pintar()
}

// borrar es `handleDelete`: optimista, y de vuelta si falla.
func (g *gestorReglas) borrar(f api.MailFilter) {
	antes := slices.Clone(g.lista)
	g.lista = slices.DeleteFunc(g.lista, func(x api.MailFilter) bool { return x.ID == f.ID })
	g.pintar()
	pedir(g.b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, g.b.S.DeleteFilter(ctx, f.ID)
	}, func(_ struct{}, err error) {
		if err != nil {
			g.lista = antes
			g.pintar()
			g.b.avisar(ui.AvisoPeligro, "rules.deleteFailed", nil)
		}
	})
}

// ---- El asistente ----

// destinos son las carpetas a las que se puede mover el correo que llega: todas menos
// Borradores, Enviados y Pospuestos (lo que entra ahí sin posponerlo no vuelve nunca).
// Las de sistema con consecuencia propia van en su tarjeta; las demás, en el
// desplegable de «otra carpeta».
func (g *gestorReglas) destinos() (roles map[string]api.Mailbox, otras []api.Mailbox) {
	roles = map[string]api.Mailbox{}
	for _, m := range g.b.carpetas {
		switch _, propio := eleccionRol[m.Role]; {
		case m.Role == "drafts" || m.Role == "sent" || m.Role == "snoozed":
		case propio:
			roles[m.Role] = m
		default:
			otras = append(otras, m)
		}
	}
	return roles, otras
}

func (g *gestorReglas) puedeSeguir() bool {
	switch g.paso {
	case 0:
		return g.borrador.conCondicion()
	case 1:
		return g.borrador.conAccion() && (!g.otra || g.borrador.MoverA != "")
	}
	return g.borrador.conCondicion() && g.borrador.conAccion()
}

func (g *gestorReglas) asistente() fyne.CanvasObject {
	t := g.b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	titulos := [][2]string{
		{"rules.stepWhichHeading", "rules.stepWhichDescription"},
		{"rules.stepActionHeading", "rules.stepActionDescription"},
		{"rules.stepSummaryHeading", "rules.stepSummaryDescription"},
	}[g.paso]
	g.pasos.Actual = g.paso
	g.pasos.AlElegir = g.irA
	if g.guardando {
		g.pasos.AlElegir = nil
	}
	g.pasos.Refresh()
	cabeza := container.New(ui.Columna{Hueco: tema.Espacio(1.5)},
		ui.NuevoParrafo(t.T(titulos[0], nil), tema.TextoXL, ui.SemiNegrita, "text", v).A(g.ancho),
		ui.NuevoParrafo(t.T(titulos[1], nil), tema.TextoBase, ui.Normal, "text-muted", v).A(min(g.ancho, descAsistenteMax)))

	var contenido fyne.CanvasObject
	switch g.paso {
	case 0:
		contenido = g.pasoQue()
	case 1:
		contenido = g.pasoAccion()
	default:
		contenido = g.pasoResumen()
	}

	// La botonera: `border-t border-border-subtle pt-4`, cancelar a la izquierda y
	// «Atrás» y el principal empujados a la derecha.
	cancelar := ui.NuevoBoton(t.T("rules.backToRules", nil), g.volver).Con(ui.Fantasma, ui.TallaMD)
	cancelar.Inerte = g.guardando
	derecha := []fyne.CanvasObject{}
	if g.paso > 0 {
		atras := ui.NuevoBoton(t.T("ui.wizard.back", nil), func() { g.irA(g.paso - 1) }).Con(ui.Secundario, ui.TallaMD)
		atras.Icono, atras.TamIcono, atras.Inerte = iconos.ChevronIzquierda, 16, g.guardando
		derecha = append(derecha, atras)
	}
	siguiente := ui.NuevoBoton(t.T("ui.wizard.next", nil), func() { g.irA(g.paso + 1) }).Con(ui.Primario, ui.TallaMD)
	if g.paso == 2 {
		siguiente.Texto, siguiente.AlPulsar = t.T("rules.create", nil), g.crear
		if g.editando != nil {
			siguiente.Texto = t.T("rules.saveChanges", nil)
		}
	}
	siguiente.Inerte, siguiente.Cargando = !g.puedeSeguir(), g.guardando
	derecha = append(derecha, siguiente)
	// Va en el PIE del diálogo, con su filete: dentro del cuerpo, en el teléfono el paso
	// 2 dejaba «Continuar» fuera de la vista. Es el `sticky bottom-0` de Wizard.tsx
	// dentro de un diálogo, con su `flex flex-wrap` y el `ml-auto` del grupo: si no cabe,
	// «Atrás / Continuar» baja a otra fila, a la derecha. El diálogo estira a la fila
	// entera un pie así. Antes el pie no declaraba ancho, el diálogo lo pegaba a la
	// derecha con ancho 0 y la botonera se pintaba FUERA, en escritorio y en el teléfono:
	// solo asomaba la «V» de «Volver a las reglas» y no había forma de avanzar.
	if g.d != nil {
		hueco := tema.Espacio(2)
		g.d.CambiarPie(container.New(ui.FilaAuto{Hueco: hueco, Derecha: 1, Partir: true, SaltoFila: hueco},
			container.New(ui.Fila{}, cancelar), container.New(ui.Fila{Hueco: hueco}, derecha...)))
	}

	return container.New(ui.Columna{Hueco: huecoAsistente}, g.pasos, cabeza, contenido)
}

// campoRegla es un FieldGroup con su pista repartida al ancho del campo.
func (g *gestorReglas) campoRegla(rotulo string, control fyne.CanvasObject, pista string, tono ui.TonoAyuda) *fyne.Container {
	c := ui.GrupoCampo(rotulo, false, control, "", "")
	p := ui.NuevaPistaCampo(pista).ConTono(tono)
	p.Ancho = g.ancho
	c.Add(p)
	return c
}

func (g *gestorReglas) pasoQue() fyne.CanvasObject {
	t := g.b.P.T
	pista, tono := t.T("rules.subjectHintBoth", nil), ui.AyudaNeutra
	if g.borrador.conCondicion() {
		pista, tono = t.T("rules.subjectHintOk", nil), ui.AyudaExito
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(4)},
		g.campoRegla(t.T("rules.fromLabel", nil), g.de, t.T("rules.fromHint", nil), ui.AyudaNeutra),
		g.campoRegla(t.T("rules.subjectLabel", nil), g.asunto, pista, tono))
}

func (g *gestorReglas) pasoAccion() fyne.CanvasObject {
	t := g.b.P.T
	roles, otras := g.destinos()
	tarjeta := func(titulo, desc string, icono iconos.Icono, elegida bool, elegir func()) fyne.CanvasObject {
		c := ui.NuevaTarjetaEleccion(titulo, desc, func() { elegir(); g.pintar() })
		c.Icono, c.Elegida, c.Ancho = icono, elegida, g.ancho
		return c
	}
	grupo := []fyne.CanvasObject{
		tarjeta(t.T("rules.keepInboxTitle", nil), t.T("rules.keepInboxDescription", nil), iconos.Informacion,
			!g.otra && g.borrador.MoverA == "", func() { g.otra, g.borrador.MoverA = false, "" }),
	}
	for _, rol := range rolesConTarjeta {
		m, hay := roles[rol]
		if !hay {
			continue
		}
		e := eleccionRol[rol]
		grupo = append(grupo, tarjeta(t.T(e.titulo, nil), t.T(e.descripcion, nil), e.icono,
			!g.otra && g.borrador.MoverA == m.ID, func() { g.otra, g.borrador.MoverA = false, m.ID }))
	}
	if len(otras) > 0 {
		grupo = append(grupo, tarjeta(t.T("rules.otherFolderTitle", nil), t.T("rules.otherFolderDescription", nil), iconos.Menu,
			g.otra, func() { g.otra, g.borrador.MoverA = true, "" }))
	}
	objs := []fyne.CanvasObject{container.New(ui.Columna{Hueco: tema.Espacio(2)}, grupo...)}

	if g.otra {
		opciones := make([]string, 0, 1+len(otras))
		opciones = append(opciones, t.T("rules.chooseFolder", nil))
		elegida := 0
		for i, m := range otras {
			opciones = append(opciones, RotuloCarpeta(t, m.Name, m.Role))
			if m.ID == g.borrador.MoverA {
				elegida = i + 1
			}
		}
		g.selector = ui.NuevoSelector(opciones, func(i int) {
			g.borrador.MoverA = ""
			if i > 0 {
				g.borrador.MoverA = otras[i-1].ID
			}
			g.pintar()
		})
		g.selector.Elegida, g.selector.Ancho = elegida, g.ancho
		pista, tono := t.T("rules.targetPending", nil), ui.AyudaPeligro
		if g.borrador.MoverA != "" {
			pista, tono = t.T("rules.targetChosen", i18n.Vars{"folder": g.carpeta(g.borrador.MoverA)}), ui.AyudaNeutra
		}
		objs = append(objs, g.campoRegla(t.T("rules.targetFolder", nil), g.selector, pista, tono))
	}

	// «Además»: el `legend` con `mb-1` y las dos casillas a `gap-2`.
	g.leido.Marcada, g.destacado.Marcada = g.borrador.Leido, g.borrador.Destacado
	g.leido.Refresh()
	g.destacado.Refresh()
	objs = append(objs, container.New(ui.Columna{Hueco: tema.Espacio(1)},
		ui.NuevoRotulo(t.T("rules.alsoLegend", nil), tema.TextoSM, ui.SemiNegrita, "text"),
		container.New(ui.Columna{Hueco: tema.Espacio(2)}, g.leido, g.destacado)))

	if m, hay := roles["trash"]; hay && g.borrador.MoverA == m.ID {
		objs = append(objs, ui.NuevaAyudaEnLinea(t.T("rules.trashWarningBody", nil)).
			ConTono(ui.AyudaAviso).ConTitulo(t.T("rules.trashWarningTitle", nil)))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(4)}, objs...)
}

func (g *gestorReglas) pasoResumen() fyne.CanvasObject {
	t, l := g.b.P.T, g.b.P.Locale
	d := g.borrador
	// El `ReviewSummary` de la suite, con el «Editar» del catálogo común.
	resumen := ui.NuevoResumen(t,
		ui.FilaResumen{Clave: t.T("rules.summaryWhich", nil), Valor: CondicionRegla(t, l, strings.TrimSpace(d.De), strings.TrimSpace(d.Asunto)), AlEditar: func() { g.irA(0) }},
		ui.FilaResumen{Clave: t.T("rules.summaryWhat", nil), Valor: AccionRegla(t, l, g.carpeta, d.MoverA, d.Leido, d.Destacado), AlEditar: func() { g.irA(1) }},
		ui.FilaResumen{Clave: t.T("rules.summaryWhen", nil), Valor: t.T("rules.summaryWhenValue", nil)},
	)
	resumen.Ventana = g.ventana
	return container.New(ui.Columna{Hueco: tema.Espacio(4)},
		ui.NuevaAyudaEnLinea(FraseRegla(t, l, g.carpeta, d)).ConTono(ui.AyudaInfo),
		ui.AlAncho(g.ancho, resumen),
		g.campoRegla(t.T("rules.nameLabel", nil), g.nombre, t.T("rules.nameHint", nil), ui.AyudaNeutra))
}

// crear es `handleAdd`: la regla nueva, activa, o los cambios de la que se edita; al
// volver, la lista con ella.
func (g *gestorReglas) crear() {
	d := g.borrador
	if !d.conCondicion() || !d.conAccion() || g.guardando {
		return
	}
	f := api.MailFilter{Enabled: true}
	hecho, fallo := "rules.created", "rules.createFailed"
	if g.editando != nil {
		// Conserva su sitio, si estaba activa y la revisión de la que parte: con ella el
		// núcleo rechaza pisar lo que otro dispositivo haya cambiado.
		f = *g.editando
		hecho, fallo = "rules.updated", "rules.updateFailed"
	}
	f.Name, f.MatchFrom, f.MatchSubject = strings.TrimSpace(d.Nombre), strings.TrimSpace(d.De), strings.TrimSpace(d.Asunto)
	f.MoveTo, f.MarkRead, f.MarkFlagged = d.MoverA, d.Leido, d.Destacado
	g.guardando = true
	g.pintar()
	pedir(g.b, func(ctx context.Context) (api.MailFilter, error) {
		if f.ID != "" {
			return f, g.b.S.UpdateFilter(ctx, f)
		}
		return g.b.S.CreateFilter(ctx, f)
	}, func(hecha api.MailFilter, err error) {
		g.guardando = false
		if err != nil {
			g.pintar()
			g.b.avisar(ui.AvisoPeligro, fallo, nil)
			return
		}
		t := g.b.P.T
		if f.ID == "" && hecha.ID != "" && g.sePuedeAplicar() {
			// Vale para lo que llegue: lo que ya se tiene se ofrece aquí, y se pregunta.
			g.b.avisarConAccion(ui.AvisoExito, t.T(hecho, nil), t.T("rules.createdDescription", nil), "rules.apply",
				func() { g.confirmarAplicar(hecha) })
		} else {
			g.b.P.Avisar(ui.AvisoExito, t.T(hecho, nil), t.T("rules.createdDescription", nil))
		}
		g.borrador, g.otra, g.editando = BorradorRegla{}, false, nil
		g.volver()
		g.cargar()
	})
}

// ---- Piezas ----

// seccionCon es `SettingsSection plain` con `actions`: la `ui.SeccionAjustes` sin
// tarjeta, con el título y la descripción a la izquierda y la acción a la derecha, y lo
// de dentro en columna con `gap-3`. Se declara a su ancho: el diálogo pregunta el mínimo.
func seccionCon(titulo, descripcion string, ancho float32, accion fyne.CanvasObject, dentro ...fyne.CanvasObject) fyne.CanvasObject {
	s := ui.NuevaSeccionAjustes(titulo, descripcion, container.New(ui.Columna{Hueco: huecoDentroSeccion}, dentro...))
	s.Plana, s.Acciones = true, []fyne.CanvasObject{accion}
	return ui.AlAncho(ancho, s)
}

// textoRecortado es una línea con `truncate`: se corta por letras, con puntos
// suspensivos, al ancho que le den (no por palabras, que es lo que hace `line-clamp`).
func textoRecortado(texto string, e tema.Escalon, p ui.Peso, token string, v tema.Variante) fyne.CanvasObject {
	return container.New(recorte{texto: texto, e: e, p: p}, ui.Texto(texto, e, p, tema.Color(token, v)))
}

type recorte struct {
	texto string
	e     tema.Escalon
	p     ui.Peso
}

func (r recorte) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, r.e.Linea) }

func (r recorte) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	c, ok := objs[0].(*canvas.Text)
	if !ok {
		return
	}
	ui.Truncar(c, r.texto, r.e, r.p, t.Width)
	ui.ColocarTexto(c, r.e, 0, 0)
}

// anchoLibre no declara ancho: el hijo se coloca al ancho que haya aunque pida más.
type anchoLibre struct{}

func (anchoLibre) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, objs[0].MinSize().Height)
}

func (anchoLibre) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(max(t.Width, objs[0].MinSize().Width), t.Height))
}
