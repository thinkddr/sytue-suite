// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Es el menú «Descargar» de la página de ver (en la web, components/DownloadDialog.tsx;
// su marcador de paridad es el de ver.go) y la sección «Conversiones» de Gestionar
// (components/ManageConversions.tsx; el marcador, el de gestionar.go).

package cast

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Convertir un vídeo a otros formatos (ADR 0061): el menú «Descargar» de Ver, que en
// el teléfono es una hoja, y la sección «Conversiones» de Gestionar. Las pantallas son
// funciones de sus datos; lo que se pide al servicio está en conversiones_app.go.

// Descargas son los datos del menú «Descargar»: el original y, si se puede, los demás
// formatos con el estado de cada conversión.
type Descargas struct {
	// Original es el formato del original; con Name vacío se dice solo «Original».
	Original api.CastFormat
	// BajandoOriginal: se está guardando el original.
	BajandoOriginal bool
	// Convertir enseña «Convertir a otro formato». No con los datos privados: se
	// convierte en el servidor a partir del original que guarda.
	Convertir bool
	// Lista es la de GET /conversions; nil mientras llega (Cargando) o si no llegó
	// (Error, con Reintentar).
	Lista    *api.CastConversions
	Cargando bool
	Error    string
	// Pidiendo y Bajando son los formatos con «Convertir» o «Descargar» en vuelo;
	// Errores, el texto bajo la fila de un formato (sin sitio, sin sonido, un fallo).
	Pidiendo, Bajando map[string]bool
	Errores           map[string]string

	AlOriginal   func()
	AlConvertir  func(formato string)
	AlBajar      func(formato string)
	AlReintentar func()
}

// RotuloOriginal es «Original (MOV)»; si no se sabe el formato, «Original» a secas.
// No hay clave para eso: se quita del texto traducido el hueco del formato y sus
// paréntesis, que es como lo escriben los 26 idiomas.
func RotuloOriginal(v Vista, nombre string) string {
	if nombre != "" {
		return v.Traduce("convert.original", i18n.Vars{"format": nombre})
	}
	const hueco = ""
	s := v.Traduce("convert.original", i18n.Vars{"format": hueco})
	antes, despues, ok := strings.Cut(s, hueco)
	if !ok {
		return s
	}
	antes = strings.TrimRight(antes, "  (（")
	despues = strings.TrimLeft(despues, ")）")
	return strings.TrimSpace(antes + despues)
}

// NotaFormato es lo que se dice debajo del nombre de un formato: solo el audio, los
// primeros segundos del GIF o que no se recodifica. Vacío, nada.
func NotaFormato(v Vista, f api.CastFormat) string {
	switch {
	case f.AudioOnly:
		return v.Traduce("convert.audioOnly")
	case f.MaxSeconds > 0:
		return v.Traduce("convert.gifNote", i18n.Vars{"seconds": f.MaxSeconds})
	case f.Remux:
		return v.Traduce("convert.remuxNote")
	}
	return ""
}

// CuerpoDescargas es el cuerpo del menú: el original con su ayuda y, debajo,
// «Convertir a otro formato» con una fila por formato.
func CuerpoDescargas(v Vista, d Descargas) fyne.CanvasObject {
	bajar := ui.NuevoBoton(v.Traduce("watch.download"), d.AlOriginal).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Descargar, iconos.TallaSM)
	bajar.Cargando = d.BajandoOriginal
	bloques := []ui.Bloque{{Obj: filaDescarga(v, RotuloOriginal(v, d.Original.Name), []lineaFila{{v.Traduce("convert.originalHint"), "text-muted"}}, bajar)}}
	if !d.Convertir {
		return ui.PilaBloques(bloques...)
	}
	bloques[0].Margen = tema.Espacio(5)
	bloques = append(bloques,
		ui.Bloque{Obj: Parrafo(v, v.Traduce("convert.title"), tema.TextoSM, ui.SemiNegrita, "text"), Margen: tema.Espacio(1)},
		ui.Bloque{Obj: Parrafo(v, v.Traduce("convert.hint"), tema.TextoXS, ui.Normal, "text-muted"), Margen: tema.Espacio(3)},
	)
	switch {
	case d.Lista == nil && d.Error != "":
		bloques = append(bloques, ui.Bloque{Obj: Fila(
			Parrafo(v, d.Error, tema.TextoSM, ui.Normal, "danger-text"),
			ui.NuevoBoton(v.Traduce("errors.retry"), d.AlReintentar).Con(ui.Secundario, ui.TallaSM))})
	case d.Lista == nil:
		r := ui.NuevaRueda(ui.LadoRueda, "text-muted", v.Variante)
		r.Rotulo = v.Traduce("ui.loading")
		bloques = append(bloques, ui.Bloque{Obj: container.New(ui.FilaAuto{}, r)})
	default:
		for i, f := range d.Lista.Formats {
			b := ui.Bloque{Obj: filaFormato(v, d, f)}
			if i < len(d.Lista.Formats)-1 {
				b.Margen = tema.Espacio(3)
			}
			bloques = append(bloques, b)
		}
	}
	return ui.PilaBloques(bloques...)
}

