package main

import (
	"fmt"
	"os"
)

func main() {
	// 1. Проверяем количество аргументов (1 имя программы + 9 строк поля)
	if len(os.Args) != 10 {
		fmt.Println("Error")
		return
	}

	// Создаем двумерный массив 9x9 для хранения поля
	var board [9][9]rune

	// 2. Парсинг и жесткая проверка валидности исходного поля
	for i := 1; i <= 9; i++ {
		arg := os.Args[i]

		// Каждая строка обязана состоять ровно из 9 символов
		if len(arg) != 9 {
			fmt.Println("Error")
			return
		}

		for j, char := range arg {
			// Проверка на мусорные символы (разрешены только 1-9 и точка)
			if (char < '1' || char > '9') && char != '.' {
				fmt.Println("Error")
				return
			}

			// Если это цифра, сразу проверяем, не ломает ли она правила
			// (защита от невалидных полей, как в Примере 3 из инструкции)
			if char != '.' {
				if !isValid(board, i-1, j, char) {
					fmt.Println("Error")
					return
				}
			}
			// Записываем символ в наш двумерный массив
			board[i-1][j] = char
		}
	}

	// 3. Запуск рекурсивного алгоритма Backtracking
	if solve(&board) {
		printBoard(board) // Если функция вернула true, печатаем результат
	} else {
		fmt.Println("Error") // Если вернула false — решения не существует
	}
}

// solve пытается решить судоку, подбирая цифры
func solve(board *[9][9]rune) bool {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {

			// Находим первую попавшуюся пустую ячейку
			if board[r][c] == '.' {

				// Пробуем подставить цифры от 1 до 9
				for char := '1'; char <= '9'; char++ {
					if isValid(*board, r, c, rune(char)) {
						board[r][c] = rune(char) // Ставим цифру

						// Рекурсивно запускаем решение для следующей клетки
						if solve(board) {
							return true // Решение найдено до самого конца!
						}

						// БЭКТРЕКИНГ: путь зашел в тупик, стираем цифру
						board[r][c] = '.'
					}
				}
				// Ни одна цифра не подошла, возвращаемся на шаг назад
				return false
			}
		}
	}
	// Если пустых ячеек не осталось — судоку решено
	return true
}

// isValid проверяет, можно ли поставить конкретную цифру в эти координаты
func isValid(board [9][9]rune, row, col int, char rune) bool {
	// Проверка всей строки и всего столбца
	for i := 0; i < 9; i++ {
		if board[row][i] == char {
			return false
		}
		if board[i][col] == char {
			return false
		}
	}

	// Проверка малого квадрата 3x3
	// Математический трюк для нахождения верхнего левого угла нужного квадрата
	startRow := (row / 3) * 3
	startCol := (col / 3) * 3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[startRow+i][startCol+j] == char {
				return false
			}
		}
	}

	return true
}

// printBoard выводит итоговое поле с нужными пробелами
func printBoard(board [9][9]rune) {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			fmt.Print(string(board[r][c]))
			if c < 8 {
				fmt.Print(" ") // Пробел после каждой цифры, кроме последней в ряду
			}
		}
		fmt.Println()
	}
}
