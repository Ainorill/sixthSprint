package handlers

import (
	"log"
	"net/http"
	"io"
	"path/filepath"
	"time"
	"os"
	"fmt"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

type Handlers struct {
	logger *log.Logger
}

func New(logger *log.Logger) *Handlers {
	return &Handlers{logger: logger}
}

func (h *Handlers) Index(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func (h *Handlers) Upload(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20) // 10 МБ лимит
	if err != nil {
		http.Error(w, "не удалось разобрать форму", http.StatusInternalServerError)
		return
	}


file, header, err := r.FormFile("myFile")
if err != nil {
    http.Error(w, "не удалось получить файл", http.StatusInternalServerError)
    return
}

defer file.Close()

data, err := io.ReadAll(file)
if err != nil {
    http.Error(w, "не удалось прочитать файл", http.StatusInternalServerError)
    return
}

text := string(data)
result, err := service.Convert(text)
if err != nil {
    http.Error(w, "не удалось сконвертировать данные", http.StatusInternalServerError)
    return
}

ext := filepath.Ext(header.Filename)
filename := time.Now().UTC().String() + ext
out, err := os.Create(filename)
if err != nil {
    http.Error(w, "не удалось создать файл", http.StatusInternalServerError)
    return
}
defer out.Close()

_, err = out.WriteString(result)
if err != nil {
    http.Error(w, "не удалось записать файл", http.StatusInternalServerError)
    return
}

fmt.Fprint(w, result)

}

