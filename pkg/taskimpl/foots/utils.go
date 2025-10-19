package foots

import (
	"errors"
	"fmt"
	"log"
	"nebula/pkg/infra/tasks"
	"nebula/pkg/taskutil"
	"nebula/pkg/util"
	"nebula/third_party/http"
	tls "nebula/third_party/utls"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/valyala/fasthttp"
)

func getSkuCode(ctx *staticCtx, stockResp StockResponse) string {
	for _, variantAttr := range stockResp.VariantAttributes {
		if variantAttr.Sku == ctx.Default.Sku {
			return variantAttr.Code
		}
	}

	return ""
}

func extractStyleCodes(style string, sellableUnits []SellableUnit) []SellableUnit {
	var variants []SellableUnit
	for _, sellableUnit := range sellableUnits {
		styleId := ""
		for _, attr := range sellableUnit.Attributes {
			if strings.Contains(attr.Type, "sku") {
				styleId = attr.ID
				break
			}
		}

		if style == styleId {
			variants = append(variants, sellableUnit)
		}
	}

	return variants
}

func predicate(size string, variants []taskutil.Variant) (taskutil.Variant, error) {

	trimmed := taskutil.TrimLeadingZeroes(size)
	numerical, _ := regexp.MatchString("[0-9]+", trimmed)

	for _, variant := range variants {
		if numerical {
			regex := regexp.MustCompile(fmt.Sprintf("^%s([^.]*)", trimmed))
			replacer := regexp.MustCompile(`/^[^0-9]+/`)

			fmt.Printf("Matching size: %s, Desired size: %s\n", replacer.ReplaceAllString(variant.Size, ""), trimmed)

			if regex.MatchString(taskutil.TrimLeadingZeroes(replacer.ReplaceAllString(variant.Size, ""))) {
				fmt.Printf("Matched variant size: %s\n", variant.Size)
				return variant, nil
			}
		} else {
			regex := regexp.MustCompile(fmt.Sprintf("^%s", trimmed))
			if regex.MatchString(strings.TrimSpace(variant.Size)) {
				fmt.Printf("Matched variant size: %s\n", variant.Size)
				return variant, nil
			}
		}
	}

	return taskutil.Variant{}, errors.New("no match")
}

func getFootsiteType(runningCtx *runningCtx) {
	if runningCtx.StoreUrl == nil {
		runningCtx.FootsiteType = FootsiteFTL
		return
	}
	switch runningCtx.StoreUrl.Hostname() {
	case "www.footlocker.com":
		runningCtx.FootsiteType = FootsiteFTL
	case "www.champssports.com":
		runningCtx.FootsiteType = FootsiteChamps
	case "www.kidsfootlocker.com":
		runningCtx.FootsiteType = FootsiteKFTL
	default:
		runningCtx.FootsiteType = FootsiteFTL
	}
}

func setStore(footsiteType FootsiteType, runningCtx *runningCtx) {
	switch footsiteType {
	case FootsiteFTL:
		runningCtx.StoreUrl, _ = url.Parse("https://www.footlocker.com")
	case FootsiteChamps:
		runningCtx.StoreUrl, _ = url.Parse("https://www.champssports.com")
	case FootsiteKFTL:
		runningCtx.StoreUrl, _ = url.Parse("https://www.kidsfootlocker.com")
	default:
		runningCtx.StoreUrl, _ = url.Parse("https://www.footlocker.com")
	}
}

func rotateProxy(taskCtx *tasks.Context, runningCtx *runningCtx) error {
	newDialer, err := runningCtx.getProxyDialer(taskCtx)
	if err != nil {
		return err
	}
	clientConfig := http.DefaultClientConfig.Clone()
	clientConfig.ProxyDialer = newDialer
	newTransport := http.NewTlsTransport(http.DefaultClientConfig, http.FingerprintChrome)
	runningCtx.Client.Inner().Transport = newTransport
	runningCtx.Client.Inner().Jar = newSingleJar()
	return nil
}

func configureClient(taskCtx *tasks.Context, runningCtx *runningCtx) {
	clientConfig := http.InsecureClientConfig.Clone()

	clientConfig.ClientHello = tls.HelloChrome_Auto
	clientConfig.TlsConfig.ServerName = runningCtx.StoreUrl.Hostname()

	runningCtx.Cookies = make(map[string]string)

	proxyDialer, err := runningCtx.getProxyDialer(taskCtx)
	if err == nil {
		clientConfig.ProxyDialer = proxyDialer
	}

	client := http.NewSimpleClient(taskCtx.Context, clientConfig, http.FingerprintChrome)
	runningCtx.Client = client
}

