// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fmt"
	"image/color"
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
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// AnchoBuscador es el `sm:w-64` del buscador por nombre.
const AnchoBuscador = 64 * 0.25 * tema.Rem

// nuevoBuscador es el buscador de la galería: el `Input` de la casa en su talla `md`,
// con la lupa delante (`leadingIcon`). Era un campo `sm` sin icono, 28 px al lado de
// botones de 32.
func nuevoBuscador(v Vista, texto string) *ui.Entrada {
	e := ui.NuevoBuscador(v.Traduce("gallery.search"))
	e.PonerTexto(texto)
	return e
}

// ---- Datos de las pantallas ----

// GrupoMes es un grupo de la línea de tiempo (`agrupar()` de lib/agrupar.ts) —un mes o,
// si se elige en «Vista», un día o un año—: su rótulo, sus fotos y cuántas van por fecha
// de SUBIDA y no por EXIF.
type GrupoMes struct {
	Titulo      string
	Fotos       []api.Photo
	Aproximadas int
	// Cuantas son las que tiene el grupo entero; 0, no se sabe y no se dice.
	Cuantas int
}

// corteDeGrupo es la parte de la fecha por la que se parte la línea.
func corteDeGrupo(por string) string {
	switch por {
	case AgruparDia:
		return time.DateOnly
	case AgruparAnyo:
		return "2006"
	}
	return "2006-01"
}

// Agrupar junta las fotos por día, mes o año, en el orden en que llegan. Se parte por la
// fecha y no por el rótulo, que lo formatea el idioma.
func Agrupar(fotos []api.Photo, por string, t *i18n.Translator) []GrupoMes {
	corte, rotulo := corteDeGrupo(por), i18n.FormatMonthYear
	switch por {
	case AgruparDia:
		rotulo = i18n.FormatDateLong
	case AgruparAnyo:
		rotulo = func(_ i18n.Locale, f time.Time) string { return f.Format("2006") }
	}
	var grupos []GrupoMes
	clave := ""
	for _, f := range fotos {
		k := f.TakenAt.Format(corte)
		if k != clave {
			clave = k
			grupos = append(grupos, GrupoMes{Titulo: rotulo(t.Locale(), f.TakenAt)})
		}
		g := &grupos[len(grupos)-1]
		g.Fotos = append(g.Fotos, f)
		if !f.TakenFromEXIF {
			g.Aproximadas++
		}
	}
	return grupos
}

// Galeria son los datos de la línea de tiempo y de «Favoritas», que en la web son LA
// MISMA vista con un filtro y no dos pantallas.
type Galeria struct {
	Grupos []GrupoMes
	// Arrastrando es que hay ficheros arrastrándose por encima de la ventana: el aviso
	// pasa a «Suelta para añadir» (`arrastrando` en la web).
	Arrastrando bool
	// Buscador es el campo de búsqueda. Vive FUERA de la pantalla porque la pantalla se
	// rehace al llegar cada página y lo escrito no se puede perder a media palabra.
	// nil: se crea uno con Busqueda dentro (lo que hacen los guardianes).
	Buscador *ui.Entrada
	// Busqueda es lo escrito en el buscador por nombre.
	Busqueda string
	// SoloFavoritas es el filtro: cambia la pestaña activa y los textos del vacío.
	SoloFavoritas bool
	// Anyos son los años con fotos, Desde la fecha a la que se saltó («AAAA», «AAAA-MM» o
	// «AAAA-MM-DD»; "", «Recientes») y AlSaltar lo que hace elegir otra.
	Anyos    []api.TimelineYear
	Desde    string
	AlSaltar func(desde string)
	// Ver es el tamaño y la agrupación elegidos en el menú «Vista», y AlVer cambia uno;
	// nil, no se ofrece.
	Ver   ComoSeVe
	AlVer func(cambio func(*ComoSeVe))
	// EnSeleccion es el modo selección; Seleccion, lo marcado.
	EnSeleccion bool
	Seleccion   map[string]bool
	Lote        Lote
	// Aviso es el `role="status"` de la subida y de las acciones en lote, y Error el
	// `role="alert"` que la web pone encima de la cuadrícula.
	Aviso, Error string
	// Subida es la subida en marcha; nil, ninguna.
	Subida *ProgresoSubida
	// Recuerdos es la sección «Tal día como hoy», ya montada; nil, no hay.
	Recuerdos fyne.CanvasObject
	// Cifradas es la sección de la galería cifrada (ADR 0086), ya montada; nil, no hay.
	// Va también con la galería del servidor vacía.
	Cifradas fyne.CanvasObject
	// Cargando pinta la rueda del centinela del final: se está pidiendo una página.
	Cargando bool
	// Subiendo inertiza «Añadir fotos» mientras dura una subida.
	Subiendo bool
	// AlCopia abre el diálogo de la copia de seguridad (la nube de la barra); nil, este
	// dispositivo no tiene galería del sistema y no se ofrece. Copiando la marca en curso.
	AlCopia  func()
	Copiando bool
	// Exportar es una acción más de la barra, de fantasma tras la copia; nil, no hay.
	Exportar *AccionExtra
	// Importar es otra acción de la barra, de fantasma delante de Exportar; nil, no hay.
	Importar *AccionExtra
	// Ampliar ofrece «Buscar también con otras palabras»: solo cuando la búsqueda literal
	// no encontró NADA, y Ampliando lo inertiza mientras Sytue AI contesta.
	Ampliar, Ampliando bool
	AlAmpliar          func()
	// SinResultados es lo buscado cuando no encontró nada: la galería enseña
	// «Ninguna foto coincide con…» con «Borrar búsqueda». "", no toca.
	SinResultados    string
	AlBorrarBusqueda func()

	AlAbrir    func(api.Photo)
	AlAlternar func(api.Photo)
	// AlMantener es mantener pulsada una tesela fuera del modo selección: entra en él
	// con esa foto marcada. Nil, el gesto no hace nada (los álbumes, «parecidas»).
	AlMantener  func(api.Photo)
	AlFavorita  func(api.Photo)
	AlIr        func(Seccion)
	AlAnyadir   func()
	AlComoEstas func()
	AlBuscar    func(string)
	// AlSeleccionar entra en el modo selección y AlSalir sale.
	AlSeleccionar, AlSalir func()
	AlAlternarMes          func([]api.Photo)
	// AlMes y AlBarra reciben la cabecera de cada mes (con su rejilla) y la barra de
	// selección tal y como quedan en la pantalla: la app las necesita para pegarlas
	// arriba al desplazarse (`sticky`).
	AlMes   func(cabecera, rejilla fyne.CanvasObject, g GrupoMes)
	AlBarra func(barra fyne.CanvasObject)
	// Afuera es el desplazador de la página: se lleva lo vertical que empieza encima de
	// la barra de selección cuando esta se desplaza de lado (en el teléfono).
	Afuera func() fyne.Scrollable
}

// AltoCentinela es el `h-16` del `<div ref={centinela}>` del final, donde gira la rueda
// mientras llega la página siguiente.
const AltoCentinela = 16 * 0.25 * tema.Rem

// PantallaGaleria monta la línea de tiempo (o «Favoritas»).
func PantallaGaleria(v Vista, d Galeria) *fyne.Container {
	activa := SecFotos
	if d.SoloFavoritas {
		activa = SecFavoritas
	}
	hayFotos := len(d.Grupos) > 0

	bloques := cabeceraGaleria(v, d, activa, hayFotos)
	if d.EnSeleccion {
		barra := barraSeleccion(v, d)
		if d.AlBarra != nil {
			d.AlBarra(barra)
		}
		bloques = append(bloques, ui.Bloque{Obj: barra, Margen: SeparacionBloque})
	}
	// Solo mirando la línea entera: con una búsqueda o una selección en marcha, saltar
	// de año descolocaría lo que se está haciendo.
	if d.Busqueda == "" && !d.EnSeleccion {
		if b := BarraDeAnyos(v, d.Anyos, d.Desde, d.AlSaltar); b != nil {
			bloques = append(bloques, ui.Bloque{Obj: b, Margen: SeparacionBloque})
		}
	}
	if e := avisoGaleria(v, d); e != nil {
		bloques = append(bloques, ui.Bloque{Obj: e, Margen: SeparacionBloque})
	}
	if d.Cifradas != nil {
		bloques = append(bloques, ui.Bloque{Obj: d.Cifradas, Margen: SeparacionSeccion})
	}

	vacioTitulo, vacioTexto := "gallery.empty.title", "gallery.empty.description"
	if d.SoloFavoritas {
		vacioTitulo, vacioTexto = "favorites.empty.title", "favorites.empty.description"
	}
	salida := botonAnyadir(v, d)
	if d.SoloFavoritas {
		// El texto dice que se marquen con el corazón, y para eso hay que ir a donde están.
		salida = ui.NuevoBoton(v.Traduce("favorites.browse"), func() { d.AlIr(SecFotos) }).Con(ui.Primario, ui.TallaMD)
	}
	vacio := EstadoVacio(v, vacioTitulo, vacioTexto, salida)
	if v.Estado == Cargando {
		// La primera carga: la cabecera de arriba y, debajo, el esqueleto de un mes con
		// sus filas al alto de fila de la galería (`<EsqueletoFilas mes>`). La rueda del
		// centinela queda para las páginas siguientes, con fotos encima.
		bloques = append(bloques, ui.Bloque{Obj: EsqueletoFilas(v, TeselasEsqueletoGaleria, true), Margen: SeparacionMes})
		return Envolver(v, true, ui.PilaBloques(bloques...))
	}
	if cuerpo := CuerpoDeEstado(v, vacio); cuerpo != nil {
		bloques = append(bloques, ui.Bloque{Obj: cuerpo})
		return Envolver(v, true, ui.PilaBloques(bloques...))
	}
	bloques = conError(v, bloques, d.Error)
	if d.Recuerdos != nil {
		bloques = append(bloques, ui.Bloque{Obj: d.Recuerdos, Margen: SeparacionSeccion})
	}
	if d.SinResultados != "" {
		bloques = append(bloques, ui.Bloque{Obj: vacioDeBusqueda(v, d), Margen: SeparacionSeccion})
	}

	bloques = append(bloques, bloquesDeMeses(v, d)...)
	bloques = append(bloques, ui.Bloque{Obj: centinela(v, d.Cargando)})
	return Envolver(v, true, ui.PilaBloques(bloques...))
}

// cabeceraGaleria es la fila de arriba: la nav, el buscador empujado a la derecha y los
// botones. En el teléfono la nav y el buscador van cada uno en su fila.
func cabeceraGaleria(v Vista, d Galeria, activa Seccion, hayFotos bool) []ui.Bloque {
	buscador := d.Buscador
	if buscador == nil {
		buscador = nuevoBuscador(v, d.Busqueda)
		buscador.AlCambiar(d.AlBuscar)
	}
	// `min-w-0 flex-1 sm:w-56 sm:flex-none`: en un teléfono el buscador llena su fila. Y la
	// fila es SUYA: al lado de «Seleccionar» y «+» se quedaba en «Buscar por no…»
	// (auditoría del 2026-11-24).
	campo := anchoFijo(buscador, AnchoBuscador)
	var solo fyne.CanvasObject
	if v.Ventana < ui.CorteSM {
		campo, solo = nil, buscador
	}
	// `flex flex-wrap gap-2` con `mb-4` en cada hijo: entre fila y fila, 14 + 7.
	salto := SeparacionBloque + tema.Espacio(2)
	arriba := accionesBarra(v, d, campo, hayFotos)
	if v.Ventana < ui.CorteSM {
		// Por debajo de `sm` (640 px), el orden de PhotosApp.tsx: Nav, luego el buscador
		// a todo el ancho, y detrás los mandos de acción.
		bloques := []ui.Bloque{{Obj: Nav(v, activa, d.AlIr), Margen: salto}}
		if solo != nil {
			bloques = append(bloques, ui.Bloque{Obj: solo, Margen: SeparacionBloque})
		}
		if len(arriba) > 0 {
			fila := container.New(ui.FilaAuto{
				Hueco: tema.Espacio(2), Derecha: 0, Partir: true,
				SaltoFila: salto,
			}, arriba...)
			bloques = append(bloques, ui.Bloque{Obj: fila, Margen: SeparacionBloque})
		}
		return bloques
	}
	arriba = append([]fyne.CanvasObject{Nav(v, activa, d.AlIr)}, arriba...)
	fila := container.New(ui.FilaAuto{
		Hueco: tema.Espacio(2), Derecha: 1, Partir: true,
		SaltoFila: salto,
	}, arriba...)
	return []ui.Bloque{{Obj: fila, Margen: SeparacionBloque}}
}

// bloquesDeMeses es cada mes de la línea de tiempo, su cabecera y su rejilla, con las
// flechas del teclado enlazadas de una tesela a la siguiente por toda la galería.
func bloquesDeMeses(v Vista, d Galeria) []ui.Bloque {
	bloques := make([]ui.Bloque, 0, 2*len(d.Grupos))
	var teselas []fyne.CanvasObject
	for _, g := range d.Grupos {
		cab, rej := cabeceraMes(v, g, d), rejillaDeFotos(v, g.Fotos, d)
		if d.AlMes != nil {
			d.AlMes(cab, rej, g)
		}
		teselas = append(teselas, rej.Objects...)
		bloques = append(bloques, ui.Bloque{Obj: cab}, ui.Bloque{Obj: rej, Margen: SeparacionMes})
	}
	enlazarFlechas(v, teselas)
	return bloques
}

