// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package listaconfianza

import (
	"bytes"
	"context"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/beevik/etree"
	dsig "github.com/russellhaering/goxmldsig"

	"git.sytue.eu/sytue/one/apps/nucleo/externo"
	"git.sytue.eu/sytue/one/apps/nucleo/listaconfianza/listaprueba"
)

var (
	emision = time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	hoy     = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	firmado = time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
	// oidPolitica es una política de certificado cualquiera.
	oidPolitica = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 99999, 1}
)

// escenario es una UE de prueba con dos países: España, con una CA cualificada y una
// TSA, y Francia, con otra CA.
type escenario struct {
	srv            *listaprueba.Servidor
	lotl           *listaprueba.Clave
	es, fr         *listaprueba.Clave
	caES, caFR     *listaprueba.Clave
	tsa            *listaprueba.Clave
	url            string
	paises         []listaprueba.Pais
	hojaES, hojaFR *x509.Certificate
}

func nuevoEscenario(t *testing.T) *escenario {
	t.Helper()
	e := &escenario{
		srv:  listaprueba.NuevoServidor(t),
		lotl: listaprueba.NuevaClaveRSA(t, "Comisión Europea"),
		es:   listaprueba.NuevaClave(t, "Supervisor ES"), fr: listaprueba.NuevaClave(t, "Supervisor FR"),
		caES: listaprueba.NuevaClave(t, "CA ES"), caFR: listaprueba.NuevaClave(t, "CA FR"),
		tsa: listaprueba.NuevaClave(t, "TSA ES"),
	}
	e.paises = []listaprueba.Pais{
		{Codigo: "ES", Clave: e.es, Servicios: []listaprueba.Servicio{
			listaprueba.CA("Prestador ES", e.caES.Cert, time.Date(2016, 7, 1, 0, 0, 0, 0, time.UTC)),
			listaprueba.TSA("Prestador ES", e.tsa.Cert, time.Date(2016, 7, 1, 0, 0, 0, 0, time.UTC)),
		}},
		{Codigo: "FR", Clave: e.fr, Servicios: []listaprueba.Servicio{
			listaprueba.CA("Prestataire FR", e.caFR.Cert, time.Date(2016, 7, 1, 0, 0, 0, 0, time.UTC)),
		}},
	}
	e.hojaES = e.hoja(t, e.caES, "Ana")
	e.hojaFR = e.hoja(t, e.caFR, "Jean")
	return e
}

func (e *escenario) hoja(t *testing.T, ca *listaprueba.Clave, nombre string) *x509.Certificate {
	t.Helper()
	pol, err := x509.OIDFromASN1OID(oidPolitica)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := ca.Emitir(t, &x509.Certificate{
		Subject:   pkix.Name{CommonName: nombre},
		NotBefore: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), NotAfter: time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC),
		KeyUsage: x509.KeyUsageContentCommitment | x509.KeyUsageDigitalSignature, Policies: []x509.OID{pol},
	})
	return c
}

func (e *escenario) publicar(t *testing.T) {
	t.Helper()
	e.url = listaprueba.Publicar(t, e.srv, e.lotl, emision, e.paises...)
}

