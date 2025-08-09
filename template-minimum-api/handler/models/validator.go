package models

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// This file contains validation for incoming HTTP request models

type InvalidRequestError struct {
	Fields []string
}

func (e InvalidRequestError) Error() string {
	return fmt.Sprintf("validation failed on fields: %v", e.Fields)
}

func (e InvalidRequestError) Unwrap() error {
	return fmt.Errorf("validation failed on fields: %v", e.Fields)
}

// Validate validate the request with GreetRequest model.
// Successful call will fill the struct fields.
//
// Return errors:
//   - InvalidRequestError
func (r *GreetRequest) Validate(c *gin.Context) error {
	err := c.ShouldBindJSON(r)
	if err != nil {
		// field rules
		var valErr validator.ValidationErrors
		if errors.As(err, &valErr) {
			fields := make([]string, len(valErr))
			for i := range valErr {
				fields[i] = valErr[i].Field()
			}

			return InvalidRequestError{
				Fields: fields,
			}
		}

		// NOTE: unknown error. This must be logged
		return err
	}

	return nil
}
