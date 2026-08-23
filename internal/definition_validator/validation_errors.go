package definition_validator

import (
	"errors"
	"fmt"
)

var ErrGraphIssue = errors.New("definition graph issue")
var ErrContractIssue = errors.New("definition contract issue")

func WrapGraphIssue(err error) error {
	if err == nil {
		return nil
	}
	label := "graph validation"
	detail := fmt.Sprintf("%v", err)
	return fmt.Errorf("%s: %s", label, detail)
}

func WrapContractIssue(err error) error {
	if err == nil {
		return nil
	}
	label := "contract validation"
	detail := fmt.Sprintf("%v", err)
	return fmt.Errorf("%s: %s", label, detail)
}