// accionesBarra son los mandos de la derecha de la fila de arriba, tras el buscador, de
// fantasma con su icono. «Añadir fotos», la acción rellena que cerraba la fila, es desde
// el 2026-11-25 el «+» flotante de la app, en todos los anchos.
func accionesBarra(v Vista, d Galeria, campo fyne.CanvasObject, hayFotos bool) []fyne.CanvasObject {
	var derecha []fyne.CanvasObject
	if campo != nil {
		derecha = append(derecha, campo)
	}
	if d.Busqueda != "" && hayFotos && !d.EnSeleccion {
		derecha = append(derecha,
			ui.NuevoBoton(v.Traduce("gallery.likeTheseResults"), d.AlComoEstas).Con(ui.Fantasma, ui.TallaMD).ConIcono(iconos.Imagen, 0))
	}
	if hayFotos && !d.EnSeleccion {
		derecha = append(derecha,
			ui.NuevoBoton(v.Traduce("gallery.select"), d.AlSeleccionar).Con(ui.Fantasma, ui.TallaMD).ConIcono(iconos.Tic, 0))
	}
	if hayFotos && d.AlVer != nil {
		derecha = append(derecha, botonVista(v, d))
	}
	if d.AlCopia != nil {
		derecha = append(derecha, botonCopia(v, d))
	}
	if d.Importar != nil && d.Importar.Al != nil {
		b := ui.NuevoBoton(d.Importar.Rotulo, d.Importar.Al).Con(ui.Fantasma, ui.TallaMD).ConIcono(iconos.Subir, 0)
		if v.Ventana < ui.CorteSM {
			b.Rotulo, b.Texto = b.Texto, ""
		}
		derecha = append(derecha, b)
	}
	if d.Exportar != nil && d.Exportar.Al != nil {
		b := ui.NuevoBoton(d.Exportar.Rotulo, d.Exportar.Al).Con(ui.Fantasma, ui.TallaMD).ConIcono(iconos.Descargar, 0)
		if v.Ventana < ui.CorteSM {
			b.Rotulo, b.Texto = b.Texto, ""
		}
		derecha = append(derecha, b)
	}
	return derecha
}

// vacioDeBusqueda es el `EmptyState` de una búsqueda sin aciertos: la ilustración
// `emptySearch`, qué se buscó, y «Borrar búsqueda» (secundario, con la cruz) seguido de
// «Buscar también por significado» (fantasma, con la lupa) mientras se pueda ampliar.
func vacioDeBusqueda(v Vista, d Galeria) *ui.Vacio {
	descripcion := "gallery.noResults.description"
	if d.Ampliar {
		descripcion = "gallery.searchWiderHint"
	}
	e := ui.NuevoVacio(v.T.T("gallery.noResults.title", i18n.Vars{"query": d.SinResultados}), v.Traduce(descripcion))
	e.Ilustracion = iconos.Pintar(iconos.VacioBusqueda, v.Variante).A(AnchoIlustracion).Objeto()
	e.Accion = ui.NuevoBoton(v.Traduce("gallery.clearSearch"), d.AlBorrarBusqueda).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Cerrar, 0)
	if d.Ampliar {
		b := ui.NuevoBoton(v.Traduce("gallery.searchWider"), d.AlAmpliar).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Buscar, 0)
		b.Inerte = d.Ampliando
		e.AccionSecundaria = b
	}
	return e
}

// botonAnyadir es «Añadir fotos» en la galería VACÍA: `primary` (talla `md`) con el
// `plus` delante y su rótulo, que ahí es lo único que se puede hacer y un «+» suelto en
// mitad de la pantalla no dice qué añade. Con fotos, es el «+» flotante de la app.
func botonAnyadir(v Vista, d Galeria) *ui.Boton {
	b := ui.NuevoBoton(v.Traduce("gallery.add"), d.AlAnyadir).Con(ui.Primario, ui.TallaMD).ConIcono(iconos.Mas, 0)
	b.Inerte = d.Subiendo
	return b
}

// AccionExtra es un mando que pone quien monta la app y la pantalla no conoce: su
// rótulo ya traducido y qué hace.
type AccionExtra struct {
	Rotulo string
	Al     func()
}

// botonCopia es la nube de la copia de seguridad: de fantasma, como «Seleccionar», y
// solo con el icono en un teléfono. Mientras sube, el icono es el de subir.
func botonCopia(v Vista, d Galeria) *ui.Boton {
	icono := iconos.Nube
	if d.Copiando {
		icono = iconos.Subir
	}
	b := ui.NuevoBoton(v.Traduce("backup.title"), d.AlCopia).Con(ui.Fantasma, ui.TallaMD).ConIcono(icono, 0)
	if v.Ventana < ui.CorteSM {
		b.Rotulo, b.Texto = b.Texto, ""
	}
	return b
}

// estadoSubida es el `<p role="status" class="mb-4 rounded-md px-3 py-2 text-sm
// text-text-muted">` de la subida y de las acciones en lote, que en un teléfono se reparte
// en las líneas que haga falta.
func estadoSubida(v Vista, texto string) fyne.CanvasObject {
	return recuadro(v, "", "", tema.RadioMD, margenEstado, ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "text-muted", v.Variante))
}

// conError añade la línea roja de una acción que falló. Si lo que falló es la CARGA, lo
// cuenta el cuerpo con su «Reintentar» y aquí no se repite.
func conError(v Vista, bloques []ui.Bloque, texto string) []ui.Bloque {
	switch v.Estado {
	case Error, SinConexion, SinPermiso, SinSesion:
		return bloques
	case Exito, Cargando, Vacia:
	}
	if texto == "" {
		return bloques
	}
	return append(bloques, bloqueLargo(ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "danger-text", v.Variante), SeparacionBloque))
}

// bloqueAviso es el `<p role="status" class="min-h-5">`: reserva su línea aunque esté
// vacío y, con un aviso largo, crece.
func bloqueAviso(v Vista, texto string) ui.Bloque {
	b := bloqueLargo(ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "text-muted", v.Variante), 0)
	alto := b.Alto
	b.Alto = func(ancho float32) float32 { return max(alto(ancho), 5*0.25*tema.Rem) }
	return b
}

// ProgresoSubida es una subida en marcha: por cuál va, qué parte y cómo se para.
type ProgresoSubida struct {
	Texto    string
	Fraccion float64
	// AlParar es «Parar»; nil, ya se ha pedido y falta acabar la foto en curso.
	AlParar func()
}

// barraDeSubida es ese progreso: el texto con «Parar» al lado y, debajo, la barra.
func barraDeSubida(v Vista, p *ProgresoSubida) fyne.CanvasObject {
	parar := ui.NuevoBoton(v.Traduce("gallery.describeStop"), p.AlParar).Con(ui.Fantasma, ui.TallaSM)
	parar.Inerte = p.AlParar == nil
	fila := container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 1},
		ui.NuevoRotulo(p.Texto, tema.TextoSM, ui.Normal, "text-muted"), parar)
	return recuadro(v, "", "", tema.RadioMD, margenEstado, ui.PilaBloques(
		ui.Bloque{Obj: fila, Margen: tema.Espacio(1)}, ui.Bloque{Obj: ui.NuevaBarraProgreso(p.Texto, p.Fraccion)}))
}

// avisoGaleria es el `{estadoSubida}` de la galería, o nil si no hay nada que decir:
// «Suelta para añadir» manda sobre el progreso y el aviso, como en la web.
func avisoGaleria(v Vista, d Galeria) fyne.CanvasObject {
	switch {
	case d.Arrastrando:
		return estadoSoltar(v)
	case d.Subida != nil:
		return barraDeSubida(v, d.Subida)
	case d.Aviso != "":
		return estadoSubida(v, d.Aviso)
	}
	return nil
}

// margenEstado es el `px-3 py-2` del `<p>` del estado.
var margenEstado = ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(3), Arr: tema.Espacio(2), Abj: tema.Espacio(2)}

// estadoSoltar es el mismo `<p>` mientras se arrastran ficheros por encima de la ventana:
// `border border-dashed border-primary text-primary-text text-center` con
// `gallery.dropHere`. El borde es de verdad (`box-sizing: border-box`), así que el `<p>`
// crece dos píxeles: medido en la web, 31,8 de alto y el texto centrado.
func estadoSoltar(v Vista) fyne.CanvasObject {
	m := margenEstado
	m.Izq, m.Der, m.Arr, m.Abj = m.Izq+tema.Borde, m.Der+tema.Borde, m.Arr+tema.Borde, m.Abj+tema.Borde
	fondo := canvas.NewRectangle(tokens.Aplanar(tema.Color("primary", v.Variante), 0.08, tema.Color(ui.FondoHoja(), v.Variante)))
	fondo.CornerRadius = tema.RadioMD
	texto := ui.NuevoRotulo(v.Traduce("gallery.dropHere"), tema.TextoSM, ui.Normal, "primary-text")
	return container.NewStack(fondo, ui.NuevoBordeDiscontinuo(tema.Borde, tema.RadioMD, "primary"),
		container.New(m, container.New(centradoH{}, texto)))
}

// centinela es el `<div class="flex h-16 items-center justify-center">` del final, con
// la rueda mientras se pide la página siguiente.
func centinela(v Vista, cargando bool) fyne.CanvasObject {
	if !cargando {
		return container.New(fijo{alto: AltoCentinela})
	}
	r := ui.NuevaRueda(ui.LadoRueda, "text", v.Variante)
	r.Rotulo = v.Traduce("ui.loading")
	return container.New(fijo{alto: AltoCentinela}, container.NewCenter(r))
}

// cabeceraMes es el `<h2>` pegajoso del mes: `bg-bg text-sm font-semibold flex
// items-center gap-3 py-2`, el mes con su capitalización original, cuántas fotos tiene y
// cuántas van por fecha de subida si las hay y, seleccionando, «Seleccionar el mes».
//
// El mes y «Seleccionar el mes» no se parten (`whitespace-nowrap`); lo que encoge y
// cae en líneas es el recuento. Y seleccionando en un teléfono (por debajo de `sm`)
// los tres no caben en una línea: el recuento baja entero a su renglón
// (`max-sm:order-last max-sm:basis-full`) y el botón se queda arriba, al final de la
// línea del mes (`max-sm:ml-auto`). Hasta el 2026-11-29 encogían los tres a la vez y
// cada uno se partía en dos renglones.
//
// Es pegajosa (`sticky top-0`, bajo la barra de selección cuando está): la pega la app,
// que es quien sabe cuánto se ha desplazado (ver pegar en app_pegar.go).
func cabeceraMes(v Vista, g GrupoMes, d Galeria) fyne.CanvasObject {
	titulo := ui.NuevoParrafo(g.Titulo, tema.TextoSM, ui.SemiNegrita, "text", v.Variante)
	hijos, piezas := []fyne.CanvasObject{titulo}, []PiezaFlex{sinPartir(PiezaParrafo(titulo))}
	telefono := v.Ventana > 0 && v.Ventana < ui.CorteSM
	// Con el dedo, los 44 del botón se comen el `py-2` (`pointer-coarse:-my-2`): la
	// cabecera, que va pegada arriba, crece 8 y no 24.
	relleno, sale := tema.Espacio(2), float32(0)
	if d.EnSeleccion && ui.EsTactil() {
		sale = relleno
	}
	var recuentos []string
	if g.Cuantas > 0 {
		recuentos = append(recuentos, Recuento(v, "gallery.photoCount", g.Cuantas))
	}
	if g.Aproximadas > 0 {
		recuentos = append(recuentos, Recuento(v, "gallery.approxCount", g.Aproximadas))
	}
	var recuento *ui.Parrafo
	if len(recuentos) > 0 {
		recuento = ui.NuevoParrafo(strings.Join(recuentos, " · "), tema.TextoXS, ui.Normal, "text-muted", v.Variante)
		hijos, piezas = append(hijos, recuento), append(piezas, PiezaParrafo(recuento))
	}
	var fila fyne.CanvasObject
	if d.EnSeleccion {
		todas := todasMarcadas(g.Fotos, d.Seleccion)
		clave := claveSeleccionarGrupo(d.Ver.Agrupar, todas)
		fotos := g.Fotos
		b := NuevoBotonMes(v.Traduce(clave), todas, func() {
			if d.AlAlternarMes != nil {
				d.AlAlternarMes(fotos)
			}
		})
		hijos, piezas = append(hijos, b), append(piezas, sinPartir(b.Pieza()))
		if recuento != nil && telefono {
			// En el teléfono: el mes y el botón arriba, cada uno en su extremo, y el
			// recuento debajo, a todo el ancho.
			extremos := FilaEncoge{Hueco: tema.Espacio(3), Separar: true, Piezas: []PiezaFlex{piezas[0], piezas[2]}}
			arriba := container.New(extremos, titulo, b)
			fila = container.New(DosRenglones{Hueco: tema.Espacio(0.5), RellenoY: relleno, Sale: sale}, arriba, recuento)
		}
	}
	if fila == nil {
		// En el teléfono el botón va al final de la línea del mes (`max-sm:ml-auto`).
		fila = container.New(FilaEncoge{Hueco: tema.Espacio(3), RellenoY: relleno - sale, Piezas: piezas, Separar: telefono && d.EnSeleccion}, hijos...)
	}
	filete := canvas.NewRectangle(tema.Color("border-subtle", v.Variante))
	return container.New(conFondo{}, canvas.NewRectangle(tema.Color(fondoCabeceraMes(), v.Variante)), fila, filete)
}

