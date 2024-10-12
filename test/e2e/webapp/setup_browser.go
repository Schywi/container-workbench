package webapp

import (
	"testing"
	"github.com/playwright-community/playwright-go"
)

type G struct {
	browser playwright.Browser
}

func SetupBrowser() G {
	//err := playwright.Install()
	//if err != nil {
	//	panic("could not install Playwright: " + err.Error())
	//}
	pw, err := playwright.Run()
	if err != nil {
		panic("could not start Playwright: " + err.Error())
	}
	browser, err := pw.Chromium.Launch()
	
	if err != nil {
		panic("could not launch browser: " + err.Error())
	}

	return G{browser: browser}
}
/*
func (g *G) CreatePage(t *testing.T, url string) (playwright.Page,  playwright.BrowserContext) {
	t.Parallel()

	context, err := g.browser.NewContext()
	if err != nil {
		t.Fatalf("could not create context: %v", err)
	}
	context.SetDefaultTimeout(5000)
	
	page, err := context.NewPage()
	if err != nil {
		t.Fatalf("could not create page: %v", err)
	}
	t.Log("CreatePage", url)
	res, err := page.Goto(url)
	t.Log("res", res)
	if err != nil {
		t.Log("res", res)
		t.Fatalf("could not go to URL: %v", err)
	}

	return page,context
}*/

func (g *G) CreatePage(t *testing.T, url string) (playwright.Page, playwright.BrowserContext) {
	t.Parallel()

	context, err := g.browser.NewContext()
	if err != nil {
		t.Fatalf("could not create context: %v", err)
	}
	//context.SetDefaultTimeout(5000)

	page, err := context.NewPage()
	if err != nil {
		t.Fatalf("could not create page: %v", err)
	}
	t.Log("CreatePage", url)
	
	// Start navigating to the URL
	res, err := page.Goto(url, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateCommit, // wait for DOM content to be loaded
	})
	if err != nil {
		t.Log("res", res)
		t.Fatalf("could not go to URL: %v", err)
	}

	// Wait for the URL to stabilize after any redirects
	err = page.WaitForURL(url, playwright.PageWaitForURLOptions{
		Timeout: playwright.Float(15000), // Adjust timeout as needed
	})
	if err != nil {
		t.Fatalf("error waiting for URL: %v", err)
	}

	return page, context
}
