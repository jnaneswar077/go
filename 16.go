// Question 16: Autoregressive Model for Time Series Data
// Objective: Apply autoregressive models for time series data.​

package main

import (
    "fmt"
    "log"
    "os"
    "strconv"
    "github.com/go-gota/gota/dataframe"
    "github.com/sajari/regression"
)


func main() {
    // Open CSV file
    File, err := os.Open("log_diff_series.csv")
    if err != nil {
        log.Fatal(err)
    }
    defer File.Close()
    
    // Create dataframe from CSV
    passengersDF := dataframe.ReadCSV(File)
    
    // Get passengers as slice of floats
    passengers := passengersDF.Col("log_differenced_passengers").Float()
    
    // Calculate AR(2) model coefficients             
    coeffs, intercept := autoregressive(passengers, 2)
    
    // Output AR(2) model
    fmt.Printf("x(t) = %0.6f + %0.6f * x(t-1) + %0.6f * x(t-2)\n", 
        intercept, coeffs[0], coeffs[1])
}


// autoregressive calculates an AR model for a series at a given order
func autoregressive(x []float64, lag int) ([]float64, float64) {
    // Create regression model
    var r regression.Regression
    r.SetObserved("x")
    
    // Define lags
    for i := 0; i < lag; i++ {
        r.SetVar(i, "x"+strconv.Itoa(i))
    }
    
    // Shift the series
    xAdj := x[lag:len(x)]
    
    // Loop over series creating regression dataset
    for i, xVal := range xAdj {
        // Build lagged variables
        laggedVariables := make([]float64, lag)
        for idx := 1; idx <= lag; idx++ {
            laggedVariables[idx-1] = x[lag+i-idx]
        }
        
        // Add data point
        r.Train(regression.DataPoint(xVal, laggedVariables))
    }
    
    // Fit regression
    r.Run()
    
    // Extract coefficients
    var coeff []float64
    for i := 1; i <= lag; i++ {
        coeff = append(coeff, r.Coeff(i))
    }
    
    return coeff, r.Coeff(0)
}
