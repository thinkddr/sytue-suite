// SPDX-License-Identifier: Apache-2.0
package ajustes

import (
	"context"
	"sync"
	"time"
)

// La pausa de un cierre de sesión, en Android (ADR 0091).
//
// El cierre pausa el trabajo del dispositivo para vaciarlo antes de confirmar, y hasta
// ahora solo él la deshacía. En escritorio, iOS y macOS, mientras dura, sostiene un
// cerrojo de fichero que el sistema suelta si el proceso muere (CerrojoCierreSesion), y
// quien encuentra la pausa con el cerrojo libre la levanta (LevantarPausaHuerfana). En
// Android la pausa vive en el intermediario de sesión y las apps no comparten ficheros,
// así que no había nada que sostener: si el proceso que cerraba moría a medias, ninguna
// app de la bóveda ni Mail volvía a abrir, y «Subir y cerrar sesión» no enviaba.
//
// Aquí la sostiene un arriendo que lleva el intermediario (SesionTrabajo.Arriendos, en
// el Java de apps/fyne/android). El cierre lo toma al pausar y lo renueva cada
// renovacionCierre mientras dura; si deja de renovarlo (su proceso murió, se congeló en
// segundo plano o se colgó) caduca, y la siguiente app que mira la levanta. La regla es
// la de escritorio: misma sesión y ningún cierre vivo. Si la pausa se levanta debajo de
// un cierre que en realidad seguía, ese cierre no puede confirmar, porque confirmar le
// exige la pausa y su ciclo: falla y la persona lo reintenta. Nada se pierde.
//
// Un intermediario anterior no sabe renovar ni levantar: esas llamadas fallan, aquí se
// ignoran, y todo sigue como hasta ahora.

// renovacionCierre es cada cuánto renueva el cierre vivo su arriendo. Cabe varias veces
// en el plazo del arriendo (SesionTrabajo.Arriendos.PLAZO_MS, 15 s), así que una
// renovación que se retrasa o falla no basta para que otra app levante la pausa de un
// cierre vivo (TestElCierreRenuevaAntesDeQueCaduqueSuArriendo).
const renovacionCierre = 3 * time.Second

// suspender pausa (o reanuda) en el intermediario. Quien pausa renueva el arriendo
// enseguida: así el intermediario lo juzga desde el primer instante por sus
// renovaciones y no solo por su proceso, que es como trata a una app anterior, y un
// cierre congelado justo después de pausar tampoco deja el equipo sin apps.
//
// Deshacer la pausa es cosa de quien la sostiene (D19, SesionTrabajo.reanudar). Si el
// intermediario se reinició a mitad del cierre, no sabe quién la sostiene hasta que el
// cierre la renueva (cada renovacionCierre), y un abort que llegaba antes se rechazaba:
// las obras de este proceso seguían en pausa hasta reiniciar la app. Quien la deshace es
// el propio cierre (su abort), así que ante un rechazo renueva —sin arriendo, la vuelve
// a hacer suya; con el de otro cierre vivo, no— y lo intenta una vez más.
func (c clienteTrabajoBroker) suspender(ctx context.Context, almacen string, esperado AccesoSesion, suspender bool) (bool, error) {
	pausar := pedidoTrabajoBroker{Version: 1, Cuenta: almacen, Acceso: &esperado, Pausada: &suspender}
	_, handled, err := c.aplicar(ctx, "pausar", pausar)
	if handled && err != nil && !suspender {
		if _, _, errRenovar := c.aplicar(ctx, "renovar", pedidoTrabajoBroker{Version: 1, Cuenta: almacen, Acceso: &esperado}); errRenovar == nil {
			_, handled, err = c.aplicar(ctx, "pausar", pausar)
		}
	}
	if !handled || err != nil || !suspender {
		return handled, err
	}
	// Un fallo aquí no deshace la pausa: el intermediario la sigue atando a este proceso.
	_, _, _ = c.aplicar(ctx, "renovar", pedidoTrabajoBroker{Version: 1, Cuenta: almacen, Acceso: &esperado})
	return true, nil
}

// sostenerCierre renueva el arriendo de la pausa de `esperado` cada `cada` hasta que se
// suelta. Lo que devuelve espera a que no quede ninguna renovación en vuelo: después de
// soltarlo, nada alarga una pausa que ya no es de nadie. Una renovación que falla no lo
// para; la siguiente lo vuelve a intentar.
func (c clienteTrabajoBroker) sostenerCierre(ctx context.Context, almacen string, esperado AccesoSesion, cada time.Duration) (func(), error) {
	p := pedidoTrabajoBroker{Version: 1, Cuenta: almacen, Acceso: &esperado}
	if err := p.validar("renovar"); err != nil {
		return nil, err
	}
	// El cierre puede cancelar su contexto antes de deshacer la pausa (el abort usa uno
	// sin cancelar): el arriendo sigue hasta que lo suelta, no hasta que se cancela.
	base := context.WithoutCancel(ctx)
	parar, hecho := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(hecho)
		reloj := time.NewTicker(cada)
		defer reloj.Stop()
		for {
			select {
			case <-parar:
				return
			case <-reloj.C:
				intento, cancel := context.WithTimeout(base, cada)
				_, _, _ = c.aplicar(intento, "renovar", p)
				cancel()
			}
		}
	}()
	var once sync.Once
	return func() { once.Do(func() { close(parar); <-hecho }) }, nil
}

// levantarPausa pide al intermediario que levante la pausa de `esperado` si ningún
// cierre vivo la sostiene, y dice si la levantó. Una sesión cerrada no tiene pausa que
// levantar, y un intermediario sin protocolo de trabajo no tiene pausas.
func (c clienteTrabajoBroker) levantarPausa(ctx context.Context, almacen string, esperado AccesoSesion) (bool, error) {
	if !esperado.Activo {
		return false, nil
	}
	result, handled, err := c.aplicar(ctx, "levantar", pedidoTrabajoBroker{Version: 1, Cuenta: almacen, Acceso: &esperado})
	if !handled || err != nil {
		return false, err
	}
	return result.Levantada, nil
}
