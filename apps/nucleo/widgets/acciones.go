// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package widgets

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"slices"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # Las acciones que se piden desde el widget (ADR 0096)
//
// El widget (la extensión de WidgetKit, el receptor de Android) no tiene red, ni sesión,
// ni Keychain, y así sigue. Cuando la persona pulsa la casilla de una tarea, el lector
// APUNTA la petición en `widgets/acciones/<snapshot>.json` —el nombre del snapshot,
// también el de una sección (FicheroSnapshot)— y pinta la tarea como hecha. La app —en
// primer plano, en su refresco de fondo o en el trabajo sin ventana de Android— la TOMA,
// la comprueba, la hace con su sesión y vuelve a publicar.
//
// Lo que se comprueba al tomarla, y por qué:
//   - la época de la cola es la de la sesión adoptada: lo pedido con otra persona dentro no
//     se hace con la siguiente;
//   - el par (ref, acción) está en el snapshot publicado: nadie pide completar un id que
//     el widget no enseñaba;
//   - es de las últimas 24 h y no del futuro;
//   - como mucho MaxAcciones, sin repetir ref.

const (
	carpetaAcciones = "acciones"
	// AccionCompletar da por hecha una tarea.
	AccionCompletar = "complete"
	// VersionAcciones es el formato de la cola.
	VersionAcciones = 1
	// MaxAcciones son las que caben en la cola.
	MaxAcciones      = 16
	maxBytesAcciones = 4 << 10
)