func extractCookies(headers http.Header, runningCtx *runningCtx) {
	for header := range headers {
		if strings.Contains(strings.ToLower(header), "set-cookie") {
			for _, cookie := range headers[header] {
				// Handle cookie parsing more robustly
				cookieParts := strings.Split(cookie, ";")
				if len(cookieParts) == 0 {
					continue
				}

				// Get the main cookie part (before any attributes)
				mainCookie := strings.TrimSpace(cookieParts[0])
				if mainCookie == "" {
					continue
				}

				// Split on first = only
				equalIndex := strings.Index(mainCookie, "=")
				if equalIndex == -1 {
					continue
				}

				name := strings.TrimSpace(mainCookie[:equalIndex])
				value := strings.TrimSpace(mainCookie[equalIndex+1:])

				if name != "" && value != "" {
					// Handle various session cookie names
					if name == "JSESSIONID" || name == "sessionId" || name == "fl_session" ||
						name == "session" || name == "sid" || name == "fl_sid" {
						runningCtx.SessionId = value
					}

					runningCtx.Cookies[name] = value
					log.Printf("🍪 Cookie extracted: %s=%s", name, value)
				}
			}
		}
	}
}

func makeCookies(runningCtx *runningCtx) string {
	cookieHeader := ""
	for key, value := range runningCtx.Cookies {
		cookieHeader += fmt.Sprintf("%s=%s; ", key, value)
	}

	return cookieHeader
}

func extractCsrfTokenFromHTML(html string) string {
	// Look for CSRF token in meta tags
	csrfPattern := regexp.MustCompile(`<meta[^>]*name=["']csrf-token["'][^>]*content=["']([^"']+)["']`)
	matches := csrfPattern.FindStringSubmatch(html)
	if len(matches) > 1 {
		log.Printf("🔍 Found CSRF token in meta tag: %s", matches[1])
		return matches[1]
	}

	// Look for CSRF token in script tags (multiple patterns)
	patterns := []string{
		`"csrfToken"\s*:\s*"([^"]+)"`,
		`csrfToken["']?\s*:\s*["']([^"']+)["']`,
		`window\.csrfToken\s*=\s*["']([^"']+)["']`,
		`var\s+csrfToken\s*=\s*["']([^"']+)["']`,
		`"csrf"\s*:\s*"([^"]+)"`,
		`csrf["']?\s*:\s*["']([^"']+)["']`,
		`window\.csrf\s*=\s*["']([^"']+)["']`,
		`var\s+csrf\s*=\s*["']([^"']+)["']`,
		`"token"\s*:\s*"([^"]+)"`,
		`token["']?\s*:\s*["']([^"']+)["']`,
		`window\.token\s*=\s*["']([^"']+)["']`,
		`var\s+token\s*=\s*["']([^"']+)["']`,
	}

	for i, pattern := range patterns {
		scriptPattern := regexp.MustCompile(pattern)
		matches = scriptPattern.FindStringSubmatch(html)
		if len(matches) > 1 {
			log.Printf("🔍 Found CSRF token in script (pattern %d): %s", i+1, matches[1])
			return matches[1]
		}
	}

	// Look for CSRF token in input fields
	inputPattern := regexp.MustCompile(`<input[^>]*name=["']_csrf["'][^>]*value=["']([^"']+)["']`)
	matches = inputPattern.FindStringSubmatch(html)
	if len(matches) > 1 {
		log.Printf("🔍 Found CSRF token in input field: %s", matches[1])
		return matches[1]
	}

	// Look for CSRF token in data attributes
	dataPattern := regexp.MustCompile(`data-csrf-token=["']([^"']+)["']`)
	matches = dataPattern.FindStringSubmatch(html)
	if len(matches) > 1 {
		log.Printf("🔍 Found CSRF token in data attribute: %s", matches[1])
		return matches[1]
	}

	// Look for any token-like patterns in the HTML
	tokenPatterns := []string{
		`"token"\s*:\s*"([a-zA-Z0-9_-]{20,})"`,
		`token["']?\s*:\s*["']([a-zA-Z0-9_-]{20,})["']`,
		`"auth"\s*:\s*"([a-zA-Z0-9_-]{20,})"`,
		`auth["']?\s*:\s*["']([a-zA-Z0-9_-]{20,})["']`,
	}

	for i, pattern := range tokenPatterns {
		tokenPattern := regexp.MustCompile(pattern)
		matches = tokenPattern.FindStringSubmatch(html)
		if len(matches) > 1 {
			log.Printf("🔍 Found potential token (pattern %d): %s", i+1, matches[1])
			return matches[1]
		}
	}

	log.Printf("⚠️ No CSRF token found in HTML")
	return ""
}

