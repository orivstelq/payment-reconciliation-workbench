# /// script
# requires-python = ">=3.11"
# dependencies = ["Markdown==3.9"]
# ///
"""Render only the public guides, screenshots and reviewed synthetic recording."""
import re
import shutil
import sys
from pathlib import Path
import markdown

root = Path(__file__).resolve().parents[1]
out = Path(sys.argv[1])
out.mkdir(parents=True)
for name in ("index.html", "demo.html", "style.css", "demo.js"):
    shutil.copyfile(root / "site" / name, out / name)
(out / "sample").mkdir()
for name in ("activity.csv", "payouts.csv", "bank.xml", "ledger.csv", "recording.json", "evidence.zip"):
    shutil.copyfile(root / "site/sample" / name, out / "sample" / name)
(out / "screenshots").mkdir()
for path in (root / "docs/screenshots").glob("*.png"):
    shutil.copyfile(path, out / "screenshots" / path.name)
shutil.copyfile(root / "docs/openapi.yaml", out / "openapi.yaml")
head = (out / "index.html").read_text().split("<main>")[0]
guides = ["docs", "guide", "formats", "financial", "report-controls", "operations", "design", "legacy-journals",
          "verification", "checklist", "native-install", "acceptance", "gap-analysis"]
for name in guides:
    text = (root / "docs" / (name + ".md")).read_text()
    html = markdown.markdown(text, extensions=["fenced_code", "tables", "toc"])
    html = re.sub(r'href="([a-z-]+)\.md(?=["#])', r'href="\1.html', html)
    html = html.replace('href="../site/', 'href="')
    title = text.splitlines()[0].lstrip("# ")
    prefix = head.replace("Payment reconciliation ·", title + " ·")
    (out / (name + ".html")).write_text(prefix + "<main><article>" + html + "</article></main></body></html>\n")
