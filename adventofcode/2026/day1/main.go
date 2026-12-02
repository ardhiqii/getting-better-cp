package main

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)


type Info struct{
	Count int
	Value int
}
func main() {
	content, err := os.ReadFile("input.in")
	if err != nil{
		log.Fatal(err)
	}

	text := string(content)

	// --- Day 1: Dusty Shed ---
	arr := [1000]Info{}
	
	for _,str := range strings.Fields(text){
		num,err := strconv.Atoi(str)
		if err != nil{
			fmt.Println(err)
		}

		arr[num].Count++
		arr[num].Value = num
	}

	slices.SortFunc(arr[:], func(a,b Info) int {
		return cmp.Compare(b.Count,a.Count)
	})


	res := 1
	for i := range 3 {
		res *= arr[i].Value
	}

	fmt.Println(res)

	// --- Part Two ---
	res = 1
	count := 0;
	for i := len(arr) - 1; i>=0; i--{
		if(arr[i].Count == 0){continue}
		if count == 3{break}
		res *= arr[i].Value
		count++
	}

	fmt.Println(res)

}