// filaFormato es un formato: su nombre, su nota y cómo está su conversión a la
// izquierda y, a la derecha, lo que se puede hacer.
func filaFormato(v Vista, d Descargas, f api.CastFormat) fyne.CanvasObject {
	sinSonido := f.AudioOnly && !d.Lista.HasAudio
	var lineas []lineaFila
	if n := NotaFormato(v, f); n != "" {
		lineas = append(lineas, lineaFila{n, "text-muted"})
	}
	if sinSonido {
		lineas = append(lineas, lineaFila{v.Traduce("convert.noAudio"), "text-muted"})
	}
	it, hay := d.Lista.Item(f.Format)
	if hay && !it.EnCurso() {
		// «Listo para descargar · 12,3 MB» o «No se ha podido convertir».
		estado, token := EstadoConversion(v, it)
		lineas = append(lineas, lineaFila{estado, token})
	}
	if e := d.Errores[f.Format]; e != "" {
		lineas = append(lineas, lineaFila{e, "danger-text"})
	}
	var mandos []fyne.CanvasObject
	switch {
	case hay && it.EnCurso():
		r := ui.NuevaRueda(ui.LadoRueda, "text-muted", v.Variante)
		r.Rotulo = v.Traduce("convert.converting")
		mandos = []fyne.CanvasObject{r, ui.Texto(v.Traduce("convert.converting"), tema.TextoXS, ui.Normal, tema.Color("text-muted", v.Variante))}
	case hay && it.Status == api.CastConversionReady:
		bajar := ui.NuevoBoton(v.Traduce("watch.download"), func() { llamar(d.AlBajar, f.Format) }).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Descargar, iconos.TallaSM)
		bajar.Cargando = d.Bajando[f.Format]
		bajar.Inerte = it.DownloadURL == ""
		mandos = []fyne.CanvasObject{bajar}
	default:
		// Sin conversión, «Convertir»; si falló, «Reintentar».
		clave := "convert.start"
		if hay {
			clave = "errors.retry"
		}
		pedir := ui.NuevoBoton(v.Traduce(clave), func() { llamar(d.AlConvertir, f.Format) }).Con(ui.Secundario, ui.TallaSM)
		pedir.Cargando = d.Pidiendo[f.Format]
		pedir.Inerte = sinSonido
		mandos = []fyne.CanvasObject{pedir}
	}
	return filaDescarga(v, f.Name, lineas, mandos...)
}

func llamar(f func(string), formato string) {
	if f != nil {
		f(formato)
	}
}

// lineaFila es una línea `text-xs` bajo el nombre de una fila, con su token.
type lineaFila struct{ texto, token string }

// filaDescarga es una fila del menú: el nombre (`text-sm font-medium`), sus líneas
// debajo (`text-xs`) y los mandos a la derecha. Si no caben al lado, van debajo
// (`flex-wrap`).
func filaDescarga(v Vista, nombre string, lineas []lineaFila, mandos ...fyne.CanvasObject) fyne.CanvasObject {
	texto := make([]ui.Bloque, 1, 1+len(lineas))
	texto[0] = ui.Bloque{Obj: Parrafo(v, nombre, tema.TextoSM, ui.Medio, "text")}
	for _, l := range lineas {
		texto[len(texto)-1].Margen = tema.Espacio(0.5)
		texto = append(texto, ui.Bloque{Obj: Parrafo(v, l.texto, tema.TextoXS, ui.Normal, l.token)})
	}
	derecha := container.New(ui.FilaAuto{Hueco: HuecoFila, Derecha: len(mandos)}, mandos...)
	return container.New(filaPartible{}, ui.PilaBloques(texto...), derecha)
}

// filaPartible es `flex flex-wrap items-center justify-between gap-x-4 gap-y-2` con la
// izquierda `min-w-40 flex-1`: el texto se lleva lo que dejan los mandos, y si le
// quedan menos de 10rem, los mandos bajan a su propia línea, a la izquierda.
type filaPartible struct{}

const minTextoFila = 10 * tema.Rem

func (filaPartible) partida(objs []fyne.CanvasObject, ancho float32) bool {
	return ancho-objs[1].MinSize().Width-tema.Espacio(4) < minTextoFila
}

