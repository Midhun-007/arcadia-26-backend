#!/bin/sh
set -e

# Fix permissions on logs (only if it exists, otherwise create it)
if [ ! -d "/app/logs" ]; then
    mkdir -p /app/logs
fi

# Attempt to fix permissions, but ignore if it fails (as non-root)
# We can't use sudo here, so we rely on the host volume or Docker user if possible.
# If running as root, this ensures the app user can write.
if [ "$(id -u)" -eq 0 ]; then
    chown -R appuser:appgroup /app/logs 2>/dev/null || true
fi

# Execute the CMD passed to ENTRYPOINT
exec "$@"