func (e *escenario) almacen(t *testing.T, carpeta string, anclas ...*x509.Certificate) *Almacen {
	t.Helper()
	if len(anclas) == 0 {
		anclas = []*x509.Certificate{e.lotl.Cert}
	}
	a, err := Nuevo(Opciones{URL: e.url, Anclas: anclas, Carpeta: carpeta, Cliente: e.srv.Client(), Ahora: func() time.Time { return hoy }})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func consulta(hoja *x509.Certificate, hora time.Time) Consulta {
	return Consulta{Hoja: hoja, Uso: Firma, HoraCadena: hora, Hora: hora, Ahora: hoy}
}

func pais(i *Instantanea, codigo string) Pais {
	for _, p := range i.Paises {
		if p.Codigo == codigo {
			return p
		}
	}
	return Pais{}
}

// La lista buena: los dos países cargan y la firma de Ana la respalda la CA española,
// cualificada y con dispositivo, a la hora de firmar.
func TestLaListaBuenaRespaldaLaCadena(t *testing.T) {
	e := nuevoEscenario(t)
	e.publicar(t)
	a := e.almacen(t, "")
	if err := a.Actualizar(context.Background()); err != nil {
		t.Fatal(err)
	}
	i := a.Actual()
	if i == nil || i.DeCache || !i.Obtenida.Equal(hoy) || !i.Emitida.Equal(emision) {
		t.Fatalf("copia = %+v", i)
	}
	if len(i.Paises) != 2 || pais(i, "ES").Error != "" || pais(i, "FR").Error != "" {
		t.Fatalf("países = %+v", i.Paises)
	}
	if i.Servicios() != 3 {
		t.Fatalf("servicios = %d, quiero 3", i.Servicios())
	}
	r, cadena := i.Respaldar(consulta(e.hojaES, firmado))
	if r == nil {
		t.Fatal("la CA española no respalda a Ana")
	}
	if r.Pais != "ES" || r.Prestador != "Prestador ES" || r.Servicio != "Prestador ES CA" || !r.EnEmision {
		t.Fatalf("respaldo = %+v", r)
	}
	if r.Cualificado != SegunSi || r.Dispositivo != SegunSi {
		t.Fatalf("calificadores = %v/%v, quiero sí/sí", r.Cualificado, r.Dispositivo)
	}
	if len(cadena) != 2 || !cadena[1].Equal(e.caES.Cert) || r.Caducada || !r.Obtenida.Equal(hoy) {
		t.Fatalf("cadena = %d, respaldo = %+v", len(cadena), r)
	}
	// Una CA que no está en la lista no respalda nada.
	otra := listaprueba.NuevaClave(t, "CA de nadie")
	if r, _ := i.Respaldar(consulta(e.hoja(t, otra, "Eva"), firmado)); r != nil {
		t.Fatalf("una CA fuera de la lista respalda: %+v", r)
	}
	// La CA es de firma, no de sellado de tiempo.
	q := consulta(e.hojaES, firmado)
	q.Uso = Sello
	if r, _ := i.Respaldar(q); r != nil {
		t.Fatalf("una CA/QC respalda un sello de tiempo: %+v", r)
	}
	// La TSA, sí, para sellar: la lista da el certificado de la propia unidad.
	q = consulta(e.tsa.Cert, firmado)
	q.Uso = Sello
	if r, _ := i.Respaldar(q); r == nil || r.Servicio != "Prestador ES TSA" || r.Cualificado != SegunCertificado {
		t.Fatalf("la TSA cualificada no respalda su sello: %+v", r)
	}
}

// Una LOTL firmada con una clave que no es la fijada no deja entrar NADA, aunque
// diga en su KeyInfo un certificado cualquiera y las listas nacionales sean buenas.
func TestLOTLConFirmaNoFijadaNoEntraNada(t *testing.T) {
	e := nuevoEscenario(t)
	falsa := listaprueba.NuevaClaveRSA(t, "Comisión Europea")
	e.url = listaprueba.Publicar(t, e.srv, falsa, emision, e.paises...)
	a := e.almacen(t, "")
	err := a.Actualizar(context.Background())
	if !errors.Is(err, ErrFirma) {
		t.Fatalf("err = %v, quiero ErrFirma", err)
	}
	if a.Actual() != nil {
		t.Fatal("hay copia en uso con una LOTL que no firma nadie fijado")
	}
	if n := e.srv.Pedidas("/es.xml"); n != 0 {
		t.Fatalf("se bajaron %d listas nacionales de una LOTL sin verificar", n)
	}
}

// Una LOTL buena a la que se le cambia una letra de lo firmado tampoco vale; ni una a
// la que se le añade un país después de firmar (la firma sigue siendo buena para lo
// que cubría, pero lo que se lee es lo firmado y aquí ya no cuadra el resumen).
func TestLOTLRetocadaNoVale(t *testing.T) {
	e := nuevoEscenario(t)
	e.publicar(t)
	buena := e.lotlPublicada(t)

	for nombre, retocar := range map[string]func([]byte) []byte{
		"una letra": func(b []byte) []byte {
			return bytes.Replace(b, []byte("<SchemeTerritory>EU<"), []byte("<SchemeTerritory>EX<"), 1)
		},
		"un puntero añadido": func(b []byte) []byte {
			intruso := listaprueba.NuevaClave(t, "Intruso")
			p := listaprueba.Lista{Punteros: []listaprueba.Puntero{{Pais: "XX", URL: e.srv.Dir("/xx.xml"), Certs: []*x509.Certificate{intruso.Cert}}}}.XML()
			p = p[strings.Index(p, "<OtherTSLPointer>"):strings.Index(p, "</PointersToOtherTSL>")]
			return bytes.Replace(b, []byte("</PointersToOtherTSL>"), []byte(p+"</PointersToOtherTSL>"), 1)
		},
		"una segunda firma": func(b []byte) []byte {
			return bytes.Replace(b, []byte("<SchemeInformation>"), []byte(`<SchemeInformation><ds:Signature xmlns:ds="http://www.w3.org/2000/09/xmldsig#"/>`), 1)
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			retocada := retocar(bytes.Clone(buena))
			if bytes.Equal(retocada, buena) {
				t.Fatal("el retoque no cambió nada")
			}
			e.srv.Poner(listaprueba.RutaLOTL, retocada)
			a := e.almacen(t, "")
			if err := a.Actualizar(context.Background()); err == nil || a.Actual() != nil {
				t.Fatalf("una LOTL retocada vale: err = %v", err)
			}
		})
	}
}

