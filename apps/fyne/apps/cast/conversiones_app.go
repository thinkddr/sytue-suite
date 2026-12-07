// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"context"
	"errors"
	"net/http"
	"path"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Las conversiones en la app viva: el menú «Descargar» de Ver, que baja el original o
// pide y baja otro formato, y la sección «Conversiones» de Gestionar, que las borra.
// Las pantallas son funciones de sus datos (conversiones.go).

// cadaConversion es cada cuánto se vuelve a pedir la lista mientras alguna se
// convierte, como la web.
const cadaConversion = 4 * time.Second

// estadoConversiones es la lista de un vídeo y lo que está en vuelo.
type estadoConversiones struct {
	id       string
	lista    *api.CastConversions
	cargando bool
	fallo    error
	// pidiendo, bajando y borrando son los formatos con algo en vuelo; errores, el
	// texto que se enseña bajo un formato.
	pidiendo, bajando, borrando map[string]bool
	errores                     map[string]string
	bajandoOriginal             bool
	// parar corta el sondeo de cada 4 s; nil, no se sondea.
	parar chan struct{}
}

// pararSondeo deja de pedir la lista.
func (c *estadoConversiones) pararSondeo() {
	if c.parar != nil {
		close(c.parar)
		c.parar = nil
	}
}

// poner apunta `formato` en un mapa que puede no existir aún.
func poner[T any](m map[string]T, formato string, v T) map[string]T {
	if m == nil {
		m = map[string]T{}
	}
	m[formato] = v
	return m
}

// puedeConvertir: se convierte en el servidor, con sesión y sin los datos privados,
// cuyo original no está allí (o está congelado en la bóveda).
func (a *App) puedeConvertir() bool {
	return a.cli != nil && !a.cli.UsesPrivateData() && a.dentro()
}

// conversionesCerradas son los fallos que no se enseñan: sin permiso, el vídeo aún no
// está listo o la cuenta está en la bóveda. Entonces no se ofrece convertir.
func conversionesCerradas(err error) bool {
	if errors.Is(err, api.ErrPrivateCastOperation) {
		return true
	}
	var e *api.Error
	if !errors.As(err, &e) {
		return false
	}
	switch e.Status {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict:
		return true
	}
	return false
}

// textoDeConversion es lo que se dice bajo un formato que no se pudo pedir: sin sitio
// en el plan (con lo que queda), sin sonido o el fallo de siempre.
func (a *App) textoDeConversion(err error) string {
	if quedan, ok := api.CastQuotaAvailable(err); ok {
		s := a.v.Traduce("quality.overQuota")
		if quedan > 0 {
			s += " " + a.v.Traduce("quality.available", i18n.Vars{"available": Tamano(a.v, quedan)})
		}
		return s
	}
	var e *api.Error
	if errors.As(err, &e) && e.Code() == api.CastErrNoAudio {
		return a.v.Traduce("convert.noAudio")
	}
	return textoDeFallo(a.v, err)
}

// sondearConversiones pide la lista cada 4 s mientras alguna esté en curso y `abierta`
// (el menú sigue abierto, se sigue en Gestionar); si no, para.
func (a *App) sondearConversiones(c *estadoConversiones, abierta bool, pedir func()) {
	if !abierta || c.lista == nil || !c.lista.EnCurso() {
		c.pararSondeo()
		return
	}
	if c.parar != nil {
		return
	}
	c.parar = make(chan struct{})
	a.sondearHasta(c.parar, cadaConversion, func() bool { return !c.cargando }, pedir)
}

// ---- Ver: el menú «Descargar» ----

// abrirDescargas abre el menú: el original y, si se puede, «Convertir a otro formato»,
// cuya lista se pide al abrir.
func (a *App) abrirDescargas() {
	if a.ver.play == nil || a.ver.play.DownloadURL == "" || a.Guardar == nil {
		return
	}
	a.ver.conv.pararSondeo()
	a.ver.conv = estadoConversiones{id: a.ver.id}
	if a.w != nil {
		d := ui.NuevoDialogo(a.v.Traduce("watch.download"), ui.AlAncho(anchoDialogo(a), CuerpoDescargas(a.v, a.datosDescargas())))
		d.RotuloCerrar = a.v.Traduce("ui.close")
		d.AlCerrar = a.cerrarDescargas
		a.ver.descargas = d
		d.Mostrar(a.w.Canvas())
	}
	a.pedirConversiones()
}

// cerrarDescargas cierra el menú y deja de sondear.
func (a *App) cerrarDescargas() {
	a.ver.conv.pararSondeo()
	if d := a.ver.descargas; d != nil {
		a.ver.descargas = nil
		d.Cerrar()
	}
}

// repintarDescargas rehace el cuerpo del menú, si está abierto.
func (a *App) repintarDescargas() {
	if d := a.ver.descargas; d != nil {
		d.CambiarCuerpo(ui.AlAncho(anchoDialogo(a), CuerpoDescargas(a.v, a.datosDescargas())))
	}
}

