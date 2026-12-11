#!/usr/bin/env node
// mpub —— 把本地模块目录发布成 goproxy 三元组(info/mod/zip)+ list。
// Go 版(x/mod/zip)的 TS 移植,零依赖(仅 node: 内置模块);node ≥22.18 原生
// 执行 .ts(类型剥离,无构建无产物):node scripts/mpub.ts ...
// 注意:类型剥离不等于类型检查——本文件标注是文档级,仓内无 tsconfig;
// 编辑器侧如需全量检查,可后续在 scripts/ 配 tsconfig + @types/node。
//
//   node scripts/mpub.ts -module code.zhenbei.tech/unilibs/rest -version v0.1.2 \
//        -dir <tag 检出的模块目录> \
//        -to http://127.0.0.1:9060 -token <PUBLISH_TOKEN>
//   -out <dir>   本地落盘自检模式:四件套写到 <dir>/<模块>/@v/,不触网
//                (list 无服务端可合并,只写本版本一行)。
//
// 上传 = PUT 直打下载路径(nginx 服务端读写同路径),鉴权 HTTP Basic
// (用户名固定 pub,-token 即密码)。版本纪律与 Go 版一致:只发布 tag 检出;
// -module 必填且须与 -dir 的 go.mod module 行完全一致——「vanity 改名之前的
// 旧 tag 检出」在这里被响亮拦下。
//
// zip 规则 = x/mod/zip 官方同源:条目名 <module>@<version>/<相对路径>、
// 确定性排序(按路径字节序)、VCS 目录(.git/.hg/.bzr/.svn)排除、符号链接及
// 非常规文件拒绝、总大小 ≤512MiB、条目时间戳恒零(逐字节可复现)。
// 注意:压缩流与 Go flate 字节不同——同一版本经本工具重发,zip 哈希会变;
// 已被消费方写入 go.sum 的版本禁止重发(goproxy 版本本就应不可变)。

import { spawnSync } from 'node:child_process';
import { lstatSync, mkdirSync, readFileSync, readdirSync, writeFileSync } from 'node:fs';
import { deflateRawSync } from 'node:zlib';
import process from 'node:process';

interface Options {
  module?: string;
  dir?: string;
  version?: string;
  to?: string;
  token?: string;
  time?: string;
  out?: string;
}

const args: string[] = process.argv.slice(2);
const opt: Options = {};

for (let i = 0; i < args.length; i++) {
  const m = /^-(\w+)$/.exec(args[i]);
  if (!m || i + 1 >= args.length) usageExit();
  opt[m[1] as keyof Options] = args[++i];
}

function usageExit(): never {
  console.error('用法: mpub.ts -module <路径> -dir <目录> -version <vX.Y.Z> [-time <RFC3339>] (-to <url> -token <令牌> | -out <目录>)');
  process.exit(2);
}

if (!opt.module || !opt.dir || !opt.version || !opt.version.startsWith('v') || !((opt.to && opt.token) || opt.out)) usageExit();

function must(ok: unknown, what: string, detail?: string): void {
  if (!ok) {
    console.error(`mpub: ${what}: ${detail ?? ''}`);
    process.exit(1);
  }
}

// go.mod module 行:与 tag 检出对账(防改名前旧 tag 误发布)
let gomod: Buffer;
try {
  gomod = readFileSync(`${opt.dir}/go.mod`);
} catch (e) {
  must(false, '读 go.mod', (e as Error).message);
}
const modMatch = /^\s*module\s+("[^"\n]*"|\S+)/m.exec(gomod.toString('utf8'));
must(!!modMatch, '解析 go.mod', '无 module 行');
const modPath = (modMatch?.[1] ?? '').replace(/^"|"$/g, '');
must(modPath === opt.module, '校验模块路径', `go.mod module 行是 "${modPath}",与 -module "${opt.module}" 不符——若这是改名前的旧 tag 检出,请改用改名之后的 tag`);

// ---- zip 打包(x/mod/zip 同源规则) ----
const VCS = new Set(['.git', '.hg', '.bzr', '.svn']);
interface Entry {
  rel: string;
  abs: string;
}
const files: Entry[] = [];
(function walk(dir: string, rel: string): void {
  for (const name of readdirSync(dir)) {
    const r = rel ? `${rel}/${name}` : name;
    const st = lstatSync(`${dir}/${name}`);
    if (st.isDirectory()) {
      if (!VCS.has(name)) walk(`${dir}/${name}`, r);
    } // 任意层 VCS 目录不进 zip
    else if (st.isFile()) files.push({ rel: r, abs: `${dir}/${name}` });
    else must(false, `打包 ${r}`, '符号链接/非常规文件,x/mod 规则拒绝');
  }
})(opt.dir, '');
files.sort((a, b) => (a.rel < b.rel ? -1 : a.rel > b.rel ? 1 : 0)); // 确定性字节序

const prefix = `${modPath}@${opt.version}/`;
const chunks: Buffer[] = [];
const central: Buffer[] = [];
let offset = 0;
let total = 0;
const crcTable: Int32Array = new Int32Array(256).map((_, n) => {
  let c = n;
  for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
  return c;
});
function crc32(buf: Buffer): number {
  let c = -1;
  for (const b of buf) c = crcTable[(c ^ b) & 0xff] ^ (c >>> 8);
  return (c ^ -1) >>> 0;
}

