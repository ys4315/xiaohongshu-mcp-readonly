package xiaohongshu

import (
	"bufio"
	"context"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/go-rod/rod/lib/proto"
	"github.com/pkg/errors"
)

const (
	phoneInputSelector  = `.login-container label.phone input, .login-container input[placeholder*="手机号"]`
	codeInputSelector   = `.login-container label.auth-code input, .login-container input[placeholder*="验证码"]`
	sendCodeSelector    = `.login-container label.auth-code span, .login-container .code-button`
	agreementSelector   = `.login-container .agreements svg, .login-container .agree-icon`
	submitLoginSelector = `.login-container .input-container button, .login-container form button, .login-container button.submit`
	loginFieldTimeout   = 10 * time.Second
)

var phoneOrCode = regexp.MustCompile(`^(?:(1\d{10})|(\d{4,8}))$`)

// LoginInWindow opens the site's own login page and waits until somebody is
// logged in there. A line of in is a mobile number (typed in, then "send code"
// is clicked once) or a code (typed in, then "log in" is clicked once). All of
// it can as well be done by hand in the window. Any check for a human is left
// to the human. Neither numbers nor codes are ever passed to say.
func (a *LoginAction) LoginInWindow(ctx context.Context, in io.Reader, say func(string)) error {
	state, err := a.openLoginPage(ctx, loginPageSettleDelay)
	if err != nil {
		return errors.New("the login page did not open")
	}
	if state.Stage == LoginStageLoggedIn {
		return nil
	}
	say("OPEN: give the mobile number, or log in by hand in the window")
	go func() {
		agreed := false
		for lines := bufio.NewScanner(in); lines.Scan() && ctx.Err() == nil; {
			given := phoneOrCode.FindStringSubmatch(strings.TrimSpace(lines.Text()))
			switch {
			case given == nil:
				say("IGNORED: neither a mobile number nor a code")
			case given[1] != "":
				if !a.fill(ctx, phoneInputSelector, given[1]) {
					say("NOT FOUND: the field for the mobile number. Do it by hand in the window")
					continue
				}
				if !agreed {
					if agreed = a.click(ctx, agreementSelector); !agreed {
						say("NOT FOUND: the box for the terms. Tick it by hand in the window")
					}
				}
				if !a.click(ctx, sendCodeSelector) {
					say("NOT FOUND: the button that sends the code. Do it by hand in the window")
					continue
				}
				say("CLICKED: send code. Look at the window: a check for a human is for the human. Then give the code")
			default:
				if !a.fill(ctx, codeInputSelector, given[2]) || !a.click(ctx, submitLoginSelector) {
					say("NOT FOUND: the field for the code or the login button. Do it by hand in the window")
					continue
				}
				say("CLICKED: log in. Look at the window if nothing follows")
			}
		}
	}()
	if !a.WaitForLogin(ctx) {
		return errors.New("nobody logged in")
	}
	return nil
}

// fill and click leave rod's own errors out: they can hold what was typed.
func (a *LoginAction) fill(ctx context.Context, selector, text string) bool {
	field, err := a.page.Context(ctx).Timeout(loginFieldTimeout).Element(selector)
	return err == nil && field.SelectAllText() == nil && field.Input(text) == nil
}

func (a *LoginAction) click(ctx context.Context, selector string) bool {
	button, err := a.page.Context(ctx).Timeout(loginFieldTimeout).Element(selector)
	return err == nil && button.Click(proto.InputMouseButtonLeft, 1) == nil
}
