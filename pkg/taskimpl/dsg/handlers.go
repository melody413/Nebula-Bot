package dsg

import (
	// "context"
	// "errors"
	"fmt"
	"log"
	"math"
	"net/url"
	"strings"

	// "math/rand"
	"nebula/pkg/infra/tasks"
	// "nebula/pkg/integrations/autosolve"
	// "nebula/pkg/taskutil"
	"nebula/pkg/util"
	// "nebula/third_party/adyen2"
	"nebula/third_party/http"
	"time"
)

func resetContext(staticCtx *staticCtx, runningCtx *runningCtx) {
	runningCtx.UserAgent = getUserAgent()
	runningCtx.Authorization = "null"
	runningCtx.BasketId = ""
	runningCtx.Size = ""
	runningCtx.Sku = ""
	runningCtx.PixelScript = ""
	runningCtx.PixelValue = ""
	runningCtx.PixelHash = ""
	runningCtx.PixelPayload = ""

	runningCtx.ProductId = staticCtx.Default.Sku
	// runningCtx.Referer = fmt.Sprintf("https://www.yeezysupply.com/product/%s", runningCtx.ProductId)
	runningCtx.IsFirstBasket = true
	runningCtx.FirewallRetries = 0
	runningCtx.AbckRetries = 0

	// Set the correct Dick's Sporting Goods store URL
	runningCtx.StoreUrl, _ = url.Parse("https://www.dickssportinggoods.com")
}

func resetRetries(runningCtx *runningCtx) {
	runningCtx.FirewallRetries = 0
	runningCtx.AbckRetries = 0
}

