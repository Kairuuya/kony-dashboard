import { spawn, spawnSync } from 'node:child_process'
import { existsSync, readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { parseEnv } from 'node:util'

const mode = process.argv[2] ?? 'all'
if (!['all', 'api', 'web'].includes(mode)) {
  console.error('Usage: node scripts/dev.mjs [api|web]')
  process.exit(1)
}

const root = fileURLToPath(new URL('../', import.meta.url))
const envFile = join(root, 'deploy', '.env')
const fileEnv = existsSync(envFile) ? parseEnv(readFileSync(envFile, 'utf8')) : {}
const apiEnv = { ...fileEnv, ...process.env }
const web = join(root, 'apps', 'web')
const windows = process.platform === 'win32'
const children = []
let stopping = false

function stop(code) {
  if (stopping) return
  stopping = true
  process.exitCode = code
  for (const child of children) {
    if (!child.pid || child.exitCode !== null || child.signalCode !== null) continue
    if (windows) {
      spawnSync('taskkill.exe', ['/PID', String(child.pid), '/T', '/F'], { stdio: 'ignore' })
    } else {
      try {
        process.kill(-child.pid, 'SIGTERM')
      } catch (error) {
        if (error.code !== 'ESRCH') throw error
      }
    }
  }
}

function start(name, command, args, cwd, env) {
  const child = spawn(command, args, { cwd, env, stdio: 'inherit', detached: !windows })
  children.push(child)
  child.on('error', (error) => {
    console.error(`[${name}] ${error.message}`)
    stop(1)
  })
  child.on('exit', (code) => stop(code ?? 1))
}

function resolveGo() {
  if (process.env.KONY_GO) return process.env.KONY_GO
  if (spawnSync('go', ['version'], { stdio: 'ignore' }).status === 0) return 'go'

  const runtime = join(root, '..', '.kony-runtime')
  const executable = join(runtime, 'sdk', 'go', 'bin', windows ? 'go.exe' : 'go')
  if (!existsSync(executable)) throw new Error('Go belum ditemukan. Pasang Go atau set KONY_GO.')
  apiEnv.GOMODCACHE ??= join(runtime, 'gomod')
  apiEnv.GOCACHE ??= join(runtime, 'gocache')
  return executable
}

function resolveVite() {
  const requireWeb = createRequire(join(web, 'package.json'))
  const requireVitest = createRequire(requireWeb.resolve('vitest/package.json'))
  return join(dirname(requireVitest.resolve('vite/package.json')), 'bin', 'vite.js')
}

try {
  if (mode !== 'web' && !apiEnv.DATABASE_URL) {
    throw new Error('DATABASE_URL belum diisi di deploy/.env.')
  }
  const go = mode !== 'web' ? resolveGo() : null
  const vite = mode !== 'api' ? resolveVite() : null
  process.on('SIGINT', () => stop(130))
  process.on('SIGTERM', () => stop(143))
  if (go) start('api', go, ['run', './cmd/api'], join(root, 'apps', 'api'), apiEnv)
  if (vite) {
    const webPort = process.env.KONY_WEB_PORT ?? '8088'
    const env = { ...process.env, KONY_API_PORT: apiEnv.HTTP_PORT ?? '8080' }
    start('web', process.execPath, [vite, '--host', '127.0.0.1', '--port', webPort, '--strictPort'], web, env)
  }
} catch (error) {
  console.error(error.message)
  stop(1)
}
