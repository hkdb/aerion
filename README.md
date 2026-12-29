![Logo](frontend/src/assets/images/logo-universal.png)

# Aerion - An Open Source Lightweight E-Mail Client
Maintained by: @hkdb

![screenshot](docs/ss.png)


### ❓ Why?
---

Windows has Outlook

Mac has Mail

Linux has.....
 - Thunderbird - Clunky and too much legacy structure
 - Geary - Crippled by Gnome Online Accounts and search is unreliable
 - Mailspring - Electron...
 - Evolution - ... 1999

All are not necessarily always light on resource consumption...


### 👁️‍🗨️ Summary
---

A standalone lightweight e-mail client inspired by [Geary](https://wiki.gnome.org/Apps/Geary) focused on achieving the following goals:

- Resource Efficiency - Minimal CPU, RAM, and battery consumption
- Modern UX - Clean, intuitive interface with dark mode support
- Keyboard & Mouse Friendly - Full keyboard navigation with vim-style shortcuts
- Independence - No dependency on Gnome Online Accounts or other system services
- Search That Works - Basic search that actually finds your emails

### 🖥 OS Support
---

Although Linux is a first-class citizen here, it also works on:

- MacOS
- Windows


### 🪶 Features
---

- Multiple Accounts
- Providers: (🧪 = NOT YET TESTED)
    - Generic IMAP/SMTP
    - GMail
    - Microsoft 365 / Outlook
    - Yahoo 
    - Proton Mail (via Proton Bridge)
    - iCloud Mail 
    - Mailfence
    - Murena
    - Fastmail 🧪
    - Zoho Mail 🧪
    - AOL Mail 🧪
    - GMX Mail 
    - Mail.com 🧪
    - Mailbox.org
- Unified Inbox (Color Code Accounts)
- Conversation Threads
- Basic Removal of Tracking Elements in Mail Content
- WYSIWYG Detachable Composer ([TipTap Editor](https://github.com/ueberdosis/tiptap))
- WYSIWYG Signatures ([TipTap Editor](https://github.com/ueberdosis/tiptap))
- CardDav/Google/Microsoft Contact Sync for auto-complete
- Basic Local and IMAP Search
- Notification that brings focus to the e-mail when clicked
- Auto-Sync when system wakes from suspend
- Multiple color themes, plus your own from a [custom themes](docs/THEMES.md)
- PGP & S/MIME support
- 1st party extension system with the following shipped:
    - Calendar (ALPHA) - Disabled by Default
    - Contacts (ALPHA) - Disabled by Default
- Custom oAuth2 support for generic IMAP, SMTP, CarDAV, and CalDAV (Tested w/ [Stalwart](https://stalw.art))
- [Keyboard Shortcuts](docs/KEYBOARD_SHORTCUTS.md)
- Command Launcher - One box (Ctrl+Shift+P) to jump to accounts and folders, open Settings, and search every folder of every account


### 🚀 Installation
---

- [Official Installation Guide](https://aerion.3df.io/docs/getting-started/installation/)


### 📖 Documentation
---

- [Official Documentation](https://aerion.3df.io/docs/intro)


### ⚗️ Tech Stack
---

This application was built with [Wails](https://wails.io) + [Svelte](https://svelte.dev/).

Transparency Disclaimer: This project leaveraged Claude models heavily to implement.

Aerion is CASA Tier 2 Certified by Google's preferred [authorized assessor](https://appdefensealliance.dev/casa/casa-assessors): [TAC Security](https://tacsecurity.com/)


### 🗞 News & Announcments
---

- 2026-03-11 ~ Microsoft Verified
- 2026-04-16 ~ CASA Tier 2 Certified
- 2025-04-25 ~ Google Verified
- 2026-06-22 ~ Extension System + Contacts + Calendar (ALPHA)
- 2026-12-23 ~ Customizable shortcut keys
- 2026-12-24 ~ Custom themes support
- 2026-12-24 ~ Command launcher (Jump to different accounts, folders, settings, and search all accounts)
 

### 🧑🏻‍💻 Roadmap
---

Confirmed future features:

- Post quantum ready encryption
- Add Mailfence and Startmail templates in add account flow for easier setup

Potential features in the future:

- Advance Search
- AI Assisted Composition (Ollama)


### 🏷️ Changelog
---

[CHANGELOG.md](CHANGELOG.md)


### 💰 Sponsorship
---

[3DF](https://3df.io) is sponsoring by way of dedicating its cloud infrastructure resources and the team's time to work on this. There's otherwise currently no sponsorship. If you like this project, please feel free to give us a star or buy us a coffee:

[!["Buy Me A Coffee"](https://img.shields.io/badge/Buy%20Me%20a%20Coffee-ffdd00?style=for-the-badge&logo=buymeacoffee&logoColor=black)](https://www.buymeacoffee.com/3dfosi)

Google verification requires apps like Aerion to recertify for CASA Tier 2 every year which cost US$540 this year. This cost was sponsored one time by [3DF](https://3df.io). Starting next year, we will have to depend on community or corporate sponsorship. If you want your "Buy Me a Coffee" donation to go specifically and only towards the annual CASA Tier 2 certification, in the "Say something nice..." field of the Buy Me A Coffee donation page, put, "For CASA" as the first line. You can leave the rest of the field empty or put whatever message you want to send us in the lines after.


### 🔨 Contributing
---

Please see [CONTRIBUTING.md](CONTRIBUTING.md)


### 🙏 Issue Contributors
---

Aerion is largely driven by community feedback. Big thanks to the following non-exhaustive list of contributors who submitted issues which led to meaningful improvements we all now enjoy. This project would not be the same without them!

<table>
  <tr>
    <td align="center">
      <a href="https://github.com/keithvassallomt">
        <img src="https://github.com/keithvassallomt.png" width="80"><br>
        <sub><b>keithvassallomt</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Akeithvassallomt+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>22 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/shahiljain">
        <img src="https://github.com/shahiljain.png" width="80"><br>
        <sub><b>shahiljain</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Ashahiljain+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>9 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/The-Nyla">
        <img src="https://github.com/The-Nyla.png" width="80"><br>
        <sub><b>The-Nyla</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AThe-Nyla+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>6 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/isorropisths">
        <img src="https://github.com/isorropisths.png" width="80"><br>
        <sub><b>isorropisths</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aisorropisths+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>5 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/MMachado05">
        <img src="https://github.com/MMachado05.png" width="80"><br>
        <sub><b>MMachado05</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AMMachado05+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>4 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/h-bernardo">
        <img src="https://github.com/h-bernardo.png" width="80"><br>
        <sub><b>h-bernardo</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Ah-bernardo+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>4 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/lorduskordus">
        <img src="https://github.com/lorduskordus.png" width="80"><br>
        <sub><b>lorduskordus</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Alorduskordus+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>4 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/arnauda-gh">
        <img src="https://github.com/arnauda-gh.png" width="80"><br>
        <sub><b>arnauda-gh</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aarnauda-gh+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>4 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/slade991">
        <img src="https://github.com/slade991.png" width="80"><br>
        <sub><b>slade991</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aslade991+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>3 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/lawmanuk">
        <img src="https://github.com/lawmanuk.png" width="80"><br>
        <sub><b>lawmanuk</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Alawmanuk+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/michaelaguiar">
        <img src="https://github.com/michaelaguiar.png" width="80"><br>
        <sub><b>michaelaguiar</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Amichaelaguiar+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/BurningTheSky">
        <img src="https://github.com/BurningTheSky.png" width="80"><br>
        <sub><b>BurningTheSky</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3ABurningTheSky+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/urdh">
        <img src="https://github.com/urdh.png" width="80"><br>
        <sub><b>urdh</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aurdh+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/CDrummond">
        <img src="https://github.com/CDrummond.png" width="80"><br>
        <sub><b>CDrummond</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3ACDrummond+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/cybeber">
        <img src="https://github.com/cybeber.png" width="80"><br>
        <sub><b>cybeber</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Acybeber+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/kevbrowngb">
        <img src="https://github.com/kevbrowngb.png" width="80"><br>
        <sub><b>kevbrowngb</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Akevbrowngb+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/clintre">
        <img src="https://github.com/clintre.png" width="80"><br>
        <sub><b>clintre</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aclintre+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/onny">
        <img src="https://github.com/onny.png" width="80"><br>
        <sub><b>onny</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aonny+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/jeremy-niles">
        <img src="https://github.com/jeremy-niles.png" width="80"><br>
        <sub><b>jeremy-niles</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Ajeremy-niles+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/extremeleadprogram">
        <img src="https://github.com/extremeleadprogram.png" width="80"><br>
        <sub><b>extremeleadprogram</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aextremeleadprogram+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/PeterKDunn">
        <img src="https://github.com/PeterKDunn.png" width="80"><br>
        <sub><b>PeterKDunn</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3APeterKDunn+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/pj398">
        <img src="https://github.com/pj398.png" width="80"><br>
        <sub><b>pj398</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Apj398+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/m-overlund">
        <img src="https://github.com/m-overlund.png" width="80"><br>
        <sub><b>m-overlund</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Am-overlund+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/SonGokuSSJ">
        <img src="https://github.com/SonGokuSSJ.png" width="80"><br>
        <sub><b>SonGokuSSJ</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3ASonGokuSSJ+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/Infiniti151">
        <img src="https://github.com/Infiniti151.png" width="80"><br>
        <sub><b>Infiniti151</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AInfiniti151+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/mff47025">
        <img src="https://github.com/mff47025.png" width="80"><br>
        <sub><b>mff47025</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Amff47025+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>2 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/flamewave000">
        <img src="https://github.com/flamewave000.png" width="80"><br>
        <sub><b>flamewave000</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aflamewave000+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/dev-inside">
        <img src="https://github.com/dev-inside.png" width="80"><br>
        <sub><b>dev-inside</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Adev-inside+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/az2oo1">
        <img src="https://github.com/az2oo1.png" width="80"><br>
        <sub><b>az2oo1</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aaz2oo1+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/fancsali">
        <img src="https://github.com/fancsali.png" width="80"><br>
        <sub><b>fancsali</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Afancsali+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/cdysthe">
        <img src="https://github.com/cdysthe.png" width="80"><br>
        <sub><b>cdysthe</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Acdysthe+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/Wouter0100">
        <img src="https://github.com/Wouter0100.png" width="80"><br>
        <sub><b>Wouter0100</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AWouter0100+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/DominicSaladin">
        <img src="https://github.com/DominicSaladin.png" width="80"><br>
        <sub><b>DominicSaladin</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3ADominicSaladin+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/woolkingx">
        <img src="https://github.com/woolkingx.png" width="80"><br>
        <sub><b>woolkingx</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Awoolkingx+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/Amjad50">
        <img src="https://github.com/Amjad50.png" width="80"><br>
        <sub><b>Amjad50</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AAmjad50+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/tyderian1978">
        <img src="https://github.com/tyderian1978.png" width="80"><br>
        <sub><b>tyderian1978</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Atyderian1978+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/armaccloud">
        <img src="https://github.com/armaccloud.png" width="80"><br>
        <sub><b>armaccloud</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aarmaccloud+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/Gerti1972">
        <img src="https://github.com/Gerti1972.png" width="80"><br>
        <sub><b>Gerti1972</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AGerti1972+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/yannick-knieriemen">
        <img src="https://github.com/yannick-knieriemen.png" width="80"><br>
        <sub><b>yannick-knieriemen</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Ayannick-knieriemen+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/etbe">
        <img src="https://github.com/etbe.png" width="80"><br>
        <sub><b>etbe</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aetbe+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/voidpointer0">
        <img src="https://github.com/voidpointer0.png" width="80"><br>
        <sub><b>voidpointer0</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Avoidpointer0+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/Dragonsong3k">
        <img src="https://github.com/Dragonsong3k.png" width="80"><br>
        <sub><b>Dragonsong3k</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3ADragonsong3k+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/delta1071">
        <img src="https://github.com/delta1071.png" width="80"><br>
        <sub><b>delta1071</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Adelta1071+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/gpompeo">
        <img src="https://github.com/gpompeo.png" width="80"><br>
        <sub><b>gpompeo</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Agpompeo+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/Kartoffelbauer">
        <img src="https://github.com/Kartoffelbauer.png" width="80"><br>
        <sub><b>Kartoffelbauer</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AKartoffelbauer+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/in4matix">
        <img src="https://github.com/in4matix.png" width="80"><br>
        <sub><b>in4matix</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Ain4matix+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/hmquimby-web">
        <img src="https://github.com/hmquimby-web.png" width="80"><br>
        <sub><b>hmquimby-web</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Ahmquimby-web+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/JamesC1">
        <img src="https://github.com/JamesC1.png" width="80"><br>
        <sub><b>JamesC1</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AJamesC1+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/kimusan">
        <img src="https://github.com/kimusan.png" width="80"><br>
        <sub><b>kimusan</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Akimusan+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/GalacticSun">
        <img src="https://github.com/GalacticSun.png" width="80"><br>
        <sub><b>GalacticSun</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AGalacticSun+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/alfureu">
        <img src="https://github.com/alfureu.png" width="80"><br>
        <sub><b>alfureu</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aalfureu+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/arodier">
        <img src="https://github.com/arodier.png" width="80"><br>
        <sub><b>arodier</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aarodier+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/seb-06">
        <img src="https://github.com/seb-06.png" width="80"><br>
        <sub><b>seb-06</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aseb-06+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/semperor">
        <img src="https://github.com/semperor.png" width="80"><br>
        <sub><b>semperor</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Asemperor+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/Arvid-ctrl">
        <img src="https://github.com/Arvid-ctrl.png" width="80"><br>
        <sub><b>Arvid-ctrl</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AArvid-ctrl+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/tux-peng">
        <img src="https://github.com/tux-peng.png" width="80"><br>
        <sub><b>tux-peng</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Atux-peng+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/filippofontana">
        <img src="https://github.com/filippofontana.png" width="80"><br>
        <sub><b>filippofontana</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Afilippofontana+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/lourencovales">
        <img src="https://github.com/lourencovales.png" width="80"><br>
        <sub><b>lourencovales</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Alourencovales+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/piresio">
        <img src="https://github.com/piresio.png" width="80"><br>
        <sub><b>piresio</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Apiresio+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/Gabriel-Dalton">
        <img src="https://github.com/Gabriel-Dalton.png" width="80"><br>
        <sub><b>Gabriel-Dalton</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AGabriel-Dalton+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/SantanuDatta">
        <img src="https://github.com/SantanuDatta.png" width="80"><br>
        <sub><b>SantanuDatta</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3ASantanuDatta+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/absonsnet">
        <img src="https://github.com/absonsnet.png" width="80"><br>
        <sub><b>absonsnet</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aabsonsnet+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/budfy">
        <img src="https://github.com/budfy.png" width="80"><br>
        <sub><b>budfy</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Abudfy+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/ajclarkin">
        <img src="https://github.com/ajclarkin.png" width="80"><br>
        <sub><b>ajclarkin</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aajclarkin+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/xAptenodyte">
        <img src="https://github.com/xAptenodyte.png" width="80"><br>
        <sub><b>xAptenodyte</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AxAptenodyte+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/giocasalini">
        <img src="https://github.com/giocasalini.png" width="80"><br>
        <sub><b>giocasalini</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Agiocasalini+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/IvAzuara">
        <img src="https://github.com/IvAzuara.png" width="80"><br>
        <sub><b>IvAzuara</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AIvAzuara+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/so33-bit">
        <img src="https://github.com/so33-bit.png" width="80"><br>
        <sub><b>so33-bit</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aso33-bit+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/bjacobs39">
        <img src="https://github.com/bjacobs39.png" width="80"><br>
        <sub><b>bjacobs39</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Abjacobs39+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/robert0815">
        <img src="https://github.com/robert0815.png" width="80"><br>
        <sub><b>robert0815</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Arobert0815+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/ilyonfly">
        <img src="https://github.com/ilyonfly.png" width="80"><br>
        <sub><b>ilyonfly</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Ailyonfly+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/Olivetti">
        <img src="https://github.com/Olivetti.png" width="80"><br>
        <sub><b>Olivetti</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AOlivetti+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/gianlucamazza">
        <img src="https://github.com/gianlucamazza.png" width="80"><br>
        <sub><b>gianlucamazza</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Agianlucamazza+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/dani-77">
        <img src="https://github.com/dani-77.png" width="80"><br>
        <sub><b>dani-77</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Adani-77+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/AdamHasma">
        <img src="https://github.com/AdamHasma.png" width="80"><br>
        <sub><b>AdamHasma</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AAdamHasma+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/TheEmi">
        <img src="https://github.com/TheEmi.png" width="80"><br>
        <sub><b>TheEmi</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3ATheEmi+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/jakobkukla">
        <img src="https://github.com/jakobkukla.png" width="80"><br>
        <sub><b>jakobkukla</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Ajakobkukla+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/cvdmint">
        <img src="https://github.com/cvdmint.png" width="80"><br>
        <sub><b>cvdmint</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Acvdmint+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/xJayMorex">
        <img src="https://github.com/xJayMorex.png" width="80"><br>
        <sub><b>xJayMorex</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AxJayMorex+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/ai-mind">
        <img src="https://github.com/ai-mind.png" width="80"><br>
        <sub><b>ai-mind</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aai-mind+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/kronberger-droid">
        <img src="https://github.com/kronberger-droid.png" width="80"><br>
        <sub><b>kronberger-droid</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Akronberger-droid+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/justin-lavelle">
        <img src="https://github.com/justin-lavelle.png" width="80"><br>
        <sub><b>justin-lavelle</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Ajustin-lavelle+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/miguelmaiquez">
        <img src="https://github.com/miguelmaiquez.png" width="80"><br>
        <sub><b>miguelmaiquez</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Amiguelmaiquez+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/Alexander9i-Git">
        <img src="https://github.com/Alexander9i-Git.png" width="80"><br>
        <sub><b>Alexander9i-Git</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AAlexander9i-Git+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/CreateWebNZ">
        <img src="https://github.com/CreateWebNZ.png" width="80"><br>
        <sub><b>CreateWebNZ</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3ACreateWebNZ+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/MarqyStevens">
        <img src="https://github.com/MarqyStevens.png" width="80"><br>
        <sub><b>MarqyStevens</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AMarqyStevens+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/ethan-bmn">
        <img src="https://github.com/ethan-bmn.png" width="80"><br>
        <sub><b>ethan-bmn</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aethan-bmn+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/mgpoland-byte">
        <img src="https://github.com/mgpoland-byte.png" width="80"><br>
        <sub><b>mgpoland-byte</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Amgpoland-byte+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/Kujafilth">
        <img src="https://github.com/Kujafilth.png" width="80"><br>
        <sub><b>Kujafilth</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AKujafilth+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/yuukiw">
        <img src="https://github.com/yuukiw.png" width="80"><br>
        <sub><b>yuukiw</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Ayuukiw+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/ymilly">
        <img src="https://github.com/ymilly.png" width="80"><br>
        <sub><b>ymilly</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aymilly+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/zetomad">
        <img src="https://github.com/zetomad.png" width="80"><br>
        <sub><b>zetomad</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Azetomad+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/rdmrtn">
        <img src="https://github.com/rdmrtn.png" width="80"><br>
        <sub><b>rdmrtn</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Ardmrtn+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/martink1337">
        <img src="https://github.com/martink1337.png" width="80"><br>
        <sub><b>martink1337</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Amartink1337+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/OpsinM">
        <img src="https://github.com/OpsinM.png" width="80"><br>
        <sub><b>OpsinM</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AOpsinM+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/sysfu">
        <img src="https://github.com/sysfu.png" width="80"><br>
        <sub><b>sysfu</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Asysfu+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/idomusha">
        <img src="https://github.com/idomusha.png" width="80"><br>
        <sub><b>idomusha</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aidomusha+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/asucodes">
        <img src="https://github.com/asucodes.png" width="80"><br>
        <sub><b>asucodes</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aasucodes+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/ghahncoder">
        <img src="https://github.com/ghahncoder.png" width="80"><br>
        <sub><b>ghahncoder</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aghahncoder+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/pascollin">
        <img src="https://github.com/pascollin.png" width="80"><br>
        <sub><b>pascollin</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Apascollin+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/srabette">
        <img src="https://github.com/srabette.png" width="80"><br>
        <sub><b>srabette</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Asrabette+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/diederikh">
        <img src="https://github.com/diederikh.png" width="80"><br>
        <sub><b>diederikh</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Adiederikh+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/solo2121">
        <img src="https://github.com/solo2121.png" width="80"><br>
        <sub><b>solo2121</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Asolo2121+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/ekorchmar">
        <img src="https://github.com/ekorchmar.png" width="80"><br>
        <sub><b>ekorchmar</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aekorchmar+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/kokoajin">
        <img src="https://github.com/kokoajin.png" width="80"><br>
        <sub><b>kokoajin</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Akokoajin+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/makzumi">
        <img src="https://github.com/makzumi.png" width="80"><br>
        <sub><b>makzumi</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Amakzumi+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/BluesAdam">
        <img src="https://github.com/BluesAdam.png" width="80"><br>
        <sub><b>BluesAdam</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3ABluesAdam+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/rdannenbring">
        <img src="https://github.com/rdannenbring.png" width="80"><br>
        <sub><b>rdannenbring</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Ardannenbring+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/DerKempter">
        <img src="https://github.com/DerKempter.png" width="80"><br>
        <sub><b>DerKempter</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3ADerKempter+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/neodyme01">
        <img src="https://github.com/neodyme01.png" width="80"><br>
        <sub><b>neodyme01</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Aneodyme01+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/initsuj">
        <img src="https://github.com/initsuj.png" width="80"><br>
        <sub><b>initsuj</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Ainitsuj+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/kkrisz">
        <img src="https://github.com/kkrisz.png" width="80"><br>
        <sub><b>kkrisz</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Akkrisz+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/hopeless65">
        <img src="https://github.com/hopeless65.png" width="80"><br>
        <sub><b>hopeless65</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Ahopeless65+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/HugoTheBoss">
        <img src="https://github.com/HugoTheBoss.png" width="80"><br>
        <sub><b>HugoTheBoss</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AHugoTheBoss+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/Albertmu2">
        <img src="https://github.com/Albertmu2.png" width="80"><br>
        <sub><b>Albertmu2</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AAlbertmu2+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/mmzim05">
        <img src="https://github.com/mmzim05.png" width="80"><br>
        <sub><b>mmzim05</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Ammzim05+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/LQment">
        <img src="https://github.com/LQment.png" width="80"><br>
        <sub><b>LQment</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3ALQment+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/iCzora">
        <img src="https://github.com/iCzora.png" width="80"><br>
        <sub><b>iCzora</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3AiCzora+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/frian92">
        <img src="https://github.com/frian92.png" width="80"><br>
        <sub><b>frian92</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Afrian92+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
    <td align="center">
      <a href="https://github.com/kannikeshprabhu">
        <img src="https://github.com/kannikeshprabhu.png" width="80"><br>
        <sub><b>kannikeshprabhu</b></sub>
      </a><br>
      <a href="https://github.com/hkdb/aerion/issues?q=is%3Aissue+is%3Aclosed+author%3Akannikeshprabhu+-label%3Ainvalid+-label%3Aquestion+-label%3Aduplicate+-reason%3Aduplicate+-reason%3Anot-planned"><sub>1 closed</sub></a>
    </td>
  </tr>
</table>

*Last Updated: 2026-12-29 | Generated by gitrix


### 🌐 Translation Contributors
---

Special thanks to translation contributors for making Aerion more accessible:


<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/lorduskordus">
        <img src="https://github.com/lorduskordus.png" width="80"><br>
        <sub><b>lorduskordus</b></sub>
      </a><br>
      <sub>Čeština (cs)</sub><br>
      <sub>&nbsp;</sub>
    </td>
  </tr>
</table>

<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/Gerti1972">
        <img src="https://github.com/Gerti1972.png" width="80"><br>
        <sub><b>Gerti1972</b></sub>
      </a><br>
      <sub>Deutsch (de)</sub><br>
      <sub>&nbsp;</sub>
    </td>
  </tr>
</table>

<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/dev-inside">
        <img src="https://github.com/dev-inside.png" width="80"><br>
        <sub><b>dev-inside</b></sub>
      </a><br>
      <sub>Deutsch (de)</sub><br>
      <sup><small><em>reviewer</em></small></sup>
    </td>
  </tr>
</table>

<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/StefanSchroeder">
        <img src="https://github.com/StefanSchroeder.png" width="80"><br>
        <sub><b>StefanSchroeder</b></sub>
      </a><br>
      <sub>Deutsch (de)</sub><br>
      <sup><small><em>reviewer</em></small></sup>
    </td>
  </tr>
</table>

<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/GonzaloRiera">
        <img src="https://github.com/GonzaloRiera.png" width="80"><br>
        <sub><b>GonzaloRiera</b></sub>
      </a><br>
      <sub>Español (es)</sub><br>
      <sub>&nbsp;</sub>
    </td>
  </tr>
</table>

<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/freemans32">
        <img src="https://github.com/freemans32.png" width="80"><br>
        <sub><b>freemans32</b></sub>
      </a><br>
      <sub>Français (fr)</sub><br>
      <sub>&nbsp;</sub>
    </td>
  </tr>
</table>

<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/YacineBoussoufa">
        <img src="https://github.com/YacineBoussoufa.png" width="80"><br>
        <sub><b>YacineBoussoufa</b></sub>
      </a><br>
      <sub>Italiano (it)</sub><br>
      <sub>&nbsp;</sub>
    </td>
  </tr>
</table>

<table align="left">
  <tr>
    <td align="center" width="180">
      <img src="https://github.com/github.png" width="80"><br>
      <sub><b>theluckystrike</b></sub><br>
      <sub>Japanese (ja)</sub><br>
      <sub>&nbsp;</sub>
    </td>
  </tr>
</table>

<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/dexblasnoot">
        <img src="https://github.com/dexblasnoot.png" width="80"><br>
        <sub><b>dexblasnoot</b></sub>
      </a><br>
      <sub>Norsk Bokmål (nb)</sub><br>
      <sub>&nbsp;</sub>
    </td>
  </tr>
</table>

<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/aquilapl">
        <img src="https://github.com/aquilapl.png" width="80"><br>
        <sub><b>aquilapl</b></sub>
      </a><br>
      <sub>Polski (pl)</sub><br>
      <sub>&nbsp;</sub>
    </td>
  </tr>
</table>

<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/sasnascimento">
        <img src="https://github.com/sasnascimento.png" width="80"><br>
        <sub><b>sasnascimento</b></sub>
      </a><br>
      <sub>Português (pt-BR)</sub><br>
      <sub>&nbsp;</sub>
    </td>
  </tr>
</table>

<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/omertahaoztop">
        <img src="https://github.com/omertahaoztop.png" width="80"><br>
        <sub><b>omertahaoztop</b></sub>
      </a><br>
      <sub>Türkçe (tr)</sub><br>
      <sub>&nbsp;</sub>
    </td>
  </tr>
</table>

<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/0jar">
        <img src="https://github.com/0jar.png" width="80"><br>
        <sub><b>0jar</b></sub>
      </a><br>
      <sub>Tiếng Việt (vi)</sub><br>
      <sub>&nbsp;</sub>
    </td>
  </tr>
</table>


<br clear="left">


### 🛡️ Security Contributors
---

Special thanks to security contributors for their security report submissions:


<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/freemans32">
        <img src="https://github.com/freemans32.png" width="80"><br>
        <sub><b>freemans32</b></sub>
      </a><br>
    </td>
  </tr>
</table>

<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/ByAldon">
        <img src="https://github.com/ByAldon.png" width="80"><br>
        <sub><b>ByAldon</b></sub>
      </a><br>
    </td>
  </tr>
</table>

<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/PineappleEmperor">
        <img src="https://github.com/PineappleEmperor.png" width="80"><br>
        <sub><b>PineappleEmperor</b></sub>
      </a><br>
    </td>
  </tr>
</table>

<table align="left">
  <tr>
    <td align="center" width="180">
      <a href="https://github.com/satyakommula96">
        <img src="https://github.com/satyakommula96.png" width="80"><br>
        <sub><b>satyakommula96</b></sub>
      </a><br>
    </td>
  </tr>
</table>


<br clear="left">


### 📑 Terms of Use & Privacy Policy
---

- [Terms of Use](docs/TERMS.md)
- [Privacy Policy](docs/PRIVACY.md)
