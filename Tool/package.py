"""編譯所有平台並打包; 內容見 Design/2.1.開發與發布「發布」

用法: python Tool/package.py <輸出目錄>
"""

import hashlib
import os
import pathlib
import shutil
import subprocess
import sys
import tempfile


def main(argument: list[str]) -> int:
    if len(argument) != 1:
        print(__doc__.strip(), file=sys.stderr)
        return 1

    target = pathlib.Path(argument[0])
    target.mkdir(parents=True, exist_ok=True)
    digest = []

    for system in ("windows", "linux", "darwin"):
        for arch in ("amd64", "arm64"):
            name = f"sheeter-{system}-{arch}"

            with tempfile.TemporaryDirectory() as work:
                directory = pathlib.Path(work, name)
                directory.mkdir()
                env = os.environ | {"GOOS": system, "GOARCH": arch, "CGO_ENABLED": "0"}
                command = ["go", "build", "-trimpath", "-o", f"{directory}{os.sep}", "./Source/cmd/sheeter"]
                subprocess.run(command, env=env, check=True)

                for itor in ("README.md", "CHANGELOG.md", "LICENSE"):
                    shutil.copy(itor, directory)

                shutil.copytree("Example", directory / "Example")
                kind = "zip" if system == "windows" else "gztar"
                path = pathlib.Path(shutil.make_archive(str(target / name), kind, work, name))

            digest.append(f"{hashlib.sha256(path.read_bytes()).hexdigest()}  {path.name}\n")

    (target / "SHA256SUMS").write_text("".join(digest), encoding="utf-8", newline="\n")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