// claveSeleccionarGrupo dice «el mes» solo cuando se agrupa por mes.
func claveSeleccionarGrupo(por string, todas bool) string {
	mes := por == "" || por == AgruparMes
	switch {
	case mes && todas:
		return "gallery.unselectMonth"
	case mes:
		return "gallery.selectMonth"
	case todas:
		return "gallery.unselectGroup"
	}
	return "gallery.selectGroup"
}

// fondoCabeceraMes es el `bg-[var(--sytue-sheet-bg)]` del `<h2>`: el color de la
// página, opaco para tapar las fotos cuando va pegada. Era `bg-surface`, una banda
// blanca sobre el fondo, y luego `bg-bg`, una banda de otro gris donde la hoja no es el
// lienzo.
func fondoCabeceraMes() string { return ui.FondoHoja() }

// conFondo pone el primer hijo (un rectángulo) de fondo a todo el ancho, el segundo
// encima y, si existe un tercero, un filete inferior de 1 px para separar la cabecera
// pegajosa de las fotos sin alterar su altura.
type conFondo struct{}

func (conFondo) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[1].MinSize() }

// AltoCon es el del contenido a ese ancho: la cabecera del mes crece al partirse.
func (conFondo) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return ui.AltoA(objs[1], ancho)
}

func (conFondo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for i, o := range objs {
		if i == 2 {
			o.Move(fyne.NewPos(0, max(t.Height-tema.Borde, 0)))
			o.Resize(fyne.NewSize(t.Width, tema.Borde))
			continue
		}
		o.Move(fyne.NewPos(0, 0))
		o.Resize(t)
	}
}

// filete es el `<Filete />` de la web: `bg-border mx-1 h-5 w-px`, lo que separa dos
// grupos de mandos en una barra.
func filete(v Vista) fyne.CanvasObject {
	raya := canvas.NewRectangle(tema.Color("border", v.Variante))
	return container.New(fileteLayout{}, raya)
}

type fileteLayout struct{}

func (fileteLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(tema.Borde+2*tema.Espacio(1), tema.Espacio(5))
}

func (fileteLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(tema.Espacio(1), (t.Height-tema.Espacio(5))/2))
	objs[0].Resize(fyne.NewSize(tema.Borde, tema.Espacio(5)))
}

// conSombra pone la sombra de ese nivel DETRÁS del objeto, como el `box-shadow` de la
// web: no ocupa sitio, así que el objeto mide lo mismo con ella que sin ella.
func conSombra(n tema.NivelSombra, radio float32, o fyne.CanvasObject) fyne.CanvasObject {
	s := ui.NuevaSombra(n, radio)
	return container.New(&sombraLayout{s: s}, s.Objeto(), o)
}

type sombraLayout struct{ s *ui.Sombra }

func (l *sombraLayout) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[1].MinSize() }

// AltoCon: el del objeto, que es lo que ocupa.
func (l *sombraLayout) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return ui.AltoA(objs[1], ancho)
}

func (l *sombraLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[1].Move(fyne.NewPos(0, 0))
	objs[1].Resize(t)
	l.s.Ajustar(fyne.NewPos(0, 0), t, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
}

// rejillaDeFotos es el `<ul class="filas">` de un mes, de un álbum o de «parecidas»: las
// mismas filas justificadas en todas las pantallas (ver filas.go).
func rejillaDeFotos(v Vista, fotos []api.Photo, d Galeria) *fyne.Container {
	hijos := make([]fyne.CanvasObject, len(fotos))
	for i, f := range fotos {
		hijos[i] = teselaDe(v, f, d)
	}
	enlazarFlechas(v, hijos)
	return container.New(filasDe(v, fotos), hijos...)
}

// enlazarFlechas hace que las flechas recorran `teselas` (Miniaturas) por su sitio en
// pantalla: es el `alTeclearEnGaleria` de la web. La galería lo vuelve a llamar con las
// de TODOS los meses, para que ↓ en la última fila de uno baje al siguiente.
func enlazarFlechas(v Vista, teselas []fyne.CanvasObject) {
	for i, o := range teselas {
		if m, ok := o.(*Miniatura); ok {
			m.AlFlecha = func(tecla fyne.KeyName) bool {
				return ui.MoverFocoEnRejilla(teselas, i, tecla, v.Desplaza)
			}
		}
	}
}

func teselaDe(v Vista, f api.Photo, d Galeria) *Miniatura {
	m := NuevaMiniatura(f, v.Teca)
	m.Filete = true
	m.Cifrada = EsCifrada(f.ID)
	if d.EnSeleccion {
		m.Seleccionando, m.Seleccionada = true, d.Seleccion[f.ID]
		m.Rotulo = v.T.T("gallery.selectTile", i18n.Vars{"name": f.Name})
		m.AlPulsar = func() {
			if d.AlAlternar != nil {
				d.AlAlternar(f)
			}
		}
		return m
	}
	clave := "gallery.open"
	if m.Cifrada {
		clave = "gallery.encrypted.open"
	}
	m.Rotulo = v.T.T(clave, i18n.Vars{"name": f.Name})
	m.AlPulsar = func() {
		if d.AlAbrir != nil {
			d.AlAbrir(f)
		}
	}
	if d.AlMantener != nil {
		m.AlMantener = func() { d.AlMantener(f) }
	}
	if d.AlFavorita != nil {
		clave := "gallery.favorite"
		if f.Favorite {
			clave = "gallery.unfavorite"
		}
		m.RotuloFavorita = v.Traduce(clave)
		m.AlFavorita = func() { d.AlFavorita(f) }
	}
	return m
}

// versalEn es el `.sytue-overline` de los encabezados de sección: versalitas con
// `tracking-wide`, que es lo que pinta `ui.Versal`.
func versalEn(s, token string, v tema.Variante) fyne.CanvasObject {
	c := &cajaVersal{vs: ui.NuevoVersal(s, tema.TextoXS, ui.SemiNegrita, tema.Color(token, v))}
	return c.contenedor()
}

// cajaVersal coloca un `ui.Versal` —que no es un CanvasObject, sino un juego de
// letras— dentro de un contenedor que sí lo es, con un relleno arriba si lo lleva.
type cajaVersal struct {
	vs     *ui.Versal
	arriba float32
}

var _ fyne.Layout = (*cajaVersal)(nil)

func (c *cajaVersal) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(c.vs.Ancho(), c.arriba+tema.TextoXS.Linea)
}

func (c *cajaVersal) Layout([]fyne.CanvasObject, fyne.Size) {}

// contenedor arma el contenedor con las letras ya colocadas.
func (c *cajaVersal) contenedor() *fyne.Container {
	c.vs.Colocar(0, c.arriba)
	return container.New(c, c.vs.Objetos()...)
}

// ---- Álbumes ----

// Albumes son los datos de la pantalla de álbumes.
type Albumes struct {
	Lista []api.Album
	// Titulo es el campo de «Título del álbum»; como el buscador, vive fuera.
	Titulo *ui.Entrada
	// Montones son las sugerencias de Sytue AI; nil es «todavía no se han pedido».
	Montones [][]api.Photo
	Buscando bool
	Creando  bool
	Error    string

	// ExcluidaLoteIA y PuedeGestionarLoteIA reflejan el ajuste de organización en
	// Sytue Photos: si la organización está excluida del lote automático de IA y si
	// quien mira (`owner`/`admin`) puede cambiarlo.
	ExcluidaLoteIA       bool
	PuedeGestionarLoteIA bool
	AlExcluirLoteIA      func(bool)

	// Orden es el de las tarjetas; el valor cero es «recientes», el del servicio.
	Orden     OrdenAlbum
	AlOrdenar func(OrdenAlbum)

	// Buscador filtra las tarjetas por su título, las del servidor y las cifradas; lo
	// escrito es Buscado, y AlLimpiar lo borra.
	Buscador  *ui.Entrada
	Buscado   string
	AlLimpiar func()
	// Total son los álbumes que hay contando los cifrados: con uno solo no hay nada que
	// ordenar ni que buscar.
	Total int
	// Fijados van delante; AlFijar, AlRenombrar y AlBorrar son el «⋯» de cada tarjeta.
	Fijados                        []string
	AlFijar, AlRenombrar, AlBorrar func(api.Album)
	// AlNuevo lleva a crear uno desde el estado vacío.
	AlNuevo func()

	AlAbrir   func(api.Album)
	AlIr      func(Seccion)
	AlCrear   func(titulo string)
	AlBuscar  func()
	AlGuardar func([]api.Photo)
	AlVer     func([]api.Photo)

	// Cifrados es la sección de los álbumes cifrados (ADR 0086), ya montada; nil, no
	// hay. Va también sin álbumes en el servidor.
	Cifrados fyne.CanvasObject

	// Organizar es «Organizar con IA» (organizar.go); nil, no se ofrece.
	Organizar *OrganizarIA
}

// PantallaAlbumes monta «Álbumes»: el formulario de crear, las sugerencias y la
// rejilla de tarjetas.
func PantallaAlbumes(v Vista, d Albumes) *fyne.Container {
	campo := d.Titulo
	if campo == nil {
		campo = ui.NuevaEntrada(v.Traduce("albums.title"))
	}
	alta := ui.NuevoBoton(v.Traduce("albums.create"), func() {
		if d.AlCrear != nil {
			d.AlCrear(campo.Texto())
		}
	}).Con(ui.Primario, ui.TallaMD).ConIcono(iconos.Mas, 0)
	alta.Cargando, alta.Inerte = d.Creando, d.Creando
	// `min-w-0 flex-1 sm:w-64 sm:flex-none`: en un teléfono el campo llena la fila y
	// «Crear» acaba en el margen, como lo de debajo.
	tope := tema.Espacio(64)
	if v.Ventana > 0 && v.Ventana < ui.CorteSM {
		tope = 0
	}
	crear := container.New(filaConCampoElastico{Hueco: tema.Espacio(2), MaxCampo: tope}, campo, alta)
	bloques := []ui.Bloque{
		{Obj: Nav(v, SecAlbumes, d.AlIr), Margen: SeparacionBloque},
		{Obj: crear, Margen: SeparacionSeccion},
	}
	bloques = conError(v, bloques, d.Error)
	if seccion := seccionSugerencias(v, d); len(seccion) > 0 {
		seccion[len(seccion)-1].Margen = 0
		bloques = append(bloques, ui.Bloque{Obj: ui.PilaBloques(seccion...), Margen: SeparacionSeccion})
	}
	// «Organizar con IA» va aparte de las sugerencias: aquellas salen de los vectores y
	// se guardan de una en una; esta describe lo que falta, propone títulos y crea de una
	// vez lo que se acepte. Es otra `<section class="mb-6">`, como en Albums.tsx.
	if d.Organizar != nil {
		bloques = append(bloques, ui.Bloque{Obj: SeccionOrganizar(v, d.Organizar), Margen: SeparacionSeccion})
	}

	// Con un solo álbum no hay nada que ordenar ni que buscar: solo sería ruido.
	if max(d.Total, len(d.Lista)) > 1 && (v.Estado == Exito || v.Estado == Vacia) {
		bloques = append(bloques, ui.Bloque{Obj: filaDeBusqueda(v, d.Buscador, SelectorOrdenAlbumes(v, d.Orden, d.AlOrdenar)), Margen: tema.Espacio(3)})
	}
	lista := conFijados(OrdenarAlbumes(albumesQueCoinciden(d.Lista, d.Buscado), d.Orden, v.T.Locale()), d.Fijados, idDeAlbum)
	if d.Buscado != "" && len(lista) == 0 && v.Estado != Cargando {
		// Una lista sin aciertos no se pinta; sin ninguno en las dos, se dice.
		if d.Cifrados == nil {
			bloques = append(bloques, ui.Bloque{Obj: vacioDeFiltro(v, v.T.T("albums.noResults", i18n.Vars{"query": d.Buscado}), d.AlLimpiar)})
		}
		return Envolver(v, false, ui.PilaBloques(conCifrados(bloques, d.Cifrados)...))
	}
	var nuevo fyne.CanvasObject
	if d.AlNuevo != nil {
		nuevo = ui.NuevoBoton(v.Traduce("albums.new"), d.AlNuevo).Con(ui.Primario, ui.TallaMD).ConIcono(iconos.Mas, 0)
	}
	vacio := EstadoVacio(v, "albums.empty.title", "albums.empty.description", nuevo)
	if cuerpo := CuerpoConEsqueleto(v, vacio, func() *ui.BloquesEsqueleto {
		return EsqueletoAlbumes(v, TarjetasEsqueleto, tema.Espacio(6))
	}); cuerpo != nil {
		bloques = append(bloques, ui.Bloque{Obj: cuerpo})
		return Envolver(v, false, ui.PilaBloques(conCifrados(bloques, d.Cifrados)...))
	}
	tarjetas := make([]fyne.CanvasObject, len(lista))
	for i, a := range lista {
		o := opcionesTarjeta{AlAbrir: d.AlAbrir, Fijado: slices.Contains(d.Fijados, a.ID)}
		if d.AlFijar != nil {
			o.Menu = menuDeAlbum(v, o.Fijado, func() { d.AlFijar(a) }, func() { d.AlRenombrar(a) }, func() { d.AlBorrar(a) })
		}
		tarjetas[i] = tarjetaAlbum(v, a, o)
	}
	r := rejillaDeAlbumes(v.Ventana, HuecoAlbumes)
	bloques = append(bloques, ui.Bloque{
		Obj:  container.New(r, tarjetas...),
		Alto: func(ancho float32) float32 { return r.MinSizeCon(tarjetas, ancho).Height },
	})
	return Envolver(v, false, ui.PilaBloques(conCifrados(bloques, d.Cifrados)...))
}

