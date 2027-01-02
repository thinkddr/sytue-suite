// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"errors"
	"image/color"
	"net/http"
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

// # «Carpetas» (`FoldersModal.tsx`)
//
// Las carpetas PROPIAS —las de sistema no se listan: el servidor las protege y solo
// saldrían para decir que no—: renombrar al salir del campo, borrar con confirmación
// en la fila (solo vacías: el recuento dice por qué se puede negar) y una nueva. Parte
// de las carpetas que ya tiene el lateral, sin pedirlas otra vez.

// GestorCarpetas es lo que el diálogo le pide al servidor. Lo cumple *api.Mail.
type GestorCarpetas interface {
	CreateMailbox(ctx context.Context, nombre string) (api.Mailbox, error)
	RenameMailbox(ctx context.Context, id, nombre string) (api.MailboxSetError, error)
	DeleteMailbox(ctx context.Context, id string) (api.MailboxSetError, error)
}

var _ GestorCarpetas = (*api.Mail)(nil)

// CarpetasPorCuenta es lo que ofrece un servicio con varias cuentas a la vez (Sytue
// Office): en cuál de ellas se crea la carpeta nueva. Sin él, o con una sola cuenta, no
// se pregunta y se llama a CreateMailbox, como siempre.
type CarpetasPorCuenta interface {
	// CuentasCarpetas son las cuentas, con su id y su dirección (`Address`).
	CuentasCarpetas() []api.MailAlias
	CreateMailboxIn(ctx context.Context, cuenta, nombre string) (api.Mailbox, error)
}

// ClaveRechazoCarpeta es `FAIL_KEYS`: el motivo del servidor, en palabras. Vacío si el
// motivo no es de los que se explican (una avería), que se avisa como fallo.
func ClaveRechazoCarpeta(m api.MailboxSetError) string {
	switch m {
	case "alreadyExists":
		return "folderNew.exists"
	case "invalidProperties", "notFound":
		return "folderNew.invalid"
	case "forbidden":
		return "folders.systemFolder"
	case "mailboxHasEmail":
		return "folders.notEmpty"
	}
	return ""
}

type gestorCarpetas struct {
	b       *Buzon
	d       *ui.Dialogo
	caja    *fyne.Container
	ancho   float32
	nombre  *ui.Entrada
	creando bool
	// cuentas y cuenta son las cuentas donde se puede crear (CarpetasPorCuenta, con más
	// de una) y la elegida; selCuenta, su selector. Vacías: no se pregunta.
	cuentas   []api.MailAlias
	cuenta    string
	selCuenta *ui.Selector
	// borrando es la carpeta que pregunta «¿Borrar carpeta?».
	borrando string
	// filas son los controles de cada carpeta; anadir, el botón de crear.
	filas  map[string]*filaCarpetas
	anadir *ui.Boton
}

// filaCarpetas es una fila; ocupada, mientras espera al servidor. Es de cada una: con un
// renombrado de camino, el de otra carpeta se tiraba sin decir nada.
type filaCarpetas struct {
	*filaEditable
	ocupada bool
}

// maxNombreCarpeta es el `maxLength` del nombre.
const maxNombreCarpeta = 255

// verCarpetas abre «Carpetas». Devuelve el gestor para las pruebas.
func (b *Buzon) verCarpetas() *gestorCarpetas {
	lienzo := b.P.Lienzo()
	if lienzo == nil {
		return nil
	}
	t := b.P.T
	g := &gestorCarpetas{b: b, ancho: AnchoCuerpoDialogo(ui.DialogoLG, lienzo.Size().Width)}
	g.nombre = ui.NuevaEntrada(t.T("folderNew.placeholder", nil))
	g.nombre.Ancho = g.ancho
	conTope(g.nombre, maxNombreCarpeta, func(string) { g.pintar() })
	g.nombre.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name == fyne.KeyReturn || k.Name == fyne.KeyEnter {
			g.crear()
			return true
		}
		return false
	}
	if pc, ok := b.S.(CarpetasPorCuenta); ok {
		if cs := pc.CuentasCarpetas(); len(cs) > 1 {
			g.cuentas, g.cuenta = cs, cs[0].ID
			nombres := make([]string, len(cs))
			for i, c := range cs {
				nombres[i] = c.Address
			}
			g.selCuenta = ui.NuevoSelector(nombres, func(i int) { g.cuenta = g.cuentas[i].ID })
			g.selCuenta.Elegida = 0
		}
	}
	g.caja = container.New(ui.Columna{Hueco: huecoSeccionesEtiq})
	cerrar := ui.NuevoBoton(t.T("common.close", nil), nil).Con(ui.Secundario, ui.TallaMD)
	g.d = ui.NuevoDialogo(t.T("folders.title", nil), g.caja).Con(ui.DialogoLG, cerrar)
	cerrar.AlPulsar = g.d.Cerrar
	g.d.RotuloCerrar = t.T("ui.close", nil)
	g.d.Mostrar(lienzo)
	g.pintar()
	return g
}

