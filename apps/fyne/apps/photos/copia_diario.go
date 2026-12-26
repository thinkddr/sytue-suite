// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # El diario de la copia
//
// iOS mata la app a media copia cuando quiere (memoria, un fallo, la persona que la
// cierra), y sin avisar: lo que solo estaba en memoria se pierde. El registro se volcaba
// cada diez fotos, así que tras un corte hasta nueve subidas no constaban en ningún sitio;
// y como «/Fotos» se lee una vez al día, la ronda siguiente las subía OTRA VEZ, con « (2)»
// (2026-12-26).
//
// Ahora cada paso queda en disco en cuanto se da. No volcando el registro entero —con
// 10.000 fotos son 2,3 MB y 25 ms cada vez, y son tres pasos por foto—, sino con una línea
// de unos cientos de bytes al final de un diario junto a él (3 µs). Al arrancar, el diario
// se aplica sobre el registro y se vuelca; una ronda que acaba bien también lo vuelca.
//
//   - **Antes de subir** se apunta qué sube y con qué nombre ([pasoEmpieza]): si la app
//     muere, o la red, antes de saber cómo acabó, esa foto queda EN VUELO.
//   - **Con algo en vuelo, la ronda siguiente empieza leyendo «/Fotos»**, haga lo que haga
//     que se leyó: lo que llegó se da por hecho y se apunta en la galería; lo que no,
//     vuelve a la cola con su nombre libre ([registroCopia.aterrizar]).
//   - Cada volcado cambia la Serie del registro y cada línea lleva la suya: un corte entre
//     volcar y borrar el diario deja líneas de otra serie, que ya no valen.

// sufijoDiario es el del diario, junto al registro.
const sufijoDiario = ".diario"

// subidaEnVuelo es una subida que empezó y no se sabe cómo acabó.
type subidaEnVuelo struct {
	// Nombre es con el que se mandó.
	Nombre string `json:"nombre,omitempty"`
	// Suma es la del original de la galería.
	Suma string `json:"suma,omitempty"`
	// Enviada es la de lo que se mandó, si no es el original (una foto convertida).
	Enviada string `json:"enviada,omitempty"`
	// Indexar: la galería de Sytue sabe enseñarla.
	Indexar bool `json:"indexar,omitempty"`
}

// enDestino es la suma que tiene en Drive si llegó.
func (s subidaEnVuelo) enDestino() string {
	if s.Enviada != "" {
		return s.Enviada
	}
	return s.Suma
}

// Los pasos que se apuntan.
const (
	// pasoEmpieza: la foto sale hacia Drive. Reserva su nombre.
	pasoEmpieza = "empieza"
	// pasoHecha: está en Drive. Con Fichero, falta apuntarla en la galería (regla 3).
	pasoHecha = "hecha"
	// pasoRechazada: Drive ha dicho que no, así que no está. Suelta el nombre.
	pasoRechazada = "rechazada"
	// pasoIndexada: el Fichero ya está en la galería, o nunca lo estará.
	pasoIndexada = "indexada"
)

// anotacion es una línea del diario.
type anotacion struct {
	Serie    uint64 `json:"serie"`
	Cuenta   string `json:"cuenta"` // claveCuenta
	Paso     string `json:"paso"`
	Elemento string `json:"elemento,omitempty"`
	Fichero  string `json:"fichero,omitempty"`
	subidaEnVuelo
}

// aplicar lleva la anotación al registro. Es la ÚNICA forma de dar esos pasos, en marcha
// y al releer el diario: así no puede quedar distinto.
func (a anotacion) aplicar(r *registroCopia) {
	switch a.Paso {
	case pasoEmpieza:
		r.Nombres[a.Nombre] = true
		r.EnVuelo[a.Elemento] = a.subidaEnVuelo
	case pasoHecha:
		delete(r.EnVuelo, a.Elemento)
		r.Hechas[a.Elemento] = a.Suma
		r.Sumas[a.Suma] = true
		if a.Enviada != "" {
			r.Sumas[a.Enviada] = true
		}
		if a.Nombre != "" {
			r.Nombres[a.Nombre] = true
		}
		if a.Fichero != "" {
			r.PorIndexar[a.Fichero] = a.Suma
		}
	case pasoRechazada:
		delete(r.EnVuelo, a.Elemento)
		delete(r.Nombres, a.Nombre)
	case pasoIndexada:
		delete(r.PorIndexar, a.Fichero)
	}
}

