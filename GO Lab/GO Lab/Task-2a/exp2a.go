package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/go-gota/gota/dataframe"
)

type Person struct {
	Name string `json:"Name"`
	Age  int    `json:"Age"`
	City string `json:"City"`
}
type Student struct {
	Name    string `json:"Name"`
	Gender  string `json:"Gender"`
	Physics int    `json:"Physics"`
	Maths   int    `json:"Maths"`
	English int    `json:"English"`
}

func main() {
	file1, err1 := os.Open("people.json")
	if err1 != nil {
		panic(err1)
	}
	defer file1.Close()
	file2, err2 := os.Open("students.json")
	if err2 != nil {
		panic(err2)
	}
	defer file2.Close()
	var people []Person
	err3 := json.NewDecoder(file1).Decode(&people)
	if err3 != nil {
		panic(err3)
	}
	var students []Student
	err4 := json.NewDecoder(file2).Decode(&students)
	if err4 != nil {
		panic(err4)
	}
	df1 := dataframe.LoadStructs(people)
	df2 := dataframe.LoadStructs(students)
	fmt.Println(df1)
	fmt.Println("--------------------------------------------------------")
	fmt.Println(df2)
}
