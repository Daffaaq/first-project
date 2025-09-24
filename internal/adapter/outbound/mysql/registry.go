package mysql_outbound_adapter

import (
	"database/sql"

	"github.com/pkg/errors"

	outbound_port "prabogo/internal/port/outbound"
)

type adapter struct {
	db         *sql.DB
	dbexecutor outbound_port.DatabaseExecutor
}

func NewAdapter(db *sql.DB) outbound_port.DatabasePort {
	return &adapter{
		db: db,
	}
}

func (s *adapter) DoInTransaction(txFunc outbound_port.InTransaction) (out interface{}, err error) {
	var tx *sql.Tx
	reg := s
	if s.dbexecutor == nil {
		tx, err = s.db.Begin()
		if err != nil {
			return
		}
		defer func() {
			if p := recover(); p != nil {
				_ = tx.Rollback()
				switch x := p.(type) {
				case string:
					err = errors.New(x)
				case error:
					err = x
				default:
					err = errors.New("unknown panic")
				}
			} else if err != nil {
				xerr := tx.Rollback()
				if xerr != nil {
					err = errors.Wrap(err, xerr.Error())
				}
			} else {
				err = tx.Commit()
			}
		}()
		reg = &adapter{
			db:         s.db,
			dbexecutor: tx,
		}
	}
	out, err = txFunc(reg)
	if err != nil {
		if out != nil {
			return out, err
		}
		return nil, err
	}
	return
}

func (s *adapter) Client() outbound_port.ClientDatabasePort {
	if s.dbexecutor != nil {
		return NewClientAdapter(s.dbexecutor)
	}
	return NewClientAdapter(s.db)
}
