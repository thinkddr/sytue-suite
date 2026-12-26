// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// paridad-web: apps/frontend/apps/cast/src/pages/upload.astro

package cast

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// FaseSubida es en qué punto está un fichero de la cola (cola.ts de la web).
type FaseSubida uint8

// Las cuatro fases.
const (
	// Esperando: en la cola, detrás del que sube (se sube de uno en uno).
	Esperando FaseSubida = iota
	Subiendo
	// Procesando: el original ya está arriba y el transcodificador lo tiene.
	Procesando
	Fallida
)

// Envio es un fichero de la cola de subida.
type Envio struct {
	Clave   int
	Ruta    string
	Nombre  string
	Tamano  int64
	Enviado int64
	Fase    FaseSubida
	// Motivo es el texto del fallo, ya traducido.
	Motivo  string
	VideoID string
	// Titulo es su campo: se edita mientras sube y se guarda al pulsar Intro o al
	// terminar. Vive en App.
	Titulo *ui.Entrada

	visibilidad string // con la que nace
	guardado    string // el último título guardado en el servicio
	calidades   []int  // las elegidas; vacía, la recomendada
}

// Preparado es un fichero elegido que espera en «Antes de subir».
type Preparado struct {
	Clave  int
	Ruta   string
	Nombre string
	Tamano int64
	// Estimacion es la del servicio para este fichero; nil mientras llega.
	Estimacion *api.CastEstimate
	Error      bool
}

// Subir son los datos de la pantalla «Subir».
type Subir struct {
	// Cuota es la del plan; nil mientras llega. ErrorCuota: no se pudo leer.
	Cuota       *api.CastQuota
	ErrorCuota  bool
	SinConexion bool
	// Visibilidad es con la que nacen los vídeos nuevos.
	Visibilidad string
	Arrastrando bool
	Cola        []Envio
	// Preparados son los ficheros elegidos que aún no suben: esperan a que se
	// confirmen las calidades (Calidades), con lo que ocupará cada una.
	Preparados        []Preparado
	Calidades         SelCalidades
	AlEmpezar         func()
	AlDescarte        func()
	AlReordenar       func(desde, hasta int)
	AlQuitarPreparado func(clave int)

	AlElegir      func()
	AlVisibilidad func(string)
	AlCancelar    func(clave int)
	AlQuitar      func(clave int)
	AlEditar      func(videoID string)
	// AlGrabar abre la grabadora; nil, aquí no se puede grabar.
	AlGrabar func()
}

// TopeVideo es el tope por vídeo (decisión 6 del dueño).
const TopeVideo int64 = 8 << 30

// AnchoLateralSubir es la columna de la derecha (`lg:grid-cols-[1fr_20rem]`).
const AnchoLateralSubir = 20 * tema.Rem

