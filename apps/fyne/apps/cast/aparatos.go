// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"slices"
	"strconv"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/fyne/llamada/camara"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Qué cámara y qué micrófono, y si el micrófono oye (ControlesDeFuentes.tsx): lo comparten
// emitir desde aquí y la grabadora. Se mide en el dispositivo, solo con la antesala abierta
// y con el micrófono encendido por la persona.

// Aparatos son los datos de los selectores.
type Aparatos struct {
	Camaras, Micros []camara.Dispositivo
	// Camara y Micro son los elegidos; "" es el del sistema.
	Camara, Micro string
	// AlCamara nil: en el teléfono se cambia con su botón (delantera y trasera).
	AlCamara, AlMicro func(id string)
	// Nivel es la barra del micrófono; nil, no se está midiendo.
	Nivel fyne.CanvasObject
}

func panelAparatos(v Vista, d Aparatos) fyne.CanvasObject {
	var campos []fyne.CanvasObject
	if d.AlCamara != nil {
		campos = append(campos, selectorAparato(v, v.Traduce("studio.browser.camera"), d.Camaras, d.Camara, d.AlCamara))
	}
	if d.AlMicro != nil {
		campos = append(campos, selectorAparato(v, v.Traduce("studio.browser.mic"), d.Micros, d.Micro, d.AlMicro))
	}
	var bloques []ui.Bloque
	switch {
	case len(campos) == 2 && v.Ventana >= ui.CorteSM:
		bloques = append(bloques, ui.Bloque{Obj: container.New(&mitades{}, campos...), Margen: tema.Espacio(3)})
	default:
		for _, c := range campos {
			bloques = append(bloques, ui.Bloque{Obj: c, Margen: tema.Espacio(3)})
		}
	}
	if d.Nivel != nil {
		bloques = append(bloques, ui.Bloque{Obj: d.Nivel})
	}
	return ui.PilaBloques(bloques...)
}

func selectorAparato(v Vista, rotulo string, lista []camara.Dispositivo, elegido string, al func(string)) fyne.CanvasObject {
	opciones, cual := make([]string, 1, 1+len(lista)), 0
	opciones[0] = v.Traduce("studio.device.default")
	for i, d := range lista {
		nombre := d.Nombre
		if nombre == "" {
			nombre = rotulo + " " + strconv.Itoa(i+1)
		}
		opciones = append(opciones, nombre)
		if d.ID == elegido {
			cual = i + 1
		}
	}
	sel := ui.NuevoSelector(opciones, func(i int) {
		if i == 0 {
			al("")
		} else {
			al(lista[i-1].ID)
		}
	}).Con(tallaCampo())
	sel.Elegida, sel.Rotulo = cual, rotulo
	if len(lista) == 0 {
		sel.Inerte(true)
	}
	return ui.GrupoCampo(rotulo, false, sel, "", "")
}

// ---- En la app ----

// medidor es el micrófono abierto para medirlo.
type medidor struct {
	barra  *ui.BarraProgreso
	cerrar func()
}

// ritmoMedidor es el de la web (nivelMicro.ts).
const ritmoMedidor = 50 * time.Millisecond

// audioElegido es la tarjeta con el micrófono elegido.
func (a *App) audioElegido() llamada.Dispositivo {
	if a.microID != "" && a.AudioDe != nil {
		return a.AudioDe(a.microID)
	}
	return a.Audio
}

// callar es el altavoz de quien solo quiere el micrófono.
func callar(out []int16) { clear(out) }

// medir abre el micrófono elegido y mueve su barra. `alFallar` corre en la interfaz si no
// se pudo abrir.
func (a *App) medir(alFallar func()) {
	a.dejarDeMedir()
	tarjeta := a.audioElegido()
	if tarjeta == nil {
		return
	}
	m := &medidor{barra: ui.NuevaBarraProgreso(a.v.Traduce("studio.level"), 0)}
	a.medidor = m
	a.lanzar(func() {
		var pico int16
		var ultimo time.Time
		cerrar, err := tarjeta.Abrir(func(pcm []int16) {
			for _, x := range pcm {
				pico = max(pico, x, -max(x, -32767))
			}
			if time.Since(ultimo) < ritmoMedidor {
				return
			}
			// Como en la web: medio recorrido ya llena la barra, que hablando nadie llega más.
			nivel := min(1, float64(pico)/16384)
			pico, ultimo = 0, time.Now()
			a.enLaInterfaz(func() {
				if a.medidor == m {
					m.barra.Fraccion = nivel
					m.barra.Refresh()
				}
			})
		}, callar)
		if err == nil {
			cerrar = sync.OnceFunc(cerrar)
		}
		a.enLaInterfaz(func() {
			switch {
			case err != nil && a.medidor == m:
				a.medidor = nil
				alFallar()
			case err != nil:
			case a.medidor != m:
				go cerrar() // se dejó de medir mientras se abría
			default:
				m.cerrar = cerrar
			}
		})
	})
}

