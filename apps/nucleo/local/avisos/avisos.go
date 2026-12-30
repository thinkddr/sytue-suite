// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package avisos son los recordatorios que entrega EL SISTEMA a su hora, con la app cerrada
// y sin ningún servidor: los de Calendar y Notepads, en Sytue Office (PLAN-EDICION-LOCAL
// §5.12) y en la edición conectada, donde además los manda el Hub a quien esté abierto.
//
// Lo que se decide —qué avisos hay en los próximos 30 días, cuáles han cambiado, cuáles
// sobran— se decide aquí, una vez para todas las plataformas ([Avisos.Reprogramar]). Lo
// que programa de verdad es un [Sistema]:
//
//	macOS, iOS   avisos locales programados del sistema (UNUserNotificationCenter)  con la app cerrada: sí
//	Android      AlarmManager + aviso local (AvisosSistema.java)                    con la app cerrada: sí
//	Windows      ScheduledToastNotification                                         con la app cerrada: sí
//	Linux        temporizador en el proceso ([Temporizador])                        solo con la app abierta
//
// Los tres primeros son [DelSistema]. No es el `ScheduleNotification` de Fyne, que era lo de
// antes: sus avisos no se pueden pulsar ni posponer, en Android se pierden al reiniciar el
// teléfono y en Windows no escapa el texto.
//
// Lo programado se apunta en un fichero (clave → identificador del sistema) para poder
// quitarlo al volver a abrir: el sistema los guarda aunque la app se cierre. Lo que ya sonó
// se recuerda un día: así quien avisa por otro camino sabe que ese ya salió ([EstaPuesto]).
package avisos

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
)

// Ventana es hasta dónde se programa por delante. Al abrir la app se vuelve a programar.
const Ventana = 30 * 24 * time.Hour

// Maximo de avisos por origen: iOS no guarda más de 64 por app en total.
const Maximo = 48

// Aviso es un recordatorio.
type Aviso struct {
	// Clave es estable entre aperturas: «evento/inicio/minutos».
	Clave  string    `json:"clave"`
	Titulo string    `json:"titulo"`
	Cuerpo string    `json:"cuerpo,omitempty"`
	Cuando time.Time `json:"cuando"`
	// Enlace es lo que abre al pulsarlo (`sytueoffice-calendar:/…`), donde el sistema lo
	// admite.
	Enlace string `json:"enlace,omitempty"`
	// ID es su identificador ante el sistema (escritorio.ClaveDeAviso) cuando el mismo aviso
	// puede llegar también por el Hub; vacío, sale del origen y la clave.
	ID string `json:"-"`
}

// Etiqueta es el identificador corto y estable de un aviso (16 hexadecimales): sin
// datos de la persona, porque el sistema lo guarda.
func (a Aviso) Etiqueta(origen string) string {
	if a.ID != "" {
		return a.ID
	}
	h := sha256.Sum256([]byte(origen + "\x00" + a.Clave))
	return hex.EncodeToString(h[:8])
}

// Sistema programa y quita avisos en el sistema operativo.
type Sistema interface {
	// Programar deja el aviso para su hora y devuelve el identificador con que quitarlo.
	Programar(etiqueta string, a Aviso) (id string, err error)
	// Cancelar quita uno programado.
	Cancelar(id string) error
}

type programado struct {
	Origen string    `json:"origen"`
	Clave  string    `json:"clave"`
	ID     string    `json:"id"`
	Cuando time.Time `json:"cuando"`
	Huella string    `json:"huella"`
}

// Avisos lleva la cuenta de lo programado.
type Avisos struct {
	ruta string
	sis  Sistema

	mu          sync.Mutex
	programados []programado
}

// Abrir lee lo programado de ruta (vacía: solo en memoria) y lo programará con s.
func Abrir(ruta string, s Sistema) *Avisos {
	a := &Avisos{ruta: ruta, sis: s}
	// Lo que programa un reloj del proceso murió con el proceso anterior: no se lee, y
	// todo se vuelve a programar.
	if !a.enProceso() {
		a.programados = leer(ruta)
	}
	return a
}

func (a *Avisos) enProceso() bool {
	p, ok := a.sis.(interface{ EnProceso() bool })
	return ok && p.EnProceso()
}

