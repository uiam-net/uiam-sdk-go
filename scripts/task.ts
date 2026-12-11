#!/usr/bin/env node
// task —— uiam-sdk-go 任务总入口：门禁/发版/发布/自检场景一条命令。
// 对齐 unilibs-go 家族工具链口径（../unilibs/unilibs-go/unilibs-go/scripts/task.ts），
// 适配本仓形态：单 module 居仓根（tag 无目录前缀，同 unilibs-iam）。
// TS 零依赖，node ≥22.18 原生执行（类型剥离，无构建无产物）；打包/上传实现在
// 同目录 mpub.ts（mpub 为 x/mod/zip 同源规则的 TS 移植，家族共用蓝本）。
//
// 用法：node scripts/task.ts <场景> [参数…]
//
// 场景：
//   gate            门禁：GOWORK=off 构建 + 全量测试（SDK 零依赖，无外部 module）
//   tag <vX.Y.Z>    在当前 HEAD 打 tag（不推送；tag 永不挪动，已发布版本永不重发）
//   deploy [vX.Y.Z] [--tag]  发布到 goproxy（缺省最新 tag；--tag 缺 tag 先补）
//   ship [vX.Y.Z]   例行发版一条龙：门禁 → 补 tag → 推送 → 发布
//   build [vX.Y.Z]  离线打包自检 → dist/（不触网）
//   verify [vX.Y.Z] 发版前终极演练：打包 → 本地静态服务 → 真实 go 客户端拉取
//   probe           环境体检：node/go/令牌/代理可达/tag 现状
//   help            本帮助
//
// 典型发版：node scripts/task.ts ship v0.4.0
// 环境变量：PROXY_TO（缺省 http://127.0.0.1:9060）/ PUBLISH_TOKEN（或
// scripts/goproxy.env，gitignored 令牌唯一事实源）/ DRY_RUN / SKIP_REMOTE_CHECK。

import { spawn, spawnSync, execSync } from 'node:child_process';
import { createReadStream, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, statSync } from 'node:fs';
import { createServer, type Server } from 'node:http';
import { tmpdir } from 'node:os';
import path from 'node:path';
import process from 'node:process';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const repo = path.resolve(here, '..');
const MODULE = 'code.zhenbei.tech/uiam/sdk-go';
const DRY = process.env.DRY_RUN === '1';

function die(msg: string, code = 2): never {
  console.error(msg);
  process.exit(code);
}
function probe(cmd: string): string {
  try {
    return execSync(cmd, { cwd: repo, encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] });
  } catch {
    return '';
  }
}
function run(cmd: string, ...args: string[]): void {
  if (DRY) {
    console.log(`[dry-run] ${cmd} ${args.join(' ')}`);
    return;
  }
  spawnSync(cmd, args, { cwd: repo, stdio: 'inherit' });
}

function tagTime(tag: string): string {
  return probe(`git log -1 --format=%cI ${tag}`).trim();
}

// 版本解析：无参 → 最新 tag；vX.Y.Z → 钉版本
function resolveVer(arg?: string): string {
  if (arg) {
    if (!/^v\d+\.\d+\.\d+$/.test(arg)) die(`版本须形如 v0.4.0: ${arg}`);
    return arg;
  }
  const t = probe(`git tag --sort=-v:refname -l 'v*'`).trim().split('\n')[0] ?? '';
  if (!t) die('错误: 本仓无任何 tag，无从打包——先 task tag <vX.Y.Z>');
  return t;
}
function requireTag(ver: string): void {
  if (probe(`git rev-parse -q --verify refs/tags/${ver}`).trim() === '') {
    die(`错误: 本地无 tag ${ver}——先 node scripts/task.ts tag ${ver}，或 deploy --tag`);
  }
}

// tag 检出 → mpub 打包（-out 本地树 | -to 上传），返回 mpub 退出码
function packVer(ver: string, out?: string, to?: string, token?: string): number {
  const tag = ver;
  requireTag(tag);
  const work = mkdtempSync(path.join(tmpdir(), 'mpub-build-'));
  try {
    if (DRY) {
      console.log(`[dry-run] git archive ${tag} | tar -x -C ${work}`);
      return 0;
    }
    execSync(`git archive ${tag} | tar -x -C ${work}`, { cwd: repo }); // tag 已过版本号白名单
    const args = [path.join(here, 'mpub.ts'), '-module', MODULE, '-dir', work, '-version', ver, '-time', tagTime(tag)];
    if (to && token) args.push('-to', to, '-token', token);
    else args.push('-out', out ?? die('内部错误: packVer 需要 -out 或 -to'));
    console.log(`>> ${MODULE} ${ver}（${tag}）`);
    return spawnSync(process.execPath, args, { stdio: 'inherit' }).status ?? 1;
  } finally {
    rmSync(work, { recursive: true, force: true });
  }
}

// ---- 场景 ----

function sceneGate(): void {
  const env = { ...process.env, GOWORK: 'off' };
  let rc = spawnSync('go', ['build', './...'], { cwd: repo, env, stdio: 'inherit' }).status ?? 1;
  if (rc === 0) rc = spawnSync('go', ['test', './...'], { cwd: repo, env, stdio: 'inherit' }).status ?? 1;
  if (rc !== 0) die('gate 未过', rc);
  console.log('GATE_PASSED');
}

