package main

import "fmt"

func main() {
    for i := 1; i <= 3; i++ {
        fmt.Printf("Итерация %d: ", i)
        switch i {
        case 2:
            break // Прерывает switch, но не цикл!
        default:
            fmt.Println("Работаем...")
        }
    }
}