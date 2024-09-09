# Use a base image with Python (for Ansible) and utilities
FROM python:3.10-slim

# Set working directory
WORKDIR /workspace

# Install Ansible
RUN pip install --no-cache-dir ansible

ENV ARGO_DIR=infra/helm_charts/charts/argocd
ENV ROOTAPP_DIR=infra/helm_charts/charts/rootapp
ENV DAGSTER_DIR=infra/workflows/dagster
ENV BACKEND_DIR=backend/golang
ENV E2E_TEST_DIR=test/e2e/backend
ENV ANSIBLE_DIR=infra/workflows/ansible

# Copy necessary files
COPY $ARGO_DIR $ARGO_DIR
COPY $ROOTAPP_DIR $ROOTAPP_DIR
COPY $DAGSTER_DIR $DAGSTER_DIR
COPY $BACKEND_DIR $BACKEND_DIR
COPY $E2E_TEST_DIR $E2E_TEST_DIR
COPY $ANSIBLE_DIR $ANSIBLE_DIR



# Entry point for the container
ENTRYPOINT ["ansible-playbook", "${ANSIBLE_DIR}/main.yaml"]