// seccionSugerencias es la sección `mb-6` de los álbumes que se proponen: su cabecera con
// `mb-2`, y debajo lo que haya.
func seccionSugerencias(v Vista, d Albumes) []ui.Bloque {
	var bloques []ui.Bloque
	// Sin servidor no hay sugerencias: los montones los calcula con vectores de imagen.
	if !v.SinServidor {
		claveBoton := "albums.suggestionsFind"
		if d.Buscando {
			claveBoton = "albums.suggestionsLoading"
		}
		// De fantasma: la acción principal de esta pantalla es crear un álbum.
		buscar := ui.NuevoBoton(v.Traduce(claveBoton), d.AlBuscar).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Buscar, 0)
		buscar.Inerte = d.Buscando
		hijos := []fyne.CanvasObject{
			ParrafoEn(v.Traduce("albums.suggestions"), tema.TextoSM, ui.SemiNegrita, "text", v.Variante),
			buscar,
		}
		if d.PuedeGestionarLoteIA {
			casilla := ui.NuevaCasilla(v.Traduce("aiBatch.excludeOrg"), d.AlExcluirLoteIA)
			casilla.Marcada = d.ExcluidaLoteIA
			casilla.Escalon = tema.TextoXS
			hijos = append(hijos, casilla)
		}
		bloques = append(bloques, ui.Bloque{
			Obj:    container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 2, Partir: true, SaltoFila: tema.Espacio(2)}, hijos...),
			Margen: tema.Espacio(2),
		})
	}
	if d.ExcluidaLoteIA {
		bloques = append(bloques, bloqueLargo(ui.NuevoParrafo(v.Traduce("aiBatch.excludedHint"),
			tema.TextoXS, ui.Normal, "text-muted", v.Variante), tema.Espacio(2)))
	}
	if d.Montones != nil && len(d.Montones) == 0 {
		bloques = append(bloques, bloqueLargo(ui.NuevoParrafo(v.Traduce("albums.suggestionsNone"),
			tema.TextoSM, ui.Normal, "text-muted", v.Variante), 0))
	}
	for _, m := range d.Montones {
		bloques = append(bloques, ui.Bloque{Obj: filaMonton(v, m, d), Margen: tema.Espacio(3)})
	}
	return bloques
}

// albumesQueCoinciden son los que tienen lo escrito en su título.
func albumesQueCoinciden(lista []api.Album, texto string) []api.Album {
	return slices.DeleteFunc(slices.Clone(lista), func(a api.Album) bool { return !coincide(texto, a.Title) })
}

// HuecoAlbumes es el `sm:gap-6` de la rejilla de «Álbumes» y de los álbumes cifrados, y
// HuecoCompartidos el `gap-3` de la de «Compartido conmigo».
const (
	HuecoAlbumes     = 6 * 0.25 * tema.Rem
	HuecoCompartidos = 3 * 0.25 * tema.Rem
)

// rejillaDeAlbumes es la rejilla de las tarjetas de álbum —«Álbumes», los cifrados,
// «Compartido conmigo» y el esqueleto de las tres—, la de `lib/rejilla.ts` en la web:
// desde `sm`, tantas columnas de 11rem como quepan, con su `hueco`; por debajo, DOS
// (`grid-cols-2`), con `gap-4` como mucho.
//
// En un teléfono de 390 quedan 358 de ancho y dos columnas de 11rem con su hueco piden
// 376: el `auto-fill` daba una sola, con una portada de 358 × 268 por álbum —uno por
// pantalla—.
func rejillaDeAlbumes(ventana, hueco float32) ui.Rejilla {
	r := ui.RejillaAlbumes()
	r.Hueco = hueco
	if ventana > 0 && ventana < ui.CorteSM {
		r.Fijas, r.Hueco = 2, min(hueco, tema.Espacio(4))
	}
	return r
}

// conCifrados pone la sección de los álbumes cifrados al final, separada como una
// sección (`mt-10` en la web).
func conCifrados(bloques []ui.Bloque, cifrados fyne.CanvasObject) []ui.Bloque {
	if cifrados == nil {
		return bloques
	}
	bloques[len(bloques)-1].Margen = SeparacionSeccion
	return append(bloques, ui.Bloque{Obj: cifrados})
}

// ladoMonton es el `h-14 w-14` de las fotos de un montón sugerido.
const ladoMonton = 14 * 0.25 * tema.Rem

// filaMonton es un `<li class="border rounded-md p-2 flex flex-wrap items-center
// gap-2">`: hasta ocho fotos, el recuento y, empujados a la derecha, «Ver todas» y
// «Guardar como álbum».
func filaMonton(v Vista, fotos []api.Photo, d Albumes) fyne.CanvasObject {
	hijos := make([]fyne.CanvasObject, 0, 12)
	for _, f := range fotos[:min(len(fotos), 8)] {
		m := NuevaMiniatura(f, v.Teca)
		m.SinMarcas, m.Rotulo = true, f.Name
		hijos = append(hijos, anchoFijo(m, ladoMonton))
	}
	hijos = append(hijos, ParrafoEn(Recuento(v, "gallery.photoCount", len(fotos)), tema.TextoSM, ui.Normal, "text-muted", v.Variante))
	derecha := len(hijos)
	// «Ver todas» y «Guardar como álbum»: dos botones de fantasma con su icono, en un
	// grupo con `gap-1` que también se parte: en alemán no caben juntos en un teléfono.
	ver := ui.NuevoBoton(v.Traduce("albums.suggestionSee"), func() {
		if d.AlVer != nil {
			d.AlVer(fotos)
		}
	}).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Imagen, 0)
	guardar := ui.NuevoBoton(v.Traduce("albums.suggestionSave"), func() {
		if d.AlGuardar != nil {
			d.AlGuardar(fotos)
		}
	}).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Album, 0)
	hijos = append(hijos, enFlujo(tema.Espacio(1), ver, guardar))
	fila := container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: derecha, Partir: true, SaltoFila: tema.Espacio(2)}, hijos...)
	return recuadro(v, "", "border", tema.RadioMD,
		ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(2), Arr: tema.Espacio(2), Abj: tema.Espacio(2)}, fila)
}

// AlbumAbierto son los datos de un álbum (AlbumView.tsx).
type AlbumAbierto struct {
	Album api.Album
	// Fotos nil es «todavía llegando».
	Fotos        []api.Photo
	Aviso, Error string

	// Visibles son las que se ven: en el Orden elegido y con lo que se busca (Buscado).
	// El recuento y «Descargar el álbum» siguen siendo los del álbum entero.
	Visibles  []api.Photo
	Buscador  *ui.Entrada
	Buscado   string
	AlLimpiar func()
	Orden     ordenFotos
	AlOrdenar func(ordenFotos)

	// AlSubir elige fotos del equipo y las sube a este álbum; nil: no se ofrece. Subida es
	// la que está en marcha, y Arrastrando, que se están arrastrando ficheros encima.
	AlSubir     func()
	Subida      *ProgresoSubida
	Arrastrando bool

	AlVolver, AlCompartir, AlDejarDeCompartir, AlBorrar func()
	// AlAnyadir abre la galería para elegir las que entran; nil: no se ofrece.
	AlAnyadir func()
	// AlPase abre el visor pasando las fotos; nil: no se ofrece.
	AlPase func()
	// AlRenombrar abre el diálogo de «Renombrar»; nil: no se ofrece.
	AlRenombrar func()
	// AlCompartirConPersonas abre «Compartir con personas»; nil: no se ofrece.
	AlCompartirConPersonas func()
	// AlDescargar baja el álbum entero; nil (o sin fotos): no se ofrece.
	AlDescargar func()
	// Teselas es qué hace cada foto y, seleccionando, la barra de lo marcado.
	Teselas Galeria
	AlIr    func(Seccion)
}

// PantallaAlbum es un álbum: cabecera con la vuelta, el título, el recuento y los mandos
// de compartir, renombrar y borrar, y debajo la cuadrícula.
func PantallaAlbum(v Vista, d AlbumAbierto) *fyne.Container {
	titulo := ParrafoEn(d.Album.Title, tema.TextoLG, ui.SemiNegrita, "text", v.Variante)
	izquierda := []fyne.CanvasObject{botonVolver(v, "albums.back", d.AlVolver), titulo}
	if d.Fotos != nil {
		izquierda = append(izquierda, ParrafoEn(Recuento(v, "gallery.photoCount", len(d.Fotos)), tema.TextoSM, ui.Normal, "text-muted", v.Variante))
	}
	// El grupo de la derecha es `ml-auto flex flex-wrap gap-1`: se parte en su hueco.
	mandos := mandosAlbum(v, d)
	derecha := container.New(ui.FilaAuto{Hueco: huecoMandosAlbum, Derecha: len(mandos), Partir: true, SaltoFila: huecoMandosAlbum}, mandos...)
	cabecera := container.New(&cabeceraAlbum{titulo: titulo, completo: d.Album.Title, derecha: derecha}, append(izquierda, derecha)...)
	bloques := []ui.Bloque{
		{Obj: Nav(v, SecAlbumes, d.AlIr), Margen: SeparacionBloque},
		{Obj: cabecera, Margen: SeparacionBloque},
	}
	bloques = conError(v, bloques, d.Error)
	if aviso := avisoGaleria(v, Galeria{Subida: d.Subida, Arrastrando: d.Arrastrando}); aviso != nil {
		bloques = append(bloques, ui.Bloque{Obj: aviso, Margen: SeparacionBloque})
	}
	if len(d.Fotos) > 1 {
		bloques = append(bloques, ui.Bloque{Obj: filaDeBusqueda(v, d.Buscador, selectorOrdenFotos(v, d.Orden, d.AlOrdenar)), Margen: SeparacionBloque})
	}
	if d.Teselas.EnSeleccion && len(d.Fotos) > 0 {
		barra := barraSeleccion(v, d.Teselas)
		if d.Teselas.AlBarra != nil {
			d.Teselas.AlBarra(barra)
		}
		bloques = append(bloques, ui.Bloque{Obj: barra, Margen: SeparacionBloque})
	}
	vacio := ui.NuevoVacio(v.Traduce("album.empty"), "")
	vacio.Ilustracion = iconos.Pintar(iconos.VacioFotos, v.Variante).A(AnchoIlustracion).Objeto()
	if acciones := accionesAlbumVacio(v, d); len(acciones) > 0 {
		vacio.Accion = ui.PilaBloques(acciones...)
	}
	if cuerpo := CuerpoConEsqueleto(v, vacio, esqueletoDeFilas(v)); cuerpo != nil {
		bloques = append(bloques, ui.Bloque{Obj: cuerpo})
		return Envolver(v, false, ui.PilaBloques(bloques...))
	}
	if d.Buscado != "" && len(d.Visibles) == 0 {
		bloques = append(bloques, ui.Bloque{Obj: vacioDeFiltro(v, v.T.T("gallery.noResults.title", i18n.Vars{"query": d.Buscado}), d.AlLimpiar)})
		return Envolver(v, false, ui.PilaBloques(bloques...))
	}
	fotos := d.Visibles
	if fotos == nil {
		fotos = d.Fotos
	}
	bloques = append(bloques, ui.Bloque{Obj: rejillaDeFotos(v, fotos, d.Teselas)})
	return Envolver(v, false, ui.PilaBloques(bloques...))
}

// accionesAlbumVacio son «Añadir fotos» y «Subir a este álbum», del mismo ancho y una
// debajo de otra: en los idiomas largos no caben juntas en un teléfono.
func accionesAlbumVacio(v Vista, d AlbumAbierto) []ui.Bloque {
	var bloques []ui.Bloque
	if d.AlAnyadir != nil {
		bloques = append(bloques, ui.Bloque{Obj: botonAnyadirFotos(v, d).Con(ui.Primario, ui.TallaMD), Margen: tema.Espacio(2)})
	}
	if d.AlSubir != nil {
		subir := ui.NuevoBoton(v.Traduce("album.upload"), d.AlSubir).Con(ui.Secundario, ui.TallaMD).ConIcono(iconos.Subir, 0)
		subir.Inerte = d.Subida != nil
		bloques = append(bloques, ui.Bloque{Obj: subir})
	}
	return bloques
}

func botonAnyadirFotos(v Vista, d AlbumAbierto) *ui.Boton {
	return ui.NuevoBoton(v.Traduce("album.addPhotos"), d.AlAnyadir).ConIcono(iconos.Mas, 0)
}

