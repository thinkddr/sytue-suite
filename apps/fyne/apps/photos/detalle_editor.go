// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"image"
	"math"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// # De cerca, con sus píxeles
//
// Al ampliar se acaban los de la que está pintada, y se pinta otra más grande: primero de la copia con la
// que se edita y, al cabo de un momento sin moverse, de la grande del servicio o del fichero entero, si
// hace falta. Todo eso fuera del hilo de la interfaz; mientras, se ve la de siempre estirada. Se sigue
// editando con la copia, y al volver a ver la foto entera se tira (`useDetalle.ts`).

const (
	// ladoGrande es el de la mayor de las copias que guarda el servicio, y maxEntera y ladoEntera, lo más
	// que se enseña entero, en píxeles y en su lado.
	ladoGrande            = 3200
	maxEntera, ladoEntera = 40_000_000, 8192
	// unTrago es lo que puede tardar en pintarse la grande sin poner antes una más pequeña.
	unTrago = 700 * time.Millisecond
)

// reposoDeCerca es lo que se espera sin moverse antes de traer nada: mientras se amplía, no. Las pruebas
// no esperan.
var reposoDeCerca = 400 * time.Millisecond

// ladoPara es el lado que tiene que tener la copia para enseñar esos píxeles del suyo.
func ladoPara(pide float64, copia int, mide image.Point, conLaEntera bool) int {
	entera := max(mide.X, mide.Y)
	tope := min(entera, ladoGrande)
	if conLaEntera && mide.X*mide.Y <= maxEntera && entera <= ladoEntera {
		tope = entera
	}
	basta := func(lado int) bool { return pide <= estira*float64(lado) || lado >= tope }
	switch {
	case basta(copia):
		return copia
	case basta(ladoGrande):
		return min(entera, ladoGrande)
	}
	return tope
}

// detalleDeCerca es lo que se tiene para pintarla. Lo que hay detrás de `pintando` lo toca solo quien
// pinta, que es uno.
type detalleDeCerca struct {
	reloj *time.Timer
	// grande es la foto sin tocar con más píxeles que la copia, si ha hecho falta; pedida, el lado que se
	// pidió, llegara o no, y trayendo, que está en camino.
	grande   *image.NRGBA
	pedida   int
	trayendo bool

	// pintando es que hay una en marcha, y cancelar la deja. Con `de` y `con` se sabe si es la que toca;
	// tardo es lo que costó la última de la grande.
	pintando bool
	cancelar context.CancelFunc
	de       *image.NRGBA
	con      api.Receta
	tardo    time.Duration

	retoque render.AvanceDeRetoque
	// fuente es la grande retocada y con su geometría, de la receta de esa clave.
	fuente       *image.NRGBA
	clave        string
	deLaGrande   *image.NRGBA
	menor, mayor render.Avance
	otras        int
}

// dejar para lo que haya en marcha: lo que salga ya no es de nadie.
func (d *detalleDeCerca) dejar() {
	if d == nil {
		return
	}
	if d.reloj != nil {
		d.reloj.Stop()
	}
	if d.cancelar != nil {
		d.cancelar()
	}
}

func (e *estadoEditor) soltarDetalle() {
	if e.detalle != nil {
		e.detalle.dejar()
		e.detalle = nil
		e.lienzo.sinCerca()
	}
}

func (e *estadoEditor) deCerca() *detalleDeCerca {
	if e.detalle == nil {
		e.detalle = &detalleDeCerca{
			menor: render.Avance{Otras: render.OtrasDeEditar(e.otras.buscar)}, mayor: render.Avance{Otras: render.OtrasDeEditar(e.otras.buscar)},
		}
	}
	return e.detalle
}

// mirarDeCerca mira si hacen falta más píxeles de los que hay pintados, y los pone en marcha. Lo pide el
// lienzo cada vez que se coloca.
func (a *App) mirarDeCerca() {
	e := a.ed
	if e == nil || e.original == nil || e.fuente == nil || e.aprisa {
		return
	}
	l := e.lienzo
	largo, encajado := l.largo()
	if largo <= estira*encajado {
		e.soltarDetalle()
		return
	}
	d, copia := e.deCerca(), max(e.original.Rect.Dx(), e.original.Rect.Dy())
	// Lo que se ve puede ser un trozo de la foto: se pide lo que mediría entera.
	pide := largo * float64(max(e.real.X, e.real.Y)) / float64(max(e.talla.X, e.talla.Y))
	if lado := a.ladoDeCerca(e, pide, copia); lado > max(copia, d.pedida) && !d.trayendo {
		a.traerLaGrande(e, d, lado)
	}
	a.pintarDeCerca(e, d, math.Round(encajado))
}

// ladoDeCerca es de cuánto hay que traerla. En un teléfono ni se nota ni cabe, y una vista de la foto no
// tiene otra.
func (a *App) ladoDeCerca(e *estadoEditor, pide float64, copia int) int {
	if ui.EsTactil() || e.deFrente != nil {
		return copia
	}
	hayFichero := a.deDondeSale(e).hayFichero(e.foto) && e.foto.SizeBytes <= render.MaxOriginal
	lado := ladoPara(pide, copia, e.real, hayFichero)
	if e.cifrada != nil && lado > copia { // solo hay un fichero: leerlo dos veces no compensa
		return ladoPara(sinTope, copia, e.real, hayFichero)
	}
	return lado
}

func (a *App) deDondeSale(e *estadoEditor) fuenteVisor {
	if e.cifrada != nil {
		return fuenteCifrada{g: a.cif.galeria, foto: *e.cifrada}
	}
	return fuenteServidor{cli: a.cli, drive: a.Drive}
}

