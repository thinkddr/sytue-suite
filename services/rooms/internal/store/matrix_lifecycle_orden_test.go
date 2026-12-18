// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"testing"
)

// Qué se hace con una orden del ciclo de vida frente al espejo. Es la misma
// decisión que se tomaba con la fila tomada durante la llamada a Synapse; ahora
// se toma al marcar y otra vez antes de llamar, y por eso tiene que dar lo mismo.
//
// VISTO EN ROJO (2026-12-13): con `o.version <= f.version` en el primer caso, «la
// misma retirada a medias se reintenta» y los dos de «misma versión, otro estado»
// salían cicloNada; sin el caso del conflicto, «misma versión, otro estado» salía
// cicloAplicar y su variante aplicada, cicloNada.
func TestOrdenCicloDecidir(t *testing.T) {
	casos := []struct {
		nombre string
		orden  ordenCiclo
		fila   filaCiclo
		quiere decisionCiclo
	}{
		{"una activación vieja no reabre una retirada", ordenCiclo{"active", 19}, filaCiclo{"suspended", 20, true}, cicloNada},
		{"una retirada vieja no cierra una activación", ordenCiclo{"suspended", 20}, filaCiclo{"active", 21, true}, cicloNada},
		{"la misma retirada ya aplicada no se repite", ordenCiclo{"suspended", 20}, filaCiclo{"suspended", 20, true}, cicloNada},
		{"la misma retirada a medias se reintenta", ordenCiclo{"suspended", 20}, filaCiclo{"suspended", 20, false}, cicloAplicar},
		{"misma versión, otro estado", ordenCiclo{"active", 20}, filaCiclo{"suspended", 20, false}, cicloConflicto},
		{"misma versión, otro estado, aplicada", ordenCiclo{"deleted", 20}, filaCiclo{"suspended", 20, true}, cicloConflicto},
		{"una activación nueva sobre una retirada", ordenCiclo{"active", 21}, filaCiclo{"suspended", 20, true}, cicloAplicar},
		{"una retirada nueva sobre una activación", ordenCiclo{"removed", 8}, filaCiclo{"active", 0, true}, cicloAplicar},
		{"una retirada nueva sobre otra a medias", ordenCiclo{"deleted", 22}, filaCiclo{"suspended", 21, false}, cicloAplicar},
	}
	for _, c := range casos {
		if got := c.orden.decidir(c.fila); got != c.quiere {
			t.Errorf("%s: decidir(%+v, %+v) = %d, quiere %d", c.nombre, c.orden, c.fila, got, c.quiere)
		}
	}
}

// Confirmar después de la llamada a Synapse solo si nadie más nuevo entró
// mientras tanto: si no, una activación que tardó pisaría a la revocación que
// llegó durante su llamada.
//
// VISTO EN ROJO (2026-12-13): comparando solo el estado, «entró una revocación más
// nueva» daba true (de suspended 20 a suspended 22); comparando también applied,
// «la retirada terminó sus salas» daba false.
func TestConfirmableSoloSiNadieMasNuevoEntro(t *testing.T) {
	casos := []struct {
		nombre          string
		alLlamar, ahora filaCiclo
		quiere          bool
	}{
		{"nadie entró", filaCiclo{"suspended", 20, true}, filaCiclo{"suspended", 20, true}, true},
		{"la retirada terminó sus salas", filaCiclo{"suspended", 20, false}, filaCiclo{"suspended", 20, true}, true},
		{"entró una revocación más nueva", filaCiclo{"suspended", 20, true}, filaCiclo{"suspended", 22, false}, false},
		{"entró una activación más nueva", filaCiclo{"removed", 30, false}, filaCiclo{"active", 31, true}, false},
		{"entró una retirada más nueva de otro estado", filaCiclo{"suspended", 21, false}, filaCiclo{"deleted", 22, false}, false},
	}
	for _, c := range casos {
		if got := confirmable(c.alLlamar, c.ahora); got != c.quiere {
			t.Errorf("%s: confirmable(%+v, %+v) = %v, quiere %v", c.nombre, c.alLlamar, c.ahora, got, c.quiere)
		}
	}
}

