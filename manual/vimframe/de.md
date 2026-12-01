# vimframe: Handbuch

Dieses Handbuch beschreibt, wie du mit vimframe arbeitest. Vim selbst erklärt
es nicht, dafür gibt es in Vim `:help`.

## Inhalt

- [Was vimframe ist](#was-vimframe-ist)
- [Der erste Start](#der-erste-start)
- [Vim hat Vorrang](#vim-hat-vorrang)
- [Das Fenster](#das-fenster)
- [Dateien und Ordner](#dateien-und-ordner)
- [Markdown-Vorschau](#markdown-vorschau)
- [Leseansicht](#leseansicht)
- [Farbschemas und Sprache](#farbschemas-und-sprache)
- [Was beim nächsten Start wiederkommt](#was-beim-nächsten-start-wiederkommt)
- [Einstellungen](#einstellungen)
- [Wenn etwas nicht geht](#wenn-etwas-nicht-geht)

## Was vimframe ist

vimframe zeigt dein installiertes Vim in einem eigenen Fenster und ergänzt, was
rundherum nützlich ist: einen Dateibaum, Tabs, ein Menü, eine Statusleiste und
für Markdown eine Vorschau und eine Leseansicht.

Im Fenster läuft ganz normales Vim, in der Konsolen-Version. Deine vimrc und
deine Plugins gelten wie gewohnt, vimframe ändert sie nicht. Alles, was du in
Vim kannst, kannst du auch hier.

vimframe läuft unter Windows, Linux und macOS. Am meisten wird es unter Windows
benutzt, Linux und macOS sind weniger getestet.

## Der erste Start

Starte vimframe wie jedes Programm. Aus einem Terminal kannst du auch Dateien
mitgeben:

```
vimframe.exe notizen.md        (Windows)
./vimframe notizen.md          (Linux, macOS)
```

Alles, was du hinter dem Programmnamen schreibst, bekommt Vim.

Beim ersten Start ist noch kein Ordner offen. So öffnest du einen:

- **Datei → Ordner öffnen …**, oder
- ein Klick auf den Hinweis links im Explorer.

Danach siehst du links die Dateien. Ein Klick öffnet eine Datei in Vim.

Die Sprache ist Deutsch, wenn dein System auf Deutsch eingestellt ist, sonst
Englisch. Ändern kannst du sie unter **Ansicht → Sprache**.

## Vim hat Vorrang

### Tasten

vimframe hat keine eigenen Tastenkürzel. Alle Tasten gehen an Vim, auch `Alt`
mit einem Buchstaben. Nach einem Klick auf den Explorer, einen Tab oder das
Menü bleibt oder kommt die Tastatur wieder zu Vim. Die einzige Ausnahme ist die
[Leseansicht](#leseansicht): solange sie zu sehen ist, geht keine Taste an Vim.

### Menü mit der Tastatur

Drücke `Alt` allein und lass die Taste wieder los. Dann wählst du:

| Taste | Wirkung |
|---|---|
| `D`, `A`, `H` | Menü **Datei**, **Ansicht** oder **Hilfe** |
| Pfeiltasten | im Menü bewegen |
| `Enter` | Eintrag wählen |
| `Esc` | eine Ebene zurück, am Ende Menü verlassen |

In der englischen Oberfläche sind die Buchstaben `F`, `V` und `H`.

### Maus

vimframe schaltet die Maus in Vim ein (`mouse=a`): klicken setzt den Cursor,
ziehen markiert, das Rad rollt. Dies geschieht vor deiner vimrc, sie hat also
das letzte Wort. Willst du die Maus nicht, schreib `set mouse=` in deine vimrc.

## Das Fenster

Von oben nach unten: Titelleiste, darunter links der Explorer und rechts die
Tabs mit Vim, ganz unten die Statusleiste.

### Titelleiste

Links das Menü, in der Mitte der Titel, rechts die Knöpfe zum Minimieren,
Vergrössern und Schliessen. Der Titel zeigt die aktive Datei und welches Vim
läuft. Ziehen verschiebt das Fenster, ein Doppelklick vergrössert es.

### Explorer

Der Explorer zeigt den geöffneten Ordner als Baum. Die aktive Datei ist
markiert.

- Der schmale Streifen am linken Rand blendet ihn aus (`<`) und ein (`>`).
  Dasselbe macht **Ansicht → Explorer**.
- Die Trennlinie ziehen ändert die Breite, ein Doppelklick darauf setzt sie
  zurück.
- Ausgeblendet sind der Ordner `.git` sowie Swap-, Sicherungs- und
  Undo-Dateien.
- Hat sich im Ordner etwas geändert, lädt **Ansicht → Aktualisieren** den Baum
  neu. Nach **Speichern unter …** geschieht das von selbst.

### Tabs

Die Tabs zeigen die in Vim offenen Dateien. Es sind die **Buffer** von Vim,
nicht Vims Tab-Seiten. Auch Dateien, die du mit `:e` öffnest, erscheinen hier.

| Aktion | Wirkung |
|---|---|
| Klick auf den Tab | Datei zeigen |
| Klick auf `×` oder mittlere Maustaste | Datei schliessen |
| Klick auf das Seitenzeichen (nur Markdown) | [Leseansicht](#leseansicht) ein und aus |
| `●` im Tab | nicht gespeichert |

Haben zwei Dateien denselben Namen, steht der Ordner dabei.

### Statusleiste

Sie zeigt Zeile und Spalte, die Zeichencodierung, das Zeilenende (LF, CRLF oder
CR) und den Dateityp. Unter **Ansicht → Statusleiste** blendest du sie aus.

## Dateien und Ordner

### Menü Datei

| Eintrag | Wirkung |
|---|---|
| Neue Datei | öffnet eine leere Datei, noch ohne Namen |
| Datei öffnen … | öffnet eine Datei, auch ausserhalb des Ordners |
| Ordner öffnen … | zeigt den Ordner im Baum, Vim wechselt dorthin |
| Speichern | speichert die aktive Datei; ohne Namen wird danach gefragt |
| Speichern unter … | speichert unter einem neuen Namen |
| Datei schliessen | wie `×` am Tab |
| Beenden | beendet vimframe |

Die Befehle führt Vim aus. Du kannst darum jederzeit auch `:w`, `:e` oder `:bd`
verwenden.

### Rückfragen

Gibt es nicht gespeicherte Änderungen oder eine Swap-Datei, fragt Vim wie
gewohnt. Die Frage erscheint im Vim-Bereich, beantworte sie dort mit der
Tastatur.

Ist eine Datei schon in einem geteilten Fenster sichtbar, springt vimframe
dorthin, statt sie neu zu laden.

### Ordner wechseln

Wechselst du von einem Ordner in einen anderen, werden zuerst alle offenen
Dateien geschlossen, und die Vorschau verliert ihre Tabs. Bei Änderungen fragt
Vim. Brichst du dort ab, bleibst du im alten Ordner. Dateien, die du schon
beantwortet hast, sind dann geschlossen.

### Beenden

Du beendest vimframe mit dem `×` oben rechts, mit **Datei → Beenden** oder in
Vim selbst, zum Beispiel mit `:qa`. Bei Änderungen fragt Vim. Brichst du ab,
bleibt alles offen.

## Markdown-Vorschau

Die Vorschau zeigt eine Markdown-Datei formatiert, während du in Vim schreibst.

### Öffnen und Platz wählen

- **Ansicht → Markdown-Vorschau** öffnet und schliesst sie. Öffnen geht nur,
  wenn die aktive Datei eine Markdown-Datei ist.
- **Ansicht → Position der Vorschau**: **Rechts**, **Unter dem Editor** oder
  **Eigenes Fenster**.
- Rechts und unten ziehst du die Trennlinie, um die Grösse zu ändern. Ein
  Doppelklick teilt wieder halb und halb.

Das eigene Fenster öffnet sich vorne. Schieb es dorthin, wo du es haben willst,
und klick dann in vimframe, um weiterzuschreiben.

### Tabs der Vorschau

Jede Markdown-Datei, zu der du in Vim wechselst, bekommt einen Tab in der
Vorschau. Die Vorschau bleibt bei der Datei, die sie gerade zeigt. Willst du
eine andere sehen, klick auf ihren Tab; in Vim ändert sich dabei nichts. Ein
Tab bleibt, bis du ihn dort schliesst, auch wenn die Datei in Vim schon zu ist.

Ist die gezeigte Datei auch in Vim aktiv, aktualisiert sich die Vorschau beim
Tippen und folgt der Cursorzeile.

### Text kopieren

Markiere den Text in der Vorschau und kopiere ihn mit `Ctrl+C` (macOS: `Cmd+C`).
Danach ist die Tastatur wieder bei Vim.

### Was sie nicht zeigt

- HTML in der Datei erscheint als Text.
- Links kann man nicht anklicken.
- Bilder werden nicht angezeigt.
- Sehr grosse Dateien (ab etwa 1 MB) zeigt sie nicht an.

## Leseansicht

Die Leseansicht zeigt eine Markdown-Datei formatiert, und zwar dort, wo sonst
Vim ist. Sie ist nur zum Lesen, geschrieben wird in Vim.

### Ein und aus

Der Tab einer Markdown-Datei hat hinter dem Namen ein kleines Seitenzeichen.
Ein Klick darauf zeigt die Leseansicht. Zurück zu Vim kommst du mit:

- `Esc`,
- noch einem Klick auf das Zeichen, oder
- einem Doppelklick auf einen Absatz, eine Überschrift oder einen anderen
  Block. Vim steht dann mit dem Cursor an dieser Stelle.

Jeder Tab merkt sich seine Ansicht. Beim nächsten Start beginnen alle wieder
mit Vim.

### Lesen und kopieren

Du rollst mit der Maus, den Pfeiltasten, `Bild auf`, `Bild ab`, `Pos1` und
`Ende`. Markierten Text kopierst du mit `Ctrl+C` (macOS: `Cmd+C`). Andere
Tasten bewirken nichts, an Vim geht keine.

### Wenn Vim etwas fragt

Fragt Vim etwas, zum Beispiel nach nicht gespeicherten Änderungen, macht die
Leseansicht Platz. Nach deiner Antwort ist sie wieder da. Meldet ein
Menübefehl einen Fehler, bleibst du bei Vim, damit du die Meldung siehst.

Für den Inhalt gilt dasselbe wie bei der Vorschau, siehe
[Was sie nicht zeigt](#was-sie-nicht-zeigt).

## Farbschemas und Sprache

### Farbschemas

- **Ansicht → Helle Farbschemas** und **Dunkle Farbschemas** zeigen die
  Schemas, die dein Vim kennt. Schemas mit heller und dunkler Variante stehen in
  beiden Listen.
- vimframe merkt sich deine Wahl. Sie gilt dann vor dem Schema aus der vimrc.
- **Farben wie in der vimrc** hebt die Wahl wieder auf.
- Titelleiste, Explorer, Tabs und Statusleiste richten sich nach dem
  Hintergrund von Vim und werden hell oder dunkel.

vimframe startet Vim mit `termguicolors`. Willst du das nicht, schreib
`set notermguicolors` in deine vimrc.

### Sprache

**Ansicht → Sprache** schaltet zwischen Deutsch und Englisch um. Die Wahl gilt
sofort und bleibt gespeichert. Die Meldungen und Fragen von Vim selbst folgen
der Sprache von Vim, nicht der von vimframe.

## Was beim nächsten Start wiederkommt

- der geöffnete Ordner
- die offenen Dateien in der Reihenfolge der Tabs (höchstens 100) und die aktive
  Datei
- die Cursorposition in jeder Datei
- Grösse und Platz des Fensters, auch maximiert
- ob Explorer und Statusleiste sichtbar sind
- ob die Vorschau offen ist, ihr Platz und ihre Grösse
- Grösse und Platz des eigenen Vorschaufensters

Nicht wiederhergestellt werden geteilte Fenster in Vim, aufgeklappte
Unterordner und die Tabs der Vorschau. Nicht gespeicherter Text wird nicht
aufbewahrt, darum fragt Vim beim Beenden.

Dabei gilt:

- Startest du vimframe mit Dateien (`vimframe.exe datei.txt`), werden nur diese
  geöffnet. Der gemerkte Ordner und die Tabs bleiben, wie sie waren, ausser du
  öffnest in diesem Fenster einen Ordner.
- Dateien, die es nicht mehr gibt, werden übersprungen.
- Bei mehreren Fenstern von vimframe gewinnt das zuletzt geschlossene.

## Einstellungen

### Wo sie gespeichert sind

| System | Ordner |
|---|---|
| Windows | `%AppData%\vimframe` |
| Linux | `~/.config/vimframe` |
| macOS | `~/Library/Application Support/vimframe` |

| Datei | Inhalt |
|---|---|
| `settings.json` | Farbschema und Sprache |
| `session.json` | der letzte Stand |

Willst du ganz leer starten, lösche `session.json`, während vimframe nicht
läuft.

### Welches Vim benutzt wird

vimframe sucht Vim in dieser Reihenfolge:

1. die Umgebungsvariable `VIMFRAME_VIM` (voller Pfad zu Vim)
2. nur Windows: `Program Files\Vim`, dann `Program Files (x86)\Vim`, jeweils die
   höchste Version
3. den Suchpfad (`PATH`)

Welches Vim läuft, steht im Fenstertitel. Für ein anderes Vim setzt du
`VIMFRAME_VIM` und startest vimframe neu.

### Verbindung zu Vim

vimframe und Vim sprechen über eine Verbindung, die deinen Rechner nicht
verlässt (`127.0.0.1`, mit einem einmaligen Schlüssel).

## Wenn etwas nicht geht

| Problem | Was tun |
|---|---|
| Vim wird nicht gefunden | Vim installieren oder `VIMFRAME_VIM` setzen |
| **Markdown-Vorschau** ist grau | Zuerst eine Markdown-Datei aktivieren |
| Die Maus stört | `set mouse=` in die vimrc |
| Die Farben sehen falsch aus | **Farben wie in der vimrc** wählen oder `set notermguicolors` |
| Der Baum zeigt eine neue Datei nicht | **Ansicht → Aktualisieren** |
| Vim endete mit einem Fehler | Das Fenster bleibt offen, damit du die Meldung lesen kannst. Schliess es danach. |

### Bekannte Einschränkungen

- `Ctrl+Shift+6` kommt nicht in Vim an, nimm `Ctrl+6`.
- `Ctrl+Tab` kommt als `Tab` an.
- Unter Linux mit Wayland wird beim eigenen Vorschaufenster nur die Grösse
  wiederhergestellt. Auf manchen Linux-Desktops kommt auch die Position des
  Hauptfensters nicht zurück.