// mandosAlbum es el grupo de la derecha de la cabecera: solo lo que se puede hacer ahora.
func mandosAlbum(v Vista, d AlbumAbierto) []fyne.CanvasObject {
	var mandos []fyne.CanvasObject
	if d.Aviso != "" {
		mandos = append(mandos, ParrafoEn(d.Aviso, tema.TextoXS, ui.Normal, "text-muted", v.Variante))
	}
	if d.AlAnyadir != nil {
		mandos = append(mandos, botonAnyadirFotos(v, d).Con(ui.Fantasma, ui.TallaSM))
	}
	if d.AlSubir != nil {
		subir := mandoAlbum(v, "album.upload", iconos.Subir, d.AlSubir)
		subir.Inerte = d.Subida != nil
		mandos = append(mandos, subir)
	}
	if len(d.Fotos) > 0 && d.Teselas.AlSeleccionar != nil {
		alternar := d.Teselas.AlSeleccionar
		if d.Teselas.EnSeleccion {
			alternar = d.Teselas.AlSalir
		}
		mandos = append(mandos, mandoAlbum(v, "gallery.select", iconos.Tic, alternar))
	}
	if len(d.Fotos) > 0 && d.AlPase != nil {
		pase := mandoAlbum(v, "viewer.slideshow", iconos.Reproducir, d.AlPase)
		pase.Inerte = len(d.Fotos) < 2
		mandos = append(mandos, pase)
	}
	// UNA acción principal —compartir con personas—, las demás de fantasma y borrar
	// aparte, tras un filete y sin gritar (`IconButton tone="danger"`): eran cuatro
	// botones seguidos, dos de ellos rellenos y del mismo peso.
	if d.AlCompartirConPersonas != nil {
		mandos = append(mandos, ui.NuevoBoton(v.Traduce("sharePeople.open"), d.AlCompartirConPersonas).
			Con(ui.Primario, ui.TallaSM).ConIcono(iconoCompartirConPersonas, 0))
	}
	if !v.SinServidor {
		mandos = append(mandos,
			ui.NuevoBoton(v.Traduce(compartirO(d.Album)), d.AlCompartir).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Enlace, 0))
	}
	if d.Album.Shared && !v.SinServidor {
		mandos = append(mandos, ui.NuevoBoton(v.Traduce("album.unshare"), d.AlDejarDeCompartir).Con(ui.Fantasma, ui.TallaSM))
	}
	if d.AlRenombrar != nil {
		mandos = append(mandos, mandoAlbum(v, "album.rename", iconos.Lapiz, d.AlRenombrar))
	}
	if d.AlDescargar != nil && len(d.Fotos) > 0 {
		mandos = append(mandos, mandoAlbum(v, "album.download", iconos.Descargar, d.AlDescargar))
	}
	borrar := ui.NuevoBotonIcono(iconos.Papelera, v.Traduce("albums.delete"), d.AlBorrar)
	borrar.Lado, borrar.TamIcono = ui.LadoIconoLG, IconoMando
	borrar.FondoEncima, borrar.TrazoEncima = "bg-subtle", "danger-text"
	mandos = append(mandos, filete(v), borrar)
	return mandos
}

// cabeceraAlbum es el `<header class="flex flex-wrap items-center gap-2">` del álbum: la
// vuelta, el título en `truncate`, el recuento y el grupo de mandos empujado a la derecha.
// Si no cabe todo, el grupo baja a su propia fila y ahí se parte: encogerlo al lado del
// título lo dejaba, en un teléfono, en una columna que pisaba el recuento.
type cabeceraAlbum struct {
	titulo   *canvas.Text
	completo string // el título sin truncar: Truncar escribe en titulo.Text
	derecha  *fyne.Container
}

// reparto dice cuánto se lleva el título, cuánto el grupo de la derecha a ese ancho y si
// el grupo va en su propia fila.
func (c *cabeceraAlbum) reparto(objs []fyne.CanvasObject, ancho float32) (titulo, derecha float32, partida bool) {
	hueco := tema.Espacio(2)
	fijos := hueco * float32(len(objs)-1)
	for _, o := range objs[:len(objs)-1] {
		if o != c.titulo {
			fijos += o.MinSize().Width
		}
	}
	natural := ui.Medir(c.completo, tema.TextoLG, ui.SemiNegrita).Width
	grupo := float32(0)
	huecoGrupo := float32(hueco)
	if f, ok := c.derecha.Layout.(ui.FilaAuto); ok {
		huecoGrupo = f.Hueco // el del grupo, que no siempre es el de la cabecera
	}
	for i, o := range c.derecha.Objects {
		w := o.MinSize().Width
		if i > 0 {
			grupo += huecoGrupo
		}
		grupo += w
	}
	if fijos+natural+grupo <= ancho {
		return natural, grupo, false
	}
	return max(min(natural, ancho-fijos+hueco), 0), min(grupo, ancho), true
}

func (c *cabeceraAlbum) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, max(tema.TextoLG.Linea, c.derecha.MinSize().Height))
}

// altoIzquierda es el de la vuelta, el título y el recuento.
func (c *cabeceraAlbum) altoIzquierda(objs []fyne.CanvasObject) float32 {
	alto := tema.TextoLG.Linea
	for _, o := range objs[:len(objs)-1] {
		alto = max(alto, o.MinSize().Height)
	}
	return alto
}

// AltoCon: el de la fila, o el de las dos si el grupo de la derecha baja.
func (c *cabeceraAlbum) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	_, derecha, partida := c.reparto(objs, ancho)
	izquierda, grupo := c.altoIzquierda(objs), ui.AltoA(c.derecha, derecha)
	if partida && grupo > 0 {
		return izquierda + tema.Espacio(2) + grupo
	}
	return max(izquierda, grupo)
}

func (c *cabeceraAlbum) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	anchoTitulo, anchoDerecha, partida := c.reparto(objs, t.Width)
	h, fila := ui.AltoA(c.derecha, anchoDerecha), t.Height
	arriba := (t.Height - h) / 2
	if partida {
		fila = c.altoIzquierda(objs)
		arriba = fila + tema.Espacio(2)
	}
	ui.Truncar(c.titulo, c.completo, tema.TextoLG, ui.SemiNegrita, anchoTitulo)
	x := float32(0)
	for _, o := range objs[:len(objs)-1] {
		m := o.MinSize()
		if o == c.titulo {
			ui.ColocarTexto(c.titulo, tema.TextoLG, x, (fila-tema.TextoLG.Linea)/2)
			x += anchoTitulo + tema.Espacio(2)
			continue
		}
		o.Resize(m)
		o.Move(fyne.NewPos(x, (fila-m.Height)/2))
		x += m.Width + tema.Espacio(2)
	}
	c.derecha.Move(fyne.NewPos(t.Width-anchoDerecha, arriba))
	c.derecha.Resize(fyne.NewSize(anchoDerecha, h))
}

// mandoAlbum es un mando secundario de la cabecera de un álbum: de fantasma y, por debajo
// de `md`, solo su icono (`max-md:sr-only`); con el rótulo ocupaban media pantalla.
func mandoAlbum(v Vista, clave string, ic iconos.Icono, al func()) *ui.Boton {
	b := ui.NuevoBoton(v.Traduce(clave), al).Con(ui.Fantasma, ui.TallaSM).ConIcono(ic, 0)
	if v.Ventana < ui.CorteMD {
		b.Rotulo, b.Texto = b.Texto, ""
	}
	return b
}

// huecoMandosAlbum es el `gap-1` del grupo de mandos de la cabecera de un álbum.
const huecoMandosAlbum = 1 * 0.25 * tema.Rem

// botonVolver es la vuelta de una cabecera: `Button variant="ghost" size="sm"` con el
// galón delante. Era un enlace de texto con una flecha escrita («← Volver»).
func botonVolver(v Vista, clave string, al func()) *ui.Boton {
	return ui.EsAtras(ui.NuevoBoton(v.Traduce(clave), al).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.ChevronIzquierda, 0))
}

// botonPortada es «Usar como portada del álbum» en el visor de un álbum: el mando de 32
// con la imagen. En la que ya es la portada dice que lo es y va Apagado (`aria-disabled`
// en la web): no es un conmutador —pulsarlo otra vez no quita nada— y no se apaga del
// todo, porque un mando inerte se salta con el tabulador y no diría cuál es la portada.
func botonPortada(v Vista, portada bool, al func()) *ui.BotonIcono {
	clave := "album.setCover"
	if portada {
		clave = "album.isCover"
	}
	b := mandoVisor(v, iconos.Imagen, clave, al)
	b.Apagado = portada
	return b
}

// botonQuitarDelAlbum es «Quitar del álbum» en un visor: de fantasma, con el `minus`
// delante —la foto se queda en la biblioteca; la papelera es otra cosa— y el rótulo
// solo desde `md:` (`max-md:sr-only`).
func botonQuitarDelAlbum(v Vista, al func()) *ui.Boton {
	return mandoAlbum(v, "albums.remove", iconos.Menos, al)
}

func compartirO(a api.Album) string {
	if a.Shared {
		return "album.newLink"
	}
	return "album.share"
}

// SelectorOrdenAlbumes es el «Ordenar por» de los álbumes.
func SelectorOrdenAlbumes(v Vista, o OrdenAlbum, alOrdenar func(OrdenAlbum)) fyne.CanvasObject {
	claves := make([]string, len(OrdenesAlbum))
	for i, x := range OrdenesAlbum {
		claves[i] = "albums.sort." + string(x)
	}
	return selectorDeOrden(v, claves, slices.Index(OrdenesAlbum, o), func(i int) {
		if alOrdenar != nil {
			alOrdenar(OrdenesAlbum[i])
		}
	})
}

// TarjetaAlbum es una portada 4:3, con el título y el recuento debajo. Si el álbum
// tiene enlace público lo dice con la insignia «Compartido» sobre la portada: que un
// enlace siga vivo es lo primero que hay que poder ver al repasar los álbumes. Va
// encima de la portada y no en el pie para no cambiar el alto de la tarjeta.
func TarjetaAlbum(v Vista, a api.Album, alAbrir func(api.Album)) fyne.CanvasObject {
	return tarjetaAlbum(v, a, opcionesTarjeta{AlAbrir: alAbrir})
}

func tarjetaAlbum(v Vista, a api.Album, o opcionesTarjeta) fyne.CanvasObject {
	teca := v.Teca
	if a.CoverAssetID == "" {
		teca = nil
	}
	portada := NuevaMiniatura(api.Photo{ID: a.CoverAssetID, Name: a.Title}, teca)
	portada.Rotulo, portada.SinMarcas = a.Title, true
	portada.Filete = true
	if o.Fijado {
		portada.Rotulo += ", " + v.Traduce("albums.pinned")
	}
	if o.AlAbrir != nil {
		portada.AlPulsar = func() { o.AlAbrir(a) }
	}
	var cubierta fyne.CanvasObject = portada
	if a.CoverAssetID == "" {
		cubierta = container.NewStack(portada, container.NewCenter(iconos.Trazo(iconos.Album, 32, "text-subtle", v.Variante).Objeto()))
	}
	titulo := ParrafoEn(a.Title, tema.TextoSM, ui.SemiNegrita, "text", v.Variante)
	cuenta := ParrafoEn(Recuento(v, "gallery.photoCount", a.Count), tema.TextoXS, ui.Normal, "text-muted", v.Variante)
	objs := []fyne.CanvasObject{cubierta, titulo, cuenta}
	// Tono `info` y no `primary`: el relleno de `primary` (`selected`) es translúcido
	// y sobre una portada la insignia desaparecía; el de `info` es opaco en los dos temas.
	l := tarjetaAlbumLayout{id: a.ID, titulo: a.Title}
	if o.Abierto {
		borde := canvas.NewRectangle(color.NRGBA{})
		borde.StrokeColor, borde.StrokeWidth, borde.CornerRadius = tema.Color("primary", v.Variante), 2, radioTesela
		l.borde = borde
		objs = append(objs, borde)
	}
	if a.Shared {
		l.insignia = ui.NuevaInsignia(v.Traduce("album.shared"), ui.InsigniaInfo)
		objs = append(objs, l.insignia)
	}
	if o.Fijado {
		l.chincheta = chinchetaSobreFoto()
		objs = append(objs, l.chincheta)
	}
	if o.Menu != nil {
		var mando *MandoSobreFoto
		mando = NuevoMandoSobreFoto(iconos.Puntos, v.Traduce("gallery.more")+": "+a.Title, ui.LadoIconoSM, iconos.TallaSM, func() {
			mostrarMenu(a.Title, mando, o.Menu())
		})
		l.mando = mando
		objs = append(objs, mando)
	}
	return container.New(l, objs...)
}

// tarjetaAlbumLayout: portada 4:3 a todo el ancho, `mt-2` y las dos líneas. Lo demás va
// sobre la portada y se pinta encima porque va detrás en la lista: la insignia en su
// esquina (`absolute start-2 top-2`), la chincheta enfrente, el «⋯» abajo a la derecha,
// como el de la papelera, y el borde de la que está abierta. nil es que no lo lleva.
//
// Con cuadrada es la de «Compartido conmigo»: portada `aspect-square`, `mt-1` y el título
// en `font-medium`. pie es la segunda línea entera, para recortarla (`truncate`); "", no
// se toca.
type tarjetaAlbumLayout struct {
	id, titulo, pie                   string
	cuadrada                          bool
	insignia, chincheta, mando, borde fyne.CanvasObject
}

