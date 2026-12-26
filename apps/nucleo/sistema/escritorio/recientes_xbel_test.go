// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// recientesAjenos es una lista como las que dejan GTK y KDE, con cosas que no conocemos.
const recientesAjenos = `<?xml version="1.0" encoding="UTF-8"?>
<xbel version="1.0"
      xmlns:bookmark="http://www.freedesktop.org/standards/desktop-bookmarks"
      xmlns:mime="http://www.freedesktop.org/standards/shared-mime-info"
>
  <!-- de otro -->
  <bookmark href="file:///home/ada/Informe%20(1)%20&amp;%20m%C3%A1s.docx" added="2026-01-02T03:04:05Z" modified="2026-01-02T03:04:05Z" visited="2026-01-02T03:04:05Z" id="7">
    <info>
      <metadata owner="http://freedesktop.org">
        <mime:mime-type type="application/x-cosa"/>
        <bookmark:groups><bookmark:group>Office</bookmark:group></bookmark:groups>
        <bookmark:applications>
          <bookmark:application name="gedit" exec="&apos;gedit %u&apos;" modified="2026-01-02T03:04:05Z" count="3"/>
        </bookmark:applications>
        <bookmark:private/>
      </metadata>
    </info>
  </bookmark>
  <bookmark href="https://ejemplo.eu/" added="2026-01-02T03:04:05Z"><info/></bookmark>
</xbel>`

var (
	docus     = appReciente{nombre: "docus", orden: "/opt/Sytue 100%/docus"}
	enNavidad = time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
)

func apuntado(t *testing.T, lista []byte, ruta string, cuando time.Time) []byte {
	t.Helper()
	r, err := conReciente(lista, ruta, "application/x", docus, cuando)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := leerXbel(r); err != nil {
		t.Fatalf("lo escrito no se puede volver a leer:\n%s", r)
	}
	return r
}

// TestApuntarUnRecienteNoTocaLoAjeno: la lista es de todo el escritorio. Una entrada nueva se
// añade y el resto queda byte a byte; en una que ya tenía otro programa solo cambian las
// fechas y se añade el nuestro. VISTO EN ROJO buscando la entrada por la dirección que
// escribe Go, que escapa los paréntesis: salía dos veces.
func TestApuntarUnRecienteNoTocaLoAjeno(t *testing.T) {
	nueva := string(apuntado(t, []byte(recientesAjenos), "/home/ada/Año «1».odt", enNavidad))
	i := strings.LastIndex(recientesAjenos, "</xbel>")
	if !strings.HasPrefix(nueva, recientesAjenos[:i]) || !strings.HasSuffix(nueva, "</xbel>") {
		t.Fatalf("apuntar uno nuevo ha cambiado los demás:\n%s", nueva)
	}
	for _, trozo := range []string{
		`href="file:///home/ada/A%C3%B1o%20%C2%AB1%C2%BB.odt"`,
		`<mime:mime-type type="application/x"/>`,
		`<bookmark:application name="docus" exec="&#39;&#39;\&#39;&#39;/opt/Sytue 100%%/docus&#39;\&#39;&#39; %u&#39;" modified="2026-12-24T10:00:00.000000Z" count="1"/>`,
	} {
		if !strings.Contains(nueva, trozo) {
			t.Errorf("falta %s en\n%s", trozo, nueva[i:])
		}
	}

	// El mismo fichero que ya abrió gedit, dos veces: una entrada, con los dos programas.
	const comun = "/home/ada/Informe (1) & más.docx"
	lista := apuntado(t, apuntado(t, []byte(recientesAjenos), comun, enNavidad), comun, enNavidad.Add(time.Hour))
	s := string(lista)
	if n := strings.Count(s, "Informe"); n != 1 {
		t.Fatalf("el mismo fichero sale %d veces:\n%s", n, s)
	}
	for _, trozo := range []string{
		`name="gedit" exec="&apos;gedit %u&apos;" modified="2026-01-02T03:04:05Z" count="3"/>`, `<bookmark:private/>`, `id="7"`, `<!-- de otro -->`,
		`added="2026-01-02T03:04:05Z"`, `visited="2026-12-24T11:00:00.000000Z"`, `count="2"/>`,
	} {
		if !strings.Contains(s, trozo) {
			t.Errorf("falta %s en\n%s", trozo, s)
		}
	}
}

// TestLosRecientesDeUnaApp: del último al primero, y olvidarlos quita los suyos y deja los
// de los demás como estaban. VISTO EN ROJO quitando la entrada entera también cuando la
// comparte otro programa.
func TestLosRecientesDeUnaApp(t *testing.T) {
	lista := apuntado(t, nil, "/a", enNavidad)
	lista = apuntado(t, lista, "/b", enNavidad.Add(time.Minute))
	lista = apuntado(t, lista, "/a", enNavidad.Add(time.Hour))
	if got := recientesDe(lista, "docus"); !slices.Equal(got, []string{"/a", "/b"}) {
		t.Errorf("los recientes son %q", got)
	}
	compartida := apuntado(t, []byte(recientesAjenos), "/home/ada/Informe (1) & más.docx", enNavidad)
	compartida = apuntado(t, compartida, "/solo-nuestro", enNavidad)
	sin, err := sinRecientesDe(compartida, "docus")
	if err != nil {
		t.Fatal(err)
	}
	if s := string(sin); strings.Contains(s, "docus") || strings.Contains(s, "solo-nuestro") || !strings.Contains(s, `name="gedit"`) {
		t.Errorf("al olvidar queda\n%s", s)
	}
}

// TestUnaListaDeRecientesRaraNoSeToca: cortada, de otra cosa o con otro prefijo, da error y
// quien llama no escribe. VISTO EN ROJO sin comprobar que las etiquetas cierran.
func TestUnaListaDeRecientesRaraNoSeToca(t *testing.T) {
	for _, mala := range []string{
		recientesAjenos[:len(recientesAjenos)-60],
		"esto no es XML",
		"<html></html>",
		strings.Replace(recientesAjenos, "desktop-bookmarks", "otra-cosa", 1),
		strings.Replace(recientesAjenos, "<info/></bookmark>", "<info/></otra>", 1),
	} {
		if r, err := conReciente([]byte(mala), "/a", "", docus, enNavidad); err == nil {
			t.Errorf("se ha escrito sobre\n%s\ny queda\n%s", mala, r)
		}
	}
}
