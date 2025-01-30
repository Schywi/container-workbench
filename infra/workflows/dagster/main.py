# main.py

from dagster import Definitions
from jobs import my_dagster_job
from sensors import argocd_sync_sensor,failure_sensor
defs = Definitions(
    jobs=[my_dagster_job],
    sensors=[argocd_sync_sensor, failure_sensor], 
)
