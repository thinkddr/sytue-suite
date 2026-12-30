// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"maps"
	"slices"
)

// El retoque que solo sabe hacer el motor de Go, y lo que lo saca de la foto de partida para
// darlo donde haga falta: encima de unas capas, o en una sola de las dos mitades en las que se
// separa una foto.
const (
	// PasoRellenar tapa lo que coge su máscara con trozos de lo de alrededor, elegidos por lo que
	// se parecen. Otra `semilla` elige otros.
	PasoRellenar TipoPaso = "rellenar"
	// PasoDedo arrastra el color por donde pasa el pincel.
	PasoDedo TipoPaso = "dedo"
	// PasoRetoque es una capa con pasos de retoque dentro, que se dan a lo que haya debajo.
	PasoRetoque TipoPaso = "retoque"
	// PasoSeparacion parte lo de debajo en dos, la luz y el color por un lado y el detalle por otro,
	// y a cada mitad le da sus capas. metodo: 0 gaussiano, 1 mediana, 2 bilateral. Las del detalle
	// van en un grupo con `alta`; las demás son de la otra. ver: 0 las dos juntas, 1 la de la luz, 2 la
	// del detalle.
	PasoSeparacion TipoPaso = "separacion"
	// PasoTonos aclara u oscurece solo un rango: 0 las sombras, 1 los medios, 2 las luces.
	PasoTonos TipoPaso = "tonos"
	// PasoCopia pone otra vez lo que coge su máscara, que aquí es lo que se copia y no dónde se
	// nota. Se coloca como [PasoImagen]. hueco: 0 lo de antes se queda, 1 se quita, 2 se rellena con
	// lo de alrededor.
	PasoCopia TipoPaso = "copia"
)

// Los modos de [PasoLicuar]. Del 5 en adelante, solo aquí. Los tres últimos son de toda la foto y
// no llevan pincel.
const (
	LicuarEmpujar = iota
	LicuarInflar
	LicuarEncoger
	LicuarGirar
	LicuarGirarAlReves
	LicuarIzquierda // empuja hacia la izquierda de por donde va el pincel
	LicuarDerecha
	LicuarTurbulencia
	LicuarDeshacer
	LicuarCongelar // lo congelado no se mueve
	LicuarDescongelar
	LicuarClonar        // la deformación de a (dx, dy)
	LicuarMalla         // la deja en `malla` veces lo que era
	LicuarCongelarTodo  //
	LicuarInvertirHielo // lo congelado, suelto, y al revés
)

var (
	// deTrasplante son los de lo que se copia de otro sitio: girado, a otro tamaño o del revés,
	// alrededor de (x, y), que es donde cae el (x+dx, y+dy).
	deTrasplante = limites{
		"giro": {-180, 180}, "escala": {0.1, 10}, "espejoh": {0, 1}, "espejov": {0, 1}, "x": {-1, 2}, "y": {-1, 2},
	}
	// deRetoqueMas son los que pueden llevar los de retoque, además de su opacidad.
	deRetoqueMas = map[TipoPaso]limites{
		PasoClonar:   deTrasplante,
		PasoCorregir: con(deTrasplante, limites{"solotextura": {0, 1}, "transparente": {0, 1}}),
		PasoLicuar:   {"perfil": {0, 3}, "malla": {0, 2}, "dx": {-1, 1}, "dy": {-1, 1}},
		PasoRellenar: {"semilla": {0, 999}},
	}
	deSeparacion = con(deCapa, limites{"tolerancia": {0.01, 1}, "ver": {0, 2}})
	deCopia      = con(deCapa, limites{
		"angulo": {-180, 180}, "estirar": {0.05, 20}, "inclinar": {-75, 75},
		"espejoh": {0, 1}, "espejov": {0, 1}, "hueco": {0, 2},
	})
)

func init() {
	rangos[PasoLicuar] = limites{"modo": {0, LicuarInvertirHielo}, "fuerza": {0, 1}}
	rangos[PasoRellenar] = limites{}
	rangos[PasoDedo] = limites{"fuerza": {0, 1}}
	rangos[PasoRetoque] = limites{}
	rangos[PasoSeparacion] = limites{"metodo": {0, 2}, "radio": {0, 0.1}}
	rangos[PasoTonos] = limites{"rango": {0, 2}, "valor": {-1, 1}}
	rangos[PasoCopia] = maps.Clone(rangos[PasoImagen])
	deMas[PasoTonos] = limites{"conserva": {0, 1}}
	deMas[PasoGrupo] = limites{"alta": {0, 1}}
}

