// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"errors"
	"log/slog"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/video"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// # Las teclas de reproducción y los mandos del sistema
//
// El vídeo se para y se sigue con la tecla del teclado o los auriculares, y sale en «Ahora
// suena» con su título, también con la app detrás. Los mandos se ocupan al EMPEZAR a sonar
// y no al abrir la página: mirar la ficha de un vídeo le quitaría la tecla a la música.
//
// Un directo no los lleva: no se puede parar, y serían botones que no hacen nada.

// mandosDelSistema es lo que se usa de [escritorio.Medios].
type mandosDelSistema interface {
	Poner(escritorio.Medio)
	Cerrar()
}

// abrirMedios es la puerta al sistema, para que una prueba la sustituya.
var abrirMedios = func(id, nombre string, m escritorio.MandosDeMedio) (mandosDelSistema, error) {
	return escritorio.AbrirMedios(id, nombre, m)
}

// mediosPuestos es lo que el sistema enseña ahora mismo de esta app.
type mediosPuestos struct {
	so mandosDelSistema
	// sin es que aquí no los hay: no se vuelve a preguntar.
	sin    bool
	puesto escritorio.Medio
	cuando time.Time
}

// actualizarMedios pone en el sistema lo que suena. Se llama a cada cambio y a cada pulso
// del reloj: solo le dice algo si ha cambiado.
func (a *App) actualizarMedios() {
	r, m := a.loQueSuena()
	if r == nil {
		a.soltarMedios()
		return
	}
	s := &a.medios
	if s.so == nil {
		if s.sin || m.Pausado || fyne.CurrentApp() == nil {
			return
		}
		so, err := abrirMedios(fyne.CurrentApp().UniqueID(), fyne.CurrentApp().Metadata().Name, a.mandosDeMedio())
		if err != nil {
			s.sin = true
			if !errors.Is(err, escritorio.ErrNoDisponible) {
				slog.Info("cast: sin los mandos de reproducción del sistema", "error", err)
			}
			return
		}
		s.so, s.puesto = so, escritorio.Medio{}
	}
	ahora := time.Now()
	if !hayQueDecirlo(s.puesto, m, ahora.Sub(s.cuando)) {
		return
	}
	s.puesto, s.cuando = m, ahora
	s.so.Poner(m)
}

func (a *App) soltarMedios() {
	if a.medios.so != nil {
		a.medios.so.Cerrar()
		a.medios.so = nil
	}
}

// loQueSuena es el vídeo que manda: el de la página, o el de la ventana de imagen dentro de
// imagen si el de la página no suena. nil sin ninguno.
func (a *App) loQueSuena() (*video.Reproductor, escritorio.Medio) {
	r, v := a.reproductor, a.ver.video
	if a.ruta == RutaGestionar {
		v = a.ges.video
	}
	if a.pip != nil && (r == nil || r.Pausado()) {
		r, v = a.pip.r, a.pip.video
	}
	if r == nil {
		return nil, escritorio.Medio{}
	}
	return r, escritorio.Medio{
		Titulo: v.Title, Autor: v.Owner.Name,
		Duracion: r.Duracion(), Posicion: a.mandoDe(r).Posicion(),
		Velocidad: r.Velocidad(),
		// Acabado, el sistema seguiría contando más allá del final.
		Pausado: r.Pausado() || r.Terminado(),
	}
}

// saltoDeMedio es lo que se aparta la posición de la que cuenta el sistema antes de
// decírsela otra vez.
const saltoDeMedio = 1500 * time.Millisecond

// hayQueDecirlo compara lo último que se le dijo al sistema, hace `paso`, con lo de ahora.
// Que el vídeo avance no es noticia: el sistema mueve la barra él solo.
func hayQueDecirlo(antes, ahora escritorio.Medio, paso time.Duration) bool {
	debida := antes.Posicion
	if !antes.Pausado {
		debida += time.Duration(float64(paso) * antes.Velocidad)
	}
	if (ahora.Posicion - debida).Abs() > saltoDeMedio {
		return true
	}
	antes.Posicion = ahora.Posicion
	return antes != ahora
}

// mandosDeMedio es lo que el sistema puede pedir. Llega en su rutina y cada uno mira qué
// suena entonces: entre medias se puede haber cambiado de vídeo o de ventana.
func (a *App) mandosDeMedio() escritorio.MandosDeMedio {
	con := func(f func(*video.Reproductor)) {
		a.enLaInterfaz(func() {
			if r, _ := a.loQueSuena(); r != nil {
				f(r)
				a.actualizarMedios()
			}
		})
	}
	return escritorio.MandosDeMedio{
		Alternar:   func() { con((*video.Reproductor).Alternar) },
		Reproducir: func() { con((*video.Reproductor).Reproducir) },
		Pausar:     func() { con((*video.Reproductor).Pausar) },
		Buscar:     func(t time.Duration) { con(func(r *video.Reproductor) { r.Buscar(t) }) },
		Traer: func() {
			a.enLaInterfaz(func() {
				w := a.w
				if r, _ := a.loQueSuena(); a.pip != nil && a.pip.r == r {
					w = a.pip.w
				}
				if w != nil {
					w.Show()
					w.RequestFocus()
				}
			})
		},
	}
}
