// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// # Roles que manda una caja sobre todo lo que lleva dentro
//
// En la web, una clase puede reasignar los tokens para su subárbol entero: `.sytue-papel`
// (superficie-hoja.css) fija `--sytue-text`, `--sytue-border`, `--sytue-surface`… y el
// editor del gráfico de Calcus, que va dentro, pinta sus campos, sus casillas y sus botones
// con esos roles en los DOS temas. Lo que la clase no reasigna —el aro de foco, `primary`,
// `danger`, la flecha `primary-text` del selector, la casilla nativa de Chromium— sigue
// siendo del tema.
//
// Aquí es lo mismo: `ConRoles` envuelve el subárbol, y los controles de la suite que hay
// dentro piden sus colores con `TintasDe` en vez de con `tema.Color`, así que ven los roles
// reasignados y el tema en todo lo demás. Fuera de un `ConRoles`, `TintasDe` es
// `tema.Color` y nada más.
//
// El subárbol lo recorre el `container.ThemeOverride` de Fyne, que es lo único que Fyne
// propaga a lo de dentro —contenedores y renderers de widgets, a cualquier profundidad—. El
// tema que pone es el de la suite sin cambiar nada; lo único que añade son los roles, que
// viajan como el «color» de `nombreRoles` (ver ahí por qué).
//
// Dos cosas que no hace sola, las dos de Fyne:
//
//   - Lo que se monta DESPUÉS dentro del subárbol no lleva los roles hasta que se refresca
//     el envoltorio (`Refresh` del `*container.ThemeOverride` que devuelve `ConRoles`). Quien
//     rehace su contenido lo refresca a él, no al contenido (el editor del gráfico).
//   - Un `ThemeOverride` DENTRO del subárbol corta la herencia para lo suyo: el `widget.Entry`
//     de `Entrada` va en el suyo, y por eso `Entrada` le pasa los roles a mano (temaEditor).
//
// ponytail: solo los controles que la usan ven los roles: `Entrada`, `Selector`,
// `Eleccion`, `MuestraColor` y el `BotonPequeno` del editor, que son los del editor del
// gráfico. Un control que siga con `tema.Color` dentro de un `ConRoles` pinta el tema; se
// pasa a `TintasDe` el día que entre en una caja así.

// Roles reasigna tokens: para un nombre de token que la caja reasigna, el color que pinta en
// esa variante y true; para los demás, false. El color va con el convenio de `tema.Color`:
// los `border*` ya compuestos sobre la superficie de la caja (opacos) y el resto tal cual,
// con su alfa si lo tiene (`selected`).
type Roles func(nombre string, v tema.Variante) (color.NRGBA, bool)

// nombreRoles es el nombre por el que el tema de ConRoles entrega sus roles.
//
// Fyne no guarda el tema tal cual en cada objeto del subárbol: lo envuelve en uno suyo (el
// de las «features» del ThemeOverride), y de ese solo se llega a lo que pasa por los cuatro
// métodos de `fyne.Theme`. Los roles viajan, por eso, como el color de este nombre, que no es
// de Fyne ni de la hoja.
const nombreRoles fyne.ThemeColorName = "sytue-roles"

// portaRoles es el «color» que lleva los roles. Como color es transparente: si algo de Fyne
// lo pidiera por error, no pintaría nada.
type portaRoles struct{ r Roles }

func (portaRoles) RGBA() (r, g, b, a uint32) { return 0, 0, 0, 0 }

// temaRoles es el tema de la suite con los roles colgados. Va por puntero: Fyne compara el
// tema de un ThemeOverride entre un refresco y el siguiente para no abrir otro ámbito, y un
// valor que lleva una función no se puede comparar.
type temaRoles struct {
	tema.Sytue
	r Roles
}

// Color entrega los roles por nombreRoles y lo del tema de la suite para todo lo demás.
func (t *temaRoles) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	if n == nombreRoles {
		return portaRoles{t.r}
	}
	return t.Sytue.Color(n, v)
}

// hayRoles dice si algún ConRoles se ha montado: hasta entonces TintasDe no pregunta a Fyne,
// y las apps que no lo usan no pagan nada.
var hayRoles atomic.Bool

// ConRoles envuelve `contenido` para que los controles de dentro pinten con los roles `r`.
// Lo que se monte dentro después de esto los lleva al refrescar lo que devuelve.
func ConRoles(contenido fyne.CanvasObject, r Roles) *container.ThemeOverride {
	hayRoles.Store(true)
	return container.NewThemeOverride(contenido, &temaRoles{r: r})
}

// Tintas son los colores tal como los ve un control: los tokens del tema `V` salvo los que
// reasigna la caja en la que está montado (ConRoles).
type Tintas struct {
	V     tema.Variante
	roles Roles
}

// TintasDe son las tintas de `o` en la variante `v`: las del tema, con los roles de la caja
// que lo envuelve si la hay.
func TintasDe(o fyne.CanvasObject, v tema.Variante) Tintas {
	t := Tintas{V: v}
	if !hayRoles.Load() || o == nil {
		return t
	}
	if p, ok := theme.CurrentForWidget(o).Color(nombreRoles, theme.VariantLight).(portaRoles); ok {
		t.roles = p.r
	}
	return t
}

// Color es el token `nombre`: el de la caja si lo reasigna, el del tema si no.
func (t Tintas) Color(nombre string) color.NRGBA {
	if t.roles != nil {
		if c, ok := t.roles(nombre, t.V); ok {
			return c
		}
	}
	return tema.Color(nombre, t.V)
}

// Fondo es FondoDe con estas tintas: el token `sobre` o, sin él, `surface`.
func (t Tintas) Fondo(sobre string) color.NRGBA {
	if sobre == "" {
		sobre = "surface"
	}
	return t.Color(sobre)
}

// AtenuarSobre es AtenuarSobre con estas tintas: la opacidad `o` del elemento compuesta
// sobre el token `fondo` tal como lo ve el control.
func (t Tintas) AtenuarSobre(c color.NRGBA, o float32, fondo string) color.NRGBA {
	return atenuarCon(c, o, t.Color(fondo))
}
