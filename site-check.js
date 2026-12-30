// Checks the playground end to end in a real browser: the wasm boots, an example runs,
// the disassembler prints, and a bad program shows its error.
//
//   npm i puppeteer-core
//   node site-check.js
const http = require("http");
const fs = require("fs");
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

function fail(msg) { console.error("FAIL " + msg); process.exitCode = 1; }

server.listen(PORT, async () => {
  const browser = await puppeteer.launch({ executablePath: CHROME, args: ["--no-sandbox", "--disable-gpu"] });
  const page = await browser.newPage();
  const errs = [];
  page.on("pageerror", (e) => errs.push(e.message));
  page.on("console", (m) => { if (m.type() === "error") errs.push(m.text()); });

  await page.setViewport({ width: 1280, height: 800 });
  await page.goto("http://localhost:" + PORT + "/", { waitUntil: "load", timeout: 30000 });
  await page.waitForFunction(() => document.getElementById("status").textContent.includes("ok"), { timeout: 30000 });

  const fib = await page.evaluate(() => document.getElementById("out").textContent.trim().split("\n"));
  if (fib.join(",") !== "0,1,1,2,3,5,8,13,21,34,55,89,144,233,377") fail("fib example printed " + fib.join(","));
  else console.log("PASS fib example runs in the browser");

  await page.click("#dump");
  await new Promise((r) => setTimeout(r, 300));
  const dump = await page.evaluate(() => document.getElementById("out").textContent);
  if (!dump.includes("PUSH") || !dump.includes("HALT")) fail("dump did not print bytecode");
  else console.log("PASS dump prints the bytecode");

  await page.select("#examples", "brainfuck");
  await new Promise((r) => setTimeout(r, 1500));
  const bf = await page.evaluate(() => document.getElementById("out").textContent.trim());
  if (bf !== "Hello World!") fail("brainfuck example printed " + JSON.stringify(bf));
  else console.log("PASS the brainfuck interpreter prints Hello World!");

  await page.evaluate(() => {
    const c = document.getElementById("code");
    c.value = "say x";
    c.dispatchEvent(new Event("input"));
  });
  await page.click("#run");
  await new Promise((r) => setTimeout(r, 300));
  const errLine = await page.evaluate(() => document.getElementById("out").textContent.trim());
  if (!errLine.includes("never heard of x")) fail("error message was " + errLine);
  else console.log("PASS a bad program shows its error: " + errLine);

  if (errs.length) fail("console errors: " + errs.slice(0, 3).join(" | "));
  else console.log("PASS no console errors");

  await browser.close();
  server.close();
});
