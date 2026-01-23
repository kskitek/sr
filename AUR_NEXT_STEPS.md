# AUR Package - Next Steps

## What's Been Completed

✅ **GoReleaser Configuration**: Binary name changed from `speedreader` to `sr`
✅ **GitHub Release**: v0.1.0 release exists with all required assets
✅ **PKGBUILD Created**: `aur/sr-bin/PKGBUILD` with correct checksums
✅ **SRCINFO Generated**: `aur/sr-bin/.SRCINFO` metadata file
✅ **Local Build Test**: Package builds successfully (tested on x86_64)
✅ **README Updated**: Added AUR installation instructions

## Package Details

- **Package name**: `sr-bin`
- **Version**: 0.1.0-1
- **Architectures**: x86_64, aarch64
- **Binary name**: `sr`
- **License**: MIT
- **GitHub Release URL**: https://github.com/kskitek/sr/releases/tag/v0.1.0

### Checksums

```
x86_64: 5df177f3319ef6e3adf004cfc9e6e0260a317abfb00dd469646456a126a70195
aarch64: 9aad0f2b3fb1e8a803af77edae4c2c3a9909f444ad867fae522ae7b1134040b8
```

### Package Contents

The package installs:
- `/usr/bin/sr` - The main binary
- `/usr/share/doc/sr-bin/README.md` - Documentation
- `/usr/share/licenses/sr-bin/LICENSE` - License file

## What You Need to Do Next

### 1. Test Installation (Optional)

If you want to test the package before publishing:

```bash
cd aur/sr-bin
makepkg -si
sr -h  # Test the binary
sudo pacman -R sr-bin  # Uninstall after testing
```

### 2. Set Up AUR Account

1. Create an account at https://aur.archlinux.org/register
2. Go to https://aur.archlinux.org/account/ (Settings)
3. Add your SSH public key under "SSH Public Key"

### 3. Clone AUR Repository

```bash
# Clone the AUR repository (this creates a new empty repo)
git clone ssh://aur@aur.archlinux.org/sr-bin.git aur-repo-sr-bin
cd aur-repo-sr-bin
```

### 4. Copy Files and Publish

```bash
# Copy the PKGBUILD and .SRCINFO from your main repo
cp /home/kskitek/wrk/sr/aur/sr-bin/PKGBUILD .
cp /home/kskitek/wrk/sr/aur/sr-bin/.SRCINFO .

# Commit and push to AUR
git add PKGBUILD .SRCINFO
git commit -m "Initial upload: sr-bin 0.1.0-1"
git push
```

### 5. Verify Publication

After pushing, your package will be available at:
- **AUR Page**: https://aur.archlinux.org/packages/sr-bin
- **Git URL**: https://aur.archlinux.org/sr-bin.git

Users can then install it with:
```bash
yay -S sr-bin
```

## Future Releases

When you create a new release (e.g., v0.2.0), you'll need to:

1. **Create and push the tag** (this triggers GitHub Actions automatically):
   ```bash
   git tag -a v0.2.0 -m "Release v0.2.0"
   git push origin v0.2.0
   ```

2. **Wait for GitHub Actions** to build and publish the release

3. **Get new checksums**:
   ```bash
   curl -sL https://github.com/kskitek/sr/releases/download/v0.2.0/checksums.txt
   ```

4. **Update PKGBUILD** in your main repo (`aur/sr-bin/PKGBUILD`):
   - Change `pkgver=0.2.0`
   - Reset `pkgrel=1`
   - Update both `sha256sums_x86_64` and `sha256sums_aarch64`

5. **Regenerate .SRCINFO**:
   ```bash
   cd aur/sr-bin
   makepkg --printsrcinfo > .SRCINFO
   ```

6. **Test locally**:
   ```bash
   makepkg -si
   sr -h
   ```

7. **Push to AUR**:
   ```bash
   cd /path/to/aur-repo-sr-bin
   cp /home/kskitek/wrk/sr/aur/sr-bin/PKGBUILD .
   cp /home/kskitek/wrk/sr/aur/sr-bin/.SRCINFO .
   git add PKGBUILD .SRCINFO
   git commit -m "Update to version 0.2.0"
   git push
   ```

## Files Structure

```
/home/kskitek/wrk/sr/
├── README.md (✅ updated with AUR instructions)
├── .goreleaser.yaml (✅ binary name: sr)
├── aur/
│   └── sr-bin/
│       ├── PKGBUILD (✅ ready to publish)
│       └── .SRCINFO (✅ ready to publish)
└── AUR_NEXT_STEPS.md (this file)
```

**Note**: The AUR repository (ssh://aur@aur.archlinux.org/sr-bin.git) is separate from your main project repo. The `aur/` directory in your main repo is for reference and version control.

## Resources

- AUR Submission Guidelines: https://wiki.archlinux.org/title/AUR_submission_guidelines
- PKGBUILD Guide: https://wiki.archlinux.org/title/PKGBUILD
- Go Package Guidelines: https://wiki.archlinux.org/title/Go_package_guidelines
- AUR Package Search: https://aur.archlinux.org/packages/

## Current Status Summary

**Ready to publish!** All files are created and tested. You just need to:
1. Set up your AUR account (if not already done)
2. Add your SSH key to AUR
3. Clone the AUR repo: `git clone ssh://aur@aur.archlinux.org/sr-bin.git`
4. Copy PKGBUILD and .SRCINFO to the cloned repo
5. Push to AUR

The package has been successfully built and verified locally. Once published, users will be able to install it with `yay -S sr-bin`.
