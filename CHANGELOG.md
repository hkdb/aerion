# CHANGELOG

**v0.3.9 - 01-12-2027**
---

-


**v0.3.8 - 12-29-2026**
---

- Keyboard shortcuts can now be customized. See [KEYBOARD_SHORTCUTS.md](https://github.com/hkdb/aerion/blob/main/docs/KEYBOARD_SHORTCUTS.md) - [#373](https://github.com/hkdb/aerion/issues/373)
- Added a command launcher (`Ctrl+Shift+P`): jump to accounts and folders, open Settings, and search every folder of every account from one box, locally or on the server - related to #245
- Added System Balanced, Adwaita, Breeze, Yaru and Solarized themes - [#279](https://github.com/hkdb/aerion/issues/279)
- Added Solarized Light and Dark themes - [#279](https://github.com/hkdb/aerion/issues/279)
- Added System (Custom) theme that switches between the user specified light & dark theme based on OS preference - [#284](https://github.com/hkdb/aerion/issues/284)
- Detached composers now follow theme preview and switch in runtime
- Open detached composers are now shutdown aware and prompts the user to choose between discard, save, or keep editing
- Added custom themes: See [THEMES.md](https://github.com/hkdb/aerion/blob/main/docs/THEMES.md) - [#342](https://github.com/hkdb/aerion/issues/342) [#376](https://github.com/hkdb/aerion/issues/376)
- Outgoing Message-IDs now use the sender's domain instead of "@aerion" - [#487](https://github.com/hkdb/aerion/issues/487)
- Added Spanish (es) translation - @GonzaloRiera
- Fixed replying to or forwarding a message you sent from an alias switching the From address to your default identity
- Added better UI feedback for empty creds to the SMTP "Same as incoming server" config - [#551](https://github.com/hkdb/aerion/issues/551)
- Fixed messages that set html/body height to 100% growing endlessly in the viewer, pinning the CPU or rendering blank
- Fixed images and links whose URLs contain spaces being dropped from messages
- Outbound HTTP requests (CardDAV, CalDAV, OAuth, key lookups) now identify as Aerion instead of Go-http-client, which Mailfence blocks - [#557](https://github.com/hkdb/aerion/issues/557)
- Fixed blank lines disappearing from sent mail when pasted paragraphs carry inline styles - [#555](https://github.com/hkdb/aerion/issues/555)
- Windows: fixed Aerion exiting when a file dialog opens; the WebView2 runtime 159 update made Wails v2 apps quit on a refused focus request - [#554](https://github.com/hkdb/aerion/issues/554)
- Flatpak moved back to the GNOME 50 runtime: the GNOME 51 runtime's WebKitGTK left some systems with a blank white window - [#543](https://github.com/hkdb/aerion/issues/543), [#544](https://github.com/hkdb/aerion/issues/544)


**v0.3.7 - 12-17-2026**
---

- Hovering a sender or recipient in the message header now shows their email address
- Added Spanish, Polish and Brazilian Portuguese spell-check dictionaries - [#535](https://github.com/hkdb/aerion/issues/535), [#504](https://github.com/hkdb/aerion/issues/504), [#523](https://github.com/hkdb/aerion/issues/523)
- Pane borders now flash only on keyboard navigation, not when a pane is clicked
- Fixed attachment filenames being able to escape the chosen folder on "Save all" - @PineappleEmperor & @satyakommula96 - 1
- Fixed attachments going missing or duplicating after a sync - [#482](https://github.com/hkdb/aerion/issues/482)
- Fixed quoted-printable attachments being corrupted on save, open and inline display - [#485](https://github.com/hkdb/aerion/issues/485)
- Fixed background sync re-fetching empty calendar messages in a loop until the app froze - [#524](https://github.com/hkdb/aerion/issues/524)
- S/MIME signatures are now validated against system trust roots, and only trusted signer certificates are cached - @PineappleEmperor & @satyakommula96 - 2
- Accepted server certificates are now trusted only for the account's mail servers, not globally - @PineappleEmperor & @satyakommula96 - 3
- Fixed SMTP STARTTLS fallback logic - @PineappleEmperor & @satyakommula96 - 4
- Fixed sending silently skipping signing or encryption when the sender's certificate or key is unusable - @PineappleEmperor - 5
- Updated S/MIME, PGP and image decoding libraries to patched releases - @PineappleEmperor - 6
- Fixed drafts being saved and uploaded in plaintext when encryption failed - @PineappleEmperor - 7
- Fallback credential encryption now uses a random key (or the Flatpak Secret portal) instead of one derived from device metadata, and the storage mode is shown in Settings - @ByAldon & @PineappleEmperor - 8
- All external links now open through one hardened path - @PineappleEmperor - 9
- Added more guard rails on attachments - @PineappleEmperor - 10
- Hardened read receipts against header injection - @PineappleEmperor - 11
- PGP keys found for a different address are now flagged in the composer, and signers are checked against the sender - @PineappleEmperor & @satyakommula96 - 12
- Allow single PGP key for multiple accounts - [#517](https://github.com/hkdb/aerion/issues/517)
- PGP messages now protect their headers: the subject is encrypted and hidden in transit (switchable per account), and protected subjects from other clients are shown instead of "..." - [#174](https://github.com/hkdb/aerion/issues/174)
- Added RFC 9788 `hp="clear"` on PGP signed mail
- Fixed "no PGP key" / "no S/MIME certificate" for your own address when it is a recipient, e.g. a default Bcc to yourself
- Fixed mail you signed yourself showing "Unknown key" instead of verifying against your own key
- DAV credentials no longer follow redirects to other hosts or to plain http, and the add-source dialogs warn about http:// servers - @PineappleEmperor - 13
- DAV connections to servers given by IP address now verify the certificate against that address instead of skipping the name check - @PineappleEmperor - 14
- Inline CSS in messages is now limited to a safe property list so remote content cannot slip past image blocking in the composer or calendar - @PineappleEmperor & @satyakommula96 - 15
- OAuth sign-ins now validate the ID token, re-authorization and extra consent are refused when granted by a different account, and Google and custom OIDC grants are revoked when an account is removed - @PineappleEmperor - 16
- Custom OAuth endpoints must now use https (http only for localhost), checked on setup, discovery and every token refresh - @PineappleEmperor - 17
- OAuth callback server now ignores requests whose state does not match and escapes provider error text - @PineappleEmperor - 18
- Read receipts now authenticate with the account's SMTP credentials instead of the IMAP ones - @PineappleEmperor - 19
- Removing an account now also revokes extension OAuth grants and deletes its PGP/S/MIME private keys and per-extension tokens from the keyring - @PineappleEmperor - 20
- Locally stored encrypted S/MIME drafts now use AES-256-GCM and S/MIME encryption calls are serialised - @PineappleEmperor - 21
- Print preview now runs in a sandboxed frame with a content security policy; blocked remote images stay blocked when printing - @PineappleEmperor & @satyakommula96 - 22
- Notification text is now escaped so a message subject cannot inject formatting or links into desktop notifications - @PineappleEmperor - 23
- Unix sockets moved to $XDG_RUNTIME_DIR and the socket directory is now verified to be owned by the current user - @PineappleEmperor - 24
- Fixed opening attachments of encrypted messages spinning forever - @PineappleEmperor - 25
- PGP keys using the RFC 9980 post-quantum algorithms are recognised, and a key file that fails to import now shows the real parse error - @PineappleEmperor - 26
- Previous fixes already resolves @PineappleEmperor - 27
- Corrected the TLS claims in SECURITY.md and the privacy policy, and recorded the security-round changes accordingly - @PineappleEmperor - 28
- Calendar event descriptions can no longer borrow the app's stylesheet to draw over the window - @satyakommula96
- All-day calendar events now stay on the right day after the display timezone changes, for example after travelling
- Added a 12-hour / 24-hour time format setting to the calendar; it applies to every view, the event editor and reminder notifications - [#527](https://github.com/hkdb/aerion/issues/527)
- Fixed defunct `xdg-open` and composer processes left behind after opening files, links or detached composers - [#531](https://github.com/hkdb/aerion/issues/531)
- Fixed the original draft being left on the server after editing a saved draft from the Drafts folder and sending it - [#525](https://github.com/hkdb/aerion/issues/525)
- Fixed the Contacts "All" view stopping early and skipping contacts when a page contained duplicates - [#529](https://github.com/hkdb/aerion/issues/529)
- Fixed pressing Tab after the back arrow reopening the message in the narrow layout - [#510](https://github.com/hkdb/aerion/issues/510)
- Fixed a crash when the system went to sleep while a background sync was running - [#509](https://github.com/hkdb/aerion/issues/509)
- Fixed the "re-authorized" card in account settings sticking to every account, and accounts whose sign-in expired are now flagged individually - [#526](https://github.com/hkdb/aerion/issues/526)
- Fixed re-authorization hanging on "Authorizing..." when the browser had to be started, and added Cancel and Copy Link while it runs
- Fixed switching the From address on a reply or forward erasing the text already typed
- Fixed the sidebar unread count sticking at 1 after reading or deleting the last unread message
- Bumped flatpak build to Gnome 51 runtime


**v0.3.6 - 11-03-2026**
---

- Added Brazilian Portuguese (pt-BR) translation - @sasnascimento
- Added Japanse(ja) translation - @theluckystrike
- Added Turkish (tr) translation - @omertahaoztop
- Sync rework - [docs/SYNC_REWORK.md](docs/SYNC_REWORK.md)
- Improved debug/logging
- Fixed login by sending IMAP ID to servers that require it - [#457](https://github.com/hkdb/aerion/issues/457)
- "Mark all as read/unread" on a folder can now include mail older than the sync period (asks when there is any) - [#458](https://github.com/hkdb/aerion/issues/458)
- Empty folders now say when there are messages older than the sync period
- Gmail accounts archive to All Mail by default - [#464](https://github.com/hkdb/aerion/issues/464)
- Fixed shutdown/reboot when Aerion running in the background (SIGTERM now quits) - [#460](https://github.com/hkdb/aerion/issues/460)
- Fixed attachment save failing when the Downloads folder has been moved or does not exist - [#474](https://github.com/hkdb/aerion/issues/474)
- HTML signatures and pasted HTML keep their inline styles, link colours, image sizes, fonts and web-font links in the composer - [#110](https://github.com/hkdb/aerion/issues/110)
- Fixed the signature editor showing blank after switching from HTML back to visual mode
- Fixed extra blank space under images in the composer and signature editor
- Fixed the reading pane showing a blank "(No subject)" conversation after deleting a message - [#260](https://github.com/hkdb/aerion/issues/260)
- Fixed mouse-dead UI after the first-run dialogs - [#448](https://github.com/hkdb/aerion/issues/448)
- Fixed sync stalling on an empty-subject message from servers that send a malformed ENVELOPE - [#463](https://github.com/hkdb/aerion/issues/463)
- Fixed merged duplicate messages staying unread and leaving copies behind on delete/move (actions now apply to every copy in the folder)
- Calendar: changing an event's start now moves the end to keep the duration - [#466](https://github.com/hkdb/aerion/issues/466)
- Calendar: events with Windows time zone IDs (Outlook invites) now sync and expand correctly - [#467](https://github.com/hkdb/aerion/pull/467)
- Fixed the message list not highlighting the message opened from a notification click
- Add Account: Fixed Account Name and Username refilling after being cleared - [#451](https://github.com/hkdb/aerion/issues/451)
- Confined auto-fill to Add Account
- Add Account: Removed auto-capitalizing account name on auto-fill  


**v0.3.5 - 09-21-2026**
---

- Temp fix for launch crash caused by WebKitGTK 2.54.0 in latest runtime - [#431](https://github.com/hkdb/aerion/issues/431)
- Bumped wails to 2.16.0
- Bumped golang.org/x/image v0.41.0
- Bumped golang.org/x/net v0.56.0
- Bumped golang.org/x/sys v0.46.0
- Bumped golang.org/x/text v0.39.0


**v0.3.4 - 09-18-2026**
---

- Added default CC
- Added default BCC - [#341](https://github.com/hkdb/aerion/issues/341)
- Added default reply-to - [#404](https://github.com/hkdb/aerion/issues/404)
- Added merge identical messages in thread - [#222](https://github.com/hkdb/aerion/issues/222)
- Relabeled spellcheck dictionary English to English (US)
- Added spellcheck dictionary: English (UK) - [#417](https://github.com/hkdb/aerion/issues/417)
- Added spellcheck dictionary: Dutch
- Added dot and glow dot optional accents for unread messages
- Added window size persistence - [#217](https://github.com/hkdb/aerion/issues/217)
- Added mini calendar for easier navigation - [#368](https://github.com/hkdb/aerion/issues/368)
- Added Empty Spam button for spam folder - [#239](https://github.com/hkdb/aerion/issues/239)
- New app icon with full hicolor size set + scalable SVG - [#395](https://github.com/hkdb/aerion/issues/395) (Special thanks to @gianlucamazza) - [#99](https://github.com/hkdb/aerion/issues/99) 
- Fixed post delete ghost messages on message list
- Fixed thread sender and preview in message list - [#169](https://github.com/hkdb/aerion/issues/169)
- Fixed comma display name - [#398](https://github.com/hkdb/aerion/issues/398)
- Fixed composer draft format detection - [#420](https://github.com/hkdb/aerion/issues/420)
- Block save all attachments if flatpak - [#384](https://github.com/hkdb/aerion/issues/384)
- Calendar color render adjustments to alleviate [#406](https://github.com/hkdb/aerion/issues/406)
- Fixed Microsoft calendar attachments handling - [#370](https://github.com/hkdb/aerion/issues/370)
- Fixed Contacts pagination - [#278](https://github.com/hkdb/aerion/issues/278)
- Fixed M365 contacts - sync all folders - [#278](https://github.com/hkdb/aerion/issues/278)
- Fixed M365 calendar - kill the silent-zero paths - [#278](https://github.com/hkdb/aerion/issues/278)
- Fixed draft edit logic - [#392](https://github.com/hkdb/aerion/issues/392)


**v0.3.3 - 08-06-2026**
---

- Message list redesign - [#70](https://github.com/hkdb/aerion/issues/70) + [#340](https://github.com/hkdb/aerion/issues/340)
- Added swipe gestures - right select and left delete - [#68](https://github.com/hkdb/aerion/issues/68)
- Added manual config of IMAP/SMTP auth mech
- Added digest auth for contacts and calendars - [#313](https://github.com/hkdb/aerion/issues/313)
- Added Polish translation - PR [#374](https://github.com/hkdb/aerion/pull/374)
- Fixed IMAP/SMTP auto auth mech - [#365](https://github.com/hkdb/aerion/issues/355)
- Fixed glitch when rapid deleting messages
- Refactored to engine-level serialization
- Improved toast notification logic - [#115](https://github.com/hkdb/aerion/issues/115)
- Added states to fix unwanted message list reset - [#348](https://github.com/hkdb/aerion/issues/348)
- Improved CalDAV discovery - [#363](https://github.com/hkdb/aerion/issues/363)
- Basic CarDAV (Mailfence) support - [#366](https://github.com/hkdb/aerion/issues/366)
- Fixed typo in autostart code - [#33](https://github.com/hkdb/aerion/issues/33)
- Updated nb translations - [PR #371](https://github.com/hkdb/aerion/pull/371)
- Added g, G, alt+g, alt+G, alt+c, alt+m shortcuts - [#351](https://github.com/hkdb/aerion/issues/351)
- Backfilled v to contact list
- Fixed .desktop - [#356](https://github.com/hkdb/aerion/issues/356) - [#367](https://github.com/hkdb/aerion/issues/367)
- Fixed attachment leak on reply - [#381](https://github.com/hkdb/aerion/issues/381)


**v0.3.2 - 07-16-2026**
---

- Added Spellcheck for languages using Latin alphabet - [#277](https://github.com/hkdb/aerion/issues/277) 
- Improved profile pic support - [#183](https://github.com/hkdb/issues/183) - Requires force resync of contacts
- Added re-auth button to contact write
- Improved unread count and IDLE sync - [#327](https://github.com/hkdb/aerion/issues/327)
- True fix for duplicate e-mail add error - [#318](https://github.com/hkdb/aerion/issues/318)
- Fixed calendar auth on add - [#337](https://github.com/hkdb/aerion/issues/337)
- Added guard against wails bridge saturation dervied from calendar rapid view switch
- Fixed CarDAV sync profile pic bug - May require a force resync of contacts
- Fixed toast cutoff in mobile layout - [#339](https://github.com/hkdb/aerion/issues/339)
- Updated i18n translation


**v0.3.1 - 07-08-2026**
---

- Added custom oauth for imap, cardav, and caldav (designed for and tested with [Stalwart](https://stalw.art))
- Custom oauth refresh token handling fix
- Use TOFU cert store for DAV certs
- Added Google meet link support - needs force resync
- Timezone config fix
- Multi-day week and day view fix
- Multi-day monthly view fix - [#304](https://github.com/hkdb/aerion/issues/304)
- Composer body config - [#216](https://github.com/hkdb/aerion/issues/216)
- Attachment parsing improvements - [#307](https://github.com/hkdb/aerion/issues/307)
- Fixed replying with correct identity [#325](https://github.com/hkdb/aerion/issues/325)
- Added error message for adding account with same e-mail - [#318](https://github.com/hkdb/aerion/issues/318)
- Made number of events per day in month view dynamics - [#323](https://github.com/hkdb/aerion/issues/323)
- Fixed icon rendering with newer DEs and compositors - [#316](https://github.com/hkdb/aerion/issues/316)
- Fixed diff tz time display in calendar
- Improved calendar about field rendering - needs force resync
- Fixed calendar link handling


**v0.3.0 - 06-23-2026**
---

- Prepared CardDav infra for extensibility
- Added Extension infrastructure
- ALPHA: Added Contacts extension - shipped disabled
- ALPHA: Added Calendar extension - shipped disabled - [#28](https://github.com/hkdb/aerion/issues/28)
- Updated extension translations:
    - Czech
    - French
    - German
    - Italian
    - Vietnamese
    - Chinese - CN, HK, TW
- Added shortcuts: V for View Message and D for Delete Message
- Added runtime config of client id/secret - [#138](https://github.com/hkdb/aerion/issues/138)
- Added force re-sync of contacts
- Added Vietnamese translation - PR [#232](https://github.com/hkdb/aerion/pull/232)
- Added separate smtp credentials option - [#264](https://github.com/hkdb/aerion/issues/264)
- Added no outgoing server option - [#132](https://github.com/hkdb/aerion/issues/132) [(#134)](https://github.com/hkdb/aerion/pull/134)
- Added fallback for Mailfence and other non-quote-compliant providers - [#209](https://github.com/hkdb/aerion/issues/209)
- Added smtp auto-pre-fill of smtp from imap input - [#179](https://github.com/hkdb/aerion/issues/179)
- Added delete account button in settings accounts tab
- Fixed CardDav remove provider code path to not leave orphaned contacts in db
- Fixed Sent/Draft folder message listing - [#227](https://github.com/hkdb/aerion/issues/227)
- Fixed unified inbox actions - [#234](https://github.com/hkdb/aerion/issues/234)
- Fixed Microsoft admin pre-approved oauth - [#29](https://github.com/hkdb/aerion/issues/29)
- Fixed read/star polluting undo - [#243](https://github.com/hkdb/aerion/issues/243)
- Fixed duplicate unified inbox freeze - [#241](https://github.com/hkdb/aerion/issues/241)
- Fixed unparsible body fetch handling - [#240](https://github.com/hkdb/aerion/issues/240)
- Added incremental flag sync - [#240](https://github.com/hkdb/aerion/issues/240)
- Fixed drag-n-drop inline image - [#224](https://github.com/hkdb/aerion/issues/224)
- Fixed duplicate inline image rendering
- Fixed post action blank conversation pane - [#271](https://github.com/hkdb/aerion/issues/271)
- Fixed separate smtp creds persistence - [#270](https://github.com/hkdb/aerion/issues/270)
- Fixed plaintext reply/fwd - [#285](https://github.com/hkdb/aerion/issues/285)
- Fixed print feature - [#280](https://github.com/hkdb/aerion/issues/280)
- Fixed Windows links - [#261](https://github.com/hkdb/aerion/issues/261)
- Hardened Windows URL/attachment opening - Reported by @freemans32
- Fixed mail with no body + attachment - [#293](https://github.com/hkdb/aerion/issues/293)
- Bumped flatpak build to Gnome 50 runtime


**v0.2.5 - 05-27-2026**
---

- Sync progress indication redesign and shifting folder tree fix - [#204](https://github.com/hkdb/aerion/issues/204)
- Added German translation - PR [#194](https://github.com/hkdb/aerion/pull/194)
- Added Italian translation - PR [#208](https://github.com/hkdb/aerion/pull/208)
- Dark content auto bg color and overrides - [#195](https://github.com/hkdb/aerion/issues/195)
- Added guard rails to prevent accidental close of dialogs - [#201](https://github.com/hkdb/aerion/issues/201) - [#198](https://github.com/hkdb/aerion/issues/198)
- Fixed message list on folder switch bug - [#200](https://github.com/hkdb/aerion/issues/200)
- Fixed detached composer draft ops - [#213](https://github.com/hkdb/aerion/issues/213) - [#214](https://github.com/hkdb/aerion/issues/214)
- Fixed send receipt feature
- Fixed dark themes composer lists - [#215](https://github.com/hkdb/aerion/issues/215)
- Fixed setting dialog layout - [#203](https://github.com/hkdb/aerion/issues/203)
- Fixed (workaround) folder subscription for non-compliant providers (Microsoft 365, etc) - [#218](https://github.com/hkdb/aerion/issues/218)
- Code cleanup prior to diving into v0.3.0


**v0.2.4 - 05-20-2026**
---

- Improved oAuth browser open - [#120](https://github.com/hkdb/aerion/issues/120)
- Added copy link for oAuth - [#120](https://github.com/hkdb/aerion/issues/120)
- Added dark mail content option - [#49](https://github.com/hkdb/aerion/issues/49)
- Use desktop portal for email links first and fallback to xdg-open if it fails
- Added -version flag - [#167](https://github.com/hkdb/aerion/issues/167)
- Added setup exe and default app registration for Windows - [#149](https://github.com/hkdb/aerion/issues/149)
- Added Norwegian translation - [#150](https://github.com/hkdb/aerion/issues/150)
- Fixed dark to light core theme switch bug - [#187](https://github.com/hkdb/aerion/issues/187)


**v0.2.3 - 05-14-2026**
---

- Added Czech translation
- Added drag-and-drop to move messages to another folder
- Added cross account copy/move mail - [#108](https://github.com/hkdb/aerion/issues/108)
- Added draggable recipients in composer - [#111](https://github.com/hkdb/aerion/issues/111)
- Added auto-commit recipient on lost focus - [#85](https://github.com/hkdb/aerion/issues/85)
- Added composer del/backspace guard to prevent accidental message delete
- Fixed detached composer system theme detection - [#153](https://github.com/hkdb/aerion/issues/153)
- Fixed launch flow - [#154](https://github.com/hkdb/aerion/issues/154)
- Fixed dark theme rendering - [#155](https://github.com/hkdb/aerion/issues/155)
- Added unread count update after background sync to ensure accuracy


**v0.2.2 - 05-09-2026**
---

- Made contact circles themeable
- Added live theme change preview
- Added Adwaita themes (Light/Dark)
- Added Breeze themes (Light/Dark)
- Added Catppuccin themes (Latte/Frappe/Macchiato/Mocha)
- Added Dracula theme
- Added Github themes (Light/Soft Dark/Dark)
- Added Tokyo Night theme
- Added Nord themes (Light/Dark)
- Added Pop! themes (Light/Dark)
- Added VS Code themes (Light/Dark)
- Added Yaru themes (Light/Dark)


**v0.2.1 - 05-07-2026**
---

- Added thread and message focus mode - [#129](https://github.com/hkdb/aerion/issues/129)
- Added contact circle enable/disable
- Added French translation
- Fixed keyboard expand/collapse of focused messages
- Fixed untranslated drop down menu items
- Fixed iCloud Empty Trash - [#136](https://github.com/hkdb/aerion/issues/136)
- Added ESLint for frontend linting


**v0.2.0 - 04-29-2026**
---

- Refactored N+1 query on folder switch - [#117](https://github.com/hkdb/aerion/issues/117)
- Fixed IMAP server side search regression
- Fixed settings tab icons - [#125](https://github.com/hkdb/aerion/issues/125)
- Fixed plain text links - [#113](https://github.com/hkdb/aerion/issues/113)


**v0.1.39 - 04-27-2026**
---

As of 2026-04-26, Aerion is CASA Tier 2 certified and verified by Google so oAuth2 sign-ins will no longer be blocked.

v0.1.39 is a major milestone that includes some remaining originally planned basic features and a substantial amount of bug fixes/refinements focused on making existing features and functions much more reliable/stable. It will serve as a solid foundation for us to continue the further development of this mail client.

- Added image block logic to composer to avoid leaks
- Added folder subscription for auto sync - [#83](https://github.com/hkdb/aerion/issues/83)
- Added optional accent bar for unread messages - [#92](https://github.com/hkdb/aerion/issues/92)
- Added copy text in viewer context menu - [#77](https://github.com/hkdb/aerion/issues/77)
- Added select all in viewer context menu - [#77](https://github.com/hkdb/aerion/issues/77)
- Enable native context menu in composer - [#77](https://github.com/hkdb/aerion/issues/77)
- Added Shared Mailbox support for Microsoft 365 - [#93](https://github.com/hkdb/aerion/issues/93)
- Improved copy/move to folder selection dialog
- Improved invalid encoding handling
- Fixed another ghost message issue
- Fixed invalid e-mail date hang
- Fixed identity switch on replies and forwards
- Fixed draft save and send race condition
- Added proper smtp connect timeout
- Added proper IMAP STARTTLS connect timeout
- Fixed inefficient serilization for inline images and attachments
- Added inline image and attachment size limit
- Fixed inline images on replies and forwards
- Fixed reply/forward signature placement
- Added AttachConsole to for Windows builds for debug output
- Fixed murena.io CardDav - [#86](https://github.com/hkdb/aerion/issues/86)
- Fixed some HK translations
- Fixed non-UTF filename attachment open and download
- Fixed save to sent folder behavior - [#98](https://github.com/hkdb/aerion/issues/98)
- Improved composer formating
- Fixed unchecked rand.Read() in Cryptographic Code
- Backfilled missing DB error handling
- Added proper panic recovery
- Fixed pasted inline image sending
- Fixed undo delete regression
- Fixed name and subject preview decoding - [#104](https://github.com/hkdb/aerion/issues/104)
- Fixed provider icons consistency - [#102](https://github.com/hkdb/aerion/issues/102)
- Added better pgp and s/mime error feedback
- Added a wider range of PGP keys and S/MIME certs support - [#107](https://github.com/hkdb/aerion/issues/107)

**v0.1.38 - 03-22-2026**
---

- Fixed message list refresh on IDLE sync
- Fixed orphaned deleted messages in message list
- Fixed orphaned sync error messages
- Increased go test coverage
- Bumped to Node 24 (LTS)
- GA: skip manifest commit if test build


**v0.1.37 - 03-18-2026**
---

- Changed copy to and move to folder selection to dialog box instead
- Improved moved message handling
- Fixed copy and delete logic for Gmail
- Fixed threading copies of message across folders together
- Fixed post bulk delete focus - [#81](https://github.com/hkdb/aerion/issues/81)
- Fixed post send conversation refresh
- Fixed default from identity for replies


**v0.1.36 - 03-17-2026**
---

- Fixed username auto-fill in add account dialog
- Fixed attachment warning logic - [#79](https://github.com/hkdb/aerion/issues/79)
- Added u-inbox reload guards for better post sync behavior
- Added additional display render error detection - [#74](https://github.com/hkdb/aerion/issues/74)
- Fixes for [#78](https://github.com/hkdb/aerion/issues/78) and [#76](https://github.com/hkdb/aerion/issues/76):
    - Eliminated duplicate event emission from IDLE body fetch 
    - Eliminated redundant webkit calls
    - Cache image allowlist on frontend
    - Handle messages still downloading better
    - Fixed Timer Leak in scheduleMarkAsRead
    - Increased max concurrent db connections
    - Added stale guards
    - Reload necessary messages only during sync
    - Filter unified inbox reloads to inbox folders only

**Note:** Bumped GA and Flatpak node version to 22


**v0.1.35 - 03-13-2026**
---

- Fixed spinning wheel of death in Image Tab of Settings - [#73](https://github.com/hkdb/aerion/issues/73)
- Bumping Github Actions version


**v0.1.34 - 03-13-2026**
---

- Added Images tab to Settings Dialog to manage Always Load lists
- Security - Remove OAuth debug
- Security - Fix attachment file perms
- Security - Sanitize attachment filename
- Security - Validate paths in OpenFile and OpenFolder
- Security - Fix IPC socket TOCTOU with umask
- Security - Strip CRLF in writeHeader
- Cleanup - Removed dead UnblockRemoteImages function
- Cleanup - image loading logic
- Added CardDAV returning time.RFC1123Z (purelymail) workaround - [#71](https://github.com/hkdb/aerion/issues/71)
- Added CardDAV returning unquoted Etag (mailbox.org) workaround - [#26](https://github.com/hkdb/aerion/issues/26)
- Fixed message list checkboxes not responding to shift click - [#67](https://github.com/hkdb/aerion/issues/67)

**Note:** This release is compiled with a new Client ID from the Microsoft newly verified account. However, as per [#29](https://github.com/hkdb/aerion/issues/29), it still doesn't completely solve the oauth "Admin Approval" problem unless your Microsoft 365 administrator has intentionally switched to approve Microsoft verified apps (not the default) in the org settings.


**v0.1.33 - 03-11-2026**
---

- Added dynamic title to detached composer
- Fixed frontend warning
- Updated npm packages
- Improved flags values guarding
- Fixed show attachment in folder - [#69](https://github.com/hkdb/aerion/issues/69)
- Fixed downloading synthetically named attachments
- Added proper flatpak attachments opening from toast logic
- Improved has_attachment marking


**v0.1.32 - 03-10-2026**
---

- Fix - Use reply-to on replies - [#64](https://github.com/hkdb/aerion/issues/64)
- Fixed shift + click selection regression - [#67](https://github.com/hkdb/aerion/issues/67)
- Fixed detached composer title bar - [#65](https://github.com/hkdb/aerion/issues/65)
- Fixed start hidden busy cursor - [#66](https://github.com/hkdb/aerion/issues/66)


**v0.1.31 - 03-05-2026**
---

- Fixed title bar setting regression - [#57](https://github.com/hkdb/aerion/issues/57)


**v0.1.30 - 03-05-2026**
---

- Extracted theme logic from App.svelte into a dedicated Svelte store
- Added a Dark (Balanced) theme
- Added a Light (Balanced) theme
- Added tables and HTML mode to signature composer
- Added option to use native title bar/decorations - [#53](https://github.com/hkdb/aerion/issues/53)
- Added display of reply-to, cc, and bcc if not empty - [#54](https://github.com/hkdb/aerion/issues/54)
- Added always load image setting - [#40](https://github.com/hkdb/aerion/issues/40)
- Fixed Cosmic Desktop bug - needs testing - [#55](https://github.com/hkdb/aerion/issues/55)
- Added workaround instructions for GPU driver bugs - [#56](https://github.com/hkdb/aerion/issues/56)


**v0.1.29 - 02-26-2026**
---

- Toast message to provide feedback for successful link clicks
- Cross accounts from field
- Handle external mailto calls
- Added composer tab in settings 
- Allow setting detached composer as default
- Choose default or detached composer to handle mailto links
- Allow setting plaintext as default
- Moved read receipt setting to composer tab
- Cross account from field
- Fixed drag and drop inline images and attachments - [#41](https://github.com/hkdb/aerion/issues/41)
- Fixed star buttons and states - [#42](https://github.com/hkdb/aerion/issues/42)
- Fixed links in threads [#48](https://github.com/hkdb/aerion/issues/48)
- Fixed attachment logic and extraction for non-text parts - needs a force resync to apply
- Fixed orphaned drafts - [#47](https://github.com/hkdb/aerion/issues/47)
- Fixed flatpak attachment download - [#51](https://github.com/hkdb/aerion/issues/51)
- Consolidated duplicate code between composer and detached composer
- Close conversation viewer if deleted
- Don't auto-open next message if in vertical mobile layout - [#30](https://github.com/hkdb/aerion/issues/30)
- Fixed empty from field - [#39](https://github.com/hkdb/aerion/issues/39)


**v0.1.28 - 02-24-2026**
---

- Slight visual adjustments to the message list checkboxes
- Always show checkboxes on message list when in vertical mobile layout - [#30](https://github.com/hkdb/aerion/issues/30)
- Added per folder filters for unread, starred, and attachments - [#37](https://github.com/hkdb/aerion/issues/37)
- Refactored MessageList.svelte for better maintainability and performance
- Resuming Flathub submission

**Note** to **Flathub** users: A massive amount of features and fixes were in v0.1.25 - v0.1.27 which were not released to Flathub. Check the [Release Page](https://github.com/hkdb/aerion/releases) to see these changes.


**v0.1.27 - 02-23-2026**
---

- Made IMAP folders with sub-folders collapsible
- Identity aware PGP and S/MIME
- Improved guard rails for PGP and S/MIME import, sign, encrypt, and decrypt
- Added multi-language support for missing dynamic message translations
- Proper flatpak implementation of autostart on login - [#33](https://github.com/hkdb/aerion/issues/33)
- Fixed nested IMAP folders fetching - [#34](https://github.com/hkdb/aerion/issues/34)
- Fixed empty or encrypted body preview in message list


**v0.1.26 - 02-22-2026**
---

- Fixed delete silently failing on proton and other generic providers - [#31](https://github.com/hkdb/aerion/issues/31)


**v0.1.25 - 02-21-2026**
---

- Added run in background - [#15](https://github.com/hkdb/aerion/issues/15)
- Added launch hidden - [#15](https://github.com/hkdb/aerion/issues/15)
- Added launch on startup - [#15](https://github.com/hkdb/aerion/issues/15)
- Added Wake and net detection for Windows and Mac
- Added Clickable notifications for Windows and Mac
- Added Empty Trash button for Trash folders - [#21](https://github.com/hkdb/aerion/issues/21)
- Added multi-language support foundation - [#10](https://github.com/hkdb/aerion/issues/10)
- Added 中文(香港), 中文(台灣), 中文(中国)
- Added IMAP search - [#24](https://github.com/hkdb/aerion/issues/24)
- Added Responsive layout to handle both tiling and mobile - [#8](https://github.com/hkdb/aerion/issues/8)
- Fixed sync race condition when moving message during post move sync
- Fixed Trash folder detection to include Bin
- Cleaned up and reorganized sync engine code to be more maintainable

**Note:** Not submitting this release to Flathub until [this issue](https://github.com/flathub/io.github.hkdb.Aerion/issues/6) is resolved.


**v0.1.24 - 02-18-2026**
---

- GMail app password fix - [#22](https://github.com/hkdb/aerion/issues/22)
- Fixed dialog boxes blurry fonts - [#23](https://github.com/hkdb/aerion/issues/23)
- Added context menu to folder pane - [#21](https://github.com/hkdb/aerion/issues/21)
- Close conversation viewer when a message is marked as unread
- Added right alt for triggering context menu with keyboard 


**v0.1.23 - 02-16-2026**
---

- Fixed race condition on marking message read when notification clicked


**v0.1.22 - 02-16-2026**
---

- Fixed wake from sleep flow - [#17](https://github.com/hkdb/aerion/issues/17)
- Added proper network state monitoring
- Improved wake, scheduled syncs, idle, and status logic with net state
- Added proper logic for offline mode
- Fixed S/MIME algo - [#13](https://github.com/hkdb/aerion/issues/13)


**v0.1.21 - 02-14-2026**
---

- Added PGP support - needs more testing
- Added S/MIME support - needs more testing
- Fixed composer rapid enter lag issue with 0 margin `<p>` instead of `<br>`
- Added auto refresh of draft folder on discard
- Added logic to prevent uneccessary reloads of loaded conversations if there's no change
- Fixed draft synced to server indication regression
- Fixed inserted images and attachments saved in draft folder
- Max window size fix [#4](https://github.com/hkdb/aerion/issues/4)
- Auto-focus to the To: field on launch of new composer and on forwards
- Fixed reliability issues with attach file and insert image
- Fixed deletion while syncing
- Improved dead connections handling which makes wake from sleep more reliable & should fix [#9](https://github.com/hkdb/aerion/issues/9)
- Fixed delete mail from trash [#9](https://github.com/hkdb/aerion/issues/9)
- Added reply, reply-all, and forward of a specific message
- Fixed move mail from trash back to inbox
- Improved Sent Folder detection (Wrong sent folder mapping will break threading)
- Ctrl+A when focused on message list will select all messages [#14](https://github.com/hkdb/aerion/issues/14)
- Ctrl+A when focused on conversation viewer will select all text of the expanded email in viewport
    

**v0.1.20 - 02-11-2026**
---

- Added resolution change detection - [#4](https://github.com/hkdb/aerion/issues/4)
- Added trusted self-signed cert flow and store - [#6](https://github.com/hkdb/aerion/issues/6)
- Improved imap login logic
- Improved image blocking to include CSS loaded images
- Enabled horizontal scroll in conversation viewer
    

**v0.1.19 - 02-09-2026**
---

- Fixed terms acceptance visibility
- Enhanced system theme detection
- Fixed idle.go/server.go
- Implemented a workaround for calling dialog through portal
- Removed redundant desktop-file-edit commands from Flatpak manifest
    

**v0.1.18 - 02-08-2026**
---

- Converted to Flathub build from source


**v0.1.17 - 02-07-2026**
---

- Added refresh conversation viewer if new mail arrives in the thread
- Added auto scroll to the bottom (newest mail) in conversation viewer on long threads
- GA/Flathub submission fix


**v0.1.16 - 02-07-2026**
---

- Removed flatpak perm that's already allowed by default
- Fixed hash calculation for Flatpak build and Flathub submission


**v0.1.15 - 02-05-2026**
---

- Refactored Linux notifications to use org.freedesktop.portal.Desktop
- Kept DBUS direct notifications if launched with --dbus-notify
- Added trigger to refocus to Aerion if notification is clicked
- Added `install.sh` and `uninstall.sh` to Linux binary release
- Distribute binary tarballs with assets instead of just binary for Linux
- Fixed flatpak app ID
- Flathub submission fixes
- New Github Actions worksflow that makes much more sense


**v0.1.14 - 02-05-2026**
---

- Finalized flatpak submission


**v0.1.13 - 02-04-2026**
---

- Fixed links that don't open in browser (ie. Linkedin, etc)
- Added show link on hover
- Added context menu for links so users can choose to copy the link instead of clicking it directly


**v0.1.12 - 02-03-2026**
---

- Removed AppImage build
- Implemented Flatpak build


**v0.1.11 - 02-02-2026**
---

- Fixed detached composer theme
- Fixed message focus on refresh
- Improved transitions for smoother UX


**v0.1.10 - 02-02-2026**
---

- Added other themes:
    - Dark (Gray)
    - Light (Blue)
    - Light (Orange)


**v0.1.9 - 01-29-2026**
---

- Ability to disable window title bar in settings
- Added an AppImage just for Immutable/Atomic distros [#1](https://github.com/hkdb/aerion/issues/1)


**v0.1.8 - 01-29-2026**
---

- Fixed AppImage support for more popular immutable/atomic distros


**v0.1.7 - 01-29-2026**
---

- Fixed AppImage regression for non-atomic distros
- Sticking with 22.04 LTS to build since 20.04 doesn't have webkit2gtk-4.1 and 20.04 is only a few months away from EOS.


**v0.1.6 - 01-28-2026**
---

- Fixed signature insertion on reply
- Fixed replies not being tracked in conversations
- Fixed ghost recipient on reply-All 
- Cleaned up console.log/warn in frontend
- Added ability to delete single message from conversation
- Sync draft folder after saving draft from inline composer
- Reload conversation viewer after saving draft
- Added keyboard driven single message delete (focus on conversation viewer pane --> tab to msg --> delete)


**v0.1.5 - 01-27-2026**
---

- Bundle icons instead of downloading on launch
- Improved AppImage compatibility


**v0.1.4 - 01-26-2026**
---

- Fixed delete flow regression
- Fixed null reference errors


**v0.1.3 - 01-25-2026**
---

- Added "Mark as NOT Spam" to spam folders
- Improved Google contact sync error handling
- Auto-focus on the first message of search results on enter
- Added cancel folder sync
- Added shortcut keys for sync all accounts and folder sync


**v0.1.2 - 01-22-2026**
---

- Looses keyboard control if e-mail content was clicked
- Autofocus on first message when switched to new folder
- Disable focus on conversation viewer when links are clicked


**v0.1.1 - 01-19-2026**
---

- Compile AppImage with Ubuntu 22.04 instead to improve compatibility with older systems


**v0.1.0 - 01-16-2026**
---

- First release - ALPHA