func leer(ruta string) []programado {
	raw, err := os.ReadFile(ruta)
	if err != nil {
		return nil
	}
	var g guardado
	_ = json.Unmarshal(raw, &g)
	return g.Programados
}

type guardado struct {
	Programados []programado `json:"programados"`
}

func escribir(ruta string, p []programado) error {
	raw, err := json.Marshal(guardado{p})
	if err == nil {
		err = os.MkdirAll(filepath.Dir(ruta), 0o700)
	}
	if err != nil {
		return err
	}
	return ajustes.EscribirEntero(ruta, raw)
}

// Recuerdo es cuánto se recuerda un aviso que ya sonó.
const Recuerdo = 24 * time.Hour

func (p programado) sonado(ahora time.Time) bool { return !p.Cuando.After(ahora) }

// EstaPuesto dice si en ese fichero hay un aviso con ese identificador: dejado al sistema
// para más tarde o entregado hace menos de un día. Lo pregunta quien iba a avisar de lo
// mismo por otro camino —la campana de la app o el Hub—, también desde otro proceso.
func EstaPuesto(ruta, id string, ahora time.Time) bool {
	return slices.ContainsFunc(leer(ruta), func(p programado) bool {
		return p.ID == id && ahora.Sub(p.Cuando) < Recuerdo
	})
}

// QuedanPuestos dice si en ese fichero hay algún aviso que todavía no ha sonado.
func QuedanPuestos(ruta string, ahora time.Time) bool {
	return slices.ContainsFunc(leer(ruta), func(p programado) bool { return !p.sonado(ahora) })
}

func huella(a Aviso) string {
	// El «2» es de cuando los programaba Fyne: con otra huella, lo suyo se quita y se vuelve a
	// programar.
	h := sha256.Sum256([]byte("2\x00" + a.Titulo + "\x00" + a.Cuerpo + "\x00" + a.Enlace + "\x00" + a.Cuando.UTC().Format(time.RFC3339)))
	return hex.EncodeToString(h[:8])
}

// proximos son los que caen entre ahora y [Ventana], sin repetir: los [Maximo] más cercanos.
func proximos(lista []Aviso, ahora time.Time) []Aviso {
	var quiero []Aviso
	for _, av := range lista {
		if av.Cuando.After(ahora) && !av.Cuando.After(ahora.Add(Ventana)) && av.Clave != "" {
			quiero = append(quiero, av)
		}
	}
	slices.SortFunc(quiero, func(x, y Aviso) int { return cmp.Or(x.Cuando.Compare(y.Cuando), strings.Compare(x.Clave, y.Clave)) })
	quiero = slices.CompactFunc(quiero, func(x, y Aviso) bool { return x.Clave == y.Clave })
	if len(quiero) > Maximo {
		quiero = quiero[:Maximo]
	}
	return quiero
}