func (e *escenario) lotlPublicada(t *testing.T) []byte {
	t.Helper()
	resp, err := e.srv.Client().Get(e.url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var b bytes.Buffer
	if _, err := b.ReadFrom(resp.Body); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// Una lista nacional mal firmada deja fuera a su país y a nadie más.
func TestListaNacionalMalFirmadaSoloDejaFueraASuPais(t *testing.T) {
	e := nuevoEscenario(t)
	e.paises[1].FirmarCon = listaprueba.NuevaClave(t, "Supervisor FR")
	e.publicar(t)
	a := e.almacen(t, "")
	if err := a.Actualizar(context.Background()); err != nil {
		t.Fatal(err)
	}
	i := a.Actual()
	if fr := pais(i, "FR"); !strings.Contains(fr.Error, "firma") || fr.Servicios != 0 {
		t.Fatalf("Francia = %+v, quiero fuera por la firma", fr)
	}
	if es := pais(i, "ES"); es.Error != "" || es.Servicios != 2 {
		t.Fatalf("España = %+v, quiero cargada", es)
	}
	if r, _ := i.Respaldar(consulta(e.hojaFR, firmado)); r != nil {
		t.Fatalf("respalda una CA de una lista mal firmada: %+v", r)
	}
	if r, _ := i.Respaldar(consulta(e.hojaES, firmado)); r == nil {
		t.Fatal("España ya no respalda por culpa de Francia")
	}
}

// Un servicio retirado ANTES de la hora de referencia no respalda nada; uno que lo fue
// después, sí, porque entonces era cualificado.
func TestServicioRetiradoAntesDeFirmarNoRespalda(t *testing.T) {
	e := nuevoEscenario(t)
	retirada := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	ca := &e.paises[0].Servicios[0]
	ca.Tramos = append([]listaprueba.Tramo{{Tipo: listaprueba.TipoCAQC, Estado: listaprueba.Retirado, Desde: retirada}}, ca.Tramos...)
	e.publicar(t)
	a := e.almacen(t, "")
	if err := a.Actualizar(context.Background()); err != nil {
		t.Fatal(err)
	}
	if r, _ := a.Actual().Respaldar(consulta(e.hojaES, firmado)); r != nil {
		t.Fatalf("firmada el %s con la CA retirada el %s y respalda: %+v", firmado.Format(time.DateOnly), retirada.Format(time.DateOnly), r)
	}
	antes := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	if r, _ := a.Actual().Respaldar(consulta(e.hojaES, antes)); r == nil {
		t.Fatalf("firmada el %s, antes de la retirada, y no respalda", antes.Format(time.DateOnly))
	}
}

// Sin red, con la copia guardada: se usa, y se dice que es de antes y de cuándo.
func TestSinRedConCopiaUsaLaCopiaYLoDice(t *testing.T) {
	e := nuevoEscenario(t)
	e.publicar(t)
	carpeta := t.TempDir()
	a := e.almacen(t, carpeta)
	if err := a.Actualizar(context.Background()); err != nil {
		t.Fatal(err)
	}

	e.srv.Apagar(true)
	despues := hoy.Add(48 * time.Hour)
	b, err := Nuevo(Opciones{URL: e.url, Anclas: []*x509.Certificate{e.lotl.Cert}, Carpeta: carpeta, Cliente: e.srv.Client(), Ahora: func() time.Time { return despues }})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Actualizar(context.Background()); err != nil {
		t.Fatal(err)
	}
	i := b.Actual()
	if !i.DeCache || !i.Obtenida.Equal(hoy) {
		t.Fatalf("copia = de caché %v del %s; quiero de caché del %s", i.DeCache, i.Obtenida, hoy)
	}
	if es := pais(i, "ES"); !es.DeCache || !es.Obtenida.Equal(hoy) {
		t.Fatalf("España = %+v", es)
	}
	if r, _ := i.Respaldar(consulta(e.hojaES, firmado)); r == nil || !r.Obtenida.Equal(hoy) {
		t.Fatalf("la copia guardada no respalda: %+v", r)
	}

	// Cargar, sin red de por medio, da lo mismo.
	c, err := Nuevo(Opciones{URL: e.url, Anclas: []*x509.Certificate{e.lotl.Cert}, Carpeta: carpeta, Cliente: e.srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Cargar(context.Background()); err != nil || !c.Actual().DeCache {
		t.Fatalf("Cargar: %v", err)
	}

	// Una copia guardada que alguien toca ya no vale: se vuelve a verificar al leerla.
	d := t.TempDir()
	a2, _ := Nuevo(Opciones{URL: e.url, Anclas: []*x509.Certificate{e.lotl.Cert}, Carpeta: d, Cliente: e.srv.Client(), Ahora: func() time.Time { return hoy }})
	e.srv.Apagar(false)
	if err := a2.Actualizar(context.Background()); err != nil {
		t.Fatal(err)
	}
	ruta := d + "/" + nombreDe(e.url)
	if err := escribir(ruta, bytes.Replace(e.lotlPublicada(t), []byte(">EU<"), []byte(">EX<"), 1)); err != nil {
		t.Fatal(err)
	}
	e.srv.Apagar(true)
	a3, _ := Nuevo(Opciones{URL: e.url, Anclas: []*x509.Certificate{e.lotl.Cert}, Carpeta: d, Cliente: e.srv.Client()})
	if err := a3.Actualizar(context.Background()); err == nil {
		t.Fatal("vale una copia guardada retocada")
	}
}

// Sin red y sin copia: no hay lista, y quien pregunta recibe nil, como si no existiera.
func TestSinRedSinCopiaNoHayLista(t *testing.T) {
	e := nuevoEscenario(t)
	e.publicar(t)
	e.srv.Apagar(true)
	a := e.almacen(t, t.TempDir())
	if err := a.Actualizar(context.Background()); err == nil {
		t.Fatal("sin red y sin copia, Actualizar no falla")
	}
	if a.Actual() != nil {
		t.Fatal("hay copia sin haberla bajado nunca")
	}
	if r, c := a.Actual().Respaldar(consulta(e.hojaES, firmado)); r != nil || c != nil {
		t.Fatal("una copia nil respalda algo")
	}
	if err := a.Cargar(context.Background()); err == nil {
		t.Fatal("Cargar sin copias no falla")
	}
}

// Una LOTL más antigua que la que ya se usa (alguien en medio que sirve la de antes,
// con su firma buena) no sustituye a la nueva.
func TestLOTLMasAntiguaNoSustituyeALaNueva(t *testing.T) {
	e := nuevoEscenario(t)
	e.publicar(t)
	nueva := e.lotlPublicada(t)
	a := e.almacen(t, t.TempDir())
	if err := a.Actualizar(context.Background()); err != nil {
		t.Fatal(err)
	}
	vieja := listaprueba.Publicar(t, e.srv, e.lotl, emision.AddDate(0, -3, 0), e.paises...)
	if vieja != e.url {
		t.Fatal("otra ruta")
	}
	if bytes.Equal(nueva, e.lotlPublicada(t)) {
		t.Fatal("no cambió la LOTL servida")
	}
	if err := a.Actualizar(context.Background()); err != nil {
		t.Fatal(err)
	}
	if i := a.Actual(); !i.Emitida.Equal(emision) || !i.DeCache {
		t.Fatalf("copia = emitida %s, de caché %v; quiero la del %s guardada", i.Emitida, i.DeCache, emision)
	}
}

// Una LOTL que dice emitirse más allá del margen no vale: si valiera, ninguna copia
// de verdad podría sustituirla después, porque todas serían «más antiguas». Dentro
// del margen (relojes que no van a la par) sí.
func TestLOTLDelFuturoNoVale(t *testing.T) {
	e := nuevoEscenario(t)
	e.url = listaprueba.Publicar(t, e.srv, e.lotl, hoy.Add(margenFuturo+time.Hour), e.paises...)
	a := e.almacen(t, "")
	if err := a.Actualizar(context.Background()); err == nil || a.Actual() != nil {
		t.Fatalf("vale una LOTL emitida pasado el margen: %v", err)
	}

	e.url = listaprueba.Publicar(t, e.srv, e.lotl, hoy.Add(margenFuturo-time.Hour), e.paises...)
	b := e.almacen(t, "")
	if err := b.Actualizar(context.Background()); err != nil {
		t.Fatalf("una LOTL dentro del margen no vale: %v", err)
	}
}

// Cuando la Comisión cambia de certificados, la LOTL nueva se firma con los nuevos y
// se llega a ellos desde las anclas por los pivotes que enlaza.
func TestLosPivotesLlevanDeLasAnclasALosCertificadosNuevos(t *testing.T) {
	e := nuevoEscenario(t)
	vieja := e.lotl
	nueva := listaprueba.NuevaClave(t, "Comisión Europea 2026")
	pivote := listaprueba.Lista{
		Tipo: listaprueba.TipoLOTL, Pais: "EU", Emitida: emision.AddDate(0, -1, 0),
		Punteros: []listaprueba.Puntero{{Pais: "EU", URL: e.srv.Dir(listaprueba.RutaLOTL), Certs: []*x509.Certificate{nueva.Cert}, LOTL: true}},
	}
	e.srv.Poner("/pivote-1.xml", listaprueba.Firmar(t, pivote, vieja))
	e.publicar(t) // con la vieja, para tener las nacionales
	l := listaprueba.Lista{
		Tipo: listaprueba.TipoLOTL, Pais: "EU", Emitida: emision,
		URIs:     []string{e.srv.Dir("/pivote-1.xml"), listaprueba.DiarioOficial, e.srv.Dir("/pivote-antiguo.xml")},
		Punteros: []listaprueba.Puntero{{Pais: "EU", URL: e.url, Certs: []*x509.Certificate{nueva.Cert}, LOTL: true}},
	}
	for _, p := range e.paises {
		l.Punteros = append(l.Punteros, listaprueba.Puntero{Pais: p.Codigo, URL: e.srv.Dir("/" + strings.ToLower(p.Codigo) + ".xml"), Certs: []*x509.Certificate{p.Clave.Cert}})
	}
	e.srv.Poner(listaprueba.RutaLOTL, listaprueba.Firmar(t, l, nueva))

	a := e.almacen(t, "", vieja.Cert)
	if err := a.Actualizar(context.Background()); err != nil {
		t.Fatal(err)
	}
	if r, _ := a.Actual().Respaldar(consulta(e.hojaES, firmado)); r == nil {
		t.Fatal("por los pivotes no se llega a la lista")
	}
	if e.srv.Pedidas("/pivote-antiguo.xml") != 0 {
		t.Fatal("se siguió un pivote de antes del Diario Oficial")
	}

	// Un pivote firmado por quien no es no lleva a ninguna parte.
	e.srv.Poner("/pivote-1.xml", listaprueba.Firmar(t, pivote, listaprueba.NuevaClave(t, "Comisión Europea")))
	b := e.almacen(t, "", vieja.Cert)
	if err := b.Actualizar(context.Background()); !errors.Is(err, ErrFirma) || b.Actual() != nil {
		t.Fatalf("un pivote mal firmado vale: %v", err)
	}
}

// Los topes: una LOTL que pasa del tamaño no se lee.
func TestLOTLDemasiadoGrande(t *testing.T) {
	e := nuevoEscenario(t)
	e.publicar(t)
	a, err := Nuevo(Opciones{URL: e.url, Anclas: []*x509.Certificate{e.lotl.Cert}, Cliente: e.srv.Client(), MaxLOTL: 512})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Actualizar(context.Background()); !errors.Is(err, externo.ErrGrande) {
		t.Fatalf("err = %v, quiero ErrGrande", err)
	}
}

// Sin anclas no hay almacén: nada que no se pueda comprobar.
func TestSinAnclasNoHayAlmacen(t *testing.T) {
	if _, err := Nuevo(Opciones{}); err == nil {
		t.Fatal("un almacén sin anclas")
	}
	k := listaprueba.NuevaClave(t, "Comisión Europea")
	bueno := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: k.Cert.Raw})
	if cs, err := AnclasPEM(append([]byte("comentario\n"), bueno...)); err != nil || len(cs) != 1 || !cs[0].Equal(k.Cert) {
		t.Fatalf("AnclasPEM = %v, %v", cs, err)
	}
	for _, malo := range [][]byte{nil, []byte("no es PEM"), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte{1}}), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte{1}})} {
		if _, err := AnclasPEM(malo); err == nil {
			t.Errorf("AnclasPEM(%q) no falla", malo)
		}
	}
}

