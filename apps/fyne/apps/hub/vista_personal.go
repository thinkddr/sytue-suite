// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"context"
	"net/url"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lo que cada persona ha elegido de la portada y lo que la portada añade a lo suyo: los
// días de «Hoy», el espacio usado y los avisos sin leer de cada app.

// MaxPendientes son los avisos sin leer que se cuentan, el tope del Hub: con más, la
// insignia lleva un «+».
const MaxPendientes = 100

// contable es el Buzon que sabe dar solo lo que falta por leer.
type contable interface {
	NotificationsSinLeer(ctx context.Context, limite int) ([]api.HubNotification, error)
}

var _ contable = (*api.Hub)(nil)

// conectarPersonal conecta los botones de la portada con la Vista.
func (v *Vista) conectarPersonal() {
	l := v.lanzador
	l.AlCambiarAlcance = v.cambiarAlcance
	l.AlUnirse = v.AbrirReunion
	l.AlCopiarEnlace = v.copiarEnlace
	l.AlOrdenar = func(o OrdenDeApps) { v.personal.PonerOrden(o); l.Refresh() }
	l.AlPonerRelojes = func(z []string) { v.personal.PonerRelojes(z); l.Refresh() }
	l.AlPonerRecientes = func(r RecientesMios) { v.personal.PonerRecientes(r); v.avisarHoy() }
	l.AlQuitarReciente = func(h api.HubHit, deshacer func()) {
		a := ui.NuevoAviso(ui.AvisoInfo, v.t.T("recent.removed", i18n.Vars{"title": h.Title}), "")
		a.RotuloAccion, a.AlPulsarAccion, a.Duracion = v.t.T("recent.undo", nil), deshacer, ui.DuracionDeshacer
		v.pilaAvisos.Notificar(a)
	}
}

// ConPersonal es de dónde sale, y a dónde va, lo que la persona elige en este equipo. Lo
// lee RecargarPersonal.
func (v *Vista) ConPersonal(p Personal) *Vista { v.personal = p; return v }

// RecargarPersonal vuelve a leerlo: lo llama quien nota que ha entrado, o salido, otra
// persona. Sin nadie dentro, nada es de nadie y las búsquedas se borran: en un equipo
// compartido no las ve quien entre después.
func (v *Vista) RecargarPersonal() {
	v.enUI(func() {
		p := v.personal
		v.lanzador.Orden, v.lanzador.Relojes, v.lanzador.Mios = p.Orden(), p.Relojes(), p.Recientes()
		if p.Guardado != nil && p.Guardado.Persona() == "" {
			p.OlvidarBusquedas()
			// Ni lo que estuviera en pantalla: el término y sus resultados son de quien salió.
			v.olvidarBusqueda()
			v.buscar.App, v.buscar.Periodo = "", ""
			v.actividad.Texto, v.actividad.Periodo = "", ""
		}
		v.buscar.Recientes = p.Busquedas()
	})
}

// ConApex es el dominio de la suite, si no es el de producción.
func (v *Vista) ConApex(apex string) *Vista {
	v.apex, v.lanzador.Apex, v.bienv.Apex = apex, apex, apex
	return v
}

// ConCuota es de dónde sale el espacio usado (api.Drive.Quota).
func (v *Vista) ConCuota(f func(context.Context) (api.DriveQuota, error)) *Vista {
	v.cuota = f
	return v
}

