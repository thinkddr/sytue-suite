// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// La confianza que sale de la lista de la UE y de las raíces del sistema, con una
// lista de confianza firmada de verdad en la prueba (listaprueba) y PDF firmados con
// las autoridades de pdfverificar_test.go.
package pdf

import (
	"context"
	"crypto/x509"
	"slices"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/listaconfianza"
	"git.sytue.eu/sytue/one/apps/nucleo/listaconfianza/listaprueba"
)

var concedidaDesde = time.Date(2016, 7, 1, 0, 0, 0, 0, time.UTC)

// listaDePrueba publica una UE con España y sus servicios y devuelve el almacén ya
// actualizado, el servidor y el certificado con que se firma la LOTL. Con carpeta,
// guarda la copia ahí.
func listaDePrueba(t *testing.T, carpeta string, servicios ...listaprueba.Servicio) (*listaconfianza.Almacen, *listaprueba.Servidor, *x509.Certificate) {
	t.Helper()
	srv := listaprueba.NuevoServidor(t)
	lotl := listaprueba.NuevaClave(t, "Comisión Europea")
	es := listaprueba.NuevaClave(t, "Supervisor ES")
	url := listaprueba.Publicar(t, srv, lotl, time.Now().Add(-time.Hour), listaprueba.Pais{Codigo: "ES", Clave: es, Servicios: servicios})
	a, err := listaconfianza.Nuevo(listaconfianza.Opciones{URL: url, Anclas: []*x509.Certificate{lotl.Cert}, Cliente: srv.Client(), Carpeta: carpeta})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Actualizar(context.Background()); err != nil {
		t.Fatal(err)
	}
	return a, srv, lotl.Cert
}

func (e escenario) serviciosUE() []listaprueba.Servicio {
	return []listaprueba.Servicio{
		listaprueba.CA("Prestador ES", e.firmantes.ca, concedidaDesde),
		listaprueba.TSA("Prestador ES", e.tsa.cert, concedidaDesde),
	}
}

// La lista de la UE respalda la cadena sin que el despliegue configure ninguna raíz:
// confiable, con país, prestador y servicio, y CUALIFICADA porque la lista dice que
// lo que emite esa CA con no repudio es cualificado y en dispositivo cualificado. El
// sello, de una TSA cualificada de la lista.
func TestListaUERespaldaUnaFirmaCualificada(t *testing.T) {
	e := nuevoEscenario(t)
	a, _, _ := listaDePrueba(t, "", e.serviciosUE()...)
	ana := e.firmantes.emitir(t, "Ana Pérez", time.Now().Add(-time.Hour), time.Now().Add(365*24*time.Hour))
	pdf := firmarPara(t, docDePrueba(t, "contrato"), ana, e.sello(t, time.Now()))

	f := unaFirma(t, verificar(t, pdf, OpcionesVerificacion{ListaUE: a.Actual()}))
	if f.Veredicto != VeredictoValida || f.Confianza != ConfianzaConfiable || len(f.Motivos) != 0 {
		t.Fatalf("veredicto %q, confianza %q, motivos %v", f.Veredicto, f.Confianza, f.Motivos)
	}
	fc := f.FuenteConfianza
	if fc == nil || fc.Tipo != FuenteListaUE || fc.Pais != "ES" || fc.Prestador != "Prestador ES" || fc.Servicio != "Prestador ES CA" {
		t.Fatalf("fuente = %+v", fc)
	}
	if fc.Copia != a.Actual().Paises[0].Obtenida.UTC().Format(time.RFC3339) || fc.CopiaCaducada {
		t.Errorf("copia = %q (caducada %v)", fc.Copia, fc.CopiaCaducada)
	}
	if f.Nivel != NivelCualificada {
		t.Errorf("nivel = %q, quiero cualificada", f.Nivel)
	}
	if f.Sello == nil || f.Sello.Confianza != ConfianzaConfiable || f.Sello.Fuente == nil ||
		f.Sello.Fuente.Tipo != FuenteListaUE || f.Sello.Fuente.Servicio != "Prestador ES TSA" {
		t.Errorf("sello = %+v (fuente %+v)", f.Sello, f.Sello.Fuente)
	}
	if len(f.Cadena) != 2 || f.Cadena[1].Sujeto != "CA de firmantes de prueba" {
		t.Errorf("cadena = %+v", f.Cadena)
	}

	// El mismo certificado sin calificadores en la lista: de confianza, pero el
	// certificado no declara ser cualificado, así que no hay nivel.
	sinCal := listaprueba.CA("Prestador ES", e.firmantes.ca, concedidaDesde)
	sinCal.Tramos[0].Calificaciones = nil
	b, _, _ := listaDePrueba(t, "", sinCal)
	f = unaFirma(t, verificar(t, pdf, OpcionesVerificacion{ListaUE: b.Actual()}))
	if f.Confianza != ConfianzaConfiable || f.FuenteConfianza == nil || f.Nivel != "" {
		t.Errorf("sin calificadores: confianza %q, fuente %+v, nivel %q", f.Confianza, f.FuenteConfianza, f.Nivel)
	}
}

