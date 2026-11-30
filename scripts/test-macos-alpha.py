#!/usr/bin/env python3
# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
"""Validate an extracted Mac prerelease, then run local Go and native checks."""
import argparse
import hashlib
import json
import os
import pathlib
import platform
import re
import signal
import stat
import subprocess
import sys
import tempfile
import zipfile
from importlib.machinery import SourceFileLoader

ROOT = pathlib.Path(__file__).resolve().parent.parent
builder = SourceFileLoader("mana_mac_builder", str(ROOT / "scripts/build-macos.py")).load_module()


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def extract(archive, destination):
    with zipfile.ZipFile(archive) as z:
        names = z.namelist()
        if len(names) != len(set(names)):
            raise ValueError("Duplicate archive members")
        for entry in z.infolist():
            path = pathlib.PurePosixPath(entry.filename)
            mode = entry.external_attr >> 16
            if path.is_absolute() or ".." in path.parts or "\\" in entry.filename or not stat.S_ISREG(mode):
                raise ValueError("Unsafe archive member: " + entry.filename)
        z.extractall(destination)
        for entry in z.infolist():
            (destination / entry.filename).chmod(stat.S_IMODE(entry.external_attr >> 16))


def logged(args, log, env=None, timeout=2400):
    with log.open("wb") as f:
        process = subprocess.Popen([str(a) for a in args], cwd=ROOT, env=env, stdout=f,
                                   stderr=subprocess.STDOUT, start_new_session=True)
        try:
            code = process.wait(timeout=timeout)
        except subprocess.TimeoutExpired:
            os.killpg(process.pid, signal.SIGTERM)
            try:
                process.wait(timeout=5)
            except subprocess.TimeoutExpired:
                os.killpg(process.pid, signal.SIGKILL)
                process.wait()
            raise ValueError("Timed out; logs/state retained: " + str(log))
    if code:
        raise ValueError("Command exit " + str(code) + "; inspect " + str(log))


def verify_files(directory):
    expected = {}
    for line in (directory / "SHA256SUMS").read_text().splitlines():
        checksum, name = line.split("  ", 1)
        path = pathlib.PurePosixPath(name)
        if path.is_absolute() or ".." in path.parts or name in expected:
            raise ValueError("Invalid checksum manifest")
        expected[name] = checksum
        if digest(directory / name) != checksum:
            raise ValueError("Package checksum mismatch: " + name)
    actual = {p.relative_to(directory).as_posix() for p in directory.rglob("*") if p.is_file()}
    if actual != set(expected) | {"SHA256SUMS"}:
        raise ValueError("Unexpected package entries")


def restore_probe(exe, output, env):
    fixture = pathlib.Path(tempfile.mkdtemp(prefix="mana-alpha-restore-"))
    first, second = fixture / "Alpha", fixture / "Beta"
    first.mkdir(); second.mkdir()
    (first / "first.txt").write_text("Alpha window\n窗口 A 😀\n")
    loose = second / "loose.txt"
    loose.write_text("Independent window\n窗口 B 😀\n")
    snapshots = {p: p.read_bytes() for p in [first / "first.txt", loose]}
    for tabs in [False, True]:
        state = fixture / ("tabs" if tabs else "windows")
        state.mkdir()
        saved = {"manaNativeFrames": [
            {"id":11,"projects":[str(first)],"activeProject":str(first)},
            {"id":4,"projects":[str(second)],"activeProject":""}],
            "manaProjectOrder":[str(first),str(second)],"manaActiveProject":str(first),
            "sessions": {str(first):{"columns":[{"tabs":[{"file":"first.txt"}],"active":0}],"column":0},
                "\x00mana:loose-files:4":{"columns":[{"tabs":[{"file":str(loose),"manaExternal":True}],"active":0}],"column":0}}}
        (state / "state.json").write_text(json.dumps(saved))
        (state / "settings.json").write_text(json.dumps({"projectTabs":tabs}))
        for n in [1,2]:
            report = output / (state.name + "-restore-" + str(n) + ".json")
            command = [exe,"--state",state,"--smoke-window-restore-report",report]
            if n == 2:
                command = ["open","-W","-n",exe.parents[2],"--args","--state",state,"--smoke-window-restore-report",report]
            logged(command,report.with_suffix(".log"),env,90)
            result = json.loads(report.read_text())
            if not result.get("passed") or result.get("native_windows") != (1 if tabs else 2):
                raise ValueError("Native restore failed: " + str(report))
    if any(p.read_bytes() != data for p,data in snapshots.items()):
        raise ValueError("Restore changed source text")
    return str(fixture)


