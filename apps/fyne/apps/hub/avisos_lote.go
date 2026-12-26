// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Buscar en la bandeja, elegir varios avisos y plegar los repetidos.

// ResultadoDeLote es cómo ha ido lo último que se marcó en bloque.
type ResultadoDeLote struct{ Hechos, Fallidos int }

// anchoCasillaAviso es la columna de la casilla al elegir: `px-1`, sus 16 y el `gap-3`.
var anchoCasillaAviso = MargenXAviso + ui.LadoEleccion + HuecoAviso

const (
	// sangriaPliegue es el `pl-8` de «4 más como este».
	sangriaPliegue float32 = 8 * 0.25 * tema.Rem
	ladoPliegue    float32 = 14
	// anchoBuscarAvisos es el `max-w-md` del campo.
	anchoBuscarAvisos float32 = 28 * tema.Rem
	// tandaDeAvisos son los que se marcan a la vez: el Hub va de uno en uno, y cien
	// peticiones de golpe son una ráfaga que él mismo puede rechazar. Las de la web.
	tandaDeAvisos = 6
)

// visibles son los avisos que pasan los filtros y tienen todas las palabras de lo escrito.
// Solo de lo cargado, y se dice.
func (a *Avisos) visibles() []api.HubNotification {
	out := Visibles(a.Items, a.SoloSinLeer, a.Producto)
	if strings.TrimSpace(a.Consulta) == "" {
		return out
	}
	return slices.DeleteFunc(out, func(n api.HubNotification) bool {
		p, _ := ProductoDe(n.Source)
		return !CasaConTodo(a.Consulta, ui.TituloAviso(a.T, n), ui.CuerpoAviso(a.T.Locale(), n), p.Nombre, n.OrganizationName)
	})
}

// marcados son los elegidos que se ven: marcar algo que un filtro tapa sería a ciegas.
func (a *Avisos) marcados(visibles []api.HubNotification) []api.HubNotification {
	var out []api.HubNotification
	for _, n := range visibles {
		if a.Elegidos[n.ID] {
			out = append(out, n)
		}
	}
	return out
}

func (a *Avisos) elegir(si bool, avisos ...api.HubNotification) {
	elegidos := map[string]bool{}
	for id := range a.Elegidos {
		elegidos[id] = true
	}
	for _, n := range avisos {
		if si {
			elegidos[n.ID] = true
		} else {
			delete(elegidos, n.ID)
		}
	}
	a.Elegidos = elegidos
	a.Refresh()
}

// olvidarEleccion deja la bandeja como al entrar: sin buscar ni elegir.
func (a *Avisos) olvidarEleccion() {
	a.Consulta, a.Eligiendo, a.Elegidos, a.Lote, a.desplegados = "", false, nil, nil, nil
}

// pliegue es «4 más como este · Sin leer (2)», debajo del más nuevo de los repetidos.
type pliegue struct {
	flecha *iconos.Dibujo
	enlace *ui.Enlace
}

// ponerBusqueda pone al día lo que hay entre los filtros y la lista: el campo con
// «Seleccionar» y, eligiendo, la barra de lo elegido y cómo ha ido lo último.
func (r *avisosRenderer) ponerBusqueda(v tema.Variante, visibles []api.HubNotification) {
	a, t := r.a, r.a.T
	r.busqueda, r.lote, r.resultado = nil, nil, nil
	if r.campo.Texto() != a.Consulta {
		r.campo.PonerTexto(a.Consulta)
	}
	if len(a.Items) == 0 {
		return
	}
	r.elegirB.Texto = t.T("inbox.select", nil)
	if a.Eligiendo {
		r.elegirB.Texto = t.T("inbox.selectDone", nil)
	}
	campo := col(huecoFiltros, tope{
		anchoBuscarAvisos + huecoFiltros + r.elegirB.MinSize().Width,
		barraDeFiltros{controles: []fyne.CanvasObject{r.campo, r.elegirB}, crece: r.campo, base: anchoMinimoCampo},
	})
	if strings.TrimSpace(a.Consulta) != "" {
		campo.hijos = append(campo.hijos, texto(t.T("filter.loadedOnly", nil), tema.TextoXS))
	}
	r.busqueda = campo
	if a.Lote != nil {
		clave, n, tinta := "inbox.marked", a.Lote.Hechos, "text-muted"
		if a.Lote.Fallidos > 0 {
			clave, n, tinta = "inbox.markFailed", a.Lote.Fallidos, "danger-text"
		}
		r.resultado = parrafo{ui.NuevoParrafo(t.T(clave, i18n.Vars{"count": n}), tema.TextoSM, ui.Normal, tinta, v)}
	}
	if a.Eligiendo && len(visibles) > 0 {
		r.lote = r.nuevoLote(v, visibles)
	}
}

