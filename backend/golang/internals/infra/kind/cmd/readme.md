
## Kind package main "features"
-> be able to spin up multiple clusters (self contained) in parallel and config then
-> be able to install crds, resources, apply manifests and test things
-> be able to config a tmux window for each cluster
-> destroy everything when time runs out



## Kserve testing
-> we need to build the image to be passed for kserve
-> we need to be able to test it oustide and inside the k8 cluster
-> on kind the workflow should build the image and use the local image instead of dockerhub image


## HOw to test kserve

There is 2 main tests:
- the inference http server (easier)
- the cluster integration (tricky)

-> on backed/mlops/kserve dir

Run tilt up to test the image and inference on docker (uses docker compose)
To test the kserve integration on a cluter , use the kind cluster and tilt
but we need to change the tilt config to use local images (can take a bit to setup)
 -> there is a lot of ways to test it
 - simple: kubectl apply -F
   others: we can use k8s_kind (has problems with Crds)
   - we can install the image repository on the cluster (need to config things , take time)
