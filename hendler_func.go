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

	"github.com/disintegration/imaging"
)

//Main input func

var picture image.Image
var format string
var base64_string string

func POSTInputImage(w http.ResponseWriter, r *http.Request) {
	body, err := ValidatePOSTHendler(w, r)
	if err != nil {
		fmt.Print(err)
		w.WriteHeader(400)
		return
	}

	picture, format, err = BytesToImage(body)
	if err != nil {
		fmt.Print(err)
		http.Error(w, "Error making image from bytes", http.StatusInternalServerError)
		return
	}

	var img image.Image = imaging.Resize(picture, 1024, 0, imaging.Linear)

	base64_string, err = JPEGMakeBase64StrFromImage(img)
	if err != nil {
		fmt.Print(err)
		w.Write([]byte("Error with making base64Str"))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	req, err := CreateReqToLLM(base64_string)
	if err != nil {
		fmt.Print(err)
		w.Write([]byte("Error with creating request to LLM"))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	_, err = SendReqToLLM(req)
	if err != nil {
		fmt.Print(err)
		w.Write([]byte("Error with sending req to LLM"))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(200)
	w.Write([]byte("Soon we could send response from LLM"))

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

func JPEGMakeBase64StrFromImage(img image.Image) (string, error) {
	var buf bytes.Buffer

	err := imaging.Encode(&buf, img, imaging.JPEG, imaging.JPEGQuality(80))
	if err != nil {
		return "", err
	}

	base64_string = base64.StdEncoding.EncodeToString(buf.Bytes())
	return base64_string, nil
}
