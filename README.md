# 🪨📄✂️ go-rock-paper-scissors

---

## 📖 Overview | نظرة عامة

**English:**
A terminal-based Rock-Paper-Scissors game. The player first chooses how many rounds to play in a single match, then competes against the computer. The result of each round is announced immediately. Once all rounds are finished, a detailed summary containing the total rounds played, win counts, and the overall winner is displayed. After that, the player is prompted to play a whole new match. The project is built with idiomatic Go patterns (`iota` enums, `String()` methods, and small composable functions) rather than modeling the game around classes or inheritance.

**العربية:**
لعبة حجر-ورقة-مقص تعمل عبر الطرفية (Terminal). يحدد اللاعب في البداية عدد الجولات التي يريد لعبها في المباراة الواحدة، ثم يتنافس ضد الحاسوب. تُعلن نتيجة كل جولة فور انتهائها. بمجرد انتهاء جميع الجولات، تُعرض **نتيجة تفصيلية** تحتوي على إجمالي الجولات المُلعبة وعدد مرات الفوز والخسارة والتعادل، وتتويج الفائز بالمباراة. بعد ذلك، يُسأل اللاعب إذا كان يريد بدء مباراة جديدة كاملة. بُني المشروع باستخدام أنماط Go الاعتيادية (`iota` للتعدادات، دوال `String()`، ودوال صغيرة قابلة للتركيب) بدلًا من بناء اللعبة حول أصناف (classes) أو وراثة.

---

## 🗂️ Project Structure | هيكل المشروع

```
go-rock-paper-scissors/
├── go.mod            # Module definition | تعريف الوحدة (module)
├── README.md         # This file | هذا الملف
├── types.go          # Enums & structs: gameChoice, Winner, RoundInfo, GameResults
├── utils.go          # Helpers: randomNumber, printError, getComputerChoice, counterN
├── input.go          # User input: readString, readNumber, readRoundsCount, readPlayerChoice, readPlayAgain
├── game.go           # Core rules: whoWonTheRound, whoWonTheGame, playGame
├── output.go         # Display: printRoundResults, printGameResults
└── main.go           # Entry point: startGame, main
```

| File        | Responsibility                                       | العربية                                                  |
| ----------- | ---------------------------------------------------- | -------------------------------------------------------- |
| `types.go`  | Data model (enums, round details, and results slice) | نموذج البيانات (تعدادات، تفاصيل الجولات، وشريحة النتائج) |
| `utils.go`  | Cross-cutting helpers & result counters              | دوال مساعدة عامة وعدّادات النتائج                        |
| `input.go`  | Reading & validating user input                      | قراءة والتحقق من مدخلات المستخدم                         |
| `game.go`   | Game rules & match orchestration                     | قواعد اللعبة وتنسيق سير المباراة                         |
| `output.go` | Formatting live results & final summary              | تنسيق عرض النتائج الفورية والملخص النهائي                |
| `main.go`   | Wiring everything together                           | ربط كل الأجزاء معًا                                      |

---

## 🚀 Getting Started | البدء

```bash
git clone https://github.com/AbdullahNamespace/go-rock-paper-scissors.git
cd go-rock-paper-scissors
go run .
```

---

## 🎮 How It Works | كيف تعمل اللعبة

**English:**

1. **Set Rounds:** The player chooses how many rounds to play in this match (e.g., 3 or 5).
2. **Play:** For each round, the player picks Rock, Paper, or Scissors (1/2/3), and the computer picks randomly.
3. **Determine Winner:** The round winner is decided by classic rules (Rock beats Scissors, Scissors beats Paper, Paper beats Rock).
4. **Live Result:** The result of the round (who won and what they chose) is printed to the terminal immediately.
5. **Final Summary:** After the last round, a final summary is printed showing the total rounds played, exact win counts for both sides, draws, and the overall match winner.
6. **Play Again:** The player is asked if they want to start a new match (with a new round count).

**العربية:**

1. **تحديد الجولات:** يحدد اللاعب عدد الجولات للمباراة الحالية (مثلاً 3 أو 5).
2. **اللعب:** في كل جولة، يختار اللاعب حجراً أو ورقة أو مقصاً، ويختار الحاسوب عشوائياً.
3. **تحديد الفائز:** يتم تحديد فائز الجولة بناءً على القواعد الكلاسيكية.
4. **النتيجة الفورية:** تُطبع نتيجة الجولة (من فاز وماذا اختار كل طرف) في الطرفية فوراً.
5. **الملخص النهائي:** بعد الجولة الأخيرة، يُطبع ملخص نهائي يوضح إجمالي الجولات، وعدد مرات فوز كل طرف، والتعادل، وفائز المباراة.
6. **إعادة اللعب:** يُسأل اللاعب إذا كان يريد بدء مباراة جديدة (بعدد جولات جديد).

## 🧭 Design Notes | ملاحظات تصميمية

- The project favors **plain functions + small structs** over forcing an OOP shape, in line with idiomatic Go.
- Enums are modeled with `iota` + a `String()` method instead of raw magic numbers.
- The game buffers each round's data into a `[]RoundInfo` slice within the `GameResults` struct. While live I/O happens after each round for a dynamic experience, this buffered history allows the `counterN` helper to easily iterate and calculate exact win/loss/draw statistics for the final summary screen.
- Input validation uses a simple `for { ... }` retry loop until a valid value is entered.

**العربية:**

- يفضّل المشروع **دوال بسيطة + هياكل (structs) صغيرة** بدلًا من فرض شكل OOP، تماشيًا مع أسلوب Go الاعتيادي.
- التعدادات (enums) تُبنى باستخدام `iota` + دالة `String()` بدلًا من أرقام ثابتة مباشرة.
- تخزّن اللعبة بيانات كل جولة في شريحة `[]RoundInfo` داخل هيكل `GameResults`. بينما يحدث الإدخال/الإخراج **فوراً بعد كل جولة** لمنح تجربة طرفية ديناميكية، فإن هذا التخزين المؤقت يسمح لدالة `countWinners` المساعدة بالمرور بسهولة على البيانات وحساب إحصائيات دقيقة للفوز/الخسارة/التعادل لشاشة الملخص النهائي.
- التحقق من المدخلات يستخدم حلقة إعادة محاولة بسيطة `for { ... }` حتى إدخال قيمة صحيحة.
