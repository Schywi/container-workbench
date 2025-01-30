# main.py

from dagster import Definitions
from jobs import my_dagster_job, run_tests_and_job

defs = Definitions(
    jobs=[my_dagster_job, run_tests_and_job],
)
