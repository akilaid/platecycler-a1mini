# platecycler-a1mini

A Bambu Studio post-processing program for the Bambu Lab A1 mini with a Chitu PlateCycler.
When a print finishes, it ejects the plate and loads the next one.

It adds the swap moves to the end G-code just before the finish sound, so the sound plays once the
new plate is in place. G-code for other printers is left unchanged, and running it twice does
nothing.

## Install
Download the build for your system from **Releases**, or from the **Actions** artifacts.

- **macOS:** `chmod +x platecycler-a1mini-darwin-*`, then `xattr -c platecycler-a1mini-darwin-*`
  so Gatekeeper doesn't block it.
- **Windows:** use the `.exe` as is.

In Bambu Studio, open the A1 mini **process** preset and turn on **Advanced**. Under
**Others → Post-processing Scripts**, enter the full path to the program, then save the preset:

```
/Users/<you>/platecycler/platecycler-a1mini-darwin-arm64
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
