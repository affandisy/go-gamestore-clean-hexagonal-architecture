package ports

import "database/sql"

type DBTX interface {
	ExecContext(ctx any, query string, args ...any) (any, error)
}

type SQLDB interface {
	BeginTx(ctx any, opts *sql.TxOptions) (*sql.Tx, error)
}
