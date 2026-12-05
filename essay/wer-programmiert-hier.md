# Wer programmiert hier?

*Eine Abhandlung über KI, Mensch und das Schreiben von Programmen.*

Diese Abhandlung gehört zu VimFrame, einem Programm, das mit Hilfe einer KI entstanden ist. Sie hat keine fertige Antwort. Sie versucht, die Fragen genau zu stellen und die Gründe zu nennen, die für die eine oder die andere Antwort sprechen. Wer nur wissen will, wer was tut, findet die kurze Fassung auf der Seite [KI und Entwickler](../de/AI.md).

**Die Leitfrage:** Wer ist Autor, wer versteht und wer steht ein, wenn ein Programm im Gespräch mit einer KI entsteht?

**Die vorläufige These:** Vieles lässt sich teilen, die Ausführung ganz und vom Entwerfen ein Teil. Das Einstehen lässt sich nicht teilen. Daraus folgt für den Menschen eine Pflicht: Er hält die Absicht und das Verständnis des Programms. Das ist keine Tatsache, die man feststellen kann, sondern eine Aufgabe, die man erfüllen oder verfehlen kann. Die Abschnitte prüfen die These, in Abschnitt 8 gegen den stärksten Einwand, der sich machen lässt.

## 1. Das Gespräch als Werkstatt

Ein Programm zu schreiben hiess lange: eine Person, ein Editor, ein Übersetzer, viel Zeit. Heute sieht die Arbeit oft anders aus. Jemand beschreibt, was sein soll. Die KI macht einen Vorschlag. Der Mensch liest ihn, widerspricht, verlangt eine Änderung, lässt es laufen, sieht einen Fehler, entscheidet. Das gleicht weniger dem Schreiben als einem Gespräch in einer Werkstatt, in dem beide an demselben Stück arbeiten.

Daraus folgt eine Frage, die einfacher klingt, als sie ist: Wer ist der Autor einer Zeile, die der Mensch nicht getippt hat, aber verlangt, geprüft und behalten hat? Die Frage ist nicht ganz neu. Es gab immer Lektoren, Ghostwriter, Architekturbüros, in denen die Zeichnung von einer Hand stammt und die Verantwortung von einer anderen. Neu ist, dass das Gegenüber keine Person im gewohnten Sinn ist und trotzdem antwortet, widerspricht und Vorschläge macht, an die der Mensch nicht gedacht hat.

Zwei Sätze liegen nahe und sind beide zu einfach. «Die KI hat es geschrieben» übergeht, dass nichts davon ohne eine Absicht und eine Wahl entstanden ist. «Ich habe es geschrieben» übergeht, dass ein grosser Teil der Ausführung nicht von dem stammt, der es sagt. Die brauchbare Frage lautet deshalb nicht, wem das Ganze gehört, sondern welche Teile der Arbeit wem gehören.

## 2. Absicht und Ausführung

Am Anfang jeder Funktion steht ein Wunsch, der sich nicht aus Code ableiten lässt. Ein Fenster soll ein bestimmtes Programm in den Vordergrund stellen und nicht seine eigenen Wünsche. Ein Dialog soll nicht überraschen. Eine Einstellung soll nichts an der Datei eines anderen verändern. Solche Sätze sind Wertungen: Sie sagen, was wichtig ist und was weniger, und worauf man verzichtet. Sie sind der Teil der Arbeit, der die Richtung gibt.

Die Ausführung macht aus der Absicht eine Form: Namen, Aufbau, Fallunterscheidungen, Fehlerbehandlung. Hier hilft ein Vergleich mit dem Architekten, der entwirft, und den Handwerkern, die bauen. Oder mit dem Komponisten und dem Orchester. Der Vergleich trägt ein Stück weit. Er trägt nicht ganz, denn die KI führt nicht nur aus. Sie wählt. Sie schlägt einen Namen vor, eine Aufteilung, einen Ausweg für den Fall, den niemand erwähnt hat. Jede dieser Wahlen ist klein, und zusammen formen sie das Programm so sehr wie die grossen Entscheidungen.

Der Mensch bleibt der Entscheider nur so weit, wie er diese kleinen Wahlen bemerkt. Urheberschaft setzt Aufmerksamkeit voraus. Wer nicht liest, was ihm vorgeschlagen wird, gibt nicht nur die Ausführung aus der Hand, sondern auch einen Teil der Absicht, ohne es zu merken. Das Gegenmittel ist langweilig und wirksam: lesen, fragen, ablehnen können.

## 3. Was heisst «verstehen»?