var _ fyne.Layout = tarjetaAlbumLayout{}

const (
	margenPieAlbum      = 2 * 0.25 * tema.Rem // `mt-2`
	margenPieCompartida = 0.25 * tema.Rem     // `mt-1`
)

// portada es el alto de la portada a ese ancho y lo que hay de ella al título.
func (l tarjetaAlbumLayout) portada(ancho float32) (alto, margen float32) {
	if l.cuadrada {
		return ancho, margenPieCompartida
	}
	return ancho * 3 / 4, margenPieAlbum
}

func (l tarjetaAlbumLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	lado := float32(11 * tema.Rem) // `minmax(11rem,1fr)`
	return fyne.NewSize(lado, l.AltoCon(objs, lado))
}

func (l tarjetaAlbumLayout) AltoCon(_ []fyne.CanvasObject, ancho float32) float32 {
	alto, margen := l.portada(ancho)
	return alto + margen + tema.TextoSM.Linea + tema.TextoXS.Linea
}

func (l tarjetaAlbumLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) < 3 {
		return
	}
	objs[0].Move(fyne.NewPos(0, 0))
	alto, margen := l.portada(t.Width)
	objs[0].Resize(fyne.NewSize(t.Width, alto))
	y := alto + margen
	if titulo, ok := objs[1].(*canvas.Text); ok {
		peso := ui.SemiNegrita
		if l.cuadrada {
			peso = ui.Medio
		}
		ui.Truncar(titulo, l.titulo, tema.TextoSM, peso, t.Width)
	}
	if pie, ok := objs[2].(*canvas.Text); ok && l.pie != "" {
		ui.Truncar(pie, l.pie, tema.TextoXS, ui.Normal, t.Width)
	}
	objs[1].Move(fyne.NewPos(0, y))
	objs[1].Resize(fyne.NewSize(t.Width, tema.TextoSM.Linea))
	objs[2].Move(fyne.NewPos(0, y+tema.TextoSM.Linea))
	objs[2].Resize(fyne.NewSize(t.Width, tema.TextoXS.Linea))
	if l.borde != nil {
		l.borde.Resize(fyne.NewSize(t.Width, alto))
	}
	libre := t.Width - 2*margenInsigniaAlbum
	if l.chincheta != nil {
		m := l.chincheta.MinSize()
		l.chincheta.Move(fyne.NewPos(t.Width-margenInsigniaAlbum-m.Width, margenInsigniaAlbum))
		l.chincheta.Resize(m)
		libre -= m.Width + margenInsigniaAlbum
	}
	if l.insignia != nil {
		m := l.insignia.MinSize()
		l.insignia.Move(fyne.NewPos(margenInsigniaAlbum, margenInsigniaAlbum))
		l.insignia.Resize(fyne.NewSize(min(m.Width, libre), m.Height))
	}
	if l.mando != nil {
		m := l.mando.MinSize()
		l.mando.Move(fyne.NewPos(t.Width-tema.Espacio(1)-m.Width, alto-tema.Espacio(1)-m.Height))
		l.mando.Resize(m)
	}
}

const margenInsigniaAlbum = 2 * 0.25 * tema.Rem // `start-2 top-2`

// ---- Papelera ----

// Papelera son los datos de la papelera.
type Papelera struct {
	Fotos        []api.Photo
	Aviso, Error string
	// Retencion son los días que pasa una foto aquí antes de borrarse para siempre; 0,
	// la organización no caduca la papelera y no se promete ninguna fecha.
	Retencion int
	// Ahora es el instante desde el que se cuentan los días; cero, el reloj.
	Ahora time.Time
	// Teselas son los datos del modo selección, con su barra.
	Teselas Galeria

	AlIr                  func(Seccion)
	AlVaciar              func()
	AlRestaurar, AlPurgar func(api.Photo)
	// AlRestaurarTodo es «Restaurar todo»: sin pregunta, porque no destruye nada.
	AlRestaurarTodo func()
}

// PantallaPapelera monta la papelera. Su rejilla es la ÚNICA de la suite que no es de
// cuadrados: ahí cada miniatura conserva su proporción.
func PantallaPapelera(v Vista, d Papelera) *fyne.Container {
	arriba := []fyne.CanvasObject{Nav(v, SecPapelera, d.AlIr)}
	if len(d.Fotos) > 0 {
		var mandos []fyne.CanvasObject
		if d.Teselas.AlSeleccionar != nil {
			alternar := d.Teselas.AlSeleccionar
			if d.Teselas.EnSeleccion {
				alternar = d.Teselas.AlSalir
			}
			mandos = append(mandos, ui.NuevoBoton(v.Traduce("gallery.select"), alternar).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Tic, 0))
		}
		if d.AlRestaurarTodo != nil {
			mandos = append(mandos,
				ui.NuevoBoton(v.Traduce("trash.restoreAll"), d.AlRestaurarTodo).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Deshacer, 0))
		}
		mandos = append(mandos,
			ui.NuevoBoton(v.Traduce("trash.empty"), d.AlVaciar).Con(ui.Peligro, ui.TallaSM).ConIcono(iconos.Papelera, 0))
		// Los dos van juntos (`ml-auto flex flex-wrap gap-2`): sueltos, «Restaurar todo» se
		// quedaba pegado a la nav y solo «Vaciar» iba a la derecha.
		arriba = append(arriba, enFlujo(tema.Espacio(2), mandos...))
	}
	bloques := []ui.Bloque{
		{Obj: container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 1, Partir: true, SaltoFila: SeparacionBloque + tema.Espacio(2)}, arriba...), Margen: SeparacionBloque},
		bloqueAviso(v, d.Aviso),
	}
	bloques = conError(v, bloques, d.Error)
	vacio := EstadoVacio(v, "trash.empty.title", "trash.empty.description", nil)
	if d.Retencion > 0 {
		vacio = ui.NuevoVacio(v.Traduce("trash.empty.title"), v.T.T("trash.retention", i18n.Vars{"count": d.Retencion}))
		vacio.Ilustracion = iconos.Pintar(iconos.VacioFotos, v.Variante).A(AnchoIlustracion).Objeto()
	}
	if cuerpo := CuerpoConEsqueleto(v, vacio, esqueletoDeFilas(v)); cuerpo != nil {
		bloques = append(bloques, ui.Bloque{Obj: cuerpo})
		return Envolver(v, false, ui.PilaBloques(bloques...))
	}
	// El plazo, dicho una vez para toda la papelera, ENCIMA del aviso como en la web.
	// Solo con fotos a la vista: vacía ya lo dice su estado vacío, y no se repite.
	if d.Retencion > 0 && len(d.Fotos) > 0 {
		plazo := ui.NuevoParrafo(v.T.T("trash.retention", i18n.Vars{"count": d.Retencion}), tema.TextoSM, ui.Normal, "text-muted", v.Variante)
		bloques = slices.Insert(bloques, 1, bloqueLargo(plazo, 0))
	}
	if d.Teselas.EnSeleccion && len(d.Fotos) > 0 {
		barra := barraSeleccion(v, d.Teselas)
		if d.Teselas.AlBarra != nil {
			d.Teselas.AlBarra(barra)
		}
		bloques = append(bloques, ui.Bloque{Obj: barra, Margen: SeparacionBloque})
	}
	ahora := d.Ahora
	if ahora.IsZero() {
		ahora = time.Now()
	}
	hijos := make([]fyne.CanvasObject, len(d.Fotos))
	for i, f := range d.Fotos {
		hijos[i] = teselaPapelera(v, f, d, ahora)
	}
	bloques = append(bloques, ui.Bloque{Obj: container.New(filasDe(v, d.Fotos), hijos...)})
	return Envolver(v, false, ui.PilaBloques(bloques...))
}

// teselaPapelera es la foto al 70 % con UN mando abajo a la derecha: el «⋯» sobre foto
// (`IconButton tone="media" size="sm"`), que abre el menú con «Restaurar» y «Borrar para
// siempre». Eran dos botones de icono en cada tesela, que con el dedo no caben en una
// foto vertical. Su nombre es el de la foto: es el menú DE esa foto. Mantenerla pulsada
// empieza a seleccionar y, seleccionando, se marca como en la galería.
func teselaPapelera(v Vista, f api.Photo, d Papelera, ahora time.Time) fyne.CanvasObject {
	if d.Teselas.EnSeleccion {
		m := teselaDe(v, f, d.Teselas)
		m.Atenuada, m.SinMarcas = true, true
		return m
	}
	m := NuevaMiniatura(f, v.Teca)
	m.Atenuada, m.SinMarcas, m.Filete, m.Rotulo = true, true, true, f.Name
	if d.Teselas.AlMantener != nil {
		m.AlMantener = func() { d.Teselas.AlMantener(f) }
	}
	var mando *MandoSobreFoto
	mando = NuevoMandoSobreFoto(iconos.Puntos, f.Name, ui.LadoIconoSM, iconos.TallaSM, func() {
		restaurar := ui.NuevoElementoMenu(v.Traduce("trash.restore"), iconos.Deshacer, func() {
			if d.AlRestaurar != nil {
				d.AlRestaurar(f)
			}
		})
		purgar := ui.NuevoElementoMenu(v.Traduce("trash.purge"), iconos.Papelera, func() {
			if d.AlPurgar != nil {
				d.AlPurgar(f)
			}
		})
		purgar.Peligro = true
		mostrarMenu(f.Name, mando, []fyne.CanvasObject{restaurar, purgar})
	})
	tesela := container.New(esquinaAbajo{}, m, mando)
	dias, ok := f.DiasParaPurga(ahora)
	if !ok {
		return tesela
	}
	texto := v.T.T("trash.purgesIn", i18n.Vars{"count": dias})
	if dias == 0 {
		texto = v.Traduce("trash.purgesToday")
	}
	return container.NewStack(tesela, nuevoPlazoSobreFoto(texto))
}

// plazoSobreFoto es «Se borrará en N días» arriba a la izquierda de la tesela de la
// papelera (abajo a la derecha va su menú): `absolute inset-x-1 top-1` con la píldora
// `rounded-sm bg-black/60 px-1.5 py-0.5 text-xs font-medium text-white`. Es el par de
// todo lo que va sobre una foto (`negro60`/`blanco`). En una tesela estrecha se
// recorta con «…», como el `truncate` de la web.
type plazoSobreFoto struct {
	completo string
	caja     *ui.Caja
	texto    *canvas.Text
}

func nuevoPlazoSobreFoto(s string) *fyne.Container {
	p := &plazoSobreFoto{completo: s, caja: ui.NuevaCaja(negro60, color.NRGBA{}, tema.RadioSM)}
	p.texto = ui.Texto(s, tema.TextoXS, ui.Medio, blanco)
	return container.New(p, append(p.caja.Objetos(), p.texto)...)
}

var (
	rellenoPlazoX float32 = 1.5 * 0.25 * tema.Rem
	rellenoPlazoY float32 = 0.5 * 0.25 * tema.Rem
)

func (p *plazoSobreFoto) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (p *plazoSobreFoto) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	margen := tema.Espacio(1)
	cabe := max(t.Width-2*margen-2*rellenoPlazoX, 0)
	ancho := ui.Truncar(p.texto, p.completo, tema.TextoXS, ui.Medio, cabe)
	ui.MoverCaja(p.caja, fyne.NewPos(margen, margen), fyne.NewSize(ancho+2*rellenoPlazoX, tema.TextoXS.Linea+2*rellenoPlazoY))
	ui.ColocarTexto(p.texto, tema.TextoXS, margen+rellenoPlazoX, margen+rellenoPlazoY)
}

// esquinaAbajo pone el primer hijo a toda la caja y el segundo a `right-1 bottom-1`.
type esquinaAbajo struct{}

func (esquinaAbajo) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[0].MinSize() }

func (esquinaAbajo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
	m := objs[1].MinSize()
	objs[1].Move(fyne.NewPos(t.Width-tema.Espacio(1)-m.Width, t.Height-tema.Espacio(1)-m.Height))
	objs[1].Resize(m)
}

// ---- Repetidas ----

// Repetidas son los grupos de fotos que se repiten.
type Repetidas struct {
	// Grupos son los que se proponen y Descartados, los que no; estos se ven solo con
	// ConDescartados.
	Grupos, Descartados [][]api.Photo
	ConDescartados      bool
	Error               string
	// Trabajando inertiza los «Quedarme con esta» mientras se mandan las otras a la
	// papelera.
	Trabajando bool

	ExcluidaLoteIA       bool
	PuedeGestionarLoteIA bool
	AlExcluirLoteIA      func(bool)

	AlIr       func(Seccion)
	AlQuedarse func(grupo []api.Photo, f api.Photo)
	// AlSugeridas se queda con la sugerida de cada grupo.
	AlSugeridas func()
	// AlComparar pone las del grupo lado a lado; nil, no se ofrece.
	AlComparar func(grupo []api.Photo)
	// AlDescartar es «No son repetidas» y AlProponer, deshacerlo.
	AlDescartar, AlProponer func(grupo []api.Photo)
	AlVerDescartados        func()
}