// Ni DTD ni entidades: la puerta de XXE y de la «billion laughs» se cierra antes de
// leer nada.
func TestSinDTDNiEntidades(t *testing.T) {
	for _, malo := range []string{
		`<?xml version="1.0"?><!DOCTYPE a [<!ENTITY a "aaaa"><!ENTITY b "&a;&a;&a;">]><TrustServiceStatusList xmlns="http://uri.etsi.org/02231/v2#">&b;</TrustServiceStatusList>`,
		`<?xml version="1.0"?><!DOCTYPE a SYSTEM "file:///etc/passwd"><a/>`,
		`<a><!ENTITY x "y"></a>`,
	} {
		if err := sinDTD([]byte(malo)); !errors.Is(err, ErrDTD) {
			t.Errorf("sinDTD(%.40q) = %v", malo, err)
		}
		if _, err := verificarFirma([]byte(malo), nil, hoy); !errors.Is(err, ErrDTD) {
			t.Errorf("verificarFirma(%.40q) = %v", malo, err)
		}
	}
	for _, bueno := range []string{`<a><!-- nota --><![CDATA[<!DOCTYPE>]]></a>`, `<a/>`} {
		if err := sinDTD([]byte(bueno)); err != nil {
			t.Errorf("sinDTD(%q) = %v", bueno, err)
		}
	}
}

