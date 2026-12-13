#!/usr/bin/env node
// Build the freellm Go binary for every npm platform package.
//
// One binary serves both modes: the normal gateway (default) and the magpie
// plugin sidecar (-magpie-sidecar). Each npm platform package only contains
// bin/freellm[.exe].
//
//   node scripts/build-binaries.mjs            # all six targets
//   node scripts/build-binaries.mjs --current  # only this machine's target
//   node scripts/build-binaries.mjs --only linux-x64

import { execFileSync } from "node:child_process"
import { chmodSync, existsSync, mkdirSync, statSync } from "node:fs"
import { join, resolve } from "node:path"
import { fileURLToPath } from "node:url"

import { platformPackageName } from "../packages/magpie-freellm/sidecar.mjs"

const root = resolve(fileURLToPath(new URL("..", import.meta.url)))

const TARGETS = [
  { suffix: "win32-x64", goos: "windows", goarch: "amd64" },
  { suffix: "win32-arm64", goos: "windows", goarch: "arm64" },
  { suffix: "linux-x64", goos: "linux", goarch: "amd64" },
  { suffix: "linux-arm64", goos: "linux", goarch: "arm64" },
  { suffix: "darwin-x64", goos: "darwin", goarch: "amd64" },
  { suffix: "darwin-arm64", goos: "darwin", goarch: "arm64" },
]

function selectTargets() {
  if (process.argv.includes("--current")) {
    const current = platformPackageName()
    if (!current) {
      throw new Error(`当前平台 ${process.platform}-${process.arch} 没有对应的 npm 平台包`)
    }
    return TARGETS.filter((target) => `@zhuweiyou/freellm-${target.suffix}` === current)
  }
  const index = process.argv.indexOf("--only")
  if (index >= 0) {
    const suffix = process.argv[index + 1]
    const target = TARGETS.find((item) => item.suffix === suffix)
    if (!target) throw new Error(`未知目标 ${suffix}，可选：${TARGETS.map((t) => t.suffix).join(", ")}`)
    return [target]
  }
  return TARGETS
}

const targets = selectTargets()

for (const target of targets) {
  const dirName = `freellm-${target.suffix}`
  const pkg = `@zhuweiyou/${dirName}`
  const pkgDir = join(root, "packages", dirName)
  if (!existsSync(join(pkgDir, "package.json"))) {
    throw new Error(`缺少平台包 ${pkg}`)
  }
  const binDir = join(pkgDir, "bin")
  mkdirSync(binDir, { recursive: true })
  const binName = target.goos === "windows" ? "freellm.exe" : "freellm"
  const out = join(binDir, binName)

  process.stdout.write(`building ${pkg} (${target.goos}/${target.goarch}) ... `)
  execFileSync(
    "go",
    ["build", "-trimpath", "-ldflags", "-s -w", "-o", out, "./cmd/freellm"],
    {
      cwd: root,
      env: { ...process.env, CGO_ENABLED: "0", GOOS: target.goos, GOARCH: target.goarch },
      stdio: ["ignore", "ignore", "inherit"],
    },
  )
  chmodSync(out, 0o755)
  const size = (statSync(out).size / 1024 / 1024).toFixed(1)
  process.stdout.write(`${size} MB\n`)
}

process.stdout.write(`done: ${targets.length} target(s)\n`)
