"""以暫存的 Git 倉庫測試發布, 不連到真正的遠端"""

import contextlib
import io
import json
import os
import pathlib
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest import mock

sys.path.insert(0, str(pathlib.Path(__file__).parent))
import release  # noqa: E402

CHANGELOG = "# CHANGELOG\n\n## 未發布\n\n## v4.1.0（2027-01-05）\n\n### 新增\n\n- 新功能\n\n## v4.0.0（2026-12-23）\n\n- 重製\n\n## [3.0.11] - 2026-04-15\n\n### Added\n\n- 舊版的記錄\n"


def git(*argument: str, cwd: pathlib.Path | None = None) -> str:
    return subprocess.run(["git", *argument], check=True, capture_output=True, encoding="utf-8", cwd=cwd).stdout.strip()


def commit(name: str, text: str, cwd: pathlib.Path | None = None) -> str:
    pathlib.Path(cwd or ".", name).write_text(text, encoding="utf-8", newline="\n")
    git("add", name, cwd=cwd)
    git("commit", "--quiet", "--message", name, cwd=cwd)
    return git("rev-parse", "HEAD", cwd=cwd)


class ReleaseTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        """建立一次範本, 每個測試複製一份"""
        temp = tempfile.TemporaryDirectory(ignore_cleanup_errors=True)
        cls.addClassCleanup(temp.cleanup)
        cls.source = pathlib.Path(temp.name)
        work = cls.source / "work"
        git("init", "--quiet", "--bare", "origin.git", cwd=cls.source)
        git("init", "--quiet", "--initial-branch=main", "work", cwd=cls.source)

        for k, v in {"user.name": "test", "user.email": "test@example.com", "core.autocrlf": "false"}.items():
            git("config", k, v, cwd=work)

        git("remote", "add", "origin", "../origin.git", cwd=work)
        commit("go.mod", "module github.com/yinweli/Sheeter/v4\n\ngo 1.25.0\n", cwd=work)
        git("push", "--quiet", "origin", "main", cwd=work)
        git("switch", "--quiet", "--create", "dev", cwd=work)
        git("switch", "--quiet", "--create", "feature/log", cwd=work)
        cls.feature = commit("CHANGELOG.md", CHANGELOG, cwd=work)
        git("switch", "--quiet", "dev", cwd=work)
        git("merge", "--quiet", "--no-ff", "--message", "Doc | 更新紀錄 (#1)", "feature/log", cwd=work)
        git("push", "--quiet", "origin", "dev", cwd=work)
        cls.head = git("rev-parse", "HEAD", cwd=work)

    def setUp(self) -> None:
        temp = tempfile.TemporaryDirectory(ignore_cleanup_errors=True)
        self.addCleanup(temp.cleanup)
        self.addCleanup(os.chdir, os.getcwd())
        shutil.copytree(self.source, temp.name, dirs_exist_ok=True)
        os.chdir(pathlib.Path(temp.name, "work"))
        self.check = {self.feature: ["success"]}  # check.yml 的結果, 新的在前; 只在 PR 的 commit 執行
        real = release.run

        def run(*command: str) -> str:
            if command[0] != "gh":
                return real(*command)

            path, itor = command[2].split("?head_sha=")
            self.assertEqual(path, "repos/{owner}/{repo}/actions/workflows/check.yml/runs")
            return json.dumps({"workflow_runs": [{"conclusion": v} for v in self.check.get(itor, [])]})

        patch = mock.patch.object(release, "run", run)
        patch.start()
        self.addCleanup(patch.stop)

    def call(self, *argument: str, answer: str = "y") -> tuple[int, str, str]:
        stdout, stderr = io.StringIO(), io.StringIO()

        with contextlib.redirect_stdout(stdout), contextlib.redirect_stderr(stderr), mock.patch("builtins.input", return_value=answer):
            code = release.main(list(argument))

        return code, stdout.getvalue(), stderr.getvalue()

    def remote(self, name: str) -> str:
        return git("ls-remote", "origin", name).split("\t")[0]

    def fail(self, version: str, message: str) -> None:
        """確認不能發布, 而且遠端沒有改變"""
        before = git("ls-remote", "origin")
        code, _, stderr = self.call("publish", version)
        self.assertEqual(code, 1)
        self.assertIn(message, stderr)
        self.assertEqual(git("ls-remote", "origin"), before)

    def test_publish(self) -> None:
        code, stdout, stderr = self.call("publish", "v4.1.0")
        self.assertEqual((code, stderr), (0, ""))
        self.assertIn("- 新功能", stdout)
        self.assertEqual(self.remote("refs/heads/main"), self.head)
        self.assertEqual(self.remote("refs/tags/v4.1.0^{}"), self.head)
        self.fail("v4.1.0", "已經存在")

    def test_hotfix(self) -> None:
        self.call("publish", "v4.0.0")
        git("switch", "--quiet", "--create", "qa/20270105", "v4.0.0")
        fix = commit("fix.go", "package fix\n")
        git("push", "--quiet", "origin", "qa/20270105")
        self.check[fix] = ["success"]
        self.assertEqual(self.call("publish", "v4.1.0")[0], 0)
        self.assertEqual(self.remote("refs/heads/main"), fix)

    def test_cancel(self) -> None:
        before = git("ls-remote", "origin")
        self.assertEqual(self.call("publish", "v4.1.0", answer="")[0], 1)
        self.assertEqual(git("ls-remote", "origin"), before)
        self.assertEqual(git("tag"), "")

    def test_version(self) -> None:
        for itor in ("4.1.0", "v4.1", "v4.01.0", "v2026.12.23.1", "v4.1.0-beta"):
            self.fail(itor, "格式必須是 vX.Y.Z")

        self.fail("v5.0.0", "主版號不同")
        self.fail("v4.2.0", "CHANGELOG.md 沒有「## v4.2.0（日期）」的內容")

    def test_dirty(self) -> None:
        pathlib.Path("note.txt").write_text("筆記", encoding="utf-8")
        self.fail("v4.1.0", "還有沒提交的修改")

    def test_branch(self) -> None:
        git("switch", "--quiet", "feature/log")
        git("commit", "--quiet", "--allow-empty", "--message", "還沒合併")
        git("push", "--quiet", "origin", "feature/log")
        self.fail("v4.1.0", "不在 GitHub 的 dev 或 qa/* 分支上")

    def test_check(self) -> None:
        for itor in ([], ["failure"], [None], ["cancelled", "success"]):
            self.check = {self.feature: itor}
            self.fail("v4.1.0", "還沒有通過 CI")

        # 合併後的內容與 PR 不同時, PR 的檢查不算
        self.check = {self.feature: ["success"]}
        commit("go.sum", "")
        git("push", "--quiet", "origin", "dev")
        self.fail("v4.1.0", "還沒有通過 CI")

    def test_race(self) -> None:
        """其他人同時移動了 main 時不覆蓋"""
        answer = git("rev-parse", "feature/log")

        def move(_: str) -> str:
            git("push", "--quiet", "../origin.git", f"{answer}:refs/heads/main")
            return "y"

        with mock.patch("builtins.input", move), contextlib.redirect_stdout(io.StringIO()):
            with self.assertRaises(release.ReleaseError):
                release.publish("v4.1.0")

        self.assertEqual(self.remote("refs/heads/main"), answer)
        self.assertEqual(self.remote("refs/tags/v4.1.0"), "")
        self.assertEqual(git("tag"), "")

    def test_interrupt(self) -> None:
        """推送時中斷後可以再試一次"""
        real = release.run

        def run(*command: str) -> str:
            if command[1] == "push":
                raise KeyboardInterrupt

            return real(*command)

        with mock.patch.object(release, "run", run):
            code, _, stderr = self.call("publish", "v4.1.0")

        self.assertEqual((code, stderr), (1, "✗ 已取消\n"))
        self.assertEqual(git("tag"), "")
        self.assertEqual(self.call("publish", "v4.1.0")[0], 0)

    def test_program(self) -> None:
        with self.assertRaisesRegex(release.ReleaseError, "找不到 no-such-program，請先安裝"):
            release.run("no-such-program")

    def test_other_remote(self) -> None:
        """其他遠端的 dev 不算"""
        git("remote", "add", "fork", "../origin.git")
        commit("note.go", "package note\n")
        git("update-ref", "refs/remotes/fork/dev", "HEAD")
        self.fail("v4.1.0", "不在 GitHub 的 dev 或 qa/* 分支上")

    def test_note(self) -> None:
        self.assertEqual(self.call("note", "v4.1.0"), (0, "### 新增\n\n- 新功能\n", ""))
        self.assertEqual(self.call("note", "v4.0.0"), (0, "- 重製\n", ""))

    def test_usage(self) -> None:
        for itor in ([], ["check"], ["push", "v4.0.0"]):
            code, _, stderr = self.call(*itor)
            self.assertEqual(code, 1)
            self.assertIn("用法", stderr)


if __name__ == "__main__":
    unittest.main()
