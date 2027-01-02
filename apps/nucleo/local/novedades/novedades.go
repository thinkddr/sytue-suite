// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package novedades pone al día las apps sin cuenta ni servidor de Sytue.
//
// La suite conectada se lo pregunta al Hub con el token de la sesión
// (`fyne/sesion/actualizar.go`). Aquí no hay sesión: se mira en la página PÚBLICA de
// releases de la distribución abierta, la misma a la que enlaza la web, que redirige a la
// etiqueta de la última. Es una petición sin cuerpo, sin identificar a nadie ni decir qué
// versión pregunta.
//
// Solo se mira si la persona lo ENCIENDE en Ajustes → Acerca de (apagado de fábrica: recién
// instalada, una app de la edición no abre ninguna conexión, R-RED) o si pulsa «Buscar
// actualizaciones», que vale para esa vez.
//
// Encendido, y donde se puede ([Novedades.SePone]), la versión nueva se baja, se comprueba y
// se deja puesta para la próxima vez que se abra la app (poner.go). Donde no —la edición Sytue
// Office, cuyos paquetes públicos no van firmados, o una app instalada en una carpeta del
// sistema—, se avisa y se enseña la página de la versión.
package novedades

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/firma"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/red"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// Pagina es la de la última versión publicada: la que se consulta y la que se abre en el
// navegador al pulsar el aviso.
const Pagina = publicadas + "latest"

// publicadas son las releases de la distribución abierta.
const publicadas = "https://github.com/thinkddr/sytue-suite/releases/"

// deFicheros son los sitios desde los que GitHub sirve los ficheros de una release: github.com
// redirige a ellos.
var deFicheros = []string{"release-assets.githubusercontent.com", "objects.githubusercontent.com"}

// CadaCuanto es cada cuánto se vuelve a mirar, entre TODAS las apps del equipo: comparten
// los ajustes, así que la primera que mira deja lo que vio para las demás.
const CadaCuanto = 24 * time.Hour

// ErrRespuesta es una respuesta que no dice cuál es la última versión.
var ErrRespuesta = errors.New("novedades: la página no dice cuál es la última versión")

// estado es lo que se guarda (`<Ajustes>/novedades.json`).
type estado struct {
	Encendido bool      `json:"encendido,omitempty"`
	Mirado    time.Time `json:"mirado,omitzero"`
	Publicada string    `json:"publicada,omitempty"`
	// Avisada es la última versión de la que salió el aviso del sistema.
	Avisada string `json:"avisada,omitempty"`
	// Puesta es la última que se puso, y cuándo: las apps abiertas desde antes siguen con la
	// suya hasta que se vuelvan a abrir.
	Puesta       string    `json:"puesta,omitempty"`
	PuestaCuando time.Time `json:"puesta_cuando,omitzero"`
	// Fallida es la que no se ha podido poner, y Fallos, cuántas veces.
	Fallida string `json:"fallida,omitempty"`
	Fallos  int    `json:"fallos,omitempty"`
}

// Novedades sabe si hay que mirar y qué se vio la última vez.
type Novedades struct {
	ruta, cache string
	mu          sync.Mutex
	// Lo que sigue son [publicadas], la clave embebida y el sistema; las pruebas ponen los suyos.
	publicadas string
	clave      []byte
	sistema    sistema
}

// Abrir lo lee de `ruta` cada vez que se le pregunta: otra app abierta puede haberlo
// cambiado. Lo que se baja pasa por `cache`.
func Abrir(ruta, cache string) *Novedades {
	return &Novedades{ruta: ruta, cache: cache, publicadas: publicadas, clave: firma.Publica(), sistema: elSistema}
}

// SeOfrece dice si en esta instalación tiene sentido: en el escritorio y con el instalador de
// la release. En las tiendas (Mac App Store, Flatpak, Snap, y las del móvil) actualiza ella.
func SeOfrece() bool { return escritorio.Plataforma() != "" && !escritorio.EnTiendaDeLinux() }

