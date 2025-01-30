# ops.py

from dagster import op
import subprocess

class K6OpConfig(Config):
    image: str
    command: list
    args: list
    kubeconfig_file: str
    env: object

@op
def run_unit_tests(context):
    """
    Run the unit tests for the Definitions.py file using pytest.
    If the tests fail, the pipeline stops.
    """
    try:
        # Run pytest as a subprocess
        result = subprocess.run(["pytest", "test_definitions.py"], capture_output=True, text=True)
        context.log.info(result.stdout)
        result.check_returncode()  # Raises CalledProcessError if return code is non-zero
    except subprocess.CalledProcessError as e:
        context.log.error(f"Tests failed: {e.stderr}")
        raise  # Reraise the exception to stop the pipeline

