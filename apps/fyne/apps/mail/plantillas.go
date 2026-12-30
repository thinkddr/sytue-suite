// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"errors"
	"image/color"
	"slices"
	"strings"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	privateMail "git.sytue.eu/sytue/one/apps/nucleo/mail"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
)

// # Las plantillas de respuesta (`TemplatesModal.tsx` y el menú de `ComposeModal.tsx`)
//
// Textos con nombre que el redactor inserta donde está el cursor. Son de la cuenta: en el
// servicio o, con el correo cifrado, en la bóveda. Nada se da por guardado hasta que quien
// las tiene lo confirma, y si el alta falla el formulario se queda como estaba.

// maxTextoPlantilla es el `MAX_TEXTO` del diálogo web: ni en el peor UTF-8 llega a los
// 16 KiB que se rechazan.
const maxTextoPlantilla = 4000

// plantillasDe es el servicio de plantillas, o nil si este correo no las tiene (el de la
// edición local).
func (b *Buzon) plantillasDe() api.MailTemplates {
	s, _ := b.S.(api.MailTemplates)
	return s
}

// leerPlantillas trae las del menú del redactor. Sin avisar si falla, como en la web: las
// que ya hubiera siguen ahí.
func (b *Buzon) leerPlantillas() {
	s := b.plantillasDe()
	if s == nil {
		return
	}
	pedir(b, s.Templates, func(xs []api.MailTemplate, err error) {
		if err == nil {
			b.plantillas = xs
		}
	})
}

// botonPlantillas es «Plantillas» en el pie del redactor, o nil si no las hay en este
// correo. Va SIEMPRE que se puedan tener: sin ninguna, el menú dice dónde se crean.
func (b *Buzon) botonPlantillas(rd *redaccion) *ui.Boton {
	if b.plantillasDe() == nil {
		return nil
	}
	x := ui.NuevoBoton(b.P.T.T("compose.templates", nil), nil).Con(ui.Fantasma, ui.TallaMD)
	x.Rotulo, x.SoloIcono, x.Icono, x.TamIcono = x.Texto, true, iconos.Copias, iconos.TallaLG
	x.AlPulsar = func() { b.menuPlantillas(rd).Mostrar(x) }
	return x
}

func (b *Buzon) menuPlantillas(rd *redaccion) *ui.Menu {
	t := b.P.T
	elementos := make([]fyne.CanvasObject, 0, max(len(b.plantillas), 1))
	for _, p := range b.plantillas {
		elementos = append(elementos, entradaDeMenu(p.Name, anchoNombreFirma, func() { rd.r.InsertarTexto(p.Body) }))
	}
	if len(elementos) == 0 {
		// Es una frase y no un nombre: todo lo que deje la ventana.
		ancho := float32(anchoNombreFirma)
		if c := b.P.Lienzo(); c != nil {
			ancho = max(ancho, c.Size().Width-tema.Espacio(20))
		}
		ninguna := entradaDeMenu(t.T("compose.templatesEmpty", nil), ancho, nil)
		ninguna.Inerte = true
		elementos = append(elementos, ninguna)
	}
	m := ui.NuevoMenu(elementos...)
	m.Rotulo, m.AlInicio, m.Arriba = t.T("compose.templates", nil), true, true
	return m
}

// entradaDeMenu es una entrada con un texto de cualquier largo, recortado a `ancho`: el menú
// no parte ni recorta, y un nombre de 60 letras se salía del teléfono. El entero es su nombre
// accesible.
func entradaDeMenu(texto string, ancho float32, alPulsar func()) *ui.ElementoMenu {
	corto := canvas.NewText("", color.Transparent)
	ui.Truncar(corto, texto, tema.TextoSM, ui.Normal, ancho)
	e := ui.NuevoElementoMenu(corto.Text, iconos.Ninguno, alPulsar)
	e.Rotulo = texto
	return e
}

