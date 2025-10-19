package hibbett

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
	// "strings"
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

	resp, err := runningCtx.Client.Builder(fmt.Sprintf("%s/nike-air-force-1-white-preschool-boys-shoe/%s.html?dwvar_%s_color=%s", runningCtx.StoreUrl.String(), runningCtx.ProductId, runningCtx.ProductId, runningCtx.ColorId)).
		Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
		Header("sec-ch-ua-mobile", "?0").
		Header("dnt", "1").
		Header("upgrade-insecure-requests", "1").
		Header("user-agent", runningCtx.UserAgent).
		Header("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9").
		Header("sec-fetch-site", "same-origin").
		Header("sec-fetch-mode", "navigate").
		Header("sec-fetch-user", "?1").
		Header("sec-fetch-dest", "document").
		Header("accept-encoding", "gzip, deflate, br, zstd").
		Header("accept-language", "en-US,en;q=0.7").
		SendAndClose()

	fmt.Println(resp.StringBody())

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

	extractAkamaiScript(runningCtx, resp.StringBody())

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

	resp, err := runningCtx.Client.
		Builder(fmt.Sprintf("https://www.yeezysupply.com/akam/11/%s", runningCtx.PixelScript)).
		Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
		Header("sec-ch-ua-mobile", "?0").
		Header("dnt", "1").
		Header("upgrade-insecure-requests", "1").
		Header("user-agent", runningCtx.UserAgent).
		Header("accept", "*/*").
		Header("sec-fetch-site", "none").
		Header("sec-fetch-mode", "navigate").
		Header("sec-fetch-dest", "document").
		Header("referer", "https://www.yeezysupply.com/").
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
		Header("referer", "https://www.yeezysupply.com/").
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
		Builder("https://www.yeezysupply.com/api/yeezysupply/products/bloom").
		Header("sec-ch-ua", buildSecurityHeader(runningCtx.UserAgent)).
		Header("sec-ch-ua-mobile", "?0").
		Header("dnt", "1").
		Header("upgrade-insecure-requests", "1").
		Header("user-agent", runningCtx.UserAgent).
		Header("accept", "*/*").
		Header("sec-fetch-site", "none").
		Header("sec-fetch-mode", "navigate").
		Header("sec-fetch-dest", "document").
		Header("referer", "https://www.yeezysupply.com/").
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
		Builder("https://www.dickssportinggoods.com/api/v1/carts").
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
		Header("referer", fmt.Sprintf("https://www.yeezysupply.com/product/%s", runningCtx.ProductId)).
		Header("accept-encoding", "gzip, deflate, br").
		Header("accept-language", "en-US,en;q=0.9").
		SendAndClose()
	if err != nil {
		taskCtx.SendStatusColored("Error visiting basket, retrying...", util.ColorFailed)
		time.Sleep(time.Second * 2)
		return GetBasket, nil
	}
	fmt.Println(resp.StringBody())

	return GetBasket, nil
}
