// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"html"
	"maps"
	"math"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
)

// AbrirMedioDelSistema reproduce el medio de la caja con el reproductor del sistema: uno
// incrustado (`data:`) se escribe en un fichero temporal y se abre; uno enlazado
// (http/https) se abre en el navegador. Lo que no es ni lo uno ni lo otro no se abre.
//
// Uno recortado se abre en el navegador, dentro de una página que respeta el recorte: a los
// reproductores del sistema no hay cómo decirles de dónde a dónde. Un teléfono no abre páginas
// de su carpeta temporal: allí suena dentro de la app ([Presentacion.verMedio]) y uno enlazado, en
// el navegador, de donde a donde toca.
//
// Del documento solo se usan los BYTES del medio. Ni el nombre del fichero ni su extensión
// salen de él (ver [destinoMedio]): el documento lo escribe quien lo edita, y el sistema
// decide qué programa abre un fichero por su extensión.
func AbrirMedioDelSistema(c Caja) {
	dir, err := carpetaMedios()
	if err != nil {
		return
	}
	ruta, web, ok := destinoMedio(c, dir)
	if ok && !ui.EsMovil() {
		if pagina, hay := paginaRecortada(c, ruta, web, dir); hay {
			ruta, web = pagina, nil
		}
	} else if ini, fin := RecorteDeMedio(c); web != nil && ini+fin > 0 {
		go func() {
			var dura time.Duration
			if fin > 0 {
				dura = duracionEnlazada(web.String())
			}
			trozo := conTramo(c, web, dura)
			fyne.Do(func() { _ = api.AbrirFuera(fyne.CurrentApp(), trozo.String()) })
		}()
		return
	}
	switch {
	case !ok:
	case web != nil:
		_ = api.AbrirFuera(fyne.CurrentApp(), web.String())
	default:
		go func() { _ = ficheros.Abrir(ruta) }()
	}
}

// conTramo pide al navegador que empiece y acabe por donde toca, con el `#t=` de Media Fragments. Por
// dónde acabar se dice desde el principio: sin saber cuánto dura (0), va hasta el final.
func conTramo(c Caja, web *url.URL, dura time.Duration) *url.URL {
	ini, fin := RecorteDeMedio(c)
	hasta := ""
	if s := dura.Seconds(); s > 0 {
		var a float64
		if ini, a = tramoDe(ini, fin, s); a < s {
			hasta = "," + strconv.FormatFloat(math.Round(a*1000)/1000, 'f', -1, 64)
		}
	}
	if web.Fragment != "" || ini == 0 && hasta == "" {
		return web
	}
	con := *web
	con.Fragment = "t=" + strconv.FormatFloat(ini, 'f', -1, 64) + hasta
	return &con
}

// paginaDeMedio reproduce un medio de `ini` a `fin` segundos de cada punta. Es
// `useRecorteDeMedio` de la web en una página suelta: la diapositiva no se pinta aquí. Un
// audio también va en un <video>, que lo reproduce igual. Es un formato y no una html/template,
// que engorda la app unos 10 MB (tools/pruebasfyne/poda_metodos_test.go): lo que se le da va ya
// escapado, y al guion solo le llegan dos números y un sí o no.
const paginaDeMedio = `<!doctype html>
<html><head><meta charset="utf-8"><title>Sytue Diapos</title>
<style>body{margin:0;height:100vh;display:grid;place-items:center;background:#000}video{width:100vw;height:100vh}</style></head>
<body><video id="m" src="%s" controls autoplay>%s
</video>
<script>
const m = document.getElementById('m'), ini = %s, fin = %s, bucle = %t;
const tramo = () => m.duration - fin - ini >= 0.1 ? [ini, m.duration - fin] : [0, m.duration];
const inicio = () => { m.currentTime = tramo()[0]; };
let reloj;
const vigilar = () => {
  clearTimeout(reloj);
  if (!(m.duration > 0)) return;
  const [de, a] = tramo();
  if (m.currentTime < de - 0.05) inicio();
  else if (m.currentTime < a) {
    const falta = (a - m.currentTime) / m.playbackRate * 1000;
    if (!m.paused && falta < 400) reloj = setTimeout(vigilar, falta + 5);
  } else if (!m.paused) bucle ? inicio() : m.pause();
};
m.addEventListener('loadedmetadata', inicio);
m.addEventListener('timeupdate', vigilar);
m.addEventListener('play', () => { if (m.duration > 0 && m.currentTime >= tramo()[1] - 0.05) inicio(); });
m.addEventListener('ended', () => { if (bucle) { inicio(); m.play(); } });
</script></body></html>
`