// propias son las carpetas sin rol de sistema, en el orden del lateral.
func (g *gestorCarpetas) propias() []api.Mailbox {
	var xs []api.Mailbox
	for _, m := range g.b.carpetas {
		if m.Role == "" {
			xs = append(xs, m)
		}
	}
	return xs
}

// duplicada: el nombre escrito ya lo tiene una carpeta, de sistema o no (sin mayúsculas).
func (g *gestorCarpetas) duplicada() bool {
	n := strings.TrimSpace(g.nombre.Texto())
	for _, m := range g.b.carpetas {
		if n != "" && strings.EqualFold(m.Name, n) {
			return true
		}
	}
	return false
}

func (g *gestorCarpetas) pintar() {
	t := g.b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ayuda := ui.NuevaAyudaEnLinea(t.T("folders.whatBody", nil)).ConTono(ui.AyudaInfo).ConTitulo(t.T("folders.whatTitle", nil))

	var tuyas fyne.CanvasObject
	if propias := g.propias(); len(propias) == 0 {
		vacio := ui.NuevoVacio(t.T("folders.emptyTitle", nil), t.T("folders.emptyDescription", nil))
		vacio.Ilustracion = Glifo(CarpetaD, 32, "text-subtle", v).Objeto()
		vacio.Accion = ui.NuevoBoton(t.T("folders.emptyAction", nil), func() {
			if c := g.b.P.Lienzo(); c != nil {
				c.Focus(g.nombre)
			}
		}).Con(ui.Secundario, ui.TallaMD)
		tuyas = vacio
	} else {
		filas := make([]fyne.CanvasObject, 0, len(propias))
		for _, m := range propias {
			filas = append(filas, g.fila(m))
		}
		tuyas = enCajaConFiletes(filas)
	}

	dup := g.duplicada()
	pista := ui.NuevaPistaCampo(t.T("folderNew.help", nil))
	if dup {
		pista = ui.NuevaPistaCampo(t.T("folderNew.exists", nil)).ConTono(ui.AyudaPeligro)
	}
	pista.Ancho = g.ancho
	g.nombre.Invalida = dup
	g.nombre.Refresh()
	campo := ui.GrupoCampo(t.T("common.name", nil), false, g.nombre, "", "")
	campo.Add(pista)
	if g.anadir == nil {
		g.anadir = ui.NuevoBoton(t.T("folderNew.create", nil), g.crear)
		g.anadir.Icono = iconos.Mas
	}
	g.anadir.Cargando, g.anadir.Inerte = g.creando, strings.TrimSpace(g.nombre.Texto()) == "" || dup
	filas := []fyne.CanvasObject{campo, container.New(&extremos{}, canvas.NewRectangle(color.NRGBA{}), g.anadir)}
	if g.selCuenta != nil {
		filas = append([]fyne.CanvasObject{ui.GrupoCampo(t.T("externalMail.account", nil), false, g.selCuenta, "", "")}, filas...)
	}
	// Sin descripción: la pista del campo ya lo dice, y lo decía dos veces seguidas.
	nueva := seccion(t.T("folders.newTitle", nil), "", g.ancho, filas...)

	rehacer(g.caja, ayuda,
		seccion(t.T("folders.yoursTitle", nil), t.T("folders.yoursDescription", nil), g.ancho, tuyas),
		container.New(ui.Columna{Hueco: aireSeccionNueva}, canvasFilete(v), nueva))
	if g.d != nil {
		g.d.Recolocar() // el diálogo se vuelve a medir con su contenido nuevo
	}
}

// filaDe son los controles de una carpeta, siempre los mismos. La carpeta se busca por su id
// al usarlos: la fila vive más que cada lista.
func (g *gestorCarpetas) filaDe(id string) *filaCarpetas {
	if f := g.filas[id]; f != nil {
		return f
	}
	con := func(f func(api.Mailbox)) {
		if i := slices.IndexFunc(g.b.carpetas, func(m api.Mailbox) bool { return m.ID == id }); i >= 0 {
			f(g.b.carpetas[i])
		}
	}
	f := &filaCarpetas{}
	f.filaEditable = g.b.nuevaFilaEditable(maxNombreCarpeta,
		func(escrito string) { con(func(m api.Mailbox) { g.renombrar(m, escrito) }) },
		func() { g.preguntar(id); g.b.enfocar(f.si) },
		func() { con(g.borrar) },
		func() { g.preguntar(""); g.b.enfocar(f.quitar) })
	f.quitar.SoloIcono, f.quitar.Icono, f.quitar.TamIcono = true, iconos.Cerrar, 16
	if g.filas == nil {
		g.filas = map[string]*filaCarpetas{}
	}
	g.filas[id] = f
	return f
}

// preguntar abre el «¿Borrar carpeta?» de una fila, o lo cierra sin id.
func (g *gestorCarpetas) preguntar(id string) { g.borrando = id; g.pintar() }

