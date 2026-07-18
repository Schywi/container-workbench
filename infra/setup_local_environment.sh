# Update the base system packages.
sudo apt-get update
sudo apt-get upgrade -y

# Install Python 3 and the required package tooling.
sudo apt-get install -y python3 python3-pip curl apt-transport-https ca-certificates gnupg vim

# Install Ansible.
 UBUNTU_CODENAME=jammy
 wget -O- "https://keyserver.ubuntu.com/pks/lookup?fingerprint=on&op=get&search=0x6125E2A8C77F2818FB7BD15B93C4A3FD7BB9C367" | sudo gpg --dearmour -o /usr/share/keyrings/ansible-archive-keyring.gpg
 echo "deb [signed-by=/usr/share/keyrings/ansible-archive-keyring.gpg] http://ppa.launchpad.net/ansible/ansible/ubuntu $UBUNTU_CODENAME main" | sudo tee /etc/apt/sources.list.d/ansible.list
 sudo apt update && sudo apt install ansible

# Install Go.
curl -LO https://golang.org/dl/go1.23.1.linux-amd64.tar.gz && \
     rm -rf /usr/local/go && \
     tar -C /usr/local -xzf go1.23.1.linux-amd64.tar.gz && \
     export PATH=$PATH:/usr/local/go/bin && \
     go version

# Install kubectl.
curl -fsSL https://pkgs.k8s.io/core:/stable:/v1.31/deb/Release.key | sudo gpg --dearmor -o /etc/apt/keyrings/kubernetes-apt-keyring.gpg
sudo chmod 644 /etc/apt/keyrings/kubernetes-apt-keyring.gpg # allow unprivileged APT programs to read this keyring

# This overwrites any existing configuration in /etc/apt/sources.list.d/kubernetes.list.
echo 'deb [signed-by=/etc/apt/keyrings/kubernetes-apt-keyring.gpg] https://pkgs.k8s.io/core:/stable:/v1.31/deb/ /' | sudo tee /etc/apt/sources.list.d/kubernetes.list
sudo chmod 644 /etc/apt/sources.list.d/kubernetes.list 
sudo apt-get update -y
sudo apt-get install -y kubectl

export  KUBECONFIG=./kubeconfig.yaml

# Remove conflicting container packages if they are already installed.
for pkg in docker.io docker-doc docker-compose podman-docker containerd runc; do sudo apt-get remove $pkg; done

# Configure the Docker apt repository.
    sudo install -m 0755 -d /etc/apt/keyrings
    sudo curl -fsSL https://download.docker.com/linux/debian/gpg -o /etc/apt/keyrings/docker.asc
    sudo chmod a+r /etc/apt/keyrings/docker.asc

    # Add the repository to Apt sources:
    echo \
    "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/debian \
    $(. /etc/os-release && echo "$VERSION_CODENAME") stable" | \
    sudo tee /etc/apt/sources.list.d/docker.list > /dev/null
    sudo apt-get update

sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin docker-compose

# Add the current user to the Docker group if non-root access is needed.
sudo usermod -aG docker $USER

nohup dockerd > /var/log/dockerd.log 2>&1 &
sleep 10 
docker-compose up 
# If Docker Compose fails inside a VM, try `docker-compose down --volumes` first.

# Download the Helm installation script.
curl -o /tmp/get_helm.sh https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3


# Install Helm if it is not already present.
#if [ ! -f /usr/local/bin/helm ]; then
 # /bin/sh /tmp/get_helm.sh
#fi

# Clean up the installation script.
#rm -f /tmp/get_helm.sh
sudo sh -c 'echo "172.18.0.2 argocd.localhost dagster.localhost backend.localhost" >> /etc/hosts'
# Node IP mapping for local hostnames.

# If Dagster fails after the pods come up, restart CoreDNS in the kube-system namespace.
# `kubectl rollout restart deployment coredns -n kube-system`

# Install Argo CD so private Git repository access works in local environments.
curl -sSL -o argocd-linux-amd64 https://github.com/argoproj/argo-cd/releases/latest/download/argocd-linux-amd64
sudo install -m 555 argocd-linux-amd64 /usr/local/bin/argocd
rm argocd-linux-amd64

curl -fsSL https://raw.githubusercontent.com/tilt-dev/tilt/master/scripts/install.sh | bash


## Live reload for Go.
sudo apt install -y snapd 
go install github.com/air-verse/air@latest
sudo snap install go  --classic  # Restart the shell afterward with `exec "$SHELL" -l`.
export PATH=$PATH:$(go env GOPATH)/bin ## Add the Go bin directory to PATH.
go install github.com/a-h/templ/cmd/templ@latest
air -c .air.toml
# go get -u github.com/a-h/templ

# Update Docker Compose.
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose
docker-compose down
docker-compose rm -f
docker-compose up --build -d
sudo apt-get update
sudo apt-get install docker-compose-plugin