// Las dos órdenes cruzadas de la tarea R2, paso a paso con las mismas funciones
// que usa el almacén: la activación 21 está llamando a Synapse cuando entra la
// revocación 22. La activación no confirma; la revocación, que espera el cerrojo
// del ciclo, se aplica después y confirma. Y si la revocación llega tarde, cuando
// ya se confirmó una activación más nueva, no hace nada.
//
// VISTO EN ROJO (2026-12-13): con confirmable devolviendo siempre true, o
// comparando solo el estado, falló «la activación anterior pisa a la revocación
// posterior»; con `o.version <= f.version` en decidir, «la revocación posterior no
// se aplica después de la activación».
func TestRevocacionPosteriorGanaAActivacionAnterior(t *testing.T) {
	activacion, revocacion := ordenCiclo{"active", 21}, ordenCiclo{"suspended", 22}
	espejo := filaCiclo{"suspended", 20, true}

	if activacion.decidir(espejo) != cicloAplicar {
		t.Fatal("la activación nueva no se aplica")
	}
	alLlamar := espejo
	// Mientras la activación llama: la revocación se marca (denegada y pendiente).
	if revocacion.decidir(espejo) != cicloAplicar {
		t.Fatal("la revocación nueva no se marca")
	}
	espejo = filaCiclo{revocacion.estado, revocacion.version, false}
	if confirmable(alLlamar, espejo) {
		t.Fatal("la activación anterior pisa a la revocación posterior")
	}
	// Con el cerrojo ya suelto, la revocación vuelve a decidir, llama y confirma.
	if revocacion.decidir(espejo) != cicloAplicar || !confirmable(espejo, espejo) {
		t.Fatal("la revocación posterior no se aplica después de la activación")
	}
	// La misma revocación entregada otra vez, ya terminada: nada.
	espejo.aplicada = true
	if revocacion.decidir(espejo) != cicloNada {
		t.Fatal("la revocación terminada se repite")
	}
	// Una activación más nueva confirmada antes de que llegue una revocación vieja.
	espejo = filaCiclo{"active", 23, true}
	if revocacion.decidir(espejo) != cicloNada {
		t.Fatal("una revocación vieja cierra una activación más nueva")
	}
}