// InsertarTexto pone un texto PLANO donde está el cursor y sigue escribiendo ahí: una
// plantilla nunca mete marcado en el cuerpo.
func (r *Redactor) InsertarTexto(texto string) {
	if r.Bloqueado {
		return
	}
	r.rico.PegarTexto(texto)
	if c := fyne.CurrentApp().Driver().CanvasForObject(r.contenedor); c != nil {
		c.Focus(r.rico.Zona())
	}
}

// ---- El diálogo ----

type gestorPlantillas struct {
	b     *Buzon
	s     api.MailTemplates
	d     *ui.Dialogo
	ancho float32
	// tuyas es la lista y nueva el formulario de debajo, que sirve para crear y para editar.
	// Van aparte: teclear solo repinta el formulario, y puede haber cien filas.
	tuyas, nueva *fyne.Container

	estado Estado
	lista  []api.MailTemplate
	// borrando es la fila que pregunta y editando la del formulario (vacío: una nueva).
	borrando, editando string
	foco               focoEnFila
	nombre             *ui.Entrada
	texto              *ui.AreaTexto
	grupoNombre        *fyne.Container
	guardar            *ui.Boton
	guardando          bool
	// topeTexto es cuánto cabe en el campo: lo de `maxTextoPlantilla` o, si la que se edita
	// ya es más larga (escrita por otra vía), lo que mida. Abrirla no la recorta.
	topeTexto int
}

// verPlantillas abre «Plantillas de respuesta». Devuelve el gestor para las pruebas.
func (b *Buzon) verPlantillas() *gestorPlantillas {
	lienzo, s := b.P.Lienzo(), b.plantillasDe()
	if lienzo == nil || s == nil {
		return nil
	}
	t := b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	g := &gestorPlantillas{b: b, s: s, topeTexto: maxTextoPlantilla, ancho: AnchoCuerpoDialogo(ui.DialogoLG, lienzo.Size().Width)}
	g.nombre = ui.NuevaEntrada(t.T("templates.namePlaceholder", nil))
	g.nombre.Ancho = g.ancho
	conTope(g.nombre, model.TemplateNameMax, func(string) { g.revisar() })
	g.texto = ui.NuevaAreaTexto(t.T("templates.bodyPlaceholder", nil))
	g.texto.Filas, g.texto.Ancho = 6, g.ancho
	g.texto.AlCambiar(func(s string) {
		if corto, sobra := hastaRunas(s, g.topeTexto); sobra {
			g.texto.PonerTexto(corto)
		}
	})
	g.tuyas, g.nueva = container.New(ui.Columna{}), container.New(ui.Columna{})
	caja := container.New(ui.Columna{Hueco: huecoSeccionesEtiq},
		ui.NuevaAyudaEnLinea(t.T("templates.whatBody", nil)).ConTono(ui.AyudaInfo).ConTitulo(t.T("templates.whatTitle", nil)),
		seccion(t.T("templates.yoursTitle", nil), "", g.ancho, g.tuyas),
		container.New(ui.Columna{Hueco: aireSeccionNueva}, canvasFilete(v), g.nueva))
	cerrar := ui.NuevoBoton(t.T("common.close", nil), nil).Con(ui.Secundario, ui.TallaMD)
	g.d = ui.NuevoDialogo(t.T("settings.templatesTitle", nil), caja).Con(ui.DialogoLG, cerrar)
	cerrar.AlPulsar = g.d.Cerrar
	g.d.RotuloCerrar = t.T("ui.close", nil)
	g.pintarFormulario()
	g.d.Mostrar(lienzo)
	g.cargar()
	return g
}

func (g *gestorPlantillas) cargar() {
	g.estado = Cargando
	g.pintarLista()
	pedir(g.b, g.s.Templates, func(xs []api.MailTemplate, err error) {
		if err != nil {
			g.estado = Error
		} else {
			g.estado = Listo
			g.poner(xs)
		}
		g.pintarLista()
		g.pintarFormulario() // el aviso del tope
	})
}

