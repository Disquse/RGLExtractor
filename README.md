# RGL Extractor
[![Release](https://github.com/Disquse/RGLExtractor/actions/workflows/release.yml/badge.svg)](https://github.com/Disquse/RGLExtractor/actions/workflows/release.yml)

A tool for extracting content from Rockstar Games Launcher's (RGL) RAGE Packfiles (currently just `Launcher.rpf`).
RGL uses RPF7 (like GTA V) but with a different AES encryption key. The key is not included, but the tool can automatically locate it in Launcher.exe.

This tool is intended for educational purposes only.

## How to use
- Download the latest [release](https://github.com/Disquse/RGLExtractor/releases).
- Unzip `RGLExtractor.exe`
- Run the tool with the required arguments. For example:
`.\RGLExtractor.exe --rgl "C:\Program Files\Rockstar Games\Launcher" --out "C:\Launcher_rpf"`

## Building
Download and install [Go](https://go.dev) (1.21+) toolchain.

```powershell
# Clone and build.
git clone "https://github.com/Disquse/RGLExtractor"
cd RGLExtractor
go build

# Extract Launcher's RPF content.
.\RGLExtractor.exe --rgl "C:\Program Files\Rockstar Games\Launcher" --out "C:\Launcher_rpf"
# Decrypt title.rgl files (recursively).
.\RGLExtractor.exe --titles "C:\Launcher_rpf" --out "C:\titles_rgl"
```

## Thanks
- dexyfex for [CodeWalker](https://github.com/dexyfex/CodeWalker)
- 0x1F9F1 for [Swage](https://github.com/0x1F9F1/Swage)
- kelindar for [iostream](https://github.com/kelindar/iostream)

## License
MIT.