// PantallaSubir monta «Subir»: la zona de soltar y la cola a la izquierda; la cuota y
// la visibilidad de lo nuevo a la derecha.
func PantallaSubir(v Vista, d Subir) *fyne.Container {
	bloques := []ui.Bloque{{Obj: Cabecera(v.Traduce("upload.title"), ""), Margen: tema.Espacio(6)}}
	if cuerpo := CuerpoDeEstado(v, nil); cuerpo != nil {
		return Pagina(v, append(bloques, ui.Bloque{Obj: cuerpo})...)
	}
	izq := []ui.Bloque{}
	if d.SinConexion {
		izq = append(izq, ui.Bloque{Obj: avisoTono(v, v.Traduce("errors.offline.title")+". "+v.Traduce("errors.offline.description"), "warning-bg", "warning-text"), Margen: tema.Espacio(6)})
	}
	izq = append(izq, ui.Bloque{Obj: zonaSoltar(v, d), Margen: tema.Espacio(6)})
	if len(d.Preparados) > 0 {
		izq = append(izq, ui.Bloque{Obj: antesDeSubir(v, d), Margen: tema.Espacio(6)})
	}
	if len(d.Cola) > 0 {
		izq = append(izq, ui.Bloque{Obj: TituloSeccion(v, v.Traduce("upload.queue")), Margen: tema.Espacio(2)})
		for _, e := range d.Cola {
			izq = append(izq, ui.Bloque{Obj: filaEnvio(v, e, d), Margen: HuecoFila})
		}
	}
	var cuota fyne.CanvasObject
	switch {
	case d.Cuota != nil:
		cuota = medidorCuota(v, *d.Cuota)
	case d.ErrorCuota:
		cuota = Parrafo(v, v.Traduce("upload.quotaError"), tema.TextoSM, ui.Normal, "text-muted")
	default:
		cuota = ui.NuevaBarraProgreso(v.Traduce("upload.quota"), -1)
	}
	// El `<aside class="flex flex-col gap-6">` de UploadApp.tsx: la cuota en un
	// `<Card class="p-4">` SIN título —el rótulo es el del medidor, que salía dos veces—
	// y debajo el VisibilityPicker suelto, sobre la página, con su leyenda. Fueron dos
	// recuadros con título. Medido en Chromium: TestLaColumnaDeSubirEsLaDeLaWeb.
	der := ui.PilaBloques(
		ui.Bloque{Obj: RecuadroCon(v, tema.Espacio(4), 0, "", cuota), Margen: tema.Espacio(6)},
		ui.Bloque{Obj: SelectorVisibilidad(v, v.Traduce("upload.defaultVisibility"), d.Visibilidad, d.AlVisibilidad)},
	)
	if v.Ventana < ui.CorteLG {
		bloques = append(bloques, ui.Bloque{Obj: ui.PilaBloques(izq...), Margen: tema.Espacio(6)}, ui.Bloque{Obj: der})
	} else {
		bloques = append(bloques, ui.Bloque{Obj: container.New(&dosColumnas{derecha: AnchoLateralSubir}, ui.PilaBloques(izq...), der)})
	}
	return Pagina(v, bloques...)
}

// avisoTono es el `<p class="bg-*-bg text-*-text rounded-md px-4 py-3">` de un aviso.
func avisoTono(v Vista, texto, fondo, tinta string) fyne.CanvasObject {
	caja := ui.NuevaCaja(tema.Color(fondo, v.Variante), transparente(), tema.RadioMD)
	return recuadroFino(caja, Parrafo(v, texto, tema.TextoSM, ui.Normal, tinta))
}

// medidorCuota es el Meter del espacio del plan, compartido con Drive.
func medidorCuota(v Vista, q api.CastQuota) fyne.CanvasObject {
	fraccion := 0.0
	if q.LimitBytes > 0 {
		fraccion = float64(q.UsedBytes) / float64(q.LimitBytes)
	}
	m := ui.NuevoMedidor(v.Traduce("upload.quota"), fraccion, i18n.FormatPercent(v.T.Locale(), fraccion))
	m.Cuanto = v.Traduce("upload.quotaText", i18n.Vars{"used": Tamano(v, q.UsedBytes), "limit": Tamano(v, q.LimitBytes), "cast": Tamano(v, q.CastBytes)})
	switch {
	case fraccion >= 1:
		m.Nota = v.Traduce("ui.meter.full")
	case fraccion >= 0.9:
		m.Nota = v.Traduce("ui.meter.almostFull")
	}
	return m
}

// zonaSoltar es el recuadro discontinuo de «arrastra vídeos aquí», que es también un
// botón para quien no arrastra. En táctil se oculta el título de arrastre
// (`pointer-coarse:hidden` de UploadApp.tsx).
func zonaSoltar(v Vista, d Subir) fyne.CanvasObject {
	token := "border-strong"
	if d.Arrastrando {
		token = "primary"
	}
	borde := ui.NuevoBordeDiscontinuo(2, tema.RadioMD, token)
	glifo := iconos.Trazo(iconos.Subir, 32, "text-subtle", v.Variante).Objeto()
	titulo := ui.Texto(v.Traduce("upload.drop"), tema.TextoMD, ui.SemiNegrita, tema.Color("text", v.Variante))
	if ui.EsTactil() || v.Movil {
		titulo.Hide()
	}
	elegir := ui.NuevoBoton(v.Traduce("upload.choose"), d.AlElegir).Con(ui.Primario, ui.TallaMD)
	elegir.Inerte = d.SinConexion
	// La ayuda enumera los formatos que se aceptan y en un teléfono no cabe en una
	// línea: se reparte centrada dentro del `px-6`, como el `<p>` de la web.
	ayuda := Parrafo(v, v.Traduce("upload.hint"), tema.TextoXS, ui.Normal, "text-muted")
	ayuda.Alineacion = fyne.TextAlignCenter
	botones := []fyne.CanvasObject{elegir}
	if d.AlGrabar != nil {
		botones = append(botones, ui.NuevoBoton(v.Traduce("record.title"), d.AlGrabar).Con(ui.Secundario, ui.TallaMD).ConIcono(iconos.Camara, iconos.TallaSM))
	}
	return container.New(&zonaLayout{}, borde, glifo, titulo, container.New(filaDeZona{}, botones...), ayuda)
}

