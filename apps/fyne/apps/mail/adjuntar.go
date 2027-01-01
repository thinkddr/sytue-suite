// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Adjuntar ficheros
//
// El menú y soltar encima del redactor siguen el mismo camino: entran los que se pueden y se
// nombran los que no, y las fotos grandes se ofrecen reducidas.

// topeAdjunto es `MAX_ATTACHMENT_BYTES` y `MAX_IMAGEN_EMBEBIDA` de ComposeModal.tsx
// (2 GiB por fichero). Es variable de paquete para probarlo sin escribir ficheros de 2 GiB.
var topeAdjunto int64 = 2048 << 20

// errAdjuntoMuyGrande indica que un fichero supera `topeAdjunto`.
var errAdjuntoMuyGrande = errors.New("adjunto demasiado grande")

func topeAdjuntoMB() int64 {
	return max(topeAdjunto>>20, 1)
}

// SoltarFicheros adjunta lo soltado al redactor que esté delante. Sin él, devuelve false y
// quien lo llama hace lo de siempre.
func (b *Buzon) SoltarFicheros(uris []fyne.URI) bool {
	if !b.redactando() || b.redaccion.r == nil {
		return false
	}
	rutas := make([]string, 0, len(uris))
	for _, u := range uris {
		if u.Scheme() == "file" {
			rutas = append(rutas, u.Path())
		}
	}
	b.Arrastrar(false)
	if rd := b.redaccion; !rd.enviando && !rd.r.Bloqueado && (!rd.guardando || rd.auto) {
		b.adjuntarRutas(rd, rutas)
	}
	return true
}

// Arrastrar avisa de ficheros arrastrándose por encima de la ventana.
func (b *Buzon) Arrastrar(encima bool) {
	if b.redactando() && b.redaccion.r != nil {
		b.redaccion.r.Arrastrar(encima && !b.redaccion.r.Bloqueado)
	}
}

// esperaAdjuntar es lo que se espera a los demás ficheros de la misma tanda.
const esperaAdjuntar = 250 * time.Millisecond

// AdjuntarANuevo abre un correo nuevo con esos ficheros del equipo: «Abrir con» y «Enviar con
// Sytue Mail» del gestor de ficheros. El sistema los entrega de uno en uno, así que se juntan
// los que llegan seguidos: cinco ficheros son un correo, no cinco. No envía nada.
func (b *Buzon) AdjuntarANuevo(rutas ...string) {
	b.porAdjuntar = append(b.porAdjuntar, rutas...)
	if b.pararAdjuntar != nil {
		b.pararAdjuntar()
	}
	b.pararAdjuntar = b.Esperar(esperaAdjuntar, func() {
		juntas := b.porAdjuntar
		b.porAdjuntar = nil
		if len(juntas) > 0 {
			de := b.deCompartido()
			b.empezar(Borrador{De: de, Cuerpo: ConFirma("", b.firmaDe(de), false), Rutas: juntas})
		}
	})
}

// adjuntarRutas pregunta una vez por la tanda si las fotos grandes se reducen, y adjunta.
func (b *Buzon) adjuntarRutas(rd *redaccion, rutas []string) {
	if len(rutas) == 0 || !b.redaccionVigente(rd) {
		return
	}
	pedir(b, func(context.Context) (int64, error) {
		var peso int64
		for _, r := range rutas {
			if f, err := os.Stat(r); err == nil && f.Mode().IsRegular() && f.Size() <= topeAdjunto && sePuedeReducir(r, f.Size()) {
				peso += f.Size()
			}
		}
		return peso, nil
	}, func(peso int64, _ error) {
		if peso == 0 {
			b.leerRutas(rd, rutas, false)
			return
		}
		b.preguntarPorFotos(peso, func(reducir bool) { b.leerRutas(rd, rutas, reducir) })
	})
}

// preguntarPorFotos es «¿Reducir las fotos?». Cerrarla es dejarlas como están.
func (b *Buzon) preguntarPorFotos(peso int64, sigue func(reducir bool)) {
	t, lienzo := b.P.T, b.P.Lienzo()
	if lienzo == nil {
		sigue(false)
		return
	}
	cuerpo := ui.NuevoParrafo(t.T("compose.photoBody", i18n.Vars{"size": i18n.FormatBytes(b.P.Locale, float64(peso))}),
		tema.TextoSM, ui.Normal, "text", tema.De(fyne.CurrentApp().Settings().ThemeVariant())).
		A(AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width))
	var d *ui.Dialogo
	d = ui.Confirmacion(t.T("compose.photoTitle", nil), t.T("compose.photoKeep", nil), t.T("compose.photoReduce", nil), false, cuerpo,
		func() { d.Cerrar(); sigue(false) }, func() { d.Cerrar(); sigue(true) })
	d.RotuloCerrar = t.T("ui.close", nil)
	d.Mostrar(lienzo)
}

// lectura es lo que sale de una tanda: lo adjuntado, los nombres de lo que no se pudo, y lo
// que ocupaban y ocupan las fotos reducidas.
type lectura struct {
	as    []eml.Adjunto
	fuera []string
	fotos reducidas
}

