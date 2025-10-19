package foots

type SessionResponse struct {
	Data SessionData `json:"data"`
}

type SessionData struct {
	CsrfToken string `json:"csrfToken"`
}

type Session struct {
	UserAgent string `json:"userAgent"`
	Cookies   string `json:"cookies"`
}

type StockResponse struct {
	Name              string         `json:"name"`
	SellableUnits     []SellableUnit `json:"sellableUnits"`
	VariantAttributes []struct {
		Code          string `json:"code"`
		Sku           string `json:"sku"`
		SkuLaunchDate string `json:"skuLaunchDate,omitempty"`
	} `json:"variantAttributes"`
}

type SellableUnit struct {
	ID              string                  `json:"id"`
	SizeID          *string                 `json:"sizeId"`
	ProductWebKey   string                  `json:"productWebKey"`
	StyleDocumentID string                  `json:"styleDocumentId"`
	ModelDocumentID string                  `json:"modelDocumentId"`
	CompanyNumber   string                  `json:"companyNumber"`
	Banner          string                  `json:"banner"`
	LanguageIsoCode string                  `json:"languageIsoCode"`
	Active          bool                    `json:"active"`
	ProductNumber   string                  `json:"productNumber"`
	Size            string                  `json:"size"`
	StrippedSize    string                  `json:"strippedSize"`
	SizeVariants    *string                 `json:"sizeVariants"`
	DualSize        string                  `json:"dualSize"`
	UPC             string                  `json:"upc"`
	StoreUPC        string                  `json:"storeUpc"`
	StoreSKU        string                  `json:"storeSku"`
	Price           PriceInfo               `json:"price"`
	PriceNet        *string                 `json:"priceNet"`
	Inventory       InventoryInfo           `json:"inventory"`
	Attributes      []SellableUnitAttribute `json:"attributes,omitempty"`
	Code            string                  `json:"code,omitempty"`
}

type PriceInfo struct {
	CurrencyIso                  *string `json:"currencyIso"`
	ListPrice                    float64 `json:"listPrice"`
	SalePrice                    float64 `json:"salePrice"`
	VendorShippingPrice          float64 `json:"vendorShippingPrice"`
	FormattedListPrice           string  `json:"formattedListPrice"`
	FormattedSalePrice           string  `json:"formattedSalePrice"`
	FormattedVendorShippingPrice string  `json:"formattedVendorShippingPrice"`
	PriceRange                   string  `json:"priceRange"`
	TopSalesAmount               *string `json:"topSalesAmount"`
	TaxClassificationCode        *string `json:"taxClassificationCode"`
}

type InventoryInfo struct {
	InventoryAvailable          bool     `json:"inventoryAvailable"`
	StoreInventoryAvailable     bool     `json:"storeInventoryAvailable"`
	WarehouseInventoryAvailable bool     `json:"warehouseInventoryAvailable"`
	DropshipInventoryAvailable  bool     `json:"dropshipInventoryAvailable"`
	InventoryAvailableLocations []string `json:"inventoryAvailableLocations"`
	PreSell                     bool     `json:"preSell"`
	BackOrder                   bool     `json:"backOrder"`
	PurchaseOrderDate           *string  `json:"purchaseOrderDate"`
}

type SellableUnitAttribute struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

type AddToCartResponse struct {
	Code       string `json:"code"`
	Guid       string `json:"guid"`
	TotalPrice struct {
		FormattedValue string  `json:"formattedValue"`
		Value          float64 `json:"value"`
	} `json:"totalPrice"`
}

type SuccessfulCheckout struct {
	Order struct {
		Code       string `json:"code"`
		TotalPrice struct {
			Value          float64 `json:"value"`
			FormattedValue string  `json:"formattedValue"`
		} `json:"totalPrice"`
	} `json:"order"`
}

type FailedCheckout struct {
	Errors []struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    int    `json:"code"`
	} `json:"errors"`
}
