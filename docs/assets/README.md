# README report preview

`readme-regression-report.png` is a screenshot of the actual offline HTML renderer using a synthetic, validated suite fixture. It is not evidence of any client or deployment defect. The deliberately failing first attempt and recovering second attempt illustrate why retaining both matters. No real endpoint, credentials, or user state is used. The temporary synthetic artifacts are deleted by the generator and must never be used as live evidence.

Regenerate from the repository root with a patched Go toolchain and Chrome:

```bash
bash scripts/readme-demo/render.sh
```

Set `CHROME_BIN` to the executable on non-default installations. The script uses a temporary isolated Chrome profile and only opens a local file. It is optional documentation tooling, not a product dependency or part of the release binary.
