// Thin fetch of a channel's built-in magpie model table from the freellm
// sidecar control process.
//
// All model data and shaping live in Go: the per-channel built-in tables
// (internal/opencode/models.go, internal/kilo/models.go) plus internal/catalog.
// The control endpoint does not start a gateway instance, so listing models is
// independent of subscriptions and network access. This file only grabs the
// ready-made table; it does not know model names, contexts, modalities or
// capabilities.

export async function read(control, channel, { timeoutMs = 15_000 } = {}) {
  if (!control?.port || !control?.key || !channel) return null
  try {
    const res = await fetch(
      `http://127.0.0.1:${control.port}/models?channel=${encodeURIComponent(channel)}`,
      {
        headers: { accept: "application/json", "x-magpie-key": control.key },
        signal: AbortSignal.timeout(timeoutMs),
      },
    )
    if (!res.ok) return null
    const payload = await res.json()
    const table = payload?.models
    if (!table || typeof table !== "object") return null
    return Object.keys(table).length ? table : null
  } catch {
    return null
  }
}
