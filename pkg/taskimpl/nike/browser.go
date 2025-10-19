package nike

import (
	// "fmt"
	"log"
	"nebula/pkg/infra/tasks"

	stealth "github.com/jonfriesen/playwright-go-stealth"
	"github.com/playwright-community/playwright-go"
)

func browserGetHomepage(taskCtx *tasks.Context, staticCtx *staticCtx, runningCtx *runningCtx) (State, error) {

	// Initialize Playwright
	taskCtx.SendStatus("Getting Product Data")
	runningCtx.ProductId = staticCtx.Default.Sku
	pw, _ := playwright.Run()
	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless:       playwright.Bool(false),                                                            // Set to true for headless browsing
		ExecutablePath: playwright.String("/Applications/Brave Browser.app/Contents/MacOS/Brave Browser"), // Path to the browser executable
	})
	if err != nil {
		log.Fatalf("could not launch browser: %v", err)
	}

	// Opens browser
	taskCtx.SendStatus("Launching Browser")
	page, err := browser.NewPage()
	if err != nil {
		log.Fatalf("could not create new page: %v", err)
	}

	// Inject stealth script
	err = stealth.Inject(page)
	if err != nil {
		log.Fatalf("could not inject stealth script: %v", err)
	}

	// Navigate to the homepage

	taskCtx.SendStatus("Loading Home page")
	_, err = page.Goto("https://www.nike.com", playwright.PageGotoOptions{
		// WaitUntil: playwright.WaitUntilStateNetworkidle,
	})
	if err != nil {
		log.Fatalf("could not navigate to home page: %v", err)
	}

	// Navigate to the product page
	taskCtx.SendStatus("Loading product page")
	_, err = page.Goto(runningCtx.ProductId, playwright.PageGotoOptions{
		// WaitUntil: playwright.WaitUntilStateNetworkidle,
	})
	if err != nil {
		log.Fatalf("could not navigate to product page: %v", err)
	}

	log.Println("Proxy Used:", runningCtx.ProxyData)

	sizeLocator := page.Locator(`#size-selector > fieldset > div.d-sm-flx.flx-dir-sm-c.flx-dir-lg-cr > div > div:nth-child(3) > label`)

	_, err = page.Evaluate(`window.scrollTo(0, document.body.scrollHeight)`)
	if err != nil {
		log.Fatalf("scrollIntoViewIfNeeded failed: %v", err)
	}

	if err := sizeLocator.Click(); err != nil {
		log.Fatalf("could not click size option: %v", err)
	}

	// Adding to cart
	taskCtx.SendStatus("Adding to cart")
	AddToCartButton := page.Locator(`#__next > main > div.nds-grid.pdp-grid.css-qqclnk.ehf3nt20 > div.grid-item.price.pl6-lg.z1.css-1jk6ulu.nds-grid-item > div.add-to-bag.mb8-sm > div:nth-child(1) > button`)
	if err := AddToCartButton.Click(); err != nil {
		log.Fatalf("could not click add to cart button: %v", err)
	}

	ViewBagButton := page.Locator(`#error-message-container > div`)
	if err := ViewBagButton.Click(); err != nil {
		log.Fatalf("could not click view bag button: %v", err)
	}

	OkButton := page.Locator(`#error-message-container > div`)
	if err := OkButton.Click(); err != nil {
		log.Fatalf("could not click ok button: %v", err)
	}

	// // Inputs email
	// TypeEmail := page.Locator(`#username`)
	// if err := TypeEmail.Fill(fmt.Sprintf("%s", runningCtx.ProfileData.Payment.Email)); err != nil {
	// 	log.Fatalf("could not fill email field: %v", err)
	// }
	// TypeEmail.Press("Enter")

	// // Listen for the response event
	// page.On("response", func(response playwright.Response) {
	// 	fmt.Printf("Response status code: %d, URL: %s\n", response.Status(), response.URL())
	// })

	return GetProductPage, nil
}