func handleQueue(taskCtx *tasks.Context, state State) State {
	taskCtx.SendStatusColored("In queue", util.ColorWarning)
	time.Sleep(5 * time.Second)
	return state
}

func extractProductInfo(html string, runningCtx *runningCtx) {
	log.Printf("🔍 Starting product info extraction from HTML (length: %d)", len(html))

	// Debug: Show a sample of the HTML to see what we're working with
	if len(html) > 1000 {
		log.Printf("🔍 HTML sample (first 1000 chars): %s", html[:1000])
	} else {
		log.Printf("🔍 Full HTML: %s", html)
	}

	// Extract product name
	namePatterns := []string{
		`<title[^>]*>([^<]+)</title>`,
		`<h1[^>]*class="[^"]*product-title[^"]*"[^>]*>([^<]+)</h1>`,
		`<h1[^>]*class="[^"]*title[^"]*"[^>]*>([^<]+)</h1>`,
		`"productName"\s*:\s*"([^"]+)"`,
		`"name"\s*:\s*"([^"]+)"`,
		`<meta[^>]*property="og:title"[^>]*content="([^"]+)"`,
	}

	for _, pattern := range namePatterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(html)
		if len(matches) > 1 {
			productName := strings.TrimSpace(matches[1])
			if productName != "" && !strings.Contains(strings.ToLower(productName), "foot locker") &&
				!strings.Contains(strings.ToLower(productName), "champs") &&
				!strings.Contains(strings.ToLower(productName), "kids foot locker") {
				runningCtx.ProductName = productName
				log.Printf("📦 Extracted product name: %s", productName)
				break
			}
		}
	}

	// Extract product image
	imagePatterns := []string{
		`<meta[^>]*property="og:image"[^>]*content="([^"]+)"`,
		`<img[^>]*class="[^"]*product-image[^"]*"[^>]*src="([^"]+)"`,
		`<img[^>]*class="[^"]*main-image[^"]*"[^>]*src="([^"]+)"`,
		`"imageUrl"\s*:\s*"([^"]+)"`,
		`"image"\s*:\s*"([^"]+)"`,
		`"productImage"\s*:\s*"([^"]+)"`,
	}

	for _, pattern := range imagePatterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(html)
		if len(matches) > 1 {
			imageUrl := strings.TrimSpace(matches[1])
			if imageUrl != "" && (strings.HasPrefix(imageUrl, "http") || strings.HasPrefix(imageUrl, "//")) {
				// Ensure full URL
				if strings.HasPrefix(imageUrl, "//") {
					imageUrl = "https:" + imageUrl
				}
				runningCtx.ProductImage = imageUrl
				log.Printf("🖼️ Extracted product image: %s", imageUrl)
				break
			}
		}
	}

	// Extract product price with more specific patterns
	pricePatterns := []string{
		// JSON patterns
		`"price"\s*:\s*"?([0-9]+\.?[0-9]*)"?`,
		`"currentPrice"\s*:\s*"?([0-9]+\.?[0-9]*)"?`,
		`"salePrice"\s*:\s*"?([0-9]+\.?[0-9]*)"?`,
		`"amount"\s*:\s*"?([0-9]+\.?[0-9]*)"?`,
		`"value"\s*:\s*"?([0-9]+\.?[0-9]*)"?`,
		// HTML patterns
		`<span[^>]*class="[^"]*price[^"]*"[^>]*>([^<]+)</span>`,
		`<span[^>]*class="[^"]*current-price[^"]*"[^>]*>([^<]+)</span>`,
		`<span[^>]*class="[^"]*sale-price[^"]*"[^>]*>([^<]+)</span>`,
		`<span[^>]*class="[^"]*amount[^"]*"[^>]*>([^<]+)</span>`,
		`<div[^>]*class="[^"]*price[^"]*"[^>]*>([^<]+)</div>`,
		`<div[^>]*class="[^"]*current-price[^"]*"[^>]*>([^<]+)</div>`,
		// Data attribute patterns
		`data-price="([0-9]+\.?[0-9]*)"`,
		`data-amount="([0-9]+\.?[0-9]*)"`,
		// Meta tag patterns
		`<meta[^>]*property="product:price:amount"[^>]*content="([0-9]+\.?[0-9]*)"`,
		`<meta[^>]*property="og:price:amount"[^>]*content="([0-9]+\.?[0-9]*)"`,
	}

	log.Printf("🔍 Searching for price in HTML...")
	for i, pattern := range pricePatterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(html)
		if len(matches) > 1 {
			priceStr := strings.TrimSpace(matches[1])
			log.Printf("🔍 Found potential price (pattern %d): %s", i+1, priceStr)

			// Remove currency symbols and convert to cents
			priceStr = strings.ReplaceAll(priceStr, "$", "")
			priceStr = strings.ReplaceAll(priceStr, ",", "")
			priceStr = strings.ReplaceAll(priceStr, "USD", "")
			priceStr = strings.ReplaceAll(priceStr, "US", "")
			priceStr = strings.TrimSpace(priceStr)

			if price, err := strconv.ParseFloat(priceStr, 64); err == nil && price > 0 {
				runningCtx.ProductPrice = int64(price * 100) // Convert to cents
				log.Printf("💰 Extracted product price: $%.2f (pattern %d)", price, i+1)
				break
			} else {
				log.Printf("⚠️ Could not parse price '%s' as float: %v", priceStr, err)
			}
		}
	}

	if runningCtx.ProductName == "" {
		runningCtx.ProductName = "Foot Locker Product"
		log.Printf("⚠️ Could not extract product name, using default")
	}

	if runningCtx.ProductImage == "" {
		log.Printf("⚠️ Could not extract product image")
	}

	log.Printf("💰 Final product price after extraction: $%.2f", float64(runningCtx.ProductPrice)/100.0)

	if runningCtx.ProductPrice == 0 {
		runningCtx.ProductPrice = 10000 // Default $100.00
		log.Printf("⚠️ Could not extract product price, using default $100.00")
	} else {
		log.Printf("✅ Successfully extracted product price: $%.2f", float64(runningCtx.ProductPrice)/100.0)
	}
}

