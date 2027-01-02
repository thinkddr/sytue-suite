// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pintando

import (
	"errors"
	"maps"
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/seleccion"
)

// Las herramientas.
const (
	Pintar = "pintar"
	Borrar = "borrar"
	Bote   = "bote"
	// Pincel es el de ajuste: pinta dónde se nota una capa, y no color.
	Pincel = "pincel"
)

// Los modos de pintar y de borrar, por su sitio en la lista.
const (
	ConPincel = iota
	ConPixeles
	Mezclando
	DeColorNuevo
)

const (
	Goma = iota
	FondoFuera
	DeUnToque
	ComoAntes
)

// Lo que hace Alt pintando píxeles.
const (
	AlternaBorrar = iota
	AlternaFondo
	AlternaAntes
)

// De qué pinta el pincel de deshacer.
const (
	AntesOriginal = iota
	AntesAbierta
	AntesFijada
)

// Qué mira un bote: la capa, lo que se ve hasta ella o todo.
const (
	MiraCapa = iota
	MiraHasta
	MiraTodo
)

// Opciones es cómo se usa una herramienta. Son todo números, como los parámetros de una capa.
type Opciones map[string]float64

// DeEntrada son las que no dice el pincel, como están al empezar. Lo que es cada una lo dice
// `DE_ENTRADA` en la web.
func DeEntrada() Opciones {
	return Opciones{
		"modo": 0, "opacidad": 1, "flujo": 1, "mezcla": 0, "presion": 0, "mojado": 0, "giro": 0, "protege": 0,
		"estabiliza": 0, "cuanto": 0.3, "simetria": 0, "espejo": 0, "sangulo": 0, "sx": 0.5, "sy": 0.5, "fija": 0,
		"carga": 1, "limpia": 1, "arrastra": 0.6, "ryb": 0, "debajo": 0,
		"tolerancia": 0.12, "continuo": 0, "unido": 1, "mira": MiraTodo, "alterna": AlternaBorrar, "antes": AntesOriginal,
	}
}

// Con son esas con otras encima.
func (op Opciones) Con(nuevas map[string]float64) Opciones {
	op = maps.Clone(op)
	maps.Copy(op, nuevas)
	return op
}

func (op Opciones) si(que string) bool { return op[que] != 0 }

// Estabilizador es su modo y lo que mide: la cuerda, en partes de la foto, o cuántos sitios.
func (op Opciones) Estabilizador() (modo int, largo float64) {
	if modo = int(op["estabiliza"]); modo == 1 {
		return modo, op["cuanto"] * 0.1
	}
	return modo, 1 + math.Floor(op["cuanto"]*40+0.5)
}

// Puesto es lo que está puesto y no es un número de los de la herramienta.
type Puesto struct {
	Punta         model.Punta
	Radio, Dureza float64
	// Color es el de pintar, y Otro, el de fondo.
	Color, Otro [3]float64
	Mezcla      string
	// Edicion son los pasos a los que vuelve el pincel de deshacer.
	Edicion []model.Paso
}

// Obra es lo que hace un gesto.
type Obra struct {
	// Trazo es lo que lleva, a falta de por dónde pasa.
	Trazo model.Trazo
	Punta *model.Punta
	// Capa es la que estrena, si no puede seguir en la elegida.
	Capa model.Paso
	// Quita es que se lo quita a la elegida, si la hay.
	Quita bool
}

// MandosCon es lo que dicen las opciones de una herramienta.
func MandosCon(h string, op Opciones, radio, dureza float64) Mandos {
	return Mandos{
		Radio: radio, Dureza: dureza, Opacidad: op["opacidad"], Flujo: op["flujo"],
		Presion: op.si("presion"), Mojado: op.si("mojado"), Pixel: h == Pintar && op["modo"] == ConPixeles, Giro: op["giro"],
		Simetria: int(op["simetria"]), Espejo: op.si("espejo"), Centro: [2]float64{op["sx"], op["sy"]}, Angulo: op["sangulo"],
	}
}

// AlCoger son las opciones que pone un pincel al cogerlo: las suyas, y ninguna de las que se le habían
// cambiado al otro.
func AlCoger(p model.Punta) map[string]float64 {
	mojado := p.Param("mojado")
	if len(p.Mojado) > 0 {
		mojado = 1
	}
	return map[string]float64{"flujo": p.Param("flujo"), "mojado": mojado, "presion": 0, "giro": 0}
}

// ComoEsta es el pincel que se ha cogido como está ahora, con lo que se le haya cambiado al usarlo.
func ComoEsta(p model.Punta, op Opciones) model.Punta {
	if q := PuntaCon(p, MandosCon(Borrar, op, 0, 0)); q != nil {
		return *q
	}
	return model.Punta{}
}

