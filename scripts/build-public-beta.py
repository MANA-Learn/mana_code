#!/usr/bin/env python3
# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
"""Build local public-beta candidates. Never installs, signs or publishes."""
import argparse
import importlib.util
import json
import os
import pathlib
import shutil
import subprocess
import sys
import tarfile
import zipfile

ROOT = pathlib.Path(__file__).resolve().parent.parent
spec = importlib.util.spec_from_file_location("mana_distribution", ROOT / "scripts/build-macos.py")
common = importlib.util.module_from_spec(spec)
spec.loader.exec_module(common)
TARGETS = ("windows-amd64", "darwin-amd64", "darwin-arm64", "linux-amd64")


def validate_tar(archive, source, expected):
    with tarfile.open(archive, "r:gz") as t:
        entries = t.getmembers()
        names = [e.name for e in entries]
        if len(names) != len(set(names)) or set(names) != {"MANA Code/" + n for n in expected}:
            raise ValueError("Archive file set mismatch")
        for e in entries:
            name = e.name.removeprefix("MANA Code/")
            if not e.isfile() or common.hashlib.sha256(t.extractfile(e).read()).hexdigest() != expected[name]:
                raise ValueError("Archive content mismatch: " + name)
            if e.mode != ((source / name).stat().st_mode & 0o777):
                raise ValueError("Archive permissions mismatch: " + name)


def build(args):
    if common.release_channel(args.version) != "beta":
        raise ValueError("Public beta requires a -beta.N version")
    target_os, arch = args.target.split("-")
    if args.target not in TARGETS:
        raise ValueError("Unsupported public-beta target")
    if target_os == "darwin":
        return common.build(argparse.Namespace(arch=arch, version=args.version, output=args.output, go=args.go))
    output = pathlib.Path(args.output).absolute()
    if output.exists() or ROOT / "build" not in output.resolve().parents:
        raise ValueError("Use a fresh output directory inside build/; existing outputs are never replaced")
    go = args.go or shutil.which("go") or str(ROOT / ".tools/go/bin" / ("go.exe" if os.name == "nt" else "go"))
    env = dict(os.environ, GOOS=target_os, GOARCH=arch, CGO_ENABLED="0", GOTOOLCHAIN="local",
               GOPATH=str(ROOT / ".tools/gopath"), GOCACHE=str(ROOT / ".tools/gocache"), GOWORK="off")
    env.pop("GOFLAGS", None)
    if common.run([go, "env", "GOVERSION"], env) != "go1.27.2":
        raise ValueError("This baseline requires Go 1.27.2")
    if common.sha(ROOT / "licenses/Ghostty-LICENSE.txt") != common.GHOST_LICENSE_SHA:
        raise ValueError("Pinned Ghostty license checksum mismatch")
    before = common.source_record()
    library, library_sha = common.native_library(arch, target_os)
    output.mkdir(parents=True, exist_ok=False)
    source = output / "MANA Code"
    source.mkdir()
    executable = source / ("MANA.exe" if target_os == "windows" else "mana")
    flags = "-s -w -X main.releaseVersion=" + args.version + " -X main.releaseChannel=beta -X github.com/egoist/mygo.production=1"
    if target_os == "windows":
        flags += " -H windowsgui"
    print("Building " + args.target + " " + args.version, flush=True)
    common.run([go, "build", "-mod=readonly", "-tags", "mana_bundled", "-trimpath", "-ldflags", flags,
                "-o", executable, "./cmd/mana"], env)
    executable.chmod(0o755)
    common.verify_binary(executable, target_os, arch)
    shutil.copyfile(library, source / library.name)
    common.copy_licenses(source, go, env)
    for src, name in [("LICENSE", "LICENSE.txt"), ("THIRD_PARTY_NOTICES.md", "THIRD_PARTY_NOTICES.md"),
                      ("docs/distribution-upstream.md", "UPSTREAM.md"), ("docs/public-beta-guide.md", "README.md")]:
        shutil.copyfile(ROOT / src, source / name)
    meta = {"version": args.version, "channel": "beta", "target": args.target, "production": True,
            "updateFeed": "", "updatePublicKey": "", "executableSHA256": common.sha(executable),
            "ghosttySHA256": library_sha, "sourceSHA256": before["sourceSHA256"], "go": "go1.27.2",
            "defaultStateProfile": "MANA Code/public-beta", "runtimeVerified": False,
            "publisherSigned": False}
    common.write_json(source / "BUILD-INFO.json", meta)
    if target_os == "linux":
        # Preserve the caller's working directory and all arguments.
        launcher = source / "Start Beta.sh"
        launcher.write_text('#!/bin/sh\nset -eu\n'
                            'if [ "$(uname -s)" != Linux ] || [ "$(uname -m)" != x86_64 ]; then\n'
                            '  echo "This package requires Linux x86_64." >&2; exit 2\nfi\n'
                            'base=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)\n'
                            'exec "$base/mana" "$@"\n')
        launcher.chmod(0o755)
    files = common.checksums(source)
    (source / "SHA256SUMS").write_text("".join(h + "  " + n + "\n" for n, h in files.items()))
    files["SHA256SUMS"] = common.sha(source / "SHA256SUMS")
    size = sum(p.stat().st_size for p in source.rglob("*") if p.is_file())
    if size > common.MAX_BYTES:
        raise ValueError("Complete distribution exceeds 30 MB; retained for diagnosis")
    if common.source_record() != before:
        raise ValueError("Source changed during build; output retained, not accepted")
    common.write_json(output / "SOURCE-INFO.json", before)
    suffix = ".zip" if target_os == "windows" else ".tar.gz"
    archive = output / ("MANA-Code-" + args.version + "-" + args.target + suffix)
    if target_os == "windows":
        with zipfile.ZipFile(archive, "x", compression=zipfile.ZIP_DEFLATED, compresslevel=9) as z:
            for name in sorted(files):
                z.write(source / name, "MANA Code/" + name)
        # Check bytes and file modes using paths relative to output.
        common.validate_archive(archive, output, {"MANA Code/" + n: h for n, h in files.items()})
    else:
        with tarfile.open(archive, "x:gz") as t:
            for name in sorted(files):
                t.add(source / name, arcname="MANA Code/" + name, recursive=False)
        validate_tar(archive, source, files)
    result = {**meta, "archive": str(archive), "archiveSHA256": common.sha(archive),
              "installedBytes": size, "files": len(files)}
    common.write_json(output / "PACKAGE-INFO.json", result)
    print(json.dumps(result, indent=2), flush=True)
    return result


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--target", choices=TARGETS, required=True)
    p.add_argument("--version", default="0.43.0-beta.1")
    p.add_argument("--output", required=True, help="fresh directory under build/")
    p.add_argument("--go", help="Go 1.27.2 executable")
    try:
        build(p.parse_args())
    except (ValueError, OSError, subprocess.CalledProcessError) as e:
        print("Public-beta build failed; evidence retained: " + str(e), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
