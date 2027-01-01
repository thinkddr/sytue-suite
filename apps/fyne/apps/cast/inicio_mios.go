// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"maps"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lo de Inicio que es de cada persona: «Seguir viendo», «Ver después», ordenar y filtrar
// «Mis vídeos», y elegir varios para cambiarlos o borrarlos de una vez.

// deCadaFila son las tarjetas de «Seguir viendo» y «Ver después» antes de «Mostrar más».
const deCadaFila = 8

// barraMios es la barra de «Mis vídeos»: el orden, los dos filtros y «Seleccionar».
type barraMios struct {
	Filtro FiltroMios
	// Estados son los que hay en la lista: filtrar por uno que no está no enseña nada.
	Estados []string
	// SinVisibilidad: no hay a quién enseñar nada (la edición local).
	SinVisibilidad bool

	AlFiltrar func(FiltroMios)
	AlElegir  func()
}

func (b barraMios) objeto(v Vista) fyne.CanvasObject {
	selector := func(rotulo, elegido string, valores []string, texto func(string) string, poner func(*FiltroMios, string)) fyne.CanvasObject {
		textos := make([]string, len(valores))
		for i, x := range valores {
			textos[i] = texto(x)
		}
		s := ui.NuevoSelector(textos, func(i int) {
			f := b.Filtro
			poner(&f, valores[i])
			b.AlFiltrar(f)
		}).Con(tallaCampo())
		s.Elegida, s.Rotulo = max(slices.Index(valores, elegido), 0), v.Traduce(rotulo)
		return s
	}
	hijos := []fyne.CanvasObject{
		selector("sort.label", b.Filtro.Orden, []string{ordenRecientes, ordenAntiguos, ordenTitulo, ordenVistas, ordenDuracion},
			func(x string) string { return v.Traduce("sort." + x) }, func(f *FiltroMios, x string) { f.Orden = x }),
	}
	if len(b.Estados) > 1 || b.Filtro.Estado != "" {
		hijos = append(hijos, selector("filter.status", b.Filtro.Estado, append([]string{""}, b.Estados...), func(x string) string {
			if x == "" {
				return v.Traduce("filter.anyStatus")
			}
			return v.Traduce(claveEstado(x))
		}, func(f *FiltroMios, x string) { f.Estado = x }))
	}
	if !b.SinVisibilidad {
		hijos = append(hijos, selector("visibility.label", b.Filtro.Visibilidad, append([]string{""}, api.CastVisibilidades...), func(x string) string {
			if x == "" {
				return v.Traduce("filter.anyVisibility")
			}
			return v.Traduce(claveVisibilidad(x))
		}, func(f *FiltroMios, x string) { f.Visibilidad = x }))
	}
	izquierda := len(hijos)
	if b.AlElegir != nil {
		hijos = append(hijos, ui.NuevoBoton(v.Traduce("select.start"), b.AlElegir).Con(ui.Secundario, ui.TallaSM))
	}
	if v.Ventana > 0 && v.Ventana < ui.CorteSM {
		return container.New(filtrosEnMovil{selectores: izquierda}, hijos...)
	}
	return container.New(ui.FilaAuto{Hueco: HuecoFila, Derecha: izquierda, Partir: true, SaltoFila: HuecoFila}, hijos...)
}

// filtrosEnMovil es la barra en el teléfono: los selectores se reparten cada fila desde 9rem
// (`max-sm:flex-[1_1_9rem]`) y el botón lleva su ancho. A 360, dos y dos, a sangre.
type filtrosEnMovil struct{ selectores int }

// filas devuelve lo que mide cada hijo, repartido, y cuántos van en cada fila.
func (f filtrosEnMovil) filas(objs []fyne.CanvasObject, ancho float32) (anchos []float32, filas []int) {
	desde, usado := 0, float32(0)
	cerrar := func(hasta int) {
		if elasticos := min(hasta, f.selectores) - desde; elasticos > 0 {
			for i := desde; i < desde+elasticos; i++ {
				anchos[i] += max(ancho-usado, 0) / float32(elasticos)
			}
		}
		filas, desde, usado = append(filas, hasta-desde), hasta, 0
	}
	for i, o := range objs {
		w := float32(9 * tema.Rem)
		if i >= f.selectores {
			w = o.MinSize().Width
		}
		if i > desde && usado+HuecoFila+w > ancho {
			cerrar(i)
		}
		if i > desde {
			usado += HuecoFila
		}
		usado += w
		anchos = append(anchos, w)
	}
	cerrar(len(objs))
	return anchos, filas
}