// EsDeUnToque dice si va por zonas del mismo color, y no por donde pasa la mano.
func EsDeUnToque(h string, op Opciones) bool {
	return h == Bote || h == Borrar && op["modo"] == DeUnToque
}

// donde es una capa que se nota donde se pinte.
func donde(p model.Paso) model.Paso {
	p.Mascara = &model.Mascara{Tipo: model.MascaraPincel}
	return p
}

// ObraDe es lo que hace un gesto con esa herramienta. `alterna` es con Alt, que pintando píxeles hace
// otra cosa.
func ObraDe(h string, op Opciones, q Puesto, alterna bool) Obra {
	m := MandosCon(h, op, q.Radio, q.Dureza)
	var punta *model.Punta
	if EsDeUnToque(h, op) {
		m.Radio, m.Dureza, m.Simetria = 0, 0, 0
	} else {
		punta = PuntaCon(q.Punta, m)
	}
	parecido := &DeParecido{Tolerancia: op["tolerancia"], Continuo: op.si("continuo"), Unido: op.si("unido")}
	borrador := Obra{Trazo: TrazoCon(m, nil, nil), Punta: punta, Capa: donde(Borrador()), Quita: true}
	deAntes := Obra{Trazo: TrazoCon(m, nil, nil), Punta: punta, Capa: donde(ComoEstaba(q.Edicion))}
	alterna = alterna && m.Pixel
	switch {
	case h == Borrar && op["modo"] == ComoAntes, alterna && op["alterna"] == AlternaAntes:
		return deAntes
	case h == Borrar && op["modo"] == FondoFuera:
		borrador.Trazo = TrazoCon(m, nil, parecido)
		return borrador
	case h == Borrar, alterna && op["alterna"] == AlternaBorrar:
		return borrador
	case h == Pintar && op["modo"] == DeColorNuevo:
		return Obra{Trazo: TrazoCon(m, nil, parecido), Punta: punta, Capa: donde(DeOtroColor(q.Color))}
	}
	c := &DeColor{Color: q.Color, Mezcla: q.Mezcla, Protege: op.si("protege")}
	if alterna {
		c.Color = q.Otro
	}
	if h == Pintar && op["modo"] == Mezclando {
		c.Arrastra, c.Ryb, c.Debajo, c.Brocha = op["arrastra"], op.si("ryb"), op.si("debajo"), BrochaSigue
		switch {
		case op.si("carga"):
			c.Brocha = BrochaCargada
		case op.si("limpia"):
			c.Brocha = BrochaLimpia
		}
	}
	return Obra{
		Trazo: TrazoCon(m, c, nil), Punta: punta,
		Capa: model.Paso{Tipo: model.PasoPintura, Params: map[string]float64{"opacidad": 1}},
	}
}

// ObraDeAjuste es lo del pincel de ajuste: dónde se nota `capa` o, con `borrar`, dónde deja de
// notarse.
func ObraDeAjuste(capa model.Paso, op Opciones, q Puesto, borrar bool) Obra {
	m := MandosCon(Pincel, op, q.Radio, q.Dureza)
	t := TrazoCon(m, nil, nil)
	t.Borrar = borrar
	return Obra{Trazo: t, Punta: PuntaCon(q.Punta, m), Capa: donde(capa)}
}

// Por qué no se ha podido pintar.
var (
	ErrBloqueada = errors.New("la capa está bloqueada")
	ErrLlena     = errors.New("a la capa no le cabe otra punta")
)

// Pintado es la receta con ese trazo, en la capa `n` o en una nueva encima de ella (-1, encima de
// todas), y cuál es. Con algo seleccionado, solo ahí.
func Pintado(r model.Receta, n int, o Obra, t model.Trazo, sel *model.Mascara) (model.Receta, int, error) {
	nueva := seleccion.EnLaCapa(o.Capa, sel)
	if sueltas := arbol.Sueltas(r); n >= 0 && n < len(sueltas) {
		suya := sueltas[n].Paso
		poner := func(con model.Paso) (model.Receta, int, error) {
			return arbol.Cambiar(r, []int{n}, func(p *model.Paso) { *p = con }), n, nil
		}
		if MismaCapa(suya, nueva) {
			if con, cabe := ConTrazoMas(suya, t, o.Punta); cabe {
				return poner(con)
			}
		} else if o.Quita && suya.EsCapa() && !suya.EsDeRetoque() && !EsBorrador(suya) {
			if suya.Bloqueo {
				return r, n, ErrBloqueada
			}
			con, cabe := SinLoDe(suya, t, o.Punta, sel)
			if !cabe {
				return r, n, ErrLlena
			}
			return poner(con)
		}
	}
	paso, _ := ConTrazoMas(nueva, t, o.Punta)
	con, donde := arbol.Anyadir(r, paso, n)
	return con, donde, nil
}
