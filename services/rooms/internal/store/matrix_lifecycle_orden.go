// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

// Las órdenes del ciclo de vida de Matrix y su orden.
//
// Sytue ID numera cada orden de acceso a Matrix con una versión monotónica
// (matrix_access_version_seq): la más alta manda, y una misma versión trae
// siempre el mismo estado. Rooms la refleja en el espejo (matrix_identity_access
// para la cuenta entera, matrix_tenant_access para su paso por una organización),
// que es lo que mira la puerta (WithMatrixIdentity), y la aplica en Synapse.
//
// La decisión de qué hacer con una orden frente al espejo vive aquí, sin base de
// datos, porque se toma dos veces —al marcar la fila y otra vez, ya con el cerrojo
// del ciclo, justo antes de llamar a Synapse— y porque de ella depende que una
// revocación posterior gane siempre a una activación anterior.

// ordenCiclo es una orden de Sytue ID: el estado al que pasa la cuenta (o su paso
// por una organización) y la versión que la ordena.
type ordenCiclo struct {
	estado  string
	version int64
}

// filaCiclo es lo que guarda el espejo: la última orden que entró y si ya se
// aplicó entera (la columna applied).
type filaCiclo struct {
	estado   string
	version  int64
	aplicada bool
}

// retira dice si la orden quita el acceso. Todo lo que no es «active» lo quita:
// «suspended» y «deleted» para la cuenta, «removed» para una organización.
func (o ordenCiclo) retira() bool { return o.estado != "active" }

// decisionCiclo es lo que se hace con una orden frente al espejo.
type decisionCiclo int

const (
	// cicloNada: la orden es vieja, o es la misma que ya se aplicó entera. Se
	// contesta que sí sin tocar nada: Sytue ID repite sus entregas.
	cicloNada decisionCiclo = iota
	// cicloConflicto: la misma versión con otro estado. Sytue ID no la manda
	// nunca; si llega, no se elige una de las dos.
	cicloConflicto
	// cicloAplicar: la orden es nueva, o es la misma y quedó a medias
	// (applied=false): se aplica, y así el outbox puede reintentarla.
	cicloAplicar
)

// decidir compara la orden con lo que guarda el espejo.
func (o ordenCiclo) decidir(f filaCiclo) decisionCiclo {
	switch {
	case o.version < f.version:
		return cicloNada
	case o.version == f.version && o.estado != f.estado:
		return cicloConflicto
	case o.version == f.version && f.aplicada:
		return cicloNada
	default:
		return cicloAplicar
	}
}

// confirmable dice si, terminada la llamada a Synapse, la orden aún se puede
// confirmar: la fila sigue en la versión y el estado que tenía al llamar. Si
// cambió, entró una orden más nueva mientras Synapse contestaba, y confirmar la
// pisaría; manda la nueva, que espera el cerrojo del ciclo y vuelve a llamar a
// Synapse después de esta. applied no cuenta: lo pone a true la propia retirada
// cuando termina con las salas, y eso no es una orden nueva.
func confirmable(alLlamar, ahora filaCiclo) bool {
	return ahora.version == alLlamar.version && ahora.estado == alLlamar.estado
}

// OrigenOrden dice si Sytue ID ya decidió la orden o espera la respuesta para
// decidirla, y con eso qué se hace con la marca de una retirada (el paso 1) si la
// llamada remota falla. Lo dice la cabecera httpx.CabeceraOrdenSincrona.
type OrigenOrden int

const (
	// OrdenDecidida: Sytue ID ya cambió la cuenta y la reintentará hasta que
	// Rooms la confirme (la entrega el outbox); o la revoca cuando ya no está
	// activa allí, y entonces no compensa un fallo; o no dice nada (un Sytue ID
	// anterior a la cabecera). Si la llamada falla, la marca se queda: deshacerla
	// abriría la puerta entre reintentos. Es el valor cero: sin saber de dónde
	// viene una orden, se falla cerrado, como antes.
	OrdenDecidida OrigenOrden = iota
	// OrdenSincrona: Sytue ID espera la respuesta para decidir. Si Rooms no
	// confirma, no cambia nada por su lado y lo compensa con una activación más
	// nueva. Si Synapse no la aplica —la llamada falla o no se llega a hacer—, la
	// marca se deshace: la cuenta (o su paso por la organización) sigue como
	// estaba en Sytue ID, nadie va a reintentar esta orden y, mientras llega la
	// compensación, conciliar un canal sacaría a la persona de la sala. Salvo que
	// una retirada decidida se haya dado por entregada sobre ella (cedeSobreMarca).
	OrdenSincrona
)

