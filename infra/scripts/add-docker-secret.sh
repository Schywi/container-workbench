kubectl create secret docker-registry dockerhub-secret 
/ --docker-username=$DOCKER_USERNAME
/ --docker-password=$DOCKER_PASSWORD
/ --docker-email=$DOCKER_EMAIL