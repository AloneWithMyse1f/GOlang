package main

import "fmt"

func main() {
    fmt.Print("Введите год: ")
    var year int
    fmt.Scan(&year)

    if (year%400 == 0) || (year%4 == 0 && year%100 != 0) {
        fmt.Println("Год високосный")
    } else {
        fmt.Println("Год не високосный")
    }
}
