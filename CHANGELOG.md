
# File Mover Express Releases

## Unreleased

### Added

* **Update notifications**: the daemon now checks for a newer File Mover Express release shortly after it starts and once a day after that, and when a newer version is published it surfaces the in-app update prompt (a notification, a log entry, and the update icon in the toolbar) with the new version number and its release notes. The check is a single read-only request to the public GitHub releases API; it sends no account or usage data, and if it fails for any reason the failure is logged quietly and never interrupts a transfer. Development builds do not check. Set the `FME_DISABLE_UPDATE_CHECK` environment variable to any non-empty value to turn the check off.

## 1.2.1

### Fixed

* Transfer profile names are now validated before they are used as file names in the OIDC token cache, so a crafted name can no longer read or delete files outside the token folder. `LogoutOIDC` also rejects profiles that are not configured OIDC profiles. A profile name that merely contains `..` inside a longer name (for example `v1..v2`) remains valid.
* A failure to save a cached OIDC session is now written to the log instead of being ignored.

## 1.2.0

Adds support for the industry-standard ASC Media Hash List (ASC MHL) format: File Mover Express verifies your media against the manifest created at offload and surfaces the result throughout the app.

### Added

* **ASC MHL read and verify**: File Mover Express detects an `ascmhl/` folder travelling with your media, reads the latest-generation ASC MHL v2 manifest, and verifies every listed file against its recorded hash on ingest. Supported hash algorithms are xxHash64, XXH3, MD5, and C4; a manifest in an algorithm File Mover Express cannot compute (for example SHA1) is reported rather than silently skipped. Verification runs even when the transfer profile's in-app checksum is off, so a manifest that shipped with the media is always honored. The `ascmhl/` folder itself travels to S3 with the media.
* **Verification you can see**: a job verified against a supplied ASC MHL shows an "ASC MHL verified" marker on the job header, an inline ASC MHL tag next to the job name (green when every listed file verified, amber otherwise), and a row in the job's Advanced details ("Verified N of M - <algorithm>"). The Logs tab records the manifest being verified and names any per-file problems. A job with a hash mismatch or a listed file missing on disk completes as "Complete w/ Warnings" (amber) with the failing files called out, rather than a silent green.
* **Hash type in reports**: the CSV and XLSX job reports include a `hashType` column recording the algorithm each file's hash was computed in.
* **Per-file verification in reports and the jobs table**: the job report adds an `mhlStatus` column marking each file `verified`, `mismatch`, `unreadable`, `flagged`, or `unhonored` (the manifest's only hashes use an algorithm FME cannot compute, e.g. sha1-only), so a report is a quick manifest of exactly which files failed. The inline ASC MHL tag shows a red mark when a job had an integrity problem (a hash mismatch or a missing file), rather than amber.
* **Pre-upload verification gate**: when a supplied ASC MHL manifest fails verification, File Mover Express can stop before any bytes upload and ask what to do. The job pauses in a "Needs Review" state and a dialog lists the files that failed and why (hash mismatch, missing on disk, unreadable), with Stop (the default) or Upload anyway behind an acknowledgement checkbox; an override is recorded in the job log and the job still finishes as "Complete w/ Warnings". The gate is controlled per transfer profile by "Stop upload on ASC MHL verify failure" (on the Performance tab), on by default for profiles created in the GUI (profiles created directly in YAML or via the CLI default to off until the toggle is set). Headless jobs (CLI, hot folder, MCP) pause for review until resolved when the profile blocks on failure.
* **Per-job Clear**: a finished job can be removed from the jobs list individually from its own row menu, instead of only clearing the whole list at once.
* **Confirm before cancelling a job**: cancelling a running job now asks for confirmation first, so an in-flight transfer is not stopped by a stray click.

### Changed

* **Objects verified against an ASC MHL are tagged with the verified hash even when the in-app checksum is off.** Previously an upload with checksums off wrote no hash to the S3 object. Now, when a file matches its ASC MHL entry, the verified hash and its algorithm are written to the object's metadata. The hash is only ever written after the file's bytes are re-read and matched against the manifest; a manifest value is never trusted onto an object unverified.
* **OS metadata files are kept out of ASC MHL warnings and S3.** `.DS_Store`, AppleDouble `._*` resource forks, and `Thumbs.db` are no longer flagged as unlisted against a supplied manifest (matching the ASC reference tool), and the metadata filter now excludes them from uploads even in subfolders and when overwrite is on.
* **Managing a transfer profile now lives in one place.** The S3 panel's overflow menu no longer duplicates "Edit Transfer Profile" and "New Transfer Profile". Add, edit, and delete a transfer profile from the cloud-icon dropdown at the top of the S3 panel, matching how daemons are managed from the dropdown on the local side.
* **Remote MCP access now requires TLS and a pre-shared key.** When the built-in MCP server is bound to a non-loopback address, it requires a TLS certificate and a pre-shared key (minimum 32 characters, supplied in a request header and compared in constant time), mirroring how the daemon already gates remote connections. A loopback bind stays plaintext for local tools.
* **The daemon's local API input handling and error output were hardened.** Notification destination names are validated on every config write path and the secret store is confined to its own directory, webhook URLs are redacted from delivery errors before they are logged or returned, and request origins are matched exactly (CORS is reflected only to an allowed origin rather than a wildcard with credentials).
* **Drag-and-drop drop-zone cues are unified** so the local and S3 panels show the same highlight when files are dragged over them.

### Fixed

* A job in which files failed to transfer could still report a clean green "Completed". A job's final status is now derived from its per-file outcomes: it shows "Error" when no file transferred and at least one failed, and amber "Completed with Errors" when some files failed while others succeeded. Webhook notifications agree with this, so a destination set to notify only on failure now fires for an all-failed job. This matters most for unattended hot-folder ingestion, where a batch that failed (for example during a brief credential or network outage) must be visible to monitoring rather than reported as a success.
* Hot folders now retry files whose upload failed for a transient reason (a brief credential or network outage) on their own, with exponential backoff, instead of leaving them unsent until the daemon restarts. Failures that cannot be fixed by retrying (a missing, unreadable, or permission-denied source file) are not retried, and after a bounded number of attempts the daemon stops and leaves the job in its error state so an operator can resolve the cause and resubmit. Replacing a file in the hot folder cancels any pending backoff and uploads the new contents immediately. This matters most for unattended hot-folder ingestion.
* A job that failed ASC MHL verification could show as a clean green "Completed" instead of amber "Complete w/ Warnings". The failing status now travels with the job's completion so the outcome is shown honestly.
* The inline ASC MHL tag and the Advanced-details counts now update as soon as a job finishes, rather than only after the jobs list was refreshed.
* The checksum progress log no longer reads "NaN% complete" when every file's checksum was already cached; it reports that there were no files to checksum.
* The dashed drop outline on the S3 panel no longer stays stuck after a drag ends.
* Saving configuration from the GUI no longer drops config fields the GUI does not model, so settings edited directly in the YAML are preserved across a save.

## 1.1.3

Adds transfer notifications to your chat tools and turns adaptive concurrency on by default.

### Added

* **Transfer notifications**: File Mover Express can post to Slack, Microsoft Teams, Discord, Google Chat, or any custom JSON webhook when a job finishes or fails. The message includes the job name, destination, file count, total size, and transfer speed. A global "notify on every transfer" option also covers hot-folder and CLI-driven jobs. Webhook URLs are stored encrypted and never written to the configuration file. See the [Notifications guide](docs/Notifications.md).

### Changed

* **Adaptive concurrency is now on by default** (opt-out). The daemon derives parallel connections and per-file threads from each job's file sizes and the host's network capacity, so strong throughput is the out-of-the-box behavior. Set `general.adaptiveConcurrency: false` to manage concurrency yourself.

## 1.1.2

Adds a new way to authenticate transfer profiles, smarter and more reliable high-speed transfers, and a refreshed toolchain.

### Added

* **Access-key authentication for transfer profiles**: authenticate a transfer profile with an AWS access key (with optional session token) as an alternative to a named profile or OIDC. Stored credentials are encrypted at rest, and on Linux the encryption key is sealed to the machine's TPM. Access-key auth is restricted to local daemons.
* **Adaptive concurrency (opt-in)**: automatically tunes parallel connections for the shape of a transfer. (Became the default in 1.1.3.)
* **Window state persistence**: window size, position, and maximized state are restored across restarts.

### Changed

* **ENOBUFS-aware retry backoff**: very high connection-count transfers now recover cleanly when the OS temporarily runs out of network buffers, instead of failing files.
* Upgraded to Wails 3.1.0 (first stable Wails 3) and the Go 1.27.3 toolchain.

## 1.1.1

Usability fixes and the public documentation site.

### Added

* Published documentation site generated from the `docs/` guides, with a download-forward landing page.

### Fixed

* The GUI executable is no longer missing from the Windows installer.
* The selected transfer profile now persists across restarts.
* Favorite paths display on two lines so the leaf folder is never clipped.

## 1.1.0

Adds single sign-on authentication and a refreshed GUI, along with a batch of usability fixes to file management, job handling, and the transfer tray.

### Added

* **OIDC / SSO Authentication**: A Remote Configuration can now authenticate with your organization's identity provider (Okta, Microsoft Entra ID, Auth0, Ping, Dex, and other OIDC providers) to obtain temporary AWS credentials, instead of a long-lived access key or a local AWS named profile. Includes an in-app sign-in flow, optional persisted sessions, and an async validator for the OIDC Issuer URL. See the [OIDC / SSO Authentication guide](docs/OIDC-Authentication.md).
* **Multi-select delete**: Selecting multiple files or objects and deleting now removes the entire selection. The confirmation dialog lists every item and reports the folder/file counts. Available on both the Local and S3 Bucket browsers.
* **Drag files from Finder / File Explorer into S3**: Drag items straight from the OS file manager onto the S3 panel to upload. Dropping onto a folder uploads into that folder; the S3 panel highlights as a drop zone during the drag (macOS).
* **Enter-to-submit in dialogs**: Pressing Enter/Return in any modal activates its primary action when the form is valid (Escape still cancels).
* **Resizable transfer tray**: Drag the top edge of the Jobs / Logs / Bucket Reports tray to resize it; the height persists across restarts.
* **Jobs tray overflow menu**: Tray-wide actions (Clear All Completed Jobs) now live in a **⋯** menu on the Jobs toolbar and via right-click on empty space, rather than being buried in a single job's menu.

### Changed

* **Redesigned GUI**: Refreshed Settings (left-nav layout), Remote Configuration form (Connection / Authentication / Performance tabs), and Job Details (side-nav, collapsible Advanced section, job-scoped Logs view).
* **S3 connection indicator** now reflects whether the selected Remote Configuration can actually reach S3 (Connecting / Connected / Disconnected) rather than only the daemon connection, and re-validates when a configuration is saved.
* **Info help panels** now open as a compact popover anchored to the clicked link, instead of a full-width bottom sheet.
* **Jobs table**: job names fit the column width, columns are sortable, and job direction renders as a Material icon.

### Fixed

* Job Details modal now scrolls to reach the Logs section when Advanced details are expanded.
* "Skipped" jobs display a Skipped status (not a green "Complete") and no longer show a nonsensical duration.
* Resubmitting a cancelled job now works instead of erroring.
* **Copy S3 URI** now copies to the clipboard reliably in the desktop app.
* Exporting a report for a job with no transfers (e.g. a skipped job) now shows a clear "no transfers to export" message instead of failing silently or surfacing a raw `missing trailer` error.
* Rename no longer silently acts on only one item when several are selected — it is hidden for multi-selections.

## 1.0.0

Initial release of File Mover Express.

File Mover Express is a high-performance file transfer application that enables efficient file transfers between local systems and Amazon S3 with enhanced features and improved user experience.

### Key Features

* **High-Performance Transfers**: Optimized file uploads and downloads to/from Amazon S3
* **Multiple Checksum Algorithms**: Support for MD5, XXHash, XXH3 checksumming
* **Job Management**: Pause, resume, and cancel transfer operations
* **Hot Folder Monitoring**: Automated uploads from monitored directories
* **S3 Inventory Generation**: Create detailed reports of S3 bucket contents
* **Cross-Platform Support**: Available for macOS, Windows, and Linux
* **Dual Interface**: Command-line daemon and Angular-based GUI application
* **Remote Daemon Support**: Connect GUI clients to remote daemon instances

### Components

* **CLI Daemon**: Go-based command-line service handling file transfers and S3 operations
* **GUI Application**: Angular-based desktop application wrapped in Electron
* **gRPC Communication**: High-performance communication between GUI and daemon
