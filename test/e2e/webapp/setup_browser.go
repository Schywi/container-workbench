package webapp

import (
	"fmt"
	"testing"
	"github.com/playwright-community/playwright-go"
)

type G struct {
	browser playwright.Browser
}
// URL is the  ClusterIp of the service
func SetupBrowser(clusterIp string) G {
	pw, err := playwright.Run()
	if err != nil {
		panic("could not start Playwright: " + err.Error())
	}
	fmt.Print("BeforeChromiunLaunch")
	 
	hostResolver := "--host-resolver-rules=MAP backend.local " + clusterIp
	
	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
        Args: []string{
			hostResolver, // Adjust the hostname and IP
        },
    })
	
	if err != nil {
		panic("could not launch browser: " + err.Error())
	}
	fmt.Print("Browser Ready")

	return G{browser: browser}
}

func (g *G) CreatePage(t *testing.T) (playwright.Page, playwright.BrowserContext) {
	t.Parallel()
    url := "http://backend.local"
	context, err := g.browser.NewContext()
	if err != nil {
		t.Fatalf("could not create context: %v", err)
	}
	context.SetDefaultTimeout(15000)
	page, err := context.NewPage()
	if err != nil {
		t.Fatalf("could not create page: %v", err)
	}
	fmt.Print("Before Goto")
	// Start navigating to the URL
	res, err := page.Goto(url)  // default wait to load
 
	if err != nil {
		t.Log("res", res)
		t.Fatalf("could not go to URL: %v", err)
	}
	fmt.Print("Page Ready")
	return page, context
}
