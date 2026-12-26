/**
 * El estado de un servicio gestionado, igual en todas las pantallas que lo enseñan.
 *
 * El identificador de la API («running», «provisioning») es contrato, no rótulo.
 */
import { Badge } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import type { ManagedService } from '../lib/types.js';

const TONO = {
  running: 'success',
  provisioning: 'info',
  failed: 'danger',
  deleting: 'neutral',
} as const satisfies Record<ManagedService['status'], string>;

export default function EstadoServicio({ t, service }: { t: T; service: ManagedService }) {
  return (
    <Badge tone={TONO[service.status]} class="shrink-0">
      {t(`service.status.${service.status}`)}
    </Badge>
  );
}

/** Por qué no arranca, con las palabras del control-plane. */
export function ProblemaServicio({ service }: { service: ManagedService }) {
  return service.problem ? (
    <p class="text-danger-text mt-0.5 text-sm break-words">{service.problem}</p>
  ) : null;
}