function sceneTag(ver: string): void {
  if (!/^v\d+\.\d+\.\d+$/.test(ver)) die(`版本须形如 v0.4.0: ${ver}`);
  run('git', 'tag', ver);
  console.log(`已打 tag ${ver} @ ${probe('git rev-parse --short HEAD').trim()}（未推送；deploy 时推送）`);
}

// 令牌/目标：goproxy.env 覆盖环境变量（同 shell set -a; . file 语义）
function loadCreds(): { proxyTo: string; token: string } {
  let proxyTo = process.env.PROXY_TO ?? 'http://127.0.0.1:9060';
  let token = process.env.PUBLISH_TOKEN ?? '';
  const envFile = path.join(here, 'goproxy.env');
  if (existsSync(envFile)) {
    for (const line of readFileSync(envFile, 'utf8').split('\n')) {
      const m = /^([A-Z_]+)=(.*)$/.exec(line.trim());
      if (!m) continue;
      const value = m[2].replace(/^"|"$/g, '');
      if (m[1] === 'PROXY_TO') proxyTo = value;
      else if (m[1] === 'PUBLISH_TOKEN') token = value;
    }
  }
  if (!DRY && !token) die('错误: 请配 PUBLISH_TOKEN（环境变量或 scripts/goproxy.env，模板 goproxy.env.example）');
  return { proxyTo, token };
}

function sceneDeploy(ver: string, withTag: boolean): void {
  if (withTag && probe(`git rev-parse -q --verify refs/tags/${ver}`).trim() === '') sceneTag(ver);
  requireTag(ver);
  // 护栏：tag 须已在 origin（可 SKIP_REMOTE_CHECK=1 离线绕过）
  if (process.env.SKIP_REMOTE_CHECK !== '1') {
    if (probe(`git ls-remote --tags origin refs/tags/${ver}`).trim() === '') {
      run('git', 'push', 'origin', ver);
    }
  }
  const { proxyTo, token } = loadCreds();
  console.log(`==> PROXY_TO=${proxyTo} 发布 ${ver}`);
  const rc = packVer(ver, undefined, proxyTo, token);
  if (rc !== 0) die(`deploy 失败: ${ver}`, rc);
}

function sceneBuild(ver: string): void {
  const dist = path.join(repo, 'dist');
  rmSync(dist, { recursive: true, force: true }); // 每次全新：产物位置恒定 = dist/，只含本次
  const rc = packVer(ver, dist);
  if (rc !== 0) die('build 失败', rc);
  console.log(`\n构建产物: ${dist}/（proxy 树形态 · 未触网）`);
}

// 极简静态文件服务(GET/HEAD,防目录穿越),返回随机端口
function serveDir(dirInput: string): Promise<{ port: number; close: () => Promise<void> }> {
  const dir = path.resolve(dirInput);
  return new Promise(resolve => {
    const server = createServer((req, res) => {
      const rel = decodeURIComponent(new URL(req.url ?? '/', 'http://x').pathname).replace(/^\/+/, '');
      const file = path.resolve(dir, rel);
      const inside = path.relative(dir, file);
      if (inside.startsWith('..') || path.isAbsolute(inside) || !statSync(file, { throwIfNoEntry: false })?.isFile()) {
        res.writeHead(404);
        res.end();
        return;
      }
      res.writeHead(200, { 'Content-Length': statSync(file).size });
      if (req.method === 'HEAD') res.end();
      else createReadStream(file).pipe(res);
    });
    server.listen(0, '127.0.0.1', () => {
      const addr = server.address();
      const port = typeof addr === 'object' && addr ? addr.port : 0;
      resolve({ port, close: () => new Promise<void>(r => { (server as any).closeAllConnections?.(); server.close(() => r()); }) });
    });
  });
}

// verify = 打包到本地代理树 + 静态服务 + 真实 go 客户端拉取（最权威验收,不触生产）
async function sceneVerify(ver: string): Promise<void> {
  const work = mkdtempSync(path.join(tmpdir(), 'mpub-verify-'));
  const tree = path.join(work, 'tree');
  let rc = packVer(ver, tree);
  if (rc !== 0) die('verify 失败: 打包失败', rc);
  const { port, close } = await serveDir(tree);
  const consumer = path.join(work, 'consumer');
  mkdirSync(consumer, { recursive: true });
  try {
    execSync('go mod init verify-scratch', { cwd: consumer });
    // 必须 spawn 异步等：spawnSync 会冻住事件循环，本进程起的静态服务就无人应答，
    // go 客户端等响应、我们等 go 退出——自锁死（服务端 Recv-Q 压着请求无人读即铁证）。
    const want = `${MODULE}@${ver}`;
    const dl = await new Promise<number>((resolveP, rejectP) => {
      const p = spawn('go', ['mod', 'download', want], {
        cwd: consumer,
        stdio: 'inherit',
        env: { ...process.env, GOPROXY: `http://127.0.0.1:${port}`, GONOSUMDB: 'code.zhenbei.tech', GOFLAGS: '-mod=mod', GOWORK: 'off' },
      });
      p.on('error', rejectP);
      p.on('close', code => resolveP(code ?? 1));
    });
    if (dl !== 0) die(`verify 失败: go 客户端未能从本地代理树拉取 ${want}`);
    console.log(`VERIFY_PASSED  ${want}（真实 go 客户端经本地代理树完整拉取,zip 过官方校验）`);
  } finally {
    await close();
    rmSync(work, { recursive: true, force: true });
  }
}

