# ops.py

from dagster import op, Config
import subprocess
from typing import List, Optional

class K6OpConfig(Config):
    image: str
    command: Optional[list] = None  
    args: Optional[list] = None  
    kubeconfig_file: Optional[str] = None  # Make kubeconfig_file optional
    env: object