// dejarDeMedir suelta el micrófono del medidor.
func (a *App) dejarDeMedir() {
	if m := a.medidor; m != nil {
		a.medidor = nil
		if m.cerrar != nil {
			go m.cerrar()
		}
	}
}

// nivel es la barra del micrófono que se mide, o nil.
func (a *App) nivel() fyne.CanvasObject {
	if a.medidor == nil {
		return nil
	}
	return a.medidor.barra
}

// ritmoAparatos es cada cuánto se mira si han enchufado o quitado algo: a la web se lo dice
// el navegador (`devicechange`).
const ritmoAparatos = 4 * time.Second

// pedirAparatos lista las cámaras y los micrófonos, y los vuelve a mirar mientras `sigue`;
// repinta si han cambiado. No abre ninguno.
func (a *App) pedirAparatos(sigue func() bool, repintar func()) {
	if a.Camaras == nil && a.Microfonos == nil {
		return
	}
	camaras, micros := a.Camaras, a.Microfonos
	a.lanzar(func() {
		var cs, ms []camara.Dispositivo
		if camaras != nil {
			cs = camaras()
		}
		if micros != nil {
			ms = micros()
		}
		a.enLaInterfaz(func() {
			if !sigue() {
				return
			}
			if !slices.Equal(cs, a.camaras) || !slices.Equal(ms, a.micros) {
				a.camaras, a.micros = cs, ms
				a.movil.camaraID, a.microID = siSigue(cs, a.movil.camaraID), siSigue(ms, a.microID)
				repintar()
			}
			a.tras(ritmoAparatos, func() {
				a.enLaInterfaz(func() {
					if sigue() {
						a.pedirAparatos(sigue, repintar)
					}
				})
			})
		})
	})
}

// siSigue es el aparato elegido, o el del sistema si lo han quitado.
func siSigue(lista []camara.Dispositivo, id string) string {
	if slices.ContainsFunc(lista, func(d camara.Dispositivo) bool { return d.ID == id }) {
		return id
	}
	return ""
}

// aparatos son los datos de los selectores; `alCamara` y `alMicro` corren después de
// cambiar el elegido. nil si no hay nada que elegir ni que medir.
func (a *App) aparatos(alCamara, alMicro func()) *Aparatos {
	d := Aparatos{Camaras: a.camaras, Micros: a.micros, Camara: a.movil.camaraID, Micro: a.microID, Nivel: a.nivel()}
	if a.Camaras != nil && !a.Movil {
		d.AlCamara = func(id string) { a.movil.camaraID = id; alCamara() }
	}
	if a.Microfonos != nil && a.AudioDe != nil {
		d.AlMicro = func(id string) { a.microID = id; alMicro() }
	}
	if d.AlCamara == nil && d.AlMicro == nil && d.Nivel == nil {
		return nil
	}
	return &d
}

// aparatosDeEmitir son los de la antesala de Emitir; en directo, ninguno.
func (a *App) aparatosDeEmitir() *Aparatos {
	if f := a.emi.ahora.fase; f != EmisionPreparando && f != EmisionFallida {
		return nil
	}
	return a.aparatos(a.camaraCambiada, func() {
		a.medirParaEmitir()
		a.pintar()
	})
}

// medirParaEmitir mide el micrófono con el que se va a emitir, si está encendido.
func (a *App) medirParaEmitir() {
	ah := &a.emi.ahora
	if a.ruta != RutaEmitir || !ah.micro || (ah.fase != EmisionPreparando && ah.fase != EmisionFallida) {
		a.dejarDeMedir()
		return
	}
	a.medir(func() {
		a.emi.ahora.micro, a.emi.ahora.denegado = false, true
		a.pintarSiEmitir()
	})
}

// soltarAntesala apaga la cámara, la pantalla y el micrófono de la vista previa de Emitir:
// al irse a otra pantalla no pueden quedarse encendidos donde nadie los ve. En directo no
// hay vista previa que soltar.
func (a *App) soltarAntesala() {
	a.dejarDeMedir()
	ah := &a.emi.ahora
	if ah.fase == EmisionEnDirecto {
		return
	}
	a.soltarPrevia()
	ah.camara, ah.pantalla = false, false
	if ah.fase == EmisionConectando {
		ah.fase = EmisionPreparando // enSala cuelga la sala a la que se estaba entrando
	}
	if a.previa != nil {
		a.previa.Imagen(nil, false)
	}
}
