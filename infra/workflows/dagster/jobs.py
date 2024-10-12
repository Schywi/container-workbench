 
import os
import time
import logging
from ops import  K6OpConfig
from dagster import job, op, Config, Failure
from kubernetes import client, config
from kubernetes.client.rest import ApiException
from typing import Optional

# Configure logging
logging.basicConfig(level=logging.INFO)

"""
# Helper function to get pod status
def get_pod_status(k8s_core_v1, namespace: str, label_selector: str = "app=k6"):
    pods = k8s_core_v1.list_namespaced_pod(namespace, label_selector=label_selector).items
    if not pods:
        raise Failure("No pods found for K6 deployment.")
    
    pod_name = pods[0].metadata.name
    pod_status = k8s_core_v1.read_namespaced_pod_status(pod_name, namespace)
    return pod_name, pod_status.status.phase

# Helper function to check for pod failure
def check_pod_failure(k8s_core_v1, namespace: str, pod_name: str):
    pod_logs = k8s_core_v1.read_namespaced_pod_log(pod_name, namespace)
    if "error" in pod_logs.lower():
        logging.error(f"Error found in pod logs: {pod_logs}")
        raise Failure(f"Pod {pod_name} encountered an error. Stopping the Dagster job.")

    pod_description = k8s_core_v1.read_namespaced_pod(pod_name, namespace)
    if any(condition.type == "Failed" for condition in pod_description.status.conditions):
        logging.error(f"Pod {pod_name} has failed. Stopping the Dagster job.")
        raise Failure(f"Pod {pod_name} has failed.")
"""

"""
# Dagster operation to wait for pod status
@op
def wait_and_check_k6_pod():
    k8s_core_v1 = client.CoreV1Api()

    logging.info("Waiting for 2 minutes before checking pod status...")
    time.sleep(120)  # Wait for 2 minutes

    pod_name, pod_phase = get_pod_status(k8s_core_v1, namespace="default")
    logging.info(f"Pod {pod_name} is in phase: {pod_phase}")

    return pod_name, pod_phase

# Dagster operation to handle pod status and determine success or failure
@op
def handle_k6_pod_status(pod_name: str, pod_phase: str):
    k8s_core_v1 = client.CoreV1Api()

    if pod_phase == "Succeeded":
        logging.info(f"K6 test completed successfully for pod {pod_name}.")
    elif pod_phase == "Failed":
        check_pod_failure(k8s_core_v1, namespace="default", pod_name=pod_name)
        raise Failure(f"K6 test failed for pod {pod_name}. Stopping the Dagster job.")
    else:
        logging.warning(f"Pod {pod_name} is in an unexpected state: {pod_phase}. It may still be running.")
"""

# Helper function to create Kubernetes Job 
@op
def create_k6_job(k8s_batch_v1, namespace: str, url: str, job_name: str = "k6-test"):
    job_manifest = {
        "apiVersion": "batch/v1",
        "kind": "Job",
        "metadata": {
            "generateName": job_name
        },
        "spec": {
            "hostNetwork": "true",
            "template": {
                "metadata": {"labels": {"app": "k6"}},
                "spec": {
                    "containers": [
                        {
                            "name": "k6",
                            "image": "schwyi/k6",
                            "env": [{"name": "URL", "value": url}],
                        }
                    ],
                    "restartPolicy": "Never"
                },
            },
            "backoffLimit": 4,  # Retry up to 4 times
        },
    }

    try:
        response = k8s_batch_v1.create_namespaced_job(
            body=job_manifest, namespace=namespace
        )
        logging.info(f"Job {job_name} created. Status: {response.status}")
    except ApiException as e:
        logging.error(f"Exception when creating job: {e}")
        raise Failure(f"Failed to create job: {e}")

# Dagster operation to create the Kubernetes job
@op
def create_k6_test_job():
    url = os.getenv("URL")
    if not url:
        raise ValueError("The environment variable 'URL' is not set or is invalid.")

    config.load_incluster_config()
    k8s_batch_v1 = client.BatchV1Api() 
   
    # Create the job
    create_k6_job(k8s_batch_v1, namespace="default", url=url)


# Dagster job
@job
def my_dagster_job():
    # 1. Create the K6 test job
    create_k6_test_job()

    # 2. Wait and check the K6 pod status
   # pod_name, pod_phase = wait_and_check_k6_pod()

    # 3. Handle the K6 pod status
   # handle_k6_pod_status(pod_name, pod_phase)