// Lo que hace una retirada síncrona que Synapse no aplicó con lo que dejó en el
// espejo. Deshace su marca solo si la fila sigue exactamente en ella y sellada:
// una retirada del outbox ya está decidida y se reintenta; una orden más nueva
// manda; y si alguien escribió la fila desde la marca —una réplica anterior, la
// fusión, o una retirada decidida que se dio por entregada sobre ella
// (cedeSobreMarca)—, ya no está sellada y se queda. Si hay encima otra síncrona
// más nueva y deshacible que guarda la suya, se salta: esa volverá a lo que había
// antes de las dos.
//
// VISTO EN ROJO (2026-12-14): sin mirar el origen, «la del outbox sobre una marca
// sellada» salía deshacerSuMarca; sin mirar si su marca sigue sellada, «su marca
// escrita por otro» y «su marca cedida a una decidida» salían deshacerSuMarca;
// sin el caso de saltar, «una síncrona más nueva guarda la suya» salía
// deshacerNada; sin comparar la que guarda, «una síncrona más nueva guarda otra»
// y «una más nueva la guarda como decidida» salían saltarSuMarca; sin mirar si la
// de encima es más nueva, «una más vieja guarda la suya» salía saltarSuMarca; y
// sin mirar si la de encima es deshacible, «una decidida más nueva guarda la
// suya» salía saltarSuMarca.
func TestDecidirDeshacerSoloLoSuyoYSinPisarNadaMasNuevo(t *testing.T) {
	suspension := ordenCiclo{"suspended", 30}
	suya := antesDeMarca{fila: suspension.marca(), origen: marcaSincrona}
	otra := antesDeMarca{fila: filaCiclo{"suspended", 29, false}, origen: marcaSincrona}
	activa := antesDeMarca{fila: filaCiclo{"active", 28, true}}
	casos := []struct {
		nombre string
		origen OrigenOrden
		orden  ordenCiclo
		fila   filaEspejo
		quiere accionDeshacer
	}{
		{"la síncrona en su marca", OrdenSincrona, suspension, filaEspejo{suspension.marca(), marcaSincrona, true, &activa}, deshacerSuMarca},
		{"la síncrona en su marca, restaurada sin antes", OrdenSincrona, suspension, filaEspejo{suspension.marca(), marcaSincrona, true, nil}, deshacerSuMarca},
		{"la del outbox en su marca", OrdenDecidida, suspension, filaEspejo{suspension.marca(), marcaDecidida, false, &activa}, deshacerNada},
		{"la del outbox sobre una marca sellada", OrdenDecidida, suspension, filaEspejo{suspension.marca(), marcaSincrona, true, &activa}, deshacerNada},
		{"una activación no marca nada", OrdenSincrona, ordenCiclo{"active", 31}, filaEspejo{filaCiclo{"active", 31, false}, "", false, nil}, deshacerNada},
		{"su marca escrita por otro", OrdenSincrona, suspension, filaEspejo{suspension.marca(), marcaSincrona, false, &activa}, deshacerNada},
		{"su marca cedida a una decidida", OrdenSincrona, suspension, filaEspejo{suspension.marca(), marcaDecidida, false, &activa}, deshacerNada},
		{"ya aplicada por otra entrega", OrdenSincrona, suspension, filaEspejo{filaCiclo{"suspended", 30, true}, marcaSincrona, false, &activa}, deshacerNada},
		{"entró un borrado de la misma versión", OrdenSincrona, suspension, filaEspejo{filaCiclo{"deleted", 30, false}, marcaSincrona, true, &activa}, deshacerNada},
		{"entró una activación más nueva", OrdenSincrona, suspension, filaEspejo{filaCiclo{"active", 31, true}, "", false, nil}, deshacerNada},
		{"una síncrona más nueva guarda la suya", OrdenSincrona, suspension, filaEspejo{filaCiclo{"deleted", 31, false}, marcaSincrona, true, &suya}, saltarSuMarca},
		{"una síncrona más nueva guarda otra", OrdenSincrona, suspension, filaEspejo{filaCiclo{"deleted", 31, false}, marcaSincrona, true, &otra}, deshacerNada},
		{"una síncrona más nueva sin antes", OrdenSincrona, suspension, filaEspejo{filaCiclo{"deleted", 31, false}, marcaSincrona, true, nil}, deshacerNada},
		{"una más vieja guarda la suya", OrdenSincrona, suspension, filaEspejo{filaCiclo{"suspended", 29, false}, marcaSincrona, true, &suya}, deshacerNada},
		{"una decidida más nueva guarda la suya", OrdenSincrona, suspension, filaEspejo{filaCiclo{"deleted", 31, false}, marcaDecidida, false, &suya}, deshacerNada},
		{"una más nueva la guarda como decidida", OrdenSincrona, suspension, filaEspejo{filaCiclo{"deleted", 31, false}, marcaSincrona, true, &antesDeMarca{fila: suspension.marca(), origen: marcaDecidida}}, deshacerNada},
	}
	for _, c := range casos {
		if got := decidirDeshacer(c.origen, c.orden, c.fila); got != c.quiere {
			t.Errorf("%s: decidirDeshacer(%d, %+v, %+v) = %d, quiere %d", c.nombre, c.origen, c.orden, c.fila, got, c.quiere)
		}
	}
}

