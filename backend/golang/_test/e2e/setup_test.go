package e2e

import (
	"testing"

	"github.com/playwright-community/playwright-go"
	 
)


type G struct {
	browser playwright.Browser
}

var setup = func() func(t *testing.T) G {
	err := playwright.Install() // take some time
	if err != nil {
		panic("could not install Playwright: " + err.Error())
	}
	pw, err := playwright.Run()
	if err != nil {
		panic("could not start Playwright: " + err.Error())
	}

	browser, err := pw.Chromium.Launch()
	if err != nil {
		panic("could not launch browser: " + err.Error())
	}

	return func(t *testing.T) G {
		t.Parallel() // run each test concurrently

		return G{browser}
	}
}()



