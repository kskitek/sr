# Implementation Plan: AUR Package for Speed Reader

## Overview
Create the necessary files and structure to publish the speed reader application to the Arch User Repository (AUR). This will allow Arch Linux users to install the package using AUR helpers like `yay` or `paru`.

## AUR Packaging Basics

The AUR requires two main files:
1. **PKGBUILD** - Build script that describes how to build and install the package
2. **.SRCINFO** - Metadata file generated from PKGBUILD

**Approach**: Create `sr-bin` binary package that downloads pre-built binaries from GitHub releases.
- Faster for users (no compilation needed)
- Simpler to maintain
- Can add source package later if requested
- Binary name: `sr` (shorter, easier to type)

## Prerequisites (Must Complete First)

### 1. Create Initial Release
The project currently has no tags or releases. You must:

```bash
# Create and push first tag
git tag -a v0.1.0 -m "Initial release"
git push origin v0.1.0
```

This will trigger the GoReleaser GitHub Action which will:
- Build binaries for Linux (amd64, arm64) and macOS
- Create release archives
- Generate checksums
- Publish release on GitHub at https://github.com/kskitek/sr/releases

### 2. Get Release Asset URLs and Checksums
After the release is published, you'll need:
- Download URLs for Linux x86_64 and aarch64 tarballs
- SHA256 checksums for each tarball (from checksums.txt)

These values are required for the PKGBUILD files.

## Implementation Steps

### Step 1: Update GoReleaser Configuration

✅ **COMPLETED**: Updated `.goreleaser.yaml` to change the binary name from `speedreader` to `sr`:

```yaml
builds:
  - env:
      - CGO_ENABLED=0
    goos:
      - linux
      - darwin
    goarch:
      - amd64
      - arm64
    binary: sr  # Changed from speedreader
    ldflags:
      - -s -w
      - -X main.version={{.Version}}
      - -X main.commit={{.Commit}}
      - -X main.date={{.Date}}
```

This ensures future releases will have the `sr` binary instead of `speedreader`.

### Step 2: Create sr-bin Package (Binary Package)

Create a new directory structure for the binary package:

```
sr-bin/
├── PKGBUILD
└── .SRCINFO
```

**File**: `aur/sr-bin/PKGBUILD`

```bash
# Maintainer: Your Name <your.email@example.com>
pkgname=sr-bin
pkgver=0.1.0
pkgrel=1
pkgdesc="Terminal-based speed reading application with ORP highlighting"
arch=('x86_64' 'aarch64')
url="https://github.com/kskitek/sr"
license=('MIT')
provides=('sr')
conflicts=('sr')

source_x86_64=("https://github.com/kskitek/sr/releases/download/v${pkgver}/sr_${pkgver}_Linux_x86_64.tar.gz")
source_aarch64=("https://github.com/kskitek/sr/releases/download/v${pkgver}/sr_${pkgver}_Linux_arm64.tar.gz")

# Checksums will be obtained from the release
sha256sums_x86_64=('REPLACE_WITH_ACTUAL_CHECKSUM')
sha256sums_aarch64=('REPLACE_WITH_ACTUAL_CHECKSUM')

package() {
    install -Dm755 "${srcdir}/sr" "${pkgdir}/usr/bin/sr"
    install -Dm644 "${srcdir}/README.md" "${pkgdir}/usr/share/doc/${pkgname}/README.md"
    install -Dm644 "${srcdir}/LICENSE" "${pkgdir}/usr/share/licenses/${pkgname}/LICENSE"
}
```

**Important Notes**:
- Binary name changed to `sr` (shorter, easier to type)
- Package name is `sr-bin` (convention for binary packages)
- `provides=('sr')` allows this package to satisfy dependencies on 'sr'
- `conflicts=('sr')` prevents installation alongside a potential source package
- Architecture-specific sources use `source_x86_64` and `source_aarch64`
- Checksums must match the release artifacts

### Step 3: Generate .SRCINFO File

Generate the metadata file from PKGBUILD:

```bash
cd aur/sr-bin
makepkg --printsrcinfo > .SRCINFO
```

The `.SRCINFO` file is auto-generated from PKGBUILD and is required by the AUR.

### Step 4: Test Package Locally

Before publishing, test the package:

```bash
cd aur/sr-bin
makepkg -si  # Build and install
sr -h  # Verify it works
sudo pacman -R sr-bin  # Uninstall
```

### Step 5: Create AUR Repository

Set up your AUR account and repository:

1. Create an AUR account at https://aur.archlinux.org/register
2. Add your SSH key to your AUR account (Settings → SSH Public Key)
3. Clone the AUR repository:

```bash
git clone ssh://aur@aur.archlinux.org/sr-bin.git
```

### Step 6: Publish to AUR

Copy files and push to AUR:

```bash
cd sr-bin
cp /path/to/project/aur/sr-bin/PKGBUILD .
cp /path/to/project/aur/sr-bin/.SRCINFO .
git add PKGBUILD .SRCINFO
git commit -m "Initial upload: sr-bin 0.1.0-1"
git push
```

