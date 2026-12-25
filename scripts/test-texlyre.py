#!/usr/bin/env python3
"""Real-browser end-to-end test for the fnOS TeXlyre site.

Serves build/texlyre-www/ at http://127.0.0.1:<port>/app/fnos-latex/ with the
same headers as the fnOS Go server (scripts/serve-texlyre.py), blocks every
non-local request (so the run proves the site does not need any external CDN),
signs in as guest, imports the bundled Chinese ctexart template from the
in-app template gallery, selects XeTeX (BusyTeX), compiles, downloads the PDF,
and checks the PDF text and embedded fonts with PyMuPDF.

Outputs: build/texlyre-test/{result.json,zh-ctex.pdf,pdf-text.txt,screenshots/*.png}
Exit code 0 only when the Chinese feature string is found in the compiled PDF.

Usage: python3 scripts/test-texlyre.py [--port 8765] [--keep-open]
"""
import argparse
import json
import os
import subprocess
import sys
import time
import urllib.request
from datetime import datetime
from pathlib import Path

import fitz  # PyMuPDF
from playwright.sync_api import sync_playwright, TimeoutError as PWTimeout

ROOT = Path(__file__).resolve().parent.parent
WWW = ROOT / "build/texlyre-www"
OUT = ROOT / "build/texlyre-test"
SHOTS = OUT / "screenshots"
FEATURE = "飞牛 fnOS 中文排版测试通过"
PREFIX = "/app/fnos-latex/"

result = {
    "status": "failed",
    "startedAt": datetime.now().astimezone().isoformat(timespec="seconds"),
    "featureString": FEATURE,
    "steps": [],
    "externalRequestsBlocked": [],
    "requestsSeen": [],
    "consoleErrors": [],
    "pageErrors": [],
    "failedRequests": [],
    "screenshots": [],
    "pdf": None,
    "blockedOrFailed": None,
}


def step(name, **extra):
    entry = {"name": name, "at": datetime.now().astimezone().isoformat(timespec="seconds")}
    entry.update(extra)
    result["steps"].append(entry)
    print(f"[step] {name}" + (f" {extra}" if extra else ""), flush=True)


def shot(page, name):
    p = SHOTS / f"{name}.png"
    try:
        page.screenshot(path=str(p), full_page=False)
        result["screenshots"].append(str(p.relative_to(ROOT)))
    except Exception as e:  # noqa: BLE001 — a screenshot failure must not hide the real result
        print(f"[warn] screenshot {name} failed: {e}", flush=True)


def wait_server(base, port, root):
    proc = subprocess.Popen(
        [sys.executable, str(ROOT / "scripts/serve-texlyre.py"), "--port", str(port)],
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        text=True,
        start_new_session=True,
    )
    for _ in range(150):
        if proc.poll() is not None:
            out = proc.stdout.read() if proc.stdout else ""
            raise RuntimeError(f"static server exited early: {out}")
        try:
            with urllib.request.urlopen(base, timeout=2) as r:
                if r.status == 200:
                    return proc
        except Exception:  # noqa: BLE001 — still starting
            time.sleep(0.2)
    proc.terminate()
    raise RuntimeError("static server did not become ready")