// loteDeAvisos es la barra de lo elegido: `flex flex-wrap items-center gap-3 rounded-lg
// border px-3 py-2`. Se queda arriba al desplazar la lista (`sticky top-0`).
type loteDeAvisos struct {
	caja  *ui.Caja
	barra barraDeFiltros
}

func (r *avisosRenderer) nuevoLote(v tema.Variante, visibles []api.HubNotification) *loteDeAvisos {
	a, t := r.a, r.a.T
	marcados := a.marcados(visibles)
	todos := ui.NuevaCasilla(t.T("inbox.selectAll", nil), func(si bool) { a.elegir(si, visibles...) })
	todos.Escalon = tema.TextoSM
	todos.Marcada, todos.Parcial = len(marcados) == len(visibles), len(marcados) > 0 && len(marcados) < len(visibles)
	recuento := ui.Texto(t.T("inbox.selected", i18n.Vars{"count": len(marcados)}), tema.TextoSM, ui.Normal, tema.Color("text-muted", v))
	marcar := func(clave string, leidos bool) *ui.Boton {
		b := ui.NuevoBoton(t.T(clave, nil), func() {
			if a.AlMarcarVarios == nil {
				return
			}
			var ids []string
			for _, n := range marcados {
				ids = append(ids, n.ID)
			}
			a.AlMarcarVarios(ids, leidos)
		}).Con(ui.Secundario, ui.TallaSM)
		if a.Marcando || !slices.ContainsFunc(marcados, func(n api.HubNotification) bool { return n.Read != leidos }) {
			b.Disable()
		}
		return b
	}
	leer := marcar("inbox.markSelectedRead", true)
	leer.Variante = ui.Primario
	return &loteDeAvisos{
		caja: ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), tema.RadioLG),
		barra: barraDeFiltros{
			controles: []fyne.CanvasObject{todos, recuento, leer, marcar("inbox.markSelectedUnread", false)},
			crece:     recuento, base: recuento.MinSize().Width,
		},
	}
}

func (l *loteDeAvisos) alto(ancho float32) float32 {
	return l.barra.alto(ancho-2*(tema.Borde+HuecoAviso)) + 2*(tema.Borde+huecoFiltros)
}

func (l *loteDeAvisos) poner(x, y, ancho float32) {
	ui.MoverCaja(l.caja, fyne.NewPos(x, y), fyne.NewSize(ancho, l.alto(ancho)))
	l.barra.poner(x+tema.Borde+HuecoAviso, y+tema.Borde+huecoFiltros, ancho-2*(tema.Borde+HuecoAviso))
}

func (l *loteDeAvisos) objetos() []fyne.CanvasObject {
	return append(l.caja.Objetos(), l.barra.objetos()...)
}

// colocarBusqueda mide o coloca lo que hay entre los filtros y la lista, y devuelve su
// alto. La barra de lo elegido la pone `pegarLote`, que sabe por dónde va la lista.
func (r *avisosRenderer) colocarBusqueda(x, y, ancho float32, mover bool) float32 {
	desde := y
	if r.busqueda != nil {
		if mover {
			r.busqueda.poner(x, y, ancho)
		}
		y += r.busqueda.alto(ancho) + HuecoBandeja
	}
	if r.lote != nil {
		if mover {
			r.sitioLote = fyne.NewPos(x, y)
		}
		y += r.lote.alto(ancho) + HuecoBarraAvisos
	}
	if r.resultado != nil {
		if mover {
			r.resultado.poner(x, y, ancho)
		}
		y += r.resultado.alto(ancho) + HuecoBarraAvisos
	}
	return y - desde
}