// aterrizar resuelve lo que quedó en vuelo con lo que se acaba de leer del destino (las
// sumas, con el fichero de cada una, y los nombres).
func (r *registroCopia) aterrizar(sumas map[string]string, nombres map[string]bool) {
	for id, v := range r.EnVuelo {
		fichero, llego := sumas[v.enDestino()]
		switch {
		case llego:
			if !v.Indexar {
				fichero = ""
			}
			anotacion{Paso: pasoHecha, Elemento: id, Fichero: fichero, subidaEnVuelo: v}.aplicar(r)
		case nombres[v.Nombre]: // el nombre es de otra foto, que sí está
			delete(r.EnVuelo, id)
		default:
			anotacion{Paso: pasoRechazada, Elemento: id, subidaEnVuelo: v}.aplicar(r)
		}
	}
}

// rechazada dice si un fallo al subir es un NO del servidor: entonces la foto no está. Lo
// demás (la red, un plazo, un 5xx a medio camino) no dice si llegó. Un 507 es que no cabe.
func rechazada(err error) bool {
	e, ok := errors.AsType[*api.Error](err)
	return ok && (e.Status >= 400 && e.Status < 500 || e.Status == http.StatusInsufficientStorage)
}

// anotar da un paso: en el registro y, antes de seguir, en el diario.
func (c *Copia) anotar(cuenta string, a anotacion) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.apuntar(cuenta, a)
}

// apuntar es [Copia.anotar] con `mu` cogido. Si el diario no se puede escribir se intenta
// con el registro entero, y si tampoco (un disco lleno), la copia sigue: es peor quedarse
// sin copia que arriesgarse a una repetida.
func (c *Copia) apuntar(cuenta string, a anotacion) {
	a.aplicar(c.registro(cuenta))
	if c.ruta == "" {
		return
	}
	a.Serie, a.Cuenta = c.f.Serie, claveCuenta(cuenta)
	if anyadirAlDiario(c.ruta+sufijoDiario, a) != nil {
		_ = c.escribir()
	}
}

// anyadirAlDiario pone una línea al final, con su salto DELANTE: si un corte dejó la última
// a medias, la nueva no se pega a ella.
func anyadirAlDiario(ruta string, a anotacion) error {
	datos, err := json.Marshal(a)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(ruta, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec // junto al registro de la copia
	if err != nil {
		return err
	}
	_, err = f.Write(append([]byte{'\n'}, datos...))
	return errors.Join(err, f.Close())
}

// releerDiario aplica al registro recién leído lo que un corte dejó sin volcar, y lo
// vuelca. Si ninguna línea es de su serie no vuelca nada: el diario es viejo, o el registro
// no se ha podido leer y pisarlo sería perderlo. Con `mu` cogido.
func (c *Copia) releerDiario() {
	datos, err := os.ReadFile(c.ruta + sufijoDiario)
	if err != nil {
		return // no hay: la última ronda acabó bien
	}
	aplicadas := false
	for linea := range bytes.SplitSeq(datos, []byte{'\n'}) {
		var a anotacion
		if json.Unmarshal(linea, &a) == nil && a.Serie == c.f.Serie {
			a.aplicar(c.f.de(a.Cuenta))
			aplicadas = true
		}
	}
	if aplicadas {
		_ = c.escribir()
	}
}

// olvidarLecturas obliga a volver a leer «/Fotos» en la ronda siguiente. Lo pide un
// registro anterior al diario, al que le pueden faltar subidas de un corte.
func (f *ficheroCopia) olvidarLecturas() {
	for _, r := range f.Cuentas {
		if r != nil {
			r.Leido = time.Time{}
		}
	}
}
