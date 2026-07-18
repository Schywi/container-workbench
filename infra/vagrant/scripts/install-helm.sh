# {
# curl -fsSL -o get_helm.sh https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3
# chmod 700 get_helm.sh
 # ./get_helm.sh
 # }
{
     echo "******** Install essential linux ********"
     sudo apt-get update
     # sudo apt-get install build-essential linux-headers-$(uname -r) curl -f 
     sudo apt-get install curl -f 
     echo "******** Begin installing helm ********"
     curl "https://raw.githubusercontent.com/helm/helm/master/scripts/get-helm-3" | bash
      echo "******** End installing helm ********"

      ## sudo apt-get install git-all
      ##git config --global user.name "$GIT_USERNAME"
      ##git config --global user.email "$GIT_EMAIL"
      ##git config --global user.password "$GIT_PASSWORD"
      # kubectl create ns frontend,backend,argocd
      # Install helm charts
      # kubectl apply -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml

      # helm dependency build ./charts/argocd - correct
      # helm install ./charts/argocd  --generate-name 
      # helm uninstall

    

      # git clone https://github.com/Schywi/containers-foundation.git infraestructure/helm_charts

      # Clone github repository hel charts
     # git clone https://github.com/devopsjourney1/helm-webapp.git
      #cd helm-webapp
     # cd solution
     # helm install mywebapp-release webapp1/ 



      # obs: execute git clone to populate the files inside the VM guest addition do not work
}
     
