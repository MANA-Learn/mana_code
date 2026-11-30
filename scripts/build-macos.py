#!/usr/bin/env python3
# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
"""Build a self-contained local alpha or beta. No signing, installation or publishing."""
import argparse
import hashlib
import json
import os
import pathlib
import plistlib
import re
import shutil
import struct
import subprocess
import sys
import tempfile
import zipfile

ROOT = pathlib.Path(__file__).resolve().parent.parent
MAX_BYTES = 30_000_000
CPUS = {"amd64": 0x01000007, "arm64": 0x0100000C}
GHOST_LICENSE_SHA = "386211873e5b7a02f663ae4d7adf96285999f91608f8f9f31fecfd0f4095e6f1"


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run(args, env=None):
    return subprocess.check_output([str(a) for a in args], cwd=ROOT, env=env, text=True).strip()


def verify_macho(path, arch):
    with path.open("rb") as f:
        header = f.read(8)
    if len(header) != 8 or struct.unpack("<II", header) != (0xFEEDFACF, CPUS[arch]):
        raise ValueError("Mach-O architecture mismatch: " + str(path))


def verify_binary(path, target_os, arch):
    if target_os == "darwin":
        return verify_macho(path, arch)
    with path.open("rb") as f:
        header = f.read(64)
        if target_os == "linux":
            machine = 62 if arch == "amd64" else 183
            if len(header) < 20 or header[:6] != b"\x7fELF\x02\x01" or struct.unpack_from("<H", header, 18)[0] != machine:
                raise ValueError("ELF architecture mismatch: " + str(path))
        elif target_os == "windows":
            if len(header) < 64 or header[:2] != b"MZ":
                raise ValueError("Invalid PE file: " + str(path))
            f.seek(struct.unpack_from("<I", header, 60)[0])
            pe = f.read(26)
            machine = 0x8664 if arch == "amd64" else 0xAA64
            if len(pe) < 26 or pe[:4] != b"PE\0\0" or struct.unpack_from("<H", pe, 4)[0] != machine or pe[24:26] != b"\x0b\x02":
                raise ValueError("PE architecture mismatch: " + str(path))
        else:
            raise ValueError("Unsupported OS: " + target_os)


def release_channel(version):
    match = re.fullmatch(r"\d+\.\d+\.\d+-(alpha|beta)\.\d+", version)
    if not match:
        raise ValueError("Use a version such as 0.43.0-alpha.1 or 0.43.0-beta.1")
    return match[1]


def release_profile(channel):
    return "macos-alpha" if channel == "alpha" else "public-beta"


def source_record():
    paths = run(["git", "ls-files", "--cached", "--others", "--exclude-standard", "-z"]).split("\0")
    files = {}
    for name in sorted(set(p for p in paths if p)):
        top = name.split("/", 1)[0]
        if top not in {"cmd", "internal", "third_party", "testdata", "scripts", "licenses"} and name not in {"go.mod", "go.sum", "AGENTS.md", "LICENSE", "THIRD_PARTY_NOTICES.md", "docs/distribution-upstream.md", "docs/macos-alpha-guide.md", "docs/public-beta-guide.md"}:
            continue
        path = ROOT / name
        if path.is_symlink():
            files[name] = hashlib.sha256(os.readlink(path).encode()).hexdigest()
        elif path.is_file():
            files[name] = sha(path)
    encoded = json.dumps(files, sort_keys=True, ensure_ascii=True).encode()
    return {"commit": run(["git", "rev-parse", "HEAD"]),
            "dirty": bool(run(["git", "status", "--porcelain"])),
            "sourceSHA256": hashlib.sha256(encoded).hexdigest(), "scope": "code, tests, build scripts and packaging inputs", "files": files}


def native_library(arch, target_os="darwin"):
    manifest = json.loads((ROOT / "third_party/mygo/plugins/terminal/mygo-plugin.json").read_text())
    native = manifest["libraries"][0]["files"][target_os + "-" + arch]
    cache = ROOT / ".tools/mac-natives" / native["sha256"] / native["name"]
    if cache.exists():
        if sha(cache) != native["sha256"]:
            raise ValueError("Cached Ghostty checksum mismatch; retained: " + str(cache))
    else:
        cache.parent.mkdir(parents=True, exist_ok=True)
        # Download only this pinned public native library; never execute it here.
        with tempfile.NamedTemporaryFile(dir=cache.parent, delete=False) as f:
            temporary = pathlib.Path(f.name)
        # The system curl uses macOS trust configuration. Python.org builds
        # may have no configured CA bundle; do not disable TLS verification.
        curl = "/usr/bin/curl" if sys.platform == "darwin" else shutil.which("curl")
        if not curl:
            raise ValueError("curl with configured system TLS trust is required")
        subprocess.run([curl, "--fail", "--location", "--proto", "=https",
                        "--proto-redir", "=https", "--connect-timeout", "30", "--max-time", "180",
                        "--output", str(temporary), native["url"]], check=True)
        if sha(temporary) != native["sha256"]:
            raise ValueError("Downloaded Ghostty checksum mismatch; retained: " + str(temporary))
        temporary.replace(cache)
    verify_binary(cache, target_os, arch)
    return cache, native["sha256"]


