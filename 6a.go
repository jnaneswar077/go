// Question 6a: Maps Operations (Reading, Writing, Deleting, Emptying)
package main
import "fmt"
func main() {
    // Initialize and write to map
    totalWins := map[string]int{}
    totalWins["Orcas"] = 1
    totalWins["Lions"] = 2 
    // Read from map
    fmt.Println(totalWins["Orcas"])
    fmt.Println(totalWins["Kittens"])  // Returns 0 for non-existent key
    
    // Increment value
    totalWins["Kittens"]++
    fmt.Println(totalWins["Kittens"])
    totalWins["Lions"] = 3
    fmt.Println(totalWins["Lions"])
    
    // Using comma-ok idiom to check key existence
    m := map[string]int{"hello": 5, "world": 0}
    
    v, ok := m["hello"]
    fmt.Println(v, ok)  // 5 true
    
    v, ok = m["world"]
    fmt.Println(v, ok)  // 0 true
    
    v, ok = m["goodbye"]
    fmt.Println(v, ok)  // 0 false
    
    // Delete key-value pair
    delete(m, "hello")
    fmt.Println(m)
    
    // Empty the map
    clear(m)
    fmt.Println(m, len(m))  // map[] 0
}

