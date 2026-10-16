# Third party notices

MANA Code prototype uses MyGo and its terminal plugin (MIT), including the pinned sorrycc/mygo fork. The bundled Ghostty virtual terminal library is built from commit befcdfd2c3a1cb24d9ec886e93c95b2b5daa7028 (MIT). Their license texts are included in the licenses directory of each distribution.

The Go runtime and linked Go dependencies are governed by their respective license files in that directory. The exact dependency versions are recorded in go.mod and go.sum in the source distribution. Windows, macOS and Linux system libraries and system fonts are provided by the operating system.

MANA Code's original source is distributed under the MIT license in LICENSE. Existing third-party copyright and license notices remain applicable to their respective code and assets.

Phase one uses Mayoi as its feature and implementation baseline. As of prototype 0.2, no Mayoi application source or artwork has been imported. Its original MIT license and copyright notice are retained in licenses/Mayoi-LICENSE.txt as the upstream baseline reference. Future imports must retain the original notices and be recorded with their source paths, exact revisions and local modifications in UPSTREAM.md. MANA Code is independently maintained and is not an official Mayoi release.

- MyGo: https://github.com/egoist/mygo
- Mayoi: https://github.com/sorrycc/Mayoi/tree/119343b4458453c0a52f9bce8238fc5903cd9eff
- Pinned MyGo fork: https://github.com/sorrycc/mygo/tree/f58e5a0d8ba9
- Ghostty: https://github.com/ghostty-org/ghostty/tree/befcdfd2c3a1cb24d9ec886e93c95b2b5daa7028