def copy_licenses(resources, go, env):
    dest = resources / "licenses"
    dest.mkdir()
    for source, name in [
        (ROOT / "licenses/Mayoi-LICENSE.txt", "Mayoi-LICENSE.txt"),
        (ROOT / "licenses/Ghostty-LICENSE.txt", "ghostty-LICENSE.txt"),
        (ROOT / "licenses/Lucide-Feather-LICENSE.txt", "Lucide-Feather-LICENSE.txt"),
        (ROOT / "third_party/mygo/LICENSE", "mygo-LICENSE.txt"),
        (ROOT / "third_party/mygo/internal/shader/LICENSE", "mygo-Ebiten-shader-Apache-2.0.txt"),
        (pathlib.Path(run([go, "env", "GOROOT"], env)) / "LICENSE", "go-LICENSE.txt"),
    ]:
        shutil.copyfile(source, dest / name)
    # Enumerate the modules actually linked, without downloading unrelated test
    # modules or depending on directories/licenses from a previous distribution.
    template = "{{if .Module}}{{.Module.Path}}|{{if .Module.Replace}}{{.Module.Replace.Dir}}{{else}}{{.Module.Dir}}{{end}}{{end}}"
    modules = set(run([go, "list", "-mod=readonly", "-tags", "mana_bundled", "-deps", "-f", template, "./cmd/mana"], env).splitlines())
    for entry in sorted(modules):
        if "|" not in entry:
            continue
        name, directory = entry.split("|", 1)
        if name == "mana":
            continue
        if not directory:
            raise ValueError("Module directory missing: " + name)
        copied = False
        for filename in ["LICENSE", "LICENSE.txt", "COPYING", "AUTHORS", "PATENTS"]:
            path = pathlib.Path(directory) / filename
            if path.is_file():
                shutil.copyfile(path, dest / (name.replace("/", "_") + "-" + filename + ".txt"))
                copied = True
        if not copied:
            raise ValueError("No license found for linked module: " + name)


def write_json(path, data):
    path.write_text(json.dumps(data, indent=2, ensure_ascii=False) + "\n")


def checksums(directory):
    return {p.relative_to(directory).as_posix(): sha(p)
            for p in sorted(directory.rglob("*")) if p.is_file() and p.name != "SHA256SUMS"}


def validate_archive(archive, directory, expected):
    with zipfile.ZipFile(archive) as z:
        if set(z.namelist()) != set(expected):
            raise ValueError("Archive file set mismatch")
        for name, digest in expected.items():
            info = z.getinfo(name)
            if hashlib.sha256(z.read(name)).hexdigest() != digest:
                raise ValueError("Archive content mismatch: " + name)
            mode = info.external_attr >> 16
            if mode != (directory / name).stat().st_mode:
                raise ValueError("Archive permissions mismatch: " + name)