// datosDescargas son los del menú.
func (a *App) datosDescargas() Descargas {
	c := a.ver.conv
	d := Descargas{
		BajandoOriginal: c.bajandoOriginal,
		Convertir:       a.puedeConvertir() && (c.fallo == nil || c.lista != nil || !conversionesCerradas(c.fallo)),
		Lista:           c.lista, Cargando: c.cargando,
		Pidiendo: c.pidiendo, Bajando: c.bajando, Errores: c.errores,
		AlOriginal: a.descargarOriginal, AlConvertir: a.convertir, AlBajar: a.bajarConversion,
		AlReintentar: a.pedirConversiones,
	}
	if c.lista != nil {
		d.Original = c.lista.Original
	}
	if c.lista == nil && c.fallo != nil && !c.cargando {
		d.Error = textoDeFallo(a.v, c.fallo)
	}
	return d
}

// pedirConversiones trae la lista del vídeo que se ve. Si alguna se está convirtiendo,
// la vuelve a pedir cada 4 s mientras el menú siga abierto.
func (a *App) pedirConversiones() {
	c := &a.ver.conv
	if !a.puedeConvertir() || c.cargando || a.ver.id == "" {
		return
	}
	gen, id := a.gen, a.ver.id
	c.cargando = true
	a.repintarDescargas()
	a.lanzar(func() {
		cx, fin := ctx()
		defer fin()
		l, err := a.cli.Conversions(cx, id)
		a.hilo(gen, func() {
			c := &a.ver.conv
			if c.id != id {
				return
			}
			c.cargando = false
			switch {
			case err == nil:
				c.lista, c.fallo = &l, nil
			case c.lista == nil:
				// Si ya había lista (un sondeo que falla), se sigue enseñando esa.
				c.fallo = err
			}
			a.sondearConversiones(c, a.ver.descargas != nil, a.pedirConversiones)
			a.repintarDescargas()
		})
	})
}

// convertir pide un formato (o lo vuelve a pedir si falló). 507 dice que no cabe en
// el plan; 422, que el vídeo no tiene sonido.
func (a *App) convertir(formato string) {
	c := &a.ver.conv
	if !a.puedeConvertir() || c.pidiendo[formato] {
		return
	}
	gen, id := a.gen, a.ver.id
	c.pidiendo = poner(c.pidiendo, formato, true)
	delete(c.errores, formato)
	a.repintarDescargas()
	a.lanzar(func() {
		cx, fin := ctx()
		defer fin()
		it, err := a.cli.Convert(cx, id, formato)
		a.hilo(gen, func() {
			c := &a.ver.conv
			if c.id != id {
				return
			}
			delete(c.pidiendo, formato)
			var e *api.Error
			switch {
			case err == nil && c.lista != nil:
				c.lista.Poner(it)
			case err != nil:
				c.errores = poner(c.errores, formato, a.textoDeConversion(err))
				if errors.As(err, &e) && e.Code() == api.CastErrNoAudio && c.lista != nil {
					c.lista.HasAudio = false
				}
			}
			a.sondearConversiones(c, a.ver.descargas != nil, a.pedirConversiones)
			a.repintarDescargas()
		})
	})
}

// descargarOriginal baja el original con su extensión de verdad.
func (a *App) descargarOriginal() {
	c := &a.ver.conv
	if a.ver.play == nil || c.bajandoOriginal {
		return
	}
	ext := ""
	if c.lista != nil {
		ext = c.lista.Original.Extension
	}
	id := a.ver.id
	c.bajandoOriginal = true
	a.repintarDescargas()
	a.bajar(a.ver.play.DownloadURL, ext, func() {
		if a.ver.conv.id == id {
			a.ver.conv.bajandoOriginal = false
		}
	})
}

// bajarConversion baja un formato ya convertido.
func (a *App) bajarConversion(formato string) {
	c := &a.ver.conv
	if c.lista == nil || c.bajando[formato] {
		return
	}
	it, ok := c.lista.Item(formato)
	if !ok || it.DownloadURL == "" {
		return
	}
	ext := ""
	if f, ok := c.lista.Formato(formato); ok {
		ext = f.Extension
	}
	id := a.ver.id
	c.bajando = poner(c.bajando, formato, true)
	a.repintarDescargas()
	a.bajar(it.DownloadURL, ext, func() {
		if a.ver.conv.id == id {
			delete(a.ver.conv.bajando, formato)
		}
	})
}