// leerRutas las lee con su fila cargando en el redactor; «Enviar» espera a que acabe.
func (b *Buzon) leerRutas(rd *redaccion, rutas []string, reducir bool) {
	if !b.redaccionVigente(rd) {
		return
	}
	pendientes := make([]string, len(rutas))
	for i, r := range rutas {
		pendientes[i] = filepath.Base(r)
	}
	rd.r.Preparando = append(rd.r.Preparando, pendientes...)
	rd.preparando++
	rd.r.relayout()
	b.pintarBotonesRedactor(rd)
	pedir(b, func(context.Context) (lectura, error) {
		as, fuera, fotos := leerAdjuntos(rutas, reducir)
		return lectura{as, fuera, fotos}, nil
	}, func(l lectura, _ error) {
		rd.preparando--
		for _, nombre := range pendientes {
			if idx := slices.Index(rd.r.Preparando, nombre); idx >= 0 {
				rd.r.Preparando = slices.Delete(rd.r.Preparando, idx, idx+1)
			}
		}
		b.pintarBotonesRedactor(rd)
		if !b.redaccionVigente(rd) {
			return
		}
		if len(l.as) > 0 {
			rd.r.Adjuntar(l.as...)
		} else {
			rd.r.relayout()
		}
		if len(l.fotos.enteras) > 0 { // se había dicho que irían sin la ubicación
			b.avisar(ui.AvisoAdvertencia, "compose.photoKept", i18n.Vars{"names": i18n.FormatList(b.P.Locale, l.fotos.enteras)})
		}
		if l.fotos.antes > 0 {
			t, loc := b.P.T, b.P.Locale
			b.P.Avisar(ui.AvisoExito, t.T("compose.photoReduced", i18n.Vars{
				"before": i18n.FormatBytes(loc, float64(l.fotos.antes)), "after": i18n.FormatBytes(loc, float64(l.fotos.despues)),
			}), "")
		}
		b.avisarFuera(l.fuera)
		if rd.siguiente != nil {
			b.cerrarGuardando(rd) // otro correo esperaba a que acabara la lectura
		}
	})
}

// avisarFuera nombra los ficheros que no se han podido adjuntar.
func (b *Buzon) avisarFuera(nombres []string) {
	if len(nombres) > 0 {
		b.avisar(ui.AvisoPeligro, "compose.attachSkipped", i18n.Vars{"names": i18n.FormatList(b.P.Locale, nombres)})
	}
}

// leerAdjuntos lee cada ruta como `fileToAttachment`: su nombre, su tipo (por la extensión;
// si no se sabe, `application/octet-stream`) y su contenido, y devuelve aparte los nombres de
// las que no se pueden leer o superan `topeAdjunto` (`MAX_ATTACHMENT_BYTES`). De una en una:
// con diez fotos a la vez, un teléfono se queda sin memoria.
func leerAdjuntos(rutas []string, reducir bool) (as []eml.Adjunto, fuera []string, fotos reducidas) {
	for _, r := range rutas {
		nombre := filepath.Base(r)
		// Un dispositivo o una tubería (`/dev/zero`) no se acaba nunca de leer, y lo que
		// supera el tope no se carga en memoria.
		fi, err := os.Stat(r)
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > topeAdjunto {
			fuera = append(fuera, nombre)
			continue
		}
		datos, err := os.ReadFile(r)
		if err != nil || int64(len(datos)) > topeAdjunto {
			fuera = append(fuera, nombre)
			continue
		}
		if reducir && sePuedeReducir(r, int64(len(datos))) {
			// Si no se puede, entra la original: adjuntarla importa más.
			if x, err := reducirFoto(datos); err == nil {
				fotos.antes, fotos.despues = fotos.antes+len(datos), fotos.despues+len(x)
				datos = x
			} else {
				fotos.enteras = append(fotos.enteras, nombre)
			}
		}
		as = append(as, eml.Adjunto{Nombre: nombre, Tipo: tipoPorExtension(r), Datos: datos})
	}
	return as, fuera, fotos
}

// leerImagenes lee solo las imágenes que caben en `topeAdjunto` (`insertarImagenLocal` de
// ComposeModal.tsx): las demasiado grandes no se cargan en memoria y devuelven grandes=true.
func leerImagenes(rutas []string) (as []eml.Adjunto, fuera []string, grandes bool) {
	for _, r := range rutas {
		nombre := filepath.Base(r)
		fi, err := os.Stat(r)
		if err != nil || !fi.Mode().IsRegular() {
			fuera = append(fuera, nombre)
			continue
		}
		tipo := tipoPorExtension(r)
		if !strings.HasPrefix(tipo, "image/") {
			continue
		}
		if fi.Size() > topeAdjunto {
			grandes = true
			continue
		}
		datos, err := os.ReadFile(r)
		if err != nil {
			fuera = append(fuera, nombre)
			continue
		}
		if int64(len(datos)) > topeAdjunto {
			grandes = true
			continue
		}
		as = append(as, eml.Adjunto{Nombre: nombre, Tipo: tipo, Datos: datos})
	}
	return as, fuera, grandes
}

// ---- «Suelta para adjuntar» ----

// capaSoltar tapa el redactor mientras hay ficheros por encima.
type capaSoltar = fyne.Container

func nuevaCapaSoltar(texto string) *capaSoltar {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	velo := tema.Color("surface", v)
	velo.A = 0xf5 // con más transparencia, el rótulo se mezcla con lo escrito debajo
	fondo := canvas.NewRectangle(velo)
	fondo.StrokeColor, fondo.StrokeWidth = tema.Color("primary", v), 2*tema.Borde
	fondo.CornerRadius = tema.Forma("radius-control")
	return container.NewStack(fondo, container.NewCenter(container.New(ui.Fila{Hueco: tema.Espacio(2)},
		Glifo(ClipD, 18, "primary-text", v).Objeto(),
		ui.NuevoRotulo(texto, tema.TextoSM, ui.Medio, "primary-text"))))
}
