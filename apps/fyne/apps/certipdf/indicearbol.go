// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import "slices"

/*
El índice como ÁRBOL: qué cuelga de qué, qué se ve y qué pasa al mover, sangrar o quitar un
marcador. Viaja plano, con el nivel de cada uno. Es `arbolDelIndice.ts`, y los dos pasan los
casos de testdata/visor.json.
*/

// nivelesDeIndice son los que admite el motor (`maxNivelDeMarcador`).
const nivelesDeIndice = 32

// finDeRama es el primero, tras el i, que ya no cuelga de él.
func finDeRama(ms []Marcador, i int) int {
	j := i + 1
	for j < len(ms) && ms[j].Nivel > ms[i].Nivel {
		j++
	}
	return j
}

// losQueSeVen, sin lo que cuelga de los plegados.
func losQueSeVen(ms []Marcador, abierto func(i int) bool) []int {
	var seVen []int
	for i := 0; i < len(ms); {
		seVen = append(seVen, i)
		if abierto(i) {
			i++
		} else {
			i = finDeRama(ms, i)
		}
	}
	return seVen
}

// marcadorDeLaPagina es el de lo que se está viendo: el primero de esa página, contada desde cero,
// o, si no hay, el último de antes.
func marcadorDeLaPagina(ms []Marcador, pagina int) int {
	mejor, suya := -1, -1
	for i, m := range ms {
		if m.Pagina < 0 || m.Pagina > pagina || m.Pagina < suya || m.Pagina == suya && suya == pagina {
			continue
		}
		mejor, suya = i, m.Pagina
	}
	return mejor
}

// conSuRamaAbierta despliega los de encima: lo que se acaba de tocar tiene que verse.
func conSuRamaAbierta(ms []Marcador, i int) []Marcador {
	nivel := ms[i].Nivel
	for j := i - 1; j >= 0; j-- {
		if ms[j].Nivel < nivel {
			nivel, ms[j].Abierto = ms[j].Nivel, true
		}
	}
	return ms
}

// moverMarcador lo pone delante del de antes de su nivel, o detrás del siguiente, cada uno con lo
// suyo. Dice dónde queda, y falso si no hay con quién cambiarse.
func moverMarcador(ms []Marcador, i, hacia int) ([]Marcador, int, bool) {
	fin := finDeRama(ms, i)
	if hacia > 0 {
		if fin == len(ms) || ms[fin].Nivel != ms[i].Nivel {
			return ms, i, false
		}
		c := finDeRama(ms, fin)
		return slices.Concat(ms[:i], ms[fin:c], ms[i:fin], ms[c:]), i + c - fin, true
	}
	a := i - 1
	for a >= 0 && ms[a].Nivel > ms[i].Nivel {
		a--
	}
	if a < 0 || ms[a].Nivel != ms[i].Nivel {
		return ms, i, false
	}
	return slices.Concat(ms[:a], ms[i:fin], ms[a:i], ms[fin:]), a, true
}

// sangrarMarcador le da un nivel más, colgado del de antes, o uno menos: con lo que cuelga de él.
func sangrarMarcador(ms []Marcador, i, cuanto int) ([]Marcador, bool) {
	fin := finDeRama(ms, i)
	if cuanto < 0 && ms[i].Nivel == 0 || cuanto > 0 && (i == 0 || ms[i-1].Nivel < ms[i].Nivel) {
		return ms, false
	}
	quedan := slices.Clone(ms)
	for j := i; j < fin; j++ {
		quedan[j].Nivel += cuanto
		if quedan[j].Nivel >= nivelesDeIndice {
			return ms, false
		}
	}
	// Al salir, los que le seguían en su nivel pasan a colgar de él.
	if finDeRama(quedan, i) > fin {
		quedan[i].Abierto = true
	}
	return conSuRamaAbierta(quedan, i), true
}

// parteDeFila es dónde se suelta un marcador en la fila de otro.
type parteDeFila string

const (
	antesDeLaFila  parteDeFila = "antes"
	dentroDeLaFila parteDeFila = "dentro"
	detrasDeLaFila parteDeFila = "detras"
)

// soltarMarcador lo pone, con lo que cuelga de él, delante de ese otro, detrás o, el último, dentro.
// Detrás de uno desplegado es el primero de los suyos, y detrás del último de una rama se queda en
// ella o sale, según el `nivel` que se pida. Dice dónde queda, y falso si ese es suyo o no cabe tan
// hondo.
func soltarMarcador(ms []Marcador, i, en int, parte parteDeFila, nivel int) ([]Marcador, int, bool) {
	fin := finDeRama(ms, i)
	if en >= i && en < fin {
		return ms, i, false
	}
	rama := slices.Clone(ms[i:fin])
	quedan := slices.Concat(ms[:i], ms[fin:])
	if en >= fin {
		en -= len(rama)
	}
	suyo, tras := quedan[en], finDeRama(quedan, en)
	va, cae := en, suyo.Nivel
	switch {
	case parte == dentroDeLaFila:
		va, cae = tras, suyo.Nivel+1
	case parte == detrasDeLaFila && suyo.Abierto && tras > en+1:
		va, cae = en+1, quedan[en+1].Nivel
	case parte == detrasDeLaFila:
		menos := 0
		if tras < len(quedan) {
			menos = quedan[tras].Nivel
		}
		va, cae = tras, min(max(nivel, menos), suyo.Nivel)
	}
	for j, cuanto := 0, cae-rama[0].Nivel; j < len(rama); j++ {
		if rama[j].Nivel += cuanto; rama[j].Nivel >= nivelesDeIndice {
			return ms, i, false
		}
	}
	return conSuRamaAbierta(slices.Insert(quedan, va, rama...), va), va, true
}

// quitarMarcador: plegado se va con lo que cuelga de él, que no se ve; desplegado, los suyos suben
// uno.
func quitarMarcador(ms []Marcador, i int) []Marcador {
	fin := finDeRama(ms, i)
	quedan := slices.Clone(ms[:i])
	if ms[i].Abierto {
		for _, m := range ms[i+1 : fin] {
			m.Nivel--
			quedan = append(quedan, m)
		}
	}
	return append(quedan, ms[fin:]...)
}

// anadirMarcador lo pone en su sitio por la página: detrás del último que va a ella o a una de
// antes. Dice cuál es.
func anadirMarcador(ms []Marcador, nuevo Marcador) ([]Marcador, int) {
	antes, suya := -1, 0
	for i, m := range ms {
		if m.Pagina <= nuevo.Pagina && m.Pagina >= suya {
			antes, suya = i, m.Pagina
		}
	}
	i := antes + 1
	nuevo.Nivel = 0
	if antes >= 0 {
		nuevo.Nivel = ms[antes].Nivel
		// Los que cuelgan del de antes siguen colgando de él.
		if i < len(ms) {
			nuevo.Nivel = max(nuevo.Nivel, ms[i].Nivel)
		}
	}
	return conSuRamaAbierta(slices.Insert(slices.Clone(ms), i, nuevo), i), i
}
