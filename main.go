package main

import "fmt"

func main() {
	months := [...]string{1: "Январь", 2: "Февраль", 3: "Март", 4: "Апрель", 5: "Май", 6: "Июнь", 7: "Июль", 8: "Август", 9: "Сентябрь", 10: "Октябрь", 11: "Ноябрь", 12: "Декабрь"}
	Q2 := months[:12]
	fmt.Println(Q2)
	summer := months[6:9]
	autumn := months[9:12]
	spring := months[3:6]
	for _, season := range []string{"зима", "весна", "лето", "осень"} {
		fmt.Println(season)
	}
	fmt.Println(autumn)
	fmt.Println(spring)
	fmt.Println(summer)
	for _, month := range summer {
		for _, q := range Q2 {
			if month == q {
				fmt.Printf("%s находится в обоих срезах \n", month)
			}
		}
	}
}