func extractPriceFromStockAPI(stockData map[string]interface{}, runningCtx *runningCtx) {
	log.Printf("🔍 Extracting price from stock API data...")

	// Common price field names in JSON responses
	priceFields := []string{
		"price", "currentPrice", "salePrice", "amount", "value", "cost",
		"retailPrice", "msrp", "listPrice", "originalPrice",
	}

	// Try to find price in the JSON data
	for _, field := range priceFields {
		if price, ok := stockData[field]; ok {
			log.Printf("🔍 Found price field '%s': %v", field, price)

			// Handle different price formats
			switch v := price.(type) {
			case float64:
				if v > 0 {
					runningCtx.ProductPrice = int64(v * 100) // Convert to cents
					log.Printf("💰 Extracted price from API: $%.2f", v)
					return
				}
			case string:
				// Try to parse string price
				priceStr := strings.ReplaceAll(v, "$", "")
				priceStr = strings.ReplaceAll(priceStr, ",", "")
				if price, err := strconv.ParseFloat(priceStr, 64); err == nil && price > 0 {
					runningCtx.ProductPrice = int64(price * 100) // Convert to cents
					log.Printf("💰 Extracted price from API: $%.2f", price)
					return
				}
			case map[string]interface{}:
				// Handle nested price objects
				if amount, ok := v["amount"].(float64); ok && amount > 0 {
					runningCtx.ProductPrice = int64(amount * 100)
					log.Printf("💰 Extracted price from nested API: $%.2f", amount)
					return
				}
			}
		}
	}

	// Try to find price in nested objects
	if product, ok := stockData["product"].(map[string]interface{}); ok {
		for _, field := range priceFields {
			if price, ok := product[field]; ok {
				log.Printf("🔍 Found price field '%s' in product: %v", field, price)

				switch v := price.(type) {
				case float64:
					if v > 0 {
						runningCtx.ProductPrice = int64(v * 100)
						log.Printf("💰 Extracted price from product API: $%.2f", v)
						return
					}
				case string:
					priceStr := strings.ReplaceAll(v, "$", "")
					priceStr = strings.ReplaceAll(priceStr, ",", "")
					if price, err := strconv.ParseFloat(priceStr, 64); err == nil && price > 0 {
						runningCtx.ProductPrice = int64(price * 100)
						log.Printf("💰 Extracted price from product API: $%.2f", price)
						return
					}
				}
			}
		}
	}

	log.Printf("⚠️ Could not extract price from stock API data")
}

