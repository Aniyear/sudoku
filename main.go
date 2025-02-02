package main

import "fmt"

const (
	v_clear = 0      // 0000 0000 0000 0000
	v_ok    = 1 << 9 // 0000 0010 0000 0000		число для ечейки уже найдено
	v_all   = 511    // 0000 0001 1111 1111		все биты вариантов
)

// ".96.4...1" "1...6...4" "5.481.39." "..795..43" ".3..8...." "4.5.23.18" ".1.63..59" ".59.7.83." "..359...7"
// ".96.4...1" "1...6.1.4" "5.481.39." "..795..43" ".3..8...." "4.5.23.18" ".1.63..59" ".59.7.83." "..359...7"
// __________________________________________________________________________MAIN FUNCTION

func main() {
	field := [9][9]uint16{}
	// tmp := [9][9]uint16{}

	if !getField(&field) {
		fmt.Println("Error")
		return
	}

	maybeCollapse(&field)

	printField(field)
	printHumanVariant(field)
}

// __________________________________________________________________________SUB-FUNCTIONS

func maybeCollapse(field *[9][9]uint16) {
	for maybeCollapse := true; maybeCollapse; {
		maybeCollapse = false

		for y := uint8(0); y < 9; y++ {
			for x := uint8(0); x < 9; x++ {

				// проверяем только незаконченные клетки и те в которых не осталось вариантов

				// if field[x][y]&v_ok != v_ok {
				maybeCollapse = removeVariants(field, x, y) || maybeCollapse // compleate
				// }
				// отдельно так как после removeVariant может стать не валидным
				// чтобы не ждать следующего круга, сразу проверим
				if ((*field)[x][y] & v_all) == v_clear {
					// если в битах вариантов стало чисто значит
					// сюда не подходит ни одно число, следовательно решения нету

					fmt.Println("Error")
					return
				}
			}
		}
	}
}

//                                                                                       |
// --------------------------------------------------------------------------------------|
//                                                                                       |

func removeVariants(field *[9][9]uint16, x, y uint8) bool {
	maybeCollapse := false
	startX := (x / 3) * 3
	startY := (y / 3) * 3

	for i := uint8(0); i < 9; i++ {
		checkX := startX + i%3
		checkY := startY + i/3

		if (i != x) && ((*field)[i][y]&v_ok == v_ok) {
			if (*field)[i][y]&v_all == (*field)[x][y] {
				(*field)[x][y] = v_clear
				return false
			}

			// удалить из текущей ячейки вариант проверяемой ячейки
			(*field)[x][y] &= ^((*field)[i][y] & v_all)
		}

		if (i != y) && ((*field)[x][i]&v_ok == v_ok) {
			if (*field)[x][i]&v_all == (*field)[x][y] {
				(*field)[x][y] = v_clear
				return false
			}

			// удалить из текущей ячейки вариант проверяемой ячейки
			(*field)[x][y] &= ^((*field)[x][i] & v_all)
		}

		if (checkX != x || checkY != y) && ((*field)[checkX][checkY]&v_ok == v_ok) {
			if (*field)[checkX][checkY]&v_all == (*field)[x][y] {
				(*field)[x][y] = v_clear
				return false
			}

			// удалить из текущей ячейки вариант проверяемой ячейки
			(*field)[x][y] &= ^((*field)[checkX][checkY] & v_all)
		}
	}

	if isSingleVariant((*field)[x][y]) {
		(*field)[x][y] |= v_ok // поставим бит v_ok, теперь ячейка определена
		maybeCollapse = true
	}

	return maybeCollapse
}

//                                                                                       |
// --------------------------------------------------------------------------------------|
//                                                                                       |

func isSingleVariant(a uint16) bool {
	a &= v_all
	counter := 0

	for i := 0; i < 9; i++ {
		if a&1 == 1 {
			counter++
		}
		a >>= 1
	}

	return counter == 1
}

//                                                                                       |
// --------------------------------------------------------------------------------------|
//                                                                                       |

func getField(field *[9][9]uint16) bool {
	*field = [9][9]uint16{
		{0, 1, 5, 0, 0, 4, 0, 0, 0},
		{9, 0, 0, 0, 3, 0, 1, 5, 0},
		{6, 0, 4, 7, 0, 5, 0, 9, 3},
		{0, 0, 8, 9, 0, 0, 6, 0, 5},
		{4, 6, 1, 5, 8, 2, 3, 7, 9},
		{0, 0, 0, 0, 0, 3, 0, 0, 0},
		{0, 0, 3, 0, 0, 0, 0, 8, 0},
		{0, 0, 9, 4, 0, 1, 5, 3, 0},
		{1, 4, 0, 3, 0, 8, 9, 7, 7},
	}

	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			if (*field)[x][y] != 0 {
				(*field)[x][y] = 1<<((*field)[x][y]-1) | v_ok
			} else {
				(*field)[x][y] = v_all
			}
		}
	}

	return true
}

//                                                                                       |
// --------------------------------------------------------------------------------------|
//                                                                                       |

func printHumanVariant(field [9][9]uint16) {
	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			if x%3 == 0 && x > 0 {
				fmt.Print("| ")
			}
			if isSingleVariant(field[x][y]) {
				for i := 0; i < 9; i++ {
					if field[x][y]&1 == 1 {
						fmt.Printf("%d ", i+1)
						break
					}
					field[x][y] >>= 1
				}
			} else {
				fmt.Print(". ")
			}

		}
		fmt.Println()
		if y%3 == 2 && y < 8 {
			fmt.Println("---------------------")
		}
	}
}

// _________________________________________________________________________________FOR ME

func printField(field [9][9]uint16) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			fmt.Printf("%03d ", field[j][i])
		}
		fmt.Println()
	}
}

// 198 768 544 006 520 082 082 194 513
// 513 194 130 006 544 338 082 194 520
// 528 066 520 640 513 066 516 768 034
// 130 130 576 768 528 033 034 520 516
// 258 516 003 009 640 041 114 098 050
// 520 544 528 576 514 516 768 513 640
// 194 513 130 544 516 138 010 528 768
// 034 528 768 011 576 011 640 516 576
// 162 138 516 528 768 139 043 034 576
