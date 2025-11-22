// Question 3a: Parsing of JSON data using Go

package main

import (
    "encoding/json"
    "fmt"
    "log"
    "os"
)

type Station struct {
    ID                string `json:"station_id"`
    NumBikesAvailable int    `json:"num_bikes_available"`
}

type StationData struct {
    Stations []Station `json:"stations"`
}

func main() {
    // Open the JSON file
    jsonFile, err := os.Open("sample.json")
    if err != nil {
        log.Fatal(err)
    }
    defer jsonFile.Close()

    // Read the file contents
    byteValue, _ := ioutil.ReadAll(jsonFile)

    // Unmarshal the JSON data into our stationData struct
    var stationData StationData
    json.Unmarshal(byteValue, &stationData)

    // Print the first station's data
    fmt.Printf("Station ID: %s, Bikes Available: %d\n", 
        stationData.Stations[0].ID, stationData.Stations[0].NumBikesAvailable)

    // Print the number of records
    fmt.Printf("Number of records: %d\n", len(stationData.Stations))

    // Print all stations data
    for _, station := range stationData.Stations {
        fmt.Printf("Station ID: %s, Bikes Available: %d\n", station.ID, station.NumBikesAvailable)
    }
}
