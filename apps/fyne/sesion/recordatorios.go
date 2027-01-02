// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/avisos"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// # Los recordatorios suenan con la app cerrada
//
// El Hub avisa a quien esté escuchando. Con todo cerrado no escucha nadie —en iOS, en cuanto
// se sale de la app—, y un recordatorio que llega al abrirla ya no recuerda nada. Por eso
// Calendar y Notepads dejan los suyos PUESTOS en el sistema, que los entrega a su hora
// (nucleo/local/avisos): sin Firebase, sin UnifiedPush y sin mandarle nada a Apple (ADR 0039
// y 0047).
//
// Lo puesto se compara con lo que hay al montar la cuenta, al volver, tras cada escritura,
// cuando el Hub dice que algo cambió y cada cuarto de hora. El Hub avisa también de los
// mismos, a su hora: quien vaya a enseñarlo pregunta antes ([Suite.AvisoPuesto]).
//
// En la pantalla bloqueada solo puede leerse lo que ya podía decir el Hub: los de una cuenta
// en Matrix, y todos si la sesión se abre con Touch ID ([ajustes.Ajustes.Bloqueo]), van sin
// título, lugar ni hora. Al salir se quitan.
//
// Salir desde OTRA app con esta cerrada también los quita ([Suite.quitarRecordatoriosDeOtras]),
// cada sistema a su manera: en Windows los quita la que sale; en Android se lo pide a la otra
// (AvisosPuestos.java), y en macOS la arranca oculta solo para eso.
//
// ponytail: en iOS y en la Mac App Store una app no puede pedirle nada a otra, y siguen
// puestos hasta que se abra (o, en iOS, hasta que el sistema la despierte por su widget).

// LectorRecordatorios da los próximos recordatorios de la cuenta montada. Con `reservado` no
// llevan ningún dato de la persona.
type LectorRecordatorios func(ctx context.Context, reservado bool) ([]avisos.Aviso, error)

const (
	cadaRecordatorios  = 15 * time.Minute
	plazoRecordatorios = time.Minute
	// calmaRecordatorios junta en una ronda lo que cambia seguido.
	calmaRecordatorios = 3 * time.Second
)

type recordatorios struct {
	// Lo puesto se lee del fichero cada vez, y no se guarda en memoria: otra app puede
	// haberlo quitado.
	ruta     string
	sistema  avisos.Sistema
	producto string
	avisa    chan struct{}
	permiso  func() escritorio.Permiso
	// mu: una ronda o una limpieza cada vez.
	mu sync.Mutex
}

func nuevosRecordatorios(producto, ruta string, sis avisos.Sistema) *recordatorios {
	return &recordatorios{
		ruta: ruta, sistema: sis, producto: producto,
		avisa: make(chan struct{}, 1), permiso: escritorio.PermisoDeAvisos,
	}
}

func rutaRecordatorios(producto string) (string, error) {
	dir, err := ajustes.Carpeta()
	return filepath.Join(dir, "recordatorios-"+producto+".json"), err
}

// ConRecordatorios prepara los recordatorios del producto de esta app; `exacto` pide el
// minuto justo (escritorio.Programado). Donde el sistema no los entrega (Linux) no hace nada,
// y los sigue avisando el Hub. Se llama antes de Arrancar.
func (s *Suite) ConRecordatorios(t *i18n.Translator, exacto bool) {
	if s.app == nil || s.app.Metadata().ID == "" || !avisos.HayDelSistema() {
		return
	}
	m, producto := s.app.Metadata(), s.productoPropio()
	ruta, err := rutaRecordatorios(producto)
	if err != nil {
		slog.Info("sesion: sin carpeta donde apuntar los recordatorios del sistema", "error", err)
		return
	}
	s.seguirRecordatorios(nuevosRecordatorios(producto, ruta, avisos.DelSistema{
		AppID: m.ID, Nombre: m.Name, Posponer: t.T("shell.os.snooze", nil), Minutos: avisos.MinutosPosponer,
		Canal: avisos.CanalRecordatorios(t.T("shell.os.reminders", nil)), Exacto: exacto,
	}))
}

