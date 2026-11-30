# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
import argparse
import pathlib
import stat
import struct
import tempfile
import unittest
import zipfile
from importlib.machinery import SourceFileLoader

HERE=pathlib.Path(__file__).resolve().parent
build=SourceFileLoader('build_mac_test',str(HERE/'build-macos.py')).load_module()
probe=SourceFileLoader('probe_mac_test',str(HERE/'test-macos-alpha.py')).load_module()

class MacDistributionTests(unittest.TestCase):
    def test_architecture_mismatch_and_non_macho_are_rejected(self):
        with tempfile.TemporaryDirectory() as d:
            p=pathlib.Path(d)/'library'
            for arch,cpu in build.CPUS.items():
                p.write_bytes(struct.pack('<II',0xFEEDFACF,cpu))
                build.verify_macho(p,arch)
                other='arm64' if arch=='amd64' else 'amd64'
                with self.assertRaises(ValueError):build.verify_macho(p,other)
            p.write_bytes(b'not a library')
            with self.assertRaises(ValueError):build.verify_macho(p,'amd64')

    def test_existing_output_is_preserved_before_build_or_download(self):
        with tempfile.TemporaryDirectory() as d:
            p=pathlib.Path(d);(p/'sentinel').write_bytes(b'keep')
            args=argparse.Namespace(arch='amd64',version='0.43.0-alpha.1',output=d,go=None)
            with self.assertRaisesRegex(ValueError,'already exists'):build.build(args)
            self.assertEqual((p/'sentinel').read_bytes(),b'keep')

    def test_archive_readback_and_executable_modes(self):
        with tempfile.TemporaryDirectory() as d:
            root=pathlib.Path(d);source=root/'source';source.mkdir()
            exe=source/'MANA Code.app/Contents/MacOS/mana';exe.parent.mkdir(parents=True)
            exe.write_bytes(b'executable');exe.chmod(0o755)
            archive=root/'app.zip'
            with zipfile.ZipFile(archive,'w') as z:z.write(exe,exe.relative_to(source).as_posix())
            expected={exe.relative_to(source).as_posix():build.sha(exe)}
            build.validate_archive(archive,source,expected)
            probe.extract(archive,root/'extracted')
            self.assertEqual((root/'extracted'/next(iter(expected))).stat().st_mode,exe.stat().st_mode)
            with self.assertRaises(ValueError):build.validate_archive(archive,source,{})

    def test_extraction_rejects_paths_links_and_duplicates(self):
        for names,mode in [(['../escape'],stat.S_IFREG|0o644),(['/escape'],stat.S_IFREG|0o644),
                           (['link'],stat.S_IFLNK|0o777),(['same','same'],stat.S_IFREG|0o644)]:
            with self.subTest(names=names),tempfile.TemporaryDirectory() as d:
                root=pathlib.Path(d);archive=root/'bad.zip'
                with zipfile.ZipFile(archive,'w') as z:
                    for name in names:
                        info=zipfile.ZipInfo(name);info.external_attr=mode<<16;z.writestr(info,b'bad')
                with self.assertRaises(ValueError):probe.extract(archive,root/'out')
                self.assertFalse((root/'escape').exists())

if __name__=='__main__':unittest.main()