// Lo que guarda una marca nueva de la fila que pisa, y cómo queda la marca. Una
// marca que ya no se puede deshacer vale como decidida: deshacer la de encima
// vuelve a ella y niega. Una restaurada vuelve sellada si era síncrona, para que
// su orden aún pueda deshacerla, pero sin antes: no se guardó.
//
// VISTO EN ROJO (2026-12-14): con comoAntes dando síncrona a toda marca sin
// aplicar, «una marca escrita por otro» salía síncrona; sin el caso de la
// decidida, «una marca escrita por otro» salía sin origen; con marcada sellando
// también la decidida, «la del outbox marca» salía sellada; y con restaurada sin
// sellar, «vuelve a una síncrona» salía sin sellar.
func TestLaMarcaGuardaLoQuePisaYVuelveSellada(t *testing.T) {
	activa := filaEspejo{filaCiclo: filaCiclo{"active", 28, true}}
	sellada := filaEspejo{filaCiclo{"suspended", 29, false}, marcaSincrona, true, nil}
	escrita := filaEspejo{filaCiclo{"suspended", 29, false}, marcaSincrona, false, nil}
	aplicada := filaEspejo{filaCiclo: filaCiclo{"suspended", 29, true}, origen: marcaSincrona}
	for _, c := range []struct {
		nombre string
		fila   filaEspejo
		quiere antesDeMarca
	}{
		{"una activación", activa, antesDeMarca{fila: activa.filaCiclo}},
		{"una marca síncrona sellada", sellada, antesDeMarca{sellada.filaCiclo, marcaSincrona}},
		{"una marca escrita por otro", escrita, antesDeMarca{escrita.filaCiclo, marcaDecidida}},
		{"una retirada ya aplicada", aplicada, antesDeMarca{fila: aplicada.filaCiclo}},
	} {
		if got := c.fila.comoAntes(); got != c.quiere {
			t.Errorf("%s: comoAntes = %+v, quiere %+v", c.nombre, got, c.quiere)
		}
	}

	o := ordenCiclo{"suspended", 30}
	sinc := o.marcada(OrdenSincrona, sellada)
	if sinc.filaCiclo != o.marca() || sinc.origen != marcaSincrona || !sinc.sellada || sinc.antes == nil || *sinc.antes != sellada.comoAntes() {
		t.Errorf("la síncrona marca: %+v", sinc)
	}
	dec := o.marcada(OrdenDecidida, activa)
	if dec.filaCiclo != o.marca() || dec.origen != marcaDecidida || dec.sellada || dec.antes == nil || *dec.antes != activa.comoAntes() {
		t.Errorf("la del outbox marca: %+v", dec)
	}

	if r := restaurada(antesDeMarca{sellada.filaCiclo, marcaSincrona}); r.filaCiclo != sellada.filaCiclo || r.origen != marcaSincrona || !r.sellada || r.antes != nil {
		t.Errorf("vuelve a una síncrona: %+v", r)
	}
	if r := restaurada(antesDeMarca{fila: activa.filaCiclo}); r.filaCiclo != activa.filaCiclo || r.origen != "" || r.sellada || r.antes != nil {
		t.Errorf("vuelve a una activación: %+v", r)
	}
}

// A qué vuelve una marca deshecha: a lo que guarda la fila, que una síncrona de
// debajo pudo cambiar al saltarse; si no guarda nada, a lo que la orden vio al
// marcar; y si tampoco lo vio (un reintento sobre su propia marca), a nada: la
// marca se queda. Y solo se vuelve a abrir Synapse si la orden cerró la cuenta y
// vuelve a una activación.
//
// VISTO EN ROJO (2026-12-14): prefiriendo lo que vio al marcar, «la fila guarda
// otra» volvía a la vista; sin el caso sin nada, «ni la fila ni la vista» volvía a
// una fila vacía; con abreSynapse sin mirar el destino, «cerró y vuelve a otra
// retirada» abría; y sin mirar si cerró, «no cerró y vuelve a una activación»
// abría.
func TestADondeVuelveLaMarcaYCuandoSeAbreSynapse(t *testing.T) {
	vista := antesDeMarca{fila: filaCiclo{"active", 28, true}}
	guardada := antesDeMarca{fila: filaCiclo{"active", 27, true}}
	marca := filaCiclo{"suspended", 30, false}
	for _, c := range []struct {
		nombre string
		fila   filaEspejo
		vista  *antesDeMarca
		quiere antesDeMarca
		hay    bool
	}{
		{"la fila guarda otra", filaEspejo{marca, marcaSincrona, true, &guardada}, &vista, guardada, true},
		{"la fila no guarda nada", filaEspejo{marca, marcaSincrona, true, nil}, &vista, vista, true},
		{"ni la fila ni la vista", filaEspejo{marca, marcaSincrona, true, nil}, nil, antesDeMarca{}, false},
	} {
		got, hay := destinoAlDeshacer(c.fila, c.vista)
		if got != c.quiere || hay != c.hay {
			t.Errorf("%s: destinoAlDeshacer = %+v, %v; quiere %+v, %v", c.nombre, got, hay, c.quiere, c.hay)
		}
	}

	retirada := antesDeMarca{fila: filaCiclo{"suspended", 29, false}, origen: marcaSincrona}
	for _, c := range []struct {
		nombre  string
		cerro   bool
		destino antesDeMarca
		quiere  bool
	}{
		{"cerró y vuelve a una activación", true, vista, true},
		{"cerró y vuelve a otra retirada", true, retirada, false},
		{"no cerró y vuelve a una activación", false, vista, false},
	} {
		if got := abreSynapse(c.cerro, c.destino); got != c.quiere {
			t.Errorf("%s: abreSynapse = %v, quiere %v", c.nombre, got, c.quiere)
		}
	}
}

