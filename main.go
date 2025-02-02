package main

import (
	"fmt"
	"os"
)

func main() {
	board := os.Args[1:]
	if len(board) != 9 || !Calculate(board) {
		fmt.Println("Error")
	}
}

func Calculate(board []string) bool {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if board[i][j] == '.' {
				for k := '1'; k <= '9'; k++ {
					if isValid(board, i, j, k) {
						board[i] = board[i][:j] + string(k) + board[i][j+1:]
						if Calculate(board) {
							return true
						}
						board[i] = board[i][:j] + "." + board[i][j+1:]
					}
				}
				return false
			} else if board[i][j] < '0' || board[i][j] > '9' {
				return false
			}
		}
	}
	PrintBoard(board)
	return true
}

func PrintBoard(board []string) {
	for _, str := range board {
		for _, char := range str {
			fmt.Print(string(char), " ")
		}
		fmt.Println()
	}
}

func isValid(board []string, row, col int, num rune) bool {
	for i := 0; i < 9; i++ {
		if board[row][i] == byte(num) || board[i][col] == byte(num) || board[(row/3)*3+i/3][(col/3)*3+i%3] == byte(num) {
			return false
		}
	}
	return true
}
