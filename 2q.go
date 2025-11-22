package main
import (
    "fmt"
    "log"
    "os"
    "github.com/go-gota/gota/dataframe"
)

func main() {
    // Open the CSV file
    file, err := os.Open("iris.csv")
    if err != nil {
        log.Fatal(err)
    }
    defer file.Close()
    
    // Read the file into a DataFrame
    irisDF := dataframe.ReadCSV(file)
    
    // Create a filter to select rows where species is "Iris-versicolor"
    filter := dataframe.F{
        Colname: "species",
        Comparator: "==",
        Comparando: "Iris-versicolor",
    }
    // Filter the dataframe
    versicolorDF := irisDF.Filter(filter)
    if versicolorDF.Err != nil {
        log.Fatal(versicolorDF.Err)
    }
    // Print filtered dataframe
    fmt.Println("Filtered DataFrame:")
    fmt.Println(versicolorDF)
    
    // Select specific columns
    versicolorDF = irisDF.Filter(filter).Select([]string{"sepal.width", "species"})
    fmt.Println("\nFiltered and Selected Columns:")
    fmt.Println(versicolorDF)
    
    // Display subset of results (first three)
    // versicolorDF = irisDF.Filter(filter).Select([]string{"sepal.width", "species"}).Subset([]int{0, 1, 2})
    // fmt.Println("\nFiltered, Selected, and Subset DataFrame:")
    // fmt.Println(versicolorDF)
}
