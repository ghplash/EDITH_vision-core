package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
)

func main() {
	http.HandleFunc("/sendImage", uploadHendler)
	fmt.Println("Starting server in port :1010")
	err := http.ListenAndServe(":1010", nil)
	if err != nil {
		fmt.Println("Error with starting server.")
	}
}

func uploadHendler(w http.ResponseWriter, r *http.Request) {
	const maxBytes = 5 << 20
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

	img, format, err := BytesToImage(body)
	if err != nil {
		http.Error(w, "Error making image from bytes", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	fmt.Printf("Format: %s, Size: %v\n", format, img.Bounds())
}

func BytesToImage(data []byte) (image.Image, string, error) {
	image, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}

	return image, format, nil
}