// zonaLayout centra en columna el glifo, el título (si es visible), el botón y la ayuda
// dentro del borde, con `px-6 py-12 gap-3` (UploadApp.tsx).
type zonaLayout struct{}

func (zonaLayout) alto(objs []fyne.CanvasObject, ancho float32) float32 {
	h := 2*tema.Espacio(12) + 32 + tema.Espacio(3)
	if objs[2].Visible() {
		h += tema.TextoMD.Linea + tema.Espacio(3)
	}
	return h + zonaBotones(objs, ancho) + tema.Espacio(3) + zonaAyuda(objs, ancho)
}

// zonaBotones es el alto de los botones dentro del `px-6` de ese ancho.
func zonaBotones(objs []fyne.CanvasObject, ancho float32) float32 {
	if ancho <= 0 {
		return objs[3].MinSize().Height
	}
	return ui.AltoA(objs[3], max(ancho-2*tema.Espacio(6), 1))
}

// zonaAyuda es el alto de la ayuda dentro del `px-6` de ese ancho; sin ancho, una línea.
func zonaAyuda(objs []fyne.CanvasObject, ancho float32) float32 {
	if ancho <= 0 {
		return tema.TextoXS.Linea
	}
	return max(ui.AltoA(objs[4], max(ancho-2*tema.Espacio(6), 1)), tema.TextoXS.Linea)
}

func (z zonaLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, z.alto(objs, 0))
}

// AltoCon es el de la ayuda repartida a ese ancho.
func (z zonaLayout) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return z.alto(objs, ancho)
}

func (zonaLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
	y := tema.Espacio(12)
	objs[1].Move(fyne.NewPos((t.Width-32)/2, y))
	objs[1].Resize(fyne.NewSize(32, 32))
	y += 32 + tema.Espacio(3)
	if objs[2].Visible() {
		if texto, ok := objs[2].(*canvas.Text); ok {
			w := ui.Medir(texto.Text, tema.TextoMD, ui.SemiNegrita).Width
			ui.ColocarTexto(texto, tema.TextoMD, (t.Width-w)/2, y)
		}
		y += tema.TextoMD.Linea + tema.Espacio(3)
	}
	b := zonaBotones(objs, t.Width)
	objs[3].Move(fyne.NewPos(tema.Espacio(6), y))
	objs[3].Resize(fyne.NewSize(max(t.Width-2*tema.Espacio(6), 1), b))
	y += b + tema.Espacio(3)
	h := zonaAyuda(objs, t.Width)
	objs[4].Move(fyne.NewPos(tema.Espacio(6), y))
	objs[4].Resize(fyne.NewSize(max(t.Width-2*tema.Espacio(6), 1), h))
}

// filaDeZona son los botones de la zona, en fila y centrados; si no caben, uno debajo de
// otro (`flex-wrap justify-center gap-2`).
type filaDeZona struct{}

func (filaDeZona) cabe(objs []fyne.CanvasObject, ancho float32) bool {
	total := -tema.Espacio(2)
	for _, o := range objs {
		total += o.MinSize().Width + tema.Espacio(2)
	}
	return total <= ancho
}

func (f filaDeZona) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	alto := -tema.Espacio(2)
	for _, o := range objs {
		if f.cabe(objs, ancho) {
			return o.MinSize().Height
		}
		alto += o.MinSize().Height + tema.Espacio(2)
	}
	return alto
}

func (filaDeZona) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, objs[0].MinSize().Height)
}

