package main

import (
	"fmt"
	"strconv"
	"strings"
)

type TokenType int

const (
	TokenTypeUnknown TokenType = iota
	TokenTypeDigit
	TokenTypeMultiply
	TokenTypeDivide
	TokenTypeReplace
	TokenTypeString
	TokenTypeStart
	TokenTypeEnd
)

type Token struct {
	tokenType TokenType
	value     struct {
		num int
		str string
	}
}

type ActionType int

const (
	ActionTypeDigit ActionType = iota
	ActionTypeMultiply
	ActionTypeDivide
	ActionTypeReplace
	ActionTypeOct
	ActionTypeDelete
)

type Action struct {
	actionType ActionType
	a          int
	b          int
}

func tokenizeInput(input string) []Token {
	res := []Token{}

	pos := 0
	for pos < len(input) {
		ch := input[pos]
		if ch == ' ' {
			pos++
			continue
		}
		var next byte
		if pos < len(input)-1 {
			next = input[pos+1]
		}

		token := Token{}
		if ch == '[' {
			token.tokenType = TokenTypeStart
		}
		if ch == ']' {
			token.tokenType = TokenTypeEnd
		}
		if ch == '*' {
			token.tokenType = TokenTypeMultiply
		}
		if ch == '/' {
			token.tokenType = TokenTypeDivide
		}
		if ch == '-' && next == '>' {
			token.tokenType = TokenTypeReplace
			pos++
		}

		if ch >= '0' && ch <= '9' {
			token.tokenType = TokenTypeDigit
			token.value.num = int(ch - '0')
		}

		if ch >= 'a' && ch <= 'z' {
			token.tokenType = TokenTypeString
			var sb strings.Builder
			sb.WriteByte(ch)
			for next >= 'a' && next <= 'z' {
				pos++
				ch = next
				if pos < len(input)-1 {
					next = input[pos+1]
				} else {
					next = 0
				}
				sb.WriteByte(ch)
			}
			token.value.str = sb.String()
		}

		if token.tokenType == TokenTypeUnknown {
			panic(fmt.Sprintf("error unknown token at %d: '%c'", pos, ch))
		}
		res = append(res, token)

		pos++
	}

	return res
}

func parseInput(input string) []Action {
	res := []Action{}

	tokens := tokenizeInput(input)
	if len(tokens) < 2 {
		return res
	}

	action := Action{}

	pos := 0
	for pos < len(tokens) {
		tok := tokens[pos]

		if tok.tokenType == TokenTypeStart {
			action = Action{
				actionType: ActionTypeDigit,
			}
		}
		if tok.tokenType == TokenTypeEnd {
			res = append(res, action)
		}

		if tok.tokenType == TokenTypeMultiply {
			action.actionType = ActionTypeMultiply
		}
		if tok.tokenType == TokenTypeDivide {
			action.actionType = ActionTypeDivide
		}
		if tok.tokenType == TokenTypeReplace {
			action.actionType = ActionTypeReplace
		}

		if tok.tokenType == TokenTypeString {
			switch tok.value.str {
			case "oct":
				action.actionType = ActionTypeOct
			case "bksp":
				action.actionType = ActionTypeDelete
			default:
				panic(fmt.Sprintf("error string not supported: '%s'", tok.value.str))
			}
		}

		if tok.tokenType == TokenTypeDigit {
			switch action.actionType {
			case ActionTypeDigit, ActionTypeMultiply, ActionTypeDivide:
				action.a = tok.value.num
			case ActionTypeReplace:
				action.b = tok.value.num
			default:
				panic(fmt.Sprintf("error digit not expected for action: %d", action.actionType))
			}
		}

		pos++
	}

	return res
}

func performActions(actions ...Action) int {
	res := 0

	for _, action := range actions {
		switch action.actionType {
		case ActionTypeDigit:
			res *= 10
			res += action.a
		case ActionTypeMultiply:
			res *= action.a
		case ActionTypeDivide:
			res /= action.a
		case ActionTypeReplace:
			tmp := fmt.Sprintf("%d", res)
			tmp = strings.ReplaceAll(tmp, fmt.Sprintf("%d", action.a), fmt.Sprintf("%d", action.b))
			res, _ = strconv.Atoi(tmp)
		case ActionTypeOct:
			octalStr := strconv.FormatInt(int64(res), 8)
			res, _ = strconv.Atoi(octalStr)
		case ActionTypeDelete:
			res /= 10
		default:
			panic(fmt.Sprintf("error not supported action: %d", action.actionType))
		}
	}

	return res
}

func performActionsOnValue(value int, actions ...Action) int {
	res := value

	for _, action := range actions {
		switch action.actionType {
		case ActionTypeDigit:
			res *= 10
			res += action.a
		case ActionTypeMultiply:
			res *= action.a
		case ActionTypeDivide:
			res /= action.a
		case ActionTypeReplace:
			tmp := fmt.Sprintf("%d", res)
			tmp = strings.ReplaceAll(tmp, fmt.Sprintf("%d", action.a), fmt.Sprintf("%d", action.b))
			res, _ = strconv.Atoi(tmp)
		case ActionTypeOct:
			octalStr := strconv.FormatInt(int64(res), 8)
			res, _ = strconv.Atoi(octalStr)
		case ActionTypeDelete:
			res /= 10
		default:
			panic(fmt.Sprintf("error not supported action: %d", action.actionType))
		}
	}

	return res
}

func solvePuzzle01(input string, isTest bool) {
	res := 0
	set := map[int]struct{}{}

	actions := parseInput(input)
	for i := range actions {
		num := performActions(actions[i])
		set[num] = struct{}{}
		for j := range actions {
			num := performActions(actions[i], actions[j])
			set[num] = struct{}{}
			for k := range actions {
				num := performActions(actions[i], actions[j], actions[k])
				set[num] = struct{}{}
			}
		}
	}

	for key := range set {
		res += key
	}

	if isTest {
		fmt.Printf("Test Day 05 Puzzle 01: %d\n", res)
	} else {
		fmt.Printf("Result Day 05 Puzzle 01: %d\n", res)
	}
}

func solvePuzzle02(input string, isTest bool) {
	res := 0

	actions := parseInput(input)
	visited := [10000]bool{}
	queue := []int{0}

	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		res += v

		for _, action := range actions {
			next := performActionsOnValue(v, action)
			if next > 9999 {
				continue
			}
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}

	if isTest {
		fmt.Printf("Test Day 05 Puzzle 02: %d\n", res)
	} else {
		fmt.Printf("Result Day 05 Puzzle 02: %d\n", res)
	}
}

func main() {
	input := getInput()
	testInput := getTestInput()

	solvePuzzle01(testInput, true)
	solvePuzzle01(input, false)
	fmt.Printf("\n")
	solvePuzzle02(testInput, true)
	solvePuzzle02(input, false)
}