// Dos suspensiones síncronas que fallan con segundos de diferencia, A (91) y B
// (92), sobre una cuenta activa (90), paso a paso con las mismas decisiones que
// usa el almacén y lo que hacen sus escrituras (escribirTx y saltarTx). Las dos
// se deshacen, en un orden o en el otro, y el espejo vuelve a la 90 activa: no a
// la marca de A, que ya nadie va a deshacer.
//
// VISTO EN ROJO (2026-12-14): sin el caso de saltar en decidirDeshacer, «A se
// deshace antes que B» terminaba en {suspended 91 false}; con destinoAlDeshacer
// prefiriendo lo que la orden vio al marcar, también; y con restaurada sin
// sellar, «B se deshace antes que A» terminaba en la marca de A sin sellar.
func TestDosSuspensionesSincronasFallidasVuelvenALaDeAntes(t *testing.T) {
	a, b := ordenCiclo{"suspended", 91}, ordenCiclo{"suspended", 92}
	antes := filaEspejo{filaCiclo: filaCiclo{"active", 90, true}}

	type paso struct {
		orden ordenCiclo
		vista *antesDeMarca
	}
	// deshacer aplica lo que decidiría deshacerMarca para la orden, con las
	// condiciones de sus escrituras: la fila sigue en su marca, o la de encima
	// guarda la suya.
	deshacer := func(t *testing.T, fila filaEspejo, p paso) filaEspejo {
		t.Helper()
		switch decidirDeshacer(OrdenSincrona, p.orden, fila) {
		case deshacerSuMarca:
			destino, ok := destinoAlDeshacer(fila, p.vista)
			if !ok {
				t.Fatalf("la marca de %+v no sabe a qué volver", p.orden)
			}
			return restaurada(destino)
		case saltarSuMarca:
			fila.antes = p.vista
			return fila
		case deshacerNada:
		}
		return fila
	}

	for _, primeroA := range []bool{true, false} {
		nombre := "B se deshace antes que A"
		if primeroA {
			nombre = "A se deshace antes que B"
		}
		t.Run(nombre, func(t *testing.T) {
			marcaA := a.marcada(OrdenSincrona, antes)
			marcaB := b.marcada(OrdenSincrona, marcaA)
			pa, pb := paso{a, marcaA.antes}, paso{b, marcaB.antes}
			fila := marcaB
			if primeroA {
				fila = deshacer(t, deshacer(t, fila, pa), pb)
			} else {
				fila = deshacer(t, deshacer(t, fila, pb), pa)
			}
			if fila.filaCiclo != antes.filaCiclo || fila.origen != "" || fila.sellada {
				t.Errorf("terminó en %+v; quiero %+v", fila, antes)
			}
		})
	}
}

