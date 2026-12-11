# VimFrame

[English](../README.md)

Vim oder Neovim in einem eigenen Fenster, mit Dateibaum, Tabs, gespeicherten Sitzungen und einer Leseansicht für Markdown, HTML und Bilder. Es läuft das installierte Vim oder Neovim selbst, nicht eine Nachbildung: vimrc (oder init.lua), Befehle und Verhalten sind die des Editors. Für Windows, Linux und macOS.

VimFrame ist eine frühe Version. Die Oberfläche gibt es auf Englisch und Deutsch.
Diese README nennt Menüs und Einstellungen mit ihren deutschen Namen. Wo hier
„Vim“ steht, gilt dasselbe für Neovim, wenn nichts anderes dabeisteht.

## So funktioniert es

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/de/architecture_dark.svg">
  <img src="../docs/de/architecture_light.svg" width="780" alt="Die drei Teile: die Oberfläche, das Go-Programm und Vim oder Neovim. Das Go-Programm ruft die Oberfläche auf, bekommt Ereignisse von ihr und spricht mit Vim oder Neovim über zwei Verbindungen.">
</picture>

Das Fenster ist eine Webseite, die das Terminal deines Editors zeigt. Ein kleines
Go-Programm startet Vim oder Neovim, und es und das Fenster rufen sich
gegenseitig auf. Bearbeitet wird in Vim oder Neovim selbst. Wie die Teile
zusammenarbeiten, steht in [ARCHITECTURE.md](../ARCHITECTURE.md) (englisch).

## Funktionen

- Startet dein installiertes Vim oder Neovim (die Konsolenversion) in einem eigenen Fenster.
  Beide sind nicht dabei.
- Deine vimrc bleibt unverändert.
- Dateibaum: einen Ordner öffnen, Ordner auf- und zuklappen, eine Datei anklicken.
- Tabs für die offenen Dateien.
- Menü mit den üblichen Dateiaktionen.
- Farbschemas lassen sich aus einem Menü wählen.
- Zeilennummern, die Cursorzeile sowie Form und Farbe des Cursors ebenfalls.
- Cursor und Cursorzeile bleiben in jedem Farbschema gut sichtbar.
- Leseansicht: zeigt eine Markdown- oder HTML-Datei formatiert anstelle von Vim.
- Bilddateien werden als Bilder gezeigt, andere Binärdateien als Hex und ASCII.
- Die Hilfe von Vim im Browser, gut lesbar und durchsuchbar.
- Ein lokaler Webserver für die Dateien eines Ordners (des geöffneten): HTML und
  Markdown im Browser sehen wie auf einem echten Server.
- Code drucken: Datei > Als HTML anzeigen macht aus der aktiven Datei eine Seite
  mit ihren Farben und Zeilennummern, im Browser zu drucken oder als PDF zu
  speichern.
- Statusleiste mit Modus, Zeile, Spalte, Kodierung, Zeilenende und Dateityp von
  Vim.
- Fenstertitel und Dateibaum zeigen die aktive Datei.
- Oberfläche auf Englisch und Deutsch.
- Ordner, offene Dateien und Fenster sind beim nächsten Start wieder da.

Die Verbindung zwischen VimFrame und Vim bleibt auf deinem Rechner (`127.0.0.1`,
mit einem einmaligen Token). Der Hilfe-Server und der Webserver (siehe unten)
lauschen auch dort; der Webserver erst nach dem ersten **Im Browser öffnen**.

## Danksagung

VimFrame ist kein eigener Editor. Das Bearbeiten erledigt Vim, und vieles vom
Rest steht auf Software, die andere Menschen geschrieben und verschenkt haben.
Jeder von ihnen verdient es, genannt zu werden, mit dem, was er möglich macht. Was
VimFrame hinzufügt, ist die Art, wie diese Teile zusammengefügt sind: der
Dateibaum, die Tabs, die Leseansicht, die Hilfe von Vim und ein Webserver im
Browser, die Menüs und die vielen kleinen Dinge, die Vim in einem Fenster
heimisch machen.

**Vim.** Alles, was du bearbeitest, bearbeitet Vim, mit seinen Befehlen, deinen
Plugins und deiner eigenen vimrc. Danke an Bram Moolenaar, der Vim geschaffen und
mehr als dreissig Jahre betreut hat und der im August 2023 gestorben ist. Danke
an die Menschen, die es weiterführen, darunter Christian Brabandt und Ken Takata.
Vim ist Charityware: Wenn es dir nützt, siehe `:help uganda` in Vim.