// pegarLote coloca la barra de lo elegido: en su sitio o, si la lista se ha desplazado más
// allá, arriba de lo que se ve, sin pasar del final de la lista.
func (r *avisosRenderer) pegarLote() {
	if r.lote == nil {
		return
	}
	_, ancho := CajaContenido(r.a.Ancho())
	y := max(r.sitioLote.Y, min(r.a.desplazado, r.finLista-r.lote.alto(ancho)))
	r.lote.poner(r.sitioLote.X, y, ancho)
}

// ponerFila añade un aviso a la lista: su fila y, a su lado, el punto y el menú o, si se
// está eligiendo, su casilla.
func (r *avisosRenderer) ponerFila(v tema.Variante, n api.HubNotification, ancho float32, primera bool) {
	a, t := r.a, r.a.T
	puesto := len(r.filas)
	f := r.filaDe(n, ancho-r.sangria())
	var menu *ui.BotonIcono
	var leido *BotonLeido
	var casilla *ui.Eleccion
	if a.Eligiendo {
		// La fila entera es su casilla: ni abre ni marca nada.
		casilla = ui.NuevaCasilla(t.T("inbox.selectOne", i18n.Vars{"title": f.Titulo}), func(si bool) { a.elegir(si, n) })
		casilla.SinEtiqueta, casilla.Marcada = true, a.Elegidos[n.ID]
		f.Elegible, f.AlPulsar = true, func() { a.elegir(!a.Elegidos[n.ID], n) }
	} else {
		menu = r.menuDe(n)
		if !n.Read {
			leido = NuevoBotonLeido(t.T("inbox.markRead", nil), func() {
				if leido.Enfocado() {
					a.enfocarTras, a.enfocarPuesto = n.ID, puesto
				}
				if a.AlMarcarLeido != nil {
					a.AlMarcarLeido(n)
				}
			})
		}
	}
	f.ConMenu = menu != nil
	var div *canvas.Rectangle
	if !primera {
		div = canvas.NewRectangle(tema.Color("border", v)) // `divide-y`
	}
	r.filas, r.ids = append(r.filas, f), append(r.ids, n.ID)
	r.menus, r.leidos, r.casillas = append(r.menus, menu), append(r.leidos, leido), append(r.casillas, casilla)
	r.divFilas, r.pliegues = append(r.divFilas, div), append(r.pliegues, nil)
}

// ponerRepetidos añade un grupo: el más nuevo y, plegados detrás, los demás. Desplegados,
// son avisos normales, cada uno con su menú.
func (r *avisosRenderer) ponerRepetidos(v tema.Variante, g []api.HubNotification, ancho float32, primera bool) {
	r.ponerFila(v, g[0], ancho, primera)
	if len(g) == 1 {
		return
	}
	a, t, resto, id := r.a, r.a.T, g[1:], g[0].ID
	abierto := a.desplegados[id]
	flecha, rotulo := iconos.ChevronAbajo, t.T("inbox.repeated", i18n.Vars{"count": len(resto)})
	if abierto {
		flecha, rotulo = iconos.ChevronArriba, t.T("inbox.repeatedHide", nil)
	} else if n := (&Avisos{Items: resto}).sinLeer(); n > 0 {
		// Sin esto, lo sin leer quedaría escondido detrás de la fila plegada.
		rotulo += " · " + t.T("inbox.unreadFilter", i18n.Vars{"count": n})
	}
	// El enlace es siempre el mismo: al desplegar cambia de nombre y perdería el foco.
	e := r.enlacesPliegue[id]
	if e == nil {
		e = enlace(rotulo, ui.Medio, nil)
		e.Boton, e.Sangria = true, SangriaEnlace
		r.enlacesPliegue[id] = e
	}
	e.Texto, e.Nombre = rotulo, rotulo
	e.AlPulsar = func() { a.desplegados = conClave(a.desplegados, id, !abierto); a.Refresh() }
	r.pliegues[len(r.pliegues)-1] = &pliegue{iconos.Trazo(flecha, ladoPliegue, "primary-text", v), e}
	if abierto {
		for _, n := range resto {
			r.ponerFila(v, n, ancho, false)
		}
	}
}

