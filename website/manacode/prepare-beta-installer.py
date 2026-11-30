#!/usr/bin/env python3
# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
"""Prepare exact NSIS inputs locally; never compiles, installs or publishes."""
import argparse
import hashlib
import json
import pathlib
import re
import shutil
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def prepare(args):
    payload = pathlib.Path(args.payload).resolve()
    output = pathlib.Path(args.output).absolute()
    if output.exists() or ROOT / "build" not in output.resolve().parents:
        raise ValueError("Choose a new output under build/; existing files are preserved")
    if any(c in str(payload) + str(output) for c in '$"\r\n'):
        raise ValueError("NSIS input paths must not contain preprocessor/string metacharacters")
    if (payload / "SHA256SUMS").is_symlink():
        raise ValueError("Checksum manifest must be a regular file")
    info = json.loads((payload / "BUILD-INFO.json").read_text())
    match = re.fullmatch(r"(\d+)\.(\d+)\.(\d+)-beta\.(\d+)", info["version"])
    if not match or info.get("channel") != "beta" or info.get("target") != "windows-amd64" or not info.get("production"):
        raise ValueError("Expected a Windows amd64 production beta payload")
    if any(int(n) > 65535 for n in match.groups()):
        raise ValueError("Version components exceed PE limits")
    if not re.fullmatch(r"[0-9a-f]{64}", args.expected_executable_sha256) or sha(payload / "MANA.exe") != args.expected_executable_sha256 or info["executableSHA256"] != args.expected_executable_sha256:
        raise ValueError("Executable does not match independently supplied SHA-256")
    allowed = {"MANA.exe", "ghostty-vt.dll", "BUILD-INFO.json", "README.md", "LICENSE.txt", "THIRD_PARTY_NOTICES.md", "UPSTREAM.md"}
    expected = {}
    for line in (payload / "SHA256SUMS").read_text().splitlines():
        digest, name = line.split("  ", 1)
        if name in expected or not re.fullmatch(r"[A-Za-z0-9_.\-/]+", name) or ".." in pathlib.PurePosixPath(name).parts:
            raise ValueError("Invalid or duplicate manifest path")
        if name not in allowed and not (name.startswith("licenses/") and name.count("/") == 1 and name.endswith(".txt")):
            raise ValueError("Unexpected payload file: " + name)
        if (payload / name).is_symlink() or sha(payload / name) != digest:
            raise ValueError("Payload checksum/link mismatch: " + name)
        expected[name] = digest
    if not allowed.issubset(expected):
        raise ValueError("Incomplete payload")
    expected["SHA256SUMS"] = sha(payload / "SHA256SUMS")
    actual = {p.relative_to(payload).as_posix() for p in payload.rglob("*") if p.is_file() or p.is_symlink()}
    if actual != set(expected):
        raise ValueError("Unexpected payload entries")
    manifest = json.loads((ROOT / "third_party/mygo/plugins/terminal/mygo-plugin.json").read_text())
    pinned = manifest["libraries"][0]["files"]["windows-amd64"]["sha256"]
    if sha(payload / "ghostty-vt.dll") != pinned:
        raise ValueError("Pinned Ghostty checksum mismatch")
    output.mkdir(parents=True, exist_ok=False)
    template = pathlib.Path(__file__).with_name("beta-installer.nsi")
    shutil.copyfile(template, output / "installer.nsi")
    lines = ['Delete "$INSTDIR\\' + name.replace("/", "\\") + '"' for name in sorted(expected)]
    lines.append('RMDir "$INSTDIR\\licenses"')
    (output / "uninstall-files.nsh").write_text("\n".join(lines) + "\n")
    exe = output / ("MANA-Code-" + info["version"] + "-Windows-x64-Setup.exe")
    command = ["makensis", "/INPUTCHARSET", "UTF8", "/DPAYLOAD=" + str(payload), "/DOUTPUT=" + str(exe),
               "/DAPP_VERSION=" + info["version"], "/DFILE_VERSION=" + ".".join(match.groups()),
               "/DUNINSTALL_LIST=" + str(output / "uninstall-files.nsh"), str(output / "installer.nsi")]
    record = {"version": info["version"], "payloadFiles": expected, "payload": str(payload),
              "templateSHA256": sha(template), "preparerSHA256": sha(pathlib.Path(__file__)),
              "compilerArguments": command, "compiled": False, "runtimeVerified": False,
              "note": "Prepare again on Windows for native paths. Execute arguments with NSIS 3.13; installer/device validation remains required."}
    (output / "INSTALLER-INPUTS.json").write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps({"output": str(output), "version": info["version"], "payloadFiles": len(expected), "compiled": False}))


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--payload", required=True)
    p.add_argument("--expected-executable-sha256", required=True)
    p.add_argument("--output", required=True)
    try:
        prepare(p.parse_args())
    except (ValueError, OSError, KeyError) as e:
        print(str(e), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