func (s *Suite) seguirRecordatorios(r *recordatorios) {
	s.recordatorios.Store(r)
	var mu sync.Mutex
	habia := false
	sigue := func(e Estado) {
		mu.Lock()
		habia = habia || e.Dentro()
		// Sin haber llegado a ver a nadie, «fuera» puede ser que iOS la lanzó con el teléfono
		// bloqueado o que falta el Touch ID: eso no es haber salido.
		fuera := !e.Dentro() && (habia || (!s.fueIlegibleAlAbrir() && !ajustes.Leer().Bloqueo))
		mu.Unlock()
		if fuera {
			go r.vaciar()
		}
	}
	s.alCambiarSinEscena(sigue)
	s.AlVolver(r.despertar)
	sigue(s.Estado())
}

// ProgramarRecordatorios mantiene puestos en el sistema los que dé `leer`, mientras dure
// `vida` (la de la cuenta montada).
func (s *Suite) ProgramarRecordatorios(vida context.Context, leer LectorRecordatorios) {
	r := s.recordatorios.Load()
	if r == nil {
		return
	}
	go func() {
		for {
			// Sin red, o contra un servicio que aún no los da: se queda lo que había.
			if err := r.ronda(vida, leer, func() bool { return s.Estado().Dentro() }); err != nil && vida.Err() == nil {
				slog.Info("sesion: los recordatorios del sistema no se han puesto al día", "error", err)
			}
			if !r.esperar(vida) {
				return
			}
		}
	}()
}

