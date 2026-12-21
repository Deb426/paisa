import json
import subprocess
import sys
from pathlib import Path


def main() -> None:
    site_url = sys.argv[1].rstrip("/") + "/"
    source_config = Path("mkdocs.yml")
    build_config = Path("mkdocs.publish.yml")

    lines = source_config.read_text(encoding="utf-8").splitlines()
    for index, line in enumerate(lines):
        if line.startswith("site_url:"):
            lines[index] = f"site_url: {json.dumps(site_url)}"
            break
    else:
        raise ValueError("mkdocs.yml must define site_url")

    build_config.write_text("\n".join(lines) + "\n", encoding="utf-8")
    try:
        subprocess.run(
            ["mkdocs", "build", "--config-file", str(build_config), "--site-dir", "site"],
            check=True,
        )

        robots = Path("site/robots.txt")
        if robots.exists():
            content = robots.read_text(encoding="utf-8").splitlines()
            content = [
                f"Sitemap: {site_url}sitemap.xml" if line.startswith("Sitemap:") else line
                for line in content
            ]
            robots.write_text("\n".join(content) + "\n", encoding="utf-8")
    finally:
        build_config.unlink(missing_ok=True)


if __name__ == "__main__":
    main()
