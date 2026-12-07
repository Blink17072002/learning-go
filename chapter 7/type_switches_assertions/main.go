package main

import (
	"context"
	"database/sql/driver"
)

func copyBuffer(dst Writer, src Reader, buf []byte) (written int64, err error) {
	if wt, ok := src.(WriterTo); ok {
		return wt.WriteTo(dst)
	}

	if rt, ok := dst.(ReaderFrom); ok {
		return rt.ReadFrom(src)
	}
}

func ctxDriverStmtExec(
	ctx context.Context, si driver.Stmt,
	nvdargs []driver.NamedValue,
) (driver.Result, error) {
	if siCtx, is := si.(driver.StmtExecContext); is {
		return siCtx.ExecContext(ctx, nvdargs)
	}
}
