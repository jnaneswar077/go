// Question 1: Read CSV file and find the maximum value in a particular column

package main

import (
    "encoding/csv"
    "fmt"
    "os"
    "strconv"
)

func main() {
    // Open the CSV file
    file, err := os.Open("Employee.csv")
    if err != nil {
        fmt.Println("Error: Unable to open file")
        return
    }
    defer file.Close()

    // Read the file into a CSV reader
    reader := csv.NewReader(file)

    // Read all records from the CSV
    records, err := reader.ReadAll()
    if err != nil {
        fmt.Println("Error: Unable to read CSV file")
        return
    }

    // Debugging: Print the records
    fmt.Println("CSV Records:")
    for i, record := range records {
        fmt.Printf("Row %d: %v\n", i, record)
    }

    // Check if the CSV is empty
    if len(records) == 0 {
        fmt.Println("Error: The CSV file is empty")
        return
    }

    // Create a map to associate column names with indices
    header := records[0]
    colIndex := make(map[string]int)
    for i, colName := range header {
        colIndex[colName] = i
    }

    // Access column using column name, e.g., "Salary"
    max := 0
    for _, record := range records[1:] { // Skip header row
        value, err := strconv.Atoi(record[colIndex["Salary"]])
        if err != nil {
            fmt.Println("Error: Unable to convert value to integer")
            return
        }
        if value > max {
            max = value
        }
    }

    // Print the maximum value
    fmt.Printf("The maximum value in the column 'Salary' is %d\n", max)
}
