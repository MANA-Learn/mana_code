# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
import argparse
import importlib.util
import io
import pathlib
import struct
import tarfile
import tempfile
import unittest

spec = importlib.util.spec_from_file_location("public_beta_builder", pathlib.Path(__file__).with_name("build-public-beta.py"))
beta = importlib.util.module_from_spec(spec)
spec.loader.exec_module(beta)


class PublicBetaDistributionTests(unittest.TestCase):
    def test_binary_architecture_and_format_rejection(self):
        with tempfile.TemporaryDirectory() as d:
            p = pathlib.Path(d) / "native"
            for arch, machine in [("amd64", 62), ("arm64", 183)]:
                header = bytearray(64)
                header[:6] = b"\x7fELF\x02\x01"
                struct.pack_into("<H", header, 18, machine)
                p.write_bytes(header)
                beta.common.verify_binary(p, "linux", arch)
                with self.assertRaises(ValueError):
                    beta.common.verify_binary(p, "linux", "arm64" if arch == "amd64" else "amd64")
            pe = bytearray(128)
            pe[:2] = b"MZ"
            struct.pack_into("<I", pe, 60, 64)
            pe[64:68] = b"PE\0\0"
            struct.pack_into("<H", pe, 68, 0x8664)
            struct.pack_into("<H", pe, 88, 0x20b)
            p.write_bytes(pe)
            beta.common.verify_binary(p, "windows", "amd64")
            with self.assertRaises(ValueError):
                beta.common.verify_binary(p, "windows", "arm64")
            p.write_bytes(b"not executable")
            for osname in ["linux", "windows", "darwin"]:
                with self.assertRaises(ValueError):
                    beta.common.verify_binary(p, osname, "amd64")

    def test_existing_output_and_wrong_channel_do_not_build(self):
        with tempfile.TemporaryDirectory() as d:
            sentinel = pathlib.Path(d) / "keep"
            sentinel.write_bytes(b"old candidate")
            for version in ["0.43.0-beta.1", "0.43.0-alpha.1", "beta.1;unsafe"]:
                args = argparse.Namespace(target="linux-amd64", version=version, output=d, go=None)
                with self.assertRaises(ValueError):
                    beta.build(args)
            self.assertEqual(sentinel.read_bytes(), b"old candidate")

    def test_tar_readback_rejects_content_mode_links_and_extra_files(self):
        with tempfile.TemporaryDirectory() as d:
            root = pathlib.Path(d)
            source = root / "source"
            source.mkdir()
            exe = source / "mana"
            exe.write_bytes(b"real executable bytes")
            exe.chmod(0o755)
            expected = {"mana": beta.common.sha(exe)}
            archive = root / "package.tar.gz"
            with tarfile.open(archive, "w:gz") as t:
                t.add(exe, arcname="MANA Code/mana")
            beta.validate_tar(archive, source, expected)
            for kind in ["content", "mode", "symlink", "extra", "duplicate", "traversal"]:
                with self.subTest(kind=kind), tarfile.open(archive, "w:gz") as t:
                    info = tarfile.TarInfo("MANA Code/mana")
                    info.mode = 0o644 if kind == "mode" else 0o755
                    if kind == "symlink":
                        info.type = tarfile.SYMTYPE
                        info.linkname = "../../escape"
                    data = b"changed" if kind == "content" else exe.read_bytes()
                    info.size = 0 if kind == "symlink" else len(data)
                    t.addfile(info, None if kind == "symlink" else io.BytesIO(data))
                    if kind in ["extra", "duplicate", "traversal"]:
                        extra = tarfile.TarInfo({"extra": "MANA Code/log", "duplicate": info.name, "traversal": "../escape"}[kind])
                        t.addfile(extra, io.BytesIO(b""))
                with self.assertRaises(ValueError):
                    beta.validate_tar(archive, source, expected)


if __name__ == "__main__":
    unittest.main()
