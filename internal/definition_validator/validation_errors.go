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
	return fmt.Errorf("graph validation: %w", err)
}

func WrapContractIssue(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("contract validation: %w", err)
}