// El origen de una marca en el espejo (marca_origen y antes_origen, Rooms 0089).
const (
	// marcaSincrona: la puso una retirada que Sytue ID espera y compensa. Se
	// deshace si Synapse no la aplica, mientras siga sellada.
	marcaSincrona = "sincrona"
	// marcaDecidida: la puso una retirada ya decidida, o una retirada decidida se
	// dio por entregada sobre ella. No se deshace.
	marcaDecidida = "decidida"
)

// origenDeLaMarca es el origen con el que marca una retirada.
func origenDeLaMarca(origen OrigenOrden) string {
	if origen == OrdenSincrona {
		return marcaSincrona
	}
	return marcaDecidida
}

// marca es la fila que deja una retirada al marcarse: su estado y su versión,
// pendiente de aplicar.
func (o ordenCiclo) marca() filaCiclo {
	return filaCiclo{estado: o.estado, version: o.version, aplicada: false}
}

// pendiente dice si la fila es una retirada que todavía no se ha aplicado
// entera: una marca.
func (f filaCiclo) pendiente() bool { return f.estado != "active" && !f.aplicada }

// marcaDeshacible dice si la marca de esta orden se puede deshacer cuando la
// llamada remota no la aplica, antes de mirar la fila: solo la de una retirada
// síncrona. Una activación no marca nada que deshacer.
func (o ordenCiclo) marcaDeshacible(origen OrigenOrden) bool {
	return origen == OrdenSincrona && o.retira()
}

// antesDeMarca es la fila a la que vuelve una marca si se deshace, y su origen
// si también era una marca ("" si no lo era: una activación, o una retirada ya
// aplicada).
type antesDeMarca struct {
	fila   filaCiclo
	origen string
}

// filaEspejo es la fila del espejo con lo que guarda de su marca (Rooms 0089).
type filaEspejo struct {
	filaCiclo
	// origen es marca_origen: "", marcaSincrona o marcaDecidida.
	origen string
	// sellada dice que marca_huella es el xmin de la fila: nadie la ha escrito
	// desde que se dejó deshacible, ni una réplica que no conoce estas columnas.
	sellada bool
	// antes es la fila a la que vuelve; nil si no se sabe (una marca a la que
	// volvió otra al deshacerse).
	antes *antesDeMarca
}

// deshacible dice si la fila es la marca de una retirada síncrona que todavía se
// puede deshacer.
func (f filaEspejo) deshacible() bool {
	return f.pendiente() && f.origen == marcaSincrona && f.sellada
}

// comoAntes es lo que guarda una marca nueva de la fila que pisa: la fila tal
// cual y, si era una marca, si se podía deshacer. Una marca que ya no se puede
// deshacer (cedida, o escrita por otra réplica después de sellarse) vale como
// decidida: deshacer la de encima vuelve a ella y niega.
func (f filaEspejo) comoAntes() antesDeMarca {
	switch {
	case f.deshacible():
		return antesDeMarca{fila: f.filaCiclo, origen: marcaSincrona}
	case f.pendiente():
		return antesDeMarca{fila: f.filaCiclo, origen: marcaDecidida}
	default:
		return antesDeMarca{fila: f.filaCiclo}
	}
}

// marcada es la fila que deja la retirada o al marcarse sobre f: deshacible
// (sellada) si es síncrona, y con f como la de antes.
func (o ordenCiclo) marcada(origen OrigenOrden, f filaEspejo) filaEspejo {
	antes := f.comoAntes()
	return filaEspejo{filaCiclo: o.marca(), origen: origenDeLaMarca(origen), sellada: origen == OrdenSincrona, antes: &antes}
}

// restaurada es la fila a la que vuelve una marca deshecha. Si es otra marca
// síncrona, vuelve deshacible, para que la orden que la puso aún pueda
// deshacerla; pero sin la de antes, que no se guardó: esa orden usará la que vio
// al marcar.
func restaurada(destino antesDeMarca) filaEspejo {
	return filaEspejo{filaCiclo: destino.fila, origen: destino.origen, sellada: destino.origen == marcaSincrona}
}

// accionDeshacer es lo que hace una retirada síncrona que Synapse no aplicó con
// lo que dejó en el espejo.
type accionDeshacer int

const (
	// deshacerNada: su marca ya no está, o no se puede deshacer. Se queda: niega
	// hasta la compensación de Sytue ID, como antes de deshacer marcas.
	deshacerNada accionDeshacer = iota
	// deshacerSuMarca: la fila es su marca y sigue deshacible. Vuelve a la de
	// antes.
	deshacerSuMarca
	// saltarSuMarca: su marca está justo debajo de otra síncrona más nueva y
	// deshacible, como la fila a la que esa vuelve. La de antes de esa pasa a ser
	// la de antes de esta: si la más nueva también se deshace, vuelve a lo que
	// había antes de las dos, y no a una marca que nadie va a deshacer ya.
	saltarSuMarca
)

