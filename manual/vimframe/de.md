# VimFrame: Handbuch

Dieses Handbuch beschreibt die Arbeit mit VimFrame. Vim selbst wird darin nicht
erklärt, dafür gibt es in Vim `:help`.

## Inhalt

- [Was VimFrame ist](#was-vimframe-ist)
- [Der erste Start](#der-erste-start)
- [Vim hat Vorrang](#vim-hat-vorrang)
- [Das Fenster](#das-fenster)
- [Dateien und Ordner](#dateien-und-ordner)
- [Leseansicht](#leseansicht)
- [Vim-Hilfe im Browser](#vim-hilfe-im-browser)
- [Webserver](#webserver)
- [Bearbeiten in Vim](#bearbeiten-in-vim)
- [Die Einstellungsseite](#die-einstellungsseite)
- [Farbschemas und Sprache](#farbschemas-und-sprache)
- [Was beim nächsten Start wiederkommt](#was-beim-nächsten-start-wiederkommt)
- [Einstellungen](#einstellungen)
- [Wenn etwas nicht geht](#wenn-etwas-nicht-geht)

## Was VimFrame ist

VimFrame zeigt das installierte Vim oder Neovim in einem eigenen Fenster und ergänzt, was
rundherum nützlich ist: einen Dateibaum, Tabs, ein Menü, eine Statusleiste und
eine Leseansicht für Markdown, HTML, Bilder und Binärdateien. Dazu kommen ein
Webserver für eigene Seiten und ein Weg, Code zu drucken.

Im Fenster läuft ganz normales Vim oder Neovim, in der Konsolen-Version. Die
vimrc (oder init.lua) und die Plugins gelten wie gewohnt, VimFrame ändert sie nicht. Alles, was in Vim möglich
ist, ist auch hier möglich.

VimFrame läuft unter Windows, Linux und macOS. Am meisten wird es unter Windows
benutzt, Linux und macOS sind weniger getestet.

## Der erste Start

VimFrame wird wie jedes Programm gestartet. Aus einem Terminal können auch
Dateien mitgegeben werden:

```
vimframe.exe notizen.md        (Windows)
./vimframe notizen.md          (Linux, macOS)
```

Alles, was hinter dem Programmnamen steht, bekommt Vim.

Beim ersten Start ist noch kein Ordner offen. Geöffnet wird er so:

- **Datei → Ordner öffnen …**, oder
- ein Klick auf den Hinweis links im Explorer.

Danach sind links die Dateien zu sehen. Ein Klick öffnet eine Datei in Vim.

Die Sprache ist Deutsch, wenn das System auf Deutsch eingestellt ist, sonst
Englisch. Geändert wird sie unter **Einstellungen → Sprache**.

## Vim hat Vorrang

### Tasten

VimFrame hat keine eigenen Tastenkürzel. Alle Tasten gehen an Vim, auch `Alt`
mit einem Buchstaben. Nach einem Klick auf den Explorer, einen Tab oder das
Menü bleibt die Tastatur bei Vim oder kommt wieder zu ihm. Die einzige Ausnahme
ist die [Leseansicht](#leseansicht): Solange sie zu sehen ist, geht keine Taste
an Vim.

### Menü mit der Tastatur

`Alt` allein drücken und wieder loslassen. Dann wird gewählt:

| Taste | Wirkung |
|---|---|
| `D`, `B`, `A`, `E`, `H` | Menü **Datei**, **Bearbeiten**, **Ansicht**, **Einstellungen** oder **Hilfe** |
| Pfeiltasten | im Menü bewegen |
| `Enter` | Eintrag wählen |
| `Esc` | eine Ebene zurück, am Ende Menü verlassen |

In der englischen Oberfläche sind die Buchstaben `F`, `E`, `V`, `S` und `H`.

### Vim-Befehle im Menü

Rechts neben vielen Einträgen steht grau der Vim-Befehl, der dasselbe bewirkt,
zum Beispiel `:w` bei **Speichern** oder `:set number` bei **Zeilennummern**.
So werden die Befehle beim Benutzen gelernt. Es ist nur ein Hinweis: Einträge,
die es nur in VimFrame gibt, wie **Ordner öffnen**, haben keinen.

### Maus

VimFrame schaltet die Maus in Vim ein (`mouse=a`): Klicken setzt den Cursor,
Ziehen markiert, das Rad rollt. Das geschieht vor der vimrc, sie hat also das
letzte Wort. Soll die Maus nicht benutzt werden, gehört `set mouse=` in die
vimrc.

Auch `Umschalt` mit der linken Taste gehört Vim und nicht dem Fenster: Ziehen
mit `Umschalt` markiert genau wie Ziehen ohne, und ein Klick mit `Umschalt`
markiert vom Cursor bis zur Klickstelle (Vims Weg, eine Auswahl zu erweitern; es
braucht das unten beschriebene Mausmodell, das von Anfang an gilt). Es
funktioniert auf Windows, macOS und Linux gleich. Ein weiterer Klick mit
`Umschalt` verschiebt das Ende der Auswahl.

Die Maus verhält sich wie in Neovim (Einstellung **Maus wie in Neovim**, von Anfang an eingeschaltet). VimFrame setzt dazu `mousemodel=popup_setpos`:
Ein Rechtsklick setzt den Cursor an die Klickstelle und öffnet dort ein kleines
Menü des Fensters mit Ausschneiden, Kopieren, Einfügen, Löschen und Alles
markieren. Die Einträge sind die des Menüs **Bearbeiten**. Ausschneiden,
Kopieren und Löschen sind grau, solange nichts markiert ist; ein Klick in eine
Markierung erhält sie, ein Klick daneben beendet sie. Darunter stehen **Im
Browser öffnen** und **Als HTML anzeigen** aus dem Menü **Datei** und
**Leseansicht** aus dem Menü **Ansicht**: Sie zeigen die Datei auf andere Art und
sind grau, wenn das für die Datei nicht geht. Die mittlere Taste fügt
ein. Kopieren und Einfügen nutzen die Zwischenablage des Systems, wenn Vim sie
erreicht, sonst das eigene Register von Vim. Das Menü hat die Sprache von
VimFrame. Die vimrc hat auch hier das letzte Wort, zum Beispiel
`set mousemodel=extend`, wenn die rechte Taste die Auswahl erweitern soll, oder
ein eigenes Menü `PopUp`, das Vim dann selbst zeigt. Neovim zeigt dasselbe Menü
des Fensters anstelle seines eigenen Menüs (auch eines eigenen aus der
init.lua); die Einstellung **Menü der rechten Maustaste** bringt das eigene Menü
von Neovim nach einem Neustart zurück. Auf einem Tab schliesst die mittlere Taste die Datei weiterhin.

Ist **Maus wie in Neovim** ausgeschaltet, gilt das eigene Mausmodell von Vim
(`popup` unter Windows, sonst `extend`), und die rechte Taste hat kein Menü.

Mit der Einstellung **Mittlere und rechte Maustaste sperren** (siehe
[Die Einstellungsseite](#die-einstellungsseite)) lassen sich diese zwei
Tasten von Vim fernhalten. Die Einstellung ist von Anfang an ausgeschaltet.
VimFrame merkt sich die Wahl.

## Das Fenster

Von oben nach unten: Titelleiste, darunter links der Explorer und rechts die
Tabs mit Vim, ganz unten die Statusleiste.

### Titelleiste

Links das Menü, in der Mitte der Titel, rechts die Knöpfe zum Minimieren,
Vergrössern und Schliessen. Der Titel zeigt die aktive Datei und welches Vim
läuft. Ziehen verschiebt das Fenster, ein Doppelklick vergrössert es.

Unter macOS sind die drei Knöpfe die runden links, wie bei einem Mac: Rot
schliesst, Gelb minimiert, Grün vergrössert. Die Symbole erscheinen, wenn die Maus
darüber steht, und bei einem inaktiven Fenster sind sie grau. Das Menü rückt nach
rechts, damit sie Platz haben.

### Explorer

Der Explorer zeigt den geöffneten Ordner als Baum. Die aktive Datei ist
markiert.

- Der schmale Streifen am linken Rand blendet ihn aus (`<`) und ein (`>`).
  Dasselbe bewirkt **Ansicht → Explorer**.
- Ein Ziehen der Trennlinie ändert die Breite, ein Doppelklick darauf setzt sie
  zurück.
- Ausgeblendet sind der Ordner `.git` sowie Swap-, Sicherungs- und
  Undo-Dateien.
- Der Baum aktualisiert sich selbst: wenn Vim eine Datei speichert oder einen
  Shell-Befehl (`:!…`) ausführt und wenn das Fenster von VimFrame den Fokus
  wieder bekommt, zum Beispiel nach einem Wechsel zu Git Bash oder zum Explorer.
  Neu gezeichnet wird nur, was sich geändert hat; aufgeklappte Ordner und
  Auswahl bleiben. Ein Programm, das im Hintergrund Dateien anlegt, während
  VimFrame den Fokus hat, zeigt sich erst dann. **Ansicht → Aktualisieren**
  lädt den Baum jederzeit neu.

Ein Rechtsklick im Explorer öffnet ein Menü zu dem, worauf geklickt wurde.
Das Menü des Webfensters erscheint dort nie.

| Geklickt auf | Einträge |
|---|---|
| Datei | **Öffnen**; **Schliessen**, wenn die Datei offen ist; **Im Browser öffnen**, **Als HTML anzeigen** und **Leseansicht** (wie im Rechtsklickmenü des Editors; eine Datei, die noch nicht offen ist, wird dafür zuerst geöffnet; **Leseansicht** gibt es für Markdown, HTML, SVG und Bilder); **Umbenennen …**; **Löschen**; **Pfad kopieren** (vollständig, in der Schreibweise des Systems); **Relativen Pfad kopieren** (vom geöffneten Ordner aus); **Im Explorer zeigen** (unter macOS **Im Finder zeigen**, unter Linux **Enthaltenden Ordner öffnen**) |
| Ordner | **Neue Datei …** und **Neuer Ordner …** (im angeklickten Ordner angelegt; eine neue Datei wird gleich in Vim geöffnet und ist leer, vorhandene Dateien werden nie überschrieben); dazu **Umbenennen …**, **Löschen** und die drei Einträge zum Pfad und zum Dateimanager |
| leere Fläche, Ordnername | **Neue Datei …**, **Neuer Ordner …** im geöffneten Ordner und **Aktualisieren** |

Der Name wird in einem kleinen Fenster eingegeben. Namen mit `/` oder `\`, `.`
und `..` sowie schon vorhandene Namen werden abgewiesen; die Meldung bleibt im
Fenster, der Name lässt sich verbessern. Unter Linux öffnet das Menü den
Ordner, in dem die Datei liegt, ohne die Datei zu markieren.

**Umbenennen** und **Löschen** sind grau, solange Vim die Datei geöffnet hat
(bei einem Ordner: solange eine Datei darin offen ist). Vim würde sonst nicht
merken, dass sie verschoben wurde oder fehlt. Beim Umbenennen ist der Name ohne
Endung vorgewählt; der Eintrag bleibt im selben Ordner.

**Löschen** fragt einmal und verschiebt den Eintrag dann in den Papierkorb des
Systems: unter Windows in den Papierkorb, unter macOS in den Papierkorb über den
Finder (beim ersten Mal fragt macOS, ob VimFrame den Finder steuern darf), unter
Linux mit `gio trash` oder `trash-put`. Klappt das nicht, zeigt VimFrame die
Fehlermeldung und fragt, ob stattdessen **endgültig** gelöscht werden soll. Als
Snap oder Flatpak und ohne eines dieser Werkzeuge gibt es keinen Papierkorb, den
VimFrame benutzen kann; dann sagt die Frage das und fragt nach dem endgültigen
Löschen. Ohne diese Frage wird nichts endgültig gelöscht. In der Frage hat
**Abbrechen** den Fokus, die Eingabetaste allein löscht also nichts.

### Tabs

Die Tabs zeigen die in Vim offenen Dateien. Es sind die **Buffer** von Vim,
nicht Vims Tab-Seiten. Auch Dateien, die mit `:e` geöffnet werden, erscheinen
hier.

| Aktion | Wirkung |
|---|---|
| Klick auf den Tab | Datei zeigen |
| Klick auf `×` oder mittlere Maustaste | Datei schliessen |
| Rechtsklick auf den Tab | Menü mit **Andere schliessen**: zeigt diese Datei und schliesst alle anderen; Vim fragt wie sonst bei ungespeicherten Änderungen; grau, wenn nur eine Datei offen ist |
| `●` im Tab | nicht gespeichert |

Haben zwei Dateien denselben Namen, steht der Ordner dabei.

### Statusleiste

Links zeigt sie den Modus von Vim, etwa Normal, `-- EINFÜGEN --` oder
`-- VISUELL --`, auch wenn `showmode` ausgeschaltet ist. Rechts stehen Zeile und
Spalte, die Zeichencodierung, das Zeilenende (LF, CRLF oder CR) und der
Dateityp. Unter **Ansicht → Statusleiste** wird sie ausgeblendet.

### Das Handbuch

**Hilfe → Handbuch** öffnet dieses Handbuch im Browser, in der Sprache des
Fensters. Es ist das Handbuch der installierten Version und braucht kein
Internet: Es kommt mit dem Programm, und VimFrame zeigt es über seinen kleinen
Webserver (siehe [Webserver](#webserver)). Der Server startet dafür, wenn er noch
nicht läuft, und es muss kein Ordner geöffnet sein.

### Die Website

**Hilfe → VimFrame im Web** öffnet die Website von VimFrame im Browser, in der
Sprache des Fensters.

### Welche Version läuft

**Hilfe → Über VimFrame** zeigt die Versionsnummer und, welcher Bau es ist:
Datum und Uhrzeit des Baus und den Commit, aus dem gebaut wurde, zum Beispiel
`0.5.0 · 2026-12-06 14:32 · b5c8e91+`. Ein `+` hinter dem Commit heisst: Dateien
wurden seit diesem Commit geändert. Das fügen die Bau-Skripte an
(`build-windows.sh`, `build-windows.ps1`, `build-linux.sh`, `build-macos.sh`). Ein einfaches
`go build` zeigt nur die Versionsnummer.

## Dateien und Ordner

### Menü Datei

| Eintrag | Wirkung |
|---|---|
| Neue Datei | öffnet eine leere Datei, noch ohne Namen |
| Neuer Ordner … | legt im geöffneten Ordner einen Ordner an; der Name wird in einem kleinen Fenster eingegeben. Namen mit `/` oder `\`, `.` und `..` sowie schon vorhandene Namen werden abgewiesen. Grau, solange kein Ordner offen ist |
| Datei öffnen … | öffnet eine Datei, auch ausserhalb des Ordners |
| Ordner öffnen … | zeigt den Ordner im Baum, Vim wechselt dorthin |
| Zuletzt geöffnet | die letzten 10 Ordner, der neuste zuoberst |
| Speichern | speichert die aktive Datei; ohne Namen wird danach gefragt |
| Speichern unter … | speichert unter einem neuen Namen |
| Datei schliessen | wie `×` am Tab |
| Ordner schliessen | schliesst alle Dateien und den Ordner |
| Im Browser öffnen | zeigt die aktive Datei im Browser, an ihrer Adresse auf dem Webserver ([siehe unten](#webserver)); grau, wenn die Datei nicht im geöffneten Ordner liegt, und bei Dateien, die der Browser nicht zeigen kann (Programme, Archive) |
| Als HTML anzeigen | Vim macht aus der aktiven Datei eine HTML-Seite mit ihren Farben, der Browser zeigt sie, zum Drucken oder als PDF ([siehe unten](#webserver)) |
| Beenden | beendet VimFrame |

Die Befehle führt Vim aus. Darum können jederzeit auch `:w`, `:e` oder `:bd`
verwendet werden.

### Rückfragen

Gibt es nicht gespeicherte Änderungen oder eine Swap-Datei, fragt Vim wie
gewohnt. Die Frage erscheint im Vim-Bereich und wird dort mit der Tastatur
beantwortet.

Ist eine Datei schon in einem geteilten Fenster sichtbar, springt VimFrame
dorthin, statt sie neu zu laden.

### Ordner wechseln

Beim Wechsel von einem Ordner in einen anderen werden zuerst alle offenen
Dateien geschlossen. Bei Änderungen fragt Vim. Wird dort abgebrochen, bleibt der
alte Ordner offen. Dateien, die schon beantwortet wurden, sind dann
geschlossen.

**Datei → Zuletzt geöffnet** wechselt genauso, ohne dass der Ordner gesucht
werden muss. Der offene Ordner steht nicht in der Liste, ebenso wenig ein
Ordner, der gerade nicht gefunden wird, zum Beispiel auf einem nicht
angeschlossenen Laufwerk. **Liste leeren** setzt die Liste zurück.

### Ordner schliessen

**Datei → Ordner schliessen** schliesst zuerst alle Dateien, mit denselben
Rückfragen wie beim Wechseln. Danach ist kein Ordner mehr offen, Vim befindet
sich im Benutzerverzeichnis, und auch beim nächsten Start wird kein Ordner
geöffnet.

### Beenden

VimFrame wird beendet mit dem `×` oben rechts, mit **Datei → Beenden** oder in
Vim selbst, zum Beispiel mit `:qa`. Bei Änderungen fragt Vim. Wird abgebrochen,
bleibt alles offen.

### Menü Bearbeiten

| Eintrag | Vim-Befehl | Wirkung |
|---|---|---|
| Rückgängig | `u` | macht die letzte Änderung rückgängig |
| Wiederherstellen | `Ctrl+R` | stellt sie wieder her |
| Ausschneiden | `"+x` | schneidet die Auswahl in die Zwischenablage aus |
| Kopieren | `"+y` | kopiert die Auswahl in die Zwischenablage |
| Einfügen | `"+p` | fügt die Zwischenablage ein, auch im Einfügemodus |
| Löschen | `x` | löscht die Auswahl, die Zwischenablage bleibt unberührt |
| Alles auswählen | `ggVG` | wählt die ganze Datei aus |

Die Einträge wirken im Modus, in dem Vim gerade ist, und entsprechen dem kleinen
Menü der rechten Maustaste. **Ausschneiden**, **Kopieren** und **Löschen**
brauchen eine Auswahl und sind ohne sie grau. Hat Vim keinen Zugriff auf die
Zwischenablage des Systems, dient das unbenannte Register.

In der [Leseansicht](#leseansicht) wirkt nur **Kopieren**, für dort markierten
Text. In einem Textfeld eines Dialogs wirken die Einträge auf den Text dort.

Im Fenster gibt es für diese Einträge keine Tasten, sie würden Vim Tasten
wegnehmen. Auf macOS tun `Cmd+Z`, `Cmd+Umschalt+Z`, `Cmd+X`, `Cmd+C`, `Cmd+V` und
`Cmd+A` dasselbe. Vim verwendet die Taste `Cmd` nicht, ihm wird also nichts
weggenommen. Die Menüleiste von macOS hat kein Menü Bearbeiten, nur Über,
Ausblenden und Beenden.

## Leseansicht

Die Leseansicht zeigt eine Markdown- oder HTML-Datei formatiert, und zwar dort,
wo sonst Vim ist, auch mit noch nicht gespeicherten Änderungen. Auch
[Bilder](#bilder) und [Binärdateien](#binärdateien) werden gezeigt. Sie dient
nur zum Lesen, geschrieben wird in Vim.

### Ein und aus

Bei einer Markdown-, HTML-, SVG-, Bild- oder Binärdatei zeigt **Ansicht →
Leseansicht** die Leseansicht (auch im Rechtsklickmenü des Editors und des
Explorers). Der Eintrag hat einen Haken, solange die Ansicht an ist, und ist bei
anderen Dateien grau. Zurück zu Vim führt:

- `Esc`,
- noch einmal **Ansicht → Leseansicht**, oder
- bei Markdown ein Doppelklick auf einen Absatz, eine Überschrift oder einen
  anderen Block. Vim steht dann mit dem Cursor an dieser Stelle.

Jeder Tab merkt sich seine Ansicht. Beim nächsten Start beginnen alle wieder
mit Vim, ausser den Bildern und Binärdateien.

### Lesen und kopieren

Gerollt wird mit der Maus, den Pfeiltasten, `Bild auf`, `Bild ab`, `Pos1` und
`Ende`. Markierter Text wird mit `Ctrl+C` (macOS: `Cmd+C`) kopiert. Andere
Tasten bewirken nichts, an Vim geht keine.

### Wenn Vim etwas fragt

Fragt Vim etwas, zum Beispiel nach nicht gespeicherten Änderungen, macht die
Leseansicht Platz. Nach der Antwort ist sie wieder da. Meldet ein Menübefehl
einen Fehler, bleibt Vim im Vordergrund, damit die Meldung zu sehen ist.

### Was sie nicht zeigt

- Links können nicht angeklickt werden.
- Sehr grosse Dateien (ab etwa 1 MB) werden nicht angezeigt.
- In Markdown erscheint HTML als Text, und Bilder werden nicht angezeigt. Beides
  zeigt der [Webserver](#webserver): Markdown kommt dort als fertige Seite mit
  Bildern und HTML.

### HTML-Seiten

Eine HTML-Seite erscheint mit ihren Stylesheets, Bildern und Schriften, soweit
diese im geöffneten Ordner oder im Ordner der Datei (und darunter) liegen. Eine
Adresse, die mit `/` beginnt, zählt vom geöffneten Ordner aus.

Zur Sicherheit gilt, weil eine Seite von irgendwoher stammen kann:

- Skripte laufen nicht, Formulare lassen sich nicht abschicken.
- Aus dem Internet wird nichts geladen. Eine Seite, die Stylesheets oder
  Schriften von dort holt, sieht darum anders aus.
- Dateien über 5 MB werden weggelassen.

### Bilder

Wird ein Bild geöffnet (PNG, JPEG, GIF, WebP, BMP, ICO, AVIF), erscheint sofort
das Bild statt Vim. Es wird ins Fenster eingepasst, aber nie vergrössert,
darunter steht die Grösse in Pixeln. Mit `Esc` oder **Ansicht → Leseansicht** geht es
zu Vim, und der Tab bleibt dort, bis die Ansicht wieder eingeschaltet wird.

Eine SVG-Datei ist Text und öffnet in Vim. **Ansicht → Leseansicht** zeigt die
Zeichnung, auch mit noch nicht gespeicherten Änderungen.

- Gezeigt wird die gespeicherte Datei, bis 20 MB.
- Es ist eine reine Ansicht. **Speichern unter** schreibt, was Vim gelesen hat,
  und das kann vom ursprünglichen Bild abweichen. Zum Kopieren eignet sich
  besser der Dateimanager.

### Binärdateien

Wird eine andere Binärdatei geöffnet, zum Beispiel ein Programm oder ein PDF,
erscheint sofort ihr Inhalt als Hex und ASCII:

```
00000000  25 50 44 46 2d 31 2e 37  0a 25 e2 e3 cf d3 0a 31  |%PDF-1.7.%.....1|
```

Links steht die Position in der Datei, in der Mitte stehen 16 Bytes, rechts
dieselben als Zeichen. Ein Punkt steht für ein Byte, das kein lesbares Zeichen
ist.

- Gezeigt wird die gespeicherte Datei in Abschnitten von 64 KB. Mit `«`, `‹`,
  `›` und `»` wird geblättert.
- Mit `Esc` oder **Ansicht → Leseansicht** geht es zu Vim.
- `Ctrl+A` markiert den gezeigten Abschnitt, `Ctrl+C` kopiert.
- Als binär gilt eine Datei, die in Vim Null-Bytes enthält. Texte in UTF-16
  bleiben darum Text. Bei ZIP-Archiven (auch `.docx`) zeigt Vim wie gewohnt die
  Liste der Dateien darin.

Mit **Ansicht → Hex-Anzeige** wird jede Datei so gezeigt, auch Text und
Quellcode. Das hilft, versteckte Zeichen zu finden, die Probleme machen. Bytes,
die kein gewöhnliches ASCII-Zeichen sind, sind farbig:

- **rot:** Steuerzeichen, zum Beispiel `0d` (Wagenrücklauf, CR) und `09`
  (Tabulator). Das normale Zeilenende `0a` bleibt ungefärbt.
- **orange:** Bytes ab `80`, also Umlaute und Sonderzeichen wie die Byte-Order-Mark
  `ef bb bf`, das geschützte Leerzeichen `c2 a0` und das Leerzeichen ohne Breite
  `e2 80 8b`.

Die Schrift ist die des Terminals. Gezeigt wird die gespeicherte Datei. Hat Vim
Änderungen, die noch nicht gespeichert sind, steht ein Hinweis dabei. Mit `Esc`
oder dem Menüeintrag geht es zurück zu Vim. Die Datei braucht einen Namen.

Bytes lassen sich in Vim ändern: `:e ++bin` liest die Datei unverändert ein,
`:%!xxd` wandelt sie in die Hex-Darstellung, `:%!xxd -r` wieder zurück, danach
wird gespeichert.

## Vim-Hilfe im Browser

**Hilfe → Vim-Hilfe** öffnet die Hilfe des benutzten Vim im Browser des Systems:
dieselben Hilfedateien wie bei `:help`, als Webseiten mit Verweisen zwischen
den Themen. `:help` in Vim bleibt unverändert.

- Das Eingabefeld oben funktioniert wie `:help`. Beim Tippen erscheinen
  Vorschläge, `Enter` springt zum Thema.
- Unter **Einstellungen** (oben rechts) werden der Hintergrund (automatisch,
  hell oder dunkel), die Sprache der Seite (automatisch, Deutsch oder English),
  die Sprache der Hilfetexte, die Schriftgrösse und der Zeilenabstand gewählt.
  Die Wahl wird gespeichert. Bei der Seite folgt «automatisch» der Sprache des
  Browsers.
- Die **Schriftgrösse** ist **Automatisch** oder **Fest**. Automatisch misst die
  Schrift im Browser und macht den Text so gross, dass eine Zeile mit 81 Zeichen
  ins Fenster passt, zwischen 10 und 20 Pixel. Sie folgt also der Fensterbreite
  und dem Zoom der Seite. Bei Fest gilt die eingegebene Grösse (10 bis 28) immer,
  in jeder Fensterbreite. Eine Mindestschriftgrösse, die im Browser
  eingestellt ist, hat immer Vorrang.
- Die Hilfe stammt aus dem Vim, das VimFrame startet, sie passt also zu dessen
  Version.
- **Sprache der Hilfe** gibt es nur, wenn das Vim eine Übersetzung hat, zum
  Beispiel die deutsche Hilfe als Paket (`tags-de` in einem Ordner `doc` in
  `vimfiles` oder `~/.vim`). «Automatisch» macht, was `:help` macht, und folgt
  `'helplang'` in Vim. Wählbar sind auch Englisch oder die Übersetzung. Ein
  Thema ohne Übersetzung bleibt englisch. Die Seiten der Übersetzung heissen
  zum Beispiel `usr_05.dex`.
- Die Hilfe liest nur: die Hilfedateien von Vim und die Ordner `doc` aus seinem
  Suchpfad (`runtimepath`), in denen eine Datei `tags-xx` liegt. Sie schreibt
  nur ihre Einstellungen in `help.json`.
- Der Server startet, wenn die Hilfe zum ersten Mal geöffnet wird, und endet mit
  VimFrame. Er hört nur auf `127.0.0.1`, meistens am Port 8467, damit
  Lesezeichen weiter gehen. Ist der Port besetzt, nimmt er einen freien.

## Webserver

Ein kleiner Webserver für eigene Seiten, wie beim Hoster. Das erste **Datei →
Im Browser öffnen** startet ihn, und die Meldung unten nennt seine Adresse. Mit
VimFrame hört er auf.

### Der Ordner

- Der Webserver zeigt den Ordner, der in VimFrame geöffnet ist. Wird ein anderer
  Ordner geöffnet, zeigt ein laufender Webserver sofort diesen. Ist kein Ordner
  geöffnet, gibt es keinen Webserver, und **Im Browser öffnen** ist grau.
- Die Dateien liegen dort: HTML, JS, CSS, Bilder und so weiter, auch in
  Unterordnern.

### Die Adressen

| Ordner | Adresse |
|---|---|
| `<Ordner>/` | `http://localhost:8080/` |
| `<Ordner>/shop/` | `http://shop.localhost:8080/` |
| `<Ordner>/shop/css/style.css` | `http://shop.localhost:8080/css/style.css` |

Jeder Unterordner ist eine Seite für sich. Für den Browser ist `shop` die
Wurzel, darum zeigt `/css/style.css` auf `<Ordner>/shop/css/style.css`, genau wie
später beim Hoster. Ist der Port 8080 besetzt, nimmt VimFrame den nächsten freien
bis 8099, die Meldung unten zeigt die Adresse.

- Ein Ordner zeigt seine `index.html` (oder `index.htm`). Es gibt keine
  Dateiliste, und was fehlt, gibt 404.
- **Im Browser öffnen** zeigt die aktive Datei an ihrer Adresse. Der Eintrag ist
  grau, wenn die Datei nicht im geöffneten Ordner liegt. Ein Ordnername
  darf nur Buchstaben, Ziffern, `.`, `_` und `-` enthalten, sonst passt er nicht
  in eine Adresse. Textdateien jeder Art, zum Beispiel Quellcode und Protokolle,
  erscheinen als einfacher Text. Der Eintrag ist grau bei Binärdateien, die der
  Browser nur herunterladen würde (Bilder und PDF gehen).
- Eine Markdown-Datei zeigt der Browser als fertige Seite, mit ihren Bildern, auch
  mit HTML darin, zum Beispiel `<p align="center"><img …></p>`. Ein Filter lässt
  Text, Bilder, Links, Tabellen und `<details>` durch und entfernt Skripte,
  Ereignis-Attribute, Stile, Formulare und Frames. Mit `?raw` am Ende der Adresse
  ist der Text zu bekommen.
- Der Server liest von der Platte: Nicht gespeicherte Änderungen sind nicht zu
  sehen. Er speichert nichts zwischen, eine gespeicherte Änderung ist nach dem
  Neuladen zu sehen.

### Code drucken

Datei → **Als HTML anzeigen** lässt Vim (oder Neovim) die aktive Datei in HTML umwandeln.
Die Seite hat die Farben und Zeilennummern, die in VimFrame zu sehen sind, und
auch Änderungen, die noch nicht gespeichert sind. Sie öffnet sich im Browser,
dort wird sie gedruckt oder als PDF gespeichert. Das geht für jede Datei, und
einen geöffneten Ordner braucht es dafür nicht. Lange Zeilen werden umgebrochen.

- Für den Drucker ist der Text schwarz auf weiss. Bei einem dunklen Farbschema
  entfallen auch die Farben der Syntax, weil sie für einen dunklen Hintergrund
  gemacht sind. Ein helles Schema behält sie.
- Die Seite ist eine Kopie. Nach einer Änderung wird sie neu angezeigt.
- Die Seiten liegen in einem temporären Ordner, den VimFrame beim Beenden
  entfernt. Das Projekt bleibt sauber.

### Was er nicht ist

Kein PHP, kein `.htaccess`, kein HTTPS. Dateien und Ordner, deren Name mit einem
Punkt beginnt (`.git`, `.env`), liefert er nie aus. Er hört nur auf `127.0.0.1`
und antwortet nur auf die Namen `localhost`, `127.0.0.1` und `*.localhost`.

Chrome, Edge und Firefox kennen `*.localhost` von sich aus. Bei anderen
Browsern hängt es vom System ab. Geht es nicht, hilft es, den Ordner der Seite
selbst in VimFrame zu öffnen, dann reicht `http://localhost:8080/`.

## Bearbeiten in Vim

Die wichtigsten Befehle zum Bearbeiten, nur zum Nachschlagen: VimFrame ändert
daran nichts, es sind die Befehle von Vim. Sie werden im Normal-Modus eingegeben.
Mit `Esc` geht es dorthin zurück.

### Befehl und Bewegung

Vim verbindet einen **Befehl** mit einer **Bewegung**. Es sind nur wenige Teile
zu lernen, die dann zusammengesetzt werden.

| Befehl | Wirkung |
|---|---|
| `d` | löschen |
| `y` | kopieren |
| `c` | ändern (löscht und wechselt in den Einfügen-Modus) |

| Bewegung | Bedeutung |
|---|---|
| `w` | bis zum nächsten Wort |
| `$` | bis zum Zeilenende |
| `iw` | das Wort, in dem der Cursor steht |
| `i"` | der Text in Anführungszeichen |
| `i(` | der Text in Klammern |
| `ap` | der Absatz mit der Leerzeile danach |

Beispiele: `dw` löscht ein Wort, `y$` kopiert bis zum Zeilenende, `ciw` ändert
das Wort, `ci"` ändert den Text in Anführungszeichen. Den Befehl zweimal, also
`dd`, `yy` oder `cc`, braucht es für die ganze Zeile. Eine Zahl davor
wiederholt: `3dd` löscht drei Zeilen.

### Einfügen und Rückgängig

| Taste | Wirkung |
|---|---|
| `p`, `P` | Kopiertes oder Gelöschtes nach oder vor dem Cursor einfügen |
| `x` | ein Zeichen löschen |
| `D` | bis zum Zeilenende löschen |
| `u` | rückgängig |
| `Ctrl+R` | wiederholen (nach `u`) |
| `.` | die letzte Änderung wiederholen |

Zum Tippen wird in den Einfügen-Modus gewechselt: `i` vor dem Cursor, `a` danach,
`o` eine neue Zeile darunter, `O` darüber, `I` am Zeilenanfang, `A` am
Zeilenende. `Esc` beendet ihn.

### Erst markieren

Wird lieber zuerst markiert, dient der Visual-Modus.

| Taste | Markiert |
|---|---|
| `v` | Zeichen |
| `V` | ganze Zeilen |
| `Ctrl+V` | einen Block (Spalten) |
| `viw` | das Wort unter dem Cursor |
| `ggVG` | die ganze Datei |

Mit den Bewegungstasten wird die Markierung vergrössert. Danach wirken `d`
(löschen), `y` (kopieren) und `c` (ändern) auf sie, `p` ersetzt sie durch das
Kopierte, `Esc` bricht ab. Unten in der [Statusleiste](#statusleiste) ist der
Modus zu sehen, zum Beispiel `-- VISUELL --`.

Im Block geht auch das: `Ctrl+V`, mit den Pfeilen nach unten, dann `I`, Text
tippen, `Esc`. Der Text steht in allen Zeilen des Blocks. `A` hängt ihn am Ende
des Blocks an. Steht in der vimrc `behave mswin` (unter Windows oft schon
drin), ist `Ctrl+V` das Einfügen, und der Block heisst `Ctrl+Q`.

### Speichern und beenden

`:w` speichert, `:q` beendet, `:wq` beides, `:q!` beendet ohne Speichern.

### Mehr lernen

- `vimtutor` im Terminal ist eine Übung von etwa 30 Minuten.
- `:help quickref` ist die Kurzreferenz, `:help usr_02.txt` die Einführung.
  Beides öffnet auch **Hilfe → Vim-Hilfe** im Browser.

## Die Einstellungsseite

**Einstellungen → Einstellungen …** öffnet die Einstellungsseite in einem eigenen
Tab, wie in VS Code. Sie liegt über Vim. Das `×` ihres Tabs oder `Esc` schliesst
sie, ebenso ein Klick auf den Tab einer Datei oder das Öffnen einer Datei im
Explorer.

- Das Suchfeld oben findet Einstellungen über ihren Titel, die Erklärung oder
  den Namen der Option. Die zwei Namen links (VimFrame, Vim) springen zu ihrem
  Teil.
- Jede Einstellung hat einen Titel, eine kurze Erklärung und ihr Bedienelement,
  ein Kästchen oder eine Liste.
- Eine Einstellung, die geändert wurde, hat einen Balken am linken Rand und den
  Link **Zurücksetzen**, der die Wahl aufhebt.
- VimFrame merkt sich die Wahl in `settings.json`, die vimrc bleibt unverändert.
  **Konfiguration öffnen** (der Knopf und **Einstellungen → Konfiguration
  öffnen**) öffnet die vimrc (Neovim: `init.lua`) in einem Tab, damit sie selbst bearbeitet werden kann. Ohne Wahl entscheidet
  die vimrc.
- **Einstellungen → Sprache** ist dieselbe Liste wie auf der Seite.

Die Einstellungen von VimFrame:

| Einstellung | Wirkung |
|---|---|
| Sprache | Deutsch oder Englisch |
| Sprache der Hilfe | die Sprache der Vim-Hilfe: automatisch (wie in Vim), Englisch oder eine Übersetzung, die Vim kennt; ohne Übersetzung ausgegraut, die Hilfeseite hat dieselbe Einstellung |
| Farbschema | das Schema von Vim; der Rahmen folgt seinen Farben |
| Kontrast anpassen | Cursor und Cursorzeile gut sichtbar, von Anfang an eingeschaltet |
| Attribute wie in gvim | fett, kursiv und unterstrichen des Schemas, von Anfang an eingeschaltet; nur für Vim, Neovim zeigt sie von selbst |
| Cursor | Form: wie in der vimrc, je nach Modus, Block, Balken oder Unterstrich |
| Blinken | der Cursor blinkt (bei einer eigenen Form) |
| Cursorfarbe | rot, orange, gelb, grün, blau oder violett |
| Maus wie in Neovim | Rechtsklick öffnet ein Menü, von Anfang an eingeschaltet; nur für Vim, Neovim verhält sich ohnehin so |
| Strg+Klick springt zu Tags | von Anfang an eingeschaltet; ausgeschaltet: Strg+Klick und `g` und Klick auf ein Wort springen nicht zu dessen Tag (ohne Tag-Datei gibt das nur den Fehler E433); `Strg+]` bleibt; eine Belegung in der vimrc hat Vorrang |
| Menü der rechten Maustaste | **Das von VimFrame** (von Anfang an) oder **Das von Neovim**, das Neovim im Terminal zeichnet; nur für Neovim, Vim hat im Terminal kein eigenes Menü; gilt nach einem Neustart |
| Mittlere und rechte Maustaste sperren | von Anfang an ausgeschaltet: diese Tasten gehen an Vim |
| Scrollbalken im Explorer | von Anfang an eingeschaltet; ausgeschaltet: kein senkrechter Balken in der Dateiliste, das Mausrad scrollt weiter |
| Schriftart | die Schrift des Terminals: eine Liste, oder unter «Eigene …» der Name einer beliebigen installierten Schrift; von Anfang an Cascadia Mono |
| Schriftgrösse | 10 bis 24 Pixel, von Anfang an 15 |
| Zeilenabstand | das 1,0- bis 1,5-fache der Zeilenhöhe, von Anfang an 1,0; bei mehr als 1,0 können Linien und Blockzeichen kleine Lücken zeigen |

Die Einstellungen von Vim:

| Einstellung | Option |
|---|---|
| Zeilennummern | `number` |
| Relative Nummern | `relativenumber` |
| Cursorzeile hervorheben | `cursorline` |
| Zeilenumbruch | `wrap` |
| Unsichtbare Zeichen | `list` |
| Einrückung | `tabstop` und `shiftwidth` (2, 4 oder 8) |
| Tabulator als Leerzeichen | `expandtab` |
| Gross-/Kleinschreibung ignorieren | `ignorecase` |
| Smart Case | `smartcase` |
| Treffer hervorheben | `hlsearch` |
| Rechtschreibung | `spell` und `spelllang` (aus, Englisch, Deutsch) |
| System-Zwischenablage verwenden | `clipboard=unnamedplus`, nur wenn dieses Vim die Zwischenablage nutzen kann |

Die Einstellungen **Editor** und **Pfad zum Editor** stehen als erste im Teil Vim. Sie sind keine Optionen von Vim, sondern wählen das Programm, das VimFrame startet; siehe [Welches Vim benutzt wird](#welches-vim-benutzt-wird).

- Die Kästchen zeigen, was Vim bei der aktiven Datei macht. `:set` geht wie
  gewohnt, die Seite zeigt das Ergebnis.
- Eine Wahl gilt für alle Dateien, nicht für Hilfefenster.

Unter **Cursor** gibt es:

- **Wie in der vimrc**: VimFrame mischt sich nicht ein.
- **Je nach Modus**: Block im Normalmodus, senkrechter Strich im Einfügemodus,
  Unterstrich im Ersetzmodus.
- **Block**, **Balken** oder **Unterstrich**: in jedem Modus diese Form.
- **Blinken**, zusammen mit einer der beiden eigenen Formen.

Bei einer eigenen Form werden Cursorformen aus der vimrc (`t_SI`, `t_EI`) nicht
beachtet.

Ebenfalls unter **Cursor** wird die Farbe gewählt: **Rot**, **Orange**, **Gelb**,
**Grün**, **Blau** oder **Violett**. Das Zeichen unter dem Cursor steht in einer
kontrastierenden Farbe. Violett ist in hellen Farbschemas dunkel, in dunklen
hell. Gelb ist in hellen Farbschemas schwer zu sehen. **Standardfarbe** hebt die
Wahl auf. Die Farbe gilt für alle Schemas und jede Cursorform.

Die Farben von Cursor und Cursorzeile stehen unter [Kontrast](#kontrast).

## Farbschemas und Sprache

### Farbschemas

- Die Einstellung **Farbschema** listet die Schemas, die das Vim kennt, getrennt
  nach hellen und dunklen. Schemas mit heller und dunkler Variante stehen in
  beiden Gruppen.
- Das Schema `default` gibt es hell und dunkel wie in gvim: schwarz auf weiss
  oder weiss auf schwarz. Dasselbe gilt für jedes Schema, das keine Farben für
  `Normal` setzt. Bei Neovim ist `default` ein anderes Schema: Es ist das eigene
  von Neovim, und das Schema, das wie das `default` von Vim aussieht, heisst dort
  `vim`.
- VimFrame merkt sich die Wahl. Sie gilt dann vor dem Schema aus der vimrc.
- **Farben wie in der vimrc** hebt die Wahl wieder auf.
- Titelleiste, Explorer, Tabs, Statusleiste und Menüs übernehmen ihre Farben
  aus dem Schema: die Flächen sind Stufen von seinem Hintergrund Richtung
  Textfarbe, der Akzent (die Linie über dem aktiven Tab, Links) kommt ebenfalls
  aus dem Schema, und Text wird so weit aufgehellt oder abgedunkelt, bis er
  lesbar ist. Der aktive Tab und die Leseansicht haben genau den Hintergrund von
  Vim. Ohne `termguicolors` behält der Rahmen feste helle und dunkle Farben.

VimFrame startet Vim mit `termguicolors`. Soll das nicht sein, gehört
`set notermguicolors` in die vimrc.

### Kontrast

Die Einstellung **Kontrast anpassen** ist von Anfang an eingeschaltet:

- Der Cursor hat die Textfarbe des Farbschemas. Auf hellem Grund ist er dunkel,
  auf dunklem hell.
- Die Cursorzeile behält die Farbe des Schemas, wenn sie gut passt. Ist sie zu
  schwach oder zu stark, passt VimFrame sie an.

Ohne das Häkchen ist der Cursor weiss und die Cursorzeile wie im Schema. Die
vimrc bleibt unverändert. Ohne `termguicolors` wird nichts angepasst.

Die Einstellung **Attribute wie in gvim** ist ebenfalls von Anfang an eingeschaltet.
Manche Farbschemas, darunter `default` (auch wenn die vimrc keines wählt), setzen
einige Attribute nur für die GUI, zum Beispiel Fettschrift bei Tag-Namen und
Attributen in HTML. Ein Terminal mit `termguicolors` nimmt Attribute nur aus
`cterm=`. VimFrame kopiert die GUI-Attribute dorthin, damit jedes Farbschema so
aussieht wie in gvim. Die vimrc und die Schemadateien bleiben unverändert. Ohne
das Häkchen gilt die schlichte Terminaldarstellung von Vim.

### Sprache

Die Einstellung **Sprache** (auch **Einstellungen → Sprache**) schaltet zwischen
Deutsch und Englisch um. Die Wahl gilt sofort und bleibt gespeichert. Die Meldungen und Fragen von Vim selbst folgen
der Sprache von Vim, nicht der von VimFrame.

## Was beim nächsten Start wiederkommt

- der geöffnete Ordner
- die offenen Dateien in der Reihenfolge der Tabs (höchstens 100) und die aktive
  Datei
- die Cursorposition in jeder Datei
- Grösse und Platz des Fensters, auch maximiert
- ob Explorer und Statusleiste sichtbar sind

Nicht wiederhergestellt werden geteilte Fenster in Vim, aufgeklappte
Unterordner und die Leseansicht. Nicht gespeicherter Text wird nicht
aufbewahrt, darum fragt Vim beim Beenden.

Dabei gilt:

- Wird VimFrame mit Dateien gestartet (`vimframe.exe datei.txt`), werden nur
  diese geöffnet. Der gemerkte Ordner und die Tabs bleiben, wie sie waren,
  ausser in diesem Fenster wird ein Ordner geöffnet.
- Dateien, die es nicht mehr gibt, werden übersprungen.
- Bei mehreren Fenstern von VimFrame gewinnt das zuletzt geschlossene.

## Einstellungen

### Wo sie gespeichert sind

| System | Ordner |
|---|---|
| Windows | `%AppData%\vimframe` |
| Linux | `~/.config/vimframe` |
| macOS | `~/Library/Application Support/vimframe` |

| Datei | Inhalt |
|---|---|
| `settings.json` | die Wahl im Menü: Farben, Nummern, Cursor, Kontrast, Maustasten, Sprache, Editor und sein Pfad |
| `session.json` | der letzte Stand |
| `recent.json` | die Ordner für **Datei → Zuletzt geöffnet** |
| `help.json` | die Einstellungen der Hilfeseite (Hintergrund, Sprache der Seite, Sprache der Hilfe, Schriftgrösse, Zeilenabstand) |

Soll ganz leer gestartet werden, wird `session.json` gelöscht, während
VimFrame nicht läuft.

### Welches Vim benutzt wird

VimFrame startet Vim oder Neovim, je nach der Einstellung **Editor**. Beide
verhalten sich im Fenster gleich; im übrigen Handbuch steht «Vim» für beide. Für
Neovim gilt die Suche unten gleich, mit diesen Orten: `Program Files\Neovim\bin`
und `%LocalAppData%\Programs\Neovim\bin` (Windows), die Homebrew-Ordner (macOS)
und der Suchpfad (`nvim`). Jeder Editor hat seinen eigenen gespeicherten Pfad.

VimFrame sucht Vim in dieser Reihenfolge:

1. die Umgebungsvariable `VIMFRAME_VIM` (voller Pfad zu Vim)
2. der Pfad, der auf der Einstellungsseite gespeichert ist (Einstellung **Pfad
   zum Editor**), wenn die Datei noch da ist
3. nur Windows: `Program Files\Vim`, dann `Program Files (x86)\Vim`, jeweils die
   höchste Version
4. nur macOS: `/opt/homebrew/bin` und `/usr/local/bin` (Homebrew), vor `PATH`.
   Das Vim von Homebrew wird dem von macOS vorgezogen. Ein Programm, das aus dem Dock oder dem Finder
   gestartet wird, erhält einen kurzen `PATH` ohne Homebrew.
5. den Suchpfad (`PATH`)

Welches Vim läuft, steht im Fenstertitel. Für ein anderes Vim wird sein Pfad in
der Einstellung **Pfad zum Editor** eingetragen und VimFrame neu gestartet. Um
zwischen Vim und Neovim zu wechseln, wird der **Editor** gewählt und VimFrame neu
gestartet.

Die Einstellungen **Editor** und **Pfad zum Editor** (**Einstellungen → Einstellungen … → Vim**):

- Das Feld ist von Anfang an leer und zeigt, was VimFrame selbst findet
  («Automatisch: …»). **Durchsuchen …** öffnet einen Dateidialog.
- Ein Pfad wird vor dem Speichern mit `--version` geprüft. Ist es nicht der
  gewählte Editor (zum Beispiel Neovim, während Vim gewählt ist), gibt es die
  Datei nicht oder startet das Programm nicht, sagt eine Meldung es, und nichts
  wird gespeichert.
- Die Zeile unter dem Feld zeigt die Version des Editors. Ist `VIMFRAME_VIM` gesetzt,
  gilt es vor dem gespeicherten Pfad, und die Zeile sagt es.
- **Zurücksetzen** (oder ein leeres Feld) kehrt zur automatischen Suche zurück.
- Der Pfad gilt ab dem nächsten Start von VimFrame; die Zeile unter dem Feld
  sagt es. Er steht in `settings.json`.

### Verbindung zu Vim

VimFrame und Vim sprechen über eine Verbindung, die den Rechner nicht
verlässt (`127.0.0.1`, mit einem einmaligen Schlüssel). Auch der Server der
Vim-Hilfe hört nur auf `127.0.0.1`.

## Wenn etwas nicht geht

| Problem | Was tun |
|---|---|
| Vim wird nicht gefunden | Vim oder Neovim installieren oder in den Einstellungen den **Pfad zum Editor** setzen (oder `VIMFRAME_VIM`) |
| Die Vim-Hilfe öffnet sich nicht | Prüfen, ob das Vim seine Hilfe mitbringt (`:help` in Vim) und ob VimFrame mit Vim verbunden ist. Ging nur der Browser nicht auf, steht die Adresse in der Meldung und ist von Hand zu öffnen. |
| «Als HTML anzeigen» meldet, `:TOhtml` fehle | Das Vim hat das Standard-Plugin nicht geladen (zum Beispiel mit `--noplugin` gestartet). In Vim prüfen, ob `:TOhtml` geht (nur Vim, Neovim lädt seinen Umwandler selbst). |
| Der Browser zeigt nach «Als HTML anzeigen» nichts | Steht in der Meldung eine Adresse, ist sie von Hand zu öffnen. Sonst prüfen, ob der Browser des Systems startet. |
| **Ansicht → Leseansicht** ist grau | Es gibt sie nur für Markdown, HTML, Bilder und Binärdateien (zum Beispiel Endung `.md`, `.html`, `.png`, `.svg` oder der passende Dateityp) |
| Die Maus stört | `set mouse=` in die vimrc |
| Die Farben sehen falsch aus | **Farben wie in der vimrc** wählen oder `set notermguicolors` |
| Der Baum zeigt eine neue Datei nicht | **Ansicht → Aktualisieren** |
| Vim endete mit einem Fehler | Das Fenster bleibt offen, damit die Meldung gelesen werden kann. Danach ist es zu schliessen. |

### Bekannte Einschränkungen

- `Ctrl+Shift+6` kommt nicht in Vim an, stattdessen `Ctrl+6` benutzen.
- `Ctrl+Tab` kommt als `Tab` an.
- Auf manchen Linux-Desktops kommt die Position des Fensters nicht zurück. Unter Wayland darf ein Programm sein Fenster nicht selbst platzieren; das entscheidet der Desktop.
