#!/bin/sh
set -eu

# 启动容器内本地 Valkey（仅监听回环、无持久化、限制 64MB 内存并启用 LRU 淘汰）。
start_local_valkey() {
  if [ "$(id -u)" = "0" ]; then
    su-exec sub2api valkey-server \
      --bind 127.0.0.1 \
      --port 6379 \
      --protected-mode yes \
      --daemonize yes \
      --pidfile /tmp/valkey.pid \
      --logfile "" \
      --save "" \
      --appendonly no \
      --maxmemory 64mb \
      --maxmemory-policy allkeys-lru \
      --dir /tmp
  else
    valkey-server \
      --bind 127.0.0.1 \
      --port 6379 \
      --protected-mode yes \
      --daemonize yes \
      --pidfile /tmp/valkey.pid \
      --logfile "" \
      --save "" \
      --appendonly no \
      --maxmemory 64mb \
      --maxmemory-policy allkeys-lru \
      --dir /tmp
  fi
}

start_local_valkey

# 等待本地 Valkey 就绪（最多 5 秒）
i=0
while [ "$i" -lt 50 ]; do
  if [ "$(valkey-cli -h 127.0.0.1 -p 6379 ping 2>/dev/null || true)" = "PONG" ]; then
    break
  fi
  i=$((i + 1))
  sleep 0.1
done

if [ "$(valkey-cli -h 127.0.0.1 -p 6379 ping 2>/dev/null || true)" != "PONG" ]; then
  echo "local valkey failed to become ready on 127.0.0.1:6379" >&2
  exit 1
fi

# 覆写 Redis 连接环境变量为本地回环实例（unset 清除旧凭据以兼容 Viper AllowEmptyEnv=false）
unset REDIS_USERNAME REDIS_PASSWORD
export REDIS_HOST="127.0.0.1"
export REDIS_PORT="6379"
export REDIS_DB="0"
export REDIS_ENABLE_TLS="false"
export REDIS_POOL_SIZE="64"
export REDIS_MIN_IDLE_CONNS="4"

# NeedToken 单容器实例降频与只读缓存默认值（允许通过外部环境变量覆写）
export GATEWAY_SCHEDULING_OUTBOX_POLL_INTERVAL_SECONDS="${GATEWAY_SCHEDULING_OUTBOX_POLL_INTERVAL_SECONDS:-15}"
export NEEDTOKEN_AUTH_INVALIDATION_POLL_INTERVAL_SECONDS="${NEEDTOKEN_AUTH_INVALIDATION_POLL_INTERVAL_SECONDS:-15}"
export NEEDTOKEN_SETTING_CACHE_TTL_SECONDS="${NEEDTOKEN_SETTING_CACHE_TTL_SECONDS:-30}"
export NEEDTOKEN_AUDIT_SKIP_OPS_GET="${NEEDTOKEN_AUDIT_SKIP_OPS_GET:-true}"

exec /app/docker-entrypoint.sh "$@"