// PantallaRepetidas monta «Fotos que se repiten»: se PROPONE y no se ejecuta, así que
// cada grupo enseña sus fotos y un botón por foto para quedarse con esa.
func PantallaRepetidas(v Vista, d Repetidas) *fyne.Container {
	var titulo fyne.CanvasObject = ParrafoEn(v.Traduce("dup.title"), tema.TextoLG, ui.SemiNegrita, "text", v.Variante)
	if d.PuedeGestionarLoteIA {
		casilla := ui.NuevaCasilla(v.Traduce("aiBatch.excludeOrg"), d.AlExcluirLoteIA)
		casilla.Marcada = d.ExcluidaLoteIA
		casilla.Escalon = tema.TextoXS
		titulo = container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 1, Partir: true, SaltoFila: tema.Espacio(2)},
			titulo, casilla)
	}
	bloques := []ui.Bloque{
		{Obj: Nav(v, SecRepetidas, d.AlIr), Margen: SeparacionBloque},
		{Obj: titulo, Margen: tema.Espacio(1)},
		// `max-w-2xl`: el párrafo no pasa de 42rem aunque haya sitio.
		{Obj: container.New(anchoMaximo(42*tema.Rem), ui.NuevoParrafo(v.Traduce("dup.explain"),
			tema.TextoSM, ui.Normal, "text-muted", v.Variante)), Margen: SeparacionBloque},
	}
	if d.ExcluidaLoteIA {
		// El `mb-4` es de la cabecera entera: esta línea va a `mt-1` de la explicación.
		bloques[len(bloques)-1].Margen = tema.Espacio(1)
		bloques = append(bloques, bloqueLargo(ui.NuevoParrafo(v.Traduce("aiBatch.excludedHint"),
			tema.TextoXS, ui.Normal, "text-muted", v.Variante), SeparacionBloque))
	}
	bloques = conError(v, bloques, d.Error)
	vacio := EstadoVacio(v, "dup.empty.title", "dup.empty.description", nil)
	if cuerpo := CuerpoConEsqueleto(v, vacio, func() *ui.BloquesEsqueleto { return EsqueletoRepetidas(v, GruposEsqueletoRepetidas) }); cuerpo != nil {
		bloques = append(bloques, ui.Bloque{Obj: cuerpo, Margen: tema.Espacio(6)})
		return Envolver(v, false, ui.PilaBloques(append(bloques, gruposDescartados(v, d)...)...))
	}
	var cuantos fyne.CanvasObject = ParrafoEn(Recuento(v, "dup.count", len(d.Grupos)), tema.TextoSM, ui.Normal, "text-muted", v.Variante)
	if len(d.Grupos) > 1 && d.AlSugeridas != nil {
		todas := ui.NuevoBoton(v.Traduce("dup.keepAllBest"), d.AlSugeridas).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Tic, 0)
		todas.Inerte = d.Trabajando
		cuantos = container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 1, Partir: true, SaltoFila: tema.Espacio(2)}, cuantos, todas)
	}
	bloques = append(bloques, ui.Bloque{Obj: cuantos, Margen: tema.Espacio(3)})
	for _, g := range d.Grupos {
		bloques = append(bloques, ui.Bloque{Obj: grupoRepetido(v, g, d), Margen: tema.Espacio(6)})
	}
	return Envolver(v, false, ui.PilaBloques(append(bloques, gruposDescartados(v, d)...)...))
}

// gruposDescartados es el pie de «Repetidas»: cuántos se han descartado en este dispositivo
// y, si se abre, ellos con «Volver a proponer».
func gruposDescartados(v Vista, d Repetidas) []ui.Bloque {
	if len(d.Descartados) == 0 || d.AlVerDescartados == nil {
		return nil
	}
	rotulo := v.T.T("dup.showDismissed", i18n.Vars{"count": len(d.Descartados)})
	if d.ConDescartados {
		rotulo = v.Traduce("dup.hideDismissed")
	}
	ver := ui.NuevoBoton(rotulo, d.AlVerDescartados).Con(ui.Fantasma, ui.TallaSM)
	bloques := []ui.Bloque{{Obj: container.New(ui.Fila{}, ver), Margen: tema.Espacio(4)}}
	if d.ConDescartados {
		for _, g := range d.Descartados {
			bloques = append(bloques, ui.Bloque{Obj: grupoDescartado(v, g, d), Margen: tema.Espacio(6)})
		}
	}
	return bloques
}

// anchoMaximo es un `max-w-*`: el hijo ocupa todo el ancho hasta ese tope.
type anchoMaximo float32

func (a anchoMaximo) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[0].MinSize() }

// AltoCon: el del hijo al ancho que le queda con el tope.
func (a anchoMaximo) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return ui.AltoA(objs[0], min(ancho, float32(a)))
}

func (a anchoMaximo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(min(t.Width, float32(a)), t.Height))
}

// ladoRepetida es el `h-40 w-40` de la miniatura de un grupo repetido.
const ladoRepetida = 40 * 0.25 * tema.Rem

// grupoRepetido es el `<li class="border rounded-md p-3">`: las fotos, cada una con lo que
// hace falta para decidir y su botón, en `flex-wrap gap-3` y, con `mt-2`, lo que se puede
// hacer con el grupo.
func grupoRepetido(v Vista, g []api.Photo, d Repetidas) fyne.CanvasObject {
	mejor := mejorDeGrupo(g)
	hijos := make([]fyne.CanvasObject, len(g))
	for i, f := range g {
		m := NuevaMiniatura(f, v.Teca)
		m.Rotulo, m.SinMarcas = f.Name, true
		if d.AlComparar != nil && !d.Trabajando {
			m.Rotulo = v.Traduce("gallery.compare") + ": " + textoAlternativo(f)
			m.AlPulsar = func() { d.AlComparar(g) }
		}
		variante := ui.Secundario
		c := columnaRepetida{}
		if f.ID == mejor {
			variante = ui.Primario
			c.insignia = ui.NuevaInsignia(v.Traduce("dup.best"), ui.InsigniaInfo)
		}
		quedarse := ui.NuevoBoton(v.Traduce("dup.keep"), func() {
			if d.AlQuedarse != nil {
				d.AlQuedarse(g, f)
			}
		}).Con(variante, ui.TallaSM) // sin icono: con él, el rótulo no cabe en la columna
		quedarse.Ancho, quedarse.Inerte = ladoRepetida, d.Trabajando
		hijos[i] = c.montar(m, datosDeRepetida(v, f), quedarse)
	}
	var pie []fyne.CanvasObject
	mando := func(clave string, ic iconos.Icono, al func([]api.Photo)) {
		if al != nil {
			b := ui.NuevoBoton(v.Traduce(clave), func() { al(g) }).Con(ui.Fantasma, ui.TallaSM).ConIcono(ic, 0)
			b.Inerte = d.Trabajando
			pie = append(pie, b)
		}
	}
	mando("gallery.compare", iconos.DosPaginas, d.AlComparar)
	mando("dup.dismiss", iconos.Cerrar, d.AlDescartar)
	pie = append(pie, ParrafoEn(Recuento(v, "dup.trashRest", len(g)-1), tema.TextoXS, ui.Normal, "text-subtle", v.Variante))
	return cajaRepetidas(v, hijos, pie)
}

// grupoDescartado son las mismas fotos sin nada que decidir: solo volver a proponerlas.
func grupoDescartado(v Vista, g []api.Photo, d Repetidas) fyne.CanvasObject {
	hijos := make([]fyne.CanvasObject, len(g))
	for i, f := range g {
		m := NuevaMiniatura(f, v.Teca)
		m.Rotulo, m.SinMarcas = f.Name, true
		hijos[i] = columnaRepetida{}.montar(m, datosDeRepetida(v, f))
	}
	proponer := ui.NuevoBoton(v.Traduce("dup.restoreGroup"), func() { d.AlProponer(g) }).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Deshacer, 0)
	return cajaRepetidas(v, hijos, []fyne.CanvasObject{proponer})
}

func cajaRepetidas(v Vista, fotos, pie []fyne.CanvasObject) fyne.CanvasObject {
	relleno := tema.Espacio(3)
	return recuadro(v, "", "border", tema.RadioMD, ui.Margen{Izq: relleno, Der: relleno, Arr: relleno, Abj: relleno}, ui.PilaBloques(
		ui.Bloque{Obj: container.New(ui.FilaAuto{Hueco: tema.Espacio(3), Derecha: len(fotos), Partir: true, SaltoFila: tema.Espacio(3)}, fotos...), Margen: tema.Espacio(2)},
		ui.Bloque{Obj: container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: len(pie), Partir: true, SaltoFila: tema.Espacio(2)}, pie...)}))
}

// datosDeRepetida son sus lados y su peso y, debajo, cuándo se hizo con los segundos: las
// repetidas son de la misma ráfaga.
func datosDeRepetida(v Vista, f api.Photo) [2]*ui.Parrafo {
	l, fecha := v.T.Locale(), f.TakenAt.Local()
	linea := func(s string) *ui.Parrafo {
		return ui.NuevoParrafo(s, tema.TextoXS, ui.Normal, "text-muted", v.Variante).Recortado(1)
	}
	return [2]*ui.Parrafo{
		linea(fmtLados(f.Width, f.Height) + " · " + i18n.FormatBytes(l, float64(f.SizeBytes))),
		linea(i18n.FormatDate(l, fecha) + ", " + horaConSegundos(l, fecha)),
	}
}

// horaConSegundos es la hora del idioma con los segundos detrás de los minutos y su mismo
// separador: «18:03:22», «18.03.22», «06:03:22 μμ».
func horaConSegundos(l i18n.Locale, t time.Time) string {
	h := i18n.FormatTimeDigits(l, t)
	i := strings.LastIndexAny(h, "0123456789") + 1
	return h[:i] + h[i-3:i-2] + fmt.Sprintf("%02d", t.Second()) + h[i:]
}

// columnaRepetida es la columna `w-40` de una foto repetida: la miniatura cuadrada, sus dos
// líneas y, con `mt-2`, el botón a todo el ancho. La insignia va en su esquina.
type columnaRepetida struct{ insignia fyne.CanvasObject }

var _ fyne.Layout = columnaRepetida{}

func (c columnaRepetida) montar(m *Miniatura, datos [2]*ui.Parrafo, mando ...fyne.CanvasObject) *fyne.Container {
	objs := append([]fyne.CanvasObject{m, datos[0], datos[1]}, mando...)
	if c.insignia != nil {
		objs = append(objs, c.insignia)
	}
	return container.New(c, objs...)
}

func (c columnaRepetida) MinSize(objs []fyne.CanvasObject) fyne.Size {
	alto := ladoRepetida + tema.Espacio(1) + 2*tema.TextoXS.Linea
	if b := c.boton(objs); b != nil {
		alto += tema.Espacio(2) + b.MinSize().Height
	}
	return fyne.NewSize(ladoRepetida, alto)
}

// boton es «Quedarme con esta»; un grupo descartado no lo lleva.
func (columnaRepetida) boton(objs []fyne.CanvasObject) fyne.CanvasObject {
	if len(objs) < 4 {
		return nil
	}
	return objs[3]
}

func (c columnaRepetida) Layout(objs []fyne.CanvasObject, _ fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(ladoRepetida, ladoRepetida))
	y := ladoRepetida + tema.Espacio(1)
	for _, o := range objs[1:3] {
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(ladoRepetida, tema.TextoXS.Linea))
		y += tema.TextoXS.Linea
	}
	if b := c.boton(objs); b != nil {
		b.Move(fyne.NewPos(0, y+tema.Espacio(2)))
		b.Resize(fyne.NewSize(ladoRepetida, b.MinSize().Height))
	}
	if c.insignia != nil {
		m := c.insignia.MinSize()
		c.insignia.Move(fyne.NewPos(tema.Espacio(1), tema.Espacio(1)))
		c.insignia.Resize(fyne.NewSize(min(m.Width, ladoRepetida-2*tema.Espacio(1)), m.Height))
	}
}

// ---- Parecidas y «por aquí» ----

// Encontradas son los datos de «parecidas a esta» y de «fotos de por aquí», que son la
// misma pantalla con otro título y otra pregunta detrás.
type Encontradas struct {
	// Referencias son las fotos de partida, que se enseñan pequeñas en la cabecera.
	Referencias []api.Photo
	// Fotos nil es «todavía llegando».
	Fotos []api.Photo
	// Cerca cambia el juego de textos al de «por aquí».
	Cerca bool
	// Varias es que se partió de más de una foto («Más como estas»).
	Varias bool
	// Coordenadas es el «41,3851, 2,1734» de la foto de partida; solo en «por aquí».
	Coordenadas string
	// NotaCifradas dice que las fotos de la galería cifrada (ADR 0086) no entran aquí:
	// la persona las tiene y el servidor no las ve.
	NotaCifradas bool
	Aviso, Error string
	AlIr         func(Seccion)
	AlAbrir      func(api.Photo)
	AlVolver     func()
	AlGuardar    func()
	// AlFavorita es el corazón de cada tesela.
	AlFavorita func(api.Photo)
}

