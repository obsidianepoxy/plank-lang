// Checks the page end to end in a real browser: the compiler boots, an example runs,
// the output box scrolls and wraps, the dump prints, and a bad program shows its error.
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

function check(name, ok, detail) {
  if (ok) { console.log("PASS " + name); return true; }
  console.error("FAIL " + name + (detail ? " — " + detail : ""));
  process.exitCode = 1;
  return false;
}

server.listen(PORT, async () => {
  const browser = await puppeteer.launch({ executablePath: CHROME, args: ["--no-sandbox", "--disable-gpu"] });
  const page = await browser.newPage();
  const errs = [];
  page.on("pageerror", (e) => errs.push(e.message));
  page.on("console", (m) => { if (m.type() === "error") errs.push(m.text()); });

  await page.setViewport({ width: 1024, height: 768 });
  await page.goto("http://localhost:" + PORT + "/", { waitUntil: "load", timeout: 30000 });
  await page.waitForFunction(() => document.getElementById("status").textContent === "ok", { timeout: 30000 });

  const fib = await page.evaluate(() => document.getElementById("out").value.trim().split("\n"));
  check("the fib example runs", fib.join(",") === "0,1,1,2,3,5,8,13,21,34,55,89,144,233,377", fib.join(","));

  const boxes = await page.evaluate(() => {
    const c = document.getElementById("code"), o = document.getElementById("out");
    return {
      codeTag: c.tagName, outTag: o.tagName, outReadonly: o.readOnly,
      codeWrap: getComputedStyle(c).whiteSpace, outWrap: getComputedStyle(o).whiteSpace,
      codeOverflow: getComputedStyle(c).overflowY, outOverflow: getComputedStyle(o).overflowY,
    };
  });
  check("two text boxes, one of them read-only", boxes.codeTag === "TEXTAREA" && boxes.outTag === "TEXTAREA" && boxes.outReadonly, JSON.stringify(boxes));
  check("the text wraps and the boxes scroll", boxes.codeWrap === "pre-wrap" && boxes.outWrap === "pre-wrap" && boxes.codeOverflow !== "hidden" && boxes.outOverflow !== "hidden", JSON.stringify(boxes));

  await page.select("#examples", "brainfuck");
  await new Promise((r) => setTimeout(r, 1500));
  const bf = await page.evaluate(() => document.getElementById("out").value.trim());
  check("the brainfuck example prints Hello World!", bf === "Hello World!", JSON.stringify(bf));

  const scrolls = await page.evaluate(() => {
    const c = document.getElementById("code"), o = document.getElementById("out");
    c.scrollTop = 300;
    return { code: c.scrollHeight > c.clientHeight, codeScrolled: c.scrollTop > 0, out: o.scrollHeight >= o.clientHeight };
  });
  check("a long program scrolls inside its box", scrolls.code && scrolls.codeScrolled, JSON.stringify(scrolls));

  await page.click("#dump");
  await new Promise((r) => setTimeout(r, 300));
  const dump = await page.evaluate(() => document.getElementById("out").value);
  check("dump prints the bytecode", dump.includes("PUSH") && dump.includes("HALT"));

  await page.evaluate(() => {
    const c = document.getElementById("code");
    c.value = "say x";
  });
  await page.click("#run");
  await new Promise((r) => setTimeout(r, 300));
  const errLine = await page.evaluate(() => document.getElementById("out").value.trim());
  check("a bad program shows its error", errLine.includes("never heard of x"), errLine);

  check("no console errors", errs.length === 0, errs.slice(0, 3).join(" | "));

  await browser.close();
  server.close();
});
