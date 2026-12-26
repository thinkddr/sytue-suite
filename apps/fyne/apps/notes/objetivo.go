// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// EL OBJETIVO DE PALABRAS de una nota va en su `data`, como el ancho de lectura: en una cifrada
// se sella con lo demás. Se pone pulsando el recuento del pie del editor (estado_nota.go).

const (
	claveObjetivo  = "objetivo_palabras"
	objetivoMaximo = 100_000
)

// objetivoPalabras es el de la nota, o 0 si no tiene uno que valga.
func objetivoPalabras(datos json.RawMessage) int {
	var m map[string]json.RawMessage
	if !bytes.Contains(datos, []byte(claveObjetivo)) || json.Unmarshal(datos, &m) != nil {
		return 0
	}
	var n int
	if json.Unmarshal(m[claveObjetivo], &n) != nil || n < 1 || n > objetivoMaximo {
		return 0
	}
	return n
}

// conObjetivo es `data` con el objetivo cambiado y lo demás intacto; sin objetivo, sin la clave.
func conObjetivo(datos json.RawMessage, n int) (json.RawMessage, error) {
	m := map[string]json.RawMessage{}
	if len(datos) > 0 {
		if err := json.Unmarshal(datos, &m); err != nil {
			return nil, err
		}
	}
	if m == nil { // `data` era `null`
		m = map[string]json.RawMessage{}
	}
	delete(m, claveObjetivo)
	if n > 0 {
		m[claveObjetivo] = json.RawMessage(strconv.Itoa(n))
	}
	return api.CodificarDatosNotas(m)
}

// leerObjetivo lee lo escrito en el diálogo: vacío o cero lo quita, y fuera de sitio no vale.
func leerObjetivo(s string) (n int, ok bool) {
	if s = strings.TrimSpace(s); s == "" {
		return 0, true
	}
	n, err := strconv.Atoi(s)
	return n, err == nil && n >= 0 && n <= objetivoMaximo
}

// dialogoObjetivo pregunta cuántas palabras.
func (p *Pantalla) dialogoObjetivo(id string, ed *EditorNota) {
	n, ok := p.nota(id)
	if !ok || !p.puedeEscribir() || p.bloqueado {
		return
	}
	v, t := p.variante(), p.tr.T
	actual := objetivoPalabras(n.Datos)
	var d *ui.Dialogo
	poner := func(n int) {
		d.Cerrar()
		if n == actual {
			return
		}
		ed.ponerObjetivo(n)
		p.lanzar(func() error { return p.guardarObjetivo(id, n) })
	}
	campo := ui.NuevaEntrada("")
	campo.Rotulo = t("note.wordGoal", nil)
	if actual > 0 {
		campo.PonerTexto(strconv.Itoa(actual))
	}
	guardar := ui.NuevoBoton(t("common.save", nil), func() {
		if n, ok := leerObjetivo(campo.Texto()); ok {
			poner(n)
		}
	})
	campo.AlCambiar(func(s string) {
		_, ok := leerObjetivo(s)
		campo.Invalida, guardar.Inerte = !ok, !ok
		campo.Refresh()
		guardar.Refresh()
	})
	campo.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		guardar.Tapped(nil)
		return true
	}
	cancelar := ui.NuevoBoton(t("common.cancel", nil), func() { d.Cerrar() }).Con(ui.Secundario, ui.TallaMD)
	pie := []fyne.CanvasObject{cancelar, guardar}
	if actual > 0 {
		quitar := ui.NuevoBoton(t("note.wordGoalRemove", nil), func() { poner(0) }).Con(ui.Fantasma, ui.TallaMD)
		pie = append([]fyne.CanvasObject{quitar}, pie...)
	}
	d = ui.NuevoDialogo(t("note.wordGoal", nil), grupoCampo(t("note.wordGoal", nil), campo, v)).
		Con(ui.DialogoSM, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, pie...))
	p.mostrar(d)
}

// guardarObjetivo lo escribe sobre el `data` que la nota tiene AHORA. Fuera del hilo.
func (p *Pantalla) guardarObjetivo(id string, objetivo int) error {
	var (
		datos json.RawMessage
		err   error
		hay   bool
	)
	p.enHiloEsperar(func() {
		var n Nota
		if n, hay = p.nota(id); hay {
			datos, err = conObjetivo(n.Datos, objetivo)
		}
	})
	if !hay {
		return nil
	}
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("note.saveFailed", nil), "")
		return err
	}
	return p.editar(id, Parche{Datos: datos}, true)
}

// altoBarraObjetivo es la barra fina de debajo del recuento, dentro del `py-1` del pie.
const altoBarraObjetivo = tema.Borde * 2