func (f filtrosEnMovil) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(9*tema.Rem, f.fila(objs))
}

// fila es el alto de una: el del hijo más alto.
func (filtrosEnMovil) fila(objs []fyne.CanvasObject) float32 {
	alto := float32(0)
	for _, o := range objs {
		alto = max(alto, o.MinSize().Height)
	}
	return alto
}

// AltoCon es el de todas las filas a ese ancho.
func (f filtrosEnMovil) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	_, filas := f.filas(objs, ancho)
	return float32(len(filas))*(f.fila(objs)+HuecoFila) - HuecoFila
}

func (f filtrosEnMovil) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	anchos, filas := f.filas(objs, t.Width)
	alto, y, i := f.fila(objs), float32(0), 0
	for _, n := range filas {
		x := float32(0)
		for ; n > 0; n-- {
			h := objs[i].MinSize().Height
			objs[i].Move(fyne.NewPos(x, y+(alto-h)/2))
			objs[i].Resize(fyne.NewSize(anchos[i], h))
			x += anchos[i] + HuecoFila
			i++
		}
		y += alto + HuecoFila
	}
}

// seccionMios es la sección «Mis vídeos»: su barra y su rejilla, o por qué no sale ninguno.
func seccionMios(v Vista, d Inicio) []ui.Bloque {
	var bloques []ui.Bloque
	if d.Barra != nil {
		bloques = append(bloques, ui.Bloque{Obj: d.Barra.objeto(v), Margen: HuecoTitulo})
		if d.Barra.Filtro.Activo() && d.HayMas {
			bloques = append(bloques, ui.Bloque{Obj: Parrafo(v, v.Traduce("filter.partial"), tema.TextoXS, ui.Normal, "text-muted"), Margen: HuecoTitulo})
		}
	}
	videos := d.Mios
	if d.Barra != nil {
		videos = OrdenarVideos(d.Mios, d.Barra.Filtro, v.T.Locale())
	}
	if len(videos) == 0 {
		quitar := ui.NuevoBoton(v.Traduce("filter.clear"), func() { d.Barra.AlFiltrar(FiltroMios{}) }).Con(ui.Secundario, ui.TallaSM)
		bloques = append(bloques, ui.Bloque{Obj: VacioIlustrado(v, iconos.VacioBusqueda, v.Traduce("filter.noMatch"), "", quitar), Margen: HuecoSeccion})
	} else {
		bloques = append(bloques, ui.Bloque{Obj: Tarjetas(v, videos, true, d.AlAbrir, func(t *Tarjeta) {
			if d.AlMarcar == nil {
				if d.AlMantener != nil {
					t.AlMantener = func() { d.AlMantener(t.Video.ID) }
				}
				return
			}
			t.Eligiendo, t.Elegida = true, d.Elegidos[t.Video.ID]
			t.AlPulsar = func() { d.AlMarcar(t.Video.ID) }
		}), Margen: HuecoSeccion})
	}
	if d.HayMas {
		bloques[len(bloques)-1].Margen = tema.Espacio(4)
		bloques = append(bloques, ui.Bloque{Obj: botonMasCon(v, "home.more", d.CargandoMas, d.AlMas), Margen: HuecoSeccion})
	}
	return bloques
}

// ---- En la app ----