// paginaRecortada deja junto al medio la página que lo reproduce recortado; false si no lleva
// recorte. Se llama por la huella de lo que contiene, como el medio.
func paginaRecortada(c Caja, medio string, web *url.URL, dir string) (string, bool) {
	ini, fin := RecorteDeMedio(c)
	if ini == 0 && fin == 0 {
		return "", false
	}
	src := filepath.Base(medio)
	if web != nil {
		src = web.String()
	}
	var pistas strings.Builder
	for _, p := range c.Pistas {
		defecto := ""
		if cierto(p.Defecto) {
			defecto = " default"
		}
		fmt.Fprintf(&pistas, "\n"+`<track kind="subtitles" srclang="%s" label="%s" src="data:text/vtt;base64,%s"%s>`,
			html.EscapeString(p.Idioma), html.EscapeString(nombrePista(p)), base64.StdEncoding.EncodeToString([]byte(p.VTT)), defecto)
	}
	segundos := func(s float64) string { return strconv.FormatFloat(s, 'f', -1, 64) }
	pagina := []byte(fmt.Sprintf(paginaDeMedio, html.EscapeString(src), pistas.String(), segundos(ini), segundos(fin), cierto(c.Bucle)))
	suma := sha256.Sum256(pagina)
	ruta := filepath.Join(dir, "medio-"+hex.EncodeToString(suma[:8])+".html")
	return ruta, os.WriteFile(ruta, pagina, 0o600) == nil
}

var (
	mediosMu  sync.Mutex
	mediosDir string
)

// carpetaMedios es la carpeta temporal de ESTE proceso para los medios incrustados. La
// crea `os.MkdirTemp` —solo de quien ejecuta la app y con nombre al azar—, así que en un
// `/tmp` compartido nadie la conoce ni la puede preparar antes. Solo se recuerda si se
// pudo crear: un fallo (el disco lleno) no deja sin reproducir hasta reiniciar.
func carpetaMedios() (string, error) {
	mediosMu.Lock()
	defer mediosMu.Unlock()
	if mediosDir == "" {
		dir, err := os.MkdirTemp("", "sytue-diapos-")
		if err != nil {
			return "", err
		}
		mediosDir = dir
	}
	return mediosDir, nil
}

// extPorMIME es la extensión con la que se deja en disco un medio incrustado, por su
// MIME: las de `extVideo` y `extAudio` y nada más. Es una lista CERRADA a propósito. Con
// la tabla del sistema (`mime.ExtensionsByType`) el MIME que declara el documento elegía
// la extensión, y con ella el programa que el sistema lanzaba al abrirlo.
//
// ponytail: un MIME de audio o vídeo que no esté aquí no se reproduce en nativo. Si
// aparece uno legítimo, se añade su fila; no se vuelve a preguntar al sistema.
var extPorMIME = func() map[string]string {
	out := map[string]string{
		// Lo que ponen algunos navegadores a esos mismos ficheros.
		"audio/x-m4a": ".m4a", "audio/x-wav": ".wav", "audio/mp3": ".mp3", "audio/x-flac": ".flac",
	}
	for _, tabla := range []map[string]string{extVideo, extAudio} {
		// En orden, para que salga siempre la misma: si dos extensiones comparten MIME
		// queda la última, que es la corriente (`.ogg` y no `.oga`, `.ogv` y no `.ogm`).
		for _, ext := range slices.Sorted(maps.Keys(tabla)) {
			out[tabla[ext]] = "." + ext
		}
	}
	return out
}()

// destinoMedio es dónde se reproduce la caja: el fichero donde se deja un medio
// incrustado, dentro de `dir`, o la dirección de uno enlazado.
//
// El fichero se llama por la huella de su contenido y lleva la extensión de [extPorMIME]:
// el `id` de la caja no entra en la ruta (con barras y `..` la sacaba de la carpeta) y un
// `data:` que no sea audio o vídeo de esa lista ni se escribe ni se abre.
func destinoMedio(c Caja, dir string) (ruta string, web *url.URL, ok bool) {
	if u, err := url.Parse(c.Src); err == nil && (u.Scheme == "https" || u.Scheme == "http") {
		return "", u, true
	}
	cab, datos, hay := strings.Cut(c.Src, ",")
	tipo, esB64 := strings.CutSuffix(strings.TrimPrefix(cab, "data:"), ";base64")
	if !hay || !strings.HasPrefix(cab, "data:") || !esB64 {
		return "", nil, false
	}
	// Sin parámetros (`; codecs=…`) y en minúsculas, que es como está la tabla.
	if t, _, err := mime.ParseMediaType(tipo); err == nil {
		tipo = t
	}
	ext := extPorMIME[tipo]
	if ext == "" {
		return "", nil, false
	}
	crudo, err := base64.StdEncoding.DecodeString(datos)
	if err != nil {
		return "", nil, false
	}
	suma := sha256.Sum256(crudo)
	ruta = filepath.Join(dir, "medio-"+hex.EncodeToString(suma[:8])+ext)
	if os.WriteFile(ruta, crudo, 0o600) != nil {
		return "", nil, false
	}
	dejarSubtitulos(ruta, c.Pistas)
	return ruta, nil, true
}
