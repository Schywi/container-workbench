
install_and_config_prometheus() {
echo "******** Begin prometheus installation ********"
    # Clone the k3s-monitoring repository:
git clone https://github.com/cablespaghetti/k3s-monitoring.git;  cd k3s-monitoring
# Add the Prometheus Helm chart repository:
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts

# Install Prometheus and Grafana:
helm upgrade --install prometheus prometheus-community/kube-prometheus-stack --version 39.13.3 --values kube-prometheus-stack-values.yaml -n prometheus --create-namespace

# Edit the service for Grafana to use a NodePort:
kubectl edit service/prometheus-grafana

## see https://www.davidprat.com/install-k3s-prometheus-and-grafana-in-5-minutes/
echo "******** Check if prometheus is running ********"
kubectl get po -n prometheus
}




install_and_config_grafana() {
echo "******** Begin grafana-dashboard installation ********"
# Add and update the grafana Helm chart repo:
helm repo add grafana https://grafana.github.io/helm-charts
helm repo update
# Install the chart, replacing my-release with your release name:
helm install my-release grafana/grafana-agent-operator -n grafana-dashboard --create-namespace

echo "******** Check if grafana-dashboard is running ********"
# Once you’ve successfully deployed the Helm release, confirm that Agent Operator is up and running
kubectl get po -n grafana-dashboard
}


install_and_config_opentelemetry() {
    echo "******** Begin opentelemetry installation ********"
    # see https://github.com/open-telemetry/opentelemetry-helm-charts
    # https://opentelemetry.io/docs/kubernetes/getting-started/
    # see security issues in https://github.com/open-telemetry/opentelemetry-collector/blob/main/docs/security-best-practices.md#safeguards-against-denial-of-service-attacks
    helm repo add open-telemetry https://open-telemetry.github.io/opentelemetry-helm-charts
    echo "******** Begin installing opentelemetry deployment ********"
    helm install my-opentelemetry-collector open-telemetry/opentelemetry-collector --set mode=deployment --values $OPENTELEMETRY_DEPLOY_VALUE_DIRECTORY -n opentelemetry --create-namespace
    echo "******** Begin installing opentelemetry daemonset ********" 
    helm install my-opentelemetry-collector open-telemetry/opentelemetry-collector --set mode=daemonset --values  $OPENTELEMETRY_DAEMON_VALUE_DIRECTORY -n opentelemetry --create-namespace

    echo "******** Check if opentelemetry is running ********"
    kubectl get po -n opentelemetry
}

install_and_config_loki() {
    echo "******** Begin loki installation ********"
    # see https://grafana.com/docs/loki/latest/setup/install/helm/

    # Add Grafana’s chart repository to Helm:
    helm repo add grafana https://grafana.github.io/helm-charts
    # Update the chart repository:
    helm repo update

    # Deploy the Loki cluster using one of these commands.
    helm install --values $LOKI_VALUE_DIRECTORY loki grafana/loki -n loki --create-namespace

    echo "******** Check if loki is running ********"
    kubectl get po -n loki
}


install_and_config_argo_cd() {
    echo "******** Begin argo-cd installation ********"
    # https://www.opsmx.com/blog/argo-cd-installation-into-kubernetes-using-helm-or-manifest/
    # https://artifacthub.io/packages/helm/argo/argo-cd?modal=install
   # Add repo
   helm repo add argo https://argoproj.github.io/argo-helm
   # ubstakk katest versuib
   helm install my-argo-cd argo/argo-cd --version 5.48.0 -n argo-cd --create-namespace

   echo "******** Check if argo-cd is running ********"
   kubectl get po -n argo-cd
}


install_and_config_grafana_tempo() {
    echo "******** Begin grafana-tempo installation ********"
    #  https://github.com/grafana/helm-charts/tree/main/charts/tempo
    helm repo add grafana https://grafana.github.io/helm-charts
    helm install my-release grafana/tempo -n grafana-tempo --create-namespace

    echo "******** Check if grafana-tempo is running ********"
    kubectl get po -n grafana-tempo
}


install_and_config_chaos_mesh() {
    echo "******** Begin chaos-mesh installation ********"
    # see https://chaos-mesh.org/docs/production-installation-using-helm/
    helm repo add chaos-mesh https://charts.chaos-mesh.org
    helm install chaos-mesh chaos-mesh/chaos-mesh -n=chaos-mesh --set chaosDaemon.runtime=containerd --set chaosDaemon.socketPath=/run/k3s/containerd/containerd.sock --version 2.6.2 -n -n chaos-mesh --create-namespace
    
    echo "******** Check if chaos-mesh is running ********"
    kubectl get po -n chaos-mesh
}


install_and_config_linkerd() {
     echo "******** Begin linkerd installation ********"
    #  see https://linkerd.io/2.14/tasks/install-helm/
    # https://linkerd.io/2.14/getting-started/

    # First generate the root certificate with its private key 
    step certificate create root.linkerd.cluster.local ca.crt ca.key \
--profile root-ca --no-password --insecure

    # Then generate the intermediate certificate and key pair that will be used to sign the Linkerd proxies’ CSR.
    step certificate create identity.linkerd.cluster.local issuer.crt issuer.key \
--profile intermediate-ca --not-after 8760h --no-password --insecure \
--ca ca.crt --ca-key ca.key

    # Passing the certificates to Linkerd . first install the linkerd-crds chart:
  helm install linkerd-crds linkerd/linkerd-crds -n linkerd --create-namespace

  # Then install the linkerd-control-plane chart:
helm install linkerd-control-plane -n linkerd \
  --set-file identityTrustAnchorsPEM=ca.crt \
  --set-file identity.issuer.tls.crtPEM=issuer.crt \
  --set-file identity.issuer.tls.keyPEM=issuer.key \
  linkerd/linkerd-control-plane

  # cjecl tje instalation
echo "******** Check if linkerd is running ********"
    kubectl get po -n linkerd
}

# see labels group https://helm.readthedocs.io/en/latest/using_labels/
{
echo "******** Begin installing observability tools ********"
install_and_config_prometheus
install_and_config_grafana
install_and_config_opentelemetry
install_and_config_loki
install_and_config_argo_cd
install_and_config_grafana_tempo
install_and_config_chaos_mesh
install_and_config_linkerd
echo "******** Observability tools instalation ended ********"
}