package browser

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/sinmentis/xiaohongshu-mcp-readonly/cookies"
	"github.com/sirupsen/logrus"
)

// Browser is an ordinary Chrome started by rod. It keeps its sandbox and does
// not hide that it is automated: no injected scripts, no invented fingerprint.
type Browser struct {
	browser  *rod.Browser
	launcher *launcher.Launcher
}

func (b *Browser) NewPage() *rod.Page { return b.browser.MustPage() }

func (b *Browser) Close() {
	b.browser.MustClose()
	b.launcher.Cleanup()
}

type browserConfig struct {
	site       string
	proxy      string
	browserBin string
}

type Option func(*browserConfig)

func WithSite(site string) Option {
	return func(c *browserConfig) {
		c.site = site
	}
}

func WithProxy(proxy string) Option {
	return func(c *browserConfig) {
		c.proxy = proxy
	}
}

func WithBrowserBinary(path string) Option {
	return func(c *browserConfig) {
		c.browserBin = path
	}
}

func maskProxyCredentials(proxyURL string) string {
	u, err := url.Parse(proxyURL)
	if err != nil {
		return "<redacted>"
	}
	if u.User == nil {
		return proxyURL
	}
	credential := "***"
	if _, hasPassword := u.User.Password(); hasPassword {
		credential = "***:***"
	}
	return strings.Replace(proxyURL, u.User.String()+"@", credential+"@", 1)
}

func validateProxyURL(proxyURL string) (string, error) {
	u, err := url.Parse(proxyURL)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("代理地址无效")
	}
	switch u.Scheme {
	case "http", "https", "socks5":
	default:
		return "", fmt.Errorf("代理协议必须是 http、https 或 socks5")
	}
	if u.User != nil {
		return "", fmt.Errorf("不支持在代理 URL 中嵌入凭据")
	}
	return u.String(), nil
}

func NewBrowser(headless bool, options ...Option) *Browser {
	cfg := &browserConfig{}
	for _, option := range options {
		option(cfg)
	}

	if cfg.browserBin == "" {
		path, err := ResolveBrowser()
		if err != nil {
			panic(fmt.Sprintf("浏览器不可用，拒绝启动: %v", err))
		}
		cfg.browserBin = path
	}

	l := launcher.New().
		Headless(headless).
		Leakless(false).
		Bin(cfg.browserBin).
		Set("lang", "zh-CN").
		Set("window-size", "1440,900")

	if cfg.proxy != "" {
		proxyURL, err := validateProxyURL(cfg.proxy)
		if err != nil {
			panic(fmt.Sprintf("代理配置无效: %v", err))
		}
		l = l.Proxy(proxyURL)
		logrus.Infof("Using proxy: %s", maskProxyCredentials(proxyURL))
	}

	b := &Browser{
		browser:  rod.New().ControlURL(l.MustLaunch()).MustConnect(),
		launcher: l,
	}
	b.loadCookies(cfg.site)
	return b
}

func (b *Browser) loadCookies(site string) {
	data, err := cookies.NewLoadCookie(cookies.GetCookiesFilePathForSite(site)).LoadCookies()
	if err != nil {
		logrus.Warn("no saved login")
		return
	}
	var saved []*proto.NetworkCookie
	if err := json.Unmarshal(data, &saved); err != nil {
		logrus.Warn("saved login cannot be read")
		return
	}
	b.browser.MustSetCookies(saved...)
}
