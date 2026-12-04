package upload

import (
	"time"

	"github.com/google/uuid"
)

type FileResponse struct {
	ID           uuid.UUID `json:"id"`
	OriginalName string    `json:"original_name"`
	Extension    string    `json:"extension"`
	Mime         string    `json:"mime"`
	Size         int64     `json:"size"`
	CreatedAt    time.Time `json:"created_at"`
}

func ToResponse(file File) FileResponse {
	return FileResponse{
		ID: file.ID, OriginalName: file.OriginalName, Extension: file.Extension, Mime: file.Mime, Size: file.Size,
		CreatedAt: file.CreatedAt,
	}
}

func ToResponses(files []File) []FileResponse {
	out := make([]FileResponse, len(files))
	for i, file := range files {
		out[i] = ToResponse(file)
	}
	return out
}
