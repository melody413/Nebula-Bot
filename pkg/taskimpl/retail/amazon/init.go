package amazon

import (
	"nebula/pkg/infra/tasks"
)

type State string

const (
	GetHomepage       State = "get-homepage"
	GetBasket         State = "get-basket"
	AddToCart         State = "add-to-cart"
	SubmitInformation State = "submit-information"
	SubmitOrder       State = "submit-order"
	CompleteOrder     State = "complete-order"
)

func init() {
	handler, err := tasks.NewHandler(GetHomepage, tasks.HandlerMap{
		GetHomepage: handleGetHomepage,
		GetBasket:   handleGetBasket,
		AddToCart:   handleAddToCart,
	})

	if err != nil {
		panic(err)
	}

	h := tasks.Handlers{
		"normal": handler,
	}

	if err = tasks.RegisterType("amazon", h); err != nil {
		panic(err)
	}
}