// cargarCuota pide el espacio usado. Si Drive no contesta, no hay tarjeta: es un dato de
// más, no algo que se haya pedido.
func (v *Vista) cargarCuota() {
	if v.cuota == nil {
		return
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelar()
	q, err := v.cuota(ctx)
	v.enUI(func() {
		v.lanzador.Cuota = nil
		if err == nil {
			v.lanzador.Cuota = &q
		}
	})
}

// RecargarPendientes vuelve a contar los avisos sin leer de cada app: lo llama la barra
// cuando su canal en directo dice que el número ha cambiado, así que no hay sondeo.
func (v *Vista) RecargarPendientes() { go v.cargarPendientes() }

func (v *Vista) cargarPendientes() {
	c, ok := v.buzon.(contable)
	if !ok {
		return
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelar()
	avisos, err := c.NotificationsSinLeer(ctx, MaxPendientes)
	if err != nil {
		return // se queda la cuenta que hubiera
	}
	v.enUI(func() {
		v.lanzador.AvisosPorApp = SinLeerPorProducto(avisos)
		v.lanzador.HayMasAvisos = len(avisos) >= MaxPendientes
	})
}

// cambiarAlcance enseña la agenda de hoy, de mañana o de la semana.
func (v *Vista) cambiarAlcance(a api.AlcanceDeAgenda) {
	v.enUI(func() {
		v.lanzador.Alcance = a
		v.lanzador.Agenda.Eventos, v.lanzador.Agenda.Estado = nil, Cargando
		go v.pedirAgenda(false)
	})
}

// copiarEnlace deja en el portapapeles la dirección de un elemento.
func (v *Vista) copiarEnlace(direccion string) {
	if u := direccionEntera(v.apex, direccion); u != "" {
		v.copiar(u, "recent.linkCopied")
	}
}

// direccionEntera es la de un resultado del Hub con su host: puede venir solo la ruta, que
// es de la portada (`new URL(url, location.href)`). Vacía si no es una página.
func direccionEntera(apex, direccion string) string {
	base, err := url.Parse(api.AppURL(apex, "one", "", "") + "/")
	if err != nil {
		return ""
	}
	u, err := base.Parse(direccion)
	if err != nil || direccion == "" || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return ""
	}
	return u.String()
}

// Minuto pone la hora: lo llama quien monta la ventana, una vez por minuto. La portada
// lleva una cuenta atrás y relojes; al cambiar de día, la agenda de ayer ya no vale.
func (v *Vista) Minuto(ahora time.Time) {
	fyne.Do(func() {
		v.mu.Lock()
		defer v.mu.Unlock()
		otroDia := ahora.Format(time.DateOnly) != v.ahora.Format(time.DateOnly)
		v.ahora, v.lanzador.Ahora, v.actividad.Ahora = ahora, ahora, ahora
		if otroDia {
			go v.cargarAgenda()
			v.actividad.Refresh()
		}
		if v.destino == AInicio {
			v.lanzador.Refresh()
		}
	})
}

// ---- La búsqueda ----

// buscadorConFiltro es el Federado que sabe acotar.
type buscadorConFiltro interface {
	SearchCon(ctx context.Context, texto string, f api.HubFiltro, limite, desde int) (api.HubBusqueda, error)
}

var _ buscadorConFiltro = (*api.Hub)(nil)

// filtro es el que hay puesto. El periodo cuenta desde AHORA y no desde la hora de la
// ventana.
func (b *Buscar) filtro() api.HubFiltro {
	f := api.HubFiltro{Desde: b.Periodo.Desde(time.Now())}
	if b.App != "" {
		f.Origenes = []string{b.App}
	}
	return f
}

func (v *Vista) pedirBusqueda(ctx context.Context, termino string, f api.HubFiltro, desde int) (api.HubBusqueda, error) {
	if c, ok := v.hub.(buscadorConFiltro); ok {
		return c.SearchCon(ctx, termino, f, PorPaginaBusqueda, desde)
	}
	return v.hub.SearchDesde(ctx, termino, PorPaginaBusqueda, desde)
}

// pedirEntendiendo es la primera página: si lo escrito no encuentra nada, el Hub prueba a
// entender la frase (api.BuscarEntendiendo). Un Hub que no sabe acotar tampoco entiende.
func (v *Vista) pedirEntendiendo(ctx context.Context, termino string, f api.HubFiltro, literal bool, alEntender func()) (api.HubBusqueda, error) {
	if _, sabe := v.hub.(buscadorConFiltro); literal || !sabe {
		return v.pedirBusqueda(ctx, termino, f, 0)
	}
	return api.BuscarEntendiendo(termino, f, func(f api.HubFiltro) (api.HubBusqueda, error) {
		return v.pedirBusqueda(ctx, termino, f, 0)
	}, alEntender)
}

// conectarBusqueda conecta los filtros, las búsquedas recientes y «Copiar enlace».
func (v *Vista) conectarBusqueda() {
	b := v.buscar
	b.AlFiltro = func(app string, p Periodo) {
		v.mu.Lock()
		defer v.mu.Unlock()
		b.App, b.Periodo = app, p
		b.Refresh()
	}
	b.AlPonerRecientes = func(lista []string) {
		v.mu.Lock()
		defer v.mu.Unlock()
		v.ponerBusquedas(lista)
		b.Refresh()
	}
	b.AlLiteral = func() {
		v.mu.Lock()
		termino := b.Termino
		v.literalDe = termino
		v.mu.Unlock()
		b.AlBuscar(termino)
	}
	b.AlCopiarEnlace = v.copiarEnlace
	v.actividad.AlCopiarEnlace = v.copiarEnlace
}

// ponerBusquedas guarda las búsquedas recientes. Con v.mu.
func (v *Vista) ponerBusquedas(lista []string) {
	v.personal.PonerBusquedas(lista)
	v.buscar.Recientes = v.personal.Busquedas()
}

// olvidarBusqueda deja la pantalla sin consulta. Con v.mu.
func (v *Vista) olvidarBusqueda() {
	b := v.buscar
	b.Termino, b.Items, b.Fallidos, b.Estado = "", nil, nil, Listo
	b.HayMas, b.Paginas, b.SinNovedad = false, 0, false
	b.Entendiendo, b.Entendido, v.literalDe = false, nil, ""
	v.generacionBusqueda++
	v.cargandoMasBusqueda = false
}

// prepararBusqueda ofrece, al entrar, los productos que se pueden usar.
func (v *Vista) prepararBusqueda() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.buscar.Apps = nil
	for _, k := range AppsBuscables {
		if v.lanzador.tiene(k) {
			v.buscar.Apps = append(v.buscar.Apps, k)
		}
	}
	v.buscar.Refresh()
}
