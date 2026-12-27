package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sinmentis/xiaohongshu-mcp-readonly/browser"
	"github.com/sinmentis/xiaohongshu-mcp-readonly/configs"
	"github.com/sinmentis/xiaohongshu-mcp-readonly/cookies"
	"github.com/sinmentis/xiaohongshu-mcp-readonly/xiaohongshu"
)

const loginWindowTimeout = 20 * time.Minute

// loginWindow shows the site's login page in a Chrome window with a profile of
// its own, saves the login once there is one, and closes the window.
func loginWindow() (err error) {
	defer func() {
		if recover() != nil { // rod's own words could hold what was typed
			err = fmt.Errorf("the browser failed")
		}
	}()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, loginWindowTimeout)
	defer cancel()

	site := xiaohongshu.Site().Name
	b := browser.NewBrowser(false, browser.WithProxy(configs.ProxyFromEnv()), browser.WithSite(site))
	defer b.Close()
	page := b.NewPage()
	say := func(line string) { fmt.Println(line) }
	if err := xiaohongshu.NewLogin(page).LoginInWindow(ctx, os.Stdin, say); err != nil {
		return err
	}
	time.Sleep(3 * time.Second) // the last cookies follow the login
	kept, err := page.Browser().GetCookies()
	if err != nil {
		return fmt.Errorf("the login could not be read")
	}
	data, err := json.Marshal(kept)
	if err != nil {
		return err
	}
	if err := cookies.NewLoadCookie(cookies.GetCookiesFilePathForSite(site)).SaveCookies(data); err != nil {
		return err
	}
	say("SAVED: logged in")
	return nil
}
