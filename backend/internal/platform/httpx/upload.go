package httpx

import (
	"errors"
	"io"
	"net/http"

	"pjj/internal/platform/fault"
)

const ContentTypeCSV = "text/csv; charset=utf-8"

var errFileRequired = fault.New(fault.Invalid, "import.file_required")

func ReadFormFile(r *http.Request, field string, limit int64) (string, []byte, error) {
	r.Body = http.MaxBytesReader(nil, r.Body, limit)
	reader, err := r.MultipartReader()
	if err != nil {
		return "", nil, errFileRequired
	}
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return "", nil, errFileRequired
		}
		if err != nil {
			return "", nil, formFileError(err)
		}
		if part.FormName() != field {
			_ = part.Close()
			continue
		}
		data, err := io.ReadAll(part)
		_ = part.Close()
		if err != nil {
			return "", nil, formFileError(err)
		}
		return part.FileName(), data, nil
	}
}

func formFileError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return errBodyTooLarge
	}
	return errFileRequired
}