for (const f of files) {
  const data = readFileSync(f.abs);
  total += data.length;
  must(total <= 512 << 20, '打包 zip', '模块总大小超 512MiB 上限(x/mod 约定)');
  const comp = deflateRawSync(data);
  const name = Buffer.from(prefix + f.rel, 'utf8');
  const crc = crc32(data);
  const lh = Buffer.alloc(30);
  lh.writeUInt32LE(0x04034b50, 0);
  lh.writeUInt16LE(20, 4);
  lh.writeUInt16LE(0, 6);
  lh.writeUInt16LE(8, 8); // version/flags/deflate
  lh.writeUInt16LE(0, 10);
  lh.writeUInt16LE(0, 12); // 时间/日期恒零(可复现)
  lh.writeUInt32LE(crc, 14);
  lh.writeUInt32LE(comp.length, 18);
  lh.writeUInt32LE(data.length, 22);
  lh.writeUInt16LE(name.length, 26);
  lh.writeUInt16LE(0, 28);
  chunks.push(lh, name, comp);
  const ch = Buffer.alloc(46);
  ch.writeUInt32LE(0x02014b50, 0);
  ch.writeUInt16LE(20, 4);
  ch.writeUInt16LE(20, 6);
  ch.writeUInt16LE(0, 8);
  ch.writeUInt16LE(8, 10);
  ch.writeUInt16LE(0, 12);
  ch.writeUInt16LE(0, 14);
  ch.writeUInt32LE(crc, 16);
  ch.writeUInt32LE(comp.length, 20);
  ch.writeUInt32LE(data.length, 24);
  ch.writeUInt16LE(name.length, 28);
  ch.writeUInt32LE(offset, 42);
  central.push(Buffer.concat([ch, name]));
  offset += 30 + name.length + comp.length;
}
const cd = Buffer.concat(central);
const eocd = Buffer.alloc(22);
eocd.writeUInt32LE(0x06054b50, 0);
eocd.writeUInt16LE(files.length, 8);
eocd.writeUInt16LE(files.length, 10);
eocd.writeUInt32LE(cd.length, 12);
eocd.writeUInt32LE(offset, 16);
const zipBuf = Buffer.concat([...chunks, cd, eocd]);

// ---- 版本时间: -time 显式 > 目录 git 最后提交 > 当前时刻 ----
let t = new Date();
if (opt.time) {
  t = new Date(opt.time);
  must(!Number.isNaN(t.getTime()), '解析 -time', opt.time);
} else {
  const g = spawnSync('git', ['-C', opt.dir, 'log', '-1', '--format=%cI'], { encoding: 'utf8' });
  if (g.status === 0 && g.stdout.trim()) {
    const d = new Date(g.stdout.trim());
    if (!Number.isNaN(d.getTime())) t = d;
  }
}
const iso = t.toISOString().replace(/\.\d{3}Z$/, 'Z'); // RFC3339 秒级,与 Go 版对齐
const info = JSON.stringify({ Version: opt.version, Time: iso }); // 与 Go json.Marshal 对齐:无尾换行

// ---- list 合并:已含该版本原样写回(幂等,不清掉其他版本),否则保序追加 ----
let list = `${opt.version}\n`;
if (opt.to) {
  try {
    const resp = await fetch(`${opt.to}/${modPath}/@v/list`);
    if (resp.ok) {
      const body = await resp.text();
      const has = body.split('\n').some(l => l.trim() === opt.version);
      list = has ? body : body.replace(/\n+$/, '') + '\n' + opt.version + '\n';
    }
  } catch {
    /* 服务端无 list(首版本) → 只写本版本 */
  }
}

const artifacts: Array<[string, Buffer]> = [
  [`${opt.version}.zip`, zipBuf],
  [`${opt.version}.mod`, gomod],
  [`${opt.version}.info`, Buffer.from(info, 'utf8')],
  ['list', Buffer.from(list, 'utf8')],
];

if (opt.out) {
  // 本地落盘自检
  mkdirSync(`${opt.out}/${modPath}/@v`, { recursive: true });
  for (const [name, body] of artifacts) {
    const dest = `${opt.out}/${modPath}/@v/${name}`;
    writeFileSync(dest, body);
    console.log(`>> ${modPath}/@v/${name} => ${dest} (${body.length} bytes)`);
  }
  console.log(`>> 本地落盘完成(-out 自检模式,未上传)`);
} else {
  const auth = 'Basic ' + Buffer.from(`pub:${opt.token}`, 'utf8').toString('base64');
  for (const [name, body] of artifacts) {
    let resp: Response;
    try {
      resp = await fetch(`${opt.to}/${modPath}/@v/${name}`, { method: 'PUT', headers: { Authorization: auth }, body });
    } catch (e) {
      must(false, `上传 ${name}`, (e as Error).message); // 连接失败等网络异常(Go 版同语义)
    }
    must(resp.ok, `上传 ${name}`, `HTTP ${resp.status}`);
    console.log(`>> ${modPath}/@v/${name} (${body.length} bytes)`);
  }
  console.log(`>> 发布完成。消费侧配置:
  GOPROXY=${opt.to},https://goproxy.cn,direct
  GONOSUMDB=${modPath}   (只跳公共校验库;勿把私有路径塞 GOPRIVATE——会让 go 绕过本代理)
  require ${modPath} ${opt.version}   (首次构建写入 go.sum)`);
}
