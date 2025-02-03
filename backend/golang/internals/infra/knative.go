package infra

import (
    "context"
    "fmt"
    "time"
   
    servingv1 "knative.dev/serving/pkg/apis/serving/v1"
    knclientset "knative.dev/serving/pkg/client/clientset/versioned"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    corev1 "k8s.io/api/core/v1"
     _ "knative.dev/serving/pkg/client/clientset/versioned/scheme"

     "go_fullstack/internals/helpers"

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
func (k *KnativeClient) CreateService(ctx context.Context, serviceName string) (string, error) {
    service := &servingv1.Service{
        ObjectMeta: metav1.ObjectMeta{
            Name:      serviceName,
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
        svc, err = k.client.ServingV1().Services("default").Get(ctx, serviceName, metav1.GetOptions{})
        if err == nil && svc.Status.URL != nil {
            return svc.Status.URL.String(), nil
        }
        time.Sleep(2 * time.Second)
    }
    return "", fmt.Errorf("service URL not available")
}

// DeleteService removes a Knative service
func (k *KnativeClient) DeleteService(ctx context.Context, serviceName string) error {
    return k.client.ServingV1().Services("default").Delete(ctx, serviceName, metav1.DeleteOptions{})
}