### Step 7: Update Project README

Add installation instructions for Arch Linux users:

```markdown
### Arch Linux (AUR)

Using an AUR helper like `yay` or `paru`:

```bash
yay -S sr-bin
```

Manual installation from AUR:
```bash
git clone https://aur.archlinux.org/sr-bin.git
cd sr-bin
makepkg -si
```

Then run with:
```bash
sr -f file.txt
echo "text" | sr
```
```

## File Structure

After implementation, you'll have:

```
project-root/
├── main.go
├── README.md (updated)
├── LICENSE
├── go.mod
├── go.sum
├── .goreleaser.yaml (✅ updated: binary name changed to 'sr')
└── aur/
    └── sr-bin/
        ├── PKGBUILD
        └── .SRCINFO
```

Note: AUR package is published to a separate Git repo (ssh://aur@aur.archlinux.org/sr-bin.git), not in your main project repo. The `aur/` directory in your main repo is just for reference/backup.

## Maintenance Workflow

For each new release:

1. **Create release tag** in main repo:
   ```bash
   git tag -a v0.2.0 -m "Release v0.2.0"
   git push origin v0.2.0
   ```

2. **Wait for GitHub release** to complete (automatic via GitHub Actions)

3. **Update PKGBUILD in your main repo**:
   - Edit `aur/sr-bin/PKGBUILD`
   - Bump `pkgver` to new version
   - Reset `pkgrel` to 1
   - Update checksums with values from new release

4. **Regenerate .SRCINFO**:
   ```bash
   cd aur/sr-bin
   makepkg --printsrcinfo > .SRCINFO
   ```

5. **Test locally**:
   ```bash
   makepkg -si
   sr -h
   ```

6. **Commit and push to AUR repo**:
   ```bash
   cd /path/to/sr-bin-aur-repo
   cp /path/to/project/aur/sr-bin/PKGBUILD .
   cp /path/to/project/aur/sr-bin/.SRCINFO .
   git add PKGBUILD .SRCINFO
   git commit -m "Update to version 0.2.0"
   git push
   ```

## Checksums Reference

Get checksums from GitHub release:
1. Go to https://github.com/kskitek/sr/releases
2. Download `checksums.txt`
3. Extract relevant SHA256 values for Linux tarballs

For source package checksum:
```bash
curl -L https://github.com/kskitek/sr/archive/refs/tags/v0.1.0.tar.gz | sha256sum
```

## Verification Steps

After publishing to AUR:

1. **Test installation** on clean Arch system:
   ```bash
   yay -S sr-bin
   sr -h
   ```

2. **Verify package contents**:
   ```bash
   pacman -Ql sr-bin
   ```

   Should show:
   - `/usr/bin/sr`
   - `/usr/share/doc/sr-bin/README.md`
   - `/usr/share/licenses/sr-bin/LICENSE`

3. **Test functionality**:
   ```bash
   echo "test one two three" | sr -w 300
   ```

4. **Check package info**:
   ```bash
   yay -Si sr-bin
   ```

## Future: Adding Source Package (Optional)

If you later want to add a source package (`sr`), you can:
- Create a separate PKGBUILD that builds from source
- Publish to ssh://aur@aur.archlinux.org/sr.git
- Use `conflicts=('sr-bin')` to prevent installing both
- Refer to Go Package Guidelines for build flags

## Resources

- AUR Submission Guidelines: https://wiki.archlinux.org/title/AUR_submission_guidelines
- PKGBUILD Guide: https://wiki.archlinux.org/title/PKGBUILD
- Go Package Guidelines: https://wiki.archlinux.org/title/Go_package_guidelines

## Summary

**What you need to do**:
1. ✅ Update `.goreleaser.yaml` to change binary name from `speedreader` to `sr`
2. ⏳ Create and push v0.1.0 tag (triggers release build via GoReleaser)
3. ⏳ Wait for GitHub release to complete and get checksums
4. ⏳ Create `aur/sr-bin/PKGBUILD` with correct checksums
5. ⏳ Generate .SRCINFO file
6. ⏳ Test locally with makepkg
7. ⏳ Publish to AUR Git repository (ssh://aur@aur.archlinux.org/sr-bin.git)
8. ⏳ Update project README with AUR installation instructions

**Implementation order**:
1. **✅ DONE**: Update GoReleaser config (binary name change)
2. **NEXT**: Create GitHub release (prerequisite for getting checksums)
3. **THEN**: Create PKGBUILD and .SRCINFO files
4. **THEN**: Test and publish to AUR
5. **FINALLY**: Update README with installation instructions

## Current Status

**Completed**:
- ✅ GoReleaser configuration updated (binary name changed from `speedreader` to `sr`)

**Next Steps**:
1. Commit the GoReleaser change
2. Set up git remote (if not already configured)
3. Create and push v0.1.0 tag
4. Wait for GitHub Actions to create the release
5. Continue with remaining steps once release is available
