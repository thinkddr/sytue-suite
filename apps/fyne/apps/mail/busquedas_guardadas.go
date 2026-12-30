// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Búsquedas guardadas, con nombre
//
// El nombre va en su propia clave: `sytue.mail.busquedas` la reescribe entera una versión
// anterior, y lo añadido allí se perdería.

// BusquedaConNombre es una guardada; sin nombre propio, el suyo es la consulta.
type BusquedaConNombre struct{ Consulta, Nombre string }

func nombreDeBusqueda(consulta string, nombres map[string]string) string {
	if n := nombres[consulta]; n != "" {
		return n
	}
	return consulta
}

func (b *Buzon) guardadasConNombre() []BusquedaConNombre {
	nombres := b.nombresDeBusqueda()
	guardadas := b.busquedas().Guardadas
	out := make([]BusquedaConNombre, 0, len(guardadas))
	for _, q := range guardadas {
		out = append(out, BusquedaConNombre{q, nombreDeBusqueda(q, nombres)})
	}
	return out
}

// guardarBusquedas las guarda y pone al día el lateral.
func (b *Buzon) guardarBusquedas(x Busquedas) {
	b.guardarAqui(ClaveBusquedas, x)
	b.P.Menu.Busquedas = b.guardadasConNombre()
	b.P.Refrescar()
}

// guardarNombres deja solo los de consultas que siguen guardadas.
func (b *Buzon) guardarNombres(nombres map[string]string) {
	guardadas := b.busquedas().Guardadas
	limpios := map[string]string{}
	for q, n := range nombres {
		if slices.Contains(guardadas, q) && n != "" && n != q {
			limpios[q] = n
		}
	}
	b.guardarAqui(ClaveNombresDeBusqueda, limpios)
	b.P.Menu.Busquedas = b.guardadasConNombre()
	b.P.Refrescar()
}

// cambiarBusquedas es lo que guarda el panel de opciones: dice que se ha guardado una, y la
// que se quita se puede recuperar.
func (b *Buzon) cambiarBusquedas(x Busquedas) {
	antes := b.busquedas()
	for _, q := range antes.Guardadas {
		if !slices.Contains(x.Guardadas, q) && len(x.Guardadas) < len(antes.Guardadas) {
			b.quitarBusqueda(q)
			return
		}
	}
	b.guardarBusquedas(x)
	if len(x.Guardadas) > 0 && !slices.Contains(antes.Guardadas, x.Guardadas[0]) {
		b.avisar(ui.AvisoExito, "savedSearch.saved", nil)
	}
}

// quitarBusqueda la quita con «Deshacer», que la devuelve a su sitio con su nombre.
func (b *Buzon) quitarBusqueda(consulta string) {
	antes, nombres := b.busquedas(), b.nombresDeBusqueda()
	b.guardarBusquedas(Busquedas{Recientes: antes.Recientes, Guardadas: sin(antes.Guardadas, consulta)})
	b.guardarNombres(nombres)
	b.avisarConDeshacer(b.P.T.T("savedSearch.removed", nil), func() {
		ahora := b.busquedas()
		if !slices.Contains(ahora.Guardadas, consulta) {
			i := min(slices.Index(antes.Guardadas, consulta), len(ahora.Guardadas))
			ahora.Guardadas = slices.Insert(slices.Clone(ahora.Guardadas), i, consulta)
			b.guardarBusquedas(ahora)
		}
		con := b.nombresDeBusqueda()
		con[consulta] = nombres[consulta]
		b.guardarNombres(con)
	})
}

// buscarGuardada la ejecuta. Se deja lo de otra cuenta o un buzón compartido: la búsqueda es
// del buzón propio.
func (b *Buzon) buscarGuardada(consulta string) {
	b.P.CerrarCajon()
	b.dejarAjustes()
	if b.externa != nil || b.compartido != nil {
		if c, hay := b.carpetaDeRol("inbox"); hay {
			b.verCarpeta(c)
		}
	}
	b.P.Bandeja.PonerConsulta(consulta)
	b.P.Refrescar()
}

// renombrarBusqueda es el diálogo con un campo; vacío, vuelve a la consulta.
func (b *Buzon) renombrarBusqueda(consulta string) {
	lienzo := b.P.Lienzo()
	if lienzo == nil {
		return
	}
	t := b.P.T
	ancho := AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width)
	nombre := ui.NuevaEntrada(consulta)
	nombre.Ancho, nombre.Rotulo = ancho, t.T("common.name", nil)
	nombre.PonerTexto(b.nombresDeBusqueda()[consulta])
	var d *ui.Dialogo
	guardar := func() {
		nombres := b.nombresDeBusqueda()
		n := []rune(strings.TrimSpace(nombre.Texto()))
		nombres[consulta] = string(n[:min(len(n), topeNombreBusqueda)])
		b.guardarNombres(nombres)
		d.Cerrar()
	}
	nombre.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		guardar()
		return true
	}
	cuerpo := ui.GrupoCampo(t.T("common.name", nil), false, nombre, consulta, "")
	d = ui.NuevoDialogo(t.T("savedSearch.rename", nil), cuerpo).
		Con(ui.DialogoSM, container.New(ui.PieAcciones{},
			ui.NuevoBoton(t.T("common.cancel", nil), func() { d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD),
			ui.NuevoBoton(t.T("common.save", nil), guardar).Con(ui.Primario, ui.TallaMD)))
	d.RotuloCerrar = t.T("ui.close", nil)
	d.Mostrar(lienzo)
	lienzo.Focus(nombre)
}

