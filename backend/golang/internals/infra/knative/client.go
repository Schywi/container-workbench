package knative

import (
    "context"
    "fmt"
    "time"
    "math/rand"

    servingv1 "knative.dev/serving/pkg/apis/serving/v1"
    knclientset "knative.dev/serving/pkg/client/clientset/versioned"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    corev1 "k8s.io/api/core/v1"
    apierrors "k8s.io/apimachinery/pkg/api/errors" 
     _ "knative.dev/serving/pkg/client/clientset/versioned/scheme"

    "github.com/Schywi/containers-foundation/backend/golang/internals/helpers" 
)



type KnativeClient struct {
    
    client knclientset.Interface
}




// NewKnativeClient initializes a Knative client.
func NewKnativeClient() (*KnativeClient, error) {
    config, err := helpers.GetKubeConfig()

   
    if err != nil {
        return nil, fmt.Errorf("failed to load Kubernetes config: %w", err)
    }

    client, err := knclientset.NewForConfig(config)
    if err != nil {
        return nil, fmt.Errorf("failed to create Knative client: %w", err)
    }

    return &KnativeClient{client: client}, nil
}



// CreateService creates a Knative service and returns its URL
func (k *KnativeClient) CreateService(ctx context.Context, name string) (string, error) {
    
    service := &servingv1.Service{
        ObjectMeta: metav1.ObjectMeta{
            Name:    name,
            Namespace: "default",
        },
        Spec: servingv1.ServiceSpec{
            ConfigurationSpec: servingv1.ConfigurationSpec{
                Template: servingv1.RevisionTemplateSpec{
                    
                    Spec: servingv1.RevisionSpec{
                        PodSpec: corev1.PodSpec{
                            Containers: []corev1.Container{
                                {
                                    Name:  "example-container", // required: container must have a name
                                    Image: "busybox",
                                    Args:  []string{"httpd", "-f", "-p", "8080"},
                                },
                            },
                        },
                        
                    },
                },
            },
        },
    }

    svc, err := k.client.ServingV1().Services("default").Create(ctx, service, metav1.CreateOptions{})
    if err != nil {
        return "", fmt.Errorf("failed to create Knative service: %w", err)
    }

    // this is not right 
    for i := 0; i < 10; i++ {
        svc, err = k.client.ServingV1().Services("default").Get(ctx, name, metav1.GetOptions{})
        if err == nil && svc.Status.URL != nil {
            return svc.Status.URL.String(), nil
        }
        time.Sleep(2 * time.Second)
    }
    return "", fmt.Errorf("service URL not available")
}


// DeleteService removes a Knative service and verifies its deletion.
func (k *KnativeClient) DeleteService(ctx context.Context, serviceName string) error {
    if err := k.client.ServingV1().Services("default").Delete(ctx, serviceName, metav1.DeleteOptions{}); err != nil {
        return fmt.Errorf("failed to delete Knative service %s: %w", serviceName, err)
    }
    return k.waitForDeletion(ctx, serviceName)
}

// waitForDeletion checks if the service is deleted using exponential backoff.
func (k *KnativeClient) waitForDeletion(ctx context.Context, serviceName string) error {
    maxRetries := 4
    baseDelay := time.Second * 45

    for i := 0; i < maxRetries; i++ {
        _, err := k.client.ServingV1().Services("default").Get(ctx, serviceName, metav1.GetOptions{})
        if err != nil {
            if apierrors.IsNotFound(err) {
                return nil // Service deleted
            }
            return fmt.Errorf("error checking Knative service deletion: %w", err)
        }
        fmt.Print("retry-", i)
        // Exponential backoff: delay doubles each iteration.
        backoff := baseDelay * (1 << i) // Doubles each time (2s, 4s, 8s, ...)
        jitter := time.Duration(rand.Int63n(int64(backoff / 2))) // Jitter up to 50% of backoff
        time.Sleep(backoff + jitter)
    }

    return fmt.Errorf("knative service %s still exists after %d attempts", serviceName, maxRetries)
}

