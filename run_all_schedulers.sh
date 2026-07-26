#!/usr/bin/env bash

# Run one full DASH experiment for every scheduler, sequentially. The
# scheduler-specific client/server logs and PCAPs are written by dash_demo.py
# to docker/logs.
set -euo pipefail

CONTAINER_NAME="${MININET_CONTAINER:-mininet}"
TOPOLOGY_PROFILE="${MPQUIC_TOPOLOGY:-paper-static}"
SCHEDULERS=(rl blest rtt ecf)

if [[ "$(docker inspect --format '{{.State.Running}}' "$CONTAINER_NAME" 2>/dev/null || true)" != "true" ]]; then
    echo "Container '$CONTAINER_NAME' is not running." >&2
    exit 1
fi

for scheduler in "${SCHEDULERS[@]}"; do
    echo "=== Running scheduler: $scheduler (topology: $TOPOLOGY_PROFILE) ==="
    docker exec \
        -e "MPQUIC_TOPOLOGY=$TOPOLOGY_PROFILE" \
        "$CONTAINER_NAME" \
        python dash_demo.py --scheduler "$scheduler"
    echo "=== Finished scheduler: $scheduler ==="
done

echo "All scheduler runs finished. Results are in docker/logs."
