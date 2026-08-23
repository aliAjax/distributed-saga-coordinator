package participant

import "fmt"

func WrapExecuteFailure(participant string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("execute participant %s: %w", participant, err)
}

func WrapCompensationFailure(participant string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("compensate participant %s: %w", participant, err)
}
