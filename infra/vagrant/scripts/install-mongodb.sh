install_mongosh(){
    echo "******** Begin mongosh installation ********"
    sudo apt-get install gnupg
    wget -qO- "https://www.mongodb.org/static/pgp/server-7.0.asc" | sudo tee /etc/apt/trusted.gpg.d/server-7.0.asc
    # Ubuntu 22.04 (Jammy)
    echo "deb [ arch=amd64,arm64 ] "https://repo.mongodb.org/apt/ubuntu" jammy/mongodb-org/7.0 multiverse" | sudo tee /etc/apt/sources.list.d/mongodb-org-7.0.list
    sudo apt-get update

    ## Install the mongosh package.
    sudo apt-get install -y mongodb-mongosh
    echo "******** Check mongosh version ********"
    mongosh --version
}

# see https://github.com/mongodb/mongodb-kubernetes-operator/blob/master/docs/deploy-configure.md
install_and_config_mongodb(){
    # need to access current folder in vagrant to install Replicaset
    echo "******** Begin mongodb-operator installation ********"
    # install mongodb-community operator
    helm repo add mongodb "https://mongodb.github.io/helm-charts"
    helm install community-operator mongodb/community-operator --namespace mongodb [--create-namespace] --set operator.watchNamespace="mongodb"

    # Deploy replicaset
    kubectl apply -f templates/Replicaset.yaml --namespace mongodb
    kubectl get mongodbcommunity --namespace mongodb

    # Check secrets
    kubectl get secret my-user-password -n mongodb \
-o json | jq -r '.data | with_entries(.value |= @base64d)'

    #  the Operator no longer requires the user's secret.  
    # see https://github.com/mongodb/mongodb-kubernetes-operator/blob/master/docs/users.md
    # kubectl delete secret  my-user-password --namespace mongodb

    # echo "******** Secure mongodb connection ********"
    # To secure connections to MongoDBCommunity resources with TLS using cert-manager:
    # helm repo add jetstack https://charts.jetstack.io
    # helm repo update

    # helm install cert-manager jetstack/cert-manager --namespace cert-manager \ --create-namespace --set installCRDs=true    

    # helm upgrade --install community-operator mongodb/community-operator \ --namespace mongodb --set resource.tls.useCertManager=true \ --set createResource=true --set resource.tls.enabled=true \ --set namespace=mongodb --create-namespace

    ## Test your connection over TLS 
    # kubectl exec -it mongodb-replica-set -c mongod -- bash
    # mongosh --tls --tlsCAFile /var/lib/tls/ca/ca.crt --tlsCertificateKeyFile \ /var/lib/tls/server/*.pem \ --host <mongodb-replica-set>.<mongodb-replica-set>-svc.<namespace>.svc.cluster.local

# To connect to the mongodb pod with connection string
# mongosh "mongodb+srv://<username>:<password>@example-mongodb-svc.mongodb.svc.cluster.local/admin?ssl=true"
 }