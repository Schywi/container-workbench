from dagster import sensor, RunRequest, SkipReason
from dagster import run_failure_sensor, SensorEvaluationContext, RunFailureSensorContext
from jobs import my_dagster_job
import requests
import os

# ARGOCD_SERVER = os.getenv("ARGOCD_SERVER")
ARGOCD_USERNAME =  "admin" # os.getenv("ARGOCD_USERNAME")
ARGOCD_PASSWORD =  os.getenv("ARGOCD_PASSWORD")
ARGOCD_SERVER = "https://argocd-server.default.svc.cluster.local"



@sensor(job=my_dagster_job)
def argocd_sync_sensor(context):
    context.log.info("argocd_sync_sensor")
    try: 
        response = requests.get(f"{ARGOCD_SERVER}/api/v1/applications/backend", headers={"Authorization": f"Bearer {get_argocd_token()}"})
        context.log.info(f"response {response}")
        response.raise_for_status()
        app_status = response.json()
        context.log.info(f"app_status {app_status}")
        # Check if the application status is "Synced"
        if app_status['status']['sync']['status'] == "Synced":
            return RunRequest(run_key="run-backend", run_config={})
        else:
            return SkipReason("ArgoCD app is not synced.")
    
    except Exception as e:
        context.log.error(f"Failed to check ArgoCD sync status: {str(e)}")
        return SkipReason(f"Error in ArgoCD sync check: {str(e)}")


@run_failure_sensor(monitored_jobs=[my_dagster_job])
def failure_sensor(context: RunFailureSensorContext):
    context.log.info("Failure_sensor")
    # This sensor triggers when the specified job fails
    if context.dagster_run.job_name == "my_dagster_job":
        context.log.info("Dagster job failed; updating ArgoCD application status to Degraded.")
        set_argocd_app_status("backend", "Degraded")

def get_argocd_token():
    url = f"{ARGOCD_SERVER}/api/v1/session"
    if not ARGOCD_PASSWORD:
        raise Failure("No password found")
    payload = {"username": ARGOCD_USERNAME, "password": ARGOCD_PASSWORD}
    response = requests.post(url, json=payload)
    response.raise_for_status()
    return response.json()["token"]

def set_argocd_app_status(application_name, status="Degraded"):
    token = get_argocd_token()
    headers = {"Authorization": f"Bearer {token}"}
    url = f"{ARGOCD_SERVER}/api/v1/applications/{application_name}"

    payload = {
        "metadata": {
            "annotations": {
                "dagsterFailure": "true" if status == "Degraded" else "false"
            }
        }
    }
  
    response = requests.put(url, headers=headers, json=payload)
    response.raise_for_status()
