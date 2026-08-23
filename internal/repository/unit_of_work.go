package repository

import "errors"

var ErrUnitClosed = errors.New("unit already closed")

type Unit struct {
	closed    bool
	committed bool
	rolled    bool
	closeErr  error
	commitErr error
}

func NewUnit(closeErr, commitErr error) *Unit { return &Unit{closeErr: closeErr, commitErr: commitErr} }
func (u *Unit) Closed() bool                  { return u.closed }
func (u *Unit) RolledBack() bool              { return u.rolled }

func ProcessUnits(units []*Unit, process func(*Unit) error) error {
	for _, unit := range units {
		defer unit.Close()
		if err := process(unit); err != nil {
			return err
		}
	}
	return nil
}

func RunUnit(unit *Unit, process func(*Unit) error) (err error) {
	if unit == nil || unit.closed {
		return ErrUnitClosed
	}
	defer func() {
		err = unit.Close()
	}()
	if err = process(unit); err != nil {
		return err
	}
	return unit.Commit()
}

func (u *Unit) Commit() error {
	if u.commitErr != nil {
		return u.commitErr
	}
	u.committed = true
	return nil
}

func (u *Unit) Rollback() error {
	u.rolled = true
	return nil
}

func (u *Unit) Close() error {
	u.closed = true
	return u.closeErr
}