// bajar deja un fichero de /media en la carpeta de descargas como «<título><ext>» y
// dice dónde. `hecho` va en el hilo de la interfaz, antes de repintar el menú.
func (a *App) bajar(ruta, ext string, hecho func()) {
	if a.Guardar == nil || a.cli == nil {
		hecho()
		a.repintarDescargas()
		return
	}
	titulo, gen := a.ver.video.Title, a.gen
	a.lanzar(func() {
		// Sin tope de tiempo: un original de gigas tarda.
		m, err := a.cli.Media(context.Background(), ruta)
		var donde string
		if err == nil {
			donde, err = a.Guardar(nombreDescarga(titulo, extensionDescarga(ext, m.Type(), ruta)), m)
			_ = m.Close()
		}
		a.hilo(gen, func() {
			hecho()
			a.repintarDescargas()
			if err != nil {
				a.avisar(ui.AvisoPeligro, textoDeFallo(a.v, err))
			} else {
				a.avisar(ui.AvisoExito, donde) // la ruta del fichero guardado: se entiende sola
			}
		})
	})
}

// extensionDescarga es con la que se guarda: la que dice la lista de conversiones; si
// no, la del Content-Type de la respuesta; si no, la de la ruta (los datos privados
// guardan el original con la suya). Si no se sabe nada, «.mp4», lo de antes.
func extensionDescarga(ext, tipo, ruta string) string {
	if ext != "" {
		return ext
	}
	if e := api.CastExtensionDeTipo(tipo); e != "" {
		return e
	}
	ruta, _, _ = strings.Cut(ruta, "?")
	if api.CastEsOriginal(ruta) {
		return strings.ToLower(path.Ext(ruta))
	}
	return ".mp4"
}

// ---- Gestionar: la sección «Conversiones» ----

// conConversiones: solo un vídeo listo tiene original del que convertir, y no con los
// datos privados.
func (a *App) conConversiones() bool {
	return a.cli != nil && !a.cli.UsesPrivateData() && a.ges.video.Status == api.CastStatusReady
}

// pedirConversionesGestion trae las conversiones del vídeo que se gestiona y, si
// alguna está en curso, las vuelve a pedir cada 4 s mientras se siga en la página.
func (a *App) pedirConversionesGestion() {
	c := &a.ges.conv
	if !a.conConversiones() || c.cargando {
		return
	}
	gen, id := a.gen, a.ges.id
	c.id, c.cargando = id, true
	a.lanzar(func() {
		cx, fin := ctx()
		defer fin()
		l, err := a.cli.Conversions(cx, id)
		a.hilo(gen, func() {
			c := &a.ges.conv
			c.cargando = false
			switch {
			case err == nil:
				c.lista, c.fallo = &l, nil
			case c.lista == nil:
				c.fallo = err
			}
			a.sondearConversiones(c, true, a.pedirConversionesGestion)
			a.pintar()
		})
	})
}

// tarjetaConversiones son los datos de la sección; nil, no se enseña (un vídeo que no
// está listo, los datos privados, sin permiso o mientras llega la lista).
func (a *App) tarjetaConversiones() *TarjetaConversiones {
	c := a.ges.conv
	if !a.conConversiones() {
		return nil
	}
	t := &TarjetaConversiones{Borrando: c.borrando, AlBorrar: a.confirmarBorrarConversion, AlReintentar: a.pedirConversionesGestion}
	switch {
	case c.lista != nil:
		t.Lista = *c.lista
	case c.fallo != nil && !conversionesCerradas(c.fallo):
		t.Error = textoDeFallo(a.v, c.fallo)
	default:
		return nil
	}
	return t
}

// confirmarBorrarConversion pregunta antes de borrar, como «Quitar calidades»: lo
// borrado no vuelve sin convertirlo otra vez.
func (a *App) confirmarBorrarConversion(formato string) {
	l := a.ges.conv.lista
	if l == nil {
		return
	}
	it, ok := l.Item(formato)
	if !ok {
		return
	}
	estado, _ := EstadoConversion(a.v, it)
	verbo := a.v.Traduce("convert.delete")
	a.confirmar(verbo, NombreFormato(*l, formato)+" · "+estado, verbo, func() { a.borrarConversion(formato) })
}

// borrarConversion borra una conversión. Si el servicio no la deja borrar (409, se
// está convirtiendo), se vuelve a pedir la lista para enseñar cómo está.
func (a *App) borrarConversion(formato string) {
	c := &a.ges.conv
	if a.cli == nil || c.borrando[formato] {
		return
	}
	gen, id := a.gen, a.ges.id
	c.borrando = poner(c.borrando, formato, true)
	a.pintar()
	a.lanzar(func() {
		cx, fin := ctx()
		defer fin()
		err := a.cli.DeleteConversion(cx, id, formato)
		a.hilo(gen, func() {
			c := &a.ges.conv
			delete(c.borrando, formato)
			if err != nil {
				a.avisar(ui.AvisoPeligro, textoDeFallo(a.v, err))
				a.pedirConversionesGestion()
			} else {
				if c.lista != nil {
					c.lista.Quitar(formato)
				}
				a.avisar(ui.AvisoExito, a.v.Traduce("convert.deleted"))
			}
			a.pintar()
		})
	})
}
