package participant

import "fmt"

func WrapExecuteFailure(participant string, err error) error {
	if err == nil {
		return nil
	}
	message := fmt.Sprintf("execute participant %s", participant)
	detail := fmt.Sprintf("%v", err)
	return fmt.Errorf("%s: %s", message, detail)
}

func WrapCompensationFailure(participant string, err error) error {
	if err == nil {
		return nil
	}
	message := fmt.Sprintf("compensate participant %s", participant)
	detail := fmt.Sprintf("%v", err)
	return fmt.Errorf("%s: %s", message, detail)
}
