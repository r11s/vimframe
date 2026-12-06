# VimFrame bauen

Schritt für Schritt für jedes System:
[Windows](https://r11s.github.io/vimframe/de/windows.html),
[Linux](https://r11s.github.io/vimframe/de/linux.html),
[macOS](https://r11s.github.io/vimframe/de/macos.html).

Alle Systeme brauchen [Go](https://go.dev/dl/) 1.26 oder neuer (stabile Version)
und die Konsolenversion von Vim. Node.js wird nicht gebraucht.

## Den Quellcode holen

    git clone https://github.com/r11s/vimframe.git
    cd vimframe

Oder lade das ZIP von GitHub herunter, entpacke es und wechsle in den Ordner.

Der erste Build lädt die nötigen Module aus dem Internet und prüft sie gegen die
Prüfsummen in `go.sum`. Das Ergebnis liegt im selben Ordner.

## Build-Skripte

Für jedes System gibt es ein Skript, das den unten gezeigten Build-Befehl
ausführt:

    ./build-windows.sh    # Windows, in Git Bash
    ./build-linux.sh      # Linux
    ./build-macos.sh      # macOS

`build-linux.sh` erwartet Go in `/usr/lib/go-1.26/bin` (ändere den Pfad im Skript,
wenn deines woanders liegt) und blendet die Warnungen über Veraltetes aus, die ein
neueres GTK in einer Bibliothek auslöst.

Alle drei Skripte laden `buildinfo.sh`, das dem Linker die Zeit des Builds und den
Commit mitgibt (mit einem `+`, wenn seither Dateien geändert wurden). Hilfe >
Über VimFrame zeigt sie hinter der Versionsnummer. Ein einfaches `go build` geht
auch; es zeigt nur die Nummer.

Jedes Skript baut auch den Installer (siehe unten) und legt ihn neben VimFrame:
`vimframe-installer.exe`, `vimframe-installer` oder `vimframe-installer.app`. Ein
einfaches `go build` baut nur VimFrame.

`build-macos.sh` baut für macOS 13 oder neuer. Diese eine Version beim Kompilieren
und Linken zu setzen vermeidet die Linker-Warnung über eine neuere macOS-Version.

## Windows

Voraussetzungen: Windows 10 oder 11,
[Vim für Windows](https://www.vim.org/download.php) mit `vim.exe` (getestet mit
9.2), Microsoft Edge WebView2 (bei Windows 11 schon dabei). Ein C-Compiler wird
nicht gebraucht.

Die Befehle funktionieren in PowerShell und in Git Bash:

    go build -tags production -trimpath -ldflags "-w -s -H windowsgui"
    ./vimframe.exe datei.txt

Go kann die exe nicht überschreiben, solange VimFrame läuft. Schliesse es zuerst.

## Linux

Ubuntu 24.04 oder neuer:

    sudo apt update
    sudo apt install git golang-1.26-go build-essential pkg-config \
        libgtk-4-dev libwebkitgtk-6.0-dev vim-gtk3
    /usr/lib/go-1.26/bin/go build -tags production -trimpath -ldflags "-w -s"
    ./vimframe datei.txt

Das kleine `vim`, das Ubuntu vorinstalliert, genügt nicht. Ist Go 1.26 oder neuer
schon im Suchpfad, geht auch ein einfaches `go build`.

Um VimFrame mit seinem Symbol ins Anwendungsmenü zu bringen, benutze den
Installer (siehe unten).

## macOS

Installiere die Xcode Command Line Tools (`xcode-select --install`), Go und Vim
von Homebrew (`brew install vim`). Das eingebaute Vim von macOS ist nicht zu
empfehlen: Mit ihm ging ein gespeichertes helles Farbschema beim nächsten Start
verloren.

    go build -tags production -trimpath -ldflags "-w -s"
    ./vimframe datei.txt

`./build-macos.sh` führt denselben Build aus und macht ausserdem `vimframe.app`
(App-Bundle mit `Info.plist` und dem Symbol als `.icns`, aus `icon/vimframe.png`
mit `sips` und `iconutil` gemacht, ad hoc mit `codesign` signiert). Öffne es mit
`open vimframe.app` oder per Doppelklick. So gestartet bekommt es einen kurzen
`PATH` ohne Homebrew, siehe unten. Die Menüleiste von macOS hat nur Über,
Ausblenden und Beenden (`appmenu_darwin.go`).

## Installer

`installer/` ist ein eigenes Programm mit eigenem Go-Modul (`installer/go.mod`)
und eigenen Build-Skripten. Es enthält VimFrame nicht: Es sucht `vimframe.exe`,
`vimframe` oder `vimframe.app` neben sich und fragt nach der Datei, wenn sie nicht
da ist. Starte es mit einem Doppelklick; es hat ein Fenster und keine Optionen:

- Es kopiert VimFrame in einen Ordner des aktuellen Benutzers und braucht keine
  Administratorrechte: `%LocalAppData%\Programs\VimFrame` unter Windows,
  `~/.local/bin` unter Linux, `~/Applications` unter macOS. Du kannst einen
  anderen Ordner wählen.
- Es legt den Eintrag im Startmenü (Windows) oder im Anwendungsmenü mit dem Symbol
  (Linux) an und fragt, ob eine Verknüpfung auf dem Desktop gewünscht ist.
- Nochmals gestartet findet es die Installation und bietet Aktualisieren oder
  Entfernen an.

Nach dem Installieren wird der Ordner `vimframe` nicht mehr gebraucht und kann
gelöscht werden. VimFrame braucht zur Laufzeit Vim oder Neovim, WebView2
(Windows) oder GTK 4 und WebKitGTK 6 (Linux).

Den Installer bauen die drei Build-Skripte im Hauptordner, oder du baust ihn
allein:

    cd installer
    ./build-windows.sh    # oder build-linux.sh, build-macos.sh

Die Arbeit macht das Paket `installer/setup/`, das Wails nicht kennt; es hat Tests
(`cd installer && go test ./setup`).

## Welches Vim benutzt wird

1. Umgebungsvariable `VIMFRAME_VIM` (voller Pfad zu Vim)
2. Der Pfad, der auf der Einstellungsseite gespeichert wurde (`vimPath` in
   `settings.json`), wenn die Datei noch da ist
3. Nur Windows: `Program Files\Vim`, dann `Program Files (x86)\Vim`, jeweils die
   höchste Version
4. Nur macOS: `/opt/homebrew/bin` und `/usr/local/bin`, vor `PATH`, damit das Vim
   von Homebrew gegenüber dem des Systems gewinnt (`homebrewVim` in
   `findvim.go`)
5. Suchpfad (`PATH`)

Der Fenstertitel zeigt, welches Vim benutzt wird.

## Symbol

Das Windows-Symbol liegt in `rsrc_windows_amd64.syso`. `go build` nimmt die Datei
automatisch auf. Es wurde aus `icon/vimframe.ico` mit `windres` erzeugt (Befehl in
`icon/vimframe.rc`).

Unter macOS trägt das App-Bundle `vimframe.app` das Symbol (`build-macos.sh`). Das
Programm setzt das Dock-Symbol auch selbst, aus `icon/vimframe.png`
(`icon_darwin.go`); das benutzt ein einfaches `./vimframe`. Unter Linux hat GTK 4
dafür keinen Weg. Dort kommt das Symbol aus einer Starter-Datei, die
der Installer zusammen mit einer Kopie des Symbols nach `~/.local/share`
schreibt.

## Release-Pakete

`./release.sh` macht die Datei für eine Release auf dem System, auf dem es läuft,
denn das Programm wird auf dem System gebaut, für das es ist: ein Zip mit
`vimframe.exe` unter Windows (in Git Bash), ein `tar.gz` unter Linux, ein Zip mit
`vimframe.app` unter macOS. Committe zuerst: Das Skript bricht ab, wenn seit dem
letzten Commit Dateien geändert wurden (oder benutze `--allow-dirty`).

    ./release.sh                 # bauen und packen
    ./release.sh --no-build      # packen, was schon gebaut ist

Jedes Paket enthält das Programm, `LICENSE` und `THIRD-PARTY-LICENSES.md` (die
Lizenzen der Bibliotheken verlangen, dass ihr Text mit dem Programm kommt), dazu
der Installer. Daneben schreibt das Skript eine
`.sha256`-Datei mit der SHA-256-Prüfsumme, die `sha256sum -c` liest. Die Dateien
liegen in `dist/`, das nicht zum Repository gehört. Führe das Skript auf jedem
System aus und hänge dann die Pakete und die `.sha256`-Dateien an die Release auf
GitHub.

## Farben und Maus

VimFrame startet Vim mit `termguicolors` und `mouse=a`. Wenn du das nicht willst,
schreibe `set notermguicolors` oder `set mouse=` in deine vimrc.
