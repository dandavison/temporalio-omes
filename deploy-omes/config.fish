# Configuration for OMES worker and executor scripts
# Edit the values below for your environment

set -x cell "s-saa-cogs-classic"
set -x ns "s-saa-cogs-classic"
set -x runid "run-1"
set -x scenario "workflow_with_single_activity"
set -x omes_image_tag "838ef3b-go-1.41.1"

# ECR registry for OMES images (mirrored from Docker Hub via skopeo)
set -x omes_ecr_registry "450777629615.dkr.ecr.us-west-2.amazonaws.com/omes"

# Auth: "mtls" (uses /certs volume) or "api_key" (uses k8s secret)
set -x auth_method "api_key"

# API gateway endpoint (used with api_key auth)
set -x api_gateway "us-west-2.aws.api.tmprl-test.cloud:7233"

# Worker tuning (passed to run-worker with worker- prefix)
set -x max_concurrent_activity_pollers 1000
set -x max_concurrent_activities 1000
set -x max_concurrent_workflow_pollers 1000
set -x max_concurrent_workflow_tasks 1000

# Executor load parameters
set -x duration "6h"
set -x max_concurrent 1000
set -x max_iterations_per_second 1330
set -x payload_size 10240
