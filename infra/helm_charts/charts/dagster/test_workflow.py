# test_definitions.py

from dagster import execute_job, job
from Definitions import my_dagster_job

def test_k6_op_configuration():
    # Test the k6_op configuration
    result = execute_job(my_dagster_job)
    assert result.success
    assert len(result.op_result_list) == 1  # Ensures one op was run in the job
    assert result.op_result_list[0].op.name == 'k6_op'  # Checks that the op was named 'k6_op'

 
