package main

import "fmt"

//Массив с номерами договоров, длинна - 15 элементов
//Лимиты к договорам из 1го массива

//Отсортировать массивы

const length = 5

func sorting(limits [length]int, credits [length]int) (sLimits [length]int, sCredits [length]int) {

	currenElem := -1
	currenVal := -1
	for i, val := range limits {
		currenElem = i
		currenVal = val
		for j := i; j < length; j++ {
			if currenVal > limits[j] {
				currenElem = j
				currenVal = limits[j]
			}
		}
		bufLim := limits[i]
		bufCredit := credits[i]
		limits[i] = limits[currenElem]
		credits[i] = credits[currenElem]
		limits[currenElem] = bufLim
		credits[currenElem] = bufCredit
	}

	sLimits = limits
	sCredits = credits

	return
}

func when2009(delta int, goalNum int) int {
	beginNum := 1
	for i := 1; true; i++ {
		if beginNum%goalNum == 0 {
			return i
		} else {
			i += 11
		}
	}
	return -1
}

func main() {
	limits1 := [length]int{1000, 500, 300, 1100, 5000}
	limits2 := [length]int{1000, 1000, 1000, 1000, 1000}
	limits3 := [length]int{100, 200, 300, 400, 500}
	limits4 := [length]int{500, 400, 300, 200, 100}
	credits1 := [length]int{1001, 1002, 1003, 1004, 1005}
	credits2 := [length]int{1006, 1007, 1008, 1009, 1010}
	credits3 := [length]int{1011, 1012, 1013, 1014, 1015}
	credits4 := [length]int{1016, 1017, 1018, 1019, 1020}

	slim1, cred1 := sorting(limits1, credits1)
	slim2, cred2 := sorting(limits2, credits2)
	slim3, cred3 := sorting(limits3, credits3)
	slim4, cred4 := sorting(limits4, credits4)

	fmt.Println(slim1)
	fmt.Println(cred1)
	fmt.Println(slim2)
	fmt.Println(cred2)
	fmt.Println(slim3)
	fmt.Println(cred3)
	fmt.Println(slim4)
	fmt.Println(cred4)
}
