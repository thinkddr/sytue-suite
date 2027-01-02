// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import "slices"

// # Selecciones
//
// Lo seleccionado es una máscara que todavía no es de ninguna capa: se junta con otras, se
// agranda, se afina y se mueve igual, y al añadir una capa pasa a ser la suya. La de ahora está
// solo en el editor ([Receta.Seleccion]); las que se guardan van en la receta con su nombre, como
// los canales de reserva de otros editores, y no cambian ni un píxel de la foto.
type Seleccion struct {
	Nombre  string  `json:"nombre"`
	Mascara Mascara `json:"mascara"`
}

// Lo que sirve sobre todo para seleccionar, aunque valga para cualquier capa.
const (
	// MascaraMuestra coge lo que se parece a un color; modelo: 0 rojo, verde y azul, 1 el tono, 2
	// lo que ve un ojo (Lab), 3 la luz, 4 las tintas.
	MascaraMuestra = "muestra"
	// MascaraSilueta es lo que ocupa una capa, de la que lleva una copia en Pasos; con luz, tanto
	// como brille.
	MascaraSilueta = "silueta"
)

// Los canales de [MascaraCanal], además de la luz y los tres colores.
const (
	CanalOpacidad = 4
	CanalCMYK     = 5 // y los tres siguientes
	CanalLab      = 9 // y los dos siguientes
)

// Dos operaciones de las partes de una compuesta que no la juntan con las de antes: la cambian
// donde caen, tanto como diga su `alcance`.
const (
	OpAfinar    = "afinar"    // pega a los bordes de la foto lo que hay hasta ahí
	OpDifuminar = "difuminar" // y deshace el borde
)

const (
	MaxSelecciones = 32
	// MaxHondoMascara es cuántas máscaras caben una dentro de otra.
	MaxHondoMascara = 5
	// AlcanceDeOficio es el de esas dos operaciones cuando no lo dicen.
	AlcanceDeOficio = 0.2
)

var deSitio = limites{"angulo": {-180, 180}, "estirar": {0.05, 20}, "inclinar": {-75, 75}}

func init() {
	rangosMascara[MascaraMuestra] = con(rgb, limites{"modelo": {0, 4}, "tolerancia": {0, 1}, "suavidad": {0, 1}})
	rangosMascara[MascaraSilueta] = limites{"luz": {0, 1}}
}

func (s Seleccion) valida() error {
	if s.Nombre == "" {
		return invalido("una selección guardada necesita nombre")
	}
	if err := letrero("una selección", s.Nombre); err != nil {
		return err
	}
	return s.Mascara.valida(opcionalesDeMascaraDe(s.Mascara.Tipo), false)
}

// enTodas son los pasos de la receta y, como si fueran de una capa, las selecciones guardadas: lo
// que ocupa en su registro y todo lo que nombra.
func (r Receta) enTodas() []Paso {
	pasos := slices.Clip(r.Pasos)
	for i := range r.Selecciones {
		pasos = append(pasos, Paso{Mascara: &r.Selecciones[i].Mascara})
	}
	return pasos
}

// validaMas comprueba lo que una máscara lleva además de sus parámetros y sus trazos.
func (m Mascara) validaMas(dentro bool) error {
	if err := curva("la curva de una máscara", m.Puntos); err != nil {
		return err
	}
	if m.Sitio != nil {
		if err := validaParams("el sitio de una máscara", m.Sitio, rangos[PasoImagen], deSitio); err != nil {
			return err
		}
	}
	if !dentro {
		if m.Op != "" || m.Oculta {
			return invalido("la operación de una máscara es entre las partes de una compuesta")
		}
		if m.Hondura() > MaxHondoMascara {
			return invalido("más de %d máscaras, una dentro de otra", MaxHondoMascara)
		}
	}
	switch m.Op {
	case "", OpRestar, OpCortar, OpXor, OpAfinar, OpDifuminar:
	default:
		return invalido("operación de máscara desconocida %q", m.Op)
	}
	if m.Tipo == MascaraSilueta {
		if len(m.Pasos) != 1 || !m.Pasos[0].EsContenido() {
			return invalido("una silueta es la de una capa que pone algo")
		}
		return m.Pasos[0].Valida()
	}
	if m.Pasos != nil {
		return invalido("solo la silueta lleva una capa")
	}
	if m.Tipo != MascaraCompuesta {
		if m.Partes != nil {
			return invalido("solo la máscara compuesta lleva partes")
		}
		return nil
	}
	if len(m.Partes) > MaxPartes {
		return invalido("una máscara compuesta lleva hasta %d", MaxPartes)
	}
	for _, k := range m.Partes {
		if err := k.valida(opcionalesDeMascaraDe(k.Tipo), true); err != nil {
			return err
		}
	}
	return nil
}

// Hondura es cuántas hay una dentro de otra, contando esta.
func (m Mascara) Hondura() (n int) {
	for _, k := range m.Partes {
		n = max(n, k.Hondura())
	}
	Recorrer(m.Pasos, func(p Paso) {
		if p.Mascara != nil {
			n = max(n, p.Mascara.Hondura())
		}
	})
	return n + 1
}

// Siluetas son las capas de las que una máscara coge lo que ocupan.
func (m *Mascara) Siluetas() (pasos []Paso) {
	if m == nil {
		return nil
	}
	pasos = slices.Clip(m.Pasos)
	for i := range m.Partes {
		pasos = append(pasos, m.Partes[i].Siluetas()...)
	}
	return pasos
}

// MiraOriginal dice si alguna máscara mira la foto sin ninguna capa.
func (r Receta) MiraOriginal() (si bool) {
	recorrerTodo(r.Pasos, 0, func(p Paso, _ int) { si = si || p.Mascara.miraOriginal() })
	return si
}

func (m *Mascara) miraOriginal() bool {
	return m != nil && (m.Params["original"] != 0 ||
		slices.ContainsFunc(m.Partes, func(k Mascara) bool { return k.miraOriginal() }))
}
