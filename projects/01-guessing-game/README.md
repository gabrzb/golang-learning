# Project: guessing game

The program picks a number from 1 to 100 and the player tries to find it. It uses what you saw in stages 1 to 4, plus reading from the keyboard.

```text
I'm thinking of a number from 1 to 100.
Your guess: 50
Too high!
Your guess: abc
Please type a whole number.
Your guess: 25
Too low!
Your guess: 37
You got it in 3 tries!
```

## Requirements

1. The number changes on every run.
2. After each guess, say whether it was `Too low!` or `Too high!`.
3. Something that isn't a number gets a message, doesn't count as a try and doesn't end the program.
4. On a correct guess, show the number of tries and finish. With a single one, write `1 try`.
5. If the input ends (Ctrl+D in the terminal), finish without looping forever.

## Where to start

Solve the two functions in [game.go](game.go) first, which have tests. Then write the game in [main.go](main.go).

```bash
go test ./projects/01-guessing-game
go run ./projects/01-guessing-game
```

## Hints

Open one at a time, only if you get stuck.

<details>
<summary>Picking the number</summary>

`rand.IntN(100)`, from `math/rand/v2`, returns a number from 0 to 99. It needs no seed.

</details>

<details>
<summary>Reading a line</summary>

```go
input := bufio.NewScanner(os.Stdin)
if !input.Scan() {
	return // the input is over
}
line := input.Text()
```

Create the scanner once, before the loop. It reads ahead, so a new one per guess can lose lines.

</details>

<details>
<summary>Handling text that isn't a number</summary>

`strconv.Atoi` returns a number and an error. When the error isn't `nil`, show the message and `continue`. Remove the spaces around the text first with `strings.TrimSpace`. Stage 6 explains errors.

</details>

## Checking it

Besides the tests, play one round trying each of these: text, an empty line, a negative number, and Ctrl+D in the middle of the game.

## Going further

- Limit the number of tries.
- Ask whether the player wants another round.
- Swap roles: you think of the number and the program guesses. How many tries does it need at most?

The solution is in [solutions/projects/01-guessing-game](../../solutions/projects/01-guessing-game).