def build(args):
    if args.arch not in CPUS:
        raise ValueError("Supported architectures: amd64 (Intel), arm64 (Apple Silicon)")
    channel = release_channel(args.version)
    output = pathlib.Path(args.output).absolute()
    if output.exists():
        raise ValueError("Output already exists; retain it and choose a fresh --output: " + str(output))
    # This script owns only a new distribution under ignored build/.
    if ROOT / "build" not in output.resolve().parents:
        raise ValueError("--output must be a new directory inside this repository's build/")
    go = args.go or shutil.which("go") or str(ROOT / ".tools/go/bin" / ("go.exe" if os.name == "nt" else "go"))
    env = dict(os.environ, GOOS="darwin", GOARCH=args.arch, CGO_ENABLED="0", GOTOOLCHAIN="local",
               GOPATH=str(ROOT / ".tools/gopath"), GOCACHE=str(ROOT / ".tools/gocache"))
    # Do not inherit external overlays/workspaces/build flags into an alpha.
    env.pop("GOFLAGS", None)
    env["GOWORK"] = "off"
    if run([go, "env", "GOVERSION"], env) != "go1.27.2":
        raise ValueError("This alpha baseline requires Go 1.27.2")
    if sha(ROOT / "licenses/Ghostty-LICENSE.txt") != GHOST_LICENSE_SHA:
        raise ValueError("Pinned Ghostty license checksum mismatch")
    before = source_record()
    library, library_sha = native_library(args.arch)
    output.mkdir(parents=True, exist_ok=False)
    app = output / "MANA Code.app/Contents"
    executable = app / "MacOS/mana"
    resources = app / "Resources"
    executable.parent.mkdir(parents=True)
    resources.mkdir()
    flags = "-s -w -X main.releaseVersion=" + args.version + " -X main.releaseChannel=" + channel + " -X github.com/egoist/mygo.production=1"
    print("Building darwin-" + args.arch + " " + args.version, flush=True)
    run([go, "build", "-mod=readonly", "-tags", "mana_bundled", "-trimpath", "-ldflags", flags, "-o", executable, "./cmd/mana"], env)
    verify_macho(executable, args.arch)
    shutil.copyfile(library, resources / "libghostty-vt.dylib")
    copy_licenses(resources, go, env)
    guide = "docs/macos-alpha-guide.md" if channel == "alpha" else "docs/public-beta-guide.md"
    for source, name in [("LICENSE", "LICENSE.txt"), ("THIRD_PARTY_NOTICES.md", "THIRD_PARTY_NOTICES.md"),
                         ("docs/distribution-upstream.md", "UPSTREAM.md"), (guide, "README.md")]:
        shutil.copyfile(ROOT / source, resources / name)
    meta = {"version": args.version, "channel": channel, "target": "darwin-" + args.arch,
            "production": True, "updateFeed": "", "updatePublicKey": "",
            "executableSHA256": sha(executable), "ghosttySHA256": library_sha,
            "sourceSHA256": before["sourceSHA256"], "go": "go1.27.2",
            "defaultStateProfile": "MANA Code/" + release_profile(channel), "runtimeVerified": False}
    write_json(resources / "BUILD-INFO.json", meta)
    version = args.version.split("-")[0]
    (app / "Info.plist").write_bytes(plistlib.dumps({
        "CFBundleExecutable": "mana", "CFBundleIdentifier": "com.mana-learn.mana-code." + channel,
        "CFBundleName": "mana", "CFBundleDisplayName": "MANA Code " + channel.title(), "CFBundlePackageType": "APPL",
        "CFBundleShortVersionString": version, "CFBundleVersion": version, "NSHighResolutionCapable": True,
        "LSMinimumSystemVersion": "15.0"}))
    size = sum(p.stat().st_size for p in app.parent.rglob("*") if p.is_file())
    if size > MAX_BYTES:
        raise ValueError("Complete .app exceeds 30 MB; retained for diagnosis")
    if source_record() != before:
        raise ValueError("Source changed during build; output retained, not accepted")
    write_json(output / "SOURCE-INFO.json", before)
    shutil.copyfile(ROOT / guide, output / "README.md")
    shutil.copyfile(ROOT / "scripts/test-macos.sh", output / "test-macos.sh")
    # A launcher checks architecture before handing the complete bundle to macOS.
    # Double-clicking the .app itself uses the same isolated alpha defaults.
    label, machine = ("Intel-x64", "x86_64") if args.arch == "amd64" else ("Apple-Silicon", "arm64")
    launch = '#!/bin/bash\nset -euo pipefail\ncd "$(dirname "$0")"\n'
    launch += 'if [ "$(uname -m)" != "' + machine + '" ]; then\n  echo "This package requires ' + label + '." >&2\n  exit 2\nfi\n'
    start, test = "Start " + channel.title() + ".command", "Test " + channel.title() + ".command"
    (output / start).write_text(launch + 'open -n "./MANA Code.app"\n')
    (output / test).write_text(launch + 'bash ./test-macos.sh "$PWD"\n')
    for name in [start, test, "test-macos.sh"]:
        (output / name).chmod(0o755)
    write_json(output / "PACKAGE-INFO.json", {**meta, "installedBytes": size,
              "architectureLabel": label, "appleSignedOrNotarized": False})
    files = checksums(output)
    (output / "SHA256SUMS").write_text("".join(h + "  " + name + "\n" for name, h in files.items()))
    files["SHA256SUMS"] = sha(output / "SHA256SUMS")
    archive = output.parent / ("MANA-Code-" + args.version + "-macOS-" + label + ".zip")
    if archive.exists():
        raise ValueError("Archive exists; never replace an older candidate: " + str(archive))
    with zipfile.ZipFile(archive, "x", compression=zipfile.ZIP_DEFLATED, compresslevel=9) as z:
        for name in sorted(files):
            z.write(output / name, name)
    validate_archive(archive, output, files)
    result = {"archive": str(archive), "archiveSHA256": sha(archive), "files": len(files),
              "installedBytes": size, "executableSHA256": meta["executableSHA256"],
              "sourceSHA256": before["sourceSHA256"], "target": meta["target"], "runtimeVerified": False}
    write_json(output.parent / (output.name + "-result.json"), result)
    print(json.dumps(result, indent=2), flush=True)
    return result


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--arch", choices=sorted(CPUS), required=True, help="amd64=Intel; arm64=Apple Silicon; separate packages")
    p.add_argument("--version", default="0.43.0-alpha.1")
    p.add_argument("--output", required=True, help="fresh directory under build/")
    p.add_argument("--go", help="Go 1.27.2 executable; defaults to PATH then .tools/go/bin/go")
    args = p.parse_args()
    try:
        build(args)
    except (ValueError, OSError, subprocess.CalledProcessError) as e:
        print("Mac alpha build failed: " + str(e), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
