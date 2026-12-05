package upload

import (
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/access"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

const (
	PurposeMaterial   = "material"
	PurposeAssignment = "assignment"
	PurposeSubmission = "submission"
	PurposeQuestion   = "question"
	PurposeBranding   = "branding"

	categoryDocument = "document"
	categoryImage    = "image"
	categoryAudio    = "audio"
)

var (
	errPurpose         = fault.New(fault.Invalid, "upload.purpose_invalid")
	errFileRequired    = fault.New(fault.Invalid, "upload.file_required")
	errTypeNotAllowed  = fault.New(fault.Invalid, "upload.type_not_allowed")
	errTypeMismatch    = fault.New(fault.Invalid, "upload.type_mismatch")
	errMacro           = fault.New(fault.Invalid, "upload.macro_rejected")
	errTooLarge        = fault.New(fault.Invalid, "upload.too_large")
	errImageInvalid    = fault.New(fault.Invalid, "upload.image_invalid")
	errTooManyUploads  = fault.New(fault.TooMany, "upload.too_many")
	errFileUnavailable = fault.New(fault.Invalid, "upload.file_unavailable")
	errTooManyPending  = fault.New(fault.TooMany, "upload.too_many_pending")
)

type File struct {
	ID           uuid.UUID
	ObjectKey    string
	OriginalName string
	Extension    string
	Mime         string
	Size         int64
	SHA256       string
	OwnerID      uuid.UUID
	Purpose      string
	AttachedAt   *time.Time
	CreatedAt    time.Time
	PurgingAt    *time.Time
	Backend      string
}

func FromRow(row query.File) File {
	return File{
		ID: row.ID, ObjectKey: row.ObjectKey, OriginalName: row.OriginalName, Extension: row.Extension, Mime: row.Mime,
		Size: row.Size, SHA256: row.Sha256, OwnerID: row.OwnerID, Purpose: row.Purpose, AttachedAt: row.AttachedAt,
		CreatedAt: row.CreatedAt, PurgingAt: row.PurgingAt, Backend: row.Backend,
	}
}

type fileType struct {
	category string
	mimes    []string
	ooxml    bool
}

var fileTypes = map[string]fileType{
	"pdf":  {category: categoryDocument, mimes: []string{"application/pdf"}},
	"docx": {category: categoryDocument, ooxml: true, mimes: []string{"application/vnd.openxmlformats-officedocument.wordprocessingml.document"}},
	"xlsx": {category: categoryDocument, ooxml: true, mimes: []string{"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"}},
	"pptx": {category: categoryDocument, ooxml: true, mimes: []string{"application/vnd.openxmlformats-officedocument.presentationml.presentation"}},
	"doc":  {category: categoryDocument, mimes: []string{"application/msword", "application/x-ole-storage"}},
	"xls":  {category: categoryDocument, mimes: []string{"application/vnd.ms-excel", "application/x-ole-storage"}},
	"ppt":  {category: categoryDocument, mimes: []string{"application/vnd.ms-powerpoint", "application/x-ole-storage"}},
	"jpg":  {category: categoryImage, mimes: []string{"image/jpeg"}},
	"png":  {category: categoryImage, mimes: []string{"image/png", "image/vnd.mozilla.apng"}},
	"webp": {category: categoryImage, mimes: []string{"image/webp"}},
	"mp3":  {category: categoryAudio, mimes: []string{"audio/mpeg"}},
	"m4a":  {category: categoryAudio, mimes: []string{"audio/x-m4a", "audio/mp4", "video/mp4"}},
}

var extensionAliases = map[string]string{"jpeg": "jpg"}

var macroExtensions = map[string]bool{"docm": true, "xlsm": true, "pptm": true, "dotm": true, "xltm": true, "potm": true}

func purposeRoles(purpose string) ([]access.Role, bool) {
	switch purpose {
	case PurposeMaterial, PurposeAssignment, PurposeQuestion:
		return []access.Role{access.RoleTeacher, access.RoleAdmin}, true
	case PurposeSubmission:
		return []access.Role{access.RoleStudent}, true
	case PurposeBranding:
		return []access.Role{access.RoleAdmin}, true
	}
	return nil, false
}

func IsImageExtension(ext string) bool {
	return fileTypes[ext].category == categoryImage
}