// Una retirada que Sytue ID ya decidió (la del outbox) y que cede ante una marca
// más nueva sin aplicar se da por entregada sobre ella: Sytue ID no la vuelve a
// mandar. Si esa marca fuera de una síncrona que luego se deshace, la retirada se
// perdería y la puerta quedaría abierta. Por eso, al ceder, toca la fila para
// que esa marca ya no se deshaga. No hace falta en lo demás: una activación
// vieja no cierra nada; una síncrona vieja nadie la reintenta y Sytue ID la
// compensa; y una marca ya aplicada o una activación no se deshacen.
//
// VISTO EN ROJO (2026-12-13): sin mirar el origen, «una síncrona vieja no toca»
// daba true; sin mirar applied, «la retirada más nueva ya aplicada» daba true;
// comparando `>=` en la versión, «misma versión sin aplicar» daba true.
func TestLaRetiradaDecididaQueCedeTocaLaMarca(t *testing.T) {
	vieja := ordenCiclo{"suspended", 85}
	casos := []struct {
		nombre string
		origen OrigenOrden
		orden  ordenCiclo
		fila   filaCiclo
		quiere bool
	}{
		{"cede sobre una suspensión más nueva sin aplicar", OrdenDecidida, vieja, filaCiclo{"suspended", 91, false}, true},
		{"un borrado viejo cede sobre una suspensión sin aplicar", OrdenDecidida, ordenCiclo{"deleted", 85}, filaCiclo{"suspended", 91, false}, true},
		{"cede sobre un borrado más nuevo sin aplicar", OrdenDecidida, vieja, filaCiclo{"deleted", 91, false}, true},
		{"una síncrona vieja no toca", OrdenSincrona, vieja, filaCiclo{"suspended", 91, false}, false},
		{"una activación vieja no toca", OrdenDecidida, ordenCiclo{"active", 85}, filaCiclo{"suspended", 91, false}, false},
		{"la retirada más nueva ya aplicada", OrdenDecidida, vieja, filaCiclo{"suspended", 91, true}, false},
		{"una activación más nueva", OrdenDecidida, vieja, filaCiclo{"active", 91, true}, false},
		{"la misma retirada ya aplicada", OrdenDecidida, vieja, filaCiclo{"suspended", 85, true}, false},
		{"misma versión sin aplicar", OrdenDecidida, vieja, filaCiclo{"suspended", 85, false}, false},
	}
	for _, c := range casos {
		if got := c.orden.cedeSobreMarca(c.origen, c.fila); got != c.quiere {
			t.Errorf("%s: cedeSobreMarca(%d, %+v) con %+v = %v, quiere %v", c.nombre, c.origen, c.fila, c.orden, got, c.quiere)
		}
	}
}

// La marca de una retirada síncrona se intenta deshacer si el paso 2 terminó sin
// que Synapse la aplicara: la llamada falló o no se llegó a hacer (Sytue ID cortó
// mientras se esperaba el cerrojo del ciclo, no hubo conexión, o la orden cedió
// ante una más nueva antes de llamar, y entonces puede saltarse). Si la llamada
// salió bien y falló después la base, Synapse ya la aplicó y la marca se queda.
//
// VISTO EN ROJO (2026-12-13): mirando solo el fallo de la llamada, como hasta
// ahora, «cortada esperando el cerrojo del ciclo» daba false; sin mirar si llamó,
// «falló la base después de llamar» daba true.
//
// VISTO EN ROJO (2026-12-14): exigiendo que el paso fallara, como el 2026-12-13,
// «cedió antes de llamar» daba false.
func TestSoloSeDeshaceSiSynapseNoAplicoLaRetirada(t *testing.T) {
	caido := errors.New("synapse no contesta")
	casos := []struct {
		nombre string
		paso   pasoLlamar
		quiere bool
	}{
		{"la llamada falló", pasoLlamar{err: caido, llamo: true, remoto: caido}, true},
		{"cortada esperando el cerrojo del ciclo", pasoLlamar{err: context.Canceled}, true},
		{"falló la base después de llamar", pasoLlamar{err: errors.New("conexión perdida"), llamo: true}, false},
		{"llamó y confirmó", pasoLlamar{llamo: true}, false},
		{"cedió antes de llamar", pasoLlamar{}, true},
	}
	for _, c := range casos {
		if got := c.paso.sinAplicar(); got != c.quiere {
			t.Errorf("%s: sinAplicar(%+v) = %v, quiere %v", c.nombre, c.paso, got, c.quiere)
		}
	}
}