func (f filaDeZona) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if !f.cabe(objs, t.Width) {
		y := float32(0)
		for _, o := range objs {
			m := o.MinSize()
			o.Move(fyne.NewPos((t.Width-m.Width)/2, y))
			o.Resize(m)
			y += m.Height + tema.Espacio(2)
		}
		return
	}
	total := -tema.Espacio(2)
	for _, o := range objs {
		total += o.MinSize().Width + tema.Espacio(2)
	}
	x := (t.Width - total) / 2
	for _, o := range objs {
		m := o.MinSize()
		o.Move(fyne.NewPos(x, 0))
		o.Resize(m)
		x += m.Width + tema.Espacio(2)
	}
}

// filaEnvio es un fichero de la cola (UploadQueue.tsx): el icono de su estado, el
// título editable, el nombre y el tamaño, la barra o el estado, y sus mandos.
func filaEnvio(v Vista, e Envio, d Subir) fyne.CanvasObject {
	glifo, tinta := iconos.Video, "text-subtle"
	switch e.Fase {
	case Fallida:
		glifo, tinta = iconos.Peligro, "danger-text"
	case Procesando:
		glifo, tinta = iconos.Tic, "success-text"
	case Esperando, Subiendo:
	}
	icono := iconos.Trazo(glifo, iconos.TallaSM, tinta, v.Variante).Objeto()
	var estado fyne.CanvasObject
	switch e.Fase {
	case Subiendo:
		fraccion := 0.0
		if e.Tamano > 0 {
			fraccion = float64(e.Enviado) / float64(e.Tamano)
		}
		estado = ui.NuevaBarraProgreso(v.Traduce("upload.uploading", i18n.Vars{"name": e.Titulo.Texto()}), fraccion)
	case Esperando:
		estado = Parrafo(v, v.Traduce("upload.waiting"), tema.TextoXS, ui.Normal, "text-muted")
	case Procesando:
		estado = Parrafo(v, v.Traduce("upload.processing"), tema.TextoXS, ui.Normal, "success-text")
	case Fallida:
		estado = Parrafo(v, e.Motivo, tema.TextoXS, ui.Normal, "danger-text")
	}
	if e.Fase == Fallida {
		e.Titulo.Inerte(true)
	}
	centro := ui.PilaBloques(
		ui.Bloque{Obj: e.Titulo, Margen: tema.Espacio(1.5)},
		ui.Bloque{Obj: Parrafo(v, e.Nombre+" · "+Tamano(v, e.Tamano), tema.TextoXS, ui.Normal, "text-subtle"), Margen: tema.Espacio(1.5)},
		ui.Bloque{Obj: estado},
	)
	var mandos []fyne.CanvasObject
	if e.Fase == Procesando && e.VideoID != "" {
		id := e.VideoID
		mandos = append(mandos, ui.NuevoBoton(v.Traduce("upload.edit"), func() {
			if d.AlEditar != nil {
				d.AlEditar(id)
			}
		}).Con(ui.Secundario, ui.TallaSM))
	}
	clave := e.Clave
	if e.Fase == Subiendo || e.Fase == Esperando {
		mandos = append(mandos, ui.NuevoBotonIcono(iconos.Cerrar, v.Traduce("upload.cancel"), func() {
			if d.AlCancelar != nil {
				d.AlCancelar(clave)
			}
		}))
	} else {
		mandos = append(mandos, ui.NuevoBotonIcono(iconos.Cerrar, v.Traduce("upload.remove"), func() {
			if d.AlQuitar != nil {
				d.AlQuitar(clave)
			}
		}))
	}
	fila := container.New(&filaCola{apilada: v.Ventana > 0 && v.Ventana < ui.CorteSM}, append([]fyne.CanvasObject{icono, centro}, mandos...)...)
	caja := ui.NuevaCaja(tema.Color("surface", v.Variante), tema.Color("border", v.Variante), tema.RadioMD)
	return recuadroFino(caja, fila)
}

// filaCola: por debajo de sm (`apilada`) apila [icono+centro] sobre los mandos alineados
// a la derecha (`flex-col gap-2 sm:flex-row sm:items-center sm:gap-4` de UploadQueue.tsx);
// desde sm, icono a la izquierda, centro estirado y mandos a la derecha.
type filaCola struct {
	apilada bool
}

func (filaCola) anchoMandos(objs []fyne.CanvasObject) float32 {
	w := float32(0)
	for i, o := range objs[2:] {
		if i > 0 {
			w += tema.Espacio(1)
		}
		w += o.MinSize().Width
	}
	return w
}

