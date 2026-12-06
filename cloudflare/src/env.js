import { isEdgeOnlyEnvKey } from "./admin_gate.js";

// Cloudflare Container 启动命令：先拉起容器内本地 Valkey，再交回原入口脚本。
export const START_COMMAND = [
  "/usr/local/bin/cloudflare-entrypoint.sh",
  "/app/sub2api",
];

// Copy Worker vars and wrangler secrets through as container environment.
// Non-string bindings, such as the Durable Object namespace, are not env vars.
export function containerEnv(env) {
  const passed = {};
  for (const [key, value] of Object.entries(env ?? {})) {
    if (typeof value === "string" && !isEdgeOnlyEnvKey(key)) {
      passed[key] = value;
    }
  }
  return passed;
}
