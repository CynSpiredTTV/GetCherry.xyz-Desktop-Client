// A tiny static file server for trying the updater locally. Only for testing: it listens on this PC only.
//
//   node serve.mjs <folder> <port>
//
// It is started by tools/update-test.ps1, which you can run instead of this by hand.
import { createServer } from 'node:http';
import { readFile, stat } from 'node:fs/promises';
import { extname, join, normalize, sep } from 'node:path';

const [root, portText] = process.argv.slice(2);
if (!root || !portText) {
  console.error('usage: node serve.mjs <folder> <port>');
  process.exit(2);
}
const port = Number(portText);
const base = normalize(root);

const types = {
  '.txt': 'text/plain; charset=utf-8',
  '.zip': 'application/zip',
  '.sha256': 'text/plain; charset=utf-8',
  '.sig': 'text/plain; charset=utf-8',
  '.json': 'application/json',
};

const server = createServer(async (req, res) => {
  try {
    const url = new URL(req.url, 'http://localhost');
    // Keep the request inside the folder, on Windows too.
    const file = normalize(join(base, decodeURIComponent(url.pathname)));
    if (!file.startsWith(base + sep) && file !== base) {
      res.writeHead(403).end('outside the folder');
      return;
    }
    const info = await stat(file);
    if (!info.isFile()) {
      res.writeHead(404).end('not a file');
      return;
    }
    const body = await readFile(file);
    res.writeHead(200, {
      'content-type': types[extname(file)] ?? 'application/octet-stream',
      'content-length': body.length,
    });
    res.end(body);
    console.log(`${req.method} ${url.pathname} 200 ${body.length}`);
  } catch {
    res.writeHead(404).end('not found');
    console.log(`${req.method} ${req.url} 404`);
  }
});

server.listen(port, '127.0.0.1', () => console.log(`serving ${base} on http://127.0.0.1:${port}`));
