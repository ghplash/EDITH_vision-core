package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/sendImage", POSTInputImage)
	fmt.Println("Starting server in port :1010")
	err := http.ListenAndServe(":1010", nil)
	if err != nil {
		fmt.Println("Error with starting server.")
	}
}

//Data

const maxBytes = 5 << 20

//Data structs

type ImageUrl struct {
	Url string
}

type SendTypeAndImage {
	Type string
	Image_Url ImageUrl
	
}