package oks

import (
	"errors"
	"strconv"
	"strings"
)

func (e *ErrorResponse) Error() string {
	var errBuilder strings.Builder

	for i, e := range e.Errors {
		if i != 0 {
			errBuilder.WriteString("\n")
		}
		errBuilder.WriteString(e.Error())
	}

	return errBuilder.String()
}

func (e *ErrorItem) Error() string {
	var detailBuilder strings.Builder

	detailBuilder.WriteString(e.Code)
	detailBuilder.WriteString("/")
	detailBuilder.WriteString(e.Type)
	detailBuilder.WriteString(": ")

	if v, err := e.Details.AsErrorItemDetails0(); err == nil {
		detailBuilder.WriteString(v)
	}

	if v, err := e.Details.AsErrorItemDetails1(); err == nil {
		for i, d := range v {
			if i != 0 {
				detailBuilder.WriteString(", ")
			}
			detailBuilder.WriteString(d.Type)
			if len(d.Loc) > 0 {
				detailBuilder.WriteString(" in ")
				for i, loc := range d.Loc {
					if i != 0 {
						detailBuilder.WriteString("/")
					}
					if v, err := loc.AsValidationDetailLoc0(); err == nil {
						detailBuilder.WriteString(v)
					}
					if v, err := loc.AsValidationDetailLoc1(); err == nil {
						detailBuilder.WriteString(strconv.Itoa(v))
					}
				}
			}
			if d.Msg != "" {
				detailBuilder.WriteString(" (")
				detailBuilder.WriteString(d.Msg)
				detailBuilder.WriteString(")")
			}
		}
	}

	return detailBuilder.String()
}

func AsErrorResponse(e error) *ErrorResponse {
	if err, ok := errors.AsType[*ErrorResponse](e); ok {
		return err
	}

	return nil
}

func isErrorType(err error, code string) bool {
	if err := AsErrorResponse(err); err != nil {
		for _, error := range err.Errors {
			if error.Code == code {
				return true
			}
		}
	}

	return false
}

func IsNotFound(err error) bool {
	return isErrorType(err, "404")
}

func IsConflict(err error) bool {
	return isErrorType(err, "409")
}
