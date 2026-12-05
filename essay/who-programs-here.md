# Who programs here?

*An essay on AI, humans and the writing of programs.*

This essay belongs to VimFrame, a program that was made with the help of an AI. It has no finished answer. It tries to put the questions precisely and to name the reasons that speak for one answer or another. Anyone who only wants to know who does what will find the short version on the page [AI and the developer](../AI.md).

**The guiding question:** Who is the author, who understands and who answers for the result when a program is made in conversation with an AI?

**The provisional thesis:** Much can be shared: the execution entirely, and part of the designing. Answering for the result cannot be shared. For the human, a duty follows from this: he holds the intention and the understanding of the program. This is not a fact that can be established but a task that can be fulfilled or missed. The sections test the thesis, in section 8 against the strongest objection that can be made.

## 1. The conversation as a workshop

For a long time, writing a program meant one person, an editor, a compiler and a lot of time. Today the work often looks different. Someone describes what is wanted. The AI makes a proposal. The human reads it, objects, asks for a change, runs it, sees an error, decides. This is less like writing than like a conversation in a workshop, in which both work on the same piece.

From this follows a question that sounds simpler than it is: who is the author of a line that the human did not type, but asked for, checked and kept? The question is not entirely new. There have always been editors, ghostwriters, architects' offices in which the drawing comes from one hand and the responsibility from another. What is new is that the counterpart is not a person in the usual sense and yet answers, objects and makes suggestions that the human had not thought of.

Two sentences come to mind, and both are too simple. "The AI wrote it" overlooks that none of it came about without an intention and a choice. "I wrote it" overlooks that a large part of the execution does not come from the one who says it. The useful question is therefore not who owns the whole, but which parts of the work belong to whom.

## 2. Intention and execution

At the beginning of every function there is a wish that cannot be derived from code. A window should put a certain program in the foreground and not its own wishes. A dialog should not surprise. A setting should change nothing in someone else's file. Such sentences are judgments: they say what is important and what is less so, and what one does without. They are the part of the work that gives the direction.

Execution turns the intention into a form: names, structure, case distinctions, error handling. A comparison with the architect who designs and the craftsmen who build helps here. Or with the composer and the orchestra. The comparison carries a certain distance. It does not carry all the way, because the AI does not only execute. It chooses. It suggests a name, a division into parts, a way out for the case nobody mentioned. Each of these choices is small, and together they shape the program as much as the large decisions do.

The human remains the decider only as far as he notices these small choices. Authorship presupposes attention. Whoever does not read what is proposed to him gives away not only the execution but also a part of the intention, without noticing. The remedy is dull and effective: read, ask, be able to refuse.

## 3. What does "understand" mean?

In 1980 John Searle put forward a thought experiment, the "Chinese Room". Someone who knows no Chinese sits in a room and answers questions in Chinese by transforming symbols according to a rule book. From outside it looks as if he understood Chinese. Searle's conclusion: a program that only processes symbols by rules does not thereby have understanding, because syntax alone does not give meaning. Whether the argument applies to today's language models is disputed to this day. But it shows what the question is about: there can be a difference between an answer that fits and an insight that supports it.

For programming, however, the question arises differently, and Peter Naur put it more precisely in 1985. According to him, programming is not first of all the production of program text. It is the building of a theory: the insight into how a piece of reality is mapped onto what the program does. Naur understands theory in the sense of Gilbert Ryle: whoever has it can explain the program, give reasons for its decisions and answer questions, including those the text does not answer. Program text and documentation carry this theory only incompletely. It follows that a program is not to be equated with its source text. If the people who hold the theory are lost, the program is dead in an important sense, even if the code still runs.

