// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import "slices"

// # Cambiar la foto de forma
//
// Los que la llevan a otra forma con unas asas puestas encima: una malla, un cuadro en perspectiva,
// unos puntos sueltos. Todos guardan de dónde sale cada asa en la foto y dónde se ve, así que quitar
// la capa, o igualar las dos, deja la foto como estaba.
const (
	// PasoMalla dobla la foto con una rejilla de curvas. En Puntos, sus nudos por filas, cada uno
	// con NumerosPorNudo.
	PasoMalla TipoPaso = "malla"
	// PasoPlanos la lleva a la perspectiva de uno o dos cuadros, que comparten un lado. En Puntos,
	// sus esquinas donde se ven —las de arriba de izquierda a derecha, y las de abajo— y las mismas
	// de donde salen.
	PasoPlanos TipoPaso = "planos"
	// PasoEsfera gira una foto de 360×180 como la esfera que es.
	PasoEsfera TipoPaso = "esfera"
	// PasoAnclas la estira para que unos puntos caigan en otros. En Puntos, de dónde y a dónde.
	PasoAnclas TipoPaso = "anclas"

	// PasoProyeccion edita una parte de la foto como si se viera de frente: un cuadro en
	// perspectiva (modo 0, con sus cuatro esquinas en Puntos, desde la de arriba a la izquierda y
	// en el sentido del reloj) o lo que se ve en una dirección de una de 360×180 (modo 1). Sus Pasos
	// son los de una foto suelta, retoque incluido, medidos en esa vista; vuelve a su sitio lo que
	// cambian, y lo demás no se toca.
	PasoProyeccion TipoPaso = "proyeccion"
)

// NumerosPorNudo son los de cada uno en una malla: si es agudo; dónde se ve y sus cuatro asas
// —izquierda, derecha, arriba y abajo, medidas desde él— y lo mismo de donde sale.
const NumerosPorNudo = 21

const (
	// MaxLadoDeMalla son los nudos de una fila o de una columna, y MaxNudos, los que puede haber.
	MaxLadoDeMalla = 16
	MaxNudos       = 144
)

// NumerosPorAncla son los de cada una: de dónde sale y dónde se ve.
const NumerosPorAncla = 4

// Los modos de [PasoProyeccion].
const (
	ProyeccionPlano  = 0
	ProyeccionEsfera = 1
)

// deEsfera es hacia dónde se mira: a los lados, arriba o abajo, y con la cabeza ladeada.
var deEsfera = limites{"giro": {-180, 180}, "cabeceo": {-90, 90}, "alabeo": {-180, 180}}

// deProyeccion: el campo de visión, a lo ancho, y cuánto se estira la vista a lo ancho, que en un
// cuadro en perspectiva no se puede saber y se dice a ojo.
var deProyeccion = con(con(deCapa, deEsfera), limites{"campo": {10, 150}, "estirar": {0.05, 20}})

func init() {
	lado := [2]float64{2, MaxLadoDeMalla}
	rangos[PasoMalla] = limites{"columnas": lado, "filas": lado}
	rangos[PasoPlanos] = limites{"caras": {1, 2}}
	rangos[PasoEsfera] = deEsfera
	rangos[PasoAnclas] = limites{"fuera": {0, 3}}
	rangos[PasoProyeccion] = limites{"modo": {0, 1}}
	// corta: lo de fuera de los cuadros se queda como estaba. cuartos y los espejos le dan la vuelta a
	// la foto dentro de ellos.
	deMas[PasoPlanos] = limites{"corta": {0, 1}, "cuartos": {0, 3}, "espejoh": {0, 1}, "espejov": {0, 1}}
	numerosDePaso[PasoAnclas] = listaDeNumeros{De: [][2]float64{enElMarco, enElMarco, enElMarco, enElMarco}, Cuantas: []int{1, 32}}
}

// EsquinasDePlanos son las de un [PasoPlanos] con tantas caras, sin contar de dónde salen.
func EsquinasDePlanos(caras int) int { return 2 * (caras + 1) }

// validaForma comprueba los números de los pasos de este fichero que no son una lista suelta.
func (p Paso) validaForma() error {
	switch p.Tipo {
	case PasoMalla:
		n := int(p.Params["columnas"]) * int(p.Params["filas"])
		if n > MaxNudos {
			return invalido("una malla de %d nudos; el máximo es %d", n, MaxNudos)
		}
		if len(p.Puntos) != n*NumerosPorNudo {
			return invalido("a la malla le sobran o le faltan nudos")
		}
		for i := 0; i < len(p.Puntos); i += NumerosPorNudo {
			if v := p.Puntos[i]; v != 0 && v != 1 {
				return invalido("malla.puntos = %g, y es sí o no", v)
			}
		}
	case PasoPlanos:
		if len(p.Puntos) != 4*EsquinasDePlanos(int(p.Params["caras"])) {
			return invalido("a la perspectiva le sobran o le faltan esquinas")
		}
	case PasoProyeccion:
		if err := p.validaProyeccion(); err != nil {
			return err
		}
	}
	for _, v := range p.Puntos {
		if err := numero(p.Tipo+".puntos", v, enElMarco[0], enElMarco[1]); err != nil {
			return err
		}
	}
	return nil
}

func (p Paso) validaProyeccion() error {
	esferas := []string{"giro", "cabeceo", "alabeo", "campo"}
	if p.Params["modo"] == ProyeccionPlano {
		if len(p.Puntos) != 8 {
			return invalido("un cuadro son cuatro esquinas")
		}
		for _, n := range esferas {
			if _, hay := p.Params[n]; hay {
				return invalido("un cuadro no lleva %q", n)
			}
		}
		return nil
	}
	if len(p.Puntos) != 0 {
		return invalido("mirar una esfera no lleva esquinas")
	}
	for _, n := range esferas {
		if _, hay := p.Params[n]; !hay {
			return invalido("a la proyección le falta el parámetro %q", n)
		}
	}
	return nil
}

// ConForma dice si el paso cambia de sitio también lo que tapa: recortado a la capa de debajo, le
// mueve la silueta.
func (p Paso) ConForma() bool {
	return slices.Contains([]TipoPaso{PasoMalla, PasoPlanos, PasoEsfera, PasoAnclas}, p.Tipo)
}
