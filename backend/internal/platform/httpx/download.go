package httpx

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"time"
)

const (
	ContentTypeXLSX   = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	ContentTypePDF    = "application/pdf"
	ContentTypeBinary = "application/octet-stream"
)

func Download(w http.ResponseWriter, contentType, fileName string, body []byte) error {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": fileName}))
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	_, err := w.Write(body)
	return err
}

func StreamFile(w http.ResponseWriter, r *http.Request, fileName string, modified time.Time, content io.ReadSeeker) error {
	if err := http.NewResponseController(w).SetWriteDeadline(time.Time{}); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return err
	}
	w.Header().Set("Content-Type", ContentTypeBinary)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": fileName}))
	http.ServeContent(w, r, fileName, modified, content)
	return nil
}

func StreamBody(w http.ResponseWriter, fileName string, write func(io.Writer) error) error {
	if err := http.NewResponseController(w).SetWriteDeadline(time.Time{}); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return err
	}
	w.Header().Set("Content-Type", ContentTypeBinary)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": fileName}))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if err := write(w); err != nil {
		panic(http.ErrAbortHandler)
	}
	return nil
}
