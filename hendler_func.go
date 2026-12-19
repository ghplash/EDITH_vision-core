package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"net/http"
)

//Main input func

var picture image.Image
var format string
var base64_string string

func POSTInputImage(w http.ResponseWriter, r *http.Request) {
	body, err := ValidatePOSTHendler(w, r)
	if err != nil {
		w.WriteHeader(400)
	}
	base64_string = ImageToBytes(body)

	picture, format, err = BytesToImage(body)
	if err != nil {
		http.Error(w, "Error making image from bytes", http.StatusInternalServerError)
		return
	}

	req := CreateReqToLLM(base64_string)
	_, err = SendReqToLLM(req)
	if err != nil {
		w.WriteHeader(500)
		log.Fatalf("Error with sending request to LLM")
	}

	w.WriteHeader(200)
	w.Write([]byte("Soon we could send response from LLM"))

	fmt.Printf("Format: %s, Size: %v\n", format, picture.Bounds())
}

func ValidatePOSTHendler(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	if r.Method != http.MethodPost {
		return nil, errors.New("Method could be only POST")
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return nil, err
		}
		return nil, err
	}
	return body, nil
}

//Auxiliary functions

func BytesToImage(data []byte) (image.Image, string, error) {
	image, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}

	return image, format, nil
}

func ImageToBytes(data []byte) string {
	base64_str := base64.RawURLEncoding.EncodeToString(data)
	return base64_str
}
