package compensation

import "errors"

var ErrRollbackFailed = errors.New("rollback failed")

type RollbackUnit struct {
	rolled   bool
	closed   bool
	closeErr error
}

func RunRollback(units []*RollbackUnit, action func(*RollbackUnit) error) error {
	for _, unit := range units {
		if err := FinishRollback(unit, action); err != nil {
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
		if closeErr := unit.Close(); err == nil {
			err = closeErr
		}
	}()
	if err = action(unit); err != nil {
		_ = unit.Rollback()
		return err
	}
	return nil
}

func (u *RollbackUnit) Rollback() error { u.rolled = true; return nil }
func (u *RollbackUnit) Close() error    { u.closed = true; return u.closeErr }