// fila es `FolderRow`: el glifo, el nombre editable (se guarda al salir del campo), el
// recuento y borrar, que pregunta en la propia fila.
func (g *gestorCarpetas) fila(m api.Mailbox) fyne.CanvasObject {
	t := g.b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	f := g.filaDe(m.ID)
	de := i18n.Vars{"folder": m.Name}
	f.poner(m.Name, t.T("folders.rowName", de), t.T("folders.deleteFolder", de))
	f.nombre.Inerte(f.ocupada)
	f.si.Cargando, f.no.Inerte, f.quitar.Inerte = f.ocupada, f.ocupada, f.ocupada
	recuento := ui.NuevoRotulo(t.T("folders.messageCount", i18n.Vars{"count": m.TotalEmails}), tema.TextoXS, ui.Normal, "text-subtle")
	fin := f.fin(t, g.borrando == m.ID, "folders.confirmDelete")
	glifo := Glifo(CarpetaD, 16, "text-subtle", v).Objeto()
	// En el teléfono el recuento va debajo del nombre (`max-md:order-last basis-full pl-7`):
	// en la misma línea, el campo se quedaba en cien píxeles y el nombre no se leía.
	tel := enTelefono(g.b)
	return container.New(ui.Margen{Izq: margenXFilaEtiqueta, Der: margenXFilaEtiqueta, Arr: margenYFilaEtiqueta, Abj: margenYFilaEtiqueta},
		container.New(&filaEtiqueta{lado: 16, coloresAbajo: tel, finAbajo: tel && g.borrando == m.ID, ancho: g.ancho - 2*margenXFilaEtiqueta}, glifo, f.nombre, recuento, fin))
}

// informar es `reportar`: el motivo del rechazo en palabras, o el aviso de hecho y el
// lateral recargado. Devuelve si se aplicó.
func (g *gestorCarpetas) informar(motivo api.MailboxSetError, err error, hecho, fallo string, vars i18n.Vars) bool {
	switch clave := ClaveRechazoCarpeta(motivo); {
	case err != nil || (motivo != "" && clave == ""):
		g.b.avisarFallo(err, fallo, nil)
	case clave != "":
		g.b.avisar(ui.AvisoPeligro, clave, nil)
	default:
		g.b.avisar(ui.AvisoExito, hecho, vars)
		g.b.refrescarContadores(g.pintar)
		return true
	}
	return false
}

func (g *gestorCarpetas) crear() {
	nombre := strings.TrimSpace(g.nombre.Texto())
	if nombre == "" || g.duplicada() || g.creando {
		return
	}
	g.creando = true
	g.pintar()
	cuenta := g.cuenta
	pedir(g.b, func(ctx context.Context) (api.Mailbox, error) {
		if pc, ok := g.b.S.(CarpetasPorCuenta); ok && cuenta != "" {
			return pc.CreateMailboxIn(ctx, cuenta, nombre)
		}
		return g.b.S.CreateMailbox(ctx, nombre)
	}, func(_ api.Mailbox, err error) {
		g.creando = false
		// El alta va por REST: los motivos llegan como 409 y 400.
		var motivo api.MailboxSetError
		if e, ok := errors.AsType[*api.Error](err); ok {
			switch e.Status {
			case http.StatusConflict:
				motivo, err = "alreadyExists", nil
			case http.StatusBadRequest:
				motivo, err = "invalidProperties", nil
			}
		}
		if g.informar(motivo, err, "folderNew.created", "folderNew.failed", i18n.Vars{"name": nombre}) {
			g.nombre.PonerTexto("")
		}
		g.pintar()
	})
}

// renombrar es `guardarNombre`: vacío o igual, vuelve a lo que había.
func (g *gestorCarpetas) renombrar(m api.Mailbox, nuevo string) {
	f := g.filaDe(m.ID)
	if f.ocupada || nuevo == "" || nuevo == m.Name {
		f.restaurar()
		return
	}
	f.ocupada = true
	g.pintar()
	pedir(g.b, func(ctx context.Context) (api.MailboxSetError, error) {
		return g.b.S.RenameMailbox(ctx, m.ID, nuevo)
	}, func(motivo api.MailboxSetError, err error) {
		f.ocupada = false
		if !g.informar(motivo, err, "folders.renamed", "folders.renameFailed", nil) {
			f.restaurar()
		}
		g.pintar()
	})
}

func (g *gestorCarpetas) borrar(m api.Mailbox) {
	f := g.filaDe(m.ID)
	if f.ocupada {
		return
	}
	g.b.soltarFoco()
	f.ocupada = true
	g.pintar()
	pedir(g.b, func(ctx context.Context) (api.MailboxSetError, error) {
		return g.b.S.DeleteMailbox(ctx, m.ID)
	}, func(motivo api.MailboxSetError, err error) {
		f.ocupada = false
		if g.borrando == m.ID { // entretanto puede estar preguntando otra
			g.borrando = ""
		}
		g.informar(motivo, err, "folders.deleted", "folders.deleteFailed", nil)
		g.pintar()
	})
}