John Searle hat 1980 mit dem «Chinesischen Zimmer» ein Gedankenexperiment vorgelegt. Jemand, der kein Chinesisch kann, sitzt in einem Raum und beantwortet chinesische Fragen, indem er nach einem Regelbuch Zeichen umformt. Von aussen sieht es aus, als verstehe er Chinesisch. Searles Schluss: Ein Programm, das nur Zeichen nach Regeln verarbeitet, hat damit noch kein Verständnis, denn Syntax allein ergibt keine Bedeutung. Ob das Argument auf heutige Sprachmodelle zutrifft, ist bis heute umstritten. Es zeigt aber, was mit der Frage gemeint ist: Es kann einen Unterschied geben zwischen einer Antwort, die passt, und einer Einsicht, die sie trägt.

Für das Programmieren stellt sich die Frage allerdings anders, und Peter Naur hat sie 1985 genauer gefasst. Programmieren ist nach ihm nicht in erster Linie das Herstellen eines Programmtextes. Es ist das Aufbauen einer Theorie: der Einsicht, wie ein Ausschnitt der Wirklichkeit auf das abgebildet ist, was das Programm tut. Naur versteht Theorie im Sinn von Gilbert Ryle: Wer sie besitzt, kann das Programm erklären, seine Entscheidungen begründen und Fragen beantworten, auch solche, die der Text nicht beantwortet. Programmtext und Dokumentation tragen diese Theorie nur unvollständig. Daraus folgt, dass ein Programm nicht mit seinem Quelltext gleichzusetzen ist. Gehen die Menschen verloren, die die Theorie halten, ist das Programm in einem wichtigen Sinn tot, auch wenn der Code noch läuft.

Wenn man das ernst nimmt, stellt sich für die Arbeit mit einer KI die Frage, wo die Theorie liegt. Ob eine KI eine solche Theorie besitzen kann, ist dieselbe offene Frage wie bei Searle, und sie wird hier nicht entschieden. Es gibt aber einen Grund, die Theorie beim Menschen zu verlangen, der von dieser Frage unabhängig ist: Nur er steht für das Programm ein (Abschnitt 4), und bei ihm liegt sie auch dann noch, wenn ein Gespräch endet. Er soll deshalb wissen, wozu das Programm da ist, warum es so ist und nicht anders, und was geschehen darf und was nicht. Das ist eine Forderung und keine Feststellung: Sie sagt, wo die Theorie liegen soll, nicht, wo sie liegen kann. Zweitens soll die Theorie aufgeschrieben sein, soweit sie sich aufschreiben lässt, denn was nicht dasteht, ist beim nächsten Mal nicht verlässlich vorhanden. Donald Knuth hat 1984 vorgeschlagen, Programme als Literatur zu schreiben, gerichtet an Menschen und nicht an die Maschine. Er wollte, dass der Hauptzweck eines Programmtextes das Erklären sei, was der Computer tun soll. Unter KI-Mitarbeit bekommt dieser Gedanke neues Gewicht: Die Erklärung ist nicht mehr nur ein Beitrag für spätere Leser, sie ist ein Arbeitsmittel für jedes Gespräch, das weitergeführt wird.

## 4. Verantwortung

Wer handelt, muss einstehen können. Man kann eine KI nicht zur Rechenschaft ziehen: Es gibt nichts, was sie einsetzen oder verlieren könnte, und niemand kann ihr etwas schulden. Ob in ihr etwas vorgeht, das man Absicht oder Reue nennen dürfte, ist eine offene Frage. Für die Verantwortung genügt, dass sie sich nicht einfordern lässt. Die Verantwortung für das, was veröffentlicht wird, hängt deshalb an dem, der es veröffentlicht. Das ist nichts Besonderes: Ein Verleger verantwortet, was gedruckt wird, ein Chefarzt, was auf seiner Station geschieht, ein Bauherr, was auf seinem Grundstück entsteht, auch wenn die Hände vieler anderer beteiligt waren.

Dennis Thompson hat 1980 für Verwaltungen das «Problem der vielen Hände» beschrieben: Wenn viele an einer Entscheidung mitwirken, verteilt sich die Verantwortung so, dass sie am Ende niemand trägt. Seine Antwort war, bei der persönlichen Verantwortung zu bleiben und nach den Kriterien zu fragen, wer etwas bewirkt und wer es gewollt hat. Auf die Arbeit mit einer KI lässt sich das übertragen. «Die KI hat sich geirrt» ist ein Satz, mit dem Verantwortung verschwinden kann, ohne dass jemand sie abgelehnt hätte. Wer ein Programm in die Welt gibt, sagt damit: Ich stehe dafür ein. Das gilt für die Fehler, die er kennt, und für die Folgen, die er nicht kennt.

Die Forderung ist streng, und sie hat eine praktische Seite. Sie begrenzt, was man veröffentlichen darf: so viel, wie man prüfen und vertreten kann. Wer schneller Code bekommt, als er ihn prüfen kann, hat nicht mehr Fortschritt, sondern mehr ungeprüften Code. Die Verantwortung ist deshalb das Mass für das Tempo.

