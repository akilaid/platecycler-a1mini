# platecycler-a1mini

A Bambu Studio post-processing program for the Bambu Lab A1 mini with a Chitu PlateCycler.
When a print finishes, it ejects the plate and loads the next one.

It adds the swap moves to the end G-code just before the finish sound, so the sound plays once the
new plate is in place. G-code for other printers is left unchanged, and running it twice does
nothing.

## Install
Download the build for your system from **Releases**, or from the **Actions** artifacts.

### macOS: allow it to run
macOS won't run a program downloaded in a browser unless it comes from a verified developer, and
the download also loses its "executable" permission. Run these once in Terminal; for an Intel Mac,
use `darwin-amd64` instead of `darwin-arm64`:

```bash
mkdir -p ~/platecycler
mv ~/Downloads/platecycler-a1mini-darwin-arm64 ~/platecycler/
chmod +x ~/platecycler/platecycler-a1mini-darwin-arm64   # make it executable
xattr -c ~/platecycler/platecycler-a1mini-darwin-arm64   # clear the "downloaded from the internet" flag
~/platecycler/platecycler-a1mini-darwin-arm64            # test: should print the usage text
```

If you skip `xattr -c`, macOS blocks the program and Bambu Studio reports "Post-processing script … failed".
Keep it outside Documents, Desktop and Downloads, otherwise macOS asks for permission before Bambu Studio can run it.
After replacing it with a newer download, run the `chmod` and `xattr` lines again.

### Windows
Use the `.exe` as is. If Windows blocks it, right-click it → **Properties** → tick **Unblock** → **OK**.

### Bambu Studio
In Bambu Studio, open the A1 mini **process** preset and turn on **Advanced**. Under
**Others → Post-processing Scripts**, enter the full path to the program, then save the preset:

```
~/platecycler/platecycler-a1mini-darwin-arm64
C:\platecycler\platecycler-a1mini-windows-amd64.exe
```

To let the plate cool before it is ejected, add `-cool <minutes>` after the path, for example `... -cool 10`.

## Build
```
go test ./...
go build .
```
Push a tag such as `v1.0.0` to publish a release with builds for macOS, Windows and Linux,
on x86-64 and ARM64.