**Das Fenster.** [Wails](https://github.com/wailsapp/wails), von Lea Anthony und
ihren Mitwirkenden, gibt einem Go-Programm ein natives Fenster mit einem Webview
unter Windows, Linux und macOS. Ohne es wäre VimFrame drei getrennte Programme.
Wails und VimFrame sind in [Go](https://go.dev) geschrieben, danke an The Go
Authors.

**Das Terminal.** [xterm.js](https://github.com/xtermjs/xterm.js), von seinen
Autoren, zeichnet den Bildschirm von Vim im Fenster und nimmt deine Tasten
entgegen. Vim läuft in einem Terminal, das VimFrame bereitstellt:
[go-pty](https://github.com/aymanbagabas/go-pty) von Ayman Bagabas macht das auf
allen drei Systemen, darunter unter Linux und macOS
[creack/pty](https://github.com/creack/pty) von Keith Rarick.

**Die Leseansicht.** [markdown-it](https://github.com/markdown-it/markdown-it),
von Vitaly Puzrin, Alex Kocharin und Mitwirkenden, macht aus Markdown eine Seite,
zusammen mit seinen kleinen Hilfsbibliotheken (mdurl, linkify-it, entities,
uc.micro, punycode.js; danke auch an Felix Böhm und Mathias Bynens).
[DOMPurify](https://github.com/cure53/DOMPurify), von Cure53 und Mitwirkenden,
säubert das HTML, damit eine Datei, die du nur lesen willst, nichts ausführen kann.

**Hinter den Kulissen.** Kleinere Bibliotheken tun ihre Arbeit still:
[go-ole](https://github.com/go-ole/go-ole) (Yasuhiro Matsumoto),
[godbus/dbus](https://github.com/godbus/dbus),
[u-root](https://github.com/u-root/u-root) und die Go-Pakete
`golang.org/x/sys` und `golang.org/x/crypto`.

Die Namen, Versionen und Lizenztexte stehen in
[THIRD-PARTY-LICENSES.md](../THIRD-PARTY-LICENSES.md).

Wenn VimFrame dir nützt, verdienen diese Projekte zuerst deinen Dank. Ein
freundlicher Fehlerbericht oder ein paar Worte an ihre Autoren kosten nichts. Und
die Fehler in VimFrame gehören VimFrame, nicht ihnen: Bitte melde sie
[hier](https://github.com/r11s/vimframe/issues), nicht bei ihnen.

## Voraussetzungen

- **Windows** 10 oder 11,
  [Vim für Windows](https://www.vim.org/download.php) (getestet mit 9.2) oder
  Neovim, und Microsoft Edge WebView2 (bei Windows 11 schon dabei)
- **Linux**, beschrieben für Ubuntu 24.04 oder neuer, mit GTK 4, WebKitGTK 6.0
  und Vim oder Neovim
- **macOS** 13 oder neuer. Das Vim, das mit macOS kommt, genügt; ein Vim von
  Homebrew ist optional, und VimFrame nimmt es zuerst, wenn
  es installiert ist.

VimFrame startet Vim oder Neovim, beide getestet unter Windows, Ubuntu und macOS. Du
installierst den, den du willst, selbst. Gestartet wird Vim, bis du in der
Einstellung **Editor** Neovim wählst.

VimFrame wird am meisten unter Windows benutzt. Linux und macOS sind weniger
getestet.

## Installation

Baue es selbst. Schritt für Schritt für jedes System:
[Windows](https://r11s.github.io/vimframe/de/windows.html),
[Linux](https://r11s.github.io/vimframe/de/linux.html),
[macOS](https://r11s.github.io/vimframe/de/macos.html), oder kurz in
[BUILD.md](BUILD.md). Für jedes System gibt es ein Build-Skript:
`build-windows.sh` (Git Bash), `build-windows.ps1` (PowerShell),
`build-linux.sh` und `build-macos.sh`.
Unter Windows installiert `.\install-windows.ps1` (PowerShell) VimFrame für den
aktuellen Benutzer: ein Ordner, der Eintrag im Startmenü, auf Wunsch eine
Verknüpfung auf dem Desktop. `sh install-linux.sh` und `sh install-macos.sh` tun dasselbe unter Linux (mit Eintrag
im Anwendungsmenü und Symbol) und unter macOS.

## Benutzung

    ./vimframe.exe [Dateien]     # Windows
    ./vimframe [Dateien]         # Linux, macOS
    open vimframe.app            # macOS: von build-macos.sh gebaut, mit Dock-Symbol

Argumente werden an Vim weitergegeben.

### Vim hat Vorrang

- VimFrame fügt keine eigenen Tastenkürzel hinzu. `Alt` plus ein Buchstabe geht an
  Vim.
- Öffne das Menü mit der Maus, oder drücke `Alt` allein und lass es wieder los,
  dann `D`, `A`, `H` oder die Pfeiltasten.

### Maus

VimFrame schaltet die Maus in Vim ein (`mouse=a`), bevor deine vimrc gelesen wird:
Klicken setzt den Cursor, Ziehen markiert, das Rad rollt. Deine vimrc hat das
letzte Wort. Um die Maus auszuschalten, schreibe dort `set mouse=`.

Die Maus verhält sich wie in Neovim (Schalter: die Einstellung **Maus wie in
Neovim**, von Anfang an eingeschaltet; siehe [Einstellungsseite](#einstellungsseite)).
VimFrame setzt auch `mousemodel=popup_setpos`, damit ein Rechtsklick den Cursor
an die Klickstelle setzt und dort ein kleines Menü des Fensters öffnet
(Ausschneiden, Kopieren, Einfügen, Löschen, Alles auswählen, dann Im Browser
öffnen, Als HTML anzeigen und Leseansicht), und die mittlere Taste fügt ein. Ausschneiden, Kopieren und Löschen sind grau, solange nichts
markiert ist. Kopieren und Einfügen nutzen die Zwischenablage des Systems, wenn
dein Vim sie erreicht. Das Menü hat die Sprache von VimFrame. Auch hier hat
deine vimrc das letzte Wort, zum Beispiel `set mousemodel=extend`, wenn die
rechte Taste die Auswahl erweitern soll, oder ein eigenes Menü `PopUp`, das Vim
dann selbst zeigt. Neovim zeigt dasselbe Menü des Fensters anstelle seines
eigenen (auch eines eigenen aus der init.lua); die Einstellung **Menü der
rechten Maustaste** bringt das Menü von Neovim nach einem Neustart zurück. Auf einem Tab
schliesst die mittlere Taste die Datei.

Ist **Maus wie in Neovim** ausgeschaltet, benutzt Vim sein eigenes Mausmodell
(`popup` unter Windows, sonst `extend`) und hat für die rechte Taste kein eigenes
Menü. Mit der Einstellung **Mittlere und rechte Maustaste sperren** kannst du
diese zwei Tasten von Vim fernhalten. VimFrame merkt sich die Wahl in
`settings.json`.

### Datei

| Menüeintrag | Bedeutung |
|---|---|
| Neue Datei | Legt eine leere Datei an |
| Neuer Ordner … | Legt einen Ordner im geöffneten Ordner an (auch im Rechtsklickmenü des Explorers, dort innerhalb des angeklickten Ordners); fragt den Namen in einem kleinen Fenster ab und weist Namen zurück, die Pfade sind oder schon existieren (grau, solange kein Ordner geöffnet ist) |
| Datei öffnen … | Öffnet eine Datei |
| Ordner öffnen … | Zeigt den Ordner im Baum und wechselt in Vim dorthin (siehe unten) |
| Zuletzt geöffnet | Die letzten 10 Ordner, der neueste zuerst; **Liste leeren** leert sie |
| Speichern | Speichert die aktive Datei; fragt nach einem Namen, wenn sie keinen hat |
| Speichern unter … | Speichert unter einem neuen Namen |
| Datei schliessen | Wie das `×` auf ihrem Tab |
| Ordner schliessen | Schliesst alle Dateien und den Ordner (siehe unten) |
| Im Browser öffnen | Zeigt die aktive Datei im Browser, unter ihrer Adresse auf dem Webserver (siehe unten); grau, wenn die Datei nicht im geöffneten Ordner liegt, und bei Dateien, die der Browser nicht zeigen kann (Programme, Archive) |
| Als HTML anzeigen | Vim macht aus der aktiven Datei eine HTML-Seite mit ihren Farben, und der Browser zeigt sie, zum Drucken oder Speichern als PDF (siehe unten) |
| Beenden | Beendet VimFrame |

### Bearbeiten

| Menüeintrag | Vim-Befehl | Bedeutung |
|---|---|---|
| Rückgängig | `u` | Macht die letzte Änderung rückgängig |
| Wiederherstellen | `Ctrl+R` | Stellt sie wieder her |
| Ausschneiden | `"+x` | Schneidet die Auswahl in die Zwischenablage aus (grau ohne Auswahl) |
| Kopieren | `"+y` | Kopiert die Auswahl in die Zwischenablage (grau ohne Auswahl) |
| Einfügen | `"+p` | Fügt die Zwischenablage ein, auch im Einfügemodus |
| Löschen | `x` | Löscht die Auswahl, ohne die Zwischenablage anzufassen |
| Alles auswählen | `ggVG` | Wählt die ganze Datei aus |

Die Einträge tun, was das Rechtsklickmenü tut (siehe [Maus](#maus)), in dem Modus,
in dem Vim ist. Ohne Zwischenablage in Vim nutzen sie sein unbenanntes Register.
Im Fenster gibt es keine Tasten dafür; unter macOS tun `Cmd+Z`, `Cmd+Shift+Z`,
`Cmd+X`, `Cmd+C`, `Cmd+V` und `Cmd+A` dasselbe (die Menüleiste von macOS hat kein
Menü Bearbeiten).

### Ansicht

| Menüeintrag | Bedeutung |
|---|---|
| Explorer | Den Dateibaum zeigen oder verbergen |
| Statusleiste | Die Statusleiste zeigen oder verbergen |
| Aktualisieren | Den Dateibaum aktualisieren (er tut das auch von selbst, siehe Explorer und Tabs) |
| Leseansicht | Die Datei des Tabs formatiert zeigen (Markdown, HTML, SVG, Bilder, Binärdateien) und zurück zu Vim; mit Haken, solange sie an ist, grau, wenn die Datei keine solche Ansicht hat |
| Hex-Anzeige | Die Datei als Tabelle von Bytes zeigen |

**Hilfe** hat vier Einträge: **Vim-Hilfe** (siehe [Vim-Hilfe](#vim-hilfe)),
**Handbuch** (öffnet das Handbuch, das mit dem Programm kommt, im Browser, in der
Sprache des Fensters), **VimFrame im Web** (öffnet diese Website im Browser, in
derselben Sprache) und **Über VimFrame**, der auch die Versionsnummer zeigt und welcher Build es ist, zum
Beispiel `0.4.0 · 2026-12-06 14:32 · b5c8e91+` (Zeit des Builds und Commit; ein
`+` heisst, dass seither Dateien geändert wurden). Die Build-Skripte fügen das
hinzu; ein einfaches `go build` zeigt nur die Nummer.

Beim ersten Start benutzt VimFrame Deutsch, wenn dein System auf Deutsch steht,
sonst Englisch. Eine Wahl unter **Einstellungen → Sprache** gilt sofort und wird
gemerkt. Die Meldungen und Fragen von Vim folgen der Sprache von Vim, nicht der von
VimFrame.

Wenn du von einem Ordner in einen anderen wechselst, werden zuerst alle offenen
Dateien geschlossen. Vim fragt nach ungespeicherten Änderungen. Brichst du dort
ab, bleibst du im alten Ordner; Dateien, für die du schon geantwortet hast, sind
geschlossen.

**Ordner schliessen** stellt dieselben Fragen. Danach ist kein Ordner geöffnet, Vim
steht in deinem Home-Ordner, und der nächste Start öffnet auch keinen Ordner.

**Zuletzt geöffnet** funktioniert genauso. Der geöffnete Ordner steht nicht in der
Liste, und Ordner, die im Moment nicht zu finden sind, auch nicht.

### Einstellungsseite

Das Menü **Einstellungen** hat drei Einträge: **Einstellungen …** öffnet die
Einstellungsseite, **Konfiguration öffnen** öffnet deine vimrc (Neovim: init.lua) in einem Tab, und
**Sprache** wechselt zwischen Englisch und Deutsch.

Die Einstellungsseite öffnet sich in einem eigenen Tab, wie in VS Code. Sie hat
ein Suchfeld, und jede Einstellung hat einen Titel, eine kurze Erklärung und ihr
Bedienelement. Eine Einstellung, die du geändert hast, hat einen Balken am linken
Rand und einen Link **Zurücksetzen**. In deine vimrc wird nichts geschrieben; die
Wahl wird in `settings.json` gehalten.

| Einstellung | Bedeutung |
|---|---|
| Farbschema | Das Schema von Vim; der Rahmen folgt seinen Farben |
| Kontrast anpassen | Cursor und Cursorzeile gut sichtbar, von Anfang an eingeschaltet |
| Attribute wie in gvim | Fett, kursiv und unterstrichen des Schemas, von Anfang an eingeschaltet; nur für Vim, Neovim zeigt sie von selbst |
| Cursor, Blinken, Cursorfarbe | Form, Blinken und Farbe des Cursors |
| Maus wie in Neovim | Von Anfang an eingeschaltet: Ein Rechtsklick öffnet ein Menü. Nur für Vim, Neovim verhält sich ohnehin so |
| Strg+Klick springt zu Tags | Von Anfang an eingeschaltet. Aus: Strg+Klick auf ein Wort springt nicht zu dessen Tag (ohne Tag-Datei gibt das nur den Fehler E433). `Strg+]` bleibt |
| Menü der rechten Maustaste | Von Anfang an das Menü des Fensters; **Das von Neovim** behält das eigene Menü von Neovim, im Terminal gezeichnet. Nur für Neovim, Vim hat dort kein eigenes Menü. Gilt nach einem Neustart |
| Mittlere und rechte Maustaste sperren | Von Anfang an ausgeschaltet: Wenn eingeschaltet, gehen diese Tasten nicht an Vim (siehe [Maus](#maus)) |
| Scrollbalken im Explorer | Von Anfang an eingeschaltet: Wenn ausgeschaltet, hat die Dateiliste keinen senkrechten Balken und scrollt weiter mit dem Mausrad |
| Schriftart, Schriftgrösse, Zeilenabstand | Die Schrift des Terminals (eine Liste, oder unter «Eigene …» jede installierte Schrift), ihre Grösse (10 bis 24 Pixel, von Anfang an 15) und der Zeilenabstand (1,0 bis 1,5). Sie gelten nach einem Neustart von VimFrame; die Seite sagt es in Rot |
| Sprache | Englisch oder Deutsch |
| Sprache der Hilfe | Sprache der Vim-Hilfe: automatisch (wie in Vim), Englisch oder eine Übersetzung, die Vim kennt. Ohne Übersetzung ausgegraut; die Hilfeseite hat dieselbe Einstellung |
| Zeilennummern, Relative Nummern, Cursorzeile hervorheben | `number`, `relativenumber`, `cursorline` |
| Zeilenumbruch, Unsichtbare Zeichen | `wrap`, `list` |
| Einrückung, Tabulator als Leerzeichen | `tabstop` und `shiftwidth`, `expandtab` |
| Gross-/Kleinschreibung ignorieren, Smart Case, Treffer hervorheben | `ignorecase`, `smartcase`, `hlsearch` |
| Rechtschreibung | `spell` und `spelllang` |
| System-Zwischenablage verwenden | `clipboard=unnamedplus`, wenn dieses Vim die Zwischenablage nutzen kann |
| Editor | Vim oder Neovim: welcher von beiden von VimFrame gestartet wird. Gilt nach einem Neustart |
| Pfad zum Editor | Das Programm, das VimFrame startet (Vim oder Neovim, je nach Wahl oben), geprüft mit `--version`; leer heisst, dass VimFrame es selbst sucht. Jeder Editor hat seinen eigenen Pfad. Gilt nach einem Neustart |

### Explorer und Tabs

- Der schmale Streifen am linken Rand verbirgt (`<`) und zeigt (`>`) den
  Explorer.
- Ziehe die Trennlinie, um die Breite des Explorers zu ändern. Ein Doppelklick
  darauf setzt die Breite zurück.
- `.git` sowie Swap-, Backup- und Undo-Dateien sind verborgen.
- Der Baum aktualisiert sich selbst, wenn Vim eine Datei speichert oder einen
  Shell-Befehl ausführt (`:!...`) und wenn das Fenster den Fokus wieder bekommt,
  sodass Änderungen von Git, von einem Build oder vom Dateimanager erscheinen.
  Nur geänderte Ordner werden neu gezeichnet. **Ansicht → Aktualisieren** tut es
  jederzeit.
- Ein Rechtsklick im Explorer öffnet ein Menü für das, was du angeklickt hast.
  Bei einer Datei: **Öffnen**, **Schliessen** (wenn sie offen ist), **Im Browser
  öffnen**, **Als HTML anzeigen**, **Leseansicht**, **Umbenennen
  …**, **Löschen**, **Pfad kopieren**, **Relativen Pfad kopieren** und **Im
  Explorer zeigen** (unter macOS **Im Finder zeigen**, unter Linux **Enthaltenden
  Ordner öffnen**). Bei einem Ordner: **Neue Datei …** und **Neuer Ordner …**
  (innerhalb dieses Ordners angelegt, eine neue Datei wird in Vim geöffnet),
  **Umbenennen …**, **Löschen** und dieselben Einträge zum Kopieren und Zeigen. Auf
  dem leeren Teil: **Neue Datei …**, **Neuer Ordner …** und **Aktualisieren**. Das
  Menü des Webviews öffnet sich dort nie.
- **Umbenennen** und **Löschen** sind grau, solange Vim die Datei geöffnet hat (bei
  einem Ordner: solange eine Datei darin geöffnet ist), weil Vim nicht wüsste,
  dass sie verschoben wurde oder verschwunden ist. **Löschen** verschiebt den
  Eintrag nach einer Rückfrage in den Papierkorb des Systems (Papierkorb unter
  Windows, Papierkorb unter macOS über den Finder, unter Linux `gio trash` oder
  `trash-put`). Klappt der Papierkorb nicht, zeigt VimFrame den Fehler und fragt,
  ob endgültig gelöscht werden soll. Als Snap oder Flatpak, oder ohne ein solches
  Werkzeug, sagt es, dass es keinen Papierkorb gibt, und fragt nach dem
  endgültigen Löschen. Nie wird etwas endgültig gelöscht, ohne dass gefragt wird.
- Die Tabs zeigen die Dateien, die in Vim offen sind (Puffer, nicht die Tab-Seiten
  von Vim). Ein Klick auf einen Tab zeigt die Datei. `×` oder die mittlere
  Maustaste schliesst sie, `●` heisst ungespeichert. Ohne `set hidden` fragt Vim
  beim Wechseln wie üblich.
- Ein Rechtsklick auf einen Tab öffnet ein kleines Menü mit **Andere
  schliessen**: Es zeigt diese Datei und schliesst alle anderen. Vim fragt nach
  ungespeicherten Änderungen wie üblich. Der Eintrag ist grau, wenn nur eine Datei
  offen ist.

### Letzte Sitzung

Wenn du VimFrame schliesst, merkt es sich:

- den geöffneten Ordner
- die offenen Dateien in der Reihenfolge ihrer Tabs und die aktive Datei
- die Cursorposition in jeder Datei
- Grösse und Position des Fensters, auch wenn es maximiert ist
- ob Explorer und Statusleiste sichtbar sind

Der nächste Start stellt all das wieder her.

- Startest du VimFrame mit Dateien (`vimframe.exe datei.txt`), werden nur diese
  geöffnet. Der gemerkte Ordner und die Tabs bleiben, wie sie waren, es sei denn,
  du öffnest in diesem Fenster einen Ordner.
- Dateien, die es nicht mehr gibt, werden übersprungen.
- Ungespeicherter Text wird nicht behalten. VimFrame fragt beim Schliessen, wie
  bisher.
- Bei mehreren VimFrame-Fenstern gilt das zuletzt geschlossene.
- Geteilte Fenster in Vim, aufgeklappte Unterordner und die Leseansicht werden
  nicht wiederhergestellt.

Das steht in `session.json`, neben `settings.json` (siehe
[Wo die Einstellungen gespeichert sind](#wo-die-einstellungen-gespeichert-sind)).
Lösche die Datei, um leer zu beginnen.

### Zeilennummern und Cursor

- Die Kontrollkästchen zeigen, was Vim mit der aktiven Datei tut. `:set` funktioniert
  wie immer.
- VimFrame merkt sich deine Wahl in `settings.json`, deine vimrc bleibt
  unverändert. Die Wahl gilt für alle Dateien, nicht für Hilfefenster.
- **Je nach Modus** zeigt einen Block im Normalmodus, einen Balken im
  Einfügemodus und einen Unterstrich im Ersetzmodus.
- Bei **Je nach Modus**, **Block**, **Balken** oder **Unterstrich** werden
  Cursorformen aus deiner vimrc (`t_SI`, `t_EI`) ignoriert.

### Farbschemas

- Die Einstellung **Farbschema** listet die Schemas, die dein Vim kennt, hell und
  dunkel getrennt. Schemas mit einer hellen und einer dunklen Variante erscheinen
  in beiden Gruppen. Um sie zu sortieren, läuft kurz ein zweites, unsichtbares
  Vim.
- Das Schema `default` hat ein helles und ein dunkles Aussehen, wie in gvim:
  schwarz auf weiss oder weiss auf schwarz. (Die eigene Datei von Vim setzt
  `'background'` zurück, deshalb lädt VimFrame sie selbst.) Dasselbe gilt für jedes
  Schema, das keine Farben für `Normal` setzt. Bei Neovim ist `default` ein
  anderes Schema: Es ist das eigene von Neovim, und das Schema, das wie das
  `default` von Vim aussieht, heisst dort `vim`.
- VimFrame merkt sich deine Wahl in `settings.json`. Sie hat dann Vorrang vor dem
  Schema aus deiner vimrc. **Farben wie in der vimrc** macht das rückgängig.
- Titelleiste, Explorer, Tabs, Statusleiste und Menüs nehmen ihre Farben aus dem
  Schema (Flächen als Stufen von seinem Hintergrund zu seiner Textfarbe hin, der
  Akzent aus dem Schema, Text aufgehellt oder abgedunkelt, bis er lesbar ist). Der
  aktive Tab und die Leseansicht haben genau den Hintergrund von Vim. Ohne
  `termguicolors` behält der Rahmen feste helle und dunkle Farben.
- VimFrame startet Vim mit `termguicolors`. Um das auszuschalten, schreibe
  `set notermguicolors` in deine vimrc.
- Mit **Kontrast anpassen** hat der Cursor die Textfarbe des Schemas. Die Farbe
  der Cursorzeile wird geändert, wenn sie schwer zu sehen oder zu stark ist. Das
  braucht `termguicolors`; ohne Häkchen ist der Cursor weiss und die Cursorzeile
  wie im Schema.
- Mit **Attribute wie in gvim** sieht jedes Farbschema aus wie in gvim. Manche
  Schemas, darunter `default`, setzen Attribute wie fette Tag-Namen und Attribute
  in HTML nur für die GUI, und ein Terminal mit `termguicolors` nimmt Attribute
  nur aus `cterm=`. VimFrame kopiert die GUI-Attribute dorthin. Deine vimrc und die
  Dateien der Schemas bleiben unverändert; ohne Häkchen bekommst du das schlichte
  Terminal-Aussehen von Vim.
- Unter **Cursor** kannst du dem Cursor eine eigene Farbe geben: rot, orange,
  gelb, grün, blau oder violett. Das Zeichen unter dem Cursor hat eine
  kontrastierende Farbe. Violett ist bei hellen Schemas dunkel und bei dunklen
  hell. Gelb ist bei hellen Schemas schwer zu sehen. **Standardfarbe** geht
  zurück.

### Leseansicht

**Ansicht → Leseansicht** (auch im Rechtsklickmenü des Editors und des Explorers)
zeigt eine Markdown-, HTML-, SVG-, Bild- oder Binärdatei formatiert, anstelle von
Vim, auch mit Änderungen, die noch nicht gespeichert sind. Das ist nur zum Lesen;
bearbeitet wird in Vim.

- Zurück zu Vim: `Esc`, oder nochmals **Ansicht → Leseansicht**.
- Markdown: Doppelklick auf einen Absatz, eine Überschrift oder einen anderen
  Block bringt zurück zu Vim, mit dem Cursor dort.
- Rolle mit der Maus, den Pfeiltasten, `Bild↑`, `Bild↓`, `Pos1` und `Ende`. Wähle
  Text aus und kopiere ihn mit `Ctrl+C` (`Cmd+C`).
- Solange die Leseansicht zu sehen ist, geht keine Taste an Vim.
- Jeder Tab behält seine Ansicht.
- Hat Vim eine Frage, etwa nach ungespeicherten Änderungen, macht die Leseansicht
  ihr Platz und kehrt zurück, sobald du geantwortet hast. Sie macht auch einer
  Fehlermeldung eines Menübefehls Platz.
- Links lassen sich nicht anklicken. Dateien über etwa 1 MB werden nicht gezeigt.

In einer **Markdown**-Datei wird HTML als Text gezeigt, und Bilder werden noch
nicht gezeigt.

Eine **Bild**-Datei (PNG, JPEG, GIF, WebP, BMP, ICO, AVIF) wird gezeigt, sobald du
sie öffnest, ins Fenster eingepasst, mit ihrer Grösse in Pixeln. `Esc` oder **Ansicht →
Leseansicht** führt zu Vim. Das Bild wird aus der Datei gelesen, bis zu 20 MB.
Eine **SVG**-Datei ist Text und öffnet sich in Vim; **Ansicht → Leseansicht** zeigt die
Zeichnung. Nur zum Ansehen: **Speichern unter** schreibt, was Vim gelesen hat, und
das kann vom ursprünglichen Bild abweichen.

Eine andere **Binärdatei** (eine mit NUL-Bytes) wird als Hex und ASCII gezeigt,
sobald du sie öffnest. Das ist die gespeicherte Datei, in Abschnitten zu 64 KB mit
Knöpfen, um zwischen ihnen zu wechseln. `Esc` oder **Ansicht → Leseansicht** führt zu Vim, wo du
Bytes mit `:e ++bin`, dann `:%!xxd`, und `:%!xxd -r` vor dem Schreiben bearbeiten
kannst. Dateien, die Vim selbst als Text zeigt, etwa die Liste eines ZIP-Archivs,
bleiben, wie sie sind.

**Ansicht → Hex-Anzeige** zeigt jede Datei so, zum Beispiel um versteckte Zeichen
zu finden. Bytes, die kein einfaches ASCII-Zeichen sind, sind farbig: Steuerzeichen
rot, Bytes ab `80` (Umlaute, Byte-Order-Mark, geschütztes Leerzeichen, Leerzeichen
der Breite null) orange. Die Schrift ist die des Terminals. Eine Datei, die noch
nicht gespeichert ist, wird so gezeigt, wie sie auf der Platte liegt, mit einem
Hinweis.

Eine **HTML**-Seite wird mit ihren Stylesheets, Bildern und Schriften gezeigt,
soweit diese im geöffneten Ordner oder im Ordner der Datei (und darunter) liegen.
Eine Adresse, die mit `/` beginnt, zählt vom geöffneten Ordner aus. Zur
Sicherheit:

- Es läuft kein Skript, und Formulare lassen sich nicht absenden.
- Aus dem Internet wird nichts geladen, eine Seite, die Stylesheets oder Schriften
  von dort benutzt, sieht also anders aus.
- Dateien über 5 MB bleiben weg.

### Vim-Hilfe

**Hilfe → Vim-Hilfe** öffnet die Hilfe deines Vim im Browser deines Systems:
dieselben Hilfedateien, die `:help` zeigt, als Webseiten mit Verweisen zwischen den
Themen.

- Das Eingabefeld oben funktioniert wie `:help`. Beim Tippen erscheinen
  Vorschläge, und Enter springt zum Thema.
- Unter **Einstellungen** (oben rechts) werden der Hintergrund (automatisch, hell
  oder dunkel), die Sprache der Seite (automatisch, Deutsch oder Englisch), die
  Sprache der Hilfetexte, die Schriftgrösse und der Zeilenabstand gewählt. Sie
  werden gespeichert. Bei der Seite folgt «automatisch» der Sprache des Browsers.
- Die **Schriftgrösse** ist **Automatisch** oder **Fest**. Automatisch misst die
  Schrift in deinem Browser und macht den Text so gross, dass eine Zeile mit 81
  Zeichen ins Fenster passt, zwischen 10 und 20 Pixel, sie folgt also der Breite
  des Fensters und dem Zoom der Seite. Bei Fest gilt immer die Grösse, die du
  eingibst (10 bis 28).
- Die Hilfe stammt aus dem Vim, das VimFrame startet, sie passt also zu dessen
  Version.
- **Sprache der Hilfe** erscheint, wenn dein Vim eine Übersetzung hat, zum
  Beispiel die deutsche Hilfe als Paket (`tags-de` in einem Ordner `doc` in
  `vimfiles` oder `~/.vim`). «Automatisch» macht, was `:help` macht, und folgt
  `'helplang'` in Vim. Du kannst auch Englisch oder die Übersetzung wählen. Ein
  Thema, das nicht übersetzt ist, bleibt englisch.
- `:help` in Vim bleibt, wie es ist.
- Der Server startet, wenn du die Hilfe zum ersten Mal öffnest, und endet mit
  VimFrame. Er lauscht nur auf `127.0.0.1`, meistens am Port 8467, damit
  Lesezeichen weiter funktionieren. Benutzt ein anderes Programm diesen Port,
  wird ein freier genommen.
- Er liest nur: die Hilfedateien von Vim und die Ordner `doc` aus seinem
  `runtimepath`, die eine Datei `tags-xx` haben. Er schreibt nur seine
  Einstellungen, `help.json`.

### Webserver

Ein kleiner Webserver für deine eigene Site, wie der bei einem Hoster. Das erste
**Datei → Im Browser öffnen** startet ihn, und die Meldung unten nennt seine
Adresse. Er endet mit VimFrame.

- Der Ordner ist der, den du in VimFrame geöffnet hast. Öffnest du einen anderen
  Ordner, zeigt ein laufender Webserver ihn sofort. Ist kein Ordner geöffnet, gibt
  es keinen Webserver, und **Im Browser öffnen** ist grau.
- Der Ordner selbst liegt unter `http://localhost:8080/`. Ist dieser Port besetzt,
  wird der nächste freie bis 8099 genommen; die Meldung unten sagt, welcher.
- Jeder Unterordner ist eine eigene Site: `shop/` im Ordner liegt unter
  `http://shop.localhost:8080/`. Für den Browser ist die Site die Wurzel, sodass
  Links wie `/css/style.css` so funktionieren, wie sie es beim Hoster tun werden.
- Ein Ordner bekommt seine `index.html` (oder `index.htm`). Nichts wird
  aufgelistet, eine fehlende Datei gibt 404.
- **Im Browser öffnen** zeigt die aktive Datei unter ihrer Adresse. Es ist grau,
  wenn die Datei nicht im geöffneten Ordner liegt, und der Name eines Unterordners
  darf nur Buchstaben, Ziffern, `.`, `_` und `-` enthalten. Textdateien jeder Art,
  etwa Quellcode und Logs, werden als reiner Text gezeigt; der Eintrag ist grau
  bei Binärdateien, die der Browser nur herunterladen würde (Bilder und PDF gehen).
- Eine Markdown-Datei wird als Seite gezeigt, mit ihren lokalen Bildern. HTML im
  Text (zum Beispiel `<p align="center"><img …></p>`) funktioniert, soweit es
  sicher ist: Ein Filter behält Text, Bilder, Links, Tabellen und `<details>` und
  entfernt Skripte, Ereignisattribute, Stile, Formulare und Frames. Hänge `?raw` an
  die Adresse, um den Text zu bekommen.
- Die Dateien werden von der Platte gelesen, ungespeicherte Änderungen erscheinen
  also nicht. Nichts wird zwischengespeichert, eine gespeicherte Änderung erscheint
  also nach einem Neuladen.

**Code drucken:** Datei > **Als HTML anzeigen** lässt Vim (oder Neovim) die aktive Datei in
HTML umwandeln, sodass die Seite die Farben und Zeilennummern hat, die du
siehst, und auch Änderungen, die noch nicht gespeichert sind. Die Seite öffnet sich
im Browser, wo du sie druckst oder als PDF speicherst. Es funktioniert für jede
Datei, und der Webordner wird nicht gebraucht. Lange Zeilen werden umgebrochen. Für
den Drucker ist der Text schwarz auf weiss; bei einem dunklen Farbschema bleiben
auch die Syntaxfarben weg, weil sie für einen dunklen Hintergrund gemacht sind (ein
helles Schema behält sie). Die Seite ist eine Kopie: Zeige sie nach einer Änderung
neu an. Die Seiten liegen in einem temporären Ordner, den VimFrame beim Beenden
entfernt, damit dein Projekt sauber bleibt.

Es ist ein Dateiserver: kein PHP, kein `.htaccess`, kein HTTPS. Dateien und Ordner,
deren Name mit einem Punkt beginnt (`.git`, `.env`), werden nie gesendet. Er
lauscht nur auf `127.0.0.1` und antwortet nur auf die Namen `localhost`,
`127.0.0.1` und `*.localhost`. Chrome, Edge und Firefox kennen `*.localhost`
selbst; andere Browser hängen vom System ab.

### Fenster

- VimFrame zeichnet seine eigene Titelleiste: Ziehe sie, um das Fenster zu
  verschieben, ein Doppelklick maximiert es.
- Um ein anderes Vim oder Neovim zu benutzen, wähle den **Editor** und gib seinen
  Pfad unter **Einstellungen → Einstellungen … → Vim → Pfad zum Editor** ein (oder
  setze die Umgebungsvariable `VIMFRAME_VIM`). Der Fenstertitel zeigt, welcher
  Editor benutzt wird.
- Auf manchen Linux-Desktops wird die Fensterposition womöglich nicht
  wiederhergestellt.

### Wo die Einstellungen gespeichert sind

| System | Ordner |
|---|---|
| Windows | `%AppData%\vimframe` |
| Linux | `~/.config/vimframe` |
| macOS | `~/Library/Application Support/vimframe` |

`settings.json` enthält die Wahl im Menü (Farben, Nummern, Cursor, Kontrast,
Maustasten, Sprache, Editor und sein Pfad), `session.json` den letzten Stand,
`recent.json` die Ordner für **Zuletzt geöffnet**, `help.json` die Einstellungen
der Hilfeseite.

## Bekannte Einschränkungen

- `Ctrl+Shift+6` kommt in Vim nicht an, benutze `Ctrl+6`.
- `Ctrl+Tab` kommt als `Tab` an.

## Wie es entstanden ist

Code und Bilder sind mit Hilfe künstlicher Intelligenz entstanden.
Ideen, Entscheidungen und Tests: der Entwickler.

## Lizenz

MIT, siehe [LICENSE](../LICENSE).

Die benutzten Bibliotheken haben ihre eigenen Lizenzen. Siehe
[Danksagung](#danksagung) und
[THIRD-PARTY-LICENSES.md](../THIRD-PARTY-LICENSES.md). Die Kopien in
`frontend/vendor/` kommen mit ihren Lizenztexten.