## 5. Handwerk und Verlust

In Platons «Phaidros» erzählt Sokrates von dem Gott Theuth, der dem ägyptischen König Thamus die Schrift anpreist: ein Mittel für Gedächtnis und Weisheit. Thamus widerspricht. Die Schrift werde Vergesslichkeit hervorrufen, weil die Menschen sich auf äussere Zeichen verliessen statt auf ihre Erinnerung, und sie gebe den Schülern nur den Schein der Weisheit, nicht die Sache. Dieser Verdacht begleitet seither jede Technik, die ein Stück geistiger Arbeit auslagert: den Buchdruck, den Taschenrechner, den Übersetzer, der aus einer Hochsprache Maschinencode macht. Er ist nie ganz widerlegt worden, und er war nie ganz im Recht.

Frederick Brooks hat 1986 in «No Silver Bullet» die Schwierigkeiten der Softwareentwicklung in zwei Arten geteilt. Das Wesentliche ist, die komplexen Begriffsgebilde zu entwerfen, aus denen ein Programm besteht. Das Zufällige ist, sie in einer Programmiersprache und auf einer Maschine darzustellen. Der bisherige Fortschritt, schrieb Brooks, habe vor allem das Zufällige verringert. Das Wesentliche bleibe. Wenn eine KI einen Teil des Zufälligen übernimmt, Schreibarbeit, Nachschlagen, Gerüste, dann tritt das Wesentliche deutlicher hervor, und es wird nicht kleiner, sondern sichtbarer: Was soll dieses Programm sein, und für wen?

Die Trennung ist allerdings nicht so scharf, wie sie klingt, und gerade hier verschiebt sie sich. Ein Name, eine Aufteilung in Teile, die Wahl zwischen zwei Wegen: Das gehört zum Wesentlichen und wird doch von der KI vorgeschlagen (Abschnitt 2). Brooks hat Werkzeuge im Blick, die nichts entwarfen. Eine KI, die Entwürfe macht, entscheidet auf beiden Seiten der Linie. Man kann deshalb nicht sagen, das Wesentliche bleibe beim Menschen. Man kann nur sagen, es soll bei ihm bleiben, und es bleibt nur so weit bei ihm, wie er die Vorschläge der KI als Entscheidungen erkennt und sie annimmt oder ablehnt.

Der Verlust ist trotzdem echt. Können, das nicht geübt wird, geht verloren. Wer nie Code liest, verliert das Urteil darüber, und das Urteil ist die Voraussetzung dafür, die Arbeit der KI zu prüfen. Darin liegt ein Widerspruch, der sich nicht auflösen lässt: Die Fähigkeit, die man zur Prüfung braucht, ist aus Arbeit entstanden, die man jetzt abgibt. Eine Lösung gibt es nicht, nur eine Haltung: Lesen bleibt Teil der Arbeit, und die Prüfung wird nicht delegiert.

## 6. Auf den Schultern anderer

Kein Programm steht allein. Es ruht auf einem Betriebssystem, auf Bibliotheken, auf einem Editor, auf Jahrzehnten von Arbeit, die Menschen verschenkt haben. Freie Software ist eine Gabe, und wer sie benutzt, schuldet etwas dafür: Dank und Anerkennung, das Einhalten der Lizenzen, und nach Möglichkeit eine Gegengabe.

Die Sprachmodelle, die heute beim Programmieren helfen, haben aus Texten und Programmen gelernt, die Menschen geschrieben haben. Das wirft Fragen auf, die hier nicht zu entscheiden sind: nach Anerkennung, nach Ausgleich, nach dem, was man jemandem schuldet, dessen Arbeit zu einem Teil des Könnens eines Modells geworden ist. Redlich ist es, diese Fragen nicht zu übergehen. In der Praxis heisst das, zu nennen, was man benutzt, die Lizenzen zu beachten und nicht so zu tun, als wäre eine Leistung aus dem Nichts entstanden.

## 7. Vertrauen und Prüfung

Eine KI kann überzeugend falsch liegen. Was plausibel klingt, ist deshalb noch nicht wahr. Zustimmung ist kein Beweis, auch nicht die Zustimmung der KI zu sich selbst und nicht die des Menschen zu einem Text, den er gerne bestätigt sähe. Tests sind die Gewohnheit des begründeten Misstrauens: Sie legen fest, wie sich das Programm verhalten soll, und stellen fest, ob es das tut. Ein Test ist dabei eine aufgeschriebene Absicht, und damit gehört er in den Bereich des Menschen, auch wenn die KI ihn schreibt.

