// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

const dosTarjetas = "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Ada Lovelace\r\nN:Lovelace;Ada;;;\r\n" +
	"item1.EMAIL;TYPE=INTERNET,WORK,pref:ada@acme.test\r\nEMAIL;TYPE=home:ada@casa.test\r\n" +
	"TEL;TYPE=CELL:+34 600 11 22 33\r\nORG:Analytical Engines;I+D\r\nBDAY:18151210\r\n" +
	"NOTE:Primera\\nprogramadora\\, dicen.\r\nADR;TYPE=work:;;12 St James's\r\n  Square;London;;SW1Y;UK\r\n" +
	"X-SOCIALPROFILE:https://ejemplo.es/ada\r\nEND:VCARD\r\n" +
	"BEGIN:VCARD\r\nVERSION:4.0\r\nEMAIL:sin-nombre@acme.test\r\nEND:VCARD\r\n" +
	"begin:vcard\r\nfn:Bruno\r\nend:vcard\r\n"

// TestTarjetasComoLaWeb: una tarjeta por BEGIN/END (sin mirar mayúsculas), fuera la
// que no trae nombre, y cada una TAL CUAL, con sus X-* y sus líneas plegadas.
func TestTarjetasComoLaWeb(t *testing.T) {
	ts := Tarjetas(dosTarjetas + "BEGIN:VCARD\r\nFN:\r\n Plegada\r\nEND:VCARD\r\n")
	if len(ts) != 3 || !strings.HasPrefix(ts[0], "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Ada") ||
		!strings.Contains(ts[0], "X-SOCIALPROFILE:https://ejemplo.es/ada\r\n") ||
		!strings.Contains(ts[0], "12 St James's\r\n  Square") || ts[1] != "begin:vcard\r\nfn:Bruno\r\nend:vcard" {
		t.Fatalf("tarjetas %q", ts)
	}
}

// TestImportarVCardCreaCadaUnaYLoDice: una petición por tarjeta, con la tarjeta ENTERA
// —así el servicio conserva la foto y los X-*—, el avance en el botón y el aviso de
// cuántas entraron.
func TestImportarVCardCreaCadaUnaYLoDice(t *testing.T) {
	s := &servicioFalso{contactos: []api.Contact{persona("ana", "Ana")}}
	a := appDePrueba(t, s)
	a.Cargar()
	a.ElegirFichero = func(_ []string, listo func([]byte, error)) { listo([]byte(dosTarjetas), nil) }
	a.Pantalla.AlImportarVcard()
	if len(s.escrituras) != 2 {
		t.Fatalf("escrituras %v", s.escrituras)
	}
	if e := s.escrituras[0]; e.ruta != "POST /api/v1/address-books/l1/contacts" ||
		!strings.HasPrefix(e.cuerpo, "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Ada") || !strings.Contains(e.cuerpo, "X-SOCIALPROFILE") {
		t.Errorf("se manda %+v", e)
	}
	if av := a.avisos.Avisos(); len(av) != 1 || av[0].Titulo != "2 contactos importados" {
		t.Errorf("avisos %v", av)
	}
	if a.Pantalla.ImportOcupado || a.Pantalla.Importando != "" {
		t.Error("terminada la importación, el botón sigue ocupado")
	}
}