func handleGetHomepage(taskCtx *tasks.Context, staticCtx *staticCtx, runningCtx *runningCtx) (State, error) {
	taskCtx.SendStatus("Getting Product")

	runningCtx.ProductId = staticCtx.Default.Sku

	// Check if the SKU already contains the full URL
	var productUrl string
	if strings.HasPrefix(runningCtx.ProductId, "http") {
		productUrl = runningCtx.ProductId
		log.Printf("🔍 Using full URL from SKU: %s", productUrl)
	} else {
		// Build the correct Dick's Sporting Goods product URL
		productUrl = fmt.Sprintf("https://www.dickssportinggoods.com/p/%s", runningCtx.ProductId)
		log.Printf("🔍 Built product URL: %s", productUrl)
	}

	resp, err := runningCtx.Client.Builder(productUrl).
		Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
		Header("sec-ch-ua-mobile", "?0").
		Header("sec-ch-ua-platform", "\"Windows\"").
		Header("dnt", "1").
		Header("upgrade-insecure-requests", "1").
		Header("user-agent", runningCtx.UserAgent).
		Header("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9").
		Header("sec-fetch-site", "none").
		Header("sec-fetch-mode", "navigate").
		Header("sec-fetch-user", "?1").
		Header("sec-fetch-dest", "document").
		Header("accept-encoding", "gzip, deflate, br, zstd").
		Header("accept-language", "en-US,en;q=0.9").
		Header("cache-control", "no-cache").
		Header("pragma", "no-cache").
		Header("referer", "https://www.dickssportinggoods.com/").
		SendAndClose()

	if err != nil {
		fmt.Println(err)
		taskCtx.SendStatusColored("Error getting product, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)

		_ = rotateProxy(taskCtx, runningCtx)
		resetContext(staticCtx, runningCtx)

		return GetHomepage, nil
	}

	banned := isBanned(runningCtx, resp.StringBody(), 300000)
	if banned == true {
		taskCtx.SendStatusColored("Proxy banned, resetting...", util.ColorFailed)
		time.Sleep(time.Second * 2)

		_ = rotateProxy(taskCtx, runningCtx)
		resetContext(staticCtx, runningCtx)

		return GetHomepage, nil
	}

	log.Printf("📄 Product page response length: %d", len(resp.StringBody()))

	// Debug: Let's see what's in the HTML
	htmlBody := resp.StringBody()
	if len(htmlBody) > 500 {
		log.Printf("🔍 HTML preview: %s", htmlBody[:500])
	}

	// Check if we're getting a maintenance page or being blocked
	if strings.Contains(htmlBody, "Site Maintenance") || strings.Contains(htmlBody, "maintenance") {
		log.Printf("🚫 Getting maintenance page from Dick's Sporting Goods")
		taskCtx.SendStatusColored("Getting maintenance page, rotating proxy...", util.ColorFailed)
		time.Sleep(time.Second * 3)

		_ = rotateProxy(taskCtx, runningCtx)
		resetContext(staticCtx, runningCtx)

		return GetHomepage, nil
	}

	extractAkamaiScript(runningCtx, htmlBody)
	log.Printf("🔍 Extracted Akamai URL: %s", runningCtx.AkamaiUrl)

	// Check if we need to handle Akamai challenge
	if strings.Contains(htmlBody, "chlgeId") || strings.Contains(htmlBody, "challenge") {
		log.Printf("🔍 Detected Akamai challenge, handling...")

		// Extract pixel script for Akamai challenge
		PixelScript, PixelErr := extractPixelScript(htmlBody)
		if PixelErr != nil {
			log.Printf("❌ Error extracting pixel script: %v", PixelErr)
		} else {
			runningCtx.PixelScript = PixelScript
			log.Printf("🔍 Extracted pixel script: %s", runningCtx.PixelScript)
		}

		runningCtx.NextState = GetAkamai
		runningCtx.ReturnState = GetHomepage
		return GetPixel, nil
	}

	hasPixel := checkPixel(resp, runningCtx)
	if hasPixel {
		runningCtx.NextState = GetAkamai
		runningCtx.ReturnState = GetHomepage
		return GetPixel, nil
	}

	return GetAkamai, nil
}

func handleGetPixel(taskCtx *tasks.Context, staticCtx *staticCtx, runningCtx *runningCtx) (State, error) {
	taskCtx.SendStatus("Visiting pixel")

	log.Printf("🔍 Visiting pixel script: %s", runningCtx.PixelScript)

	// Build the correct pixel URL for Dick's Sporting Goods
	var pixelUrl string
	// Check if this is a Dick's Sporting Goods script (contains query parameters)
	if strings.Contains(runningCtx.PixelScript, "?v=") && strings.Contains(runningCtx.PixelScript, "&t=") {
		// Dick's Sporting Goods pattern - the script already contains the full path
		pixelUrl = fmt.Sprintf("https://www.dickssportinggoods.com/p-GZRS/n/u/%s", runningCtx.PixelScript)
		log.Printf("🔍 Using Dick's Sporting Goods pixel URL pattern")
	} else {
		// Yeezy Supply pattern (fallback)
		pixelUrl = fmt.Sprintf("https://www.dickssportinggoods.com/akam/11/%s", runningCtx.PixelScript)
		log.Printf("🔍 Using Yeezy Supply pixel URL pattern")
	}

	log.Printf("🔍 Built pixel URL: %s", pixelUrl)

	resp, err := runningCtx.Client.
		Builder(pixelUrl).
		Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
		Header("sec-ch-ua-mobile", "?0").
		Header("dnt", "1").
		Header("upgrade-insecure-requests", "1").
		Header("user-agent", runningCtx.UserAgent).
		Header("accept", "*/*").
		Header("sec-fetch-site", "same-origin").
		Header("sec-fetch-mode", "cors").
		Header("sec-fetch-dest", "empty").
		Header("referer", "https://www.dickssportinggoods.com/").
		Header("accept-encoding", "gzip, deflate, br").
		Header("accept-language", "en-US,en;q=0.9").
		SendAndClose()
	if err != nil {
		log.Printf("❌ Error visiting pixel: %v", err)
		taskCtx.SendStatusColored("Error visiting pixel, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)
		return GetPixel, nil
	}

	if resp.StatusCode == 404 {
		taskCtx.SendStatusColored("Pixel not found, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)

		if runningCtx.ReturnState != "" {
			return runningCtx.ReturnState, nil
		}

		resetContext(staticCtx, runningCtx)

		return GetHomepage, nil
	}

	PixelValue, PixelValueError := extractPixelValue(resp.StringBody())
	if PixelValueError != nil {
		log.Printf("❌ Error extracting pixel value: %v", PixelValueError)
		log.Printf("🔍 Pixel response length: %d", len(resp.StringBody()))
		if len(resp.StringBody()) > 200 {
			log.Printf("🔍 Pixel response preview: %s", resp.StringBody()[:200])
		}

		// For Dick's Sporting Goods, we might not need the pixel value
		// Let's try to continue without it
		log.Printf("🔍 Continuing without pixel value for Dick's Sporting Goods")

		if runningCtx.NextState != "" {
			nextState := runningCtx.NextState
			runningCtx.NextState = ""
			return nextState, nil
		}

		return GetPayload, nil
	}

	runningCtx.PixelValue = PixelValue

	if runningCtx.NextState != "" {
		nextState := runningCtx.NextState
		runningCtx.NextState = ""
		return nextState, nil
	}

	return GetPayload, nil
}

func handleGetAkamai(taskCtx *tasks.Context, _ *staticCtx, runningCtx *runningCtx) (State, error) {
	taskCtx.SendStatus("Visiting script")

	log.Printf("🔍 Visiting Akamai script: %s", runningCtx.AkamaiUrl)

	_, err := runningCtx.Client.
		Builder(runningCtx.AkamaiUrl).
		Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
		Header("sec-ch-ua-mobile", "?0").
		Header("dnt", "1").
		Header("user-agent", runningCtx.UserAgent).
		Header("accept", "*/*").
		Header("sec-fetch-site", "same-origin").
		Header("sec-fetch-mode", "no-cors").
		Header("sec-fetch-dest", "script").
		Header("referer", "https://www.dickssportinggoods.com/").
		Header("accept-encoding", "gzip, deflate, br").
		Header("accept-language", "en-US,en;q=0.9").
		SendAndClose()
	if err != nil {
		log.Printf("❌ Error visiting script: %v", err)
		taskCtx.SendStatusColored("Error visiting script, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)
		return GetAkamai, nil
	}

	log.Printf("✅ Akamai script visited successfully")
	return GetBloom, nil
}

func handleGetBloom(taskCtx *tasks.Context, _ *staticCtx, runningCtx *runningCtx) (State, error) {
	taskCtx.SendStatus("Visiting bloom")

	log.Printf("🔍 Visiting bloom endpoint")

	_, err := runningCtx.Client.
		Builder("https://www.dickssportinggoods.com/api/v1/products/bloom").
		Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
		Header("sec-ch-ua-mobile", "?0").
		Header("dnt", "1").
		Header("upgrade-insecure-requests", "1").
		Header("user-agent", runningCtx.UserAgent).
		Header("accept", "*/*").
		Header("sec-fetch-site", "same-origin").
		Header("sec-fetch-mode", "cors").
		Header("sec-fetch-dest", "empty").
		Header("referer", "https://www.dickssportinggoods.com/").
		Header("accept-encoding", "gzip, deflate, br").
		Header("accept-language", "en-US,en;q=0.9").
		SendAndClose()
	if err != nil {
		log.Printf("❌ Error visiting bloom: %v", err)
		taskCtx.SendStatusColored("Error visiting bloom, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)
		return GetBloom, nil
	}

	log.Printf("✅ Bloom endpoint visited successfully")
	return GetBasket, nil
}

func handleGetBasket(taskCtx *tasks.Context, staticCtx *staticCtx, runningCtx *runningCtx) (State, error) {
	taskCtx.SendStatus("Visiting basket")

	// Add a small delay to let Akamai challenge process
	time.Sleep(time.Second * 1)

	// First, try to establish a session by visiting the homepage
	log.Printf("🔍 Establishing session...")
	sessionResp, err := runningCtx.Client.
		Builder("https://www.dickssportinggoods.com/").
		Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
		Header("sec-ch-ua-mobile", "?0").
		Header("sec-ch-ua-platform", "\"Windows\"").
		Header("dnt", "1").
		Header("upgrade-insecure-requests", "1").
		Header("user-agent", runningCtx.UserAgent).
		Header("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9").
		Header("sec-fetch-site", "none").
		Header("sec-fetch-mode", "navigate").
		Header("sec-fetch-user", "?1").
		Header("sec-fetch-dest", "document").
		Header("accept-encoding", "gzip, deflate, br, zstd").
		Header("accept-language", "en-US,en;q=0.9").
		Header("cache-control", "no-cache").
		Header("pragma", "no-cache").
		SendAndClose()

	if err != nil {
		log.Printf("❌ Error establishing session: %v", err)
		taskCtx.SendStatusColored("Error establishing session, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)
		return GetBasket, nil
	}

	log.Printf("📊 Session response status: %d", sessionResp.StatusCode)
	log.Printf("📊 Session response length: %d", len(sessionResp.StringBody()))

	log.Printf("🔍 Visiting basket endpoint")

	correlation, err := buildCorrelationHeaders()
	if err != nil {
		log.Printf("❌ Error building correlation headers: %v", err)
		return GetBasket, nil
	}

	var resp *http.Response

	// First, try to get the cart (it might already exist)
	log.Printf("🔍 Trying to get existing cart...")
	getCartResp, err := runningCtx.Client.
		Builder("https://www.dickssportinggoods.com/api/v1/carts").
		Header("x-instana-t", correlation["x-instana-t"]).
		Header("sec-ch-ua-mobile", "?0").
		Header("sec-ch-ua-platform", "\"Windows\"").
		Header("user-agent", runningCtx.UserAgent).
		Header("x-instana-l", correlation["x-instana-l"]).
		Header("x-instana-s", correlation["x-instana-s"]).
		Header("content-type", "application/json").
		Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
		Header("accept", "application/json").
		Header("sec-fetch-site", "same-origin").
		Header("sec-fetch-mode", "cors").
		Header("sec-fetch-dest", "empty").
		Header("cache-control", "no-cache").
		Header("pragma", "no-cache").
		Header("referer", fmt.Sprintf("https://www.dickssportinggoods.com/p/%s", runningCtx.ProductId)).
		Header("accept-encoding", "gzip, deflate, br").
		Header("accept-language", "en-US,en;q=0.9").
		Header("x-requested-with", "XMLHttpRequest").
		SendAndClose()

	if err != nil {
		log.Printf("❌ Error getting cart: %v", err)
		taskCtx.SendStatusColored("Error getting cart, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)
		return GetBasket, nil
	}

	log.Printf("📊 Get cart response status: %d", getCartResp.StatusCode)
	log.Printf("📊 Get cart response length: %d", len(getCartResp.StringBody()))

	// If cart doesn't exist, try to create it
	if getCartResp.StatusCode == 400 && strings.Contains(getCartResp.StringBody(), "No cart") {
		log.Printf("🔍 Cart doesn't exist, creating new cart...")
		createCartResp, err := runningCtx.Client.
			Builder("https://www.dickssportinggoods.com/api/v1/carts").
			Header("x-instana-t", correlation["x-instana-t"]).
			Header("sec-ch-ua-mobile", "?0").
			Header("sec-ch-ua-platform", "\"Windows\"").
			Header("user-agent", runningCtx.UserAgent).
			Header("x-instana-l", correlation["x-instana-l"]).
			Header("x-instana-s", correlation["x-instana-s"]).
			Header("content-type", "application/json").
			Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
			Header("accept", "application/json").
			Header("sec-fetch-site", "same-origin").
			Header("sec-fetch-mode", "cors").
			Header("sec-fetch-dest", "empty").
			Header("cache-control", "no-cache").
			Header("pragma", "no-cache").
			Header("referer", fmt.Sprintf("https://www.dickssportinggoods.com/p/%s", runningCtx.ProductId)).
			Header("accept-encoding", "gzip, deflate, br").
			Header("accept-language", "en-US,en;q=0.9").
			Header("x-requested-with", "XMLHttpRequest").
			Body([]byte(`{}`)).
			SendAndClose()

		if err != nil {
			log.Printf("❌ Error creating cart: %v", err)
			taskCtx.SendStatusColored("Error creating cart, retrying...", util.ColorFailed)
			time.Sleep(time.Second * 2)
			return GetBasket, nil
		}

		log.Printf("📊 Create cart response status: %d", createCartResp.StatusCode)
		log.Printf("📊 Create cart response length: %d", len(createCartResp.StringBody()))

		// Debug: Let's see what the cart creation response contains
		if len(createCartResp.StringBody()) > 0 {
			previewLength := int(math.Min(200, float64(len(createCartResp.StringBody()))))
			log.Printf("🔍 Create cart response preview: %s", createCartResp.StringBody()[:previewLength])
		}

		// Check if cart creation failed
		if createCartResp.StatusCode != 200 && createCartResp.StatusCode != 201 {
			log.Printf("❌ Cart creation failed with status: %d", createCartResp.StatusCode)
			// Cart creation failed, try to get cart anyway
			resp, err = runningCtx.Client.
				Builder("https://www.dickssportinggoods.com/api/v1/carts").
				Header("x-instana-t", correlation["x-instana-t"]).
				Header("sec-ch-ua-mobile", "?0").
				Header("sec-ch-ua-platform", "\"Windows\"").
				Header("user-agent", runningCtx.UserAgent).
				Header("x-instana-l", correlation["x-instana-l"]).
				Header("x-instana-s", correlation["x-instana-s"]).
				Header("content-type", "application/json").
				Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
				Header("accept", "application/json").
				Header("sec-fetch-site", "same-origin").
				Header("sec-fetch-mode", "cors").
				Header("sec-fetch-dest", "empty").
				Header("cache-control", "no-cache").
				Header("pragma", "no-cache").
				Header("referer", "https://www.dickssportinggoods.com/").
				Header("accept-encoding", "gzip, deflate, br").
				Header("accept-language", "en-US,en;q=0.9").
				Header("x-requested-with", "XMLHttpRequest").
				SendAndClose()
			if err != nil {
				log.Printf("❌ Error getting cart after failed creation: %v", err)
				taskCtx.SendStatusColored("Error getting cart after failed creation, retrying...", util.ColorFailed)
				time.Sleep(time.Second * 2)
				return GetBasket, nil
			}
		} else {
			// Cart creation succeeded, try to get the cart
			resp, err = runningCtx.Client.
				Builder("https://www.dickssportinggoods.com/api/v1/carts").
				Header("x-instana-t", correlation["x-instana-t"]).
				Header("sec-ch-ua-mobile", "?0").
				Header("sec-ch-ua-platform", "\"Windows\"").
				Header("user-agent", runningCtx.UserAgent).
				Header("x-instana-l", correlation["x-instana-l"]).
				Header("x-instana-s", correlation["x-instana-s"]).
				Header("content-type", "application/json").
				Header("checkout-authorization", runningCtx.Authorization).
				Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
				Header("accept", "*/*").
				Header("sec-fetch-site", "same-origin").
				Header("sec-fetch-mode", "cors").
				Header("sec-fetch-dest", "empty").
				Header("cache-control", "no-cache").
				Header("pragma", "no-cache").
				Header("referer", fmt.Sprintf("https://www.dickssportinggoods.com/p/%s", runningCtx.ProductId)).
				Header("accept-encoding", "gzip, deflate, br").
				Header("accept-language", "en-US,en;q=0.9").
				Header("x-requested-with", "XMLHttpRequest").
				SendAndClose()
			if err != nil {
				log.Printf("❌ Error getting cart after successful creation: %v", err)
				taskCtx.SendStatusColored("Error getting cart after successful creation, retrying...", util.ColorFailed)
				time.Sleep(time.Second * 2)
				return GetBasket, nil
			}
		}
	} else if getCartResp.StatusCode == 200 {
		log.Printf("✅ Cart already exists")
		// Use the existing cart response
		resp = getCartResp
	} else {
		// Cart doesn't exist and we didn't try to create it, try to get it anyway
		resp, err = runningCtx.Client.
			Builder("https://www.dickssportinggoods.com/api/v1/carts").
			Header("x-instana-t", correlation["x-instana-t"]).
			Header("sec-ch-ua-mobile", "?0").
			Header("sec-ch-ua-platform", "\"Windows\"").
			Header("user-agent", runningCtx.UserAgent).
			Header("x-instana-l", correlation["x-instana-l"]).
			Header("x-instana-s", correlation["x-instana-s"]).
			Header("content-type", "application/json").
			Header("checkout-authorization", runningCtx.Authorization).
			Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
			Header("accept", "*/*").
			Header("sec-fetch-site", "same-origin").
			Header("sec-fetch-mode", "cors").
			Header("sec-fetch-dest", "empty").
			Header("cache-control", "no-cache").
			Header("pragma", "no-cache").
			Header("referer", fmt.Sprintf("https://www.dickssportinggoods.com/p/%s", runningCtx.ProductId)).
			Header("accept-encoding", "gzip, deflate, br").
			Header("accept-language", "en-US,en;q=0.9").
			Header("x-requested-with", "XMLHttpRequest").
			SendAndClose()
		if err != nil {
			log.Printf("❌ Error getting cart: %v", err)
			taskCtx.SendStatusColored("Error getting cart, retrying...", util.ColorFailed)
			time.Sleep(time.Second * 2)
			return GetBasket, nil
		}
	}

	log.Printf("📊 Basket response status: %d", resp.StatusCode)
	log.Printf("📊 Basket response length: %d", len(resp.StringBody()))

	// Debug: Let's see what the basket response contains
	if len(resp.StringBody()) > 0 {
		previewLength := int(math.Min(200, float64(len(resp.StringBody()))))
		log.Printf("🔍 Basket response preview: %s", resp.StringBody()[:previewLength])
	}

	// Check if we're getting blocked
	if resp.StatusCode == 400 || resp.StatusCode == 403 || resp.StatusCode == 429 {
		log.Printf("🚫 Getting blocked by Dick's Sporting Goods (status: %d)", resp.StatusCode)

		// If we're getting consistent 400 errors, try to proceed anyway
		if resp.StatusCode == 400 && strings.Contains(resp.StringBody(), "No cart") {
			log.Printf("🔍 Cart operations failing, proceeding to next step...")
			return GetProductPage, nil
		}

		taskCtx.SendStatusColored("Getting blocked, rotating proxy...", util.ColorFailed)
		time.Sleep(time.Second * 3)

		_ = rotateProxy(taskCtx, runningCtx)
		resetContext(staticCtx, runningCtx)

		return GetBasket, nil
	}

	if resp.StatusCode == 200 {
		log.Printf("✅ Basket endpoint visited successfully")
		return GetProductPage, nil
	} else {
		log.Printf("⚠️ Basket endpoint returned status: %d", resp.StatusCode)
		taskCtx.SendStatusColored("Basket endpoint error, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)
		return GetBasket, nil
	}
}
