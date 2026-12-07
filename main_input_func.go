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
	"net/http"
)

//Main input func

var picture image.Image
var format string
var base64_string string

func POSTInputImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method can be only POST", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			http.Error(w, "Request size exceeds 5 MB", http.StatusBadRequest)
			return
		}
		http.Error(w, "Error reading request", http.StatusBadRequest)
		return
	}

	base64_string = ImageToBytes(body)

	picture, format, err = BytesToImage(body)
	if err != nil {
		http.Error(w, "Error making image from bytes", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(base64_string))
	fmt.Printf("Format: %s, Size: %v\n", format, picture.Bounds())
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

func SendMMLImage(format string, image image.Image) {

}
