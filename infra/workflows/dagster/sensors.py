from dagster import sensor, RunRequest, SkipReason
from dagster import run_failure_sensor, SensorEvaluationContext, RunFailureSensorContext
import requests
import os

@sensor(job=my_dagster_job)
def argocd_sync_sensor(context):
    try:
        response = requests.get(f"{ARGOCD_SERVER}/api/v1/applications/backend", headers={"Authorization": f"Bearer {get_argocd_token()}"})
        response.raise_for_status()
        app_status = response.json()

        # Check if the application status is "Synced"
        if app_status['status']['sync']['status'] == "Synced":
            return RunRequest(run_key="run-backend", run_config={})
        else:
            return SkipReason("ArgoCD app is not synced.")
    
    except Exception as e:
        context.log.error(f"Failed to check ArgoCD sync status: {str(e)}")
        return SkipReason(f"Error in ArgoCD sync check: {str(e)}")



@run_failure_sensor
def handle_job_failure(context: RunFailureSensorContext):
    job_name = context.pipeline_run.pipeline_name

    # Check if the failed job is the one we're monitoring
    if job_name == "my_dagster_job":
        context.log.info("Dagster job failed; updating ArgoCD application status to Degraded.")
        set_argocd_app_status("backend", "Degraded")




ARGOCD_SERVER = os.getenv("ARGOCD_SERVER")
ARGOCD_USERNAME = os.getenv("ARGOCD_USERNAME")
ARGOCD_PASSWORD = os.getenv("ARGOCD_PASSWORD")

def get_argocd_token():
    url = f"{ARGOCD_SERVER}/api/v1/session"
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
