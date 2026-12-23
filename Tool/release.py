"""發布 Sheeter; 流程見 Design/2.1.開發與發布「發布」

用法:
  python Tool/release.py check <版號>     確認目前的 commit 可以發布
  python Tool/release.py note <版號>      顯示 CHANGELOG.md 中這個版本的內容
  python Tool/release.py publish <版號>   確認後移動 main 並推送版本標籤, 只由使用者執行
"""

import json
import re
import subprocess
import sys


class ReleaseError(Exception):
    """不能發布的原因"""


def run(*command: str) -> str:
    try:
        result = subprocess.run(command, capture_output=True, encoding="utf-8")
    except FileNotFoundError:
        raise ReleaseError(f"找不到 {command[0]}，請先安裝") from None

    if result.returncode != 0:
        raise ReleaseError(f"{' '.join(command)} 執行失敗\n{result.stderr.strip()}")

    return result.stdout.strip()


def note(text: str, version: str) -> str:
    """取得 CHANGELOG.md 中一個版本的內容; 標題的格式是「## v4.0.0（2026-12-23）」"""
    match = re.search(
        rf"^## {re.escape(version)}（\d{{4}}-\d{{2}}-\d{{2}}）\n(.*?)(?=^## |\Z)",
        text,
        re.MULTILINE | re.DOTALL,
    )

    if match is None or match[1].strip() == "":
        raise ReleaseError(f"CHANGELOG.md 沒有「## {version}（日期）」的內容")

    return match[1].strip()


def passed(commit: str) -> bool:
    """確認 check.yml 在這個 commit 已經通過; 只看這個工作流程, 因為 GitHub 會在 commit 上加入其他的檢查

    它在 PR 上執行, 不在合併後的 commit 執行, 所以也接受內容完全相同的上一個 commit
    """
    tree = run("git", "rev-parse", f"{commit}^{{tree}}")
    parent = run("git", "rev-list", "--parents", "-n", "1", commit).split()

    for itor in parent:
        if run("git", "rev-parse", f"{itor}^{{tree}}") != tree:
            continue

        data = json.loads(run("gh", "api", f"repos/{{owner}}/{{repo}}/actions/workflows/check.yml/runs?head_sha={itor}"))
        record = data["workflow_runs"]  # 新的在前

        if len(record) > 0 and record[0]["conclusion"] == "success":
            return True

    return False


def check(version: str) -> str:
    """確認目前的 commit 可以發布, 回傳 commit"""
    match = re.fullmatch(r"v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)", version)

    if match is None:
        raise ReleaseError(f"版號「{version}」的格式必須是 vX.Y.Z")

    run("git", "fetch", "--quiet", "--prune", "--tags", "origin")
    commit = run("git", "rev-parse", "HEAD")

    if run("git", "status", "--porcelain") != "":
        raise ReleaseError("還有沒提交的修改")

    if run("git", "tag", "--list", version) != "":
        raise ReleaseError(f"版本 {version} 已經存在")

    branch = run("git", "for-each-ref", "--contains", commit, "--format=%(refname:lstrip=3)", "refs/remotes/origin/").split()

    if any(itor == "dev" or itor.startswith("qa/") for itor in branch) is False:
        raise ReleaseError("目前的 commit 不在 GitHub 的 dev 或 qa/* 分支上")

    if re.search(rf"^module \S+/v{match[1]}$", run("git", "show", f"{commit}:go.mod"), re.MULTILINE) is None:
        raise ReleaseError(f"go.mod 的模組路徑與版號 {version} 的主版號不同")

    note(run("git", "show", f"{commit}:CHANGELOG.md"), version)

    if passed(commit) is False:
        raise ReleaseError(
            "目前的 commit 還沒有通過 CI\n"
            "CI 只在 PR 執行。合併的內容與 PR 檢查時不同也會這樣，例如合併前 dev 已經前進，或使用 squash 合併。\n"
            "這時請再開一個 PR，等檢查通過後以 merge commit 合併"
        )

    return commit


def publish(version: str) -> None:
    commit = check(version)
    main = run("git", "rev-parse", "refs/remotes/origin/main")
    print(f"將發布 {version}：\n")
    print(run("git", "log", "-1", "--format=  commit  %h%n  主旨    %s%n  時間    %ci", commit))
    print(f"\n{note(run('git', 'show', f'{commit}:CHANGELOG.md'), version)}\n")

    if input("main 會移到這個 commit，並推送版本標籤。確定發布請輸入 y：").strip() != "y":
        raise ReleaseError("已取消")

    run("git", "tag", "--annotate", version, "--message", version, commit)

    try:
        run(
            "git", "push", "--atomic", f"--force-with-lease=main:{main}", "origin",
            f"{commit}:refs/heads/main", f"refs/tags/{version}",
        )  # fmt: skip
    except (ReleaseError, KeyboardInterrupt):
        run("git", "tag", "--delete", version)  # 沒有推送成功, 移除本機的標籤, 才能再試一次
        raise

    print(f"已推送 {version}，GitHub Actions 檢查通過後會建立 Release")


def main(argument: list[str]) -> int:
    if len(argument) != 2 or argument[0] not in ("check", "note", "publish"):
        print(__doc__.strip(), file=sys.stderr)
        return 1

    command, version = argument

    try:
        if command == "check":
            print(f"{check(version)} 可以發布為 {version}")
        elif command == "note":
            with open("CHANGELOG.md", encoding="utf-8") as file:
                print(note(file.read(), version))
        else:
            publish(version)
    except ReleaseError as error:
        print(f"✗ {error}", file=sys.stderr)
        return 1
    except KeyboardInterrupt:
        print("✗ 已取消", file=sys.stderr)
        return 1

    return 0


if __name__ == "__main__":
    for stream in (sys.stdout, sys.stderr):
        stream.reconfigure(encoding="utf-8")

    sys.exit(main(sys.argv[1:]))
