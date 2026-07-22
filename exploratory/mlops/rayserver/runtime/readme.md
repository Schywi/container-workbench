This runtime folder preserves the local execution notes that were used during the Ray Serve exploration.

References:
- Local setup discussion: https://discuss.ray.io/t/what-is-best-practice-for-local-setup/6507/4
- Example project: https://github.com/MarvinSt/ray-docker-compose/blob/master/ray_test.py

Open questions preserved from the exploration:
- whether a dedicated Kubernetes `Deployment` is necessary for this runtime shape
- whether Ray Serve should remain the deployment boundary or hand off to another orchestrator such as Knative