func (n *Novedades) leer() (e estado) {
	_ = espacio.LeerJSON(n.ruta, &e) // sin fichero, o ilegible: apagado
	return e
}

func (n *Novedades) cambiar(f func(*estado)) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	e := n.leer()
	f(&e)
	return espacio.EscribirJSON(n.ruta, e)
}

// Encendido dice si la persona lo ha encendido.
func (n *Novedades) Encendido() bool { return n.leer().Encendido }

// Encender lo enciende o lo apaga.
func (n *Novedades) Encender(si bool) error {
	return n.cambiar(func(e *estado) { e.Encendido = si })
}

// Destinos es la fuente del portero, solo mientras esté encendido: github.com y, donde la
// versión se pone sola, los sitios desde los que sirve los ficheros.
func (n *Novedades) Destinos() []red.Destino {
	if !n.Encendido() {
		return nil
	}
	d, err := red.DestinoDeURL(red.Novedades, n.publicadas, "")
	if err != nil {
		return nil
	}
	ds := []red.Destino{d}
	if n.SePone() {
		for _, h := range deFicheros {
			ds = append(ds, red.Destino{Proposito: red.Novedades, Host: h, Puerto: 443})
		}
	}
	return ds
}

// Toca dice si hay que volver a mirar: encendido, y ha pasado un día desde la última vez (o
// el reloj del equipo ha ido hacia atrás).
func (n *Novedades) Toca(ahora time.Time) bool {
	e := n.leer()
	return e.Encendido && (ahora.Before(e.Mirado) || ahora.Sub(e.Mirado) >= CadaCuanto)
}

// Pendiente es la versión publicada que se vio, si es posterior a `actual`; vacía si no la
// hay o si la persona lo ha apagado. No sale a la red.
func (n *Novedades) Pendiente(actual string) string {
	if e := n.leer(); e.Encendido && escritorio.MasNueva(actual, e.Publicada) {
		return e.Publicada
	}
	return ""
}

// PorAvisar dice si de esa versión no ha salido todavía el aviso del sistema, y lo apunta:
// uno por versión, entre todas las apps del equipo.
func (n *Novedades) PorAvisar(version string) bool {
	toca := false
	err := n.cambiar(func(e *estado) {
		toca = e.Avisada != version
		e.Avisada = version
	})
	return toca && err == nil
}

// Buscar mira cuál es la última versión publicada y la devuelve si es posterior a `actual`
// (vacía si no). `cliente` sale por el portero: el de lo encendido o el puntual de un gesto.
func (n *Novedades) Buscar(ctx context.Context, cliente *http.Client, actual string) (string, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodHead, n.publicadas+"latest", http.NoBody)
	if err != nil {
		return "", err
	}
	r.Header.Set("User-Agent", "Sytue") // sin versión: no se dice cuál pregunta
	// La respuesta es la redirección a `/releases/tag/<etiqueta>`: no se sigue.
	c := *cliente
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := c.Do(r)
	if err != nil {
		return "", err
	}
	_ = res.Body.Close()
	version, ok := etiqueta(r.URL, res)
	if !ok {
		return "", ErrRespuesta
	}
	if err := n.cambiar(func(e *estado) { e.Mirado, e.Publicada = time.Now(), version }); err != nil {
		return "", err
	}
	if !escritorio.MasNueva(actual, version) {
		return "", nil
	}
	return version, nil
}

// etiqueta saca «4.6.0» de una redirección a `…/releases/tag/v4.6.0` del mismo sitio.
func etiqueta(desde *url.URL, res *http.Response) (string, bool) {
	if res.StatusCode < 300 || res.StatusCode > 399 {
		return "", false
	}
	a, err := res.Location()
	if err != nil || a.Scheme != desde.Scheme || a.Host != desde.Host || path.Dir(a.Path) != path.Dir(desde.Path)+"/tag" {
		return "", false
	}
	v := strings.TrimPrefix(path.Base(a.Path), "v")
	// MasNueva solo entiende x.y.z: una etiqueta que no lo sea no es una versión.
	return v, escritorio.MasNueva("0.0.0", v)
}
