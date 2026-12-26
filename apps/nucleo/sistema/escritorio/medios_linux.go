// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

// MPRIS: el nombre `org.mpris.MediaPlayer2.<id>` en el bus de sesión es lo que miran las
// teclas de reproducción, el panel de GNOME y de Plasma y KDE Connect. Lo que cuenta está en
// medios_mpris.go.

const (
	mprisNombre  = "org.mpris.MediaPlayer2"
	mprisRuta    = dbus.ObjectPath("/org/mpris/MediaPlayer2")
	mprisPlayer  = mprisNombre + ".Player"
	propiedadesI = "org.freedesktop.DBus.Properties"
)

// mediosMpris son los mandos de un vídeo. Cast los abre y los cambia en el hilo de la
// interfaz, así que todo lo del bus va en su rutina, [mediosMpris.servir].
type mediosMpris struct {
	id, nombre string
	mandos     MandosDeMedio
	nuevo      chan Medio // con hueco para uno: solo cuenta el último
	fin        chan struct{}

	mu     sync.Mutex
	estado estadoMpris
}

func abrirMedios(id, nombre string, m MandosDeMedio) (mediosDelSistema, error) {
	s := &mediosMpris{id: id, nombre: nombre, mandos: m, nuevo: make(chan Medio, 1), fin: make(chan struct{})}
	go s.servir()
	return s, nil
}

// poner y cerrar los llama [Medios] de uno en uno.
func (s *mediosMpris) poner(m Medio) {
	select {
	case <-s.nuevo: // uno que aún no se ha publicado ya no hace falta
	default:
	}
	s.nuevo <- m
}

func (s *mediosMpris) cerrar() { close(s.fin) }

// servir publica lo que llega hasta que se cierran los mandos. La conexión es propia: al
// cerrarla se suelta el nombre, y el panel quita el reproductor. Sin bus no pasa nada.
func (s *mediosMpris) servir() {
	var conn *dbus.Conn
	defer func() {
		if conn != nil {
			_ = conn.Close()
		}
	}()
	for {
		select {
		case <-s.fin:
			return
		case m := <-s.nuevo:
			s.mu.Lock()
			antes := s.estado
			ahora, salto := antes.siguiente(m, time.Now())
			s.estado = ahora
			s.mu.Unlock()
			if conn == nil {
				var err error
				if conn, err = s.publicar(); err != nil {
					<-s.fin
					return
				}
				continue
			}
			s.avisarCambio(conn, antes, ahora)
			if salto {
				_ = conn.Emit(mprisRuta, mprisPlayer+".Seeked", ahora.m.Posicion.Microseconds())
			}
		}
	}
}

// publicar pone el reproductor en el bus. El nombre, lo último: con él lo descubren.
func (s *mediosMpris) publicar() (*dbus.Conn, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, err
	}
	for iface, metodos := range map[string]map[string]any{
		mprisNombre:  {"Raise": hacer(s.mandos.Traer), "Quit": hacer(nil)},
		mprisPlayer:  s.metodos(),
		propiedadesI: {"Get": s.leer, "GetAll": s.leerTodas, "Set": noSeCambia},
	} {
		if err := conn.ExportMethodTable(metodos, mprisRuta, iface); err != nil {
			_ = conn.Close()
			return nil, err
		}
	}
	nombre := mprisNombre + "." + s.id
	r, err := conn.RequestName(nombre, dbus.NameFlagDoNotQueue)
	if err == nil && r != dbus.RequestNameReplyPrimaryOwner {
		// La misma app ya tiene otro vídeo sonando: la norma le añade el proceso.
		_, err = conn.RequestName(nombre+".instance"+strconv.Itoa(os.Getpid()), dbus.NameFlagDoNotQueue)
	}
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}

func hacer(f func()) func() *dbus.Error {
	return func() *dbus.Error {
		if f != nil {
			f()
		}
		return nil
	}
}

func (s *mediosMpris) metodos() map[string]any {
	nada := hacer(nil)
	return map[string]any{
		"Next": nada, "Previous": nada, "OpenUri": func(string) *dbus.Error { return nil },
		"PlayPause": hacer(s.mandos.Alternar), "Play": hacer(s.mandos.Reproducir),
		"Pause": hacer(s.mandos.Pausar), "Stop": hacer(s.mandos.Pausar),
		"Seek": func(cuanto int64) *dbus.Error {
			e := s.ahora()
			s.buscar(e, e.posicion(time.Now())+time.Duration(cuanto)*time.Microsecond)
			return nil
		},
		"SetPosition": func(pista dbus.ObjectPath, donde int64) *dbus.Error {
			// Lo dice la norma: para otra pista, o fuera de esta, no se hace nada.
			d := time.Duration(donde) * time.Microsecond
			if e := s.ahora(); pista == rutaPista(e) && d >= 0 && d <= e.m.Duracion {
				s.buscar(e, d)
			}
			return nil
		},
	}
}

func (s *mediosMpris) ahora() estadoMpris {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.estado
}

func (s *mediosMpris) buscar(e estadoMpris, d time.Duration) {
	if s.mandos.Buscar != nil && e.seBusca() {
		s.mandos.Buscar(d)
	}
}

func rutaPista(e estadoMpris) dbus.ObjectPath {
	return dbus.ObjectPath("/eu/sytue/medio/" + strconv.Itoa(e.pista))
}

func (s *mediosMpris) leerTodas(iface string) (map[string]dbus.Variant, *dbus.Error) {
	switch iface {
	case mprisNombre:
		return variantes(map[string]any{
			"CanQuit": false, "CanRaise": s.mandos.Traer != nil, "HasTrackList": false,
			"Identity": s.nombre, "DesktopEntry": s.id,
			"SupportedUriSchemes": []string{}, "SupportedMimeTypes": []string{},
		}), nil
	case mprisPlayer:
		e := s.ahora()
		r := variantes(e.propiedades(s.mandos))
		r["Metadata"] = metadatosDe(e)
		r["Position"] = dbus.MakeVariant(e.posicion(time.Now()).Microseconds())
		return r, nil
	}
	return map[string]dbus.Variant{}, nil
}

func (s *mediosMpris) leer(iface, nombre string) (dbus.Variant, *dbus.Error) {
	todas, _ := s.leerTodas(iface)
	v, ok := todas[nombre]
	if !ok {
		return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.UnknownProperty", nil)
	}
	return v, nil
}

// noSeCambia: ni la velocidad ni el volumen se mandan desde fuera.
func noSeCambia(string, string, dbus.Variant) *dbus.Error {
	return dbus.NewError("org.freedesktop.DBus.Error.PropertyReadOnly", nil)
}

func (s *mediosMpris) avisarCambio(conn *dbus.Conn, antes, ahora estadoMpris) {
	cambios := variantes(cambiadas(antes.propiedades(s.mandos), ahora.propiedades(s.mandos)))
	if ahora.pista != antes.pista {
		cambios["Metadata"] = metadatosDe(ahora)
	}
	if len(cambios) > 0 {
		_ = conn.Emit(mprisRuta, propiedadesI+".PropertiesChanged", mprisPlayer, cambios, []string{})
	}
}

func metadatosDe(e estadoMpris) dbus.Variant {
	r := variantes(e.metadatos())
	r["mpris:trackid"] = dbus.MakeVariant(rutaPista(e))
	return dbus.MakeVariant(r)
}

func variantes(m map[string]any) map[string]dbus.Variant {
	r := make(map[string]dbus.Variant, len(m))
	for k, v := range m {
		r[k] = dbus.MakeVariant(v)
	}
	return r
}
