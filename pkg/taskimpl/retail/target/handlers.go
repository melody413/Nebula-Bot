package target

import (
	// "context"
	// "errors"
	"fmt"

	// "math/rand"
	"nebula/pkg/infra/tasks"
	// "nebula/pkg/integrations/autosolve"
	// "nebula/pkg/taskutil"
	"nebula/pkg/util"
	// "nebula/third_party/adyen2"
	// "nebula/third_party/http"
	// "net/url"
	"strings"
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
}

func resetRetries(runningCtx *runningCtx) {
	runningCtx.FirewallRetries = 0
	runningCtx.AbckRetries = 0
}

func handleGetHomepage(taskCtx *tasks.Context, staticCtx *staticCtx, runningCtx *runningCtx) (State, error) {
	taskCtx.SendStatus("Getting Product")

	runningCtx.ProductId = staticCtx.Default.Sku
	// runningCtx.Referer = fmt.Sprintf("https://www.yeezysupply.com/product/%s", runningCtx.ProductId)
	// runningCtx.IsFirstBasket = true

	// First establish a session by visiting the homepage
	taskCtx.SendStatus("Establishing session...")
	sessionResp, err := runningCtx.Client.Builder("https://www.target.com/").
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
		taskCtx.SendStatusColored("Error establishing session, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)

		_ = rotateProxy(taskCtx, runningCtx)
		resetContext(staticCtx, runningCtx)
		return GetHomepage, nil
	}

	// Check for blocking on session establishment
	if strings.Contains(sessionResp.StringBody(), "We're sorry! This page is currently unavailable") {
		taskCtx.SendStatusColored("Getting blocked by Target during session establishment, rotating proxy...", util.ColorFailed)
		time.Sleep(time.Second * 3)

		_ = rotateProxy(taskCtx, runningCtx)
		resetContext(staticCtx, runningCtx)

		return GetHomepage, nil
	}

	// Add a small delay to make behavior more human-like
	time.Sleep(time.Second * 1)

	taskCtx.SendStatus("Visiting product page...")
	resp, err := runningCtx.Client.Builder("https://www.target.com/p/local/A-"+runningCtx.ProductId).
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
		Header("referer", "https://www.target.com/").
		SendAndClose()
	// fmt.Println(resp.Request.URL)
	if err != nil {
		fmt.Println(err)
		taskCtx.SendStatusColored("Error getting product, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)

		_ = rotateProxy(taskCtx, runningCtx)
		resetContext(staticCtx, runningCtx)

		return GetHomepage, nil
	}

	// Check for Target's blocking page
	if strings.Contains(resp.StringBody(), "We're sorry! This page is currently unavailable") {
		taskCtx.SendStatusColored("Getting blocked by Target, rotating proxy...", util.ColorFailed)
		time.Sleep(time.Second * 3)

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

	// Target uses Shape instead of Akamai, so we skip the Akamai steps
	// extractAkamaiScript(runningCtx, resp.StringBody())

	// hasPixel := checkPixel(resp, runningCtx)
	// if hasPixel {
	// 	runningCtx.NextState = GetAkamai
	// 	runningCtx.ReturnState = GetHomepage
	// 	return GetPixel, nil
	// }

	// return GetAkamai, nil

	// Go directly to basket since Target doesn't use Akamai
	return GetBasket, nil
}

func handleGetPixel(taskCtx *tasks.Context, staticCtx *staticCtx, runningCtx *runningCtx) (State, error) {
	taskCtx.SendStatus("Visiting pixel")

	resp, err := runningCtx.Client.
		Builder(fmt.Sprintf("https://www.target.com/akam/11/%s", runningCtx.PixelScript)).
		Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
		Header("sec-ch-ua-mobile", "?0").
		Header("dnt", "1").
		Header("upgrade-insecure-requests", "1").
		Header("user-agent", runningCtx.UserAgent).
		Header("accept", "*/*").
		Header("sec-fetch-site", "none").
		Header("sec-fetch-mode", "navigate").
		Header("sec-fetch-dest", "document").
		Header("referer", "https://www.target.com/").
		Header("accept-encoding", "gzip, deflate, br").
		Header("accept-language", "en-US,en;q=0.9").
		SendAndClose()
	if err != nil {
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
		taskCtx.SendStatusColored("Nil pixel value, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)
		return GetPixel, nil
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
		Header("referer", "https://www.target.com/").
		Header("accept-encoding", "gzip, deflate, br").
		Header("accept-language", "en-US,en;q=0.9").
		SendAndClose()
	if err != nil {
		taskCtx.SendStatusColored("Error visiting script, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)
		return GetAkamai, nil
	}

	return GetBloom, nil
}

func handleGetBloom(taskCtx *tasks.Context, _ *staticCtx, runningCtx *runningCtx) (State, error) {
	taskCtx.SendStatus("Visiting bloom")

	_, err := runningCtx.Client.
		Builder("https://www.target.com/api/target/products/bloom").
		Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
		Header("sec-ch-ua-mobile", "?0").
		Header("dnt", "1").
		Header("upgrade-insecure-requests", "1").
		Header("user-agent", runningCtx.UserAgent).
		Header("accept", "*/*").
		Header("sec-fetch-site", "none").
		Header("sec-fetch-mode", "navigate").
		Header("sec-fetch-dest", "document").
		Header("referer", "https://www.target.com/").
		Header("accept-encoding", "gzip, deflate, br").
		Header("accept-language", "en-US,en;q=0.9").
		SendAndClose()
	if err != nil {
		taskCtx.SendStatusColored("Error visiting bloom, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)
		return GetBloom, nil
	}

	// runningCtx.NextState = GetPayload
	// runningCtx.ReturnState = ""
	return GetBasket, nil
}

func handleGetBasket(taskCtx *tasks.Context, staticCtx *staticCtx, runningCtx *runningCtx) (State, error) {
	taskCtx.SendStatus("Visiting basket")

	correlation, err := buildCorrelationHeaders()
	if err != nil {
		return GetBasket, nil
	}

	resp, err := runningCtx.Client.
		Builder("https://www.target.com/api/v1/cart").
		Header("x-instana-t", correlation["x-instana-t"]).
		Header("sec-ch-ua-mobile", "?0").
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
		Header("referer", fmt.Sprintf("https://www.target.com/p/%s", runningCtx.ProductId)).
		Header("accept-encoding", "gzip, deflate, br").
		Header("accept-language", "en-US,en;q=0.9").
		SendAndClose()
	if err != nil {
		taskCtx.SendStatusColored("Error visiting basket, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)
		return GetBasket, nil
	}

	// Check for blocking
	if strings.Contains(resp.StringBody(), "We're sorry! This page is currently unavailable") {
		taskCtx.SendStatusColored("Getting blocked by Target, rotating proxy...", util.ColorFailed)
		time.Sleep(time.Second * 3)

		_ = rotateProxy(taskCtx, runningCtx)
		resetContext(staticCtx, runningCtx)

		return GetBasket, nil
	}

	fmt.Println(resp.StringBody())

	if resp.StatusCode == 200 {
		return AddToCart, nil
	} else {
		taskCtx.SendStatusColored("Error visiting basket, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)
		return GetBasket, nil
	}
}

func handleAddToCart(taskCtx *tasks.Context, staticCtx *staticCtx, runningCtx *runningCtx) (State, error) {
	taskCtx.SendStatus("Adding to cart")

	correlation, err := buildCorrelationHeaders()
	if err != nil {
		return AddToCart, nil
	}

	// Target uses a different API structure for adding to cart
	resp, err := runningCtx.Client.
		Builder("https://www.target.com/api/v1/cart/items").
		Method("POST").
		Header("x-instana-t", correlation["x-instana-t"]).
		Header("sec-ch-ua-mobile", "?0").
		Header("user-agent", runningCtx.UserAgent).
		Header("x-instana-l", correlation["x-instana-l"]).
		Header("x-instana-s", correlation["x-instana-s"]).
		Header("content-type", "application/json").
		Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
		Header("accept", "*/*").
		Header("sec-fetch-site", "same-origin").
		Header("sec-fetch-mode", "cors").
		Header("sec-fetch-dest", "empty").
		Header("referer", fmt.Sprintf("https://www.target.com/p/local/%s", runningCtx.ProductId)).
		Header("accept-encoding", "gzip, deflate, br").
		Header("accept-language", "en-US,en;q=0.9").
		Header("x-requested-with", "XMLHttpRequest").
		JsonBody(map[string]interface{}{
			"productId": runningCtx.ProductId,
			"quantity":  1,
			"tcin":      runningCtx.ProductId,
		}).
		SendAndClose()

	if err != nil {
		taskCtx.SendStatusColored("Error adding to cart, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)
		return AddToCart, nil
	}

	// Check for blocking
	if strings.Contains(resp.StringBody(), "We're sorry! This page is currently unavailable") {
		taskCtx.SendStatusColored("Getting blocked by Target, rotating proxy...", util.ColorFailed)
		time.Sleep(time.Second * 3)

		_ = rotateProxy(taskCtx, runningCtx)
		resetContext(staticCtx, runningCtx)

		return AddToCart, nil
	}

	fmt.Printf("Add to cart response status: %d\n", resp.StatusCode)
	fmt.Printf("Add to cart response body: %s\n", resp.StringBody())

	if resp.StatusCode == 200 {
		taskCtx.SendStatusColored("Successfully added to cart", util.ColorSuccess)
		return SubmitInformation, nil
	} else {
		taskCtx.SendStatusColored("Failed to add to cart", util.ColorFailed)
		time.Sleep(time.Second * 2)
		return AddToCart, nil
	}
}
