package app

import (
	"fmt"
	"time"

	"nebula/cmd/bot/windows"
	"nebula/pkg/logger"

	"github.com/Nebulabots/go-astilectron"
)

var App *astilectron.Astilectron

func TransitionToMain() {
	if windows.Windows.LoginWindow != nil {
		windows.Windows.LoginWindow.Hide()
		MainWindow()
		go time.AfterFunc(time.Second*5, func() {
			// windows.Windows.LoginWindow.Close()
		})
	}
}

func TransitionToLogin() {
	if windows.Windows.MainWindow != nil {
		windows.Windows.MainWindow.Hide()
		AuthWindow()
		go time.AfterFunc(time.Second*5, func() {
			windows.Windows.MainWindow.Close()
		})
	}
}

func MainWindow() {
	port, err := GetUiPort(3000)
	if err != nil {
		logger.Error(err)
		return
	}

	mainUrl := fmt.Sprintf("http://127.0.0.1:%d/index.html", port)
	w, err := CreateWindow("Carina", mainUrl, 1150, 765, true)
	if err != nil {
		logger.Error(err)
		return
	}

	windows.Windows.MainWindow = w
	go startCollectiveWindow(3002)
}

func AuthWindow() {
	port, err := GetUiPort(3001)
	if err != nil {
		logger.Error(err)
		return
	}

	loginUrl := fmt.Sprintf("http://127.0.0.1:%d/login.html", port)
	w, err := CreateWindow("Carina", loginUrl, 925, 630, false)
	if err != nil {
		logger.Error(err)
		return
	}

	windows.Windows.LoginWindow = w
}

func startCollectiveWindow(port int) {
	if err := startWindow("Collective", port, "http://127.0.0.1:%d/collective.html", 410, 640, true, &windows.Windows.CollectiveWindow); err != nil {
		logger.Error(err)
	}
}

func startWindow(name string, port int, urlFormat string, width, height int, isVisible bool, window **astilectron.Window) error {
	port, err := GetUiPort(port)
	if err != nil {
		return err
	}

	url := fmt.Sprintf(urlFormat, port)
	w, err := CreateWindow(name, url, width, height, isVisible)
	if err != nil {
		return err
	}

	*window = w
	return nil
}