func (filaCola) altoMandos(objs []fyne.CanvasObject) float32 {
	h := float32(0)
	for _, o := range objs[2:] {
		h = max(h, o.MinSize().Height)
	}
	return h
}

func (f filaCola) MinSize(objs []fyne.CanvasObject) fyne.Size {
	h := objs[1].MinSize().Height
	if f.apilada {
		if hm := f.altoMandos(objs); hm > 0 {
			h += tema.Espacio(2) + hm
		}
	} else {
		h = max(h, f.altoMandos(objs))
	}
	return fyne.NewSize(0, h)
}

// AltoCon es el del centro al ancho que le queda, más la fila de mandos si va apilada.
func (f filaCola) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	xCentro := iconos.TallaSM + tema.Espacio(3)
	if f.apilada {
		hCentro := max(ui.AltoA(objs[1], max(ancho-xCentro, 1)), iconos.TallaSM+tema.Espacio(2))
		if hm := f.altoMandos(objs); hm > 0 {
			return hCentro + tema.Espacio(2) + hm
		}
		return hCentro
	}
	w := max(ancho-xCentro-f.anchoMandos(objs)-tema.Espacio(4), 1)
	return max(ui.AltoA(objs[1], w), f.altoMandos(objs))
}

func (f filaCola) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, tema.Espacio(2)))
	objs[0].Resize(fyne.NewSize(iconos.TallaSM, iconos.TallaSM))
	xCentro := iconos.TallaSM + tema.Espacio(3)
	if f.apilada {
		w := max(t.Width-xCentro, 0)
		hCentro := max(ui.AltoA(objs[1], max(w, 1)), iconos.TallaSM+tema.Espacio(2))
		objs[1].Move(fyne.NewPos(xCentro, 0))
		objs[1].Resize(fyne.NewSize(w, hCentro))
		hm := f.altoMandos(objs)
		y := hCentro + tema.Espacio(2)
		x := max(t.Width-f.anchoMandos(objs), 0)
		for _, o := range objs[2:] {
			m := o.MinSize()
			o.Move(fyne.NewPos(x, y+(hm-m.Height)/2))
			o.Resize(m)
			x += m.Width + tema.Espacio(1)
		}
		return
	}
	w := max(t.Width-xCentro-f.anchoMandos(objs)-tema.Espacio(4), 0)
	hCentro := ui.AltoA(objs[1], max(w, 1))
	objs[1].Move(fyne.NewPos(xCentro, 0))
	objs[1].Resize(fyne.NewSize(w, hCentro))
	x := xCentro + w + tema.Espacio(4)
	for _, o := range objs[2:] {
		m := o.MinSize()
		o.Move(fyne.NewPos(x, (t.Height-m.Height)/2))
		o.Resize(m)
		x += m.Width + tema.Espacio(1)
	}
}

// recuadroFino es el recuadro con `px-4 py-3`, el de las filas.
func recuadroFino(caja *ui.Caja, dentro fyne.CanvasObject) *fyne.Container {
	return ui.DentroDeCaja(caja, ui.MargenXY(tema.Espacio(4), tema.Espacio(3)), dentro)
}

// SelectorVisibilidad es el VisibilityPicker: la leyenda y los cuatro niveles como
// tarjetas de elección (ChoiceCard), cada una con lo que significa, en dos columnas.
// `leyenda` es su prop `leyenda`; vacía, «Quién puede verlo» (`visibility.label`).
func SelectorVisibilidad(v Vista, leyenda, elegida string, alElegir func(string)) fyne.CanvasObject {
	iconosVis := map[string]iconos.Icono{
		api.CastPublic: iconos.Globo, api.CastUnlisted: iconos.Enlace,
		api.CastOrg: iconos.Edificio, api.CastPeople: iconos.Usuarios,
	}
	tarjetas := make([]fyne.CanvasObject, len(api.CastVisibilidades))
	for i, vis := range api.CastVisibilidades {
		clave := claveVisibilidad(vis)
		c := ui.NuevaTarjetaEleccion(v.Traduce(clave), v.Traduce(clave+".description"), func() {
			if alElegir != nil {
				alElegir(vis)
			}
		})
		c.Icono, c.Densa, c.Elegida = iconosVis[vis], true, vis == elegida
		tarjetas[i] = c
	}
	if leyenda == "" {
		leyenda = v.Traduce("visibility.label")
	}
	// La `<legend class="mb-1.5 text-sm font-semibold">`: el `gap-2` del fieldset no la
	// separa (una leyenda no es hija del flex), así que la primera tarjeta va a 18 + 6.
	rotulo := ui.Texto(leyenda, tema.TextoSM, ui.SemiNegrita, tema.Color("text", v.Variante))
	return ui.PilaBloques(
		ui.Bloque{Obj: container.New(ui.FilaAuto{Derecha: 1, AlturaFila: tema.TextoSM.Linea}, rotulo), Margen: ui.HuecoGrupoCampo},
		ui.Bloque{Obj: container.New(&eleccionEnDos{}, tarjetas...)},
	)
}

