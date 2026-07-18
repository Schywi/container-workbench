package webapp

import (
	"context"
	"os"
	"testing"
	"time"
)

/*
The browser harness is intended to validate the following flow:
1. Render the primary carousel.
2. Advance through carousel updates.
3. Confirm that status 286 stops htmx polling.
4. Render and interact with the difficulty selector.
5. Validate the session request/response flow.
6. Fetch and render reward content after the session completes.
7. Verify reward carousel updates and edge cases.
*/

func TestReviewSessionPage(t *testing.T) {
	t.Log("TestReviewSessionPage")
	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()                       // Ensure that the context is canceled to release resources
	clusterIp := os.Getenv("CLUSTER_IP") // "http://localhost:8080/"
	t.Log("CLUSTER_IP", clusterIp)
	if clusterIp == "" {
		t.Fatal("Environment variable not set.")
	}
	g := SetupBrowser(clusterIp)
	page, context := g.CreatePage(t)
	defer context.Close()

	tc := &TestContext{t: t, page: page}
	tc.testSuite()
	t.Log("Output")
}
