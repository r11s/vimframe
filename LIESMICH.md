# vimframe

Vim in einem eigenen Windows-Fenster, mit Dateibaum.

vimframe ist eine frühe Version.

## Was es kann

- Startet dein installiertes `vim.exe` (die Konsolenversion) in einem Fenster.
  Vim wird nicht mitgeliefert.
- Dateibaum: Ordner öffnen, Ordner auf- und zuklappen, Datei anklicken.
- Fenstertitel und Baum zeigen die aktive Datei.
- Tabs zeigen die offenen Dateien.
- Markdown-Vorschau in einem eigenen Fenster, mit Tabs.
- Statusleiste mit Zeile, Spalte, Zeichencodierung, Zeilenende und Dateityp.
- Deine vimrc bleibt unverändert.

Die Verbindung zwischen vimframe und Vim läuft nur auf deinem Rechner
(`127.0.0.1`, mit einmaligem Passwort).

## Voraussetzungen

- Windows 10 oder 11
- [Vim für Windows](https://www.vim.org/download.php), getestet mit 9.2
- Microsoft Edge WebView2 (bei Windows 11 schon vorhanden)

## Installation

Entweder selbst bauen, siehe [BUILD.md](BUILD.md), oder eine fertige
`vimframe.exe` unter "Releases" herunterladen, sobald es dort eine gibt.

### Die exe ist nicht signiert

Windows (SmartScreen) kann deshalb beim ersten Start warnen, und
Virenscanner schlagen bei solchen Programmen gelegentlich falsch an.
Wer sichergehen will, baut selbst.

Eine heruntergeladene Datei lässt sich mit der SHA-256-Prüfsumme vergleichen,
die GitHub beim Release anzeigt (PowerShell):

    Get-FileHash vimframe.exe

## Bedienung

    ./vimframe.exe [Dateien]

- Datei → Ordner öffnen zeigt den Ordner im Baum und wechselt auch in Vim
  dorthin.
- Datei → Neue Datei legt eine leere Datei an, Datei → Datei öffnen wählt eine
  vorhandene.
- Datei → Speichern speichert die aktive Datei. Mit "Speichern unter" legst du
  sie unter einem neuen Namen ab. Hat die Datei noch keinen Namen, fragt auch
  Speichern danach.
- Datei → Datei schliessen wirkt wie das `×` im Tab.
- Ansicht → Helle Farbschemas und Dunkle Farbschemas zeigen die Schemas, die
  dein Vim kennt. Schemas mit beiden Varianten stehen in beiden Listen. Zum
  Einteilen startet kurz ein zweites, unsichtbares Vim.
- vimframe merkt sich die Wahl in `%AppData%\vimframe\settings.json`; sie gilt
  dann vor dem Schema aus der vimrc. "Farben wie in der vimrc" hebt das wieder
  auf.
- Titelleiste, Explorer, Tabs und Statusleiste werden hell oder dunkel, je nach
  Vims Hintergrund.
- Ansicht → Markdown-Vorschau öffnet ein eigenes Fenster. vimframe und
  Vorschau stehen dann je halb nebeneinander. Beim Schliessen der Vorschau
  bekommt vimframe wieder seine alte Grösse und Position.
- Jede Markdown-Datei, zu der du wechselst, bekommt in der Vorschau einen Tab.
  Er bleibt, bis du ihn dort schliesst, auch wenn die Datei in Vim zu ist. Ein
  Klick auf einen Tab wechselt nur die Vorschau, nicht Vim.
- Mit dem Häkchen Festhalten wechselt die Vorschau nicht mehr mit Vim.
- Die Vorschau läuft beim Tippen mit und folgt der Cursorzeile. HTML in der
  Datei wird als Text gezeigt, Links sind nicht anklickbar, Bilder erscheinen
  noch nicht.
- Ansicht → Aktualisieren liest den Baum neu ein, Ansicht → Explorer blendet
  den Explorer ein und aus.
- Die Breite des Explorers stellst du an der Trennlinie mit der Maus ein.
  Doppelklick darauf setzt sie zurück.
- Die Tabs zeigen die in Vim offenen Dateien (Buffer, nicht Vims Tabpages).
  Klick zeigt die Datei, `×` oder die mittlere Maustaste schliesst sie, `●`
  heisst ungespeichert. Ohne `set hidden` fragt Vim beim Wechseln wie gewohnt.
- Ansicht → Statusleiste blendet die Statusleiste ein und aus.
- Vim hat Vorrang: `Alt` mit einem Buchstaben geht an Vim. Das Menü öffnest
  du mit der Maus oder mit `Alt` allein (drücken, loslassen), dann `D`, `A`,
  `H` oder die Pfeiltasten.
- Die Titelleiste zeichnet vimframe selbst: Ziehen verschiebt das Fenster,
  Doppelklick maximiert es.
- Ausgeblendet sind `.git` sowie Swap-, Sicherungs- und Undo-Dateien.
- vimframe startet Vim mit `termguicolors`. Abschalten: `set notermguicolors`
  in der vimrc.
- Anderes `vim.exe` verwenden: Umgebungsvariable `VIMFRAME_VIM` setzen.

### Bekannte Einschränkungen

- `Ctrl+Shift+6` kommt nicht an, `Ctrl+6` verwenden.
- `Ctrl+Tab` kommt als `Tab` an.

## Entstehung

Code mit Hilfe von KI (Claude), Bilder und Icons mit Hilfe von KI (OpenAI) oder KI (Copilot).
Ideen, Entscheidungen und Tests unter Windows: Rainer Strauss.

## Lizenz

MIT, siehe [LICENSE](LICENSE).

Verwendete Bibliotheken haben eigene Lizenzen, unter anderem
- [Wails](https://github.com/wailsapp/wails),
- [go-pty](https://github.com/aymanbagabas/go-pty),
- [xterm.js](https://github.com/xtermjs/xterm.js)
- (siehe [frontend/vendor/LICENSE.xterm.txt](frontend/vendor/LICENSE.xterm.txt)) und
- [markdown-it](https://github.com/markdown-it/markdown-it)
- (siehe [frontend/vendor/LICENSE.markdown-it.txt](frontend/vendor/LICENSE.markdown-it.txt)).
