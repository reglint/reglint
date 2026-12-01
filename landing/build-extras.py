#!/usr/bin/env python3
"""Post-build extras: landing copy, sitemap root URL, llms-full.txt."""
import pathlib
import shutil

site = pathlib.Path("site")
docs = pathlib.Path("docs")
landing = pathlib.Path("landing")

# Landing pages (EN + ES) + OG image + logo (invisible to MkDocs, copied over the build output).
shutil.copy(landing / "index.html", site / "index.html")
(site / "es").mkdir(exist_ok=True)
shutil.copy(landing / "es" / "index.html", site / "es" / "index.html")
shutil.copy(landing / "og.png", site / "og.png")
shutil.copy(landing / "logo.png", site / "logo.png")

# The landing pages are invisible to MkDocs' sitemap; add them with hreflang alternates.
sm = site / "sitemap.xml"
s = sm.read_text()
if 'xmlns:xhtml' not in s:
    s = s.replace(
        '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">',
        '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">',
    )
def landing_url(path):
    return (
        f"<url><loc>https://reglint.iyaki.ar/{path}</loc>"
        '<xhtml:link rel="alternate" hreflang="en" href="https://reglint.iyaki.ar/" />'
        '<xhtml:link rel="alternate" hreflang="es" href="https://reglint.iyaki.ar/es/" />'
        '<xhtml:link rel="alternate" hreflang="x-default" href="https://reglint.iyaki.ar/" />'
        "</url>"
    )
sm.write_text(s.replace("</urlset>", landing_url("") + landing_url("es/") + "</urlset>"))

# llms-full.txt: every docs page in one machine-readable fetch.
parts = [
    "# RegLint — full documentation",
    "",
    "> RegLint: static code analysis linter for GitHub Actions with rules in plain YAML. Single static Go binary, CI-native output (PR annotations, JSON, SARIF for code scanning), git-scoped scans, baselines. Not a taint-analysis SAST tool.",
    "",
    "Landing: https://reglint.iyaki.ar/  |  Spanish landing: https://reglint.iyaki.ar/es/",
    "",
]
for f in sorted(docs.glob("*.md")):
    url = "https://reglint.iyaki.ar/" + ("" if f.stem == "index" else f.stem + "/")
    parts += ["---", "", f"<!-- source: {url} -->", "", f.read_text(), ""]
(site / "llms-full.txt").write_text("\n".join(parts))
