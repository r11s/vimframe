# vimframe: Handbuch

Dieses Handbuch beschreibt, wie du mit vimframe arbeitest. Vim selbst erklärt
es nicht, dafür gibt es in Vim `:help`.

## Inhalt

- [Was vimframe ist](#was-vimframe-ist)
- [Der erste Start](#der-erste-start)
- [Vim hat Vorrang](#vim-hat-vorrang)
- [Das Fenster](#das-fenster)
- [Dateien und Ordner](#dateien-und-ordner)
- [Leseansicht](#leseansicht)
- [Vim-Hilfe im Browser](#vim-hilfe-im-browser)
- [Webserver](#webserver)
- [Bearbeiten in Vim](#bearbeiten-in-vim)
- [Zeilennummern und Cursor](#zeilennummern-und-cursor)
- [Farbschemas und Sprache](#farbschemas-und-sprache)
- [Was beim nächsten Start wiederkommt](#was-beim-nächsten-start-wiederkommt)
- [Einstellungen](#einstellungen)
- [Wenn etwas nicht geht](#wenn-etwas-nicht-geht)

## Was vimframe ist

vimframe zeigt dein installiertes Vim in einem eigenen Fenster und ergänzt, was
rundherum nützlich ist: einen Dateibaum, Tabs, ein Menü, eine Statusleiste und
eine Leseansicht für Markdown, HTML, Bilder und Binärdateien. Dazu kommen ein
Webserver für deine Seiten und ein Weg, Code zu drucken.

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

### Vim-Befehle im Menü

Rechts neben vielen Einträgen steht grau der Vim-Befehl, der dasselbe bewirkt,
zum Beispiel `:w` bei **Speichern** oder `:set number` bei **Zeilennummern**.
So lernst du die Befehle beim Benutzen. Es ist nur ein Hinweis: Einträge, die
es nur in vimframe gibt, wie **Ordner öffnen**, haben keinen.

### Maus

vimframe schaltet die Maus in Vim ein (`mouse=a`): klicken setzt den Cursor,
ziehen markiert, das Rad rollt. Dies geschieht vor deiner vimrc, sie hat also
das letzte Wort. Willst du die Maus nicht, schreib `set mouse=` in deine vimrc.

Die mittlere und die rechte Taste gehen nicht an Vim, und das Menü des Webviews
öffnet sich nicht über dem Terminal: Vim bedient man mit der Tastatur. Die linke
Taste, Ziehen, Doppelklick und das Rad gehen wie üblich an Vim. Auf einem Tab
schliesst die mittlere Taste die Datei weiterhin.

Mit **Ansicht → Mittlere und rechte Maustaste sperren** schaltest du das ab.
Dann bekommt Vim diese zwei Tasten wie in jedem Terminal. Das Menü des Webviews
bleibt unterdrückt. vimframe merkt sich die Wahl.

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
| Klick auf das Seitenzeichen (Markdown, HTML, Bilder, Binärdateien) | [Leseansicht](#leseansicht) ein und aus |
| `●` im Tab | nicht gespeichert |

Haben zwei Dateien denselben Namen, steht der Ordner dabei.

### Statusleiste

Links zeigt sie den Modus von Vim, etwa Normal, `-- EINFÜGEN --` oder
`-- VISUELL --`, auch wenn `showmode` ausgeschaltet ist. Rechts stehen Zeile und
Spalte, die Zeichencodierung, das Zeilenende (LF, CRLF oder CR) und den Dateityp.
Unter **Ansicht → Statusleiste** blendest du sie aus.

## Dateien und Ordner

### Menü Datei

| Eintrag | Wirkung |
|---|---|
| Neue Datei | öffnet eine leere Datei, noch ohne Namen |
| Datei öffnen … | öffnet eine Datei, auch ausserhalb des Ordners |
| Ordner öffnen … | zeigt den Ordner im Baum, Vim wechselt dorthin |
| Zuletzt geöffnet | die letzten 10 Ordner, der neuste zuoberst |
| Speichern | speichert die aktive Datei; ohne Namen wird danach gefragt |
| Speichern unter … | speichert unter einem neuen Namen |
| Datei schliessen | wie `×` am Tab |
| Ordner schliessen | schliesst alle Dateien und den Ordner |
| Webserver | startet oder beendet den Webserver ([siehe unten](#webserver)); das Häkchen zeigt, dass er läuft |
| Webserver-Ordner wählen … | wählt den Ordner, den der Webserver zeigt |
| Im Browser öffnen | zeigt die aktive Datei im Browser, an ihrer Adresse auf dem Webserver |
| Als HTML anzeigen | Vim macht aus der aktiven Datei eine HTML-Seite mit ihren Farben (`:TOhtml`), der Browser zeigt sie, zum Drucken oder als PDF ([siehe unten](#webserver)) |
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
Dateien geschlossen. Bei Änderungen fragt Vim. Brichst du dort ab, bleibst du
im alten Ordner. Dateien, die du schon beantwortet hast, sind dann
geschlossen.

**Datei → Zuletzt geöffnet** wechselt genauso, ohne dass du den Ordner suchen
musst. Der offene Ordner steht nicht in der Liste, ebenso wenig ein Ordner, der
gerade nicht gefunden wird, zum Beispiel auf einem nicht angeschlossenen
Laufwerk. **Liste leeren** setzt die Liste zurück.

### Ordner schliessen

**Datei → Ordner schliessen** schliesst zuerst alle Dateien, mit denselben
Rückfragen wie beim Wechseln. Danach ist kein Ordner mehr offen, Vim ist in
deinem Benutzerverzeichnis, und auch beim nächsten Start wird kein Ordner
geöffnet.

### Beenden

Du beendest vimframe mit dem `×` oben rechts, mit **Datei → Beenden** oder in
Vim selbst, zum Beispiel mit `:qa`. Bei Änderungen fragt Vim. Brichst du ab,
bleibt alles offen.

## Leseansicht

Die Leseansicht zeigt eine Markdown- oder HTML-Datei formatiert, und zwar dort,
wo sonst Vim ist, auch mit noch nicht gespeicherten Änderungen. Auch
[Bilder](#bilder) und [Binärdateien](#binärdateien) zeigt sie. Sie ist nur zum
Lesen, geschrieben wird in Vim.

### Ein und aus

Der Tab einer Markdown-, HTML-, Bild- oder Binärdatei hat hinter dem Namen ein
kleines Seitenzeichen.
Ein Klick darauf zeigt die Leseansicht. Zurück zu Vim kommst du mit:

- `Esc`,
- noch einem Klick auf das Zeichen, oder
- bei Markdown mit einem Doppelklick auf einen Absatz, eine Überschrift oder
  einen anderen Block. Vim steht dann mit dem Cursor an dieser Stelle.

Jeder Tab merkt sich seine Ansicht. Beim nächsten Start beginnen alle wieder
mit Vim, ausser den Bildern und Binärdateien.

### Lesen und kopieren

Du rollst mit der Maus, den Pfeiltasten, `Bild auf`, `Bild ab`, `Pos1` und
`Ende`. Markierten Text kopierst du mit `Ctrl+C` (macOS: `Cmd+C`). Andere
Tasten bewirken nichts, an Vim geht keine.

### Wenn Vim etwas fragt

Fragt Vim etwas, zum Beispiel nach nicht gespeicherten Änderungen, macht die
Leseansicht Platz. Nach deiner Antwort ist sie wieder da. Meldet ein
Menübefehl einen Fehler, bleibst du bei Vim, damit du die Meldung siehst.

### Was sie nicht zeigt

- Links kann man nicht anklicken.
- Sehr grosse Dateien (ab etwa 1 MB) zeigt sie nicht an.
- In Markdown erscheint HTML als Text, und Bilder werden nicht angezeigt. Beides
  zeigt dir der [Webserver](#webserver): Markdown kommt dort als fertige Seite mit
  Bildern und HTML.

### HTML-Seiten

Eine HTML-Seite erscheint mit ihren Stylesheets, Bildern und Schriften, soweit
diese im geöffneten Ordner oder im Ordner der Datei (und darunter) liegen. Eine
Adresse, die mit `/` beginnt, zählt vom geöffneten Ordner aus.

Zu deiner Sicherheit gilt, weil eine Seite von irgendwoher stammen kann:

- Skripte laufen nicht, Formulare lassen sich nicht abschicken.
- Aus dem Internet wird nichts geladen. Eine Seite, die Stylesheets oder
  Schriften von dort holt, sieht darum anders aus.
- Dateien über 5 MB werden weggelassen.

### Bilder

Öffnest du ein Bild (PNG, JPEG, GIF, WebP, BMP, ICO, AVIF), erscheint sofort das
Bild statt Vim. Es wird ins Fenster eingepasst, aber nie vergrössert, darunter
steht die Grösse in Pixeln. Mit `Esc` oder dem Zeichen im Tab kommst du zu Vim,
und der Tab bleibt dort, bis du wieder auf das Zeichen klickst.

Eine SVG-Datei ist Text und öffnet in Vim. Das Zeichen im Tab zeigt die
Zeichnung, auch mit noch nicht gespeicherten Änderungen.

- Gezeigt wird die gespeicherte Datei, bis 20 MB.
- Es ist eine reine Ansicht. **Speichern unter** schreibt, was Vim gelesen hat,
  und das kann vom ursprünglichen Bild abweichen. Zum Kopieren nimm lieber den
  Dateimanager.

### Binärdateien

Öffnest du eine andere Binärdatei, zum Beispiel ein Programm oder ein PDF,
erscheint sofort ihr Inhalt als Hex und ASCII:

```
00000000  25 50 44 46 2d 31 2e 37  0a 25 e2 e3 cf d3 0a 31  |%PDF-1.7.%.....1|
```

Links steht die Position in der Datei, in der Mitte stehen 16 Bytes, rechts
dieselben als Zeichen. Ein Punkt steht für ein Byte, das kein lesbares Zeichen
ist.

- Gezeigt wird die gespeicherte Datei in Abschnitten von 64 KB. Mit `«`, `‹`,
  `›` und `»` blätterst du.
- Mit `Esc` oder dem Zeichen im Tab kommst du zu Vim.
- `Ctrl+A` markiert den gezeigten Abschnitt, `Ctrl+C` kopiert.
- Als binär gilt eine Datei, die in Vim Null-Bytes enthält. Texte in UTF-16
  bleiben darum Text. Bei ZIP-Archiven (auch `.docx`) zeigt Vim wie gewohnt die
  Liste der Dateien darin.

Mit **Ansicht → Hex-Anzeige** zeigst du jede Datei so, auch Text und Quellcode.
Das hilft, versteckte Zeichen zu finden, die Probleme machen. Bytes, die kein
gewöhnliches ASCII-Zeichen sind, sind farbig:

- **rot:** Steuerzeichen, zum Beispiel `0d` (Wagenrücklauf, CR) und `09`
  (Tabulator). Das normale Zeilenende `0a` bleibt ungefärbt.
- **orange:** Bytes ab `80`, also Umlaute und Sonderzeichen wie die Byte-Order-Mark
  `ef bb bf`, das geschützte Leerzeichen `c2 a0` und das Leerzeichen ohne Breite
  `e2 80 8b`.

Die Schrift ist die des Terminals. Gezeigt wird die gespeicherte Datei. Hat Vim
Änderungen, die noch nicht gespeichert sind, steht ein Hinweis dabei. Mit `Esc`
oder dem Menüeintrag kommst du zurück zu Vim. Die Datei braucht einen Namen.

Bytes ändern kannst du in Vim: `:e ++bin` liest die Datei unverändert ein,
`:%!xxd` wandelt sie in die Hex-Darstellung, `:%!xxd -r` wieder zurück, dann
speicherst du.

## Vim-Hilfe im Browser

**Hilfe → Vim-Hilfe** öffnet die Hilfe deines Vim im Browser deines Systems:
dieselben Hilfedateien wie bei `:help`, als Webseiten mit Verweisen zwischen
den Themen. `:help` in Vim bleibt unverändert.

- Das Eingabefeld oben funktioniert wie `:help`. Beim Tippen erscheinen
  Vorschläge, `Enter` springt zum Thema.
- Unter **Einstellungen** (oben rechts) wählst du den Hintergrund (automatisch,
  hell oder dunkel), die Sprache der Seite (automatisch, Deutsch oder English),
  die Sprache der Hilfetexte, die Schriftgrösse und den Zeilenabstand. Die Wahl
  wird gespeichert. Bei der Seite folgt «automatisch» der Sprache des Browsers.
- Die Hilfe stammt aus dem Vim, das vimframe startet, sie passt also zu dessen
  Version.
- **Sprache der Hilfe** gibt es nur, wenn dein Vim eine Übersetzung hat, zum
  Beispiel die deutsche Hilfe als Paket (`tags-de` in einem Ordner `doc` in
  `vimfiles` oder `~/.vim`). «Automatisch» macht, was `:help` macht, und folgt
  `'helplang'` in Vim. Du kannst auch Englisch oder die Übersetzung wählen. Ein
  Thema ohne Übersetzung bleibt englisch. Die Seiten der Übersetzung heissen
  zum Beispiel `usr_05.dex`.
- Die Hilfe liest nur: die Hilfedateien von Vim und die Ordner `doc` aus seinem
  Suchpfad (`runtimepath`), in denen eine Datei `tags-xx` liegt. Sie schreibt
  nur ihre Einstellungen in `help.json`.
- Der Server startet, wenn du die Hilfe zum ersten Mal öffnest, und endet mit
  vimframe. Er hört nur auf `127.0.0.1`, meistens am Port 8467, damit
  Lesezeichen weiter gehen. Ist der Port besetzt, nimmt er einen freien.

## Webserver

Ein kleiner Webserver für deine eigenen Seiten, wie beim Hoster. Mit **Datei →
Webserver** startest du ihn, derselbe Eintrag beendet ihn. Mit vimframe hört er
auf.

### Der Ordner

- Der Ordner heisst `htdocs` und liegt in deinem Benutzerordner. vimframe legt ihn
  beim ersten Start an. Mit **Webserver-Ordner wählen …** nimmst du einen
  anderen, das wird gemerkt.
- Du legst deine Dateien dort ab: HTML, JS, CSS, Bilder und so weiter, auch in
  Unterordnern. Der Ordner im Explorer von vimframe ist davon unabhängig.

### Die Adressen

| Ordner | Adresse |
|---|---|
| `htdocs/` | `http://localhost:8080/` |
| `htdocs/shop/` | `http://shop.localhost:8080/` |
| `htdocs/shop/css/style.css` | `http://shop.localhost:8080/css/style.css` |

Jeder Unterordner ist eine Seite für sich. Für den Browser ist `shop` die
Wurzel, darum zeigt `/css/style.css` auf `htdocs/shop/css/style.css`, genau wie
später beim Hoster. Ist der Port 8080 besetzt, nimmt vimframe den nächsten freien
bis 8099, die Meldung unten zeigt die Adresse.

- Ein Ordner zeigt seine `index.html` (oder `index.htm`). Es gibt keine
  Dateiliste, und was fehlt, gibt 404.
- **Im Browser öffnen** zeigt die aktive Datei an ihrer Adresse und startet den
  Server, falls nötig. Die Datei muss im Webserver-Ordner liegen. Ein Ordnername
  darf nur Buchstaben, Ziffern, `.`, `_` und `-` enthalten, sonst passt er nicht
  in eine Adresse.
- Eine Markdown-Datei zeigt der Browser als fertige Seite, mit ihren Bildern, auch
  mit HTML darin, zum Beispiel `<p align="center"><img …></p>`. Ein Filter lässt
  Text, Bilder, Links, Tabellen und `<details>` durch und entfernt Skripte,
  Ereignis-Attribute, Stile, Formulare und Frames. Mit `?raw` am Ende der Adresse
  bekommst du den Text.
- Der Server liest von der Platte: Nicht gespeicherte Änderungen siehst du nicht.
  Er speichert nichts zwischen, eine gespeicherte Änderung siehst du nach dem
  Neuladen.

### Code drucken

Datei → **Als HTML anzeigen** lässt Vim die aktive Datei mit `:TOhtml` umwandeln.
Die Seite hat die Farben und Zeilennummern, die du in vimframe siehst, und auch
Änderungen, die noch nicht gespeichert sind. Sie öffnet sich im Browser, dort
druckst du sie oder speicherst sie als PDF. Das geht für jede Datei, und den
Webserver-Ordner braucht es dafür nicht. Lange Zeilen werden umgebrochen.

- Für den Drucker ist der Text schwarz auf weiss. Bei einem dunklen Farbschema
  entfallen auch die Farben der Syntax, weil sie für einen dunklen Hintergrund
  gemacht sind. Ein helles Schema behält sie.
- Die Seite ist eine Kopie. Nach einer Änderung zeigst du sie neu an.
- Die Seiten liegen in einem temporären Ordner, den vimframe beim Beenden
  entfernt. Dein Projekt bleibt sauber.

### Was er nicht ist

Kein PHP, kein `.htaccess`, kein HTTPS. Dateien und Ordner, deren Name mit einem
Punkt beginnt (`.git`, `.env`), liefert er nie aus. Er hört nur auf `127.0.0.1`
und antwortet nur auf die Namen `localhost`, `127.0.0.1` und `*.localhost`.

Chrome, Edge und Firefox kennen `*.localhost` von sich aus. Bei anderen
Browsern hängt es vom System ab. Geht es bei dir nicht, wähle den Ordner der Seite
selbst als Webserver-Ordner, dann reicht `http://localhost:8080/`.

## Bearbeiten in Vim

Die wichtigsten Befehle zum Bearbeiten, nur zum Nachschlagen: vimframe ändert
daran nichts, es sind die Befehle von Vim. Du gibst sie im Normal-Modus ein. Mit
`Esc` kommst du dorthin zurück.

### Befehl und Bewegung

Vim verbindet einen **Befehl** mit einer **Bewegung**. Du lernst wenige Teile
und setzt sie zusammen.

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
`dd`, `yy` oder `cc`, brauchst du für die ganze Zeile. Eine Zahl davor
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

Zum Tippen wechselst du in den Einfügen-Modus: `i` vor dem Cursor, `a` danach,
`o` eine neue Zeile darunter, `O` darüber, `I` am Zeilenanfang, `A` am
Zeilenende. `Esc` beendet ihn.

### Erst markieren

Wenn du lieber zuerst markierst, nimmst du den Visual-Modus.

| Taste | Markiert |
|---|---|
| `v` | Zeichen |
| `V` | ganze Zeilen |
| `Ctrl+V` | einen Block (Spalten) |
| `viw` | das Wort unter dem Cursor |
| `ggVG` | die ganze Datei |

Mit den Bewegungstasten vergrösserst du die Markierung. Danach wirken `d`
(löschen), `y` (kopieren) und `c` (ändern) auf sie, `p` ersetzt sie durch das
Kopierte, `Esc` bricht ab. Unten in der [Statusleiste](#statusleiste) siehst du
den Modus, zum Beispiel `-- VISUELL --`.

Im Block geht auch das: `Ctrl+V`, mit den Pfeilen nach unten, dann `I`, Text
tippen, `Esc`. Der Text steht in allen Zeilen des Blocks. `A` hängt ihn am Ende
des Blocks an. Hast du in der vimrc `behave mswin` (unter Windows oft schon
drin), ist `Ctrl+V` das Einfügen, und der Block heisst `Ctrl+Q`.

### Speichern und beenden

`:w` speichert, `:q` beendet, `:wq` beides, `:q!` beendet ohne Speichern.

### Mehr lernen

- `vimtutor` im Terminal ist eine Übung von etwa 30 Minuten.
- `:help quickref` ist die Kurzreferenz, `:help usr_02.txt` die Einführung.
  Beides öffnet auch **Hilfe → Vim-Hilfe** im Browser.

## Zeilennummern und Cursor

Im Menü **Ansicht**:

| Eintrag | Wirkung |
|---|---|
| Zeilennummern | schaltet `number` ein und aus |
| Relative Nummern | schaltet `relativenumber` ein und aus |
| Cursorzeile hervorheben | schaltet `cursorline` ein und aus |
| Cursor | Form, Blinken und Farbe des Cursors |
| Nummern und Cursor wie in der vimrc | hebt deine Wahl wieder auf |
| Mittlere und rechte Maustaste sperren | von Anfang an eingeschaltet: diese Tasten gehen nicht an Vim |

- Die Häkchen zeigen, was Vim bei der aktiven Datei macht. `:set` geht wie
  gewohnt.
- vimframe merkt sich deine Wahl, deine vimrc bleibt unverändert. Sie gilt für
  alle Dateien, nicht für Hilfefenster.

Unter **Cursor** gibt es:

- **Wie in der vimrc**: vimframe mischt sich nicht ein.
- **Je nach Modus**: Block im Normalmodus, senkrechter Strich im Einfügemodus,
  Unterstrich im Ersetzmodus.
- **Immer Block**.
- **Blinken**, zusammen mit einer der beiden eigenen Formen.

Bei einer eigenen Form werden Cursorformen aus der vimrc (`t_SI`, `t_EI`) nicht
beachtet.

Ebenfalls unter **Cursor** wählst du die Farbe: **Rot**, **Orange**, **Gelb**,
**Grün**, **Blau** oder **Violett**. Das Zeichen unter dem Cursor steht in einer
kontrastierenden Farbe. Violett ist in hellen Farbschemas dunkel, in dunklen
hell. Gelb ist in hellen Farbschemas schwer zu sehen. **Standardfarbe** hebt die
Wahl auf. Die Farbe gilt für alle Schemas und jede Cursorform.

Die Farben von Cursor und Cursorzeile stehen unter [Kontrast](#kontrast).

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

### Kontrast

**Ansicht → Kontrast anpassen** ist von Anfang an eingeschaltet:

- Der Cursor hat die Textfarbe des Farbschemas. Auf hellem Grund ist er dunkel,
  auf dunklem hell.
- Die Cursorzeile behält die Farbe des Schemas, wenn sie gut passt. Ist sie zu
  schwach oder zu stark, passt vimframe sie an.

Ohne das Häkchen ist der Cursor weiss und die Cursorzeile wie im Schema. Deine
vimrc bleibt unverändert. Ohne `termguicolors` wird nichts angepasst.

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

Nicht wiederhergestellt werden geteilte Fenster in Vim, aufgeklappte
Unterordner und die Leseansicht. Nicht gespeicherter Text wird nicht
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
| `settings.json` | die Wahl im Menü: Farben, Nummern, Cursor, Kontrast, Maustasten, Sprache, Webserver-Ordner |
| `session.json` | der letzte Stand |
| `recent.json` | die Ordner für **Datei → Zuletzt geöffnet** |
| `help.json` | die Einstellungen der Hilfeseite (Hintergrund, Sprache der Seite, Sprache der Hilfe, Schriftgrösse, Zeilenabstand) |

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
verlässt (`127.0.0.1`, mit einem einmaligen Schlüssel). Auch der Server der
Vim-Hilfe hört nur auf `127.0.0.1`.

## Wenn etwas nicht geht

| Problem | Was tun |
|---|---|
| Vim wird nicht gefunden | Vim installieren oder `VIMFRAME_VIM` setzen |
| Die Vim-Hilfe öffnet sich nicht | Prüfen, ob dein Vim seine Hilfe mitbringt (`:help` in Vim) und ob vimframe mit Vim verbunden ist. Ging nur der Browser nicht auf, steht die Adresse in der Meldung, öffne sie von Hand. |
| «Als HTML anzeigen» meldet, `:TOhtml` fehle | Dein Vim hat das Standard-Plugin nicht geladen (zum Beispiel mit `--noplugin` gestartet). Prüfe in Vim, ob `:TOhtml` geht. |
| Der Browser zeigt nach «Als HTML anzeigen» nichts | Steht in der Meldung eine Adresse, öffne sie von Hand. Sonst prüfe, ob der Browser des Systems startet. |
| Im Tab fehlt das Seitenzeichen | Es gibt es nur für Markdown, HTML, Bilder und Binärdateien (zum Beispiel Endung `.md`, `.html`, `.png`, `.svg` oder der passende Dateityp) |
| Die Maus stört | `set mouse=` in die vimrc |
| Die Farben sehen falsch aus | **Farben wie in der vimrc** wählen oder `set notermguicolors` |
| Der Baum zeigt eine neue Datei nicht | **Ansicht → Aktualisieren** |
| Vim endete mit einem Fehler | Das Fenster bleibt offen, damit du die Meldung lesen kannst. Schliess es danach. |

### Bekannte Einschränkungen

- `Ctrl+Shift+6` kommt nicht in Vim an, nimm `Ctrl+6`.
- `Ctrl+Tab` kommt als `Tab` an.
- Auf manchen Linux-Desktops kommt die Position des Fensters nicht zurück.