// ---- «Ir a…» ----

// destinoIrA es una carpeta, una etiqueta o una búsqueda guardada.
type destinoIrA struct {
	nombre string
	glifo  func(v tema.Variante) *iconos.Dibujo
	ir     func()
}

func (b *Buzon) destinosDeIrA() []destinoIrA {
	var out []destinoIrA
	for _, c := range b.P.Menu.Carpetas {
		out = append(out, destinoIrA{RotuloCarpeta(b.P.T, c.Nombre, c.Rol), func(v tema.Variante) *iconos.Dibujo {
			return Glifo(GlifoCarpeta(c.Rol), TallaGlifoLector, "text-muted", v)
		}, func() { b.ElegirCarpeta(c) }})
	}
	for _, e := range b.P.Menu.Etiquetas {
		out = append(out, destinoIrA{e.Nombre, func(v tema.Variante) *iconos.Dibujo {
			return iconos.TrazoDeRutaRelleno(circulo, puntoMenu, ColorEtiqueta(e.Color, v))
		}, func() { b.ElegirEtiqueta(e) }})
	}
	for _, q := range b.guardadasConNombre() {
		out = append(out, destinoIrA{q.Nombre, func(v tema.Variante) *iconos.Dibujo {
			return iconos.Trazo(iconos.Buscar, TallaGlifoLector, "text-muted", v)
		}, func() { b.buscarGuardada(q.Consulta) }})
	}
	return out
}

// irA es el diálogo abierto.
type irA struct {
	b        *Buzon
	d        *ui.Dialogo
	campo    *ui.Entrada
	todos    []destinoIrA
	visibles []int
	elegido  int
	filas    *fyne.Container
	rueda    *container.Scroll
}

// verIrA abre «Ir a…» (la «g» y la «l», o la lupa del lateral).
func (b *Buzon) verIrA() *irA {
	lienzo := b.P.Lienzo()
	if lienzo == nil {
		return nil
	}
	t := b.P.T
	x := &irA{b: b, todos: b.destinosDeIrA(), filas: container.New(ui.Columna{})}
	x.campo = ui.NuevaEntrada(t.T("goTo.placeholder", nil))
	x.campo.Ancho = AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width)
	x.campo.Rotulo, x.campo.Icono = t.T("goTo.placeholder", nil), iconos.Buscar
	x.campo.AlCambiar(func(string) { x.filtrar() })
	x.campo.AlTeclear = x.tecla
	x.rueda = container.NewVScroll(x.filas)
	// En el teléfono la hoja entera; en la ventana, unas ocho filas.
	alto := float32(20 * tema.Rem)
	if enTelefono(b) {
		alto = max(lienzo.Size().Height-14*tema.Rem, alto)
	}
	x.d = ui.NuevoDialogo(t.T("goTo.title", nil), container.New(ui.Columna{Hueco: tema.Espacio(3)},
		x.campo, container.New(altoFijo(alto), x.rueda))).Con(ui.DialogoSM, nil)
	x.d.RotuloCerrar = t.T("ui.close", nil)
	x.filtrar()
	x.d.Mostrar(lienzo)
	lienzo.Focus(x.campo)
	return x
}

func (x *irA) filtrar() {
	nombres := make([]string, 0, len(x.todos))
	for _, d := range x.todos {
		nombres = append(nombres, d.nombre)
	}
	x.visibles, x.elegido = OrdenarDestinos(nombres, x.campo.Texto()), 0
	x.pintar()
}

func (x *irA) pintar() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	x.filas.Objects = nil
	for n, i := range x.visibles {
		it := ui.NuevoElementoMenu(x.todos[i].nombre, iconos.Ninguno, func() { x.ir(n) })
		it.Glifo, it.TamIcono, it.Actual = x.todos[i].glifo(v), TallaGlifoLector, n == x.elegido
		x.filas.Add(it)
	}
	if len(x.visibles) == 0 {
		x.filas.Add(notaDeMenu(x.b.P.T.T("goTo.empty", nil)))
	}
	x.filas.Refresh()
	// La elegida, a la vista.
	if len(x.visibles) > 0 {
		alto := x.filas.Objects[0].MinSize().Height
		y := float32(x.elegido) * alto
		off, ventana := x.rueda.Offset.Y, x.rueda.Size().Height
		if y < off || ventana <= 0 {
			off = y
		} else if y+alto > off+ventana {
			off = y + alto - ventana
		}
		x.rueda.Offset.Y = off
	}
	x.rueda.Refresh()
}

func (x *irA) tecla(k *fyne.KeyEvent) bool {
	switch k.Name {
	case fyne.KeyDown, fyne.KeyUp:
		if n := len(x.visibles); n > 0 {
			paso := 1
			if k.Name == fyne.KeyUp {
				paso = n - 1
			}
			x.elegido = (x.elegido + paso) % n
			x.pintar()
		}
	case fyne.KeyReturn, fyne.KeyEnter:
		x.ir(x.elegido)
	default:
		return false
	}
	return true
}

func (x *irA) ir(n int) {
	if n >= len(x.visibles) {
		return
	}
	x.d.Cerrar()
	x.todos[x.visibles[n]].ir()
}
