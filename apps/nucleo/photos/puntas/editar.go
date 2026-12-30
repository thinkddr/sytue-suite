// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package puntas

import (
	"maps"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Cambiar un pincel
//
// Lo que hace cada mando de su editor. `cual` es en qué punta: 0 la principal, y desde el 1, las que
// lleva dentro. La web hace lo mismo (`editor/punta.ts`), con los casos de `testdata/editar.json`.
//
// Nada de esto cambia lo que recibe: devuelve otra punta, sin escribir lo que vale lo de siempre.

// separadas es cada cuánto se posa la primera forma que se le da a una punta: sin huecos no se vería
// cuál es.
const separadas = 0.2

// LaPunta es esa del pincel.
func LaPunta(p model.Punta, cual int) model.Punta {
	if cual < 1 || cual > len(p.Otras) {
		return p
	}
	return p.Otras[cual-1]
}

// conLa es el pincel con esa punta cambiada.
func conLa(p model.Punta, cual int, hacer func(*model.Punta)) model.Punta {
	p = p.Clonar()
	q := &p
	if cual > 0 && cual <= len(p.Otras) {
		q = &p.Otras[cual-1]
	}
	hacer(q)
	return p
}

// ConParams le pone esos números. Sin borde mojado, tampoco hay curva que lo diga.
func ConParams(p model.Punta, cual int, nuevos map[string]float64) model.Punta {
	return conLa(p, cual, func(q *model.Punta) {
		if v, hay := nuevos["mojado"]; hay && v == 0 {
			q.Mojado = nil
		}
		ponerle(q, nuevos)
	})
}

func ponerle(q *model.Punta, nuevos map[string]float64) {
	params := maps.Clone(q.Params)
	if params == nil {
		params = map[string]float64{}
	}
	maps.Copy(params, nuevos)
	deSiempre := model.Punta{}
	for n, v := range params {
		// Una de dentro que no la diga coge la dureza del pincel: la suya se queda aunque sea cero.
		if params[n] = math.Floor(v*1e4+0.5) / 1e4; n != "dureza" && params[n] == deSiempre.Param(n) {
			delete(params, n)
		}
	}
	if q.Params = params; len(params) == 0 {
		q.Params = nil
	}
}

// ConVariacion cambia de qué depende algo de la punta; sin `Con`, de nada.
func ConVariacion(p model.Punta, cual int, v model.Variacion) model.Punta {
	return conLa(p, cual, func(q *model.Punta) {
		i := slices.IndexFunc(q.Varia, func(x model.Variacion) bool { return x.Que == v.Que })
		switch {
		case v.Con == "":
			if q.Varia = slices.DeleteFunc(q.Varia, func(x model.Variacion) bool { return x.Que == v.Que }); len(q.Varia) == 0 {
				q.Varia = nil
			}
		case i < 0:
			q.Varia = append(q.Varia, v)
		default:
			q.Varia[i] = v
		}
	})
}

// ConMojado le pone esa curva al borde mojado.
func ConMojado(p model.Punta, cual int, curva []float64) model.Punta {
	return conLa(p, cual, func(q *model.Punta) {
		q.Mojado = slices.Clone(curva)
		ponerle(q, map[string]float64{"mojado": 0})
	})
}

// ConMezcla es cómo cae una de las de dentro sobre la principal.
func ConMezcla(p model.Punta, cual int, mezcla string) model.Punta {
	if cual < 1 {
		return p
	}
	return conLa(p, cual, func(q *model.Punta) { q.Mezcla = mezcla })
}

// ConOtra le mete otra punta dentro, si cabe.
func ConOtra(p model.Punta) model.Punta {
	if len(p.Otras) >= model.MaxOtras {
		return p
	}
	p = p.Clonar()
	p.Otras = append(p.Otras, model.Punta{Params: map[string]float64{"escala": 0.5}})
	return p
}

// SinOtra le quita una de las de dentro.
func SinOtra(p model.Punta, cual int) model.Punta {
	if cual < 1 || cual > len(p.Otras) {
		return p
	}
	p = p.Clonar()
	if p.Otras = slices.Delete(p.Otras, cual-1, cual); len(p.Otras) == 0 {
		p.Otras = nil
	}
	return p
}

// ConSerie le da otra forma, de las que hay hechas.
func ConSerie(p model.Punta, cual int, serie string) model.Punta {
	if len(LaPunta(p, cual).Dibujos) >= model.MaxDibujos {
		return p
	}
	return conLa(p, cual, func(q *model.Punta) { conDibujo(q, model.Dibujo{Serie: serie}) })
}

func conDibujo(q *model.Punta, d model.Dibujo) {
	if q.Dibujos = append(q.Dibujos, d); len(q.Dibujos) == 1 && q.Param("separa") == 0 {
		ponerle(q, map[string]float64{"separa": separadas})
	}
}

// SinDibujo le quita una de sus formas.
func SinDibujo(p model.Punta, cual, i int) model.Punta {
	if i < 0 || i >= len(LaPunta(p, cual).Dibujos) {
		return p
	}
	return conLa(p, cual, func(q *model.Punta) {
		if q.Dibujos = slices.Delete(q.Dibujos, i, i+1); len(q.Dibujos) == 0 {
			q.Dibujos = nil
		}
	})
}

// SobrePapel lo pone a pintar en uno de los papeles que hay hechos; sin él, en ninguno.
func SobrePapel(p model.Punta, cual int, serie string) model.Punta {
	return conLa(p, cual, func(q *model.Punta) {
		if serie == "" {
			q.Textura = nil
			ponerle(q, map[string]float64{"texmodo": 0, "texescala": 1, "texinvertida": 0})
			return
		}
		conTextura(q, model.Dibujo{Serie: serie})
	})
}

func conTextura(q *model.Punta, d model.Dibujo) {
	if q.Textura = &d; q.Param("texmodo") == 0 {
		ponerle(q, map[string]float64{"texmodo": 2})
	}
}
