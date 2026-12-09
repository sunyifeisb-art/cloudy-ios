package netease

import (
	"fmt"
	"strings"
)

// SendLoginCode asks NetEase to text a login code to phone, for the
// listener to type into LoginWithCode. NetEase allows one a minute, and
// answers 460 when one went out too recently.
func SendLoginCode(phone string) error {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return fmt.Errorf("netease: no phone number")
	}
	var res struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Msg     string `json:"msg"`
	}
	// As the web asks for one, which needs no captcha of its own: the
	// app's would take the country code and a signature.
	if err := weapiPost("/api/sms/captcha/sent", map[string]any{
		"cellphone": phone,
		"ctcode":    "86",
	}, &res); err != nil {
		return err
	}
	if res.Code != 200 {
		msg := res.Message
		if msg == "" {
			msg = res.Msg
		}
		return &RefusedError{Op: "login code", Code: res.Code, Msg: msg}
	}
	return nil
}

// LoginWithCode signs in as phone with the code NetEase texted it, and
// keeps the session the jar then holds, as a QR login does. It returns
// whose it is.
func LoginWithCode(phone, code string) (*Profile, error) {
	phone, code = strings.TrimSpace(phone), strings.TrimSpace(code)
	if phone == "" || code == "" {
		return nil, fmt.Errorf("netease: no phone number or code")
	}
	var res struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Msg     string `json:"msg"`
	}
	// The web's login too: the password field left empty, the code doing
	// what it would.
	if err := weapiPost("/api/login/cellphone", map[string]any{
		"phone":       phone,
		"countrycode": "86",
		"captcha":     code,
		"rememberLogin": "true",
	}, &res); err != nil {
		return nil, err
	}
	if res.Code != 200 {
		msg := res.Message
		if msg == "" {
			msg = res.Msg
		}
		if msg == "" {
			msg = "登录失败"
		}
		return nil, &RefusedError{Op: "login", Code: res.Code, Msg: msg}
	}
	if err := SaveSession(); err != nil {
		diagf("cellphone login: session not kept: %v", err)
	}
	return Account()
}
