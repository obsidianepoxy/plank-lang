// Checks the page end to end in a real browser: the compiler boots, the examples run,
// the drawing examples paint the picture box, the wallpaper runs, a .plk file can be
// opened from the picker and from ?file=, and a bad program shows its error.
//
//   npm i puppeteer-core
//   node site-check.js
const http = require("http");
const fs = require("fs");
const os = require("os");
const path = require("path");
const puppeteer = require("puppeteer-core");

const ROOT = __dirname;
const PORT = 8180;
const CHROME = process.env.CHROME || "/usr/bin/google-chrome";
const MIME = { ".html": "text/html", ".js": "text/javascript", ".wasm": "application/wasm" };

const server = http.createServer((req, res) => {
  let p = decodeURIComponent(req.url.split("?")[0]);
  if (p === "/") p = "/index.html";
  const f = path.join(ROOT, p);
  if (!fs.existsSync(f)) { res.writeHead(404); res.end("nope"); return; }
  res.writeHead(200, { "content-type": MIME[path.extname(f)] || "application/octet-stream" });
  fs.createReadStream(f).pipe(res);
});

function check(name, ok, detail) {
  if (ok) { console.log("PASS " + name); return true; }
  console.error("FAIL " + name + (detail ? " — " + detail : ""));
  process.exitCode = 1;
  return false;
}

// how many pixels of a canvas are not the background
const lit = (id) => `(() => {
  const c = document.getElementById(${JSON.stringify(id)});
  const d = c.getContext("2d").getImageData(0, 0, c.width, c.height).data;
  let n = 0;
  for (let i = 0; i < d.length; i += 4) if (d[i] + d[i + 1] + d[i + 2] > 90) n++;
  return n;
})()`;

server.listen(PORT, async () => {
  const browser = await puppeteer.launch({ executablePath: CHROME, args: ["--no-sandbox", "--disable-gpu"] });
  const page = await browser.newPage();
  const errs = [];
  page.on("pageerror", (e) => errs.push(e.message));
  page.on("console", (m) => { if (m.type() === "error") errs.push(m.text()); });

  await page.setViewport({ width: 1024, height: 900 });
  await page.goto("http://localhost:" + PORT + "/", { waitUntil: "load", timeout: 30000 });
  await page.waitForFunction(() => document.getElementById("status").textContent === "ok", { timeout: 30000 });

  const fib = await page.evaluate(() => document.getElementById("out").value.trim().split("\n"));
  check("the fib example runs", fib.join(",") === "0,1,1,2,3,5,8,13,21,34,55,89,144,233,377", fib.join(","));

  await new Promise((r) => setTimeout(r, 600));
  const wall = await page.evaluate(lit("wall"));
  check("the wallpaper strip is drawing", wall > 500, "lit pixels: " + wall);

  // the picture box is there from the start and fills the page width
  const box = await page.evaluate(() => {
    const c = document.getElementById("pic");
    const r = c.getBoundingClientRect();
    return { visible: c.offsetParent !== null, css: Math.round(r.width), bitmap: c.width, wrap: document.body.clientWidth };
  });
  check("the picture box is always visible and full width",
    box.visible && box.css >= box.wrap - 40 && Math.abs(box.bitmap - box.css) <= 2, JSON.stringify(box));

  // every drawing example paints the picture box
  for (const name of ["rain", "bounce", "stars", "wave", "orbit"]) {
    await page.select("#examples", name);
    await page.waitForFunction(() => document.getElementById("status").textContent === "running", { timeout: 10000 }).catch(() => {});
    await new Promise((r) => setTimeout(r, 700));
    const n = await page.evaluate(lit("pic"));
    const shown = await page.evaluate(() => document.getElementById("pic").offsetParent !== null);
    check("the " + name + " example draws", n > 300 && shown, "lit pixels: " + n);
  }

  // a .plk file from a link
  await page.goto("http://localhost:" + PORT + "/?file=examples/draw/bounce.plk", { waitUntil: "load", timeout: 30000 });
  await page.waitForFunction(() => document.getElementById("status").textContent === "running", { timeout: 30000 });
  const fromLink = await page.evaluate(() => document.getElementById("code").value.slice(0, 30));
  check("?file= opens a .plk file", fromLink.startsWith("psst bounce.plk"), fromLink);

  // a .plk file from the file picker
  const tmp = path.join(os.tmpdir(), "picked.plk");
  fs.writeFileSync(tmp, "say 6 times 7\n");
  const input = await page.$("#file");
  await input.uploadFile(tmp);
  await page.waitForFunction(() => document.getElementById("out").value.trim() === "42", { timeout: 10000 }).catch(() => {});
  const picked = await page.evaluate(() => document.getElementById("out").value.trim());
  check("the file picker opens a .plk file", picked === "42", picked);

  await page.click("#dump");
  await new Promise((r) => setTimeout(r, 300));
  const dump = await page.evaluate(() => document.getElementById("out").value);
  check("dump prints the bytecode", dump.includes("PUSH") && dump.includes("HALT"));

  await page.evaluate(() => { document.getElementById("code").value = "say x"; });
  await page.click("#run");
  await new Promise((r) => setTimeout(r, 300));
  const errLine = await page.evaluate(() => document.getElementById("out").value.trim());
  check("a bad program shows its error", errLine.includes("never heard of x"), errLine);

  check("no console errors", errs.length === 0, errs.slice(0, 3).join(" | "));

  await browser.close();
  server.close();
});