If one takes this seriously, then for work with an AI the question arises where the theory lies. Whether an AI can possess such a theory is the same open question as with Searle, and it is not decided here. But there is a reason to require the theory of the human that is independent of this question: only he answers for the program (section 4), and it is with him that it remains when a conversation ends. He should therefore know what the program is for, why it is as it is and not otherwise, and what may happen and what may not. This is a demand and not a finding: it says where the theory should lie, not where it can lie. Second, the theory should be written down as far as it can be, because what is not there cannot be relied on to be there the next time. In 1984 Donald Knuth proposed writing programs as literature, addressed to humans and not to the machine. He wanted the main purpose of a program text to be explaining what the computer is to do. With AI collaboration this idea gains new weight: the explanation is no longer only a contribution for later readers, it is a working tool for every conversation that is continued.

## 4. Responsibility

Whoever acts must be able to answer for it. An AI cannot be held to account: there is nothing it could stake or lose, and nobody can owe it anything. Whether something goes on in it that one might call intention or remorse is an open question. For responsibility it is enough that it cannot be demanded of it. The responsibility for what is published therefore attaches to the one who publishes it. This is nothing special: a publisher answers for what is printed, a chief physician for what happens on his ward, a building owner for what comes into being on his land, even if the hands of many others were involved.

In 1980 Dennis Thompson described the "problem of many hands" for administrations: when many take part in a decision, responsibility is spread so thin that in the end nobody bears it. His answer was to stay with personal responsibility and to ask by what criteria one can say who brought something about and who intended it. This can be transferred to the work with an AI. "The AI made a mistake" is a sentence with which responsibility can vanish without anyone having refused it. Whoever releases a program into the world says thereby: I answer for it. This holds for the errors he knows and for the consequences he does not know.

The demand is strict, and it has a practical side. It limits what one may publish: as much as one can check and stand behind. Whoever gets code faster than he can check it has not more progress but more unchecked code. Responsibility is therefore the measure of the pace.

## 5. Craft and loss

In Plato's *Phaedrus*, Socrates tells of the god Theuth, who recommends writing to the Egyptian king Thamus as a means for memory and wisdom. Thamus objects. Writing, he says, will produce forgetfulness, because people will rely on external marks instead of their memory, and it will give students only the appearance of wisdom, not the thing itself. Since then this suspicion has accompanied every technique that hands a piece of mental work to something outside: the printing press, the pocket calculator, the translator that turns a high-level language into machine code. It has never been wholly refuted, and it has never been wholly right.

In 1986, in "No Silver Bullet", Frederick Brooks divided the difficulties of software development into two kinds. The essential is designing the complex conceptual structures of which a program consists. The accidental is representing them in a programming language and on a machine. The progress so far, Brooks wrote, has mainly reduced the accidental. The essential remains. When an AI takes over a part of the accidental, writing work, looking things up, scaffolding, then the essential stands out more clearly, and it does not become smaller but more visible: what is this program to be, and for whom?

The separation is, however, not as sharp as it sounds, and it is precisely here that it shifts. A name, a division into parts, the choice between two paths: these belong to the essential and are nevertheless proposed by the AI (section 2). Brooks has tools in view that designed nothing. An AI that makes designs decides on both sides of the line. One cannot therefore say that the essential stays with the human. One can only say that it should stay with him, and it stays with him only as far as he recognizes the AI's proposals as decisions and accepts or refuses them.

The loss is real nonetheless. Skill that is not practiced is lost. Whoever never reads code loses the judgment about it, and judgment is the precondition for checking the AI's work. There is a contradiction in this that cannot be resolved: the ability one needs for the check came from work that one is now handing over. There is no solution, only an attitude: reading remains part of the work, and the check is not delegated.

## 6. On the shoulders of others

No program stands alone. It rests on an operating system, on libraries, on an editor, on decades of work that people have given away. Free software is a gift, and whoever uses it owes something for it: thanks and recognition, keeping to the licenses, and where possible a gift in return.