// TestUnaTarjetaPerdidaQuedaSinConfirmar: si una tarjeta falla puede estar dentro —se
// pierde la respuesta, no el contacto—, así que no se dice que se omitió: queda sin
// confirmar, y la libreta se vuelve a leer para verlo, aunque no se confirme ninguna.
//
// VISTO EN ROJO (2026-12-27): decía «1 se omitió (duplicado o inválido)» en verde, y con
// todas perdidas, que el fichero no traía ningún contacto con nombre.
func TestUnaTarjetaPerdidaQuedaSinConfirmar(t *testing.T) {
	for _, c := range []struct {
		vcf, titulo, detalle string
		tono                 ui.TonoAviso
	}{
		{dosTarjetas, "1 contacto importado", "Importaciones sin confirmar: 1.", ui.AvisoAdvertencia},
		{"BEGIN:VCARD\r\nFN:Ada\r\nEND:VCARD\r\n", "Importaciones sin confirmar: 1.", "", ui.AvisoPeligro},
		{"BEGIN:VCARD\r\nEND:VCARD\r\n", "No se importó ningún contacto", "El fichero .vcf no contenía tarjetas válidas.", ui.AvisoPeligro},
	} {
		s := &servicioFalso{contactos: []api.Contact{persona("ana", "Ana")}, tarjetaPerdida: "Ada"}
		a := appDePrueba(t, s)
		a.Cargar()
		a.ElegirFichero = func(_ []string, listo func([]byte, error)) { listo([]byte(c.vcf), nil) }
		a.Pantalla.AlImportarVcard()
		av := a.avisos.Avisos()
		if len(av) != 1 || av[0].Titulo != c.titulo || av[0].Descripcion != c.detalle || av[0].Tono != c.tono {
			t.Errorf("avisa %+v y quiero %q, %q", av, c.titulo, c.detalle)
		}
		if conAda := slices.ContainsFunc(a.todos, func(x api.Contact) bool { return x.FormattedName == "Ada" }); conAda != strings.Contains(c.vcf, "Ada") {
			t.Errorf("la libreta no se ha vuelto a leer: %d contactos", len(a.todos))
		}
	}
}

// TestImportarCSVEsUnaPeticion: el CSV va entero en UNA petición y el aviso cuenta lo
// que el servicio dice que entró y lo que se omitió.
func TestImportarCSVEsUnaPeticion(t *testing.T) {
	s := &servicioFalso{contactos: []api.Contact{persona("ana", "Ana")}}
	a := appDePrueba(t, s)
	a.Cargar()
	a.ElegirFichero = func(_ []string, listo func([]byte, error)) { listo([]byte("Name\r\nAda\r\nBruno\r\n"), nil) }
	a.Pantalla.AlImportarCSV()
	if len(s.escrituras) != 1 || s.escrituras[0].ruta != "POST /api/v1/address-books/l1/import-csv" {
		t.Fatalf("escrituras %v", s.escrituras)
	}
	av := a.avisos.Avisos()
	if len(av) != 1 || av[0].Titulo != "2 contactos importados" || av[0].Descripcion != "1 se omitió (duplicado o inválido)." {
		t.Errorf("avisos %+v", av)
	}
}

// TestUnFicheroQueNoSeLeeLoDice: el fallo se quedaba en el registro y la persona no veía
// nada. Un tipo que no toca es lo mismo: no todos los selectores del sistema filtran.
//
// VISTO EN ROJO sin los avisos y dejando fuera errOtroTipo.
func TestUnFicheroQueNoSeLeeLoDice(t *testing.T) {
	a := appDePrueba(t, &servicioFalso{contactos: []api.Contact{persona("ana", "Ana")}})
	a.Cargar()
	a.ElegirFichero = func(ext []string, listo func([]byte, error)) {
		listo(leerElegido([]string{filepath.Join(t.TempDir(), "no-esta"+ext[0])}, ext))
	}
	for _, c := range []struct {
		pedir  func()
		titulo string
	}{
		{a.Pantalla.AlImportarVcard, a.Pantalla.t("io.vcardReadFailed", nil)},
		{a.Pantalla.AlImportarCSV, a.Pantalla.t("io.csvFailed", nil)},
		{func() { a.fotoDeUnFicheroEn(a.capturar(), func(string) { t.Error("ha dado una foto") }) }, a.Pantalla.t("photo.updateFailed", nil)},
	} {
		antes := len(a.avisos.Avisos())
		c.pedir()
		if av := a.avisos.Avisos(); len(av) != antes+1 || !slices.ContainsFunc(av, func(x *ui.Aviso) bool { return x.Titulo == c.titulo }) {
			t.Errorf("no se ha dicho %q: %d avisos", c.titulo, len(av)-antes)
		}
	}
	if _, err := leerElegido([]string{"/tmp/foto.png"}, []string{".vcf"}); !errors.Is(err, errOtroTipo) {
		t.Errorf("un fichero de otro tipo: %v", err)
	}
}
