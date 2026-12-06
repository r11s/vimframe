# AI and the developer

VimFrame is made by one person together with an AI. This page says who does
what, so that nobody has to guess.

## What the human does

The developer

- has the idea and sets the direction: what VimFrame is for and what comes next
  (see [ROADMAP.md](ROADMAP.md)).
- decides. Every feature, every wording and every color is his decision. The AI
  proposes, he says yes or no.
- keeps the rules of the project: Vim comes first, no key is taken away from
  Vim, and your vimrc is never changed.
- tests VimFrame as a user, with his own Vim and his own files, on Windows,
  macOS and Ubuntu.
- builds, commits and publishes. The AI does not publish anything.
- answers for the project.

## What the AI does

- writes the code, the tests, the documentation, the translations and the
  images.
- tests what it can in its own environment, a Linux system: unit tests, a real
  Vim and the window itself.
- says what it did, and what it could not test.
- works only in the folders that the developer shares with it.

## What the AI cannot do

- It cannot run VimFrame on Windows or macOS. Those systems are tested by
  the developer.
- It can be wrong, and it can sound sure when it is wrong. That is why the
  decisions and the tests are made by a person.

## Responsibility

The project, its decisions and its mistakes are the developer's, not the AI's. If
something does not work, please open an issue on GitHub. A mistake is found and
decided on by the human and fixed with the AI, the same way as the rest of the
work.

## Why this page

It is how the project is made, and it is better to say so. It is not an excuse
and it is not a boast. If you prefer to know how software is made before you use
it, here is the answer.

The questions behind it, such as who is the author, what understanding means and
who is responsible, are treated at more length in an essay,
[Who programs here?](essay/who-programs-here.md).

VimFrame uses the work of many others: Vim, Wails, xterm.js and more. See
[Thanks](README.md#thanks).