// poner deja la lista por nombre y sin distinguir mayúsculas, y se la da al redactor.
func (g *gestorPlantillas) poner(xs []api.MailTemplate) {
	slices.SortStableFunc(xs, func(a, b api.MailTemplate) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	g.lista, g.b.plantillas = xs, slices.Clone(xs)
}

// repetida dice si el nombre escrito ya lo tiene otra; enElTope, si no cabe una nueva.
func (g *gestorPlantillas) repetida() bool {
	n := strings.TrimSpace(g.nombre.Texto())
	return n != "" && slices.ContainsFunc(g.lista, func(p api.MailTemplate) bool {
		return p.ID != g.editando && strings.EqualFold(p.Name, n)
	})
}

func (g *gestorPlantillas) enElTope() bool {
	return g.editando == "" && len(g.lista) >= model.TemplatesMax
}

func (g *gestorPlantillas) sePuedeGuardar() bool {
	return strings.TrimSpace(g.nombre.Texto()) != "" && !g.repetida() && !g.enElTope() && !g.guardando
}

// revisar es la validación en vivo: la pista del nombre y si se puede guardar.
func (g *gestorPlantillas) revisar() {
	clave, tono := "templates.nameHint", ui.AyudaNeutra
	if g.repetida() {
		clave, tono = "templates.nameDuplicate", ui.AyudaPeligro
	}
	ponerPista(g.grupoNombre, g.b.P.T.T(clave, nil), tono, g.ancho)
	if mal := tono == ui.AyudaPeligro; g.nombre.Invalida != mal {
		g.nombre.Invalida = mal
		g.nombre.Refresh()
	}
	g.guardar.Cargando, g.guardar.Inerte = g.guardando, !g.sePuedeGuardar()
	g.guardar.Refresh()
}

func (g *gestorPlantillas) pintarLista() {
	t := g.b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	var dentro fyne.CanvasObject
	switch {
	case g.estado == Cargando:
		rueda := ui.NuevaRueda(16, "text-subtle", v)
		rueda.Rotulo = t.T("templates.loading", nil)
		dentro = container.New(ui.Margen{Arr: tema.Espacio(4), Abj: tema.Espacio(4)},
			container.New(extremosIzq{hueco: tema.Espacio(2)}, rueda,
				ui.NuevoRotulo(t.T("common.loading", nil), tema.TextoSM, ui.Normal, "text-subtle")))
	case g.estado == Error:
		dentro = errorConReintento(t.T("templates.loadError", nil), t.T("common.retry", nil), g.cargar, tema.Espacio(2), g.ancho, v)
	case len(g.lista) == 0:
		vacio := ui.NuevoVacio(t.T("templates.emptyTitle", nil), t.T("templates.emptyDescription", nil))
		vacio.Ilustracion = iconos.Trazo(iconos.Copias, 32, "text-subtle", v).Objeto()
		dentro = vacio
	default:
		filas := make([]fyne.CanvasObject, 0, len(g.lista))
		for _, p := range g.lista {
			filas = append(filas, g.fila(p, v))
		}
		dentro = enCajaConFiletes(filas)
	}
	rehacer(g.tuyas, dentro)
	g.d.Recolocar()
	g.foco.dar(g.b)
}

// preguntar abre o cierra el «¿Borrar?» de una fila, con el foco en ella.
func (g *gestorPlantillas) preguntar(id string, si bool) {
	g.borrando = ""
	if si {
		g.borrando = id
	}
	g.foco.pedir(id)
	g.pintarLista()
}

// fila es `FilaDePlantilla`: el nombre, el principio del texto, y editar y borrar, que
// pregunta en la propia fila.
func (g *gestorPlantillas) fila(p api.MailTemplate, v tema.Variante) fyne.CanvasObject {
	t := g.b.P.T
	texto := container.New(ui.Columna{}, textoRecortado(p.Name, tema.TextoSM, ui.SemiNegrita, "text", v))
	if extracto := strings.Join(strings.Fields(p.Body), " "); extracto != "" {
		texto.Add(textoRecortado(extracto, tema.TextoSM, ui.Normal, "text-muted", v))
	}
	var dentro fyne.CanvasObject
	if g.borrando == p.ID {
		si := ui.NuevoBoton(t.T("common.yes", nil), func() { g.b.soltarFoco(); g.borrar(p) }).Con(ui.Peligro, ui.TallaSM)
		no := ui.NuevoBoton(t.T("common.no", nil), func() { g.preguntar(p.ID, false) }).Con(ui.Secundario, ui.TallaSM)
		g.foco.aqui(p.ID, si)
		pregunta := container.New(ui.Fila{Hueco: tema.Espacio(1.5)},
			preguntaEnFila(t.T("templates.confirmDelete", nil), tema.TextoXS), si, no)
		if enTelefono(g.b) { // `max-md:basis-full max-md:justify-end`
			dentro = container.New(ui.Columna{Hueco: tema.Espacio(3)}, texto,
				container.New(extremos{}, canvas.NewRectangle(color.NRGBA{}), pregunta))
		} else {
			dentro = container.New(extremos{centro: true}, texto, pregunta)
		}
	} else {
		editar := ui.NuevoBoton(t.T("templates.edit", i18n.Vars{"name": p.Name}), func() { g.editar(p) }).Con(ui.Fantasma, ui.TallaSM)
		editar.SoloIcono, editar.Icono, editar.TamIcono = true, iconos.Lapiz, 16
		quitar := ui.NuevoBoton(t.T("templates.delete", i18n.Vars{"name": p.Name}), func() { g.preguntar(p.ID, true) }).Con(ui.Fantasma, ui.TallaSM)
		quitar.SoloIcono, quitar.Icono, quitar.TamIcono = true, iconos.Papelera, 16
		g.foco.aqui(p.ID, quitar)
		dentro = container.New(extremos{centro: true}, texto, container.New(ui.Fila{Hueco: tema.Espacio(1)}, editar, quitar))
	}
	fila := container.New(ui.Margen{Izq: margenXFilaEtiqueta, Der: margenXFilaEtiqueta, Arr: margenYFilaEtiqueta, Abj: margenYFilaEtiqueta}, dentro)
	if g.editando != p.ID {
		return fila
	}
	return container.NewStack(canvas.NewRectangle(tema.Color("selected", v)), fila)
}

// pintarFormulario rehace el título, los campos y los botones: cambian al pasar de crear a
// editar. Los campos son siempre los mismos, con lo escrito.
func (g *gestorPlantillas) pintarFormulario() {
	t := g.b.P.T
	titulo, rotulo := "templates.newTitle", "templates.add"
	if g.editando != "" {
		titulo, rotulo = "templates.editTitle", "common.save"
	}
	campo := func(rotulo string, control fyne.CanvasObject, pista string) *fyne.Container {
		c := ui.GrupoCampo(rotulo, false, control, "", "")
		p := ui.NuevaPistaCampo(pista)
		p.Ancho = g.ancho
		c.Add(p)
		return c
	}
	g.grupoNombre = campo(t.T("common.name", nil), g.nombre, "")
	g.guardar = ui.NuevoBoton(t.T(rotulo, nil), g.salvar)
	botones := container.New(ui.Fila{Hueco: tema.Espacio(2)}, g.guardar)
	if g.editando == "" {
		g.guardar.Icono = iconos.Mas
	} else {
		cancelar := ui.NuevoBoton(t.T("common.cancel", nil), func() { g.empezar(api.MailTemplate{}) }).Con(ui.Fantasma, ui.TallaMD)
		cancelar.Inerte = g.guardando
		botones.Objects = []fyne.CanvasObject{cancelar, g.guardar}
	}
	dentro := []fyne.CanvasObject{g.grupoNombre, campo(t.T("templates.body", nil), g.texto, t.T("templates.bodyHint", nil))}
	if g.enElTope() {
		tope := ui.NuevaPistaCampo(t.T("templates.errorLimit", nil)).ConTono(ui.AyudaAviso)
		tope.Ancho = g.ancho
		dentro = append(dentro, tope)
	}
	dentro = append(dentro, container.New(extremos{}, canvas.NewRectangle(color.NRGBA{}), botones))
	formulario := seccion(t.T(titulo, nil), "", g.ancho, dentro...)
	g.revisar()
	rehacer(g.nueva, formulario)
	g.d.Recolocar()
}

// empezar pone una plantilla en el formulario; una sin id lo deja vacío para otra nueva.
func (g *gestorPlantillas) empezar(p api.MailTemplate) {
	g.editando, g.topeTexto = p.ID, max(maxTextoPlantilla, utf8.RuneCountInString(p.Body))
	g.nombre.PonerTexto(p.Name)
	g.texto.PonerTexto(p.Body)
	g.pintarLista()
	g.pintarFormulario()
}

// editar lleva además el foco al nombre: el formulario está debajo de la lista y, con
// muchas, «Editar» no parecería hacer nada.
func (g *gestorPlantillas) editar(p api.MailTemplate) {
	if g.guardando {
		return
	}
	g.borrando = ""
	g.empezar(p)
	if c := g.b.P.Lienzo(); c != nil {
		c.Focus(g.nombre)
	}
}

// salvar es `guardar`: crea o cambia, y si no se puede dice por qué cuando se sabe.
func (g *gestorPlantillas) salvar() {
	if !g.sePuedeGuardar() {
		return
	}
	id, nombre, texto := g.editando, strings.TrimSpace(g.nombre.Texto()), g.texto.Texto()
	g.guardando = true
	g.pintarFormulario()
	pedir(g.b, func(ctx context.Context) (api.MailTemplate, error) {
		return g.s.SaveTemplate(ctx, id, nombre, texto)
	}, func(p api.MailTemplate, err error) {
		g.guardando = false
		if err != nil {
			g.b.avisarFallo(err, avisoDePlantilla(err), nil)
			if plantillaPerdida(err) {
				// Se borró desde otro equipo: fuera del formulario y de la lista.
				g.empezar(api.MailTemplate{})
				g.cargar()
				return
			}
			g.pintarFormulario()
			return
		}
		if g.estado == Listo {
			g.poner(append(slices.DeleteFunc(slices.Clone(g.lista), func(x api.MailTemplate) bool { return x.ID == p.ID }), p))
		}
		g.empezar(api.MailTemplate{})
		if g.estado != Listo { // la lista no se pudo leer: ahora quizá sí
			g.cargar()
		}
		aviso := "templates.created"
		if id != "" {
			aviso = "templates.saved"
		}
		g.b.avisar(ui.AvisoExito, aviso, nil)
	})
}

// borrar es optimista: la fila se va al momento y vuelve si no se borra. Una que ya no
// estaba es lo que se quería.
func (g *gestorPlantillas) borrar(p api.MailTemplate) {
	g.borrando = ""
	g.poner(slices.DeleteFunc(slices.Clone(g.lista), func(x api.MailTemplate) bool { return x.ID == p.ID }))
	if g.editando == p.ID {
		g.empezar(api.MailTemplate{})
	} else {
		g.pintarLista()
		g.pintarFormulario() // el aviso del tope
	}
	pedir(g.b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, g.s.DeleteTemplate(ctx, p.ID)
	}, func(_ struct{}, err error) {
		switch {
		case err == nil:
			g.b.avisar(ui.AvisoExito, "templates.deleted", nil)
		case !plantillaPerdida(err):
			// Solo vuelve esta: entretanto se ha podido guardar otra.
			g.poner(append(slices.Clone(g.lista), p))
			g.pintarLista()
			g.pintarFormulario()
			g.b.avisarFallo(err, "templates.errorDelete", nil)
		}
	})
}

// plantillaPerdida dice que ya no existe: 404 del servicio o que no está en la bóveda.
func plantillaPerdida(err error) bool {
	return errors.Is(err, model.ErrTemplateGone) || errors.Is(err, privateMail.ErrNotFound)
}

// avisoDePlantilla es `AVISO_AL_GUARDAR`: la clave de por qué no se ha guardado.
func avisoDePlantilla(err error) string {
	switch {
	case errors.Is(err, model.ErrTemplateExists):
		return "templates.nameDuplicate"
	case errors.Is(err, model.ErrTemplateLimit):
		return "templates.errorLimit"
	case errors.Is(err, model.ErrInvalidTemplate):
		return "templates.errorInvalid"
	case plantillaPerdida(err):
		return "templates.errorGone"
	}
	return "templates.errorSave"
}