// eleccionEnDos reparte las tarjetas en dos columnas con `gap-2` (una sola por debajo de
// 30rem), cada fila del alto de su tarjeta más alta a ese ancho.
type eleccionEnDos struct{}

func (eleccionEnDos) columnas(ancho float32) (int, float32) {
	if ancho < 30*tema.Rem {
		return 1, ancho
	}
	return 2, (ancho - HuecoFila) / 2
}

func (e eleccionEnDos) filas(objs []fyne.CanvasObject, ancho float32) []float32 {
	n, w := e.columnas(ancho)
	var altos []float32
	for i := 0; i < len(objs); i += n {
		h := float32(0)
		for j := i; j < min(i+n, len(objs)); j++ {
			if c, ok := objs[j].(*ui.TarjetaEleccion); ok {
				h = max(h, ui.AltoTarjetaEleccion(c, w))
			}
		}
		altos = append(altos, h)
	}
	return altos
}

func (e eleccionEnDos) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, e.AltoCon(objs, 40*tema.Rem))
}

// AltoCon es la suma de las filas y sus huecos.
func (e eleccionEnDos) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	total := float32(0)
	for i, h := range e.filas(objs, ancho) {
		if i > 0 {
			total += HuecoFila
		}
		total += h
	}
	return total
}

func (e eleccionEnDos) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	n, w := e.columnas(t.Width)
	y := float32(0)
	for f, h := range e.filas(objs, t.Width) {
		for c := range n {
			i := f*n + c
			if i >= len(objs) {
				break
			}
			if c, ok := objs[i].(*ui.TarjetaEleccion); ok {
				c.Ancho = w
			}
			objs[i].Move(fyne.NewPos(float32(c)*(w+HuecoFila), y))
			objs[i].Resize(fyne.NewSize(w, h))
		}
		y += h + HuecoFila
	}
}

// antesDeSubir es la tarjeta «Antes de subir» (UploadApp.tsx): los ficheros elegidos con
// su asa de arrastre (y menú accesible de posición) y botón de quitar, las calidades con
// lo que ocupará cada una y los botones de empezar o descartar.
func antesDeSubir(v Vista, d Subir) fyne.CanvasObject {
	filas := make([]fyne.CanvasObject, len(d.Preparados))
	bloques := make([]ui.Bloque, 0, len(d.Preparados)+2)
	for i, prep := range d.Preparados {
		fila := filaPreparadoSubir(v, d, i, prep, filas)
		filas[i] = fila
		bloques = append(bloques, ui.Bloque{Obj: fila, Margen: tema.Espacio(1)})
	}
	bloques[len(bloques)-1].Margen = tema.Espacio(4)
	empezar := ui.NuevoBoton(v.Traduce("upload.prepare.start"), d.AlEmpezar).Con(ui.Primario, ui.TallaMD)
	empezar.Inerte = d.SinConexion || (d.Calidades.Estimacion == nil && !d.Calidades.Error)
	descartar := ui.NuevoBoton(v.Traduce("upload.prepare.discard"), d.AlDescarte).Con(ui.Fantasma, ui.TallaMD)
	bloques = append(bloques,
		ui.Bloque{Obj: SelectorCalidades(v, d.Calidades), Margen: tema.Espacio(4)},
		ui.Bloque{Obj: Fila(empezar, descartar)},
	)
	// `<Card class="flex flex-col gap-4 p-4 sm:p-5">`: el título, a 16.
	return RecuadroCon(v, rellenoDesdeSM(v, tema.Espacio(4), rellenoRecuadro), tema.Espacio(4), v.Traduce("upload.prepare.title"), ui.PilaBloques(bloques...))
}