// traerLaGrande la pide cuando se deja de mover la foto. Si no llega, se sigue con la que hay.
func (a *App) traerLaGrande(e *estadoEditor, d *detalleDeCerca, lado int) {
	if d.reloj != nil {
		d.reloj.Stop()
	}
	traer := func() {
		if e.detalle != d || d.trayendo {
			return
		}
		d.trayendo, d.pedida = true, lado
		de, plazo := a.deDondeSale(e), PlazoSubida(e.foto.SizeBytes)
		a.enSesion(func(vida context.Context) {
			c, fin := context.WithTimeout(vida, plazo)
			defer fin()
			img, err := conMasPixeles(c, de, e.foto, lado)
			//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
			a.deVueltaA(e, func() {
				if d.trayendo = false; e.detalle != d {
					return
				}
				if err == nil {
					d.grande = img
				}
				a.mirarDeCerca()
			})
		})
	}
	if reposoDeCerca == 0 {
		traer()
		return
	}
	d.reloj = time.AfterFunc(reposoDeCerca, func() { a.deVueltaA(e, traer) })
}

// conMasPixeles es la foto sin tocar de ese lado: la copia grande o, si no basta, el fichero. Hay
// ficheros que no se saben abrir.
func conMasPixeles(c context.Context, de fuenteVisor, f api.Photo, lado int) (*image.NRGBA, error) {
	s, delServidor := de.(fuenteServidor)
	if !delServidor || lado > ladoGrande {
		datos, err := de.fichero(c, f, 0)
		if err == nil {
			img, _, malo := deFichero(c, datos, lado)
			clear(datos)
			if err = malo; err == nil {
				return img, nil
			}
		}
		if !delServidor {
			return nil, err
		}
	}
	return sinEditar(c, s.cli, f.ID, api.PhotoLarge)
}

// pintarDeCerca pinta la que toca, si no está ya. De una en una: al acabar se vuelve a mirar.
func (a *App) pintarDeCerca(e *estadoEditor, d *detalleDeCerca, encajado float64) {
	l := e.lienzo
	l.mu.Lock()
	hecha, vale := l.cerca, l.cerca.vale(l)
	nueva := deCerca{de: l.fuente, con: l.receta, hoja: e.talla}
	origen, deprisa := l.origen, l.deprisa
	l.mu.Unlock()
	if d.pintando {
		if d.tardo > enNada && (d.de != nueva.de || !d.con.Igual(nueva.con)) {
			d.cancelar() // la que se pinta ya no es
		}
		return
	}
	foto := d.deCual(e.original, nueva, vale, encajado)
	if foto == nil || e.retoque.haciendo || deprisa && !hecha.enseguida() {
		return
	}
	nueva.lado = max(foto.Rect.Dx(), foto.Rect.Dy())
	if vale && hecha.lado >= nueva.lado {
		return
	}
	vida, cancelar := context.WithCancel(a.vida)
	nueva.con = nueva.con.Clonar()
	d.pintando, d.cancelar, d.de, d.con = true, cancelar, nueva.de, nueva.con
	conLaGrande, otras, previa := foto == d.grande, l.otras, render.Previa{Origen: e.real, Lado: nueva.lado}
	l.esperar()
	a.enSesion(func(context.Context) {
		empieza := time.Now()
		if d.otras != otras {
			d.menor.Otras.Olvidar()
			d.mayor.Otras.Olvidar()
			d.otras = otras
		}
		avance := &d.menor
		nueva.limpia = nueva.de
		if conLaGrande {
			nueva.limpia, avance = d.conSuGeometria(vida, foto, nueva.con, previa), &d.mayor
		}
		nueva.pintada = render.NRGBA(avance.CapasHasta(vida, nueva.limpia, model.Receta(nueva.con), origen))
		nueva.tardo = time.Since(empieza)
		dejada := vida.Err() != nil
		cancelar()
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.deVueltaA(e, func() {
			if d.pintando = false; e.detalle != d {
				return
			}
			if dejada {
				nueva = hecha
			} else if conLaGrande {
				d.tardo = nueva.tardo
			}
			l.ponerCerca(nueva)
		})
	})
}

// deCual es la foto de la que se pinta: la grande, si ha llegado, o la misma con la que se edita si aporta
// algo a la que se ve entera, que mide eso. Ninguna, si no.
func (d *detalleDeCerca) deCual(original *image.NRGBA, para deCerca, vale bool, encajado float64) *image.NRGBA {
	mide := para.de.Rect.Size()
	suya := float64(max(mide.X, mide.Y))
	// Si no tiene más píxeles, solo aporta los de verdad.
	aporta := suya > encajado || suya != encajado && mide == para.hoja
	switch {
	case d.grande != nil && (vale || d.tardo < unTrago || !aporta):
		return d.grande
	case aporta:
		return original
	}
	return nil
}

// conSuGeometria es la foto con el retoque y la geometría de esa receta.
func (d *detalleDeCerca) conSuGeometria(c context.Context, foto *image.NRGBA, r api.Receta, previa render.Previa) *image.NRGBA {
	solo, sitio := soloRetoque(r), soloGeometria(r)
	clave := solo.Canonica() + sitio.Canonica()
	if d.fuente == nil || d.deLaGrande != foto || d.clave != clave {
		avance := &d.retoque
		if previa.Lado > ladoGrande { // la entera otra vez en memoria, solo por acordarse, no
			avance = &render.AvanceDeRetoque{}
		}
		hecha := fuenteDe(avance.Foto(c, foto, model.Receta(solo)), sitio, previa)
		if c.Err() != nil {
			return hecha
		}
		d.fuente, d.deLaGrande, d.clave = hecha, foto, clave
	}
	return d.fuente
}