def wait_until(predicate, timeout, interval=1.0, desc="condition"):
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        if predicate():
            return True
        time.sleep(interval)
    raise TimeoutError(f"timed out waiting for {desc}")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--port", type=int, default=8765)
    ap.add_argument("--keep-open", action="store_true", help="leave the browser open for inspection")
    args = ap.parse_args()
    base = f"http://127.0.0.1:{args.port}{PREFIX}"
    result["baseUrl"] = base
    OUT.mkdir(parents=True, exist_ok=True)
    SHOTS.mkdir(parents=True, exist_ok=True)
    for old in SHOTS.glob("*.png"):
        old.unlink()
    result["artifacts"] = {
        "pdf": str((OUT / "zh-ctex.pdf").relative_to(ROOT)),
        "pdfText": str((OUT / "pdf-text.txt").relative_to(ROOT)),
        "result": str((OUT / "result.json").relative_to(ROOT)),
        "screenshots": str(SHOTS.relative_to(ROOT)),
    }

    if not (WWW / "index.html").is_file():
        raise SystemExit("build/texlyre-www/index.html missing; run scripts/build-texlyre.sh first")
    server = wait_server(base, args.port, WWW)
    t0 = time.monotonic()
    try:
        with sync_playwright() as pw:
            browser = pw.chromium.launch(
                headless=not args.keep_open,
                args=["--no-sandbox", "--disable-dev-shm-usage", "--disable-gpu"],
            )
            ctx = browser.new_context(
                viewport={"width": 1500, "height": 950},
                accept_downloads=True,
                locale="zh-CN",
            )
            external = []

            def route(r):
                url = r.request.url
                if url.startswith((base, f"http://127.0.0.1:{args.port}/", "blob:", "data:", "about:")):
                    r.continue_()
                else:
                    external.append(url)
                    r.abort()

            ctx.route("**/*", route)
            page = ctx.new_page()
            page.on("console", lambda m: result["consoleErrors"].append(m.text) if m.type == "error" else None)
            page.on("pageerror", lambda e: result["pageErrors"].append(str(e)))
            page.on("requestfailed", lambda r: result["failedRequests"].append(
                {"url": r.url, "failure": r.failure}))
            page.on("request", lambda r: result["requestsSeen"].append(
                {"url": r.url, "resourceType": r.resource_type}) if r.resource_type in (
                    "document", "script", "font", "fetch", "xhr", "other", "worker", "manifest"
                ) else None)

            # 1. Load the site under the gateway prefix.
            resp = page.goto(base, wait_until="domcontentloaded", timeout=120000)
            assert resp and resp.status == 200, f"index status {resp.status if resp else None}"
            page.wait_for_selector(".guest-section .button", timeout=120000)
            shot(page, "01-login")
            step("site loaded under prefix", httpStatus=resp.status, title=page.title())

            # 2. Guest login (two consent checkboxes).
            page.locator(".guest-section .button").click()
            page.wait_for_selector(".guest-consent-fields input[type=checkbox]", timeout=30000)
            boxes = page.locator(".guest-consent-fields input[type=checkbox]")
            n = boxes.count()
            for i in range(n):
                boxes.nth(i).check()
            shot(page, "02-guest-consent")
            page.get_by_role("button", name="开始访客会话").click()
            page.wait_for_selector('button[aria-label="导入项目"]', timeout=120000)
            shot(page, "03-projects")
            step("guest session created", consentCheckboxes=n)

            # 3. Open the in-app template gallery and import the bundled Chinese template.
            page.locator('button[aria-label="导入项目"]').click()
            page.wait_for_selector(".ui-choice-card", timeout=30000)
            page.locator(".ui-choice-card", has_text="从模板库").click()
            page.wait_for_selector(".template-grid .ui-card", timeout=60000)
            cards = page.locator(".template-grid .ui-card")
            titles = [cards.nth(i).inner_text() for i in range(cards.count())]
            assert any("中文排版示例" in t for t in titles), f"Chinese template not in gallery: {titles}"
            shot(page, "04-template-gallery")
            cards.first.click()
            page.wait_for_selector(".template-detail-content", timeout=30000)
            page.get_by_role("button", name="导入模板").click()

            # 4. Editor opens with the extracted project.
            page.wait_for_selector(".header-compile-button .compile-button", timeout=180000)
            page.wait_for_function(
                "() => { const b = document.querySelector('.header-compile-button .compile-button');"
                " return b && !b.disabled; }",
                timeout=180000,
            )
            shot(page, "05-editor")
            step("template imported, editor open", hash=page.evaluate("location.hash")[:160])

            # 5. Choose XeTeX (BusyTeX) explicitly via the engine dropdown.
            page.locator(".header-compile-button .ui-split-toggle").click()
            engine_select = page.locator(
                '.latex-dropdown select:has(option[value="busytex-xetex"])'
            )
            engine_select.wait_for(timeout=15000)
            before = engine_select.input_value()
            engine_select.select_option("busytex-xetex")
            time.sleep(0.5)
            after = engine_select.input_value()
            page.keyboard.press("Escape")
            step("engine selected", before=before, after=after)

            # 6. Compile (XeLaTeX + ctexart + bundled Noto CJK) and wait for the PDF viewer.
            page.locator(".header-compile-button .compile-button").click()
            stage_start = time.monotonic()
            pdf_ready = False
            try:
                page.wait_for_selector(".pdf-viewer", state="visible", timeout=420000)
                pdf_ready = True
            except PWTimeout:
                shot(page, "06-compile-failed")
            compile_seconds = round(time.monotonic() - stage_start, 1)
            if not pdf_ready:
                body = page.inner_text("body")[:6000]
                raise RuntimeError(f"compile did not produce a PDF within 420s; page text: {body}")
            # wait for pdf.js to render at least one page canvas
            try:
                page.wait_for_selector(".pdf-viewer canvas", timeout=60000)
            except PWTimeout:
                pass
            shot(page, "06-compiled-pdf")
            step("PDF viewer shown", seconds=compile_seconds)

            # 7. Download the compiled PDF (PdfRenderer toolbar button, title 下载/Download).
            btn = page.locator('.pdf-viewer button[title="下载"], .pdf-viewer button[title="Download"]')
            assert btn.count() > 0, "download button not found in PDF viewer"
            pdf_path = OUT / "zh-ctex.pdf"
            with page.expect_download(timeout=60000) as di:
                btn.first.click()
            download = di.value
            download.save_as(str(pdf_path))
            step("PDF downloaded", bytes=pdf_path.stat().st_size)

            # 8. Validate PDF: feature text, embedded fonts, page count.
            doc = fitz.open(str(pdf_path))
            text = "\n".join(p.get_text() for p in doc)
            (OUT / "pdf-text.txt").write_text(text, encoding="utf-8")
            fonts = []
            for p in doc:
                for f in p.get_fonts(full=True):
                    fonts.append({"xref": f[0], "ext": f[1], "type": f[2], "basefont": f[3]})
            uniq_fonts = sorted({f["basefont"] for f in fonts})
            embedded = sorted({f["basefont"] for f in fonts if f["ext"] not in ("n/a", "")})
            cjk_chars = sum(1 for ch in text if "\u4e00" <= ch <= "\u9fff")
            has_feature = FEATURE in text.replace(" ", "").replace("\n", "") or FEATURE in text
            # the string might be wrapped/spaced by CJK line-breaking; check both the full
            # string and the distinctive ASCII/pattern pieces
            if not has_feature:
                has_feature = "中文排版测试通过" in text and "fnOS" in text
            result["pdf"] = {
                "pages": doc.page_count,
                "bytes": pdf_path.stat().st_size,
                "textChars": len(text),
                "chineseChars": cjk_chars,
                "featureStringFound": bool(has_feature),
                "fonts": uniq_fonts,
                "embeddedFonts": embedded,
                "producer": doc.metadata.get("producer"),
                "creator": doc.metadata.get("creator"),
                "snippet": text[:600],
            }
            step("PDF inspected", pages=doc.page_count, chars=len(text), cjk=cjk_chars,
                 fonts=uniq_fonts, featureFound=bool(has_feature))
            doc.close()

            result["externalRequestsBlocked"] = sorted(set(external))
            # summarize request hosts to prove only the local origin was used
            hosts = {}
            for r in result["requestsSeen"]:
                try:
                    host = r["url"].split("/")[2]
                except Exception:  # noqa: BLE001
                    host = r["url"].split(":", 1)[0]
                hosts[host] = hosts.get(host, 0) + 1
            result["requestHosts"] = hosts
            result["totalRequests"] = len(result["requestsSeen"])
            result["requestsSeen"] = result["requestsSeen"][:400]
            result["durationSeconds"] = round(time.monotonic() - t0, 1)
            result["playwright"] = {"chromium": browser.version}
            if has_feature and pdf_ready:
                result["status"] = "passed"
            else:
                result["status"] = "failed"
            if not args.keep_open:
                browser.close()
    except Exception as e:  # noqa: BLE001 — record what failed for the meta
        result["status"] = "failed"
        result["blockedOrFailed"] = f"{type(e).__name__}: {e}"
        print(f"[error] {type(e).__name__}: {e}", flush=True)
    finally:
        result["finishedAt"] = datetime.now().astimezone().isoformat(timespec="seconds")
        result["durationSeconds"] = result.get("durationSeconds") or round(time.monotonic() - t0, 1)
        try:
            server.terminate()
            server.wait(timeout=10)
        except Exception:  # noqa: BLE001
            pass
        (OUT / "result.json").write_text(json.dumps(result, ensure_ascii=False, indent=2) + "\n",
                                        encoding="utf-8")
        print(f"[result] {result['status']} -> {OUT / 'result.json'}", flush=True)
    sys.exit(0 if result["status"] == "passed" else 1)


if __name__ == "__main__":
    main()
