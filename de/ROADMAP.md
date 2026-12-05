# Roadmap

Was für VimFrame geplant ist, in der Reihenfolge, in der wir es angehen wollen.
Nichts davon ist ein Versprechen; es ist ein Plan, und er kann sich ändern.

## Als Nächstes

1. **VimFrame und andere Editoren.** Ein kurzer, respektvoller Text in der README
   darüber, wie sich VimFrame zu VS Code und anderen Editoren verhält. Kein
   Wettstreit, keine Rangliste: sagen, wofür VimFrame da ist und dass andere
   Werkzeuge zu anderen Menschen passen.
2. **Neovim.** Ein Programm für Vim und Neovim, kein zweites. Die Schritte:
   Neovim im Terminal als erster Blick, eine Verbindung über msgpack-RPC statt
   über den Kanal von Vim, das Skript `vim/vimframe.vim` für Neovim, Hilfe,
   `:TOhtml` und Farben, und die Dokumentation. Wir unterstützen die aktuelle
   stabile Version von Neovim.

## Ideen

Nicht entschieden.

- Dateien im Explorer per Ziehen und Ablegen verschieben und kopieren.
- Mehr Einträge im Menü eines Tabs: alle schliessen, rechts davon schliessen,
  Pfad kopieren.
- Unter macOS `Cmd+,` für die Einstellungen.
- Der Pfad zu `nvim` im selben Feld, sobald Neovim unterstützt wird.
- Version 0.2.0, nach Tests unter macOS und Ubuntu.