// Con la lista encendida y un firmante que no está: no confiable, no «sin anclas»;
// alguien dijo en qué confiar y este no está.
func TestListaUEQueNoLoRespaldaEsNoConfiable(t *testing.T) {
	e := nuevoEscenario(t)
	otra := nuevaAutoridadDePrueba(t, "CA fuera de la lista")
	a, _, _ := listaDePrueba(t, "", listaprueba.CA("Otro", otra.ca, concedidaDesde))
	ana := e.firmantes.emitir(t, "Ana Pérez", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	pdf := firmarPara(t, docDePrueba(t, "acta"), ana, nil)

	f := unaFirma(t, verificar(t, pdf, OpcionesVerificacion{ListaUE: a.Actual()}))
	if f.Confianza != ConfianzaNoConfiable || !slices.Contains(f.Motivos, MotivoNoConfiable) || f.FuenteConfianza != nil || f.Nivel != "" {
		t.Fatalf("confianza %q, motivos %v, fuente %+v, nivel %q", f.Confianza, f.Motivos, f.FuenteConfianza, f.Nivel)
	}
}

// Una CA retirada de la lista ANTES de firmar no respalda; si además el despliegue la
// tiene como ancla, es de confianza por las anclas, pero no cualificada.
func TestListaUEServicioRetiradoAntesDeFirmarNoEsCualificada(t *testing.T) {
	e := nuevoEscenario(t)
	ca := listaprueba.CA("Prestador ES", e.firmantes.ca, concedidaDesde)
	ca.Tramos = append([]listaprueba.Tramo{{Tipo: listaprueba.TipoCAQC, Estado: listaprueba.Retirado, Desde: time.Now().Add(-30 * time.Minute)}}, ca.Tramos...)
	a, _, _ := listaDePrueba(t, "", ca)
	ana := e.firmantes.emitir(t, "Ana Pérez", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	pdf := firmarPara(t, docDePrueba(t, "acta"), ana, nil)

	f := unaFirma(t, verificar(t, pdf, OpcionesVerificacion{ListaUE: a.Actual()}))
	if f.Confianza != ConfianzaNoConfiable || f.Nivel != "" {
		t.Fatalf("retirada: confianza %q, nivel %q", f.Confianza, f.Nivel)
	}
	f = unaFirma(t, verificar(t, pdf, OpcionesVerificacion{ListaUE: a.Actual(), Anclas: e.firmantes.anclas()}))
	if f.Confianza != ConfianzaConfiable || f.FuenteConfianza == nil || f.FuenteConfianza.Tipo != FuenteAnclas || f.Nivel != "" {
		t.Fatalf("retirada y ancla: confianza %q, fuente %+v, nivel %q", f.Confianza, f.FuenteConfianza, f.Nivel)
	}
}

// Las fuentes y su orden: la lista manda sobre las anclas; las anclas solas dicen
// «anclas»; sin nada encendido, como siempre.
func TestFuentesDeConfianza(t *testing.T) {
	e := nuevoEscenario(t)
	a, _, _ := listaDePrueba(t, "", e.serviciosUE()...)
	ana := e.firmantes.emitir(t, "Ana Pérez", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	pdf := firmarPara(t, docDePrueba(t, "acta"), ana, nil)

	f := unaFirma(t, verificar(t, pdf, OpcionesVerificacion{ListaUE: a.Actual(), Anclas: e.firmantes.anclas()}))
	if f.FuenteConfianza == nil || f.FuenteConfianza.Tipo != FuenteListaUE {
		t.Errorf("lista y anclas: fuente %+v, quiero la lista", f.FuenteConfianza)
	}
	f = unaFirma(t, verificar(t, pdf, OpcionesVerificacion{Anclas: e.firmantes.anclas()}))
	if f.FuenteConfianza == nil || f.FuenteConfianza.Tipo != FuenteAnclas || f.Nivel != "" {
		t.Errorf("solo anclas: fuente %+v, nivel %q", f.FuenteConfianza, f.Nivel)
	}
	f = unaFirma(t, verificar(t, pdf, OpcionesVerificacion{}))
	if f.Confianza != ConfianzaSinAnclas || !slices.Contains(f.Motivos, MotivoSinAnclas) || f.FuenteConfianza != nil {
		t.Errorf("sin nada: confianza %q, motivos %v, fuente %+v", f.Confianza, f.Motivos, f.FuenteConfianza)
	}
}

// Las raíces del sistema, solo encendidas aparte y marcadas como tales.
func TestRaicesDelSistemaSoloSiSeEncienden(t *testing.T) {
	e := nuevoEscenario(t)
	antes := raicesDelSistema
	t.Cleanup(func() { raicesDelSistema = antes })
	raicesDelSistema = func() (*x509.CertPool, error) { return e.firmantes.anclas(), nil }
	ana := e.firmantes.emitir(t, "Ana Pérez", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	pdf := firmarPara(t, docDePrueba(t, "acta"), ana, nil)

	f := unaFirma(t, verificar(t, pdf, OpcionesVerificacion{}))
	if f.Confianza != ConfianzaSinAnclas {
		t.Fatalf("apagadas, confianza %q: el sistema no cuenta en silencio", f.Confianza)
	}
	// Tampoco cuando hay otras anclas que no lo respaldan.
	otra := nuevaAutoridadDePrueba(t, "Otra CA")
	f = unaFirma(t, verificar(t, pdf, OpcionesVerificacion{Anclas: otra.anclas()}))
	if f.Confianza != ConfianzaNoConfiable {
		t.Fatalf("apagadas y con anclas ajenas, confianza %q", f.Confianza)
	}
	f = unaFirma(t, verificar(t, pdf, OpcionesVerificacion{RaicesSistema: true}))
	if f.Confianza != ConfianzaConfiable || f.FuenteConfianza == nil || f.FuenteConfianza.Tipo != FuenteSistema || f.Nivel != "" {
		t.Fatalf("encendidas: confianza %q, fuente %+v, nivel %q", f.Confianza, f.FuenteConfianza, f.Nivel)
	}
}

// El estado de la lista para el informe: sin copia no está disponible; con la copia
// guardada y sin red, lo está, dice que es de antes y de cuándo, y la firma lo cuenta.
func TestEstadoDeListaUESinRed(t *testing.T) {
	if e := EstadoDeListaUE(nil, time.Now()); e.Disponible {
		t.Fatalf("sin copia: %+v", e)
	}
	e := nuevoEscenario(t)
	carpeta := t.TempDir()
	a, srv, ancla := listaDePrueba(t, carpeta, e.serviciosUE()...)
	primera := a.Actual().Obtenida
	srv.Apagar(true)
	b, err := listaconfianza.Nuevo(listaconfianza.Opciones{URL: srv.Dir(listaprueba.RutaLOTL), Anclas: []*x509.Certificate{ancla}, Cliente: srv.Client(), Carpeta: carpeta})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Actualizar(context.Background()); err != nil {
		t.Fatal(err)
	}
	est := EstadoDeListaUE(b.Actual(), time.Now())
	if !est.Disponible || !est.DeCache || est.Copia != primera.UTC().Format(time.RFC3339) || est.Paises != 1 || len(est.Fuera) != 0 {
		t.Fatalf("estado = %+v", est)
	}
	ana := e.firmantes.emitir(t, "Ana Pérez", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	f := unaFirma(t, verificar(t, firmarPara(t, docDePrueba(t, "acta"), ana, nil), OpcionesVerificacion{ListaUE: b.Actual()}))
	// La firma dice de cuándo es la copia de la lista NACIONAL que la respalda, no la de
	// la LOTL: cada descarga lleva su hora, y comparar con la de la LOTL fallaba cuando
	// las dos caían a uno y otro lado de un segundo.
	nacional := a.Actual().Paises[0].Obtenida
	if f.FuenteConfianza == nil || f.FuenteConfianza.Copia != nacional.UTC().Format(time.RFC3339) {
		t.Fatalf("fuente = %+v, la lista nacional se bajó %v", f.FuenteConfianza, nacional)
	}
}
