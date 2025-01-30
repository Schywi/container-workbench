# jobs.py

from dagster import job, RunConfig, execute_job
from ops import k6_op, run_unit_tests, K6OpConfig
from dotenv import load_dotenv
import os

@job
def my_dagster_job():
    url = os.getenv("URL") 
    if not url:
        raise ValueError("The environment variable 'URL' is not set or is invalid.")
    
    run_config = RunConfig(
        ops={
            "k6_op": K6OpConfig(
                image="schwyi/k6",  # Replace with your Docker image
                command=["k6", "run"],
                env={
                    URL:url
                },
                args=["/scripts/script.js"],  # Replace with your k6 script path
                # kubeconfig_file="path/to/kubeconfig",  # Replace with your kubeconfig path
            )
        }
    )

    execute_job(k6_job, run_config=run_config)

@job
def run_tests_and_job():
    """
    A composite job that first runs unit tests and, if successful,
    runs the main Dagster job.
    """
    run_unit_tests()  # Run tests
    my_dagster_job()  # Run the main job
