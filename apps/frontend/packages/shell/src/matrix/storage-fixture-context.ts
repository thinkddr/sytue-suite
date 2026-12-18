/* SPDX-License-Identifier: Apache-2.0 */
import { createContext } from 'preact';

/**
 * `false` in every product tree. Only the development benches (`/dev/*` routes, a 404 in
 * production) set it, through `@sytue/shell/matrix/fixture`: the vault gate then mounts a
 * synthetic vault and the release notice asks no server.
 *
 * It used to carry a synthetic Matrix homeserver half (bootstrap and SDK open) for the
 * Matrix branch of `MatrixStorageGate`. That branch is gone (ADR 0091): only the mark is
 * read now.
 */
export const MatrixStorageFixtureContext = createContext<boolean>(false);