// pedirMiosDeAqui pide las fichas de lo que este dispositivo recuerda (solo guarda los
// ids). Un vídeo borrado, o que ya no se puede ver, se olvida sin decir nada; sin red, la
// fila simplemente no sale. Las que ya se tienen no se vuelven a pedir.
func (a *App) pedirMiosDeAqui() {
	if a.cli == nil || !a.dentro() {
		return
	}
	ids := a.despues()
	if e := a.misPuntos().Empezados(time.Now()); len(e) > 0 {
		ids = append(slices.Clone(e[:min(len(e), deCadaFila)]), ids...)
	}
	ids = slices.DeleteFunc(ids, func(id string) bool { _, hay := a.ini.fichas[id]; return hay })
	if len(ids) == 0 {
		return
	}
	gen := a.gen
	a.lanzar(func() {
		c, fin := ctx()
		defer fin()
		fichas := map[string]api.CastVideo{}
		var fuera []string
		for _, id := range ids {
			vid, err := a.cli.Video(c, id)
			switch {
			case err == nil:
				fichas[id] = vid
			case sinAcceso(err):
				fuera = append(fuera, id)
			}
		}
		a.hilo(gen, func() {
			for _, id := range fuera {
				a.olvidar(id)
			}
			if a.ini.fichas == nil {
				a.ini.fichas = map[string]api.CastVideo{}
			}
			maps.Copy(a.ini.fichas, fichas)
			a.recordarPosters(slices.Collect(maps.Values(fichas)))
			a.pintar()
		})
	})
}

// olvidar quita un vídeo de todo lo que este dispositivo recuerda de quien está dentro,
// menos sus notas: son suyas, y un permiso que se quita puede volver.
func (a *App) olvidar(id string) {
	a.olvidarPunto(id)
	if cola := a.despues(); slices.Contains(cola, id) {
		a.guardarEn(claveDespues, sinID(cola, id))
	}
}

// olvidarPunto es «Quitar de Seguir viendo».
func (a *App) olvidarPunto(id string) {
	yo := a.persona()
	p := a.misPuntos()
	if _, hay := p[id]; !hay || yo == "" {
		return
	}
	nuevos := maps.Clone(p)
	delete(nuevos, id)
	a.puntos = nuevos
	GuardarPuntos(yo, nuevos)
}

// fichasDe son las que ya han llegado de esos vídeos y se pueden ver, en ese orden.
func (a *App) fichasDe(ids []string) []api.CastVideo {
	var out []api.CastVideo
	for _, id := range ids {
		if vid, hay := a.ini.fichas[id]; hay && vid.Status == api.CastStatusReady {
			out = append(out, vid)
		}
	}
	return out
}

// completarInicio pone en los datos de la pantalla lo de este dispositivo y la barra.
func (a *App) completarInicio(d *Inicio) {
	empezados := a.misPuntos().Empezados(time.Now())
	d.Continuar = a.fichasDe(empezados[:min(len(empezados), deCadaFila)])
	d.AlOlvidar = func(id string) { a.olvidarPunto(id); a.pintar() }
	d.Despues = a.fichasDe(a.despues())
	if len(d.Despues) > deCadaFila && !a.ini.despuesEntero {
		d.Despues = d.Despues[:deCadaFila]
		d.AlVerDespues = func() { a.ini.despuesEntero = true; a.pintar() }
	}
	if len(d.Mios) == 0 {
		return
	}
	estados := map[string]bool{}
	for _, x := range d.Mios {
		estados[x.Status] = true
	}
	d.Barra = &barraMios{
		Filtro: a.ini.filtro, Estados: slices.Sorted(maps.Keys(estados)), SinVisibilidad: a.cli == nil || a.cli.UsesPrivateData(),
		AlFiltrar: func(f FiltroMios) { a.ini.filtro = f; a.pintar() },
	}
	if a.ini.elegidos != nil {
		d.Elegidos, d.AlMarcar = a.ini.elegidos, a.marcar
	} else {
		d.Barra.AlElegir = func() { a.ini.elegidos = map[string]bool{}; a.pintar() }
		d.AlMantener = a.empezarElegir
	}
}

// ---- Elegir varios ----

func (a *App) empezarElegir(id string) {
	if a.ini.lote {
		return
	}
	if a.ini.elegidos != nil {
		a.marcar(id)
		return
	}
	a.ini.elegidos = map[string]bool{id: true}
	a.pintar()
}

func (a *App) marcar(id string) {
	if a.ini.elegidos == nil || a.ini.lote {
		return
	}
	if a.ini.elegidos[id] {
		delete(a.ini.elegidos, id)
	} else {
		a.ini.elegidos[id] = true
	}
	a.pintar()
}