func filaPreparadoSubir(v Vista, d Subir, desde int, prep Preparado, filas []fyne.CanvasObject) fyne.CanvasObject {
	asa := ui.NuevaAsaArrastre(v.Traduce("upload.queue") + " · " + prep.Nombre)
	asa.Inerte = len(d.Preparados) < 2 || d.AlReordenar == nil
	asa.AlSoltar = func(pos fyne.Position) {
		if d.AlReordenar == nil {
			return
		}
		if hasta := destinoArrastrePreparado(filas, desde, pos); hasta != desde {
			d.AlReordenar(desde, hasta)
		}
	}
	asa.AlPulsar = func() {
		menuOrdenPreparado(v, d, desde, asa)
	}
	rotulo := ui.NuevoRotulo(prep.Nombre+" · "+Tamano(v, prep.Tamano), tema.TextoSM, ui.Normal, "text-muted")
	rotulo.Truncar = true
	quitar := ui.NuevoBoton(v.Traduce("upload.remove")+" · "+prep.Nombre, func() {
		switch {
		case d.AlQuitarPreparado != nil:
			d.AlQuitarPreparado(prep.Clave)
		case len(d.Preparados) == 1 && d.AlDescarte != nil:
			d.AlDescarte()
		}
	}).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Cerrar, iconos.TallaSM)
	quitar.SoloIcono = true
	quitar.Rotulo = quitar.Texto
	return container.New(filaPreparadoLayout{}, asa, rotulo, quitar)
}

func destinoArrastrePreparado(filas []fyne.CanvasObject, desde int, pos fyne.Position) int {
	drv := fyne.CurrentApp().Driver()
	hasta := desde
	for j, fila := range filas {
		if fila == nil {
			continue
		}
		fy := drv.AbsolutePositionForObject(fila).Y
		fh := fila.Size().Height
		if pos.Y >= fy && pos.Y <= fy+fh {
			return j
		}
		if j == 0 && pos.Y < fy {
			return 0
		}
		if j == len(filas)-1 && pos.Y > fy+fh {
			hasta = j
		}
	}
	return hasta
}

func menuOrdenPreparado(v Vista, d Subir, desde int, asa fyne.CanvasObject) {
	if d.AlReordenar == nil || len(d.Preparados) < 2 {
		return
	}
	elementos := make([]fyne.CanvasObject, 0, len(d.Preparados))
	for j, otro := range d.Preparados {
		destino := j
		e := ui.NuevoElementoMenu(strconv.Itoa(j+1)+" · "+otro.Nombre, 0, func() {
			if destino != desde {
				d.AlReordenar(desde, destino)
			}
		})
		e.Marcada = j == desde
		elementos = append(elementos, e)
	}
	m := ui.NuevoMenu(elementos...)
	m.Rotulo = v.Traduce("upload.queue")
	m.Mostrar(asa)
}

// filaPreparadoLayout alinea [asa, nombre truncado, quitar] con `gap-2` (`UploadApp.tsx`).
type filaPreparadoLayout struct{}

func (filaPreparadoLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	h := max(objs[0].MinSize().Height, max(objs[1].MinSize().Height, objs[2].MinSize().Height))
	return fyne.NewSize(objs[0].MinSize().Width+objs[2].MinSize().Width+2*tema.Espacio(2), h)
}

func (filaPreparadoLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	m0 := objs[0].MinSize()
	m2 := objs[2].MinSize()
	gap := tema.Espacio(2)
	objs[0].Move(fyne.NewPos(0, (t.Height-m0.Height)/2))
	objs[0].Resize(m0)
	objs[2].Move(fyne.NewPos(max(t.Width-m2.Width, 0), (t.Height-m2.Height)/2))
	objs[2].Resize(m2)
	x1 := m0.Width + gap
	w1 := max(t.Width-x1-m2.Width-gap, 0)
	m1 := objs[1].MinSize()
	objs[1].Move(fyne.NewPos(x1, (t.Height-m1.Height)/2))
	objs[1].Resize(fyne.NewSize(w1, m1.Height))
}
