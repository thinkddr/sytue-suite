// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestCapturasDelReproductorAmpliado deja con SYTUE_CAPTURAS, en claro y en oscuro, a 1280
// y a 390, las pantallas de lo que trajo la tanda del reproductor: son para mirarlas.
func TestCapturasDelReproductorAmpliado(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("solo con SYTUE_CAPTURAS")
	}
	antes := montaje.MedidasAuditoria
	t.Cleanup(func() { montaje.MedidasAuditoria = antes })
	// La página entera, y no solo lo que cabe: lo nuevo está también más abajo.
	largas := func(movil, mesa float32) {
		montaje.MedidasAuditoria = []montaje.MedidaCaptura{
			{Nombre: "telefono", Tam: fyne.NewSize(390, movil), Tactil: true},
			{Nombre: "escritorio", Tam: fyne.NewSize(1280, mesa)},
		}
	}

	t.Run("ver", func(t *testing.T) {
		a, w, vaciar, _, _ := verConMemoria(t)
		a.guardarNotas("v01", []Nota{{ID: "1", S: 1, Texto: "Revisar la suma del segundo trimestre con quien lleva las cuentas"}, {ID: "2", S: 62, Texto: "Aquí"}})
		a.ver.frases = []Frase{{Desde: 0, Hasta: time.Hour, Texto: "Esto es un subtítulo de este dispositivo"}}
		a.ver.subtitulos = "reunión.srt"
		a.reproductor.Buscar(300 * time.Millisecond)
		a.marcarTramo()
		a.reproductor.Buscar(1500 * time.Millisecond)
		a.marcarTramo()
		a.pintar()
		asentar(vaciar)
		largas(2600, 1900)
		repinta := func(montaje.MedidaCaptura) { a.pintar(); asentar(vaciar) }
		montaje.Capturar(t, w, "ver", iconos.Cast, repinta)
		largas(844, 800)
		a.contarSiguiente(misVideos()[1])
		montaje.Capturar(t, w, "siguiente", iconos.Cast, repinta)
		a.cancelarSiguiente()
		montaje.MedidasAuditoria = montaje.MedidasAuditoria[1:]
		a.alternarCine()
		montaje.Capturar(t, w, "cine", iconos.Cast, repinta)
		a.alternarCine()
		a.verAtajos()
		montaje.Capturar(t, w, "teclas", iconos.Cast)
	})
	t.Run("ampliado", func(t *testing.T) {
		a, w, vaciar, _, _ := verConMemoria(t)
		a.ElegirSubtitulos = func() (string, error) { return "", nil }
		largas(844, 800)
		montaje.MedidasAuditoria = montaje.MedidasAuditoria[1:]
		a.reproductor.Buscar(time.Second)
		asentar(vaciar)
		a.pantallaCompleta()
		montaje.Capturar(t, w, "ampliado", iconos.Cast)
		a.menuMas(a.visor.barra.Objects[len(a.visor.barra.Objects)-1])
		montaje.Capturar(t, w, "ampliado-menu", iconos.Cast)
		w.Canvas().Overlays().Remove(w.Canvas().Overlays().Top())
		a.visor.Error(a.v.Traduce("player.error"))
		montaje.Capturar(t, w, "ampliado-error", iconos.Cast)
	})
	t.Run("compartir", func(t *testing.T) {
		a, w, _, _, _ := verConMemoria(t)
		a.ver.video.Visibility = api.CastPublic
		a.abrirCompartir()
		largas(844, 900)
		montaje.Capturar(t, w, "compartir", iconos.Cast, func(montaje.MedidaCaptura) {
			a.pintar()
			a.ver.compartir.Cerrar()
			a.ver.compartir = nil
			a.abrirCompartir()
		})
	})
	t.Run("inicio", func(t *testing.T) {
		a, w := appDePrueba(t, servicioCompleto(), true)
		conMemoria(a)[claveDespues] = `["v20","v03"]`
		hoy := time.Now().UnixMilli()
		GuardarPuntos(a.persona(), Puntos{"v01": {S: 60, T: 600, En: hoy}, "v02": {S: 400, T: 600, En: hoy}})
		t.Cleanup(func() { GuardarPuntos("u-Ana Pérez", Puntos{}) })
		a.Ir(RutaInicio)
		a.completarInicio(&a.ini.d)
		largas(2900, 1900)
		// Las tarjetas piden su póster al maquetarse y llegan después: sin pintar, esperar
		// y repintar, unas capturas salían con el hueco gris y otras con la ilustración
		// (auditoría del 2026-12-22).
		repinta := func(montaje.MedidaCaptura) { a.pintar(); recorrido.PrepararCaptura(w, a.v.Teca.Esperar, a.pintar) }
		montaje.Capturar(t, w, "inicio", iconos.Cast, repinta)
		a.ini.elegidos = map[string]bool{"v01": true, "v02": true}
		montaje.Capturar(t, w, "lote", iconos.Cast, repinta)
	})
	t.Run("gestionar", func(t *testing.T) {
		s := servicioCompleto()
		s.mios[0].Description = conCapitulos
		a, w := appDePrueba(t, s, true)
		vaciar := colaDeInterfaz(t, a)
		a.AbrirMedia = nil
		a.AbrirGestionar("v01")
		vaciar("el reproductor", func() bool { return a.visor != nil && a.visor.Mando != nil })
		asentar(vaciar)
		largas(2400, 1900)
		montaje.Capturar(t, w, "gestionar", iconos.Cast, func(montaje.MedidaCaptura) { a.pintar(); asentar(vaciar) })
	})
	t.Run("emitir", func(t *testing.T) {
		a, w, vaciar, _ := conAparatos(t)
		a.Elegir = func() ([]string, error) { return nil, nil }
		largas(2000, 1400)
		repinta := func(m montaje.MedidaCaptura) { a.Movil = m.Tactil; a.pintar(); asentar(vaciar) }
		a.Ir(RutaSubir)
		montaje.Capturar(t, w, "subir", iconos.Cast, repinta)
		a.Ir(RutaEmitir)
		a.fuenteCamara()()
		vaciar("el nivel", func() bool { return a.medidor != nil && a.medidor.barra.Fraccion > 0 && len(a.micros) > 0 })
		montaje.Capturar(t, w, "emitir", iconos.Cast, repinta)
		a.Ir(RutaInicio)
	})
	t.Run("grabadora", func(t *testing.T) {
		a, w, vaciar, d := conAparatos(t)
		a.Ir(RutaEmitir)
		largas(844, 900)
		espera := func(montaje.MedidaCaptura) {
			a.pintar()
			a.grabadora.pintar()
			asentar(vaciar)
		}
		a.abrirGrabadora()
		montaje.Capturar(t, w, "grabar-1-vacia", iconos.Cast, espera)
		a.grabadora.salir()
		g := grabar(t, a, vaciar, d, true)
		montaje.Capturar(t, w, "grabar-3-grabando", iconos.Cast, espera)
		g.terminar()
		vaciar("la revisión", func() bool { return g.paso == pasoRevisar })
		montaje.Capturar(t, w, "grabar-4-revisar", iconos.Cast, espera)
		g.tirar()
		g.paso = pasoAntesala
		g.pintar()
		g.alternar(false)
		g.ponerMicro(true)
		vaciar("la antesala", func() bool { return g.cam != nil && a.medidor != nil && a.medidor.barra.Fraccion > 0 })
		montaje.Capturar(t, w, "grabar-2-antesala", iconos.Cast, espera)
		g.salir()
		vaciar("que se suelte", func() bool { return d.abiertos() == [3]int{} })
	})
}
