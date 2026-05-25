package entity

import "errors"

// Order representa a nossa entidade principal de negócio
type Order struct {
	ID         string
	Price      float64
	Tax        float64
	FinalPrice float64
}

// NewOrder é a função construtora que garante que a entidade nasça válida
func NewOrder(id string, price float64, tax float64) (*Order, error) {
	order := &Order{
		ID:    id,
		Price: price,
		Tax:   tax,
	}

	err := order.IsValid()
	if err != nil {
		return nil, err
	}

	order.CalculateFinalPrice()

	return order, nil
}

// IsValid centraliza as regras de validação da entidade
func (o *Order) IsValid() error {
	if o.ID == "" {
		return errors.New("id is required")
	}
	if o.Price <= 0 {
		return errors.New("price must be greater than zero")
	}
	if o.Tax <= 0 {
		return errors.New("invalid tax")
	}
	return nil
}

// CalculateFinalPrice aplica a regra de negócio do preço final
func (o *Order) CalculateFinalPrice() {
	o.FinalPrice = o.Price + o.Tax
}