func (r *avisosRenderer) sangria() float32 {
	if r.a.Eligiendo {
		return anchoCasillaAviso
	}
	return 0
}

// altoFila es lo que ocupa la fila i con lo que lleva debajo.
func (r *avisosRenderer) altoFila(i int, ancho float32) float32 {
	alto := AltoFilaAviso(r.filas[i], ancho-r.sangria())
	if r.pliegues[i] != nil {
		alto += altoPliegue()
	}
	return alto
}

// altoPliegue es el `py-1` con el enlace dentro; con el dedo, 44.
func altoPliegue() float32 {
	return ui.SueloTactil(2*huecoFiltros + tema.TextoSM.Linea)
}

// colocarFila pone la casilla, la fila y su pliegue, y devuelve por dónde sigue la lista.
func (r *avisosRenderer) colocarFila(i int, x, y, ancho float32) float32 {
	f, s := r.filas[i], r.sangria()
	h := AltoFilaAviso(f, ancho-s)
	f.Move(fyne.NewPos(x+s, y))
	f.Resize(fyne.NewSize(anchoFilaAviso(f, ancho-s), h))
	if c := r.casillas[i]; c != nil {
		// Toda la columna es la diana, y el cuadrado queda a la altura del título.
		c.Move(fyne.NewPos(x, y))
		c.Resize(fyne.NewSize(s, 2*MargenYAviso+tema.TextoSM.Linea))
	}
	y += h
	if p := r.pliegues[i]; p != nil {
		alto := altoPliegue()
		p.flecha.Colocar(x+sangriaPliegue, y+(alto-ladoPliegue)/2, ladoPliegue)
		px := x + sangriaPliegue + ladoPliegue + HuecoFilas
		p.enlace.Sangria = (alto - tema.TextoSM.Linea) / 2
		p.enlace.Move(fyne.NewPos(px, y))
		p.enlace.Resize(fyne.NewSize(min(p.enlace.MinSize().Width, x+ancho-px), alto))
		y += alto
	}
	return y
}

// ---- Lo que hace la vista ----

// marcarVarios marca los elegidos. Optimista; lo que el Hub no guarda vuelve a como estaba,
// se queda elegido para probar otra vez y se dice. Los que ya estaban así no se piden.
func (v *Vista) marcarVarios(ids []string, leidos bool) {
	v.enUI(func() {
		a := v.avisos
		if a.Marcando {
			return
		}
		a.Marcando, a.Lote = true, nil
		var cambian []string
		for i, n := range a.Items {
			if n.Read != leidos && slices.Contains(ids, n.ID) {
				a.Items[i].Read = leidos
				cambian = append(cambian, n.ID)
			}
		}
		go v.guardarVarios(ids, cambian, leidos)
	})
}

func (v *Vista) guardarVarios(ids, cambian []string, leidos bool) {
	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()
	marcar := v.buzon.MarkUnread
	if leidos {
		marcar = v.buzon.MarkRead
	}
	errores := make([]error, len(cambian))
	for desde := 0; desde < len(cambian); desde += tandaDeAvisos {
		var tanda sync.WaitGroup
		for i := desde; i < min(desde+tandaDeAvisos, len(cambian)); i++ {
			tanda.Go(func() { errores[i] = marcar(ctx, cambian[i]) })
		}
		tanda.Wait()
	}
	fallidos := map[string]bool{}
	for i, err := range errores {
		if err != nil {
			fallidos[cambian[i]] = true
		}
	}
	v.enUI(func() {
		a := v.avisos
		for i, n := range a.Items {
			if fallidos[n.ID] {
				a.Items[i].Read = !leidos
			}
		}
		a.Marcando = false
		if a.Eligiendo { // si no, ya se ha salido de elegir
			a.Elegidos, a.Lote = fallidos, &ResultadoDeLote{Hechos: len(ids) - len(fallidos), Fallidos: len(fallidos)}
		}
	})
}
