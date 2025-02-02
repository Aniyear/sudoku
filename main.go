package main

import "fmt"

const (
	v_clear = 0      // 0000 0000 0000 0000
	v_1     = 1 << 0 // 0000 0000 0000 0001		может быть 1
	v_2     = 1 << 1 // 0000 0000 0000 0010		может быть 2
	v_3     = 1 << 2 // 0000 0000 0000 0100		может быть 3
	v_4     = 1 << 3 // 0000 0000 0000 1000		может быть 4
	v_5     = 1 << 4 // 0000 0000 0001 0000		может быть 5
	v_6     = 1 << 5 // 0000 0000 0010 0000		может быть 6
	v_7     = 1 << 6 // 0000 0000 0100 0000		может быть 7
	v_8     = 1 << 7 // 0000 0000 1000 0000		может быть 8
	v_9     = 1 << 8 // 0000 0001 0000 0000		может быть 9
	v_ok    = 1 << 9 // 0000 0010 0000 0000		число для ечейки уже найдено
	v_all   = 511    // 0000 0001 1111 1111		все биты вариантов
)

// __________________________________________________________________________MAIN FUNCTION

func main() {
	field := [9][9]uint16{}

	if !getField(&field) {
		fmt.Println("Error")
		return
	}

	for maybeCollapse := false; maybeCollapse; {
		maybeCollapse = false

		// проходим по сетке
		for y := uint8(0); y < 9; y++ {
			for x := uint8(0); x < 9; x++ {

				// проверяем только незаконченные клетки и те в которых не осталось вариантов

				if field[x][y]&v_ok != v_ok {
					// если нету бита v_ok значит не готов

					// можеть быть иф елсе не понадобится и можно оставить только строчки ремувоф

					if isSingleVariant(field[x][y]) {
						// если остался один вариант

						field[x][y] |= v_ok // поставим бит v_ok, теперь готов
					} else {
						// иначе удалим из текущей клетки варианты которые уже есть

						maybeCollapse = removeVariantInRow(&field, x, y) || maybeCollapse // compleate
						maybeCollapse = removeVariantInCol(&field, x, y) || maybeCollapse // compleate
						maybeCollapse = removeVariantInBox(&field, x, y) || maybeCollapse // compleate
					}
				}

				// отдельно так как после removeVariant может стать не валидным
				// чтобы не ждать следующего круга, сразу проверим

				if (field[x][y] & v_all) == v_clear {
					// если в битах вариантов стало чисто значит
					// сюда не подходит ни одно число, следовательно решения нету

					fmt.Println("Error")
					return
				}
			}
		}
	}

	printField(field)
	printHumanVariant(field)
}

// __________________________________________________________________________SUB-FUNCTIONS

// удаляет найденый вариант ячейки во всей строке кроме самой ячейки
// Параметры:
//
//	field: адрес поля судоку
//	x: текст
//	y: текст
func removeVariantInRow(field *[9][9]uint16, x, y uint8) bool {
	maybeCollapse := false

	for i := uint8(0); i < 9; i++ {
		if i == x {
			// пропустить если это текущая ячейка
			continue
		}

		if (*field)[i][y]&v_ok == v_ok {
			// если проверяемая ячейка готова

			// удалить из текущей ячейки вариант проверяемой ячейки
			(*field)[x][y] &= ^((*field)[i][y] & v_all)
		}
	}

	if isSingleVariant((*field)[x][y]) {
		// если остался один вариант

		(*field)[x][y] |= v_ok // поставим бит v_ok, теперь ячейка определена
		maybeCollapse = true
	}

	return maybeCollapse
}

//                                                                                       |
// ______________________________________________________________________________________|
//                                                                                       |

// удаляет найденый вариант ячейки во всей колнке кроме самой ячейки
// Параметры:
//
//	field: поле судоку
//	x: текст
//	y: текст
func removeVariantInCol(field *[9][9]uint16, x, y uint8) bool {
	maybeCollapse := false

	for i := uint8(0); i < 9; i++ {
		if i == y {
			// пропустить если это текущая ячейка
			continue
		}

		if (*field)[x][i]&v_ok == v_ok {
			// если проверяемая ячейка готова

			// удалить из текущей ячейки вариант проверяемой ячейки
			(*field)[x][y] &= ^((*field)[x][i] & v_all)
		}
	}

	if isSingleVariant((*field)[x][y]) {
		// если остался один вариант

		(*field)[x][y] |= v_ok // поставим бит v_ok, теперь ячейка определена
		maybeCollapse = true
	}

	return maybeCollapse
}

//                                                                                       |
// ______________________________________________________________________________________|
//                                                                                       |

// удаляет найденый вариант ячейки во всей строке кроме самой ячейки
// Параметры:
//
//	field: поле судоку
//	x: текст
//	y: текст
func removeVariantInBox(field *[9][9]uint16, x, y uint8) bool {
	maybeCollapse := false
	startX := (x / 3) * 3
	startY := (y / 3) * 3

	for i := uint8(0); i < 9; i++ {
		checkX := startX + i%3
		checkY := startY + i/3

		if checkX == x && checkY == y {
			// пропустить если это текущая ячейка
			continue
		}

		if (*field)[checkX][checkY]&v_ok == v_ok {
			// если проверяемая ячейка готова

			// удалить из текущей ячейки вариант проверяемой ячейки
			(*field)[x][y] &= ^((*field)[checkX][checkY] & v_all)
		}
	}

	if isSingleVariant((*field)[x][y]) {
		// если остался один вариант

		(*field)[x][y] |= v_ok // поставим бит v_ok, теперь ячейка определена
		maybeCollapse = true
	}

	return maybeCollapse
}

//                                                                                       |
// ______________________________________________________________________________________|
//                                                                                       |

// проверка на наличие последнего единичного варианта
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
// ______________________________________________________________________________________|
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

	// ".96.4...1"
	// "1...6...4"
	// "5.481.39."
	// "..795..43"
	// ".3..8...."
	// "4.5.23.18"
	// ".1.63..59"
	// ".59.7.83."
	// "..359...7"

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

// _________________________________________________________________________________FOR ME

func printField(field [9][9]uint16) {
	fmt.Println(field[0])
	fmt.Println(field[1])
	fmt.Println(field[2])
	fmt.Println(field[3])
	fmt.Println(field[4])
	fmt.Println(field[5])
	fmt.Println(field[6])
	fmt.Println(field[7])
	fmt.Println(field[8])
}

//                                                                                       |
// ______________________________________________________________________________________|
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
