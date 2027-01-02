// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package pintando va de lo que está puesto para pintar a lo que queda en la receta: con qué punta,
// qué lleva el trazo y en qué capa cae. La misma cuenta que `editor/pintando.ts`, con los casos de
// `testdata/pintando.json`: lo que se pinta en la web y lo que se pinta con la app son lo mismo.
package pintando

import (
	"bytes"
	"encoding/json"
	"maps"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/seleccion"
)

// Mandos es lo que está puesto para pintar, además del pincel que se ha cogido.
type Mandos struct {
	Radio, Dureza, Opacidad, Flujo float64
	// Presion es que el tamaño siga a la del lápiz, diga lo que diga el pincel.
	Presion, Mojado bool
	// Pixel es ir píxel a píxel, sin suavizar el borde.
	Pixel bool
	// Giro es lo que se gira la punta, en grados.
	Giro float64
	// Simetria son los ejes en los que se repite; 0 es ninguno.
	Simetria int
	Espejo   bool
	Centro   [2]float64
	Angulo   float64
}

// DeColor es lo de los que pintan.
type DeColor struct {
	Color  [3]float64
	Mezcla string
	// Protege es solo donde ya hay pintura.
	Protege bool
	// Brocha es qué lleva al empezar cada trazo; con cero es un pincel.
	Brocha      int
	Arrastra    float64
	Ryb, Debajo bool
}

// DeParecido es lo de los que miran la foto, y solo cogen lo que se parece a lo que tienen debajo:
// en cada sitio (Continuo), o donde empezaron; y solo lo que está junto (Unido), o todo.
type DeParecido struct {
	Tolerancia      float64
	Continuo, Unido bool
}

// Lo que lleva la brocha al empezar un trazo.
const (
	BrochaCargada = 1 // de su color
	BrochaLimpia  = 2
	BrochaSigue   = 3 // lo que le quedara del anterior
)

func redondeado(v float64) float64 { return math.Floor(v*1e4+0.5) / 1e4 }

func uno(si bool) float64 {
	if si {
		return 1
	}
	return 0
}

// menosLos deja los que no valen lo que se da por puesto; sin ninguno, nil.
func menosLos(si, params map[string]float64) map[string]float64 {
	for p, v := range params {
		if params[p] = redondeado(v); params[p] == si[p] {
			delete(params, p)
		}
	}
	if len(params) == 0 {
		return nil
	}
	return params
}

// EnVuelta son unos grados, de -180 a 180.
func EnVuelta(g float64) float64 { return g - 360*math.Floor(g/360+0.5) }

// PuntaCon es el pincel que se ha cogido, con lo que se le haya cambiado; nil si se queda en el
// redondo de siempre.
func PuntaCon(p model.Punta, m Mandos) *model.Punta {
	p = p.Clonar()
	q := map[string]float64{}
	maps.Copy(q, p.Params)
	q["flujo"] = m.Flujo
	if m.Pixel {
		q["pixel"] = 1
		if len(p.Dibujos) == 0 {
			q["cuadrada"] = 1
		}
	}
	if m.Giro != 0 {
		q["angulo"] = EnVuelta(q["angulo"] + m.Giro)
	}
	switch {
	case !m.Mojado:
		q["mojado"], p.Mojado = 0, nil
	case len(p.Mojado) == 0:
		q["mojado"] = 1
	}
	if m.Presion {
		p.Varia = slices.DeleteFunc(p.Varia, func(v model.Variacion) bool { return v.Que == "tamanyo" })
		p.Varia = append(p.Varia, model.Variacion{Que: "tamanyo", Con: model.CanalPresion, Cuanto: 1})
	}
	p.Params = menosLos(map[string]float64{"flujo": 1, "acumula": 1, "redondez": 1, "texescala": 1}, q)
	if string(escrito(p)) == "{}" {
		return nil
	}
	return &p
}

// CanalesDe es lo que hay que apuntar de la mano para pintar con ella.
func CanalesDe(p *model.Punta) []string {
	if p == nil {
		return nil
	}
	var canales []string
	for _, una := range append([]model.Punta{*p}, p.Otras...) {
		for _, v := range una.Varia {
			con := v.Con
			if con == "lentitud" {
				con = model.CanalVelocidad
			}
			if v.Cuanto > 0 && slices.Contains(model.CanalesDeTrazo, con) && !slices.Contains(canales, con) {
				canales = append(canales, con)
			}
		}
	}
	slices.Sort(canales)
	return canales
}

