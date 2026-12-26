// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package portapapeles

import "fmt"

// ACFHTML pone un fragmento de HTML como lo pide Windows en su formato `HTML Format`: la
// cabecera que lee [DeCFHTML], el fragmento dentro de un documento y las dos marcas. Los
// desplazamientos son BYTES de UTF-8, y van a diez cifras para que la cabecera mida siempre
// lo mismo. Vacío si no hay nada que copiar.
//
// El HTML lo compone quien llama, con su texto ya escapado: aquí no se toca.
func ACFHTML(html string) []byte {
	if html == "" {
		return nil
	}
	const (
		cabecera = "Version:0.9\r\nStartHTML:%010d\r\nEndHTML:%010d\r\nStartFragment:%010d\r\nEndFragment:%010d\r\n"
		antes    = "<html>\r\n<body>\r\n<!--StartFragment-->"
		despues  = "<!--EndFragment-->\r\n</body>\r\n</html>"
	)
	inicio := len(fmt.Sprintf(cabecera, 0, 0, 0, 0))
	desde := inicio + len(antes)
	hasta := desde + len(html)
	return fmt.Appendf(nil, cabecera+"%s%s%s", inicio, hasta+len(despues), desde, hasta, antes, html, despues)
}