The language models that help with programming today have learned from texts and programs that people wrote. This raises questions that are not to be decided here: about recognition, about compensation, about what one owes someone whose work has become a part of a model's ability. It is honest not to pass over these questions. In practice this means naming what one uses, respecting the licenses and not pretending that an achievement came out of nothing.

## 7. Trust and checking

An AI can be convincingly wrong. What sounds plausible is therefore not yet true. Agreement is not proof, not even the AI's agreement with itself and not the human's agreement with a text he would like to see confirmed. Tests are the habit of reasoned distrust: they fix how the program is to behave and establish whether it does. A test is thereby a written-down intention, and so it belongs to the human's domain, even when the AI writes it.

Tests have limits: they check what someone meant to check. Beyond that there is trying it out by a human who uses the program, with his own files, on his own system, often in an environment that is not available to the AI. It is not a remainder that is left over when the tests are finished but a way of knowing of its own: experience. What is true is not decided by the agreement of a conversation but by the resistance of the thing.

## 8. The strongest objection

Against what has been said so far one can object: if the program does what it should and the check confirms it, it is irrelevant who understood it. Understanding was a means of getting reliable programs. If there is another way there, the means falls away, just as nobody demands that the driver understand the engine. The machine code a compiler produces is likewise read by no human, and nobody doubts that the developer answers for his program. And the demand that the human must possess the theory of the program is an ideal at which many programs failed even before AI: in teams with changing people and in code that nobody can survey any more.

The objection is right on one point: understanding is not an end in itself. But it holds only as far as the mapping is reliable and checkable. A compiler converts a precisely defined language into another. An AI converts an imprecise description into a program and fills the gaps with assumptions. Whoever does not know what those assumptions were cannot judge whether the tests check the right thing. Understanding is then not the means to reach reliability but what says what reliability is to mean here. And that programs failed the ideal earlier is no argument against the ideal. It is a reason not to fulfill it even worse with AI.

What remains open is how much understanding is enough. There is no fixed limit. The measure is the responsibility from section 4: enough that one can answer for the consequences.

## 9. Conclusion

A few sentences can be held on to from what has been said, without their closing the questions:

- Much can be shared, including part of the designing. Answering for the result cannot be shared.
- A duty follows: the human holds the intention and the understanding of the program. This succeeds only as long as he stays attentive.
- To understand means to possess the theory of the program. It should lie with the human and be written down as far as that is possible.
- The check is not delegated.
- Whoever uses gifts names them.
- What remains open is how much understanding is enough. The measure is the responsibility.

One more word about the tool that brought this page forth. An editor like Vim is used for years, often for a working life. Trust in such a tool arises through repetition and through restraint: it should do what is expected and otherwise keep out of the way. Whoever publishes a program becomes such a counterpart for strangers. The care he owes them is the same whether he typed every line himself or not.

Who programs here? Both, in different ways. And one of the two answers for it.

## References

The following works were looked up for this essay.

- Frederick P. Brooks Jr.: *No Silver Bullet: Essence and Accidents of Software Engineering*. In: Information Processing 1986 (IFIP), 1986, pp. 1069–1076. Reprinted in IEEE Computer 20 (4), 1987, pp. 10–19.
- Donald E. Knuth: *Literate Programming*. The Computer Journal 27 (2), 1984, pp. 97–111. https://doi.org/10.1093/comjnl/27.2.97
- Peter Naur: *Programming as Theory Building*. Microprocessing and Microprogramming 15 (5), 1985, pp. 253–261. https://doi.org/10.1016/0165-6074(85)90032-8
- Plato: *Phaedrus*, 274c–275b (the myth of Theuth and Thamus).
- John R. Searle: *Minds, Brains, and Programs*. Behavioral and Brain Sciences 3 (3), 1980, pp. 417–424 (with the commentaries and the reply up to p. 457).
- Dennis F. Thompson: *Moral Responsibility of Public Officials: The Problem of Many Hands*. American Political Science Review 74 (4), 1980, pp. 905–916.
