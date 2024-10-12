# main.py

from dagster import Definitions
from jobs import my_dagster_job

defs = Definitions(
    jobs=[my_dagster_job],
)
