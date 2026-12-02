#!/usr/bin/env python3
"""Run the native GX build, security and packaging checks locally."""
import argparse
import os
from pathlib import Path
import platform
import re
import shutil
import subprocess
import sys

from font_pack import ensure

ROOT = Path(__file__).resolve().parents[1]


def run(*args, env=None, output=None):
    print("+", subprocess.list2cmdline(args), flush=True)
    return subprocess.run(args, cwd=ROOT, check=True, env=env, stdout=output,
                          stderr=subprocess.STDOUT if output else None)


def security():
    run("go", "run", "golang.org/x/vuln/cmd/govulncheck@v1.9.0",
        "./server/...", "./internal/transport", "./internal/netx", "./internal/session")
    run("go", "test", "-race",
        *("./server/internal/" + name for name in (
            "filelock", "netx", "session", "password", "db", "scheduler",
            "controlplane", "logx", "admin")),
        "./internal/authwire", "./internal/transport")
    run("go", "test", "-race", "-tags", "integration", "./server/internal/world",
        "-run", "TestAudit|TestTrade|TestQuestRollback|TestGuildLifecycle|TestConcurrentGoldPickup|TestInventoryOperationRollback",
        "-count=1", "-timeout=180s")
    run("go", "test", "-race", "-tags", "integration", "./server/cmd/gx_world",
        "-run", "^(TestTradeDurableBeforeAckAndDisconnectAgainstSQLite|TestQuestWriteFailureRetryAndDurableAckAgainstSQLite)$",
        "-count=1", "-timeout=300s")
    run("go", "test", "./internal/authwire", "-run", "^$", "-fuzz", "FuzzCredentialDecode", "-fuzztime", "10s")
    run("go", "test", "./server/internal/netx", "-run", "^$", "-fuzz", "FuzzFrames", "-fuzztime", "10s")


def vulkan(xvfb, output):
    binary = "./build/client/Shaiya GX"
    libraries = subprocess.check_output(["ldd", binary], cwd=ROOT, text=True)
    if re.search(r"lib(?:GL|EGL|bgfx)", libraries):
        raise SystemExit("The Vulkan client links a legacy graphics library.")
    env = dict(os.environ, GX_VULKAN_TEST="1", GX_VULKAN_TEST_WINDOW="x11",
               GX_VULKAN_VALIDATION="1", VK_VALIDATION_VALIDATE_SYNC="1")
    log = output / "vulkan.log"
    try:
        with log.open("w", encoding="utf-8") as stream:
            run(*xvfb, binary, "-vk-check", "-vk-validation", env=env, output=stream)
            run(*xvfb, "go", "test", "-tags", "vulkan integration", "-v",
                "./internal/render/vulkan", "-count=1", env=env, output=stream)
    finally:
        print(f"Vulkan log: {log}", flush=True)
    if re.search(r"Validation (?:Error|Warning)", log.read_text(encoding="utf-8", errors="replace")):
        raise SystemExit("Vulkan validation reported an error or warning.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, default=ROOT / "out" / "verify-local",
                        help="directory for the native archives and Vulkan log")
    args = parser.parse_args()
    platforms = {"linux": "linux-amd64", "win32": "windows-amd64"}
    if sys.platform not in platforms or platform.machine().lower() not in {"amd64", "x86_64"}:
        parser.error("Run on native x86-64 Linux or Windows.")
    linux = sys.platform == "linux"
    xvfb = ["xvfb-run", "-a"] if linux and shutil.which("xvfb-run") else []
    if linux and not xvfb and not os.environ.get("DISPLAY"):
        parser.error("Linux Vulkan checks require xvfb-run or an active X11 display.")
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=True)

    python = sys.executable
    target = platforms[sys.platform]
    run(python, "-m", "unittest", "discover", "-s", "tools", "-p", "test_package_bundle.py")
    run(python, "-m", "unittest", "discover", "-s", "server/tools", "-p", "test_*.py")
    run(python, "tools/generate_server_reference.py", "--check")
    if linux:
        security()
        run("bash", "tools/build.sh", env=dict(os.environ, GX_CLIENT_OUTPUT=str(ROOT / "build/client")))
        vulkan(xvfb, output)
    else:
        run("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "tools/build.ps1")
    fonts = ensure()
    run("go", "test", "-tags", "vulkan", "./internal/ui",
        "-run", "^TestExternalFontLazyCoverageAndEmojiClusters$", "-count=1",
        env=dict(os.environ, SHAIYA_DATA=str(fonts.parent)))
    run("go", "test", "-tags", "integration", "./server/...", "-count=1")
    run(python, "tools/check_publication.py", "--history")
    run(python, "tools/package_client.py", "--platform", target, "--output", str(output / "client"))
    run(python, "server/tools/package.py", "--platform", target, "--output", str(output / "server"))


if __name__ == "__main__":
    main()