async function sceneProbe(): Promise<void> {
  const ok = (b: boolean, what: string, detail = '') => console.log(`${b ? '✓' : '✗'} ${what}${detail ? `：${detail}` : ''}`);
  const [major, minor] = process.versions.node.split('.').map(Number);
  ok((major === 22 && minor >= 18) || major >= 23, 'node ≥22.18（.ts 原生执行）', process.version);
  ok(probe('go version').trim() !== '', 'go 工具链', probe('go version').trim().split('\n')[0]);
  ok(probe('git rev-parse --git-dir').trim() !== '', 'git 仓', `branch ${probe('git branch --show-current').trim() || '?'} @ ${probe('git rev-parse --short HEAD').trim()}`);
  const envFile = path.join(here, 'goproxy.env');
  const hasToken = existsSync(envFile) && /^PUBLISH_TOKEN=\S+/m.test(readFileSync(envFile, 'utf8'));
  ok(hasToken || !!process.env.PUBLISH_TOKEN, '发布令牌 scripts/goproxy.env', hasToken ? '已配置' : process.env.PUBLISH_TOKEN ? '环境变量' : '缺失（goproxy.env.example 为模板）');
  const target = process.env.PROXY_TO ?? 'http://127.0.0.1:9060';
  try {
    const resp = await fetch(`${target}/healthz`, { signal: AbortSignal.timeout(2000) });
    ok(resp.ok, `goproxy 可达 ${target}`, `healthz ${resp.status}`);
  } catch (e) {
    ok(false, `goproxy 可达 ${target}`, (e as Error).message);
  }
  const tags = probe(`git tag -l 'v*'`).trim().split('\n').filter(Boolean).sort();
  console.log(`  本仓 tag: ${tags.length ? tags[tags.length - 1] : '（无）'}${tags.length > 1 ? `（共 ${tags.length} 个）` : ''}`);
  try {
    const resp = await fetch(`${target}/${MODULE}/@v/list`, { signal: AbortSignal.timeout(2000) });
    const body = resp.ok ? (await resp.text()).trim().split('\n').filter(Boolean).join(' ') : `HTTP ${resp.status}`;
    console.log(`  代理侧已发布版本: ${body}`);
  } catch {
    console.log('  代理侧已发布版本: （不可达）');
  }
}

const HELP = `task —— uiam-sdk-go 任务总入口（module ${MODULE}）
用法：node scripts/task.ts <场景> [参数…]

  gate            门禁：GOWORK=off 构建 + 全量测试
  tag <vX.Y.Z>    打 tag（不推送；tag 永不挪动）
  deploy [vX.Y.Z] [--tag]  发布到 goproxy（缺省最新 tag）
  ship [vX.Y.Z]   发版一条龙：门禁 → 补 tag → 推送 → 发布
  build [vX.Y.Z]  打包自检 → dist/（不触网）
  verify [vX.Y.Z] 终极演练：本地代理树 + 真实 go 客户端拉取
  probe           环境体检
典型发版：node scripts/task.ts ship v0.4.0（跨机 PROXY_TO=http://<ac23内网IP>:9060）`;

const [scene = 'help', ...rest] = process.argv.slice(2);
switch (scene) {
  case 'gate':
    sceneGate();
    break;
  case 'tag': {
    const [v] = rest;
    if (!v) die('用法: task tag <vX.Y.Z>');
    sceneTag(v);
    break;
  }
  case 'deploy': {
    const flags = rest.filter(a => a.startsWith('--'));
    if (flags.some(f => f !== '--tag')) die(`未知参数: ${flags.join(' ')}（仅支持 --tag）`);
    sceneDeploy(resolveVer(rest.filter(a => !a.startsWith('--'))[0]), flags.includes('--tag'));
    break;
  }
  case 'ship': {
    const flags = rest.filter(a => a.startsWith('--'));
    if (flags.length) die(`ship 不接 flag 参数: ${flags.join(' ')}`);
    const ver = resolveVer(rest[0]);
    console.log('==> [1/2] 门禁');
    sceneGate();
    console.log(`==> [2/2] 发布 ${ver}（补 tag → 推送 → 上传）`);
    sceneDeploy(ver, true);
    break;
  }
  case 'build':
    sceneBuild(resolveVer(rest[0]));
    break;
  case 'verify':
    await sceneVerify(resolveVer(rest[0]));
    break;
  case 'probe':
    await sceneProbe();
    break;
  case 'help':
  default:
    console.log(HELP);
    break;
}
