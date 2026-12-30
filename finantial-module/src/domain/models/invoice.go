package models

import (
	"fmt"
	"time"
	"uuid"

	"github.com/colibriproject-dev/colibri-sdk-go/pkg/base/types"
)

type Invoice struct {
	ID          uuid.UUID          `json:"id"`
	Account     Account            `json:"account"`
	Installment uint8              `json:"installment"`
	DueDate     time.Time          `json:"dueDate"`
	Value       float64            `json:"value"`
	CreatedAt   time.Time          `json:"createdAt"`
	PaidAt      types.NullDateTime `json:"paidAt" swaggertype:"string" format:"date-time"`
}

func (i *Invoice) Prepare() error {
	if err := i.validate(); err != nil {
		return err
	}

	i.format()
	return nil
}

func (i *Invoice) validate() error {
	if i.Account.ID == uuid.Nil() {
		return fmt.Errorf("campo %s é requerido", "conta")
	}

	if i.Installment == 0 {
		return fmt.Errorf("campo %s é requerido", "Parcela")
	}

	if i.DueDate.IsZero() {
		return fmt.Errorf("campo %s é requerido", "Data de vencimento")
	}

	if i.Value == 0.0 {
		return fmt.Errorf("campo %s é requerido", "Valor")
	}

	return nil
}

func (i *Invoice) format() {
	if i.ID == uuid.Nil() {
		i.ID = uuid.New()
	}

	if i.CreatedAt.IsZero() {
		i.CreatedAt = time.Now()
	}
}