// extractPriceFromStockResponse extracts price from the new StockResponse structure
func extractPriceFromStockResponse(stockResponse *StockResponse, runningCtx *runningCtx) {
	log.Printf("🔍 Extracting price from stock response...")

	// Look for the first available unit with a valid price
	for _, unit := range stockResponse.SellableUnits {
		if unit.Inventory.InventoryAvailable || unit.Inventory.StoreInventoryAvailable {
			log.Printf("🔍 Found available unit with price: %s", unit.ID)
			log.Printf("   - Sale Price: $%.2f", unit.Price.SalePrice)
			log.Printf("   - List Price: $%.2f", unit.Price.ListPrice)

			if unit.Price.SalePrice > 0 {
				runningCtx.ProductPrice = int64(unit.Price.SalePrice * 100) // Convert to cents
				log.Printf("💰 Extracted price from stock response: $%.2f", unit.Price.SalePrice)
				return
			} else if unit.Price.ListPrice > 0 {
				runningCtx.ProductPrice = int64(unit.Price.ListPrice * 100) // Convert to cents
				log.Printf("💰 Extracted price from stock response: $%.2f", unit.Price.ListPrice)
				return
			}
		}
	}

	log.Printf("⚠️ Could not extract price from stock response")
}

// isValidShoeSize checks if a string represents a valid shoe size
func isValidShoeSize(size string) bool {
	// Remove any non-numeric characters except decimal point
	cleanSize := strings.ReplaceAll(size, " ", "")
	cleanSize = strings.ReplaceAll(cleanSize, "US", "")
	cleanSize = strings.ReplaceAll(cleanSize, "M", "")
	cleanSize = strings.ReplaceAll(cleanSize, "W", "")

	// Try to parse as float
	if sizeNum, err := strconv.ParseFloat(cleanSize, 64); err == nil {
		// Check if it's in a reasonable shoe size range (1-20)
		return sizeNum >= 1.0 && sizeNum <= 20.0
	}

	// If it's not a valid number, it's not a shoe size
	return false
}

// truncateString truncates a string to a maximum length and adds "..." if truncated
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// ProductData represents extracted product information for add-to-cart
type ProductData struct {
	ProductID   string
	SupplierSKU string
	StyleID     string
	ColorID     string
	SizeID      string
	Price       string
	Quantity    string
}

// extractProductDataFromHTML extracts product data needed for add-to-cart
func extractProductDataFromHTML(html, sku, size string) ProductData {
	data := ProductData{
		ProductID:   sku,
		SupplierSKU: sku,
		SizeID:      size, // Use the passed size parameter instead of extracting from HTML
		Quantity:    "1",
	}

	log.Printf("🔍 Cleaning HTML for data extraction...")
	html = strings.ReplaceAll(html, "\\u002F", "/")
	html = strings.ReplaceAll(html, "\\u0026", "&")
	html = strings.ReplaceAll(html, "\\u0027", "'")
	html = strings.ReplaceAll(html, "\\u0022", "\"")
	html = strings.ReplaceAll(html, "\\u003C", "<")
	html = strings.ReplaceAll(html, "\\u003E", ">")

	// Extract Product ID
	productIDPatterns := []string{
		`"productId":"([^"]+)"`,
		`"id":"([^"]+)"`,
		`productId=([^&]+)`,
	}

	for i, pattern := range productIDPatterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(html)
		if len(matches) > 1 {
			data.ProductID = matches[1]
			log.Printf("✅ Extracted Product ID (pattern %d): %s", i+1, data.ProductID)
			break
		}
	}

	// Extract Supplier SKU
	supplierSKUPatterns := []string{
		`"sku":"([^"]+)"`,
		`"supplierSku":"([^"]+)"`,
		`sku=([^&]+)`,
	}

	for i, pattern := range supplierSKUPatterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(html)
		if len(matches) > 1 {
			data.SupplierSKU = matches[1]
			log.Printf("✅ Extracted Supplier SKU (pattern %d): %s", i+1, data.SupplierSKU)
			break
		}
	}

	// Extract Style ID
	styleIDPatterns := []string{
		`"styleId":"([^"]+)"`,
		`"style":"([^"]+)"`,
		`styleId=([^&]+)`,
	}

	for i, pattern := range styleIDPatterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(html)
		if len(matches) > 1 {
			data.StyleID = matches[1]
			log.Printf("✅ Extracted Style ID (pattern %d): %s", i+1, data.StyleID)
			break
		}
	}

	// Extract Color ID
	colorIDPatterns := []string{
		`"colorId":"([^"]+)"`,
		`"color":"([^"]+)"`,
		`colorId=([^&]+)`,
	}

	for i, pattern := range colorIDPatterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(html)
		if len(matches) > 1 {
			data.ColorID = matches[1]
			log.Printf("✅ Extracted Color ID (pattern %d): %s", i+1, data.ColorID)
			break
		}
	}

	// Extract Price
	pricePatterns := []string{
		`"price":"([^"]+)"`,
		`"salePrice":"([^"]+)"`,
		`"listPrice":"([^"]+)"`,
		`price=([^&]+)`,
	}

	for i, pattern := range pricePatterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(html)
		if len(matches) > 1 {
			data.Price = matches[1]
			log.Printf("✅ Extracted Price (pattern %d): %s", i+1, data.Price)
			break
		}
	}

	log.Printf("🔍 Final extracted data: %+v", data)
	return data
}

