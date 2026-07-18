#!/bin/bash
# source .venv/bin/activate # to active the virtual enviroment

set -e  # Exit on errors

# Start Ray in the background -> for development reasons this should not run in the background
ray start --head --port=6379 --redis-shard-ports=6380,6381 --object-manager-port=22345 --node-manager-port=22346 --dashboard-host=0.0.0.0 
# &
# Give Ray some time to initialize
#sleep 5

# Run FastAPI server
#exec python server.py  