Tests haben Grenzen: Sie prüfen, was jemand zu prüfen gedacht hat. Darüber hinaus gibt es das Ausprobieren durch einen Menschen, der das Programm benutzt, mit seinen eigenen Dateien, auf seinem eigenen System, oft in einer Umgebung, die der KI nicht zur Verfügung steht. Es ist kein Rest, der übrig bleibt, wenn die Tests fertig sind, sondern ein eigener Weg der Erkenntnis: Erfahrung. Was wahr ist, entscheidet sich nicht im Einvernehmen eines Gesprächs, sondern am Widerstand der Sache.

## 8. Der stärkste Einwand

Gegen das Bisherige lässt sich einwenden: Wenn das Programm tut, was es soll, und die Prüfung es bestätigt, ist unerheblich, wer es verstanden hat. Verständnis war ein Mittel, um zuverlässige Programme zu bekommen. Gibt es einen anderen Weg dahin, fällt das Mittel weg, so wie niemand verlangt, dass der Autofahrer den Motor versteht. Auch der Maschinencode, den ein Übersetzer erzeugt, wird von keinem Menschen gelesen, und niemand zweifelt, dass der Entwickler für sein Programm einsteht. Und die Forderung, der Mensch müsse die Theorie des Programms besitzen, ist ein Ideal, an dem viele Programme schon vor der KI gescheitert sind: in Teams mit wechselnden Leuten und in Code, den niemand mehr überblickt.

Der Einwand hat in einem Punkt recht: Verständnis ist kein Selbstzweck. Er trägt aber nur so weit, wie die Abbildung zuverlässig und prüfbar ist. Ein Übersetzer setzt eine genau festgelegte Sprache in eine andere um. Eine KI setzt eine ungenaue Beschreibung in ein Programm um und füllt die Lücken mit Annahmen. Wer nicht weiss, welche Annahmen das waren, kann auch nicht beurteilen, ob die Tests das Richtige prüfen. Verständnis ist dann nicht das Mittel, um Zuverlässigkeit zu erreichen, sondern das, was sagt, was Zuverlässigkeit hier heissen soll. Und dass Programme schon früher am Ideal scheiterten, ist kein Argument gegen das Ideal. Es ist ein Grund, es mit KI nicht noch schlechter zu erfüllen.

Offen bleibt, wie viel Verständnis genügt. Eine feste Grenze gibt es nicht. Das Mass ist die Verantwortung aus Abschnitt 4: so viel, dass man für die Folgen einstehen kann.

## 9. Schluss

Aus dem Gesagten lassen sich ein paar Sätze festhalten, ohne dass sie die Fragen schliessen:

- Vieles lässt sich teilen, auch ein Teil des Entwerfens. Das Einstehen lässt sich nicht teilen.
- Daraus folgt eine Pflicht: Der Mensch hält die Absicht und das Verständnis des Programms. Das gelingt nur, solange er aufmerksam bleibt.
- Verstehen heisst, die Theorie des Programms zu besitzen. Sie soll beim Menschen liegen und aufgeschrieben sein, soweit das geht.
- Prüfen wird nicht delegiert.
- Wer Gaben benutzt, nennt sie.
- Offen bleibt, wie viel Verständnis genügt. Das Mass ist die Verantwortung.

Noch ein Wort zum Werkzeug, das diese Seite hervorgebracht hat. Ein Editor wie Vim wird jahrelang benutzt, oft ein Berufsleben lang. Vertrauen in ein solches Werkzeug entsteht durch Wiederholung und durch Zurückhaltung: Es soll tun, was erwartet wird, und sich sonst heraushalten. Wer ein Programm veröffentlicht, wird für Unbekannte zu so einem Gegenüber. Die Sorgfalt, die er ihnen schuldet, ist dieselbe, ob er jede Zeile selbst getippt hat oder nicht.

Wer programmiert hier? Beide, auf verschiedene Weise. Und einer von beiden steht dafür ein.

## Literatur

Die folgenden Arbeiten sind für diese Abhandlung nachgeschlagen worden.

- Frederick P. Brooks Jr.: *No Silver Bullet: Essence and Accidents of Software Engineering*. In: Information Processing 1986 (IFIP), 1986, S. 1069–1076. Nachdruck in IEEE Computer 20 (4), 1987, S. 10–19.
- Donald E. Knuth: *Literate Programming*. The Computer Journal 27 (2), 1984, S. 97–111. https://doi.org/10.1093/comjnl/27.2.97
- Peter Naur: *Programming as Theory Building*. Microprocessing and Microprogramming 15 (5), 1985, S. 253–261. https://doi.org/10.1016/0165-6074(85)90032-8
- Platon: *Phaidros*, 274c–275b (der Mythos von Theuth und Thamus).
- John R. Searle: *Minds, Brains, and Programs*. Behavioral and Brain Sciences 3 (3), 1980, S. 417–424 (mit den Kommentaren und der Antwort bis S. 457).
- Dennis F. Thompson: *Moral Responsibility of Public Officials: The Problem of Many Hands*. American Political Science Review 74 (4), 1980, S. 905–916.