// TrazoCon es el trazo que sale de los mandos, a falta de por dónde pasa. `c` es de los que pintan y
// `s` de los que miran la foto.
func TrazoCon(m Mandos, c *DeColor, s *DeParecido) model.Trazo {
	q := map[string]float64{"opacidad": m.Opacidad}
	if m.Simetria > 0 {
		q["simetria"], q["espejo"], q["sangulo"] = float64(m.Simetria), uno(m.Espejo), m.Angulo
		q["sx"], q["sy"] = m.Centro[0], m.Centro[1]
	}
	t := model.Trazo{Radio: redondeado(m.Radio), Dureza: redondeado(m.Dureza)}
	if c != nil {
		q["r"], q["g"], q["b"], q["protege"], t.Mezcla = c.Color[0], c.Color[1], c.Color[2], uno(c.Protege), c.Mezcla
		if c.Brocha > 0 {
			q["brocha"], q["arrastra"], q["ryb"], q["debajo"] = float64(c.Brocha), c.Arrastra, uno(c.Ryb), uno(c.Debajo)
		}
	}
	if s != nil {
		q["continuo"], q["suelto"] = uno(s.Continuo), uno(!s.Unido)
	}
	t.Params = menosLos(map[string]float64{"opacidad": 1, "sx": 0.5, "sy": 0.5}, q)
	if s != nil {
		// Que mire la foto es llevarla, aunque sea cero.
		if t.Params == nil {
			t.Params = map[string]float64{}
		}
		t.Params["tolerancia"] = redondeado(s.Tolerancia)
	}
	return t
}

// conUno pone un trazo más donde hay otros, con su punta; false si no le cabe otra.
func conUno(trazos []model.Trazo, puntas []model.Punta, t model.Trazo, p *model.Punta) ([]model.Trazo, []model.Punta, bool) {
	if p != nil {
		suya := escrito(*p)
		i := slices.IndexFunc(puntas, func(o model.Punta) bool { return bytes.Equal(escrito(o), suya) })
		if i < 0 {
			if i = len(puntas); i >= model.MaxPuntas {
				return trazos, puntas, false
			}
			puntas = append(slices.Clip(puntas), p.Clonar())
		}
		t.Punta = i + 1
	}
	return append(slices.Clip(trazos), t), puntas, true
}

// enSuPincel lo pone en el de una máscara, que si está recortada es la primera de sus partes.
func enSuPincel(k model.Mascara, t model.Trazo, p *model.Punta) (_ model.Mascara, cabe bool) {
	if k.Tipo == model.MascaraCompuesta {
		k.Partes = slices.Clone(k.Partes)
		k.Partes[0], cabe = enSuPincel(k.Partes[0], t, p)
		return k, cabe
	}
	k.Trazos, k.Puntas, cabe = conUno(k.Trazos, k.Puntas, t, p)
	return k, cabe
}

// ConTrazoMas es la capa con un trazo más: pintado, si es de pintura, o en el pincel que dice dónde
// se nota. False si no le cabe la punta.
func ConTrazoMas(p model.Paso, t model.Trazo, punta *model.Punta) (_ model.Paso, cabe bool) {
	if p.Tipo == model.PasoPintura {
		p.Trazos, p.Puntas, cabe = conUno(p.Trazos, p.Puntas, t, punta)
		return p, cabe
	}
	return EnSuMascara(p, t, punta)
}

// EnSuMascara es lo mismo, siempre en el pincel que dice dónde se nota: el de una capa de pintura
// también.
func EnSuMascara(p model.Paso, t model.Trazo, punta *model.Punta) (_ model.Paso, cabe bool) {
	k := model.Mascara{Tipo: model.MascaraPincel}
	if p.Mascara != nil {
		k = *p.Mascara
	}
	k, cabe = enSuPincel(k, t, punta)
	p.Mascara = &k
	return p, cabe
}

// escrito es algo de la receta en JSON, para compararlo: los números y los nombres van en su orden.
func escrito(que any) []byte {
	b, _ := json.Marshal(que) //nolint:errchkjson // son números y textos
	return b
}

// sinPintar es una máscara sin lo que se ha pintado en ella.
func sinPintar(k model.Mascara) model.Mascara {
	k.Trazos, k.Puntas = nil, nil
	if len(k.Partes) > 0 {
		k.Partes = slices.Clone(k.Partes)
		k.Partes[0] = sinPintar(k.Partes[0])
	}
	return k
}

func mismaForma(a, b model.Mascara) bool {
	return bytes.Equal(escrito(sinPintar(a)), escrito(sinPintar(b)))
}