func (f filaPartible) MinSize(objs []fyne.CanvasObject) fyne.Size {
	d := objs[1].MinSize()
	return fyne.NewSize(d.Width, max(objs[0].MinSize().Height, d.Height))
}

// AltoCon es el del texto repartido a lo que le queda, o el texto y los mandos uno
// encima del otro si van partidos.
func (f filaPartible) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	d := objs[1].MinSize()
	if f.partida(objs, ancho) {
		return ui.AltoA(objs[0], ancho) + tema.Espacio(2) + d.Height
	}
	return max(ui.AltoA(objs[0], ancho-d.Width-tema.Espacio(4)), d.Height)
}

func (f filaPartible) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	d := objs[1].MinSize()
	if f.partida(objs, t.Width) {
		h := ui.AltoA(objs[0], t.Width)
		objs[0].Move(fyne.NewPos(0, 0))
		objs[0].Resize(fyne.NewSize(t.Width, h))
		objs[1].Move(fyne.NewPos(0, h+tema.Espacio(2)))
		objs[1].Resize(fyne.NewSize(min(d.Width, t.Width), d.Height))
		return
	}
	w := t.Width - d.Width - tema.Espacio(4)
	h := ui.AltoA(objs[0], w)
	alto := max(h, d.Height)
	objs[0].Move(fyne.NewPos(0, (alto-h)/2))
	objs[0].Resize(fyne.NewSize(w, h))
	objs[1].Move(fyne.NewPos(t.Width-d.Width, (alto-d.Height)/2))
	objs[1].Resize(d)
}

// ---- Gestionar ----

// TarjetaConversiones son los datos de la sección «Conversiones» de Gestionar: las
// que hay, con su estado y su tamaño, y «Borrar la conversión».
type TarjetaConversiones struct {
	Lista api.CastConversions
	// Error: no se pudo leer la lista (con Reintentar).
	Error        string
	Borrando     map[string]bool
	AlBorrar     func(formato string)
	AlReintentar func()
}

// EstadoConversion es «Listo para descargar · 12,3 MB», «Convirtiendo…» o «No se ha
// podido convertir», y su token.
func EstadoConversion(v Vista, it api.CastConversion) (string, string) {
	switch {
	case it.EnCurso():
		return v.Traduce("convert.converting"), "text-muted"
	case it.Status == api.CastConversionReady:
		s := v.Traduce("convert.ready")
		if it.Bytes > 0 {
			s += " · " + Tamano(v, it.Bytes)
		}
		return s, "text-muted"
	}
	return v.Traduce("convert.failed"), "danger-text"
}

// NombreFormato es el nombre técnico de un formato de la lista (MP4, GIF…); si el
// servicio no lo trae, el formato en mayúsculas.
func NombreFormato(l api.CastConversions, formato string) string {
	if f, ok := l.Formato(formato); ok && f.Name != "" {
		return f.Name
	}
	return strings.ToUpper(formato)
}

// tarjetaConversiones es la sección: una fila por conversión, o que aún no hay.
func tarjetaConversiones(v Vista, d TarjetaConversiones) fyne.CanvasObject {
	var bloques []ui.Bloque
	switch {
	case d.Error != "":
		bloques = append(bloques, ui.Bloque{Obj: Fila(
			Parrafo(v, d.Error, tema.TextoSM, ui.Normal, "danger-text"),
			ui.NuevoBoton(v.Traduce("errors.retry"), d.AlReintentar).Con(ui.Secundario, ui.TallaSM))})
	case len(d.Lista.Items) == 0:
		bloques = append(bloques, ui.Bloque{Obj: Parrafo(v, v.Traduce("manage.conversionsEmpty"), tema.TextoXS, ui.Normal, "text-muted")})
	}
	for i, it := range d.Lista.Items {
		if d.Error != "" {
			break
		}
		formato := it.Format
		estado, token := EstadoConversion(v, it)
		borrar := ui.NuevoBoton(v.Traduce("convert.delete"), func() { llamar(d.AlBorrar, formato) }).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Papelera, iconos.TallaSM)
		borrar.Cargando = d.Borrando[formato]
		// Mientras se convierte no se puede borrar (409 conversion_running).
		borrar.Inerte = it.Status == api.CastConversionRunning
		b := ui.Bloque{Obj: filaDescarga(v, NombreFormato(d.Lista, formato), []lineaFila{{estado, token}}, borrar)}
		if i < len(d.Lista.Items)-1 {
			b.Margen = tema.Espacio(3)
		}
		bloques = append(bloques, b)
	}
	return Recuadro(v, v.Traduce("manage.conversions"), ui.PilaBloques(bloques...))
}