// Una lista firmada con un algoritmo que no se sabe comprobar dice cuál.
func TestAlgoritmoNoAdmitido(t *testing.T) {
	e := nuevoEscenario(t)
	b := listaprueba.Firmar(t, listaprueba.Lista{Tipo: listaprueba.TipoNacional, Pais: "ES", Emitida: emision}, e.es)
	b = bytes.Replace(b, []byte("ecdsa-sha256"), []byte("ecdsa-ripemd160"), 1)
	if _, err := verificarFirma(b, []*x509.Certificate{e.es.Cert}, hoy); !errors.Is(err, ErrAlgoritmo) {
		t.Errorf("err = %v, quiero ErrAlgoritmo", err)
	}

	// Y una firma RSA-SHA1 de verdad, que la biblioteca de XML-DSig sí sabría comprobar:
	// la rechaza la lista de algoritmos, no un fallo de la firma.
	k := listaprueba.NuevaClaveRSA(t, "Supervisor con SHA-1")
	doc := etree.NewDocument()
	if err := doc.ReadFromString(listaprueba.Lista{Tipo: listaprueba.TipoNacional, Pais: "ES", Emitida: emision}.XML()); err != nil {
		t.Fatal(err)
	}
	ctx, err := dsig.NewSigningContext(k.Priv, [][]byte{k.Cert.Raw})
	if err != nil {
		t.Fatal(err)
	}
	ctx.IdAttribute = "Id"
	ctx.Canonicalizer = dsig.MakeC14N10ExclusiveCanonicalizerWithPrefixList("")
	if err := ctx.SetSignatureMethod(dsig.RSASHA1SignatureMethod); err != nil {
		t.Fatal(err)
	}
	firmada, err := ctx.SignEnveloped(doc.Root())
	if err != nil {
		t.Fatal(err)
	}
	doc.SetRoot(firmada)
	sha1, err := doc.WriteToBytes()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verificarFirma(sha1, []*x509.Certificate{k.Cert}, hoy); !errors.Is(err, ErrAlgoritmo) {
		t.Fatalf("RSA-SHA1: err = %v, quiero ErrAlgoritmo", err)
	}
}

