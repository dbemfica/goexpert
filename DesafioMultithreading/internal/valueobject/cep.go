package valueobject

import (
	"errors"
	"strings"
)

type CEP struct {
	value string
}

func NewCEP(value string) (CEP, error) {
	value = strings.ReplaceAll(value, "-", "")
	value = strings.TrimSpace(value)
	if len(value) != 8 {
		return CEP{}, errors.New("CEP inválido: deve conter exatamente 8 caracteres")
	}

	return CEP{value: value}, nil
}

func (c *CEP) Value() string {
	return c.value
}

func (c CEP) Formatted() string {
	if len(c.value) != 8 {
		return c.value
	}

	return c.value[:5] + "-" + c.value[5:]
}
