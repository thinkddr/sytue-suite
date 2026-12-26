// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package matrix

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"

	"github.com/mattn/go-sqlite3"
	"go.mau.fi/util/dbutil"
	_ "go.mau.fi/util/dbutil/litestream" // registers deviceDialect
	"maunium.net/go/mautrix/crypto/cryptohelper"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
)

// deviceDialect is what cryptohelper opens a path with.
const deviceDialect = "sqlite3-fk-wal"

// openDeviceStore opens the device database as cryptohelper does with a path, with every
// transaction under ajustes.SinSuspender: iOS kills an app that is suspended with a SQLite
// lock in the App Group (0xdead10cc), and sends, decryption and key backup go on after the
// device lease is released (suspension.go).
func openDeviceStore(path string) (*dbutil.Database, error) {
	base, err := sql.Open(deviceDialect, "")
	if err != nil {
		return nil, err
	}
	connector := deviceConnector{base: base.Driver(), dsn: fmt.Sprintf("file:%s?_txlock=immediate", path)}
	if err := base.Close(); err != nil {
		return nil, err
	}
	return dbutil.NewWithDB(sql.OpenDB(connector), deviceDialect)
}

func (c *Client) newCryptoHelper(path string) (*cryptohelper.CryptoHelper, error) {
	store, err := openDeviceStore(path)
	if err != nil {
		return nil, err
	}
	helper, err := cryptohelper.NewCryptoHelper(c.cli, c.master, store)
	if err != nil {
		return nil, errors.Join(err, store.Close())
	}
	return helper, nil
}

type deviceConnector struct {
	base driver.Driver
	dsn  string
}

func (c deviceConnector) Driver() driver.Driver { return c.base }

func (c deviceConnector) Connect(ctx context.Context) (driver.Conn, error) {
	release, err := ajustes.SinSuspender(ctx) // opening sets the journal mode
	if err != nil {
		return nil, err
	}
	defer release()
	conn, err := c.base.Open(c.dsn)
	if err != nil {
		return nil, err
	}
	lite, ok := conn.(*sqlite3.SQLiteConn)
	if !ok {
		return nil, errors.Join(errors.New("matrix: unexpected device store driver"), conn.Close())
	}
	return &deviceConn{SQLiteConn: lite}, nil
}

// deviceConn is used by one goroutine at a time, like any driver.Conn.
type deviceConn struct {
	*sqlite3.SQLiteConn
	inTx bool
}

// Close writes the journal back into the database when it is the last connection.
func (c *deviceConn) Close() error {
	release, err := ajustes.SinSuspender(context.Background())
	if err != nil {
		return errors.Join(err, c.SQLiteConn.Close())
	}
	defer release()
	return c.SQLiteConn.Close()
}

func (c *deviceConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	release, err := ajustes.SinSuspender(ctx)
	if err != nil {
		return nil, err
	}
	tx, err := c.SQLiteConn.BeginTx(ctx, opts)
	if err != nil {
		release()
		return nil, err
	}
	c.inTx = true
	return &deviceTx{Tx: tx, conn: c, release: release}, nil
}

// hold covers one statement. Inside a transaction, which is already covered, it must not
// wait: the transaction would never end.
func (c *deviceConn) hold(ctx context.Context) (release func(), err error) {
	if c.inTx {
		return func() {}, nil
	}
	return ajustes.SinSuspender(ctx)
}

func (c *deviceConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	release, err := c.hold(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	return c.SQLiteConn.ExecContext(ctx, query, args)
}

func (c *deviceConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	release, err := c.hold(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := c.SQLiteConn.QueryContext(ctx, query, args)
	if err != nil {
		release()
		return nil, err
	}
	lite, ok := rows.(*sqlite3.SQLiteRows)
	if !ok {
		release()
		return rows, nil
	}
	return &deviceRows{SQLiteRows: lite, release: release}, nil
}

type deviceTx struct {
	driver.Tx
	conn    *deviceConn
	release func()
}

func (t *deviceTx) Commit() error {
	defer t.end()
	return t.Tx.Commit()
}

func (t *deviceTx) Rollback() error {
	defer t.end()
	return t.Tx.Rollback()
}

func (t *deviceTx) end() {
	if t.conn.inTx {
		t.conn.inTx = false
		t.release()
	}
}

// deviceRows reads under a shared lock until it is closed.
type deviceRows struct {
	*sqlite3.SQLiteRows
	release func()
}

func (r *deviceRows) Close() error {
	defer func() { r.release(); r.release = func() {} }()
	return r.SQLiteRows.Close()
}
