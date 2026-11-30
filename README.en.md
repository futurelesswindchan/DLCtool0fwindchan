<div align="center">
  <img src="assets/kazeusa.svg" width="840" alt="KAZEUSA Logo" />
  <br>
  <h1>KAZEUSA</h1>

  <p>
    <img src="https://img.shields.io/badge/Wails-v2.15+-red.svg?style=flat&logo=wails" alt="Wails" />
    <img src="https://img.shields.io/badge/Vue-3.4+-%2335495e.svg?style=flat&logo=vuedotjs&logoColor=%234FC08D" alt="Vue.js" />
    <img src="https://img.shields.io/badge/TypeScript-5.3+-%23007ACC.svg?style=flat&logo=typescript&logoColor=white" alt="TypeScript" />
    <img src="https://img.shields.io/badge/Go-1.27.0+-%2300ADD8.svg?style=flat&logo=go&logoColor=white" alt="Go" />
    <img src="https://img.shields.io/badge/Powered_by-OpenSteamTool-2ea44f.svg?style=flat&logo=steam&logoColor=white" alt="Powered by OST" />
    <img src="https://img.shields.io/badge/license-CC%20BY--NC--SA%204.0-lightgrey.svg?style=flat" alt="License" />
  </p>

  <p>
    <a href="README.md">简体中文</a> | <b>English</b>
  </p>
</div>

---

