package main

import (
	"flag"
	"os"
	"strings"
	"time"

	"github.com/sinmentis/xiaohongshu-mcp-readonly/browser"
	"github.com/sinmentis/xiaohongshu-mcp-readonly/configs"
	"github.com/sinmentis/xiaohongshu-mcp-readonly/xiaohongshu"
	"github.com/sirupsen/logrus"
)

// version 构建版本号，发布时通过 -ldflags "-X main.version=vX.Y.Z" 注入。
var version = "dev"

func main() {
	var (
		headless      bool
		maxConcurrent int
		port          string
		minInterval   time.Duration
		requestJitter time.Duration
		maxQueueWait  time.Duration
		maxComments   int
		maxReplies    int
		site          string
		closeAfterUse bool
		showLogin     bool
	)
	flag.BoolVar(&headless, "headless", true, "run the browser headlessly")
	flag.StringVar(&port, "port", "127.0.0.1:18060", "local loopback listen address")
	defaults := DefaultAccessPolicy()
	flag.IntVar(&maxConcurrent, "max-concurrency", 1, "maximum browser operations running at once (1-8)")
	flag.DurationVar(&minInterval, "min-request-interval", defaults.MinInterval, "minimum spacing between operation starts")
	flag.DurationVar(&requestJitter, "request-jitter", defaults.MaxJitter, "maximum additional random spacing per operation start")
	flag.DurationVar(&maxQueueWait, "max-queue-wait", time.Minute, "maximum time to wait for another browser operation")
	flag.IntVar(&maxComments, "max-comments", 50, "maximum top-level comments per note request")
	flag.IntVar(&maxReplies, "max-replies", 10, "maximum reply-thread threshold")
	flag.StringVar(&site, "site", xiaohongshu.SiteXiaohongshu, "site: xiaohongshu | rednote")
	flag.BoolVar(&closeAfterUse, "close-browser-after-use", true, "close the browser after each operation; needs -max-concurrency=1")
	flag.BoolVar(&showLogin, "login-window", false, "only log in: show the site's login page in a window, save the login, exit")
	flag.Parse()

	if err := xiaohongshu.SetSite(site); err != nil {
		logrus.Fatalf("invalid site configuration: %v", err)
	}

	logrus.Infof("xiaohongshu-mcp version: %s", version)
	logrus.Infof("site: %s", xiaohongshu.Site().Name)

	if showLogin {
		if err := loginWindow(); err != nil {
			logrus.Fatalf("not logged in: %v", err)
		}
		return
	}

	accessPolicy := AccessPolicy{
		MaxConcurrent: maxConcurrent,
		MinInterval:   minInterval,
		MaxJitter:     requestJitter,
		MaxQueueWait:  maxQueueWait,
		MaxComments:   maxComments,
		MaxReplies:    maxReplies,
	}
	if err := accessPolicy.Validate(); err != nil {
		logrus.Fatalf("invalid access policy: %v", err)
	}
	if closeAfterUse && maxConcurrent != 1 {
		logrus.Fatal("-close-browser-after-use needs -max-concurrency=1")
	}

	// 启动时解析浏览器，缺失时直接退出，不拖到第一个请求才失败。
	browserPath, err := browser.ResolveBrowser()
	if err != nil {
		logrus.Fatalf("%v", err)
	}
	logrus.Infof("using browser binary: %s", browserPath)

	data, err := os.ReadFile(os.Getenv("XHS_TOKEN_FILE"))
	token := strings.TrimSpace(string(data))
	if err != nil || len(token) < 24 {
		logrus.Fatal("XHS_TOKEN_FILE must name a file with a token of at least 24 characters")
	}

	configs.InitHeadless(headless)
	configs.SetProxy(configs.ProxyFromEnv())
	configs.SetBrowser(browserPath)

	xiaohongshuService := NewXiaohongshuService(accessPolicy)

	xiaohongshuService.readBrowser.closeAfterUse = closeAfterUse

	appServer := NewAppServer(xiaohongshuService)
	appServer.token = token
	if err := appServer.Start(port); err != nil {
		logrus.Fatalf("failed to run server: %v", err)
	}
}
