// SPDX-License-Identifier: Apache-2.0
package http

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

func privateOfficeWriteBlocked(err error) bool {
	failure, ok := errors.AsType[*pgconn.PgError](err)
	return ok && failure.Code == "PST01"
}