func extractFormActionFromHTML(html string) string {
	// Look for the actual add-to-cart form with more specific patterns
	formActionPatterns := []*regexp.Regexp{
		regexp.MustCompile(`<form[^>]*action="([^"]*cart[^"]*)"[^>]*>`),
		regexp.MustCompile(`<form[^>]*action="([^"]*add[^"]*)"[^>]*>`),
		regexp.MustCompile(`<form[^>]*action="([^"]*)"[^>]*>`),
	}

	var formAction string
	for _, pattern := range formActionPatterns {
		formMatches := pattern.FindStringSubmatch(html)
		if len(formMatches) > 1 {
			formAction = formMatches[1]
			log.Printf("🔍 Found form action: %s", formAction)
			break
		}
	}

	// If no form action found or it's not cart-related, use default
	if formAction == "" || (!strings.Contains(formAction, "cart") && !strings.Contains(formAction, "add")) {
		formAction = "/cart/add"
		log.Printf("🔍 Using default form action: %s", formAction)
	}

	return formAction
}

func tryAddToCartBrowser(runningCtx *runningCtx, staticCtx *staticCtx, sku, size string, productData ProductData) bool {
	log.Printf("🔍 Trying browser simulation add-to-cart")

	// Step 1: Visit the product page to get the actual form action
	log.Printf("🔍 Step 1: Visiting product page: %s/product/~/%s.html", staticCtx.Default.Store.Url, sku)
	productResp, err := runningCtx.Client.Builder(fmt.Sprintf("%s/product/~/%s.html", staticCtx.Default.Store.Url, sku)).
		Method(fasthttp.MethodGet).
		Header("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8").
		Header("accept-encoding", "gzip, deflate, br").
		Header("accept-language", "en-US,en;q=0.9").
		Header("cache-control", "no-cache").
		Header("cookie", makeCookies(runningCtx)).
		Header("sec-fetch-site", "same-origin").
		Header("sec-fetch-mode", "navigate").
		Header("sec-fetch-dest", "document").
		Header("upgrade-insecure-requests", "1").
		Header("user-agent", siteMap[runningCtx.FootsiteType].UserAgent).
		Header("host", runningCtx.StoreUrl.Hostname()).
		Header("x-host", runningCtx.StoreUrl.Hostname()).
		Header("fastly-ff", "!!cache-bwi5152-BWI").
		Header("spoof-authority", fmt.Sprintf(":%s", runningCtx.StoreUrl.Hostname())).
		Header("sec-ch-ua", `"Chromium";v="112", "Google Chrome";v="112", "Not:A-Brand";v="99"`).
		Header("sec-ch-ua-mobile", "?0").
		Header("sec-ch-ua-platform", `"Windows"`).
		Header("dnt", "1").
		SendAndClose()

	if err != nil {
		log.Printf("❌ Error visiting product page for browser simulation: %v", err)
		return false
	}

	if productResp.StatusCode != 200 {
		log.Printf("❌ Product page failed with status: %d", productResp.StatusCode)
		return false
	}

	// Step 2: Extract the actual form action from the product page
	productBody := productResp.StringBody()
	formAction := extractFormActionFromHTML(productBody)

	if formAction == "" {
		log.Printf("🔍 Found form action: %s", formAction)
		formAction = "/cart/add" // Default fallback
		log.Printf("🔍 Using default form action: %s", formAction)
	}

	// Step 3: Submit the form with the extracted data
	log.Printf("🔍 Step 3: Submitting form to: %s%s", staticCtx.Default.Store.Url, formAction)

	// Build form data
	formData := fmt.Sprintf("productId=%s&sku=%s&size=%s&quantity=%d&styleId=%s&colorId=%s&price=%s&_csrf=%s",
		productData.ProductID,
		productData.SupplierSKU,
		productData.SizeID,
		productData.Quantity,
		url.QueryEscape(productData.StyleID),
		url.QueryEscape(productData.ColorID),
		productData.Price,
		runningCtx.CsrfToken)

	log.Printf("🔍 Form data: %s", formData)

	addToCartResp, err := runningCtx.Client.Builder(fmt.Sprintf("%s%s", staticCtx.Default.Store.Url, formAction)).
		Method(fasthttp.MethodPost).
		Header("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8").
		Header("accept-encoding", "gzip, deflate, br").
		Header("accept-language", "en-US,en;q=0.9").
		Header("cache-control", "no-cache").
		Header("cookie", makeCookies(runningCtx)).
		Header("content-type", "application/x-www-form-urlencoded").
		Header("origin", staticCtx.Default.Store.Url).
		Header("referer", fmt.Sprintf("%s/product/~/%s.html", staticCtx.Default.Store.Url, sku)).
		Header("sec-fetch-site", "same-origin").
		Header("sec-fetch-mode", "navigate").
		Header("sec-fetch-dest", "document").
		Header("upgrade-insecure-requests", "1").
		Header("user-agent", siteMap[runningCtx.FootsiteType].UserAgent).
		Header("host", runningCtx.StoreUrl.Hostname()).
		Header("x-host", runningCtx.StoreUrl.Hostname()).
		Header("fastly-ff", "!!cache-bwi5152-BWI").
		Header("spoof-authority", fmt.Sprintf(":%s", runningCtx.StoreUrl.Hostname())).
		Header("sec-ch-ua", `"Chromium";v="112", "Google Chrome";v="112", "Not:A-Brand";v="99"`).
		Header("sec-ch-ua-mobile", "?0").
		Header("sec-ch-ua-platform", `"Windows"`).
		Header("dnt", "1").
		Body([]byte(formData)).
		SendAndClose()

	if err != nil {
		log.Printf("❌ Browser simulation add-to-cart failed: %v", err)
		return false
	}

	log.Printf("📦 Browser simulation response status: %d", addToCartResp.StatusCode)
	log.Printf("📦 Browser simulation response body length: %d", len(addToCartResp.StringBody()))

	// Extract any new cookies from add-to-cart response
	extractCookies(addToCartResp.Header, runningCtx)
	log.Printf("🍪 Updated cookies after browser simulation: %v", runningCtx.Cookies)

	// Check if the add-to-cart was successful
	if addToCartResp.StatusCode == 200 || addToCartResp.StatusCode == 302 {
		log.Printf("✅ Browser simulation add-to-cart successful")
		return true
	} else {
		log.Printf("❌ Browser simulation add-to-cart failed: status=%d, err=%v", addToCartResp.StatusCode, err)
		return false
	}
}

