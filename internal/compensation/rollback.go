package compensation

import "errors"

var ErrRollbackFailed = errors.New("rollback failed")

type RollbackUnit struct {
	rolled   bool
	closed   bool
	closeErr error
}

func NewRollbackUnit(closeErr error) *RollbackUnit { return &RollbackUnit{closeErr: closeErr} }
func (u *RollbackUnit) Closed() bool               { return u.closed }
func (u *RollbackUnit) RolledBack() bool           { return u.rolled }

func RunRollback(units []*RollbackUnit, action func(*RollbackUnit) error) error {
	for _, unit := range units {
		defer unit.Close()
		if err := action(unit); err != nil {
			return err
		}
	}
	return nil
}

func FinishRollback(unit *RollbackUnit, action func(*RollbackUnit) error) (err error) {
	if unit == nil {
		return ErrRollbackFailed
	}
	defer func() {
		err = unit.Close()
	}()
	if err = action(unit); err != nil {
		return err
	}
	return nil
}

func (u *RollbackUnit) Rollback() error { u.rolled = true; return nil }
func (u *RollbackUnit) Close() error    { u.closed = true; return u.closeErr }
