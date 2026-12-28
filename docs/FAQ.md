# Vinta FAQ & Troubleshooting

Answers to common questions about installing, configuring, and troubleshooting Vinta on Windows 10 and Windows 11.

## Installation & Security

### Why does Windows SmartScreen warn when running the installer?

Vinta is not yet code-signed, so Windows Defender SmartScreen displays an "Unknown publisher" prompt on new releases. Select **More info** > **Run anyway** to install, or verify the file hash against `SHA256SUMS.txt` on the [GitHub Releases](https://github.com/kuraigu/Vinta/releases) page:

```powershell
Get-FileHash .\Vinta-Setup-x64.exe -Algorithm SHA256
```

### What are the system requirements?

- Windows 10 (64-bit) or Windows 11 (64-bit)
- Microsoft Edge WebView2 Runtime (pre-installed on Windows 11 and most updated Windows 10 systems)
- Internet connection only for optional online features (lyrics, updates, GitHub hub, Google Calendar, Cloud Sync, and pinned Web Apps)

## Privacy & Data

### Where does Vinta store its data?

All local settings, notes, calendar cache, flashcards, habits, backups, and encrypted credentials live in:

```text
%APPDATA%/FreeMatrix Studios/Vinta
```

Credentials and OAuth tokens are encrypted using Windows DPAPI tied to the local Windows user account.

### How can anonymous usage statistics be disabled?

Open **Settings -> Updates** and turn off **Share Anonymous Usage Stats**. Details on what is sent (no IP addresses or personal data) are covered in the [Privacy Policy](../PRIVACY.md).

### How can Google Sign-In or Calendar access be disconnected?

Click **Sign Out** or **Disconnect** in Vinta's account or calendar settings to clear local Google and Firebase tokens. To revoke access from Google directly, visit https://myaccount.google.com/permissions and remove **Vinta**.

## Usage & Gaming

### Does Vinta work while playing PC games?

Yes, with **Fullscreen** and **Borderless** window modes. **Exclusive Fullscreen** games can prevent desktop overlays from drawing on top of the game monitor. When Game Mode is enabled, Vinta automatically reduces overhead (Low Spec Mode), honors Do Not Disturb, and can relocate to a secondary monitor if one is available.

### How can CPU and memory usage be kept low on older hardware?

Enable **Low Spec Mode** in Settings to disable heavy backdrop blur and non-essential animations. Pinned Web Apps can also be configured to suspend automatically when hidden.

### How can Vinta be reset or all local data removed?

Quit Vinta completely, then delete `%APPDATA%/FreeMatrix Studios/Vinta`. On next launch, Vinta starts fresh with default settings.
