#!/usr/bin/env node
// 三端共享工具层同步：packages/shared/src/*.js → 各端 src/shared/*.js
//
// 用法：node scripts/sync-shared.mjs（或 make sync-shared）
// 修改共享实现后必须重跑；忘跑会由 backend/internal/guard/shared_sync_test.go 在 make test 里报红。
//
// 生成文件带三行头（自动生成标记 / 源路径 / sha256），护栏用 sha256 判定「是不是源文件的副本」，
// 因此手改生成文件必然被发现，而不是靠自觉。
import crypto from 'node:crypto'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const SCRIPTS_DIR = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.resolve(SCRIPTS_DIR, '..')
const SOURCE_DIR = path.join(ROOT, 'packages/shared/src')

const TARGET_DIRS = [
  'frontend/src/shared',
  'mobile/src/shared',
  'miniapp/src/shared',
]

export function sha256(text) {
  return crypto.createHash('sha256').update(text, 'utf8').digest('hex')
}

export function headerFor(relPath, hash) {
  return `// AUTO-GENERATED FILE. DO NOT EDIT.\n// source: ${relPath}\n// sha256: ${hash}\n\n`
}

function listSources() {
  return fs
    .readdirSync(SOURCE_DIR)
    .filter((f) => f.endsWith('.js'))
    .sort()
}

function main() {
  if (!fs.existsSync(SOURCE_DIR)) {
    console.error(`找不到共享源目录：${path.relative(ROOT, SOURCE_DIR)}`)
    process.exitCode = 1
    return
  }

  const files = listSources()
  if (files.length === 0) {
    console.error('共享源目录下没有任何 .js 文件')
    process.exitCode = 1
    return
  }

  let written = 0
  let unchanged = 0

  for (const target of TARGET_DIRS) {
    const targetDir = path.join(ROOT, target)
    fs.mkdirSync(targetDir, { recursive: true })

    // 清理源里已删除的旧生成文件，避免各端残留过时实现
    for (const existing of fs.readdirSync(targetDir)) {
      if (existing.endsWith('.js') && !files.includes(existing)) {
        fs.unlinkSync(path.join(targetDir, existing))
      }
    }

    for (const file of files) {
      const relPath = `packages/shared/src/${file}`
      const content = fs.readFileSync(path.join(SOURCE_DIR, file), 'utf8')
      const out = headerFor(relPath, sha256(content)) + content
      const dest = path.join(targetDir, file)

      if (fs.existsSync(dest) && fs.readFileSync(dest, 'utf8') === out) {
        unchanged += 1
        continue
      }
      fs.writeFileSync(dest, out, 'utf8')
      written += 1
    }
  }

  console.log(
    `共享工具层同步完成：${files.length} 个文件 × ${TARGET_DIRS.length} 端（写入 ${written}，未变 ${unchanged}）`
  )
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  main()
}