var (
	// Acciones es la lista cerrada de lo que un widget puede pedir.
	Acciones = []string{AccionCompletar}
	// refPattern es la forma del Ref de un Item: un identificador opaco, nunca una URL ni
	// una ruta. La misma en Swift y en Java (testdata/contrato.tsv, casos `accion`).
	refPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,79}$`)
	// ErrAccionNoDisponible: el ejecutor no sabe hacer esa acción, o el elemento ya no
	// está (otra persona lo completó). Se descarta.
	ErrAccionNoDisponible = errors.New("widgets: action not available")
)

func accionValida(ref, action string) bool {
	return refPattern.MatchString(ref) && slices.Contains(Acciones, action)
}

// Accion es una petición hecha desde el widget.
type Accion struct {
	Ref    string `json:"ref"`
	Action string `json:"action"`
	// At es cuándo se pulsó (segundos Unix).
	At int64 `json:"at"`
}

// colaAcciones es el fichero que escriben los lectores (testdata/cola.json).
type colaAcciones struct {
	Version    int      `json:"version"`
	Generation string   `json:"generation"`
	Actions    []Accion `json:"actions"`
}

// Ejecutor hace una acción con la sesión de la app. Un error que no sea de acceso, de
// sesión rechazada ni ErrAccionNoDisponible devuelve la acción a la cola.
type Ejecutor func(ctx context.Context, a Accion) error

// cambioAcciones es cuándo cambió por última vez la cola de la vista, sin leerla; cero si
// no hay. Es lo que vigila el Publicador con la app abierta.
func cambioAcciones(v View) time.Time {
	ruta, err := rutaEn(carpetaAcciones, v.bundle, v.seccion)
	if err != nil {
		return time.Time{}
	}
	info, err := os.Stat(ruta)
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

// tomarAcciones se lleva la cola de la vista y devuelve las acciones válidas para su
// sesión. `habia` dice si había cola: aunque nada valga, el lector tiene que repintar.
//
// La cola se APARTA antes de leerla: los lectores escriben sin el cerrojo de la suite, y
// borrar después de leer se llevaría lo que alguien pulsara entre medias. Una vez
// apartada se borra siempre: una petición inválida no se reintenta.
func tomarAcciones(ctx context.Context, v View) (validas []Accion, habia bool, err error) {
	ruta, err := rutaEn(carpetaAcciones, v.bundle, v.seccion)
	if err != nil {
		return nil, false, err
	}
	snapshot, err := rutaSnapshot(v.bundle, v.seccion)
	if err != nil {
		return nil, false, err
	}
	release, err := ajustes.Cerrojo(ctx)
	if err != nil {
		return nil, false, err
	}
	defer release()
	tomada := ruta + ".tomada"
	if err := os.Rename(ruta, tomada); errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	} else if err != nil {
		return nil, false, err
	}
	defer func() { _ = os.Remove(tomada) }()
	cola, err := leerCola(tomada)
	if err != nil {
		return nil, true, nil //nolint:nilerr // lo ilegible se descarta, no se reintenta
	}
	entorno, err := entornoActual()
	if err != nil {
		return nil, true, err
	}
	if !v.scope.vigente(entorno) || cola.Generation != v.scope.generation {
		return nil, true, nil
	}
	now := time.Now()
	publicado, err := readFile(snapshot)
	if err != nil || publicado.Product != v.product || !publicado.Visible(entorno, now) {
		return nil, true, nil //nolint:nilerr // sin el snapshot que la ofrecía no hay acción
	}
	return accionesValidas(cola.Actions, publicado.Items, now), true, nil
}

// accionesValidas: las que piden lo que el snapshot ofrecía sobre ese ref, de las últimas
// 24 h, sin repetir ref y como mucho MaxAcciones.
func accionesValidas(pedidas []Accion, items []Item, now time.Time) []Accion {
	ofrecidas := make(map[string]string, len(items))
	for _, it := range items {
		if it.Ref != "" {
			ofrecidas[it.Ref] = it.Action
		}
	}
	var out []Accion
	for _, a := range pedidas {
		if accion, ok := ofrecidas[a.Ref]; !ok || accion != a.Action ||
			a.At <= now.Add(-MaxAge).Unix() || a.At > now.Unix()+5 {
			continue
		}
		delete(ofrecidas, a.Ref) // una vez por ref
		if out = append(out, a); len(out) == MaxAcciones {
			break
		}
	}
	return out
}

// reencolar devuelve a la cola lo que no se pudo hacer (falló la red, el repositorio
// privado no está abierto), detrás de lo que la persona haya pedido entretanto.
func reencolar(ctx context.Context, v View, pendientes []Accion) error {
	release, err := ajustes.Cerrojo(ctx)
	if err != nil {
		return err
	}
	defer release()
	entorno, err := entornoActual()
	if err != nil {
		return err
	}
	if !v.scope.vigente(entorno) {
		return ErrPrivate
	}
	return anadirACola(v.bundle, v.seccion, v.scope.generation, pendientes)
}

// PedirAccion es lo que hace un lector al pulsar, y es SOLO para tests (de este paquete y
// de la suite): Swift (SytueWidgetQueue) y Java (Widgets.pedirAccion) escriben el mismo
// fichero. `seccion` es la del conjunto; vacía, el producto principal.
func PedirAccion(bundle, seccion string, a Accion) error {
	publicado, err := ReadSeccion(bundle, seccion)
	if err != nil {
		return err
	}
	return anadirACola(bundle, seccion, publicado.Generation, []Accion{a})
}

func anadirACola(bundle, seccion, epoca string, nuevas []Accion) error {
	ruta, err := rutaEn(carpetaAcciones, bundle, seccion)
	if err != nil {
		return err
	}
	cola := colaAcciones{Version: VersionAcciones, Generation: epoca}
	if previa, err := leerCola(ruta); err == nil && previa.Generation == epoca {
		cola.Actions = previa.Actions
	}
	for _, a := range nuevas {
		if len(cola.Actions) < MaxAcciones &&
			!slices.ContainsFunc(cola.Actions, func(x Accion) bool { return x.Ref == a.Ref }) {
			cola.Actions = append(cola.Actions, a)
		}
	}
	datos, err := json.Marshal(cola)
	if err != nil {
		return err
	}
	return ajustes.EscribirEntero(ruta, datos)
}

func leerCola(ruta string) (colaAcciones, error) {
	var c colaAcciones
	if err := leerJSON(ruta, maxBytesAcciones, &c); err != nil || c.Version != VersionAcciones ||
		c.Generation == "" || len(c.Actions) > MaxAcciones ||
		slices.ContainsFunc(c.Actions, func(a Accion) bool { return !accionValida(a.Ref, a.Action) }) {
		return colaAcciones{}, ErrInvalid
	}
	return c, nil
}

// accesoNegado: el servidor dice que no a ESTA acción, ahora y luego: sin permiso, ya no
// está o cambió desde que se leyó. Reintentarla no la haría.
func accesoNegado(err error) bool {
	var e *api.Error
	return errors.As(err, &e) && slices.Contains([]int{400, 403, 404, 409, 410, 412, 422}, e.Status)
}
