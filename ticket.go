package main

import "fmt"

func main() {
	fmt.Println("Введите шестизначное число:")

	var n int
	fmt.Scan(&n)

	// Извлекаем цифры:
	// Для шестизначного числа: abcdef
	d1 := n / 100000           // первая цифра (a)
	d2 := (n / 10000) % 10     // вторая (b)
	d3 := (n / 1000) % 10      // третья (c)
	d4 := (n / 100) % 10       // четвёртая (d)
	d5 := (n / 10) % 10        // пятая (e)
	d6 := n % 10               // шестая (f)

	sumFirst := d1 + d2 + d3
	sumLast := d4 + d5 + d6

	if sumFirst == sumLast {
		fmt.Println("YES")
	} else {
		fmt.Println("NO")
	}
}
