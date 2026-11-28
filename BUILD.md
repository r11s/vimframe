# vimframe selbst bauen

Die Befehle funktionieren in PowerShell und in Git Bash.

## Voraussetzungen

- Windows 10 oder 11
- [Go](https://go.dev/dl/) 1.26 oder neuer, stabile Version
- [Vim für Windows](https://www.vim.org/download.php) mit `vim.exe`
  (getestet mit 9.2)
- Microsoft Edge WebView2 (bei Windows 11 schon vorhanden)

Node.js und ein C-Compiler werden nicht gebraucht.

## Quellcode holen

Mit `git clone` oder als ZIP von GitHub herunterladen und entpacken.
Danach in den Ordner `vimframe` wechseln.

## Bauen

    go build -tags production -trimpath -ldflags "-w -s -H windowsgui"

Beim ersten Mal lädt Go die benötigten Module aus dem Internet und prüft sie
gegen die Prüfsummen in `go.sum`. Das Ergebnis ist `vimframe.exe` im selben
Ordner.

Läuft vimframe noch, kann Go die exe nicht überschreiben. Schliesse es vorher.

## Icon

Das Icon steckt in `rsrc_windows_amd64.syso`. `go build` nimmt die Datei
automatisch mit. Erzeugt wurde sie aus `icon/vimframe.ico` mit `windres`
(Befehl in `icon/vimframe.rc`).

## Starten

    ./vimframe.exe datei.txt

vimframe sucht Vim in dieser Reihenfolge:

1. Umgebungsvariable `VIMFRAME_VIM` (voller Pfad zu `vim.exe`)
2. `Program Files\Vim`, höchste Version
3. Suchpfad (`PATH`)

Der Fenstertitel zeigt, welches `vim.exe` verwendet wird.

## Farben

vimframe startet Vim mit `termguicolors`. Wer das nicht will, setzt in der
vimrc `set notermguicolors`.
