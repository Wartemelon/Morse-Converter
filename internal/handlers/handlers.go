package handlers

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func handleError(err error, w http.ResponseWriter) bool {
	if err != nil {
		log.Println(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return true
	}
	return false
}

func RootHandler(w http.ResponseWriter, _ *http.Request) {
	file, err := os.Open("index.html")
	if handleError(err, w) { return }
	defer file.Close()

	response, err := io.ReadAll(file)
	if handleError(err, w) { return }

	w.Header().Set("Content-Type", "text/html")
	_, err = w.Write(response)
	if handleError(err, w) { return }
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if handleError(err, w) { return }

	inputFile, fileHeader, err := r.FormFile("myFile")
	if handleError(err, w) { return }
	defer inputFile.Close()

	data, err := io.ReadAll(inputFile)
	if handleError(err, w) { return }

	result, err := service.Convert(string(data))
	if handleError(err, w) { return }

	outputFile, err := os.OpenFile(time.Now().UTC().String() + filepath.Ext(fileHeader.Filename), os.O_CREATE | os.O_WRONLY, 0755)
	if handleError(err, w) { return }
	defer outputFile.Close()

	_, err = outputFile.Write([]byte(result))
	if handleError(err, w) { return }

	w.Header().Set("Content-Type", "text/plain")
	_, err = w.Write([]byte(result))
	if handleError(err, w) { return }
}