func verifyCartContents(runningCtx *runningCtx, staticCtx *staticCtx) bool {
	log.Printf("🔍 Verifying cart contents...")

	cartResp, err := runningCtx.Client.Builder(fmt.Sprintf("%s/cart", staticCtx.Default.Store.Url)).
		Method(fasthttp.MethodGet).
		Header("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8").
		Header("accept-encoding", "gzip, deflate, br").
		Header("accept-language", "en-US,en;q=0.9").
		Header("cache-control", "no-cache").
		Header("cookie", makeCookies(runningCtx)).
		Header("sec-fetch-site", "same-origin").
		Header("sec-fetch-mode", "navigate").
		Header("sec-fetch-dest", "document").
		Header("upgrade-insecure-requests", "1").
		Header("user-agent", siteMap[runningCtx.FootsiteType].UserAgent).
		Header("host", runningCtx.StoreUrl.Hostname()).
		Header("x-host", runningCtx.StoreUrl.Hostname()).
		Header("fastly-ff", "!!cache-bwi5152-BWI").
		Header("spoof-authority", fmt.Sprintf(":%s", runningCtx.StoreUrl.Hostname())).
		Header("sec-ch-ua", `"Chromium";v="112", "Google Chrome";v="112", "Not:A-Brand";v="99"`).
		Header("sec-ch-ua-mobile", "?0").
		Header("sec-ch-ua-platform", `"Windows"`).
		Header("dnt", "1").
		SendAndClose()

	if err != nil {
		log.Printf("❌ Error verifying cart contents: %v", err)
		return false
	}

	if cartResp.StatusCode == 200 {
		cartBody := cartResp.StringBody()

		// Check for cart indicators
		cartIndicators := []string{
			"cart",
			"bag",
			"item",
			"product",
			"checkout",
		}

		for _, indicator := range cartIndicators {
			if strings.Contains(strings.ToLower(cartBody), indicator) {
				log.Printf("✅ Found cart indicator: %s", indicator)
				return true
			}
		}

		log.Printf("❌ No cart indicators found in response")
		return false
	} else {
		log.Printf("❌ Cart verification failed with status: %d", cartResp.StatusCode)
		return false
	}
}

