package bestbuy

import (
	"nebula/pkg/infra/tasks"
)

type State string

const (
	GetHomepage       State = "get-homepage"
	GetBasket         State = "get-basket"
	AddToCart         State = "add-to-cart"
	GetCheckout       State = "get-checkout"
	SubmitInformation State = "submit-information"
	SubmitOrder       State = "submit-order"
	CompleteOrder     State = "complete-order"
)

func init() {
	handler, err := tasks.NewHandler(GetHomepage, tasks.HandlerMap{
		GetHomepage: handleGetHomepage,
		GetBasket:   handleGetBasket,
		AddToCart:   handleAddToCart,
		GetCheckout: handleGetCheckout,
	})

	if err != nil {
		panic(err)
	}

	h := tasks.Handlers{
		"normal": handler,
	}

	if err = tasks.RegisterType("bestbuy", h); err != nil {
		panic(err)
	}
}
