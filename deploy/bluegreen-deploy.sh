#!/usr/bin/env bash
set -euo pipefail
export MSYS_NO_PATHCONV=1

# Zero-downtime Blue-Green deployment script for kony-dashboard.
# Required env: IMAGE_TAG (and GHCR_OWNER for GHCR images, or WEB_IMAGE_BASE/API_IMAGE_BASE overrides).

COMPOSE_FILE="${COMPOSE_FILE:-deploy/compose.bluegreen.yaml}"
ENV_FILE="${ENV_FILE:-deploy/.env}"
SLOT_FILE="deploy/.active_slot"
TAG_FILE="deploy/.deployed_image_tag"
EDGE_CADDYFILE="deploy/.edge.Caddyfile"
SKIP_PULL="${SKIP_PULL:-false}"

if [ -n "${GHCR_OWNER:-}" ]; then
  GHCR_OWNER="${GHCR_OWNER,,}"
  export WEB_IMAGE_BASE="${WEB_IMAGE_BASE:-ghcr.io/${GHCR_OWNER}/kony-web}"
  export API_IMAGE_BASE="${API_IMAGE_BASE:-ghcr.io/${GHCR_OWNER}/kony-api}"
fi

ACTIVE_SLOT="blue"
if [ -f "$SLOT_FILE" ]; then
  ACTIVE_SLOT="$(tr -d '[:space:]' < "$SLOT_FILE")"
fi
if [ "$ACTIVE_SLOT" = "blue" ]; then
  NEXT_SLOT="green"
  export GREEN_IMAGE_TAG="$IMAGE_TAG"
  export BLUE_IMAGE_TAG="${BLUE_IMAGE_TAG:-$( [ -f "$TAG_FILE" ] && tr -d '[:space:]' < "$TAG_FILE" || echo "$IMAGE_TAG" )}"
else
  NEXT_SLOT="blue"
  export BLUE_IMAGE_TAG="$IMAGE_TAG"
  export GREEN_IMAGE_TAG="${GREEN_IMAGE_TAG:-$( [ -f "$TAG_FILE" ] && tr -d '[:space:]' < "$TAG_FILE" || echo "$IMAGE_TAG" )}"
fi
export WORKER_IMAGE_TAG="$IMAGE_TAG"

compose_cmd() {
  docker compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" "$@"
}

write_edge_config() {
  local target_slot="$1"
  cat > "$EDGE_CADDYFILE" <<EOF
:80 {
	header -Server

	handle {
		reverse_proxy web-${target_slot}:80
	}
}
EOF
  compose_cmd exec -T edge caddy reload --config /etc/caddy/Caddyfile
}

wait_slot_ready() {
  local slot="$1"
  for _ in $(seq 1 20); do
    if compose_cmd exec -T "web-${slot}" wget -qO- http://127.0.0.1:80/health/ready >/dev/null 2>&1; then
      return 0
    fi
    sleep 2
  done
  return 1
}

echo "Blue-Green deploy: active=$ACTIVE_SLOT -> next=$NEXT_SLOT (tag=$IMAGE_TAG)"

# Ensure edge is running before cutover.
if [ ! -f "$EDGE_CADDYFILE" ]; then
  cat > "$EDGE_CADDYFILE" <<EOF
:80 {
	header -Server

	handle {
		reverse_proxy web-${ACTIVE_SLOT}:80
	}
}
EOF
fi
case ",${COMPOSE_PROFILES:-}," in
  *,local-db,*|*,local-dev,*) compose_cmd up -d postgres ;;
esac
case ",${COMPOSE_PROFILES:-}," in
  *,local-s3,*|*,local-dev,*) compose_cmd up -d s3 ;;
esac
case ",${COMPOSE_PROFILES:-}," in
  *,tunnel,*) compose_cmd up -d cloudflared ;;
  *)
    if grep -Eq '^CLOUDFLARE_TUNNEL_TOKEN=[^[:space:]]+' "$ENV_FILE" 2>/dev/null; then
      compose_cmd --profile tunnel up -d cloudflared
    fi
    ;;
esac
compose_cmd up -d edge

if [ "$SKIP_PULL" != "true" ]; then
  compose_cmd --profile "$NEXT_SLOT" pull "web-${NEXT_SLOT}" "api-${NEXT_SLOT}" worker
fi

# Start inactive slot while active slot keeps serving traffic (0 downtime).
compose_cmd --profile "$NEXT_SLOT" up -d "api-${NEXT_SLOT}" "web-${NEXT_SLOT}"

if ! wait_slot_ready "$NEXT_SLOT"; then
  echo "New slot '$NEXT_SLOT' failed readiness check before cutover! Active slot '$ACTIVE_SLOT' untouched."
  compose_cmd logs --tail=40 "api-${NEXT_SLOT}" "web-${NEXT_SLOT}" || true
  compose_cmd --profile "$NEXT_SLOT" stop "api-${NEXT_SLOT}" "web-${NEXT_SLOT}" || true
  exit 1
fi

# Zero-downtime cutover via Caddy graceful reload.
if ! write_edge_config "$NEXT_SLOT"; then
  echo "Caddy reload failed! Rolling edge back to '$ACTIVE_SLOT'..."
  write_edge_config "$ACTIVE_SLOT" || true
  compose_cmd --profile "$NEXT_SLOT" stop "api-${NEXT_SLOT}" "web-${NEXT_SLOT}" || true
  exit 1
fi
compose_cmd up -d worker

if ! curl -fsS http://127.0.0.1:8088/health/ready >/dev/null || \
   ! compose_cmd ps --status running --services | grep -qx worker; then
  echo "Post-cutover check failed! Rolling edge back to '$ACTIVE_SLOT'..."
  write_edge_config "$ACTIVE_SLOT" || true
  compose_cmd --profile "$NEXT_SLOT" stop "api-${NEXT_SLOT}" "web-${NEXT_SLOT}" || true
  exit 1
fi

# Drain & stop previous slot.
compose_cmd --profile "$ACTIVE_SLOT" stop "api-${ACTIVE_SLOT}" "web-${ACTIVE_SLOT}" || true
printf '%s\n' "$NEXT_SLOT" > "$SLOT_FILE"
printf '%s\n' "$IMAGE_TAG" > "$TAG_FILE"
echo "Zero-downtime cutover complete: active=$NEXT_SLOT tag=$IMAGE_TAG"