// extractKasadaCookies extracts Kasada cookies from response headers
func extractKasadaCookies(headers http.Header, runningCtx *runningCtx) {
	// Debug: Log all available headers
	log.Printf("🔍 Available headers for Kasada extraction:")
	for header := range headers {
		log.Printf("   - %s: %v", header, headers[header])
	}

	// Look for Kasada cookies in response headers (not Set-Cookie)

	// Extract x-kpsdk-ct header (Kasada challenge token)
	if ctHeader := headers.Get("x-kpsdk-ct"); ctHeader != "" {
		runningCtx.KasadaCT = ctHeader
		log.Printf("✅ Extracted Kasada CT from header: %s", runningCtx.KasadaCT)
	} else {
		log.Printf("⚠️ x-kpsdk-ct header not found")
	}

	// Extract x-kpsdk-r header (Kasada response)
	if rHeader := headers.Get("x-kpsdk-r"); rHeader != "" {
		runningCtx.KasadaCD = rHeader
		log.Printf("✅ Extracted Kasada R from header: %s", runningCtx.KasadaCD)
	} else {
		log.Printf("⚠️ x-kpsdk-r header not found")
	}

	// Extract x-kpsdk-c header (Kasada client)
	if cHeader := headers.Get("x-kpsdk-c"); cHeader != "" {
		runningCtx.KasadaAK = cHeader
		log.Printf("✅ Extracted Kasada C from header: %s", runningCtx.KasadaAK)
	} else {
		log.Printf("⚠️ x-kpsdk-c header not found")
	}

	// Also check for ak_bmsc cookies in Set-Cookie headers
	for header := range headers {
		if strings.Contains(strings.ToLower(header), "set-cookie") {
			for _, cookie := range headers[header] {
				cookieStr := string(cookie)

				// Extract ak_bmsc cookie (Kasada bot management)
				if strings.Contains(cookieStr, "ak_bmsc=") {
					akMatch := regexp.MustCompile(`ak_bmsc=([^;]+)`).FindStringSubmatch(cookieStr)
					if len(akMatch) > 1 {
						runningCtx.KasadaAK = akMatch[1]
						log.Printf("✅ Extracted Kasada AK from cookie: %s", runningCtx.KasadaAK)
					}
				}
			}
		}
	}
}

// makeKasadaCookies creates a cookie string with Kasada cookies
func makeKasadaCookies(runningCtx *runningCtx) string {
	cookies := makeCookies(runningCtx)

	// Add Kasada cookies if available
	if runningCtx.KasadaCT != "" {
		cookies += fmt.Sprintf("; ct=%s", runningCtx.KasadaCT)
	}
	if runningCtx.KasadaCD != "" {
		cookies += fmt.Sprintf("; cd=%s", runningCtx.KasadaCD)
	}
	if runningCtx.KasadaAK != "" {
		cookies += fmt.Sprintf("; ak_bmsc=%s", runningCtx.KasadaAK)
	}

	return cookies
}