def validate(args):
    if sys.platform != "darwin":
        raise ValueError("Run on a logged-in macOS desktop")
    archive = pathlib.Path(args.archive).absolute()
    if not re.fullmatch("[0-9a-f]{64}", args.expected_sha256) or digest(archive) != args.expected_sha256:
        raise ValueError("Archive does not match independently supplied SHA-256")
    output = pathlib.Path(args.output).absolute()
    if ROOT / "build" not in output.resolve().parents or output.exists():
        raise ValueError("Choose a fresh output directory under build/")
    output.mkdir(parents=True)
    package = output / "extracted"
    extract(archive, package)
    verify_files(package)
    info = json.loads((package / "PACKAGE-INFO.json").read_text())
    arch = "amd64" if platform.machine() == "x86_64" else "arm64"
    channel = args.expected_channel
    if info["target"] != "darwin-" + arch or info["channel"] != channel or builder.release_channel(info["version"]) != channel:
        raise ValueError("This package does not match the native host architecture/expected channel")
    profile = builder.release_profile(channel)
    if info["defaultStateProfile"] != "MANA Code/" + profile:
        raise ValueError("Package metadata has an unexpected default profile")
    before = builder.source_record()
    if before["sourceSHA256"] != info["sourceSHA256"]:
        raise ValueError("Current source differs from the packaged source; retain outputs")
    exe = package / "MANA Code.app/Contents/MacOS/mana"
    library = package / "MANA Code.app/Contents/Resources/libghostty-vt.dylib"
    builder.verify_macho(exe, arch); builder.verify_macho(library, arch)
    env = dict(os.environ, PATH=str(ROOT / ".tools/go/bin") + os.pathsep + os.environ.get("PATH", ""),
               GOPATH=str(ROOT / ".tools/gopath"),GOCACHE=str(ROOT / ".tools/gocache"),GOTOOLCHAIN="local",GOWORK="off",
               MANA_TEST_GHOSTTY=str(library),GIT_CONFIG_NOSYSTEM="1")
    env.pop("GOFLAGS",None)
    gitconfig = output / "empty.gitconfig"; gitconfig.write_text("")
    env["GIT_CONFIG_GLOBAL"] = str(gitconfig)
    for key in ["MANA_PACKAGE_TEST_SOURCE","MANA_RESOURCE_PROFILE_DIR"]:
        env.pop(key,None)
    go = ROOT / ".tools/go/bin/go"
    print("Native smoke from the actual extracted .app",flush=True)
    logged(["bash",package/"test-macos.sh",package],output/"native-smoke.log",env,300)
    # Test no --state startup using a temporary HOME, with legacy-profile
    # sentinels. This validates actual alpha defaults, not just a unit helper.
    home = pathlib.Path(tempfile.mkdtemp(prefix="mana-alpha-home-"))
    legacy = home / "Library/Application Support/MANA Code/prototype"
    legacy.mkdir(parents=True);(legacy/"sessions.json").write_bytes(b"legacy session sentinel")
    old_ui = home / "Library/Application Support/mana"
    old_ui.mkdir(parents=True);(old_ui/"sentinel").write_bytes(b"legacy native UI sentinel")
    other = home / "Library/Application Support/MANA Code" / ("macos-alpha" if channel == "beta" else "public-beta")
    other.mkdir(parents=True);(other/"sentinel").write_bytes(b"other prerelease sentinel")
    default_report = output / "default-state-smoke.json"
    isolated_env = dict(env,HOME=str(home))
    logged([exe,"--smoke-report",default_report],output/"default-state.log",isolated_env,300)
    result = json.loads(default_report.read_text())
    state = home / "Library/Application Support/MANA Code" / profile
    if not result.get("passed") or not (state/"sessions.json").is_file() or not (state/"native-ui").is_dir():
        raise ValueError("Default prerelease state/native UI isolation failed")
    if (legacy/"sessions.json").read_bytes()!=b"legacy session sentinel" or (old_ui/"sentinel").read_bytes()!=b"legacy native UI sentinel":
        raise ValueError("Alpha touched a legacy profile")
    if (other/"sentinel").read_bytes()!=b"other prerelease sentinel":
        raise ValueError("Prerelease touched another channel")
    print("Default alpha profile protected; checking native restart/layout",flush=True)
    fixture = restore_probe(exe,output,env)
    print("Full local Go regression (40-minute limit); logs: " + str(output),flush=True)
    logged([go,"test","-mod=readonly","-p","1","-count=1","-timeout","40m","-tags","mana_bundled","-json","./..."],output/"go-test.jsonl",env)
    counts = {"pass":0,"skip":0,"fail":0}
    for line in (output / "go-test.jsonl").read_text().splitlines():
        e = json.loads(line)
        if e.get("Test") and "/" not in e["Test"] and e.get("Action") in counts:
            counts[e["Action"]] += 1
    if counts["fail"] or not counts["pass"]:
        raise ValueError("Invalid Go test coverage")
    print("Go regression: " + str(counts),flush=True)
    logged([go,"vet","-mod=readonly","-tags","mana_bundled","./..."],output/"vet.log",env)
    logged([go,"test","-mod=readonly","-count=1","-tags","mana_bundled","github.com/egoist/mygo/plugins/terminal"],output/"terminal.log",env)
    logged([go,"test","-mod=readonly","-count=1","-race","./internal/mayoi/review","./internal/localization"],output/"race.log",env)
    verify_files(package)
    if builder.source_record() != before:
        raise ValueError("Source changed during validation")
    validation = {"passed":True,"version":info["version"],"target":info["target"],
                  "macOS":platform.mac_ver()[0],"architecture":platform.machine(),
                  "archiveSHA256":args.expected_sha256,"sourceSHA256":before["sourceSHA256"],
                  "goTests":counts,"goPackageParallelism":1,"vet":True,"terminal":True,"race":True,"nativeSmoke":True,
                  "channel":channel,"defaultProfileIsolation":True,"defaultStateProfile":info["defaultStateProfile"],
                  "defaultProfileHome":str(home),"restoreFixture":fixture,
                  "restoreRuns":4,"launchServicesRestarts":2,"restoreModes":["two-native-windows","project-tabs"],
                  "appleSignedOrNotarized":False,"otherArchitectureRuntimeVerified":False}
    builder.write_json(output / "VALIDATION.json",validation)
    print(json.dumps(validation,indent=2),flush=True)


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--archive",required=True)
    p.add_argument("--expected-sha256",required=True)
    p.add_argument("--output",required=True)
    p.add_argument("--expected-channel",choices=["alpha","beta"],default="alpha")
    args=p.parse_args()
    try:
        validate(args)
    except (ValueError,OSError,subprocess.SubprocessError) as e:
        print("Alpha validation failed; evidence retained: " + str(e),file=sys.stderr)
        return 1
    return 0


if __name__=="__main__":
    sys.exit(main())