// MismaCapa dice si se puede seguir pintando en `p` lo que se empezaría en `nueva`. La opacidad es de
// lo pintado.
func MismaCapa(p, nueva model.Paso) bool {
	if p.Tipo != nueva.Tipo || p.Bloqueo || p.Mezcla != nueva.Mezcla {
		return false
	}
	if p.Tipo == model.PasoPintura {
		// Sin nada seleccionado se sigue en la que sea; con algo, en la que se recortó igual.
		return nueva.Mascara == nil || p.Mascara != nil && bytes.Equal(escrito(p.Mascara), escrito(nueva.Mascara))
	}
	suyos := func(p model.Paso) []byte {
		q := maps.Clone(p.Params)
		delete(q, "opacidad")
		return escrito([]any{len(q), q, p.Puntos, p.Edicion})
	}
	return p.Mascara != nil && nueva.Mascara != nil && bytes.Equal(suyos(p), suyos(nueva)) && mismaForma(*p.Mascara, *nueva.Mascara)
}

// SinLoDe es la capa sin lo que tapa ese trazo: lo borra, si es de pintura; de las demás quita dónde
// se notan. Con algo seleccionado, solo ahí. False si no le cabe.
func SinLoDe(p model.Paso, t model.Trazo, punta *model.Punta, sel *model.Mascara) (_ model.Paso, cabe bool) {
	var corte *model.Mascara
	if sel != nil && !seleccion.EsToda(sel) {
		suya := seleccion.ComoMascara(*sel)
		suya.Op = model.OpCortar
		corte = &suya
	}
	// Lo que mira la foto lo sabe hacer una máscara, y no un trazo de los que pintan.
	if _, mira := t.Params["tolerancia"]; p.Tipo == model.PasoPintura && corte == nil && !mira {
		t.Borrar = true
		p.Trazos, p.Puntas, cabe = conUno(p.Trazos, p.Puntas, t, punta)
		return p, cabe
	}
	k, cabe := menosEse(p.Mascara, t, punta, corte)
	p.Mascara = &k
	return p, cabe
}

func menosEse(k *model.Mascara, t model.Trazo, punta *model.Punta, corte *model.Mascara) (_ model.Mascara, cabe bool) {
	if k != nil && k.Tipo == model.MascaraPincel && corte == nil {
		t.Borrar = !k.Invertida
		return enSuPincel(*k, t, punta)
	}
	vacia := model.Mascara{Tipo: model.MascaraPincel}
	if corte != nil {
		vacia = model.Mascara{Tipo: model.MascaraCompuesta, Partes: []model.Mascara{vacia, *corte}}
	}
	alReves, restada := vacia, vacia
	alReves.Invertida, restada.Op = true, model.OpRestar
	if k == nil {
		return enSuPincel(alReves, t, punta)
	}
	if k.Invertida && mismaForma(*k, alReves) {
		return enSuPincel(*k, t, punta)
	}
	if n := len(k.Partes) - 1; n >= 0 && !k.Invertida && mismaForma(k.Partes[n], restada) {
		q := *k
		q.Partes = slices.Clone(k.Partes)
		q.Partes[n], cabe = enSuPincel(k.Partes[n], t, punta)
		return q, cabe
	}
	nueva, cabe := enSuPincel(vacia, t, punta)
	return *seleccion.ConOtra(k, nueva, model.OpRestar), cabe
}

// Borrador es la capa que borra la foto: lo que haya debajo, donde se pinte.
func Borrador() model.Paso {
	return model.Paso{Tipo: model.PasoRelleno, Mezcla: "borrar", Params: map[string]float64{"opacidad": 1, "r": 0, "g": 0, "b": 0}}
}

// EsBorrador dice si una capa es de esas.
func EsBorrador(p model.Paso) bool { return p.Tipo == model.PasoRelleno && p.Mezcla == "borrar" }

// DeOtroColor es la que cambia de color lo que hay, con su luz y con lo vivo que era.
func DeOtroColor(c [3]float64) model.Paso {
	return model.Paso{Tipo: model.PasoRelleno, Mezcla: "tono", Params: map[string]float64{"opacidad": 1, "r": c[0], "g": c[1], "b": c[2]}}
}

// ComoEstaba es la que deja ver cómo estaba la foto con esos pasos.
func ComoEstaba(edicion []model.Paso) model.Paso {
	return model.Paso{Tipo: model.PasoAntes, Params: map[string]float64{"opacidad": 1}, Edicion: edicion}
}