func (r *recordatorios) ronda(vida context.Context, leer LectorRecordatorios, dentro func() bool) error {
	ctx, parar := context.WithTimeout(vida, plazoRecordatorios)
	defer parar()
	var lista []avisos.Aviso
	// Negado el permiso no sonarían, y constar como puestos callaría además los del Hub.
	if r.permiso() != escritorio.PermisoNegado {
		var err error
		if lista, err = leer(ctx, ajustes.Leer().Bloqueo); err != nil {
			return err
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if vida.Err() != nil || !dentro() {
		return nil // se salió mientras se leía: ya no son de nadie
	}
	return r.poner(lista)
}

// poner deja en el sistema exactamente esos. Con mu tomado.
func (r *recordatorios) poner(lista []avisos.Aviso) error {
	return avisos.Abrir(r.ruta, r.sistema).Reprogramar(r.producto, lista, time.Now())
}

func (r *recordatorios) vaciar() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.poner(nil); err != nil {
		slog.Warn("sesion: los recordatorios del sistema no se han quitado al salir", "error", err)
	}
}

// despertar pide otra ronda; no espera y se puede llamar sin recordatorios.
func (r *recordatorios) despertar() {
	if r == nil {
		return
	}
	select {
	case r.avisa <- struct{}{}:
	default:
	}
}

func (r *recordatorios) esperar(vida context.Context) bool {
	t := time.NewTimer(cadaRecordatorios)
	defer t.Stop()
	select {
	case <-vida.Done():
		return false
	case <-t.C:
		return true
	case <-r.avisa:
	}
	t.Reset(calmaRecordatorios)
	select {
	case <-vida.Done():
		return false
	case <-t.C:
	}
	select { // lo que cambió durante la calma va en esta ronda
	case <-r.avisa:
	default:
	}
	return true
}

// avisoPuestoEnOtraApp pregunta a otra app del teléfono si ese aviso ya lo pone ella (Android,
// AvisosPuestos.java); nil donde las apps comparten la carpeta de ajustes.
var avisoPuestoEnOtraApp func(paquete, clave string) bool

// AvisoPuesto dice si el recordatorio de esa clave (avisos.IDDeEvento, avisos.IDDeNota) lo
// entrega ya el sistema por la app de `producto`: quien lo recibe del Hub no lo repite. No
// se llama desde el hilo de la interfaz.
func (s *Suite) AvisoPuesto(producto, clave string) bool {
	if avisoPuestoEnOtraApp != nil && producto != s.productoPropio() {
		paquete, ok := bundlePorProducto[producto]
		return ok && avisoPuestoEnOtraApp(paquete, clave)
	}
	ruta, err := rutaRecordatorios(producto)
	return err == nil && avisos.EstaPuesto(ruta, clave, time.Now())
}

// productosConRecordatorios son los que los dejan puestos en el sistema (ConRecordatorios).
var productosConRecordatorios = []string{"calendar", "notes"}

// quitarAvisosDeOtraApp pide a otra app del teléfono que quite los suyos (Android,
// AvisosPuestos.java); nil donde las apps comparten la carpeta de ajustes.
var quitarAvisosDeOtraApp func(paquete string)

// quitarRecordatoriosDeOtras quita del sistema lo que dejaron puesto las demás apps: se ha
// salido de la cuenta en esta, y con aquellas cerradas nadie más lo haría. Las que están
// abiertas lo hacen ellas (seguirRecordatorios); que coincidan no importa.
func (s *Suite) quitarRecordatoriosDeOtras() {
	propios := s.recordatorios.Load() // también los de una sección de esta app
	for _, producto := range productosConRecordatorios {
		if propios != nil && propios.producto == producto {
			continue
		}
		paquete := bundlePorProducto[producto]
		if quitarAvisosDeOtraApp != nil {
			go quitarAvisosDeOtraApp(paquete)
			continue
		}
		ruta, err := rutaRecordatorios(producto)
		if err != nil || !avisos.QuedanPuestos(ruta, time.Now()) {
			continue
		}
		go func() {
			if err := quitarPuestos(producto, paquete, ruta); err != nil {
				slog.Info("sesion: los recordatorios de otra app se quedan puestos hasta que se abra", "app", producto, "error", err)
			}
		}()
	}
}

// quitarPuestos quita los de otra app en un escritorio. Es variable para las pruebas.
var quitarPuestos = func(producto, paquete, ruta string) error {
	if runtime.GOOS == "windows" {
		return avisos.Abrir(ruta, avisos.DelSistema{AppID: paquete}).Reprogramar(producto, nil, time.Now())
	}
	return escritorio.PedirQuitarAvisos(paquete)
}

// quitarAvisosEIrse es lo primero de Abrir: si otra app ha salido de la cuenta y a esta solo
// se la quiere para eso, aquí acaba, sin ventana, sin Touch ID y sin red.
func quitarAvisosEIrse(id string) {
	if soloQuitarAvisos(id, os.Args, avisos.DelSistema{AppID: id}) {
		os.Exit(0) //nolint:revive // como el de Abrir con el enlace reenviado: este proceso no tiene nada que pintar.
	}
}

// soloQuitarAvisos dice si el sistema ha arrancado esta app solo para que quite los suyos
// (escritorio.PedirQuitarAvisos), y ya lo ha hecho.
func soloQuitarAvisos(id string, argumentos []string, sis avisos.Sistema) bool {
	if !slices.Contains(argumentos, escritorio.ArgQuitarAvisos) {
		return false
	}
	for _, producto := range productosConRecordatorios {
		ruta, err := rutaRecordatorios(producto)
		if err != nil || bundlePorProducto[producto] != id {
			continue
		}
		if err := avisos.Abrir(ruta, sis).Reprogramar(producto, nil, time.Now()); err != nil {
			slog.Warn("sesion: los recordatorios del sistema no se han quitado", "error", err)
		}
	}
	// El sistema los quita por su cuenta y este proceso se va ya: contestar a esto es lo
	// siguiente que hace.
	_ = escritorio.PermisoDeAvisos()
	return true
}
