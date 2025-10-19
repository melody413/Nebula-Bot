package foots

import (
	"fmt"
	"nebula/pkg/infra/profiles"
	"nebula/pkg/infra/proxies"
	"nebula/pkg/infra/tasks"
	"nebula/pkg/infra/webhooks"
)

func getStoreDisplayName(hostname string) string {
	switch hostname {
	case "www.footlocker.com":
		return "Foot Locker US"
	case "www.champssports.com":
		return "Champs Sports US"
	case "www.kidsfootlocker.com":
		return "Kids Foot Locker"
	default:
		return "Foot Locker US"
	}
}

func addWebhook(taskCtx *tasks.Context, runningCtx *runningCtx, status webhooks.OrderStatus) {
	tGroupId := taskCtx.GroupIdentifier()
	taskGroup, err := tasks.GetGroup(tGroupId)
	if err != nil {
		return
	}

	pGroupId, err := profiles.GetProfileGroup(runningCtx.ProfileData.Id)
	if err != nil {
		return
	}

	profileGroup, err := profiles.GetGroup(pGroupId)

	proxyGroupId, err := proxies.GetProxyGroup(runningCtx.ProxyData.Id)
	if err != nil {
		return
	}

	proxyGroup, err := proxies.GetGroup(proxyGroupId)
	if err != nil {
		return
	}

	coData := webhooks.CheckoutData{
		Task: webhooks.Task{
			ID:        taskCtx.Identifier(),
			Mode:      "Normal", // TODO: Get mode from task ctx or something
			GroupName: taskGroup.Name,
		},
		Product: webhooks.Product{
			Name:     runningCtx.ProductName,
			Price:    fmt.Sprintf("$%.f", float64(runningCtx.ProductPrice)/100),
			Image:    runningCtx.ProductImage,
			Size:     runningCtx.Size,
			Quantity: "1",
			Url:      fmt.Sprintf("%s/product/~/%s.html", runningCtx.StoreUrl.String(), runningCtx.ProductId),
		},
		Store: webhooks.Store{
			Name: getStoreDisplayName(runningCtx.StoreUrl.Hostname()),
			Url:  runningCtx.StoreUrl.String(),
		},
		Profile: webhooks.ProfileEmbed{
			ID:        runningCtx.ProfileData.Id,
			GroupName: profileGroup.Name,
			Email:     runningCtx.ProfileData.Payment.Email,
			Name:      runningCtx.ProfileData.Name,
		},
		Proxy: webhooks.GroupedObject{
			GroupName: proxyGroup.Name,
			Name:      runningCtx.ProxyData.Url.String(),
		},
		Order: webhooks.Order{
			ID:  "",
			Url: "",
		},
		Status: status,
	}

	webhooks.Queue(coData)
}
