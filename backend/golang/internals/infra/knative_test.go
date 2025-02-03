package infra

import (
    "context"
    "fmt"
    "testing"
   // "time"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
   // "knative.dev/serving/pkg/apis/serving/v1"
   // knclientset "knative.dev/serving/pkg/client/clientset/versioned"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
   // "k8s.io/client-go/kubernetes/fake"
   // knfake "knative.dev/serving/pkg/client/clientset/versioned/fake"
)

func setupTestKnativeClient() *KnativeClient {
   // fakeClient := knfake.NewSimpleClientset()
   // &KnativeClient{client: client}
    client, err := NewKnativeClient()
    if err != nil {
        panic(err)
    }
    return client
}

func TestKnativeClient(t *testing.T) {
    t.Skip()
    t.Run("Given: A new Knative service client", func(t *testing.T) {
        knClient := setupTestKnativeClient()
        ctx := context.Background()
        serviceName := "test-service"

        t.Run("When: Creating a Knative service", func(t *testing.T) {
            url, err := knClient.CreateService(ctx, serviceName)

            fmt.Print("Response", url)
            t.Run("Then: The service should be created successfully", func(t *testing.T) {
                assert.NoError(t, err)
                assert.NotEmpty(t, url)
            })
        })

        t.Run("When: Fetching the created service", func(t *testing.T) {
            svc, err := knClient.client.ServingV1().Services("default").Get(ctx, serviceName, metav1.GetOptions{})

            t.Run("Then: The service should exist in the cluster", func(t *testing.T) {
                require.NoError(t, err)
                assert.Equal(t, serviceName, svc.Name)
            })
        })


        t.Run("When: Creating a service that already exists", func(t *testing.T) {
            _, err := knClient.CreateService(ctx, serviceName)

            t.Run("Then: Creating a duplicate service should fail", func(t *testing.T) {
                assert.Error(t, err)
            })
        })

        t.Run("When: Deleting the created service", func(t *testing.T) {
            err := knClient.DeleteService(ctx, serviceName)

            t.Run("Then: The service should be deleted successfully", func(t *testing.T) {
                assert.NoError(t, err)

                _, err := knClient.client.ServingV1().Services("default").Get(ctx, serviceName, metav1.GetOptions{})
                assert.Error(t, err)
            })
        })


        t.Run("When: Deleting a non-existent service", func(t *testing.T) {
            err := knClient.DeleteService(ctx, "non-existent-service")

            t.Run("Then: Deletion should fail gracefully", func(t *testing.T) {
                assert.Error(t, err)
            })
        })
    })
}
