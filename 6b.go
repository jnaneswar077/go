// Objective: Write a function with variadic parameter to find the maximum number.
package main

import (
    "fmt"
    "log"
)

// Max finds the greatest number in a variable number of integers
func Max(nums ...int) int {
    if len(nums) == 0 {
        log.Fatal("No numbers provided")
    }
    
    max := nums[0]
    for _, num := range nums[1:] {
        if num > max {
            max = num
        }
    }
    return max
}

func main() {
    fmt.Println(Max(1, 2, 3, 4, 5))           // Output: 5
    fmt.Println(Max(10, 20, 30, 5, 15, 25))   // Output: 30
    fmt.Println(Max(7, 2, 9, 3, 8, 1, 6))     // Output: 9
    fmt.Println(Max(-1, -5, -3, -10, -2))     // Output: -1
}
