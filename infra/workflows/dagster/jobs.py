import os
import time
from ops import  K6OpConfig
from dagster import job, op, Config, Failure, OpExecutionContext
from kubernetes import client, config
from kubernetes.client.rest import ApiException
from typing import Optional


# Helper function to check for pod failure
@op
def check_pod_failure(context: OpExecutionContext, k8s_core_v1, namespace: str, pod_name: str):
    context.log.info("Inside check_pod_failure")

    pod_logs = k8s_core_v1.read_namespaced_pod_log(pod_name, namespace)
    if "error" in pod_logs.lower():
        raise Failure(f"Pod logs {pod_name} encountered an error in . Stopping the Dagster job. Logs {pod_logs}")

    pod_description = k8s_core_v1.read_namespaced_pod(pod_name, namespace)
    for condition in pod_description.status.conditions:
        if condition.type == "Failed":
            raise Failure(f"Pod {pod_name} has failed. Description: {pod_description}")
    

# Dagster operation to wait for pod status
@op
def wait_and_check_k6_pod(context: OpExecutionContext,k8s_core_v1,namespace, job_name):
    context.log.info(f"Waiting 2 minutes for pods from job {job_name} to be created...")
    time.sleep(120)
    try:
        pods = k8s_core_v1.list_namespaced_pod(namespace, label_selector=f"job-name={job_name}")
        if not pods.items:
            raise Failure(f"No pods found for job {job_name}") 

        pod_name = pods.items[0].metadata.name
        pod_phase = pods.items[0].status.phase  # Get the pod status

        context.log.info(f"Pod created: {pod_name} , Phase {pod_phase}")
        handle_k6_pod_status(context,k8s_core_v1,pod_name,pod_phase,namespace)

    except ApiException as e:
        raise Failure(f"Failed to get pod from k6 job: {e}")

# Dagster operation to handle pod status and determine success or failure
@op
def handle_k6_pod_status(context: OpExecutionContext, k8s_core_v1,pod_name: str, pod_phase: str , namespace):
    if pod_phase == "Complete" or pod_phase == "Completed":
        context.log.info(f"K6 test completed successfully for pod {pod_name}.")
    elif pod_phase == "Failed":
        check_pod_failure(context,k8s_core_v1, namespace, pod_name=pod_name)
        raise Failure(f"K6 test failed for pod {pod_name}. Stopping the Dagster job.")
    else:
        context.log.warning(f"Pod {pod_name} is in an unexpected state: {pod_phase}. It may still be running.")

@op
def get_cluster_ip(context: OpExecutionContext,k8s_core_v1, namespace: str) -> Optional[str]:
    service_name = os.getenv("SERVICE_NAME")
    if not value:
        raise Failure(f"Environment variable '{service_name}' is not set.")

    try:
        service = k8s_core_v1.read_namespaced_service(service_name, namespace)
        cluster_ip = service.spec.cluster_ip 

        if not cluster_ip:
            raise Failure(f"No Cluster IP found for service: {service_name}")

        context.log.info(f"Cluster IP for service {service_name}: {cluster_ip}")   
        return service.spec.cluster_ip
    except ApiException as e:
        raise Failure(f"Failed to retrieve Cluster IP for service {service_name}: {e}")

# Helper function to create Kubernetes Job 
@op
def create_k6_job(context: OpExecutionContext,k8s_batch_v1, namespace: str, url: str, job_name: str = "k6-test")-> str:
    job_manifest = {
        "apiVersion": "batch/v1",
        "kind": "Job",
        "metadata": {
            "generateName": job_name
        },
        "spec": {
            "template": {
                "metadata": {"labels": {"app": "k6"}},
                "spec": {
                    "containers": [
                        {
                            "name": "k6",
                            "image": "schwyi/k6",
                            "imagePullPolicy": "IfNotPresent",
                            "env": [{"name": "CLUSTER_IP", "value": url}],
                        }
                    ],
                    "restartPolicy": "Never"
                },
            },
            "backoffLimit": 4,  # Retry up to 4 times
        },
    }

    try:
        response = k8s_batch_v1.create_namespaced_job(body=job_manifest, namespace=namespace)
        context.log.info(f"Job {job_name} created. Status: {response.status}")
        return response.metadata.name
    except ApiException as e:
        raise Failure(f"Failed to create job: {e}")

# Dagster operation to create the Kubernetes job
@op
def create_k6_test_job(context: OpExecutionContext):
    namespace="default"
    
    config.load_incluster_config()
    k8s_batch_v1 = client.BatchV1Api() 
    k8s_core_v1 = client.CoreV1Api()

    url = get_cluster_ip(context,k8s_core_v1, namespace)
    job_name = create_k6_job(context,k8s_batch_v1, namespace, url=url)

    wait_and_check_k6_pod(context,k8s_core_v1,namespace,job_name)


# Dagster job
@job
def my_dagster_job():
    create_k6_test_job()