// Los calificadores: lo que rebaja gana, lo que sube necesita que los criterios se
// cumplan, y ante la duda no se sube nada.
func TestCalificadores(t *testing.T) {
	e := nuevoEscenario(t)
	conNR := e.hojaES
	sinNR, _ := e.caES.Emitir(t, &x509.Certificate{Subject: pkix.Name{CommonName: "Sello"}, KeyUsage: x509.KeyUsageDigitalSignature})
	ku := `<ns3:KeyUsage><ns3:KeyUsageBit name="nonRepudiation">true</ns3:KeyUsageBit></ns3:KeyUsage>`
	pol := `<ns3:PolicySet><ns3:PolicyIdentifier><ns2:Identifier Qualifier="OIDAsURN">urn:oid:1.3.6.1.4.1.99999.1</ns2:Identifier></ns3:PolicyIdentifier></ns3:PolicySet>`
	otro := `<ns3:otherCriteriaList><ExtendedKeyUsage/></ns3:otherCriteriaList>`
	for _, c := range []struct {
		nombre      string
		cal         []listaprueba.Calificacion
		hoja        *x509.Certificate
		qc, disp    Segun
		quiereNiUno bool
	}{
		{"sube con no repudio", []listaprueba.Calificacion{{Calificadores: []string{listaprueba.QCStatement, listaprueba.QCWithQSCD}, Criterios: ku}}, conNR, SegunSi, SegunSi, false},
		{"sin no repudio no sube", []listaprueba.Calificacion{{Calificadores: []string{listaprueba.QCStatement, listaprueba.QCWithQSCD}, Criterios: ku}}, sinNR, SegunCertificado, SegunCertificado, false},
		{"por política", []listaprueba.Calificacion{{Calificadores: []string{listaprueba.QCNoQSCD}, Criterios: pol}}, conNR, SegunCertificado, SegunNo, false},
		{"none", []listaprueba.Calificacion{{Calificadores: []string{listaprueba.NotQualified}, Afirma: "none", Criterios: ku}}, sinNR, SegunNo, SegunCertificado, false},
		{"atLeastOne", []listaprueba.Calificacion{{Calificadores: []string{listaprueba.QCWithQSCD}, Afirma: "atLeastOne", Criterios: ku + pol}}, sinNR, SegunCertificado, SegunCertificado, false},
		{"anidados", []listaprueba.Calificacion{{Calificadores: []string{listaprueba.QCWithQSCD}, Criterios: `<ns3:CriteriaList assert="atLeastOne">` + ku + `</ns3:CriteriaList>` + pol}}, conNR, SegunCertificado, SegunSi, false},
		{"rebajar gana", []listaprueba.Calificacion{
			{Calificadores: []string{listaprueba.QCStatement}, Criterios: ku},
			{Calificadores: []string{listaprueba.NotQualified}, Criterios: pol},
		}, conNR, SegunNo, SegunCertificado, false},
		{"en la duda no sube", []listaprueba.Calificacion{{Calificadores: []string{listaprueba.QCStatement, listaprueba.QCWithQSCD}, Criterios: ku + otro}}, conNR, SegunCertificado, SegunCertificado, false},
		{"en la duda sí rebaja", []listaprueba.Calificacion{{Calificadores: []string{listaprueba.NotQualified, listaprueba.QCNoQSCD}, Criterios: ku + otro}}, conNR, SegunNo, SegunNo, false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			srv := listaprueba.NuevoServidor(t)
			s := listaprueba.CA("P", e.caES.Cert, time.Date(2016, 7, 1, 0, 0, 0, 0, time.UTC))
			s.Tramos[0].Calificaciones = c.cal
			url := listaprueba.Publicar(t, srv, e.lotl, emision, listaprueba.Pais{Codigo: "ES", Clave: e.es, Servicios: []listaprueba.Servicio{s}})
			a, err := Nuevo(Opciones{URL: url, Anclas: []*x509.Certificate{e.lotl.Cert}, Cliente: srv.Client(), Ahora: func() time.Time { return hoy }})
			if err != nil {
				t.Fatal(err)
			}
			if err := a.Actualizar(context.Background()); err != nil {
				t.Fatal(err)
			}
			r, _ := a.Actual().Respaldar(consulta(c.hoja, firmado))
			if r == nil {
				t.Fatal("no respalda")
			}
			if r.Cualificado != c.qc || r.Dispositivo != c.disp {
				t.Fatalf("cualificado/dispositivo = %v/%v, quiero %v/%v", r.Cualificado, r.Dispositivo, c.qc, c.disp)
			}
		})
	}
}