func (a *App) dejarDeElegir() {
	if a.ini.lote {
		return
	}
	a.ini.elegidos = nil
	a.pintar()
}

// losElegidos son los marcados de entre los que se ven: lo que un filtro ha escondido no
// se cambia ni se borra.
func (a *App) losElegidos() []api.CastVideo {
	return slices.DeleteFunc(a.miosVisibles(), func(x api.CastVideo) bool { return !a.ini.elegidos[x.ID] })
}

func (a *App) miosVisibles() []api.CastVideo {
	return OrdenarVideos(a.ini.d.Mios, a.ini.filtro, a.v.T.Locale())
}

// barraDeLote es la franja de arriba mientras se eligen vídeos; nil si no se eligen.
func (a *App) barraDeLote() fyne.CanvasObject {
	if a.ruta != RutaInicio || a.ini.elegidos == nil || !a.dentro() {
		return nil
	}
	elegidos := a.losElegidos()
	recuento := a.v.Traduce("select.count", i18n.Vars{"count": len(elegidos)})
	if a.ini.lote {
		recuento = i18n.FormatNumber(a.v.T.Locale(), float64(a.ini.hechos)) + " / " + i18n.FormatNumber(a.v.T.Locale(), float64(a.ini.deLote))
	}
	todos := ui.NuevoBoton(a.v.Traduce("select.all"), func() {
		for _, x := range a.miosVisibles() {
			a.ini.elegidos[x.ID] = true
		}
		a.pintar()
	}).Con(ui.Fantasma, ui.TallaSM)
	todos.Inerte = a.ini.lote || len(elegidos) == len(a.miosVisibles())
	acciones := []*ui.Boton{todos}
	if a.cli != nil && !a.cli.UsesPrivateData() {
		ver := ui.NuevoBoton(a.v.Traduce("visibility.label"), func() { a.pedirVisibilidadDeLote(a.losElegidos()) }).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Ojo, iconos.TallaSM)
		ver.Inerte = a.ini.lote || len(elegidos) == 0
		acciones = append(acciones, ver)
	}
	borrables := slices.DeleteFunc(slices.Clone(elegidos), func(x api.CastVideo) bool { return !x.Can.Delete })
	borrar := ui.NuevoBoton(a.v.Traduce("comments.delete"), func() { a.confirmarBorradoDeLote(borrables) }).Con(ui.Peligro, ui.TallaSM).ConIcono(iconos.Papelera, iconos.TallaSM)
	borrar.Inerte = a.ini.lote || len(borrables) == 0
	acciones = append(acciones, borrar)
	return ui.NuevaBarraDeLote(recuento, a.v.Traduce("ui.bulk.region"), a.v.Traduce("ui.bulk.clear"), acciones, a.dejarDeElegir).ConNumero(len(elegidos))
}

// pedirVisibilidadDeLote pregunta quién podrá verlos; enseñarlos a cualquiera pregunta
// otra vez, con cuántos son.
func (a *App) pedirVisibilidadDeLote(videos []api.CastVideo) {
	if len(videos) == 0 || a.w == nil {
		return
	}
	elegida := api.CastOrg
	var d *ui.Dialogo
	cuerpo := func() fyne.CanvasObject { return nil }
	cuerpo = func() fyne.CanvasObject {
		return ui.AlAncho(anchoDialogo(a), SelectorVisibilidad(a.v, "", elegida, func(vis string) {
			elegida = vis
			d.CambiarCuerpo(cuerpo())
		}))
	}
	cancelar := ui.NuevoBoton(a.v.Traduce("ui.cancel"), func() { d.Cerrar() }).Con(ui.Secundario, ui.TallaMD)
	guardar := ui.NuevoBoton(a.v.Traduce("ui.save"), func() {
		d.Cerrar()
		a.ponerVisibilidadDeLote(videos, elegida)
	}).Con(ui.Primario, ui.TallaMD)
	d = ui.NuevoDialogo(a.v.Traduce("select.count", i18n.Vars{"count": len(videos)}), cuerpo()).Con(ui.DialogoMD, Fila(cancelar, guardar))
	d.RotuloCerrar = a.v.Traduce("ui.close")
	d.AlCerrar = func() { d.Cerrar() }
	d.Mostrar(a.w.Canvas())
}