// MaxRadioDedo es el del pincel del dedo, que se lleva consigo lo que tapa.
const MaxRadioDedo = 0.1

// Contenedor dice si un paso lleva otros dentro.
func (p Paso) Contenedor() bool {
	return p.Tipo == PasoGrupo || p.Tipo == PasoSeparacion || p.Tipo == PasoRetoque || p.EsCompuesta()
}

// LlevaPasos dice si los lleva dentro, sea o no un contenedor: los de una proyección son de otra foto,
// que es la vista, y no se mezclan con los de fuera.
func (p Paso) LlevaPasos() bool { return p.Contenedor() || p.Tipo == PasoProyeccion }

// Admite dice si `d` puede ir dentro de `p`: en una capa de retoque van los de retoque, menos el
// objetivo, que es de la foto entera; en una proyección, esos y las capas, que son los de una foto; en una
// forma compuesta, formas; en los demás, capas.
func (p Paso) Admite(d Paso) bool {
	deRetoque := d.EsDeRetoque() && d.Tipo != PasoLente
	switch p.Tipo {
	case PasoRetoque:
		return deRetoque
	case PasoProyeccion:
		return deRetoque || (d.EsCapa() && d.Tipo != PasoProyeccion)
	case PasoTrazado:
		return p.EsCompuesta() && d.Tipo == PasoTrazado
	}
	return p.Contenedor() && d.EsCapa()
}

// ConPincel dice si el paso se da por donde pasa un pincel.
func (p Paso) ConPincel() bool {
	switch p.Tipo {
	case PasoClonar, PasoCorregir, PasoDedo:
		return true
	case PasoLicuar:
		return p.Params["modo"] < LicuarMalla
	}
	return false
}

// Pinceladas son las de un paso de retoque: lo pintado, sin contar lo que lo recorta.
func (p Paso) Pinceladas() []Trazo {
	switch m := p.Mascara; {
	case m == nil:
		return nil
	case m.Tipo == MascaraCompuesta && len(m.Partes) > 0:
		return m.Partes[0].Trazos
	default:
		return m.Trazos
	}
}

// pincelDeRetoque es el de una máscara de las que lleva el retoque, si lo es.
func (m Mascara) pincelDeRetoque() (pincel Mascara, hay bool) {
	pincel = m
	if m.Tipo == MascaraCompuesta {
		if m.Invertida || len(m.Partes) == 0 {
			return pincel, false
		}
		pincel = m.Partes[0]
	}
	return pincel, pincel.Tipo == MascaraPincel && !pincel.Invertida && !pincel.Oculta && pincel.Op == "" &&
		pincel.Puntos == nil && pincel.Sitio == nil && pincel.Pasos == nil
}

// validaDonde comprueba la máscara de un paso de retoque: un pincel, o un pincel recortado por lo
// que esté seleccionado, que entonces es la primera parte de una compuesta. Rellenar admite
// cualquiera.
func (p Paso) validaDonde() error {
	m := p.Mascara
	if m == nil {
		if p.ConPincel() || p.Tipo == PasoRellenar {
			return invalido("%s necesita saber dónde: le falta el pincel", p.Tipo)
		}
		return nil
	}
	if p.Tipo == PasoRellenar {
		return m.valida(opcionalesDeMascaraDe(m.Tipo), false)
	}
	pincel, hay := m.pincelDeRetoque()
	if !hay || !p.ConPincel() {
		return invalido("%s no admite esa máscara", p.Tipo)
	}
	opcionales := opcionalesDePincel
	if m.Tipo == MascaraCompuesta {
		opcionales = opcionalesDeMascara
	}
	if p.Tipo == PasoLicuar || p.Tipo == PasoDedo {
		if m.Tipo == MascaraPincel {
			opcionales = nil
		}
		if slices.ContainsFunc(pincel.Trazos, func(t Trazo) bool { return t.Borrar || t.EsZona() || !t.Redondo() }) {
			return invalido("%s solo lleva pinceladas", p.Tipo)
		}
	}
	if p.Tipo == PasoDedo && slices.ContainsFunc(pincel.Trazos, func(t Trazo) bool { return t.Radio > MaxRadioDedo }) {
		return invalido("el dedo no es tan grande")
	}
	return m.valida(opcionales, false)
}
