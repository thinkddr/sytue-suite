// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package seleccion hace con lo seleccionado lo que el editor web (`editor/seleccion.ts`): juntarlo
// con otra cosa, invertirlo, moverlo y dárselo a una capa. Lo seleccionado es una máscara que
// todavía no es de ninguna, y sin selección es nil. Nada cambia la que se le da.
package seleccion

import (
	"encoding/json"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Modo es cómo se junta lo que se selecciona con lo que ya estaba.
type Modo string

// Los modos, en el orden de sus botones.
const (
	Nueva  Modo = "nueva"
	Sumar  Modo = "sumar"
	Restar Modo = "restar"
	Cortar Modo = "cortar"
)

// Toda es la foto entera.
func Toda() *model.Mascara { return &model.Mascara{Tipo: model.MascaraCompuesta} }

// intacta dice si está tal como se hizo, sin nada que se aplique después a todo lo que coge.
func intacta(k *model.Mascara) bool {
	return !k.Invertida && len(k.Params) == 0 && len(k.Puntos) == 0 && k.Sitio == nil && k.Pasos == nil &&
		k.Op == "" && !k.Oculta
}

// EsToda dice si es la foto entera.
func EsToda(k *model.Mascara) bool {
	return k != nil && k.Tipo == model.MascaraCompuesta && len(k.Partes) == 0 && intacta(k)
}

func esLisa(k *model.Mascara) bool {
	return k.Tipo == model.MascaraPincel && intacta(k) && !slices.ContainsFunc(k.Trazos, func(t model.Trazo) bool { return !t.Redondo() })
}

func conOp(k model.Mascara, op string) model.Mascara {
	k.Op, k.Oculta = op, false
	return k
}

// ConOtra es una más al final de una compuesta, o las dos en una nueva.
func ConOtra(k *model.Mascara, nueva model.Mascara, op string) *model.Mascara {
	if k.Tipo != model.MascaraCompuesta || !intacta(k) || len(k.Partes) >= model.MaxPartes {
		return &model.Mascara{Tipo: model.MascaraCompuesta, Partes: []model.Mascara{conOp(*k, ""), conOp(nueva, op)}}
	}
	sale := *k
	sale.Partes = append(slices.Clip(k.Partes), conOp(nueva, op))
	return &sale
}

// Junta es la selección con otra: en su lugar, sumada, restada o lo que cogen las dos.
func Junta(k *model.Mascara, nueva model.Mascara, modo Modo) *model.Mascara {
	sola := conOp(nueva, "")
	switch {
	case modo == Nueva, k == nil && modo == Sumar, EsToda(k) && modo == Cortar:
		return &sola
	case k == nil, EsToda(k) && modo == Sumar:
		return k
	case EsToda(k):
		return ConOtra(k, nueva, model.OpRestar)
	}
	// Las zonas y las pinceladas caben en la misma: así no gasta partes.
	borra := slices.ContainsFunc(nueva.Trazos, func(t model.Trazo) bool { return t.Borrar })
	if modo != Cortar && esLisa(k) && esLisa(&sola) && !borra {
		sale := *k
		sale.Trazos = append(slices.Clip(k.Trazos), nueva.Trazos...)
		for i := len(k.Trazos); i < len(sale.Trazos); i++ {
			sale.Trazos[i].Borrar = modo == Restar
		}
		return &sale
	}
	op := ""
	if modo != Sumar {
		op = string(modo)
	}
	return ConOtra(k, nueva, op)
}

// Retocada es con una pasada del pincel que afina o difumina ([model.OpAfinar], [model.OpDifuminar])
// lo que ya hay donde cae. Las seguidas son la misma parte.
func Retocada(k *model.Mascara, nueva model.Mascara, op string) *model.Mascara {
	if k == nil || EsToda(k) {
		return k
	}
	if n := len(k.Partes); n > 0 && k.Tipo == model.MascaraCompuesta && intacta(k) {
		if ultima := k.Partes[n-1]; ultima.Op == op && ultima.Tipo == model.MascaraPincel {
			ultima.Trazos = append(slices.Clip(ultima.Trazos), nueva.Trazos...)
			sale := *k
			sale.Partes = append(slices.Clip(k.Partes[:n-1]), ultima)
			return &sale
		}
	}
	return ConOtra(k, nueva, op)
}

// Invertida es lo que no estaba; nada, si estaba todo.
func Invertida(k *model.Mascara) *model.Mascara {
	if k == nil {
		return Toda()
	}
	if EsToda(k) {
		return nil
	}
	sale := *k
	sale.Invertida = !k.Invertida
	return &sale
}

// ConMandos la cambia con esos parámetros. Lo invertido se cierra antes: si no, crecer sería
// encoger.
func ConMandos(k *model.Mascara, params map[string]float64) *model.Mascara {
	sale := *k
	if k.Invertida {
		sale = model.Mascara{Tipo: model.MascaraCompuesta, Partes: []model.Mascara{*k}}
	}
	sale.Params = juntos(sale.Params, params)
	return &sale
}

func juntos(de, otros map[string]float64) map[string]float64 {
	sale := make(map[string]float64, len(de)+len(otros))
	for _, q := range []map[string]float64{de, otros} {
		for n, v := range q {
			sale[n] = v
		}
	}
	return sale
}

// Punto va en fracciones de la foto, o es lo que mide.
type Punto = [2]float64

// SinMover es el sitio en el que está si no se ha movido, en una foto de esas medidas.
func SinMover(foto Punto) map[string]float64 {
	return map[string]float64{"x": 0.5, "y": 0.5, "ancho": redondeado(foto[0] / max(foto[0], foto[1]))}
}

// Movida es llevada `d`, en fracciones de la foto, que mide `foto`.
func Movida(k *model.Mascara, d, foto Punto) *model.Mascara {
	sale := *k
	if esLisa(k) {
		dentro := true
		sale.Trazos = slices.Clone(k.Trazos)
		for i, t := range sale.Trazos {
			puntos := slices.Clone(t.Puntos)
			for j := range puntos {
				puntos[j] = redondeado(puntos[j] + d[j%2])
				dentro = dentro && puntos[j] >= -model.MaxAlcance && puntos[j] <= model.MaxAlcance+1
			}
			sale.Trazos[i].Puntos = puntos
		}
		if dentro {
			return &sale
		}
		sale = *k
	}
	sitio := k.Sitio
	if sitio == nil {
		sitio = SinMover(foto)
	}
	en := func(v float64) float64 { return redondeado(min(max(v, -model.MaxAlcance), model.MaxAlcance+1)) }
	sale.Sitio = juntos(sitio, map[string]float64{"x": en(sitio["x"] + d[0]), "y": en(sitio["y"] + d[1])})
	return &sale
}

// redondeado se queda con cuatro decimales, como en la web: medio, hacia arriba.
func redondeado(v float64) float64 { return math.Floor(v*1e4+0.5) / 1e4 }

func miraLaFoto(k model.Mascara) bool {
	switch k.Tipo {
	case model.MascaraLuces, model.MascaraColor, model.MascaraMuestra, model.MascaraCanal, model.MascaraBanda:
		return true
	}
	return k.Params["refinado"] != 0 || k.Op == model.OpAfinar || slices.ContainsFunc(k.Partes, miraLaFoto)
}

// ComoMascara es la que sale de una selección. Mira la foto sin capas: aclarar lo oscuro no puede
// hacer que deje de estar cogido.
func ComoMascara(k model.Mascara) model.Mascara {
	if miraLaFoto(k) {
		k.Params = juntos(k.Params, map[string]float64{"original": 1})
	}
	return k
}

// EnLaCapa la deja solo donde está seleccionado, además de donde ya estuviera.
func EnLaCapa(p model.Paso, k *model.Mascara) model.Paso {
	if k == nil || EsToda(k) {
		return p
	}
	suya := ComoMascara(*k)
	if p.Mascara == nil {
		p.Mascara = &suya
		return p
	}
	p.Mascara = Junta(p.Mascara, suya, Cortar)
	return p
}

// Guardada es la receta con esa selección guardada, en el sitio de la que se llamara igual.
func Guardada(r model.Receta, nombre string, k model.Mascara) model.Receta {
	nueva := model.Seleccion{Nombre: nombre, Mascara: k}
	if i := llamada(r, nombre); i >= 0 {
		r.Selecciones = slices.Clone(r.Selecciones)
		r.Selecciones[i] = nueva
		return r
	}
	r.Selecciones = append(slices.Clip(r.Selecciones), nueva)
	return r
}

// Renombrada le cambia el nombre a una guardada; con el de otra, ocupa su sitio.
func Renombrada(r model.Receta, de, a string) model.Receta {
	i := llamada(r, de)
	if i < 0 || de == a {
		return r
	}
	suya := r.Selecciones[i]
	r = SinGuardada(r, a)
	r.Selecciones = slices.Clone(r.Selecciones)
	r.Selecciones[llamada(r, de)] = model.Seleccion{Nombre: a, Mascara: suya.Mascara}
	return r
}

// SinGuardada es la receta sin la de ese nombre.
func SinGuardada(r model.Receta, nombre string) model.Receta {
	r.Selecciones = slices.DeleteFunc(slices.Clone(r.Selecciones), func(s model.Seleccion) bool { return s.Nombre == nombre })
	if len(r.Selecciones) == 0 {
		r.Selecciones = nil
	}
	return r
}

func llamada(r model.Receta, nombre string) int {
	return slices.IndexFunc(r.Selecciones, func(s model.Seleccion) bool { return s.Nombre == nombre })
}

// EnFichero es una selección para guardarla aparte: una receta con ella sola, y así valen las
// mismas reglas.
func EnFichero(nombre string, k model.Mascara) ([]byte, error) {
	return json.MarshalIndent(Guardada(model.Receta{Version: model.VersionReceta, Pasos: []model.Paso{}}, nombre, k), "", " ")
}

// DeFichero es la de un fichero de [EnFichero]; nil si no la hay o no se entiende.
func DeFichero(datos []byte) *model.Mascara {
	var r model.Receta
	if json.Unmarshal(datos, &r) != nil || r.Valida() != nil || len(r.Selecciones) == 0 {
		return nil
	}
	return &r.Selecciones[0].Mascara
}

// Cabe dice si puede ir en la máscara de una capa que ya tuviera otra. Si no, hay que dejarla en
// su contorno.
func Cabe(k *model.Mascara) bool {
	puntos := 0
	for _, t := range k.TodosLosTrazos() {
		puntos += t.Coste()
	}
	return k == nil || (k.Hondura() < model.MaxHondoMascara && puntos <= model.MaxPuntosPincel/2)
}