func (a *App) ponerVisibilidadDeLote(videos []api.CastVideo, vis string) {
	hacer := func() {
		a.porLote(videos, "select.changed", func(x api.CastVideo) error {
			c, fin := ctx()
			defer fin()
			_, err := a.cli.Update(c, x.ID, api.CastChanges{Visibility: &vis})
			return err
		})
	}
	if vis != api.CastPublic && vis != api.CastUnlisted {
		hacer()
		return
	}
	clave := claveVisibilidad(vis)
	a.preguntar(a.v.Traduce("visibility.label"),
		a.v.Traduce("select.count", i18n.Vars{"count": len(videos)})+". "+a.v.Traduce(clave)+": "+a.v.Traduce(clave+".description"),
		a.v.Traduce("ui.save"), false, hacer)
}

// confirmarBorradoDeLote dice cuántos son y que no se recuperan.
func (a *App) confirmarBorradoDeLote(videos []api.CastVideo) {
	if len(videos) == 0 {
		return
	}
	a.confirmar(a.v.Traduce("select.deleteTitle", i18n.Vars{"count": len(videos)}), a.v.Traduce("select.deleteDescription"), a.v.Traduce("comments.delete"), func() {
		a.porLote(videos, "select.deleted", func(x api.CastVideo) error {
			c, fin := ctx()
			defer fin()
			err := a.cli.Delete(c, x.ID)
			if sinAcceso(err) {
				return nil // ya no estaba, que es lo que se pedía
			}
			return err
		})
	})
}

// porLote hace `cada` con los vídeos, de uno en uno, y al acabar dice cuántos han ido bien
// y CUÁLES no: esos se quedan marcados para volver a probar.
func (a *App) porLote(videos []api.CastVideo, clave string, cada func(api.CastVideo) error) {
	if a.cli == nil || a.ini.lote || len(videos) == 0 {
		return
	}
	a.ini.lote, a.ini.hechos, a.ini.deLote = true, 0, len(videos)
	a.pintar()
	a.lanzar(func() {
		var faltan []api.CastVideo
		for _, x := range videos {
			if err := cada(x); err != nil {
				faltan = append(faltan, x)
			}
			a.enLaInterfaz(func() { a.ini.hechos++; a.pintarSiInicio() })
		}
		// Aunque se haya cambiado de pantalla: lo que se pidió está hecho, y hay que decirlo.
		a.enLaInterfaz(func() {
			a.ini.lote, a.ini.elegidos = false, nil
			if bien := len(videos) - len(faltan); bien > 0 {
				a.avisar(ui.AvisoExito, a.v.Traduce(clave, i18n.Vars{"count": bien}))
			}
			if len(faltan) > 0 {
				a.ini.elegidos = map[string]bool{}
				titulos := make([]string, len(faltan))
				for i, x := range faltan {
					a.ini.elegidos[x.ID], titulos[i] = true, x.Title
				}
				a.avisos.Notificar(ui.NuevoAviso(ui.AvisoPeligro, a.v.Traduce("select.failed", i18n.Vars{"count": len(faltan)}), strings.Join(titulos, ", ")))
			}
			a.ini.fichas = nil // las de «Seguir viendo» y «Ver después» pueden ser estos
			if a.ruta == RutaInicio {
				a.pedirInicio()
				a.pedirMiosDeAqui()
			}
			a.pintarSiInicio()
		})
	})
}

func (a *App) pintarSiInicio() {
	if a.ruta == RutaInicio {
		a.pintar()
	}
}

// bandaArriba deja una barra fija encima de lo que se desplaza.
type bandaArriba struct{}

func (bandaArriba) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (bandaArriba) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	alto := ui.AltoA(objs[0], t.Width)
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(t.Width, alto))
	objs[1].Move(fyne.NewPos(0, alto))
	objs[1].Resize(fyne.NewSize(t.Width, max(t.Height-alto, 0)))
}
