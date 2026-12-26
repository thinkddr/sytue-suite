// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

// accionesDeAviso: botones sí, y escribir no. La respuesta escrita Windows solo se la da a un
// objeto COM registrado, que arrancaría la app para atenderla; por enlace (`protocol`), que es
// como vuelve todo lo demás, no llega.
func accionesDeAviso() (botones, texto bool) { return true, false }
