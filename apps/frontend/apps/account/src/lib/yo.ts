/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que `/api/me` dice de la cuenta (`handleMe` de Sytue ID), para quien lo lee entero.
 * Todo es opcional: el servicio omite lo que no ha podido calcular, y uno sin actualizar no
 * manda lo nuevo. Un dato que no llega no es un «no».
 */
export interface Yo {
  id?: string;
  email?: string;
  email_verified?: boolean;
  phone?: string;
  recovery_email?: string;
  recoverable_without_signin?: boolean;
  mfa_enabled?: boolean;
  totp_enabled?: boolean;
  has_password?: boolean;
  mfa_required_by_org?: boolean;
  /** Los códigos de recuperación sin gastar. */
  recovery_codes_left?: number;
  active_org?: string;
  memberships?: Membresia[];
}

export interface Membresia {
  org_id: string;
  role: string;
  slug: string;
  name: string;
  /** El de la organización: `active`, `suspended`… */
  status: string;
  /** `org` o `personal`. */
  kind: string;
}
