// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import "testing"

// Lo mismo que hace `slides/formato.ts` en la web.
func TestElEstiloDelTextoDeUnaCajaPasaAOtra(t *testing.T) {
	est, ok := EstiloDelTexto(`<h2 style="text-align: center;"><span style="color: rgb(220, 38, 38);"><u><b>Título</b></u></span></h2><p>otro</p>`)
	if !ok || est.Etiqueta != "h2" {
		t.Fatalf("estilo %+v", est)
	}
	got, ok := ConEstiloDelTexto(`<p style="line-height: 2;">Hola <i>y</i> <a href="https://sytue.eu">adiós</a></p><ul><li>uno</li></ul>`, est)
	const letra = `<span style="font-weight: bold; color: rgb(220, 38, 38); text-decoration-line: underline;">`
	quiero := `<h2 style="text-align: center;">` + letra + `Hola </span>` + letra + `y</span> <a href="https://sytue.eu">` + letra +
		`adiós</span></a></h2><ul><li style="text-align: center;">` + letra + `uno</span></li></ul>`
	if !ok || got != quiero {
		t.Errorf("\n got %s\nwant %s", got, quiero)
	}
	if !Parse(got).Editable() {
		t.Error("lo que sale ya no se puede escribir")
	}
	// Sin nada que llevar, lo del destino se quita y su estilo de párrafo se queda en el del origen.
	liso, _ := EstiloDelTexto(`<p>liso</p>`)
	if got, _ := ConEstiloDelTexto(got, liso); got != `<p>Hola y <a href="https://sytue.eu">adiós</a></p><ul><li>uno</li></ul>` {
		t.Errorf("liso: %s", got)
	}
	if _, ok := EstiloDelTexto(`<p><br></p>`); ok {
		t.Error("una caja sin texto no tiene estilo que llevar")
	}
	if got, ok := ConEstiloDelTexto(`<p class="x">a</p>`, liso); ok || got != `<p class="x">a</p>` {
		t.Errorf("lo que no se entiende se ha tocado: %s", got)
	}
}

// Una raya que no es la corriente va en su propio elemento, y lo demás del texto, en el de siempre.
func TestLaRayaDeUnaCajaPasaAOtra(t *testing.T) {
	est, _ := EstiloDelTexto(`<p><b><s><u style="text-decoration-style: wavy;">uno</u></s></b></p>`)
	con, ok := ConEstiloDelTexto(`<p>dos <u style="text-decoration-style: dotted;">tres</u></p>`, est)
	const suyo = `<span style="font-weight: bold; text-decoration-line: line-through;"><u style="text-decoration-style: wavy;">`
	if quiero := `<p>` + suyo + `dos </u></span>` + suyo + `tres</u></span></p>`; !ok || con != quiero {
		t.Errorf("sale %s\n quiero %s", con, quiero)
	}
	liso, _ := EstiloDelTexto(`<p>liso</p>`)
	if got, _ := ConEstiloDelTexto(con, liso); got != `<p>dos tres</p>` {
		t.Errorf("la raya se quita: %s", got)
	}
}
