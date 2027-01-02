// SPDX-License-Identifier: Apache-2.0
package mail

// EnSegundoPlano pausa las lecturas automáticas de listas. No cancela el contexto
// del buzón: el flujo de llegadas, los envíos y el autoguardado siguen vivos.
func (b *Buzon) EnSegundoPlano() {
	if b.segundoPlano {
		return
	}
	b.segundoPlano = true
	b.otraVuelta = false
	b.anularLeido()
	if b.pararSondeo != nil {
		b.pararSondeo()
		b.pararSondeo = nil
	}
	b.pararRefrescoExterno()
	for _, v := range b.externasBase {
		v.actualizada = false
	}
	b.programarVigiliaExterna()
}

// EnPrimerPlano reconcilia una vez sin cerrar el hilo ni el redactor. Si ya hay un
// delta en camino, llegada lo agrupa con ese delta en la única cadena existente.
func (b *Buzon) EnPrimerPlano() {
	if !b.segundoPlano {
		return
	}
	b.segundoPlano = false
	b.llegada()
	b.ComprobarLlegadasPrivadas()
	// La carpeta externa a la vista vuelve a su refresco de 30 s: el proveedor no avisa.
	b.programarExterna()
	// iOS puede haber suspendido los temporizadores mientras la app estaba
	// oculta. Reconciliar al volver sin esperar otro intervalo de sondeo.
	b.pararVigiliaExternas()
	b.vueltaVigiliaExterna()
}