// Reprogramar deja programados exactamente los avisos de `lista` de ese origen que caen
// entre ahora y [Ventana] (como mucho [Maximo], los más próximos): quita los que ya no
// están o han cambiado, y programa los nuevos. Lo que ya estaba igual no se toca.
func (a *Avisos) Reprogramar(origen string, lista []Aviso, ahora time.Time) error {
	if a == nil || a.sis == nil {
		return nil
	}
	quiero := proximos(lista, ahora)
	porClave := map[string]Aviso{}
	for _, av := range quiero {
		porClave[av.Clave] = av
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	var errs []error
	var quedan []programado
	ya := map[string]bool{}
	for _, p := range a.programados {
		if p.Origen != origen {
			quedan = append(quedan, p)
			continue
		}
		if p.sonado(ahora) {
			if ahora.Sub(p.Cuando) < Recuerdo && !a.enProceso() {
				quedan = append(quedan, p) // ya sonó: ni se toca ni se quita, solo se recuerda
			}
			continue
		}
		av, sigue := porClave[p.Clave]
		if sigue && huella(av) == p.Huella {
			quedan = append(quedan, p)
			ya[p.Clave] = true
			continue
		}
		if err := a.sis.Cancelar(p.ID); err != nil {
			errs = append(errs, err)
		}
	}
	for _, av := range quiero {
		if ya[av.Clave] {
			continue
		}
		id, err := a.sis.Programar(av.Etiqueta(origen), av)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		quedan = append(quedan, programado{Origen: origen, Clave: av.Clave, ID: id, Cuando: av.Cuando, Huella: huella(av)})
	}
	if err := a.apuntar(quedan); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// apuntar se queda con lo programado y, si ha cambiado, lo escribe. Con mu tomado.
func (a *Avisos) apuntar(quedan []programado) error {
	igual := slices.EqualFunc(a.programados, quedan, func(x, y programado) bool {
		return x.Cuando.Equal(y.Cuando) && x.Origen == y.Origen && x.Clave == y.Clave && x.ID == y.ID && x.Huella == y.Huella
	})
	a.programados = quedan
	if a.ruta == "" || igual {
		return nil
	}
	return escribir(a.ruta, quedan)
}

// Reajustar vuelve a contar lo que falta para cada aviso, tras despertar el equipo. Solo hace
// falta con un reloj del proceso, que se para mientras duerme; los del sistema van en hora.
func (a *Avisos) Reajustar() {
	if a == nil {
		return
	}
	if r, ok := a.sis.(interface{ Reajustar() }); ok {
		r.Reajustar()
	}
}

// Programados son las claves y horas de lo programado de un origen, en orden; también lo
// que ya sonó, mientras se recuerda.
func (a *Avisos) Programados(origen string) []Aviso {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []Aviso
	for _, p := range a.programados {
		if p.Origen == origen {
			out = append(out, Aviso{Clave: p.Clave, Cuando: p.Cuando})
		}
	}
	slices.SortFunc(out, func(x, y Aviso) int { return x.Cuando.Compare(y.Cuando) })
	return out
}

// Temporizador es el [Sistema] de en el proceso: lo que usa Linux, donde el sistema no
// programa avisos. Solo avisa mientras la app sigue abierta.
type Temporizador struct {
	// Avisar enseña el aviso al llegar su hora.
	Avisar func(Aviso)

	mu     sync.Mutex
	relojs map[string]*reloj
	// repaso pone los relojes en hora cada [cadaRepaso] mientras quede alguno.
	repaso *time.Timer
}

// cadaRepaso es lo más tarde que suena un recordatorio que venció con el equipo dormido
// donde nadie avisa de que ha despertado (un Linux sin logind), o si se cambia la hora. Es
// variable para las pruebas.
var cadaRepaso = time.Minute

type reloj struct {
	*time.Timer
	// cuando va sin el reloj monótono, que es el que se para.
	cuando time.Time
}

// Programar arranca un reloj.
func (t *Temporizador) Programar(etiqueta string, a Aviso) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.relojs == nil {
		t.relojs = map[string]*reloj{}
	}
	if r := t.relojs[etiqueta]; r != nil {
		r.Stop()
	}
	cuando := a.Cuando.Round(0)
	t.relojs[etiqueta] = &reloj{cuando: cuando, Timer: time.AfterFunc(time.Until(cuando), func() {
		t.mu.Lock()
		delete(t.relojs, etiqueta)
		avisar := t.Avisar
		t.mu.Unlock()
		if avisar != nil {
			avisar(a)
		}
	})}
	if t.repaso == nil {
		t.repaso = time.AfterFunc(cadaRepaso, t.repasar)
	}
	return etiqueta, nil
}

func (t *Temporizador) repasar() {
	t.Reajustar()
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.relojs) == 0 {
		t.repaso = nil // sin nada pendiente, el equipo puede dormirse tranquilo
		return
	}
	t.repaso.Reset(cadaRepaso)
}

// Reajustar vuelve a poner cada reloj con la hora de pared. Lo que venció durmiendo avisa ya.
func (t *Temporizador) Reajustar() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, r := range t.relojs {
		// Uno que ya ha saltado y espera el cerrojo avisaría dos veces.
		if r.Stop() {
			r.Reset(time.Until(r.cuando))
		}
	}
}

// EnProceso: lo programado no sobrevive a cerrar la app.
func (*Temporizador) EnProceso() bool { return true }

// Cancelar para el reloj.
func (t *Temporizador) Cancelar(id string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if r := t.relojs[id]; r != nil {
		r.Stop()
		delete(t.relojs, id)
	}
	return nil
}