// Un certificado emitido antes de que la CA fuera cualificada no lo es en la emisión.
func TestEnEmision(t *testing.T) {
	e := nuevoEscenario(t)
	e.paises[0].Servicios[0].Tramos[0].Desde = time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	e.publicar(t)
	a := e.almacen(t, "")
	if err := a.Actualizar(context.Background()); err != nil {
		t.Fatal(err)
	}
	r, _ := a.Actual().Respaldar(consulta(e.hojaES, firmado))
	if r == nil || r.EnEmision {
		t.Fatalf("respaldo = %+v; la hoja es del 2024-01-01 y la CA, cualificada desde el 2024-06-01", r)
	}
}

// Mantener carga lo guardado, renueva y avisa; se para al cancelar.
func TestMantener(t *testing.T) {
	e := nuevoEscenario(t)
	e.publicar(t)
	a := e.almacen(t, t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	hecho := make(chan struct{})
	avisos := make(chan error, 4)
	go func() {
		defer close(hecho)
		a.Mantener(ctx, func(i *Instantanea, err error) {
			avisos <- err
			cancel()
		})
	}()
	select {
	case err := <-avisos:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("Mantener no avisa")
	}
	<-hecho
	if a.Actual() == nil {
		t.Fatal("Mantener no dejó copia")
	}
	if p := a.Actual().proxima(hoy); !p.Equal(emision.AddDate(0, 6, 0)) {
		t.Fatalf("próxima = %s", p)
	}
}
