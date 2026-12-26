/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un reloj que no se frena. Con la pestaña detrás —que es como se graba otra ventana— el
 * navegador deja los de la página en uno por segundo y para `requestAnimationFrame`; los
 * de un worker, no.
 */
setInterval(() => self.postMessage(0), 1000 / 30);