> An elegant, secure, and decoupled Steam Game DLC manifest & decryption key package manager 🚀
>
> [!NOTE]
> **Language Notice:** Both the KAZEUSA application UI and the linked blog tutorial are currently available in **Simplified Chinese only** — an official English translation is not available yet. English UI localization is planned (see [#8](https://github.com/futurelesswindchan/DLCtool0fwindchan/issues/8)), though the target release has not been confirmed.

<div align="center">
  <table>
    <tr>
      <td><img width="445" alt="preview_light" src=".github/images/preview_light.png" /></td>
      <td><img width="445" alt="preview_dark" src=".github/images/preview_dark.png" /></td>
    </tr>
    <tr>
      <td align="center">☀️ Light Mode (Default)</td>
      <td align="center">🌙 Dark Mode</td>
    </tr>
  </table>
</div>

---

## 📖 Reintroducing Ourselves to the World

Hello there! 👋 Welcome to the v2.1 era of Windchan's DLC Magic Workshop!

Starting with v2, this project has been officially renamed **KAZEUSA**.  
No longer an all-in-one "injector configuration tool" as it used to be, it has evolved into a powerful yet restrained **Steam Game DLC manifest & decryption key manager**.

For maximum stability and safety, we designed a strict **Three-Layer Decoupled Architecture**:

```text
🌐 Online Manifest & Key Repositories (Community-Maintained)
       ↓
       ↓ Fetch, probe, parse, compare
       ↓
📦 KAZEUSA (Our turf!)
       ↓
       ↓ Cleanly places sanitized .lua manifests into config/lua/
       ↓ and .manifest files into depotcache/
       ↓
🔧 Injector Layer (OpenSteamTool)
```

⚠️ **Three Unbreakable Rules**:  
To avoid stepping on the toes of the Steam client or the underlying unlocker, KAZEUSA makes the following promises:

1. **Never modify or overwrite any existing Steam files.** It only adds reversible data files (`config/lua/*.lua`, `depotcache/*.manifest`) and only deletes files that it wrote itself.
2. **Never write to or interfere with the injector's own configuration files.**
3. **Never install, update, or repair the injector itself.**

If you run into Steam crashes or unexpected exits, it's definitely not KAZEUSA's fault! We're just a well-behaved file courier~ 📦

---

## ✨ Core Features

- 🍻 **Clean, Compact & Portable**\
  KAZEUSA stores all runtime and data files inside a `.kazeusa` folder right next to the `.exe`, with zero reliance on the Windows Registry or system directories — leaving no trace behind on your system `>w<`! Powered by Wails and Go, it compiles into a single standalone EXE of just **10+ MB**: download and run, delete and it's gone~
- 🌍 **Magic Source Discovery: Online Manifest & Key Comparison**\
  Still hunting all over the internet for DLC manifest files? Just enter a game's name or AppID, and KAZEUSA will concurrently probe multiple built-in online repositories, generating a side-by-side comparison showing how many DLCs each source can unlock. Pick the best one and deploy with a single click!
- ⚡ **Seamless Hot Reload: Magic in 0.5 Seconds**\
  Thanks to OpenSteamTool's file-watching mechanism, simply check the DLCs you want in KAZEUSA and switch back to Steam — they'll be recognized within 500ms! Say goodbye to endlessly restarting Steam.
- 📦 **Granular Retention Control**\
  Fetched a manifest, but don't want to install everything? The DLC list provides single-page, fine-grained toggling, automatically persisting every change to disk so your selections are remembered permanently. Prefer importing local `.zip` archives manually? Smooth drag-and-drop is still right there for you~
- 🧩 **Automatic Manifest Placement & Safe Cleanup**\
  Automatically writes `.manifest` files into Steam's `depotcache` during deployment so games and standalone-depot DLCs can download properly. Existing files are never overwritten, and uninstalling only removes files claimed by KAZEUSA that are not used by any other game.
- 🎨 **Obsessively Handcrafted UI**\
  No bloated UI component libraries! Built on Vue 3, every element — from buttons to radio inputs — is handcrafted from scratch. Modern flat aesthetics, frameless immersive design, dual color themes, and fully interruptible animations throughout~(๑•̀ㅂ•́)و✧

---

## 🚀 Quick Start

> **Not sure where to begin? Completely new to this?**
>
> Since long, image-heavy tutorials don't fit comfortably inside a GitHub README, I've put together an **up-to-date, step-by-step illustrated guide** on my blog!
>
> 👉 **[KAZEUSA User Guide (Chinese)](https://qwq.windchan0v0.xyz/articles/frontend/kazeusa)**

---

## 💬 Found a Bug? (Issues)

- 🐞&💡 Encountered a tool-level error, UI freeze, blank screen, or have a great idea for an improvement?
- 👉 [Drop a coin into the Issue wishing well~](https://github.com/futurelesswindchan/DLCtool0fwindchan/issues)
- ⚠️ Note: For **Steam crashes, games failing to launch, or DLCs not taking effect**, please reach out to the OpenSteamTool or manifest-source communities for help — those are genuinely outside KAZEUSA's scope!

---

## 🛠️ Developer Guide (Local Development & Building from Source)

If you'd like to compile a clean portable EXE from source yourself, or explore how everything fits together under the hood, welcome aboard!

### Prerequisites

1. Set up [Go (1.27.0+)](https://golang.org/doc/install).
2. Set up [Node.js (18+)](https://nodejs.org/en/) (for building the frontend).
3. Install the Wails CLI:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.15.0
```

### Build Commands

```bash
# Clone the repository and install frontend dependencies
git clone https://github.com/futurelesswindchan/DLCtool0fwindchan.git
cd DLCtool0fwindchan/frontend
npm i

# Return to the repository root
cd ..

# 🔮 Start live development mode (with frontend HMR & backend reload!)
wails dev

# 🔨 Build locally to summon a standalone EXE in build/bin/
wails build -clean
```

> Locally built EXEs display version `dev` on the About page and are intended for personal testing only.
> Official releases are distributed exclusively via [GitHub Releases](https://github.com/futurelesswindchan/DLCtool0fwindchan/releases),
> automatically built by GitHub Actions on tag push, complete with SHA256 checksums and build provenance attestations.

### Verifying Downloaded Files

Release EXEs are automatically built by GitHub Actions from the corresponding tagged source code; build logs are publicly viewable on the repository's Actions tab.

1. Verify the SHA256 checksum against the attached `SHA256SUMS.txt`:

   ```powershell
   Get-FileHash .\kazeusa-*.exe -Algorithm SHA256
   ```

2. Verify the build provenance attestation (requires [GitHub CLI](https://cli.github.com/)):

   ```powershell
   gh attestation verify .\kazeusa-*.exe -R futurelesswindchan/DLCtool0fwindchan
   ```

The Lanzou Cloud mirror hosts the exact same file as GitHub Releases, with an identical hash.

---

## 💖 Special Thanks

KAZEUSA is able to run so lightly and gracefully thanks to the incredible contributions of the open-source community.

Deepest respect and gratitude to the amazing projects and developers shining behind the scenes! _(sending enthusiastic virtual hugs awa)_

<div align="center">
  <table>
    <tr>
      <td align="center" width="45%">
        <br/>
        <a href="https://github.com/OpenSteam001/OpenSteamTool">
          <img src="https://raw.githubusercontent.com/OpenSteam001/OpenSteamTool/main/docs/logo-animated.svg" width="180" alt="OpenSteamTool Logo">
          <br/>
          <h3>OpenSteamTool</h3>
        </a>
        A powerful next-generation open-source Steam unlocking engine<br/>
        (The core powerhouse behind this project 🚀)
        <br/><br/>
      </td>
      <td align="center" width="55%">
        <br/>
        <a href="https://wails.io/">
          <!-- Official Wails Logo -->
          <img src="https://wails.io/img/wails-logo-horizontal.svg" width="360" alt="Wails Logo">
          <br/>
          <h3>Wails</h3>
        </a>
        An extraordinarily elegant Go + Web desktop application framework<br/>
        (Giving KAZEUSA its featherweight build and gorgeous looks 🎨)
        <br/><br/>
      </td>
    </tr>
  </table>
</div>

## 📄 License

This project is licensed under [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/deed.en).  
In short: you're welcome to study, share, and modify it, as long as you **give appropriate credit** and **never use it for commercial purposes** awa!

_Made with love and magic by [futurelesswindchan](https://github.com/futurelesswindchan)_