// decidirDeshacer decide, con el cerrojo del ciclo y la fila sostenida, qué hace
// la retirada o, de origen origen, que terminó sin que Synapse la aplicara
// (pasoLlamar.sinAplicar).
//
// Nunca pisa una orden más nueva: deshace su marca solo si la fila sigue en ella,
// y si hay una más nueva encima solo cambia a qué vuelve esa, y solo si es otra
// síncrona deshacible que guarda la suya. Una retirada decidida que se dio por
// entregada sobre la marca la deja sin sellar (cedeSobreMarca) y ya no se toca.
// Si la orden llegó a cerrar la cuenta en Synapse, antes de saltarse o de
// deshacerse la vuelve a abrir (abreSynapse): la de encima, si también se
// deshace, vuelve a lo que había antes de las dos, en el espejo y en Synapse.
func decidirDeshacer(origen OrigenOrden, o ordenCiclo, f filaEspejo) accionDeshacer {
	switch {
	case !o.marcaDeshacible(origen):
		return deshacerNada
	case f.filaCiclo == o.marca():
		if f.deshacible() {
			return deshacerSuMarca
		}
		return deshacerNada
	case f.version > o.version && f.deshacible() && f.antes != nil && *f.antes == (antesDeMarca{fila: o.marca(), origen: marcaSincrona}):
		return saltarSuMarca
	}
	return deshacerNada
}

// destinoAlDeshacer es la fila a la que vuelve la marca de una orden, siendo f
// esa marca: la que guarda la fila, que una síncrona de debajo pudo cambiar al
// saltarse; y si no guarda ninguna (es una marca a la que volvió otra al
// deshacerse), la que esta orden vio al marcar. Si tampoco la vio —un reintento
// sobre una marca que ya era suya—, no se sabe a qué volver y la marca se queda.
func destinoAlDeshacer(f filaEspejo, vista *antesDeMarca) (antesDeMarca, bool) {
	switch {
	case f.antes != nil:
		return *f.antes, true
	case vista != nil:
		return *vista, true
	}
	return antesDeMarca{}, false
}

// abreSynapse dice si, al deshacer o saltar su marca, hay que volver a abrir en
// Synapse la cuenta humana: solo si esta orden la cerró y la marca vuelve a una
// activación. Si vuelve a otra retirada, la cuenta tiene que seguir cerrada.
func abreSynapse(cerro bool, destino antesDeMarca) bool {
	return cerro && destino.fila.estado == "active"
}

// cedeSobreMarca dice si la orden, al ceder ante la fila (porque es más vieja, o
// porque la fila cambió mientras llamaba), se da por entregada encima de una
// marca más nueva que aún puede deshacerse: es una retirada que Sytue ID ya
// decidió y la fila tiene una retirada más nueva sin aplicar. Rooms contesta que
// sí y Sytue ID no la vuelve a mandar; si esa marca fuera de una síncrona que
// falla y se deshace, la retirada se perdería con ella y la puerta quedaría
// abierta. Por eso, al ceder así, la orden deja la marca que haya encima como
// decidida y sin sellar (cederTx), y esa ya no se deshace: queda negando.
//
// No hace falta con una activación vieja (no cierra nada), con una síncrona
// vieja (nadie la reintenta y Sytue ID la compensa), ni sobre una retirada ya
// aplicada o una activación (no se deshacen).
func (o ordenCiclo) cedeSobreMarca(origen OrigenOrden, f filaCiclo) bool {
	return origen == OrdenDecidida && o.retira() && f.version > o.version && f.pendiente()
}

// pasoLlamar es cómo terminó el paso 2 de una orden: el error que devolvió, si
// llegó a llamar a Synapse y, si llamó, el error de la llamada.
type pasoLlamar struct {
	err    error
	llamo  bool
	remoto error
}

// sinAplicar dice si el paso 2 terminó sin que la retirada llegara a aplicarse en
// Synapse: la llamada falló, o no se llegó a hacer (Sytue ID cortó mientras se
// esperaba el cerrojo del ciclo, no hubo conexión, o la orden cedió ante una más
// nueva antes de llamar). Si la llamada salió bien, Synapse ya la aplicó, aunque
// después fallara la base o la fila hubiera cambiado: la marca se queda y Sytue
// ID compensa.
func (p pasoLlamar) sinAplicar() bool {
	return !p.llamo || p.remoto != nil
}
