// Checks the playground end to end in a real browser: the wasm boots, the example runs,
// the line numbers follow the text, the colours are there, the disassembler prints,
// and a bad program shows its error.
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

  await page.setViewport({ width: 1280, height: 800 });
  await page.goto("http://localhost:" + PORT + "/", { waitUntil: "load", timeout: 30000 });
  await page.waitForFunction(() => document.getElementById("status").textContent.includes("ok"), { timeout: 30000 });

  const fib = await page.evaluate(() => document.getElementById("out").textContent.trim().split("\n"));
  check("the fib example runs in the browser",
    fib.join(",") === "0,1,1,2,3,5,8,13,21,34,55,89,144,233,377", fib.join(","));

  const nums = await page.evaluate(() => ({
    gutter: document.getElementById("gutter").textContent.trim().split("\n").length,
    source: document.getElementById("code").value.split("\n").length,
    label: document.getElementById("lines").textContent,
  }));
  check("the line numbers match the code", nums.gutter === nums.source && nums.label === nums.source + " lines", JSON.stringify(nums));

  const colours = await page.evaluate(() => ({
    k: document.querySelectorAll("#highlight .k").length,
    s: document.querySelectorAll("#highlight .s").length,
    c: document.querySelectorAll("#highlight .c").length,
    f: document.querySelectorAll("#highlight .f").length,
  }));
  check("the code is coloured", colours.k > 10 && colours.c > 0 && colours.f > 0, JSON.stringify(colours));

  // a long program grows the gutter by the same amount
  const grown = await page.evaluate(() => {
    const c = document.getElementById("code");
    c.value = Array.from({ length: 120 }, (_, i) => "say " + i).join("\n");
    c.dispatchEvent(new Event("input"));
    return { gutter: document.getElementById("gutter").textContent.trim().split("\n").length, label: document.getElementById("lines").textContent };
  });
  check("120 lines gives 120 numbers", grown.gutter === 120 && grown.label === "120 lines", JSON.stringify(grown));

  // the numbers follow the text when it scrolls
  const scrolled = await page.evaluate(() => {
    const c = document.getElementById("code");
    c.scrollTop = 200;
    c.dispatchEvent(new Event("scroll"));
    return { code: c.scrollTop, gutter: document.getElementById("gutter").scrollTop, hl: document.getElementById("highlight").scrollTop };
  });
  check("scrolling the code scrolls the numbers with it", scrolled.code > 0 && scrolled.gutter === scrolled.code && scrolled.hl === scrolled.code, JSON.stringify(scrolled));

  await page.click("#dump");
  await new Promise((r) => setTimeout(r, 300));
  const dump = await page.evaluate(() => document.getElementById("out").textContent);
  check("dump prints the bytecode", dump.includes("PUSH") && dump.includes("HALT"));

  await page.select("#examples", "brainfuck");
  await new Promise((r) => setTimeout(r, 1500));
  const bf = await page.evaluate(() => document.getElementById("out").textContent.trim());
  check("the brainfuck interpreter prints Hello World!", bf === "Hello World!", JSON.stringify(bf));

  await page.evaluate(() => {
    const c = document.getElementById("code");
    c.value = "say x";
    c.dispatchEvent(new Event("input"));
  });
  await page.click("#run");
  await new Promise((r) => setTimeout(r, 300));
  const errLine = await page.evaluate(() => document.getElementById("out").textContent.trim());
  check("a bad program shows its error", errLine.includes("never heard of x"), errLine);

  check("no console errors", errs.length === 0, errs.slice(0, 3).join(" | "));

  await browser.close();
  server.close();
});
