/* SPDX-License-Identifier: Apache-2.0 */
import { Avatar, withBase } from '@sytue/ui';

const marks: Record<string, string> = {
  Slack: 'slack',
  'Microsoft Teams': 'teams',
  Teams: 'teams',
  Zoom: 'zoom',
  'Google Chat': 'google-chat',
  'Google Meet': 'google-meet',
};

/** Bundled with Rooms. Rendering a provider never contacts a third party. */
export function ServiceMark({
  name,
  size = 32,
  decorative = false,
}: {
  name: string;
  size?: number;
  decorative?: boolean;
}) {
  const mark = marks[name];
  if (!mark) return <Avatar name={name} squircle size="sm" />;
  return (
    <img
      alt={decorative ? '' : name}
      width={size}
      height={size}
      class="shrink-0 rounded-lg"
      src={withBase(import.meta.env?.BASE_URL ?? '/', '/servicios/' + mark + '.svg')}
    />
  );
}