// ladoReferencia es el `h-12 w-12` de las miniaturas de la cabecera.
const ladoReferencia = 12 * 0.25 * tema.Rem

// PantallaEncontradas monta «parecidas» o «por aquí».
func PantallaEncontradas(v Vista, d Encontradas) *fyne.Container {
	// Las claves van LITERALES y no compuestas: una clave armada en tiempo de ejecución
	// no la ve el guardián de i18n.
	titulo := "similar.title"
	vacioTitulo, vacioTexto := "similar.empty.title", "similar.empty.description"
	switch {
	case d.Cerca:
		titulo = "nearby.title"
		vacioTitulo, vacioTexto = "nearby.empty.title", "nearby.empty.description"
	case d.Varias || len(d.Referencias) > 1:
		titulo = "similar.titleMany"
	}
	hijos := []fyne.CanvasObject{botonVolver(v, "similar.back", d.AlVolver)}
	if !d.Cerca {
		for _, r := range d.Referencias {
			m := NuevaMiniatura(r, v.Teca)
			m.Rotulo, m.SinMarcas = r.Name, true
			hijos = append(hijos, anchoFijo(m, ladoReferencia))
		}
	}
	hijos = append(hijos, textoTruncable(v, v.Traduce(titulo), tema.TextoLG, ui.SemiNegrita, "text"))
	if d.Coordenadas != "" {
		hijos = append(hijos, ParrafoEn(d.Coordenadas, tema.TextoSM, ui.Normal, "text-muted", v.Variante))
	}
	if d.Fotos != nil {
		hijos = append(hijos, ParrafoEn(Recuento(v, "gallery.photoCount", len(d.Fotos)),
			tema.TextoSM, ui.Normal, "text-muted", v.Variante))
	}
	derecha := len(hijos)
	if len(d.Fotos) > 0 && !d.Cerca {
		// La acción principal de esta pantalla: quedarse con lo encontrado.
		hijos = append(hijos, ui.NuevoBoton(v.Traduce("similar.saveAlbum"), d.AlGuardar).
			Con(ui.Primario, ui.TallaSM).ConIcono(iconos.Album, 0))
	}

	bloques := []ui.Bloque{
		{Obj: Nav(v, SecFotos, d.AlIr), Margen: SeparacionBloque},
		{Obj: container.New(ui.FilaAuto{Hueco: tema.Espacio(3), Derecha: derecha, Partir: true, SaltoFila: tema.Espacio(3)}, hijos...), Margen: SeparacionBloque},
	}
	if d.NotaCifradas {
		nota := container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 2, Partir: true, Elastico: 2},
			iconos.Trazo(iconos.Candado, iconos.TallaSM, "text-muted", v.Variante).Objeto(),
			ui.NuevoParrafo(v.Traduce("gallery.encrypted.note"), tema.TextoXS, ui.Normal, "text-muted", v.Variante))
		bloques = append(bloques, ui.Bloque{Obj: nota, Margen: SeparacionBloque})
	}
	if d.Aviso != "" {
		bloques = append(bloques, bloqueLargo(ui.NuevoParrafo(d.Aviso, tema.TextoSM, ui.Normal, "text-muted", v.Variante), SeparacionBloque))
	}
	bloques = conError(v, bloques, d.Error)
	vacio := EstadoVacio(v, vacioTitulo, vacioTexto, nil)
	if cuerpo := CuerpoConEsqueleto(v, vacio, esqueletoDeFilas(v)); cuerpo != nil {
		bloques = append(bloques, ui.Bloque{Obj: cuerpo})
		return Envolver(v, false, ui.PilaBloques(bloques...))
	}
	bloques = append(bloques, ui.Bloque{Obj: rejillaDeFotos(v, d.Fotos, Galeria{AlAbrir: d.AlAbrir, AlFavorita: d.AlFavorita})})
	return Envolver(v, false, ui.PilaBloques(bloques...))
}

// ---- El álbum público, /p/{token} ----

// PantallaPublica es el álbum compartido por enlace: sin sesión y sin nav. La abre el
// binario al recibir `sytue-photos:/p/{token}` o la dirección web del enlace (ver
// App.AbrirPublico). `alAbrir` es el `<a href={img(f.id, 'grande')}>` de cada tesela.
func PantallaPublica(v Vista, titulo string, cuantas int, fotos []api.Photo, alAbrir func(api.Photo)) *fyne.Container {
	bloques := []ui.Bloque{
		bloqueLargo(ui.NuevoParrafo(titulo, tema.Texto2XL, ui.SemiNegrita, "text", v.Variante), 0),
		{
			Obj:    ParrafoEn(Recuento(v, "gallery.photoCount", cuantas), tema.TextoSM, ui.Normal, "text-muted", v.Variante),
			Margen: SeparacionSeccion,
		},
	}
	if cuerpo := CuerpoConEsqueleto(v, EstadoVacio(v, "gallery.empty.title", "gallery.empty.description", nil), esqueletoDeFilas(v)); cuerpo != nil {
		bloques = append(bloques, ui.Bloque{Obj: cuerpo})
		return envolverSobre(v, "bg", false, ui.PilaBloques(bloques...))
	}
	hijos := make([]fyne.CanvasObject, len(fotos))
	for i, f := range fotos {
		m := NuevaMiniatura(f, v.Teca)
		m.Rotulo, m.SinMarcas, m.Filete = f.Name, true, true
		if alAbrir != nil {
			m.AlPulsar = func() { alAbrir(f) }
		}
		hijos[i] = m
	}
	bloques = append(bloques,
		ui.Bloque{Obj: container.New(filasDe(v, fotos), hijos...), Margen: tema.Espacio(8)},
		ui.Bloque{Obj: container.New(centradoH{}, ParrafoEn(v.Traduce("public.by"), tema.TextoXS, ui.Normal, "text-subtle", v.Variante))},
	)
	return envolverSobre(v, "bg", false, ui.PilaBloques(bloques...))
}

// visorSuelto es la foto sola sobre fondo, con las flechas y el deslizamiento del visor si
// hay foto a los lados. El tamaño real es el de la variante «grande» (2048 de lado mayor
// como mucho), que es la que se pide, y no el de la foto.
func visorSuelto(v Vista, f api.Photo, fondo color.Color, aTamanyoReal bool, alZoom, anterior, siguiente func()) fyne.CanvasObject {
	if w, h := float32(f.Width), float32(f.Height); w > 0 && h > 0 {
		k := min(1, 2048/max(w, h))
		f.Width, f.Height = int(w*k+0.5), int(h*k+0.5)
	}
	l := NuevoLienzoVisor(v, Visor{Foto: f, Fondo: fondoSuelta, TamanyoReal: aTamanyoReal, AlZoom: alZoom})
	objs := []fyne.CanvasObject{l}
	if !aTamanyoReal {
		// ponytail: la foto suelta abre el tamaño real por la esquina, como el navegador
		// con una imagen abierta sola; la del visor de la galería, en el punto pulsado.
		objs = append(objs, NuevoDeslizaFoto(l, anterior, siguiente, func(float32, float32, fyne.Position) {
			if alZoom != nil {
				alZoom()
			}
		}))
	}
	cuerpo := escenario(v, container.New(zonaVisor{lienzo: l, real: aTamanyoReal, ventana: v.Ventana}, objs...), aTamanyoReal, anterior, siguiente, fyne.Position{}, nil)
	return container.NewStack(canvas.NewRectangle(fondo), cuerpo)
}

// ---- Utilidades ----

// anchoFijo envuelve un objeto para que mida exactamente eso de ancho, que es lo que
// hacen `w-64` y `h-12 w-12` en la web.
func anchoFijo(o fyne.CanvasObject, ancho float32) fyne.CanvasObject {
	return container.New(fijo{ancho: ancho}, o)
}

type fijo struct{ ancho, alto float32 }

var _ fyne.Layout = fijo{}

func (f fijo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	alto := f.alto
	if alto == 0 && len(objs) > 0 {
		alto = objs[0].MinSize().Height
	}
	if f.alto == 0 && f.ancho > 0 && len(objs) > 0 {
		if _, es := objs[0].(*Miniatura); es {
			alto = f.ancho // las miniaturas de la cabecera son cuadradas
		}
	}
	return fyne.NewSize(f.ancho, alto)
}

func (f fijo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(t)
	}
}

// IconoDe devuelve el trazo de un icono del catálogo con el token pedido. Existe para
// que las pantallas no repitan la variante en cada llamada.
func (v Vista) IconoDe(i iconos.Icono, lado float32, token string) fyne.CanvasObject {
	return iconos.Trazo(i, lado, token, v.Variante).Objeto()
}

// ---- El botón del mes ----

// BotonMes es el «Seleccionar el mes»/«Quitar el mes» de la cabecera de cada mes:
// `text-primary-text hover:bg-selected rounded-md px-2 py-0.5 text-xs font-medium`, con
// `aria-pressed`. No es un `Button` de la web —es un `<button>` a mano— y por eso no es
// un `ui.Boton`.
//
// En un teléfono se parte en dos líneas, centradas como en todo `<button>`: ver Pieza.
type BotonMes struct {
	ui.Pulsable
	Texto  string
	Todas  bool
	fondo  *ui.Caja
	lineas []*canvas.Text
	hechas []string
	aro    *ui.Aro
	objets []fyne.CanvasObject
}

var _ fyne.Widget = (*BotonMes)(nil)

// NuevoBotonMes crea el botón.
func NuevoBotonMes(texto string, todas bool, al func()) *BotonMes {
	b := &BotonMes{Texto: texto, Todas: todas}
	b.Nombre, b.AlPulsar = texto, al
	b.ExtendBaseWidget(b)
	return b
}

// MedidaBotonMes es el rótulo con `px-2 py-0.5`, y con el dedo sus 44 de alto.
func MedidaBotonMes(texto string) fyne.Size {
	m := ui.Medir(texto, tema.TextoXS, ui.Medio)
	return fyne.NewSize(m.Width+2*tema.Espacio(2), ui.SueloTactil(tema.TextoXS.Linea+2*tema.Espacio(0.5)))
}

// lineasBotonMes es el rótulo partido a lo que queda dentro del `px-2`.
func lineasBotonMes(texto string, ancho float32) []string {
	return ui.Repartir(texto, tema.TextoXS, ui.Medio, ancho-2*tema.Espacio(2))
}

// Pieza es lo que el botón pone en la FilaEncoge de la cabecera del mes: el rótulo
// entero, su palabra más larga, y a cada ancho tantas líneas como salgan más el `py-0.5`.
func (b *BotonMes) Pieza() PiezaFlex {
	medir := func(s string) float32 { return ui.Medir(s, tema.TextoXS, ui.Medio).Width }
	return PiezaFlex{
		Max:      MedidaBotonMes(b.Texto).Width,
		RellenoX: 2 * tema.Espacio(2),
		Min:      palabraMasLarga(b.Texto, medir) + 2*tema.Espacio(2),
		Alto: func(ancho float32) float32 {
			return ui.SueloTactil(float32(max(len(lineasBotonMes(b.Texto, ancho)), 1))*tema.TextoXS.Linea + 2*tema.Espacio(0.5))
		},
	}
}

// CreateRenderer: la caja del `hover`, el rótulo y el aro.
func (b *BotonMes) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	b.fondo = ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, tema.Forma("radius-control"))
	b.aro = ui.NuevoAro(tema.Forma("radius-control"), ui.SinHueco, v)
	r := &botonMesRenderer{b: b}
	r.Refresh()
	return r
}

type botonMesRenderer struct{ b *BotonMes }

func (r *botonMesRenderer) MinSize() fyne.Size           { return MedidaBotonMes(r.b.Texto) }
func (r *botonMesRenderer) Objects() []fyne.CanvasObject { return r.b.objets }
func (r *botonMesRenderer) Destroy()                     {}
func (r *botonMesRenderer) Layout(t fyne.Size) {
	b := r.b
	b.aro.Colocar(t)
	b.fondo.Redimensionar(t)
	if l := lineasBotonMes(b.Texto, t.Width); !slices.Equal(l, b.hechas) {
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		b.hechas, b.lineas = l, nil
		b.objets = append(b.aro.Objetos(), b.fondo.Objetos()...)
		for _, s := range l {
			c := ui.Texto(s, tema.TextoXS, ui.Medio, tema.Color("primary-text", v))
			b.lineas, b.objets = append(b.lineas, c), append(b.objets, c)
		}
	}
	y := (t.Height - float32(len(b.lineas))*tema.TextoXS.Linea) / 2
	for i, c := range b.lineas {
		x := (t.Width - ui.Medir(b.hechas[i], tema.TextoXS, ui.Medio).Width) / 2 // `text-align: center`
		ui.ColocarTexto(c, tema.TextoXS, x, y+float32(i)*tema.TextoXS.Linea)
	}
}

func (r *botonMesRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	var fondo color.NRGBA
	if r.b.Encima() {
		fondo = tema.Color("selected", v)
	}
	r.b.fondo.Pintar(fondo, color.NRGBA{})
	r.b.hechas = nil // el rótulo puede haber cambiado
	r.Layout(r.b.Size())
	for _, c := range r.b.lineas {
		c.Color = tema.Color("primary-text", v)
		c.Refresh()
	}
	r.b.aro.Pintar(v)
	r.b.aro.Ver(r.b.Enfocado())
}
